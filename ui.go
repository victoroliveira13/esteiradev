package main

import (
	"sort"
	"strconv"
	"strings"

	"github.com/lichdotdev/lich/extension"
	"github.com/lichdotdev/lich/extension/i18n"
)

const (
	corAguardando = "#f59e0b"
	corOcupada    = "#3b82f6"
	corConcluida  = "#22c55e"
	corBug        = "#ef4444"
	corApagada    = "muted-foreground"
	larguraLado   = 320
)

func (a *app) render() {
	var atalhos []extension.Shortcut
	if a.aberto != nil {
		atalhos = append(atalhos, extension.Shortcut{Keys: "Escape", Handler: onCardClose})
	}
	a.send(extension.Render.New(extension.RenderData{Surface: surfaceID, Root: a.tela(), Shortcuts: atalhos}))
}

func (a *app) tela() extension.Node {
	principal := extension.Box.New(extension.BoxProps{Grow: 1},
		a.topo(), extension.Separator.New(extension.NoProps{}), a.colunas())
	if a.aberto != nil {
		principal = a.telaCard()
	}
	filhos := []extension.Node{a.lateral(), extension.VerticalRule.New(extension.NoProps{}), principal}
	if a.edicao != nil {
		filhos = append(filhos, a.dialogoEtapa())
	}
	return extension.Box.New(extension.BoxProps{Direction: extension.DirectionRow, Grow: 1}, filhos...)
}

func (a *app) topo() extension.Node {
	filhos := []extension.Node{
		extension.Glyph.New(extension.GlyphProps{Name: "kanban", Size: 16, Color: corApagada}),
		extension.Label.New(extension.LabelProps{Text: a.t("title"), Weight: extension.FontSemibold}),
	}
	switch {
	case len(a.cfg.Esteiras) > 1:
		for i, e := range a.cfg.Esteiras {
			filhos = append(filhos, extension.Chip.New(extension.ChipProps{Label: e.Projeto, On: i == a.ativa, OnPress: extension.Handler(onProject + strconv.Itoa(i))}))
		}
	case a.esteira() != nil:
		filhos = append(filhos, extension.Label.New(extension.LabelProps{Text: a.esteira().Projeto, Color: corApagada}))
	}
	filhos = append(filhos,
		extension.Box.New(extension.BoxProps{Grow: 1}),
		extension.IconAction.New(extension.IconActionProps{Icon: "archive-restore", Label: a.t("closeDone.label"), OnPress: onCloseDone}),
		extension.IconAction.New(extension.IconActionProps{Icon: "refresh-cw", Label: a.t("refresh"), OnPress: onRefresh}),
	)
	linha := extension.Box.New(extension.BoxProps{Direction: extension.DirectionRow, Gap: 8, PaddingX: 16, Height: 48, Align: extension.AlignCenter}, filhos...)
	if a.erro == "" {
		return linha
	}
	return extension.Box.New(extension.BoxProps{Gap: 4}, linha,
		extension.Box.New(extension.BoxProps{PaddingX: 16, PaddingY: 4}, extension.Notice.New(extension.TextProps{Text: a.erro})))
}

