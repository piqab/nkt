package script

import (
	"gopkg.in/yaml.v3"
	"net"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/piqab/nkt/internal/deploy"
	"github.com/piqab/nkt/internal/msgs"
)

// Step — одна команда сценария после разбора.
type Step struct {
	Line int  `json:"line"`
	Kind Kind `json:"kind"`
	// Host — хост, к которому относится шаг: у «on …» и «host …» — его
	// имя; у «install» — первый из списка (остальные в Hosts).
	Host  string   `json:"host,omitempty"`
	Hosts []string `json:"hosts,omitempty"`
	// Name — имя того, что заводится или над чем действие: группа,
	// служба, машина, профиль.
	Name string `json:"name,omitempty"`
	// Action — подкоманда: install/remove, start/stop, allow/deny, up/down.
	Action string `json:"action,omitempty"`
	// Args — именованные параметры команды («image», «cpu», «from»…).
	Args map[string]string `json:"args,omitempty"`
	// List — список без имён: пакеты.
	List []string `json:"list,omitempty"`
	// Block — содержимое блока до «end» (compose-файл, текст файла).
	Block string `json:"block,omitempty"`
	// Targets — цели маршрута fly.route: «ХОСТ|ВИД|ИМЯ|ПОРТ».
	Targets []string `json:"targets,omitempty"`
	// Text — исходная строка, как её показывать в плане.
	Text string `json:"text"`
}

// Issue — ошибка разбора или проверки с номером строки.
type Issue struct {
	Line int
	Err  error
}

// Ask — что спросить при запуске: пароль хоста, параметр, секрет,
// токен. Key — по нему значение возвращается исполнителю. Secret и
// Host — как отвечать: поле пароля или автоподстановка хостов. Ими
// ведает «param» (см. parseDecl); прочие вопросы задают их сами,
// потому что секрет они и есть.
type Ask struct {
	Key    string `json:"key"`
	Prompt string `json:"prompt"`
	Secret bool   `json:"secret"`
	Host   bool   `json:"host"`
}

// Label — как назвать вопрос там, где без имени фраза повисает: в отказе
// «не заполнен вопрос …» и в списке «что будет спрошено». Пустая подсказка
// («param ИМЯ "" secret») оставляет пустым поле — это автор сценария так
// написал, — но не пустым отказ.
func (a Ask) Label() string {
	if a.Prompt != "" {
		return a.Prompt
	}
	if i := strings.Index(a.Key, ":"); i >= 0 {
		return a.Key[i+1:]
	}
	return a.Key
}

// Script — разобранный сценарий.
type Script struct {
	Steps []Step
	// Vars — «set ИМЯ значение» в порядке появления.
	Vars map[string]string
	// Asks — что спрашивается при запуске: «password ask» у хоста
	// (host:ИМЯ), «param» (param:ИМЯ, флагами «secret»/«host»),
	// «set ИМЯ ask» (var:ИМЯ, секрет), «token ask» у git (token:URL).
	Asks []Ask
	// Gens — "set NAME generate:KIND" declarations: the hub creates the
	// value at parse time; a re-parse of a run takes it from values so
	// resume and dry-first see the same secret.
	Gens []GenDecl
	// Hosts — хосты, заведённые сценарием (по имени); Groups — группы;
	// Pipelines — конвейеры, которые сценарий сохраняет.
	Hosts     []string
	Groups    []string
	Pipelines []string
	// Unresolved — значения параметров ещё не известны (проверка без
	// запуска): вместо них заглушка, и имена из параметров сверяются
	// только при запуске.
	Unresolved bool
}

// GenDecl — a "set NAME generate:KIND" declaration.
type GenDecl struct {
	Name string
	Kind string
}

// Placeholder — имя из незаполненного параметра: проверить его нельзя.
func (sc Script) Placeholder(name string) bool { return sc.Unresolved && name == paramPlaceholder }

// AskKeys — ключи вопросов.
func (sc Script) AskKeys() []string {
	out := make([]string, 0, len(sc.Asks))
	for _, a := range sc.Asks {
		out = append(out, a.Key)
	}
	return out
}

// onCommands — команды, которые пишутся после «on ХОСТ…»: по ним
// разбор понимает, где кончается список хостов.
var onCommands = map[string]bool{
	"packages": true, "service": true, "firewall": true, "docker": true, "vm": true,
	"apply": true, "file": true, "user": true, "system": true, "cert": true, "git": true, "k8s": true,
	"run": true,
}

var k8sNodesRe = regexp.MustCompile(`^(single|[13]\+\d{1,2})$`)

// k8sAddonRe — дополнение кластера и, через «=», версия его чарта.
var k8sAddonRe = regexp.MustCompile(`^longhorn(=[0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3})?$`)

var k8sVersionRe = regexp.MustCompile(`^\d+\.\d+$`)

// paramPlaceholder — чем подставляется параметр без значения при
// проверке: разбор должен пройти, значение появится при запуске.
const paramPlaceholder = "1"

var (
	nameRe    = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)
	varNameRe = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]{0,63}$`)
	varRe     = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)\}`)
	pkgRe     = regexp.MustCompile(`^[a-z0-9][a-z0-9+.-]*$`)
	portRe    = regexp.MustCompile(`^([0-9]{1,5})(?:/(tcp|udp))?$`)
	pathRe    = regexp.MustCompile(`^/[^\x00]*$`)
)

