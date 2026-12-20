package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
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

// A function is a named function of the analysed module, with its closures,
// generic instantiations and test-build copies folded in, or a boundary
// standing for a whole dependency module.
type function struct {
	name           string
	pkg            string
	file           string
	start, end     int
	generated      bool
	test           bool // defined in a _test.go file
	boundary       bool
	entryCandidate bool // main, init, or exported API outside main and internal
}

type unresolvedCall struct {
	fn   *function
	desc string
}

type graph struct {
	functions []*function
	// callers[callee][caller] is the most certain kind of call between them.
	callers    map[*function]map[*function]callKind
	unresolved []unresolvedCall
	stats      string
}

type callKind int

// Ordered from most to least certain.
const (
	static    callKind = iota
	dynamic            // through an interface or func value; VTA traced the value
	candidate          // VTA traced no value; the type merely fits (CHA)
)

func (k callKind) String() string {
	switch k {
	case static:
		return "static"
	case dynamic:
		return "dynamic"
	case candidate:
		return "candidate"
	default:
		return fmt.Sprintf("callKind(%d)", int(k))
	}
}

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
		functions:  map[string]*function{},
		boundaries: map[string]*function{},
		in:         map[*ssa.Function][]inEdge{},
		traced:     map[ssa.CallInstruction]bool{},
		candidates: map[ssa.CallInstruction]int{},
		g:          &graph{callers: map[*function]map[*function]callKind{}},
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
		if callee := b.functionOf(fn); callee != nil && !callee.boundary {
			b.addCallers(callee, fn, static, map[*ssa.Function]bool{})
		}
	}
	b.findUnresolved(funcs)
	for _, fn := range b.functions {
		b.g.functions = append(b.g.functions, fn)
	}
	sortByName(b.g.functions)
	b.g.stats = fmt.Sprintf("indexed in %s (load %s, ssa+vta %s), %d packages, %d functions in this module",
		time.Since(began).Round(time.Millisecond), loaded.Round(time.Millisecond),
		(time.Since(began) - loaded).Round(time.Millisecond), len(prog.AllPackages()), len(b.functions))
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
	functions  map[string]*function
	boundaries map[string]*function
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

// functionOf returns the function or boundary fn belongs to, or nil for
// wrappers and thunks the compiler synthesizes: callers reach through those
// to the real caller.
func (b *builder) functionOf(fn *ssa.Function) *function {
	fn = named(fn)
	if fn.Pkg == nil || (fn.Synthetic != "" && fn.Name() != "init") {
		return nil
	}
	path := fn.Pkg.Pkg.Path()
	if !b.own[path] {
		module := b.modules[path]
		f := b.boundaries[module]
		if f == nil {
			f = &function{name: "[" + module + "]", boundary: true}
			b.boundaries[module] = f
		}
		return f
	}
	// Test builds copy a package's functions; the name identifies them all.
	pkg := strings.TrimPrefix(strings.TrimPrefix(path, b.module), "/")
	if pkg == "" {
		pkg = pathpkg.Base(path)
	}
	name := pkg + "." + fn.RelString(fn.Pkg.Pkg)
	f := b.functions[name]
	if f == nil {
		f = &function{name: name, pkg: pkg, entryCandidate: isEntryCandidate(fn)}
		if syntax := fn.Syntax(); syntax != nil {
			start, end := b.fset.Position(syntax.Pos()), b.fset.Position(syntax.End())
			f.file, f.start, f.end = start.Filename, start.Line, end.Line
			f.generated = b.generated[start.Filename]
			f.test = strings.HasSuffix(start.Filename, "_test.go")
		}
		b.functions[name] = f
	}
	return f
}

func isEntryCandidate(fn *ssa.Function) bool {
	if fn.Name() == "init" {
		return true
	}
	if fn.Pkg.Pkg.Name() == "main" {
		return fn.Name() == "main"
	}
	if strings.Contains("/"+fn.Pkg.Pkg.Path()+"/", "/internal/") {
		return false
	}
	if fn.Object() == nil || !fn.Object().Exported() {
		return false
	}
	if recv := fn.Signature.Recv(); recv != nil {
		t := recv.Type()
		if ptr, ok := t.(*types.Pointer); ok {
			t = ptr.Elem()
		}
		if named, ok := t.(*types.Named); ok {
			return named.Obj().Exported()
		}
	}
	return true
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
		if e.Caller.Func.Pkg != nil && strings.HasSuffix(e.Caller.Func.Pkg.Pkg.Path(), testMainSuffix) {
			return nil
		}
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
		if e.Caller.Func.Pkg != nil && strings.HasSuffix(e.Caller.Func.Pkg.Pkg.Path(), testMainSuffix) {
			return nil
		}
		if e.Site != nil && e.Site.Common().IsInvoke() && !b.traced[e.Site] {
			b.candidates[e.Site]++
			b.in[e.Callee.Func] = append(b.in[e.Callee.Func], inEdge{e.Caller.Func, candidate})
		}
		return nil
	})
}

