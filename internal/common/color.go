package common

import (
	"regexp"
	"strings"

	"github.com/soulteary/github-readme-stats/internal/themes"
)

var hexColorRegex = regexp.MustCompile(`^([A-Fa-f0-9]{8}|[A-Fa-f0-9]{6}|[A-Fa-f0-9]{3}|[A-Fa-f0-9]{4})$`)

// IsValidHexColor checks if a string is a valid hex color
func IsValidHexColor(hexColor string) bool {
	return hexColorRegex.MatchString(hexColor)
}

// IsValidGradient checks if the given array of colors is a valid gradient
func IsValidGradient(colors []string) bool {
	if len(colors) <= 2 {
		return false
	}
	for i := 1; i < len(colors); i++ {
		if !IsValidHexColor(colors[i]) {
			return false
		}
	}
	return true
}

// FallbackColor retrieves a gradient if color has more than one valid hex codes else a single color
func FallbackColor(color string, fallbackColor interface{}) interface{} {
	// If color is empty, return fallback with # prefix if it's a string
	if color == "" {
		if fallbackStr, ok := fallbackColor.(string); ok {
			if !strings.HasPrefix(fallbackStr, "#") {
				return "#" + fallbackStr
			}
			return fallbackStr
		}
		return fallbackColor
	}

	// If color already has # prefix, remove it for validation
	colorWithoutHash := color
	if strings.HasPrefix(color, "#") {
		colorWithoutHash = color[1:]
	}

	var gradient []string
	colors := strings.Split(colorWithoutHash, ",")
	if len(colors) > 1 && IsValidGradient(colors) {
		gradient = colors
	}

	if gradient != nil {
		return gradient
	}

	if IsValidHexColor(colorWithoutHash) {
		// If original color had #, return as is, otherwise add #
		if strings.HasPrefix(color, "#") {
			return color
		}
		return "#" + colorWithoutHash
	}

	// If fallback is a string and doesn't start with #, add it
	if fallbackStr, ok := fallbackColor.(string); ok {
		if !strings.HasPrefix(fallbackStr, "#") {
			return "#" + fallbackStr
		}
		return fallbackStr
	}

	return fallbackColor
}

// CardColors represents card colors
type CardColors struct {
	TitleColor  string
	IconColor   string
	TextColor   string
	BgColor     interface{} // string or []string for gradient
	BorderColor string
	RingColor   string
}

// GetCardColors returns theme based colors with proper overrides and defaults
func GetCardColors(args map[string]string) CardColors {
	defaultTheme := themes.Themes["default"]
	themeName := args["theme"]
	isThemeProvided := themeName != ""

	var selectedTheme themes.Theme
	if isThemeProvided {
		selectedTheme = themes.GetTheme(themeName)
	} else {
		selectedTheme = defaultTheme
	}

	defaultBorderColor := selectedTheme.BorderColor
	if defaultBorderColor == "" {
		defaultBorderColor = defaultTheme.BorderColor
	}

	// Get the color provided by the user else the theme color
	// finally if both colors are invalid fallback to default theme
	titleColor := FallbackColor(
		args["title_color"],
		selectedTheme.TitleColor,
	)
	if titleColor == nil {
		titleColor = "#" + defaultTheme.TitleColor
	}

	ringColor := cardRingColor(args["ring_color"], selectedTheme.RingColor, titleColor)

	iconColor := FallbackColor(
		args["icon_color"],
		selectedTheme.IconColor,
	)
	if iconColor == nil {
		iconColor = "#" + defaultTheme.IconColor
	}

	textColor := FallbackColor(
		args["text_color"],
		selectedTheme.TextColor,
	)
	if textColor == nil {
		textColor = "#" + defaultTheme.TextColor
	}

	bgColor := FallbackColor(
		args["bg_color"],
		selectedTheme.BgColor,
	)
	if bgColor == nil {
		bgColor = "#" + defaultTheme.BgColor
	}
	// Ensure bgColor string has # prefix (gradients are arrays, skip them)
	if bgColorStr, ok := bgColor.(string); ok {
		if bgColorStr != "" && !strings.HasPrefix(bgColorStr, "#") {
			bgColor = "#" + bgColorStr
		}
	}

	borderColor := FallbackColor(
		args["border_color"],
		defaultBorderColor,
	)
	if borderColor == nil {
		borderColor = "#" + defaultBorderColor
	}

	titleColorStr := hexColorString(titleColor)
	ringColorStr := hexColorString(ringColor)
	if ringColorStr == "" || ringColorStr == "#" {
		ringColorStr = titleColorStr
	}

	return CardColors{
		TitleColor:  titleColorStr,
		IconColor:   hexColorString(iconColor),
		TextColor:   hexColorString(textColor),
		BgColor:     bgColor,
		BorderColor: hexColorString(borderColor),
		RingColor:   ringColorStr,
	}
}

func hexColorString(color interface{}) string {
	s, _ := color.(string)
	if s != "" && !strings.HasPrefix(s, "#") {
		return "#" + s
	}
	return s
}

func cardRingColor(input, themeColor string, titleColor interface{}) interface{} {
	if input == "" {
		input = themeColor
	}
	ringColor := FallbackColor(
		input,
		titleColor, // Use titleColor as fallback, not themeColor
	)
	if ringColor == nil {
		ringColor = titleColor
	} else if ringColorStr, ok := ringColor.(string); ok && (ringColorStr == "" || ringColorStr == "#") {
		ringColor = titleColor
	}
	return ringColor
}
