package tui

import (
	"charm.land/huh/v2"
)

type Screen int

const (
	MainScreen Screen = iota
	LoginScreen
)

func ScreenOptionsForm(v *Screen) *huh.Form {
	return huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[Screen]().
				Title("Select Screen").
				Options(
					huh.NewOption("main", MainScreen),
					huh.NewOption("login", LoginScreen),
				).
				Value(v),
		),
	)
}
