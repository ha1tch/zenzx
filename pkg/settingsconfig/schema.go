package settingsconfig

import (
	qf "github.com/ha1tch/queryfy"
	"github.com/ha1tch/queryfy/builders"
)

// MaxDisplayScale mirrors the display package's own MaxMultiplier --
// duplicated as a constant here rather than imported, since this
// package deliberately has no dependency on the GUI display layer
// (see the package doc comment for Theme/Font's own reasoning). Kept
// in sync by the two call sites that matter both being covered by
// tests: TestSchemaMaxDisplayScaleMatchesDisplayPackage in this
// package, and the display package's own MaxMultiplier tests.
const MaxDisplayScale = 5

// Schema builds the schema for settings.json, given the closed sets
// of valid theme and font names a "theme"/"font" field's own value
// must be one of.
func Schema(validThemes, validFonts []string) qf.Schema {
	return builders.Object().
		Field("version", builders.Number().Integer().Min(1).Required()).
		Field("theme", builders.String().Enum(validThemes...).Required()).
		Field("font", builders.String().Enum(validFonts...).Required()).
		Field("fontZoom", builders.Number().Integer().Min(1).Max(3).Required()).
		Field("displayScale", builders.Number().Integer().Min(1).Max(MaxDisplayScale).Required()).
		Field("fixedMenuBar", builders.Bool().Required()).
		Field("toolbar", builders.Bool()).
		Field("dock", builders.Bool()).
		Field("multi", builders.Bool()).
		Field("stopAnimation", builders.Bool()).
		Field("tapeAutoload", builders.Bool()).
		Field("drop", builders.String().Enum("ask", "copy", "run")).
		Field("dropShift", builders.String().Enum("ask", "copy", "run")).
		Field("snapshotStart", builders.String().Enum("paused", "play")).
		Field("tapeDeck", builders.String().Enum("off", "top", "bottom")).
		Field("tapeCassette", builders.String().Enum("small", "big", "hidden")).
		Field("escape", builders.String().Enum("off", "close", "query", "on")).
		Field("microdigital", builders.String().Enum("spanish", "portuguese")).
		Field("debuggerColours", builders.String().Enum(DebugColoursWords...)).
		Field("debuggerLineGap", builders.Number().Integer().Min(0).Max(MaxDebugLineGap)).
		Field("debuggerRunBudget", builders.Number().Integer().Min(1).Max(MaxDebugBudget)).
		Field("vscodeCommand", builders.String()).
		Field("recentSnapshots", builders.Array().Of(builders.String().MinLength(1)).MaxItems(100)).
		Field("recentFiles", builders.Array().Of(builders.String().MinLength(1)).MaxItems(100)).
		Field("recentTapes", builders.Array().Of(builders.String().MinLength(1)).MaxItems(100)).
		Field("openFolder", builders.String().MinLength(1)).
		Field("diskFolder", builders.String().MinLength(1)).
		Field("fileDialog", builders.Object().
			Field("hidden", builders.Bool()).
			Field("details", builders.Bool()).
			Field("sort", builders.String().Enum(FileSortWords...)).
			Field("descending", builders.Bool()))
}
