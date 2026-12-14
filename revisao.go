package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"github.com/lichdotdev/lich/extension"
	"github.com/lichdotdev/lich/extension/i18n"
)

// A stage that wants the person's approval before something leaves the
// machine ends with "revisar <file>" in the status file: the card waits with
// the draft, the person reads it here with its images, then approves it or
// asks for changes, and the stage's session goes on from there.
const (
	revisar           = "revisar"
	rascunhoPadrao    = ".esteira-evidencia.md"
	pastaImagens      = ".esteira-evidencia"
	onReviewOpen      = "review:"
	onReviewApprove   = extension.Handler("reviewApprove")
	onReviewAdjust    = extension.Handler("reviewAdjust")
	onReviewAdjustTxt = extension.Handler("reviewAdjustText")
	onReviewSend      = extension.Handler("reviewSend")
)

// arquivoRevisao is the draft a "revisar" status line names, or the default.
func arquivoRevisao(linha string) (string, bool) {
	resto, ok := strings.CutPrefix(linha, revisar)
	if !ok || (resto != "" && resto[0] != ' ') {
		return "", false
	}
	if arq := strings.TrimSpace(resto); arq != "" {
		return arq, true
	}
	return rascunhoPadrao, true
}

// abrirRevisao shows the card's draft with the images it references, looked
// up beside it and in the images folder.
func (a *app) abrirRevisao(c *cartao) {
	caminho := c.Revisao
	if !filepath.IsAbs(caminho) {
		caminho = filepath.Join(c.Path, caminho)
	}
	v := &visao{id: c.ID, revisao: c}
	a.aberto = v
	texto, err := os.ReadFile(caminho)
	if err != nil {
		v.erro = err.Error()
		return
	}
	dir := filepath.Dir(caminho)
	caminhos := map[string]string{}
	for _, m := range refImagem.FindAllStringSubmatch(string(texto), -1) {
		nome := m[1]
		for _, p := range []string{filepath.Join(dir, pastaImagens, nome), filepath.Join(dir, nome), filepath.Join(c.Path, pastaImagens, nome)} {
			if _, err := os.Stat(p); err == nil {
				caminhos[nome] = p
				break
			}
		}
	}
	v.card = &detalheCard{Titulo: a.t("review.title", i18n.Args{"file": filepath.Base(caminho)}), Descricao: string(texto)}
	v.figuras = lerFiguras(caminhos)
}

// onRevisao handles the review screen's events; it says whether e was one.
func (a *app) onRevisao(ctx context.Context, e extension.EventData) bool {
	h := string(e.Handler)
	switch {
	case strings.HasPrefix(h, onReviewOpen):
		if c := a.cartao(strings.TrimPrefix(h, onReviewOpen)); c != nil && c.Revisao != "" {
			a.abrirRevisao(c)
		}
		return true
	case a.aberto == nil || a.aberto.revisao == nil:
		return false
	}
	v, c := a.aberto, a.aberto.revisao
	switch e.Handler {
	case onReviewAdjust:
		v.ajustando = !v.ajustando
	case onReviewAdjustTxt:
		v.ajuste = e.Text
	case onReviewApprove:
		c.Aprovado = true
		a.responderRevisao(ctx, c, a.t("review.approved", i18n.Args{"file": c.Revisao, "done": concluido, "status": statusFile}))
	case onReviewSend:
		if strings.TrimSpace(v.ajuste) == "" {
			return true
		}
		a.responderRevisao(ctx, c, a.t("review.adjust", i18n.Args{"file": c.Revisao, "text": v.ajuste, "review": revisar, "status": statusFile}))
	default:
		return false
	}
	return true
}

// responderRevisao hands the person's answer to the stage's session and
// leaves the review: the card runs again.
func (a *app) responderRevisao(ctx context.Context, c *cartao, prompt string) {
	os.Remove(filepath.Join(c.Path, statusFile))
	if _, err := a.conn.SendToSession(ctx, extension.SendParams{Session: c.ExecutorID, Project: c.Projeto, Prompt: prompt, WaitSeconds: 1}); err != nil {
		a.aberto.erro = err.Error()
		return
	}
	c.Revisao, c.Aguardando, c.Motivo, c.ocupada = "", false, "", true
	a.aberto = nil
}

// acoesRevisao are the review screen's buttons, in place of the card's.
func (a *app) acoesRevisao(v *visao) []extension.Node {
	variante := extension.VariantOutline
	if v.ajustando {
		variante = extension.VariantSecondary
	}
	return []extension.Node{
		extension.Button.New(extension.ButtonProps{Text: a.t("review.askChanges"), Icon: "message-square", Variant: variante, Size: extension.SizeSM, OnPress: onReviewAdjust}),
		extension.Button.New(extension.ButtonProps{Text: a.t("review.approve"), Icon: "check", Size: extension.SizeSM, OnPress: onReviewApprove}),
	}
}

// pedidoAjuste is the box the person writes the changes in, above the draft.
func (a *app) pedidoAjuste(v *visao) extension.Node {
	return extension.Box.New(extension.BoxProps{Gap: 8},
		extension.Textarea.New(extension.TextareaProps{Value: v.ajuste, Placeholder: a.t("review.adjustHint"), MaxHeight: 160, OnChange: onReviewAdjustTxt}),
		extension.Box.New(extension.BoxProps{Direction: extension.DirectionRow},
			extension.Box.New(extension.BoxProps{Grow: 1}),
			extension.Button.New(extension.ButtonProps{Text: a.t("review.send"), Icon: "send", Size: extension.SizeSM, Disabled: strings.TrimSpace(v.ajuste) == "", OnPress: onReviewSend})),
		extension.Separator.New(extension.NoProps{}))
}
