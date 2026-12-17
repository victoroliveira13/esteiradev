package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/lichdotdev/lich/extension"
	"github.com/lichdotdev/lich/extension/i18n"
)

const onReviewPR = "reviewPR:"

const onHandleBlocked = "handleBlocked:"

// threadPR is an unresolved review thread of a card's pull request, or the
// body of a review that requested changes (Geral, with no file nor line).
type threadPR struct {
	Geral       bool
	ID          string
	Path        string
	Linha       int
	URL         string
	Comentarios []comentarioPR
}

type comentarioPR struct{ Autor, Texto string }

// consultaThreads reads a pull request's review threads.
const consultaThreads = `query($owner:String!,$repo:String!,$pr:Int!){repository(owner:$owner,name:$repo){pullRequest(number:$pr){reviewThreads(first:100){nodes{id isResolved path line originalLine comments(first:50){nodes{author{login} body url}}}}latestReviews(first:20){nodes{id state body url submittedAt author{login}}} commits(last:1){nodes{commit{committedDate}}}}}}`

func threadsAbertas(ctx context.Context, path, usuario string, pr int) ([]threadPR, error) {
	repo := gh(ctx, path, usuario, "repo", "view", "--json", "owner,name", "-q", `.owner.login + "/" + .name`)
	nome, err := repo.Output()
	if err != nil {
		return nil, err
	}
	dono, repositorio, _ := strings.Cut(strings.TrimSpace(string(nome)), "/")
	cmd := gh(ctx, path, usuario, "api", "graphql", "-f", "query="+consultaThreads,
		"-f", "owner="+dono, "-f", "repo="+repositorio, "-F", "pr="+strconv.Itoa(pr))
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	var r struct {
		Data struct {
			Repository struct {
				PullRequest struct {
					ReviewThreads struct {
						Nodes []struct {
							ID           string
							IsResolved   bool
							Path         string
							Line         *int
							OriginalLine *int
							Comments     struct {
								Nodes []struct {
									Author struct{ Login string }
									Body   string
									URL    string
								}
							}
						}
					}
					LatestReviews struct {
						Nodes []struct {
							ID, State, Body, URL string
							SubmittedAt          time.Time
							Author               struct{ Login string }
						}
					}
					Commits struct {
						Nodes []struct {
							Commit struct{ CommittedDate time.Time }
						}
					}
				}
			}
		}
	}
	if err := json.Unmarshal(out, &r); err != nil {
		return nil, err
	}
	var abertas []threadPR
	for _, n := range r.Data.Repository.PullRequest.ReviewThreads.Nodes {
		if n.IsResolved || len(n.Comments.Nodes) == 0 {
			continue
		}
		t := threadPR{ID: n.ID, Path: n.Path, URL: n.Comments.Nodes[0].URL}
		switch {
		case n.Line != nil:
			t.Linha = *n.Line
		case n.OriginalLine != nil:
			t.Linha = *n.OriginalLine
		}
		for _, c := range n.Comments.Nodes {
			t.Comentarios = append(t.Comentarios, comentarioPR{Autor: c.Author.Login, Texto: c.Body})
		}
		abertas = append(abertas, t)
	}
	// A reviewer's latest review asking for changes in its body, with no thread
	// for it, would leave the card with nothing to send.
	// GitHub keeps a review asking for changes standing until the reviewer
	// reviews again; a commit after it is the answer, and the card waits on
	// the reviewer, not on you.
	var ultimoCommit time.Time
	if n := r.Data.Repository.PullRequest.Commits.Nodes; len(n) > 0 {
		ultimoCommit = n[len(n)-1].Commit.CommittedDate
	}
	for _, rv := range r.Data.Repository.PullRequest.LatestReviews.Nodes {
		if rv.State == "CHANGES_REQUESTED" && strings.TrimSpace(rv.Body) != "" && !ultimoCommit.After(rv.SubmittedAt) {
			abertas = append(abertas, threadPR{Geral: true, ID: rv.ID, URL: rv.URL,
				Comentarios: []comentarioPR{{Autor: rv.Author.Login, Texto: rv.Body}}})
		}
	}
	return abertas, nil
}

// pedidoRevisao is the request lich's own "send the open threads" button types
// at a session, word for word, so the session handles it the same way.
func pedidoRevisao(pr int, branch string, threads []threadPR) string {
	// Lines after the first take the block's indent; blank ones stay blank.
	recuo := func(texto, prefixo string) string {
		linhas := strings.Split(texto, "\n")
		for i := 1; i < len(linhas); i++ {
			if linhas[i] != "" {
				linhas[i] = prefixo + linhas[i]
			}
		}
		return strings.Join(linhas, "\n")
	}
	var b strings.Builder
	fmt.Fprintf(&b, "<lich-notification version=\"1\" kind=\"request\" topic=\"review-thread\" pr=\"%d\" branch=\"%s\">\n", pr, branch)
	plural := "threads"
	if len(threads) == 1 {
		plural = "thread"
	}
	fmt.Fprintf(&b, "  <summary>Tratar %d %s de revisão</summary>\n", len(threads), plural)
	for _, t := range threads {
		if t.Geral {
			fmt.Fprintf(&b, "  <item review=\"%s\">%s</item>\n", t.ID, recuo(t.Comentarios[0].Texto, "  "))
			continue
		}
		fmt.Fprintf(&b, "  <item path=\"%s\" lines=\"%d\" id=\"%s\">%s</item>\n", t.Path, t.Linha, t.ID, recuo(t.Comentarios[0].Texto, "  "))
	}
	b.WriteString("  <prompt>")
	for i, t := range threads {
		if i > 0 {
			b.WriteString("\n\n  ")
		}
		if t.Geral {
			fmt.Fprintf(&b, "Revisão pedindo mudanças no pull request #%d (%s), sem thread: faça o que ela pede e faça commit, sem mark_thread_fixed.\n  %s\n", pr, branch, t.URL)
		} else {
			fmt.Fprintf(&b, "Thread de revisão no pull request #%d (%s), %s:%d:\n  Id da thread: %s\n  %s\n", pr, branch, t.Path, t.Linha, t.ID, t.URL)
		}
		for _, c := range t.Comentarios {
			fmt.Fprintf(&b, "\n  - @%s: %s", c.Autor, recuo(c.Texto, "    "))
		}
	}
	b.WriteString("\n\n  Passe por cada thread. A que pede uma mudança: faça, faça commit e chame mark_thread_fixed com o id dessa thread e o commit, e o lich resolve a thread e responde no GitHub quando esse commit chegar por push. A que faz uma pergunta ou levanta um ponto para discutir com o time: não mude nada por ela e traga para mim com a sua opinião. Nunca responda nem resolva uma thread no GitHub você mesmo.</prompt>\n")
	b.WriteString("  </lich-notification>")
	return b.String()
}