// addCallers records the callers of fn, reaching through synthetic wrappers.
// A call is only as certain as the least certain hop on its path.
func (b *builder) addCallers(callee *function, fn *ssa.Function, kind callKind, seen map[*ssa.Function]bool) {
	if seen[fn] {
		return
	}
	seen[fn] = true
	for _, e := range b.in[fn] {
		pathKind := max(kind, e.kind)
		caller := b.functionOf(e.caller)
		if caller == nil {
			b.addCallers(callee, e.caller, pathKind, seen)
			continue
		}
		if caller == callee {
			continue
		}
		callers := b.g.callers[callee]
		if callers == nil {
			callers = map[*function]callKind{}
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
		enclosing := b.functionOf(fn)
		for _, block := range fn.Blocks {
			for _, instr := range block.Instrs {
				call, ok := instr.(ssa.CallInstruction)
				if !ok {
					continue
				}
				at := b.fset.Position(call.Pos())
				callee := call.Common().StaticCallee()
				_, builtin := call.Common().Value.(*ssa.Builtin)
				switch {
				case callee == nil && !b.traced[call] && !builtin:
					b.g.unresolved = append(b.g.unresolved, unresolvedCall{
						fn:   enclosing,
						desc: fmt.Sprintf("%s:%d dynamic call, no value traced: %d candidates by type", at.Filename, at.Line, b.candidates[call]),
					})
				case callee != nil && callee.Pkg != nil && callee.Pkg.Pkg.Path() == "reflect" &&
					callee.Signature.Recv() != nil && reflectCalls[callee.Name()]:
					b.g.unresolved = append(b.g.unresolved, unresolvedCall{
						fn:   enclosing,
						desc: fmt.Sprintf("%s:%d reflect.Value.%s", at.Filename, at.Line, callee.Name()),
					})
				}
			}
		}
	}
	sort.Slice(b.g.unresolved, func(i, j int) bool { return b.g.unresolved[i].desc < b.g.unresolved[j].desc })
	b.g.unresolved = dedupeUnresolved(b.g.unresolved)
}

// dedupeUnresolved drops adjacent duplicates: test builds repeat every call site.
func dedupeUnresolved(sorted []unresolvedCall) []unresolvedCall {
	out := sorted[:0]
	for i, u := range sorted {
		if i == 0 || u.desc != sorted[i-1].desc {
			out = append(out, u)
		}
	}
	return out
}

type callEdge struct {
	caller *function
	callee *function
	kind   callKind
}

type blast struct {
	touched         []*function
	reached         []*function // production callers up to entry points, touched excluded
	testCode        []*function // test code reaching the touched functions, touched excluded
	entries         []*function // entry-candidate or boundary-called functions with no production callers
	unreachable     []*function // non-entry production functions with no callers
	boundaries      []*function
	depths          map[*function]int // shortest hop count from touched functions
	edges           []callEdge        // production and boundary edges inside the blast radius
	unresolved      []string          // unresolved calls in production blast-radius functions
	otherUnresolved []string          // unresolved calls elsewhere in the module
}

// callersOf splits fn's callers into production code (functions and
// boundaries) and test code. Test code is called by production code only
// while tests run, so its callers count only when they are test code too.
func (g *graph) callersOf(fn *function) (production, testCode []*function) {
	for caller := range g.callers[fn] {
		switch {
		case caller.test:
			testCode = append(testCode, caller)
		case !fn.test:
			production = append(production, caller)
		}
	}
	sortByName(production)
	sortByName(testCode)
	return production, testCode
}

// blastRadius walks callers upward from the touched functions until it
// reaches entry points. A boundary ends a path: beyond it lies dependency
// code calling back into the module. Paths through test helpers continue, so
// tests reaching a change through them are found.
func (g *graph) blastRadius(touched []*function) blast {
	r := blast{
		touched: touched,
		depths:  map[*function]int{},
	}
	seen := map[*function]bool{}
	for _, fn := range touched {
		seen[fn] = true
		r.depths[fn] = 0
	}
	queue := append([]*function(nil), touched...)
	for len(queue) > 0 {
		fn := queue[0]
		queue = queue[1:]
		depth := r.depths[fn]
		production, testCode := g.callersOf(fn)
		if !fn.test {
			for _, caller := range production {
				r.edges = append(r.edges, callEdge{caller: caller, callee: fn, kind: g.callers[fn][caller]})
			}
		}
		calledInProduction := false
		calledByBoundary := false
		for _, caller := range append(production, testCode...) {
			calledInProduction = calledInProduction || (!caller.boundary && !caller.test)
			calledByBoundary = calledByBoundary || caller.boundary
			if seen[caller] {
				continue
			}
			seen[caller] = true
			r.depths[caller] = depth + 1
			switch {
			case caller.boundary:
				r.boundaries = append(r.boundaries, caller)
			case caller.test:
				r.testCode = append(r.testCode, caller)
				queue = append(queue, caller)
			default:
				r.reached = append(r.reached, caller)
				queue = append(queue, caller)
			}
		}
		if !fn.test && !calledInProduction {
			if fn.entryCandidate || calledByBoundary {
				r.entries = append(r.entries, fn)
			} else {
				r.unreachable = append(r.unreachable, fn)
			}
		}
	}
	for _, u := range g.unresolved {
		if u.fn != nil && !u.fn.test && seen[u.fn] {
			r.unresolved = append(r.unresolved, u.desc)
		} else {
			r.otherUnresolved = append(r.otherUnresolved, u.desc)
		}
	}
	for _, list := range [][]*function{r.reached, r.testCode, r.entries, r.unreachable, r.boundaries} {
		sortByName(list)
	}
	sort.Slice(r.edges, func(i, j int) bool {
		if r.edges[i].caller.name != r.edges[j].caller.name {
			return r.edges[i].caller.name < r.edges[j].caller.name
		}
		return r.edges[i].callee.name < r.edges[j].callee.name
	})
	return r
}

func sortByName(fns []*function) {
	sort.Slice(fns, func(i, j int) bool { return fns[i].name < fns[j].name })
}
