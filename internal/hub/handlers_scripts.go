package hub

import (
	"context"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/piqab/nkt/internal/auth"
	"github.com/piqab/nkt/internal/jobs"
	"github.com/piqab/nkt/internal/msgs"
	"github.com/piqab/nkt/internal/script"
	"github.com/piqab/nkt/internal/store"
)

// Сценарии хаба: хранение, история, разбор и проверка. Выполнение — в
// scriptrun.go.

const maxScriptBytes = 256 << 10

var scriptColorRe = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

type scriptRequest struct {
	Name    string `json:"name"`
	Content string `json:"content"`
	Note    string `json:"note"`
	Color   string `json:"color"`
	// Origin — «ai» для черновика из ответа модели (только при создании).
	Origin string `json:"origin"`
}

func (s *Server) scriptByIDParam(r *http.Request) (store.Script, error) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		return store.Script{}, store.ErrNotFound
	}
	return s.db.ScriptByID(r.Context(), id)
}

func cleanScriptRequest(req scriptRequest) (scriptRequest, error) {
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		return req, msgs.Errorf("script.nameRequired")
	}
	if len(req.Content) > maxScriptBytes {
		return req, msgs.Errorf("script.tooBig", maxScriptBytes>>10)
	}
	if req.Origin != "" && req.Origin != "ai" {
		req.Origin = ""
	}
	req.Color = strings.ToLower(strings.TrimSpace(req.Color))
	if req.Color != "" && !scriptColorRe.MatchString(req.Color) {
		return req, msgs.Errorf("api.profileBadColor", req.Color)
	}
	return req, nil
}

func (s *Server) handleScriptList(w http.ResponseWriter, r *http.Request) {
	list, err := s.db.ListScripts(r.Context())
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"scripts": list})
}

func (s *Server) handleScriptGet(w http.ResponseWriter, r *http.Request) {
	sc, err := s.scriptByIDParam(r)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, sc)
}

func (s *Server) handleScriptExport(w http.ResponseWriter, r *http.Request) {
	sc, err := s.scriptByIDParam(r)
	if err != nil {
		fail(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	// Имя файла — латиницей (кириллица транслитом): заголовок без
	// не-ASCII и без кавычек, слэшей и переводов строк.
	w.Header().Set("Content-Disposition", `attachment; filename="`+asciiFileName(sc.Name, "script")+`.nkt"`)
	_, _ = w.Write([]byte(sc.Content))
}

func (s *Server) handleScriptCreate(w http.ResponseWriter, r *http.Request) {
	var req scriptRequest
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, r, http.StatusBadRequest, err)
		return
	}
	req, err := cleanScriptRequest(req)
	if err != nil {
		writeErr(w, r, http.StatusBadRequest, err)
		return
	}
	user := auth.Username(r.Context())
	id, err := s.db.CreateScript(r.Context(), store.Script{Name: req.Name, Color: req.Color, Origin: req.Origin, Content: req.Content, Note: req.Note, Author: user})
	if err != nil {
		writeErr(w, r, http.StatusInternalServerError, err)
		return
	}
	s.db.Audit(r.Context(), user, "script.create", req.Name, "ok", nil)
	writeJSON(w, http.StatusOK, map[string]any{"id": id})
}

func (s *Server) handleScriptUpdate(w http.ResponseWriter, r *http.Request) {
	existing, err := s.scriptByIDParam(r)
	if err != nil {
		fail(w, r, err)
		return
	}
	var req scriptRequest
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, r, http.StatusBadRequest, err)
		return
	}
	req, err = cleanScriptRequest(req)
	if err != nil {
		writeErr(w, r, http.StatusBadRequest, err)
		return
	}
	user := auth.Username(r.Context())
	if err := s.db.UpdateScript(r.Context(), store.Script{ID: existing.ID, Name: req.Name, Color: req.Color, Content: req.Content, Note: req.Note, Author: user}); err != nil {
		fail(w, r, err)
		return
	}
	s.db.Audit(r.Context(), user, "script.update", req.Name, "ok", req.Note)
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleScriptDelete(w http.ResponseWriter, r *http.Request) {
	sc, err := s.scriptByIDParam(r)
	if err != nil {
		fail(w, r, err)
		return
	}
	if err := s.db.DeleteScript(r.Context(), sc.ID); err != nil {
		fail(w, r, err)
		return
	}
	s.db.Audit(r.Context(), auth.Username(r.Context()), "script.delete", sc.Name, "ok", nil)
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleScriptVersions(w http.ResponseWriter, r *http.Request) {
	sc, err := s.scriptByIDParam(r)
	if err != nil {
		fail(w, r, err)
		return
	}
	list, err := s.db.ScriptVersions(r.Context(), sc.ID, 50)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"versions": list})
}

func (s *Server) handleScriptVersion(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "version"), 10, 64)
	if err != nil {
		fail(w, r, store.ErrNotFound)
		return
	}
	v, err := s.db.ScriptVersion(r.Context(), id)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