// Parse разбирает текст сценария. Ошибки собираются все разом — с
// номерами строк, чтобы редактор показал их списком, а не по одной.
//
// values — ответы на вопросы запуска (см. Ask): значения параметров и
// «set … ask» подставляются в ${…}; при проверке их нет, и параметр
// заменяется заглушкой, чтобы разбор прошёл.
func Parse(text string, values map[string]string) (Script, []Issue) {
	sc := Script{Vars: map[string]string{}}
	var issues []Issue
	fail := func(line int, key string, args ...any) {
		issues = append(issues, Issue{Line: line, Err: msgs.Errorf(key, args...)})
	}
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	for i := 0; i < len(lines); i++ {
		lineNo := i + 1
		raw := lines[i]
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if line == "end" {
			fail(lineNo, "script.endWithoutBlock")
			continue
		}
		// «param» и «set … ask» объявляют переменную, значение которой
		// приходит при запуске; разбираются до подстановки.
		if decl, ok, err := parseDecl(line, &sc, values); err != nil {
			issues = append(issues, Issue{Line: lineNo, Err: err})
			continue
		} else if ok {
			_ = decl
			continue
		}
		expanded, err := expandVars(line, sc.Vars)
		if err != nil {
			issues = append(issues, Issue{Line: lineNo, Err: err})
			continue
		}
		toks, err := tokenize(expanded)
		if err != nil {
			issues = append(issues, Issue{Line: lineNo, Err: err})
			continue
		}
		step, err := parseStep(toks, &sc)
		if err != nil {
			issues = append(issues, Issue{Line: lineNo, Err: err})
			continue
		}
		step.Line = lineNo
		step.Text = line
		if doc := docByKind(step.Kind); doc != nil && doc.Block && blockFollows(step, lines, i) {
			// Блок: строки как есть до «end» в начале строки. Отступы
			// сохраняются — это может быть YAML.
			var block []string
			closed := false
			for i++; i < len(lines); i++ {
				if strings.TrimRight(lines[i], " \t") == "end" {
					closed = true
					break
				}
				block = append(block, lines[i])
			}
			if !closed {
				fail(step.Line, "script.blockNotClosed", line)
			}
			step.Block = expandKnown(strings.Join(block, "\n"), sc.Vars)
			if len(block) > 0 {
				step.Block += "\n"
			}
			checkBlock(step, block, lineNo, fail)
		}
		if step.Kind == KindSet {
			sc.Vars[step.Name] = step.Args["value"]
			continue
		}
		if step.Kind == KindHost && step.Args["auth"] == "password-ask" {
			sc.Asks = append(sc.Asks, Ask{Key: "host:" + step.Name, Prompt: step.Name, Secret: true})
		}
		if step.Kind == KindGitClone && step.Args["token"] == "ask" {
			sc.Asks = append(sc.Asks, Ask{Key: "token:" + step.Args["url"], Prompt: step.Args["url"], Secret: true})
		}
		sc.Steps = append(sc.Steps, step)
	}
	return sc, issues
}

// paramFlag — флаг «param ИМЯ "подсказка" ФЛАГ»: что флаг меняет в
// вопросе. Новые флаги («ip», «multiline») добавляются в этот список —
// допустимые слова в отказе перечисляются отсюда же, поэтому текст
// отказа и разбор не разъедутся.
type paramFlag struct {
	name  string
	apply func(*Ask)
}

var paramFlags = []paramFlag{
	{"secret", func(a *Ask) { a.Secret = true }},
	{"host", func(a *Ask) { a.Host = true }},
}

// paramFlagNames — «secret, host» для отказа.
func paramFlagNames() string {
	names := make([]string, 0, len(paramFlags))
	for _, f := range paramFlags {
		names = append(names, f.name)
	}
	return strings.Join(names, ", ")
}

// findParamFlag — флаг по имени, nil, если слова нет в списке.
func findParamFlag(word string) *paramFlag {
	for i := range paramFlags {
		if paramFlags[i].name == word {
			return &paramFlags[i]
		}
	}
	return nil
}

// parseDecl разбирает «param ИМЯ "подсказка" [флаг]» и «set ИМЯ ask»:
// значение берётся из values или заменяется заглушкой; вопрос
// запоминается. Подсказка «param» обязательна и всегда в кавычках —
// иначе голое «secret» нельзя отличить от текста подсказки, а флаг
// отличается ровно тем, что кавычек у него нет.
func parseDecl(line string, sc *Script, values map[string]string) (bool, bool, error) {
	toks, err := tokenizeMarked(line)
	if err != nil || len(toks) < 2 {
		return false, false, nil
	}
	switch {
	case toks[0].val == "param":
		if !varNameRe.MatchString(toks[1].val) {
			return false, false, msgs.Errorf("script.badParam")
		}
		// Sequential guards: every index is provably in bounds before it
		// is touched (CodeQL go/index-out-of-bounds reads compound
		// short-circuit guards poorly).
		if len(toks) < 3 {
			return false, false, msgs.Errorf("script.paramNoPrompt")
		}
		if !toks[2].quoted {
			return false, false, msgs.Errorf("script.paramNoPrompt")
		}
		ask := Ask{Key: "param:" + toks[1].val, Prompt: toks[2].val}
		if len(toks) > 3 {
			if toks[3].quoted {
				return false, false, msgs.Errorf("script.paramFlagQuoted", paramFlagNames())
			}
			f := findParamFlag(toks[3].val)
			if f == nil {
				return false, false, msgs.Errorf("script.paramBadFlag", toks[3].val, paramFlagNames())
			}
			if len(toks) > 4 {
				return false, false, msgs.Errorf("script.paramFlagExtra", paramFlagNames())
			}
			f.apply(&ask)
		}
		sc.Asks = append(sc.Asks, ask)
		name := toks[1].val
		if v, ok := values["param:"+name]; ok {
			sc.Vars[name] = v
		} else {
			sc.Vars[name] = paramPlaceholder
			sc.Unresolved = true
		}
		return true, true, nil
	case toks[0].val == "set":
		// Anything but three tokens is a literal set for the step parser.
		if len(toks) != 3 {
			return false, false, nil
		}
		if toks[2].val == "ask" {
			if !varNameRe.MatchString(toks[1].val) {
				return false, false, msgs.Errorf("script.badSet")
			}
			sc.Asks = append(sc.Asks, Ask{Key: "var:" + toks[1].val, Prompt: toks[1].val, Secret: true})
			if v, ok := values["var:"+toks[1].val]; ok {
				sc.Vars[toks[1].val] = v
			} else {
				sc.Vars[toks[1].val] = paramPlaceholder
				sc.Unresolved = true
			}
			return true, true, nil
		}
		// "set NAME generate:KIND" — the hub creates the value, not the
		// operator. Quoted and multi-word values stay literals (the old
		// step branch); an unknown kind is an explicit refusal.
		if !toks[2].quoted && strings.HasPrefix(toks[2].val, "generate:") {
			if !varNameRe.MatchString(toks[1].val) {
				return false, false, msgs.Errorf("script.badSet")
			}
			kind := strings.TrimPrefix(toks[2].val, "generate:")
			if _, ok := deploy.EnvGenKinds[kind]; !ok {
				return false, false, msgs.Errorf("script.setGenKind", toks[1].val, kind)
			}
			name := toks[1].val
			sc.Gens = append(sc.Gens, GenDecl{Name: name, Kind: kind})
			if v, ok := values["var:"+name]; ok {
				sc.Vars[name] = v
			} else {
				sc.Vars[name] = deploy.GenerateEnvValue(kind)
			}
			return true, true, nil
		}
		return false, false, nil
	}
	return false, false, nil
}

