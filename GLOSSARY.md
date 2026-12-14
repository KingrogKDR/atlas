# atlas

atlas shows what a change to a Go module touches and records which functions the reader has understood, so confidence in a codebase rests on evidence rather than a feeling.

## Language

### Call graph

**Function**:
A named Go function or method of the analysed module. Its closures, generic instantiations and test-build copies are part of it, not functions of their own.
_Avoid_: node, unit, symbol

**Boundary**:
A dependency module, or a standard-library package, standing in for all of its functions: calls into it and callbacks out of it end there.
_Avoid_: external node, dependency function

**Caller**:
A function or boundary that calls a function, directly or through compiler-made wrappers.

**Static call**:
A call whose target the code names directly.

**Dynamic call**:
A call through an interface or a func value whose target the analysis traced from a concrete value.
_Avoid_: indirect call, virtual call

**Candidate call**:
An interface call no value was traced to, linked to every function whose receiver type fits; possible, not proven.
_Avoid_: guess, approximate call

**Unresolved call**:
A call site whose targets static analysis cannot know: reflection, or a func value no value was traced to.
_Avoid_: unknown edge, missing call

**Test code**:
A function defined in a `_test.go` file: a test, a test helper or a fake. Production code calls it only while tests run.
_Avoid_: test, test function (for helpers and fakes)

**Generated function**:
A function in a file marked `Code generated … DO NOT EDIT.`

### Changes

**Base**:
The commit the working tree is compared against; by default where the current branch left `main`.

**Touched function**:
A function whose source lines differ between the base and the working tree.
_Avoid_: changed, modified, affected function

**Blast radius**:
The production callers of the touched functions, followed upward until entry points or boundaries. Test code reaching the change is reported beside it, never inside it.
_Avoid_: impact, affected set

**Entry point**:
A production function no other production function calls: `main`, or a callback only a boundary invokes, such as a handler.
_Avoid_: root

### Ledger

**Ledger**:
The reader's personal record of which functions they have understood.
_Avoid_: coverage, progress

**Note**:
A one-line explanation of a function, in the reader's own words. LLM text is never a note.
_Avoid_: summary, comment

**Covered**:
A function with a note written against its current source.

**Stale**:
A function whose source, or whose callee's signature, changed since its note was written. The same rule read from the callee: a signature change stales its direct callers.

**Never seen**:
A function without a note.
