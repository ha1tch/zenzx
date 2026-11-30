// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package zenzx

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Help and Tools > Manuals (PDF) opens one of the manuals as a PDF. Every release carries them
// beside the programs, as zenzx-<version>-<slug>.pdf (tools/build_manual.py makes them, and the
// installers put them where manualDirs looks); one that was put next to the program is opened
// from there, and without one the copy on the release's page is.

// manualDoc is one of the manuals: the title of its menu row and the slug in its file name.
type manualDoc struct {
	title string
	slug  string
}

// manuals are the manuals a release carries, in the order of the menu. The slugs are
// tools/build_manual.py's DOCUMENTS.
var manuals = []manualDoc{
	{"ZenZX Manual", "manual"},
	{"The Window", "window"},
	{"Debugging with ZenZX", "debugging"},
	{"Scripts", "scripts"},
	{"The Link and the Headless Program", "link"},
}

// manualReleases is the page of the project's releases, whose files are what manualOnline
// points at.
const manualReleases = "https://github.com/ha1tch/zenzx/releases"

// releaseVersion is what the version of a release looks like; a build made from the source tree
// between releases says more (a count of commits, a hash) and has no manual of its own.
var releaseVersion = regexp.MustCompile(`^\d+\.\d+\.\d+$`)

// manualName is the name the release gives the manual with this slug.
func manualName(version, slug string) string { return "zenzx-" + version + "-" + slug + ".pdf" }

// manualOnline is where the manual of this version is on the web: the file of its release, or,
// for a build that is not a release, the page of the latest one.
func manualOnline(version, slug string) string {
	if !releaseVersion.MatchString(version) {
		return manualReleases + "/latest"
	}
	return manualReleases + "/download/v" + version + "/" + manualName(version, slug)
}

// manualDirs are the folders searched for a manual that was put near the program: the
// program's own, the one above it (a package with the program in bin/), a docs folder in each,
// where the installers put them (share/doc/zenzx above a Linux bin/, Resources beside a Mac
// app's MacOS/; the Windows installer's go beside the program), the folder the program was
// started from, and the folder a downloaded manual is kept in.
func manualDirs() []string {
	var dirs []string
	if exe, err := os.Executable(); err == nil {
		if r, err := filepath.EvalSymlinks(exe); err == nil {
			exe = r
		}
		d := filepath.Dir(exe)
		up := filepath.Dir(d)
		dirs = append(dirs, d, filepath.Join(d, "docs"), up, filepath.Join(up, "docs"),
			filepath.Join(up, "share", "doc", "zenzx"), filepath.Join(up, "Resources"))
	}
	if wd, err := os.Getwd(); err == nil {
		dirs = append(dirs, wd)
	}
	if d, err := manualsDir(); err == nil {
		dirs = append(dirs, d) // where a downloaded manual was kept (manualfetch.go)
	}
	return dirs
}

// findManual is the file of this version's manual with this slug in the first of dirs that has
// one, or "".
func findManual(version, slug string, dirs []string) string {
	for _, d := range dirs {
		p := filepath.Join(d, manualName(version, slug))
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p
		}
	}
	return ""
}

// openManual hands the manual to open: the file when there is one, the address of the release's
// copy when not. open is the system's way of opening a file or a page (a browser, or the PDF
// reader that is set for the file). A path with a quote in it cannot be handed over safely, so
// that is the same as none.
func openManual(version, slug string, dirs []string, open func(string)) {
	if p := findManual(version, slug, dirs); p != "" && !strings.ContainsAny(p, `'"`) {
		open(p)
		return
	}
	open(manualOnline(version, slug))
}