// scriptIssueJSON — ошибка разбора на языке запроса.
type scriptIssueJSON struct {
	Line  int    `json:"line"`
	Error string `json:"error"`
}

func issuesJSON(lang msgs.Lang, issues []script.Issue) []scriptIssueJSON {
	out := make([]scriptIssueJSON, 0, len(issues))
	for _, i := range issues {
		out = append(out, scriptIssueJSON{Line: i.Line, Error: msgs.Localize(lang, i.Err)})
	}
	return out
}

// refsNow — что известно хабу для проверки ссылок сценария.
func (s *Server) refsNow(r *http.Request) script.Refs { return s.refsNowCtx(r.Context()) }

// refsNowCtx — имена хостов, групп и профилей для проверки сценария.
func (s *Server) refsNowCtx(ctx context.Context) script.Refs {
	refs := script.Refs{Hosts: map[string]bool{}, Groups: map[string]bool{}, Profiles: map[string]bool{}, Pipelines: map[string]bool{}}
	refs.PipelineStacks = map[string]string{}
	if list, err := s.db.ListPipelines(ctx); err == nil {
		for _, p := range list {
			refs.Pipelines[p.Name] = true
			if d := s.loadDeployed(ctx, p.ID); d != nil {
				for _, h := range d.Hosts {
					refs.PipelineStacks[h.Name+"|"+d.Project] = p.Name
				}
			}
		}
	}
	if hosts, err := s.db.ListAllHosts(ctx); err == nil {
		for _, h := range hosts {
			refs.Hosts[h.Name] = true
		}
	}
	if groups, err := s.hub.HostGroups(ctx); err == nil {
		for _, g := range groups {
			refs.Groups[g] = true
		}
	}
	if profiles, err := s.db.ListProfiles(ctx); err == nil {
		for _, p := range profiles {
			refs.Profiles[p.Name] = true
		}
	}
	refs.Plugins = map[string]bool{}
	for _, p := range s.plugins(ctx) {
		refs.Plugins[p.Name] = true
	}
	return refs
}

