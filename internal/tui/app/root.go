package tui

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"github.com/zrotrasukha/jobman/internal/tui/app/screens"
)

type model struct {
	Form       *huh.Form
	CurrScreen Screen
	Width      int

	Login *screens.LoginModel
}

func InitialModel() *model {
	m := &model{}
	m.Form = ScreenOptionsForm(&m.CurrScreen)
	m.Login = screens.NewLoginModel()

	return m
}

func (m *model) Init() tea.Cmd {
	if m.Form != nil {
		return m.Form.Init()
	}
	return nil
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Width = msg.Width

		var cmd1 tea.Cmd
		l, cmd1 := m.Login.Update(msg)
		if l, ok := l.(*screens.LoginModel); ok {
			m.Login = l
			return m, cmd1
		}
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "q":
			if m.Form.State == huh.StateCompleted {
				return m, tea.Quit
			}
			m.Form = ScreenOptionsForm(&m.CurrScreen)
			return m, nil
		case "esc":
			if m.Form.State == huh.StateCompleted {
				newM := InitialModel()
				return newM, tea.Batch(newM.Init(), tea.ClearScreen)
			}
		}
	}

	if m.Form.State != huh.StateCompleted {
		// properly assign the updated form back to m.form
		formModel, cmd := m.Form.Update(msg)
		if f, ok := formModel.(*huh.Form); ok {
			m.Form = f

			// If it just completed on this exact keystroke, initialize the next screen!
			if m.Form.State == huh.StateCompleted {
				var initCmd tea.Cmd
				if m.CurrScreen == LoginScreen {
					initCmd = m.Login.Init()
				}
				// Return tea.ClearScreen to wipe the inline terminal output before rendering the new form
				return m, tea.Batch(cmd, initCmd, tea.ClearScreen)
			}
		}
		return m, cmd
	}

	var (
		cmd   tea.Cmd
		model tea.Model
	)

	switch m.CurrScreen {
	case LoginScreen:
		model, cmd = m.Login.Update(msg)
		if l, ok := model.(*screens.LoginModel); ok {
			m.Login = l
			return m, cmd
		}
	}

	return m, cmd
}

func (m *model) View() tea.View {
	var s string

	if m.Form.State != huh.StateCompleted {
		s = "Hello, Bubble Tea!\n\n"
		s += m.Form.View() + "\n\n"
		s += "Press ctrl+q to quit.\n"
		return tea.NewView(s)

	}

	switch m.CurrScreen {
	case LoginScreen:
		s += m.Login.View().Content
		s += "\n\n"
		s += "Press q to quit.\n"
		return tea.NewView(s)
	default:
		s += "blah"
	}

	return tea.NewView(s)

}

// Run starts the Bubble Tea program.
func Run() {
	p := tea.NewProgram(InitialModel())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}
