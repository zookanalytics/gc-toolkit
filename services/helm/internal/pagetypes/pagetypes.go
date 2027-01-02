// Package pagetypes checks the TypeScript tygo generates for a board page
// against the Go types it is generated from.
package pagetypes

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"regexp"
	"sort"
	"strings"
)

// MissingFromUnions reports each exported const in the Go files whose type is
// declared in those files but whose generated TypeScript type leaves the const
// out of its union, one line for each const.
//
// tygo, with EnumStyle "union", makes a union from a const group only when the
// first const's name starts with its type's name, and it leaves out any later
// const whose name does not. A group with a misnamed first const gives the
// type a plain alias, such as `export type NeedKind = string;`, which the page
// type-checks against nothing.
func MissingFromUnions(goFiles []string, ts []byte) ([]string, error) {
	consts, err := typedConsts(goFiles)
	if err != nil {
		return nil, err
	}
	var missing []string
	for _, typeName := range sortedKeys(consts) {
		members := unionMembers(ts, typeName)
		for _, c := range consts[typeName] {
			if !members[c] {
				missing = append(missing, fmt.Sprintf(
					"%s is missing from %s's union in the page's types: name each of %s's consts %s<Value>, because tygo makes a union only of the consts whose names start with their type's name, and only when the group's first const is named so",
					c, typeName, typeName, typeName))
			}
		}
	}
	return missing, nil
}

// typedConsts maps each type the files declare to its exported consts, in
// source order. A const with no type of its own and no value takes the type of
// the const before it in its group, as Go gives it.
func typedConsts(goFiles []string) (map[string][]string, error) {
	fset := token.NewFileSet()
	declared := map[string]bool{}
	var decls []*ast.GenDecl
	for _, path := range goFiles {
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return nil, err
		}
		for _, d := range f.Decls {
			gd, ok := d.(*ast.GenDecl)
			if !ok {
				continue
			}
			switch gd.Tok {
			case token.TYPE:
				for _, s := range gd.Specs {
					declared[s.(*ast.TypeSpec).Name.Name] = true
				}
			case token.CONST:
				decls = append(decls, gd)
			}
		}
	}
	consts := map[string][]string{}
	for _, gd := range decls {
		var typeName string
		for _, s := range gd.Specs {
			vs := s.(*ast.ValueSpec)
			switch {
			case vs.Type != nil:
				typeName = ""
				if ident, ok := vs.Type.(*ast.Ident); ok {
					typeName = ident.Name
				}
			case len(vs.Values) > 0:
				typeName = ""
			}
			if !declared[typeName] {
				continue
			}
			for _, name := range vs.Names {
				if name.IsExported() {
					consts[typeName] = append(consts[typeName], name.Name)
				}
			}
		}
	}
	return consts, nil
}

var typeofMember = regexp.MustCompile(`^typeof\s+(\w+)$`)

// unionMembers is the set of consts named by `typeof` in the generated type's
// declaration, empty when the type is a plain alias or absent.
func unionMembers(ts []byte, typeName string) map[string]bool {
	members := map[string]bool{}
	prefix := "export type " + typeName + " = "
	for _, line := range strings.Split(string(ts), "\n") {
		if !strings.HasPrefix(line, prefix) {
			continue
		}
		body := strings.TrimSuffix(strings.TrimPrefix(line, prefix), ";")
		for _, m := range strings.Split(body, "|") {
			if sub := typeofMember.FindStringSubmatch(strings.TrimSpace(m)); sub != nil {
				members[sub[1]] = true
			}
		}
	}
	return members
}

func sortedKeys(m map[string][]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
