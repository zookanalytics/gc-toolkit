package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// A store is the files one bd store keeps: its beads, its edges, its kv rows
// and its comments. The default store is the files the STUB_* settings name. A
// store of its own sits in a directory, as a rig's sits in <path>/.beads, and
// keeps them there as beads.json, deps.txt, kv.txt and comments.json. prefix is
// the prefix of the rig whose store it is, and empty for any other store.
type store struct {
	dir                       string
	beads, deps, kv, comments string
	prefix                    string
}

// dirStore is the store a directory holds, and false when it holds none: a
// directory with no beads.json has no store of its own in the fake.
func dirStore(dir string) (store, bool) {
	if dir == "" {
		return store{}, false
	}
	beads := filepath.Join(dir, "beads.json")
	if info, err := os.Stat(beads); err != nil || !info.Mode().IsRegular() {
		return store{}, false
	}
	return store{
		dir:      dir,
		beads:    beads,
		deps:     filepath.Join(dir, "deps.txt"),
		kv:       filepath.Join(dir, "kv.txt"),
		comments: filepath.Join(dir, "comments.json"),
	}, true
}

// A rig is one entry of the rig list STUB_RIGS names, as `gc rig list --json`
// prints it. hq marks the city's own row.
type rig struct {
	name, prefix, path string
	hq                 bool
}

