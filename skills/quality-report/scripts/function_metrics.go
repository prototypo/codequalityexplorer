// Print per-function metrics (length, args, nesting, complexity, has_doc) as JSON.
//
// Usage: function_metrics <dirs-or-files...>  (build first: see references/go.md)
package main

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type record struct {
	File       string `json:"file"`
	Name       string `json:"name"`
	Lineno     int    `json:"lineno"`
	Length     int    `json:"length"`
	Args       int    `json:"args"`
	Nesting    int    `json:"nesting"`
	Complexity int    `json:"complexity"`
	HasDoc     bool   `json:"has_doc"`
}

func warn(path string, err error) {
	fmt.Fprintf(os.Stderr, "warning: skipping %s: %v\n", path, err)
}

// goFilesUnder returns the .go files under root in lexical order, skipping vendor/ and testdata/; unreadable entries are warned about and skipped.
func goFilesUnder(root string) []string {
	var found []string
	// visit keeps each .go file and drops the excluded directories.
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			warn(p, err)
		case d.IsDir() && p != root && (d.Name() == "vendor" || d.Name() == "testdata"):
			return filepath.SkipDir
		case !d.IsDir() && strings.HasSuffix(p, ".go"):
			found = append(found, p)
		}
		return nil
	})
	if err != nil {
		warn(root, err)
	}
	return found
}

// sourceFiles returns the .go files for each path (a file itself, or the files under a directory); unreadable paths are warned about and skipped.
func sourceFiles(paths []string) []string {
	var found []string
	for _, raw := range paths {
		info, err := os.Stat(raw)
		switch {
		case err != nil:
			warn(raw, err)
		case info.IsDir():
			found = append(found, goFilesUnder(raw)...)
		case strings.HasSuffix(raw, ".go"):
			found = append(found, raw)
		}
	}
	return found
}

// recvName returns the type name of a method receiver, looking through pointers, parentheses and generic instantiations.
func recvName(t ast.Expr) string {
	switch x := t.(type) {
	case *ast.StarExpr:
		return recvName(x.X)
	case *ast.ParenExpr:
		return recvName(x.X)
	case *ast.IndexExpr:
		return recvName(x.X)
	case *ast.IndexListExpr:
		return recvName(x.X)
	case *ast.Ident:
		return x.Name
	}
	return ""
}

// funcName returns a function's name, written Recv.Name for a method.
func funcName(fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		return fn.Name.Name
	}
	if r := recvName(fn.Recv.List[0].Type); r != "" {
		return r + "." + fn.Name.Name
	}
	return fn.Name.Name
}

// countArgs returns the number of parameters, counting each name in a grouped declaration (a, b int) and each unnamed parameter once.
func countArgs(ft *ast.FuncType) int {
	n := 0
	for _, f := range ft.Params.List {
		n += max(len(f.Names), 1)
	}
	return n
}

// branchCost returns how much a node adds to cyclomatic complexity: 1 for each if, for, range, non-default case or select clause, && and ||.
func branchCost(n ast.Node) int {
	switch x := n.(type) {
	case *ast.IfStmt, *ast.ForStmt, *ast.RangeStmt:
		return 1
	case *ast.CaseClause:
		if x.List != nil {
			return 1
		}
	case *ast.CommClause:
		if x.Comm != nil {
			return 1
		}
	case *ast.BinaryExpr:
		if x.Op == token.LAND || x.Op == token.LOR {
			return 1
		}
	}
	return 0
}

// walker tracks nesting depth and complexity over one function body.
type walker struct {
	nesting, complexity, depth int
	stack                      []bool
	elseIf                     map[ast.Node]bool
}

// nests reports whether a node opens a nesting level; an else-if is part of its chain and does not.
func (w *walker) nests(n ast.Node) bool {
	switch x := n.(type) {
	case *ast.IfStmt:
		if e, ok := x.Else.(*ast.IfStmt); ok {
			w.elseIf[e] = true
		}
		return !w.elseIf[x]
	case *ast.ForStmt, *ast.RangeStmt, *ast.SwitchStmt, *ast.TypeSwitchStmt, *ast.SelectStmt:
		return true
	}
	return false
}

// visit is the ast.Inspect callback; it skips function literals, which are measured as their own records.
func (w *walker) visit(n ast.Node) bool {
	if n == nil {
		if w.stack[len(w.stack)-1] {
			w.depth--
		}
		w.stack = w.stack[:len(w.stack)-1]
		return true
	}
	if _, ok := n.(*ast.FuncLit); ok {
		return false
	}
	w.complexity += branchCost(n)
	opens := w.nests(n)
	w.stack = append(w.stack, opens)
	if opens {
		w.depth++
		w.nesting = max(w.nesting, w.depth)
	}
	return true
}

// fileCtx holds what measuring a function needs from its file.
type fileCtx struct {
	fset     *token.FileSet
	comments []*ast.CommentGroup
	file     string
}

// isDoc reports whether a comment group says something; directives such as //go:generate and //nolint are not documentation.
func isDoc(g *ast.CommentGroup) bool {
	for _, line := range strings.Split(g.Text(), "\n") {
		if t := strings.TrimSpace(line); t != "" && !strings.HasPrefix(t, "nolint") {
			return true
		}
	}
	return false
}

// docAbove reports whether a documenting comment ends on the line directly above line.
func (c *fileCtx) docAbove(line int) bool {
	for _, g := range c.comments {
		if c.fset.Position(g.End()).Line == line-1 && isDoc(g) {
			return true
		}
	}
	return false
}

// measure returns one function's metrics. Length includes nested function literals; nesting and complexity do not, as those are measured on their own record.
func (c *fileCtx) measure(name string, ft *ast.FuncType, body *ast.BlockStmt, pos token.Pos) record {
	w := &walker{complexity: 1, elseIf: map[ast.Node]bool{}}
	ast.Inspect(body, w.visit)
	start := c.fset.Position(pos).Line
	end := c.fset.Position(body.End()).Line
	return record{c.file, name, start, end - start + 1, countArgs(ft), w.nesting, w.complexity, c.docAbove(start)}
}

// recordsFor returns the metrics of every function, method and function literal in one file, or warns and returns nothing if the file cannot be parsed.
func recordsFor(file string) []record {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, file, nil, parser.ParseComments)
	if err != nil {
		warn(file, err)
		return nil
	}
	c := &fileCtx{fset, f.Comments, file}
	var out []record
	// collect records each function declaration and literal as it is visited.
	ast.Inspect(f, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.FuncDecl:
			if x.Body != nil {
				out = append(out, c.measure(funcName(x), x.Type, x.Body, x.Pos()))
			}
		case *ast.FuncLit:
			out = append(out, c.measure("<anonymous>", x.Type, x.Body, x.Pos()))
		}
		return true
	})
	return out
}

// main prints one JSON array of metrics for every function under the paths given as arguments.
func main() {
	results := []record{}
	for _, file := range sourceFiles(os.Args[1:]) {
		results = append(results, recordsFor(file)...)
	}
	out, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Println(string(out))
}