// expandVars подставляет ${ИМЯ}; неизвестная переменная — ошибка, а не
// пустота: пустой адрес хоста молча не пройдёт.
func expandVars(line string, vars map[string]string) (string, error) {
	var missing string
	out := varRe.ReplaceAllStringFunc(line, func(m string) string {
		name := varRe.FindStringSubmatch(m)[1]
		v, ok := vars[name]
		if !ok && missing == "" {
			missing = name
		}
		return v
	})
	if missing != "" {
		return "", msgs.Errorf("script.unknownVar", missing)
	}
	return out, nil
}

// token — слово строки; quoted — было ли оно в кавычках. Признак
// кавычек теряет смысл для большинства команд, но «param» по нему
// отличает подсказку (обязательно «…» ) от флага (обязательно без них).
type token struct {
	val    string
	quoted bool
}

// tokenize делит строку на слова; "…" — одно слово, внутри допустимо \".
func tokenize(line string) ([]string, error) {
	marked, err := tokenizeMarked(line)
	if err != nil {
		return nil, err
	}
	out := make([]string, len(marked))
	for i, t := range marked {
		out[i] = t.val
	}
	return out, nil
}

// tokenizeMarked — то же, но с признаком кавычек у каждого слова.
func tokenizeMarked(line string) ([]token, error) {
	var toks []token
	var cur strings.Builder
	inQuote, quoted, hasTok := false, false, false
	for i := 0; i < len(line); i++ {
		c := line[i]
		switch {
		case inQuote && c == '\\' && i+1 < len(line) && line[i+1] == '"':
			cur.WriteByte('"')
			i++
		case c == '"':
			inQuote = !inQuote
			quoted = true
			hasTok = true
		case !inQuote && (c == ' ' || c == '\t'):
			if hasTok {
				toks = append(toks, token{val: cur.String(), quoted: quoted})
				cur.Reset()
				hasTok, quoted = false, false
			}
		case !inQuote && c == '#' && !hasTok && (i+1 == len(line) || line[i+1] == ' ' || line[i+1] == '\t'):
			// Комментарий в конце строки: «# …» отдельным словом. Просто
			// «#» внутри слова — это цвет (#5aa66f), а не комментарий.
			i = len(line)
		default:
			cur.WriteByte(c)
			hasTok = true
		}
	}
	if inQuote {
		return nil, msgs.Errorf("script.unclosedQuote")
	}
	if hasTok {
		toks = append(toks, token{val: cur.String(), quoted: quoted})
	}
	return toks, nil
}

// kv собирает «ключ значение» пары из хвоста токенов по списку известных
// ключей; флаги (без значения) перечисляются отдельно.
func kv(toks []string, keys []string, flags []string) (map[string]string, error) {
	out := map[string]string{}
	for i := 0; i < len(toks); i++ {
		t := toks[i]
		isFlag := false
		for _, f := range flags {
			if t == f {
				out[f] = "true"
				isFlag = true
				break
			}
		}
		if isFlag {
			continue
		}
		known := false
		for _, k := range keys {
			if t == k {
				known = true
				break
			}
		}
		if !known {
			return nil, msgs.Errorf("script.unexpectedWord", t)
		}
		if i+1 >= len(toks) {
			return nil, msgs.Errorf("script.missingValue", t)
		}
		if _, dup := out[t]; dup {
			return nil, msgs.Errorf("script.duplicateArg", t)
		}
		out[t] = toks[i+1]
		i++
	}
	return out, nil
}

func parseStep(toks []string, sc *Script) (Step, error) {
	if step, ok, err := parsePlugin(toks); ok {
		return step, err
	}
	switch toks[0] {
	case "set":
		if len(toks) < 3 || !varNameRe.MatchString(toks[1]) {
			return Step{}, msgs.Errorf("script.badSet")
		}
		return Step{Kind: KindSet, Name: toks[1], Args: map[string]string{"value": strings.Join(toks[2:], " ")}}, nil
	case "group":
		if len(toks) < 2 || !nameRe.MatchString(toks[1]) {
			return Step{}, msgs.Errorf("script.badName", "group")
		}
		args, err := kv(toks[2:], []string{"profile"}, nil)
		if err != nil {
			return Step{}, err
		}
		sc.Groups = append(sc.Groups, toks[1])
		return Step{Kind: KindGroup, Name: toks[1], Args: args}, nil
	case "host":
		if len(toks) < 3 || !nameRe.MatchString(toks[1]) {
			return Step{}, msgs.Errorf("script.badName", "host")
		}
		addr, port, err := splitAddr(toks[2])
		if err != nil {
			return Step{}, err
		}
		args, err := kv(toks[3:], []string{"user", "password", "key", "group"}, nil)
		if err != nil {
			return Step{}, err
		}
		if args["user"] == "" {
			return Step{}, msgs.Errorf("script.hostNeedsUser")
		}
		switch {
		case args["password"] == "ask":
			args["auth"] = "password-ask"
		case args["password"] != "":
			args["auth"] = "password"
		case args["key"] == "hub":
			args["auth"] = "key-hub"
		case args["key"] != "":
			return Step{}, msgs.Errorf("script.keyOnlyHub")
		default:
			return Step{}, msgs.Errorf("script.hostNeedsAuth")
		}
		args["addr"], args["port"] = addr, port
		sc.Hosts = append(sc.Hosts, toks[1])
		return Step{Kind: KindHost, Host: toks[1], Name: toks[1], Args: args}, nil
	case "install":
		if len(toks) < 2 {
			return Step{}, msgs.Errorf("script.installNeedsHost")
		}
		for _, h := range toks[1:] {
			if !nameRe.MatchString(h) {
				return Step{}, msgs.Errorf("script.badName", "host")
			}
		}
		return Step{Kind: KindInstall, Host: toks[1], Hosts: toks[1:]}, nil
	case "wait":
		return parseWait(toks)
	case "pipeline":
		// Описание конвейера блоком до «end» — как текст в окне конвейера.
		if len(toks) != 2 || !nameRe.MatchString(toks[1]) {
			return Step{}, msgs.Errorf("script.badPipeline")
		}
		sc.Pipelines = append(sc.Pipelines, toks[1])
		return Step{Kind: KindPipeline, Name: toks[1]}, nil
	case "deploy":
		// deploy ИМЯ [start|stop] [ДЛИТЕЛЬНОСТЬ] — выкладка конвейера (или
		// запуск/остановка выложенного), ожидание итога.
		if len(toks) < 2 || len(toks) > 4 || !nameRe.MatchString(toks[1]) {
			return Step{}, msgs.Errorf("script.badDeploy")
		}
		args := map[string]string{"timeout": "30m"}
		rest := toks[2:]
		if len(rest) > 0 && (rest[0] == "start" || rest[0] == "stop") {
			args["action"] = rest[0]
			rest = rest[1:]
		}
		if len(rest) > 1 {
			return Step{}, msgs.Errorf("script.badDeploy")
		}
		if len(rest) == 1 {
			if _, err := time.ParseDuration(rest[0]); err != nil {
				return Step{}, msgs.Errorf("script.badDuration", rest[0])
			}
			args["timeout"] = rest[0]
		}
		return Step{Kind: KindDeploy, Name: toks[1], Args: args}, nil
	case "migrate":
		// migrate ХОСТ КОНТЕЙНЕР to ХОСТ [switch-fly] [switch-pipeline]
		// [clean-leftovers] — перенос стека, как с карты хостов.
		if len(toks) < 5 || !nameRe.MatchString(toks[1]) || !nameRe.MatchString(toks[2]) || toks[3] != "to" || !nameRe.MatchString(toks[4]) {
			return Step{}, msgs.Errorf("script.badMigrate")
		}
		if toks[1] == toks[4] && !sc.Placeholder(toks[1]) {
			return Step{}, msgs.Errorf("script.migrateSameHost", toks[1])
		}
		args, err := kv(toks[5:], nil, []string{"switch-fly", "switch-pipeline", "clean-leftovers"})
		if err != nil {
			return Step{}, err
		}
		args["to"] = toks[4]
		return Step{Kind: KindMigrate, Host: toks[1], Name: toks[2], Args: args}, nil
	case "k8s":
		return parseK8s(toks)
	case "fly":
		return parseFly(toks)
	case "on":
		// Хосты — все слова до первой команды; их может быть несколько.
		i := 1
		for i < len(toks) && !onCommands[toks[i]] {
			if !nameRe.MatchString(toks[i]) {
				return Step{}, msgs.Errorf("script.badName", "host")
			}
			i++
		}
		if i == 1 || i >= len(toks) {
			return Step{}, msgs.Errorf("script.onNeedsCommand")
		}
		step, err := parseOn(toks[i:])
		if err != nil {
			return Step{}, err
		}
		step.Host = toks[1]
		if i > 2 {
			step.Hosts = toks[1:i]
		}
		return step, nil
	}
	return Step{}, msgs.Errorf("script.unknownCommand", toks[0])
}

