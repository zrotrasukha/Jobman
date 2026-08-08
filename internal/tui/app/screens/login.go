package screens

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"github.com/zrotrasukha/jobman/internal/tui/app/utils"
	"github.com/zrotrasukha/jobman/internal/validator"
)

type LoginModel struct {
	Form     *huh.Form
	Email    string
	Password string

	Msg   string
	State string
	Width int
}

func NewLoginModel() *LoginModel {
	m := &LoginModel{}
	m.Form = m.NewLoginForm()
	return m
}

func (m *LoginModel) NewLoginForm() *huh.Form {
	return huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("Email").
				Value(&m.Email).
				Validate(func(e string) error {
					if e == "" {
						return fmt.Errorf("email cannot be empty")
					}
					if !validator.Matches(e, validator.EmailRX) {
						return fmt.Errorf("invalid email format")
					}
					return nil
				}),
			huh.NewInput().
				Title("Password").
				Value(&m.Password).
				Validate(func(p string) error {
					if p == "" {
						return fmt.Errorf("password cannot be empty")
					}
					if len(p) < 6 {
						return fmt.Errorf("password must be at least 6 characters long")
					}
					return nil
				}),
			huh.NewConfirm().
				Title("Submit"),
		),
	)
}

func (m *LoginModel) Init() tea.Cmd {
	if m.Form != nil {
		return m.Form.Init()
	}
	return nil
}

func (m *LoginModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Width = msg.Width
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "q":
			return m, nil
		}
	case LoginMsg:
		if msg.Err != nil {
			m.State = "error"
			if msg.Detail != "" {
				m.Msg = msg.Detail
			} else {
				m.Msg = msg.Err.Error()
			}
			return m, nil
		}

		m.State = "success"
		m.Msg = fmt.Sprintf("Login successful! Token expires at %s", msg.Expiry)

		utils.SaveToken(msg.Token, msg.Expiry)
		return m, nil
	}

	if m.Form != nil && m.Form.State != huh.StateCompleted {
		formModel, cmd := m.Form.Update(msg)
		if f, ok := formModel.(*huh.Form); ok {
			m.Form = f
			if m.Form.State == huh.StateCompleted {
				m.State = "pending"
				m.Msg = "Signing in..."

				return m, tea.Batch(cmd, m.LoginCmd())
			}
		}
		return m, cmd
	}

	return m, nil
}

func (m *LoginModel) View() tea.View {
	if m.Form != nil && m.Form.State != huh.StateCompleted {
		return tea.NewView(m.Form.View())
	}

	return tea.NewView(utils.RenderCard(m.State, m.Msg, m.Width))
}

type LoginMsg struct {
	Token  string
	Expiry string
	Detail string
	Err    error
}

func (m *LoginModel) LoginCmd() tea.Cmd {
	return func() tea.Msg {
		c := &http.Client{}
		b, err := json.Marshal(map[string]string{
			"email":    m.Email,
			"password": m.Password,
		})

		if err != nil {
			return LoginMsg{Err: err}
		}

		req, err := http.NewRequest(http.MethodPost, "http://localhost:4000/v1/tokens/authentication", bytes.NewReader(b))
		if err != nil {
			return LoginMsg{Err: err}
		}

		req.Header.Set("Content-Type", "application/json")
		resp, err := c.Do(req)
		if err != nil {
			return LoginMsg{Err: err}
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return LoginMsg{Err: err}
		}

		if resp.StatusCode != http.StatusCreated {
			return LoginMsg{Err: fmt.Errorf("login failed with status: %s", resp.Status), Detail: string(body)}
		}

		var result struct {
			AuthenticationToken struct {
				Token  string `json:"token"`
				Expiry string `json:"expiry"`
			} `json:"authentication_token"`
		}

		if err := json.Unmarshal(body, &result); err != nil {
			return LoginMsg{Err: err}
		}

		return LoginMsg{
			Token:  result.AuthenticationToken.Token,
			Expiry: result.AuthenticationToken.Expiry,
		}
	}
}
