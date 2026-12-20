package main

import (
	"math"
	"reflect"
	"strings"
	"testing"
)

func TestParseDiff(t *testing.T) {
	longLine := "+" + strings.Repeat("x", 70*1024)
	diff := `diff --git a/a.go b/a.go
--- a/a.go
+++ b/a.go
@@ -3 +3 @@ func a() {
` + longLine + `
@@ -10,2 +10,4 @@ func b() {
@@ -20,3 +21,0 @@ func c() {
diff --git a/gone.go b/gone.go
--- a/gone.go
+++ /dev/null
@@ -1,5 +0,0 @@
`
	got, err := parseDiff("/repo", diff)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]lineRange{
		"/repo/a.go": {{3, 3}, {10, 13}, {21, 22}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestOverlaps(t *testing.T) {
	whole := []lineRange{{1, math.MaxInt}}
	if !overlaps(whole, 40, 50) || overlaps([]lineRange{{10, 12}}, 13, 20) || !overlaps([]lineRange{{10, 13}}, 13, 20) {
		t.Error("overlaps misjudges range boundaries")
	}
}

func TestBlastRadius(t *testing.T) {
	g, err := buildGraph("testdata/blast")
	if err != nil {
		t.Fatal(err)
	}
	byName := map[string]*function{}
	for _, fn := range g.functions {
		byName[fn.name] = fn
	}
	get := byName["blast.(memStore).Get"]

	callers := map[string]callKind{}
	for c, kind := range g.callers[get] {
		callers[c.name] = kind
	}
	wantCallers := map[string]callKind{"blast.(Service).Lookup": dynamic, "blast.fromUnset": candidate}
	if !reflect.DeepEqual(callers, wantCallers) {
		t.Errorf("callers of (memStore).Get = %v, want %v", callers, wantCallers)
	}

	r := g.blastRadius([]*function{get})
	if got, want := names(r.reached), []string{"blast.(Service).Lookup", "blast.fromUnset", "blast.handle", "blast.main"}; !reflect.DeepEqual(got, want) {
		t.Errorf("reached = %v, want %v", got, want)
	}
	if got, want := names(r.entries), []string{"blast.main"}; !reflect.DeepEqual(got, want) {
		t.Errorf("entries = %v, want %v", got, want)
	}
	if got, want := names(r.testCode), []string{"blast.TestLookup", "blast.lookupWithFake"}; !reflect.DeepEqual(got, want) {
		t.Errorf("testCode = %v, want %v", got, want)
	}
	// The handler closure folds into main, so net/http calls back into main.
	if got := names(r.boundaries); !reflect.DeepEqual(got, []string{"[net/http]"}) {
		t.Errorf("boundaries = %v", got)
	}
	if len(r.unreachable) > 0 {
		t.Errorf("unexpected unreachable = %v", names(r.unreachable))
	}
	if len(r.unresolved) != 1 || len(r.otherUnresolved) != 0 {
		t.Errorf("unresolved = %v, other = %v; want 1 in blast radius, 0 elsewhere", r.unresolved, r.otherUnresolved)
	}
	wantDepths := map[string]int{
		"blast.(memStore).Get":   0,
		"blast.(Service).Lookup": 1,
		"blast.fromUnset":        1,
		"blast.handle":           2,
		"blast.main":             2,
		"[net/http]":             3,
	}
	for name, want := range wantDepths {
		fn := byName[name]
		if fn == nil {
			for _, b := range r.boundaries {
				if b.name == name {
					fn = b
				}
			}
		}
		if got := r.depths[fn]; got != want {
			t.Errorf("depth(%s) = %d, want %d", name, got, want)
		}
	}
	type edgeKey struct {
		caller, callee string
		kind           callKind
	}
	var gotEdges []edgeKey
	for _, e := range r.edges {
		gotEdges = append(gotEdges, edgeKey{e.caller.name, e.callee.name, e.kind})
	}
	wantEdges := []edgeKey{
		{"[net/http]", "blast.main", dynamic},
		{"blast.(Service).Lookup", "blast.(memStore).Get", dynamic},
		{"blast.fromUnset", "blast.(memStore).Get", candidate},
		{"blast.handle", "blast.(Service).Lookup", static},
		{"blast.main", "blast.(Service).Lookup", static},
		{"blast.main", "blast.fromUnset", static},
		{"blast.main", "blast.handle", static},
	}
	if !reflect.DeepEqual(gotEdges, wantEdges) {
		t.Errorf("edges = %+v, want %+v", gotEdges, wantEdges)
	}

	// Production code calls a fake only while tests run.
	fake := g.blastRadius([]*function{byName["blast.(fakeStore).Get"]})
	if len(fake.reached)+len(fake.entries)+len(fake.boundaries) > 0 {
		t.Errorf("touched fake reaches production code: %+v", fake)
	}

	// An uncalled unexported function is unreachable, not an entry point, and
	// does not pull unrelated unresolved calls into its blast radius.
	dead := g.blastRadius([]*function{byName["blast.unused"]})
	if len(dead.entries) > 0 {
		t.Errorf("unused entries = %v, want none", names(dead.entries))
	}
	if got, want := names(dead.unreachable), []string{"blast.unused"}; !reflect.DeepEqual(got, want) {
		t.Errorf("unused unreachable = %v, want %v", got, want)
	}
	if len(dead.unresolved) != 0 || len(dead.otherUnresolved) != 1 {
		t.Errorf("unused unresolved = %v, other = %v; want 0 in blast radius, 1 elsewhere", dead.unresolved, dead.otherUnresolved)
	}
}
