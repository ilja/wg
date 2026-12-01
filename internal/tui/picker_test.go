package tui

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var ansiEscapePattern = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func TestPickerNavigationWrapsThroughOptions(t *testing.T) {
	model := newPickerModel(testPickerOptions())

	model = updatePicker(t, model, key(tea.KeyDown, ""))
	if model.selectedIndex != 1 {
		t.Fatalf("expected down to select index 1, got %d", model.selectedIndex)
	}

	model = updatePicker(t, model, key(tea.KeyDown, ""))
	if model.selectedIndex != 2 {
		t.Fatalf("expected second down to select index 2, got %d", model.selectedIndex)
	}

	model = updatePicker(t, model, key(tea.KeyDown, ""))
	if model.selectedIndex != 0 {
		t.Fatalf("expected down from end to wrap to index 0, got %d", model.selectedIndex)
	}

	model = updatePicker(t, model, key(tea.KeyUp, ""))
	if model.selectedIndex != 2 {
		t.Fatalf("expected up from start to wrap to index 2, got %d", model.selectedIndex)
	}

	model = updatePicker(t, model, key(0, "k"))
	if model.selectedIndex != 1 {
		t.Fatalf("expected k to select index 1, got %d", model.selectedIndex)
	}

	model = updatePicker(t, model, key(0, "j"))
	if model.selectedIndex != 2 {
		t.Fatalf("expected j to select index 2, got %d", model.selectedIndex)
	}
}

func TestPickerEnterRecordsSelectedPathAndExitsSuccessfully(t *testing.T) {
	model := newPickerModel(testPickerOptions())
	model = updatePicker(t, model, key(tea.KeyDown, ""))

	updated, cmd := model.Update(key(tea.KeyEnter, ""))
	model, ok := updated.(pickerModel)
	if !ok {
		t.Fatalf("expected pickerModel, got %T", updated)
	}
	if cmd == nil {
		t.Fatalf("expected enter to return a quit command")
	}
	if model.err != nil {
		t.Fatalf("expected no error, got %v", model.err)
	}
	if model.selected.Path != "/repo/demo.feature-alpha" {
		t.Fatalf("expected selected path, got %q", model.selected.Path)
	}
}

func TestPickerViewAlignsPathsInASecondColumn(t *testing.T) {
	model := newPickerModel(testPickerOptions())
	view := ansiEscapePattern.ReplaceAllString(model.View().Content, "")
	lines := strings.Split(view, "\n")

	mainPathColumn := strings.Index(lines[1], "/repo/demo")
	alphaPathColumn := strings.Index(lines[2], "/repo/demo.feature-alpha")
	betaPathColumn := strings.Index(lines[3], "/repo/demo.feature-beta")
	if mainPathColumn < 0 || alphaPathColumn < 0 || betaPathColumn < 0 {
		t.Fatalf("expected all paths in picker view, got:\n%s", view)
	}
	if mainPathColumn != alphaPathColumn || mainPathColumn != betaPathColumn {
		t.Fatalf("expected paths to align in one column, got main=%d alpha=%d beta=%d view:\n%s", mainPathColumn, alphaPathColumn, betaPathColumn, view)
	}
}

func TestPickerViewMutesIntegratedLabels(t *testing.T) {
	options := testPickerOptions()
	options[1].Integrated = true
	view := newPickerModel(options).View().Content

	if !strings.Contains(view, "\x1b[2mfeature-alpha") {
		t.Fatalf("expected integrated label to be faint, got:\n%s", view)
	}
}

func TestPickerCancellationReturnsErrorWithNoSelectedPath(t *testing.T) {
	for _, keyMsg := range []tea.KeyPressMsg{key(0, "q"), keyCtrlC()} {
		t.Run(keyMsg.String(), func(t *testing.T) {
			model := newPickerModel(testPickerOptions())
			updated, cmd := model.Update(keyMsg)
			model, ok := updated.(pickerModel)
			if !ok {
				t.Fatalf("expected pickerModel, got %T", updated)
			}
			if cmd == nil {
				t.Fatalf("expected cancellation to return a quit command")
			}
			if !errors.Is(model.err, ErrPickerCancelled) {
				t.Fatalf("expected cancellation error, got %v", model.err)
			}
			if model.selected.Path != "" {
				t.Fatalf("expected no selected path, got %q", model.selected.Path)
			}
		})
	}
}

