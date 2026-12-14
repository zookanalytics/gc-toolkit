package session

import (
	"strings"
	"testing"
)

// The guard refuses pkill and killall wherever a typed command runs them, and
// text it cannot read that names them. It passes a kill by a recorded pid or
// process group, text it reads that only names them, and text it cannot read
// that names neither.
func TestPatternKill(t *testing.T) {
	cases := []struct {
		name, command, want string
	}{
		// The two commands, however they are reached.
		{"pkill by command line", `pkill -f 'tools/run-tests.sh'`, "pkill"},
		{"killall by name", `killall node`, "killall"},
		{"pkill alone", `pkill`, "pkill"},
		{"a path to pkill", `/usr/bin/pkill -f x`, "pkill"},
		{"an escaped name", `\pkill -f x`, "pkill"},
		{"a quoted name", `'pkill' -f x`, "pkill"},
		{"after a cd", `cd /tmp && pkill -f 'sleep 30'`, "pkill"},
		{"after a semicolon", `true; killall -9 sleep`, "killall"},
		{"on a later line", "echo start\npkill -f x", "pkill"},
		{"in a pipeline", `pgrep -f x | xargs pkill`, "pkill"},
		{"in a subshell", `(pkill -f x)`, "pkill"},
		{"in a command substitution", `echo "$(pkill -f x)"`, "pkill"},
		{"in a backquoted substitution", "echo `pkill -f x`", "pkill"},
		{"in an assignment's substitution", `out=$(pkill -f x)`, "pkill"},
		{"in an if body", `if true; then pkill -f x; fi`, "pkill"},
		{"in a loop body", `for p in a b; do pkill -f "$p"; done`, "pkill"},
		{"in a function body", `stop() { pkill -f x; }; stop`, "pkill"},
		{"in the background", `pkill -f x &`, "pkill"},
		{"timed", `time pkill -f x`, "pkill"},
		{"negated", `! pkill -f x`, "pkill"},
		{"in an unquoted here-document's substitution", "cat <<EOF\n$(pkill -f x)\nEOF", "pkill"},
		{"behind env", `env -i PATH=/bin pkill -f x`, "pkill"},
		{"behind sudo with a valued option", `sudo -u root pkill -f x`, "pkill"},
		{"behind timeout", `timeout -k 5 30 killall node`, "killall"},
		{"behind nohup", `nohup pkill -f x &`, "pkill"},
		{"behind exec", `exec pkill -f x`, "pkill"},
		{"behind command", `command pkill -f x`, "pkill"},
		{"behind xargs with an option", `echo x | xargs -I{} pkill -f {}`, "pkill"},
		{"behind two wrappers", `nohup timeout 5 pkill -f x`, "pkill"},
		{"in a bash -c script", `bash -c 'pkill -f x'`, "pkill"},
		{"in an sh -c script", `sh -c "killall x"`, "killall"},
		{"in a zsh -lc script", `zsh -lc 'cd /tmp && pkill -f x'`, "pkill"},
		{"in a -c script with an expansion", `bash -c "pkill -f $NAME"`, "pkill"},
		{"in a -c script behind a wrapper", `timeout 60 bash -c 'pkill -f x'`, "pkill"},
		{"in a -c script inside a -c script", `bash -c "sh -c 'pkill -f x'"`, "pkill"},
		{"in a -c script after --", `bash -c -- 'pkill -f x'`, "pkill"},
		{"in a -c script after another option", `bash -c -e 'pkill -f x'`, "pkill"},
		{"in a -c script after an option's value", `bash -o pipefail -c 'pkill -f x'`, "pkill"},
		{"in a -c script after zsh's -o with its value in the word", `zsh -oerrexit -c 'pkill -f x'`, "pkill"},
		{"in a -c script after zsh's --emulate and its mode", `zsh --emulate sh -c 'pkill -f x'`, "pkill"},
		{"in a -c script after a long option typed with one dash", `bash -noprofile -c 'pkill -f x'`, "pkill"},
		{"in a script given by +c", `sh +c 'killall x'`, "killall"},
		{"in a word a shell passes to its script file", `bash script.sh -c "pkill -f x"`, "pkill"},
		{"in an eval", `eval "pkill -f x"`, "pkill"},
		{"in an eval of several words", `eval pkill -f x`, "pkill"},
		{"in an eval after --", `eval -- 'pkill -f x'`, "pkill"},
		{"in an eval of several words after --", `eval -- killall x`, "killall"},
		{"in an eval after a quoted --", `eval '--' "killall x"`, "killall"},
		{"in an eval after -- behind command", `command eval -- 'pkill -f x'`, "pkill"},
		{"in an eval behind builtin", `builtin eval 'pkill -f x'`, "pkill"},
		{"in an eval of killall behind builtin", `builtin eval 'killall x'`, "killall"},
		{"in an eval behind builtin and its --", `builtin -- eval 'pkill -f x'`, "pkill"},
		{"in an eval after -- behind builtin", `builtin eval -- killall x`, "killall"},
		{"in a trap's script", `trap 'pkill -f x' EXIT`, "pkill"},
		{"in a trap's script after --", `trap -- 'killall x' INT TERM`, "killall"},
		{"in a trap's script with an expansion", `trap "pkill -f $NAME" EXIT`, "pkill"},
		{"in a trap's script behind builtin", `builtin trap 'pkill -f x' EXIT`, "pkill"},
		{"an ANSI-C quoted name", `$'pkill' -f x`, "pkill"},
		{"an ANSI-C quoted name with an escape", `$'\x70kill' -f x`, "pkill"},
		{"on a later line of an ANSI-C quoted -c script", `bash -c $'echo starting\npkill -f x'`, "pkill"},
		{"on a later line of an ANSI-C quoted eval", `eval $'true\nkillall x'`, "killall"},
		{"in env's split string", `env -S "pkill -f x"`, "pkill"},
		{"in env's split string in the option's word", `env -S"killall node"`, "killall"},
		{"in env's long split option", `env --split-string="pkill -f x"`, "pkill"},
		{"in env's long split option's next word", `env --split-string 'pkill -f x'`, "pkill"},
		{"in env's split string after an option's value", `env -u FOO -S 'pkill -f x'`, "pkill"},
		{"in env's split string after a cluster", `env -iS 'PATH=/bin pkill -f x'`, "pkill"},
		{"after env's options in its split string", `env -S '-i PATH=/bin pkill -f x'`, "pkill"},
		{"in env's split string split at \\_", `env -S 'pkill\_-f\_x'`, "pkill"},
		{"in env's split string with a quoted part", `env -S '"pk"ill -f x'`, "pkill"},
		{"in a -c script in env's split string", `env -S 'sh -c "pkill -f x"'`, "pkill"},
		{"on a later line of a -c script in env's split string", `env -S 'sh -c "echo a\npkill -f x"'`, "pkill"},
		{"in a -c script after env's split string", `env -S 'sh -c' 'pkill -f x'`, "pkill"},
		{"in env's split string behind another wrapper", `nohup env -S 'pkill -f x'`, "pkill"},
		{"in env's split string inside another", `env -S 'env -S "pkill -f x"'`, "pkill"},

		// A kill by what the caller recorded.
		{"kill by pid", `kill 12345`, ""},
		{"kill by signal and pid", `kill -TERM 12345`, ""},
		{"kill by process group", `kill -TERM -- -4321`, ""},
		{"kill by a recorded pid", `kill "$PID"`, ""},
		{"kill a job", `kill %1`, ""},
		{"a liveness check", `kill -0 "$PID" && echo alive`, ""},

		// Text that only names the commands.
		{"a grep for pkill", `grep -rn pkill docs/`, ""},
		{"an echo of killall", `echo killall`, ""},
		{"a commit message", `git commit -m "refuse pkill; killall too"`, ""},
		{"a note", `gc bd update tk-x --append-notes "never pkill -f by pattern"`, ""},
		{"a quoted here-document body", "cat > notes.md <<'EOF'\npkill -f x\nkillall y\nEOF", ""},
		{"an unquoted here-document body", "cat > notes.md <<EOF\npkill -f x\nEOF", ""},
		{"a comment", `true # pkill -f x`, ""},
		{"a lookup by command -v", `command -v pkill`, ""},
		{"a manual page", `man pkill`, ""},
		{"a which", `which killall`, ""},
		{"an argument of a -c script", `bash -c 'echo pkill'`, ""},
		{"an argument of a shell's script file", `bash script.sh -e 'echo pkill'`, ""},
		{"an ANSI-C quoted argument", `echo $'pkill -f x'`, ""},
		{"an argument of an eval after --", `eval -- 'echo pkill'`, ""},
		{"a trap that kills by pid", `trap 'kill "$PID"' EXIT`, ""},
		{"a trap that cleans up", `trap 'rm -rf "$TMP"' EXIT INT TERM`, ""},
		{"a trap reset", `trap - EXIT`, ""},
		{"a backslash and n in a single-quoted -c script", `bash -c 'echo starting\npkill -f x'`, ""},
		{"a process listing", `ps -axo pid,pgid,command | grep -F -- /work/tree`, ""},
		{"a pgrep by worktree", `pgrep -f "/work/tree/"`, ""},
		{"a quoted argument in env's split string", `env -S 'grep -e "pkill -f"'`, ""},
		{"a comment in env's split string", `env -S 'echo hi # pkill -f x'`, ""},
		{"text after a \\c in env's split string", `env -S 'echo hi \c pkill -f x'`, ""},
		{"a value env sets", `env NOTE='pkill -f x' make check`, ""},

		// Text the guard cannot read refuses when it names either command.
		{"a command that does not parse", `pkill -f 'unterminated`, "pkill"},
		{"a -c script whose second line does not parse", `bash -c $'pkill -f x\n('`, "pkill"},
		{"a -c script of killall whose second line does not parse", `bash -c $'killall x\n('`, "killall"},
		{"an eval whose second line does not parse", `eval $'echo a\nkillall x\n('`, "killall"},
		{"a name split by quotes in a command that does not parse", `p''kill -f x; (`, "pkill"},
		{"a name split by an escaped newline in a command that does not parse", "pk\\\nill -f x; (", "pkill"},
		{"the first named in a command that does not parse", `killall a; pkill -f b; (`, "killall"},
		{"a path built as the call runs", `"$BIN/pkill" -f x`, "pkill"},
		{"a name a substitution finds", `"$(command -v killall)" node`, "killall"},
		{"a name built as the call runs, before a killer's name", `$WRAP pkill -f x`, "pkill"},
		{"a name built as the call runs, before a script", `$RUN 'killall x'`, "killall"},
		{"a name built as the call runs, in a -c script", `bash -c "$WRAP pkill -f x"`, "pkill"},
		{"a name built as the call runs, in an eval", `eval "$WRAP" killall x`, "killall"},
		{"a name built as the call runs, behind a wrapper", `timeout 60 "$BIN/pkill" -f x`, "pkill"},
		{"a path env's split string builds as the call runs", `env -S '${BIN}/pkill -f x'`, "pkill"},
		{"a default value that gives a -c script", `bash -c "${RUN:-pkill -f x}"`, "pkill"},
		{"a default value that gives an sh -c script", `sh -c "${RUN:-killall x}"`, "killall"},
		{"an unquoted default value that gives a -c script", `bash -c ${RUN:-'pkill -f x'}`, "pkill"},
		{"a default value that gives an eval", `eval "${RUN:-killall x}"`, "killall"},
		{"a default value that gives an eval of pkill", `eval -- "${RUN:-pkill -f x}"`, "pkill"},
		{"a default value that gives a trap's script", `trap "${RUN:-pkill -f x}" EXIT`, "pkill"},
		{"a default value that gives a trap's script of killall", `trap -- "${RUN:-killall x}" INT`, "killall"},
		{"a default value on a script's later line", `bash -c "echo a; ${RUN:-killall x}"`, "killall"},
		{"a default value whose script runs past the word it stands in", `bash -c "echo ${RUN:-a; pkill -f x}"`, "pkill"},
		{"a substitution that gives a -c script", `bash -c "$(printf 'pkill -f x')"`, "pkill"},
		{"a backquoted substitution that gives a -c script", "sh -c \"`printf 'killall x'`\"", "killall"},
		{"a substitution that gives an eval", `eval "$(printf 'killall x')"`, "killall"},
		{"a substitution that gives a trap's script", `trap "$(printf 'pkill -f x')" EXIT`, "pkill"},
		{"a here-document a substitution gives a -c script", "bash -c \"$(cat <<'EOF'\npkill -f x\nEOF\n)\"", "pkill"},
		{"a process substitution that gives a shell its script", `bash <(echo 'killall x')`, "killall"},

		// What the guard cannot read passes when it names neither.
		{"a name built as the call runs", `$KILLER -f x`, ""},
		{"a script called by a path built as the call runs", `"$SCRIPTS/claim-close.sh" --step review-loop`, ""},
		{"a runner built as the call runs, in a -c script", `bash -c "$RUNNER --quiet"`, ""},
		{"a script built as the call runs", `bash -c "$SCRIPT"`, ""},
		{"a name env's split string builds as the call runs", `env -S '${KILLER} -f x'`, ""},
		{"an expansion in a -c script's argument", `bash -c "echo $NAME"`, ""},
		{"an expansion in a -c script's path", `bash -c "cd $WT && go test ./..."`, ""},
		{"a default value that gives a -c script naming neither", `bash -c "${RUN:-make check}"`, ""},
		{"a substitution that gives an eval naming neither", `eval "$(ssh-agent -s)"`, ""},
		{"an expansion in a trap's script", `trap "rm -f $TMP" EXIT`, ""},
		{"a process substitution that gives a shell a script naming neither", `bash <(echo 'make check')`, ""},
		{"a default value given to a command that runs no script", `echo "${MSG:-pkill is refused}"`, ""},
		{"a substitution given to a command that runs no script", `git commit -m "$(printf 'refuse pkill')"`, ""},
		{"a command that does not parse and names neither", `echo 'unterminated`, ""},
		{"a -c script that does not parse and names neither", `bash -c $'echo a\n('`, ""},
		{"an empty command", ``, ""},
		{"a -c with no script", `bash -c`, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := PatternKill(c.command); got != c.want {
				t.Errorf("PatternKill(%q) = %q, want %q", c.command, got, c.want)
			}
		})
	}
}