// lateral is the source's demands not started yet.
func (a *app) lateral() extension.Node {
	var livres, comOcultas []item
	nOcultos := 0
	e := a.esteira()
	for _, it := range a.fila {
		if e == nil || a.cartao(e.Projeto+"|"+it.ID) != nil {
			continue
		}
		oculto := a.ocultos[e.Projeto+"|"+it.ID]
		if oculto {
			nOcultos++
		}
		comOcultas = append(comOcultas, it)
		if a.grupoOculto(it.Grupo) && !a.verOcultos {
			continue
		}
		if oculto == a.verOcultos {
			livres = append(livres, it)
		}
	}
	grupos := gruposDe(livres)
	var menu []grupo
	for _, g := range a.grupos {
		if !a.grupoOculto(g.Nome) {
			menu = append(menu, g)
		}
	}
	ativo := grupoAtivo(a.grupo, menu, grupos)
	var itens []extension.Node
	sort.SliceStable(livres, func(i, j int) bool { return livres[i].Destaque && !livres[j].Destaque })
	for _, it := range livres {
		if ativo != todosGrupos && it.Grupo != ativo && !it.Destaque {
			continue
		}
		if f := strings.ToLower(a.filtro); f != "" && !strings.Contains(strings.ToLower(it.ID+" "+it.Titulo), f) {
			continue
		}
		itens = append(itens, a.itemFila(it))
	}
	lista := []extension.Node{extension.InlineEmptyState.New(extension.EmptyStateProps{Icon: "inbox", Title: a.t("sidebar.empty")})}
	if len(itens) > 0 {
		lista = itens
	}
	cabecalho := extension.Box.New(extension.BoxProps{Direction: extension.DirectionRow, Gap: 8, PaddingX: 16, Height: 48, Align: extension.AlignCenter},
		extension.Label.New(extension.LabelProps{Text: a.t("sidebar.title"), Weight: extension.FontSemibold}),
		extension.Label.New(extension.LabelProps{Text: strconv.Itoa(len(itens)), Size: 12, Color: corApagada}),
		extension.Box.New(extension.BoxProps{Grow: 1}),
		a.botaoOcultos(nOcultos),
	)
	campos := []extension.Node{extension.Input.New(extension.InputProps{Value: a.filtro, Placeholder: a.t("sidebar.filter"), Leading: "search", Clearable: true, Height: 32, OnChange: onFilter})}
	// Built from every demand, so a hidden group stays in the menu to show again.
	if opcoes := opcoesDeGrupo(a.grupos, gruposDe(comOcultas)); len(opcoes) > 0 {
		campos = append(campos, a.menuDeGrupo(opcoes, ativo))
	}
	filtro := extension.Box.New(extension.BoxProps{PaddingX: 12, PaddingY: 8, Gap: 8}, campos...)
	return extension.Box.New(extension.BoxProps{Width: larguraLado},
		cabecalho, extension.Separator.New(extension.NoProps{}), filtro,
		extension.Scroll.New(extension.ScrollProps{}, extension.Box.New(extension.BoxProps{PaddingX: 8, PaddingY: 4, Gap: 2}, lista...)),
	)
}

// menuDeGrupo is the group picker: each group a row with an eye that hides
// it and its name that picks it. A menu row takes one action, so this is a
// panel of plain rows rather than a menu.
func (a *app) menuDeGrupo(opcoes []grupo, ativo string) extension.Node {
	rotulo := ativo
	if ativo == todosGrupos {
		rotulo = a.t("sidebar.allGroups")
	}
	linhas := []extension.Node{a.linhaGrupo(nil, a.t("sidebar.allGroups"), "", ativo == todosGrupos, false, extension.Handler(onGroup+todosGrupos))}
	var ocultas []extension.Node
	for _, g := range opcoes {
		if a.grupoOculto(g.Nome) {
			olho := extension.IconAction.New(extension.IconActionProps{Icon: "eye-off", Label: a.t("sidebar.showGroup"), OnPress: extension.Handler(onShowGroup + g.Nome)})
			ocultas = append(ocultas, a.linhaGrupo(&olho, g.Nome, g.Periodo, false, true, extension.Handler(onShowGroup+g.Nome)))
			continue
		}
		olho := extension.IconAction.New(extension.IconActionProps{Icon: "eye", Label: a.t("sidebar.hideGroup"), OnPress: extension.Handler(onHideGroup + g.Nome)})
		linhas = append(linhas, a.linhaGrupo(&olho, g.Nome, g.Periodo, g.Nome == ativo, false, extension.Handler(onGroup+g.Nome)))
	}
	// The hidden groups gather under one row at the foot, opened on demand;
	// an eye there brings a group back to the list above.
	if len(ocultas) > 0 {
		seta := "chevron-right"
		if a.verGruposOcultos {
			seta = "chevron-down"
		}
		linhas = append(linhas, extension.Separator.New(extension.NoProps{}),
			extension.PopoverRow.New(extension.PopoverRowProps{OnPress: onToggleHiddenGroups},
				extension.Box.New(extension.BoxProps{Direction: extension.DirectionRow, Gap: 8, PaddingX: 6, Align: extension.AlignCenter},
					extension.Glyph.New(extension.GlyphProps{Name: "eye-off", Size: 14, Color: corApagada}),
					extension.Box.New(extension.BoxProps{Grow: 1}, extension.Label.New(extension.LabelProps{Text: a.t("sidebar.hiddenGroups", i18n.Args{"count": len(ocultas)}), Size: 13, Color: corApagada})),
					extension.Glyph.New(extension.GlyphProps{Name: extension.Icon(seta), Size: 14, Color: corApagada}),
				)),
			extension.Collapse.New(extension.CollapseProps{Open: a.verGruposOcultos}, extension.Box.New(extension.BoxProps{Gap: 2}, ocultas...)))
	}
	return extension.DropdownPanel.New(extension.DropdownPanelProps{
		Trigger: extension.SelectTrigger.New(extension.SelectTriggerProps{Value: rotulo}),
		Width:   larguraLado - 24,
	}, extension.Box.New(extension.BoxProps{Gap: 2, Padding: 4}, linhas...))
}

