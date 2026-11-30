# Changelog

All notable changes to ZenZX are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [0.51.1] - 2026-11-29

### Added

- **`.z80` snapshots of the seven debugging examples**, each in its example's folder
  (`examples/debugging/nested/nested.z80`, ... `curvebank/curvebank.z80`, a 128K snapshot), made
  with `zenas build --z80`; `zenzx -snapshot=` runs one, and the examples' check scripts pass on
  them as on the `.bin`. They are in the debugging examples archive.
- **The debugger reaches paged memory: `PAGE:ADDR` on a 128K and a Next.** `mem 3:0000 64`,
  `dis 6:0100 12`, `set (3:0100) 5`, `view 7:1FF0 u16 as lives` and `watch 3:0200` read and
  write a RAM bank or an 8K page whether or not the CPU can see it, through the machine's own
  page access (the one the Hot Memory tab and `-binpage` use); a view in a page follows the
  page in the Watches window and a watch in a page fires through whichever address the program
  writes it at, and the stop names the page. Scripts take the same form in `wait-mem`,
  `expect-mem` and `dump-mem`. A page the machine does not have is refused, as is `break` in a
  page (a program runs where it is paged in). `pkg/debug` has the Pager capability, the page
  reader and `PagedOperand`; `pkg/debugcmd` the grammar and the renderers.
- **A page number is hexadecimal, and the debugger knows how big a page is.** A Next has 224
  pages, `0` to `DF`, so a page is written as an address is: hex by default, `$20` or `0x20` the
  same, `#32` decimal (`mem DF:1FF0 16`, `view 20:0100 u16`). Behaviour change: `-binpage 10`
  was page 10 and is now page 0x10; the pages `0`-`9` are what they were. Every place a page is
  typed or shown reads and writes it through one function (`debug.ParsePageNumber`,
  `FormatPagedAddr`, `PageName`): the debugger's `PAGE:ADDR`, `-binpage`, the `bin` script verb,
  Load Binary's Memory list and Peek tab, Hot Memory, and the messages. The loaders share one
  target reader, `ParseLoadTarget`, so `-binaddr 6:0010`, `bin patch.bin 6:0010` and the older
  page word (`bin patch.bin 0010 -1 6`) are the same load. The size comes from the machine
  (16K a bank on a 128K, 8K a page on a Next): an offset past the end is refused naming the
  page and its last byte; `mem` carries on into the following pages with each row labelled by
  the page it is in (`3:3FF8` is followed by `4:0000`, not `3:4000`) and says where the last
  page ends; `dis` stops at the end of a page; a view or `char N` that would straddle the end
  of its page is refused instead of reading padding.
- **DZRP reports the live paging.** `CMD_GET_REGISTERS` carried the model's reset slots
  (`{8,5,2,0}`, the Next's boot layout) whatever a program had paged, so DeZog's Memory Banks
  pane was wrong after any paging and a breakpoint set by long address in a bank paged in later
  never matched its stop. The machine reports what each slot holds now (`dzrp_slots.go`): a
  128K's four 16K slots with a ROM as 8 plus its number and the +3's all-RAM modes, a Next's
  eight 8K slots with the ROM slots as 254 and 255; the stop's bank byte comes from the same.
- **Manuals (PDF) downloads a manual that is not beside the program, with leave.** A row whose
  PDF is not found (the program's folder, the installers' places, the folder it started from)
  no longer sends the browser to GitHub: a dialog asks, and Download and Open fetches the file
  from the release with `pkg/fetch`, checked against the release's
  `zenzx-<version>-documents.sha256`, into `zenzx/manuals` in the user's configuration folder
  (`ZENZX_MANUALS_DIR` names another), opens it, and the row opens it from there from then on.
  The machine runs on meanwhile; a notice says how it went. When this build's release has no
  such manual -- an older release (0.51.1 as published has the manual alone), a build between
  releases -- the page of programs' new `manuals.json` (tools/build_site.py writes it beside
  `runners.json`: each manual of the release with its address, size and SHA-256) names the
  newest, and that is fetched instead, the notice saying which version's it is; a manual of
  any version already in the folder opens without asking; and when nothing can be fetched at
  all the releases page opens in the browser, so the row always leads somewhere.
