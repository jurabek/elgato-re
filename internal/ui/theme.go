package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// Match the supplied Audio panel while retaining Fyne's standard accessible controls.
type audioTheme struct{ fyne.Theme }

func (t audioTheme) Color(name fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameBackground:
		return color.NRGBA{R: 0x20, G: 0x16, B: 0x14, A: 0xff}
	case theme.ColorNameInputBackground, theme.ColorNameButton, theme.ColorNameMenuBackground:
		return color.NRGBA{R: 0x30, G: 0x25, B: 0x23, A: 0xff}
	case theme.ColorNamePrimary, theme.ColorNameHyperlink:
		return color.NRGBA{R: 0x2e, G: 0x4b, B: 0xff, A: 0xff}
	case theme.ColorNameInputBorder:
		return color.Transparent
	}
	return t.Theme.Color(name, theme.VariantDark)
}

func (t audioTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNameText:
		return 20
	case theme.SizeNameInputRadius, theme.SizeNameButtonRadius:
		return 12
	}
	return t.Theme.Size(name)
}