func parseOn(toks []string) (Step, error) {
	oneOf := func(v string, allowed ...string) bool {
		for _, a := range allowed {
			if v == a {
				return true
			}
		}
		return false
	}
	switch toks[0] {
	case "run":
		// Команда одной строкой в кавычках — или блок до «end».
		switch len(toks) {
		case 1:
			return Step{Kind: KindRun}, nil
		case 2:
			if strings.TrimSpace(toks[1]) == "" {
				return Step{}, msgs.Errorf("script.badRun")
			}
			return Step{Kind: KindRun, Args: map[string]string{"command": toks[1]}}, nil
		}
		return Step{}, msgs.Errorf("script.badRun")
	case "packages":
		if len(toks) < 3 || !oneOf(toks[1], "install", "remove") {
			return Step{}, msgs.Errorf("script.badPackages")
		}
		for _, p := range toks[2:] {
			if !pkgRe.MatchString(p) {
				return Step{}, msgs.Errorf("script.badPackageName", p)
			}
		}
		return Step{Kind: KindPackages, Action: toks[1], List: toks[2:]}, nil
	case "service":
		if len(toks) != 3 || !nameRe.MatchString(toks[1]) || !oneOf(toks[2], "start", "stop", "restart", "reload", "enable", "disable") {
			return Step{}, msgs.Errorf("script.badService")
		}
		return Step{Kind: KindService, Name: toks[1], Action: toks[2]}, nil
	case "firewall":
		if len(toks) < 3 || !oneOf(toks[1], "allow", "deny") {
			return Step{}, msgs.Errorf("script.badFirewall")
		}
		m := portRe.FindStringSubmatch(toks[2])
		if m == nil {
			return Step{}, msgs.Errorf("script.badPort", toks[2])
		}
		if n, _ := strconv.Atoi(m[1]); n < 1 || n > 65535 {
			return Step{}, msgs.Errorf("script.badPort", toks[2])
		}
		args, err := kv(toks[3:], []string{"from"}, nil)
		if err != nil {
			return Step{}, err
		}
		if from := args["from"]; from != "" {
			if _, _, err := net.ParseCIDR(from); err != nil && net.ParseIP(from) == nil {
				return Step{}, msgs.Errorf("script.badFrom", from)
			}
		}
		args["port"] = m[1]
		args["proto"] = m[2]
		if args["proto"] == "" {
			args["proto"] = "tcp"
		}
		return Step{Kind: KindFirewall, Action: toks[1], Args: args}, nil
	case "docker":
		if len(toks) >= 2 && toks[1] == "install" {
			if len(toks) != 2 {
				return Step{}, msgs.Errorf("script.unexpectedWord", toks[2])
			}
			return Step{Kind: KindDockerInst}, nil
		}
		if len(toks) != 4 || toks[1] != "stack" || !pathRe.MatchString(toks[2]) || !oneOf(toks[3], "up", "down", "start", "stop") {
			return Step{}, msgs.Errorf("script.badDockerStack")
		}
		return Step{Kind: KindDockerStack, Action: toks[3], Args: map[string]string{"path": toks[2]}}, nil
	case "vm":
		if len(toks) >= 3 && toks[1] == "create" {
			if !nameRe.MatchString(toks[2]) {
				return Step{}, msgs.Errorf("script.badName", "vm")
			}
			args, err := kv(toks[3:], []string{"image", "cpu", "mem", "disk", "user", "network", "profile"}, []string{"install"})
			if err != nil {
				return Step{}, err
			}
			if args["image"] == "" {
				return Step{}, msgs.Errorf("script.vmNeedsImage")
			}
			for _, k := range []string{"cpu", "mem", "disk"} {
				if v, ok := args[k]; ok {
					if n, err := strconv.Atoi(v); err != nil || n < 1 {
						return Step{}, msgs.Errorf("script.badNumber", k, v)
					}
				}
			}
			return Step{Kind: KindVMCreate, Name: toks[2], Args: args}, nil
		}
		if len(toks) == 3 && oneOf(toks[1], "start", "shutdown", "destroy", "reboot", "delete") && nameRe.MatchString(toks[2]) {
			return Step{Kind: KindVMAction, Action: toks[1], Name: toks[2]}, nil
		}
		if len(toks) == 4 && oneOf(toks[1], "snapshot", "revert") && nameRe.MatchString(toks[2]) && nameRe.MatchString(toks[3]) {
			return Step{Kind: KindVMAction, Action: toks[1], Name: toks[2], Args: map[string]string{"snap": toks[3]}}, nil
		}
		if len(toks) >= 4 && toks[1] == "resize" && nameRe.MatchString(toks[2]) {
			args, err := kv(toks[3:], []string{"cpu", "mem", "disk"}, nil)
			if err != nil {
				return Step{}, err
			}
			for k, v := range args {
				if n, err := strconv.Atoi(v); err != nil || n < 1 {
					return Step{}, msgs.Errorf("script.badNumber", k, v)
				}
			}
			return Step{Kind: KindVMAction, Action: "resize", Name: toks[2], Args: args}, nil
		}
		return Step{}, msgs.Errorf("script.badVM")
	case "apply":
		if len(toks) != 3 || toks[1] != "profile" {
			return Step{}, msgs.Errorf("script.badApply")
		}
		return Step{Kind: KindApplyProfile, Name: toks[2]}, nil
	case "user":
		if len(toks) < 3 || toks[1] != "add" || !nameRe.MatchString(toks[2]) {
			return Step{}, msgs.Errorf("script.badUserAdd")
		}
		args, err := kv(toks[3:], []string{"key"}, []string{"sudo"})
		if err != nil {
			return Step{}, err
		}
		if k := args["key"]; k != "" && !strings.HasPrefix(k, "ssh-") && !strings.HasPrefix(k, "ecdsa-") {
			return Step{}, msgs.Errorf("script.badSSHKey")
		}
		return Step{Kind: KindUserAdd, Name: toks[2], Args: args}, nil
	case "system":
		if len(toks) < 3 {
			return Step{}, msgs.Errorf("script.badSystem")
		}
		switch toks[1] {
		case "hostname", "timezone", "locale":
			if len(toks) != 3 {
				return Step{}, msgs.Errorf("script.badSystem")
			}
			return Step{Kind: KindSystem, Action: toks[1], Args: map[string]string{"value": toks[2]}}, nil
		case "ntp":
			for _, srv := range toks[2:] {
				if !nameRe.MatchString(srv) {
					return Step{}, msgs.Errorf("script.badName", "ntp")
				}
			}
			return Step{Kind: KindSystem, Action: "ntp", List: toks[2:]}, nil
		}
		return Step{}, msgs.Errorf("script.badSystem")
	case "cert":
		if len(toks) < 3 || !oneOf(toks[1], "issue", "renew") || (toks[1] == "renew" && len(toks) != 3) {
			return Step{}, msgs.Errorf("script.badCert")
		}
		for _, d := range toks[2:] {
			if !nameRe.MatchString(d) || !strings.Contains(d, ".") {
				return Step{}, msgs.Errorf("script.badDomain", d)
			}
		}
		return Step{Kind: KindCert, Action: toks[1], Name: toks[2], List: toks[2:]}, nil
	case "git":
		if len(toks) < 4 || toks[1] != "clone" || !pathRe.MatchString(toks[3]) {
			return Step{}, msgs.Errorf("script.badGitClone")
		}
		args, err := kv(toks[4:], []string{"branch", "token", "key"}, nil)
		if err != nil {
			return Step{}, err
		}
		if args["token"] != "" && args["token"] != "ask" {
			return Step{}, msgs.Errorf("script.tokenOnlyAsk")
		}
		if args["key"] != "" && args["key"] != "hub" {
			return Step{}, msgs.Errorf("script.keyOnlyHub")
		}
		args["url"], args["dir"] = toks[2], toks[3]
		return Step{Kind: KindGitClone, Args: args}, nil
	case "k8s":
		if len(toks) < 3 || !nameRe.MatchString(toks[2]) {
			return Step{}, msgs.Errorf("script.badK8s")
		}
		switch toks[1] {
		case "destroy":
			if len(toks) != 3 {
				return Step{}, msgs.Errorf("script.badK8s")
			}
			return Step{Kind: KindK8sDestroy, Name: toks[2]}, nil
		case "create":
			args, err := kv(toks[3:], []string{"flavor", "nodes", "image", "cpu", "mem", "disk", "network", "bridge", "nic", "api", "http", "https", "cni", "version", "addon", "addons", "haproxy", "endpoint", "gateway", "allow"}, []string{"expose", "no-kube-proxy", "internal", "prepare"})
			if err != nil {
				return Step{}, err
			}
			if f := args["flavor"]; f != "" && f != "k3s" && f != "kubeadm" {
				return Step{}, msgs.Errorf("script.badK8sFlavor", f)
			}
			switch n := args["nodes"]; {
			case IsPlacement(n):
				// Размещение по хостам: сеть между хостами — режим, а не
				// имя сети libvirt.
				if _, err := ParsePlacement(n); err != nil {
					return Step{}, err
				}
				if m := args["network"]; m != "" && m != "nat" && m != "bridge" && m != "macvtap" && m != "wireguard" {
					return Step{}, msgs.Errorf("script.badK8sNetworkMode", m)
				}
				if b := args["bridge"]; b != "" && !nameRe.MatchString(b) {
					return Step{}, msgs.Errorf("script.badK8sBridge", b)
				}
				// Устройство для macvtap: имя то же, что у моста, — оно
				// уходит в команду ip и в XML домена.
				if n := args["nic"]; n != "" && !nameRe.MatchString(n) {
					return Step{}, msgs.Errorf("script.badK8sNic", n)
				}
			case n != "" && !k8sNodesRe.MatchString(n):
				return Step{}, msgs.Errorf("script.badK8sNodes", n)
			}
			for _, k := range []string{"cpu", "mem", "disk", "api", "http", "https"} {
				if v := args[k]; v != "" {
					if _, err := strconv.Atoi(v); err != nil {
						return Step{}, msgs.Errorf("script.badNumber", k, v)
					}
				}
			}
			if c := args["cni"]; c != "" && c != "cilium" && c != "flannel" {
				return Step{}, msgs.Errorf("script.badK8sCNI", c)
			}
			if v := args["version"]; v != "" && !k8sVersionRe.MatchString(v) {
				return Step{}, msgs.Errorf("script.badK8sVersion", v)
			}
			if a := args["addon"]; a != "" && !k8sAddonRe.MatchString(a) {
				return Step{}, msgs.Errorf("script.badK8sAddon", a)
			}
			// The addon list supersedes the single "addon" argument;
			// names are checked against the registry by ClusterSpec
			// validation, here only the item format is verified.
			if a := args["addons"]; a != "" {
				if args["addon"] != "" {
					return Step{}, msgs.Errorf("script.badK8sAddonsBoth")
				}
				for _, item := range strings.Split(a, ",") {
					item = strings.TrimSpace(item)
					name, _, _ := strings.Cut(item, "=")
					if item == "" || !nameRe.MatchString(name) {
						return Step{}, msgs.Errorf("script.badK8sAddons", a)
					}
				}
			}
			if hp := args["haproxy"]; hp != "" {
				for _, p := range strings.Split(hp, ",") {
					k, v, ok := strings.Cut(strings.TrimSpace(p), "=")
					if !ok {
						return Step{}, msgs.Errorf("script.badK8sHaproxy", hp)
					}
					switch k {
					case "connect", "client", "server", "maxconn", "stats":
						if _, err := strconv.Atoi(v); err != nil {
							return Step{}, msgs.Errorf("script.badK8sHaproxy", hp)
						}
					case "algo":
						if v != "source" && v != "roundrobin" {
							return Step{}, msgs.Errorf("script.badK8sHaproxy", hp)
						}
					default:
						return Step{}, msgs.Errorf("script.badK8sHaproxy", hp)
					}
				}
			}
			return Step{Kind: KindK8sCreate, Name: toks[2], Args: args}, nil
		}
		return Step{}, msgs.Errorf("script.badK8s")
	case "file":
		if len(toks) < 3 || toks[1] != "put" || !pathRe.MatchString(toks[2]) {
			return Step{}, msgs.Errorf("script.badFilePut")
		}
		args, err := kv(toks[3:], []string{"mode"}, nil)
		if err != nil {
			return Step{}, err
		}
		if m := args["mode"]; m != "" {
			if _, err := strconv.ParseUint(m, 8, 32); err != nil || len(m) > 4 {
				return Step{}, msgs.Errorf("script.badMode", m)
			}
		} else {
			args["mode"] = "0644"
		}
		args["path"] = toks[2]
		return Step{Kind: KindFilePut, Args: args}, nil
	}
	return Step{}, msgs.Errorf("script.unknownOnCommand", toks[0])
}

