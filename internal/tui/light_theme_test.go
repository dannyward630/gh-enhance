package tui

import (
	"image/color"
	"math"
	"testing"

	"github.com/dlvhdr/gh-enhance/internal/api"
	tint "github.com/lrstanley/bubbletint/v2"
)

func TestModelThemeSelection(t *testing.T) {
	for _, tc := range []struct {
		name           string
		lightTerminal  bool
		override, want string
	}{
		{name: "dark terminal", want: tint.TintTokyoNightStorm.ID},
		{name: "light terminal", lightTerminal: true, want: tint.TintTokyoNightLight.ID},
		{name: "explicit dark theme", lightTerminal: true, override: tint.TintTokyoNightStorm.ID, want: tint.TintTokyoNightStorm.ID},
		{name: "explicit light theme", override: tint.TintTokyoNightLight.ID, want: tint.TintTokyoNightLight.ID},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("ENHANCE_THEME", tc.override)
			model := NewModel(ModelOpts{API: &api.API{}, LightTerminal: tc.lightTerminal})
			if got := model.styles.tint.ID; got != tc.want {
				t.Errorf("theme = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestLightThemeUsesReadableText(t *testing.T) {
	t.Setenv("ENHANCE_THEME", "tokyo_night_light")
	s := NewModel(ModelOpts{API: &api.API{}}).styles
	if s.tint.ID != tint.TintTokyoNightLight.ID {
		t.Fatalf("theme = %q, want %q", s.tint.ID, tint.TintTokyoNightLight.ID)
	}
	for _, tc := range []struct {
		name                   string
		foreground, background color.Color
	}{
		{"list title", s.paneItem.unfocusedTitleStyle.GetForeground(), color.White},
		{"selected description", s.paneItem.selectedDescStyle.GetForeground(), s.paneItem.selectedDescStyle.GetBackground()},
		{"focused selected description", s.paneItem.focusedSelectedDescStyle.GetForeground(), s.paneItem.focusedSelectedDescStyle.GetBackground()},
		{"header label", s.colors.darkColor, s.headerStyle.GetBackground()},
		{"footer label", s.colors.lightColor, s.footerStyle.GetBackground()},
		{"focused pane title", s.focusedPaneTitleStyle.GetForeground(), s.colors.focusedColor},
		{"unfocused pane title", s.unfocusedPaneTitleStyle.GetForeground(), s.colors.unfocusedColor},
		{"help badge", s.helpButtonStyle.GetForeground(), s.helpButtonStyle.GetBackground()},
		{"key badge", s.keyStyle.GetForeground(), s.keyStyle.GetBackground()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fg, bg := tc.foreground, tc.background
			if fg == nil || bg == nil {
				t.Fatalf("missing foreground or background")
			}
			fr, fgChannel, fb, _ := fg.RGBA()
			br, bgChannel, bb, _ := bg.RGBA()
			if fr == br && fgChannel == bgChannel && fb == bb {
				t.Fatal("foreground and background are identical")
			}
			if contrast(fg, bg) < 4.5 {
				t.Errorf(
					"contrast = %.2f for %v on %v, want at least 4.5",
					contrast(fg, bg),
					fg,
					bg,
				)
			}
		})
	}
}

func contrast(foreground, background color.Color) float64 {
	linear := func(channel uint32) float64 {
		x := float64(channel) / 65535
		if x <= 0.04045 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	luminance := func(c color.Color) float64 {
		r, g, b, _ := c.RGBA()
		return 0.2126*linear(r) + 0.7152*linear(g) + 0.0722*linear(b)
	}
	a, b := luminance(foreground), luminance(background)
	return (max(a, b) + 0.05) / (min(a, b) + 0.05)
}
