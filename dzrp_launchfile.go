// Copyright (c) 2026 haitch
// Licensed under the Apache License, Version 2.0

package zenzx

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// Writing the DeZog configuration into a project's .vscode/launch.json, so the developer does
// not paste: -dzrp-config DIR (and the menu's folder picker) merge ZenZX's one-per-machine
// configurations into DIR/.vscode/launch.json, replacing only the entries ZenZX wrote before
// (recognised by their name, launchName) and keeping every other entry -- another extension's,
// the developer's own -- byte for byte, comments included. The values a project can supply are
// read from DIR (projectHints): its SLD, the binary beside it, and the entry and stack labels.

// launchFileRel is where VS Code reads launch configurations, relative to the project folder.
const launchFileRel = ".vscode/launch.json"

// projectHints fills a launchHints from a project folder: the one .sld in it (two or more, or
// none, leaves the placeholder), the .bin of the same base name if it exists, the label at the
// lowest address in the SLD as the entry point, and a label whose name contains "stack" as the
// top of stack (the highest such label, since the top is the highest address). Everything not
// found stays empty, which the configuration prints as a placeholder with a comment.
func projectHints(dir string) launchHints {
	var h launchHints
	slds, _ := filepath.Glob(filepath.Join(dir, "*.sld"))
	if len(slds) != 1 {
		return h
	}
	h.sld = filepath.Base(slds[0])
	base := strings.TrimSuffix(slds[0], filepath.Ext(slds[0]))
	if _, err := os.Stat(base + ".bin"); err == nil {
		h.bin = filepath.Base(base) + ".bin"
	}
	labels := sldLabels(slds[0])
	if len(labels) == 0 {
		return h
	}
	sort.Slice(labels, func(i, j int) bool { return labels[i].addr < labels[j].addr })
	h.exec = labels[0].name
	for _, l := range labels { // ascending, so the last match is the highest
		if strings.Contains(strings.ToLower(l.name), "stack") {
			h.stack = l.name
		}
	}
	return h
}

// sldLabel is a label record of an sjasmplus SLD file: name and address.
type sldLabel struct {
	name string
	addr int
}

// sldLabels reads the L records of an SLD file (sjasmplus's, as zenas and zendis write it):
// `file|line|deffile|defline|page|value|L|,name[,,traits]`. Anything else is skipped.
func sldLabels(path string) []sldLabel {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	var out []sldLabel
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fields := strings.Split(sc.Text(), "|")
		if len(fields) < 8 || fields[6] != "L" {
			continue
		}
		addr, err := strconv.Atoi(fields[5])
		if err != nil {
			continue
		}
		data := strings.Split(fields[7], ",")
		if len(data) < 2 || data[1] == "" {
			continue
		}
		out = append(out, sldLabel{name: data[1], addr: addr})
	}
	return out
}

