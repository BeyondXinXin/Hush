// Package theme holds Hush's One Dark Pro palette and workbench dimensions.
package theme

import (
	"fmt"

	"github.com/BeyondXinXin/Hush/internal/mygo/ui"

	"github.com/BeyondXinXin/Hush/internal/fonts"
)

// Palette is one appearance's colors.
type Palette struct {

	// Base fills the editor and the docks; Chrome the title bar, tab
	// bar and status bar; Elev popovers, inputs and cards.
	Base, Chrome, Elev ui.Color
	// Line is the hairline between regions; Guide the indent guides of trees.
	Line, Guide ui.Color
	// Text is primary text, Text2 secondary, Text3 tertiary (hints,
	// placeholders, idle icons).
	Text, Text2, Text3                    ui.Color
	TabText, TabIndicator, BreadcrumbText ui.Color
	TreeSelection                         ui.Color
	// Hover is the translucent gray behind what the pointer is over.
	Hover ui.Color
	// Select is the translucent accent behind selected rows and text.
	Select ui.Color
	// CurLine tints the editor's current line.
	CurLine ui.Color
	// Accent is the brand amber: carets, focus, primary buttons, badges.
	Accent ui.Color
	// AccentText is the accent dark or light enough for text and icons, as
	// a selected navigation icon.
	AccentText ui.Color
	// OnAccent is text on the accent.
	OnAccent ui.Color
	// Added, Modified and Deleted color file comparisons and diagnostics.
	Added, Modified, Deleted ui.Color
	// ErrSoft is the faint fill behind inline errors.
	ErrSoft ui.Color
	// Warning colors warnings; WarnSoft is the faint fill behind inline warnings.
	Warning, WarnSoft ui.Color
	// Info colors informational diagnostics; InfoSoft is their faint fill.
	Info, InfoSoft ui.Color
	// Hint colors hint diagnostics; HintSoft is their faint fill.
	Hint, HintSoft ui.Color
	// Shadow tints shadows.
	Shadow ui.Color
	// Syntax colors code.
	Syntax Syntax
	// ANSI holds the 16 terminal colors for this palette.
	ANSI ANSI
}

// Syntax is the colors of code, by the kind of token.
type Syntax struct {
	Keyword, Function, Type, String, Number, Comment, Punct, Field ui.Color
}

// One Dark Pro by binaryify, version 3.20.7 (MIT).
var oneDarkPro = Palette{
	Base:           ui.Hex("#282c34"),
	Chrome:         ui.Hex("#282c34"),
	Elev:           ui.Hex("#21252b"),
	Line:           ui.Hex("#3e4452"),
	Guide:          ui.Hex("#3b4048"),
	Text:           ui.Hex("#abb2bf"),
	Text2:          ui.Hex("#abb2bf"),
	Text3:          ui.Hex("#495162"),
	TabText:        ui.Hex("#d7dae0"),
	TabIndicator:   ui.Hex("#b4b4b4"),
	BreadcrumbText: ui.Hex("#abacad"),
	TreeSelection:  ui.Hex("#323842"),
	Hover:          ui.Hex("#2c313a"),
	Select:         ui.Hex("#67769660"),
	CurLine:        ui.Hex("#2c313c"),
	Accent:         ui.Hex("#3e4452"),
	AccentText:     ui.Hex("#61afef"),
	OnAccent:       ui.Hex("#abb2bf"),
	Added:          ui.Hex("#109868"),
	Modified:       ui.Hex("#948b60"),
	Deleted:        ui.Hex("#9a353d"),
	ErrSoft:        ui.Hex("#9a353d1a"),
	Warning:        ui.Hex("#d19a66"),
	WarnSoft:       ui.Hex("#d19a661f"),
	Info:           ui.Hex("#9b936b"),
	InfoSoft:       ui.Hex("#9b936b1f"),
	Hint:           ui.Hex("#abb2bf"),
	HintSoft:       ui.Hex("#2c313c"),
	Shadow:         ui.Hex("#23252c"),
	Syntax: Syntax{
		Keyword:  ui.Hex("#c678dd"),
		Function: ui.Hex("#61afef"),
		Type:     ui.Hex("#e5c07b"),
		String:   ui.Hex("#98c379"),
		Number:   ui.Hex("#d19a66"),
		Comment:  ui.Hex("#7f848e"),
		Punct:    ui.Hex("#abb2bf"),
		Field:    ui.Hex("#e06c75"),
	},
	ANSI: ANSI{
		ui.Hex("#3f4451"),
		ui.Hex("#e05561"),
		ui.Hex("#8cc265"),
		ui.Hex("#d18f52"),
		ui.Hex("#4aa5f0"),
		ui.Hex("#c162de"),
		ui.Hex("#42b3c2"),
		ui.Hex("#d7dae0"),
		ui.Hex("#4f5666"),
		ui.Hex("#ff616e"),
		ui.Hex("#a5e075"),
		ui.Hex("#f0a45d"),
		ui.Hex("#4dc4ff"),
		ui.Hex("#de73ff"),
		ui.Hex("#4cd1e0"),
		ui.Hex("#e6e6e6"),
	},
}