// Scripts nested past the depth bound are not read, so a command cannot hold
// the guard in a parse without end, and such a script refuses when it names
// either command.
func TestPatternKillBoundsNestedScripts(t *testing.T) {
	deep := maxScriptDepth + 2
	for _, killer := range []string{"pkill", "killall"} {
		quoted, words, split := killer+" -f x", killer+" -f x", killer+" -f x"
		for range deep {
			quoted = "eval " + shellQuote(quoted)
			words = "eval " + words
		}
		for range deep - 1 {
			split = "env -S " + envQuote(split)
		}
		for name, command := range map[string]string{
			"quoted evals":        quoted,
			"evals of words":      words,
			"env's split strings": "env -S " + shellQuote(split),
		} {
			if got := PatternKill(command); got != killer {
				t.Errorf("%s nested %d deep in %s = %q, want %s", killer, deep, name, got, killer)
			}
		}
	}
	if got := PatternKill(strings.Repeat("eval ", 10000) + "echo x"); got != "" {
		t.Errorf("10000 nested evals that name neither command = %q, want \"\"", got)
	}
	shallow := "eval " + shellQuote("eval "+shellQuote("pkill -f x"))
	if got := PatternKill(shallow); got != "pkill" {
		t.Errorf("a pkill nested two scripts deep = %q, want pkill", got)
	}
}

// The refusal names the command it refused and each way to stop a process the
// caller started.
func TestPatternKillRefusalNamesTheWays(t *testing.T) {
	reason := PatternKillRefusal("killall")
	for _, want := range []string{"`killall`", "TaskStop", "`kill <pid>`", "`kill -- -<pgid>`", "`pgrep -f`"} {
		if !strings.Contains(reason, want) {
			t.Errorf("the refusal does not name %s:\n%s", want, reason)
		}
	}
}

// shellQuote quotes s as one single-quoted shell word.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// envQuote quotes s as one single-quoted word of a string env's -S option
// splits, where a backslash escapes a backslash or a single quote.
func envQuote(s string) string {
	return "'" + strings.NewReplacer(`\`, `\\`, "'", `\'`).Replace(s) + "'"
}
