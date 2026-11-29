// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package zenzx

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// stripComments drops // and /* */ comments outside strings, so a launch.json (JSON with
// comments) can be parsed as JSON.
func stripComments(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		switch {
		case s[i] == '"':
			j := skipString(s, i)
			b.WriteString(s[i:j])
			i = j
		case strings.HasPrefix(s[i:], "//"):
			i = skipLineComment(s, i)
		case strings.HasPrefix(s[i:], "/*"):
			i = skipBlockComment(s, i)
		default:
			b.WriteByte(s[i])
			i++
		}
	}
	return b.String()
}

// configNames parses a launch.json text and returns its configurations' names in order.
func configNames(t *testing.T, text string) []string {
	t.Helper()
	var doc struct {
		Configurations []map[string]any `json:"configurations"`
	}
	if err := json.Unmarshal([]byte(stripComments(text)), &doc); err != nil {
		t.Fatalf("launch.json is not valid JSON once its comments are dropped: %v\n%s", err, text)
	}
	var names []string
	for _, c := range doc.Configurations {
		n, _ := c["name"].(string)
		names = append(names, n)
	}
	return names
}

// A merge into a launch.json that belongs to someone else keeps their entries byte for byte --
// another extension's configuration with its comments and odd formatting, before and after
// ours -- replaces only the entries ZenZX wrote before, and never adds a compound.
func TestMergeLaunchJSONKeepsOtherEntries(t *testing.T) {
	existing := `{
  // the developer's own file, with comments VS Code accepts
  "version": "0.2.0",
  "configurations": [
    {
      "type": "node",
      "request": "launch",
      "name": "Run tests", // a trailing comment
      "program": "${workspaceFolder}/test.js",
      "args": ["--grep", "configurations"]  /* the word must not confuse the scanner */
    },
    {
      "type": "dezog", "request": "launch",
      "name": "ZenZX machine 1 (48k)",
      "remoteType": "cspect", "cspect": { "hostname": "127.0.0.1", "port": 14000 }
    },
    {
      "type": "cppdbg",
      "name": "Attach { with } braces \"and quotes\"",
      "request": "attach"
    }
  ],
  "compounds": [
    { "name": "Someone else's compound", "configurations": ["Run tests"] }
  ]
}
`
	entries := launchEntries("127.0.0.1", []int{14000, 14001}, []string{"48k", "128k"}, launchHints{})
	out, err := mergeLaunchJSON(existing, entries)
	if err != nil {
		t.Fatal(err)
	}
	names := configNames(t, out)
	want := []string{"ZenZX machine 1 (48k)", "ZenZX machine 2 (128k)", "Run tests", "Attach { with } braces \"and quotes\""}
	if strings.Join(names, "|") != strings.Join(want, "|") {
		t.Errorf("configurations after merge: %q, want %q", names, want)
	}
	for _, kept := range []string{
		"// the developer's own file, with comments VS Code accepts",
		`"name": "Run tests", // a trailing comment`,
		`"args": ["--grep", "configurations"]  /* the word must not confuse the scanner */`,
		`"name": "Someone else's compound"`,
	} {
		if !strings.Contains(out, kept) {
			t.Errorf("merge lost %q:\n%s", kept, out)
		}
	}
	if strings.Count(out, `"compounds"`) != 1 || strings.Contains(out, "ZenZX: all machines") {
		t.Errorf("merge changed the compounds:\n%s", out)
	}
	// A second merge is a no-op in names: ours replaced, theirs kept, nothing duplicated.
	again, err := mergeLaunchJSON(out, entries)
	if err != nil {
		t.Fatal(err)
	}
	if n := configNames(t, again); strings.Join(n, "|") != strings.Join(want, "|") {
		t.Errorf("second merge: %q, want %q", n, want)
	}
}

// writeLaunchFile creates .vscode/launch.json in an empty project with the project's own values
// filled from its SLD, and a second run into the same file replaces ZenZX's entries only.
func TestWriteLaunchFileFillsFromProject(t *testing.T) {
	dir := t.TempDir()
	sld := "|SLD.data.version|1\n" +
		"prog.asm|14||0|0|32768|L|,main,,+used\n" +
		"prog.asm|60||0|0|32820|L|,RESULT,\n" +
		"prog.asm|63||0|0|32821|L|,STACKBOT,\n" +
		"prog.asm|64||0|0|32885|L|,MYSTACK,,+used\n" +
		"prog.asm|15||0|0|32768|T|\n"
	if err := os.WriteFile(filepath.Join(dir, "prog.sld"), []byte(sld), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "prog.bin"), []byte{0}, 0o644); err != nil {
		t.Fatal(err)
	}
	path, err := writeLaunchFile(dir, "127.0.0.1", []int{14000}, []string{"48k"})
	if err != nil {
		t.Fatal(err)
	}
	if path != filepath.Join(dir, ".vscode", "launch.json") {
		t.Errorf("written to %s", path)
	}
	text, _ := os.ReadFile(path)
	for _, want := range []string{
		`"sjasmplus": [{ "path": "prog.sld" }]`,
		`"loadObjs": [{ "path": "prog.bin", "start": "main" }]`,
		`"execAddress": "main"`,
		`"topOfStack": "MYSTACK"`, // the highest label with "stack" in it, not STACKBOT
	} {
		if !strings.Contains(string(text), want) {
			t.Errorf("launch.json lacks %s:\n%s", want, text)
		}
	}
	if strings.Contains(string(text), "prog.sna") {
		t.Errorf("the placeholder comments were printed although the values were found:\n%s", text)
	}
	if n := configNames(t, string(text)); len(n) != 1 || n[0] != "ZenZX machine 1 (48k)" {
		t.Errorf("configurations: %q", n)
	}

	// Rerun with two machines: the file is merged, not duplicated.
	if _, err := writeLaunchFile(dir, "127.0.0.1", []int{14000, 14001}, []string{"48k", "128k"}); err != nil {
		t.Fatal(err)
	}
	text, _ = os.ReadFile(path)
	if n := configNames(t, string(text)); strings.Join(n, "|") != "ZenZX machine 1 (48k)|ZenZX machine 2 (128k)" {
		t.Errorf("after the second write: %q", n)
	}
}

// With no SLD, or more than one, the configuration keeps its placeholders and their comments.
func TestProjectHintsPlaceholdersWithoutOneSLD(t *testing.T) {
	dir := t.TempDir()
	if h := projectHints(dir); h != (launchHints{}) {
		t.Errorf("empty folder gave hints %+v", h)
	}
	for _, n := range []string{"a.sld", "b.sld"} {
		if err := os.WriteFile(filepath.Join(dir, n), []byte("|SLD.data.version|1\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if h := projectHints(dir); h != (launchHints{}) {
		t.Errorf("two SLDs gave hints %+v", h)
	}
	text := launchJSONWith("127.0.0.1", []int{14000}, nil, launchHints{})
	if !strings.Contains(text, "// Labels and source lines") || !strings.Contains(text, `"path": "prog.sld"`) {
		t.Errorf("placeholders missing:\n%s", text)
	}
}
