package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

	tea "charm.land/bubbletea/v2"
)

var kitty *kittyConfig = new(kittyConfig)

type teaModel struct {
	choices []string
	cursor  int
	err     error
}

func initialModel() teaModel {
	kitty.retrieveConfigPath()
	return teaModel{
		choices: kitty.retrieveAvailableThemes(),
		cursor:  0,
	}
}

func (m teaModel) Init() tea.Cmd {
	kitty.retrieveConfigPath()

	// Just return `nil`, which means "no I/O right now, please."
	return nil
}

func (m teaModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		// Cool, what was the actual key pressed?
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
			m.previewTheme()
		case "down", "j":
			if m.cursor < len(m.choices)-1 {
				m.cursor++
			}
			m.previewTheme()
		case "l":
			m.handleThemeSelect(LightTheme)
		case "d":
			m.handleThemeSelect(DarkTheme)

		// The "enter" key and the space bar toggle the selected state
		// for the item that the cursor is pointing at.
		case "enter", "space":
		}
	}

	// Return the updated model to the Bubble Tea runtime for processing.
	// Note that we're not returning a command.
	return m, nil
}

func (m teaModel) handleThemeSelect(theme KittyThemeType) {
	err := kitty.changeTheme(theme, m.choices[m.cursor])
	var current_errors string = ""
	if err != nil {
		current_errors += err.Error()
	}
	err = reloadKittyConfig()
	if err != nil {
		current_errors += "\n" + err.Error()
	}
	if current_errors != "" {
		m.err = errors.New(current_errors)
	}

}

func (m teaModel) previewTheme() {
	theme := m.choices[m.cursor]
	themeFile, _ := os.ReadFile(kitty.config_path + theme + ".conf")
	lines := strings.SplitSeq(string(themeFile[:]), "\n")
	for line := range lines {
		before, after, found := strings.Cut(line, " ")
		after = strings.TrimSpace(after)
		if found {
			if oscColorCode, err := kittyColorCode(before); err == nil { // valid kitty config color code
				hotChangeColor(oscColorCode, strings.TrimSpace(after))
			}
		}
	}
}

func (m teaModel) View() tea.View {
	// The header
	s := "What theme do you want to set?\nPress l to set the selected theme as light theme, d to set it as the dark theme.\n\n"

	// Iterate over our choices
	for i, choice := range m.choices {

		// Is the cursor pointing at this choice?
		cursor := " " // no cursor
		if m.cursor == i {
			cursor = ">" // cursor!
		}

		// Render the row
		s += fmt.Sprintf("%s %s\n", cursor, choice)
	}

	if m.err != nil {
		s += fmt.Sprintf("\nError: %v\n", m.err)
	}

	// The footer
	s += "\nPress q to quit.\n"

	// Send the UI for rendering
	return tea.NewView(s)
}
