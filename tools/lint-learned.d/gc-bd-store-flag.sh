#!/usr/bin/env bash
# gc-bd-store-flag.sh — a `gc bd` call names its store by `--rig <name>`, or
# the city's own store by `--city <dir>`, never by a flag Gas City refuses.
#
# Gas City's gc bd refuses each of bd's root flags that selects another store,
# workspace or service, before `--` and in any spelling: -C/--directory, --db,
# --database, --global, --scope and -R/--remote (bdOtherServiceRefusal and
# bdStoreFlags in its cmd/gc/bd_qualified_operand.go). It exits 1 and writes
# nothing. A command that declares its own flag of that name keeps it, which is
# --remote on dolt pull, dolt push, init and sync, --global on setup, and
# --database on db-proxy-child (bdLocalFlagPaths). No command keeps --scope.
# The rule is Gas City's, so it takes no waiver.
#
# Scanned: *.sh, non-test *.go, and the code of *.md and *.toml, which is their
# fences (``` and `# >>>`…`# <<<` markers), their inline code spans and a TOML
# exec line. Prose outside code quotes a command rather than giving it.
#
# A command is a word that ends in gc (gc, "$GC", $BIN/gc), gc's own --rig or
# --city, then bd. A call to a shell function that hands its own arguments
# ("$@") to such a command, or to another such function, is one too. Those
# functions are read from the shell files given and from the libraries they
# source from their own directory. A command's first word is a flag, an
# expansion, a placeholder or a bd verb, so a sentence about gc bd is not a
# command. Its words run to the first unquoted `;`, `&`, `|`, backtick or
# unmatched `)`, to the closing quote of the Go string or TOML value that holds
# it, and on across a continued line. Quoted text is scanned too, because a
# message or a remedy that gives a command is text a person or an agent types.
# In Go, a line of string literals that holds "bd" and then a refused flag is
# an argv, and a finding. A finding names the line that holds the flag.
#
# Skipped: this directory, specs/ (records that quote the shape), generated/
# (renders, reported at their source), and test code: *.test.sh, *_test.go,
# *.stub.sh, testdata/ and the fake gc in services/gctk/internal/gcbd/fakegc.
# A suite passes a refused flag on purpose, to show the refusal, and
# gc-bd.stub.sh and the fake gc refuse one as gc does.
#
# Exit: 0 clean, 1 findings as `<file>:<line>: <message>`, 2 when a file cannot
# be scanned.

set -uo pipefail
# Bytes, not characters: the flags are ASCII, and macOS awk stops at a
# multibyte character in a UTF-8 locale.
export LC_ALL=C

# bd's commands and aliases in the inventories gc pins (its
# internal/bdflags/inventory), and gc bd's own release-if-current. A verb this
# list lacks leaves a call unjudged, never a sentence judged as a call.
VERBS='admin ado asbuilt assign audit auth backup batch bdp blocked bootstrap
branch call children close codex-hook comment comments compact companion
completion config conflicts connect context cook count create create-form
cursor-hook db-proxy-child defer delete dep diff disconnect doctor dolt done
duplicate duplicates edit epic events export federation find-dups
find-duplicates flatten forget formula gate gc getToken github gitlab graph hb
heartbeat help history hooks human import info init init-safety jira kv label
linear link lint list login logout mail memories merge-slot metrics migrate
migrate-issues migrate-personal mol new note notion observer onboard orphans
ping preflight prime priority profile promote protomolecule provenance prune
pull purge q query quickstart ready recall reclaim recompute-blocked reflect
release-if-current remember remote rename rename-prefix reopen repo restore
rules schema search send-metrics serve set-state setup ship show sql stale
state stats status statuses stdlib supersede swarm sync tag todo types unclaim
undefer update upgrade vc version versions view where whoami worktree'
VERBS="${VERBS//$'\n'/ }"   # awk -v takes no newline

# The spelling of a gc bd command, shared by both programs below: a word that
# ends in gc, gc's own scope flags, then bd.
GCBD='[^[:space:]]*[Gg][Cc]["\047}]*[[:space:]]+((--rig|--city)(=[^[:space:]]+|[[:space:]]+[^[:space:]]+)[[:space:]]+)*bd([[:space:]]|$)'

