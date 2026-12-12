package script

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/piqab/nkt/internal/msgs"
)

const sample = `# Веб-ферма
set IMAGE ubuntu-24.04
group web-farm profile web-base

host web1 192.0.2.10 user root password ask group web-farm
host web2 192.0.2.11:2222 user deploy key hub
install web1 web2
wait web1 online 2m

on web1 packages install nginx htop   # с комментарием
on web1 service nginx restart
on web1 firewall allow 443/tcp
on web1 firewall allow 5432 from 10.0.0.0/24
on web1 docker install
on web1 docker stack /srv/app/docker-compose.yml up
services:
  web:
    image: nginx:alpine
    command: ["nginx", "-g", "daemon off;"]
end
on web1 vm create app1 image ${IMAGE} cpu 2 mem 2048 disk 20 profile app install
on app1 apply profile app
on web1 vm start app1
on web2 file put /etc/motd mode 0600
Сервер под управлением nkt
end
`

func TestParseSample(t *testing.T) {
	sc, issues := Parse(sample, nil)
	if len(issues) != 0 {
		t.Fatalf("issues: %+v", issues)
	}
	if len(sc.Steps) != 15 {
		t.Fatalf("steps = %d", len(sc.Steps))
	}
	if sc.Vars["IMAGE"] != "ubuntu-24.04" || len(sc.Asks) != 1 || sc.Asks[0].Key != "host:web1" {
		t.Errorf("vars/asks: %+v %+v", sc.Vars, sc.Asks)
	}
	if sc.Steps[0].Kind != KindGroup || sc.Steps[0].Args["profile"] != "web-base" {
		t.Errorf("group: %+v", sc.Steps[0])
	}
	h2 := sc.Steps[2]
	if h2.Kind != KindHost || h2.Args["addr"] != "192.0.2.11" || h2.Args["port"] != "2222" || h2.Args["auth"] != "key-hub" {
		t.Errorf("host web2: %+v", h2)
	}
	if sc.Steps[1].Args["auth"] != "password-ask" || sc.Steps[1].Args["port"] != "22" {
		t.Errorf("host web1: %+v", sc.Steps[1])
	}
	pk := sc.Steps[5]
	if pk.Kind != KindPackages || pk.Host != "web1" || strings.Join(pk.List, ",") != "nginx,htop" {
		t.Errorf("packages: %+v", pk)
	}
	fw := sc.Steps[8]
	if fw.Args["port"] != "5432" || fw.Args["proto"] != "tcp" || fw.Args["from"] != "10.0.0.0/24" {
		t.Errorf("firewall: %+v", fw)
	}
	st := sc.Steps[10]
	if st.Kind != KindDockerStack || st.Action != "up" || !strings.Contains(st.Block, "image: nginx:alpine") || !strings.Contains(st.Block, `"daemon off;"`) {
		t.Errorf("stack: %+v", st)
	}
	vm := sc.Steps[11]
	if vm.Kind != KindVMCreate || vm.Name != "app1" || vm.Args["image"] != "ubuntu-24.04" || vm.Args["install"] != "true" || vm.Args["mem"] != "2048" {
		t.Errorf("vm create: %+v", vm)
	}
	fp := sc.Steps[14]
	if fp.Kind != KindFilePut || fp.Args["mode"] != "0600" || fp.Block != "Сервер под управлением nkt\n" {
		t.Errorf("file put: %+v", fp)
	}
}

func TestParseErrors(t *testing.T) {
	cases := map[string]string{
		"host web1 192.0.2.10":                        "hostNeedsUser",
		"host web1 192.0.2.10 user root":              "hostNeedsAuth",
		"host web1 192.0.2.10 user root key ~/.ssh":   "keyOnlyHub",
		"host web1 bad:port user root key hub":        "badAddr",
		"on web1 packages install Nginx!":             "badPackageName",
		"on web1 firewall allow 70000":                "badPort",
		"on web1 vm create x cpu 2":                   "vmNeedsImage",
		"on web1 vm create x image u cpu two":         "badNumber",
		"on web1 docker stack relative.yml up":        "badDockerStack",
		"on web1 file put /etc/motd\nтекст":           "blockNotClosed",
		"end":                                         "endWithoutBlock",
		"on web1 vm create x image ${IMG}":            "unknownVar",
		"frobnicate":                                  "unknownCommand",
		"on web1 service nginx dance":                 "badService",
		"host web1 192.0.2.10 user root password \"a": "unclosedQuote",
	}
	for text, want := range cases {
		_, issues := Parse(text, nil)
		if len(issues) == 0 {
			t.Errorf("%q: ошибок нет, ожидалось %s", text, want)
			continue
		}
		if !strings.Contains(issueKey(issues[0]), want) {
			t.Errorf("%q: %v, ожидалось %s", text, issues[0].Err, want)
		}
	}
}

