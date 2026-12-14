package main

import (
	"math"
	"reflect"
	"testing"
)

func TestParseDiff(t *testing.T) {
	diff := `diff --git a/a.go b/a.go
--- a/a.go
+++ b/a.go
@@ -3 +3 @@ func a() {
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
	byName := map[string]*node{}
	for _, n := range g.nodes {
		byName[n.name] = n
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

	r := g.blastRadius([]*node{get})
	if got, want := names(r.reached), []string{"blast.(Service).Lookup", "blast.fromUnset", "blast.handle", "blast.main"}; !reflect.DeepEqual(got, want) {
		t.Errorf("reached = %v, want %v", got, want)
	}
	if got, want := names(r.entries), []string{"blast.main"}; !reflect.DeepEqual(got, want) {
		t.Errorf("entries = %v, want %v", got, want)
	}
	if got, want := names(r.tests), []string{"blast.TestLookup", "blast.lookupWithFake"}; !reflect.DeepEqual(got, want) {
		t.Errorf("tests = %v, want %v", got, want)
	}
	// The handler closure folds into main, so net/http calls back into main.
	if got := names(r.boundaries); !reflect.DeepEqual(got, []string{"[net/http]"}) {
		t.Errorf("boundaries = %v", got)
	}

	// Production code calls a fake only while tests run.
	fake := g.blastRadius([]*node{byName["blast.(fakeStore).Get"]})
	if len(fake.reached)+len(fake.entries)+len(fake.boundaries) > 0 {
		t.Errorf("touched fake reaches production code: %+v", fake)
	}
}
