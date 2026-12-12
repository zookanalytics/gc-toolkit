package session

import (
	"bytes"
	"fmt"
	"path"
	"strings"

	"mvdan.cc/sh/v3/expand"
	"mvdan.cc/sh/v3/syntax"
)

// Every session in a city runs as the same user on one host, so a command that
// picks the processes it stops by their name or command line reaches every
// session's processes. That includes the caller's own, whose command line
// carries its prompt and with it the pack's script names. The kill guard reads
// the command an agent types into its shell tool and refuses such a kill.

// patternKillers pick the processes they signal by a name or a command line.
var patternKillers = map[string]bool{"killall": true, "pkill": true}

// wrappers run a command that one of their later words names.
var wrappers = map[string]bool{
	"builtin": true, "command": true, "env": true, "exec": true, "nice": true,
	"nohup": true, "setsid": true, "sudo": true, "timeout": true, "xargs": true,
}

// scriptRunners run a word they are given as a script: a shell runs the one its
// -c option is given, and trap the one it is given for a signal, once that
// signal arrives or the shell exits. Which word that is depends on how each
// reads its options and their values, which differs from shell to shell, so
// every word one is given is read as a script it may run.
var scriptRunners = map[string]bool{
	"bash": true, "dash": true, "ksh": true, "sh": true, "trap": true, "zsh": true,
}

// maxScriptDepth bounds how deeply scripts given to a shell, to trap or to
// eval, and strings env splits, inside one another, are read. Text past it is
// not read, so it is held to the killers it names.
const maxScriptDepth = 4

// PatternKill names the pattern killer, pkill or killall, that a typed shell
// command runs, read as bash, and returns "" for a command that runs neither.
// Text it cannot read, such as a script that does not parse or one nested past
// its depth bound, may run either, so for that text it names the killer the
// text names.
func PatternKill(command string) string {
	return scriptKills(command, 0)
}

// PatternKillRefusal is the kill guard's reason for refusing a call that runs
// killer, which names the ways a caller stops a process it started.
func PatternKillRefusal(killer string) string {
	return fmt.Sprintf("kill-guard: refused `%s`. It picks processes by their name or command line, "+
		"and every session on this host runs as the same user, so it can stop another session's run, "+
		"or this session itself. Stop only what you started, by what you recorded when you started it: "+
		"a background task by its task id (TaskStop in Claude Code), a process by its pid (`kill <pid>`), "+
		"and a process group by its id (`kill -- -<pgid>`). To find a process you did not record, list "+
		"processes by a path only your session uses, such as your worktree "+
		"(`ps -axo pid,pgid,command | grep -F -- <path>`), and kill the pid it shows. Never pick pids by "+
		"a pattern another session's command can match, such as `pgrep -f`.", killer)
}

// scriptKills names the pattern killer a script runs anywhere in it: in a list,
// a pipeline, a subshell, a substitution, a function or a clause's body. A
// script that does not parse still runs each line bash reads before the one it
// cannot, so it is held to the killers it names.
func scriptKills(script string, depth int) string {
	if depth > maxScriptDepth {
		return namedKiller(script)
	}
	file, err := syntax.NewParser(syntax.Variant(syntax.LangBash)).Parse(strings.NewReader(script), "")
	if err != nil {
		return namedKiller(script)
	}
	found := ""
	syntax.Walk(file, func(n syntax.Node) bool {
		if call, ok := n.(*syntax.CallExpr); ok && found == "" {
			found = callKills(call.Args, depth)
		}
		return found == ""
	})
	return found
}

// callKills names the pattern killer a simple command runs, itself or through
// a wrapper. A wrapper's options take values whose count each wrapper decides,
// so every later word is read as the command it may run. So is the wrapper
// itself, since env runs a command from a string it splits.
func callKills(words []*syntax.Word, depth int) string {
	name, ok := commandName(words)
	if !ok || !wrappers[name] {
		return runs(words, depth)
	}
	if name == "command" && looksUp(words[1:]) {
		return ""
	}
	for i := range words {
		if killer := runs(words[i:], depth); killer != "" {
			return killer
		}
	}
	return ""
}

// runs names the pattern killer that the command words names runs: the
// command itself, or a call in a script it is given as a shell, as trap or as
// eval, or in the string it splits as env. A command whose name is built as it
// runs can be any of them, so it is held to the killers its words name.
func runs(words []*syntax.Word, depth int) string {
	name, ok := commandName(words)
	switch {
	case !ok:
		return namedKiller(wordsText(words))
	case patternKillers[name]:
		return name
	case scriptRunners[name]:
		for i := 1; i < len(words); i++ {
			if killer := givenScriptKills(words[i:i+1], depth); killer != "" {
				return killer
			}
		}
	case name == "env":
		return envSplitKills(words, depth)
	case name == "eval":
		args := words[1:]
		if len(args) > 0 {
			// eval drops a first word of --, which ends a builtin's options.
			if s, ok := literal(args[0]); ok && s == "--" {
				args = args[1:]
			}
		}
		return givenScriptKills(args, depth)
	}
	return ""
}