func TestCheckRefs(t *testing.T) {
	sc, issues := Parse(sample, nil)
	if len(issues) != 0 {
		t.Fatal(issues)
	}
	refs := Refs{Hosts: map[string]bool{"old": true}, Groups: map[string]bool{}, Profiles: map[string]bool{"web-base": true, "app": true}}
	if got := Check(sc, refs); len(got) != 0 {
		t.Errorf("чистый сценарий: %+v", got)
	}
	refs.Profiles = map[string]bool{}
	refs.Hosts["web1"] = true
	got := Check(sc, refs)
	keys := ""
	for _, i := range got {
		keys += issueKey(i) + " "
	}
	for _, want := range []string{"unknownProfile", "hostExists"} {
		if !strings.Contains(keys, want) {
			t.Errorf("нет %s в %s", want, keys)
		}
	}
	// Обращение к хосту, которого нет ни в хабе, ни выше.
	sc2, _ := Parse("on ghost packages install htop", nil)
	if got := Check(sc2, refs); len(got) != 1 || !strings.Contains(issueKey(got[0]), "unknownHost") {
		t.Errorf("неизвестный хост: %+v", got)
	}
}

// A host or group named by a parameter passes the static check without
// values: the placeholder is not an existing name. References to the
// placeholder still pass as known, and real duplicates — in the hub or
// resolved at run time — are still caught.
func TestCheckPlaceholderNames(t *testing.T) {
	has := func(got []Issue, key string) bool {
		for _, i := range got {
			if strings.Contains(issueKey(i), key) {
				return true
			}
		}
		return false
	}
	hostSrc := "param HOST \"name\" host\nhost ${HOST} 10.0.0.5 user root password ask\n"
	sc, issues := Parse(hostSrc, nil)
	if len(issues) != 0 {
		t.Fatal(issues)
	}
	if got := Check(sc, Refs{}); len(got) != 0 {
		t.Errorf("placeholder host on empty hub: %+v", got)
	}
	sc2, _ := Parse("param G \"group\"\ngroup ${G}\n", nil)
	if got := Check(sc2, Refs{}); len(got) != 0 {
		t.Errorf("placeholder group on empty hub: %+v", got)
	}
	// A reference to the placeholder is still "known" without a declaration.
	sc3, _ := Parse("param HOST \"name\" host\non ${HOST} packages install htop\n", nil)
	if got := Check(sc3, Refs{}); len(got) != 0 {
		t.Errorf("placeholder reference: %+v", got)
	}
	refs := Refs{Hosts: map[string]bool{"web1": true}, Groups: map[string]bool{"ci": true}}
	sc4, _ := Parse("host web1 10.0.0.5 user root password ask\n", nil)
	if got := Check(sc4, refs); !has(got, "hostExists") {
		t.Errorf("real duplicate host: %+v", got)
	}
	sc5, _ := Parse("group ci\n", nil)
	if got := Check(sc5, refs); !has(got, "groupExists") {
		t.Errorf("real duplicate group: %+v", got)
	}
	// With values filled in the placeholder is gone: duplicates return.
	sc6, _ := Parse(hostSrc, map[string]string{"param:HOST": "web1"})
	if got := Check(sc6, refs); !has(got, "hostExists") {
		t.Errorf("resolved duplicate host: %+v", got)
	}
	// Two declarations of one parameter name are a duplicate too.
	sc7, _ := Parse(hostSrc+"host ${HOST} 10.0.0.6 user root password ask\n", nil)
	if got := Check(sc7, Refs{}); !has(got, "hostExists") {
		t.Errorf("double placeholder declaration: %+v", got)
	}
}

