package main

import (
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"path/filepath"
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

func TestServeGraphAPI(t *testing.T) {
	dir, err := filepath.Abs("testdata/blast")
	if err != nil {
		t.Fatal(err)
	}
	g, err := buildGraph(dir)
	if err != nil {
		t.Fatal(err)
	}
	var get *function
	for _, fn := range g.functions {
		if fn.name == "blast.(memStore).Get" {
			get = fn
			break
		}
	}
	h := newServeHandler(dir, "main", g, g.blastRadius([]*function{get}), nil)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/graph", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/graph status = %d, want 200", rec.Code)
	}

	var resp graphResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode /api/graph: %v", err)
	}
	if resp.Base != "main" || resp.MaxDepth != 3 || resp.TransitiveCount != 4 || resp.EntryCount != 1 {
		t.Errorf("header fields = %+v", resp)
	}
	byID := map[string]apiFunction{}
	for _, fn := range resp.Functions {
		byID[fn.ID] = fn
	}
	if len(byID) != 6 {
		t.Errorf("got %d functions/boundaries, want 6: %v", len(byID), byID)
	}
	if f := byID["blast.(memStore).Get"]; !f.Touched || f.Depth != 0 || f.Package != "blast" || f.Label != "(memStore).Get" || f.File != "main.go" {
		t.Errorf("touched function = %+v", f)
	}
	if f := byID["blast.main"]; !f.EntryPoint || f.Depth != 2 {
		t.Errorf("entry function = %+v", f)
	}
	if f := byID["[net/http]"]; !f.Boundary || f.Depth != 3 {
		t.Errorf("boundary = %+v", f)
	}
	if len(resp.TestCode) != 2 || len(resp.Unresolved) != 1 || len(resp.Edges) != 7 {
		t.Errorf("counts: testCode=%d unresolved=%d edges=%d", len(resp.TestCode), len(resp.Unresolved), len(resp.Edges))
	}

	allRec := httptest.NewRecorder()
	h.ServeHTTP(allRec, httptest.NewRequest(http.MethodGet, "/api/graph?scope=all", nil))
	if allRec.Code != http.StatusOK {
		t.Fatalf("GET /api/graph?scope=all status = %d", allRec.Code)
	}
	var allResp graphResponse
	if err := json.Unmarshal(allRec.Body.Bytes(), &allResp); err != nil {
		t.Fatalf("decode all graph: %v", err)
	}
	// Whole-repo view includes blast.unused, which is not in the diff blast radius.
	foundUnused := false
	for _, fn := range allResp.Functions {
		if fn.ID == "blast.unused" {
			foundUnused = true
		}
	}
	if !foundUnused {
		t.Errorf("scope=all missing blast.unused")
	}

	srcRec := httptest.NewRecorder()
	h.ServeHTTP(srcRec, httptest.NewRequest(http.MethodGet, "/api/source?file=main.go&start=13&end=13", nil))
	if srcRec.Code != http.StatusOK || !strings.Contains(srcRec.Body.String(), "func (memStore) Get") {
		t.Errorf("GET /api/source = %d %s", srcRec.Code, srcRec.Body.String())
	}
	badSrc := httptest.NewRecorder()
	h.ServeHTTP(badSrc, httptest.NewRequest(http.MethodGet, "/api/source?file=../go.mod&start=1&end=2", nil))
	if badSrc.Code != http.StatusBadRequest {
		t.Errorf("traversal /api/source status = %d, want 400", badSrc.Code)
	}
}

func TestServeOpenAPI(t *testing.T) {
	dir, err := filepath.Abs("testdata/blast")
	if err != nil {
		t.Fatal(err)
	}
	var openedFile string
	var openedLine int
	opener := func(file string, line int) error {
		openedFile, openedLine = file, line
		return nil
	}
	h := newServeHandler(dir, "main", &graph{}, blast{}, opener)

	post := func(handler http.Handler, body string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/open", strings.NewReader(body)))
		return rec
	}

	rec := post(h, `{"file":"main.go","line":12}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("valid open status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if openedFile != filepath.Join(dir, "main.go") || openedLine != 12 {
		t.Errorf("opened (%q, %d), want (%q, 12)", openedFile, openedLine, filepath.Join(dir, "main.go"))
	}

	fallbackHandler := newServeHandler(dir, "main", &graph{}, blast{}, nil)
	rec = post(fallbackHandler, `{"file":"main.go","line":12}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"opened":false`) {
		t.Errorf("fallback response = %d %s", rec.Code, rec.Body.String())
	}

	for _, bad := range []string{`{"file":"../go.mod","line":1}`, `{"file":"/etc/passwd","line":1}`, `{"file":"main.go","line":0}`} {
		if rec := post(h, bad); rec.Code != http.StatusBadRequest {
			t.Errorf("bad body %s: status = %d, want 400", bad, rec.Code)
		}
	}
	if rec := post(h, `{"file":"missing.go","line":1}`); rec.Code != http.StatusNotFound {
		t.Errorf("missing file status = %d, want 404", rec.Code)
	}
}

func TestBuildEditorArgs(t *testing.T) {
	bin, args := buildEditorArgs("code", "/repo/a.go", 42)
	if bin != "code" || !reflect.DeepEqual(args, []string{"--goto", "/repo/a.go:42"}) {
		t.Errorf("code = %q %v", bin, args)
	}
	bin, args = buildEditorArgs("zed", "/repo/a.go", 42)
	if bin != "zed" || !reflect.DeepEqual(args, []string{"/repo/a.go:42"}) {
		t.Errorf("zed = %q %v", bin, args)
	}
	bin, args = buildEditorArgs("kitty nvim +{line} {file}", "/repo/a.go", 42)
	if bin != "kitty" || !reflect.DeepEqual(args, []string{"nvim", "+42", "/repo/a.go"}) {
		t.Errorf("template = %q %v", bin, args)
	}
}