// givenScriptKills names the pattern killer in the script words give a shell,
// trap or eval, joined by spaces as eval joins them. An expansion in them puts
// its value into the script as the call runs, and that value can hold any
// script, so the guard cannot read it. The expansion stands in the script as
// one opaque word, and its own text, such as a default value or a command
// substitution, is held to the killers it names.
func givenScriptKills(words []*syntax.Word, depth int) string {
	var hidden bytes.Buffer
	printer := syntax.NewPrinter()
	parts := make([]string, 0, len(words))
	for _, w := range words {
		s, _ := wordText(w, func(p syntax.WordPart) string {
			_ = printer.Print(&hidden, p)
			hidden.WriteByte('\n')
			return opaqueWord
		})
		parts = append(parts, s)
	}
	if killer := scriptKills(strings.Join(parts, " "), depth+1); killer != "" {
		return killer
	}
	return namedKiller(hidden.String())
}

// commandName is the base name of the command words names, when its first
// word reads the same however the call runs.
func commandName(words []*syntax.Word) (string, bool) {
	if len(words) == 0 {
		return "", false
	}
	s, ok := literal(words[0])
	if !ok || s == "" {
		return "", false
	}
	return path.Base(s), true
}

// envSplitKills names the pattern killer an env call runs through a string
// its -S option is given. env splits that string into more of its own
// arguments, so the call is read again with the string's words in its place.
func envSplitKills(words []*syntax.Word, depth int) string {
	if depth >= maxScriptDepth {
		return namedKiller(wordsText(words))
	}
	for i := 1; i < len(words); i++ {
		split, next, ok := splitString(words, i)
		if !ok {
			continue
		}
		call := append([]*syntax.Word{words[0]}, envSplit(split)...)
		if killer := callKills(append(call, words[next:]...), depth+1); killer != "" {
			return killer
		}
	}
	return ""
}

// splitString is the string words[i] gives env to split, and the index of the
// word after it, when words[i] is an option that gives one: a cluster of short
// options that holds S, or --split-string or a prefix of it, which GNU env
// takes. The string is the rest of the option's own word, or else the next
// word.
func splitString(words []*syntax.Word, i int) (string, int, bool) {
	opt := envText(words[i])
	switch {
	case strings.HasPrefix(opt, "--"):
		name, value, attached := strings.Cut(opt[2:], "=")
		if name == "" || !strings.HasPrefix("split-string", name) {
			return "", 0, false
		}
		if attached {
			return value, i + 1, true
		}
	case strings.HasPrefix(opt, "-") && strings.Contains(opt, "S"):
		if _, value, _ := strings.Cut(opt, "S"); value != "" {
			return value, i + 1, true
		}
	default:
		return "", 0, false
	}
	if i+1 < len(words) {
		return envText(words[i+1]), i + 2, true
	}
	return "", 0, false
}

// envSplit is the words env makes of a string its -S option is given, by the
// rules env(1) gives: split at white space outside quotes and at \_ outside
// double quotes, with quotes removed and backslash escapes resolved, up to a #
// that starts a word or a \c. GNU env splits at any white space and macOS's at
// a space or a tab, so this splits as GNU does. A ${NAME} part stands as an
// expansion, whose value is known only as the call runs. An escape env refuses,
// such as \p, stands for its character.
func envSplit(s string) []*syntax.Word {
	var (
		words  []*syntax.Word
		lit    strings.Builder
		sep    = true
		sq, dq bool
	)
	flush := func() {
		if lit.Len() > 0 {
			w := words[len(words)-1]
			w.Parts = append(w.Parts, &syntax.SglQuoted{Value: lit.String()})
			lit.Reset()
		}
	}
	begin := func() {
		if sep {
			if len(words) > 0 {
				flush()
			}
			words = append(words, &syntax.Word{})
			sep = false
		}
	}
	put := func(b byte) { begin(); lit.WriteByte(b) }
scan:
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c == '\'' && !dq:
			sq = !sq
			begin()
		case c == '"' && !sq:
			dq = !dq
			begin()
		case strings.IndexByte(" \t\n\v\f\r", c) >= 0 && !sq && !dq:
			sep = true
		case c == '#' && sep:
			break scan
		case c == '\\' && i+1 < len(s) && (!sq || s[i+1] == '\\' || s[i+1] == '\''):
			i++
			switch e := s[i]; {
			case e == '_' && !dq:
				sep = true
			case e == '_':
				put(' ')
			case e == 'c':
				break scan
			case strings.IndexByte("fnrtv", e) >= 0:
				put("\f\n\r\t\v"[strings.IndexByte("fnrtv", e)])
			default:
				put(e)
			}
		case c == '$' && !sq && strings.HasPrefix(s[i:], "${") && strings.IndexByte(s[i:], '}') > 2:
			end := strings.IndexByte(s[i:], '}')
			begin()
			flush()
			w := words[len(words)-1]
			w.Parts = append(w.Parts, &syntax.ParamExp{Param: &syntax.Lit{Value: s[i+2 : i+end]}})
			i += end
		default:
			put(c)
		}
	}
	if len(words) > 0 {
		flush()
	}
	return words
}

