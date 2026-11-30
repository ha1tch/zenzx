// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package zenzx

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestManualOnlineIsTheReleasesFileOrTheLatestPage(t *testing.T) {
	if got, want := manualOnline("0.50.0", "manual"), "https://github.com/ha1tch/zenzx/releases/download/v0.50.0/zenzx-0.50.0-manual.pdf"; got != want {
		t.Errorf("a release: %s, want %s", got, want)
	}
	for _, v := range []string{"", "dev", "0.50.0-3-gabc1234", "0.50.0-3-gabc1234-dirty", "v0.50.0", "0.50"} {
		if got, want := manualOnline(v, "manual"), "https://github.com/ha1tch/zenzx/releases/latest"; got != want {
			t.Errorf("%q has no manual of its own, and got %s, want %s", v, got, want)
		}
	}
}

func TestFindManualTakesTheFirstFolderThatHasIt(t *testing.T) {
	a, b := t.TempDir(), t.TempDir()
	write := func(dir, name string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte("%PDF-1.4\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	write(a, "zenzx-0.49.0-manual.pdf") // another version's is not this one's
	if got := findManual("0.50.0", "manual", []string{a, b}); got != "" {
		t.Errorf("found %q with only another version's manual", got)
	}
	if err := os.Mkdir(filepath.Join(a, "zenzx-0.50.0-manual.pdf"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := findManual("0.50.0", "manual", []string{a, b}); got != "" {
		t.Errorf("a folder of that name was taken for the manual: %q", got)
	}
	want := write(b, "zenzx-0.50.0-manual.pdf")
	if got := findManual("0.50.0", "manual", []string{a, b}); got != want {
		t.Errorf("found %q, want %q", got, want)
	}
	first := write(a, "x") // keep a's own copy out of the way of the next line
	os.Remove(first)
	os.Remove(filepath.Join(a, "zenzx-0.50.0-manual.pdf"))
	nearer := write(a, "zenzx-0.50.0-manual.pdf")
	if got := findManual("0.50.0", "manual", []string{a, b}); got != nearer {
		t.Errorf("the first folder's copy was not preferred: %q", got)
	}
}

func TestOpenManualOpensTheFileBesideTheProgramOrTheReleasesCopy(t *testing.T) {
	dir := t.TempDir()
	var opened []string
	open := func(s string) { opened = append(opened, s) }

	openManual("0.50.0", "manual", []string{dir}, open)
	if want := []string{manualOnline("0.50.0", "manual")}; !reflect.DeepEqual(opened, want) {
		t.Fatalf("with none beside the program: %q, want %q", opened, want)
	}

	p := filepath.Join(dir, "zenzx-0.50.0-manual.pdf")
	if err := os.WriteFile(p, []byte("%PDF-1.4\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	opened = nil
	openManual("0.50.0", "manual", []string{dir}, open)
	if want := []string{p}; !reflect.DeepEqual(opened, want) {
		t.Errorf("with one beside the program: %q, want %q", opened, want)
	}

	// a path that cannot be handed to the system's opener safely is not
	quoted := filepath.Join(dir, "it's here")
	if err := os.MkdirAll(quoted, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(quoted, "zenzx-0.50.0-manual.pdf"), []byte("%PDF-1.4\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	opened = nil
	openManual("0.50.0", "manual", []string{quoted}, open)
	if want := []string{manualOnline("0.50.0", "manual")}; !reflect.DeepEqual(opened, want) {
		t.Errorf("with a quote in the path: %q, want %q", opened, want)
	}
}

// Each manual has its own file, named by its slug, and the slugs are the ones
// tools/build_manual.py makes (its DOCUMENTS), so that what the menu asks for is what the
// release carries; the first is the manual.
func TestEachManualIsItsOwnFileAndTheBuilderMakesThem(t *testing.T) {
	src, err := os.ReadFile("tools/build_manual.py")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, m := range manuals {
		if seen[m.slug] {
			t.Errorf("slug %q twice", m.slug)
		}
		seen[m.slug] = true
		if !strings.Contains(string(src), "(\""+m.slug+"\", ") {
			t.Errorf("tools/build_manual.py does not make a %q document", m.slug)
		}
		if got, want := manualName("0.50.0", m.slug), "zenzx-0.50.0-"+m.slug+".pdf"; got != want {
			t.Errorf("%s: %s, want %s", m.slug, got, want)
		}
	}
	if manuals[0].slug != "manual" || manuals[0].title != "ZenZX Manual" {
		t.Errorf("the first manual is %+v, want the manual", manuals[0])
	}
}

// The installers' places are searched: share/doc/zenzx above a bin/, and Resources beside a Mac
// app's MacOS/.
func TestManualDirsIncludeTheInstallersPlaces(t *testing.T) {
	dirs := manualDirs()
	exe, err := os.Executable()
	if err != nil {
		t.Skip("no executable path here")
	}
	if r, err := filepath.EvalSymlinks(exe); err == nil {
		exe = r
	}
	up := filepath.Dir(filepath.Dir(exe))
	for _, want := range []string{filepath.Join(up, "share", "doc", "zenzx"), filepath.Join(up, "Resources")} {
		found := false
		for _, d := range dirs {
			found = found || d == want
		}
		if !found {
			t.Errorf("%s is not searched: %q", want, dirs)
		}
	}
}

func TestManualDirsStartWithTheProgramsOwnFolder(t *testing.T) {
	dirs := manualDirs()
	exe, err := os.Executable()
	if err != nil {
		t.Skip("no executable path here")
	}
	if r, err := filepath.EvalSymlinks(exe); err == nil {
		exe = r
	}
	if len(dirs) < 5 || dirs[0] != filepath.Dir(exe) || dirs[1] != filepath.Join(filepath.Dir(exe), "docs") {
		t.Errorf("manualDirs() = %q", dirs)
	}
}
