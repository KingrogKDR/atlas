package main

import (
	"fmt"
	"go/ast"
	"go/token"
	pathpkg "path"
	"sort"
	"strings"
	"time"

	"golang.org/x/tools/go/callgraph"
	"golang.org/x/tools/go/callgraph/cha"
	"golang.org/x/tools/go/callgraph/vta"
	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/ssa"
	"golang.org/x/tools/go/ssa/ssautil"
)

// A node is a named function of the analysed module, with its closures,
// generic instantiations and test-build copies folded in, or a boundary
// standing for a whole dependency module.
type node struct {
	name       string
	file       string
	start, end int
	generated  bool
	test       bool // defined in a _test.go file
	boundary   bool
}

type graph struct {
	nodes []*node
	// callers[callee][caller] is the most certain kind of call between them.
	callers    map[*node]map[*node]callKind
	unresolved []string
	stats      string
}

type callKind int

// Ordered from most to least certain.
const (
	static    callKind = iota
	dynamic            // through an interface or func value; VTA traced the value
	candidate          // VTA traced no value; the type merely fits (CHA)
)

// testMainSuffix marks the main packages `go test` synthesizes to run tests.
const testMainSuffix = ".test"

func buildGraph(dir string) (*graph, error) {
	began := time.Now()
	cfg := &packages.Config{
		Mode: packages.NeedName | packages.NeedFiles | packages.NeedCompiledGoFiles |
			packages.NeedImports | packages.NeedDeps | packages.NeedTypes |
			packages.NeedTypesInfo | packages.NeedSyntax | packages.NeedModule,
		Dir:   dir,
		Tests: true,
	}
	roots, err := packages.Load(cfg, "./...")
	if err != nil {
		return nil, fmt.Errorf("load packages in %s: %w", dir, err)
	}
	if packages.PrintErrors(roots) > 0 {
		return nil, fmt.Errorf("load packages in %s: type errors above", dir)
	}
	loaded := time.Since(began)

	prog, _ := ssautil.AllPackages(roots, ssa.InstantiateGenerics)
	prog.Build()
	funcs := ssautil.AllFunctions(prog)
	byType := cha.CallGraph(prog)
	traced := vta.CallGraph(funcs, byType)

	b := builder{
		fset:       prog.Fset,
		own:        map[string]bool{},
		modules:    map[string]string{},
		generated:  map[string]bool{},
		nodes:      map[string]*node{},
		boundaries: map[string]*node{},
		in:         map[*ssa.Function][]inEdge{},
		traced:     map[ssa.CallInstruction]bool{},
		candidates: map[ssa.CallInstruction]int{},
		g:          &graph{callers: map[*node]map[*node]callKind{}},
	}
	for _, p := range roots {
		if !strings.HasSuffix(p.PkgPath, testMainSuffix) {
			b.own[p.PkgPath] = true
			b.module = p.Module.Path
		}
		for _, f := range p.Syntax {
			if ast.IsGenerated(f) {
				b.generated[prog.Fset.File(f.Pos()).Name()] = true
			}
		}
	}
	packages.Visit(roots, nil, func(p *packages.Package) {
		b.modules[p.PkgPath] = p.PkgPath
		if p.Module != nil {
			b.modules[p.PkgPath] = p.Module.Path
		}
	})

	b.mergeEdges(traced, byType)
	for fn := range b.in {
		if callee := b.nodeOf(fn); callee != nil && !callee.boundary {
			b.addCallers(callee, fn, static, map[*ssa.Function]bool{})
		}
	}
	b.findUnresolved(funcs)
	for _, n := range b.nodes {
		b.g.nodes = append(b.g.nodes, n)
	}
	sortByName(b.g.nodes)
	b.g.stats = fmt.Sprintf("indexed in %s (load %s, ssa+vta %s), %d packages, %d functions in this module",
		time.Since(began).Round(time.Millisecond), loaded.Round(time.Millisecond),
		(time.Since(began) - loaded).Round(time.Millisecond), len(prog.AllPackages()), len(b.nodes))
	return b.g, nil
}