// rigs reads the rig list. A list that does not read names no rig, as a
// `gc rig list` that does not answer tells a caller nothing.
func (c *Call) rigs() []rig {
	path := c.getenv("STUB_RIGS")
	if path == "" {
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	v, err := Decode(data)
	if err != nil {
		return nil
	}
	o, ok := v.(*Object)
	if !ok {
		return nil
	}
	var out []rig
	for _, e := range iterate(get(o, "rigs")) {
		r, ok := e.(*Object)
		if !ok {
			continue
		}
		out = append(out, rig{
			name:   ToString(orDefault(get(r, "name"), "")),
			prefix: ToString(orDefault(get(r, "prefix"), "")),
			path:   ToString(orDefault(get(r, "path"), "")),
			hq:     ToString(orDefault(get(r, "hq"), "")) == "true",
		})
	}
	return out
}

// rigStore is the store a rig keeps at <path>/.beads, and false when the fake
// holds none there.
func rigStore(r rig) (store, bool) {
	if r.path == "" {
		return store{}, false
	}
	st, ok := dirStore(filepath.Join(r.path, ".beads"))
	st.prefix = r.prefix
	return st, ok
}

// route is the store a call acts in, picked as gc picks it: the store a raw
// bd call's --db pin names, which bd opens; else the city's own store an
// explicit --city names, the store the fake keeps at that folder's .beads or
// else the default store; else the rig an explicit --rig names; else the rig
// whose prefix the call's subject id carries, the longest such prefix; else
// the rig GC_RIG names; else the default store. A pin or a rig whose
// directory holds no store of its own is passed over, so a suite that keeps
// one store keeps every rig's beads in it. gc routes a by-id call by its
// subjects' prefix only while every subject names the same store; the fake
// reads the first subject alone.
func (c *Call) route(def store, db, city, rigName, subject string) store {
	list := c.rigs()
	if city != "" {
		st, ok := dirStore(filepath.Join(filepath.Clean(city), ".beads"))
		if !ok {
			return def
		}
		for _, r := range list {
			if r.hq {
				st.prefix = r.prefix
			}
		}
		return st
	}
	if db != "" {
		if st, ok := dirStore(filepath.Clean(db)); ok {
			for _, r := range list {
				if r.path != "" && filepath.Clean(filepath.Join(r.path, ".beads")) == st.dir {
					st.prefix = r.prefix
				}
			}
			return st
		}
	}
	byName := func(name string) (store, bool) {
		for _, r := range list {
			if name != "" && r.name == name {
				return rigStore(r)
			}
		}
		return store{}, false
	}
	if st, ok := byName(rigName); ok {
		return st
	}
	if subject != "" {
		var owner *rig
		for i, r := range list {
			if r.prefix != "" && strings.HasPrefix(subject, r.prefix+"-") && (owner == nil || len(r.prefix) > len(owner.prefix)) {
				owner = &list[i]
			}
		}
		if owner != nil {
			if st, ok := rigStore(*owner); ok {
				return st
			}
		}
	}
	if st, ok := byName(c.getenv("GC_RIG")); ok {
		return st
	}
	return def
}

// where answers `bd where`, which names the store gc routes the call to, as gc
// routes it (cmd/gc/bd_where.go): the store a raw bd call's --db pin names,
// which bd opens; else the city's own store an explicit --city names, its
// folder's .beads; else the store of the rig an explicit --rig names, a rig
// and not the city's own row; else the store of the rig whose prefix the
// call's id carries, the longest such prefix, the city's own row among them;
// else the store the call acts in (route). A rig's store is its path's .beads,
// which the fake need not keep, and a call pinned there afterwards is passed
// over to the store route picks. The default store is the city's own, which
// where names at the .beads of the folder GC_CITY_PATH names, as gc names the
// store of the city it runs in, and at the default store's own folder when
// that is unset. As gc does, it fails at exit 1 with nothing
// on stdout for a --rig that names no rig or one with no path, and for an id
// whose prefix no listed rig's begins, or whose rig has no path, while the
// list names rigs at all. With no rig list, every id is the default store's.
func (c *Call) where(def store, db, city, rigName, id string) error {
	at := func(path, prefix string) error {
		o := NewObject()
		o.Set("path", path)
		o.Set("prefix", prefix)
		c.out(Compact(o) + "\n")
		return nil
	}
	list := c.rigs()
	cityPrefix := ""
	for _, r := range list {
		if r.hq {
			cityPrefix = r.prefix
		}
	}
	switch {
	case db != "":
	case city != "":
		return at(filepath.Join(filepath.Clean(city), ".beads"), cityPrefix)
	case rigName != "":
		for _, r := range list {
			if r.name != rigName || r.hq {
				continue
			}
			if r.path == "" {
				return c.fail(1, "gc bd: rig \""+rigName+"\" is declared but has no path binding")
			}
			return at(filepath.Join(r.path, ".beads"), r.prefix)
		}
		return c.fail(1, "gc bd: rig \""+rigName+"\" not found")
	case id != "" && len(list) > 0:
		var owner *rig
		for i, r := range list {
			if r.prefix != "" && strings.HasPrefix(id, r.prefix+"-") && (owner == nil || len(r.prefix) > len(owner.prefix)) {
				owner = &list[i]
			}
		}
		if owner == nil || owner.path == "" {
			return c.fail(1, "gc bd: where "+id+": no single bound store in this city owns that id's prefix, so gc routes the id to no store")
		}
		return at(filepath.Join(owner.path, ".beads"), owner.prefix)
	}
	st := c.route(def, db, city, rigName, "")
	if st.dir != "" {
		return at(st.dir, st.prefix)
	}
	if home := c.getenv("GC_CITY_PATH"); db == "" && home != "" {
		return at(filepath.Join(filepath.Clean(home), ".beads"), cityPrefix)
	}
	return at(shellDir(st.beads)+"/.beads", st.prefix)
}

// defaultStore is the store the STUB_* settings name.
func (c *Call) defaultStore(s, d string) store {
	return store{beads: s, deps: d, kv: c.getenv("STUB_KV"), comments: c.getenv("STUB_COMMENTS")}
}

// use makes st the store the rest of the call reads and writes: the settings
// its verbs read name st's files, and its prefix is the one the store mints
// and keeps its own edges under.
func (c *Call) use(st store) {
	c.home = st
	if st.dir == "" {
		return
	}
	c.Env = withEnv(c.Env, "STUB_STORE="+st.beads, "STUB_DEPS="+st.deps, "STUB_KV="+st.kv, "STUB_COMMENTS="+st.comments)
}

// takeDB removes bd's --db flag from a raw bd call's args wherever it stands,
// as bd reads it as a flag of every command, and returns the directory it names
// and the rest.
func takeDB(args []string) (string, []string) {
	db := ""
	var rest []string
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "--db" && i+1 < len(args):
			db = args[i+1]
			i++
		case strings.HasPrefix(a, "--db="):
			db = strings.TrimPrefix(a, "--db=")
		default:
			rest = append(rest, a)
		}
	}
	return db, rest
}

// takeScope removes gc's own --city and --rig from a gc bd call's args, the
// flags gc reads wherever they stand before -- and hands bd none of
// (extractBdScopeFlags in gascity's cmd/gc/cmd_bd.go), and returns the city's
// folder, the rig's name and the rest. Everything after -- is bd's.
func takeScope(args []string) (city, rigName string, rest []string) {
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "--":
			return city, rigName, append(rest, args[i:]...)
		case a == "--city" && i+1 < len(args):
			city = args[i+1]
			i++
		case strings.HasPrefix(a, "--city="):
			city = strings.TrimPrefix(a, "--city=")
		case a == "--rig" && i+1 < len(args):
			rigName = args[i+1]
			i++
		case strings.HasPrefix(a, "--rig="):
			rigName = strings.TrimPrefix(a, "--rig=")
		default:
			rest = append(rest, a)
		}
	}
	return city, rigName, rest
}

// A storeFlag is one of bd's root flags that points a command at another bd
// store, workspace or service, which gc bd refuses (bdStoreFlags in gascity's
// cmd/gc/bd_qualified_operand.go). anyCommand refuses it on every command,
// and own names the commands that declare a flag of that name themselves in
// some bd gc pins, which keep it (bdLocalFlagPaths).
type storeFlag struct {
	long       string
	short      byte
	label      string
	anyCommand bool
	own        []string
}

