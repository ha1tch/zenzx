package settingsconfig

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// A settings.json from before the debugger's numbers existed reads as no room between the lines
// and a run budget of 20 million; each is a whole number within its range and nothing else; and
// both survive a save and a load.
func TestDebuggerLineGapAndRunBudgetDefaultsRangesAndRoundTrip(t *testing.T) {
	var none *Settings
	if none.DebugLineGapPixels() != 0 || (&Settings{}).DebugLineGapPixels() != 0 {
		t.Error("the default line gap is not 0")
	}
	if none.DebugBudgetMillions() != DefaultDebugBudget || (&Settings{}).DebugBudgetMillions() != DefaultDebugBudget || DefaultDebugBudget != 20 {
		t.Error("the default run budget is not 20 million")
	}
	if (&Settings{DebugLineGap: 99}).DebugLineGapPixels() != MaxDebugLineGap || (&Settings{DebugLineGap: -1}).DebugLineGapPixels() != 0 || MaxDebugLineGap != 10 {
		t.Error("a line gap out of range is not brought into 0 to 10")
	}
	if (&Settings{DebugBudget: 5000}).DebugBudgetMillions() != MaxDebugBudget || (&Settings{DebugBudget: -4}).DebugBudgetMillions() != 1 {
		t.Error("a run budget out of range is not brought into 1 to the most")
	}

	with := func(field, value string) string {
		return strings.Replace(validSettingsJSON(), `"fixedMenuBar": false`, `"fixedMenuBar": false, "`+field+`": `+value, 1)
	}
	for _, c := range []struct {
		field, value string
		ok           bool
	}{
		{"debuggerLineGap", "0", true}, {"debuggerLineGap", "10", true}, {"debuggerLineGap", "4", true},
		{"debuggerLineGap", "11", false}, {"debuggerLineGap", "-1", false}, {"debuggerLineGap", "2.5", false}, {"debuggerLineGap", `"2"`, false},
		{"debuggerRunBudget", "1", true}, {"debuggerRunBudget", "20", true}, {"debuggerRunBudget", fmt.Sprint(MaxDebugBudget), true},
		{"debuggerRunBudget", "0", false}, {"debuggerRunBudget", fmt.Sprint(MaxDebugBudget + 1), false}, {"debuggerRunBudget", "1.5", false},
	} {
		_, err := parseAndValidate([]byte(with(c.field, c.value)), testThemes, testFonts)
		if c.ok && err != nil {
			t.Errorf(`"%s": %s refused: %v`, c.field, c.value, err)
		}
		if !c.ok && err == nil {
			t.Errorf(`"%s": %s was accepted`, c.field, c.value)
		}
	}

	path := filepath.Join(t.TempDir(), "settings.json")
	if err := Save(path, &Settings{Version: 1, Theme: "Dark", Font: "Sinclair", FontZoom: 1,
		DisplayScale: 2, DebugLineGap: 7, DebugBudget: 3}); err != nil {
		t.Fatal(err)
	}
	res, err := Load(path, []byte(validSettingsJSON()), testThemes, testFonts)
	if err != nil || !res.FromDisk {
		t.Fatalf("the saved file was refused: %v %s", err, res.Warning)
	}
	if res.Settings.DebugLineGapPixels() != 7 || res.Settings.DebugBudgetMillions() != 3 {
		t.Errorf("read back a line gap of %d and a budget of %d", res.Settings.DebugLineGapPixels(), res.Settings.DebugBudgetMillions())
	}
}