// Sizes of the workbench's regions, in DIPs.
const (
	WindowWidth     = 1280
	WindowHeight    = 800
	WindowMinWidth  = 720
	WindowMinHeight = 480
	WindowOffset    = 24

	TitleBarHeight          = 32 // shared with the native window controls
	TabBarHeight    float32 = 32
	PathBarHeight   float32 = 22
	StatusBarHeight float32 = 26
	DockHeadHeight  float32 = 40
	PanelHeadHeight float32 = 31
	TreeRowHeight   float32 = 24
	BannerHeight    float32 = 34

	TitleLogoSize float32 = 16

	LeftPanelWidth float32 = 280
	LeftPanelMin   float32 = 200
	LeftPanelMax   float32 = 600

	BottomPanelHeight float32 = 200
	BottomPanelMin    float32 = 100
	// BottomPanelEditorMin is the room the editor keeps above the bottom
	// panel.
	BottomPanelEditorMin float32 = 120
)

// Sizes of components, in DIPs.
const (
	IconSize          float32 = 15
	IconSmall         float32 = 13
	IconButtonSmall   float32 = 24
	IconButtonRegular float32 = 26
	FileIconSize      float32 = 16
	TabIconSize       float32 = 16
	EmptyIconSize     float32 = 28
	AboutLogoSize     float32 = 64

	BadgeHeight float32 = 13
	BadgeRing   float32 = 2

	TabHeight              = TabBarHeight
	TabCloseSize   float32 = 18
	TabCloseOffset         = (TabHeight - TabCloseSize) / 2
	SeparatorH     float32 = 16
	PillHeight     float32 = 22
	StatusItemH    float32 = 20
	SplitterGrip   float32 = 7
	Hairline       float32 = 1
	KbdBottomWidth float32 = 2
	DotSize        float32 = 7

	// Tab titles are measured to fit, up to TabTitleMax.
	TabMinWidth float32 = 72
	TabTitleMax float32 = 200

	// Markdown preview reading container and split defaults.
	MarkdownMaxWidth       float32 = 820
	MarkdownPadX           float32 = 32
	MarkdownPadY           float32 = 24
	MarkdownSplitDefault   float32 = 50
	MarkdownLineHeight     float32 = 1.6
	MarkdownCodeLineHeight float32 = 1.45
	MarkdownCodeSize       float32 = 0.875
	MarkdownBlockSpacing   float32 = 0.85
	MarkdownItemSpacing    float32 = 0.3
	MarkdownListIndent     float32 = 1.6
	MarkdownQuoteBarWidth  float32 = 3
	MarkdownCodeBlockPad   float32 = 0.85
	MarkdownTablePadX      float32 = 0.65
	MarkdownTablePadY      float32 = 0.45
	MarkdownTableMaxCol    float32 = 24

	// Overflow and status bar popup menus.
	TabOverflowMenuWidth float32 = 300
	TabOverflowMaxHeight float32 = 380
	StatusMenuMaxHeight  float32 = 320

	// A tree row: the inset before its first level, each level's indent,
	// the chevron's box and where the guide of a level runs in it.
	TreeInset   float32 = 12
	TreeIndent  float32 = 18
	TreeChevron float32 = 14
	TreeGuideX  float32 = 7
	// TreeInputHeight is the inline input of a tree row.
	TreeInputHeight float32 = 20

	PathIconSize float32 = 16

	ButtonHeight      float32 = 28
	ButtonSmallHeight float32 = 22
	// ScrimAlpha dims the window behind a dialog, in the shadow color.
	ScrimAlpha float32 = 0.28
	// TreeDotAlpha fades the dot of a folder of the tree with changes.
	TreeDotAlpha float32 = 0.6
	DialogWidth  float32 = 420
	// DialogListMax is the height the list of files in a dialog scrolls
	// past.
	DialogListMax         float32 = 160
	NoticeWidth           float32 = 340
	MediaControlsMaxWidth float32 = 640

	SettingsRowHeight float32 = 30

	// The search view: the rows of the query box, its toggles (Aa, ab,
	// .*), the include and exclude chips, a file's row and a match's, the
	// column of line numbers, and the count of a file's matches.
	SearchBoxRow     float32 = 30
	SearchToggleH    float32 = 20
	SearchToggleW    float32 = 22
	ChipHeight       float32 = 22
	SearchFileRow    float32 = 26
	SearchHitRow     float32 = 22
	SearchLineNo     float32 = 36
	CountHeight      float32 = 16
	SearchInputIcon  float32 = 14
	SearchFilterRowH float32 = 26

	// The settings page: the width of its categories, the widest its
	// content grows, and the width of an item's control.
	SettingsNavWidth   float32 = 184
	SettingsContentMax float32 = 720
	SettingControl     float32 = 240
	SettingsSearchH    float32 = 30
	SettingsNavItemH   float32 = 28
	KeyActionWidth     float32 = 260

	// The color theme gallery in Settings > Appearance.

	// Custom-drawn popup and context menus, and the system font picker.
	MenuMinWidth     float32 = 200
	MenuMaxWidth     float32 = 340
	MenuRowHeight    float32 = 28
	MenuHeaderHeight float32 = 24
	MenuIconCol      float32 = 16
	MenuSearchHeight float32 = 30
	MenuMaxHeight    float32 = 360
	FontPickerWidth  float32 = 280
	FontPickerMax    float32 = 320

	// Scrollbar metrics and trailing content gutter, in DIPs.
	// ScrollbarGutter reserves room along the trailing edge of vertically
	// scrollable containers so right-aligned shortcuts, badges, icons, and
	// action buttons never collide with the overlay scrollbar thumb.
	ScrollbarTrackWidth float32 = 10
	ScrollbarThumbWidth float32 = 5
	ScrollbarMinLength  float32 = 24
	ScrollbarGutter     float32 = 14

	// The branch picker, which opens under the branch switcher: its width
	// and the height its list scrolls past.

	// Completion, hover, definition picker, and problems panel metrics.
	CompletionListWidth float32 = 360
	CompletionDocWidth  float32 = 300
	CompletionListMax   float32 = 224
	CompletionDocMax    float32 = 260
	CompletionIconSize  float32 = 14
	HoverMaxWidth       float32 = 460
	HoverMaxHeight      float32 = 300
	HoverDiagBarWidth   float32 = 3
	DefPickerWidth      float32 = 440
	DefPickerListMax    float32 = 240
	DefPickerRowHeight  float32 = 28
	ProblemFileRow      float32 = 26
	ProblemItemRow      float32 = 24
	ProblemLocWidth     float32 = 52
)