type builder struct {
	fset       *token.FileSet
	own        map[string]bool   // package path → in the analysed module
	modules    map[string]string // package path → module path, or itself in the standard library
	module     string
	generated  map[string]bool // file name → generated code
	in         map[*ssa.Function][]inEdge
	traced     map[ssa.CallInstruction]bool // sites VTA found a target for
	candidates map[ssa.CallInstruction]int  // untraced sites → CHA targets
	nodes      map[string]*node
	boundaries map[string]*node
	g          *graph
}

// named folds closures into their enclosing function and generic
// instantiations into their origin.
func named(fn *ssa.Function) *ssa.Function {
	for fn.Parent() != nil {
		fn = fn.Parent()
	}
	if origin := fn.Origin(); origin != nil {
		fn = origin
	}
	return fn
}

// nodeOf returns the node fn belongs to, or nil for wrappers and thunks the
// compiler synthesizes: callers reach through those to the real caller.
func (b *builder) nodeOf(fn *ssa.Function) *node {
	fn = named(fn)
	if fn.Pkg == nil || (fn.Synthetic != "" && fn.Name() != "init") {
		return nil
	}
	path := fn.Pkg.Pkg.Path()
	if !b.own[path] {
		module := b.modules[path]
		if strings.HasSuffix(path, testMainSuffix) {
			module = "go test"
		}
		n := b.boundaries[module]
		if n == nil {
			n = &node{name: "[" + module + "]", boundary: true}
			b.boundaries[module] = n
		}
		return n
	}
	// Test builds copy a package's functions; the name identifies them all.
	pkg := strings.TrimPrefix(strings.TrimPrefix(path, b.module), "/")
	if pkg == "" {
		pkg = pathpkg.Base(path)
	}
	name := pkg + "." + fn.RelString(fn.Pkg.Pkg)
	n := b.nodes[name]
	if n == nil {
		n = &node{name: name}
		if syntax := fn.Syntax(); syntax != nil {
			start, end := b.fset.Position(syntax.Pos()), b.fset.Position(syntax.End())
			n.file, n.start, n.end = start.Filename, start.Line, end.Line
			n.generated = b.generated[start.Filename]
			n.test = strings.HasSuffix(start.Filename, "_test.go")
		}
		b.nodes[name] = n
	}
	return n
}

type inEdge struct {
	caller *ssa.Function
	kind   callKind
}

// mergeEdges takes every VTA edge, and CHA edges only at the interface calls
// VTA found no target for: those would otherwise hide callers entirely. CHA
// matches a func value against every function of its signature, too many
// candidates to be useful, so untraced func values stay unresolved.
func (b *builder) mergeEdges(traced, byType *callgraph.Graph) {
	callgraph.GraphVisitEdges(traced, func(e *callgraph.Edge) error {
		kind := static
		if e.Site != nil {
			b.traced[e.Site] = true
			if e.Site.Common().StaticCallee() == nil {
				kind = dynamic
			}
		}
		b.in[e.Callee.Func] = append(b.in[e.Callee.Func], inEdge{e.Caller.Func, kind})
		return nil
	})
	callgraph.GraphVisitEdges(byType, func(e *callgraph.Edge) error {
		if e.Site != nil && e.Site.Common().IsInvoke() && !b.traced[e.Site] {
			b.candidates[e.Site]++
			b.in[e.Callee.Func] = append(b.in[e.Callee.Func], inEdge{e.Caller.Func, candidate})
		}
		return nil
	})
}

// addCallers records the nodes calling fn, reaching through synthetic
// wrappers. A call is only as certain as the least certain hop on its path.
func (b *builder) addCallers(callee *node, fn *ssa.Function, kind callKind, seen map[*ssa.Function]bool) {
	if seen[fn] {
		return
	}
	seen[fn] = true
	for _, e := range b.in[fn] {
		pathKind := max(kind, e.kind)
		caller := b.nodeOf(e.caller)
		if caller == nil {
			b.addCallers(callee, e.caller, pathKind, seen)
			continue
		}
		if caller == callee {
			continue
		}
		callers := b.g.callers[callee]
		if callers == nil {
			callers = map[*node]callKind{}
			b.g.callers[callee] = callers
		}
		if known, ok := callers[caller]; ok {
			pathKind = min(pathKind, known)
		}
		callers[caller] = pathKind
	}
}