// handleScriptCheck разбирает текст и сверяет ссылки — ничего не
// выполняя. Отдаёт план (шаги), ошибки и список хостов, чей пароль
// спросят при запуске.
func (s *Server) handleScriptCheck(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Content string `json:"content"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, r, http.StatusBadRequest, err)
		return
	}
	lang := msgs.FromContext(r.Context())
	sc, issues := script.Parse(req.Content, nil)
	var warnings []script.Issue
	if len(issues) == 0 {
		refs := s.refsNow(r)
		issues = s.checkScript(r.Context(), sc, refs)
		warnings = script.Warnings(sc, refs)
	}
	steps := sc.Steps
	if steps == nil {
		steps = []script.Step{}
	}
	asks := sc.Asks
	if asks == nil {
		asks = []script.Ask{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"steps":  steps,
		"issues": issuesJSON(lang, issues),
		// Не мешают сохранить и выполнить: подсказка, как лучше.
		"warnings": issuesJSON(lang, warnings),
		"asks":     asks,
		"hosts":    orEmpty(sc.Hosts),
		"groups":   orEmpty(sc.Groups),
	})
}

func orEmpty(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// handleScriptHelp — справка по командам на языке запроса: та же
// таблица, из которой работает разбор.
func (s *Server) handleScriptHelp(w http.ResponseWriter, r *http.Request) {
	lang := msgs.FromContext(r.Context())
	type argJSON struct {
		Name     string `json:"name"`
		Required bool   `json:"required"`
		Desc     string `json:"desc"`
	}
	type cmdJSON struct {
		Kind    string    `json:"kind"`
		Syntax  string    `json:"syntax"`
		Summary string    `json:"summary"`
		Args    []argJSON `json:"args"`
		Example string    `json:"example"`
		Block   bool      `json:"block,omitempty"`
		OnHost  bool      `json:"on_host,omitempty"`
	}
	en := lang == msgs.EN
	out := make([]cmdJSON, 0, len(script.Commands))
	for _, c := range script.Commands {
		cj := cmdJSON{Kind: string(c.Kind), Syntax: script.Localize(c.Syntax, en), Summary: msgs.T(lang, c.Summary), Example: script.Localize(c.Example, en), Block: c.Block, OnHost: c.OnHost, Args: []argJSON{}}
		for _, a := range c.Args {
			cj.Args = append(cj.Args, argJSON{Name: script.Localize(a.Name, en), Required: a.Required, Desc: msgs.T(lang, a.Desc)})
		}
		out = append(out, cj)
	}
	type exampleJSON struct {
		Title   string `json:"title"`
		Summary string `json:"summary"`
		Content string `json:"content"`
	}
	examples := make([]exampleJSON, 0, len(script.Examples))
	for _, e := range script.Examples {
		examples = append(examples, exampleJSON{Title: msgs.T(lang, e.Title), Summary: msgs.T(lang, e.Summary), Content: script.Localize(e.Content, en)})
	}
	rules := []string{}
	for _, k := range []string{"script.doc.rule.line", "script.doc.rule.comment", "script.doc.rule.quote", "script.doc.rule.var", "script.doc.rule.block", "script.doc.rule.hosts", "script.doc.rule.secrets", "script.doc.rule.multi", "script.doc.rule.run", "script.doc.rule.dry", "script.doc.rule.noShell", "script.doc.rule.noRollback"} {
		rules = append(rules, msgs.T(lang, k))
	}
	writeJSON(w, http.StatusOK, map[string]any{"commands": out, "intro": msgs.T(lang, "script.doc.intro"), "rules": rules, "examples": examples})
}

// handleScriptRun запускает сценарий заданием: текст берётся сохранённый,
// перед запуском разбирается и сверяется ещё раз, пароли «password ask»
// кладутся исполнителю в память по билету.
func (s *Server) handleScriptRun(w http.ResponseWriter, r *http.Request) {
	sc, err := s.scriptByIDParam(r)
	if err != nil {
		fail(w, r, err)
		return
	}
	if s.jobs == nil {
		writeError(w, http.StatusServiceUnavailable, msgs.Tc(r.Context(), "api.backgroundJobsAreUnavailable"))
		return
	}
	var req struct {
		// Values — ответы на вопросы запуска по ключам script.Ask.
		Values map[string]string `json:"values"`
		DryRun bool              `json:"dry_run"`
		// DryFirst — сухой прогон, затем сразу выполнение одним заданием.
		DryFirst bool `json:"dry_first"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, r, http.StatusBadRequest, err)
		return
	}
	parsed, issues := script.Parse(sc.Content, req.Values)
	if len(issues) == 0 {
		issues = s.checkScript(r.Context(), parsed, s.refsNow(r))
	}
	lang := msgs.FromContext(r.Context())
	if len(issues) > 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error":  msgs.T(lang, "hub.scriptParseFailed", issues[0].Line, msgs.Localize(lang, issues[0].Err)),
			"issues": issuesJSON(lang, issues),
		})
		return
	}
	// Токену с пределом по хостам — только сценарий целиком на его хостах.
	if err := s.scriptScopeError(r.Context(), parsed); err != nil {
		writeErr(w, r, http.StatusForbidden, err)
		return
	}
	for _, a := range parsed.Asks {
		if strings.TrimSpace(req.Values[a.Key]) == "" {
			// Label, а не Prompt: у «param ИМЯ "" secret» подсказка пустая,
			// и отказ «вопрос «» не заполнен» человек не прочтёт.
			writeError(w, http.StatusBadRequest, msgs.T(lang, "hub.scriptPasswordMissing", a.Label()))
			return
		}
	}
	// Generated secrets ("set NAME generate:KIND"): persist the freshly
	// created values into the ticket so a resume re-parses with the same
	// secret; reveal them once in the response of a real run. Values the
	// caller supplied itself (MCP run_script) are not revealed back.
	if req.Values == nil {
		req.Values = map[string]string{}
	}
	var generated []map[string]string
	for _, g := range parsed.Gens {
		if strings.TrimSpace(req.Values["var:"+g.Name]) != "" {
			continue
		}
		req.Values["var:"+g.Name] = parsed.Vars[g.Name]
		if !req.DryRun {
			generated = append(generated, map[string]string{"name": g.Name, "value": parsed.Vars[g.Name]})
		}
	}
	ticket := s.ScriptRunner().keep(req.Values)
	title := msgs.Tc(r.Context(), "hub.scriptRunTitle", sc.Name)
	steps := len(parsed.Steps)
	switch {
	case req.DryRun:
		title = msgs.Tc(r.Context(), "hub.scriptDryRunTitle", sc.Name)
	case req.DryFirst:
		title = msgs.Tc(r.Context(), "hub.scriptDryFirstTitle", sc.Name)
		steps *= 2
	}
	user := auth.Username(r.Context())
	id, err := s.jobs.Start(r.Context(), jobs.Spec{
		Kind:  KindScriptRun,
		Title: title,
		// Ключ очереди — сам сценарий: два запуска одного разом мешали
		// бы друг другу, разные идут параллельно.
		Queue:  "script:" + strconv.FormatInt(sc.ID, 10),
		Author: user,
		Steps:  steps,
		Params: ScriptRunParams{ScriptID: sc.ID, Name: sc.Name, Content: sc.Content, Ticket: ticket, DryRun: req.DryRun, DryFirst: req.DryFirst && !req.DryRun},
	})
	if err != nil {
		s.ScriptRunner().forget(ticket)
		writeErr(w, r, http.StatusInternalServerError, err)
		return
	}
	s.db.Audit(r.Context(), user, "script.run", sc.Name, "ok", map[string]any{"job_id": id, "dry_run": req.DryRun, "dry_first": req.DryFirst})
	writeJSON(w, http.StatusOK, map[string]any{"job_id": id, "generated": generated})
}
