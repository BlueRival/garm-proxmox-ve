// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 The garm-provider-proxmox Authors

// Package coderules checks the rules for this code that no linter has.
package coderules

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
)

// Check returns the places in a Go file that break a rule:
//
//   - A function never calls itself. A loop says how often it runs, and cannot
//     use up the stack.
//   - A comment never switches a linter off. .golangci.yml is the one place for
//     that.
func Check(name string, source []byte) ([]string, error) {
	files := token.NewFileSet()
	file, err := parser.ParseFile(files, name, source, parser.ParseComments)
	if err != nil {
		return nil, err
	}
	var found []string
	add := func(pos token.Pos, format string, args ...any) {
		found = append(found, fmt.Sprintf("%s: %s", files.Position(pos), fmt.Sprintf(format, args...)))
	}
	for _, group := range file.Comments {
		for _, comment := range group.List {
			if strings.HasPrefix(strings.TrimSpace(strings.TrimPrefix(comment.Text, "//")), "nolint") {
				add(comment.Pos(), "switches a linter off: change the code, or .golangci.yml")
			}
		}
	}
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		receiver := ""
		if fn.Recv != nil && len(fn.Recv.List[0].Names) == 1 {
			receiver = fn.Recv.List[0].Names[0].Name
		}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok && callsItself(call, fn, receiver) {
				add(call.Pos(), "%s calls itself: use a loop", fn.Name.Name)
			}
			return true
		})
	}
	return found, nil
}

func callsItself(call *ast.CallExpr, fn *ast.FuncDecl, receiver string) bool {
	switch f := call.Fun.(type) {
	case *ast.Ident:
		return fn.Recv == nil && f.Name == fn.Name.Name
	case *ast.SelectorExpr:
		on, ok := f.X.(*ast.Ident)
		return ok && receiver != "" && on.Name == receiver && f.Sel.Name == fn.Name.Name
	}
	return false
}