// linhaGrupo is one row of the group picker; olho is nil for "all groups".
func (a *app) linhaGrupo(olho *extension.Node, nome, periodo string, marcado, apagado bool, escolher extension.Handler) extension.Node {
	marca := extension.Box.New(extension.BoxProps{Width: 14})
	if marcado {
		marca = extension.Glyph.New(extension.GlyphProps{Name: "check", Size: 14})
	}
	cor := ""
	if apagado {
		cor = corApagada
	}
	inicio := extension.Box.New(extension.BoxProps{Width: 28})
	if olho != nil {
		inicio = *olho
	}
	return extension.Box.New(extension.BoxProps{Direction: extension.DirectionRow, Gap: 2, Align: extension.AlignCenter},
		inicio,
		extension.Box.New(extension.BoxProps{Grow: 1},
			extension.PopoverRow.New(extension.PopoverRowProps{OnPress: escolher},
				extension.Box.New(extension.BoxProps{Direction: extension.DirectionRow, Gap: 8, Align: extension.AlignCenter},
					marca,
					extension.Box.New(extension.BoxProps{Grow: 1}, extension.Label.New(extension.LabelProps{Text: nome, Size: 13, Color: cor, MaxLines: 1})),
					extension.Label.New(extension.LabelProps{Text: periodo, Size: 11, Color: corApagada}),
				))))
}

func (a *app) itemFila(it item) extension.Node {
	texto := extension.Box.New(extension.BoxProps{Grow: 1},
		extension.PopoverRow.New(extension.PopoverRowProps{OnPress: extension.Handler(onCardOpen + it.ID)},
			extension.Box.New(extension.BoxProps{Gap: 2},
				extension.Label.New(extension.LabelProps{Text: it.Titulo, Size: 13, MaxLines: 2}),
				a.idDaFila(it),
			)))
	acoes := []extension.Node{texto}
	if a.verOcultos {
		acoes = append(acoes, extension.IconAction.New(extension.IconActionProps{Icon: "eye", Label: a.t("sidebar.unhide"), OnPress: extension.Handler(onUnhide + it.ID)}))
	} else {
		acoes = append(acoes,
			extension.IconAction.New(extension.IconActionProps{Icon: "eye-off", Label: a.t("sidebar.hide"), OnPress: extension.Handler(onHide + it.ID)}),
			extension.IconAction.New(extension.IconActionProps{Icon: "play", Label: a.t("sidebar.start"), OnPress: extension.Handler(onStart + it.ID)}))
	}
	return extension.Box.New(extension.BoxProps{Direction: extension.DirectionRow, Gap: 8, PaddingX: 8, PaddingY: 8, Align: extension.AlignCenter, Radius: 6}, acoes...).WithKey(it.ID)
}

// botaoOcultos switches the sidebar between the queue and the hidden demands.
func (a *app) botaoOcultos(n int) extension.Node {
	if !a.verOcultos && n == 0 {
		return extension.Box.New(extension.BoxProps{})
	}
	rotulo := a.t("sidebar.showHidden", i18n.Args{"n": n})
	if a.verOcultos {
		rotulo = a.t("sidebar.backToQueue")
	}
	return extension.Chip.New(extension.ChipProps{Label: rotulo, On: a.verOcultos, OnPress: onShowHidden})
}

func (a *app) colunas() extension.Node {
	e := a.esteira()
	if e == nil {
		if !a.carregou {
			return extension.EmptyState.New(extension.EmptyStateProps{Icon: "loader", Title: a.t("loading")})
		}
		return extension.EmptyState.New(extension.EmptyStateProps{Icon: "kanban", Title: a.t("noFlow")})
	}
	cols := make([]extension.Node, 0, len(e.Etapas)+1)
	for i, et := range e.Etapas {
		cols = append(cols, a.coluna(e, i, et.Papel))
	}
	cols = append(cols,
		extension.IconAction.New(extension.IconActionProps{Icon: "plus", Label: a.t("stage.add"), OnPress: onStageNew}),
		a.coluna(e, len(e.Etapas), a.t("done")))
	return extension.Box.New(extension.BoxProps{Direction: extension.DirectionRow, Gap: 12, Padding: 12, Grow: 1}, cols...)
}

