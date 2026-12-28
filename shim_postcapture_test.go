package main_test

// R-9, "That list, reconciled": shimPostCaptureCommands says which names the
// hijack test covers, and nothing else proves it is complete. The check here
// derives, from the shim's text, every command name run after R-16's load
// returns, the names inside the shim functions called there included. It reads
// the text in order, so both the minting and the reusing paths are covered.
//
// It reads text, so it runs on both CI platforms. It is not a shell. It parses
// the grammar the shim is written in and fails closed on anything else: a
// construct it does not know is a violation, never a skip. A harmless rewrite of
// the script can therefore need the check taught the new shape first.

import (
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The POSIX special built-ins and the shim's own functions that the list does
// not have to name. The set is closed. For the built-ins it wins over "run
// through command", so `command export` is excluded too. A shim function run
// through command is a violation: command skips functions.
var (
	shPostExcludedBuiltins  = []string{":", "exec", "exit", "export", "set"}
	shPostExcludedFunctions = []string{"fail_recorded", "not_regular", "record", "record_or_warn"}
)

// Commands that run or define something this check cannot read from the text.
// Refused wherever they appear: a trap or alias set before the capture still
// applies after it.
var shPostOpaque = []string{".", "alias", "builtin", "eval", "source", "trap"}

// Keywords of shell grammar the parser does not implement.
var shPostUnsupported = []string{"[[", "]]", "coproc", "function", "select", "time", "until", "while"}

// Keywords that end or continue a compound command and cannot start one.
var shPostClosers = []string{"then", "elif", "else", "fi", "do", "done", "esac", "in", "}"}

var (
	shPostNameRe     = regexp.MustCompile(`^(\[|:|[A-Za-z0-9_./+-]+)$`)
	shPostFuncNameRe = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
)

type shPostWord struct {
	raw  string
	line int
	// The commands of the substitutions inside the word are cmds[from:to].
	from, to int
}

type shPostCmd struct {
	assigns, words []shPostWord
	line           int
	fn             string // the shim function holding the command, or ""
	depth          int    // compound commands and substitutions around it
	loop           int    // for loops around it
}

type shPostTok struct {
	kind string // "word", "redirect", "eof" or the operator itself
	word shPostWord
}

// shPostParser reads the script into a flat list of simple commands, those
// inside substitutions included. An error is a panic of type shPostError.
type shPostParser struct {
	src     string
	pos     int
	peeked  *shPostTok
	fn      string
	depth   int
	loop    int
	cmds    []shPostCmd
	defined []string
}

type shPostError string

func (p *shPostParser) line(pos int) int {
	return 1 + strings.Count(p.src[:min(pos, len(p.src))], "\n")
}

func (p *shPostParser) fail(format string, args ...any) {
	panic(shPostError(fmt.Sprintf("cannot derive: line %d: ", p.line(p.pos)) + fmt.Sprintf(format, args...)))
}

func (p *shPostParser) at(prefix string) bool { return strings.HasPrefix(p.src[p.pos:], prefix) }

func (p *shPostParser) peek() shPostTok {
	if p.peeked == nil {
		t := p.lex()
		p.peeked = &t
	}
	return *p.peeked
}

func (p *shPostParser) next() shPostTok {
	t := p.peek()
	p.peeked = nil
	return t
}

// is reports whether the next token is the operator, or the unquoted word, s.
func (p *shPostParser) is(s string) bool {
	t := p.peek()
	if t.kind == "word" {
		return t.word.raw == s
	}
	return t.kind == s
}

func (p *shPostParser) expect(s string) {
	if !p.is(s) {
		p.fail("expected %q, found %s", s, p.describe())
	}
	p.next()
}

func (p *shPostParser) describe() string {
	t := p.peek()
	if t.kind == "word" || t.kind == "redirect" {
		return fmt.Sprintf("%q", t.word.raw)
	}
	return fmt.Sprintf("%q", t.kind)
}

func (p *shPostParser) lex() shPostTok {
	for p.pos < len(p.src) {
		switch p.src[p.pos] {
		case ' ', '\t':
			p.pos++
			continue
		case '#':
			for p.pos < len(p.src) && p.src[p.pos] != '\n' {
				p.pos++
			}
			continue
		}
		break
	}
	if p.pos >= len(p.src) {
		return shPostTok{kind: "eof"}
	}
	op := func(s string) shPostTok {
		p.pos += len(s)
		return shPostTok{kind: s}
	}
	// A redirection, with its optional descriptor number.
	d := p.pos
	for d < len(p.src) && p.src[d] >= '0' && p.src[d] <= '9' {
		d++
	}
	if d < len(p.src) && (p.src[d] == '<' || p.src[d] == '>') {
		start := p.pos
		p.pos = d
		switch {
		case p.at("<<"):
			p.fail("a here-document or here-string is not supported")
		case p.at("<(") || p.at(">("):
			p.fail("process substitution is not supported")
		case p.at(">>") || p.at(">&") || p.at("<&"):
			p.pos += 2
		default:
			p.pos++
		}
		return shPostTok{kind: "redirect", word: shPostWord{raw: p.src[start:p.pos]}}
	}
	switch {
	case p.at(";;"):
		return op(";;")
	case p.at("&&"):
		return op("&&")
	case p.at("||"):
		return op("||")
	case p.at("&"):
		p.fail("a background job is not supported")
	case p.at("(("):
		p.fail("an arithmetic command is not supported")
	case p.at(";"), p.at("|"), p.at("("), p.at(")"), p.at("\n"):
		return op(p.src[p.pos : p.pos+1])
	}
	return shPostTok{kind: "word", word: p.word()}
}

// word reads one word. Substitutions inside it are parsed as they are met, so
// their commands are recorded whatever quoting or expansion surrounds them.
func (p *shPostParser) word() shPostWord {
	start, from := p.pos, len(p.cmds)
	w := shPostWord{line: p.line(start), from: from}
	for p.pos < len(p.src) && !strings.ContainsRune(" \t\n;&|()<>", rune(p.src[p.pos])) {
		switch p.src[p.pos] {
		case '\\':
			p.escape()
		case '\'':
			p.single()
		case '"':
			p.double()
		case '`':
			p.fail("backtick substitution is not supported")
		case '\r':
			p.fail("carriage return in the script")
		case '$':
			p.dollar(false)
		default:
			p.pos++
		}
	}
	w.raw, w.to = p.src[start:p.pos], len(p.cmds)
	return w
}

func (p *shPostParser) escape() {
	if p.at("\\\n") {
		p.fail("line continuation is not supported")
	}
	if p.pos+1 >= len(p.src) {
		p.fail("unterminated escape")
	}
	p.pos += 2
}

func (p *shPostParser) single() {
	k := strings.IndexByte(p.src[p.pos+1:], '\'')
	if k < 0 {
		p.fail("unterminated single quote")
	}
	p.pos += k + 2
}

func (p *shPostParser) double() {
	p.pos++
	for p.pos < len(p.src) {
		switch p.src[p.pos] {
		case '"':
			p.pos++
			return
		case '\\':
			p.escape()
		case '`':
			p.fail("backtick substitution is not supported")
		case '$':
			p.dollar(true)
		default:
			p.pos++
		}
	}
	p.fail("unterminated double quote")
}

func (p *shPostParser) dollar(quoted bool) {
	switch {
	case p.at("$(("):
		p.arithmetic()
	case p.at("$("):
		p.pos += 2
		p.depth++
		p.list(")")
		p.expect(")")
		p.depth--
	case p.at("${"):
		p.parameter()
	case p.at("$["), !quoted && (p.at("$'") || p.at(`$"`)):
		p.fail("unsupported quoting form or expansion")
	default:
		p.pos++
	}
}

// parameter reads ${...}. Quoting rules inside it differ with the context, so
// a single quote or a backslash there is refused rather than guessed at.
func (p *shPostParser) parameter() {
	p.pos += 2
	for p.pos < len(p.src) {
		switch p.src[p.pos] {
		case '}':
			p.pos++
			return
		case '"':
			p.double()
		case '$':
			p.dollar(true)
		case '\'', '\\', '`', '{':
			p.fail("unsupported character %q in a parameter expansion", p.src[p.pos])
		default:
			p.pos++
		}
	}
	p.fail("unterminated parameter expansion")
}

// arithmetic reads $((...)). The closing parentheses must be adjacent: without
// that the shell reads the text as commands.
func (p *shPostParser) arithmetic() {
	p.pos += 3
	open := 0
	for p.pos < len(p.src) {
		switch p.src[p.pos] {
		case '(':
			open++
			p.pos++
		case ')':
			if open == 0 {
				if !p.at("))") {
					p.fail("unsupported arithmetic expansion")
				}
				p.pos += 2
				return
			}
			open--
			p.pos++
		case '$':
			p.dollar(true)
		case '\'', '"', '\\', '`':
			p.fail("unsupported character %q in arithmetic", p.src[p.pos])
		default:
			p.pos++
		}
	}
	p.fail("unterminated arithmetic expansion")
}

func (p *shPostParser) newlines() {
	for p.is("\n") {
		p.next()
	}
}

// list reads commands up to one of stop, or the end of the script. The caller
// expects its own terminator.
func (p *shPostParser) list(stop ...string) {
	stopped := func() bool { return p.peek().kind == "eof" || slices.ContainsFunc(stop, p.is) }
	for {
		p.newlines()
		if stopped() {
			return
		}
		p.pipeline()
		for p.is("&&") || p.is("||") {
			p.next()
			p.newlines()
			p.pipeline()
		}
		switch {
		case p.is(";") || p.is("\n"):
			p.next()
		case stopped():
			return
		default:
			p.fail("unexpected %s", p.describe())
		}
	}
}

func (p *shPostParser) pipeline() {
	if p.is("!") {
		p.next()
	}
	p.command()
	for p.is("|") {
		p.next()
		p.newlines()
		p.command()
	}
}

func (p *shPostParser) redirections() {
	for p.peek().kind == "redirect" {
		p.redirection()
	}
}

func (p *shPostParser) redirection() {
	p.next()
	if p.peek().kind != "word" {
		p.fail("a redirection with no target")
	}
	p.next()
}

// compound reads the body of a compound command and its redirections.
func (p *shPostParser) compound(body func()) {
	p.depth++
	body()
	p.depth--
	p.redirections()
}

func (p *shPostParser) command() {
	switch {
	case p.is("("):
		p.next()
		p.compound(func() { p.list(")"); p.expect(")") })
	case p.is("{"):
		p.next()
		p.compound(func() { p.list("}"); p.expect("}") })
	case p.is("if"):
		p.next()
		p.compound(func() {
			p.list("then")
			p.expect("then")
			p.list("elif", "else", "fi")
			for p.is("elif") {
				p.next()
				p.list("then")
				p.expect("then")
				p.list("elif", "else", "fi")
			}
			if p.is("else") {
				p.next()
				p.list("fi")
			}
			p.expect("fi")
		})
	case p.is("for"):
		p.next()
		p.compound(func() {
			if p.next().kind != "word" {
				p.fail("for with no name")
			}
			p.newlines()
			if p.is("in") {
				p.next()
				for p.peek().kind == "word" {
					p.next()
				}
			}
			if p.is(";") {
				p.next()
			}
			p.newlines()
			p.expect("do")
			p.loop++
			p.list("done")
			p.loop--
			p.expect("done")
		})
	case p.is("case"):
		p.next()
		p.compound(p.caseBody)
	case slices.ContainsFunc(shPostUnsupported, p.is):
		p.fail("unsupported keyword %s", p.describe())
	case slices.ContainsFunc(shPostClosers, p.is):
		p.fail("unexpected %s", p.describe())
	default:
		p.simple()
	}
}

func (p *shPostParser) caseBody() {
	pattern := func() {
		if p.next().kind != "word" {
			p.fail("unsupported case pattern")
		}
	}
	pattern() // the subject word
	p.newlines()
	p.expect("in")
	for {
		p.newlines()
		if p.is("esac") {
			p.next()
			return
		}
		if p.is("(") {
			p.next()
		}
		pattern()
		for p.is("|") {
			p.next()
			pattern()
		}
		p.expect(")")
		p.list(";;", "esac")
		if p.is(";;") {
			p.next()
		} else if !p.is("esac") {
			p.fail("unterminated case")
		}
	}
}

// simple reads a simple command, or a function definition.
func (p *shPostParser) simple() {
	cmd := shPostCmd{fn: p.fn, depth: p.depth, loop: p.loop, line: p.line(p.pos)}
	redirected := false
	for {
		switch t := p.peek(); t.kind {
		case "redirect":
			p.redirection()
			redirected = true
		case "word":
			p.next()
			if len(cmd.words) == 0 {
				cmd.line = t.word.line
				if shAssignRe.MatchString(t.word.raw) {
					cmd.assigns = append(cmd.assigns, t.word)
					continue
				}
			}
			cmd.words = append(cmd.words, t.word)
		case "(":
			if len(cmd.words) != 1 || len(cmd.assigns) != 0 || redirected || !shPostFuncNameRe.MatchString(cmd.words[0].raw) {
				p.fail("unexpected %q", "(")
			}
			p.function(cmd.words[0].raw)
			return
		default:
			if len(cmd.words) == 0 && len(cmd.assigns) == 0 && !redirected {
				p.fail("unexpected %s", p.describe())
			}
			p.cmds = append(p.cmds, cmd)
			return
		}
	}
}

// function reads the rest of `name() { ... }`, top level only.
func (p *shPostParser) function(name string) {
	switch {
	case p.fn != "" || p.depth != 0:
		p.fail("function %q is not defined at the top level", name)
	case name == "command":
		p.fail("a function named command would replace the prefix")
	case slices.Contains(p.defined, name):
		p.fail("function %q is defined twice", name)
	}
	p.defined = append(p.defined, name)
	p.expect("(")
	p.expect(")")
	p.newlines()
	p.expect("{")
	p.fn = name
	p.depth++
	p.list("}")
	// The context is restored before anything after the brace is read.
	if !p.is("}") {
		p.fail("unterminated function %q", name)
	}
	p.fn = ""
	p.depth--
	p.next()
}

func shPostParse(text string) (p *shPostParser, err error) {
	p = &shPostParser{src: text}
	defer func() {
		if r := recover(); r != nil {
			e, ok := r.(shPostError)
			if !ok {
				panic(r)
			}
			err = errors.New(string(e))
		}
	}()
	p.list()
	if p.peek().kind != "eof" {
		p.fail("unexpected %s", p.describe())
	}
	return p, nil
}

// anchors finds the two substitutions assigned to the token variable: the load
// (`command awk` over the stored file) and the capture (sigil-helper alone,
// shCaptureRe, shared with the R-14 check). Each is exactly one assignment with
// no command word, outside every function and loop. It returns the index of the
// first command after the load's substitution and the capture's own commands,
// which are the one place sigil-helper is not listed.
func (p *shPostParser) anchors() (after, captureFrom, captureTo int, err error) {
	loads, captures := 0, 0
	for _, c := range p.cmds {
		for _, a := range c.assigns {
			if !strings.HasPrefix(a.raw, shimTokenVar+"=") || a.from == a.to {
				continue
			}
			plain := c.fn == "" && c.loop == 0 && len(c.words) == 0
			switch {
			case plain && shimIsLoad(a.raw):
				after, loads = a.to, loads+1
			case plain && shCaptureRe.MatchString(a.raw):
				captureFrom, captureTo, captures = a.from, a.to, captures+1
			default:
				return 0, 0, 0, fmt.Errorf("cannot derive: line %d: the token variable takes a substitution that is neither the load nor the capture, or one of them is in a function or a loop", a.line)
			}
		}
	}
	if loads != 1 {
		return 0, 0, 0, fmt.Errorf("cannot derive: expected exactly one token load, found %d", loads)
	}
	if captures != 1 {
		return 0, 0, 0, fmt.Errorf("cannot derive: expected exactly one token capture, found %d", captures)
	}
	return after, captureFrom, captureTo, nil
}

// shimPostCaptureCheck returns the command names run after the load returns,
// sorted, and the violations; no violations means the list is reconciled.
func shimPostCaptureCheck(text string, listed []string) (derived, violations []string) {
	p, err := shPostParse(text)
	if err != nil {
		return nil, []string{err.Error()}
	}
	report := func(line int, format string, args ...any) {
		violations = append(violations, fmt.Sprintf("line %d: ", line)+fmt.Sprintf(format, args...))
	}

	// Every command in the script must be nameable, captured or not.
	unquote := strings.NewReplacer(`"`, "", `'`, "", `\`, "")
	for _, c := range p.cmds {
		words := c.words
		for i := 1; i < len(words); i++ {
			if arg := unquote.Replace(words[i].raw); arg == "posix" || arg == "POSIXLY_CORRECT" {
				report(c.line, "cannot derive: %q can turn posix mode off, which lets a function replace a built-in", arg)
			}
		}
		if len(words) > 0 && words[0].raw == "command" {
			words = words[1:]
			switch {
			case len(words) == 0:
				report(c.line, "cannot derive: command with no name")
			case strings.HasPrefix(words[0].raw, "-"):
				report(c.line, "cannot derive: command with an option, %q", words[0].raw)
			case words[0].raw == "command" || words[0].raw == "exec":
				report(c.line, "cannot derive: command in front of the wrapper %q", words[0].raw)
			}
		}
		if len(words) == 0 {
			continue
		}
		switch name := words[0].raw; {
		case !shPostNameRe.MatchString(name):
			report(c.line, "cannot derive: command name %q is not a literal word", name)
		case slices.Contains(shPostOpaque, name):
			report(c.line, "cannot derive: %q hides what runs from this check", name)
		}
	}
	start, captureFrom, captureTo, err := p.anchors()
	if err != nil {
		violations = append(violations, err.Error())
	}
	if len(violations) != 0 {
		return nil, violations
	}

	var queue []shPostCmd
	for i := start; i < len(p.cmds); i++ {
		if c := p.cmds[i]; c.fn == "" && (i < captureFrom || i >= captureTo) {
			queue = append(queue, c)
		}
	}
	called := map[string]bool{}
	seen := map[string]bool{}
	// check records one name; via says it is written through command.
	check := func(line int, name string, via bool) {
		seen[name] = true
		isFunction := slices.Contains(shPostExcludedFunctions, name)
		if isFunction && !via && !slices.Contains(p.defined, name) {
			report(line, "%q is excluded as the shim's own function, which it does not define", name)
		}
		if isFunction && via {
			report(line, "command skips the shim's own function %q", name)
		}
		if isFunction || slices.Contains(shPostExcludedBuiltins, name) {
			return
		}
		if !slices.Contains(listed, name) {
			report(line, "%q is not in shimPostCaptureCommands", name)
		}
		if !via && name != "command" {
			report(line, "%q is not run through command", name)
		}
	}
	for i := 0; i < len(queue); i++ {
		c := queue[i]
		words := c.words
		if len(words) == 0 {
			continue
		}
		name, via := words[0].raw, false
		if name == "command" {
			check(c.line, "command", false)
			words = words[1:]
			name, via = words[0].raw, true
		}
		check(c.line, name, via)
		if via {
			continue // command skips shell functions
		}
		// exec starts a program too: the one operand allowed is the real gh.
		if name == "exec" && len(words) > 1 && words[1].raw != `"$_sgs_real"` {
			report(c.line, "exec of %q is not the hand-off", words[1].raw)
		}
		if slices.Contains(p.defined, name) && !called[name] {
			called[name] = true
			for _, body := range p.cmds {
				if body.fn == name {
					queue = append(queue, body)
				}
			}
		}
	}
	return slices.Sorted(maps.Keys(seen)), violations
}

// R-9: the check passes the tracked script.
func TestShim_R9_PostCaptureList_CoversTheTrackedShim(t *testing.T) {
	derived, v := shimPostCaptureCheck(shimTrackedText(t), shimPostCaptureCommands)
	t.Logf("derived: %q", derived)
	if len(v) != 0 {
		t.Errorf("shimPostCaptureCommands does not reconcile with the shim:\n  %s", strings.Join(v, "\n  "))
	}
	// A derivation that found nothing would report no violation. record's mkdir is
	// reached only through record_or_warn and record; export only through command.
	for _, name := range []string{"command", "mkdir", "export", "mv", "rm"} {
		if !slices.Contains(derived, name) {
			t.Errorf("the derivation missed %q: %q", name, derived)
		}
	}
}

// The line the shim prints when a store fails.
const shimStoreFailLine = `command printf 'gh shim: store: `

// An anchor inside record, where the seeds add their line.
const shimRecordMkdirLine = `    command mkdir -p "$_sgs_dir" || exit 1` + "\n"

// R-9: each temporary copy adds a command the list lacks, or drops a `command`
// prefix, and the check names it.
func TestShim_R9_PostCaptureList_RejectsEachSeededCopy(t *testing.T) {
	inRecord := func(extra string) [][2]string {
		return [][2]string{{shimRecordMkdirLine, shimRecordMkdirLine + extra + "\n"}}
	}
	missing := func(name string) string { return `"` + name + `" is not in shimPostCaptureCommands` }
	bare := func(name string) string { return `"` + name + `" is not run through command` }
	for _, s := range []shimSeed{
		{"command cat added inside record", inRecord("command cat /dev/null"), missing("cat")},
		{"prefix dropped inside record", [][2]string{{"command mkdir -p", "mkdir -p"}}, bare("mkdir")},
		{"added in a pipeline", inRecord("command printf x | command sort"), missing("sort")},
		{"unprefixed in a pipeline", inRecord("command printf x | awk 1"), bare("awk")},
		{"added after &&", inRecord("command [ -n x ] && command sleep 0"), missing("sleep")},
		{"unprefixed after ||", inRecord("command [ -n x ] || chmod 600 x"), bare("chmod")},
		{"added inside $( )", inRecord("_sgs_x=$(command id -u)"), missing("id")},
		{"prefix dropped inside $( )", [][2]string{{"_sgs_now=$(command date", "_sgs_now=$(date"}}, bare("date")},
		{"added inside $( ) in double quotes", inRecord(`command printf '%s' "$(command uname)"`), missing("uname")},
		{"added inside a parameter expansion", inRecord(`_sgs_x=${_sgs_x-$(command tty)}`), missing("tty")},
		{"added inside arithmetic", inRecord(`_sgs_x=$((1 + $(command nproc)))`), missing("nproc")},
		{"added in a subshell", inRecord("( command ln -s a b )"), missing("ln")},
		{"added in a brace group", inRecord("{ command cut x; }"), missing("cut")},
		{"added in a case arm", inRecord("case $1 in x|y) command touch z ;; esac"), missing("touch")},
		{"added in an if condition", inRecord("if command grep x y; then :; fi"), missing("grep")},
		{"added after !", inRecord("! command cmp a b"), missing("cmp")},
		{"added behind an assignment and a redirection", inRecord("2>/dev/null LC_X=1 command od x"), missing("od")},
		{"added in a substitution in a redirection target", inRecord(`: > "$(command mktemp)"`), missing("mktemp")},
		{"prefix dropped at top level", [][2]string{{`if command [ "$_sgs_record_ok"`, `if [ "$_sgs_record_ok"`}}, bare("[")},
		{"prefix dropped in a function called by a called function", [][2]string{{`not_regular() { command [ -h`, `not_regular() { [ -h`}}, bare("[")},
		{"a new function called inside record", [][2]string{
			{"record() {\n", "helper() { command wc; }\nrecord() {\n"},
			{shimRecordMkdirLine, shimRecordMkdirLine + "helper\n"},
		}, missing("wc")},
		{"another program started through exec", inRecord("exec cat /dev/null"), `exec of "cat" is not the hand-off`},
		{"command started through exec", inRecord("exec command cat /dev/null"), `exec of "command" is not the hand-off`},
		{"a shim function run through command", inRecord(`if command not_regular "$_sgs_file"; then exit 1; fi`), `command skips the shim's own function "not_regular"`},
		{"added on the failed-store path", [][2]string{{shimStoreFailLine, "command cat /dev/null\n    " + shimStoreFailLine}}, missing("cat")},
		{"prefix dropped on the failed-store path", [][2]string{{shimStoreFailLine, strings.TrimPrefix(shimStoreFailLine, "command ")}}, bare("printf")},
		{"added between the load and the capture", [][2]string{{shimCaptureLine, "command cat /dev/null\n  " + shimCaptureLine}}, missing("cat")},
		{"the helper run after the load outside the capture", inRecord("command sigil-helper token"), missing("sigil-helper")},
		{"an excluded function name with no definition", [][2]string{{"not_regular() {", "not_regular_2() {"}}, `"not_regular" is excluded as the shim's own function, which it does not define`},
	} {
		t.Run(s.name, func(t *testing.T) {
			_, v := shimPostCaptureCheck(shimEdit(t, shimTrackedText(t), s.edits...), shimPostCaptureCommands)
			t.Logf("%s", strings.Join(v, "; "))
			if len(v) == 0 {
				t.Fatalf("the check passed a seeded copy: %s", s.name)
			}
			if !strings.Contains(strings.Join(v, "\n"), s.want) {
				t.Errorf("want %q in:\n  %s", s.want, strings.Join(v, "\n  "))
			}
		})
	}
}

// The check is about what runs after the load: an unlisted command before it
// passes. This is the control that shows the check does not reject everything.
func TestShim_R9_PostCaptureList_IgnoresACommandBeforeTheCapture(t *testing.T) {
	text := shimEdit(t, shimTrackedText(t), [2]string{shimUnsetLine, shimUnsetLine + "cat /dev/null\n"})
	if _, v := shimPostCaptureCheck(text, shimPostCaptureCommands); len(v) != 0 {
		t.Errorf("a command before the load should pass, got:\n  %s", strings.Join(v, "\n  "))
	}
}

// R-9, fail closed: what the check cannot parse or cannot name is a violation.
// Each seed sits inside record, except where its anchor says otherwise.
func TestShim_R9_PostCaptureList_FailsClosedOnWhatItCannotParse(t *testing.T) {
	inRecord := func(extra string) [][2]string {
		return [][2]string{{shimRecordMkdirLine, shimRecordMkdirLine + extra + "\n"}}
	}
	for _, s := range []shimSeed{
		{"here-document", inRecord(": <<X\ncat\nX"), "here-document"},
		{"backtick", inRecord(": `cat`"), "backtick"},
		{"backtick in double quotes", inRecord(": \"`cat`\""), "backtick"},
		{"while loop", inRecord("while cat; do :; done"), "unsupported keyword"},
		{"[[ test", inRecord("[[ -n x ]]"), "unsupported keyword"},
		{"arithmetic command", inRecord("(( x++ ))"), "arithmetic command"},
		{"line continuation", inRecord(": x \\\n y"), "line continuation"},
		{"background job", inRecord("cat &"), "background"},
		{"process substitution", inRecord(": <(cat)"), "process substitution"},
		{"ANSI-C quoting", inRecord(": $'x'"), "quoting form"},
		{"single quote in a parameter expansion", inRecord(`: "${x-'$(cat)'}"`), "parameter expansion"},
		{"$(( that is two subshells", inRecord(": $((cat); (cat))"), "arithmetic"},
		{"unterminated quote", [][2]string{{shimHandoffLine, shimHandoffLine + ": 'x\n"}}, "unterminated single quote"},
		{"backslash at the end of the script", [][2]string{{shimHandoffLine, shimHandoffLine + `: \`}}, "unterminated escape"},
		{"builtin trap before the capture", [][2]string{{shimUnsetLine, shimUnsetLine + "command builtin trap 'cat' EXIT\n"}}, "hides what runs"},
		{"a command name from a variable", inRecord(`$_sgs_x y`), "not a literal word"},
		{"a quoted command name", inRecord(`command "cat"`), "not a literal word"},
		{"command with an option", inRecord("command -p cat"), "an option"},
		{"command command", inRecord("command command cat"), "wrapper"},
		{"eval", inRecord("command eval cat"), "hides what runs"},
		{"trap before the capture", [][2]string{{shimUnsetLine, shimUnsetLine + "trap 'cat' EXIT\n"}}, "hides what runs"},
		{"a function defined twice", [][2]string{{"record() {\n", "record() { :; }\nrecord() {\n"}}, "defined twice"},
		{"a function named command", [][2]string{{"record() {\n", "command() { :; }\nrecord() {\n"}}, "function named command"},
		{"a second command in the capture", [][2]string{{`"$_sgs_repo" </dev/null)`, `"$_sgs_repo" </dev/null; command cat)`}}, "capture"},
		{"no capture", [][2]string{{shimCaptureLine, ""}}, "capture"},
		{"posix mode turned off", inRecord("set +o posix"), "posix mode"},
		{"POSIXLY_CORRECT unset before the capture", [][2]string{{shimUnsetLine, shimUnsetLine + "unset POSIXLY_CORRECT\n"}}, "posix mode"},
		{"the capture inside a for loop", [][2]string{{shimCaptureLine, "for x in 1; do\n" + shimCaptureLine + "done\n"}}, "capture"},
		{"no load", [][2]string{{"_sgs_tok=$(command awk", "_sgs_other=$(command awk"}}, "load"},
		{"the load inside a loop", [][2]string{{"  if _sgs_tok=$(command awk", "  for x in 1; do :\n  if _sgs_tok=$(command awk"}, {"then _sgs_loaded=1; fi\n", "then _sgs_loaded=1; fi\n  done\n"}}, "load"},
		{"the capture inside a function", [][2]string{{shimCaptureLine, "f\n"}, {shimUnsetLine, shimUnsetLine + "f() { " + strings.TrimSuffix(shimCaptureLine, "\n") + "; }\n"}}, "capture"},
	} {
		t.Run(s.name, func(t *testing.T) {
			_, v := shimPostCaptureCheck(shimEdit(t, shimTrackedText(t), s.edits...), shimPostCaptureCommands)
			t.Logf("%s", strings.Join(v, "; "))
			if !strings.Contains(strings.Join(v, "\n"), s.want) {
				t.Errorf("want %q in:\n  %s", s.want, strings.Join(v, "\n  "))
			}
		})
	}
}