// "set NAME generate:KIND": the hub creates the value and does not ask;
// quoted and multi-word values stay literals, unknown kinds refuse, and
// a re-parse with values (resume, dry-first) keeps the same secret.
func TestSetGenerate(t *testing.T) {
	sc, issues := Parse("set TOKEN generate:hex32\n", nil)
	if len(issues) != 0 {
		t.Fatal(issues)
	}
	if len(sc.Gens) != 1 || sc.Gens[0].Name != "TOKEN" || sc.Gens[0].Kind != "hex32" {
		t.Fatalf("gens: %+v", sc.Gens)
	}
	v := sc.Vars["TOKEN"]
	if len(v) != 64 {
		t.Fatalf("hex32 value: %q", v)
	}
	if len(sc.Asks) != 0 {
		t.Fatalf("generate must not ask: %+v", sc.Asks)
	}
	sc2, _ := Parse("set TOKEN generate:hex32\n", map[string]string{"var:TOKEN": v})
	if sc2.Vars["TOKEN"] != v {
		t.Fatalf("resume value changed: %q != %q", sc2.Vars["TOKEN"], v)
	}
	sc3, _ := Parse("set TOKEN \"generate:hex32\"\n", nil)
	if len(sc3.Gens) != 0 || sc3.Vars["TOKEN"] != "generate:hex32" {
		t.Fatalf("quoted literal: %+v %q", sc3.Gens, sc3.Vars["TOKEN"])
	}
	sc4, _ := Parse("set TOKEN generate:hex32 extra\n", nil)
	if len(sc4.Gens) != 0 || sc4.Vars["TOKEN"] != "generate:hex32 extra" {
		t.Fatalf("multi-word literal: %+v %q", sc4.Gens, sc4.Vars["TOKEN"])
	}
	_, iss := Parse("set TOKEN generate:foo\n", nil)
	if len(iss) != 1 || !strings.Contains(issueKey(iss[0]), "setGenKind") {
		t.Fatalf("unknown kind: %+v", iss)
	}
	sc5, _ := Parse("set X ask\nset Y plain value\n", nil)
	if len(sc5.Asks) != 1 || sc5.Vars["Y"] != "plain value" || !sc5.Unresolved {
		t.Fatalf("old forms: %+v", sc5)
	}
}

func issueKey(i Issue) string {
	var e *msgs.Err
	if errors.As(i.Err, &e) {
		return e.Key
	}
	return i.Err.Error()
}

// Новое: несколько хостов в «on», param/set ask с заглушкой и с
// значениями, wait port/http/service, user/system/cert/git.
func TestParseExtensions(t *testing.T) {
	text := `param ADDR "адрес"
set TOKEN ask
host ${ADDR} 192.0.2.5 user root password ask
on web1 web2 packages install htop
wait web1 port 443 30s
wait web1 http https://example.org/health 204 2m
wait web1 service nginx active
on web1 user add deploy sudo key "ssh-ed25519 AAAA deploy"
on web1 system timezone Europe/Moscow
on web1 system ntp time.google.com pool.ntp.org
on web1 cert issue example.org www.example.org
on web1 git clone https://github.com/org/app.git /srv/app branch main token ask
on web1 k8s create lab flavor k3s nodes 1+2 image ubuntu-24.04 mem 4096 cni cilium no-kube-proxy expose api 16443
on web1 k8s destroy lab
`
	sc, issues := Parse(text, nil)
	if len(issues) != 0 {
		t.Fatalf("issues: %+v", issues)
	}
	keys := strings.Join(sc.AskKeys(), " ")
	for _, want := range []string{"param:ADDR", "var:TOKEN", "host:1", "token:https://github.com/org/app.git"} {
		if !strings.Contains(keys, want) {
			t.Errorf("нет вопроса %s в %s", want, keys)
		}
	}
	if sc.Steps[0].Name != "1" {
		t.Errorf("заглушка параметра: %+v", sc.Steps[0])
	}
	sc2, _ := Parse(text, map[string]string{"param:ADDR": "web9"})
	if sc2.Steps[0].Name != "web9" {
		t.Errorf("значение параметра не подставилось: %+v", sc2.Steps[0])
	}
	multi := sc.Steps[1]
	if strings.Join(multi.Hosts, ",") != "web1,web2" || multi.Host != "web1" {
		t.Errorf("несколько хостов: %+v", multi)
	}
	if w := sc.Steps[2]; w.Action != "port" || w.Args["port"] != "443" || w.Args["timeout"] != "30s" {
		t.Errorf("wait port: %+v", w)
	}
	if w := sc.Steps[3]; w.Action != "http" || w.Args["code"] != "204" || w.Args["timeout"] != "2m" {
		t.Errorf("wait http: %+v", w)
	}
	if w := sc.Steps[4]; w.Action != "service" || w.Name != "nginx" {
		t.Errorf("wait service: %+v", w)
	}
	if u := sc.Steps[5]; u.Kind != KindUserAdd || u.Args["sudo"] != "true" || u.Args["key"] != "ssh-ed25519 AAAA deploy" {
		t.Errorf("user add: %+v", u)
	}
	if s := sc.Steps[7]; s.Kind != KindSystem || s.Action != "ntp" || len(s.List) != 2 {
		t.Errorf("system ntp: %+v", s)
	}
	if c := sc.Steps[8]; c.Kind != KindCert || len(c.List) != 2 {
		t.Errorf("cert: %+v", c)
	}
	if g := sc.Steps[9]; g.Kind != KindGitClone || g.Args["dir"] != "/srv/app" || g.Args["branch"] != "main" || g.Args["token"] != "ask" {
		t.Errorf("git: %+v", g)
	}
	if k := sc.Steps[10]; k.Kind != KindK8sCreate || k.Name != "lab" || k.Args["nodes"] != "1+2" || k.Args["expose"] != "true" || k.Args["mem"] != "4096" || k.Args["cni"] != "cilium" || k.Args["no-kube-proxy"] != "true" || k.Args["api"] != "16443" {
		t.Errorf("k8s create: %+v", k)
	}
	if k := sc.Steps[11]; k.Kind != KindK8sDestroy || k.Name != "lab" {
		t.Errorf("k8s destroy: %+v", k)
	}
	for text, want := range map[string]string{
		"on web1 user add deploy key nope":    "badSSHKey",
		"on web1 system foo bar":              "badSystem",
		"on web1 cert issue nodot":            "badDomain",
		"on web1 git clone x relative":        "badGitClone",
		"wait web1 http ftp://x":              "badWaitHTTP",
		"on web1 git clone u /d token secret": "tokenOnlyAsk",
		"param 9bad":                          "badParam",
	} {
		_, issues := Parse(text, nil)
		if len(issues) == 0 || !strings.Contains(issueKey(issues[0]), want) {
			t.Errorf("%q: %v, ожидалось %s", text, issues, want)
		}
	}
}