// splitAddr делит «адрес[:порт]»; IPv6 — в квадратных скобках.
func splitAddr(s string) (addr, port string, err error) {
	port = "22"
	if strings.HasPrefix(s, "[") {
		host, p, e := net.SplitHostPort(s)
		if e != nil {
			return "", "", msgs.Errorf("script.badAddr", s)
		}
		return host, p, nil
	}
	if i := strings.LastIndex(s, ":"); i > 0 && strings.Count(s, ":") == 1 {
		addr, port = s[:i], s[i+1:]
	} else {
		addr = s
	}
	if addr == "" {
		return "", "", msgs.Errorf("script.badAddr", s)
	}
	if n, e := strconv.Atoi(port); e != nil || n < 1 || n > 65535 {
		return "", "", msgs.Errorf("script.badAddr", s)
	}
	return addr, port, nil
}

// parseWait разбирает «wait ХОСТ online|port|http|service …» и
// «wait url URL [КОД] [ДЛИТЕЛЬНОСТЬ]» — адрес снаружи, запросом с хаба.
func parseWait(toks []string) (Step, error) {
	if len(toks) >= 3 && toks[1] == "url" && (strings.HasPrefix(toks[2], "http://") || strings.HasPrefix(toks[2], "https://")) {
		return parseWaitURL(toks[2:])
	}
	if len(toks) < 3 || !nameRe.MatchString(toks[1]) {
		return Step{}, msgs.Errorf("script.badWait")
	}
	args := map[string]string{"timeout": "5m"}
	rest := toks[3:]
	st := Step{Kind: KindWait, Host: toks[1], Action: toks[2], Args: args}
	switch toks[2] {
	case "online":
	case "port":
		if len(rest) < 1 {
			return Step{}, msgs.Errorf("script.badWait")
		}
		if n, err := strconv.Atoi(rest[0]); err != nil || n < 1 || n > 65535 {
			return Step{}, msgs.Errorf("script.badPort", rest[0])
		}
		args["port"] = rest[0]
		rest = rest[1:]
		args["timeout"] = "1m"
	case "http":
		if len(rest) < 1 || (!strings.HasPrefix(rest[0], "http://") && !strings.HasPrefix(rest[0], "https://")) {
			return Step{}, msgs.Errorf("script.badWaitHTTP")
		}
		args["url"] = rest[0]
		args["code"] = "200"
		rest = rest[1:]
		if len(rest) > 0 {
			if n, err := strconv.Atoi(rest[0]); err == nil && n >= 100 && n < 600 {
				args["code"] = rest[0]
				rest = rest[1:]
			}
		}
		args["timeout"] = "1m"
	case "service":
		if len(rest) < 2 || !nameRe.MatchString(rest[0]) || rest[1] != "active" {
			return Step{}, msgs.Errorf("script.badWait")
		}
		st.Name = rest[0]
		rest = rest[2:]
		args["timeout"] = "1m"
	default:
		return Step{}, msgs.Errorf("script.badWait")
	}
	if len(rest) > 1 {
		return Step{}, msgs.Errorf("script.unexpectedWord", rest[1])
	}
	if len(rest) == 1 {
		if _, err := time.ParseDuration(rest[0]); err != nil {
			return Step{}, msgs.Errorf("script.badDuration", rest[0])
		}
		args["timeout"] = rest[0]
	}
	return st, nil
}