// Spacing, on a 4 DIP grid with the half and odd steps the workbench uses.
const (
	Space1  float32 = 1
	Space2  float32 = 2
	Space3  float32 = 3
	Space4  float32 = 4
	Space5  float32 = 5
	Space6  float32 = 6
	Space7  float32 = 7
	Space8  float32 = 8
	Space10 float32 = 10
	Space12 float32 = 12
	Space14 float32 = 14
	Space16 float32 = 16
	Space20 float32 = 20
	Space24 float32 = 24
)

// Radii.
const (
	RadiusXS float32 = 3 // highlights of matches in text
	// RadiusCheck rounds check boxes.
	RadiusCheck float32 = 4
	RadiusS     float32 = 5 // tree rows, small buttons
	RadiusM     float32 = 7 // capsule tabs, buttons, inputs
	RadiusL     float32 = 9 // cards, popovers
	RadiusXL    float32 = 12
	// RadiusFull rounds a box into a pill.
	RadiusFull float32 = 999
)

// Font sizes.
const (
	FontTitle        float32 = 15 // empty states and dialog headings
	FontBody         float32 = 13 // dock titles, MyGo's controls
	FontUI           float32 = 12.5
	FontSmall        float32 = 12
	FontCaption      float32 = 11.5
	FontKbd          float32 = 11
	FontCount        float32 = 10.5
	FontBadge        float32 = 8.5
	FontMarkdownBody float32 = 14
	FontHero         float32 = 22
	// FontHit is a search match's preview, FontLineNo its line number.
	FontHit    float32 = 12
	FontLineNo float32 = 11
	FontToggle float32 = 11
	// FontLetter is the status letter of a changed file, in the code
	// font.
	FontLetter float32 = 11
)