// envText is the text a word gives env, read for the string its -S option
// splits: the word's text, with each expansion standing as one opaque word,
// since its value is known only as the call runs.
func envText(w *syntax.Word) string {
	s, _ := wordText(w, func(syntax.WordPart) string { return opaqueWord })
	return s
}

// opaqueWord stands in a script's text for an expansion the guard cannot know.
// It is an expansion itself, so a call it names in the script reads as one
// whose name is built as it runs.
const opaqueWord = "${_}"

// namedKiller is the pattern killer that text the guard cannot read names, the
// first when it names both. Quotes, backslashes and escaped newlines are
// dropped first, since they can split a name the shell joins, as in 'p'kill.
func namedKiller(text string) string {
	text = strings.NewReplacer("\\\n", "", `\`, "", `'`, "", `"`, "").Replace(text)
	first, at := "", len(text)
	for killer := range patternKillers {
		if i := strings.Index(text, killer); i >= 0 && i < at {
			first, at = killer, i
		}
	}
	return first
}

// wordsText is words as the command they make is typed.
func wordsText(words []*syntax.Word) string {
	var b bytes.Buffer
	printer := syntax.NewPrinter()
	for i, w := range words {
		if i > 0 {
			b.WriteByte(' ')
		}
		_ = printer.Print(&b, w)
	}
	return b.String()
}

// looksUp says whether command's options make it look a name up, as -v and -V
// do, rather than run it.
func looksUp(args []*syntax.Word) bool {
	for _, w := range args {
		s, ok := literal(w)
		if !ok || len(s) < 2 || s[0] != '-' || s == "--" {
			return false
		}
		if strings.ContainsAny(s[1:], "vV") {
			return true
		}
	}
	return false
}

// literal is a word's value when the word holds no expansion.
func literal(w *syntax.Word) (string, bool) {
	return wordText(w, nil)
}

// wordText is the text a word gives the command it is passed to, quotes and
// backslashes resolved as the shell resolves them. Each expansion stands as the
// text opaque gives for it, and with no opaque the word has no text the guard
// can know.
func wordText(w *syntax.Word, opaque func(syntax.WordPart) string) (string, bool) {
	var b strings.Builder
	expansion := func(p syntax.WordPart) bool {
		if opaque == nil {
			return false
		}
		b.WriteString(opaque(p))
		return true
	}
	for _, part := range w.Parts {
		switch p := part.(type) {
		case *syntax.Lit:
			b.WriteString(unescape(p.Value, escapedOutsideQuotes))
		case *syntax.SglQuoted:
			b.WriteString(sglQuoted(p))
		case *syntax.DblQuoted:
			for _, inner := range p.Parts {
				lit, ok := inner.(*syntax.Lit)
				if !ok {
					if !expansion(inner) {
						return "", false
					}
					continue
				}
				b.WriteString(unescape(lit.Value, escapedInDoubleQuotes))
			}
		default:
			if !expansion(p) {
				return "", false
			}
		}
	}
	return b.String(), true
}

// sglQuoted is the text a single-quoted part gives. A '...' part gives its text
// as typed. A $'...' part gives its text with its backslash escapes decoded,
// such as \n, \t and \x70, up to a decoded NUL byte, as the library's own
// expander reads it. The decode takes a config of its own, because Format with
// none writes to one the package shares.
func sglQuoted(p *syntax.SglQuoted) string {
	if !p.Dollar {
		return p.Value
	}
	s, _, _ := expand.Format(&expand.Config{}, p.Value, nil)
	s, _, _ = strings.Cut(s, "\x00")
	return s
}

// escapedOutsideQuotes says a backslash outside quotes escapes any character.
func escapedOutsideQuotes(rune) bool { return true }

// escapedInDoubleQuotes says whether a backslash inside double quotes escapes
// r, which it does only for $, `, ", \ and newline.
func escapedInDoubleQuotes(r rune) bool { return strings.ContainsRune("$`\"\\\n", r) }

// unescape resolves each backslash in s that escapes the character after it,
// as escaped says. A backslash before a newline joins two lines, so both go.
func unescape(s string, escaped func(rune) bool) string {
	if !strings.Contains(s, `\`) {
		return s
	}
	var b strings.Builder
	rs := []rune(s)
	for i := 0; i < len(rs); i++ {
		if rs[i] == '\\' && i+1 < len(rs) && escaped(rs[i+1]) {
			i++
			if rs[i] != '\n' {
				b.WriteRune(rs[i])
			}
			continue
		}
		b.WriteRune(rs[i])
	}
	return b.String()
}
