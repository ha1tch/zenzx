# One core under the debugger and zenscript

Updated: 2026-11-28

> **Reconciliation, 2026-11-28 (built as T-113).** Built in six stages as sections 6-7 set out;
> all stages green (build, vet, the pkg and headless suites, and the GUI/GL suite under Xvfb bar
> the pre-existing T-111 popup-shadow failure, which is unrelated). Differences from what is
> written below:
>
> - **`parseAddr`, `zenzx.ParseAddr`, `ParseFor` and `withNames` were kept as thin wrappers, not
>   deleted.** The duplication the note set out to remove is gone -- `debugcmd.parseAddr` and
>   `zenzx.ParseAddr` are now one-line calls to `debug.ParseAddr`, and `ParseFor`/`withNames`
>   hold no address or symbol logic of their own: they orchestrate which operands to resolve and
>   delegate every resolution to `Engine.Resolve`/`debug.ParseAddr`. Deleting the names as well
>   would have changed `Parse`'s signature across the HUD and REPL callers for no behavioural
>   gain; the shared-reader invariant holds either way. `ParseAddrPublic`, `parseIn`,
>   `viewAddress`, the old `nameStart`, `symtab.go`, `memCompare`/`validMemOps`/`parseMemCondition`
>   are gone as written.
> - **`debug.ResolveOperand(syms, tok)` was added** as the package-level resolver so the scheduler
>   (which has no engine) can resolve names the same way; `Engine.Operand` calls it.
> - **Two behavioural refinements surfaced in testing, both kept as the better behaviour.** (1) A
>   rebuilt program's moved symbol only follows through `sym -` then `sym FILE`, because
>   `symfile` is add-first-wins -- which is exactly the reload workflow section 3 already defines.
>   (2) An untyped `wait-mem`/`expect-mem` is a byte view, so a value over 255 is now a parse
>   error (write `u16` or `#NNN`), where the old byte-only compare silently never matched. Both
>   are in the CHANGELOG.
> - **Section 5 (saving a view) was split out to T-114** and is not built here; `View.Symbol` and
>   the re-resolution on table change (invariant 6) are built, which is what T-114 rests on.
>
> Everything below is as it was written.

The debugger's commands (`pkg/debugcmd`), zenscript's actions (`script.go`, `scheduler.go`,
`symtab.go`, `loadbin.go`) and the stop conditions the debugger alone has (`pkg/debug/stops.go`)
read the same things -- addresses, names, values, comparisons -- in three separate ways. This note
names what is invariant across them, keeps the one implementation that is already right
(`pkg/debug`), adds to it what the other two got right, and retires the rest. Nothing here is
built. It is item [T-113](../TRACKING.md) of the register, and [T-112](../TRACKING.md) (a DZRP
transport, so DeZog attaches to a running ZenZX) waits on it, since a remote surface is a fourth
reader of the same ground and should bind to one core, not grow a grammar of its own.

Decisions are made here, not deferred: sections 3 and 4 say what the defaults and the shape are.
What is built against this note is reconciled at the top of it afterwards, as the other
proposals are.

## 1. What there is

Three readers, grown in this order: `pkg/debugcmd` (the HUD and the `zendbg` CLI); zenscript,
built beside it without using it; then `pkg/debug/stops.go`, added for the HUD's `stop` command.
Read against each other rather than one at a time, they divide into four things that are one
rule each, one thing that is genuinely two jobs, and one thing none of them has.

**Addresses.** An address is a place in 64K, and the ZX convention writes it in hex. Three readers:

| | `$`/`0x` | `#` | bare | over `0xFFFF` |
|---|---|---|---|---|
| `debugcmd.parseAddr` (debugger lines, `zendbg -bin FILE:ADDR`) | hex | decimal | hex | **silently truncated** to 16 bits |
| `zenzx.ParseAddr` (`loadbin.go`: zenscript, `-bin-addr`, `-rom-at`) | hex | -- | **decimal** | refused |
| `symfile.Table` (zentools, via `pkg/debug`) | reads files, not typed tokens | | | |

