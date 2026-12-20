# A function is the named function, with its closures folded in

The graph and the ledger treat a named function or method as one function: its closures, generic instantiations and the copies `go test` builds of it all fold into it, identified by package and name. This matches the unit a reader thinks in and writes a note about; closures have no name to note against, and per-instantiation entries would split one piece of source into many.

## Consequences

- Ledger entries are keyed by this identity, so changing it later orphans every note.
- A dependency calling back a closure shows as calling its enclosing function: `net/http` invoking a handler closure defined in `main` appears as `net/http` calling `main`.

## Considered Options

- One function per SSA function (closures and instantiations separate): precise call edges, but closures get names like `main$1` and a generic function needs a note per type argument.
