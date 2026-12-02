// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// TestServeRunsNoJob checks that engram serve has no path to a worker job.
// Only worker.go imports internal/worker, and only the worker command calls
// its entry points, so serve runs no job whatever ENGRAM_WORKER_JOBS and the
// flag say.
func TestServeRunsNoJob(t *testing.T) {
	t.Run("Serve ignores the job setting", func(t *testing.T) {
		files, err := filepath.Glob("*.go")
		if err != nil {
			t.Fatal(err)
		}
		fset := token.NewFileSet()
		var importers []string
		calls := map[string][]string{}
		for _, path := range files {
			if strings.HasSuffix(path, "_test.go") {
				continue
			}
			f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
			if err != nil {
				t.Fatalf("parse %s: %v", path, err)
			}
			for _, imp := range f.Imports {
				if p, _ := strconv.Unquote(imp.Path.Value); p == "github.com/seanb4t/engram/internal/worker" {
					importers = append(importers, path)
				}
			}
			ast.Inspect(f, func(n ast.Node) bool {
				if id, ok := n.(*ast.Ident); ok && (id.Name == "runWorker" || id.Name == "workerJobs") {
					calls[id.Name] = append(calls[id.Name], fset.Position(id.Pos()).String())
				}
				return true
			})
		}
		if len(files) == 0 || !slices.Equal(importers, []string{"worker.go"}) {
			t.Fatalf("files that import internal/worker = %v, want only worker.go", importers)
		}
		for name, at := range calls {
			for _, pos := range at {
				if !strings.HasPrefix(pos, "worker.go:") {
					t.Fatalf("%s is referenced at %s: only the worker command may run a job", name, pos)
				}
			}
		}
		if len(calls["runWorker"]) != 2 {
			t.Fatalf("runWorker references = %v, want its declaration and the worker command's RunE", calls["runWorker"])
		}
	})
}
