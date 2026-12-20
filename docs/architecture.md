# Architecture

How atlas works inside. Terms in **bold** are defined in [GLOSSARY.md](../GLOSSARY.md); decisions in [adr/](adr/).

## The whole system

Solid: built. Dashed: planned ([#3](https://github.com/KingrogKDR/atlas/issues/3) ledger).

```mermaid
flowchart LR
    subgraph inputs[Inputs]
        repo[(Go module<br/>working tree)]
        git[(git history)]
    end

    subgraph atlas[atlas binary]
        diff[git.go<br/>changed lines]
        callgraph[graph.go<br/>call graph]
        radius[blast radius]
        ledger[(ledger<br/>SQLite)]
    end

    subgraph outputs[Outputs]
        text[atlas diff<br/>text report]
        web[atlas serve<br/>browser graph]
        editor[editor<br/>open file:line]
    end

    git --> diff
    repo --> callgraph
    diff -- touched lines --> radius
    callgraph -- functions + callers --> radius
    radius --> text
    radius --> web
    ledger -.-> web
    web -.-> ledger
    web --> editor
```

## `atlas diff`, step by step

```mermaid
sequenceDiagram
    participant U as You
    participant M as main.go
    participant G as git.go
    participant B as graph.go
    U->>M: atlas diff [base]
    M->>G: base = arg, or merge-base main HEAD
    G-->>M: {file: changed line ranges}<br/>(git diff -U0 + untracked files)
    M->>B: buildGraph(module dir)
    Note over B: load packages (tests too)<br/>→ SSA → VTA + CHA<br/>~5s on a 1.4k-function service
    B-->>M: functions, callers, unresolved calls
    M->>M: touched = functions overlapping changed lines
    M->>B: blastRadius(touched)
    B-->>M: callers, entry points, unreachable, boundaries, test code
    M-->>U: text report
```

## Building the call graph

`buildGraph` turns source into a graph of **functions** and **boundaries**.

```mermaid
flowchart TD
    load["packages.Load ./... (tests: true)<br/>source + types for the module and every dependency"]
    ssa["SSA: one exact model of every function in the program"]
    cha["CHA: an interface call may reach<br/>every type that implements it"]
    vta["VTA: follows concrete values through variables,<br/>fields and interfaces to the types actually used"]
    merge["mergeEdges<br/>VTA edges: static or dynamic<br/>CHA edges only where VTA traced nothing: candidate"]
    fold["functionOf: fold each SSA function into its function or boundary<br/>closure / generic copy / test copy → named function (ADR 0001)<br/>compiler wrapper → see through to the real caller<br/>dependency → one boundary per module or std package"]
    unresolved["findUnresolved<br/>reflection, func values traced nowhere"]
    g[("graph<br/>callers[callee][caller] = call kind")]

    load --> ssa
    ssa --> cha --> vta
    cha --> merge
    vta --> merge
    merge --> fold --> g
    ssa --> unresolved --> g
```

### How certain is a call?

Each caller edge carries the most certain kind of call between the two functions. A path through a wrapper is only as certain as its weakest hop.

| Kind | Meaning | Example |
|---|---|---|
| **static** | the code names the target | `svc.Lookup(k)` on a concrete type |
| **dynamic** | through an interface or func value; VTA traced the real value | `s.store.Get(k)` where `memStore{}` flowed into `store` |
| **candidate** | interface call with no traced value; the type merely fits | `unset.Get(k)` on a never-assigned interface variable |
| **unresolved** | no target can be known; listed, never drawn | `reflect.Value.Call`, func value from nowhere |

## The blast radius walk

Starting from the **touched functions**, walk callers upward:

```mermaid
flowchart TD
    start([touched functions]) --> pop{next function n}
    pop --> callers["callersOf(n)<br/>n is test code → only its test-code callers"]
    callers --> kind{caller is…}
    kind -- boundary --> b["record boundary<br/>stop: dependency calling back in"]
    kind -- test code --> t["record under test code<br/>keep walking: helpers lead to tests"]
    kind -- production --> p["record as caller<br/>keep walking"]
    t --> pop
    p --> pop
    pop -- no production callers --> e["entry point (main, init, exported API, boundary callback)<br/>or unreachable from entry points"]
```

On the fixture in `testdata/blast` (touched: `(memStore).Get`):

```mermaid
flowchart BT
    get["(memStore).Get<br/>touched"]
    lookup["(Service).Lookup"]
    unset["fromUnset"]
    handle["handle"]
    main["main<br/>entry point"]
    http["[net/http]<br/>boundary"]
    helper["lookupWithFake<br/>test code"]
    test["TestLookup<br/>test code"]

    get -- dynamic --> lookup
    get -. candidate .-> unset
    lookup --> handle
    lookup --> main
    unset --> main
    handle --> main
    main -- "dynamic (handler closure folded into main)" --> http
    lookup --> helper --> test
```

Arrows point from callee to caller, the direction of the walk.

## Code map

```
atlas/
├── main.go        CLI (`diff`, `serve`), matching changed lines to functions, text report
├── git.go         base → working-tree diff as changed line ranges
├── graph.go       call graph (load, SSA, VTA/CHA, folding), unresolved calls, blast radius
├── serve.go       HTTP server (`/api/graph`, `/api/source`, `/api/open`, embedded `web/`), editor open
├── web/           Cytoscape.js + ELK browser UI and vendored JS libraries
├── atlas_test.go  diff parsing, blast radius, HTTP API tests on the fixture
├── testdata/blast fixture module: every kind of call in ~40 lines
├── GLOSSARY.md    domain terms
└── docs/
    ├── architecture.md  this file
    └── adr/             decisions that are hard to reverse
```