// writeLaunchFile merges the running machines' configurations into dir/.vscode/launch.json,
// creating the folder and the file when absent, and returns the file's path. The project's own
// values come from dir (projectHints).
func writeLaunchFile(dir, host string, ports []int, models []string) (string, error) {
	path := filepath.Join(dir, filepath.FromSlash(launchFileRel))
	entries := launchEntries(host, ports, models, projectHints(dir))
	existing, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return "", err
	}
	var out string
	if len(existing) == 0 {
		out = launchJSONWith(host, ports, models, projectHints(dir))
	} else {
		out, err = mergeLaunchJSON(string(existing), entries)
		if err != nil {
			return "", fmt.Errorf("%s: %w", path, err)
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(path, []byte(out), 0o644); err != nil {
		return "", err
	}
	return path, nil
}

// mergeLaunchJSON puts entries into the "configurations" array of an existing launch.json
// text, replacing the entries whose name launchNameRe matches (ZenZX's own from an earlier
// run) and keeping every other one as it is. The text outside the array is untouched; inside
// it, each kept entry is copied verbatim (its own comments included); only the whitespace and
// comments between entries are not kept. The file is JSON with comments, which is why this is a
// scanner over the text and not a JSON round trip: a round trip would drop every comment and
// reorder every key of every other extension's configuration.
func mergeLaunchJSON(text string, entries []string) (string, error) {
	arrStart, arrEnd, err := findConfigurationsArray(text)
	if err != nil {
		return "", err
	}
	// The objects of the array, as byte ranges.
	var kept []string
	for _, obj := range topLevelObjects(text[arrStart+1 : arrEnd]) {
		if launchNameRe.MatchString(jsonStringValue(obj, "name")) {
			continue
		}
		kept = append(kept, strings.TrimSpace(obj))
	}
	all := append([]string{}, entries...)
	for _, k := range kept {
		all = append(all, "    "+k)
	}
	var b strings.Builder
	b.WriteString(text[:arrStart+1])
	b.WriteString("\n")
	b.WriteString(strings.Join(all, ",\n"))
	b.WriteString("\n  ")
	b.WriteString(text[arrEnd:])
	return b.String(), nil
}

// findConfigurationsArray returns the offsets of the `[` and the matching `]` of the top-level
// "configurations" key, or an error when the text has none.
func findConfigurationsArray(text string) (int, int, error) {
	i := indexOutsideStrings(text, `"configurations"`)
	if i < 0 {
		return 0, 0, fmt.Errorf("launch.json has no \"configurations\" key")
	}
	j := strings.Index(text[i:], "[")
	if j < 0 {
		return 0, 0, fmt.Errorf("launch.json: \"configurations\" is not an array")
	}
	start := i + j
	end := matchBracket(text, start)
	if end < 0 {
		return 0, 0, fmt.Errorf("launch.json: unbalanced \"configurations\" array")
	}
	return start, end, nil
}

// indexOutsideStrings is strings.Index for a token that must not be inside a JSON string or a
// comment.
func indexOutsideStrings(text, token string) int {
	for i := 0; i < len(text); {
		switch {
		case strings.HasPrefix(text[i:], token): // before the string case: the token is itself quoted
			return i
		case text[i] == '"':
			i = skipString(text, i)
		case strings.HasPrefix(text[i:], "//"):
			i = skipLineComment(text, i)
		case strings.HasPrefix(text[i:], "/*"):
			i = skipBlockComment(text, i)
		default:
			i++
		}
	}
	return -1
}

// matchBracket returns the offset of the bracket closing the one at open, skipping strings and
// comments, or -1.
func matchBracket(text string, open int) int {
	depth := 0
	for i := open; i < len(text); {
		switch {
		case text[i] == '"':
			i = skipString(text, i)
			continue
		case strings.HasPrefix(text[i:], "//"):
			i = skipLineComment(text, i)
			continue
		case strings.HasPrefix(text[i:], "/*"):
			i = skipBlockComment(text, i)
			continue
		case text[i] == '[' || text[i] == '{':
			depth++
		case text[i] == ']' || text[i] == '}':
			depth--
			if depth == 0 {
				return i
			}
		}
		i++
	}
	return -1
}

// topLevelObjects returns the `{...}` objects directly inside an array's text (without its
// brackets), each as its own text.
func topLevelObjects(inner string) []string {
	var out []string
	for i := 0; i < len(inner); {
		switch {
		case inner[i] == '"':
			i = skipString(inner, i)
		case strings.HasPrefix(inner[i:], "//"):
			i = skipLineComment(inner, i)
		case strings.HasPrefix(inner[i:], "/*"):
			i = skipBlockComment(inner, i)
		case inner[i] == '{':
			end := matchBracket(inner, i)
			if end < 0 {
				return out
			}
			out = append(out, inner[i:end+1])
			i = end + 1
		default:
			i++
		}
	}
	return out
}

// jsonStringValue returns the string value of key in an object's text, or "" when absent or
// not a string. Nested objects are not searched: a "name" inside a nested object is not the
// configuration's name.
func jsonStringValue(obj, key string) string {
	needle := `"` + key + `"`
	depth := 0
	for i := 0; i < len(obj); {
		switch {
		case obj[i] == '"':
			if depth == 1 && strings.HasPrefix(obj[i:], needle) {
				j := i + len(needle)
				for j < len(obj) && (obj[j] == ' ' || obj[j] == '\t' || obj[j] == '\n' || obj[j] == '\r') {
					j++
				}
				if j < len(obj) && obj[j] == ':' {
					j++
					for j < len(obj) && (obj[j] == ' ' || obj[j] == '\t' || obj[j] == '\n' || obj[j] == '\r') {
						j++
					}
					if j < len(obj) && obj[j] == '"' {
						end := skipString(obj, j)
						s, err := strconv.Unquote(obj[j:end])
						if err == nil {
							return s
						}
						return ""
					}
				}
			}
			i = skipString(obj, i)
		case strings.HasPrefix(obj[i:], "//"):
			i = skipLineComment(obj, i)
		case strings.HasPrefix(obj[i:], "/*"):
			i = skipBlockComment(obj, i)
		case obj[i] == '{' || obj[i] == '[':
			depth++
			i++
		case obj[i] == '}' || obj[i] == ']':
			depth--
			i++
		default:
			i++
		}
	}
	return ""
}

// skipString returns the offset after the JSON string starting at i (a quote), honouring
// backslash escapes; an unterminated string ends the text.
func skipString(text string, i int) int {
	for j := i + 1; j < len(text); j++ {
		switch text[j] {
		case '\\':
			j++
		case '"':
			return j + 1
		}
	}
	return len(text)
}

func skipLineComment(text string, i int) int {
	if j := strings.IndexByte(text[i:], '\n'); j >= 0 {
		return i + j
	}
	return len(text)
}

func skipBlockComment(text string, i int) int {
	if j := strings.Index(text[i+2:], "*/"); j >= 0 {
		return i + 2 + j + 2
	}
	return len(text)
}
