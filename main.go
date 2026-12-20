// Command atlas shows what a change to a Go module touches.
//
//	atlas diff [base]
//
// lists the functions changed between base (default: the merge-base with
// main) and the working tree, and every function in the module that calls
// them, up to entry points.
package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const usage = "usage: atlas <diff|serve> [flags] [base]"

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "diff":
		err = diff(os.Args[2:])
	case "serve":
		err = serve(os.Args[2:])
	default:
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "atlas:", err)
		os.Exit(1)
	}
}

func diff(args []string) error {
	if len(args) > 1 {
		return fmt.Errorf("usage: atlas diff [base]")
	}
	baseArg := ""
	if len(args) == 1 {
		baseArg = args[0]
	}
	dir, base, g, r, err := loadDiff(baseArg)
	if err != nil {
		return err
	}
	report(os.Stdout, dir, base, g, r)
	return nil
}

func loadDiff(baseArg string) (dir, base string, g *graph, r blast, err error) {
	dir, err = os.Getwd()
	if err != nil {
		return "", "", nil, blast{}, err
	}
	root, err := git(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", "", nil, blast{}, err
	}
	if baseArg != "" {
		if strings.Contains(baseArg, "..") {
			return "", "", nil, blast{}, fmt.Errorf("atlas compares [base] against the working tree; %q looks like a range", baseArg)
		}
		base = baseArg
	} else if base, err = git(root, "merge-base", "main", "HEAD"); err != nil {
		return "", "", nil, blast{}, err
	}
	changed, err := changedLines(root, base)
	if err != nil {
		return "", "", nil, blast{}, err
	}
	g, err = buildGraph(dir)
	if err != nil {
		return "", "", nil, blast{}, err
	}

	var touched []*function
	for _, fn := range g.functions {
		if fn.file != "" && overlaps(changed[fn.file], fn.start, fn.end) {
			touched = append(touched, fn)
		}
	}
	return dir, base, g, g.blastRadius(touched), nil
}

func overlaps(ranges []lineRange, start, end int) bool {
	for _, r := range ranges {
		if r.start <= end && start <= r.end {
			return true
		}
	}
	return false
}

func report(w io.Writer, dir, base string, g *graph, r blast) {
	rel := func(file string) string {
		if p, err := filepath.Rel(dir, file); err == nil {
			return p
		}
		return file
	}
	label := func(fn *function) string {
		s := fn.name
		if fn.generated {
			s += " (generated)"
		}
		if fn.test {
			s += " (test)"
		}
		return s
	}

	fmt.Fprintf(w, "atlas diff %s\n%s\n\n", base, g.stats)
	fmt.Fprintf(w, "Touched (%d)\n", len(r.touched))
	for _, fn := range r.touched {
		fmt.Fprintf(w, "  %s  %s:%d\n", label(fn), rel(fn.file), fn.start)
		production, testCode := g.callersOf(fn)
		callers := production
		if fn.test {
			callers = testCode
		}
		if len(callers) == 0 && !fn.test {
			fmt.Fprintln(w, "    no callers found")
		}
		for _, c := range callers {
			via := ""
			switch g.callers[fn][c] {
			case dynamic:
				via = "  (via interface or func value)"
			case candidate:
				via = "  (candidate: type fits, no value traced)"
			}
			fmt.Fprintf(w, "    ← %s%s\n", label(c), via)
		}
		if !fn.test && len(testCode) > 0 {
			fmt.Fprintf(w, "    ← %d in test code\n", len(testCode))
		}
	}

	fmt.Fprintf(w, "\nBlast radius: %d transitive callers up to %d entry points\n", len(r.reached), len(r.entries))
	fmt.Fprintf(w, "  entry points: %s\n", strings.Join(names(r.entries), ", "))
	if len(r.unreachable) > 0 {
		fmt.Fprintf(w, "  unreachable from entry points: %s\n", strings.Join(names(r.unreachable), ", "))
	}
	fmt.Fprintf(w, "  called back from dependencies: %s\n", strings.Join(names(r.boundaries), ", "))
	fmt.Fprintf(w, "\nTest code reaching the change (%d)\n", len(r.testCode))
	for _, t := range r.testCode {
		fmt.Fprintf(w, "  %s\n", t.name)
	}

	fmt.Fprintf(w, "\nUnresolved in blast radius (%d): calls whose targets static analysis cannot know\n", len(r.unresolved))
	for _, u := range r.unresolved {
		fmt.Fprintf(w, "  %s\n", strings.TrimPrefix(u, dir+string(filepath.Separator)))
	}
	if len(r.otherUnresolved) > 0 {
		fmt.Fprintf(w, "\nUnresolved elsewhere in this module (%d)\n", len(r.otherUnresolved))
		for _, u := range r.otherUnresolved {
			fmt.Fprintf(w, "  %s\n", strings.TrimPrefix(u, dir+string(filepath.Separator)))
		}
	}
}

func names(fns []*function) []string {
	s := make([]string, len(fns))
	for i, fn := range fns {
		s[i] = fn.name
	}
	return s
}