// reflectCalls are the reflect.Value methods that invoke code the call graph
// cannot see.
var reflectCalls = map[string]bool{"Call": true, "CallSlice": true, "Method": true, "MethodByName": true}

// findUnresolved lists call sites in the module whose targets static analysis
// cannot know: reflective calls, and dynamic calls no value was traced to.
func (b *builder) findUnresolved(funcs map[*ssa.Function]bool) {
	for fn := range funcs {
		if fn.Pkg == nil || !b.own[fn.Pkg.Pkg.Path()] {
			continue
		}
		for _, block := range fn.Blocks {
			for _, instr := range block.Instrs {
				call, ok := instr.(ssa.CallInstruction)
				if !ok {
					continue
				}
				at := b.fset.Position(call.Pos())
				callee := call.Common().StaticCallee()
				switch {
				case callee == nil && !b.traced[call] && !isBuiltin(call):
					b.g.unresolved = append(b.g.unresolved, fmt.Sprintf("%s:%d dynamic call, no value traced: %d candidates by type", at.Filename, at.Line, b.candidates[call]))
				case callee != nil && callee.Pkg != nil && callee.Pkg.Pkg.Path() == "reflect" &&
					callee.Signature.Recv() != nil && reflectCalls[callee.Name()]:
					b.g.unresolved = append(b.g.unresolved, fmt.Sprintf("%s:%d reflect.Value.%s", at.Filename, at.Line, callee.Name()))
				}
			}
		}
	}
	sort.Strings(b.g.unresolved)
	b.g.unresolved = dedupe(b.g.unresolved)
}

func isBuiltin(call ssa.CallInstruction) bool {
	_, ok := call.Common().Value.(*ssa.Builtin)
	return ok
}

// dedupe drops adjacent duplicates: test builds repeat every call site.
func dedupe(sorted []string) []string {
	out := sorted[:0]
	for i, s := range sorted {
		if i == 0 || s != sorted[i-1] {
			out = append(out, s)
		}
	}
	return out
}

type blast struct {
	touched    []*node
	reached    []*node // production callers up to entry points, touched excluded
	tests      []*node // test code reaching the touched functions, touched excluded
	entries    []*node // production functions no production function calls
	boundaries []*node
}

// callersOf splits n's callers into production code (functions and
// boundaries) and test code. Test code is called by production code only
// while tests run, so its callers count only when they are test code too.
func (g *graph) callersOf(n *node) (production, tests []*node) {
	for caller := range g.callers[n] {
		switch {
		case caller.test:
			tests = append(tests, caller)
		case !n.test:
			production = append(production, caller)
		}
	}
	sortByName(production)
	sortByName(tests)
	return production, tests
}

// blastRadius walks callers upward from the touched functions until it
// reaches entry points. A boundary ends a path: beyond it lies dependency
// code calling back into the module. Paths through test helpers continue, so
// tests reaching a change through them are found.
func (g *graph) blastRadius(touched []*node) blast {
	r := blast{touched: touched}
	seen := map[*node]bool{}
	for _, n := range touched {
		seen[n] = true
	}
	queue := append([]*node(nil), touched...)
	for len(queue) > 0 {
		n := queue[0]
		queue = queue[1:]
		production, tests := g.callersOf(n)
		calledInProduction := false
		for _, caller := range append(production, tests...) {
			calledInProduction = calledInProduction || (!caller.boundary && !caller.test)
			if seen[caller] {
				continue
			}
			seen[caller] = true
			switch {
			case caller.boundary:
				r.boundaries = append(r.boundaries, caller)
			case caller.test:
				r.tests = append(r.tests, caller)
				queue = append(queue, caller)
			default:
				r.reached = append(r.reached, caller)
				queue = append(queue, caller)
			}
		}
		if !n.test && !calledInProduction {
			r.entries = append(r.entries, n)
		}
	}
	for _, list := range [][]*node{r.reached, r.tests, r.entries, r.boundaries} {
		sortByName(list)
	}
	return r
}

func sortByName(nodes []*node) {
	sort.Slice(nodes, func(i, j int) bool { return nodes[i].name < nodes[j].name })
}