Two findings. The bare default disagrees, and the disagreement is already user-facing: `zendbg
-bin game.bin:8000` loads at `0x8000` and `zenzx -bin-addr 8000` at `8000` decimal -- the same
family of programs, two meanings for one spelling. And `debugcmd.parseAddr` parses 32 bits and
casts to `uint16`, so `mem 12345` reads `0x2345` without a word; zenscript's reader has the range
check the debugger's lacks. That check is the one thing to take from zenscript's side.

**Names.** Both `debugcmd.withNames` and zenscript's `SymbolTable.Resolve` apply one rule: a
name that the table knows is its address; anything else is read as a literal. `withNames` also
looks inside the token shapes the debugger's grammar nests a name in (`-NAME`, `(NAME)`,
`NAME..NAME`), which zenscript's grammar never does. The rule is one; the mechanism in `debugcmd`
is not one to keep: `ParseFor` rewrites the *text* of the line with addresses substituted for
names and then parses it again, with a guard (`nameStart`) so that a symbol called `face` is not
mistaken for `$FACE`. Resolution belongs on parsed operands, not on the line's text.

**Symbol tables.** `pkg/debug/symbols.go` keeps a `symfile.Table` from zentools: five formats
(zenas, pasmo, a CSpect map, sjasmplus, z88dk), constants kept apart from labels, the table zendis
disassembles with. zenscript's `symtab.go` reads one format (`NAME EQU 0000H`) into a plain map.
There is nothing in it the other lacks. Two documented behaviours differ and have to be decided
(section 3): zenscript's `sym` *replaces* the table, the debugger's *adds* to it and `sym -`
forgets; and in the window, the script's table and the HUD's are two tables, so a script's `sym`
names nothing in the Watches window and the debugger's names nothing in a script.

**Comparisons.** `scheduler.go`'s `memCompare` reads six operators as strings and compares one
byte. `pkg/debug.StopOp` is a closed enum over the same six, plus the words `eq ne lt gt le ge`,
plus `changes`, applied to a typed `View` (8, 16 or 32 bits, BCD, or text). It is a strict
superset: every `memCompare` call maps onto it, and nothing maps back. One thing differs that is
not a matter of capability: **`stop` is edge-triggered and `wait-mem` is level-triggered.** A
`stop score >= 1000` set while the score is already 1000 does not fire until the condition has
been false and comes true again (otherwise a run could never leave the place it stopped at); a
`wait-mem cur_map != 0` reached while `cur_map` is already nonzero proceeds at once, as a wait
should. Both are right for their job. `pkg/debug` already separates the two internally
(`View.holds` is the level test, `checkStops` the edge over it); only the level test is
unexported.

**Values.** The number after an operator. `View.ParseNumber` reads it in the variable's own
displayed base (decimal for a decimal or BCD view, hex for a hex view, binary for a binary one),
with `$`/`0x`/`#`/`%` overriding, and refuses what does not fit the width. zenscript reads it with
`ParseAddr`: decimal, 16 bits, no fit check. A `View` of no stated type is a decimal byte, so under
the shared rule a script's `expect-mem score = 0` and `wait-mem cur_map != 0` read exactly as they
do today. Values are not where the merge changes zenscript; addresses are.

**Two jobs, not one.** The debugger's `run` blocks its caller until a condition fires, testing
after every instruction. zenscript drives a frame loop it does not own, so `wait-mem` arms a
condition, tests it once a frame, rebases the timeline when it holds, and gives up with a counted
failure after a timeout. That polling-with-timeout-and-rebase is zenscript's own and stays
zenscript's own. `pkg/debug` already has the hook for exactly this caller, `PollStops` ("a surface
whose machine runs by itself"), which the scheduler does not call -- the same miss as the table.

**What none of them has.** The debugger keeps a view's condition state and restores the view if a
`stop` line is refused half-way (`execStop`), so a bad line leaves nothing behind; zenscript needs
no such guard because its conditions are transient. And no surface records where a view's address
came from, which is section 5.

## 2. The invariants

1. **One address reader.** `$`/`0x` hex, `#` decimal, `%` binary, bare hex; anything over
   `0xFFFF` refused, never truncated. It lives in `pkg/debug` and every surface calls it:
   debugger lines, zenscript lines, `-bin-addr`, `-rom-at`, `zendbg -bin FILE:ADDR`.
