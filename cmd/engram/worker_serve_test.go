// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// TestServeRunsNoJob checks that engram serve has no path to a worker job,
// across every non-test Go file of the module. Only cmd/engram/worker.go
// imports internal/worker, only the worker command reaches its entry
// points, and only internal/worker calls the two job store methods. So
// serve, and every package it builds on, runs no job whatever
// ENGRAM_WORKER_JOBS and the flag say.
func TestServeRunsNoJob(t *testing.T) {
	t.Run("Serve ignores the job setting", func(t *testing.T) {
		root, err := filepath.Abs(filepath.Join("..", ".."))
		if err != nil {
			t.Fatal(err)
		}
		fset := token.NewFileSet()
		var importers, entries, jobCalls []string
		files := 0
		err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			rel, _ := filepath.Rel(root, path)
			if d.IsDir() {
				if strings.HasPrefix(d.Name(), ".") || slices.Contains([]string{"gen", "node_modules", "ui", "docs-site"}, rel) {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
			if err != nil {
				return err
			}
			files++
			for _, imp := range f.Imports {
				if p, _ := strconv.Unquote(imp.Path.Value); p == "github.com/seanb4t/engram/internal/worker" {
					importers = append(importers, rel)
				}
			}
			ast.Inspect(f, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.Ident:
					// The two entry points are cmd/engram functions.
					if (n.Name == "runWorker" || n.Name == "workerJobs") && filepath.Dir(rel) == filepath.Join("cmd", "engram") {
						entries = append(entries, fset.Position(n.Pos()).String())
					}
				case *ast.SelectorExpr:
					if n.Sel.Name == "SetServerFields" || n.Sel.Name == "ScanDueUnnoticed" {
						if dir := filepath.Dir(rel); dir != filepath.Join("internal", "worker") && dir != filepath.Join("internal", "store") {
							jobCalls = append(jobCalls, fset.Position(n.Pos()).String())
						}
					}
				}
				return true
			})
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		if files == 0 || !slices.Equal(importers, []string{filepath.Join("cmd", "engram", "worker.go")}) {
			t.Fatalf("files that import internal/worker = %v, want only cmd/engram/worker.go", importers)
		}
		for _, pos := range entries {
			if !strings.Contains(pos, filepath.Join("cmd", "engram", "worker.go")+":") {
				t.Fatalf("a worker entry point is referenced at %s: only the worker command may run a job", pos)
			}
		}
		if len(entries) != 4 {
			t.Fatalf("worker entry point references = %v, want the two declarations and the two calls in worker.go", entries)
		}
		if len(jobCalls) != 0 {
			t.Fatalf("job store methods are called outside internal/worker and internal/store: %v", jobCalls)
		}
	})
}