// parseK8s — действия в готовом кластере (без «on»: кластер — по имени):
// «k8s ИМЯ ingress cilium [port N]», «k8s ИМЯ apply» с манифестом блоком,
// «k8s ИМЯ wait deployment ИМЯ [namespace NS] [ДЛИТЕЛЬНОСТЬ]».
func parseK8s(toks []string) (Step, error) {
	if len(toks) < 3 || !nameRe.MatchString(toks[1]) {
		return Step{}, msgs.Errorf("script.badK8sCluster")
	}
	name := toks[1]
	switch toks[2] {
	case "ingress":
		if len(toks) < 4 || toks[3] != "cilium" {
			return Step{}, msgs.Errorf("script.badK8sCluster")
		}
		args, err := kv(toks[4:], []string{"port"}, nil)
		if err != nil {
			return Step{}, err
		}
		if args["port"] == "" {
			args["port"] = "8080"
		}
		if n, err := strconv.Atoi(args["port"]); err != nil || n < 1024 || n > 65535 {
			return Step{}, msgs.Errorf("script.badK8sIngressPort", args["port"])
		}
		return Step{Kind: KindK8sIngress, Name: name, Action: "cilium", Args: args}, nil
	case "apply":
		if len(toks) != 3 {
			return Step{}, msgs.Errorf("script.badK8sCluster")
		}
		return Step{Kind: KindK8sApply, Name: name}, nil
	case "helm":
		// "k8s CLUSTER helm RELEASE chart CHART …": a release into the
		// cluster; values — an optional block, set — helm's own parameters.
		if len(toks) < 4 || !nameRe.MatchString(toks[3]) {
			return Step{}, msgs.Errorf("script.badK8sHelm")
		}
		args, err := kv(toks[4:], []string{"chart", "repo", "version", "namespace", "set"}, nil)
		if err != nil {
			return Step{}, err
		}
		if args["chart"] == "" {
			return Step{}, msgs.Errorf("script.k8sHelmNeedsChart")
		}
		if ns := args["namespace"]; ns != "" && !nameRe.MatchString(ns) {
			return Step{}, msgs.Errorf("script.badName", "namespace")
		}
		return Step{Kind: KindK8sHelm, Name: name, Action: toks[3], Args: args}, nil
	case "wait":
		if len(toks) < 5 || toks[3] != "deployment" || !nameRe.MatchString(toks[4]) {
			return Step{}, msgs.Errorf("script.badK8sCluster")
		}
		args := map[string]string{"deployment": toks[4], "namespace": "default", "timeout": "5m"}
		rest := toks[5:]
		if len(rest) >= 2 && rest[0] == "namespace" {
			if !nameRe.MatchString(rest[1]) {
				return Step{}, msgs.Errorf("script.badName", "namespace")
			}
			args["namespace"] = rest[1]
			rest = rest[2:]
		}
		if len(rest) > 1 {
			return Step{}, msgs.Errorf("script.unexpectedWord", rest[1])
		}
		if len(rest) == 1 {
			if _, err := time.ParseDuration(rest[0]); err != nil {
				return Step{}, msgs.Errorf("script.badDuration", rest[0])
			}
			args["timeout"] = rest[0]
		}
		return Step{Kind: KindK8sWait, Name: name, Args: args}, nil
	}
	return Step{}, msgs.Errorf("script.badK8sCluster")
}