func TestPickerViewKeepsSelectedRowVisibleInShortTerminal(t *testing.T) {
	model := newPickerModel(manyPickerOptions(20))
	model = updatePicker(t, model, tea.WindowSizeMsg{Width: 80, Height: 6})

	for step := 0; step < 25; step++ {
		lines := pickerViewLines(model)
		if len(lines) > 6 {
			t.Fatalf("step %d: expected view to fit 6 rows, got %d:\n%s", step, len(lines), strings.Join(lines, "\n"))
		}
		want := "> " + model.options[model.selectedIndex].Label + " "
		if !containsLinePrefix(lines, want) {
			t.Fatalf("step %d: expected selected row %q in view, got:\n%s", step, want, strings.Join(lines, "\n"))
		}
		model = updatePicker(t, model, key(tea.KeyDown, ""))
	}
}

func TestPickerViewShowsHowManyRowsAreHidden(t *testing.T) {
	model := newPickerModel(manyPickerOptions(20))
	model = updatePicker(t, model, tea.WindowSizeMsg{Width: 80, Height: 6})
	for range 10 {
		model = updatePicker(t, model, key(tea.KeyDown, ""))
	}

	view := strings.Join(pickerViewLines(model), "\n")
	if !strings.Contains(view, "↑ 9 more") || !strings.Contains(view, "↓ 9 more") {
		t.Fatalf("expected hidden row counts above and below, got:\n%s", view)
	}
}

func TestPickerViewShowsAllRowsWhenTheyFit(t *testing.T) {
	model := newPickerModel(testPickerOptions())
	model = updatePicker(t, model, tea.WindowSizeMsg{Width: 80, Height: 24})

	view := strings.Join(pickerViewLines(model), "\n")
	if strings.Contains(view, "more") {
		t.Fatalf("expected no hidden row indicator, got:\n%s", view)
	}
	if !strings.Contains(view, "feature-beta") {
		t.Fatalf("expected all rows, got:\n%s", view)
	}
}

func TestPickerViewCutsRowsToTerminalWidth(t *testing.T) {
	options := testPickerOptions()
	options[2].Path = "/repo/" + strings.Repeat("very-long-directory/", 10) + "demo.feature-beta"
	model := newPickerModel(options)
	model = updatePicker(t, model, tea.WindowSizeMsg{Width: 40, Height: 24})

	for _, line := range pickerViewLines(model) {
		if width := lipgloss.Width(line); width > 40 {
			t.Fatalf("expected rows no wider than 40 columns, got %d: %q", width, line)
		}
	}
}

func manyPickerOptions(count int) []PickerOption {
	options := make([]PickerOption, count)
	for i := range options {
		label := fmt.Sprintf("feature-%02d", i)
		options[i] = PickerOption{Label: label, Branch: label, Path: "/repo/demo." + label}
	}
	return options
}

func pickerViewLines(model pickerModel) []string {
	view := ansiEscapePattern.ReplaceAllString(model.View().Content, "")
	// Split like the renderer does: a trailing newline occupies its own terminal row.
	return strings.Split(view, "\n")
}

func containsLinePrefix(lines []string, prefix string) bool {
	for _, line := range lines {
		if strings.HasPrefix(line, prefix) {
			return true
		}
	}
	return false
}

func testPickerOptions() []PickerOption {
	return []PickerOption{
		{Label: "main", Branch: "main", Path: "/repo/demo"},
		{Label: "feature-alpha", Branch: "feature-alpha", Path: "/repo/demo.feature-alpha"},
		{Label: "feature-beta", Branch: "feature-beta", Path: "/repo/demo.feature-beta"},
	}
}

func updatePicker(t *testing.T, model pickerModel, msg tea.Msg) pickerModel {
	t.Helper()
	updated, _ := model.Update(msg)
	picker, ok := updated.(pickerModel)
	if !ok {
		t.Fatalf("expected pickerModel, got %T", updated)
	}
	return picker
}

func key(code rune, text string) tea.KeyPressMsg {
	return tea.KeyPressMsg(tea.Key{Code: code, Text: text})
}

func keyCtrlC() tea.KeyPressMsg {
	return tea.KeyPressMsg(tea.Key{Code: 'c', Mod: tea.ModCtrl})
}