// tratarRevisao sends the card's open review threads to the stage the flow
// names for them, the developer's, on its own session, and brings the card
// back to the last stage for the push once the fixes are committed.
func (a *app) tratarRevisao(ctx context.Context, c *cartao) {
	e := a.esteiraDe(c.Projeto)
	if e == nil || len(c.threads) == 0 || c.pr == nil {
		return
	}
	destino := -1
	for i, et := range e.Etapas {
		if et.Papel == e.TratarRevisao {
			destino = i
		}
	}
	if destino < 0 {
		c.Aguardando, c.Motivo = true, a.t("reviewPR.noStage", i18n.Args{"role": e.TratarRevisao})
		return
	}
	c.Pedido = pedidoRevisao(c.pr.Number, c.pr.Head, c.threads) + "\n\n" +
		a.t("reviewPR.after", i18n.Args{"done": concluido, "file": statusFile, "role": e.Etapas[len(e.Etapas)-1].Papel})
	origem := c.Etapa
	c.Volta = len(e.Etapas)
	a.entrar(ctx, c, destino)
	a.liberar(ctx, c.Projeto, origem)
}

// tratarBloqueio takes a concluded card the source blocked back to the role
// that handles reviews, told to read why at the source; from there it goes
// through the stages after it again.
func (a *app) tratarBloqueio(ctx context.Context, c *cartao) {
	e := a.esteiraDe(c.Projeto)
	if e == nil || !c.bloqueado {
		return
	}
	destino := -1
	for i, et := range e.Etapas {
		if et.Papel == e.TratarRevisao {
			destino = i
		}
	}
	if destino < 0 {
		c.Aguardando, c.Motivo = true, a.t("reviewPR.noStage", i18n.Args{"role": e.TratarRevisao})
		return
	}
	c.Pedido = a.t("blocked.request", i18n.Args{"id": c.ID, "source": e.Origem, "done": concluido, "file": statusFile})
	origem := c.Etapa
	a.entrar(ctx, c, destino)
	a.liberar(ctx, c.Projeto, origem)
}

// prDaWorktree is the open pull request of the worktree's branch, nil when it
// has none.
func prDaWorktree(ctx context.Context, path, usuario string) (*extension.PullRequest, error) {
	cmd := gh(ctx, path, usuario, "pr", "view", "--json", "number,url,title,headRefName,baseRefName,state")
	var erro strings.Builder
	cmd.Stderr = &erro
	out, err := cmd.Output()
	if err != nil {
		if strings.Contains(erro.String(), "no pull requests found") {
			return nil, nil
		}
		return nil, fmt.Errorf("%v: %s", err, strings.TrimSpace(erro.String()))
	}
	var pr struct {
		Number                                      int
		URL, Title, HeadRefName, BaseRefName, State string
	}
	if err := json.Unmarshal(out, &pr); err != nil {
		return nil, err
	}
	if pr.State != "OPEN" {
		return nil, nil
	}
	return &extension.PullRequest{Number: pr.Number, URL: pr.URL, Title: pr.Title, Head: pr.HeadRefName, Base: pr.BaseRefName}, nil
}

// tokens caches each GitHub account's token for the gh calls, which run in
// parallel.
var (
	tokens   = map[string]string{}
	tokensMu sync.Mutex
)

// gh runs gh in dir as the flow's GitHub account. lich's environment may carry
// no token, and gh then falls back to the keyring's active account, which may
// be another one: lich itself asks for the repo's account the same way.
func gh(ctx context.Context, dir, usuario string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "gh", args...)
	cmd.Dir = dir
	if usuario == "" {
		return cmd
	}
	tokensMu.Lock()
	defer tokensMu.Unlock()
	token, ok := tokens[usuario]
	if !ok {
		out, err := exec.CommandContext(ctx, "gh", "auth", "token", "--hostname", "github.com", "--user", usuario).Output()
		if err != nil {
			log.Printf("gh auth token %s: %v", usuario, err)
			return cmd
		}
		token = strings.TrimSpace(string(out))
		tokens[usuario] = token
	}
	cmd.Env = append(os.Environ(), "GH_TOKEN="+token)
	return cmd
}