// flyKinds — виды маршрута; flyTargetKinds — виды цели.
var flyKinds = map[string]bool{"https": true, "http": true, "tcp": true, "udp": true, "tcpudp": true}
var flyTargetKinds = map[string]bool{"container": true, "vm": true, "lxd": true, "host": true}

// parseFly — «fly route ИД ВИД [names …] [port N] [tls gateway] [check
// tcp|http|none] [path ПУТЬ] [gateway ШЛЮЗ] (targets cluster КЛАСТЕР port N
// | target ХОСТ ВИД ИМЯ ПОРТ …)» и «fly apply».
func parseFly(toks []string) (Step, error) {
	if len(toks) == 2 && toks[1] == "apply" {
		return Step{Kind: KindFlyApply}, nil
	}
	if len(toks) >= 2 && toks[1] == "own" {
		if len(toks) != 7 || !nameRe.MatchString(toks[2]) {
			return Step{}, msgs.Errorf("script.badFlyOwn")
		}
		switch {
		case toks[3] == "machine" && nameRe.MatchString(toks[4]) && toks[5] == "port":
			if n, err := strconv.Atoi(toks[6]); err != nil || n < 1 || n > 65535 {
				return Step{}, msgs.Errorf("script.badNumber", "port", toks[6])
			}
			return Step{Kind: KindFlyOwn, Name: strings.ToLower(toks[2]), Args: map[string]string{"machine": toks[4], "port": toks[6]}}, nil
		case toks[3] == "cluster" && nameRe.MatchString(toks[4]) && toks[5] == "namespace" && nameRe.MatchString(toks[6]):
			return Step{Kind: KindFlyOwn, Name: strings.ToLower(toks[2]), Args: map[string]string{"cluster": toks[4], "namespace": toks[6]}}, nil
		}
		return Step{}, msgs.Errorf("script.badFlyOwn")
	}
	if len(toks) < 4 || toks[1] != "route" || !nameRe.MatchString(toks[2]) || !flyKinds[toks[3]] {
		return Step{}, msgs.Errorf("script.badFlyRoute")
	}
	st := Step{Kind: KindFlyRoute, Name: toks[2], Action: toks[3], Args: map[string]string{}}
	rest := toks[4:]
	for len(rest) > 0 {
		switch rest[0] {
		case "names":
			if len(rest) < 2 {
				return Step{}, msgs.Errorf("script.missingValue", rest[0])
			}
			for _, n := range strings.Split(rest[1], ",") {
				if n = strings.TrimSpace(n); n != "" {
					st.List = append(st.List, strings.ToLower(n))
				}
			}
			rest = rest[2:]
		case "port", "check", "path", "gateway":
			if len(rest) < 2 {
				return Step{}, msgs.Errorf("script.missingValue", rest[0])
			}
			if _, dup := st.Args[rest[0]]; dup {
				return Step{}, msgs.Errorf("script.duplicateArg", rest[0])
			}
			st.Args[rest[0]] = rest[1]
			rest = rest[2:]
		case "tls":
			if len(rest) < 2 {
				return Step{}, msgs.Errorf("script.missingValue", rest[0])
			}
			if rest[1] != "gateway" {
				return Step{}, msgs.Errorf("script.badFlyRoute")
			}
			st.Args["tls"] = "gateway"
			rest = rest[2:]
		case "dns":
			// dns plugin — записи имён маршрута ведёт DNS-плагин хаба.
			if len(rest) < 2 || rest[1] != "plugin" {
				return Step{}, msgs.Errorf("script.badFlyRoute")
			}
			st.Args["dns"] = "plugin"
			rest = rest[2:]
		case "targets":
			// targets cluster КЛАСТЕР port N — все узлы кластера.
			if len(rest) < 5 || rest[1] != "cluster" || !nameRe.MatchString(rest[2]) || rest[3] != "port" {
				return Step{}, msgs.Errorf("script.badFlyTargets")
			}
			st.Args["cluster"], st.Args["target_port"] = rest[2], rest[4]
			rest = rest[5:]
		case "target":
			// target ХОСТ ВИД ИМЯ ПОРТ (у «host» — без имени: ХОСТ host ПОРТ).
			if len(rest) < 4 || !nameRe.MatchString(rest[1]) || !flyTargetKinds[rest[2]] {
				return Step{}, msgs.Errorf("script.badFlyTargets")
			}
			if rest[2] == "host" {
				st.Targets = append(st.Targets, rest[1]+"|host||"+rest[3])
				rest = rest[4:]
				continue
			}
			if len(rest) < 5 || !nameRe.MatchString(rest[3]) {
				return Step{}, msgs.Errorf("script.badFlyTargets")
			}
			st.Targets = append(st.Targets, rest[1]+"|"+rest[2]+"|"+rest[3]+"|"+rest[4])
			rest = rest[5:]
		default:
			return Step{}, msgs.Errorf("script.unexpectedWord", rest[0])
		}
	}
	for _, k := range []string{"port", "target_port"} {
		if v := st.Args[k]; v != "" {
			if n, err := strconv.Atoi(v); err != nil || n < 1 || n > 65535 {
				return Step{}, msgs.Errorf("script.badPort", v)
			}
		}
	}
	for _, t := range st.Targets {
		if n, err := strconv.Atoi(t[strings.LastIndex(t, "|")+1:]); err != nil || n < 1 || n > 65535 {
			return Step{}, msgs.Errorf("script.badPort", t[strings.LastIndex(t, "|")+1:])
		}
	}
	if c := st.Args["check"]; c != "" && c != "tcp" && c != "http" && c != "none" {
		return Step{}, msgs.Errorf("script.badFlyRoute")
	}
	if (st.Args["cluster"] == "") == (len(st.Targets) == 0) {
		return Step{}, msgs.Errorf("script.badFlyTargets")
	}
	named := st.Action == "https" || st.Action == "http"
	if named && len(st.List) == 0 || !named && st.Args["port"] == "" {
		return Step{}, msgs.Errorf("script.badFlyRoute")
	}
	return st, nil
}