# Prints `W <name>` for each shell function whose body hands "$@" to a gc bd
# command or to a function in `wraps`, and `L <path>` for each library a file
# sources from its own directory. A function closes at a `}` with its own
# indent, or on its definition line.
WRAP_AWK='
BEGIN {
    WRAPRE = (wraps == "") ? "" : "(^|[^[:alnum:]_.$/-])(" wraps ")([[:space:]]|$)"
}
function runs(s) {
    return s ~ /\$\{?@/ && (s ~ GCBD || (WRAPRE != "" && s ~ WRAPRE))
}
FNR == 1 {
    top = 0; dir = FILENAME
    if (dir ~ /\//) sub(/\/[^\/]*$/, "/", dir); else dir = ""
}
{
    line = $0
    if (line ~ /^[[:space:]]*(\.|source)[[:space:]]+["$.\/]/ && match(line, /[[:alnum:]_.-]+\.sh/)) {
        lib = line
        while (match(lib, /[[:alnum:]_.-]+\.sh/)) { last = substr(lib, RSTART, RLENGTH); lib = substr(lib, RSTART + RLENGTH) }
        print "L " dir last
    }
    if (match(line, /^[[:space:]]*(function[[:space:]]+)?[[:alpha:]_][[:alnum:]_]*[[:space:]]*\(\)[[:space:]]*\{/)) {
        def = substr(line, 1, RLENGTH); body = substr(line, RLENGTH + 1)
        name = def; sub(/^[[:space:]]*(function[[:space:]]+)?/, "", name); sub(/[[:space:]]*\(.*/, "", name)
        ind = def; sub(/[^[:space:]].*/, "", ind)
        if (body ~ /\}[[:space:];]*$/) { if (runs(body)) print "W " name; next }
        stack[++top] = name; sind[top] = ind; hit[top] = runs(body)
        next
    }
    if (top > 0) {
        if (runs(line)) hit[top] = 1
        if (substr(line, 1, length(sind[top]) + 1) == sind[top] "}") { if (hit[top]) print "W " stack[top]; top-- }
    }
}
'

# Prints `<line><TAB><flag>` for each command that passes a refused flag.
# `mode` is sh (every line is shell), doc (only the code of a page or a TOML
# file is) or go; `toml` is 1 for a TOML file, whose exec line is code.
SCAN_AWK='
BEGIN {
    n = split(verbs, v, /[[:space:]]+/)
    for (i = 1; i <= n; i++) if (v[i] != "") VERB[v[i]] = 1
    WRAPRE = (wraps == "") ? "" : "(^|[^[:alnum:]_.$/-])(" wraps ")([[:space:]]|$)"
    buf = ""; infence = 0; inmark = 0
}

# words splits s into the words a shell would pass, up to the first unquoted
# terminator, into W[1..nw], with the offset in s each word opens at in WP. q
# is 1 when a double quote closes the string that holds the command, as in a
# Go literal or a TOML value.
function words(s, q,   n, i, c, w, inw, ws, st, depth) {
    nw = 0; w = ""; inw = 0; st = ""; depth = 0; n = length(s)
    for (i = 1; i <= n; i++) {
        c = substr(s, i, 1)
        if (st == "s") { if (c == "\047") st = ""; else w = w c; continue }
        if (st == "d") {
            if (c == "\\") { i++; w = w substr(s, i, 1); continue }
            if (c == "\"") st = ""; else w = w c
            continue
        }
        if (c ~ /[[:space:]]/) { if (inw) { W[++nw] = w; WP[nw] = ws; w = ""; inw = 0 }; continue }
        if (c == ";" || c == "&" || c == "|" || c == "`") break
        if (c == ")" && depth == 0) break
        if (c == "#" && !inw) break
        if (c == "\"" && q) break
        if (!inw) { inw = 1; ws = i }
        if (c == "\\") { i++; w = w substr(s, i, 1); continue }
        if (c == "\"") { st = "d"; continue }
        if (c == "\047") { st = "s"; continue }
        if (c == "(") depth++
        if (c == ")") depth--
        w = w c
    }
    if (inw) { W[++nw] = w; WP[nw] = ws }
}

# flagof returns the refused flag a word spells, or "". A ${name:+...} word
# spells the flag its alternative opens with. A word that opens with one dash
# and a letter is one or more bd shorthands, and spells -R or -C when what
# follows the dash, up to any =, holds an R or a C, as -C/x, -Rx and -qC do
# (bdStoreFlagToken). A word that opens with a dash and no letter is text, not
# a flag, and the records skill says how gc bd takes such text.
function flagof(t,   f, s) {
    if (t ~ /^\$\{[[:alnum:]_]+:?\+/) sub(/^\$\{[[:alnum:]_]+:?\+/, "", t)
    if (t ~ /^--(db|directory|database|scope|global|remote)(=|$)/) { f = t; sub(/=.*/, "", f); return f }
    if (t !~ /^-[[:alpha:]]/) return ""
    s = substr(t, 2); sub(/=.*/, "", s)
    if (s ~ /R/) return "-R"
    if (s ~ /C/) return "-C"
    return ""
}

# cmdpath names the command W[1..nw] runs, as gc finds it to keep a flag the
# command declares (bdStoreFlagFallbackScan, after extractBdScopeFlags takes
# out the --rig and --city that gc reads itself): CV is the first word that
# opens with no dash, the value of --actor, --rig or --city skipped, and CP is
# CV and the next such word.
function cmdpath(   i, n) {
    CV = ""; CP = ""; n = 0
    for (i = 1; i <= nw && W[i] != "--"; i++) {
        if (W[i] == "--actor" || W[i] == "--rig" || W[i] == "--city") { i++; continue }
        if (W[i] ~ /^-/) continue
        if (++n == 1) CV = W[i]
        else { CP = CV " " W[i]; break }
    }
}

# own reports whether the command cmdpath names declares its own flag f.
function own(f) {
    if (f == "--remote") return CV ~ /^(init|sync)$/ || CP ~ /^dolt (pull|push)$/
    if (f == "--global") return CV == "setup"
    if (f == "--database") return CV == "db-proxy-child"
    return 0
}

# refused returns the first refused flag among W[1..nw], or "", and leaves its
# index in RI.
function refused(   i, f) {
    cmdpath()
    for (i = 1; i <= nw; i++) {
        if (W[i] == "--") return ""
        f = flagof(W[i])
        if (f != "" && !own(f)) { RI = i; return f }
    }
    return ""
}

# nextcmd finds the first command in s, a gc bd spelling or a wrapper call,
# and leaves where it starts and how long its spelling is in CS and CL.
function nextcmd(s,   a, ra, la, b) {
    a = match(s, GCBD); ra = RSTART; la = RLENGTH
    b = (WRAPRE == "") ? 0 : match(s, WRAPRE)
    if (a && (!b || ra <= RSTART)) { CS = ra; CL = la; return 1 }
    if (b) { CS = RSTART; CL = RLENGTH; return 1 }
    return 0
}

# lineat names the line of the buffer position p, from the segment table the
# caller set: SEGP[k] opens the text of line SEGL[k].
function lineat(p,   k) {
    for (k = nseg; k > 1 && SEGP[k] > p; k--) ;
    return SEGL[k]
}

# judge reports each command in s that passes a refused flag.
function judge(s, q,   off, rest, f) {
    off = 0
    while (nextcmd(s)) {
        rest = substr(s, CS + CL)
        words(rest, q)
        if (nw > 0 && (W[1] ~ /^([-$<]|\{\{)/ || (W[1] in VERB))) {
            f = refused()
            if (f != "") print lineat(off + CS + CL - 1 + WP[RI]) "\t" f
        }
        off += CS + CL - 1; s = rest
    }
}

function one(s, q) { nseg = 1; SEGP[1] = 1; SEGL[1] = FNR; judge(s, q) }

# goargv reports a line of Go string literals that holds "bd" and then a
# refused flag.
function goargv(line,   s, n, i, j, f) {
    n = 0; s = line
    while (match(s, /"([^"\\]|\\.)*"/)) {
        L[++n] = substr(s, RSTART + 1, RLENGTH - 2)
        s = substr(s, RSTART + RLENGTH)
    }
    for (i = 1; i <= n; i++) {
        if (L[i] != "bd") continue
        nw = 0
        for (j = i + 1; j <= n; j++) W[++nw] = L[j]
        f = refused()
        if (f != "") { print FNR "\t" f; return }
    }
}

# spans judges each inline code span on a line.
function spans(line,   n, p, i) {
    n = split(line, p, "`")
    for (i = 2; i < n; i += 2) one(p[i], 0)
}

# shell folds a continued line into the command it continues, and judges the
# whole command once it ends.
function shell(line) {
    if (buf == "") nseg = 0
    SEGP[++nseg] = length(buf) + 1; SEGL[nseg] = FNR
    if (line ~ /\\$/) { sub(/\\+$/, "", line); buf = buf line " "; return }
    buf = buf line; judge(buf, 0); buf = ""
}

function flush() { if (buf != "") judge(buf, 0); buf = "" }

{
    line = $0
    if (mode == "sh") { shell(line); next }
    if (mode == "go") { goargv(line); one(line, 1); next }
    if (line ~ /^[[:space:]]*```/) { flush(); infence = !infence; next }
    if (line ~ /#[[:space:]]*>>>[[:space:]]/) { flush(); inmark = 1; next }
    if (line ~ /#[[:space:]]*<<<[[:space:]]/) { flush(); inmark = 0; next }
    if (infence || inmark) { shell(line); next }
    if (toml && line ~ /^[[:space:]]*exec[[:space:]]*=/) { one(line, 1); next }
    spans(line)
}

END { flush() }
'

# skipped <path> — whether the rule leaves a file unread.
skipped() {
    case "$1" in
        */lint-learned.d/* | */specs/* | specs/* | */generated/* | generated/*) return 0 ;;
        *.test.sh | *_test.go | *.stub.sh | */testdata/* | testdata/* | */gcbd/fakegc/*) return 0 ;;
    esac
    return 1
}

# The wrappers: read the shell files given, and the libraries they source, until
# a round finds no new function and no new library.
shells=()
for f in "$@"; do
    [ -f "$f" ] && ! skipped "$f" && case "$f" in *.sh) shells+=("$f") ;; esac
done
wraps=""
if [ "${#shells[@]}" -gt 0 ]; then
    for _ in 1 2 3 4 5 6; do
        out="$(awk -v GCBD="$GCBD" -v wraps="$wraps" "$WRAP_AWK" "${shells[@]}")" || {
            echo "gc-bd-store-flag: awk failed reading the shell files for gc bd wrappers — detector cannot scan them" >&2
            exit 2
        }
        grew=0
        while read -r kind val; do
            case "$kind" in
                W) case "|$wraps|" in *"|$val|"*) ;; *) wraps="${wraps:+$wraps|}$val"; grew=1 ;; esac ;;
                L) [ -f "$val" ] || continue
                   case " ${shells[*]} " in *" $val "*) ;; *) shells+=("$val"); grew=1 ;; esac ;;
            esac
        done <<< "$out"
        [ "$grew" -eq 1 ] || break
    done
fi

found=0
for f in "$@"; do
    [ -f "$f" ] || continue
    skipped "$f" && continue
    toml=0
    case "$f" in
        *.sh) mode='sh' ;;
        *.go) mode='go' ;;
        *.toml) mode='doc'; toml=1 ;;
        *.md) mode='doc' ;;
        *) continue ;;
    esac
    # One cheap read decides whether the file is worth a scan at all. Exit 1
    # is a file without a refused flag's spelling; anything past it is a file
    # grep could not read, which a skip would pass unscanned.
    grep -Eq -- '--(db|directory|database|scope|global|remote)([^[:alnum:]_-]|$)|(^|[^[:alnum:]_-])-([CR]|[[:alpha:]][^=[:space:]]*[CR])' "$f" 2>/dev/null; rc=$?
    [ "$rc" -eq 1 ] && continue
    if [ "$rc" -ne 0 ]; then
        echo "gc-bd-store-flag: grep failed on $f — detector cannot scan it" >&2
        exit 2
    fi
    hits="$(awk -v mode="$mode" -v toml="$toml" -v verbs="$VERBS" -v GCBD="$GCBD" -v wraps="$wraps" "$SCAN_AWK" "$f" | sort -n -u)" || {
        echo "gc-bd-store-flag: the scan of $f failed — detector cannot scan it" >&2
        exit 2
    }
    while IFS=$'\t' read -r no flag; do
        [ -n "$no" ] || continue
        echo "$f:$no: \`gc bd\` refuses $flag, which names a store, workspace or service of its own, and writes nothing; fix: name the store with --rig <name>, or the city's own with --city <dir> (rule: gc-bd-store-flag)"
        found=1
    done <<< "$hits"
done

[ "$found" -eq 0 ]