- **The FreeBSD GUI is released and on the page.** The programs were built and checked on every
  push (`freebsd.yml`) and never published: the release's cross matrix had no FreeBSD entry and
  the page's platform list none either, so only the headless amd64 archive ever reached a
  release. The release now builds and publishes the GUI for freebsd/amd64 and arm64 (cgo-free,
  with purego's fakecgo flag, as the workflow checked it) and the headless for both, and the
  page has a FreeBSD section with what the program needs (`pkg install libffi raylib`, raylib
  6.0). Nothing starts them on CI; the amd64 program has been run on FreeBSD 14, the arm64 one
  not.
- **The debugging examples: `examples/debugging/` and `zenzx-<version>-debugging-examples.zip`.**
  Seven small programs for docs/DEBUGGING.md (nested calls, a HALT loop, calculations with known
  answers, three attribute-only pictures and animations, and a 128K program that keeps 40
  animation frames in banks 1, 3, 4, 6 and 7), each with its source, `.bin`, `.sld`,
  `.sym`, a ready `.vscode/launch.json`, debugging scripts, screenshots and a README of what to
  expect. `tools/build_examples.py` packs them as a release archive of their own, beside the
  launchers' examples, and the page lists it.
- **ZenScript `gif <name> [frames=N] [every=N] [zoom=N]`.** Records the machine's next frames as
  an animated GIF in the shot directory, on the recorder the window's Save GIF uses (the exact
  palette, the encoder on its own goroutine). The script chooses the length, the pace (`every=1`
  plays at the machine's 50 a second) and the size (`zoom`, nearest-neighbour as `shot`); the
  verb holds the timeline until the file is written and then rebases it, like the waits, waiting
  for the encoder by the clock and not by frames, so a headless script that runs far faster than
  real time does not outrun it. A file that cannot be written, or a recording that never fills
  because the machine is held, is a counted failure with a warning. The curvebank example
  records its 2-second loop with it (`debug/curvebank-gif.zen`, `debug/curvebank.gif`), and its
  folder carries screenshots of the DeZog session (Memory Banks scope, watches, the Memory
  Viewer on banks 1 and 3) and of the window playing it, as a GIF and as a PNG with the
  Watches window open.
- **Help and Tools > Developer > Start DeZog server / Stop DeZog server.** The DeZog
  configuration rows (Copy, Write, Open in VS Code) were enabled only by `-dzrp on` at launch,
  so a program started with no flags -- from an installer's shortcut -- had them disabled with
  nothing in the window to turn them on. The DZRP listeners are a service of the window now
  (dzrp_service_gui.go): started at launch by the flag, or from this row at any time on the
  machines as the window has them (left running; the flag's `-dzrp-break` hold is the flag's
  alone), and stopped from it, which closes the ports and drops an attached debugger. The
  configuration rows follow the service. The Developer submenu is in two titled groups now,
  **ZenZX Debugger** (Debugger, Watches) and **Remote Debugging** (the server and the
  configuration rows).
- **Five manuals as PDFs, in every installer, and a Manuals (PDF) submenu to open them.** A
  release carries `zenzx-<version>-manual.pdf` and now `-window.pdf` (docs/gui.md),
  `-debugging.pdf` (Debugging with ZenZX), `-scripts.pdf` (the `.zen` reference) and
  `-link.pdf` (the link, several machines, and the headless program, as two parts of one PDF);
  `tools/build_manual.py` makes them all from one table of documents. The `.deb` puts them in
  `/usr/share/doc/zenzx`, the `.msi` (Windows 10 and Windows 7) beside `zenzx.exe`, the app in
  `Contents/Resources`, and Help and Tools > **Manuals (PDF)**, which replaces the ZenZX Manual
  row, opens each from there or from the release's copy. The installers now run once the
  documents job has ended, so they can carry what it made; a release whose manuals did not build
  still gets installers, without them.
- **A script has the debugger: `debug <line>`, `wait-stop [timeout]` and `resume`.** `debug`
  runs one debugger command as typed in the window -- `debug break collide`, `debug stop lives
  < 3`, `debug regs`, `debug mem sprites 32` -- on the machine's one engine, so what a script
  arms is what the window shows; `wait-stop` is a barrier that waits, with the machine running
  as it runs in the window, until a breakpoint, a watchpoint or a stop condition holds it, then
  prints the stop and the registers; `resume` lets the held machine go on. The window's
  debugger has a `script FILE` verb that runs a `.zen` against the machine it is attached to.
  docs/zenscript.md and docs/DEBUGGING.md section 10.
- **A breakpoint, a watchpoint or a stop condition stops the machine while it runs free, not only
  under the debugger's `run`.** The engine's gate checks them in the machine's own frame loop
  (pkg/debug/gate.go), so a stop fires in whichever frame it comes, with the interrupts and the
  keys as they were; the machine is held there (debugstop.go), the window's debugger opens on it
  and says why, and closing the debugger lets it go on. Before, a breakpoint armed in the
  debugger and left to a free-running machine never fired.
- **DeZog's Continue runs the machine frame by frame, with its interrupts.** The DZRP session's
  continue runs the machine's own frames through the gate instead of the engine's CPU-only loop,
  so a program that waits on the frame interrupt (`HALT`, a `FRAMES` loop) runs under the
  debugger as it does without it; it used to idle at the HALT for ever.
- **Remote debugging over DZRP, the protocol of DeZog (the VS Code extension), so a developer can
  attach a debugger to a running machine from VS Code.** It is a third surface over the same debug
  engine the HUD and the command line use, so a breakpoint or a watch set from the editor is the
  same one the HUD shows. `-dzrp on` opens a listener per machine (base port 14000, one per machine
  with `-multi`), `-dzrp-host` sets the interface (localhost by default), and `-dzrp-config` prints
  the DeZog launch.json for the running machines. The transport also carries a strict extension,
  DZENRP, that a capable client discovers through the capability bitfield: it lists the running
  machines and selects among them over one socket, and reports each machine's registers, memory,
  symbols and counts. A stock DeZog, which speaks plain DZRP, still works with no plugin by opening
  one socket per machine; `-dzrp-plain` turns the extension off for a client that misbehaves when it
  sees the extra commands. The register, memory, port, state, breakpoint and watchpoint commands and
  CONTINUE/PAUSE all run against the real machine. A client watchpoint appears in the debugger's
  Watches window like any other.
- **A Go client for DZRP (`pkg/dzrpclient`), the first of its kind.** It speaks the whole protocol,
  written against DeZog's own, and is what the remote-debugging transport is tested against
  end to end.
- **DeZog loads the program itself.** The four commands its `load:` of a `.sna`, `.z80` or `.nex`
  sends -- WRITE_BANK, SET_SLOT, SET_BORDER and INTERRUPT_ON_OFF -- are answered against the real
  machine, as the CSpect DeZog plugin and the ZX Next's dezogif answer them: a bank's bytes go into
  the bank itself (the ROM's two pages into the ROM image, as `-rom0` would), a 128K pages its
  0xC000 slot, a Next writes its MMU register. A real 48K `.sna` sent the way DeZog sends it ends
  in the same machine state as ZenZX's own loading of the file, byte for byte. `loadObjs` with a
  plain binary already worked. So the machine is started with nothing loaded and `-dzrp on`, and
  the editor's launch configuration names the program.
- **`-dzrp-config` prints a launch.json with the whole workflow in it:** the `sjasmplus` SLD that
  zenas and zendis write with `--sld`, `loadObjs` and `execAddress` for the binary (or `load` for a
  snapshot, as a comment), `topOfStack`, and `startAutomatically: false` to pair with
  `-dzrp-break`. Paste, fill in the three names, F5.
- **`-dzrp-config-dir DIR` writes it into the project instead, and fills it in.** The
  configurations go into `DIR/.vscode/launch.json`: ZenZX's own entries from an earlier run are
  replaced, every other entry in the file (another extension's, the developer's) is kept as it
  is, comments included. When the folder holds one `.sld`, the configuration names it, the `.bin`
  beside it, its lowest label as the entry point and its highest `*stack*` label as the top of
  stack, so the file launches as written. Help and Tools > Developer has the same as "Write DeZog
  config...", beside "Copy DeZog config" for the clipboard. There is one configuration per
  machine and no compound: DeZog runs one session per VS Code window and refuses a second, so a
  second machine is a second window.
- **Open in VS Code... opens the project in VS Code with the configuration written.** Help and
  Tools > Developer > Open in VS Code... writes `.vscode/launch.json` into the chosen project
  folder as above and opens the folder in a new VS Code window, which outlives ZenZX. The command
  it runs is `code` on the PATH, or the `vscodeCommand` setting of settings.json -- a path, or a
  command with its own flags for a VS Code instance of its own (`--user-data-dir`,
  `--extensions-dir`), a quoted part staying one word; `-vscode` sets it for one run. The setting
  has no row in the Preferences window yet: that window has choices, switches and steppers, and
  a text row is a new kind.
- **`-dzrp-break` in the window too.** A machine served to a debugger is held at its entry until
  the debugger continues or steps it, in the window as in a headless run; behind the front machine
  the deck leaves a held machine where it is.
- **Breakpoint conditions are accepted.** DeZog evaluates a condition itself on every hit and
  continues when it is false, so the machine's part is only the stop; a condition used to be refused
  with ID 0, which DeZog reported as a failed breakpoint. INIT now clears the session's breakpoints
  and client watches, as the reference servers do, so restarting the debug session against a
  machine that kept running does not inherit the previous session's stops.

### Fixed

- **A DZRP client that went away mid-CONTINUE left its loop running the machine for ever, beside
  the window's own frame loop.** Six machines in a grid with `-dzrp-break=false`, each given its
  program over DZRP by a client that then disconnected, ran two runners on one CPU each and
  stalled. The CONTINUE loop now ends with the session, and while it runs it marks the machine
  driven (`DrivenMarker`), which the window's and the headless program's loops respect, so a
  CONTINUE on a free-running machine is the session's alone. What `-dzrp-break=false` still
  lacks -- a stop in a free-running machine reaching DeZog rather than the window's debugger --
  is T-116.
- **`wait-mem` on a value that already held timed out instead of ending at once.** The wait
  used the stop conditions' edge test (true now and not before), so a program past the mark
  before the script looked -- `wait-mem total u16 == 5050` on a total computed in the first
  frame -- cost the 5 s timeout and a counted failure, with the value plainly right in the
  warning. A value condition is a level now, as docs/zenscript.md says ("until the comparison
  holds"); `changes` stays an edge from the baseline.
- **The DZRP frame length was counted wrong, so no stock DeZog could attach.** A command's length
  field counts the payload alone, as DeZog sends it; the reader was counting the sequence and
  command-ID bytes too, which desynchronised the stream after the first frame. Found by the new Go
  client driving the transport.
- **DeZog ran straight past every breakpoint.** A stop was reported with bank 0, and DeZog matches a
  stop to its breakpoint by long address (address plus the bank the breakpoint was set with, plus
  one), so the lookup missed and DeZog resumed without a word. Every stop now carries the bank of
  the slot PC is in, plus one, as the CSpect DeZog plugin and dezogif report it. Two more errors in
  the same picture: GET_REGISTERS sent its slot count and slots as words where DeZog reads bytes,
  and a 48K reported its RAM as bank 0 where DeZog's model has bank 1.
- **DeZog hung on its sixteenth command.** The sequence number is a whole byte, 1 to 255; the
  response echoed only its low four bits, so every sixteenth reply went out as sequence 0 -- a
  notification -- and DeZog waited for the reply for ever. The first session to show a stop was the
  first to get that far.
- **DeZog's Step Over, Step Into and Step Out ran on to the next breakpoint.** A step is a
  CONTINUE to a temporary breakpoint at the next instruction or the return, and the stop there
  was reported as a breakpoint hit (reason 2); DeZog has no breakpoint at that address, so it
  resumed. A stop at a temporary breakpoint alone is now reported as reason 0, as the reference
  servers report it; watched live: step over 54 to 55, step into 55 to 56, step out to the
  caller's line 49.
- **SET_REGISTER could not set AF.** The register facade had every pair but AF, so the AF of every
  snapshot DeZog loads, and an AF edit in its Registers view, was dropped. Found by the `.sna`
  parity test.

## [0.51.0] - 2026-11-28

### Added

- **A toolbar, swapped for the menus by a button at the left of the bar.** The button is four small
  slanted bars (////) in one colour, like the other menu icons, in a rounded rectangle; each bar is
  drawn pixel by pixel as the Spectrum logo's teeth are, a staircase of three 1x2 blocks, 3 pixels apart. Pressing it
  slides the menus up out of the bar and a toolbar up in, in the same bar, while the bars turn a
  half-turn, ending as it began; while the toolbar is in, the bars are dimmer, as in a pressed-in
  button. Pressing it again brings the menus back. The toolbar has Reset, Play, Pause and Stop
  (enabled as in the Machine menu), then Tapes, Disks, SD Cards, Snapshots and Screenshots, which open
  those windows. Every button is a one-colour picture (the new ones in the manner of the
  gui-elements sprites; Snapshots is its clock), and the pointer resting on one for half a second says
  what it is. Disks and SD Cards are left out where the machine has none. In a narrow window the buttons
  that do not fit are behind a "more" button (three dots) that opens them as a menu. A dropdown that is open
  is closed first, and whether the toolbar is in is kept in `settings.json` (`toolbar`), so the next
  run starts as this one ended.
  Needs zenui's new `MenuBar.SetInsets` and `SetLabelsOffset` (0.4.0).
- **A little colour in the debugger's assembler and machine code, in the Catppuccin palette.** In a
  disassembly the address is dimmed (Overlay 1), the bytes are Teal, the mnemonic Mauve, registers and
  condition codes Blue and numbers Peach; in a memory dump the address and the bytes likewise.
  Punctuation, names and every other line of the transcript stay in the text colour. Preferences >
  Debugger > Colours chooses Mocha (the default), Macchiato or Frappe, the palette's three
  dark flavours, or Off; it is `debuggerColours` in `settings.json`. Latte is not offered: the
  debugger's panel is dark in every theme (`hud_highlight_gui.go`).
- **A Spectrum Next is disassembled as Z80N in the debugger.** The debugger of the window decoded
  every machine as a Z80, so the Next's own instructions (NEXTREG, MUL D,E, the rest) came out as
  undefined bytes. A machine's code is now decoded as its model's, asked again before every
  command, so a machine switched to or from a Next is followed (`hudTargetFor`, `Engine.SetTarget`).
  The standalone `zendbg -model next` already did.
- **Symbol files in the debugger: `sym FILE`.** A zenas or pasmo `.sym`, a CSpect map, an sjasmplus
  `--sym` file or a z88dk `.map` is read through zentools' `symfile`, the reader zendis disassembles
  with. A name is then taken wherever a command takes an address (`break main`, `mem score`,
  `run to loop`, `set (lives) 3`; a name comes before a number, `$face` is still the address), and a
  disassembly has `name:` lines and names in place of the numbers an instruction jumps to, calls,
  or reads and writes. `sym` counts them, more files add, `sym -` forgets; each machine has its own.
  In the window's debugger and in `zendbg` alike (`pkg/debug/symbols.go`, `debugcmd.ParseFor`).
  A symbol file (`.sym`, `.map`) dropped on the window goes to the debugger, which reads it and
  says what it read; dropped with the debugger closed, a toast says to open it first (`Alt+D`)
  and try again. File > Open reads one either way, the debugger's transcript saying what was
  read when it is open, a toast when it is not (`zenzx_gui.go`'s `routeFiles`).
- **A Watches window: the variables being watched, floating over the picture.** `view ADDR [TYPE]
  [as NAME] [in GROUP]` in the debugger shows a variable, and the window with it; Developer > Watches
  and `Alt+W` show it and send it away. It is live: the values are read every frame, with the
  debugger closed and the machine running too. The variables are in groups whose headings fold and
  unfold, and a click on a variable's type opens a menu that changes it: 8, 16 or 32 bits in
  decimal, hexadecimal, binary or BCD; ASCIIZ, Pascal or a fixed array of characters; or removes
  it. It is dragged by its title, made small or sent away by its corner buttons, and scrolled by
  the wheel. `view` lists the views with their values (in `zendbg` too), `view -NAME` removes one
  (`pkg/debug/views.go`, `watches_gui.go`).
- **Stop watches: `stop NAME OP VALUE` stops a run when a watched variable reaches a value, or
  `stop NAME changes` when it changes at all.** OP is `==`, `!=`, `<`, `>`, `<=`, `>=` (or the
  words `eq`, `ne`, `lt`, `gt`, `le`, `ge`, which every keyboard and every font has), and VALUE is
  a number in the variable's own base, or with `$`, `0x`, `#` or `%` to say another one, or the
  text for a variable that is one. A condition that fires stops `run` and `run to`, reopens the
  debugger if it was closed, and is said in the transcript (`FRAMES >= 600, it is 600`, `(while
  running)` added when the debugger was shut); the Watches window shows it too, the variable's
  row picked out and a small marker by it, with the condition under the row until cleared. `stop`
  alone lists what is armed, `stop NAME` clears one and `stop -` clears them all; the same from
  the Watches window, on a variable's type menu (`pkg/debug/stops.go`, `pkg/debugcmd/stop.go`).
- **A Debugger tab in Preferences, with two more settings.** Line spacing adds room between the lines
  of the debugger's transcript, in pixels, from 0 (the default) to 10 (`debuggerLineGap`). Run budget
  is the most instructions, in millions, that `run` executes before it stops by itself, from 1 to 100
  (`debuggerRunBudget`); it was fixed at 20 million, which is still the default, and it applies to
  every machine's debugger at once. Both are numbers with buttons to step them down and up: rows
  of the Preferences window can now be zenui's Stepper, beside the choices and the switches.
- **A GUI program for FreeBSD that needs no cgo, built from Linux (T-96).** `make cross` now builds
  the GUI for freebsd/amd64 and freebsd/arm64 with `CGO_ENABLED=0`
  (`-gcflags="github.com/ebitengine/purego/internal/fakecgo=-std"`): raylib-go has a cgo-free FreeBSD
  path that opens `libraylib.so` and `libffi.so` from the system, and the one piece that needed cgo,
  oto's ALSA backend, is replaced on that build by a sound device of ours over OSS, `/dev/dsp`
  (`audio_oss_freebsd.go`, 16-bit mono; the request numbers and the sample conversion are in
  `audio_oss.go` and have a test). The machine needs `libffi` and raylib 6.0 exactly (`pkg install
  raylib libffi`, the quarterly package branch). `tools/check_binaries.py` knows the libraries such a
  program links (`libc.so.7`, `libpthread.so`). Run so far only in an emulated FreeBSD 14.5 amd64
  (window, menus and boot screen come up); built and checked by its own workflow,
  `.github/workflows/freebsd.yml` (run by hand and on every push to the main branch), and not
  published by the release workflow; see `docs/KNOWN_ISSUES.md`. The audio device constructor is now `NewSystemAudioDevice`
  (was `NewOtoAudioDevice`), one per build.
- **Tape > Load Tape..., Recent Tapes, Manage Tapes... and an Autoload Tape checkbox, and a `tapes/`
  folder (T-109).** The top of the Tape menu has a **Load** section. **Load Tape...** is a file browser of
  tapes (`.tap`, `.tzx`) that starts in the folder of the tape loaded last, and otherwise in the new
  default `tapes/` folder (`-tapes-dir`; made when first needed). **Recent Tapes** lists the tapes loaded
  last, from the menu, File > Open, the window, a drop or `-tape`, newest first, 15 as rows and a last
  row that leads to the rest; 60 are kept in `settings.json` as `recentTapes` (optional). **Manage
  Tapes...** is a window like Manage Screenshots, of the tapes in the tapes folder and those loaded
  from elsewhere: each has **the first screen on the tape** as its picture (a standard 6912-byte screen,
  found by its header or, with no header, by its size), as a grid or rows; the **blocks of the tape that
  has the focus** are listed under the list, with the block the picture came from marked, and scroll
  (`Tab`, the arrow and Page keys, the wheel); Load, Rename and Delete (the word `DELETE`) act on the
  files, and a renamed tape keeps its place among the recent ones. **Autoload Tape** is a checkbox on
  the menu, the same setting as the Preferences row. Dormant guard G-35 draws the window in a real one.
- **The Open browsers take a typed or pasted path, start where the last file was, and list the recent
  files (T-104, T-106, T-107).** File > Open and Floppy Disk > Load Disk are zenui 0.4.0's
  dialog now. The name field is always being edited, in Open as in Save: type or paste a path
  (absolute, `~`, relative to the folder shown, with `..`, in quotes as Windows' Copy as path gives
  it, or a `file://` address) and Enter opens the file or goes into the folder, and says why when it
  cannot; Tab completes the name; a pattern such as `*.tap` limits the list. A **file type**
  selector chooses all the Spectrum files, tapes, snapshots, disks, recordings, screens or Next
  programs, or all files (`Ctrl+Tab` goes to the next). **Recent**, first in the sidebar, lists the
  files opened last of every medium (opened in a browser or dropped on the window; 20 are kept, in
  the settings file, and what has gone is left out), under the file type chosen. `Ctrl+H` shows the
  hidden files and `Ctrl+D` the details (size and date, with heads that sort); how a folder was looked
  at is kept. Each of the two browsers starts in the folder of the file opened last with it, kept
  across a restart, and in the home folder when there is none or it has gone: it started in the
  folder ZenZX was run from, which from a launcher is whatever the launcher sets. New settings keys,
  all optional: `recentFiles`, `openFolder`, `diskFolder` and `fileDialog` (`hidden`, `details`,
  `sort`, `descending`). The edit boxes of the program (Preferences, the forms, the browsers' name
  field) take `Ctrl+C`, `Ctrl+X`, `Ctrl+V` and `Ctrl+A` (`Cmd` on a Mac), a caret, a selection and the
  word and line keys.
- **View > Screenshot saves the picture, and Manage Screenshots shows what was saved.** PNG
  (with the border when Border is on), SCR (the 6912 bytes of the display memory),
  Hi-Res SCR and Hi-Colour SCR (the Timex screens, written as `.hires.scr` and
  `.hicol.scr` so that a file says which mode it holds and a `.scr` is always the standard 6912 bytes;
  a hi-res file has the port's byte after its 12288, which holds its ink; a plain `.scr` of 12289 bytes is read as hi-res; File > Open, `-scr` and the script `scr` action load a `.hires.scr` or `.hicol.scr` into both screens and set the mode on a Next, or a hi-colour one on a classic machine with the hi-colour renderer, and refuse it elsewhere), Layer 2 and LoRes (`.nxi`: the palette
  and then the pixels, as zentools reads them), each greyed where it does not apply to what the
  machine is showing, and **GIF**, which records the next two seconds as 50
  frames (one of every two the machine draws, 25 a second, 4/100 of a second each) with the standard
  library's `image/gif` and a median-cut reduction to 256 colours for a picture that has more (one
  with 256 or fewer is kept exactly); it is encoded and written on its own goroutine, so the machine
  does not stop, and a toast says when it is saved. Files go in `screenshots/` (`-screenshots-dir`)
  as `screenshot_<machine>_<YYYYMMDD>_<HHMMSS>.<ext>`, where the machine is the name of the first
  BASIC program loaded, or the model, with every run of spaces and unsafe characters made one hyphen
  because the underscore separates the fields. **Manage Screenshots...** is a window like Manage
  Snapshots with a thumbnail of each file, as a grid or as rows of aligned columns, a Preview that
  shows a screenshot at a whole-number zoom and plays a GIF, and Rename and Delete asked as in the
  SD Cards window. `screenshot.go` (what is saved, and the names), `screenshot_gif.go` (the
  recording and the encoder), `screenshotdir.go` (the listing, and reading each format back as a
  picture), `screenshot_gui.go` (the menu), `screenshots_gui.go` (the window),
  `screenshot_test.go`, `screenshotdir_test.go`, `screenshot_gui_test.go`,
  `screenshots_gui_test.go` and, in a window, `screenshots_gl_test.go` (guard G-34). Closes T-100 and
  T-101 as limits (a classic machine's border is one colour in a screenshot; the classic TS2068 does not
  draw hi-res), and T-102 and T-103 (the 12289 rule, and the loader in `loadbin.go`); see `docs/RESOLVED.md`.
- **A tape starts by itself: the machine types what loads it.** Opening a tape (File > Open, a drop,
  `-tape`) resets the machine and a phantom typist presses the keys that load a tape on that model's
  own ROM, a frame at a time, as FUSE's does: `LOAD ""` on a 48K and a Timex 2068, ENTER at the Tape
  Loader of a 128K or a +2, ENTER and a wait on a +2A and a +3, the letters one at a time on the
  Spanish 128K of 1985; a tape that begins with CODE is loaded with `LOAD ""CODE` by the same routes
  (on a +3 as two commands). It waits for the ROM to have read all eight keyboard half-rows within a
  frame, so no pause is tuned per model, and plays the tape after the last ENTER, in Fast, Accurate
  and Turbo modes alike. In the window the machine runs ahead of the clock and is silent while it
  types, and a key of the person's gives the typing up. New **Autoload tape** preference (Machines >
  Tape, `"tapeAutoload"` in `settings.json`, on by default; the settings schema knows the key); with it
  off the toast says what to type. The headless program does it with `-autoload-tape` (off by
  default). Not on a Next, with a custom ROM, or over a snapshot. `phantomtypist.go`,
  `phantomtypist_test.go`, `phantomtypist_wiring_test.go`, `tapeautoload_gui_test.go`,
  `pkg/settingsconfig/tapeautoload_test.go`. Closes T-105; see `docs/RESOLVED.md`.

- **The debugger and zenscript share one command core.** The in-emulator debugger (the HUD and `zendbg`) and `.zen` scripts now read addresses, resolve symbol names, and compare memory through one shared layer (`pkg/debug`), instead of three grown-apart copies. Each machine has one symbol table: a `sym` from the debugger names addresses in a script's `wait-mem`, and a `sym` in a script names a view in the debugger's Watches window, in the same run. `sym` now adds to the table and `sym -` forgets it, in scripts as in the debugger (a script that reloads a rebuilt program writes `sym -` then `sym FILE`). A view made by naming a symbol follows that symbol when the table changes, and says so. Script `wait-mem` and `expect-mem` gained a type (`lives u16 >= 1000`, `name asciiz == "GAME OVER"`) and `wait-mem NAME changes`. An address over 64K is refused everywhere, rather than silently truncated. See docs/proposals/debugcore.md.

### Changed

- **Bare addresses in `.zen` scripts are hexadecimal now, not decimal.** To match the debugger and the ZX convention, a bare number in a script's `bin`, `wait-mem`, `expect-mem`, and in the `-bin-addr`/`-rom-at` flags, is read as hex: `8000` is `0x8000`. Write `#8000` for decimal. (The debugger already read bare addresses as hex; this aligns scripts with it.)
- **Untyped `wait-mem`/`expect-mem` reads a byte, so a value over 255 is now an error.** `lives >= 1000` with no type is refused (1000 does not fit the byte it reads) rather than silently never matching; write `lives u16 >= 1000` for the 16-bit value, or `#232` for the byte.
- **The bar's text grows only while its labels take 80% of the window's width or less, not 60%,** so that X2 and X3 begin in narrower windows (in the default face, X2 from 713 pixels wide and X3 from 1069).
- **A label that would run under the Help button is hidden.** In a window too narrow for all the labels the last ones are no longer drawn beneath the button, and the pointer does nothing over where they were.
- **The burger's three lines are a pixel further apart.** The top line is a pixel higher and the bottom one a pixel lower, the middle one where it was, so that the picture is still centred in the circle to the pixel.
- **The logo's colours go on moving in toolbar mode.** They had stopped while the toolbar was shown, because the menu bar's clock for them only ran when the labels were taking input; a frame that does not hand the bar its input (the toolbar, a dialog over the bar, the bar sliding) now moves the clock on all the same, with the pointer out of reach so that nothing else happens.
- **No text in a dialog goes beyond its box.** The Snapshots, Tapes, Floppy Disks, SD Cards and Screenshots windows, the card-choice window and the Export and card questions cut a line that is wider than the dialog, with two dots, where they had drawn it out of the box: the head lines (the end of a folder's name is what is kept), the notes under the list, the line that says a list is empty, and the SD Cards title. The Snapshots window's own text is shorter (`N snapshots. Load puts the chosen one in the front machine.`), as are the SD card slot lines. A test draws each window with a folder name of 144 characters, at three screen sizes, and checks that every piece of text is inside its dialog.
- **The Help menu is opened by a burger button at the right end of the bar, not by the logo.** The
  button is a thin circle with three thin lines in it, in the theme's text colour. The Spectrum
  logo (or rainbow) moved a little left to make room and is only a picture now; the menu is
  right-aligned with the button.
- **No display: the GUI says so and exits.** Without a display server raylib's window call failed
  silently and the program ran on, then died with a segmentation fault when it closed the window it
  never had. It now checks the window came up and otherwise prints "cannot open a window; no display
  is available" and exits with status 1.
- **Menu indicators sit in one column, and the check boxes are a fifth larger.** The checkbox of Autoload
  Tape, the Play, Stop and Rewind icons and the rings of Accurate and Fast were at three different indents in
  the Tape menu; the Machine menu had the same between its Pause and Stop icons and its model checks. A
  menu's checks and icons now share one column, a line and a half wide, and the labels start after it (zenui
  0.4.0). The check boxes and tick marks of every menu are 0.6 of a line high where they were half. The
  models under each maker in the Machine menu are no longer indented a level (`machines.json`, `indent`
  is 0 for all; a file of your own keeps the indents it has).
- **View > Border and Full Screen are checkboxes.** A box means an independent on/off option and a tick
  the current choice in a set, but Border Display and Full Screen were ticks beside the FPS Counter's box.
  Both are boxes now, and Border Display is called just Border. Unlike the FPS Counter they close the menu
  when chosen, as they did, since they change the size of the window the menu hangs from (zenui's new
  `Item.Box`: the box glyph without the keep-open of `Item.Toggle`).
- **The Machine menu has a Play row, and Reset has an icon.** The head of the menu is now Reset, Play, Pause
  and Stop, the same rows whatever the machine is doing, as the Tape menu's Play, Stop and Rewind are, each
  enabled only when it can act: Play while the machine is paused or stopped, Pause while it runs, Stop and
  Reset while there is a machine. Before, the second row changed its name between Pause and Play and a
  stopped machine could be brought back only by picking a model. Play on a stopped machine starts one of
  the model that was stopped (the one the menu has ticked). Reset has a recycle icon, two arrows chasing
  round a ring, drawn like the transport sprites.
- **The Load, Recent and Manage rows come in the same order, and are spelled the same, in the Tape,
  Floppy Disk, Snapshot and SD Card menus (T-110).** Each puts its Load row first, then Recent, then
  Manage, and a separator after them in the Tape, Floppy Disk and Snapshot menus (the Snapshot menu's group has a Load heading
  of its own, and the Floppy Disk menu's Insert Blank Disk moved below the separator; the SD Card section has no
  separator in it, its title being the break): Tape has Load Tape..., Recent Tapes and Manage Tapes...; the Floppy Disk menu has **Load
  Disk...**, a new **Recent Disks** and **Manage Disks...** (Manage Disks... was last); Snapshot has
  Load Snapshot..., Recent Snapshots and **Manage Snapshots...** (it came after Load
  Multisnapshot...); and SD Card has Insert Card in Slot 2... and **Manage Cards...** (last until
  now). The Info row is the last of each menu's section: Disk Info was above Manage Disks, and has no separator above it now.
  **Recent Disks** is the disks among the recent files (Load Disk..., File > Open or a drop), 15 as rows
  and a last row, "N more: Manage Disks...", that opens the window; it keeps no list of its own, so it
  shares the 20 of Recent in the browsers. Names: Open DSK Image... is **Load Disk...** (and the
  browser's title); Show Info in the Tape menu is **Tape Info**; the menu row Autoload tape is
  **Autoload Tape** (the Preferences row keeps its name); and a floppy is spelled **disk** wherever it
  is read in the program and the manual: the menus said disk, and the Floppy Disks window, the toasts, the
  info windows and the manual said disc in places. DSK, the `-disk` option, "on disk" meaning storage, and the
  console lines are as they were.

- **Save browsers ask before replacing a file** (zenui 0.4.0): Save As of a snapshot or a
  multisnapshot and New Empty SD Card Image show REPLACE on the button, and Enter or the button
  confirms, Escape keeps the file. The Export form's Browse... does not ask, as the form asks about a
  file that is there itself, and always did.
- **A double click in a browser** needs its two clicks within half a second on the same row; it was
  any second click on the selected row, so a row chosen with the keys opened on a single click.
- ZenZX needs zenui v0.4.0.
- **The debugger's text is in the font chosen in Preferences when that is a monospaced one,** and in
  Sinclair Narrow, as it always was, when it is not (Tom Thumb is the one bundled face that is not).
  A font picked while the debugger is open shows in it at once (`hudFontFor`, `debugHUD.SetFont`).
- **Developer > Debugger closes the debugger when it is open,** as `Alt+D` does; it only ever
  opened it. `Alt+D` is now in the Help window's key list and in the manual's, where it was missing.
- **The Help menu is the Help and Tools menu,** in the hint over its button and in the documents: it
  holds the debugger under Tools, which "Help" did not say. Its rows are as they were.
- **The debugger's buttons work, and there are three of them: Run, Step into and Reset.** The five that
  were drawn did nothing: no click reached them. A press now runs the button's command (`run`, `step`,
  `reset`) and leaves in the transcript what typing it leaves; the button under the pointer is lit and
  the status beside the row names it. Pause is gone (the machine is paused for as long as the debugger
  is open), the second Run is gone (it was the first again), and Stop, which reset the machine, is
  Reset with the Machine menu's picture for it, since Stop in that menu ends the machine
  (`hudButtons`, `debugHUD.UpdatePointer`).

### Fixed

- **`quit` typed in the debugger closes it.** It gave the keyboard back to the machine and left the
  panel on the screen: the command cleared the debugger's hold on the keyboard without starting
  the slide that takes the panel away. From there Developer > Debugger played the opening slide over
  the panel that was still showing, and with Escape set to Disabled (the default) only `Alt+D`, pressed
  twice, would close it. `quit` now closes the debugger the way `Alt+D` does
  (`TestHUDQuitClosesThePanel`, which fails with the fix taken out).

## [0.50.0] - 2026-11-21

A substantial minor release gathering the drawer, SD-card and floppy work, the
shipped Next demo card, the Microdigital and zenpoint custom ROMs, the menu
rework, and a documentation sweep.

### Added

- **A snapshot is loaded into a machine of its own kind, and the window makes one when it has none.**
  A snapshot is the state of a 48K, a 128K or a +3, and loaded into another kind of machine (a 128K's
  pages into a 48K) it was a picture that did not run. Now opening one (a Snapshot menu row, Manage
  Snapshots, Quick Load and `F10`, File > Open or a drop) makes a machine of the snapshot's kind (a
  48K, a 128K, a +2A or a +3 with the Sinclair ROMs: the file does not say which ROM it had), brings it
  to the front and loads the snapshot into it, as the New tile of the dock adds a machine; the machine
  that was shown goes on behind. The same snapshot opened again goes into the machine it made and
  does not make another. Where adding machines is off in Preferences none is made: a snapshot of the
  machine's kind goes into it, and any other turns it into the model the snapshot needs. One that
  fails to load leaves no machine behind. **With no machine running** the snapshot functions are
  there to choose: Quick Load (and `F10`), Load Timestamped and Manage Snapshots start the machine of
  the snapshot that is chosen, File > Open takes a snapshot (and says "No machine is running" of any
  other file), and the rows that save or look into a machine are greyed until one runs. `-snapshot`
  starts the snapshot's model when `-model` (and `-multi`) is not given, in the window and in the
  headless program. A snapshot loaded into a machine that is not of its kind by any other way is
  refused ("the snapshot is of a 128K and this machine is a 48K"), as a script's `snapshot` verb is,
  naming the `-model`; a TS2068 is not refused, as it never was, and a Next has a kind of its own (the
  entry below). `snapshotmodel.go` (the
  kinds, and reading what a `.zxs`, `.sna`, `.z80` or `.szx` is of), `snapshotopen_gui.go` (the deck),
  `snapshotmodel_test.go` (every model and format, with the files `.zxs`, `.sna`, `.z80` and `.szx`
  that are saved and the ones in `testdata`), `snapshotopen_gui_test.go`,
  `snapshotstopped_gui_test.go`.
- **A Next has snapshots (T-99).** Quick Save, Save Timestamped and Save As of a Next write a `.zxs` that holds its
  whole state (`nextstate.go`: the SRAM, the NextREG file, DMA, copper, sprites, palettes, tilemap, Layer 2, DivMMC,
  the SD controller, the sound chips), as a chunk (`NX`) beside a model code in the header, and loading one makes
  a Next, as a 128K's makes a 128K (`classNext` beside the other kinds; `snapshot_next.go`). Before this a Next was
  saved as a +3 without its drive, which kept the RAM of the Spanish +3 and none of the hardware, so that loading
  it into the machine the window made (the +2A of its header) ran a program on a screen and a sound chip that
  nothing had set up: Layer 2 came back, the program started, and the picture and the sound were noise. Loading
  cancels what the boot cache had arranged for the machine (`zx.next.cachePending`, the hand-over and settle
  watches) and clears the sprite and Layer 2 pictures kept for the graphics card, so that nothing of the machine
  that was there is drawn under the one that comes. A Next snapshot is of one build: the state is read by the
  layout of the program's structures, and a file that another build saved is refused with a message that says
  so (the others are not); it does not hold what is on the SD card, but it records which cards the Next had and is
  loaded over them (the next entry); and a Next that is loading a tape cannot be saved (it
  says so). Snapshots made by earlier builds of a Next cannot be recovered and are to be saved again. A Next
  takes only a Next's snapshot, and a Next's is loaded only by a Next. `-snapshot` and a script's `snapshot` verb
  start and load a Next the same way. `snapshot_next_test.go` (round trip, the header and kind, mixing refused,
  another build's layout refused, the boot cache called off), `snapshotopen_gui_test.go`.
- **A Next snapshot knows which cards it was made over, and finds them again.** A snapshot of a Next that boots
  NextZXOS says what was in each slot: the card's signature (the four bytes of its partition table's disk
  signature, which survive anything NextZXOS writes to the card), its size and the layout of its partition
  table, and the name of the file as a hint (never its folder: snapshots get sent to others). Only a
  card that was mounted is recorded: the first, which the Next boots from, and the second only when the
  firmware has read from it (`SDCard.served`: NextZXOS reads a card's partition table to mount it, and a card put
  in after it started is not read until its Browser is told to remount; against the real firmware, a second card
  put in before the start is read and one put in after is not). A card that was inserted and never mounted is
  nothing the machine's state depends on, so it is not asked for and is not given a signature. The record is a
  chunk of its own (`NC`, before the machine's state) that a build that does not know it skips. A card that has
  no signature (the standard one has none) is given one the first time a snapshot is made over it, since
  there is nothing else in a card that a copy of it does not also have; a card opened read-only cannot be, and
  its snapshot is of its size and layout, which any copy of it shares, so any card like it is taken for it.
  A card that ZenZX makes (New) is signed from the start, and a copy made in the SD Cards window is given a
  signature of its own, so that a snapshot made over one is not taken to be made over the other. Loading finds
  the cards by that, wherever they are and whatever they have been called: in the folders the boot files and
  cards are kept in, the folders of the cards the machines have, and the snapshot's own; and says nothing when
  it finds them all. When one is not to be found, the window says which, by the file name it had in quotes, its size
  and the slot it was in (and the message that nothing was loaded when it is cancelled says it again), and asks for the card to be chosen. The dialogue is one line (the snapshot needs the card "name" (size),
  which is in use by machine 2, or was not found, or could be any of several) and a list of the card images of the folders
  looked through, as the SD Cards window lists its cards. The ones that can be chosen come first and are said to be **the same
  card** (the signature), **same layout** (a copy: the card's size and partition layout with another signature) or **very
  different**; then the ones that cannot, which are listed all the same and cannot be selected, by mouse or keys:
  **IN USE, machine N**, **TAKEN BY CARD n** and **NOT A CARD IMAGE**. Buttons: **Cancel**, **Browse...** (the file
  browser, for a card that is not in the list: it opens in the folder of the card in use, where its copies are, and then
  in the folder of the last file chosen, and a file chosen is in the list afterwards), **Choose** (Enter) and **Load**, which
  cannot be pressed while the first card has no file. Only the first sector of a card is read (size, partition layout,
  signature): a file chosen that has the size and layout of the card is taken for it, as a copy is, without a note, and is
  handed to the loader as approved. A file that is very different (another size, laid out very differently, no signature
  to tell it by) is said to be, and Load goes ahead with it only after a note that says what it may come to (a Next that
  was working with files on the card may not find them where the snapshot expects them, saving to the new card could
  affect what is on it, and a file with no NextZXOS files on it is said to have none); **Choose another** lets it go and
  brings the list back. The first card is needed, and a second that is not found may be left out, the second slot then
  being empty. **Cancelling the file browser** (Escape, its Cancel, or a click outside it) brings the dialogue back as it
  was: the old dialogue kept its answer to the click on its button and gave it again the moment the browser was gone, so
  that the browser opened again for ever and the dialogue could not be left; the new one is not a `zenui.Modal`, and has
  no answer to keep. Each of several machines' cards, in a multisnapshot, is chosen in turn, each with its machine said.
  A Next that the window makes for a snapshot is given the boot chain and its cards **before** the
  state goes over it: a Next the deck makes has no boot chain, and a snapshot taken at the NextZXOS menu loaded
  into one had no card for the DivMMC to read. The loader refuses a snapshot over cards that are not its own
  all the same, for the ways of loading one that have no window to ask in (a script, `-snapshot`), and says
  which card; what the person chose to go on with is passed to it. A multisnapshot is the same for each of its
  Nexts: the cards of all the machines are found, or asked for in one dialogue (each line says which machine),
  before the question about closing the machines that are running, and a card that cannot be had refuses the
  whole, as before. What a snapshot says about its cards is not believed, since a snapshot is a file that
  comes from anywhere: the list is refused when it is bigger than any the program writes (64 KB: it is not read
  past its header), has more than two cards, a slot that is not 1 or 2 or the same twice, a size that no card has
  or a partition table that is not 64 bytes, and a name is cut to 80 characters and has no control or invisible
  characters in it (a line break would write a line of the dialogue). The folders are read as they are (a name with
  `[`, `*` or `?` was taken for a pattern and never searched; the empty name searched the folder the program
  was in), and only an ordinary file is looked at, so a pipe or a device named `x.img` is no longer opened (it hung
  the search). Cards that could each be the one, with nothing to tell them apart by name (cards that had no signature,
  copies made outside ZenZX), are no longer picked between by their order in a folder: the dialogue says which
  they could be and asks. The cards are looked at again at Load, before a machine is made or closed: a card
  that another machine took, or that is gone, or one file given for two slots or two machines, is refused
  by name and changes nothing (a machine was being turned into a Next first, and a card another machine had
  was opened a second time), and a button that is not one of the dialogue's is no answer (it was Load). A
  snapshot's chunk that claims more than the rest of the file holds is refused without making room for it (any
  chunk of any snapshot: it could claim 4 GB). `pkg/nextcard/identity.go`, `cardrecords.go`, `cardsearch.go`, `cardsask_gui.go`,
  `snapshotcards_gui.go`; `pkg/nextcard/identity_test.go`, `cardrecords_test.go`, `cardsearch_test.go`,
  `snapshotcards_gui_test.go`, `cardcopy_identity_gui_test.go`, and against the real firmware (dormant guard
  G-32) `snapshot_cards_hw_test.go` (which also checks which cards the firmware mounts), `sdcard_served_test.go`; the adversarial tests
  `cardadversarial_test.go`, `cardadversarial_unix_test.go`, `cardadversarial_gui_test.go`,
  `snapshot_hostile_chunk_test.go`, `pkg/nextcard/identity_special_unix_test.go`.
- **Snapshot > Load Snapshot... and Recent Snapshots.** Load Snapshot... is a file browser that loads any
  snapshot (`.zxs`, `.sna`, `.z80`, `.szx`, and `.zms`) and is there to choose with no machine running, as
  Quick Load is. Recent Snapshots lists the named snapshots that were saved with Save As or loaded, the newest
  first, fifteen at most, the file's name and its folder when two have one name; the ones that Save Timestamped
  made and the quick save are not in it (they have menus of their own), a file that is gone is not shown, and
  the list is kept in `settings.json` (`recentSnapshots`). `snapshotrecent.go`, `snapshotrecent_test.go`,
  `snapshotrecent_gui_test.go`.
- **Multisnapshots (`.zms`).** Snapshot > Save Multisnapshot... (for two machines or more) pauses every
  machine, takes a snapshot of each, and saves them in one zip file, with how the window shows them: the layout
  (Side by Side, Grid, a main tile...), which machine is in front, the zoom and the names the machines have in
  the dock; the machines are then running or paused as they were. Snapshot > Load Multisnapshot..., Load
  Snapshot..., File > Open, Recent Snapshots, Manage Snapshots and a file dropped on the window load one: **the
  machines that are running are closed and replaced by the ones in it, and the window says so and asks for the
  word `YES` first** (with none running it loads at once). It is all or nothing: every snapshot is read and every
  machine made and loaded before the old machines go, so a file that cannot be loaded (damaged, of another
  build, too many machines, Multi off in Preferences) leaves the window as it was and says which machine it
  was. A multisnapshot is not dropped on a Next's card, whatever the Next is doing. `multisnapshot.go` (the
  file), `multisnapshot_gui.go` (the deck), `multisnapshot_menu_gui.go`, `multisnapshot_test.go`,
  `multisnapshot_gui_test.go`, `multisnapshot_open_gui_test.go`.
- **The dock slides in for a machine that a snapshot made.** The machine appears in the dock, its picture
  growing into place, with a chevron as wide as the picture bouncing over it (a big hop, a small one, and again; a white V of big
  square pixels with a black outline, a 34 by 16 picture, its outline two pixels thick, expanded to the picture's width, to be seen against a game's busy screen). The dock stays three seconds after it is in and
  then slides out as it does when the pointer leaves it; the chevron stays at the bottom of the window, pointing at where the dock is,
  six seconds longer, until the pointer is on the picture, or the machine is gone. A pointer on the dock
  keeps it open, as it always does, and so does a dock opened with `Alt+M`; with the dock off in
  Preferences none is shown. A snapshot loaded again into the machine it made makes none, and no dock.
  `dockreveal_gui.go`, `dockreveal_gui_test.go`, and dormant guard G-31 for the drawn chevron
  (`dockreveal_gl_test.go`).
- **Builds are numbered.** `-version` and the About window say `0.50.0 (build N)`: a whole number that
  goes up by one with each release that is built and is never reset, by a new version or by a
  re-release of one, so that two binaries that say the same version are told apart. 0 is a build made
  from a tree between releases. The release adds one in its `build-number` step (`bump_build.sh`, which
  edits `pkg/version/build.go`), before anything is built.
- **What matters is no longer said on the console alone.** `Alt+I` opens the tape's window (as Tape > Show
  Info) instead of printing the blocks, `F12` the snapshot info window and `Shift+F12` the diagnostics window
  (as `F3`), and `F7` and `F5` say in a toast how to load a disk and how to use the blank one. A model or a
  ROM that cannot be switched to, a font that cannot be used, settings that cannot be saved, a Next whose boot
  files, SD card or second card cannot be used (or whose card is write-protected because it could not be
  opened for writing), a disk that was not saved when its machine closed or before a blank one went in, a
  disk whose file changed behind it (it is not written over; Save does it), sound that would not start,
  "adding machines is off", and why the zoom and the border keys did nothing, are said in a toast. What is
  found before the window is up (settings or `machines.json` that could not be read, snapshots moved into
  their folder, a menu bar that could not be built) is said when it is: a toast for one thing, a Notices
  window for several. The console says them too, as it did.
- **Snapshot > Load Binary... is a window of three tabs over the machine's memory: Load file, Peek and
  Poke, and Hot Memory.** Nothing is typed in it that is refused afterwards. **Load file** is `-bin`,
  `-binaddr` and `-binstart` with a **Memory** list (a 48K and a TS2068 have none, and it is not
  shown), an **Address** that is four hex digits that cannot hold more than the memory chosen has, and
  a **Start at** tick with its own address, which follows the load address until it is typed in, and
  is not offered in a RAM page. **Load** is greyed out until there is a file, it is not empty, and it
  fits; the note says which of those it is not (a folder, a missing file, an address in ROM or where no
  RAM is paged in, a run that would pass the end of the memory, with the way out: "choose a RAM page in
  Memory"), or how many bytes go from where to where. **Peek and Poke** shows the dump as the machine
  runs, with no Peek to press, steps it forward and back across the end of a page (the buttons are
  greyed out at the ends), and takes the bytes to write as hex digits and nothing else, two to a byte;
  **Poke** is on when they are whole bytes that can be written there. Bytes written as decimal with a
  `#`, or as `0x3E` and `$3E`, are no longer accepted: there is no way to type one that is refused.
  `Page Up` and `Page Down` page the Peek and Poke dump as well as the Hot Memory one, and the arrows,
  the Page keys and Backspace go on while they are held (`withKeyRepeat`, `binary_gui.go`).
  A click in an address selects it, so that the next digit replaces it; `Tab` goes round the boxes.
  **Hot Memory** is a hex editor over the running machine: a drop-down chooses the
  CPU's 64K as paged in now or one RAM page, each listed with where it is paged in and whether it is
  the screen's; the dump is read again every frame and lights what changed. It types two ways, chosen
  with the **Hex** and **ASCII** buttons, with `Tab`, or by clicking in the column to type in: hex
  digits, which write a byte as the second goes in, or characters, one to a byte (printable ASCII;
  the other keys are not taken). The place the next key goes is a block that flashes (half a second
  lit, half dark, lit again at every key or move) on the digit or the character, and the byte is
  outlined in the other column; **Go to** is a box of hex digits that cannot pass the end of the
  space. ROM is shown dim, with no block, and refuses a write. What a page is depends on the
  model, and is one layer (`pagedmem.go`, `hotmem.go`) under all three tabs and `-binpage`: none on a
  48K and a TS2068; eight 16K banks, `0` to `7`, on a 128K, +2, +2A and +3; 224 pages of 8K, `0` to
  `223`, on a Next, where bank N is pages 2N and 2N+1. A write to the bank that is on screen goes to the
  picture too, as a CPU write does, and a Next page that is the screen's too; a +3 in special paging has
  RAM at 0 and is all writable. The dumps are drawn in a monospaced face: the font chosen in
  Preferences when it is monospaced, and otherwise the monospaced one whose cell is the closest in
  size (`fonts.Monospaced`, `fonts.NearestMonospaced`: Tom Thumb, which is proportional, gets Spleen).
  `binary_gui.go`, `hotmem_gui.go`, `monofont_gui.go`; `binary_gui_test.go`, `hotmem_test.go`,
  `pagedmem_test.go` (every model: 48K, TS2068, the 128K family, the Spanish models and the Next),
  `pkg/fonts/monospaced_test.go`, `TestGLHexDumpFontFollowsTheChosenFont` (dormant guard G-29).
- **`-binpage` puts `-bin` in a RAM page.** `-bin` puts a file in the memory as the CPU sees it, so on a
  128K, a +3 or a Next what it lands in depends on what is paged in; `-binpage` names the page (a bank
  `0` to `7`, or on a Next an 8K page `0` to `223`), `-binaddr` is then the address in it, a longer
  load goes on into the next page, and PC is left alone unless `-binstart` says. A page that is not
  there, a model with no pages and a load that would pass the last page are refused, and in the
  headless build the program exits with the reason. `-bin` alone is as it was: what it would put in ROM
  is dropped without a word.
- **Snapshot > Load Timestamped loads the snapshots that Save Timestamped made, ten of them, and
  More... holds the rest.** The ten newest are rows of a submenu, each with its date and time (and
  its format when it is not `.zxs`); with none the row says so and is greyed. Choosing one loads it
  into the front machine, which waits paused or plays as Preferences says a loaded snapshot does.
  **More...** opens a menu of the older ones where the pointer is, which is a menu of its own because
  zenui has one level of submenu: up to twenty more are listed as they are, and past that they are
  grouped, newest first, as **Today**, **Yesterday** and a group for each of the days of the last
  week, a group for each **Week of** (from a Monday) for the five weeks after, and a group for each
  month, each with its count and its snapshots as a submenu; a group of more than twenty-five lists
  twenty-five and **N more: Manage Snapshots...**. Only a name that Save Timestamped makes is listed;
  a snapshot that has been renamed or copied is in the Snapshots window. The menu is made again when
  the folder changes (one `stat` a frame) or the day does. `snapshotmenu_gui.go`, `snapshotgroups.go`;
  `TestLoadTimestampedRows`, `TestSnapshotMenuFollowsTheFolder`, `TestLoadTimestampedLoadsTheSnapshot`,
  `TestMoreSnapshotsOpensTheGroups`, `TestMoreSnapshotsFlatWhenFew`, `TestMoreSnapshotsOfAFullGroup`,
  `TestGroupSnapshotsByDayWeekAndMonth` and the other tests of `snapshotgroups_test.go`.

- **Snapshot > Manage Snapshots... is a window that loads, duplicates, renames and deletes
  snapshots,** as the SD Cards and Floppy Disks windows do for theirs. It lists every snapshot in the
  folder, newest first, with size and date. **Duplicate** makes `name-2` (then `-3`, and so on)
  beside it, never over another file. **Rename** asks for the name, checks it, and then asks whether
  to go on; the extension stays (a name typed with another format's is refused: the extension is
  what says how the file is read). **Delete** asks for the word `DELETE` typed exactly. `Enter`
  loads the chosen one, `Escape` closes the window, and it fades in and out with the other windows.
  The questions are the SD Cards window's, which now takes the noun, the extension and the size in
  words (the card's own are as they were: `TestCardQuestionsAreUnchanged`).
  `snapshots_gui.go`, `sdcards_manage_gui.go`; `TestSnapshotsWindow*`.

- **Every snapshot goes in the `snapshots/` folder,** which `-snapshots-dir` can move. Quick Save
  (`F9`), Save Timestamped (`Shift+F11`), Save As's browser, Quick Load (`F10`), Snapshot Info and
  Diagnostics all use it; it is made when the first snapshot is saved. The quick saves and timestamped
  snapshots that earlier versions left in the folder ZenZX runs in are moved into it at start, by
  exact name, never over a file that is there already (it stays, and the console says so), and not
  at all when the snapshots folder is that folder. `snapshotdir.go`, `input.go`, `snapshot.go`;
  `TestMigrateSnapshots`, `TestListSnapshots`, `TestTimestampedNamesRoundTrip`.

- **The Custom ROM menu reads the folders of `custom-roms/`, two levels down.** Each folder with a
  ROM in it is a submenu, ahead of the ROMs of `custom-roms/` itself; a ROM in a folder of that
  folder is listed in its submenu as `inner/x.rom` (zenui has one level of submenu, so a folder's
  folders are flattened into it); a folder whose name begins with a dot, a folder with no ROM, and
  anything deeper are left out. A folder with more ROMs than fit under its row goes in pages
  (`Name`, `Name (2)`), and when the dropdown has more rows than half the window's height the rest
  go under **More...** (`More... (2)` and so on), a folder's ROMs among them as `folder/x.rom`. The
  `-custom-roms-menu` selector lists the same ROMs as `folder/x.rom`. A ROM picked from a folder
  loads by its path under `custom-roms/` and then asks for the bank as before
  (`custom_roms_tree.go`, `menubar_gui.go`).

- **The menus have their groups titled, and the Tape menu has play and stop buttons.** Machine (its
  Reset, Pause or Play and Stop), Tape, Snapshot, View, Theme and Theme's Font submenu now open each
  group with a heading, as Help and Storage already did (File is one group with Quit set apart, and
  Custom ROM lists the ROMs there are, so neither has any). The File menu loses the separator above
  Preferences. **Tape > Play** and **Stop** are two rows, each with the Machine menu's play and stop
  sprite, where there was one row, "Play / Stop": Play is greyed with no tape or while it plays, Stop
  while it does not, and `Alt+P` still plays and stops with one key. **Rewind** has the tape deck's
  rewind sprite, and is greyed with no tape loaded. **Accurate** and **Fast** are radio buttons under a "Mode" heading (a ring, with a dot
  in the chosen one, drawn by the program; Turbo shows as Accurate), where one row toggled between them;
  they are greyed with no tape. The rows' places in each menu moved
  with the headings (`themeFontAt` is where Theme's Font row is). `tapemenu_gui.go`,
  `menu_titles_gui_test.go`, `tapemenu_gui_test.go`.

- **The Microdigital ROMs, checked against Rodolfo Guerra's package of the originals.** His five files
  (`TK90X_v1ES`, `TK90X_v2BR`, `TK90X_v2ES`, `TK95BR`, `TK95ES`) are byte for byte the five Microdigital
  ROMs of `custom-roms/`, so none changes and none is added; `custom-roms/README.md` now gives his
  file name beside each, and says what each ROM does about the language (`TK90X-pt-BR.rom` is his
  `v1ES`, the one that reads the switch, and shows Spanish at its default). His entry in
  `ACKNOWLEDGEMENTS.md` (so in Help > Acknowledgements) now names his book, *Generación TK90X* (the history of the
  TK90X), and his supplying that package; the window shows the title as `Generacion`, its font having no
  accented letters (`ackPlain`).

- **The Microdigital language switch, a setting.** The TK90X and TK95 had a diode that chose their
  messages' language by the level of bit 7 of the ULA port, and Microdigital ROMs such as
  `TK90X-pt-BR.rom` read it before they show a message; with nothing behind the port the bit always
  read high, so that ROM answered in Spanish. File > Preferences > Machines > **Language switch**
  (**Spanish**, the default, or **Portuguese**) now sets it, for the 48K models only (the Amstrad models,
  the Timex and the Next read the port as they always did), and the choice is
  saved (`"microdigital"` in `settings.json`); `-language-switch spanish|portuguese` sets it for one
  run, in the window and in the headless program, and is not saved (`microdigital.go`, `io.go`).
  Checked with the real ROM: the same error shows `Variable inexistente` at Spanish and `Variavel
  inexistente` at Portuguese. The other four ROMs do not read it and answer as they did. The default
  leaves the port as it was, so a program that never asked sees no change.

- **Help > ZenZX Manual, and the manual on a panel of its own on the download page.** The row opens
  `zenzx-<version>-manual.pdf` in the system's PDF reader when it is in the program's folder, the one
  above it, a `docs` folder in either or the folder the program was started from (`manual.go`); else
  it opens the release's copy on GitHub in the browser, or the releases page for a build that is not a
  release. It needs no machine. The page (`tools/site_page.py`) gives the manual a panel between the
  download and every file, with its size and SHA-256, and a **Manual** link in the header that goes
  straight to the PDF; the "Every file" tables still list it. `manual_test.go`, `logomenu_gui_test.go`,
  `scripts/test_build_site.py`. Not seen: the PDF opening in a real reader on Windows and macOS
  (`rl.OpenURL` is handed the path).
- **Custom ROM > Download more ROMs.** After the ROMs of the custom-roms folder the dropdown has a
  separator and a **Download more ROMs** row with a submenu of two pages, opened in the browser:
  **Rodolfo Guerra ROM mods** (<https://sites.google.com/view/rodolfoguerra/>) and **Speccy4ever ROM
  archive** (<https://speccy4ever.speccy.org/>). Like the Help menu's website row it opens a page, so
  it works with no machine running (`needsMachine`); the bank choice that follows picking a ROM does
  not have it. `custom_roms_menu_gui_test.go`.
- **The Download more ROMs pages come from `custom-roms/rom-archives.json`.** The submenu is built
  from that file when it is there: a JSON array of `{"text_label", "url"}` objects, the label being
  the row's text and the url an http or https page. The file shipped in `custom-roms/` lists the two
  pages above, so the standard distribution looks as it did; without the file the menu has those two
  in the program. An entry with no label, or with no http(s) address, is left out and a warning goes
  to the console; a file that is not the list, or has no usable entry, gives the two standard pages;
  `[]` takes the separator and the row away. The file is read again when it changes (its time and
  size), so editing it shows in the menu without restarting; more pages than fit under the row are
  cut to the ones that do. `rom_archives.go`, `rom_archives_test.go`, `custom_roms_archives_gui_test.go`.
- **Full screen (T-97).** `Alt+Enter` and View > Full Screen put the window, without its border,
  over the whole of the monitor it is on, at the mode that monitor already has, so the desktop's
  resolution does not change; the same again puts it back, at the size and the zoom it had. Windows
  has no full screen for a program that does not make one, and macOS and Linux have the window
  manager's, which this does not replace. The window is then a size the system gave it, which the
  display already copes with (T-75): the picture is the largest whole zoom (up to X 5) that fits,
  in the middle of the frame; a tiled layout fills the window; and nothing asks the window for a
  size meanwhile (the snap back after a drag, the zoom steps, `PgUp`/`PgDn`, the zoom rows of the
  menu, the monitor clamp). The zoom the person chose is not changed and is the one the settings
  keep. `F11` is full screen too, which it took from the timestamped snapshot it used to
  save (that is `Shift+F11` now, and Snapshot > Save Timestamped as before). `fullscreen_gui.go`; `TestGLFullscreen` (G-22) drives it in a
  window under Xvfb, `TestViewMenuFullScreenRow` the menu row. Seen only on Linux with no window
  manager (T-97).
- **The manual as a PDF and the examples as a zip, with every release (T-98).** The release workflow's
  new Documents job (`documents.yml`) attaches `zenzx-<version>-manual.pdf` (A4, a contents list,
  bookmarks, the pictures; `tools/build_manual.py`, with the runner's Chrome),
  `zenzx-<version>-examples.zip` (`tools/build_examples.py`: the three examples with their
  launchers and the prebuilt tape and `.nex` files, the same bytes for the same tree) and a
  checksum file; the page lists them in a new section. `make manual-pdf` and `make examples-zip`
  make them locally. The job runs after the release is published and a failure only leaves them
  off. Its tools have tests (`scripts/test_build_manual.py`, `test_build_examples.py`), which CI
  runs.
- **Launchers for the examples, for people who have never heard of Python.** The connected world and
  the chat room have a host program in Python. `examples/launch.py` starts an example on every
  system: it finds ZenZX (a `bin` folder, the PATH, the `ZENZX` variable), or says that it is free
  and offers to download the right one from the page, checked against the SHA-256 the page lists,
  and starts it with what the example needs. Windows gets `run.cmd` and `chat.cmd` (double-click),
  macOS `run.command` and `chat.command`, Linux `run.sh` and `chat.sh`, and the Next example one of
  each (`next/run.*`). When there is no Python (the stand-in that Windows keeps under the name, and
  Apple's, do not count) the launcher says in plain words what Python is and that nothing needs
  installing, and Enter downloads a private copy into the examples' own `python` folder, by ZenZX
  itself (`-fetch python`, below): python.org's embeddable Python on Windows (3.8 on Windows 7), a
  python-build-standalone build on macOS and Linux, each checked against a SHA-256 in the program;
  `O` on Windows opens the download page instead. On macOS and Linux, in a terminal, it asks how
  instead, and offers only what the computer has: the private copy, Homebrew, the system's own
  package (apt on Debian and Ubuntu, dnf or yum on Fedora and Red Hat, run as the administrator
  or through `sudo`), a separate environment made by uv, conda, mamba or micromamba, or installing
  it oneself. A window that would close on an error
  waits for a key first. The `.cmd` files are kept CRLF by `.gitattributes`; every script
  that starts with `#!` now has its execute bit, and the archive marks them by that. The shell
  scripts are POSIX sh, for the `sh` of macOS and of Debian alike (`build.sh`, `build_headless.sh`,
  `build_linux.sh` and `build_windows.sh` said `#!/bin/bash`, and the Makefile and
  `run_next_divmmc.sh` ran scripts with `bash`); `scripts/test_shell_scripts.py` keeps them so.
  `scripts/test_launch.py`, `scripts/test_findpy_sh.py`. The `.cmd` files were run under Wine with
  the real Windows Python 3.12.10 and a stand-in `zenzx.exe`; Windows itself has not (T-98, G-23).
- **ZenZX is a downloader (`pkg/fetch`, `-fetch`, in both builds).** What the Next's first-start
  download did is now general, and the launchers use it to get Python, so that they need no curl,
  wget or PowerShell (a Windows 7 has neither curl nor a PowerShell that speaks the TLS of today;
  Go's own does). `-fetch python` fetches Python into `-fetch-to`; `-fetch ADDRESS` downloads a file
  (`-fetch-sha256` checks it, `-fetch-unpack` takes a zip or `.tar.gz` apart, `-fetch-strip` drops
  leading folders); `-fetch list` says what it knows by name; `-fetch-how` names the way,
  `-fetch-yes` takes the first, `-fetch-force` fetches again. A download goes to a `.part` file, is
  checked (SHA-256) before it takes its name, carries on from where a cut-off one stopped, tries
  again with growing waits, gives up on a connection that has said nothing for 30 seconds, tries
  its mirrors in order, honours the proxy of the environment, and says in plain words what went
  wrong. The unpacker refuses names that go outside the folder (`..`, absolute, drive letters) and
  links that do, and where links are not supported (Windows 7) it makes copies. An install is made
  beside the folder and swapped in once it is whole and has the file it is meant to have, so a
  failure leaves the old one. Windows 7 and Vista get Python 3.8.10 (found with `RtlGetVersion`,
  which does not lie as `GetVersion` does). `pkg/nextcard` downloads through it too (`fetch.File`),
  with its tests unchanged. `scripts/test_fetch_cli.py` runs the real program against a local
  server (a checksum that does not match, a menu in a terminal, fake brew, apt-get and uv);
  `scripts/test_findpy_cmd.py` runs `findpy.cmd` under Wine, including as a Windows 7 and with
  the program for people (built for the windowed subsystem), which a batch file has to be told to
  wait for. `get_python.ps1`, which did this on Windows with PowerShell and a signature check, is
  gone. (T-98, G-23.)
- **File > Export...** makes a program of one file from the machine on the
  screen: a copy of the ZenZX that is running, with the machine as it was at that moment after it
  (a `.zxs` snapshot, a model and a checksum, behind a trailer the program finds at its own
  end). Nothing else goes with it: it needs no ROM file, no settings and no snapshot, and when it
  is run it opens a window and goes on from where the machine was, with the window as it was:
  the border shown or hidden, the FPS counter, the menu bar fixed or left to hide, and the menus'
  preferences (theme, font, zoom, scale, dock, drops, tape deck), which are the program's own and
  not written to the settings of whoever runs it (`-noborder` on its command line still wins for
  the border). A program exported from the headless ZenZX has no window to carry and starts with
  the usual settings. The machine is paused the
  moment the item is picked, whether or not the name is asked for in the form that follows
  (what Export does, a box for the name, the folder it goes to, and **Browse...** to pick another;
  a name that is there already is replaced only when **Export** is pressed again), and is put back
  as it was (running or paused) once the program is written or the form is cancelled. It exports the 48K, 128K, +2, +2A and +3 and the Spanish models; a Next
  and the Timex machines say so and are not exported, and the tape's position is not kept. A
  program that carries a machine can export another: the old machine is taken off first, and a
  damaged one is refused and not mistaken for none. `-export-program PATH` does the same from the
  headless program at the end of a run, and `-export-stub PROGRAM` names the ZenZX to make it
  from, to make a program for another system (a Windows ZenZX makes a Windows program). Tests:
  `standalone_test.go` (the file; a machine put back is the machine that was exported, field by
  field and 100 frames on, in nine models) and `export_gui_test.go` (the menu, the pause, the
  browser's cancel and accept). Run on a Mac (2026-11-24): the
  exported program works. What has not run: a program on Windows, and one seen on a Linux screen (T-89).
- **The Machine menu's Pause row says what it does, and there is a Stop.** The row reads **Pause**
  with the pause icon while the machine runs and **Play** with the play icon while it is paused
  (the debugger's own sprites, drawn in the row by `Item.Icon`, new in **zenui 0.3.4**), and **Stop**, with its
  icon, ends the machine: it goes from the dock and its place is taken by the others. When the
  last machine is stopped the window shows only its background (the gradient and lines that are round a picture, with no picture and no shadow) and a small figure waiting on it, ten pictures drawn by hand (the `frame*.png` files in `sprites/wait`, with `sequence.txt` for what it does with them, which any others can replace): a long rest between its gestures: a blink, three taps of a foot, a look to its right, two blinks, and round, with the menu bar and the dock
  (whose **New** button, and the Machine menu's models, start a machine again). A machine that is
  in front or tiled is stopped with an animation, as the end of a life in Manic Miner and Jet Set
  Willy was: a ground of cardboard, like the floor of a toy theatre, comes up from below the window
  with the bin and the small ZX Spectrum on it; a leg comes down from the top of the window and a
  boot stamps the Spectrum flat; and the ground goes back down, with the bin and what is left of
  the Spectrum (about 2.8 s in all). The bin has weight: it is thrown up a little when the ground
  stops, pushed down when the boot lands and shaken as the ground goes. A machine that is not on
  the screen is stopped at once. The Spectrum is black, with a red badge, rows of light keys and a green stripe, and a thin grey line round it while it is in one piece, and
  stands on a rubbish bin (zenplay's `icon-rubbish`) on a ground of dither and bricks (two of the
  tile patterns of its `gui-elements.zplay`), which go with the rest when the animation is over.
  **Preferences >
  Machines > Stop animation** (On by default; `"stopAnimation"` in `settings.json`) turns the
  animation off, and the machine then goes at once. The pictures are replaceable: a PNG named `icon.png`, `flat.png`, `boot.png`, `leg.png`, `bin.png`, `ground-top.png` or `ground.png` in `sprites/stomp`
  (README.txt there says how they fit together) is used in place of ZenZX's own when ZenZX is
  built again; the foot and the leg that ship are the ones drawn for it, magenta on black, and the icon, the bin and the ground are drawn in code. A stopped machine runs nothing and takes no input, and its disk is saved first.
  Tests: `stop_gui_test.go`, `stompicon_gui_test.go`, `TestGLStomp` (G-18); T-90.
- **A check on what a release builds** (`tools/check_binaries.py`, `make check-binaries`). It reads
  each ELF, Mach-O and PE program with LIEF and checks that it is the one its name says: the
  processor, the Windows subsystem (GUI, or console for headless), the DLLs and libraries it may
  need, a minimum macOS version no higher than 12.0, the code signature Apple Silicon requires, and
  no build path inside (`/home/`, `/root/`, `/Users/`, `C:\Users\`). It runs before each archive in
  the release workflow, whose builds now use `-trimpath` to keep those paths out. Every expectation
  has an option that overrides it (`--skip`, `--allow-import`, `--allow-lib`, `--max-min-macos`,
  `--max-glibc`, `--forbid`, `--subsystem`, `--os`, `--arch`, `--kind`), and `--warn-only` reports
  without failing. Homebrew's prefix on Linux, `/home/linuxbrew/`, is let through, because the
  downloader looks for programs there and so names it (`--allow` lets another path through, and
  every `/home/` in a program is looked at, not only the first). That path failed every build of the
  Release workflow on the tag, which no check before the tag had looked at; the release now builds
  the programs that need no C compiler (the headless program for every system, the window program
  for macOS and Windows) and checks them first (`check_release_binaries.sh`, the `binaries` step).
  Tests: `scripts/test_check_binaries.py`, which builds a program for each system.
- **The installers' and the Windows 7 package's checks read `-version` as the program says it.** The
  program says `ZenZX 0.50.0 (build N)` since the build number was added to the version line, and the
  `.deb`, `.dmg`, `.msi` and Windows 7 `.msi` checks (`installers.yml`, `windows7.yml`) still wanted
  `ZenZX 0.50.0`, so each installed the program, ran it and refused it. They now want the version
  followed by `(build N)`, and a version line without the build is refused, as is one with another
  version.
- **A guard on raylib-go's cgo-free calls** (`scripts/check_purego_ffi.py`, `make check-purego`,
  and a CI step). It compares, for every function the library prepares, the number of argument
  types with every call made through it, which the library checks only when the call is made.
  It fetches raylib-go itself when the module cache lacks it, as on a fresh CI machine, where the
  cgo-free core build never needs it (the step used to stop there with "no raylib_purego.go").
  Its passing line now starts with the check's name and not with the path of the library file: a
  line that began with `.../raylib_purego.go:` was turned by GitHub into a failure annotation on
  the `core` job, though the step had passed.
- **A Windows 7 program** (`.github/workflows/windows7.yml`, T-95): Go does not support Windows 7 (Go 1.21 and
  later need Windows 10), so the program is built with XTLS/go-win7, Go's own source with patches that
  restore Windows 7 (a fixed download, checked against its SHA-256: a third-party compiler, accepted by
  the tech team), and attached to the release as `zenzx-<version>-windows7-amd64.zip` and a `.msi`, beside
  the Windows 10 programs. windows/amd64 only. It is checked for `ProcessPrng`, the one function the
  standard build imports that Windows 7 lacks, and the `.msi` is installed on a current Windows. Built
  here and started under Wine set to Windows 7; a tester reported it working on a real Windows 7
  machine (2026-11-25, the test build made here), and the workflow
  ran in the release run and attached its zip and `.msi`, which no one has yet tried on Windows 7
  (guard G-21).
- **The download page lists the installers and the Windows 7 files**: the page builder
  (`tools/build_site.py --extras`, tested in `scripts/test_build_site.py`) lists them with a link to
  each on the release, its size and its SHA-256, and says what to do about the signing warnings;
  `runners.json` is unchanged. The `pages` job of `release.yml` now waits for the release and for the
  `installers` and `windows7` jobs, and a failure in either only leaves its files off the page. It shows
  from the next tag.
- **The documents were brought up to date.** The manual has "Installing a release", says the GUI needs
  CGO on Linux only, lists `-focus-follow`, and points to the register items on tape loading instead of
  a handover document that does not exist; the README has an Installing section and lists the documents
  it did not; `docs/development.md` describes `installers.yml`, `windows7.yml`, `windows-smoke.yml` and
  the page's new sections; `docs/KNOWN_ISSUES.md` no longer says that no model has contention, and says
  that nothing is signed and which platforms are not built (T-96, new); the two stage trackers carry
  `Updated:`; the proposals for the zen80 tracing hooks and the Next GPU compositing seam, both built,
  have reconciliation banners; `TESTING.md` is regenerated for 0.50.0 (696 tests, none failed).
- **Installers** (`tools/package.py`, `.github/workflows/installers.yml`, `docs/proposals/installers.md`): a
  `.deb` for Linux (amd64, arm64), a `.msi` for Windows (amd64, arm64) and a `.dmg` for macOS (both
  processors in one), each made from the release's own programs after it is published, installed,
  run and removed on a runner of its own system, and attached to the release with checksums only if
  all five passed. `scripts/test_package.py` tests the tool (a CI step). The `.deb` was installed,
  run and removed in a Linux container, and the workflow ran in the release run of this version and
  attached all five (guard G-20); nobody has yet installed one on a real machine. No file types are registered, because ZenZX ignores
  a file named on its command line (T-94), and nothing is signed. A Windows 7 program is T-95.
- **The application icon** (`assets/icon/`): the Spectrum drawn in `speccy01.zani` (64 by 40), as
  `speccy.png`, enlarged by whole numbers with no smoothing to square pictures of 64 to 1024
  pixels, and as `zenzx.ico` (Windows) and `zenzx.icns` (macOS). `scripts/make_icons.py` makes
  them from the picture with the standard library alone, and a CI step tests them and checks that
  the files in the tree hold what it makes. The check compares the pictures and not the bytes:
  zlib and zlib-ng compress the same pixels into different, equally valid PNG data, and the first
  version, which compared bytes, failed on GitHub's runner (793 bytes of picture data there, 795
  here). Nothing in the program uses the icon yet: it is the picture the installers (T-93) will
  carry.
- **A workflow that starts the published Windows programs on real Windows** (`.github/workflows/windows-smoke.yml`,
  run by hand: Actions > Windows smoke). It takes each Windows program from the page, checks its SHA-256 against
  `runners.json`, starts it with `-version` on `windows-latest` and `windows-11-arm`, and lists what it wrote to
  `%LocalAppData%`: the libraries inside the program are loaded before any option is read, so this shows whether
  they can be on that machine. The window is not seen (no screen on the runners). Guard G-19.
- **The binary checker lets the Linux arm64 GUI program name the glibc loader.** On arm64 the linker lists
  `ld-linux-aarch64.so.1` among the libraries a program needs (amd64 does not list its own), so the release
  job's `libs` check refused a program that needs nothing but glibc, ALSA and X11. The loaders of both
  processors are allowed now (`LinuxGUILibraries` in `scripts/test_check_binaries.py`).
- **The workflows use the Node 24 versions of the GitHub actions they call** (checkout 5, setup-go 6,
  setup-python 6, upload-artifact 6, download-artifact 7, upload-pages-artifact 5, deploy-pages 5,
  action-gh-release 3). GitHub removed Node 20 from its runners in September 2026; the old versions
  ran on Node 24 anyway, with a warning on every job.
- **A tape deck, from the Preferences window.** Machines > Tape > **Tape deck**, Top by default,
  Off or Bottom: while a tape loads in Accurate (or Turbo) mode, a cassette, a bar that fills as
  the tape plays, a counter and the buttons of a tape recorder in the order such recorders had
  them (Play, Rewind, Stop, Pause) are shown in the top or the bottom of the border, or, when the
  border is not shown or is under 40 pixels thick (a zoom of 1), over the picture near the top or
  the bottom. Play, Pause and Rewind stay pressed in while they are on; Pause holds the tape where it is
  and Pause or Play lets it go; Rewind stops the tape and winds it back to its start. The cassette
  is drawn from shapes, not a picture (`cassette_vector.go`), so it is sharp at any zoom, its reels
  turn slowly while the tape plays, and fast the other way while it is rewound, and the tape in
  its window moves from one reel to the other; Rewind is wound back over a time that follows the
  length played (40 times the speed of playing, from 0.7 to 4 seconds), the bar running back with
  it, and Stop or Play cuts it short where it has got to; the cassette comes
  in twelve colours, the red it was designed in turned round the colour wheel 30 degrees at a
  time (red, orange, amber, lime, green, teal, cyan, blue, indigo, purple, magenta, rose), and
  **every new tape is a cassette of another colour**. The first program's name is written on its
  label (the name of the tape's file for a tape with no program) as large as the label allows, and
  in a row of its own over the buttons when the cassette is too small for it. **Cassette** (also
  under Tape, **Big** by default) makes the cassette **Small**, beside the buttons, as above; **Big**, under the
  buttons and the bar, over the picture (a border is never thick enough for it), with the title
  written large on its label; or **Hidden**, leaving the buttons, the bar, the counter and the
  program's name in a row of its own. The deck stays on the
  screen for four seconds after the tape has played to its end, and then slides out towards its
  edge, as the dock does. The twelve cassettes are in
  `docs/img/tape-deck-cassettes.svg` (`ZENZX_WRITE_CASSETTES=dir go test -run TestWriteCassettes`
  writes them one by one). `settings.json` has `"tapeDeck"` (`"off"`, `"top"`, `"bottom"`) and `"tapeCassette"` (`"small"`, `"big"`, `"hidden"`); the
  tape has a Pause (`Tape.Pause`, `TapeState.Paused`) and the debugger's sprites a rewind. What the
  first cut leaves out is T-88. `TestGLTapeDeck` is a dormant guard, G-17.
- **The tape deck can be made small, sent away, resized and moved with the pointer.** A deck that
  stays up for good is in the way once the tape has stopped or the game has loaded, so it has
  three states for the tape in it: **full**; the **chip**, a mini cassette with a play (and
  pause) button, the counter, a close cross and a hairline of progress, at the right end of the
  deck's strip; and **away**. A deck that is not running (stopped, paused or never started), with
  the pointer off it, becomes the chip after six seconds; at the tape's end it goes after four
  (the chip too), sliding out. The wheel over the deck steps its size, one notch at a time: big, small, no cassette,
  the chip, and the other way back; a size is saved as the **Cassette** setting. A full deck has
  a minimise and a close button at the end of its counter's row, where there is room, the chip's
  cross sends it away, and a click on the chip makes it full. The deck (or the chip) can be
  dragged: it follows the pointer, kept inside the window, and let go it glides to the top or the
  bottom edge, whichever its middle is nearer, and that is saved as the **Tape deck** setting. The
  deck no longer jumps between its forms: a change of size, of form (full, chip) or of edge moves
  every part from where it was to where it goes over the dock's 220 ms, eased in and out, the parts
  the new form has not shrinking into their place and the ones it has growing out of it, and the
  deck slides in from its edge when it comes on and out to it when it is closed or the tape ends
  (`tapedeck_morph.go`, headless, tested in `tapedeck_morph_test.go`; the pointer and the drag in
  `tapedeck_gui.go`). A deck that is the chip or away comes back as a full one when the tape is set
  going again or another is loaded (but not when the chip's own play button starts it), and turning
  the deck off and on in Preferences brings it back. The pointer is a hand over the buttons, the
  corner buttons and the chip. The states, the idle rule, the wheel's steps and the layout are in
  `tapedeck_mode.go` and `tapedeck_chip.go`, and the pointer is `tapeDeckUI.interact`, which
  `tapedeck_mode_test.go`, `tapedeck_chip_test.go` and `tapedeck_interact_gui_test.go` drive with
  no window; `TestGLTapeDeckChip` draws the chip and `TestGLTapeDeckMorph` the deck at five moments of a move
  (dormant guard G-17).
- **A page of the programs, published by CI.** Pushing a `v*` tag now also deploys
  https://ha1tch.github.io/zenzx/ (GitHub Pages, as for gorepoman): the GUI program for each of
  linux, macOS and Windows on amd64 and arm64 as a raw executable, `bin/checksums.txt` for
  `sha256sum -c`, and `runners.json`, each program with its size and SHA-256, for a ZenZX client to
  read. The page is built by `tools/build_site.py` from the archives the release's own GUI jobs
  built (the release's bytes, not a second build) and only when every platform has built; it stops,
  and nothing is deployed, if a platform is missing or a file is not an executable for its
  platform. `scripts/test_build_site.py` tests it, and CI runs that on every push. The repository's
  Pages source has to be set to "GitHub Actions" once.
- **Links in the Help, About and Acknowledgements windows can be clicked.** A web address in the
  text, and each link of the acknowledgements, is drawn in the accent colour and underlined, and a
  click on one opens it in the default browser; the pointer is a hand over one. The links of
  `ACKNOWLEDGEMENTS.md` were shown as their text, with the address after it where the text is not
  the address, and are now that text, clickable, with no change to what is seen (a link that falls
  across a line break works on both lines). Only `http` and `https` addresses are links. The
  info windows (Tape Info, Disk Info and the others) show text that comes from files, and have
  none. The windows are `zenui.TextModal`, which takes links in **zenui 0.3.0**
  (`WithLinks`, `WrapLinkedText`); `links_gui_test.go` clicks them.
- **The logo's colours.** The logo at the right of the bar in the Dark and Light themes is four
  teeth, and each is now a colour of its own: one of the Spectrum's eight, picked at random, in a
  pastel version of it (lighter, and a tenth less saturated; black is 70% white). A quartet of
  colours holds still for a second, and the four teeth then fade together, over half a second, to
  the next quartet, in which no tooth keeps the colour it had. After every ten quartets picked
  at random the logo shows the Spectrum's own instead, the four bands of its rainbow in their
  order, red, yellow, green and cyan, one for each tooth, in the same pastel colours; that one
  holds for three seconds, and ten random quartets follow it. The logo turned through three
  fixed pairs of colours, switching all at once, before. It is drawn by zenui (**zenui 0.3.3**,
  `zsplogo.go`), and the Spectrum theme's rainbow is as it was.
- **Snapshot > Save As.** A submenu of the formats ZenZX writes, ZenZX snapshot (`.zxs`), SNA
  (`.sna`) and Z80 (`.z80`): a choice opens the file browser, in the folder ZenZX runs in, with that
  format's files shown and its extension added to a name that has none, and the machine is saved
  where the person says in the format they chose. `.szx` and `.rzx` are read only and are not on
  the list. The result, saved or refused, is a toast, and so now is the result of Quick Save,
  Quick Load and Save Timestamped (and `F9` to `F11`, as they then were), which printed to the terminal only. The
  formats and the saving are `snapshotsaveas.go`, the menu `snapshotsaveas_gui.go`;
  `snapshotsaveas_test.go` saves each format and loads it back.
- **A frame round a centred picture, with the picture's shadow.** Where the window is larger than
  the picture and the picture is put in the middle of it (T-75), what is round it was flat black. It
  is now a gradient from 80% grey (#333333) under the menu bar to 90% grey (#1A1A1A) at the bottom of the window, and the
  picture casts a soft shadow on it, dropped a few pixels and blurred over about 36. Five beveled
  lines cross the gradient at regular intervals, from the bar to the bottom of the window, each a
  dark row at 28% opacity with a light row at 18% under it; the shadow and the picture are over them.
  The shadow is
  one small texture, blurred once on the processor and kept on the graphics card; a frame draws a
  gradient rectangle and nine textured quads from it, and nothing is computed per frame. The
  picture's place and size are as they were, and only the part of the canvas under the bar is
  drawn, so that no black strip of the bar's band shows when the picture is scaled down. The
  arithmetic is `pictureframe.go` (`pictureframe_test.go`), the drawing `pictureframe_gui.go`, and
  `TestGLPictureFrame` reads the gradient and the shadow from a window (dormant guard G-14). A
  window that is the size the display asked for has no frame and is drawn as it was, and so is a
  tiled layout.
- **`.rzx` recordings play.** A recording made in another emulator (a snapshot, then for every
  frame how many opcodes ran and what each `IN` read) opens like any snapshot: `-snapshot`, the
  `snapshot` script verb, File > Open or a drop on the window. The machine is put in the recorded
  state and the recording plays from there with no keyboard needed, each frame as long as the
  recording says and each `IN` given the recorded byte. Playback is checked at the end of every
  frame and stops with a message, leaving the machine running, if it goes out of step. Start the
  model the recording was made on first; the Next, encrypted recordings and recordings whose
  snapshot is a separate file are not supported, and nothing is recorded (`docs/KNOWN_ISSUES.md`).
  The 128K RoboCop recording tried plays about 100 seconds (5005 frames) before it goes out of step
  (T-84). Closes T-82. While counting the fetches of a repeating `LDIR` it turned up that zen80 puts
  R up by three for each repeat where the Z80 does two (T-83); the count is made by hand so the
  playback does not depend on it. Formats the shared library has that ZenZX could also take are
  listed in T-85.
- **The logo is a button.** The Spectrum rainbow (or the logo of the Dark and Light
  themes) at the right of the bar is the Help menu's button and looks it, in the manner
  of a Windows 95 Start button: a light-and-dark bevel when the pointer is over it, the
  bevel reversed and the face darkened while its menu is open. The menu now opens from
  the logo and the corner beyond it, not from every empty part of the bar to the right
  of the labels (those are still used when the window is too narrow to show the logo).
  The pointer is a hand over the logo, and only over it.
- **The dock's New tile is a button.** It has a face, raised at rest and brighter under the
  pointer, which is pressed in while the mouse button is held on it; it adds a machine when
  the button is let go on it (moving away before letting go takes the press back), and
  is greyed, with the ordinary pointer, when adding machines is off in Preferences. The
  pointer is a hand over it. It also rises to the pointer as the machines' pictures do and is
  drawn among them in the same order; it used to be drawn last of all and so over the
  neighbouring picture when that grew.
- **A Play button in the middle of a paused machine's picture.** It replaces the word PAUSED
  in the corner. The button is the debugger's Play sprite, the same pixel art, enlarged by whole
  pixels (about a quarter of the picture's shorter side, 4 to 10 screen pixels to a sprite
  pixel, none blurred) on a face made like the dock's New button: raised at rest, brighter under
  the pointer, pressed in (the sprite a pixel down and right) while the mouse button is held, a
  hand for the pointer over it, and it resumes the machine when the mouse button is let go on it
  (moving away before letting go takes the press back), as F2 and Machine > Pause/Resume do. In a
  tiled layout it is in the front machine's cell. It is not drawn while the debugger is open, and
  it does not take a click from a menu, the dock, a dialog or the debugger. Dormant guard G-14
  (`TestGLPlayButton`) draws it over the Next demos in three window sizes and its three looks and
  checks the sprite's pixels, its centring, the round corners, the hover and pressed looks and
  the pressed offset.
- **Loaded snapshots may play at once (File > Preferences... > Machines > A loaded snapshot).**
  **Waits paused**, the default and the way a snapshot has always been loaded, or **Plays at
  once**. It applies to a `.zxs`, `.sna`, `.z80` or `.szx` that is opened or dropped on the window;
  Quick Load (`F10`) and `-snapshot` are as they were. It is saved as `snapshotStart`
  (`paused` or `play`) in `settings.json`, optional like the other new keys.
- **`-next-firmware setup`, `check` and `cleanup`, in both builds.** `setup` is the first-start
  window's download, card build and verification forced from the command line, with its
  progress as lines (`-next-setup`, which only the headless build had, is the older spelling and
  still works; `-next-distribution` and `-next-bootrom-url` are now in the GUI build too).
  `check` lists the folders searched, says whether a Next can start from what is in them and
  whether it is as a download leaves it, and exits 1 when there is nothing to start from.
  `cleanup` deletes what a download that did not finish left (the `.part` files and the
  distribution zip) and never the boot ROM, the DivMMC ROM or the card, which may hold saved
  files. To make this one piece of work, the window's progress state moved out of it into
  `firmwareJob` (`nextfirmware.go`), which the window polls and the command line waits on, and
  `nextcard.Cleanup` and `nextcard.Leftovers` are new; the window keeps only its layout, address
  fields and wording.
- **A Next that has booted once starts from where it stopped (`-next-boot-cache`).** The first
  start from the firmware makes two caches of the whole machine: one at the hand-over (frame 428:
  the firmware has loaded its ROMs, left config mode and reset the Z80 into them) and one when
  NextZXOS has come to rest at its welcome guide (frame 555). Later starts put the state back and
  skip the boot, which is about a second of each start on the machine this was measured on, and
  the machine is, field for field, the one a cold boot reaches. A cache is used only for the
  firmware it was made from: its key is the boot ROM, the DivMMC ROM, one SHA-256 over the eight
  firmware files on the card (sorted, with the lengths written first and the letter case of the
  names folded, so that it comes out the same however the files are met), the board issue, the
  ZenZX version and a fingerprint of the layout of the machine's state; the settled cache also
  names the files NextZXOS reads at start and can do without (`nextcard.BootExtras`). Nothing
  else on the card is in the key. A cache that does not match is named (`-next-firmware check`
  says which part differs) and the Next boots from the firmware and makes a new one; a damaged
  file, or one that cannot be put back, is refused and the boot runs. `-next-boot-cache` is `auto`
  in the window (use a cache, make one when there is none), `off` in the headless build, which
  keeps booting the firmware every time so that its tests do, and `refresh` boots and makes both
  again. A scratch card (the one made to run one program) never uses or makes a settled cache. The
  caches are in the per-user folder, or `ZENZX_NEXT_CACHE`, never on the card or in the tree.
  `-next-firmware check` reports each stage's cache as valid, out of date (and in what) or
  absent; `cleanup` and `setup` delete the caches that no firmware here can use. The state is
  saved by `pkg/machinestate`, which walks the machine's structs by reflection instead of
  keeping a list of fields that would drift from them; what it leaves out (the host's own
  handles) is one list, and a test fails when a field is added that is neither saved nor on it.
  Measured on the real firmware: the restored machine's pictures agree with a cold one's at rest,
  at the menu, in the Browser and inside a folder, on a card that has files added since the
  cache was made, and a SAVE from NextZXOS started from the cache puts its file where the new
  card has free space, beside every file that was added (`nextcache_hw_test.go`,
  `nextcache_save_hw_test.go`). This closes T-77 (`docs/RESOLVED.md`); the study is
  `docs/proposals/NEXT_BOOT_CACHE.md`.
- **A .nex runs from File > Open and from a drop.** On a Next that boots NextZXOS the file is
  run by NextZXOS's own `.nexload`, started for the person, the least invasive way that
  works: from the welcome screen, menu or Browser with no reset (the file goes on the second
  SD card, the Browser is made to look at the cards, and the keys to the command line,
  `cd "d:"` and `.nexload` are pressed frame by frame, the screen being recognised between
  them); after a reset, with a question first, when the Next is running a program or is at
  its command line; and from a scratch boot card with a one-line autoexec.bas when the keys
  cannot be used. A NEX now offers copy-or-run like a tape, and what a plain drop and a drop
  with Shift do (File > Preferences...) applies to it. A version 1.3 NEX is refused, as
  `.nexload` does not load it. Dormant guard G-12 runs all three against the real firmware.
  Loading a NEX without NextZXOS (T-32) is still open.
- **Drop a file onto a storage slot.** Dragging a file over the window brings
  down a slot drawer (styled like the machine dock); dropping onto a slot copies
  the file into that slot's media -- a Next's SD card (slot 2) or the +3's disc,
  through its +3DOS filesystem. The drop goes to the focused machine.
- **The Next Browser refreshes without a keypress.** After a file is written to a
  live SD card, the host drives NextZXOS's own M-then-Y remount so the Browser
  re-reads and shows the file, located by a firmware-version-robust signature and
  targeted at the focused machine.
- **The release ships ZenZX's own Next demo card** (gallop, fuji, orbit) beside
  the program, with the boot files downloading beside it; `zenzx-headless
  -next-examples-card PATH` builds one on demand.
- **Custom ROMs in `custom-roms/`:** the Microdigital TK90X (standard, Brazilian,
  Uruguayan) and TK95 (Portuguese, Spanish), and our own zenpoint 48K swap ROMs
  (Spanish, English). The Microdigital ROMs name their language and country the one way, as a
  language tag (BCP 47, language then country): `TK90X-pt-BR.rom`, `TK90X-es-UY.rom`,
  `TK95-pt.rom` and `TK95-es.rom`, where they had been `TK90X-BR.rom` and `TK90X-UY.rom` (a country)
  beside `TK95-PT.rom` and `TK95-ES.rom` (a language); the files are the same bytes. The TK95
  ones carry no country because none was known.
- **A File menu, first on the bar.** **Open...** is a file browser for anything the
  program loads (`.tap .tzx .sna .z80 .szx .zxs .scr .dsk .nex`); what is chosen goes where
  the same file dropped on the window would, through the same code. **Quit** ends the
  program as closing the window does -- for systems with no application menu to quit from.
  **Preferences...** is the next item. The bar now has eight labels, and the `bar*` index
  constants moved up by one (`barFile` is 0).
- **File > Preferences...: one window for every saved setting.** Theme, font, font zoom,
  display zoom, fixed menu bar, and new: **Machine dock** (whether the dock may slide up, on
  by default), **Several machines** (whether the dock's New tile may add machines, on by
  default; `-multi` at launch is unaffected), and what a tape, screen or snapshot dropped on
  a Next at its menu is done with by a plain drop and by a drop with Shift held (ask, copy
  to the card, or load and run; ask and run by default, the old behaviour). The window is a
  table of rows, each with a getter and a setter shared with the menu that sets the same
  thing; it saves as each change is made. `settings.json` gains optional `dock`, `multi`,
  `drop`, `dropShift` and `snapshotStart` keys; a file without them is still valid and reads as before.
  Considered and left out: border display and the FPS counter (session diagnostics, kept in
  the View menu, not persisted by design), sound and the Escape-key mode (command-line
  choices).
- **An Acknowledgements window (Help > Acknowledgements...),** showing
  `ACKNOWLEDGEMENTS.md` from the source tree so there is one text of it, and a pointer to
  that file on GitHub in About.
- **`scripts/mkrom.py` makes a 16 KiB ROM from a binary file of any size,** to load with `-rom`.
  The file goes at an address (0x0000 by default) and the rest is filled with zeroes or with
  the original ROM, so the file is an overlay on it; the output is always exactly 16384 bytes,
  and a file that would end beyond them is cut there with a warning. Python 3, standard
  library only; its tests are `scripts/test_mkrom.py`.
- **`-rom-bin FILE` makes the same ROM inside ZenZX, on the fly,** in both builds: the file,
  of any size, goes at `-rom-at` (0x0000 by default) in the bank `-rom-bank` names (0 by
  default), and what is around it is zeroes or, with `-rom-fill rom`, the ROM the bank has, so
  the file is an overlay on it -- after `-rom` and `-rom0` .. `-rom3`, before
  `-custom-roms-menu`. A file past the end of the ROM is cut at the last byte with a warning;
  a bad address, an unreadable file, a bank the model has not got, or `-rom-at`, `-rom-fill`,
  `-rom-bank` or `-rom-save` without `-rom-bin` stop the start with an error. `-rom-save OUT`
  also writes the ROM, to load later with `-rom`. The TS2068's 8 KiB extension ROM (bank 1) is
  built at its own size. The builder is `pkg/romimage`, whose tests include one that runs it
  against `scripts/mkrom.py` on the same inputs and requires the same bytes and the same
  warning; the machine-level ones, in `rom_overlay_test.go`, include a program built this way
  that runs as the ROM. `OverrideROMBankBytes` is `OverrideROMBank` for bytes already in hand.
- **`docs/ROMS.md` is a manual of ROM handling:** each model's ROM files and banks, where they come
  from, the order `-rom`, `-rom0` to `-rom3`, `-rom-bin` and the custom ROM menu apply in, worked
  examples (a program as the ROM; a patch over the 48K start-up message; keeping the result), and
  the Spectrum Next. For the Next it records a measured limit: on a Next booted from the card, the
  firmware's ROM load, about 450 frames into the start, replaces whatever those switches put in
  the four ROM banks, and nothing says so. Two studies come with it, `docs/proposals/NEXT_ROM_OVERLAY.md`
  (laying patches over the firmware's ROMs once it has loaded them) and
  `docs/proposals/NEXT_BOOT_CACHE.md` (a Next that boots once, its settled state cached and
  restored like a ROM, with `-next-firmware` running the checks that say a cache is stale). The first
  is built, as the entry under Fixed says (T-76); nothing in the second is (T-77).

### Changed

- **View > Border Display closes the menu** as a choice does, instead of staying open: the window changes size
  with the border, and an open menu drawn where it was looked displaced from its row.
- **Quick Load opens the quick save as every snapshot is opened, and still waits paused.** It went into
  the machine that was shown, whatever kind that was; it now goes through the same path (a machine of
  the snapshot's kind), and says why when it cannot. The machine it loads waits for Play or `F2`
  whatever Preferences say, as it always did. A 128K `.sna` or `.z80` no longer loads into a +2A or a
  +3 (a 128K's state in a machine with a disc controller and four ROMs is not that machine): a
  128K machine is made for it.
- **The Escape key is disabled by default, and it is a setting.** ZenZX used to start with Escape
  quitting the program (`-escape=on`), whatever was in the settings file. It now starts with the key
  disabled: it still closes an open menu or window, but with nothing open it does nothing, and it
  no longer closes the debugger (`-escape=close` does, `-escape=query` asks before quitting,
  `-escape=on` quits at once). The choice is a new `"escape"` key of `settings.json` (`"off"`,
  `"close"`, `"query"`, `"on"`) and the **Escape** row on the new **Keyboard** tab of File > Preferences
  (Disabled, Closes windows only, Asks before quitting, Quits at once), which changes it at once and
  saves it. A settings file with no `"escape"`, or an older one, is disabled; the schema refuses a word
  that is none of the four, as it does for the other choices, and an unknown `-escape` word is `off`
  with a warning, where it used to be `on`. The `-escape` switch, when given, wins for that run
  without being saved, until the Preferences row is used. The zero value of the mode is off, so a
  machine built without being told is off too. `pkg/settingsconfig` (`Escape`, `EscapeWord`),
  `escape_mode_test.go`, `escape_setting_gui_test.go`; the real GUI was run under Xvfb with the key
  sent by `xdotool`: it stays up by default and with an old settings file, quits with the saved
  `"on"` or `-escape=on`, and `-escape=off` beats a saved `"on"`.
- **The download page helps a person find the right build, and looks like ZenZX.** It reads what the
  browser says about the computer (Windows 10 or 11, Windows 7, a 32-bit Windows, a Mac, Linux on
  Intel, AMD or ARM, a phone) and opens that system's tab, marks the one build that fits as
  **Recommended for you** and offers it as one large button, in plain words (Windows 10 or 11 on an
  Intel or AMD PC, a Mac with Apple silicon) and not as `amd64`. Each system has the installer and the
  bare program side by side and a short note on how to tell which processor the computer has; a
  Windows 32-bit visitor is told there is no build for it, and a phone is told to come back from a
  computer. With no script every system is listed one after another. It is drawn as the program is:
  the Spectrum theme's bar that fades to black with the rainbow at its end, white panels, cyan where
  something is chosen, the Spectrum icon (`assets/icon/speccy.png`), Spleen (the menu bar's own
  face, made into web fonts by `tools/make_site_font.py`, BSD 2-Clause, its licence beside it: spaced by
  the width of each letter for the text, and in the program's own cells for code and checksums), and
  the figure that waits in an empty window, standing at the left of the black box of the recommendation and
  moving as `sprites/wait/sequence.txt` says (still when the person asks for less motion). Nothing is
  fetched from another site. What a release lacks is not mentioned. `tools/site_page.py`,
  `scripts/test_build_site.py` (19 tests of the page and its files, and 6 in Chromium, G-24).
- **Rodolfo Guerra is in the acknowledgements** (`ACKNOWLEDGEMENTS.md`, so in Help > Acknowledgements
  too): for his help with internationalisation and testing, his knowledge of the Spectrum and of
  Microdigital's Brazilian and Uruguayan clones, the TK90X and the TK95, and the modified ROMs he
  publishes on his website.
- **The tape deck starts at the top, with a big cassette.** A `settings.json` with no `"tapeDeck"`
  or `"tapeCassette"` of its own (a new installation, or one from before them) now has the deck
  at the top of the border and the cassette big, where it was Off and small. Both are still the
  Preferences window's to change, and a file that says `"off"` or `"small"` keeps it. The deck
  shows only while a tape loads in Accurate (or Turbo) mode, so a session that loads none sees
  no difference.
- **Snapshot Info and Run Diagnostics show something about the machine, in a window.** Snapshot
  Info lists the snapshot files there are (the quick save in each format, the timestamped saves
  and the newest of them, with size and date) over the short account of loading and saving it used
  to be. Run Diagnostics, which printed a developer's dump to the terminal and ran ten instructions
  on the live CPU to watch R, opens a scrollable report on the machine as it is: model and state,
  the registers, flags and interrupts, where PC is (with the nearest ROM routine), the memory
  layout and banking, the top of the stack, the tape, the floppy drive and the card slots, and
  checks that say what is wrong when something is (a stack pointer in the ROM, banks out of range,
  a snapshot byte order that does not read back). Nothing in it changes the machine. Show Info
  (Tape) also gives the tape's size. The terminal still gets the text; `Shift+F12` still prints the
  old report. `diagnostics_gui.go`, `info_gui.go`; the nearest-routine table is `nearestROMRoutine`
  in `snapshot_debug.go`, which now also finds the cold start at 0000.
- **Rename and Delete, in the SD Cards window.** **Rename** asks for the new name and then whether to
  go ahead; a name that is taken, has a slash or one of `< > : " | ? *`, begins with a dot, is too
  long or is the card's own is refused with the reason, and the question stays open with what was
  typed. `.img` is added when it is left out. **Delete** asks for the word `DELETE`, in capitals and
  exactly (not `delete`, not `DELETE ` with a space, not anything else), and then deletes the file
  for good, with its size and a line saying it is not kept in a bin and cannot be got back. Both are
  for a free card only: a card in a slot of any machine is open, and the buttons are off. The
  standard system card cannot be renamed, since the Next's files are found by its name; deleting
  it is allowed, with a line that Make bootable and every Next that boots NextZXOS use it. The
  window keeps the selection on the renamed card, or on the card that took the deleted one's
  place, and says what was done under the list; the terminal gets a line too. The reason an answer
  was refused is written in the theme's accent colour (the headings' colour), apart from the text
  that informs.
  `sdcards_manage_gui.go`, tested in `sdcards_manage_gui_test.go`.
- **Spleen is the default font.** A new installation, with no `settings.json` of its own, starts in
  Spleen (5x8) instead of TomThumb, which is what the embedded default settings said, and a bar
  built without settings falls back to Spleen instead of Sinclair. A `settings.json` that names a
  font keeps it: only a fresh one changes, and **Theme > Font** still lists all the faces. The
  menu bar's text scale follows the face's width, so with Spleen's narrower labels X2 and X3 come
  at narrower windows than with Sinclair (see below).
- **The menu bar's text is magnified to suit the window.** It was always drawn at X1. The bar now
  takes the greatest of X1, X2 and X3 that fits the window both ways: its labels, with a blank
  space after each, take no more than 60% of the window's width (in the default face,
  Spleen: X2 from 950 pixels wide, X3 from 1425; the faces differ in width, and so do the
  thresholds), and the strip that holds the text takes no more than an
  eighth of the window's height (X2 from 256 high, X3 from 384), so a short window does not give
  most of itself to the bar. The rule is worked out every frame, so that it follows a resize. The
  text has room above and below it, half its own height and never under 4 pixels, so it takes half
  of the strip or less: the strip is 24 pixels high at X1, 32 at X2 and 48 at X3. What is made from
  the strip's height grows with it: the Spectrum logo and the Spectrum theme's rainbow (bands in proportion), the Help button's
  room and edges, and the space a fixed bar reserves at the top of the window. **Font zoom** is
  unchanged and is still the size of the dropdowns' text. The rule is `menubarscale.go`
  (`menubarscale_test.go`), the drawing `menubarscale_gui.go` (`menubarscale_gui_test.go`), and
  `TestGLBarScale` draws the bar at ten window sizes in two themes (dormant guard G-14). The labels
  are scaled by wrapping zenui's renderer for the strip only, until zenui can be asked for a label
  scale (T-87).
- **The Storage menu has the same shape on every model.** It shows the same two sections in the same
  order, Floppy Disk and then SD Card. Where the machine has the hardware the section is live; where it
  has not, the section stays, greyed, with one line, N/A (no drive on a 48K, 128K, +2 or +2A; no
  card slots outside a Next; the disk controller off under `-nofdc`). Before, a drive-less model showed a
  full set of floppy rows that could only print "FDC not available" to the terminal, and a Next replaced
  the whole menu with another one. A +3 and a Next now differ only in which section is lit. The
  Next's greyed Floppy Disk section carries no line about NextZXOS disc images not being emulated yet,
  with a tracker number: that is a note for the register and the log, not for the person using the menu.
- **What a machine started from the empty window says is a toast too, and the console is left alone.** A machine
  started after launch (from the Machine menu with none running, or added to the dock) was not given the window's
  `OnNotice`, so File > Export on it, and anything else the menus say, reached only the terminal; every machine
  has the hook now, and `notice` writes to the terminal only when no host is there to show it
  (`TestExportMessagesAreToastsAndNotConsoleLines`).
- **Menu actions on discs and cards report in the window.** What Open DSK Image, Insert Blank Disk, Save,
  Eject, Insert Card, Remove Card and the rest have to say now shows as a toast at the corner of the
  window, for those who only use the GUI (the terminal has them only when there is no window). A host that embeds ZenZX gets the
  same messages through a new `OnNotice` hook. The other menus' messages still go to the terminal only
  (T-86).
- **The README shows two Spectrum games in the ZenZX window.** Manic Miner in the Central Cavern
  and RoboCop on the first level, each captured from the GUI itself, menu bar included, and put in
  a table above the Next ones. The RoboCop picture comes from the 128K snapshot inside a `.rzx`
  recording: the same game's `.dsk` and `.tzx` use copy protection that ZenZX does not yet load
  (T-22).
- **The Preferences window is in tabs, with its settings grouped.** It was one long panel of
  every setting. It now has a strip of three tabs, the toolkit's own `Tabs` as zenplay uses them:
  **Appearance** (Colours and text: theme, font, font zoom; Window: display zoom, fixed menu bar),
  **Machines** (Dock and machines: machine dock, several machines; Snapshots: a loaded snapshot) and
  **Files** (what a drop on a Next at its menu does, plain and with Shift). The panel is as tall as
  the tallest tab, so choosing one does not move or resize the window; Left, Right and Tab change
  tab, and a click on a tab does nothing else. Every setting, its getter and setter, and the
  saving are as they were; a row on a tab that is not open is not there to be clicked.
  `prefs_tabs_gui_test.go` holds the grouping, the clicks, the keys and the panel's size on every
  tab at three window sizes, and `TestGLPreferencesTabs` draws each tab in a window (dormant guard
  G-14).
- **The Preferences window's tabs show a hand, and its help text is a tooltip.** The pointer is a
  hand over a tab, and the arrow again off it or when the window closes. The help line that sat
  under a row (a hint, or why the row cannot be changed now) is no longer there: it is hidden, and
  shows in a box after the pointer has rested a third of a second on the row's caption or on the
  part of its control that answers a click, and the box goes when the pointer moves off, or after a
  click until it has. Resting on a group's title shows the help of every row in the group. The
  panel is shorter for the lines it no longer keeps. `prefs_tips_gui_test.go` holds the cursor, the
  pause, the click, what answers and what does not, and the box's size and place on the screen;
  `TestGLPreferencesTips` draws the box in a window (dormant guard G-14).
- **The FPS counter is off at start, and is drawn in the interface font.** It used to be on and
  drawn in raylib's own font; it is now in the face chosen under Theme > Font, as the rest of the
  interface is, red, at the bottom right of the window. `Alt+F` and View > FPS Counter
  turn it on, and it is still not saved. The border-change warning at the foot of the window is
  drawn in the same face. A GL test, `TestGLFPSCounter`, draws it in a window and finds the
  font's own glyph pixels (dormant guard G-14).
- **Toasts have a white face inside a pitch-black stroke, on a darkened rounded box, and are never
  wider or taller than half the window.** The old orange text is gone; the sparks around it stay. The box is
  black, more see-through at its top edge than at its bottom one (45% to 80%, the direction of
  the dock panel's gradient), with round corners, and it fades out with the text. A message too
  long for half the window is broken into lines at the usual size (see the next entry for when it goes
  smaller), so the box never passes half the window (`toastlayout.go`, tested without a window in
  `toastlayout_test.go`). `TestGLToastOverTheDemos` checks the white face, the black stroke, the
  box, the width and the corners, and writes pictures over the Next demos (dormant guard G-14).
- **View > Show Status is gone; F3 opens the diagnostics report.** The row only printed a few lines
  to the console, which the window has no use for, and the Diagnostics report (Snapshot > Run
  Diagnostics) already said all of it: the memory banking, the floppy drive and the tape. The one thing
  only Show Status said, on a Next, which ROM the CPU reads at 0x0000-0x3FFF and the registers that decide
  it (the lock bits, NextREG 0x8C, the ROM the ports choose), is now in the report, in
  three lines under Memory (the MMU slots are in the Next sections below), and the report no longer calls a Next a +3 in its Layout line. `F3`, which
  printed the same lines, opens the report in its window, as the menu row does. The View menu's rows after
  Full Screen moved up by one. `diagnostics_gui.go`, `TestDiagnosticsOfANextSaysWhichROMIsLive`.
- **The Diagnostics report has the Next's hardware.** On a Next the report gains three sections after
  Memory: **Next: CPU and memory** (the CPU speed, the machine timing, all eight MMU slots with FF marked
  as ROM, the interrupt mode, the pending interrupts, the line interrupt and its line, how many CTC
  channels are counting), **Next: picture** (the layer order, the ULA mode, LoRes, Layer 2 with its size
  and bank, the tilemap and its width, the sprites and whether they show over the border) and **Next:
  devices** (the DMA with its mode, direction, addresses and length, the copper with its start control and
  where it is, and the DivMMC: paged or not, by CONMEM or the automap, MAPRAM, SRAM page). Left out for
  now: the sound chips, the palettes, the sprite pattern state, the scroll and clip windows, the
  UART, I2C and RTC, the Multiface and a NextREG dump. Everything is read from the machine as it is and
  changes nothing (a NextREG is read from the register file, not through the port, which has side
  effects); a machine that is no Next has none of it. `diagnostics_next_gui.go`,
  `TestDiagnosticsOfANextHasItsHardware`, `TestNextDiagnosticsWords`.
- **The popup menus cast a drop shadow.** The menus that open from the bar, their submenus and the logo
  menu have the shadow that the picture has in its frame, drawn from the same texture and clipped to
  below the bar, so that the bar itself has none and the shadow does not fall on it. zenui is not
  changed: a renderer between it and the real one draws the shadow just before a menu's panel is
  filled (`popupShadowRenderer`, `popupshadow_gui.go`; `drawBoxShadow`, which the frame uses too, in
  `pictureframe_gui.go`). A menu too small for the texture's nine-patch has the whole texture squeezed
  to its size. `popupshadow_gui_test.go`, `TestGLPopupMenuHasADropShadowAndTheBarHasNone` (dormant guard
  G-28). The shadow of the menus is 30% lighter than the picture's (`menuShadowStrength`, `drawBoxShadowAt`);
  the picture's own is as it was. `popupshadow_strength_gui_test.go`.
- **The submenu of timestamped snapshots says `None` when there are none**, not a sentence.
- **The pointer is a hand over the tabs of the Load Binary window**, as it is over those of Preferences.
- **A machine picked from the dock lands on its picture in a maximised or full screen window.** In a
  window that is not the size the display asked for, the picture is drawn into a canvas that is put in
  the middle of the window (T-75), but the picture that flew out of the dock to the front was taken to
  the canvas's coordinates in the window, and landed short of the real picture by the margin round
  it, and the wrong size when the picture was scaled down. It now lands where the picture is
  (`inWindow`, `placeInPicture`, `display_fit_gui.go`; `TestFlyLandsOnThePictureOfAMaximisedWindow`,
  `TestPlaceInPictureFollowsTheCanvas`).
- **A window that closes fades out, and shrinks a little as it goes.** Help, About, Acknowledgements,
  Preferences, the file browsers, the Export form, the SD card and floppy windows and the Next setup
  window are drawn once more after they close, for 160 ms, fainter and smaller each frame (down to
  94%, about the middle of the window), with the backdrop lightening as they go; a window opened during
  the fade ends it. It is all on ZenZX's side of zenui, which has no notion of a window on its way
  out: the bar draws the closed window one last time into a texture, holding back its backdrop (the
  rectangle over the whole screen, which would show its edges if it shrank), and draws the texture
  scaled and faded each frame. zenui is not changed. `dialogfade.go` (the curve, tested without a window
  in `dialogfade_test.go`), `dialogfade_gui.go`, `TestGLDialogFadesAndShrinksWhenClosed` (dormant guard G-27).
  The dialog that asks what to do with files dropped on a Next fades too, though the program draws it
  and not the bar (`TestGLDropChoiceFadesToo`); the demo overlay's test dialogs (Shift+F1 to F3) do not.
- **The shipped ROMs are in folders of `custom-roms/`: `Microdigital` and `Zenpoint Project`.** The five
  TK90X and TK95 ROMs are in `custom-roms/Microdigital/` and the two zenpoint swap ROMs in
  `custom-roms/Zenpoint Project/`, where they had been loose in `custom-roms/`; in the window's Custom ROM
  menu each folder is a submenu, and the selector (`-custom-roms-menu`) lists them as
  `Microdigital/TK90X.rom`. No file changed (checked byte for byte) and none was renamed. A
  `-rom0` to `-rom3` that names one of them by path needs the folder in it. `custom-roms/README.md`,
  `docs/ROMS.md` and the Acknowledgements say where they are now;
  `TestShippedCustomROMsAreInTheirFolders` (`custom_roms_layout_gui_test.go`).
- **A toast that is too long for one line is wrapped at the usual size.** It had been drawn one
  notch smaller first, which left some in a font too small to read, without word wrapping. It is now
  broken between words into as many lines as it takes at the usual size, and goes one notch down
  only when those lines would stand taller than half the window or a word is wider than a line
  (`toastLayout`, `toastlayout_test.go`; G-14).
- **The debugger HUD and the audio debug overlay no longer call the windowing layer themselves.**
  The HUD's `HandleInput` and `UpdateResize` take the frame's `zenui.Input` (typed characters,
  Enter, Backspace, the pointer) like every other zenui surface, and its caret blinks on the
  clock; `hud_gui.go` and `hud_draw_gui.go` have no raylib call left. What the HUD needed that
  `zenuiraylib.Input` does not do -- a frame with Alt held gives no keystrokes (Alt+D opened the
  HUD), and keys are mapped to characters where the character queue is empty -- is in
  `hudinput_gui.go`, the one place, until it can move into zenuiraylib. The audio overlay
  (`audiodebug_gui.go`) is drawn with zenui's renderer in the interface font, one notch smaller
  where a line would not fit; the program draws no text with raylib's own font any more, and the
  overlay's lines are 16 pixels high where raylib's default face made them 14. New tests:
  `TestHUDTakesItsKeysFromTheInput`, `TestHUDResizeFollowsThePointerInTheInput`,
  `TestAudioHealthWords`, and in G-14 `TestGLAudioDebugOverlay`.
- **The Machine menu groups every model under its maker** -- Sinclair Research
  Ltd, Amstrad plc, TBBlue / SpecNext Ltd, In Spanish, Timex -- all at one level,
  with the Spanish models brought up level with the rest.
- **The mount drawer follows the dock's rounded, floating look.**
- **A card write is seen after a remount**, new disc/card files carry valid FAT
  timestamps, and the debugger HUD's grip animation is half speed.
- **Documentation sweep:** the README compressed with captioned Next-example
  screenshots; `gui.md`/`MANUAL.md` document the slot drop; the stale `-noesc`
  flag corrected to `-escape` and `-z80n` documented; the changelog consolidated,
  with older per-patch detail moved to
  [`docs/CHANGELOG-ARCHIVE.md`](docs/CHANGELOG-ARCHIVE.md); and the one ASCII
  diagram in the docs (the Next's three-stage boot sequence in
  `NEXT_BOOT_REFERENCE.md`) redrawn as a theme-robust SVG.
- **Drop a tape, .scr or snapshot on a Next and choose.** When one is dropped on
  a Next sitting at its menu or Browser, a dialog asks whether to copy it to the
  SD card or load and run it; holding Shift at the drop means run, with no dialog.
  A `.dsk` has no run path on a Next (ZenZX does not emulate NextZXOS disc-image
  mounting yet -- T-72), so it is copied to the card with no dialog instead of being a
  dead end; a `.nex` is offered the choice too (see "A .nex runs", above). The full
  per-machine, per-type routing is tabulated in the README and `docs/gui.md`.
- **The storage menu carries one label, "Storage", on every machine.** It no
  longer swaps "Floppy Disk" for "SD Card" under the user when a Next is running;
  the two are now Title headings inside the menu, and a Next's menu adds a disabled
  "Virtual Floppy" section signposting the NextZXOS disc-image mounting still to
  come (T-72).
- **The Help menu has titled sections and new entries.** Help (Help, About...,
  **Acknowledgements...**, ZenZX website) and Tools (**Developer > Debugger**, which opens
  the debugger HUD on the front machine, the same as `Alt+D`). Its short-lived Preferences
  section (Fixed menu bar, Settings...) is now File > Preferences..., which replaces the
  read-only Settings window with one that changes things.
- **Menus are written once.** Each bar menu (Tape, Storage in both forms, Snapshot,
  View, and the Help menu) is a table of rows that carries every row's label,
  state and action, and the items the bar draws and the actions it runs are both
  made from it. The parallel lists that had to be kept the same length by hand,
  which is how an inserted title once moved every action after it, are gone.
- **The border has one derivation.** Whether it is on the screen, and whether
  Border Display has any say, is decided in one place (`borderView`) that the
  window size, the drawing, the tiles, the View checkbox and `Alt+B` all ask. In a
  tiled layout, in a Layer 2 mode that fills the 320x256 frame, or in a mode with no
  border, the checkbox is greyed and shows what is on the screen, and `Alt+B` says
  why it does nothing; the choice made is kept for when it applies again. The window
  follows the border however it changed -- including a Next going into a full-frame
  Layer 2 mode while the border was off, which used to cut the picture to the
  classic area.

### Fixed

- **A multi machine window with holes in it showed black there.** When the layout does not cover the whole
  client area (a main tile with room left over, two machines in a window made for four), the space left is now
  painted as the single machine's window is: the grey gradient, top to bottom, with the five embossed lines.
  `TestGLTiledBackground` (dormant guard G-14).
- **Switching from a Next to another model in the window left the machine a Next.** The memory kept
  its Next mode (the 224 pages of 8K, the Next ports, the layers) and the CPU its Z80N, so a 128K
  switched to from a Next showed 8K pages in the memory editors, and a 48K or a TS2068 showed pages
  it does not have. A ROM loaded now makes a classic memory (`SpectrumMemory.LoadROM`), the model
  loader says so for every model but the Next (`loadModelROMs`, `DisableZ80N`), and the same is true
  of a TS2068, which loads its ROMs another way. `modelswitch_next_gui_test.go`.
- **Switching a paused machine to another model left the old machine's screen showing.** A model chosen
  from the Machine menu reset the machine, and a reset keeps RAM and does not touch the picture the display
  last drew; a Next's reset waits for the next frame to be run, which a paused machine does not do. So
  a 128K paused and switched to a Next drew the 128K's screen and border as the Next's, and Play then
  changed the picture to something the person had not seen; with Layer 2 or the second screen of the 128K
  in use the picture was worse, and a TS2068's screen mode outlived the TS2068. A switch is a new machine
  now: its RAM and screen are cleared, the first screen is shown, the border is black, the video mode of
  a TS2068 is dropped, and a Next's reset is done there and then, so that a paused machine draws what a
  new machine of its model draws. `modelswitch_paused_gui_test.go`, for every pair of models.
- **`-bin` and ZenScript's `bin` dropped a file that was to land in the ROM, without a word.** The
  bytes went to a memory that does not take writes there, so `-bin=x.bin -binaddr=0` ended with the
  load reported and nothing changed. They are refused now, with the first address that is not RAM,
  and nothing is written (`LoadBIN`; the Load Binary window, `-binpage` and Poke already did).
  `bin` also takes a RAM page as its fourth word, as `-binpage` does, which it could not before:
  `0 bin patch.bin 0x0010 -1 6` (`docs/zenscript.md`). `binrom_test.go`.
- **A run of bytes that passed the last page said "by 1 bytes".**
- **The text boxes of the SD Cards, Snapshots and Export dialogs showed no caret, and Backspace in
  them cut a byte.** The box where DELETE is typed to confirm a delete, the box for a new name, and
  the file name of an export looked as if they were not waiting for typing: zenui's form drew a
  text box with a border and no caret, and its Backspace removed a byte, so it cut a letter that is
  not ASCII in two. zenui 0.3.5 draws a caret at the end of the text, where the next key goes, shows
  the end of a text that is longer than the box, and removes a whole rune; zenzx uses it, and needs
  it. Every text box of the program was checked: the others (the Load Binary and Hot Memory boxes,
  the file name of the file browser, the machine deck's name) already had one.
  `formcaret_gui_test.go`.
- **Page Up and Page Down zoom the picture only when nothing else is open.** They did not zoom in a
  dialog, since the machine is given no keys while one is up; `dialoginput_gui_test.go` now keeps
  that true of every window, as they are used there to page a dump.
- **The manual had a line that began with `#B6B6B6`**, which some Markdown readers (python-markdown,
  so the PDF) take for a heading. The line is reflowed, and a test keeps it so.
- **The GUI stopped at its first frame on macOS, and would have on Windows.** It panicked with
  `ffi: calling with too many arguments` in `SetWindowSize`. raylib-go v0.60.0, which the
  cgo-free macOS and Windows builds reach raylib through, prepared that function without its
  result type, so the one call that resizes the window to the picture could never be made; it also
  prepared `DrawCircleLinesV` with one type too many. Neither shows on Linux, which does not use
  that layer, nor in the tests, nor in a structural check of the program. Found by running the
  released macOS program on a Mac. go.mod now takes raylib-go v0.60.1, which has both right
  (the same library, a patch release; v0.63.0 has them right too, but needs the libdrm headers
  to build on Linux).
- **The Windows program opened a console window behind its own.** It was linked for the console
  subsystem, so starting `zenzx.exe` from Explorer or a shortcut left a black console open for as
  long as the emulator ran, and closing it closed the emulator. The release builds (and
  `build_windows.sh`) now link it for the GUI subsystem (`-H=windowsgui`). Started from a console,
  it attaches to that console, so `-help`, `-version` and what it reports still print there; output
  redirected to a file or a pipe is left as it was (`cmd/zenzx/console_windows.go`).
- **A window the person enlarged or maximised was put back, or left the picture in its corner.**
  Found by running the program under a window manager and enlarging the window (T-75), after a
  report from a Mac: the picture sat at the top left of the window, with no frame, on black.
  Two things sent the window back to the display's own size. The space a fixed menu bar reserves
  at the top of the window was worked out from the window's width, so a wider window made a
  bigger bar (the menu bar's text scale, above), which changed the reservation, which made the
  display resize the window to suit; the reservation is now worked out from the display's own
  window, and the bar is drawn at the scale of the window it is in, over the frame where that is
  taller than what is reserved. And a window that settled at another size was asked to become the
  size of the zoom that fits it, which a system that keeps a maximised window refuses: the display
  now takes the zoom that fits and the picture's size as its own, leaves the window as it was
  given, and centres the picture in it, with the frame. Zooming from the menu, and the border,
  still send the window to a size, as before. `ZENZX_WINDOW_DEBUG=1` prints one line each time
  what the window reports and what the display makes of it changes (the framebuffer's size, the
  window's, the factor between them, the display's size, the zoom, the reservation, and whether
  the picture is drawn into the canvas), to see why a window is not framed on a system that is
  not at hand. `windowkept_gui_test.go` holds both fixes; it has not run on a Mac.
- **The AY played an octave low.** A tone toggled every 16 x period chip clocks, which makes
  a whole wave 32 x period, where the datasheet's tone is clock / (16 x period): measured,
  the emulation was at 0.48 of that (a 440 Hz A, period 252, played near 211 Hz). Tone now
  toggles every 8 x period. Separately, a chunk of AY output was sometimes one sample short
  of what the engine asked for, each costing the chip a sample's time and nudging the pitch
  off; chunks are now exactly the size asked (`GenerateN`). Noise and envelope timing were
  right and are unchanged. New `ay_pitch_test.go` holds the chip, and the engine's own stream
  at several chunk sizes, to 5 cents of the datasheet's figure.
- **Shift on a Next's menu did not copy a `.dsk` to the card.** The documentation
  says it is copied whatever is chosen, Shift or not; with Shift it was sent to the
  machine instead, which has no way to load one ("not implemented"). (A `.nex` was in the
  same position until it became runnable.) Where a drop goes is
  now decided in one function, `planDrop`, used for a drop on the window and for File > Open,
  with a test of the whole table.
- **The drop dialog's Copy to SD Card chose its slot from the button.** It used the pointer's
  position at the click, which is over the button; it now remembers where the files were let go.
  A file of another kind dropped with a tape on a Next at its menu is copied too, not ignored.
- **The drop tests never ran.** `dropchoice_test.go` carried a `gui` build tag nothing sets; it
  is on the default build now, beside the new tests.
- **A menu bar saved as fixed has its space from the first frame.** The fixed
  choice and the window's reserved height were two copies of one fact, set
  together only when the checkbox was clicked, so a `settings.json` that said
  fixed started with the bar over the top of the picture and no room made for it.
  The height is now derived from the choice every frame, and the settings file is
  written whenever the choice changes and not otherwise.
- **A submenu with no room on the right opens to the left of its menu.** The Help
  menu sits at the right edge of the window, and its Developer submenu used to open
  over the menu's own rows (an earlier workaround moved the whole menu left to make
  room). The placement is zenui's, fixed in **zenui 0.2.1**: with no room on the
  right a submenu opens beside its parent on the left, its right edge on the
  parent's left edge, and covers none of it. The workaround is gone. **zenui v0.3.3
  (which has 0.2.1's fix, the links of the text windows and the logo's new colours, fade
  and Spectrum quartet) has to be on GitHub, tagged, before this builds anywhere but
  here**, and its tagged tree has to be the delivered one, `MANIFEST.sha256` included:
  `go.sum` records `h1:4XxERV8hADwkq8QtU3AY8tmoUqL0tXCGhGxNqROx3f8=`, the hash Go computes
  for that tree's module archive.
- **The Help menu and a dropdown can no longer be open together, and a window has
  the frame to itself.** One rule, applied every frame, closes whatever should not
  be open beside what is; opening the Help menu closes any dropdown, and a Custom
  ROM pick waiting for its bank is not left half done.
- **Dialogs no longer black out the machine behind them.** The SD Card, Floppy
  Disk and demo windows filled the screen with the raw backdrop colour, which in
  the Spectrum theme is nearly opaque; they now use the same scaled darkening as
  every other modal, so the machine dims rather than disappears.
- **Alt+D no longer leaks a "d" to the debugger.** Opening the HUD with Alt+D
  could drop the "d" into the debugger's input; input is now ignored while Alt is
  held, so an Alt combo never lands as text.
- **Resizing the window in the single-machine view snaps back.** A user drag of
  the window edge now re-asserts the machine's own zoom-step size instead of
  leaving the picture mis-sized; tiled layouts keep their aspect-snap.
- **The ROM switches on a Next that boots from its card now take effect, and say so (T-76).**
  `-rom`, `-rom0` to `-rom3` and `-rom-bin` were put in the four ROM banks at start, and the
  firmware replaced all four when it loaded its own, about 450 frames in, with no word of it.
  They are now kept as a list of patches on the machine and applied over the firmware's ROMs when
  it leaves config mode (NextREG 0x03 choosing the machine, then the soft reset), and again after
  every hard reset, which runs the firmware again; a warning at start says the firmware replaces
  the ROM banks and the switches wait for it. `-rom-fill rom`, `-rom-save` and the warning for a
  file cut at the end of the ROM are made at that event, since the base is what the firmware
  loaded. On a Next `-rom-bank` takes 0-7 and `-rom-at` is a physical address over the first
  256 KiB of the board's SRAM, so a file can run across banks and reach the alternate ROMs. Show
  Status says which ROM the CPU is reading and why (lock bits, NextREG 0x8C, the ROM the ports
  choose, the two lowest MMU slots). The boot cache's key carries one entry per patch, so a
  cache made with one patch is not used with another. A Next with no boot files has no firmware
  to wait for, and its switches act at once as on every other model. The unit tests drive the
  firmware's side of config mode by hand (`rom_patches_test.go`); `TestNextROMPatchesOverTheFirmware`
  does it against the real firmware (dormant guard G-16).
- **A +3's lock bit was missed while special (all-RAM) paging was on (T-78).** A write to port
  0x7FFD with bit 5 set returned before the lock was looked at, so the paging stayed open. The
  lock is the 0x7FFD port's own and is now set first. The same change keeps the 128K/+3 latch
  (RAM bank and ROM bit) when special paging is on, so that it comes back when special paging
  ends. `paging_plus3_test.go` holds both.
- **The picture is whole and in the middle of a window that is not the size the display asked
  for (T-75).** A system may keep a window another size than the one asked for (macOS keeps it
  inside the usable part of the screen, and a dragged window does not always go back), and the
  picture was cropped or left a black area. When the window has kept another size for three
  frames the display fits the zoom to what it has, and where the window stays a size the zoom
  cannot fill the picture is drawn into a canvas of the size the display thinks it has and put
  in the middle, scaled down when the window is smaller than it, with the same margin on both
  sides. The size is the framebuffer's, in drawing units, so that a retina display gives the
  same answer as an ordinary one. While the window is the size asked for nothing changes. The
  arithmetic is `picturefit.go`, tested at HiDPI factors 1 and 2; `TestGLPictureFitsAWindowOfAnotherSize`
  holds a window at four sizes and finds the picture's border (dormant guard G-14). It has not
  been seen on a Mac: the register keeps the item open for that.
- **An empty or broken `settings.json` no longer stands in the way of starting.** A file with
  nothing in it (zero bytes, spaces, `null` or `{}`) is recreated from the built-in default, which
  is used, with a one-line note. A file with some of the keys is used with the rest from the
  default, and is not rewritten. A file that cannot be used (not JSON, not an object, a value
  that is not allowed) is moved aside to `settings.json.bad` and recreated, with a warning that
  names the copy; where the folder cannot be written to the program starts all the same and the
  warning says so. A missing file is still not made until a setting changes. `Save` also makes
  the folder it saves into. `pkg/settingsconfig/load_recreate_test.go` holds each case.
- **`TestBatchThreeModeCompare` skips when its tape corpus is not there (T-81).** It used to
  record a load error for every game and report a pass.

### Real-firmware guard G-04, and how its results are checked

- **G-04 ran against the real firmware and passes** (all nine `TestNextZXOS` tests, on the
  26.11 boot files with a card that has been in use). Two of its tests had failed on that
  card, and neither failure was the emulator's:
  - **`TestNextZXOSSavesToCard` waited a fixed 400 frames for SAVE.** On a card that has been
    in use the free clusters are far into the FAT and a save takes 600 to 700 frames; the test
    read the directory entry while it still had a length of 0. It now waits for the length
    (up to 2000 frames) and holds the time the save took to 0 to 1500 frames.
  - **Making a minimal bootable card refused a source card that has been in use.**
    `MakeBootable` held its source to `VerifyCard`, which asks for a free space record that
    matches the FAT, as a download leaves it; a Next starts from a card without that, and the
    card to copy from is usually one that has been in use. The source is now held to what
    `Usable` asks (a FAT32 volume of enough clusters with the firmware on it, and the files it
    is to copy); the card that is made is still held to `VerifyCard`.
- **The real-firmware tests check the results, not only that they finish.** The screens cannot
  be compared with golden images, so each check is something a wrong result breaks:
  milestone frame counts within wide bounds (a boot that is suspiciously quick or very slow);
  the welcome screen and the menu having the structure of text on a plain paper (colours,
  size of the background, runs of one colour, rows in use), which blank, noise, loader stripes
  and a smear are not; the menu holding still while it waits; the saved file being a +3DOS
  BASIC program with a valid header (signature, length, type, checksum) and a tokenised
  line 10 that is the REM typed; the saved card reading as a volume with the file in it, its
  two FATs equal, and every block the save wrote in the FSInfo sector, the FATs, the root
  directory or the file's own cluster; and the menu from a minimal card being the menu of the
  card it was made from. Each of those checks is tested against pictures and files that are
  wrong, in `next_quality_unit_test.go`, which runs without the firmware.
- **Reset resets the machine, not only the CPU (T-74).** It restarted the CPU and nothing
  else, so what a program had set stayed set. A 128K, +2, +2A or +3 started again in the ROM
  the program had left selected: a 128K that had been in ROM 1 came up in the 48K BASIC,
  never at its menu, and the paging lock, the +3's special paging, the AY's registers and
  the +3 disc controller's command stayed too. The TS2068 kept its ports 0xF4 and 0xFF and
  so its hi-colour mode. On a Next, the Machine menu, F1 and the debugger's reset never
  asked for the hard reset that restarts the firmware, so the Next carried on in the +3 ROM
  with its registers, Layer 2, tilemap, sprites, palettes, copper, interrupts and DMA as
  the program had left them. Reset now puts back what the hardware's reset puts back,
  model by model (reset.go), and a Next gets a hard reset that also restores every NextREG
  and the peripherals they drive, and starts the firmware again from its boot ROM. RAM, a
  disc in the drive, a tape and the ULA's border and speaker latch are kept, as on the
  hardware. A Next with no boot ROM is no longer put into config mode by a hard reset.
  Tested by comparing a machine that has run a real program and been reset with one just
  switched on, field by field, on every model; a Next on the real firmware is reset in the
  middle of three examples and NextZXOS comes back (dormant guard G-15).

## [0.42.9] - 2026-11-21

### Added

- **The release ships ZenZX's own Next demo card.** Each release package now
  carries a `next/zenzx-card.img` beside the program -- a self-contained card
  holding the example programs (gallop, fuji, orbit) -- so a first Next launch
  boots NextZXOS with the examples already in its second slot, no `-next-examples`
  step. The card is built from the embedded programs with no boot files and no
  assembler; `zenzx-headless -next-examples-card PATH` writes one on demand, and
  the CI package step uses it. It adds about 370 KB to a package (the card is a
  sparse FAT32 image that compresses to almost nothing).

### Changed

- **The Next download prefers a `next` folder beside the program.** When one
  exists (as in a release package), the boot files download into it, beside the
  shipped demo card, so the card auto-inserts. The `-next-files` flag and the
  `NEXT_FILES` variable still take precedence, and the per-user folder remains the
  fallback.

## [0.42.8] - 2026-11-20

### Changed

- **Documentation sync and README tidy.** The README's surplus detail (the
  multi-machine/link specifics and the library-build specifics) moved to
  `docs/link.md` and `docs/development.md`, leaving the README a lean overview
  with pointers; the Next code-example screenshots (gallop, fuji, orbit) gained
  captions matching the games grids. `docs/gui.md` now documents dropping a file
  onto a storage slot -- the drawer, the per-slot routing to a card or disc, the
  focused-machine rule, and the refusal toast for an inert slot.

## [0.42.7] - 2026-11-20

### Changed

- **The mount drawer follows the dock's look.** The slot drawer that slides down
  on a drag now matches the dock: a rounded panel that floats off the top edge and
  lets the machine behind it show through (solid at the top edge, fading toward the
  machine), with rounded tiles inside, drawn with raycanvas's soft corners the same
  way the dock draws. It replaces the earlier flat, square-edged panel and tiles.

## [0.42.6] - 2026-11-20

### Added

- **Drop files onto a +3 floppy.** Dropping a file onto the "+3 Drive A" slot now
  writes it into the disc in the drive, the floppy counterpart of dropping onto an
  SD card. The file is added to the disc's +3DOS filesystem through plus3
  (`github.com/ha1tch/plus3`, its `diskimg` package), the image is saved and the
  drive reloaded from it, so the running +3 reads the new disc; the new file is
  seen on the next directory access (a CAT or a loader). As with the SD slots, the
  write goes to the focused machine's drive -- two +3 machines keep their own
  discs -- and the acknowledgement is the toast. Drive A only (the FDC models one
  drive). A drop is refused, with a toast, when the drive is empty.

## [0.42.5] - 2026-11-20

### Fixed

- **The host-driven Browser refresh now targets the focused machine.** With two
  or more Next machines running, a file dropped while the second was focused
  still refreshed the first machine's Browser (and landed on its card), because
  the mount drawer acted on the machine it was built with rather than the one in
  focus. The drawer now resolves the focused machine (the deck's front) at drop
  time and both writes the file and drives the remount against that machine, and
  it captures the target when the refresh is armed so a focus change mid-sequence
  cannot redirect it. A single machine is unaffected. Verified on real NextZXOS
  26.11 with two machines (dormant guard G-10).

## [0.42.4] - 2026-11-20

SD-card refresh in NextZXOS: a file copied to a card now shows up in the
Browser, and can be made to show up without the manual remount.

### Added

- **Host-driven Browser refresh, no keypress.** After a file is written to a
  live card, the host now drives NextZXOS's own Browser remount (its M-then-Y)
  so the Browser re-reads the directory and shows the new file without the user
  pressing anything. It works by feeding the firmware's own key sysvars
  (LAST_K `$5C08`, FLAGS `$5C3B` bit 5) the two keycodes its idle key-wait loop
  reads, so the firmware runs its real remount-and-rebuild path on its own
  thread. The loop is found by its byte signature (`76 21 3B 5C CB 6E` --
  HALT / LD HL,FLAGS / BIT 5,(HL)), the classic Spectrum key-wait idiom, not a
  fixed address, so it survives firmware versions that keep the idiom and
  declines rather than guesses where they do not. Driven across frames by the
  mount drawer so it never blocks the render loop. Verified on real NextZXOS
  26.11 (dormant guard G-09).

### Fixed

- **A card write is now seen by NextZXOS after a remount.** Writing files to a
  card (`AddFiles`) replaces the card image by renaming a new file over it,
  which orphaned the open handle the emulator held, so NextZXOS kept seeing the
  old contents even after its Browser remount. The card is now re-inserted after
  the write, reopening the handle, so a remount (manual or host-driven) re-reads
  the new image. Verified single-machine (G-07) and for two concurrent Next
  machines with independent card sets (G-08).
- **New files on a card carry valid FAT timestamps.** Directory entries written
  by `AddFiles` had zero (invalid) FAT dates; they now carry a real date/time,
  with parent-directory write times bumped. A correctness fix, independent of the
  refresh above.

### Changed

- **The debugger HUD's grip reveal/hide is half speed.** The gripper's
  show/hide ease was halved (step 0.12 -> 0.06) for a smoother, slower reveal.

## [0.42.3] - 2026-11-20

Fixes to the mount drawer's drag handling, a proportional resize for tiled
layouts, and font and layout polish.

### Added

- **Proportional window resize for tiled layouts.** A tiled layout specifies
  proportions, not a fixed size, so its window is now resizable: dragging an
  edge snaps the window back to the layout's own aspect
  (`(cols*RefWidth):(rows*RefHeight)` -- wide for columns, tall for a stack),
  with the dimension dragged furthest kept and the other derived. The tiles
  stretch to fill, the aspect is preserved through the floor and the monitor
  clamp, and the snap animates from where the window actually is. A
  single-machine view is unchanged -- it keeps its zoom steps.

### Fixed

- **A HUD resize no longer pops the mount drawer open.** The drawer armed on
  any button-drag over the window, which caught the debugger HUD's resize
  drag. It now stands down whenever another widget owns the pointer (a HUD
  resize or hover, an open HUD, menu, dock or overlay).
- **OS file drops now reach the mount drawer.** raylib reports an OS file drag
  only at the drop, never during it, so the drawer could not appear mid-drag
  and drops fell through to machine-load. Dropping is now drop-then-reveal:
  a drop of a non-machine file opens the drawer as confirmation and copies to
  the slot under the cursor (or the nearest writable slot), then auto-closes.
  Routing is by file type -- tapes, snapshots, discs, `.scr` and `.nex` load
  into the machine; anything else is copied to a card.
- **A dropped `.nex` is acknowledged.** NEX loading is not implemented yet
  (tracked), so a dropped `.nex` now reports that rather than silently doing
  nothing.
- **The mount drawer's slot legends no longer overlap.** The slot title is
  drawn at double size; the lines under it now advance past its real height
  instead of sitting on top of it.

### Changed

- **Sinclair Narrow digits 0 and 7** are nudged one column right so every
  digit shares the same right edge, lining up the disassembly's hex columns.

## [0.42.2] - 2026-11-20

Drag-and-drop mounting with on-screen acknowledgements, an authentic Sinclair
font set, and a new narrow face for the debugger HUD.

### Added

- **A mount drawer for drag-and-drop.** When a machine has storage mounted and
  a file is dragged in, a drawer slides down from the top showing the machine's
  storage slots as drop targets. Dropping a file onto an eligible slot writes
  it into that slot's filesystem (SD cards, via `pkg/nextcard`), with the
  capacity and read-only checks enforced; a read-only or over-capacity slot is
  inert, not a target. The `+3` drive is shown but its drops are deferred.
- **On-screen acknowledgements (OSD toasts).** A mount, or a file loaded into
  the machine (tape, disc, snapshot, `.scr`), now raises a prominent rising
  caption naming what happened and where -- files are named outright when few,
  counted when many -- rather than only printing to stdout.
- **`tools/mkfont`**, a reproducible BDF generator that extracts the ZX
  Spectrum character set from a ROM. It emits the 8x8 `sinclair.bdf` and, with
  `-narrow`, the new 6x8 `sinclair-narrow.bdf`.
- **Sinclair Narrow** (`pkg/fonts/sinclair-narrow.bdf`), a 6x8 face derived
  from the Spectrum character set: each 8-wide cell loses two columns, with a
  number of glyphs hand-redrawn for legibility and the lowercase right-aligned
  in the cell. Available as `fonts.SinclairNarrow()`.

### Fixed

- **Dropped-file loading regressed to `.scr` only.** The drop list was read
  twice per frame, and the raylib binding frees it on the first read, so every
  loader after the first saw nothing. The drop is now read once and dispatched,
  restoring `.tap`/`.tzx`, snapshots and `.dsk` across 48K/128K/Next.
- **`sinclair.bdf` carried internationalised-ROM glyphs.** Codes for
  `[ \ ] { | } ~` showed Spanish locale shapes; the font is regenerated from a
  genuine UK 48K ROM so those are the correct Spectrum glyphs.

### Changed

- **The debugger HUD now draws in Sinclair Narrow** instead of the 8x8 Sinclair
  face.

## [0.42.1] - 2026-11-19

Debugger HUD fixes and a reworked Escape key.

### Fixed

- **Typing in the debugger HUD** now works where the platform's character
  queue is not populated: the HUD reads `GetCharPressed` first and falls back
  to mapping the keys pressed that frame to characters, so the command line
  accepts input regardless of the char-queue path.

### Changed

- The debugger HUD no longer shows a banner line when it opens; it opens to a
  clean prompt.
- **`-noesc` is replaced by `-escape`** with four modes: `on` (Escape quits at
  once, the previous default), `off` (Escape never quits), `close` (Escape
  closes an open dialog, menu or the HUD only, never quitting), and `query`
  (Escape asks for confirmation -- a second Escape within two seconds -- before
  quitting). In every mode but `off`, Escape closes an open HUD before any
  quit. Escape handling now lives in one place, the GUI's main loop.

## [0.42.0] - 2026-11-19

A debugger for the running machine: a standalone CLI and an in-emulator HUD
over one shared engine.

### Added

- **A debug engine over the CPU** (`pkg/debug`): breakpoints, single-step and
  run, memory watchpoints, register and memory inspection, and live
  disassembly through zendis. It drives the machine through a narrow
  `DebugView` facade on the machine (`debugview.go`), leaving the zen80 core
  untouched; the fetch seam is zen80's unconditional `DebugPCHook`, and a
  bounded run budget means an unreachable breakpoint stops rather than hangs.
- **A command layer** (`pkg/debugcmd`): one grammar and one fixed-format
  renderer (`break`, `watch`, `step`, `run`, `regs`, `mem`, `dis`, `set`,
  `reset`, `info`, `help`), shared by both surfaces so their output matches.
- **A standalone debugger CLI** (`cmd/zendbg`): builds a headless machine,
  attaches the engine and reads commands on stdin; raylib-free, so it runs on
  Linux and macOS, and doubles as the engine's script-mode test harness.
- **An in-emulator debugger HUD** (Alt+D): the same engine and grammar drawn
  over the running machine in the BDF Sinclair font, with pixel-art transport
  buttons in the dock-icon style, a slide animation matching the dock, and a
  machine caption in the theme accent. In `-multi` it binds to the front
  machine, keeps a separate command buffer and breakpoints per machine, and is
  mutually exclusive with the dock. The HUD slides open and shut with an
  easing animation, and its height is adjustable by a gripper on its top edge
  that grows from the centre as it fades in (clamped between a minimum and
  maximum height).

### Changed

- The machine library gained a `Debug()` facade (a T-39 increment) exposing a
  narrow, read-mostly debug view without exporting the CPU or memory directly.
- `zendis` is now a dependency (v0.8.2), which brings `zentools` up to v0.16.1.

## [0.41.0] - 2026-11-18

A connected-world example across nine Spectrums, and machine-code autorun.

### Added

- **A connected world across nine Spectrums** (`examples/world/`): a character
  walks around a tiled screen and off its edge onto the neighbouring machine's
  screen, and a ball bounces from screen to screen, over the existing
  `-multi`/`-listen`/`-autorun` link. `world.asm` is a compact top-down engine
  (tile background, walking character, drifting ball, wall collision, link
  edge-crossing); `host.py` holds the 3x3 grid and routes what leaves one
  screen onto the right edge of the next, reflecting at the world's border.
  The tile and sprite art is `brickything`'s, rebuilt into Spectrum bitmaps
  with zentools' `zx scr`; the sprite blitter and screen-address routines are
  the Oakhollow engine's, included verbatim. The game tape (`world.tap`)
  ships assembled, so the example runs without an assembler; `run.sh`
  launches it and rebuilds the tape only when `zenas` is present and the
  sources changed.
- **Autorun a prebuilt tape** (`-autorun`, both programs): `-autorun` now
  accepts a `.tap`/`.tzx` file as well as text BASIC. A file with that
  extension is loaded straight into the deck and started with the same
  `LOAD ""`, so an assembled machine-code program (such as the world example)
  autoloads the same way a BASIC program does. `AutorunFile` routes by
  extension to the new `AutorunTAP`; both share `autorunTape`. (T-70)
- **Launch scripts for the link examples**: `examples/link/chat.sh` and
  `examples/world/run.sh` start each example with the right parameters
  (finding `zenzx` in `dist/` or the repo root, or via `ZENZX`), so neither
  needs the command typed by hand.
- **`-focus-follow`** (GUI, with `-multi`): move the keyboard focus to the
  machine whose player beacon (the byte at `0xBFFE`) is set, so the controls
  follow the player across screens. For an example whose program maintains
  that beacon, such as the connected world; off by default.

### Fixed

- The connected-world example now has exactly one character and one ball in
  the whole world, each owned by a single machine at a time: a machine draws
  and moves an entity only while it holds it, so crossing to a neighbour
  removes it from the source screen instead of leaving a copy behind. The
  main loop is synchronised to the frame interrupt (`HALT`), which stops the
  character flickering, and the walk cycle is paced so the legs no longer
  blur. With `-focus-follow` the keyboard follows the character across the
  grid. The world now wraps (a torus): walk off the top and you come out the
  bottom, off the left and you come out the right. The ball is centred in its
  frame, so it no longer looks like it bounces before reaching a wall. Two
  more movers join it -- a pair of scissors and a plant pot -- each starting
  in its own room; all three share one table-driven move/bounce/cross
  routine. Each mover travels its own way: the ball diagonally, the scissors
  straight across (a horizontal rook), the pot straight up and down (a
  vertical rook). An entity now crosses only through the opening in the wall
  border; against a solid wall section the hero is blocked and a mover
  bounces, so a mover can no longer wedge at the edge and flood the link
  (which had clogged the room and stopped the hero passing through it). At the
  centre of a room a rook mover now picks a new direction -- any of the three
  that are not a reversal -- so the scissors and pot wander the grid along the
  corridors instead of running a fixed line (a small per-machine RNG makes the
  choice). The pot moves at half the scissors' speed.
- **`Alt+1`..`Alt+9`** (GUI, with `-multi`): bring that machine to the front
  by keyboard -- the display, sound and keyboard pass to it, the same as
  clicking its tile, so a grid of machines can be driven without the mouse.
  A digit past the number of machines does nothing. `machinedeck_gui.go`
  (`deckFocusKeys`, in the dock's `Update`). (T-71)

### Changed

- The world example's character now faces the way it walks: a mirrored,
  left-facing set of walk frames is selected when it moves left (O), the
  right-facing set when it moves right (P). `assets.asm` carries both sets;
  `world.asm` keeps a `facing` byte.

## [0.40.0] - 2026-11-18

A layout switch, and a chat-room example.

### Added

- **`-layout`** (both programs): with several machines, how the GUI tiles them at the start -- `single` (the default), `columns`, `rows`, `grid`, `main-left`, `main-right`, the View menu's own layouts. So `-multi 4:48k,48k,128k,plus3 -layout grid` opens already tiled, with no trip to the View menu, which still changes it afterwards. The headless program renders each machine on its own and only checks the value. `multi.go` (`parseLayout`, `layoutHelp`), `machinedeck_gui.go` (`layoutByName`), applied in `zenzx_gui.go` once the deck is settled.
- **A chat room over the link** (`examples/link/`): `chatroom.py`, a host that relays each line one machine sends to all the others, each in its own ANSI colour, and `chat.bas` with `chat-ada`, `chat-clive` and `chat-grace`, four clients that show what they are sent and send a line of their own. Four Spectrums in one room on the existing `-multi`/`-listen`/`-autorun`, tiled with `-layout grid`. `docs/link.md` has the command.

### Known state

- Seen under Xvfb: the four clients tiled in a grid, each showing the whole conversation, with the Python host relaying and colouring each line.
- Not seen on macOS or Windows.

## [0.39.0] - 2026-11-18

The Info items open a window.

### Changed

- **Show Info (Tape), Disk Info, Card Info and Snapshot Info open a window with their text**, where each printed a line or two to the terminal, which someone who started the program from an icon never saw. The window is the reader Help and About use (`zenui.TextModal`); the text is still printed as well. `info_gui.go`.
- **They say more than the printed lines did**, since there is room:

  | Window | Says |
  |---|---|
  | Tape | file, mode, playing or stopped and at which block, the first program's name, every block. With no tape, how to load one (it used to say nothing at all) |
  | Disk | file or "a blank disc, not saved yet", tracks and sides, unsaved changes, the file's size, whether the file has changed on disk since it was loaded |
  | Card | for each slot: file, size, write protection, how many files and how much, and whether a Next boots from it, with the reason when not |
  | Snapshot | how to load one, and what Quick Save and Save Timestamped write (it used to name `.zxs` only) |

- A text of fewer than eighteen lines gets a panel of its own height; a longer one, a tape of many blocks, gets the tall panel and scrolls. Paths too long for a line are cut at the front, keeping the file's name.
- `printDiskInfo` and `printCardInfo` are gone; `Alt+I` still prints the tape's blocks to the terminal (`ShowTapeInfo`), since a key pressed in the middle of a game should not put a window over it.

### Known state

- Seen under Xvfb: the Tape window on a 48K with an autorun program, the Disk window on a +3 with a blank disc, the Card window on a Next with two cards. Run Diagnostics still prints its report to the terminal: it is several screens long and is a debugging aid.
- Not seen on macOS or Windows.

## [0.38.0] - 2026-11-18

Making a card bootable.

### Added

- **Make bootable, in the SD Cards window.** It takes the chosen card, which may be empty or hold files of your own, and puts on it the files a Next needs to start NextZXOS, copied from the standard card in the same folder. What the card held is kept. It is offered for a free card that does not boot, when the standard card is there to copy from; it shows its progress, can be stopped (the card is then as it was), and afterwards the card is listed as one that boots. `sdcards_gui.go`.
- **`-next-bootable=CARD`**, both programs: the same from the command line. The name is looked for as `-multi` looks for a card's.
- **The files, and how they were found** (`pkg/nextcard/bootable.go`): eight, 773 KB. `TBBLUE.FW`; `config.ini`, `menu.def`, `enNextZX.rom`, `enAltZX.rom`, `enNxtmmc.rom` and `keymap.bin` in `machines/next`; `nextzxos/enSystem.sys`. The 26.11 distribution's card has 1,393 files (0.38.0 as released said 1,350, which was an estimate); a Next reads thirteen of them on the way to the menu and into the Browser, and starts without five of those (the Multiface's ROM, the `gw03v33` ROM, the clock driver, the welcome screen, the Browser's settings), which was found by leaving each out in turn and then all five together. `MakeBootable` copies the eight and checks the result; `AddTree` is the one rewrite of the card that puts files in several folders.
- **A card made this way boots**: `TestNextZXOSBootsFromAMinimalCard` makes an empty card, makes it bootable from the real standard card and runs a Next from it to the NextZXOS menu (dormant guard G-04, with the other tests that need the real boot files).

### Fixed

- A rewrite of a card that was stopped could still replace the card when every file being added was new to it, because only files already on the card were read through the step that looks for the stop. It is looked for once more before the new card takes the old one's place (`pkg/nextcard/add.go`).

### Known state

- Tried here: a new 280 MB card made bootable from the command line and from the window under Xvfb; the Next restarted from it and showed the NextZXOS menu with the card in slot 1; the Browser and NextBASIC opened on such a card in the headless program. The menu comes up after about 500 frames, which is when the full card shows its welcome screen.
- The card has no dot commands, guides or programs, no welcome screen and no clock driver. That is what was asked for, and the manual says so where it describes the button.
- The list is that of the 26.11 distribution. Another distribution's card as the source is checked for each of the eight files before anything is written, and the copy is refused if one is missing.
- Not seen on macOS or Windows.

## [0.37.0] - 2026-11-18

Several Nexts from the command line, each with its own SD card.

### Added

- **`-multi` takes a card for a Next**: `-multi 3:next/sdcard-01,next/sdcard-02,next/sdcard-03` starts three Nexts, each booting from the card named after the slash (`next=sdcard-01` means the same). 0.36.0 allowed one Next and no more, because two cannot boot from one card. Now every Next but one must name a card, and the one that names none boots from the standard card, so `4:48k,next/sdcard-01,128k,next` is two Nexts as well. Both programs.
- **How a name becomes a file**: as written, then with `.img` added, first from where the program was started and then in the folder of the Next's boot files; so `next/sdcard-01` is `sdcard-01.img` in that folder and `next/cards/a.img` is a path. Before any machine is made each card is checked to be one a Next can boot from (`nextcard.VerifyCard`: a sound FAT32, `TBBLUE.FW`, `config.ini` with `timing=0`), and a card named twice, or the standard card named while another Next is using it, is refused with the numbers of the two machines. `multi.go`: `parseMulti`, `resolveNextCards`, `nextCardsOf`, `bootNextFrom`.

### Changed

- The machine the single-machine options go to, when there are Nexts: the Next with no card named, or the first Next if each has its own (`primaryMachine`). It is also the only one that gets a card in its second slot.
- A count before a colon is a count only when it is a number, so a path with a colon in it can be a card's name.

### Known state

- Tried here with three copies of the distribution's card: three Nexts in the headless program, each at the NextZXOS welcome screen after 1,500 frames; the same three in the GUI under Xvfb; and `4:48k,next/sdcard-01,128k,next` in the GUI, the four in their listed places.
- The boot files must already be in place when a card is named; the first-start download is not offered on this path, and the error says how to fetch them.
- `-autorun` is still not available on a Next (T-69).
- Not seen on macOS or Windows.

## [0.36.0] - 2026-11-18

Several machines from the command line, a socket into each, and a BASIC program from a text file.

### Added

- **`-multi`: several machines at start-up.** `-multi 12,128k` is twelve 128Ks; `-multi 4:48k,48k,128k,next` is four machines, a model each; a list alone (`48k,128k`) and a count alone (`3`, of `-model`) are accepted too; the most is 32. In the GUI they are the dock's machines, in the order given, the first in front. In the headless program they run side by side, which it could not do before, and a screenshot of each is written (`<prefix>-m<N>-frame<F>.png`). `multi.go`, `multi_gui.go`, `multi_headless.go`.
- **`-listen`: the link.** A TCP port for each machine (one number and the others follow it, or one each). What a program outside writes to the socket reaches a program on the machine a byte at a time through I/O ports 16384 (data) and 16385 (control), by a four-step handshake a BASIC program keeps up with; what the program writes to port 16384 comes back on the socket. The ports are opened on `127.0.0.1` unless `-listen-host` says otherwise. `link.go`; the protocol is in `docs/link.md`.
- **`-autorun`: a BASIC program from a text file.** The text is tokenised with zentools' tokeniser, made into a tape of one program that runs from its first line, and loaded by pressing the keys for the machine once it has started: `LOAD ""` on a 48K, ENTER on a 128K, +2, +2A or +3. One file for all the machines or one place each. `autorun.go`.
- **Headless: a run with no end, and its pace.** `-frames 0` runs until interrupted, and is the default with `-listen`; `-pace real` keeps to 50 frames a second (the default for a run with no end) and `-pace max` does not. A run that is interrupted writes its screenshots before it stops.
- **`examples/link/`**: `receiver.bas` (prints what it is sent), `echo.bas` (sends it back in capitals) and `send.py`.
- **For a program that embeds ZenZX**: `NewLink`, `Link.Listen`, `Link.Send`, `Link.Receive`, `Link.SetPorts`, `ZenZX.AttachLink`, `ZenZX.AutorunBASIC`, `ZenZX.AutorunFile`, `BasicTape`.

### Changed

- **One place sets a machine up as a model**: `loadModelROMs` (`machine_model.go`) is the ROM set and hardware of each model, taken out of the GUI's live model switch, which now calls it, so that the headless program's extra machines are made the same way (`newMachine`). The first machine of each program is still set up by its own start-up code. A step of T-39.

### Fixed

- **A dock with more machines than fit ran off both edges of the window.** It shrinks its pictures to fit, but scaled them as if the gaps between them shrank too, so the row stayed too wide by a share of the gaps: with twelve machines in a window at 3x the first picture and the New tile were cut off. The gaps and padding are now taken out before the pictures are scaled (`machinedeck_gui.go`, `layout`). Found by starting twelve machines.

### Known state

- **The two port numbers are not free on the hardware**: an even port is the ULA's and 16385 has the address bits of the 128K's paging port. A machine with a link answers exactly those two numbers itself, before anything else; a machine without one is unchanged, and a test holds both halves of that on a 128K.
- Tried here: four machines (48K, 48K, 128K, +3) in the headless program and four (48K, 48K, 128K, Next) and twelve 128Ks in the GUI under Xvfb, each sent text from a Python client over TCP, the echo read back. The BASIC programs take about 19 to 37 bytes a second at the machines' own speed. Twelve headless 128Ks run at about six times their own speed on this computer.
- Left out, in the register as T-69: `-autorun` on a Next or a TS2068; more than one Next from the command line; a link for a machine added from the dock; single-machine options for any machine but the first.
- Not seen on macOS or Windows.

## [0.35.2] - 2026-11-17

The New tile has a picture.

### Changed

- **The dock's New tile shows a sprite instead of two crossed lines**: the ZX badge with a plus sign over its corner, a 16x16 Spectrum sprite drawn in zenplay (the sprite "Sprite 45" of the package `gui-elements.zplay`). It is kept in `dockicon_gui.go` in zenplay's own notation for a sprite frame, pixels and mask a row, and drawn at a whole number of screen pixels to each of its own so that it stays sharp: about half the tile's height, which is 4 to 1 in a window at 3x. It is black ink on white paper in every theme, and nothing is drawn round it: where the sprite has no pixel the dock shows through. The frame round the tile still takes the selection's colour when the tile is chosen.

### Known state

- The package has no sprite called `zx-add`; "Sprite 45" is the one that is the ZX badge with the add sign. If another was meant, the sixteen rows in `dockicon_gui.go` are all that changes.
- Nothing of zenplay is imported: the sprite is sixteen strings.
- Not seen on macOS.

## [0.35.1] - 2026-11-17

The dock lets the machine behind it show through.

### Changed

- **The dock's panel is see-through at the top and solid at the bottom.** Its opacity runs evenly from 50% at the top edge to 100% at the bottom edge, and the line round it from 70% to 100%. The pictures of the machines, their frames, the names and the New tile are as they were: a picture is never see-through. The two figures are `dockTopAlpha` and `dockEdgeTopAlpha` in `dockround_gui.go`.
- **raycanvas v0.3.1**, which adds the two calls this uses, `FillRoundRectGradient` and `StrokeRoundRectGradient`. `go.sum` records `h1:RALSi+GrOj7i+4fpzDLprYUE9/pKy4IjaqMLl/brSrk=`, computed as 0.35.0's was.

### Known state

- **raycanvas v0.3.1 has to be on GitHub, tagged, before this builds anywhere but here.** v0.3.0 need not be pushed for ZenZX's sake any more; if it already is, v0.3.1 goes on top of it.
- Not seen on macOS.

## [0.35.0] - 2026-11-17

The dock and the pictures in it have round corners.

### Changed

- **The machine dock is rounded.** Its panel, the pictures of the machines, the frames round them, the New tile and the mark under the machine in front all have round corners with smooth edges, and the dock stands 8 pixels above the bottom edge of the window instead of on it. A picture's corners are a twelfth of its height (between 4 and 14 pixels), so a picture that grows under the pointer keeps its shape; a picture flying out to the screen squares its corners off as it lands. The tiles of a tiled layout are part of the screen and stay square.
- **How.** A picture in the dock is a live texture that lies over other pictures and over the machine on the screen, so its corners cannot be painted over in a background colour. It is drawn by [raycanvas](https://github.com/ha1tch/raycanvas) v0.3.0 as a mesh whose corners are part of its shape (`DrawImageRoundedCropped`), and the panel and frames by the same library's rounded fill and stroke. The window has no multisampling, which the machine's own picture must not have, so the edges are raycanvas's soft ones (`SetAntialias`). The code is `dockround_gui.go`; `machinedeck_gui.go` calls it where it drew rectangles.

### Added

- **A dependency: `github.com/ha1tch/raycanvas` v0.3.0**, in the GUI build only (the headless program does not import it). With it come its own: `fogleman/gg`, `golang/freetype`, `srwiley/oksvg`, `srwiley/rasterx`, `golang.org/x/image`, `golang.org/x/net` and `golang.org/x/text`, all pure Go. The stripped GUI binary grows from 11,975,224 to 12,570,968 bytes here (5%).

### Known state

- raycanvas was examined before it was used: it had no tests and several defects, among them the rounded clip that would have been the obvious way to do this. They are fixed in its v0.3.0, which has a test suite that reads pixels back; its CHANGELOG has the list. **raycanvas v0.3.0 has to be on GitHub, tagged, before this builds anywhere but here**, and its tagged tree has to be the delivered one: `go.sum` records `h1:El+LqLPrjyvzBO/GQ2m6W4N5+WFyoAfeaVPufh5272c=`, computed here with Go's own module archiver (`golang.org/x/mod/zip`, checked against zenui v0.2.0's published hash) from that tree.
- Compared with 0.34.2 under Xvfb: the picture at start-up and with the View menu open are the same pixel for pixel outside the frame counter. The manual's picture of a machine being dragged from the dock was taken again.
- The dock is still ZenZX's own and not a zenui widget (T-67).
- Not seen on macOS.

## [0.34.2] - 2026-11-17

`go.sum` has the hash of zenui v0.2.0 as it is published.

### Fixed

- **`go.sum` recorded a hash for zenui v0.2.0 that no published zenui has**, so a build failed its checksum verification once zenui was on GitHub. The hash had been taken here from an archive made with `git archive`, which is not a module archive as Go makes one (it lists directories, and at the time it lacked `MANIFEST.sha256`). `go.sum` now has `h1:56msK0YKFjQhNdPPsh6GxZR1z6BMnMTDqa40XtLdreM=`, which is what the checksum database (`sum.golang.org`) records for `github.com/ha1tch/zenui` v0.2.0 as tagged on GitHub (commit `800ff13`); that tag was compared with the delivered archive file by file and is the same 94 files. `go mod tidy` leaves `go.mod` and `go.sum` as they are.

### Known state

- Nothing else changed: the code is 0.34.1's.
- Do not delete `go.mod` to refresh the dependencies, and do not use `go get -u`: `go.mod` pins the versions this was built and tested with (raylib-go 0.60.0, oto 3.4.0, zentools 0.8.6), and `-u` replaces them all with the newest. `go mod tidy` is the command that brings `go.sum` up to date.

## [0.34.1] - 2026-11-17

The formatting check that CI runs is a step of every release.

### Fixed

- **A release cannot be cut with a Go file gofmt would change.** CI's first step is `gofmt -l .`, and a tree that fails it fails CI before anything is built. 0.27.0 went out with `io.go` unformatted, the last of the fifteen files T-06 listed in August; it was formatted in 0.28.0 and the tree has been clean since. `check_gofmt.sh` is now the one check: a step of `repoman relcore` that runs every time, `make fmt-check`, and CI's own step. It uses the gofmt of the Go the module builds with (`go env GOROOT`), not the first on `PATH`: here that was an older Go's, which can pass a tree the right version rejects. `sh check_gofmt.sh -w` (or `make fmt`) formats. T-06 is closed.

### Known state

- Run here before this release, as CI does: `gofmt -l .` with Go 1.26.5 over the 200 Go files of the tree and of the unpacked archive, both clean; `go vet -tags headless ./...`; the headless build and tests; the twelve cross builds of `make cross` (headless on seven platforms, the GUI without cgo on four, and with cgo on this one); the register check. CI's "Importable as a library" step, like every build, needs zenui v0.2.0 on GitHub.

## [0.34.0] - 2026-11-17

Machines have names, can be renamed, rotated and dragged onto tiles.

### Added

- **A machine takes the name of the first BASIC program it loads**, from tape, a +3 disc or a Next's SD card, unless it has been named by hand. Until then it is called by its model. `ZenZX.FirstProgram` (`program_name.go`) is where the three media meet: the tape's first Program header once the tape has delivered something; on disc, a sector that begins a +3DOS file of type Program, named from the directory entry whose first block it is; on a card, a block that begins such a file, named from the FAT volume. NextZXOS's `autoexec.1st` and `autoexec.bas` are passed over: the system runs them itself when it starts.
- **Renaming.** In the dock, `F2` or a click on a name opens it for typing; `Enter` keeps it, `Escape` does not. A name given by hand is never changed automatically afterwards. An empty name hands the naming back.
- **View menu: Rotate Machines.** Every machine moves to the next place in the layout. In a row, a column or a grid each moves along one tile and the machine in front stays in front; where the front machine has a place of its own (a main tile, or the whole window) the next machine takes it.
- **Dragging from the dock onto a tile.** A press on a picture that moves before it is let go drags the machine; every tile is a drop site and shows a frame while the pointer is over it. The dropped machine goes there and the one that was there takes its place. On the main tile, or on the window when one machine fills it, the dropped machine comes to the front. A press let go where it went down is still a choice, as before.

### Changed

- **A tiled window is at least 336 pixels high below the menu bar's strip.** A single row of tiles at scale 1 is 256 high, less than the View menu that chooses it; the tiles are centred in the window, and keep a machine's proportions while the window is on its way to a new size.
- `nextcard.Volume.FileAt` tells which file of a FAT volume starts at a byte of the image.

### Known state

- Seen under Xvfb with software OpenGL: a 48K loading a tape and its machine becoming "game" in the dock; `F2`, typing and `Enter`; with three 128K machines side by side, one dragged from the dock onto the third tile (the two changed places, the front machine stayed in front) and Rotate Machines moving each along one tile. The names from disc and from a card are covered by tests on a disc image and a card image made for them, and by booting NextZXOS from the real card, which reads one BASIC program of its own (`autoexec.1st`) and names nothing. A program loaded from a card or a +3 disc by hand in the window has not been tried. Not seen on a Mac.
- From tape the name is the tape's first Program header, which is what nearly every tape loads first; a tape whose first program is skipped names the machine after it all the same (T-67).
- In fast tape mode the tape has to be playing (`Alt+P`) for `LOAD ""` to find it, as before; the name comes when the first block is delivered.

## [0.33.0] - 2026-11-17

Two more tiled layouts, with a main tile.

### Added

- **View menu: Stack Left, Main Right and Main Left, Stack Right.** The machine in front has a large tile and the others are stacked beside it: with three machines, two on one side and one, twice their size, on the other. From three machines on. The main tile is as tall as the stack, so with four machines it is three times a small tile's size.
- **The main tile follows the front machine.** A click on a stacked tile, or the dock, brings that machine to the front and into the main tile; the one that was there joins the stack, and the window keeps its size. The dock's flight lands on the main tile.

### Known state

- Seen under Xvfb with software OpenGL on a 1280x1024 screen at zoom 3, with three 128K machines: main right (scale 1, 960x512), a click on a stacked tile, and main left with that machine large. Not seen on a Mac.
- The names say what the layouts are for any number of machines; with three they are the "two on the left, one on the right" and "one on the left, two on the right" that were asked for.

## [0.32.0] - 2026-11-17

Tiled layouts: every machine on the screen at once.

### Added

- **View menu: One Machine, Side by Side, Stacked, Grid.** With more than one machine running, the tiled layouts show them all, each in a cell the size of a machine's whole frame. The machine in front, which has the keyboard and the sound, has a frame round its tile; a click on a tile brings that machine to the front, and the dock's flight lands on the tile. Grid is offered from three machines on.
- **The window takes the layout's shape**, on its way there as it is after a change of zoom, and is moved up or left when it would otherwise run off its monitor.
- **The zoom is for one machine filling the window.** X 1 to X 3 are greyed in a tiled layout, and `Page Up`/`Page Down` say why they do nothing. Tiles are drawn at the largest whole scale, up to the zoom, at which the grid fits the monitor.

### Fixed

- A click that chose an item of the menu bar could also land on what was under the menu in the same frame. With tiles under it that brought another machine to the front.

### Known state

- Seen under Xvfb with software OpenGL on a 1280x1024 screen at zoom 3: three 128K machines side by side (scale 1, 960x256) and in a grid (scale 2, 1280x1024), two 48Ks stacked (scale 2, the window moved to the top to fit), a click on a tile, and the way back to one machine at 960x768. Not seen on a Mac, nor on a screen large enough for tiles at zoom 3.
- In a tile the border is the machine's present border colour; the stripes of a tape loading are drawn only for one machine filling the window.
- The pointer over a tile is not passed to that machine as its mouse, and the layout is not kept between sessions (T-67).

## [0.31.0] - 2026-11-17

The Floppy Disks window, for the +3: the SD Cards window's counterpart, built around what is different about discs.

### Added

- **The Floppy Disks window** (`floppies_gui.go`; Floppy Disk menu, **Manage Disks...**). A disc is read whole into memory when it goes in the drive, and its file gets the changes later, so the disc in memory and the file can differ either way. The window's second line says which: the same, changes here not yet in the file, the file changed on disk since it was read, or both. Its buttons are the ways out: **Write to file now**, **Read file again**, and **Save as new file**, which keeps both. Below are the folder's disc images with size, kind and who has each, and **Put in drive**, **Eject**, **Copy**, **New blank disc** and **Other file...**.
- **It asks before losing a version.** Read file again over unwritten changes, Write or Eject over a file that changed on disk, and Eject of a written blank disc that has no file each take a second press, with what would be lost said under the list.
- **A disc file is in the drive of one machine at a time.** The window does not offer a disc another machine has, Open DSK Image refuses one, and Copy has the machine that holds a disc write its changes to the file first, so the copy has them.

### Changed

- **The 30-second write no longer writes over a file that changed on disk.** The controller remembers the file as it was when read or last written (`FDC765.FileChanged`). If another program has rewritten the file since, and the +3 has changes of its own, the automatic write is not done; it says so once, and Save still writes on the person's say. Before, the disc in memory silently replaced whatever was there.

### Fixed

- **Insert Blank Disk after a DSK.** Reads prefer the parsed DSK to the flat image, and the blank disc only cleared the flat image: after a DSK had been in the drive, the "blank" disc went on reading as that DSK.
- **Save Disk As (F8) of a DSK** wrote the flat image, which a DSK does not use, so the file was not the disc. It writes what the drive reads from.
- Both windows' lists are sized by the height of their rows; they showed fewer rows than intended.

### Known state

- Seen under Xvfb with software OpenGL: the window opened from the menu on a +3 with a disc in its drive, listing that disc, another and a file that is not a disc. The states and the buttons are covered by tests on real files (written, changed outside, both; the two-press questions; Save as new; a blank disc; two machines and Copy), not by a +3 saving from BASIC under the window. Not seen on a Mac.
- A disc dropped on the window or given with `-disk` is not checked against the other machines' drives (T-67).
- One drive, A:, as before.

## [0.30.0] - 2026-11-17

The SD Cards window, and with it a second Next in the same window.

### Added

- **The SD Cards window** (`sdcards_gui.go`; SD Card menu, **Manage Cards...**). It lists the card images in the folder of the Next's files, each with its size, whether a Next boots from it and who has it: free, a slot of this machine, or a slot of another machine. From it: boot (or restart) from another card, put a card in the second slot or take it out, copy a card to a new file with a progress bar, make an empty card of 280 MB or 1 GB, and add an image from another folder. It is made of zenui's `List`, `ButtonBar` and progress bar.
- **A second Next.** A card image is in one slot of one machine at a time. Choosing ZX Spectrum Next from the Machine menu while another machine has the boot card no longer refuses: the SD Cards window opens and asks for a card of this machine's own. Copy the boot card, boot from the copy, and the window has two Nexts. Closing the window leaves the machine as it was.

### Changed

- **Insert Card in Slot 2** refuses a card that is in another machine, and a Next that starts while another has ZenZX's own card leaves its second slot empty and says so.
- The start-up line and the SD Card menu name the card that is actually in slot 1; they named `next-card.img` whatever it was.

### Fixed

- **A correction to 0.28.0's and 0.29.0's notes.** Both said the window had been compared with the earlier build "with the Machine menu open". In those runs the pointer was two pixels short of the top edge and the menu bar never came down, so what was compared was the window without a menu, twice. Done again with the menu open: start-up and the open Machine menu are the same picture in 0.27.0 and now.

### Known state

- Seen under Xvfb with software OpenGL: a Next booted to NextZXOS, a 48K added from the dock and asked to become a Next, the window opening with the boot card shown as machine 1's, the 1 GB copy with its bar, booting from the copy, and both machines at NextZXOS's welcome screen in the dock; and the window opened from the menu on a single Next and closed with Escape. The cards were write-protected throughout (`-sdcard-readonly`), so two Nexts writing to their own cards at once has not been exercised. Not seen on a Mac.
- **Copy** copies the file as it is at that moment. A card that a running machine is writing to can be copied in a half-written state; the window does not stop the machine.
- Escape does not close an open dropdown of the menu bar (it does close the windows, and does not end the program while a menu is open). 0.27.0's note said it closed "the open menu or window"; for a dropdown that was not so then either. T-68.

## [0.29.0] - 2026-11-17

Several machines in one window, and a dock to flip between them.

### Added

- **The machine dock.** Rest the mouse at the bottom edge of the window, or press `Alt+M`, and a dock rises from the bottom the way the menu bar comes down from the top, with a live picture of every running machine and a **New** tile. The picture under the pointer grows. Click one, or choose it with the arrow keys and `Enter`, and it grows out of the dock until it fills the screen, eased in and out with the curve the menu bar slides on; that machine is then in front. `Delete` closes the chosen machine, `Escape` the dock. `machinedeck_gui.go`; the manual's "Several machines".
- **Any number of machines.** One is in front: it has the screen, the sound and the keyboard, and the menu bar acts on it. The others run on behind it, silent. A new machine is the model of the one in front and starts from power-on.
- This is the first use of what 0.28.0 made possible: the window's one display and its one sound device are handed from machine to machine with `SetDisplay` and the audio's `SetDevice`.

### Known state

- Beside a Next, **New** makes a 48K, and the Machine menu refuses a second Next while one is booting from the SD card: two machines cannot share a card image.
- A script given with `-script` drives whichever machine is in front.
- Seen under Xvfb with software OpenGL: the dock opened by the edge and by `Alt+M`, a machine added, typed into and flipped away from and back, three 128K machines in three different states, a machine closed, `Escape` closing the dock and not the program, and a pointer left resting at the edge not reopening it. With one machine and the dock never opened the window is the same picture as 0.28.0's, pixel for pixel. Not seen on a Mac, and the sound passing from one machine to the next has not been heard.
- The dock is ZenZX's own for now. It draws through zenui's renderer and theme, and the place for it as a widget is zenui, with zenplay as its second user.

## [0.28.0] - 2026-11-17

The machine can be imported. The root package is a Go library, `github.com/ha1tch/zenzx`, and the two programs are thin commands over it. The first three of the four stages of `docs/MACHINE_MAP.md` (T-39); the programs behave as they did.

### Changed

- **The root package is `package zenzx`**, not `package main`. `RunGUI(args)` and `RunHeadless(args)` are what the two `main` functions were, each with its own flag set; `cmd/zenzx` and `cmd/zenzx-headless` call them and do nothing else. The build scripts, the Makefile and CI build those two directories. Building by hand is `go build ./cmd/zenzx` and `go build -tags headless ./cmd/zenzx-headless`; `go build .` now only compiles the library.
- **The version is linked into `github.com/ha1tch/zenzx.version`**, where it was `main.version`. The build scripts pass it as before.
- **The core no longer prints.** What the machine has to say goes to a sink set with `SetLogOutput`, and its opt-in traces and script warnings to one set with `SetTraceOutput` (`logging.go`). Both discard until set. The two programs set standard output and standard error, so they print what they printed.
- **One audio engine, with a device.** `AudioManagerOto` existed twice, the real one in the GUI build and a silent stub in the headless one. There is now one `AudioEngine` (`audio_engine.go`) in every build, which plays through an `AudioDevice` when it is given one (`SetDevice`) and is silent, doing no work, when it is not. The GUI program gives it the oto device. oto allows one context in a process, so the devices share it: more than one machine can play.
- **The display is an interface.** `DisplayManager` also existed twice. The core draws through `Display` (`display_core.go`); a machine starts with a display that draws nothing, and the GUI program gives it the window's with `SetDisplay`.

### Added

- **Two machines in one program, tested** (`twomachines_test.go`): a 48K and a 128K machine, with different things typed at different times, are each run alone, then in turns, then at the same time. Each must end with the RAM, registers and picture it ends with alone.
- **`scripts/check_import.sh`** (`make check-import`, and a CI step): a module made on the spot imports the package with `-tags headless,purego`, runs a 48K machine from a ROM it reads itself, reads the picture back, and fails if the library printed anything.
- **`docs/MACHINE_MAP.md`, `docs/machine_clusters.json` and `tools/depmap`**, from zenplay, where they were made for the 0.9.0 tree; measured again before and after this release.

### Fixed

- **Sound can be switched on again after being switched off.** Switching it off closed the audio context and switching it on tried to make a second one, which oto refuses, so sound stayed off for the rest of the session with a message on the terminal. The shared context is suspended and resumed instead. Found by reading the code while splitting it; not heard, since there is no sound card here.

### Known state

- What an embedder can reach is small: `NewZenZX`, the ROM loaders that take bytes, `Reset`, `RunFrame`, `DecodeDisplay`, `SetDisplay` and the audio's `SetDevice`. Choosing a model, the Next's wiring, snapshots from bytes and input are still done by the two programs with unexported names. The exported `Machine` over those is stage 4, and T-39 stays open at ◐ for it.
- Compared with 0.27.0: the headless program prints the same in nine runs (five models, a snapshot, a tape, a script, the Next booting from a card) and writes the same screenshot; the GUI's window is the same picture, pixel for pixel, at start-up, with the Machine menu open and after a key, under Xvfb with software OpenGL.
- Not verified here: sound on a real sound card after the audio change; the two-machine test under the race detector on more than the 2 cores this was run on.
- A snapshot saved by the headless program records the machine's volume settings as the GUI's defaults (0.8, 0.5, 0.5) where the stub recorded 1.0; sound is still recorded as off, since the headless program switches it off.
- The oto code is in two files, `audio_oto.go` (the shared context) and `audio_device_oto.go` (the device), because the edit journal tracks both names and has no way to be told a tracked file was removed on purpose (T-66, which also records that the archive's manifest has to be put back in the repository's order after `relcore`).

## [0.27.0] - 2026-11-16

ZenZX is on zenui, the toolkit it shares with zenimate and zenplay.

### Changed

- **The menus, dialogs and windows are `github.com/ha1tch/zenui` 0.2.0**, and the BDF font reader is zentools' `pkg/bdf`. This tree's own copies are gone: `pkg/zenui`, `pkg/zenuiraylib`, `pkg/zxpalette` and `pkg/bdf`. A program that imported them imports `github.com/ha1tch/zenui`, `zenui/zenuiraylib`, `zenui/zxpalette` and `github.com/ha1tch/zentools/pkg/bdf`. Closes T-38.
- **It was a merge.** What this copy had gained since zenui was extracted went into zenui 0.2.0 first: `MenuBar.SetLabel` and `LabelFor` (the SD Card menu), the Next's colour levels as compared with CSpect, and, as widgets any host can use, the Help and About window (`zenui.TextModal`), the progress bar and its figures (`DrawProgressBar`, `ProgressText`), `WrapText`, `FitTail` and the translucent panel (`ScaleAlpha`). `markdownmodal_gui.go` and `nextsetup_gui.go` use them from there; the first-start dialog for the Next is otherwise as it was.

### Fixed

- **Escape closes the open menu or window and not the program.** It ended the emulator whatever was open, Help included, whose own text says Escape closes it. With nothing open Escape quits as before, and `-noesc` still disables that.

### Removed

- **From the repository's root:** five tape images of commercial games and six quick-save files, which nothing referred to; `zenzx-formatted.dsk` (the Floppy Disk menu makes a blank disc); `build_bsd.sh` and `build_example_bsd.sh`, of which `scripts/retired` has the same files. `.gitignore` now keeps quick saves and screenshots written beside the program out of a commit.
- **Moved to `scripts/retired`:** `_bsd.sh` and `Dockerfile` (T-07), and `release.sh`, `syncver.sh` and `zxspectrum.txt`, the release tooling from before `repoman relcore`. `ztrace_next.sh` is `scripts/ztrace_next.sh`.
- **From `scripts/retired`:** its copies of `build.sh`, `build_linux.sh` and `build_windows.sh`. They were the same files as the live ones in the root, which the README, the manual and CI call; the note there that called them superseded was wrong and is corrected.

### Known state

- `TESTING.md` is generated again; it was last generated for 0.4.65.
- This is the first release cut with `repoman relcore`'s own archive step. Its exclusion of `.git/*` reached one level only, and the first archive carried the repository's git directory; `.repoman.json` now excludes it at every depth, and the examples' build output, and no longer excludes every `.png`, which left the README's pictures and the examples' art out. The archive now holds exactly the tracked files. The first one was not delivered.
- Compared with the build before the change, under Xvfb with software OpenGL: the Machine menu, Help at its top and at its end, About and the Next's first-start dialog are the same picture, pixel for pixel.
- The GUI-tagged tests: 445 pass. They were 458; the 13 that are not here test the Help window and `WrapText` and are zenui's now, with the code. The headless suite and `./pkg/...` pass.
- Not seen: the first-start dialog while it downloads (its bar is `DrawProgressBar` now; the dialog's test of what it draws passes), and the windows on a Mac.
- zenui is not published: `go.sum` has the hash of the 0.2.0 tree delivered with this release.

## [0.26.0] - 2026-11-16

4 MB and DMA+: the Next is an issue 5 board (the KS3) with core 3.03.00.

### Added

- **4 MB of memory** (`nextphys.go`): the machine's memory by its physical address, 22 bits. The MMU still pages 224 pages of 8K, as on every board; the two megabytes above 0x200000 have no page numbers and are reached by DMA+ only, which is how the issue 5 board has them.
- **DMA+ (zxnDDMA)** on port 0x6B (`nextdma.go`), from the guide on the distribution's card (`/docs/zxnDDMA/zxnddma.gde`): the extended address bytes (0xD7, 0xDB), the flags (0xDF: physical addresses, 2D, transparent, fill, Layer 2 X and Y, the hidden screen), row length and rows (0xE3, 0xE7), a stride for each port (0xEB, 0xEF), the transparent colour (0xF3) and the fill value (0xF7). Port 0x0B has none of it and drops those bytes.
- **`-next-issue=5|4|2`** (both builds): the board. 5 is the default; 4 and 2 have 2 MB and drop address bit 21, so higher addresses wrap.

### Changed

- **The core version the Next reports is 3.03.00** (NextREG 0x01 and 0x0E; it was 3.02.03): programs that ask for DMA+ check for it.
- **The DMA as the guide corrects it**, for every program: a length of 0 moves one byte on port 0x6B; a reset (0xC3) keeps the start addresses, the direction, the port types, the mode and the length, and puts back the timings; cycle length 11 is four cycles; WR4 asking for an interrupt control byte with no address stops the decoder until the machine is reset, as on the board.

### Known state

- The guide's nine examples, assembled from their sources with sjasmplus 1.24.1 (built for this, not kept), run from the second card and draw what their texts say. `zxnddma_compare` finds DMA+ and times its five ways of drawing at 7.2, 15.6, 8.1, 2.1 and 2.1 ms; the guide's figures from an issue 5 are 7.2, 15.6, 8.2, 2.1 and 2.1 ms.
- NextZXOS boots and runs the card's programs and ZenZX's examples as before with the new core version (guards G-04, G-06).
- Not compared with a machine or with CSpect 4.5, which does not run here. What is left out is T-64.

## [0.25.0] - 2026-11-16

New empty SD cards.

### Added

- **New Empty Card** in the SD Card menu: a size, 280 MB or 1 GB, then a name in the folder of the Next's files. The card is made empty, formatted FAT32 with the card builder that makes the boot card, and put in the second slot. A name that is already taken is refused.
- **`-next-new-card=PATH`** (both builds): makes an empty 280 MB card and exits; `.img` is added to a name without an extension.

### Known state

- An empty card made this way was put in the second slot of a Next booted from the distribution's card: NextZXOS showed it as drive D, made a folder on it and saved a BASIC program to it, and another FAT reader (pyfatfs) then found both. The file took 576 KB of disk before and 584 KB after.
- The 1 GB size was made and read back by the tests' own reader; it was not put in a running Next.

## [0.24.0] - 2026-11-16

A second SD card, an SD Card menu for the Next, and a `next` folder.

### Added

- **The Next's second SD card slot** (`sdcard2.go`): port 0xE7 bit 1 selects it, as bit 0 does the first. NextZXOS gives a card there drive D. `-sdcard2=PATH` (both builds) puts an image in it; `none` leaves it empty.
- **ZenZX's own card**, `zenzx-card.img` beside the boot files: a 280 MB FAT32 card (`nextcard.NewCard`) that takes about a megabyte of disk. A Next that boots NextZXOS starts with it in the second slot when it is there.
- **The SD Card menu** (GUI, `sdcardmenu_gui.go`): while a Next that boots NextZXOS is running it is where the Floppy Disk menu is for the other machines. It shows the two slots and, for the second, has Insert Card in Slot 2... (a browser for `.img` files), Insert ZenZX's Card (Examples), Remove Card from Slot 2 and Card Info. A card changed while NextZXOS runs is seen after M and Y in its Browser.
- **The `next` folder** (`next/README.md`): the first place the Next's files are looked for after `-next-files` and `NEXT_FILES`, where a download goes when ZenZX is started beside it, and where the SD Card menu's browser opens. `make next-card`, `scripts/get_next_card.sh` and `run_next_divmmc.sh` use it. `thirdparty` is still looked in.

### Changed

- **`-next-examples` and `-next-add`** put their files on ZenZX's own card, making it when needed, and no longer write the card the Next boots from again. In 0.23.0 they copied to `/zenzx` on that card; anything put there stays there.

### Known state

- Seen under NextZXOS from the distribution's card: the second card is drive D at start; put in while the Browser is open it appears after M and Y, and taken out it is gone after the same; each example starts from it (G-06 now runs them that way).
- The SD Card menu was looked at in the GUI under Xvfb: the label, the two slot lines, the card browser. Its actions are covered by a test; clicking each in a window was not done here.
- Not there: a way to change the card in the first slot from the menu, write-protecting each slot separately (`-sdcard-readonly` is for both), and a message in the window when a card is changed (it is printed to the terminal).

## [0.23.0] - 2026-11-16

Three example programs for the Next, and a way to put programs on the card.

### Added

- **Examples for the Next** (`examples/next`): `gallop`, `fuji` and `orbit`, each a `.nex` file that uses several of the Next's features together. `gallop` has Muybridge's horse, as 16-colour sprites whose patterns the DMA streams, crossing a Bierstadt painting on Layer 2, with copper bands and text-mode tilemap captions in the border. `fuji` has Hokusai's Red Fuji as a tilemap over a 320x256 Layer 2 sky that the copper scrolls in four bands, with the palette going from day to dusk. `orbit` has the Moon going behind and in front of the Earth by changing the layer order, in the Next's own interrupt mode with a CTC timer. They are written in Z80N assembly for zenas, their pictures are encoded and the `.nex` files built with zentools' `zx`, and `examples/next/build.sh` builds them on Linux and macOS with those two tools alone. The pictures are from Wikimedia Commons, all public domain; `examples/next/README.md` lists each with its source.
- **`-next-examples`** and **`-next-add=FILE,FILE`** (both builds, `nextadd.go`): copy the examples, which are inside the program, or any files to the folder `/zenzx` of the card the Next boots from, and exit. The rest of the card is kept (`nextcard.AddFiles`).
- A dormant guard, G-06 (`TestNextZXOSRunsTheExamples`): the examples are put on a copy of the card and each is started from NextZXOS.

### Fixed

- **Sprite positions go round at 512**, as jnext shows them: a sprite at X 504 has its right-hand half at the left of the frame, which is how a sprite comes in from the left edge. It used to be drawn only where it was, so it appeared at the left all at once.

### Known state

- Each example shows the same picture in ZenZX and in jnext 1.3.0, started with `.nexload` from the NextZXOS command line; `gallop` was also started from the Browser. They were not run in CSpect or on a Next.
- Found while making them, and worked round in the examples' build: `zx` does not dither to the Next's three bits a channel (zentools' own T-09), so the paintings are dithered when they are prepared; a 320x256 loading screen makes a NEX V1.3 file, which the `.nexload` on the distribution's card refuses, so `fuji` carries its sky as banks; `zx next nex build -bank` takes one file for each bank, so that sky is cut into five with `dd` first.

## [0.22.0] - 2026-11-16

Snapshots started from NextZXOS: the Multiface.

### Added

- **The Next's Multiface** (`nextmultiface.go`, T-52): its ROM, which the firmware already loaded from the card, and its 8K of RAM go over the bottom 16K when a Multiface NMI is taken, and RETN takes them away again. NextREG 0x02 bit 3 asks for the NMI; the Multiface's two ports (0x3F and 0xBF for the +3 kind NextZXOS chooses, the others by NextREG 0x0A) page it out and in while the NMI is served, and on the +3 kind the enable port gives back the paging ports' last values and the border. With NextREG 0xC0 bit 3 the NMI is stackless: the return address goes to NextREG 0xC2/0xC3 and RETN takes it from there. NextZXOS starts a snapshot this way, so `SPECTRUM "file.snx"` and a snapshot chosen in the Browser now run.

### Fixed

- **IM 2 with a table of two bytes** (`im2vector.go`, T-60): the handler's address is read from I*256 plus the whole vector byte, 0xFF from the ULA, as the Z80 does. The CPU core clears bit 0 of the vector first, which only shows with a program that sets just the two bytes that are read and not a table of 257 equal ones. This is on every model, not only the Next. It is put right here until the core is.
- DivMMC's entry points no longer fire on the Multiface ROM's own code while it is paged in.

### Known state

- The palette cycling demo (`/demos/PaletteCycle`) runs from NextBASIC and from the Browser: its text, then each picture with its colours cycling. The card's three other snapshots start too: Pogie to its first screen, The Hollow Earth Hypothesis to its title, OnlyYou6ch to its level meters.
- Neither reference runs the demo, so there is nothing to compare it with: jnext 1.3.0 is back at the welcome screen, CSpect 3.3.1.0 starts the snapshot and stays at a black screen.
- Not there: a key for the Multiface's NMI button in the front ends (the menu it would show draws: it was seen while this was being worked on), the DivMMC NMI of NextREG 0x02 bit 2, the I/O traps of NextREG 0xD8. Not tried: the Multiface kinds other than the +3 (T-61).

## [0.21.0] - 2026-11-16

The Next's own interrupt mode, and the CTC.

### Added

- **Hardware IM 2 mode** (`nextint.go`, T-59): with NextREG 0xC0 bit 0 set an interrupt waits until the CPU takes it, and the vector says which source it was: the top three bits from NextREG 0xC0, then 0 for the line, 3 to 10 for the CTC channels, 11 for the frame. NextREG 0xC4 and 0xC5 enable the sources (0xC4's two are the same as NextREG 0x22's), and 0xC8 and 0xC9 read which have interrupted, a 1 written clearing a bit. The lowest source waiting is taken first.
- **The CTC**: four channels on ports 0x183B, 0x193B, 0x1A3B and 0x1B3B, programmed as the Zilog part is. A timer counts the 28 MHz clock through a prescaler of 16 or 256 down from its time constant; a counter counts the pulses of the channel before it; reading the port gives the count.

### Known state

- Six more of the card's programs were run beside jnext with the same keys, into their games: Santa's Chimney Challenge, Revival Survival, Halls of the Things, the widescreen image demo, the tilemap test and Spectron 2084. All show the same screens in both. That is eleven programs the same as jnext's, and nothing found wrong in this round.
- TX-1696, which turns this mode and a CTC channel on, shows the same screens as before and now reaches each at the same step as jnext; without the CTC it ran ahead.
- Not heard: any sound. Not there: the UARTs, a CTC interrupt in the ordinary mode, and the chain that holds a lower source back while a higher one's handler runs (T-59 stays open for these).

## [0.20.0] - 2026-11-16

4-bit sprites and LoRes, found by running the games beside jnext.

### Added

- **4-bit sprite patterns** (`sprite.go`): attribute 4 bit 7 on an anchor sprite, with N6 in bit 6 choosing which half of the pattern slot; a relative sprite has its anchor's kind and its own N6 in bit 5. A nibble is a pixel, the palette offset is the colour's high four bits, and the low four bits of NextREG 0x4B are the transparent nibble. They were drawn as 8-bit patterns, which is what made TX-1696's logo, menu and ship a scatter of small wrong shapes: that whole screen is sprites.
- **LoRes** (`nextlores.go`): NextREG 0x15 bit 7 puts the 128x96 picture in the ULA's place, a byte a pixel from the two 6144 byte blocks of bank 5, or in Radastan mode (NextREG 0x6A) a nibble a pixel with the palette offset, from either display file. NextREG 0x32 and 0x33 scroll it. ScrollNutter's plasma and bars are LoRes; the ULA's memory was being drawn in their place.

### How it was found

- The programs ZenZX had trouble with were run in jnext and in ZenZX with the same keys, from the NextZXOS command line with `.nexload`, into their games, and jnext's layers were captured one at a time where the two differed. Warhawk, Nextoid, AngryBloaters and The Lords of Midnight are the same as jnext's into the game itself. TX-1696, started from its own folder, differed on every sprite; ScrollNutter differed from the moment its background came on.
- ScrollNutter was then run in CSpect too: CSpect, jnext and ZenZX show the same thing at each stage.

### Known state

- Nothing was found wrong with the DMA or with the order of the layers in these programs.
- TX-1696 turns on the Next's own interrupt mode and a CTC channel, neither of which is emulated (T-59, new). Its first screens and its game are nonetheless the same as jnext's.
- The palette cycling demo, a snapshot started from NextZXOS, runs in neither: jnext is back at the welcome screen after it, ZenZX is at a black screen (T-52).
- The comparisons of games are by eye, at moments that are not the same frame in two emulators.

## [0.19.2] - 2026-11-16

Documents: jnext agrees with CSpect.

### Corrected

- 0.19.1 said that on show512 jnext differs from CSpect. It does not. That run started the program with jnext's `--load`, which puts it on top of a NextZXOS that is already running; started as it was in CSpect and ZenZX, from the NextZXOS command line with `.nexload` after a boot through the firmware, jnext's picture is the same as CSpect's on every pixel.

### Known state

- jnext 1.3.0 against CSpect 3.3.1.0, each booted through the firmware and typed into: the NextZXOS welcome screen and show512 are the same on every pixel. The copper list that waits for horizontal 0 of each line gives the same bars, the full width of the frame, in all three emulators. With the WAIT's horizontal position going from 0 to 47, jnext also draws each line whole, and shows a line's own colour up to position 39 and the line before's from 40; ZenZX changes over at 36, and CSpect is irregular from 34. So jnext meets CSpect's standard wherever the two were compared, and it is the reference with source to read when CSpect's behaviour has to be explained. CSpect stays the standard for the picture.

## [0.19.1] - 2026-11-16

Documents: a second reference emulator.

### Known state

- **jnext runs here as a reference.** jnext 1.3.0 was built without its GUI and runs headless on the same SD card, taking a screenshot after a number of frames. Eight of the card's programs were run in it beside ZenZX. Warhawk, Nextoid, AngryBloaters, The Lords of Midnight, Night-Knight and Spectron 2084 show the same screens in both, by eye. ScrollNutter does not: jnext has its logo and sprites on black, ZenZX has them over a grey screen of noise, which is the LoRes layer that ZenZX does not draw (T-51). On show512 jnext differs from CSpect and ZenZX, which agree with each other: its text has a magenta ground where theirs is black. `docs/next-programs.md` has the table.
- jnext is used as a program that is run, as CSpect is. Nothing of its source is in ZenZX.

## [0.19.0] - 2026-11-16

The Next's DMA.

### Added

- **The zxnDMA** (`nextdma.go`, T-58), on port 0x6B and, in the Z80 DMA's mode that moves one byte more, on port 0x0B. It is programmed as the Z80 DMA is: the seven write registers with their parameter bytes, load, continue, enable and disable, the read sequence and the status byte. It moves blocks between memory and ports in either direction with each address counting up, down or staying. A block with no prescaler goes at once and its CPU cycles (the two ports' cycle lengths for each byte) are charged to the instruction that started it, so a long one runs past the end of the frame. With a prescaler a byte goes every 4 x prescaler T-states of the 3.5 MHz clock while the CPU runs, which is how samples are played.

### Fixed by it

- Warhawk's title and high score table are drawn on a cleared screen; Nextoid's menu is clear of noise; AngryBloaters shows its title and its table one at a time; The Lords of Midnight's screens after the title are drawn right. The README has Warhawk and AngryBloaters among its screenshots now.

### Known state

- Before writing it, what the games send was read from a build that printed it: fills of the screen and its attributes from one byte, copies of 16K blocks (the copy onto itself one byte on, which fills), 256 byte blocks from memory to port 0x5B for sprite patterns, and streams to the NextREG data port. All of it is in the tests.
- Not compared with CSpect: 3.3.1.0 shows a black screen for Warhawk, and 4.5.1.0 does not start under the Mono that is installed. T-58 stays open for that and for the sound of a timed transfer, which was not listened to.
- ScrollNutter still draws wrongly: it uses LoRes (T-51). TX-1696 is still a black screen.

## [0.18.1] - 2026-11-16

Documents: a short README, with the Next in it.

### Changed

- **The README is an introduction**: what ZenZX is, the machines, six screenshots of a Next (the firmware's boot screen, the NextZXOS menu, the Browser, and three of the card's games), how to build and run, and a table of the documents. What it used to hold at length is in new documents: `docs/gui.md` (the menu bar, `machines.json` and `settings.json`, keys, drag and drop), `docs/headless.md` (the debugging workflow, loading binaries and screens) and `docs/development.md` (versioning, releases, continuous integration, the source's layout). The headless flag table, which the manual also had, is the manual's alone.
- **`docs/next-programs.md`** (new) lists the programs on the Next's card that were tried and what each does.
- The manual names the DMA among what a Next lacks and points at the new documents.

### Known state

- Of eight of the card's programs started for the screenshots, Night-Knight and Spectron 2084 draw right and The Lords of Midnight draws its title right. Warhawk, Nextoid, AngryBloaters and ScrollNutter draw wrongly. Those four all send transfers to the Next's DMA, which is not emulated (T-58, new, the first thing to do for the games); ScrollNutter also uses LoRes, which is not drawn (T-51). TX-1696 gave a black screen and was not started from its own folder, which it loads from.

## [0.18.0] - 2026-11-16

Joysticks and the mouse, gone over.

### Fixed

- **The Sinclair joysticks did nothing in the GUI.** The joystick's keys were pressed in the keyboard matrix and the keyboard handler, which runs after it, cleared the matrix every frame. That is every Sinclair mode, the +2, +2A and +3's own two ports included, which are what those models get by default. A joystick's keys are now kept apart from the host keyboard's and joined when the keyboard port is read (`joyports.go`), so neither releases the other's.
- **The Kempston mouse's Y counter ran the wrong way**: it rose as the mouse moved down the screen. It rises as the mouse moves up, as the Next's ports.txt says and as CSpect does.
- `-mouse amx`, there since 0.4.17, was missing from the flag's help and from the manual.

### Added

- **A Next's joystick ports are what the machine chooses** (`-joystick auto`, NextREG 0x05): Kempston 1 or 2, an MD pad on either port, Sinclair on either set of keys, or Cursor, for each port separately. NextZXOS sets them at start. A Next's Kempston port has a second fire button in bit 5 and an MD pad has A and START in bits 6 and 7. Before, a Next had no joystick unless `-joystick` named one.
- **A Next has its mouse** (`-mouse auto`): a Kempston mouse with the wheel in bits 7-4 of port 0xFADF, the three buttons as CSpect returns them (7 with none pressed), and NextREG 0x0A bit 3 to swap left and right. `-mouse amx` is refused on a Next, which has no such interface.
- **The Cursor joystick** (`-joystick cursor`): keys 5 6 7 8 0 (T-13).
- The gamepad's right and left face buttons and its right middle button, for the second fire button, A and START where the machine reads them.

### Known state

- The AMX mouse was already there (0.4.17, T-14): interrupts through IM 2 as AMX Art's own driver takes them. A Next does not have one.
- Checked against CSpect from NextBASIC: the mouse's three ports with the pointer moved and each button held. The buttons and the direction of both counters agree. How far the counters move for a given movement of the host's pointer does not (T-57).
- None of this has been tried with a real mouse, or with a gamepad in any mode but Kempston on a 48K. T-57 (new) lists what has not been tried and what a Next has that is not modelled: user defined keys, the ports' I/O mode, the extra buttons of a six button pad, the mouse's sensitivity.

## [0.17.0] - 2026-11-16

The Next's line interrupt, and a frame of 311 lines.

### Added

- **The line interrupt** (`nextlineint.go`, T-54): NextREG 0x22 bit 1 with a line in 0x22 bit 0 and 0x23 raises a second interrupt in the frame, on the line before the one asked for as the beam leaves the pixel area, for as long as the frame interrupt lasts. The line is counted as NextREG 0x1E/0x1F counts it, NextREG 0x64 included. Setting the line again further down the frame, as a handler does to split the screen more than once, gives another interrupt in the same frame. Bit 2 of NextREG 0x22 turns the frame interrupt off, and bit 7 reads back while the ULA asserts it.

### Fixed

- **A Next's frame is 311 lines of 228 T-states** (70908), where it was the 48K's 69888 with 228 T-state lines: 306 lines. A copper WAIT or a line interrupt for lines 306 to 310, the last five of the top border, was never answered, and the top border's lines were numbered five too low. The 128K machines still have the short frame (T-55, new).

### Known state

- Checked against CSpect 3.3.1.0 by counting interrupts from NextBASIC during a loop: with the line interrupt on the count doubles in both (CSpect 94 to 191, ZenZX 89 to 181), and with the frame interrupt off as well it is back to the single count in both (93 and 89). The loop takes 5% fewer frames here than in CSpect; the cause is not known (T-56, new).
- The copper list and show512 are still the same as CSpect's pictures on every pixel with the longer frame.
- Not modelled: the Next's own interrupt mode with its vectors, enables and status (NextREG 0xC0 to 0xCF).

## [0.16.1] - 2026-11-16

Copper bars are the full width of the frame, as in CSpect.

### Changed

- **What changes part of the way down the frame changes by whole lines.** CSpect is the reference for a Next's picture, and it draws each line whole, from the state near the end of the line's right border. ZenZX 0.15.0 changed at the pixel the beam was at, and the copper's horizontal 0 is the left edge of the pixel area, so a list that waits for horizontal 0 of each line left the 32 pixels of left border, and one pixel more, in the colour of the line before: a step at the start of every bar. Now a change made on a line before the beam leaves its right border shows on all of that line, and a later one from the next line. The copper itself still runs to a quarter of a pixel.

### Known state

- The copper list of 0.15.0's comparison (WAIT line,0 on each of 192 lines) is now the same as CSpect's picture on every pixel, and show512 still is.
- A second list with the WAIT's horizontal position going from 0 to 47 is the same as CSpect for positions 0 to 33. From 34 on CSpect alternates between a line's own colour and the line before's in a pattern that does not depend on the position; ZenZX shows the line's own colour for 34 and 35 and the line before's from 36. 33 of the 192 lines differ.

## [0.16.0] - 2026-11-16

The Next's CPU runs at the speed it is asked for.

### Added

- **NextREG 0x07 changes the CPU's speed**: 3.5, 7, 14 or 28 MHz (`nextspeed.go`, T-53). It was stored and nothing more. The frame, the lines, the copper, the sound and the tape stay in 3.5 MHz T-states; an instruction takes a half, a quarter or an eighth of them. The register reads the speed back in bits 5-4 as well as bits 1-0, and a reset puts it back to 3.5 MHz.

### Changed

- **NextZXOS is as quick as on the machine**, since it turns the speed up for its own work: the firmware hands over after about 450 frames where it was 2250, and the main menu is there after about 760. Scripts that wait a number of frames for NextZXOS wait longer than they need to; none waits too little.
- While the speed is turned up the emulator runs up to eight times the instructions in a frame. Here that is about 2.5 ms a frame at 28 MHz, and the GUI holds 50 frames a second.

### Known state

- show512 is now the same as CSpect's picture on every pixel, all 512 colours: at 28 MHz the demo writes its second palette in the gap between the halves of its picture, as it was written to.
- Memory contention is charged at any speed and divided with the rest; the machine has it only at 3.5 MHz.

## [0.15.0] - 2026-11-16

The copper, and a frame that can change part of the way down.

### Added

- **The copper** (`nextcopper.go`): NextREG 0x60 and 0x63 load its program, 0x61 and 0x62 hold the write address and the start control (stop, start from the top, start from where it was, start and go back to the top at the beam's (0,0)), and 0x64 moves the line count, for NextREG 0x1E/0x1F as well. WAIT and MOVE follow the beam at the copper's own 28 MHz, so a MOVE is half a pixel. A reset stops it and keeps its program.
- **The frame is drawn in pieces** (`nextraster.go`). Just before the copper or the CPU changes something the picture depends on, the part of the frame the beam has passed is composed from the state as it still is, to the pixel. What the front ends show is those pieces and, for the rest of the frame, the state at that moment. A palette rewritten half way down the screen now shows both palettes; a sprite moved after the beam has drawn it shows twice.
- **The border is striped again on a Next** when a program or a tape loader changes its colour during the frame: the change is one more thing the frame is drawn up to.

### Changed

- A frame in which nothing changes is composed once, when it is shown, as before. A frame that does change is composed once in all, in pieces; in the headless build that is 3 to 7 ms of work for each such frame that was not done before, shown or not. The lean frame used while a tape loads in turbo keeps no picture.

### Known state

- Compared with CSpect 3.3.1.0 on a copper list typed in NextBASIC, 192 lines each with its own paper colour: the same picture except the left border and first pixel of each line. CSpect changes whole lines; here the change is where the copper's horizontal 0 is, the left edge of the pixel area, as the Next's documentation has it.
- show512 differs from CSpect on twelve lines now, where it was the whole top half: the demo asks for 28 MHz to write its second palette in the gap between the halves, and the CPU runs at 3.5 MHz whatever NextREG 0x07 holds (T-53, new).
- The line interrupt of NextREG 0x22 and 0x23 is not raised (T-54, new). A write by the CPU is placed at the start of its instruction, up to 40 pixels early.

## [0.14.1] - 2026-11-16

Colours compared with CSpect, and two faults found by it.

### Fixed

- **NextREG 0x44 can be read back.** It returns the second byte of the pair, the lowest bit of the entry's blue. NextZXOS reads its colours through NextREG 0x41 and 0x44 and writes them again through 0x44; the read gave 0, so every colour lost that bit and white came out as the warm grey 0.14.0 described as what the registers hold. The palette NextZXOS ends up with is now the starting one: white 5,5,5 of 7, bright white 7,7,7.
- **Three bits of colour become eight by repeating them** (0, 36, 73, 109, 146, 182, 219, 255), as CSpect shows them; `v*255/7` rounded down gave 72, 145 and 218 for three of the eight levels.

### Changed

- **A Next is always drawn by the frame compositor**, in both builds, with or without NextZXOS and whether or not a layer is on. Its colours are its palettes' (white is #B6B6B6, where the classic machines' drawing has #C8C8C8), so the picture no longer changes colour when a layer comes on. A headless screenshot of a Next is always the 320x256 frame (640x256 in Timex hi-res or with a double resolution layer).

### Known state

- Compared with CSpect 3.3.1.0 run under Mono with the same ROMs and distribution: the NextZXOS welcome screen has the same seven colours, and the card's show512 demo is identical pixel for pixel except the top half of its colour grid. The demo rewrites the Layer 2 palette part of the way down the screen to show 512 colours at once; ZenZX composes the frame once, at its end, and shows the second half's colours in both halves (T-51).
- On a Next the GUI no longer draws the border stripes of a tape loading: the frame's border is one colour (T-51).

## [0.14.0] - 2026-11-16

Sprites show, and palette changes show. Programs load their sprites through three ports that were not there, and the classic picture ignored the Next's ULA palette.

### Added

- **The sprite ports** (`spriteports.go`): 0x303B chooses the sprite and the pattern address, 0x57 takes a sprite's four or five attribute bytes and moves on to the next sprite, 0x5B takes pattern data. Until now sprites could only be set up through the NextREG mirrors, and patterns not at all outside the tests, so no program's sprites appeared. Also NextREG 0x75-0x79 (attributes with the sprite number going up after each write) and lockstep (NextREG 0x09 bit 4).
- **ULANext** (NextREG 0x42 and 0x43 bit 0): the attribute byte split into ink and paper by a mask, inks from palette entry 0 and papers and the border from 128.
- **`-nextreg-log=LIST`** (both builds): prints every write to the listed NextREG registers to stderr, hex numbers separated by commas, or `all`. Off by default.
- `-next-dump` prints palette entries with all nine bits, as three hex digits.

### Changed

- **The classic picture goes through the Next's ULA palette** whenever that palette is not at its starting values, or ULANext is on: the frame compositor then draws the picture, border included, as it does when a layer is on. NextZXOS sets the ULA palette itself, so under NextZXOS the picture is now always the 320x256 frame, in both builds, and `LAYER PALETTE` and other palette changes show at once.
- **Under NextZXOS white is a warm grey**, RGB 5,5,4 of 7, and bright white 7,7,6. NextZXOS writes its colours through NextREG 0x44 with the blue's lowest bit 0; the fixed Spectrum colours used before had it 1. This is what the registers hold and has not been compared with a real machine (T-51).

### Fixed

- **In the GUI the frame's border was always black**: it was given the border colour of the start of the frame from the display manager, which nothing sets; it now takes the machine's.

### Known state

- Run from the card in the headless build: `spriteTest.bas` (64 sprites from `dksprite.spr`) and `spriteFeatures.bas` (a composite sprite, a sprite in the border); a three line palette program with `LAYER PALETTE`. In the GUI build: `spriteTest.bas`, at 50 frames a second under software OpenGL.
- A snapshot started from NextBASIC (`SPECTRUM "file.snx"`) ends at address 0 with a black screen, which is how the card's palette cycling demo starts (T-52).
- 4-bit sprite patterns, sprite collision and reversed sprite priority are not modelled (T-51).

## [0.13.0] - 2026-11-16

The Next's picture is drawn whole. One compositor draws the 320x256 frame, border included, for both builds; the firmware's loading screen, which showed only its left half, is the first thing it puts right.

### Added

- **The Next's frame compositor** (`nextframe.go`, `ComposeNextFrame`). A Next's display is 320x256, with the classic picture 32 pixels in and 32 down. The compositor draws all of it: Layer 2 in its three modes (256x192 on the classic picture, 320x256 and 640x256 over the whole frame) with its clip window and its scroll registers (NextREG 0x16, 0x17, 0x71); the sprites, placed in the frame's coordinates, with their clip window (NextREG 0x19), "sprites over border" and the clipping of it (NextREG 0x15 bits 1 and 5); the tilemap over the whole frame in 40 and 80 columns; the ULA with its Timex modes, its clip window (NextREG 0x1A) and the border, in the Next's ULA palette; the layer order of NextREG 0x15; the global transparency colour for Layer 2 and the ULA; and the fallback colour where nothing is opaque. The frame is 640 pixels across when a layer with double horizontal resolution is on.
- **NextREG 0x19 and 0x1A**, the sprites' and the ULA's clip windows, and NextREG 0x1C in full: every bit restarts its window's sequence, and a read gives the four write positions.
- `nextframe_test.go`: where each layer sits, clip windows, scrolling, the six layer orders, transparency, the fallback colour; and a benchmark (3.6 ms a frame at 320 across, 6 to 8 ms at 640, on the sandbox).

### Changed

- **Both builds show the frame whenever a Next has Layer 2, the sprites or the tilemap on.** The GUI shows it as one texture over the whole picture area, in place of its cell drawing, its border, and the earlier drawing of Layer 2 and the sprites a pixel at a time on the GPU; with the border hidden it shows the classic picture's part. The firmware's loading screen went from about 13 frames a second to 50 under software OpenGL. A headless screenshot of a Next with a layer on is the frame: 320x256 or 640x256, where it was 256x192 or 512x192 with the layers cut to the classic picture.
- **Sprites are placed as on the hardware**: their coordinates are the frame's, so (32,32) is the classic picture's corner. They were drawn 32 pixels up and to the left of that.
- **The classic picture is 32 pixels down in the GUI's window, on every machine**; it was 28. The window's 256 lines were split 28 above and 36 below; they are now 32 and 32, which is where a Next has the picture in its frame, so nothing moves when a Next turns a layer on.

### Fixed

- **The firmware's loading screen showed only its left half** (T-48), in both builds. It is Layer 2 at 320x256. In that mode the clip window counts X in units of two pixels, so the firmware's 0 to 159 is the whole width and was taken as the left 160 pixels; and the picture starts at the frame's corner, in the border, where it was drawn from the classic picture's corner and cut to 256x192.
- **Layer 2 did not scroll**: NextREG 0x16, 0x17 and 0x71 were stored and not used.
- **A layer under the ULA never showed in the GUI**, which drew only the layers above it; and with the border hidden Layer 2 and the sprites were displaced.

### Known state

- Run from the card in the headless build and looked at: the firmware's loading screen, Daybreak (Layer 2), ScrollNutter (Layer 2 scrolling), show512 (Layer 2 with a palette), and the tilemap demo, which now fills the frame. In the GUI build: the loading screen, and the same compositor through `TestGLNextPicture`.
- The frame is drawn once, from the state at the end of each frame, so what a program changes part of the way down the screen shows its last value everywhere; LoRes, the blending layer orders, the ULA's scrolling and the Layer 2 priority bit are not drawn (T-51).
- The drawing code the compositor replaced is still in the tree, unused by the front ends, for one release (T-50).

## [0.12.0] - 2026-11-16

The Next sets itself up. Started for the first time, it offers to download its SD card and ROMs, builds and verifies the card, and boots NextZXOS; from then on it finds the files and starts without asking.

### Added

- **The Next gets its boot files by itself, once.** Started without them (`-model=next`, or ZX Spectrum Next in the Machine menu), the GUI shows a dialog that explains what is needed, where it will be kept and where it comes from, with both addresses editable, and downloads nothing until it is confirmed. A progress bar follows the download and the building of the card; the downloads are checked against their SHA-256 and the finished files verified before the Next starts from its boot ROM. The files go to `zenzx/next` in the user's configuration folder and are found there from then on. `zenzx-headless -next-setup` does the same without a window. `-next-files=DIR` names another folder, `-next-classic` keeps the +3 ROMs.
- **`pkg/nextcard`**: the download, a FAT32 reader and builder, and the verification, in Go, so that preparing the card needs neither Python nor pyfatfs. The card it builds has the 4K clusters, `timing=0`, short names made again from the long ones, and a free space record written from the FAT.
- **The Machine menu switches to and from a Next with its boot chain** (`nextchain.go`): choosing the Next attaches boot ROM, DivMMC and card and starts from the boot ROM; choosing another model detaches them.
- **`-next-files=DIR`**, **`-next-classic`** (both builds) and **`-next-setup`**, **`-next-distribution=URL`**, **`-next-bootrom-url=URL`** (headless): where the boot files are, a Next without them, and the download without a window.
- **The files are looked for beside the program too** (`thirdparty/` next to the binary), after `-next-files`, `NEXT_FILES` and `./thirdparty` and before the per-user folder, so a start from a desktop or another folder finds what `make next-card` made.

### Changed

- **The first-start window is drawn as the Help and About windows are**: the selected theme's backdrop and panel, slightly see-through over the running machine, the same text size, a close box, and a body that scrolls (wheel, arrow keys, Page Up and Down, scrollbar) when the window is too small for it. The address fields, the progress bar and the buttons stay fixed below the body. The address fields take typing, Backspace, Tab and a paste (Ctrl+V, Cmd+V), and show the end of a long address.
- **No window when the files are there and usable.** At every start the three files are checked (`nextcard.Usable`): both ROMs 8K, the card a FAT32 volume the firmware accepts with `TBBLUE.FW` on it. Usable files start the Next at once. Files that are there and are not usable are passed over, and the window then says which folder and why.
- **`run_next_divmmc.sh` no longer logs by default.** It passed `-divmmc-debug` on every start, which writes a line to the terminal for each byte exchanged with the SD card and slowed the Next down a great deal. `NEXT_DEBUG=1 sh run_next_divmmc.sh` (or `-divmmc-debug` on either binary) brings the logging back.
- **The audio path's warnings are off unless `ZENZX_AUDIO_DEBUG` is set**: speaker history truncated, CPU cycle counter going backwards or jumping. The Next resets its CPU when the firmware hands over, which printed there while the audio lock was held.

### Known state

- Every DivMMC, SD card and NextREG message in the emulation is behind `-divmmc-debug`, and the FDC's behind `-debugfdc`; nothing else prints from the machine's inner loops. Without logging the headless build runs the whole boot to the main menu, 3,010 frames, in about 1.5 s.
- What is slow in the GUI on a Next is drawing, not logging: Layer 2 and the sprites are drawn a pixel at a time on the GPU, so the firmware's loading screen runs well below 50 frames a second under software OpenGL (T-48).

## [0.11.0] - 2026-11-16

One ZenZX again. Two lines had grown apart from 0.9.0: 0.9.1 and 0.9.2 with the Next boot work, and 0.10.0 with `.szx` loading, the lazy Next page store and AY gating. This release is their merge; everything in the 0.10.0, 0.9.2 and 0.9.1 entries below is in it.

### Added

- **DivMMC and SD card emulation for the Next boot chain (T-36, in progress).** `divmmc.go` models the DivMMC interface (port 0xE3 control, automap entry and exit, CONMEM, MAPRAM, 8K ROM and RAM pages); automap is gated on NextREG 0x0A bit 4 and is off at power-on, as on the hardware. `sdcard.go` models an SD card over SPI (ports 0xE7 chip select and 0xEB data) from a raw image: CMD0, CMD8, CMD9, CMD12, CMD17, CMD18, ACMD41, CMD55 and CMD58, with CRC-16 on data blocks. `pkg/nextdisk` reads named files out of a FAT16 or FAT32 image through blipper's `fatfs`.
- **Boot ROM overlay.** `-bootrom` maps an 8K first-stage boot ROM (`nextboot.rom`) over the bottom of memory until the firmware turns it off through NextREG 0x03.
- **New flags** in both binaries: `-bootrom`, `-divmmc-rom`, `-sdcard` and `-divmmc-debug`. `-sdcard` needs `-divmmc-rom`. `run_next_divmmc.sh` starts the whole chain from `thirdparty/` (`nextboot.rom`, `enNxtmmc.rom`, `next-card.img`; `NEXT_FILES` names another folder); `ztrace_next.sh` runs the trace harness over the same files.
- NextREG power-on values for 0x01 (core version 3.02), 0x0A, 0x0E, 0x0F and 0x10, taken from jnext's VHDL-cited defaults.
- **Config mode: the firmware can now load the machine's ROMs (`nextconfig.go`).** A Next with a boot ROM powers on in config mode, where NextREG 0x04 maps a 16K SRAM bank at 0x0000-0x3FFF: the four ROM banks, the DivMMC ROM and RAM, the Multiface and alternate ROM banks (stored, not yet used) and every RAM bank. NextREG 0x03 chooses the machine and leaves config mode (111 enters it again; the machine type is accepted only in config mode). NextREG 0x02 resets: bit 0 restarts the CPU and the paging and keeps memory, so the machine starts from the ROM the firmware loaded; bit 1 also brings the boot ROM and config mode back.
- **NextREG 0x8E** (`nextreg8e.go`): the paging ports 0x7FFD, 0x1FFD and 0xDFFD in one register, effective at once. NextZXOS changes ROM through it in its inter-ROM call.
- **NextREG 0x1E and 0x1F** read the line the display is drawing (`nextvideoline.go`); the firmware paces its screens with it.
- **NextREG 0x50-0x57 read back the live mapping**, including what ports 0x7FFD and 0xDFFD and NextREG 0x8E did to slots 6 and 7. NextZXOS saves and restores a slot by reading it.
- **The DivMMC's programmable entry points** (`divmmc_entries.go`): NextREG 0xB8-0xBB choose which opcode fetches map the interface in, whether only with ROM 3 at 0x0000, and whether at once or after the opcode; 0x1FF8-0x1FFF unmaps after its opcode. The acknowledge cycle of an interrupt is no longer taken for a fetch at 0x0038. NextREG 0x09 bit 3 clears MAPRAM, and port 0xE3 reads back on the Next.
- **The alternate ROM and ROM lock, NextREG 0x8C** (`nextaltrom.go`): two more ROM images in SRAM banks 6 and 7, written through the ROM's addresses and then run in its place; the lock bits hold a ROM whatever the paging ports say; a soft reset takes bits 3-0 into bits 7-4. NextREG 0x02 reads back the kind of the last reset.
- **`TestNextZXOSBoots`** (`next_boot_test.go`), the boot chain against the real firmware, and unit tests for config mode, the paging register, the entry points, the alternate ROM and the screen cache that need no third-party files.
- **The SD card can be written** (`sdcard_write.go`): CMD24, CMD25 and CMD13, with CMD16 and ACMD23 accepted. Both front ends open the image for writing, so the firmware and NextZXOS change it as they do a real card; `-sdcard-readonly` write-protects it, and an image that cannot be opened for writing is write-protected by itself. A program saved from NextBASIC is on the image afterwards (T-43, closed).
- **The tilemap** (`nexttilemap.go`) and **the Timex screen modes** (`nexttimex.go`), in the headless build's picture: the tilemap in 40 and 80 columns with text mode, clip window, scrolling and its combination with the ULA, and screen 1, hi-colour and hi-res through port 0xFF or NextREG 0x69. In 80 column and hi-res modes the picture, and so a screenshot, is 512x192. NextBASIC's editor displays in 64 and 85 columns and the card's tilemap demo runs. Both front ends take this picture from one function (`nextsoftula.go`): the GUI, whose standard picture is drawn on the GPU cell by cell, shows it as a texture whenever a Next is in a Timex mode or has the tilemap on.
- **GL tests** (`gl_gui_test.go`, `TestGLNextPicture`): they open a window and read back what was drawn, for the Layer 2 palette textures, a Layer 2 picture in bank 8, the standard screen, Timex hi-res and the tilemap. They run when `ZENZX_GL_TESTS` is set; a virtual display with software OpenGL is enough (dormant guards G-03 and G-05).
- **`-next-dump`** (headless) prints the Next's registers, memory mapping, DivMMC state and the start of each palette at the end of a run.
- **`scripts/next_card.py`** makes the SD card from the official emulator distribution (`sn-emulator-26.11.zip`): it formats the card again as a valid FAT32 volume with 4K clusters, copies every file, and sets `timing=0` in `config.ini` so the firmware does not stop at its video-mode test. It also writes out the distribution's `enNxtmmc.rom`. Needs `pip install pyfatfs`.
- **`make next-card`** (`scripts/get_next_card.sh`) downloads the distribution, checks its SHA-256 and runs `scripts/next_card.py`; `make run-next` starts the machine; `make next-card-repair` corrects an existing card in place. `thirdparty/` is ignored by git.
- **`TestNextZXOSSavesToCard`** (next_save_test.go, with guard G-04): boots NextZXOS, saves a program from NextBASIC and reads the directory entry and the file back from the card image.

### Changed

- **Go 1.26.5 or later is now required**: `pkg/nextdisk` depends on blipper v0.9.25, which requires it. `golang.org/x/sys` moves to v0.47.0 with it.
- **`manifest.sh`** writes and checks `MANIFEST.sha256` (every tracked file, sha256, sorted). The manifests of 0.9.0 to 0.10.0 had been kept by hand and were stale; CI now asks for Go 1.26.
- **Register IDs.** Both lines had used T-35 and T-36. The 0.9.x numbers stand; the 0.10.0 items T-35, T-36 and T-37 are now T-38, T-39 and T-40 (`docs/TRACKING.md` carries the note).

### Fixed

- **Next: the renderer's screen cache no longer overwrites RAM.** When the displayed bank changed (port 0x7FFD bit 3), the cache was copied back into the bank, as on the classic models where the cache is the displayed bank. On the Next writes go to RAM first, so this overwrote bank 7 with bank 5's picture. The cache now follows RAM on the Next, and only writes to the displayed bank reach it.
- **Next: Layer 2 is drawn only when it is on.** It was composited over the ULA picture on every Next, from a reading in T-29 that no enable bit was documented. The Next's `ports.txt` gives it: port 0x123B bit 1, alias NextREG 0x69 bit 7, off after a reset. A program that drew Layer 2 without turning it on, which the hardware would not show, is no longer shown.
- **Next: NextREG 0x12 and 0x13 are 16K bank numbers** with reset values 8 and 11, as the Next's `registers.txt` gives them; they were read as 8K page numbers with reset value 0 (T-42).
- T-41 closed: the boot chain has a repeatable check (see `docs/RESOLVED.md`).

- **A script's keys reach the machine in the GUI** (T-45). The GUI copies the host keyboard into the key matrix every frame, after the script had put its keys there, so `key`, `type` and `press` did nothing in the GUI build on any model. While a script has keys down the host keyboard is now left out (`Scheduler.OwnsKeyboard`).
- The start-up line for `-model=next` no longer says there is no NextZXOS boot chain.
- **The card's free space record** (T-49). `scripts/next_card.py` left the FSInfo sector as the formatting library wrote it for the empty volume, so NextZXOS reported the whole card as free (1022M on a card with 902M free) and was told the first free cluster was 2. The script now writes both values from the finished FAT.
- **`run_next_divmmc.sh` rebuilds a stale `./zenzx`.** It built the binary only when there was none, so a binary from an earlier version, without card writes, kept being used. Both front ends now say at start-up whether the card is write-protected, and warn when the image could not be opened for writing.
- **Next: NextREG 0x15 resets to 0x00**, the layer order S L U, as `registers.txt` gives it; the table held 0x08 (S U L), which kept Layer 2 under the ULA until a program wrote the register (T-47).
- **The GUI-tagged tests run and pass** (T-46). They had only ever been compiled. One started a real browser through `rl.OpenURL` and kept `go test` from ending; three expected the 640x256 Layer 2 mode to count with Layer 2 off; one read the machine menu wrongly. `go test .` without the `headless` tag now passes on a machine with a display.

### Known state

- **NextZXOS boots** from the 26.11 card made by `scripts/next_card.py`: the boot ROM loads TBBLUE.FW, the firmware loads the ROMs into SRAM, chooses the machine and resets into it, and NextZXOS starts from the card and shows its welcome screen, its main menu (v2.10, 1792K) and the Browser listing the card. Checked in the headless build; the GUI build has not been run with it. `TestNextZXOSBoots` repeats the boot against the real files (dormant guard G-04, `ZENZX_NEXT_FILES`).
- The same in the GUI build, run on a virtual display with software OpenGL: the welcome screen, the main menu, NextBASIC's editor in 64 columns and the card's tilemap demo.
- Not there yet: the Multiface and the NMI buttons are not modelled.
- With the boot ROM and no card the firmware reports "Error initializing SD card!", and with an empty card "Error opening TBBLUE.FW file", as it should.

## [0.10.0] - 2026-11-12

### Added

- **`.szx` snapshots load.** `-snapshot`, the `snapshot` script verb and dropping a file on the window now accept a `.szx`. Before, an `.szx` was taken for a `.z80` and failed with `decompressed RAM is 11632 bytes, want 49152`. `DetectSnapshotFormat` knows the `.szx` extension and the `ZXST` magic, and loading goes through `zentools/pkg/szx`. Saving to `.szx` is not supported and says so; without that case in `SaveSnapshotFormat`, a name ending `.szx` would have called the function again, for ever, once detection returned `szx`. `-format` lists `szx` (load only).

### Changed

- **The Next page store is allocated on its first write instead of inline in every `SpectrumMemory`.** `nextExtraRAM` (208 pages of 8 KiB) made every machine, a plain 48K included, carry about 1.7 MB; it is now a pointer allocated by `nextPageWrite`, and reading an unwritten page still returns 0. `SpectrumMemory` drops from 1,908,792 to 204,864 bytes, guarded by a size test. No behaviour change.

- **The zentools requirement moves from v0.6.0 to v0.8.6**, which provides `pkg/szx`. The in-tree `pkg/bdf` and the rest of `go.mod` are unchanged. The headless suite, the `./pkg/...` suite and a cgo-free windows type-check of every GUI file and test pass with it.

### Fixed

- **The AY-3-8912 ports no longer answer on a 48K (T-17).** 0xFFFD (register select, data read) and 0xBFFD (data write) were decoded on every model. They are now gated by a new `hasAY()`, true for the 128K family and Next. On a 48K a write is ignored and a read of 0xFFFD falls through to the floating bus, like any other unattached port. The TS2068's own AY ports are unaffected. Closes T-17.

- A personal name removed from comments in `display.go`, `display_constants.go`, `layer2.go` and `layer2_viewport_test.go`, and from `docs/TRACKING.md`, which the release gate's forbidden-string scan was already failing on.
## [0.9.2] - 2026-09-18

### Fixed

- **T-35: `-model=next` booted to a blank screen despite correct ROM/CPU behaviour.** Root-caused by direct comparison against a working `-model=plus3` boot: CPU execution and raw memory content were confirmed byte-for-byte identical between the two, isolating the bug to rendering rather than execution. `writeNext` (the memory-write path used whenever `isNext=true`) wrote screen data correctly into the raw RAM array but never mirrored it into `zx.screen.bitmap`/`.attributes`, the separate cached buffer the video renderer actually reads from -- a mirror step the classic (non-Next) write path has always done for bank 5. Fixed by adding the same mirror to `writeNext`, scoped to bank 5 (page 10) to match the classic path's own address range exactly. `-model=next` now renders a genuine, correct boot screen. This also resolves Wave 3 (`ti0.r0`)'s placeholder scope in full -- auditing Z80N wiring as a real machine mode and confirming (by finding and fixing it) the one gap that existed beyond opcode semantics.

## [0.9.1] - 2026-09-18

### Added

- **`next` is now a selectable machine model** (`-model=next` in both the headless and GUI binaries, plus the GUI's live model-switch menu and a new "Specnext Ltd" section in `machines.json`). Selecting it enables the Z80N CPU and the Next extended MMU together. This is a hardware-level milestone, not a boot-compatible Next yet: booting a classic ROM under `-model=next` still produces a blank screen (root cause not yet found -- classic-ROM boot has a much larger failure surface than the Next hardware model itself and was deliberately not chased this release, see docs/NEXT_BOOT_REFERENCE.md). What *is* now confirmed, end to end through the real CLI binary rather than only at the unit-test level, is that the underlying Next hardware model works correctly when driven directly by a Z80N program: NEXTREG dispatch, the 8-slot MMU (paging a fresh Next-extra-RAM page in via a live NEXTREG write), the Layer 2 framebuffer, the palette system (including the NR 0x43 target-select register, whose ULA-vs-Layer2 default is easy to miss), and the ULA/Layer2/sprite compositor all produced a correct, verified pixel through `DecodeDisplay()` and the final PNG.

- **docs/NEXT_BOOT_REFERENCE.md**, a reference doc on the real ZX Spectrum Next boot sequence (the three-stage boot-ROM to firmware to NextZXOS handoff, with the exact NextREG values at each transition) and where Next firmware is legally sourced from. Notably: real hardware's classic-compatible boot presents itself as NextREG machine-type "+3" (`0xB3`), not "128K" -- a likely lead for the still-open blank-screen issue above, since the current `next` model case loads the 128K ROM set.

### Fixed

- **T-33: NEXTREG-opcode writes bypassing the port-0x243B select latch.** Closed -- `zen80 v0.5.7` is confirmed published and fetchable as a real, hashed module dependency (no `replace` directive), and the full test suite (`./pkg/...` and the headless build, including the two dedicated regression tests) re-runs clean against it.
- **T-34: NextREG 0x00 (machine ID) default was 0x00; real hardware/VHDL value is 0x0A.** Closed -- already shipped in v0.9.0's tree.
- Removed a handful of incidental personal-name references from source comments and `docs/TRACKING.md` (no functional change).

## [0.9.0] - 2026-09-15

### Added

- **Layer 2 wider resolution modes (320x256x8bpp, 640x256x4bpp) and the Layer 2 Access Port, completing T-29's remaining Tier 0 scope.** layer2.go's layer2CurrentMode/layer2FramebufferDimensions/layer2Pixel now decode and address both wider modes, with the wider modes' column-major (X-then-Y) addressing confirmed against wiki.specnext.dev/Layer_2 and cross-checked numerically against the page's own worked examples. New layer2accessport.go implements IO port 0x123B (confirmed via the wiki to be a pure CPU memory-paging feature, independent of which bank is displayed), requiring a new closure-hook pair on SpectrumMemory (layer2AccessReadFn/WriteFn) since readNext/writeNext previously had no route back to SpectrumIO's own NR 0x12/0x13 state.

- **Sprite attribute 4, scaling, rotation, mirroring, composite/unified relative sprites, and a configurable transparency index, completing most of T-30's remaining Tier 0 scope.** sprite.go was rewritten to store raw attribute bytes (attr0-attr4) rather than a pre-decoded subset, since several bits carry different meanings for anchor versus relative sprites. Scaling (x1/x2/x4/x8 per axis) and rotation/mirroring render as GPU draw-call geometry via rl.DrawTexturePro's source/dest rectangles rather than baked texture variants, once raylib's real capabilities were confirmed against vendored source; both composite and unified ("big sprite") relative sprite modes are implemented, with sequential anchor-dependency tracking matching real hardware's own index-order semantics. NR 0x4B (transparency index) is now a real, configurable register rather than a fixed stand-in.

- **The GUI window now correctly displays every Layer 2 resolution mode.** DisplayManager's window sizing previously assumed the classic 256x192 canvas unconditionally, so the wider Layer 2 modes above -- though correctly addressed in memory -- had no reserved viewport space and were not visible end-to-end. The window's client area is now a fixed reference canvas (320x256) that never resizes on its own; Layer 2's own viewport centres within it, with 640x256x4bpp mode's pixels drawn at half the normal screen width (confirmed against an exact wiki.specnext.dev/Layer_2_Control_Register quote: "every byte is displayed as two half-width paired pixels") so that mode occupies the identical footprint as 320x256 mode at any given zoom, matching real hardware's own double-density (not double-width) behaviour.

### Fixed

- **Sprite transparency check compared the palette-offset-resolved colour index instead of the raw pattern byte.** Found while wiring NR 0x4B into a real register; the real hardware (and this emulator's own resolveNextPixelIndex convention elsewhere) compares the raw byte. Caught by a dedicated regression test before shipping.

- **A GPU rendering regression introduced, then caught and fixed, during the Layer 2 GUI-wiring work above.** renderLayer2GPU's per-pixel draw technique deliberately splats each pixel wider than its own column spacing (relying on left-to-right draw order to overwrite the overlap), previously contained by a scissor rect sized to the classic 256x192 screen. Removing that scissor -- necessary so wider Layer 2 modes could draw outside the classic screen's own narrower bounds -- would have let each row's rightmost pixel bleed into the border uncontained; fixed by scissoring to each mode's own real displayed footprint instead.## [0.8.0] - 2026-09-15

### Added

- **Hardware sprites: 128 sprites, 16x16 pixels, 8-bit colour, unscaled (T-30, wave 7).** New sprite.go implements the base sprite system per NEXT_SUPPORT_DEVELOPMENT_PLAN.md's ti0.r4 minimum scope: an attribute table (position, palette offset, visibility, pattern index) and 64-slot pattern memory, both reachable via NextREG 0x34 (sprite select) and 0x35-0x38 (attribute writes), with sprite pixel colour resolved through the same resolveNextPixel seam Layer 2 uses (T-29's own compositing-seam extraction) rather than a second, independent colour mapping. Compositing replaces the previous two-layer ULA/Layer2 boolean with a genuine three-layer decode of NR 0x15's bit-4:2 priority field (nextLayerOrder/layersAboveULA, layer2.go), covering all 6 real hardware orderings. In the live GUI, sprites render through a capped, LRU-evicted GPU texture cache (spriteGPUCache, videorender_gpu.go) keyed by (pattern, palette offset) rather than pattern alone, since a palette offset is per-sprite; a stale or missing entry is rebaked on demand, so a program's actual working set of sprite appearances becomes GPU-resident after its first few frames. Scaling, rotation, mirroring, 4-bit colour patterns, composite (anchor+relative) sprites, and several NextREG-adjacent registers (NR 0x19 clip window, 0x43 palette selection, 0x4B transparency index) are explicitly deferred, per the plan's own "Deferred within Tier 0" list -- see docs/TRACKING.md's T-30 entry for the full breakdown of what shipped versus what remains.

- **The real 9-bit/512-colour Next palette, replacing the 16-colour interim mapping (T-31, wave 8).** New nextpalette.go and pkg/zxpalette/nextpalette.go implement all 8 real hardware palettes (ULA/Layer2/Sprites/Tilemap x first/second, 256 entries each) and the full NextREG palette protocol: NR 0x40 (index select), NR 0x41 (8-bit RRRGGGBB write/read, auto-incrementing), NR 0x43 (read/write-target select plus independent per-layer display-palette select), and NR 0x44 (two-write 9-bit colour, the true third blue bit no longer synthesised). Layer 2 and Sprites now resolve pixels through their real, runtime-writable palettes instead of collapsing down to the classic 16-colour zxPalette; the GPU fast path gained a dedicated 256-entry texture cache (layer2ColourGPU) that rebakes whenever the palette actually changes, since Layer 2's old cache-reuse trick relied on the palette being immutable. ULA and Tilemap palettes are stored and correctly readable back but not yet wired into any renderer (both are separate, larger features outside this wave). The palette's power-on default is documented as an open gap (all-black, not an approximation of the classic 16 colours) rather than an invented accuracy claim -- see docs/TRACKING.md's T-31 entry for the full breakdown.

### Fixed

- **Layer 2/ULA priority: NR 0x15's %010 ordering (S U L) was composited as Layer2-on-top instead of ULA-on-top.** layer2ULAOnTop's switch statement grouped %010 into the wrong branch, contradicting its own doc comment's stated rule that ULA is on top whenever U precedes L in the ordering -- and U does precede L in "S U L". Since NR 0x15's construction/power-on default is 0x08 (bits 4-2 = %010), every Next-mode session that never explicitly wrote NR 0x15 was affected. Found while building T-30's three-layer priority decode; fixed alongside a related test bug (TestT29NextModeLayer2EndToEnd wrongly assumed a 0x00 construction default for NR 0x15 rather than the real 0x08).

## [0.7.1] - 2026-09-15

### Added

- **Next-mode Layer 2 graphics: 256x192 8-bit-colour framebuffer,
  composited against the ULA layer (T-29, wave 6, partial).** New
  layer2.go implements the base Layer 2 mode per
  NEXT_SUPPORT_DEVELOPMENT_PLAN.md's ti0.r3 scope: NextREG 0x12/0x13
  select the visible/shadow framebuffer base bank (a corrected reading
  of the SpecNext wiki -- these are base-bank registers, not clip-window
  registers as this repository's own earlier T-29 note had it), the
  already-implemented NR 0x18 clip window (T-27) is now genuinely
  consumed rather than just stored, and NR 0x70 controls a palette
  offset. Compositing decodes NR 0x15's real bit-4:2 six-way priority
  table and reduces it correctly to a two-layer ULA/Layer2 ordering
  question in the absence of a sprite layer. `DecodeDisplay` -- the one
  call site both the GUI and headless front ends already use -- now
  composites Layer 2 in automatically when Next mode has it active, and
  is provably byte-identical to its pre-T-29 form on every classic
  48K/128K/+3/TS2068 machine and on a Next machine that hasn't enabled
  Layer 2. Deferred, and not part of this change: the 320x256/640x256
  colour modes, a real 256-entry 9-bit Next palette (T-31 -- Layer 2
  pixels currently map down to the existing 16-colour palette as a
  documented interim measure), and IO port 0x123B (CPU-address-space
  Layer 2 paging and the shadow/visible select bit).
- **Layer 2 GPU fast path for the GUI's live rendering.** `renderLayer2GPU`
  (videorender_gpu.go) draws Layer 2 directly via raylib texture blits,
  restricted to the NR 0x18 clip rectangle, reusing the existing
  16-entry `paperColourGPU` texture cache rather than baking a new one
  keyed on Layer 2's raw pixel bytes -- the palette-offset register (NR
  0x70) can change which colour a raw byte resolves to at runtime, so a
  bake-once cache keyed on the raw byte would go stale, while keying on
  the already-resolved colour index doesn't. This is an additional pass
  after whichever path already drew the ULA layer, not a replacement for
  it, and it skips drawing entirely (zero extra GPU calls) whenever
  Layer 2 is disabled or NR 0x15 puts the ULA layer on top. The portable
  `DecodeLayer2`/`CompositeLayer2` CPU path is unchanged and still used
  by headless screenshot capture and as the GUI's own fallback before
  its texture cache is ready.
- **Shared colour-resolution seam and a palette-version counter, ahead of
  T-30 sprite work.** Per docs/proposals/next-gpu-compositing-seam.md's
  Phase 1: `layer2Pixel`'s inline raw-byte-to-colour arithmetic is now a
  standalone `resolveNextPixel(raw, paletteOffset)` function so T-30's
  sprite pixel path can call the same seam instead of inventing its own
  copy, and a new `nextPaletteVersion` counter on `SpectrumIO` increments
  on every NR 0x70 write (both the live-write path and the
  snapshot-restore path), giving future GPU texture caches keyed on
  resolved colour a cheap staleness check once one actually needs it. No
  behaviour changes from this refactor alone -- verified by a dedicated
  test confirming only NR 0x70 writes bump the counter, and by the full
  existing Layer 2 test suite passing unchanged.

### Fixed

- **A comment in nextreg.go describing NR 0x15's stored default value
  incorrectly.** The line documenting register 0x15's power-on default
  (0x08) claimed it decoded to the priority ordering "S L U"; direct bit
  arithmetic (0x08's bits 4-2 = %010) actually decodes to "S U L" per
  the wiki's own priority table. The stored default value itself is
  unchanged -- only the comment describing what it means was wrong, now
  corrected, and the discrepancy between this stored default and the
  wiki's documented real-hardware reset value (0x00) is flagged rather
  than silently resolved.

## [0.7.0] - 2026-09-15

### Added

- **Next-mode Extended MMU: NextREG- and legacy-port-driven 8K-page
  paging now actually pages memory (T-28).** NextREG registers
  0x50-0x57 (via both a raw port write and the NEXTREG opcode) now
  genuinely drive which of the 224 available 8K pages each of the 8
  Next MMU slots serves, rather than only updating a readback mirror
  with no effect on memory access. On a genuine Next-mode machine, the
  classic 128K/+3 paging ports (0x7FFD, plus the new 0xDFFD extended
  bank port) also recompose the Next MMU's slots 6/7 to match, mirroring
  real hardware's own "the legacy ports have no map of their own, they
  recompose the same eight slots" behaviour. Slots 0/1 additionally
  reproduce a real-hardware special case: a reserved-range page number
  there re-engages the classic ROM selection instead of going inactive,
  matching how slots 2-7 behave differently from slots 0/1 on real
  Next hardware. All of this is new, additive code with zero effect on
  any classic 48K/128K/+3/TS2068 machine -- Next mode is not yet
  reachable from any `-model` option, so nothing user-facing changes
  yet; this closes out the memory-model groundwork the eventual Next
  machine mode will build on.

### Fixed

- **A latent port-decode collision between the new 0xDFFD support and
  the existing AY-3-8912 register-select port.** 0xDFFD's coarse
  address-line decode happens to match the AY register-select mask
  (normally targeting 0xFFFD). Harmless before this release since
  nothing gave 0xDFFD any meaning, but would have made a Next-mode
  0xDFFD write also silently corrupt the currently-selected AY
  register. Fixed with a narrow, address-exact exclusion that is a
  provable no-op on every classic machine.

## [0.6.15] - 2026-09-15

This minor version (0.6.0 - 0.6.15, 2026-08-25 to 2026-09-15) made tape
loading accurate against real hardware and laid the first groundwork for the
Next. Its per-patch detail is in
[`docs/CHANGELOG-ARCHIVE.md`](docs/CHANGELOG-ARCHIVE.md); in summary:

### Added

- Tape/ULA accuracy: precise 48K ULA contention, a floating bus, EAR idle
  feedback, and a coherent frame timebase, with permanent cross-emulator
  trace instrumentation and a tape-corpus harness (`contrib/tape-corpus-harness/`)
  to measure real-world loading coverage.
- ZX Spectrum Next: the NextREG port handler and the Tier 0 support planning
  that the later Next work built on.

### Fixed

- TZX pause blocks now sit LOW per the spec; ULA port reads return bits 5 and 7
  high; the GUI `-tapemode` accepts `turbo`; and a sandbox-only absolute path in
  `fdc_read_test.go` was removed.

## [0.5.1] - 2026-08-24

### Fixed

- **T-19: Turbo tape mode failed on 128K+ titles** (see RESOLVED.md for
  full detail). Root cause: the flat, block-boundary-synced 64K memory
  snapshot could not represent a game that actively pages RAM/ROM banks
  via port 0x7FFD *during ongoing code execution*, not just between
  tape blocks -- confirmed with Cybernoid 2 (47 paging writes in the
  first 4000 turbo frames alone). Replaced with a page-based model
  matching SpectrumMemory's own real layout (12 independently-addressable
  16K pages: 4 ROM banks + 8 RAM banks), synced immediately on every
  paging port write via a new zen80 hook (`FastPortWriteOut`, mirroring
  the existing `FastPortReadIn`) rather than only at block boundaries.
  Verified: Cybernoid 2 now reaches real game code and produces a
  screenshot pixel-identical to accurate mode's own ground truth, via
  the real CLI end to end; Chase HQ (48K) re-verified correct after the
  rewrite. Scope: standard 128K/+2/+3 paging only, not +3's special
  all-RAM mode or TS2068's separate Extension-ROM scheme (both rare for
  tape-based titles).

## [0.5.0] - 2026-08-24

### Added

- **Full TZX block coverage** via zentools' now-complete 25-block-type
  `pkg/tzx`/`pkg/tap` (see zentools 0.6.0): `loadTAP`/`loadTZX` migrated
  to delegate all structural decoding to `tap.Decode()`/`tzx.Decode()`
  rather than zenzx's own, previously partial parsing. `TapeBlock`
  extended with `HeaderType`/`HeaderName`/`DataLength`, populated at
  load time for both `.tap` files and TZX 0x10 blocks via
  `tap.DecodeBlock()`.
- **0x11/0x12/0x13/0x14 wiring**, both fast-load (`Blocks[]`, for
  trapLoad's ROM-address interception) and accurate-mode playback
  (`Pulses[]`, including `genCustomPulses` for 0x11/0x14's per-block
  custom pilot/sync/data timing). **0x2A Stop-The-Tape-If-In-48K**
  wired (`StopPointsIf48K`, checked conditionally on `!is128K`).
- **`cmd/tapereport`**: an HTML tape-compatibility report generator
  (ZSP design system, embedded ZX-Spectrum-style font) -- run against
  the newdiv corpus (303 games, 413 TZX files): 100% fully playable
  (accurate mode) and 100% fully fast-loadable, both figures confirmed
  non-vacuous by deliberately removing 0x2A from the wiring map and
  observing the playable figure correctly drop to 96.9%.
- **`wait-tape-done` zenscript verb**: blocks a script until
  `!zx.tape.st.Playing` or a timeout, falling through either way.
- **Turbo tape mode** (`-tapemode=turbo`): identical correctness to
  accurate mode's real pulse-level EAR-pin emulation (unlike fast
  mode's ROM-trap, which only accelerates while the ROM's own
  `LD-BYTES` is running -- ineffective the moment a game's own custom
  loader takes over, which is common). Two independent layers:
  - **`loadingFrame`**: a leaner `RunFrame` used only while a tape is
    actively playing in Turbo mode -- identical CPU/tape stepping, with
    per-instruction AMX-mouse/audio bookkeeping and per-frame
    border-history rendering skipped (irrelevant while nothing is
    rendering intermediate frames anyway). ~20-27% faster on its own,
    zero correctness risk since nothing is semantically shortened, only
    bookkeeping that has no effect on CPU or tape state is skipped.
  - **zen80's `FastMem`/`FastPort`** (see zen80 0.3.0): a flat 64K
    scratch memory/port array zenzx snapshots real `SpectrumMemory`
    into (`turboSnapshotIn`), runs the CPU against directly (avoiding
    interface-dispatch overhead -- ~3.6x on memory access alone), and
    reconciles back per-block (`turboSyncBlock`, keyed off `loadTZX`'s
    new `BlockBoundaries` tracking) rather than only at the very end --
    correct for the overwhelmingly common case of a 128K loader
    switching RAM banks between blocks, not mid-block. A `FastPortReadIn`
    hook supplies the ULA's live keyboard+EAR-bit port value (which a
    static array can't cheaply represent, given how often the EAR bit
    toggles) by reading `Tape.EarLevel` directly on the rare event (an
    actual `IN`), not the frequent one (an EAR transition).
    `Scheduler.BlockingOnRealMemory()` pauses the fast path whenever a
    barrier that reads real screen/memory content (`wait-boot`,
    `wait-screen`, `wait-attr`, `wait-mem`) is currently active, since
    such a barrier has no way to observe progress in the fast path's
    own unsynced scratch memory.
  - **Confirmed correct for 48K** (`Chase HQ`, an Ocean/"Paul Owens
    loader core" title -- a documented, one-byte-different variant of
    the standard ROM's own bit-sampling routine, confirmed via
    <https://sinclair.wiki.zxnet.co.uk/wiki/Loading_routine_%22cores%22>):
    byte-identical outcome to accurate mode via both direct screenshot
    comparison and a full memory diff at the same checkpoint, at a
    measured ~17-27% wall-clock speedup over accurate mode across
    several runs.
  - **128K known broken -- filed as T-19**, not yet root-caused. Do not
    ship `-tapemode=turbo` for 128K+ titles until resolved; 48K is safe.

### Fixed

- **TAP inter-block pause**: was a flat `pause × 3500` T-states between
  blocks; corrected to the proper 3-pulse `addTZXPause()` pattern
  (`{945, 3500, 3500×ms}`), matching both SpecIDE's and libspectrum's
  independent implementations, which both insert this exact pattern
  after every TAP block.
- **`EnqueueText`'s K-mode keyword typing**: was typing keywords
  letter-by-letter even in 48K K-mode, where a keyword should be a
  single keypress (`LOAD` -> J). `keywordKeys` map added, currently
  covering `LOAD`; extensible for others as needed.
- Five zentools `pkg/tzx` bounds-checking gaps (see zentools 0.6.0)
  found via corpus/fixture testing during this work; fixed upstream.

### Removed

- Seven leaked Amstrad CPC ROM files from `rom/` (unrelated to any
  Spectrum model this project targets).

## [0.4.65] - 2026-08-21

This minor version (0.4.0 - 0.4.65, 2026-06-29 to 2026-08-21) built the GUI's
menu bar and theming, the scripting assertions, and the reference manual. Its
per-patch detail is in
[`docs/CHANGELOG-ARCHIVE.md`](docs/CHANGELOG-ARCHIVE.md); in summary:

### Added

- The GUI menu bar: Machine (models grouped by manufacturer, switched live),
  Custom ROM, Tape, Floppy Disk (with "Open DSK Image..." and a live controller
  state), Snapshot, View, and Theme, with checkmarks, checkboxes, submenus,
  group headings, and the logo/rainbow dropdown (Help, About, homepage, fixed
  bar). The Machine menu's layout became configurable via `machines.json`.
- Switchable themes (Dark, Light, Spectrum) with a bundled-BDF-font submenu and
  X1/X2/X3 font zoom, plus a `-theme` flag.
- `docs/MANUAL.md`, the organised reference with full CLI tables; zenscript
  memory assertions (`wait-mem`, `expect-mem`, `sym`) and `shot zoom=N`; and the
  `go-sanity` release gate.

### Fixed

- Hi-colour FLASH honoured on real hardware (T-18); menu options could fire
  before the bar finished unrolling; and numerous theme, menu-layout and
  menu-bar reveal refinements against direct feedback.

## [0.3.5] - 2026-06-28

### Fixed

- **Headless fast-load**: a tape loaded in the headless runner is now played
  automatically, so fast-load injection actually fires. `LoadFile` leaves the
  tape stopped, and the headless main set the tape mode but never called
  `Play()`; the tape `Tick` returns early unless the tape is playing, so in fast
  mode no block was ever injected. The headless main now calls `Play()` after
  loading, matching the GUI path. Verified by loading a CODE tape and reading the
  target memory directly: the block's bytes are placed at the address its header
  specifies.

## [0.3.4] - 2026-06-27

Smooths AY-3-8912 sound. The chip was clocked accurately but its output was
read once per audio sample (point sampling), which aliases the square and noise
harmonics into the audible band before any output filter can act -- the
roughness left after the beeper was cleaned up in 0.3.3.

### Fixed

- **AY anti-aliasing**: the chip's mixed output is now area-sampled --
  accumulated at every AY clock within each sample window and averaged -- rather
  than read once per sample. This is first-order anti-aliasing at the source,
  matching the beeper's duty-cycle approach. In a synthetic test this reduced
  energy above 14 kHz by roughly forty times with no loss of the tone's
  fundamental. The internal chip logic (tone, noise LFSR, envelope, channel
  mixing) is unchanged; only the sampling of the result differs.

## [0.3.3] - 2026-06-27

Smooths beeper audio. The square wave was generated by per-sample duty-cycle
averaging, which leaves residual high-frequency content that folds back as
aliasing -- the jagged, buzzy edge of the sound.

### Fixed

- **Beeper anti-aliasing**: the mixed audio output now passes through a DC
  blocker (removing the offset of the unipolar beeper signal) and a 14 kHz
  Butterworth lowpass that removes the aliased high harmonics while leaving the
  beeper's tone intact. In a synthetic test this reduced energy above 14 kHz by
  roughly two and a half orders of magnitude with no measurable loss of the
  fundamental. The filtering is on by default and can be toggled off for a
  deliberately harsher sound.

## [0.3.2] - 2026-06-27

Makes disk writes persist automatically. Previously, modifications to a disk
(such as a BASIC SAVE) lived only in memory and were written to the .dsk file
only on a manual save (F4) or eject; exiting discarded them.

### Added

- **Save on exit**: a modified disk loaded from a file is flushed back to that
  file when the emulator exits, in both the windowed and headless front-ends.
  A blank in-memory disk with no filename is left untouched (use Save As).
- **Debounced auto-commit**: a modified disk is committed to its file
  automatically once writing has settled -- roughly 30 seconds after the last
  write, and only while the controller is idle (never mid-command). Each new
  write restarts the window, so a multi-block save commits after the final
  write rather than partway through, avoiding a torn image. An idle or
  read-only session writes nothing.

Manual save (F4) and save-on-eject (F6) continue to work for an immediate
commit.

## [0.3.1] - 2026-06-27

Reworks +3 floppy handling to read, write, and format real DSK images
correctly, and fixes a +3 memory-paging crash. Includes a freshly formatted
DSK image for experimentation.

### Added

- **DSK image parsing** (standard and extended CPC/+3 formats): disks are now
  parsed into a track/sector model where each sector carries its own CHRN
  address (cylinder, head, record ID, size code), recorded FDC status, and
  data. This replaces a flat fixed-geometry model that could not represent real
  disks. Verified against a range of commercial images, including ones with
  irregular sector sizes, non-sequential high-numbered sector IDs, and sparse
  formatting.
- **DSK serialization and save-back**: the parsed structure can be written back
  to a valid extended-DSK file, so modifications persist. Verified to
  round-trip losslessly.
- **Sector write and Format Track**: the FDC write path stores data into the
  parsed structure by CHRN, and Format Track (previously unimplemented) builds
  a track's sectors with the requested geometry and filler byte. Both persist
  via save-back.
- A freshly formatted blank DSK image, `zenzx-formatted.dsk`, is bundled for
  experimentation with disk writing.

### Fixed

- **FDC read path** now locates sectors by matching the requested record ID
  against the track's sector list (correct CHRN addressing), with multi-sector
  reads that advance the record ID up to the end-of-track parameter. Read ID
  returns real sector headers rotating through the track. Previously the read
  path used flat-offset arithmetic against an unpopulated buffer, so a parsed
  disk mounted but returned no data.
- **+3 special paging crash**: writing certain values to port 0x1FFD could
  index the paging configuration table out of bounds and panic. The special
  paging state is now tracked correctly (an active flag separate from the 0-3
  configuration index), and the four all-RAM configurations are mapped
  correctly. The +3 no longer crashes when boot code triggers special paging.
- **Keyboard injection**: corrected the matrix position for the colon
  character, and lengthened key hold timing so the ROM keyboard scan registers
  presses reliably, including consecutive identical keys.

## [0.3.0] - 2026-06-27

Adds zenscript, a timestamped automation format for driving the emulator, and
the screen-reading and keyboard-injection primitives needed to write
self-synchronising automated tests. Scripts work in both the windowed and
headless front-ends via a new `-script` flag.

### Added

- **zenscript (`.zen`) action scripts** (`-script <file>`): a line-oriented,
  subtitle-style format of `<offset> <verb> [args]` driving the machine
  frame-by-frame. Offsets are frame counts from power-on, with `f`/`s`/`ms`
  suffixes (50 fps). A frame-driven scheduler, shared by both front-ends, fires
  actions against an effective clock; blocking verbs rebase that clock so
  scripts are portable across models. Documented in `docs/zenscript.md`.
- **Media and state verbs**: `snapshot`, `snapshot-save`, `bin`, `scr`,
  `tape-play`, `tape-stop`, `reset`, `quit`, and `shot` (named or auto-named
  PNG capture). While a script drives a run, the headless front-end's own
  interval/final-frame capture is disabled so the two do not compete.
- **`wait-boot`**: blocks until the current model has finished booting, then
  rebases the timeline, so one script adapts to each model's boot time. Boot is
  detected by a combination of the 128-family rainbow band, the bottom two text
  rows being written, and screen stabilisation. Measured per-model baselines
  (48K 1.70 s, 128K 1.22 s, +2 1.24 s, +3 2.70 s, Spanish 48K 1.70 s, Spanish
  128K 0.88 s) are recorded with a +-5% regression guard.
- **Keyboard injection**: `type <text>` (with SYMBOL SHIFT applied for
  symbols), `key <name>` (enter, delete, cursors, break, and so on), and
  `press`/`release` for held keys. Keypresses are held across several frames
  (default 5-frame hold, 3-frame gap) so the ROM keyboard scan registers them;
  shifted keys are staged (shift settles first, then the key) so consecutive
  shifted characters are not merged.
- **Screen text recognition** (`dump-screen`, `expect-screen`): reads
  characters off the display by matching each cell against the ROM font, the
  way Sinclair BASIC's `SCREEN$` does, as a pure non-invasive read. Inverse
  video is handled; only the standard ROM font is recognised.
- **Condition waits** (`wait-screen`, `wait-attr`): block the timeline until a
  row contains given text, or until a region's attributes match a colour
  predicate (`ink=`, `paper=`, `bright`, with a cell-count threshold), each
  with a timeout. These let a script synchronise on what the machine actually
  did rather than on a guessed frame, including recognising menus by colour
  when their characters use a custom font.

## [0.2.0] - 2026-06-27

Adds a CGO-free headless build and raw-binary loading, intended for automated
testing and for debugging guest software (such as zxgui) without a display.

### Added

- **Headless build** (`-tags headless`): a CGO-free variant with no window and
  no audio device. It boots a Spectrum model, runs a fixed number of frames,
  and writes PNG screenshots of the 256x192 display decoded directly from
  display memory at 0x4000. Flags: `-frames`, `-shot-interval`, `-shot-dir`,
  `-shot-prefix`, `-quiet`, plus the existing model/ROM/snapshot/tape options.
- **Raw binary (`.bin`) direct memory loading**: load a binary blob straight
  into the address space, bypassing tape and disk. New `LoadBIN` and a
  bank-aware `SpectrumMemory.Load(address uint16, data []byte)` primitive
  (matching zen80's RAM/MappedMemory `Load` convention) write through the
  normal memory path, so RAM banking and the screen mirror are honoured and
  ROM regions are protected. Both binaries accept `-bin`, `-binaddr` (hex
  `0x..`/`$..` or decimal), and `-binstart` (PC after load; empty = load
  address, `-1` = leave PC unchanged).
- **Screen dump (`.scr`) loading**: `LoadSCR` and a `-scr` flag on both binaries
  paint a raw 6912-byte screen dump (6144 bitmap + 768 attributes) onto the
  display via the normal memory path, without running anything. Pairs with
  `-frames=1` to render a `.scr` to PNG. (`.scr` was already loadable via GUI
  drag-and-drop; this adds command-line and headless access.)
- `build_headless.sh` for the CGO-free build, and a `-version` flag on both
  binaries (version injected via `-ldflags "-X main.version=..."`).
- `README.md` documenting both build variants, the headless debugging
  workflow, and a **Known issues** section (broken SNA/Z80/DSK loaders and fast
  tape loading; harsh/aliased beeper audio with approximate pitch); `LICENSE`
  (Apache 2.0), `NOTICE`, and `.gitignore`.
- Unit tests for `.bin` loading, `memory.Load`, and the address parsers.

### Changed

- GUI rendering, keyboard input, and the raylib audio backend are now behind a
  `!headless` build constraint; raylib-free equivalents back the headless
  build. Shared display constants moved to `display_constants.go`.
- The on-screen GUI controls help no longer advertises unimplemented shortcuts
  (Alt+A/V/M for audio, Alt+H/S for overlay/stripes were printed but never
  wired); it now lists only the shortcuts that are actually handled. The README
  documents the full runtime and Spectrum key mappings.
- The build scripts (`build.sh`, `build_linux.sh`, `build_windows.sh`) now use
  the Go package build instead of hand-maintained per-file lists, which had
  drifted out of sync with the sources. The Linux Docker image is bumped to
  `golang:1.25` to match the `go.mod` directive.

### Removed

- Deleted the orphaned `audio.go` (the legacy raylib audio backend). It was
  excluded from every build script and duplicated the `AYChip` type that is
  canonically defined in `ay8912.go`; its removal resolves a duplicate-symbol
  error that prevented a clean module build.

## [0.1.0] - 2026-06-26

First versioned release. Establishes the release-hygiene baseline for the
existing ZenZX codebase.

### Added

- `go.mod` declaring `module github.com/ha1tch/zenzx` (`go 1.25`), depending on
  `github.com/ha1tch/zen80`.
- `pkg/version` package and the `main.version` build-time string.
- Release scaffolding: `VERSION`, `syncver.sh`, `release.sh`, and this
  changelog.

[0.2.0]: https://github.com/ha1tch/zenzx/releases/tag/v0.2.0
[0.1.0]: https://github.com/ha1tch/zenzx/releases/tag/v0.1.0