var storeFlags = []storeFlag{
	{long: "remote", short: 'R', label: "-R/--remote", own: []string{"dolt pull", "dolt push", "init", "sync"}},
	{long: "directory", short: 'C', label: "-C/--directory"},
	{long: "db", label: "--db"},
	{long: "database", label: "--database", own: []string{"db-proxy-child"}},
	{long: "scope", label: "--scope", anyCommand: true},
	{long: "global", label: "--global", own: []string{"setup"}},
}

// storeFlagRefusal is gc's refusal of a gc bd call whose args, gc's own flags
// taken out, spell a store flag before --, and false for a call gc passes on.
// It is the scan gc runs on a city with no [storage] binding whose bd matches
// the tree gc pins for it only in part, as the bd this city builds does
// (bdStoreFlagFallbackScan, which doBd runs for a non-exact admission): a long
// flag is refused by its name, kept only on a command that declares its own,
// and an argument that opens with one dash is refused when its letters before
// any = hold a C or an R, a flag's separate value included. The message is
// gc's, which doBd prints on stderr before it exits 1 and runs nothing.
//
// It finds the command a long flag belongs to in the first two words that open
// with no dash, and skips only --actor's value, where gc skips the value of
// every global flag that takes one (SplitGlobalFlags in gascity's
// internal/bdflags). So a call that puts another such flag and its value ahead
// of the command, as `bd --format json setup claude --global` does, is refused
// here, though gc keeps setup's own --global.
func storeFlagRefusal(args []string) (string, bool) {
	var words []string
	for i := 0; i < len(args) && args[i] != "--"; i++ {
		switch a := args[i]; {
		case a == "--actor":
			i++
		case !strings.HasPrefix(a, "-"):
			words = append(words, a)
		}
	}
	verb, path := "", ""
	if len(words) > 0 {
		verb = words[0]
	}
	if len(words) > 1 {
		path = verb + " " + words[1]
	}
	for _, a := range args {
		if a == "--" {
			return "", false
		}
		f, ok := storeFlagToken(a)
		if !ok {
			continue
		}
		if strings.HasPrefix(a, "--") && !f.anyCommand && (slices.Contains(f.own, verb) || slices.Contains(f.own, path)) {
			continue
		}
		if f.long == "remote" {
			return "gc bd: refused: -R/--remote names another bd service, outside this city's store. Nothing was written.", true
		}
		return "gc bd: refused: " + f.label + " selects another bd store or workspace; gc bd always works on the city's own store " +
			"(use `gc bd --rig <rig>` to pick a scope). Nothing was written.", true
	}
	return "", false
}

// storeFlagToken is the store flag one argument can spell: --name or
// --name=x, or an argument that opens with one dash whose letters before any =
// hold the flag's shorthand (bdStoreFlagToken).
func storeFlagToken(a string) (storeFlag, bool) {
	if strings.HasPrefix(a, "--") {
		name, _, _ := strings.Cut(a[2:], "=")
		for _, f := range storeFlags {
			if name == f.long {
				return f, true
			}
		}
		return storeFlag{}, false
	}
	if len(a) < 2 || a[0] != '-' {
		return storeFlag{}, false
	}
	shorts, _, _ := strings.Cut(a[1:], "=")
	for _, f := range storeFlags {
		if f.short != 0 && strings.IndexByte(shorts, f.short) >= 0 {
			return f, true
		}
	}
	return storeFlag{}, false
}

// subject is the first bead id a bd call addresses, which gc routes it by: the
// id a by-id verb names, and nothing for a verb that names none, such as list,
// create or ready, or for a dep add that reads its edges from a file.
func subject(verb string, args []string) string {
	switch verb {
	case "show", "children", "update", "close", "comment", "comments":
		return firstID(args)
	case "dep":
		switch first(args) {
		case "add":
			if len(args) > 1 && strings.HasPrefix(args[1], "--file") {
				return ""
			}
			return firstID(args[1:])
		case "list", "remove", "rm":
			return firstID(args[1:])
		}
		return firstID(args)
	case "gate":
		if first(args) == "resolve" {
			return firstID(args[1:])
		}
	}
	return ""
}

// slingTarget is the rig a sling's --rig names and the bead it slings: the
// second of its words that are not flags, after the target.
func slingTarget(args []string) (rigName, bead string) {
	var words []string
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "--rig" && i+1 < len(args):
			rigName = args[i+1]
			i++
		case strings.HasPrefix(a, "--rig="):
			rigName = strings.TrimPrefix(a, "--rig=")
		case a == "--on":
			i++
		case strings.HasPrefix(a, "--"):
		default:
			words = append(words, a)
		}
	}
	if len(words) > 1 {
		bead = words[1]
	}
	return rigName, bead
}