// Справка по-английски: плейсхолдеры синтаксиса и фразы примеров
// переводятся, ключевые слова остаются.
func TestLocalize(t *testing.T) {
	for _, c := range Commands {
		for _, s := range []string{c.Syntax, c.Example} {
			if got := Localize(s, true); strings.ContainsAny(got, "абвгдеёжзийклмнопрстуфхцчшщъыьэюяАБВГДЕЁЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЫЬЭЮЯ") {
				t.Errorf("%s: русское осталось: %q", c.Kind, got)
			}
		}
		for _, a := range c.Args {
			if got := Localize(a.Name, true); strings.ContainsAny(got, "абвгдеёжзийклмнопрстуфхцчшщъыьэюяАБВГДЕЁЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЫЬЭЮЯ") {
				t.Errorf("%s: аргумент по-русски: %q", c.Kind, got)
			}
		}
		if Localize(c.Syntax, false) != c.Syntax {
			t.Errorf("%s: русский вариант изменился", c.Kind)
		}
	}
	for _, e := range Examples {
		if got := Localize(e.Content, true); strings.ContainsAny(got, "абвгдеёжзийклмнопрстуфхцчшщъыьэюяАБВГДЕЁЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЫЬЭЮЯ") {
			t.Errorf("%s: русское осталось: %q", e.Title, got)
		}
	}
	if got := Localize("on ХОСТ file put ПУТЬ [mode 0644]", true); got != "on HOST file put PATH [mode 0644]" {
		t.Errorf("Localize: %q", got)
	}
}

func TestBlockExpandsOnlyScriptVars(t *testing.T) {
	text := "param TAG \"тег\"\non web1 docker stack /srv/hello/docker-compose.yml up\nservices:\n  web:\n    image: ghcr.io/o/hello:${TAG}\n    environment:\n      HOME_DIR: ${HOME}\nend\n"
	sc, issues := Parse(text, map[string]string{"param:TAG": "1.2.3"})
	if len(issues) > 0 {
		t.Fatal(issues)
	}
	b := sc.Steps[0].Block
	if !strings.Contains(b, "ghcr.io/o/hello:1.2.3") || !strings.Contains(b, "${HOME}") {
		t.Errorf("блок:\n%s", b)
	}
}

// «on ХОСТ run»: команда в кавычках или блок до «end».
func TestParseRun(t *testing.T) {
	sc, issues := Parse("on r1 run \"/ip dns cache flush\"\non r1 r2 run\n/system identity print\n:put 1\nend\non r1 run a b\n", nil)
	if len(issues) != 1 || issues[0].Line != 6 {
		t.Fatalf("issues: %+v", issues)
	}
	if len(sc.Steps) != 2 || sc.Steps[0].Kind != KindRun || sc.Steps[0].Args["command"] != "/ip dns cache flush" {
		t.Fatalf("steps: %+v", sc.Steps)
	}
	if st := sc.Steps[1]; st.Block != "/system identity print\n:put 1\n" || len(st.Hosts) != 2 {
		t.Fatalf("block step: %+v", st)
	}
}

