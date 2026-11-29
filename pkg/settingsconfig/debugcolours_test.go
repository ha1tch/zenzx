package settingsconfig

import (
	"path/filepath"
	"strings"
	"testing"
)

// A settings.json from before debuggerColours existed reads as "mocha", the word is a closed
// set (Latte, the palette's light flavour, is not in it), and the choice survives a save and a
// load.
func TestDebuggerColoursDefaultToMochaAndRoundTrip(t *testing.T) {
	var none *Settings
	if none.DebugColoursWord() != "mocha" || (&Settings{}).DebugColoursWord() != "mocha" {
		t.Error("the default is not mocha")
	}
	if (&Settings{DebugColours: "latte"}).DebugColoursWord() != "mocha" {
		t.Error("a word that is no choice does not read as the default")
	}
	for _, w := range DebugColoursWords {
		if (&Settings{DebugColours: w}).DebugColoursWord() != w {
			t.Errorf("%q does not read back", w)
		}
		ok := strings.Replace(validSettingsJSON(), `"fixedMenuBar": false`, `"fixedMenuBar": false, "debuggerColours": "`+w+`"`, 1)
		if _, err := parseAndValidate([]byte(ok), testThemes, testFonts); err != nil {
			t.Errorf(`"debuggerColours": %q refused: %v`, w, err)
		}
	}
	bad := strings.Replace(validSettingsJSON(), `"fixedMenuBar": false`, `"fixedMenuBar": false, "debuggerColours": "latte"`, 1)
	if _, err := parseAndValidate([]byte(bad), testThemes, testFonts); err == nil {
		t.Error(`"debuggerColours": "latte" was accepted`)
	}
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := Save(path, &Settings{Version: 1, Theme: "Dark", Font: "Sinclair", FontZoom: 1,
		DisplayScale: 2, DebugColours: "off"}); err != nil {
		t.Fatal(err)
	}
	res, err := Load(path, []byte(validSettingsJSON()), testThemes, testFonts)
	if err != nil || !res.FromDisk {
		t.Fatalf("the saved file was refused: %v %s", err, res.Warning)
	}
	if res.Settings.DebugColoursWord() != "off" {
		t.Errorf("read back %q", res.Settings.DebugColoursWord())
	}
}