2. **One name rule, applied to operands.** A token that starts like a name (`_ . @` or a
   letter) and that the machine's table knows is that address; otherwise it is read by rule 1.
   The grammar strips its own punctuation (`-`, `(...)`, `..`) before asking; the resolver never
   sees line text.
3. **One table per machine.** The `symfile.Table` is the machine's, not a surface's, and so
   is the index by name that `SetSymbols` builds today (`symfile.Table` looks up by address
   only): a `debug.Symbols` of table, index and a version stamp, owned by `ZenZX`. Engines hold
   the pointer and keep no index of their own. `sym` from the HUD, from `zendbg`, from a script
   or from File > Open adds to it; `sym -` forgets it. Every surface that names addresses -- the
   Watches window, a disassembly, a script's `wait-mem`, a DZRP client -- sees the same names.
4. **One comparison type, with both triggers.** `StopOp` and `StopCond` are the operator and the
   condition everywhere. A condition is tested two ways, both exported: *holds now* (level: `expect-mem`,
   `wait-mem`) and *has come true since last tested* (edge: `stop`, and `wait-mem NAME changes`).
   The edge test keeps its own prior reading, so the same type serves a view the engine keeps
   and a condition the scheduler holds for one `wait-mem`.
5. **One value reader.** `View.ParseNumber`: the variable's base unless a prefix says otherwise,
   refused if it does not fit the width; text compared as text with `==`/`!=` only.
6. **A view made from a name belongs to the name.** When the table changes, a view that was
   made by naming a symbol follows the symbol's new address, and says so; a view made from a bare
   address stays where it was put. This is what makes saving a view sound (section 5).
7. **Read everything, then change.** A line is read whole -- the view, its type, `as`, `in`,
   the operator, the value -- into values, and only then is the engine changed. There is no
   guard to keep: `execStop`'s snapshot-and-restore exists because `setView` mutates before
   `execStop` has read the condition, and goes when `setView` returns a value and a separate
   step commits it.

Not an invariant, kept as it is: zenscript's timeline semantics -- arm, poll once a frame,
rebase on success, counted failure on timeout -- around invariant 4's level test.

## 3. The defaults, decided

**Bare addresses are hex everywhere.** zenscript's manual says "Addresses accept `0x` hex or
decimal" (`docs/zenscript.md`, the `bin` row); that sentence changes to "hex, or `#` for
decimal", and the CHANGELOG says a bare address in a script or in `-bin-addr` now reads as hex.
There are no `.zen` files in this repository to migrate; the sample scripts in the manual use
`0x` throughout and symbol names otherwise. The alternative -- a per-surface default threaded
through the shared reader -- keeps the `zendbg`/`zenzx` disagreement above alive forever to
avoid a one-line note, and is not taken.

**Bare values stay in the variable's base**, which for an untyped variable is decimal: no
change for scripts (invariant 5).

**`sym` adds; `sym -` forgets.** The debugger's semantics, in scripts too. zenscript's manual
loses "replaces the table entirely" and gains `sym -`. A script that wants replacement writes
`sym -` then `sym FILE`.

**`wait-mem` and `expect-mem` take a type.** `wait-mem score u16 >= 1000`, `expect-mem name
asciiz == "GAME OVER"`: the words `debug.ParseViewType` reads, between the name and the operator,
default a decimal byte as today. `wait-mem NAME changes` is the edge form. These come free with
invariant 4 and are documented as part of it, not left for a script to want first.

