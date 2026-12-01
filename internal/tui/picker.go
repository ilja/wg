package tui

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var ErrPickerCancelled = errors.New("picker cancelled")

type PickerOption struct {
	Label      string
	Branch     string
	Path       string
	Integrated bool
}

func RunPicker(ctx context.Context, options []PickerOption, input io.Reader, output io.Writer) (PickerOption, error) {
	if len(options) == 0 {
		return PickerOption{}, fmt.Errorf("no worktrees available to select")
	}
	if input == nil {
		input = strings.NewReader("")
	}
	if output == nil {
		output = io.Discard
	}

	program := tea.NewProgram(
		newPickerModel(options),
		tea.WithContext(ctx),
		tea.WithInput(input),
		tea.WithOutput(output),
	)
	finalModel, err := program.Run()
	if err != nil {
		return PickerOption{}, err
	}
	model, ok := finalModel.(pickerModel)
	if !ok {
		return PickerOption{}, fmt.Errorf("unexpected picker model %T", finalModel)
	}
	if model.err != nil {
		return PickerOption{}, model.err
	}
	return model.selected, nil
}

type pickerModel struct {
	options       []PickerOption
	selectedIndex int
	// firstVisibleIndex is the first option row shown when the list is taller than the terminal.
	firstVisibleIndex int
	width             int
	height            int
	selected          PickerOption
	err               error
}

func newPickerModel(options []PickerOption) pickerModel {
	return pickerModel{options: options}
}

func (m pickerModel) Init() tea.Cmd {
	return nil
}

func (m pickerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.KeyPressMsg:
		switch msg.String() {
		case "up", "k":
			m.moveUp()
		case "down", "j":
			m.moveDown()
		case "enter":
			if len(m.options) > 0 {
				m.selected = m.options[m.selectedIndex]
			}
			return m, tea.Quit
		case "q", "ctrl+c":
			m.err = ErrPickerCancelled
			return m, tea.Quit
		}
	}
	m.scrollToSelection()
	return m, nil
}

func (m pickerModel) View() tea.View {
	selectedStyle := lipgloss.NewStyle().Bold(true)
	mutedStyle := lipgloss.NewStyle().Faint(true)
	labelStyle := lipgloss.NewStyle().Width(labelColumnWidth(m.options))

	first, last := m.visibleRange()
	lines := []string{"Select worktree:"}
	if m.isScrolling() {
		lines = append(lines, hiddenRowsIndicator(mutedStyle, "↑", first))
	}
	for i := first; i < last; i++ {
		option := m.options[i]
		label := labelStyle.Render(displayLabel(option))
		if option.Integrated {
			label = mutedStyle.Render(label)
		}
		row := label + "  " + mutedStyle.Render(option.Path)
		if i == m.selectedIndex {
			row = selectedStyle.Render("> " + row)
		} else {
			row = "  " + row
		}
		lines = append(lines, row)
	}
	if m.isScrolling() {
		lines = append(lines, hiddenRowsIndicator(mutedStyle, "↓", len(m.options)-last))
	}

	if m.width > 0 {
		for i, line := range lines {
			lines[i] = lipgloss.NewStyle().MaxWidth(m.width).Render(line)
		}
	}

	return tea.NewView(strings.Join(lines, "\n") + "\n")
}

// visibleOptionRows is how many option rows fit below the header. Zero means the terminal height is unknown.
func (m pickerModel) visibleOptionRows() int {
	if m.height <= 0 {
		return 0
	}
	// The renderer counts the trailing newline as a line, so reserve it with the header.
	rows := m.height - 2
	if len(m.options) > rows {
		// Reserve one line above and one below for the hidden row indicators.
		rows -= 2
	}
	return max(rows, 1)
}

func (m pickerModel) isScrolling() bool {
	rows := m.visibleOptionRows()
	return rows > 0 && len(m.options) > rows
}

func (m pickerModel) visibleRange() (int, int) {
	if !m.isScrolling() {
		return 0, len(m.options)
	}
	return m.firstVisibleIndex, m.firstVisibleIndex + m.visibleOptionRows()
}

func (m *pickerModel) scrollToSelection() {
	if !m.isScrolling() {
		m.firstVisibleIndex = 0
		return
	}
	rows := m.visibleOptionRows()
	m.firstVisibleIndex = min(m.firstVisibleIndex, m.selectedIndex)
	m.firstVisibleIndex = max(m.firstVisibleIndex, m.selectedIndex-rows+1)
	m.firstVisibleIndex = min(m.firstVisibleIndex, len(m.options)-rows)
}

func hiddenRowsIndicator(style lipgloss.Style, arrow string, count int) string {
	if count == 0 {
		return ""
	}
	return style.Render(fmt.Sprintf("  %s %d more", arrow, count))
}

func displayLabel(option PickerOption) string {
	label := option.Label
	if option.Branch != "" && option.Branch != option.Label {
		label += " (" + option.Branch + ")"
	}
	return label
}

func labelColumnWidth(options []PickerOption) int {
	width := 0
	for _, option := range options {
		width = max(width, lipgloss.Width(displayLabel(option)))
	}
	return width
}

func (m *pickerModel) moveUp() {
	if len(m.options) == 0 {
		return
	}
	m.selectedIndex--
	if m.selectedIndex < 0 {
		m.selectedIndex = len(m.options) - 1
	}
}

func (m *pickerModel) moveDown() {
	if len(m.options) == 0 {
		return
	}
	m.selectedIndex++
	if m.selectedIndex >= len(m.options) {
		m.selectedIndex = 0
	}
}