// Font weights.
const (
	WeightSemibold = 600
	WeightBold     = 700
)

// CodeFont is the monospaced UI font used for labels, code samples and key caps.
const CodeFont = fonts.Family + ", monospace"

const (
	EditorFontFamily         = "Consolas"
	EditorFontStack          = EditorFontFamily + ", Courier New, monospace"
	EditorLineHeight float32 = 1.35
)

// Shadow is a box shadow.
type Shadow struct {
	X, Y, Blur, Spread float32
	Alpha              float32
}

// The three shadows of the design system, and the pill's lift.
var (
	ShadowTab     = Shadow{Y: 1, Blur: 2, Alpha: 0.05}
	ShadowPill    = Shadow{Y: 1, Blur: 2, Alpha: 0.08}
	ShadowPopover = Shadow{Y: 10, Blur: 26, Alpha: 0.15}
	ShadowDialog  = Shadow{Y: 12, Blur: 32, Alpha: 0.20}
)

// On casts s on e in p's shadow color.
func (s Shadow) On(e ui.Element, p *Palette) ui.Element {
	return e.Shadow(s.X, s.Y, s.Blur, s.Spread, p.Shadow.Alpha(s.Alpha))
}

// Current returns Hush's fixed One Dark Pro palette.
func Current() *Palette { return &oneDarkPro }

// MyGo returns a MyGo theme in p's colors, so that MyGo's own controls
// (menus, tooltips, inputs, scroll bars, focus rings) match the workbench.
// It follows the desktop's contrast and text size, but keeps the brand
// accent over the desktop's.
func MyGo(p *Palette, prefs ui.Preferences) *ui.Theme {
	base := ui.DarkTheme()
	prefs.Accent = ui.Color{}
	t := base.WithPreferences(prefs).WithAccent(p.Accent)
	t.Background = p.Base
	t.Surface = p.Elev
	t.SurfaceHover = p.Hover.Over(p.Elev)
	t.SurfacePressed = p.Hover.Over(t.SurfaceHover)
	t.Border = p.Line
	t.Text = p.Text
	t.TextMuted = p.Text2
	t.AccentText = p.OnAccent
	t.Danger = p.Deleted
	t.Success = p.Added
	t.Warning = p.Warning
	t.Selection = p.Select
	t.Focus = p.Accent.Alpha(0.55)
	t.Inverse, t.InverseText = p.Text, p.Base
	t.Scrollbar = p.Text3.Alpha(0.45)
	t.ScrollbarWidth = ScrollbarThumbWidth
	t.ScrollbarStyle = ui.ScrollbarStyle{
		TrackWidth: ScrollbarTrackWidth,
		ThumbWidth: ScrollbarThumbWidth,
		MinLength:  ScrollbarMinLength,
		Thumb:      p.Text3.Alpha(0.45),
		Hover:      p.Text3.Alpha(0.70),
		Active:     p.Text3.Alpha(0.90),
	}
	t.Radius = RadiusM
	t.FontSize = FontBody
	return t
}

// WindowBackground is the Win32 surface fill before the workbench paints.
func (p *Palette) WindowBackground() string {
	return fmt.Sprintf("#%02x%02x%02x", p.Base.R, p.Base.G, p.Base.B)
}
