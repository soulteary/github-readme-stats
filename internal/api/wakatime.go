package api

import (
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/soulteary/github-readme-stats/internal/cards"
	"github.com/soulteary/github-readme-stats/internal/common"
	"github.com/soulteary/github-readme-stats/internal/fetchers"
)

// WakaTimeHandler handles the /api/wakatime route
func WakaTimeHandler(w http.ResponseWriter, req *http.Request) {
	query := req.URL.Query()
	username := query.Get("username")
	hide := query.Get("hide")
	hideTitle := query.Get("hide_title")
	cardWidth := query.Get("card_width")
	lineHeight := query.Get("line_height")
	hideProgress := query.Get("hide_progress")
	customTitle := query.Get("custom_title")
	layout := query.Get("layout")
	langsCount := query.Get("langs_count")
	apiDomain := query.Get("api_domain")
	displayFormat := query.Get("display_format")
	titleColor := query.Get("title_color")
	textColor := query.Get("text_color")
	bgColor := query.Get("bg_color")
	theme := query.Get("theme")
	borderRadius := query.Get("border_radius")
	borderColor := query.Get("border_color")
	disableAnimations := query.Get("disable_animations")
	locale := query.Get("locale")

	w.Header().Set("Content-Type", "image/svg+xml")

	// Guard access
	colors := map[string]string{
		"title_color":  titleColor,
		"text_color":   textColor,
		"bg_color":     bgColor,
		"border_color": borderColor,
		"theme":        theme,
	}

	accessResult := common.GuardAccess(w, username, "wakatime", colors)
	if !accessResult.IsPassed {
		// GuardAccess already set the status. Preserve the existing response body.
		io.WriteString(w, accessResult.Response)
		return
	}

	// Fetch WakaTime data
	wakatimeData, err := fetchers.FetchWakaTimeStats(username, apiDomain)
	if err != nil {
		common.SetErrorCacheHeaders(w)
		errorSVG := common.RenderError(common.ErrorOptions{
			Message:          err.Error(),
			SecondaryMessage: common.RetrieveSecondaryMessage(err),
			RenderOptions:    colors,
			ShowRepoLink:     true,
		})
		if _, ok := err.(*common.MissingParamError); ok {
			errorSVG = common.RenderError(common.ErrorOptions{
				Message:          err.Error(),
				SecondaryMessage: common.RetrieveSecondaryMessage(err),
				RenderOptions:    colors,
				ShowRepoLink:     false,
			})
		}
		w.WriteHeader(http.StatusOK)
		io.WriteString(w, errorSVG)
		return
	}

	// Resolve cache seconds
	cacheSecondsInt := common.ResolveCacheSeconds(
		0,
		common.WakaTimeCardTTL.Default,
		common.WakaTimeCardTTL.Min,
		common.WakaTimeCardTTL.Max,
	)
	common.SetCacheHeaders(w, cacheSecondsInt)

	// Parse options
	cardWidthInt := 0
	if cardWidth != "" {
		cardWidthInt, _ = strconv.Atoi(cardWidth)
	}

	lineHeightInt := wakaTimeDefaultLineHeight
	if lineHeight != "" {
		lineHeightInt, _ = strconv.Atoi(lineHeight)
	}

	langsCountInt := 0
	if langsCount != "" {
		langsCountInt, _ = strconv.Atoi(langsCount)
	}

	borderRadiusFloat := 4.5
	if borderRadius != "" {
		if val, err := strconv.ParseFloat(borderRadius, 64); err == nil {
			borderRadiusFloat = val
		}
	}

	// Render card
	cardSVG := cards.RenderWakaTimeCard(wakatimeData, cards.WakaTimeCardOptions{
		Hide:              common.ParseArray(hide),
		HideTitle:         common.ParseBoolean(hideTitle) != nil && *common.ParseBoolean(hideTitle),
		CardWidth:         cardWidthInt,
		LineHeight:        lineHeightInt,
		HideProgress:      common.ParseBoolean(hideProgress) != nil && *common.ParseBoolean(hideProgress),
		CustomTitle:       customTitle,
		Layout:            layout,
		LangsCount:        langsCountInt,
		ApiDomain:         apiDomain,
		DisplayFormat:     displayFormat,
		TitleColor:        titleColor,
		TextColor:         textColor,
		BgColor:           bgColor,
		Theme:             theme,
		BorderRadius:      borderRadiusFloat,
		BorderColor:       borderColor,
		DisableAnimations: common.ParseBoolean(disableAnimations) != nil && *common.ParseBoolean(disableAnimations),
		Locale:            strings.ToLower(locale),
	})

	w.WriteHeader(http.StatusOK)
	io.WriteString(w, cardSVG)
}

const wakaTimeDefaultLineHeight = 25