**A script's conditions are the scheduler's, not views.** `wait-mem` and `expect-mem` make a
`Condition` the scheduler holds and drops; they do not add a row to the Watches window. A script
verb that makes a lasting view (`view NAME TYPE`, as the debugger's) is a natural addition and is
filed, if wanted, on its own; it is not part of this.

**Conditions are tested against the machine's memory as the surface sees it.** The scheduler
reads through `zx.memory.Read` today and the engine through its `MachineView`; both go through
the same `DebugView` (`debugview.go`), so the shared condition reads through `MachineView.ReadMem`
and the scheduler stops reading memory on its own.

## 4. The shape

Everything in section 2 is already in `pkg/debug` or belongs there, so the shape is: `pkg/debug`
grows a little, `pkg/debugcmd` and the root package shrink, and nothing new is made. `pkg/debug`
builds with `CGO_ENABLED=0` (it is what `zendbg` is), so the headless front end can hold what it
needs of it.

In `pkg/debug`:

- `ParseAddr(s string) (uint16, error)` -- invariant 1, moved from `debugcmd.parseAddr` with
  zenscript's range check added. `debugcmd.ParseAddrPublic` and `zenzx.ParseAddr` become calls to
  it (`ParseAddrSigned` stays as the one-line wrapper it is).
- `(*Engine).Operand(tok string) (uint16, error)` -- invariant 2: a known name's address, else
  `ParseAddr`. `debugcmd.ParseFor` and `withNames` go; `Parse` resolves operands through it
  where it has an engine, after stripping its own `-`, `(...)` and `..`.
- `Condition` -- invariant 4: a `View`, a `StopCond` and the prior reading, with `Holds(read)`
  (level) and `Fired(read)` (edge, updating the prior reading). `View` embeds one in place of its
  `Stop`/`stopWas`/`stopLast`; `checkStops` and `PollStops` call `Fired`; `holds` is retired.
- The table on the machine -- invariant 3: `ZenZX` owns a `debug.Symbols` (`debugview.go` is
  where the machine already presents itself to debuggers); the HUD's per-machine engine
  (`sessionFor`), `zendbg`'s and the scheduler are given the pointer. `Engine.SetSymbols` and
  its `byName`/`byLower` maps go.
- The re-resolution of views by name -- invariant 6. The surface whose `sym` changed the table
  re-resolves its engine's views at once and reports the moves in its transcript; any other
  engine on the same machine sees the version stamp change on its next use (a run, a poll, a
  format) and does the same in its own. No listener list; nothing silent.
- `setView` split into read and commit -- invariant 7: `readView` returns the view, its group
  and the name it replaces; `execView` and `execStop` commit after they have read everything.
  `execStop`'s copy-and-restore goes.

In the root package: `symtab.go` deleted; `scheduler.go`'s `memCompare`, `validMemOps` and
`parseMemCondition` deleted; `doSym` calls the machine's table; `beginWaitMem`/`doExpectMem`
build a `Condition` through `ParseViewType`, `Operand` and `ParseNumber` and keep their
poll/timeout/rebase around `Holds` (or `Fired`, for `changes`). `loadbin.go` keeps
`ParseAddrSigned` only.

In `pkg/debugcmd`: `parseAddr`, `parseIn`, `ParseAddrPublic`, `ParseFor`, `withNames`,
`nameStart` go; `viewAddress` becomes `Operand`.

### The API, as it will be typed

Names are fixed here so that the three call sites agree without discussion. All in `pkg/debug`.

```go
// Invariant 1. $/0x hex, # decimal, % binary, bare hex; > 0xFFFF is an error.
func ParseAddr(s string) (uint16, error)

// Invariant 3. Owned by the machine; engines and the scheduler hold the pointer.
type Symbols struct { /* table *symfile.Table; byName, byLower map[string]uint16; version uint64 */ }
func NewSymbols() *Symbols
func (s *Symbols) AddFile(r io.Reader) (n int, err error) // symfile.FormatAuto; rebuilds the index
func (s *Symbols) Forget()                                // sym -
func (s *Symbols) Resolve(name string) (uint16, bool)     // as written, then any case
func (s *Symbols) Label(addr uint16) (string, bool)
func (s *Symbols) Table() *symfile.Table                  // for a disassembly, and for saving
func (s *Symbols) Len() int
func (s *Symbols) Version() uint64                        // changes on AddFile and Forget

// Invariant 2. A name the machine's Symbols know, else ParseAddr. The caller has already
// stripped its own -, (...) and .. from tok.
func (e *Engine) Operand(tok string) (uint16, error)

// Invariant 4. One condition, tested two ways. The view it is on is passed in, so the same
// type serves a View the engine keeps and a (View, Condition) pair the scheduler holds.
type Condition struct {
    Cond StopCond
    was  bool   // Holds at the last Fired
    last string // the reading at the last Fired, for StopChanges
}
func (c *Condition) Armed() bool
func (c *Condition) Holds(v View, read func(addr uint16, n int) []byte) bool // level: true now?
func (c *Condition) Fired(v View, read func(addr uint16, n int) []byte) bool // edge: come true since last call?
func (c *Condition) Seed(v View, read func(addr uint16, n int) []byte)       // start from memory as it is

// View keeps its condition as a Condition, and its source (invariant 6).
type View struct {
    Name   string
    Addr   uint16
    Symbol string // the name it was made from; "" for a bare address
    Kind   ViewKind; Base ViewBase; Len int
    Stop   Condition // replaces Stop StopCond, stopWas and stopLast
    Hit    bool
}
```

`NewEngine(m MachineView, syms *Symbols, tgt disasm.Target)` replaces today's two-argument form;
`Engine.AddSymbols`, `SetSymbols`, `Symbols`, `SymbolCount` and `Resolve` go, their callers using
the machine's `*Symbols` directly. `ZenZX` gains `Symbols() *debug.Symbols`, made on first use.

In `pkg/debugcmd`, `setView` becomes two: `readView(e, words) (v View, group string, replaces
string, err error)`, which changes nothing, and `commitView(e, v, group, replaces)`, which does
`RemoveView(replaces)` then `SetView(group, v)`. `execView` calls both; `execStop` calls
`readView`, reads the condition against `v`, then `commitView` and `SetStop`.

In the scheduler, `wait-mem` and `expect-mem` share one reader:

```go
// memCondition reads NAME [TYPE...] OP VALUE: Operand for the name, ParseViewType for the
// type words (none: a decimal byte), ParseStopOp, then View.ParseNumber or the text.
func (s *Scheduler) memCondition(zx *ZenZX, args []string) (debug.View, debug.Condition, error)
```

`expect-mem` calls `Holds` once; `wait-mem` calls `Seed` when armed and then `Holds` once a
frame (`Fired`, for `changes`), around the timeout and rebase it has today.

Considered and not taken: making the debugger's lines compile to zenscript `Action`s run "now",
so that one executor serves lines, scripts and DZRP. It would give T-112 a wire shape for free,
but it needs the scheduler to run a single action outside a timeline and `debugcmd`'s renderer to
read results from an `Action` instead of the engine's typed returns -- more rework than the
duplication it removes, and T-112 binds to `pkg/debug` directly anyway (a DZRP command is a
register read, a memory read, a breakpoint, a step: engine calls, not lines). If T-112's own note
finds it wants actions as its wire format, this is the point to revisit.

## 5. Saving a view saves where it came from

A saved view (session persistence, or any form that outlives the symbol table it was made
against) is unsound if it saves only an address: load a rebuilt program whose `frames` moved,
restore the view, and it watches an unrelated byte under the old name. Invariant 6 is the fix,
and the saved form follows from it:

- A `View` records its **source**: the symbol name it was made from, or none for a bare
  address. The name is the identity; the address is what it last resolved to.
- A saved session carries the **table** it was made against: the files that were read, in
  order, and the entries themselves (names, addresses, constants), so that restoring does not
  depend on the files still being where they were. `symfile.Table` already exposes its entries
  (`Labels`, `Constants`, `Add`).
- On restore, the saved entries restore the table, every view with a source is re-resolved
  against it, and the result is reported as any `sym` reports it: *N views, M followed their
  symbol to a new address, K have a symbol the table no longer has and keep their saved address*.
  Nothing is silent.
- Thereafter the usual rule applies: the next `sym FILE` moves the named views again and says
  so.

The source on the view (invariant 6, `View.Symbol`) and the re-resolution on every table change
are part of this item. The session file itself -- its format, the verb or menu that writes it,
and the restore with its three counts -- is [T-114](../TRACKING.md), which starts when stage 2
below is in and does not hold the rest of this up. ZenZX has no session persistence today, so
that is a small design of its own, not a line of this one.

## 6. Build order

Six stages, each one ending green before the next begins: `go build ./... && go vet ./... && go
test ./pkg/... && CGO_ENABLED=0 go test -tags headless ./...`, and the GUI suite
(`ZENZX_GL_TESTS=1` under Xvfb) at stages 3, 4 and 6. A stage that is not green is not left
for the next one to repair; it is finished or undone (`repoman ed undo --since <mark>`, one
mark per stage). Every edit goes through `repoman ed`; each stage ends with a tree-wide sweep
for the names it was to remove.

| Stage | Add | Remove | Green when |
|---|---|---|---|
| 1. The core, nothing wired | `ParseAddr`, `Symbols`, `Condition` and `View.Symbol`, `View.Stop` as a `Condition`, `Engine.Operand`, `NewEngine` taking `*Symbols`; their tests (range check, both triggers, `Seed`) | nothing yet -- `checkStops`/`PollStops`/`stopAfter` and `SetStop`/`ClearStops` rewritten over `Condition`, same behaviour | `pkg/debug` tests pass, including the existing stop tests unchanged |
| 2. The machine owns the table | `ZenZX.Symbols()`; `sessionFor` and `zendbg` pass it to `NewEngine`; re-resolution by `Version` in the engine (on a run, a poll, a format), with its report | `Engine.AddSymbols/SetSymbols/Symbols/SymbolCount/Resolve` and the `byName`/`byLower` maps | HUD `sym`, Watches names and `zendbg` work as before; a second `sym` moving a named view is reported |
| 3. The debugger reads through the core | `readView`/`commitView`; `Parse` resolving operands through `Operand` after stripping `-`, `(...)`, `..`; `zendbg -bin` through `ParseAddr` | `parseAddr`, `parseIn`, `ParseAddrPublic`, `ParseFor`, `withNames`, `nameStart`, `viewAddress`, `execStop`'s copy-and-restore | `pkg/debugcmd` tests pass; `mem 12345` is refused; a refused `stop` line changes nothing (new test) |
| 4. zenscript reads through the core | `memCondition`; `doSym` on `zx.Symbols()`; `wait-mem`/`expect-mem` with a type and `changes`; `-bin-addr`, `-rom-at` through `ParseAddr` | `symtab.go`; `memCompare`, `validMemOps`, `parseMemCondition`; `zenzx.ParseAddr` (keep `ParseAddrSigned` as a wrapper) | headless and GUI script tests pass; a script's `sym` names a view in the Watches window in the same run (new GUI test, registered as a dormant guard if it needs GL) |
| 5. Documents | `docs/zenscript.md` (addresses hex, `#` decimal; `sym` adds, `sym -`; typed `wait-mem`/`expect-mem`, `changes`), `docs/gui.md`, `help.txt` if the debugger's help lists `sym`, CHANGELOG (bare addresses, `sym` semantics) | the "replaces the table entirely" sentence | docs name no symbol that stage 3 or 4 removed (grep) |
| 6. Close | reconciliation banner at the top of this note; T-113 closed per the closure procedure; T-112 unblocked | -- | register check green; `TESTING.md` regenerated by `make testing-md` |

Stage 1 is the only one with no visible change and the only one a second person can review in
isolation; it is delivered as its own checkpoint before stage 2 starts.

## 7. Done when

- Sections 2-5 are built as written, or the differences are recorded in a reconciliation banner
  at the top of this note.
- `symtab.go`, `memCompare`/`validMemOps`/`parseMemCondition`, `debugcmd.parseAddr`/`parseIn`/
  `ParseAddrPublic`/`ParseFor`/`withNames` are gone, and a tree-wide sweep finds no second reader
  of an address, a name or an operator outside `pkg/debug`.
- `mem 12345` is refused; `zenzx -bin-addr 8000` and `zendbg -bin x:8000` agree.
- A script's `sym` names addresses in the Watches window and the HUD's `sym` names them in a
  script's `wait-mem`, in the same run.
- `wait-mem` with a type, `wait-mem NAME changes`, `expect-mem` with text, and `sym -` work in
  a script and are in `docs/zenscript.md`; the manual's address sentence and the CHANGELOG say
  bare addresses are hex.
- `stop`'s edge behaviour and `wait-mem`'s level behaviour are each tested through the shared
  `Condition`; a refused `stop` or `view` line is shown to change nothing, with no restore code
  left to do it.
- A view made from a name follows a later `sym` and reports it, under test. (The session file
  and its restore are T-114's done-when, not this one's.)
- T-112's note binds to `Engine`, `Operand`, `Condition` and the machine's table, and to no
  line grammar.