// vm: перезагрузка, удаление, снимки, размеры.
func TestParseVMLifecycle(t *testing.T) {
	sc, issues := Parse("on web1 vm reboot app1\non web1 vm snapshot app1 before\non web1 vm revert app1 before\non web1 vm resize app1 cpu 4 disk 40\non web1 vm delete app1\n", nil)
	if len(issues) > 0 || len(sc.Steps) != 5 {
		t.Fatalf("%v %+v", issues, sc.Steps)
	}
	if st := sc.Steps[3]; st.Action != "resize" || st.Args["cpu"] != "4" || st.Args["disk"] != "40" {
		t.Errorf("resize: %+v", st)
	}
	if st := sc.Steps[1]; st.Action != "snapshot" || st.Args["snap"] != "before" {
		t.Errorf("snapshot: %+v", st)
	}
	for _, bad := range []string{"on web1 vm resize app1", "on web1 vm resize app1 cpu 0", "on web1 vm snapshot app1", "on web1 vm snapshot app1 --x"} {
		if _, issues := Parse(bad, nil); len(issues) == 0 {
			t.Errorf("%s: accepted", bad)
		}
	}
}

// Форма вопроса для интерфейса: окно смотрит на «secret» и «host»,
// поэтому теги json — часть договора с web/, а не деталь разбора.
func TestAskJSON(t *testing.T) {
	sc, issues := Parse("param A \"текст\" host\nparam B \"текст\" secret\n", nil)
	if len(issues) != 0 {
		t.Fatalf("%+v", issues)
	}
	raw, err := json.Marshal(sc.Asks)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"key":"param:A"`, `"secret":false,"host":true`, `"secret":true,"host":false`} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("в %s нет %s", raw, want)
		}
	}
}

// Флаги «param»: чем ответ быть. Без флага поле обычное — у параметра нет
// способа угадать, что в нём ждут (адрес хоста, пароль, что угодно), и
// догадка по единственному признаку «не секрет» давала список хостов в
// поле пароля. Подсказка при этом обязательна и в кавычках: иначе голое
// «secret» не отличить от текста подсказки.
func TestParseParamFlags(t *testing.T) {
	askOf := func(t *testing.T, line string) Ask {
		t.Helper()
		sc, issues := Parse(line, map[string]string{"param:A": "x"})
		if len(issues) != 0 {
			t.Fatalf("%q: %+v", line, issues)
		}
		if len(sc.Asks) != 1 {
			t.Fatalf("%q: вопросы %+v", line, sc.Asks)
		}
		return sc.Asks[0]
	}
	for _, tc := range []struct {
		line   string
		secret bool
		host   bool
		prompt string
	}{
		{`param A "текст"`, false, false, "текст"},
		{`param A "текст" secret`, true, false, "текст"},
		{`param A "текст" host`, false, true, "текст"},
		// Слово флага в кавычках — подсказка, а не флаг.
		{`param A "secret"`, false, false, "secret"},
		// Пустая подсказка остаётся пустой: поля без подписи человек
		// получил сам, отказ же обязан называть имя параметра.
		{`param A "" secret`, true, false, ""},
		// Комментарий после флага — не лишний токен.
		{`param A "текст" host # про стенд`, false, true, "текст"},
	} {
		a := askOf(t, tc.line)
		if a.Secret != tc.secret || a.Host != tc.host || a.Prompt != tc.prompt {
			t.Errorf("%q: secret=%v host=%v prompt=%q", tc.line, a.Secret, a.Host, a.Prompt)
		}
	}
	if got := askOf(t, `param A "" secret`).Label(); got != "A" {
		t.Errorf("Label пустой подсказки: %q", got)
	}
	if got := askOf(t, `param A "хост" host`).Label(); got != "хост" {
		t.Errorf("Label: %q", got)
	}
	bad := []struct {
		line string
		want string
	}{
		// Подсказка обязательна и в кавычках.
		{`param A`, "paramNoPrompt"},
		{`param A secret`, "paramNoPrompt"},
		{`param A текст`, "paramNoPrompt"},
		{`param A "текст" "host"`, "paramFlagQuoted"},
		{`param A "текст" nope`, "paramBadFlag"},
		{`param A "текст" ip`, "paramBadFlag"},
		// Один флаг: «secret host» — два вопроса об одном поле.
		{`param A "текст" secret host`, "paramFlagExtra"},
		{`param A "текст" host secret`, "paramFlagExtra"},
	}
	for _, tc := range bad {
		_, issues := Parse(tc.line, nil)
		if len(issues) == 0 || !strings.Contains(issueKey(issues[0]), tc.want) {
			t.Errorf("%q: %v, ожидалось %s", tc.line, issues, tc.want)
		}
	}
}
