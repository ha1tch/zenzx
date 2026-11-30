// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package zenzx

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/ha1tch/zenzx/pkg/fetch"
)

// A manual that is not beside the program is fetched, with the person's leave, from the
// release's page on GitHub into a folder of the person's own that manualDirs searches, so the
// next time it opens from there. The release's zenzx-<version>-documents.sha256 is fetched first
// and the manual checked against it; a release without that file (one made before the manuals
// were released that way) gives a manual that is only checked to be a PDF.
//
// When the program's own release has no such manual -- a release whose documents job failed, a
// release from before that manual existed, a build between releases -- the page's manuals.json
// (tools/build_site.py) names the newest release's manuals with their addresses and checksums,
// and the one for the slug is fetched instead: another version's text, said so in the notice,
// rather than nothing. A manual of any version already in the folder is opened before any of
// this (newestLocalManual).

// manualsDirEnv names the folder the manuals are downloaded to, in place of the user's
// configuration folder's zenzx/manuals (a test, or a machine where that folder is not wanted).
const manualsDirEnv = "ZENZX_MANUALS_DIR"

// manualsDir is the folder a downloaded manual goes to: zenzx/manuals under the user's
// configuration folder (nextCacheDir's), or manualsDirEnv.
func manualsDir() (string, error) {
	if d := os.Getenv(manualsDirEnv); d != "" {
		return d, nil
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "zenzx", "manuals"), nil
}

// manualsSite is the page of programs, where manuals.json is.
const manualsSite = "https://ha1tch.github.io/zenzx/"

// manualsIndex is what the page's manuals.json holds (build_site.manuals_manifest).
type manualsIndex struct {
	Version string `json:"version"`
	Manuals map[string]struct {
		File   string `json:"file"`
		URL    string `json:"url"`
		Size   int64  `json:"size"`
		SHA256 string `json:"sha256"`
	} `json:"manuals"`
}

// manualChecksumsName is the release's list of its documents' SHA-256s.
func manualChecksumsName(version string) string { return "zenzx-" + version + "-documents.sha256" }

// checksumFor reads the SHA-256 of name from a sha256sum-style list; "" when it is not listed.
func checksumFor(list, name string) string {
	sc := bufio.NewScanner(strings.NewReader(list))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) == 2 && strings.TrimPrefix(f[1], "*") == name && len(f[0]) == 64 {
			return strings.ToLower(f[0])
		}
	}
	return ""
}

// fetchFunc is fetch.File's shape: a stand-in in a test.
type fetchFunc func(context.Context, fetch.Request) (fetch.Result, error)

// fetchManual downloads the manual with this slug into dir and returns the file and the version
// it is of: this version's own from its release, checked against the release's checksum list
// when the release has one; failing that, the newest the page's manuals.json names. ctx
// cancels it. fetchFile is fetch.File, or a stand-in in a test.
func fetchManual(ctx context.Context, version, slug, dir string, fetchFile fetchFunc) (path, got string, err error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", "", err
	}
	var own error
	if releaseVersion.MatchString(version) {
		if path, err := fetchReleaseManual(ctx, version, slug, dir, fetchFile); err == nil {
			return path, version, nil
		} else {
			own = err
		}
	} else {
		own = fmt.Errorf("this build is not a release (%s), so it has no manual of its own", version)
	}
	// The newest the page names.
	path, got, err = fetchIndexedManual(ctx, slug, dir, fetchFile)
	if err != nil {
		return "", "", fmt.Errorf("%v; and the page's newest: %v", own, err)
	}
	return path, got, nil
}

// fetchIndexedManual fetches the page's manuals.json and, from it, the manual with this slug.
func fetchIndexedManual(ctx context.Context, slug, dir string, fetchFile fetchFunc) (path, got string, err error) {
	indexPath := filepath.Join(dir, "manuals.json")
	if _, err := fetchFile(ctx, fetch.Request{URLs: []string{manualsSite + "manuals.json"}, Dest: indexPath, Attempts: 2}); err != nil {
		return "", "", fmt.Errorf("manuals.json: %w", err)
	}
	b, err := os.ReadFile(indexPath)
	if err != nil {
		return "", "", err
	}
	var idx manualsIndex
	if err := json.Unmarshal(b, &idx); err != nil {
		return "", "", fmt.Errorf("manuals.json: %v", err)
	}
	m, ok := idx.Manuals[slug]
	if !ok || m.URL == "" || !releaseVersion.MatchString(idx.Version) {
		return "", "", fmt.Errorf("no %s manual on the page (release %s)", slug, idx.Version)
	}
	dest := filepath.Join(dir, manualName(idx.Version, slug))
	if _, err := fetchFile(ctx, fetch.Request{URLs: []string{m.URL}, Dest: dest, SHA256: strings.ToLower(m.SHA256)}); err != nil {
		return "", "", err
	}
	if err := checkPDF(dest); err != nil {
		return "", "", err
	}
	return dest, idx.Version, nil
}

// checkPDF says the file starts as a PDF does, and removes it when it does not.
func checkPDF(dest string) error {
	f, err := os.Open(dest)
	if err != nil {
		return err
	}
	defer f.Close()
	var head [5]byte
	if n, _ := f.Read(head[:]); n < 5 || string(head[:]) != "%PDF-" {
		f.Close()
		os.Remove(dest)
		return fmt.Errorf("what came for %s is not a PDF", filepath.Base(dest))
	}
	return nil
}

// newestLocalManual is the manual with this slug of any version in dir, the newest version
// first, or "" -- a fallback that was downloaded before, so the row opens it without asking.
func newestLocalManual(slug, dir string) string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	best, bestVer := "", ""
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasPrefix(name, "zenzx-") || !strings.HasSuffix(name, "-"+slug+".pdf") {
			continue
		}
		v := strings.TrimSuffix(strings.TrimPrefix(name, "zenzx-"), "-"+slug+".pdf")
		if !releaseVersion.MatchString(v) {
			continue
		}
		if best == "" || versionLess(bestVer, v) {
			best, bestVer = filepath.Join(dir, name), v
		}
	}
	return best
}

// versionLess orders two release versions (x.y.z) numerically.
func versionLess(a, b string) bool {
	var av, bv [3]int
	fmt.Sscanf(a, "%d.%d.%d", &av[0], &av[1], &av[2])
	fmt.Sscanf(b, "%d.%d.%d", &bv[0], &bv[1], &bv[2])
	for i := range av {
		if av[i] != bv[i] {
			return av[i] < bv[i]
		}
	}
	return false
}

// fetchReleaseManual downloads this version's own manual from its release into dir, checked
// against the release's checksum list when the release has one, and returns the file.
func fetchReleaseManual(ctx context.Context, version, slug, dir string, fetchFile fetchFunc) (string, error) {
	base := manualReleases + "/download/v" + version + "/"
	// The checksum list, when the release has it.
	sums := ""
	sumsPath := filepath.Join(dir, manualChecksumsName(version))
	if _, err := fetchFile(ctx, fetch.Request{URLs: []string{base + manualChecksumsName(version)}, Dest: sumsPath, Attempts: 1}); err == nil {
		if b, err := os.ReadFile(sumsPath); err == nil {
			sums = string(b)
		}
	}
	name := manualName(version, slug)
	dest := filepath.Join(dir, name)
	_, err := fetchFile(ctx, fetch.Request{URLs: []string{base + name}, Dest: dest, SHA256: checksumFor(sums, name)})
	if err != nil {
		return "", err
	}
	if err := checkPDF(dest); err != nil {
		return "", err
	}
	return dest, nil
}