func (a *app) coluna(e *esteira, i int, nome string) extension.Node {
	var cards []extension.Node
	coluna := daColuna(a.cartoes, e.Projeto, i)
	// A card the reviewer sent back goes to the top: it is waiting on you.
	sort.SliceStable(coluna, func(x, y int) bool { return len(coluna[x].threads) > 0 && len(coluna[y].threads) == 0 })
	for _, c := range coluna {
		cards = append(cards, a.card(c, i == len(e.Etapas)))
	}
	icone := extension.HollowDot.New(extension.ColorProps{Color: corApagada})
	if i == len(e.Etapas) {
		icone = extension.StatusDot.New(extension.ColorProps{Color: corConcluida})
	}
	if nome == "" {
		nome = a.t("role.none")
	}
	// The name takes what room is left and cuts short, so the count and the
	// pencil always fit.
	filhos := []extension.Node{
		icone,
		extension.Box.New(extension.BoxProps{Grow: 1},
			extension.Label.New(extension.LabelProps{Text: nome, Size: 13, Weight: extension.FontSemibold, MaxLines: 1})),
		extension.Label.New(extension.LabelProps{Text: a.contagem(e, i, len(cards)), Size: 12, Color: corApagada}),
	}
	fundo := ""
	if i < len(e.Etapas) {
		// Opaque on purpose: the column is translucent, and lich's window
		// panics drawing a button straight on it.
		fundo = "background"
		filhos = append(filhos,
			extension.IconAction.New(extension.IconActionProps{Icon: "pencil", Label: a.t("stage.edit"), OnPress: extension.Handler(onStageOpen + strconv.Itoa(i))}))
	}
	cabecalho := extension.Box.New(extension.BoxProps{Direction: extension.DirectionRow, Gap: 8, PaddingX: 8, Height: 32, Radius: 6, Align: extension.AlignCenter, Background: fundo}, filhos...)
	lista := extension.SortableList.New(extension.SortableListProps{Group: boardGroup, Gap: 8, OnMove: extension.Handler(onMove + strconv.Itoa(i)), OnReorder: extension.Handler(onReorder + strconv.Itoa(i))}, cards...).WithKey("etapa-" + strconv.Itoa(i))
	return extension.Box.New(extension.BoxProps{Grow: 1, Gap: 8, Padding: 8, Radius: 10, Background: "muted", Align: extension.AlignStretch},
		cabecalho, extension.Scroll.New(extension.ScrollProps{}, lista))
}

func (a *app) card(c *cartao, concluida bool) extension.Node {
	marca, situacao := a.situacao(c, concluida)
	acoes := []extension.Node{}
	if e := a.esteiraDe(c.Projeto); e != nil && c.Pendente && c.Etapa < len(e.Etapas) && e.Etapas[c.Etapa].Liberar && !c.Liberado {
		acoes = append(acoes, extension.Button.New(extension.ButtonProps{Text: a.t("gate.releaseButton"), Icon: "play", Size: extension.SizeXS, OnPress: extension.Handler(onRelease + c.key())}))
	}
	if c.Revisao != "" {
		acoes = append(acoes, extension.IconAction.New(extension.IconActionProps{Icon: "file-search", Label: a.t("review.open"), OnPress: extension.Handler(onReviewOpen + c.key())}))
	}
	acoes = append(acoes,
		extension.IconAction.New(extension.IconActionProps{Icon: "square-terminal", Label: a.t("card.open"), OnPress: extension.Handler(onFocus + c.key())}),
	)
	if concluida {
		acoes = append(acoes, extension.IconAction.New(extension.IconActionProps{Icon: "archive", Label: a.t("card.archive"), OnPress: extension.Handler(onArchive + c.key())}))
	}
	topo := extension.Box.New(extension.BoxProps{Direction: extension.DirectionRow, Gap: 6, Align: extension.AlignCenter},
		append([]extension.Node{
			extension.HoverLink.New(extension.LinkProps{Text: c.ID, OnPress: extension.Handler(onCardOpen + c.ID)}),
			extension.Box.New(extension.BoxProps{Grow: 1}),
		}, acoes...)...)
	corSituacao := corApagada
	if (c.Aguardando || !c.viva && !c.Pendente) && !concluida {
		corSituacao = corAguardando
	}
	rodape := []extension.Node{marca, extension.Box.New(extension.BoxProps{Grow: 1},
		extension.Label.New(extension.LabelProps{Text: situacao, Size: 12, Color: corSituacao, MaxLines: 2}))}
	if c.diff.Added+c.diff.Deleted > 0 {
		rodape = append(rodape, extension.DiffStat.New(extension.DiffStatProps{Added: c.diff.Added, Deleted: c.diff.Deleted}))
	}
	// Only an opaque background here: lich's window panics drawing a button
	// over a translucent one.
	corpo := extension.Box.New(extension.BoxProps{Gap: 8, Padding: 12, Radius: 8, Background: "background"},
		topo,
		extension.Label.New(extension.LabelProps{Text: c.Titulo, Size: 13, MaxLines: 3}),
		a.voltaDoCard(c),
		extension.Box.New(extension.BoxProps{Direction: extension.DirectionRow}, a.botaoRevisaoPR(c)...),
		extension.Box.New(extension.BoxProps{Direction: extension.DirectionRow, Gap: 6, Align: extension.AlignCenter}, rodape...),
	)
	return extension.ContextMenu.New(extension.ContextMenuProps{Entries: []extension.MenuEntry{
		{Label: a.t("card.open"), Icon: "square-terminal", OnSelect: extension.Handler(onFocus + c.key())},
		{Label: a.t("cardView.open"), Icon: "file-text", OnSelect: extension.Handler(onCardOpen + c.ID)},
		{Label: a.t("review.open"), Icon: "file-search", Disabled: c.Revisao == "", OnSelect: extension.Handler(onReviewOpen + c.key())},
		{Kind: extension.MenuSeparator},
		{Label: a.t("card.remove"), Icon: "trash-2", Variant: extension.VariantDestructive, OnSelect: extension.Handler(onArchive + c.key())},
	}}, corpo).WithKey(c.key())
}