// FlyTarget — цель из «target ХОСТ ВИД ИМЯ ПОРТ» (Step.Hosts у fly.route).
type FlyTarget struct {
	Host, Kind, Ref string
	Port            int
}

// FlyTargets — цели шага fly.route, заданные списком.
func (st Step) FlyTargets() []FlyTarget {
	var out []FlyTarget
	for _, t := range st.Targets {
		p := strings.SplitN(t, "|", 4)
		if len(p) != 4 {
			continue
		}
		n, _ := strconv.Atoi(p[3])
		out = append(out, FlyTarget{Host: p[0], Kind: p[1], Ref: p[2], Port: n})
	}
	return out
}

// parseWaitURL — «wait url URL [КОД] [ДЛИТЕЛЬНОСТЬ]»: хоста нет, проверка
// с хаба по настоящему адресу (DNS, сертификат) — как зайдёт пользователь.
func parseWaitURL(rest []string) (Step, error) {
	u, err := url.Parse(rest[0])
	if err != nil || u.Host == "" || u.User != nil {
		return Step{}, msgs.Errorf("script.badWaitURL", rest[0])
	}
	args := map[string]string{"url": rest[0], "code": "200", "timeout": "5m"}
	rest = rest[1:]
	if len(rest) > 0 {
		if n, err := strconv.Atoi(rest[0]); err == nil && n >= 100 && n < 600 {
			args["code"] = rest[0]
			rest = rest[1:]
		}
	}
	if len(rest) > 1 {
		return Step{}, msgs.Errorf("script.unexpectedWord", rest[1])
	}
	if len(rest) == 1 {
		if _, err := time.ParseDuration(rest[0]); err != nil {
			return Step{}, msgs.Errorf("script.badDuration", rest[0])
		}
		args["timeout"] = rest[0]
	}
	return Step{Kind: KindWait, Action: "url", Args: args}, nil
}

// expandKnown подставляет в текст блока только переменные сценария
// (param, set): прочие ${…} — синтаксис самого файла (compose берёт так
// переменные окружения) и остаются как есть.
func expandKnown(text string, vars map[string]string) string {
	for name, v := range vars {
		text = strings.ReplaceAll(text, "${"+name+"}", v)
	}
	return text
}

// yamlKeyRe — строка YAML-объекта верхнего уровня («services:», «name: x»):
// команды сценария так не начинаются.
var yamlKeyRe = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.-]*:(\s|$)`)

// blockFollows — у команды есть блок. У «docker stack» он необязателен:
// down — без блока, up — с блоком, только если следующая значимая строка
// похожа на YAML (отступ, «ключ:», «---») или это сразу «end»; иначе up
// поднимает файл, который уже лежит на хосте.
func blockFollows(step Step, lines []string, i int) bool {
	if step.Kind == KindRun {
		return step.Args["command"] == ""
	}
	switch step.Kind {
	case KindDockerStack:
		if step.Action != "up" {
			return false
		}
	case KindK8sCreate, KindK8sHelm:
		// The values block is optional — the lines that follow are
		// swallowed only when they look like YAML (indented or "key:"),
		// never when the next command comes right after.
	default:
		return true
	}
	for j := i + 1; j < len(lines); j++ {
		l := lines[j]
		t := strings.TrimSpace(l)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		return t == "end" || t == "---" || l[0] == ' ' || l[0] == '\t' || yamlKeyRe.MatchString(t)
	}
	return false
}

// blockCommandRe — строка блока, похожая на команду сценария: блок,
// скорее всего, закрыт не там (забытый или лишний «end»).
var blockCommandRe = regexp.MustCompile(`^(on|wait|deploy|migrate|fly|host|group|install|set|param|pipeline|k8s|apply)\s`)

// checkBlock — блок YAML (compose, манифест, конвейер) не содержит команд
// сценария, compose — разбирается как YAML.
func checkBlock(step Step, block []string, first int, fail func(int, string, ...any)) {
	switch step.Kind {
	case KindDockerStack, KindK8sApply, KindPipeline:
	default:
		return
	}
	from, to := 0, 0
	for k, l := range block {
		if blockCommandRe.MatchString(l) {
			if from == 0 {
				from = first + 1 + k
			}
			to = first + 1 + k
		}
	}
	if from != 0 {
		fail(step.Line, "script.blockHasCommands", from, to)
		return
	}
	if step.Kind == KindDockerStack && len(block) > 0 {
		var doc map[string]any
		if err := yaml.Unmarshal([]byte(strings.Join(block, "\n")), &doc); err != nil {
			fail(step.Line, "script.composeNotYAML", err)
		}
	}
}
