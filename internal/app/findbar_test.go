package app

import (
	"testing"

	"github.com/BeyondXinXin/Hush/internal/mygo/ui"
	"github.com/BeyondXinXin/Hush/internal/mygo/ui/editor"
	"github.com/BeyondXinXin/Hush/locales"
)

func TestDefaultPanelShortcutsAndFileFind(t *testing.T) {
	w, tab := makeColumnTestWorkbench("one ONE someone\none two", "line")
	t.Cleanup(w.shutdown)
	w.leftOpen = false
	v := ui.NewTester(w.View, 950, 420)
	v.Key(ui.Ctrl, ui.KeyO)
	if !w.leftOpen || w.view != viewFiles {
		t.Fatal("Ctrl+O did not show files")
	}
	v.Key(ui.Ctrl, ui.KeyO)
	if w.leftOpen {
		t.Fatal("Ctrl+O did not hide files")
	}
	v.Key(ui.Ctrl|ui.Shift, ui.KeyF)
	if !w.leftOpen || w.view != viewSearch || !v.Focused(locales.SearchPlaceholder()) {
		t.Fatal("folder search did not open with the query focused")
	}
	v.Key(ui.Ctrl|ui.Shift, ui.KeyF)
	if w.leftOpen {
		t.Fatal("folder search did not close from its input")
	}
	tab.st.Select(0, 3)
	v.Key(ui.Ctrl, ui.KeyF)
	check := func(count, index int) {
		t.Helper()
		n, i := tab.st.FindMatches()
		if n != count || n > 0 && i != index {
			t.Fatalf("find returned %d matches, current %d; want %d, %d", n, i, count, index)
		}
	}
	click := func(label string) {
		t.Helper()
		if err := v.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	check(4, 0)
	if !v.Focused("查找") || !v.HasText("第 1 项，共 4 项") {
		t.Fatalf("missing focused query or counter: %v", v.Texts())
	}
	v.Key(0, ui.KeyEnter)
	check(4, 1)
	v.Key(ui.Shift, ui.KeyEnter)
	check(4, 0)
	click("区分大小写")
	check(3, 0)
	click("全字匹配")
	check(2, 0)
	click("在选定内容中查找")
	check(1, 0)
	click("在选定内容中查找")
	click("切换替换")
	click("替换")
	v.Type("three")
	click("替换当前匹配项")
	if tab.st.Buffer.String() != "three ONE someone\none two" {
		t.Fatalf("replace wrote %q", tab.st.Buffer.String())
	}
	click("查找")
	v.Key(ui.Ctrl, ui.KeyA)
	v.Type("不存在")
	if !v.HasText("无结果") {
		t.Fatal("missing no-results feedback")
	}
	v.Key(0, ui.KeyEscape)
	if v.HasText("切换替换") || !v.Focused(tab.name()) {
		t.Fatal("Escape did not close find and return focus to the document")
	}
}

func TestFileFindRegexAndNarrowPane(t *testing.T) {
	w, tab := makeColumnTestWorkbench("中文 12\n中文 34", "line")
	t.Cleanup(w.shutdown)
	w.leftOpen = false
	v := ui.NewTester(w.View, 800, 340)
	v.Key(ui.Ctrl, ui.KeyF)
	if err := v.Click("使用正则表达式"); err != nil {
		t.Fatal(err)
	}
	v.Type("[")
	if !v.HasText("无效") {
		t.Fatalf("invalid expression feedback missing: %v", v.Texts())
	}
	v.Key(ui.Ctrl, ui.KeyA)
	v.Type("^")
	if n, _ := tab.st.FindMatches(); n != 2 {
		t.Fatalf("expected a start-of-line match on both lines, got %d. Focus=%t, texts=%v", n, v.Focused("查找"), v.Texts())
	}
	v.Key(ui.Ctrl, ui.KeyA)
	v.Type("中文 (\\d+)")
	if n, _ := tab.st.FindMatches(); n != 2 {
		t.Fatalf("expected two regex matches, got %d", n)
	}
	for _, label := range []string{"切换替换", "替换"} {
		if err := v.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	v.Type("编号 $1")
	if err := v.Click("全部替换"); err != nil {
		t.Fatal(err)
	}
	if got := tab.st.Buffer.String(); got != "编号 12\n编号 34" {
		t.Fatalf("capture replacement = %q", got)
	}
	tab.st.Run(editor.Undo)
	if got := tab.st.Buffer.String(); got != "中文 12\n中文 34" {
		t.Fatalf("replace all undo = %q", got)
	}
	v.SetSize(300, 340)
	closeButton, ok := v.Find("关闭")
	if !ok || closeButton.X < 0 || closeButton.X+closeButton.W > 300 || v.HasText("下一个匹配项") {
		t.Fatalf("find did not fit the narrow pane: close=%+v, labels=%v", closeButton, v.Texts())
	}
}
