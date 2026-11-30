// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package zenzx

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ha1tch/zenzx/pkg/fetch"
)

// fakeFetch answers fetch.File's requests from a map of URL to bytes, writing Dest as File
// would, and records the SHA-256 each request asked for.
func fakeFetch(files map[string][]byte, asked map[string]string) func(context.Context, fetch.Request) (fetch.Result, error) {
	return func(_ context.Context, req fetch.Request) (fetch.Result, error) {
		for _, u := range req.URLs {
			data, ok := files[u]
			if !ok {
				continue
			}
			asked[u] = req.SHA256
			if err := os.WriteFile(req.Dest, data, 0o644); err != nil {
				return fetch.Result{}, err
			}
			return fetch.Result{URL: u, Size: int64(len(data))}, nil
		}
		return fetch.Result{}, errors.New("not found")
	}
}

// A manual is fetched from the release's download address into the folder, checked against the
// release's checksum list when the release has one, and must be a PDF.
func TestFetchManualChecksAgainstTheReleaseListAndKeepsThePDF(t *testing.T) {
	dir := t.TempDir()
	pdf := []byte("%PDF-1.4\nthe window\n")
	sum := sha256.Sum256(pdf)
	base := "https://github.com/ha1tch/zenzx/releases/download/v0.51.1/"
	files := map[string][]byte{
		base + "zenzx-0.51.1-documents.sha256": []byte(hex.EncodeToString(sum[:]) + "  zenzx-0.51.1-window.pdf\nabc  other\n"),
		base + "zenzx-0.51.1-window.pdf":       pdf,
		base + "zenzx-0.51.1-scripts.pdf":      []byte("<html>not a pdf</html>"),
	}
	asked := map[string]string{}
	path, got, err := fetchManual(context.Background(), "0.51.1", "window", dir, fakeFetch(files, asked))
	if err != nil {
		t.Fatal(err)
	}
	if got != "0.51.1" {
		t.Errorf("the manual is said to be of %s, want 0.51.1", got)
	}
	if want := filepath.Join(dir, "zenzx-0.51.1-window.pdf"); path != want {
		t.Errorf("saved as %s, want %s", path, want)
	}
	if got, _ := os.ReadFile(path); string(got) != string(pdf) {
		t.Error("the saved file is not the PDF")
	}
	if asked[base+"zenzx-0.51.1-window.pdf"] != hex.EncodeToString(sum[:]) {
		t.Errorf("the manual was fetched with SHA-256 %q, want the list's", asked[base+"zenzx-0.51.1-window.pdf"])
	}
	// The folder is one manualDirs searches, so the next asking opens it from there.
	t.Setenv(manualsDirEnv, dir)
	if found := findManual("0.51.1", "window", manualDirs()); found != path {
		t.Errorf("findManual after the download: %q, want %q", found, path)
	}

	// What is not a PDF is not kept.
	if _, _, err := fetchManual(context.Background(), "0.51.1", "scripts", dir, fakeFetch(files, asked)); err == nil || !strings.Contains(err.Error(), "not a PDF") {
		t.Errorf("a page in place of the PDF was accepted: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "zenzx-0.51.1-scripts.pdf")); err == nil {
		t.Error("the file that was not a PDF was kept")
	}

	// A release without a checksum list still gives the manual, unchecked.
	delete(files, base+"zenzx-0.51.1-documents.sha256")
	os.Remove(filepath.Join(dir, "zenzx-0.51.1-window.pdf"))
	if _, _, err := fetchManual(context.Background(), "0.51.1", "window", dir, fakeFetch(files, asked)); err != nil {
		t.Errorf("without a checksum list: %v", err)
	}
	if asked[base+"zenzx-0.51.1-window.pdf"] != "" {
		t.Error("with no list the manual was still asked for with a checksum")
	}

	// A build that is not a release has no manual of its own, and with no page either, nothing.
	if _, _, err := fetchManual(context.Background(), "0.51.1-3-gabc1234", "window", dir, fakeFetch(files, asked)); err == nil {
		t.Error("a build between releases with no page to ask fetched a manual")
	}
}

// When the program's own release has no such manual, the page's manuals.json names the newest
// release's, and that one is fetched, checked against the checksum the page gives, saved under
// its own version's name and reported as that version's; a build between releases goes the
// same way. A manual of any version in the folder is found by newestLocalManual, newest first.
func TestFetchManualFallsBackToThePagesNewest(t *testing.T) {
	dir := t.TempDir()
	pdf := []byte("%PDF-1.4\nthe debugging manual of 0.52.0\n")
	sum := sha256.Sum256(pdf)
	idx := `{"schema": 1, "program": "zenzx", "version": "0.52.0", "manuals": {
	  "debugging": {"file": "zenzx-0.52.0-debugging.pdf",
	    "url": "https://github.com/ha1tch/zenzx/releases/download/v0.52.0/zenzx-0.52.0-debugging.pdf",
	    "size": ` + fmt.Sprint(len(pdf)) + `, "sha256": "` + strings.ToUpper(hex.EncodeToString(sum[:])) + `"}}}`
	files := map[string][]byte{
		manualsSite + "manuals.json": []byte(idx),
		"https://github.com/ha1tch/zenzx/releases/download/v0.52.0/zenzx-0.52.0-debugging.pdf": pdf,
		// 0.51.1's release has the manual alone, as it was published
		"https://github.com/ha1tch/zenzx/releases/download/v0.51.1/zenzx-0.51.1-manual.pdf": []byte("%PDF-1.4\n"),
	}
	asked := map[string]string{}
	path, got, err := fetchManual(context.Background(), "0.51.1", "debugging", dir, fakeFetch(files, asked))
	if err != nil {
		t.Fatal(err)
	}
	if got != "0.52.0" || path != filepath.Join(dir, "zenzx-0.52.0-debugging.pdf") {
		t.Errorf("fell back to %s at %s", got, path)
	}
	if asked[files_key(files, "0.52.0-debugging")] != hex.EncodeToString(sum[:]) {
		t.Errorf("the fallback was fetched with SHA-256 %q, want the page's, lower-cased", asked[files_key(files, "0.52.0-debugging")])
	}
	// a build between releases: the same fallback
	if _, got, err := fetchManual(context.Background(), "0.51.1-3-gabc1234", "debugging", dir, fakeFetch(files, asked)); err != nil || got != "0.52.0" {
		t.Errorf("a dev build: %s, %v", got, err)
	}
	// the page has no scripts manual: an error that names both failures
	if _, _, err := fetchManual(context.Background(), "0.51.1", "scripts", dir, fakeFetch(files, asked)); err == nil || !strings.Contains(err.Error(), "no scripts manual on the page") {
		t.Errorf("a slug the page lacks: %v", err)
	}
	// what is in the folder is found, newest first
	if err := os.WriteFile(filepath.Join(dir, "zenzx-0.50.0-debugging.pdf"), []byte("%PDF-1.4\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if p := newestLocalManual("debugging", dir); p != path {
		t.Errorf("newestLocalManual: %q, want %q", p, path)
	}
	if p := newestLocalManual("scripts", dir); p != "" {
		t.Errorf("newestLocalManual found a scripts manual: %q", p)
	}
	if !versionLess("0.9.9", "0.10.0") || versionLess("1.0.0", "0.99.99") {
		t.Error("versionLess does not order numerically")
	}
}

// files_key is the one URL in files that has needle in it.
func files_key(files map[string][]byte, needle string) string {
	for k := range files {
		if strings.Contains(k, needle) {
			return k
		}
	}
	return ""
}

func TestChecksumFor(t *testing.T) {
	list := "aaaa  one.pdf\n" + strings.Repeat("b", 64) + " *two.pdf\n" + strings.Repeat("C", 64) + "  three.pdf\n"
	if got := checksumFor(list, "two.pdf"); got != strings.Repeat("b", 64) {
		t.Errorf("two.pdf: %q", got)
	}
	if got := checksumFor(list, "three.pdf"); got != strings.Repeat("c", 64) {
		t.Errorf("three.pdf is not lower-cased: %q", got)
	}
	if got := checksumFor(list, "one.pdf"); got != "" {
		t.Errorf("a line with no SHA-256 was taken: %q", got)
	}
	if got := checksumFor(list, "none.pdf"); got != "" {
		t.Errorf("a missing name: %q", got)
	}
}