// situacao is the card's mark and one line saying where it stands.
func (a *app) situacao(c *cartao, concluida bool) (extension.Node, string) {
	switch {
	case concluida:
		return extension.StatusDot.New(extension.ColorProps{Color: corConcluida}), a.t("card.done")
	case c.Pendente && c.Aguardando:
		return extension.StatusDot.New(extension.ColorProps{Color: corAguardando}), c.Motivo
	case c.Pendente:
		return extension.HollowDot.New(extension.ColorProps{Color: corApagada}), a.t("card.queued")
	case !c.viva:
		return extension.StatusDot.New(extension.ColorProps{Color: corAguardando}), a.t("card.parked")
	case c.Aguardando:
		motivo := c.Motivo
		if motivo == "" {
			motivo = a.t("card.yourTurn")
		}
		return extension.StatusDot.New(extension.ColorProps{Color: corAguardando}), motivo
	case c.ocupada:
		detalhe := c.detalhe
		if detalhe == "" {
			detalhe = a.t("card.working")
		}
		return extension.BeatingDot.New(extension.ColorProps{Color: corOcupada}), detalhe
	default:
		return extension.HollowDot.New(extension.ColorProps{Color: corOcupada}), a.t("card.starting")
	}
}

// contagem is the column's count, with the places held for cards sent back
// to an earlier stage: those hold the queue behind them.
func (a *app) contagem(e *esteira, i, n int) string {
	reservas := 0
	for _, c := range a.cartoes {
		if c.Projeto == e.Projeto && c.Volta == i+1 {
			reservas++
		}
	}
	if reservas == 0 {
		return strconv.Itoa(n)
	}
	return a.t("held", i18n.Args{"count": n, "held": reservas})
}

// voltaDoCard says, on a card sent back for a fix, which stage it returns to
// and what it is fixing.
func (a *app) voltaDoCard(c *cartao) extension.Node {
	e := a.esteiraDe(c.Projeto)
	if c.Volta == 0 || e == nil || c.Volta-1 >= len(e.Etapas) {
		return extension.Box.New(extension.BoxProps{Height: 0})
	}
	texto := a.t("goesBack", i18n.Args{"role": e.Etapas[c.Volta-1].Papel})
	if c.Ajuste != "" {
		texto += ": " + c.Ajuste
	}
	return extension.Box.New(extension.BoxProps{Direction: extension.DirectionRow, Gap: 6, Align: extension.AlignCenter},
		extension.Glyph.New(extension.GlyphProps{Name: "undo-2", Size: 12, Color: corAguardando}),
		extension.Box.New(extension.BoxProps{Grow: 1}, extension.Label.New(extension.LabelProps{Text: texto, Size: 12, Color: corAguardando, MaxLines: 2})))
}

// idDaFila is the demand's id under its title, with a bug's mark beside it.
func (a *app) idDaFila(it item) extension.Node {
	id := extension.Label.New(extension.LabelProps{Text: it.ID, Mono: true, Size: 11, Color: corApagada})
	if !it.Destaque {
		return id
	}
	return extension.Box.New(extension.BoxProps{Direction: extension.DirectionRow, Gap: 4, Align: extension.AlignCenter},
		extension.Glyph.New(extension.GlyphProps{Name: "bug", Size: 12, Color: corBug}), id)
}
