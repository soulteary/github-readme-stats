package api

import (
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/soulteary/github-readme-stats/internal/cards"
	"github.com/soulteary/github-readme-stats/internal/common"
	"github.com/soulteary/github-readme-stats/internal/fetchers"
	"github.com/soulteary/github-readme-stats/internal/translations"
)

// TopLangsHandler handles the /api/top-langs route
func TopLangsHandler(w http.ResponseWriter, req *http.Request) {
	query := req.URL.Query()
	username := query.Get("username")
	hide := query.Get("hide")
	hideTitle := query.Get("hide_title")
	hideBorder := query.Get("hide_border")
	cardWidth := query.Get("card_width")
	titleColor := query.Get("title_color")
	textColor := query.Get("text_color")
	bgColor := query.Get("bg_color")
	theme := query.Get("theme")
	layout := query.Get("layout")
	langsCount := query.Get("langs_count")
	excludeRepo := query.Get("exclude_repo")
	sizeWeight := query.Get("size_weight")
	countWeight := query.Get("count_weight")
	customTitle := query.Get("custom_title")
	locale := query.Get("locale")
	borderRadius := query.Get("border_radius")
	borderColor := query.Get("border_color")
	disableAnimations := query.Get("disable_animations")
	hideProgress := query.Get("hide_progress")
	statsFormat := query.Get("stats_format")

	w.Header().Set("Content-Type", "image/svg+xml")

	// Guard access
	colors := map[string]string{
		"title_color":  titleColor,
		"text_color":   textColor,
		"bg_color":     bgColor,
		"border_color": borderColor,
		"theme":        theme,
	}

	accessResult := common.GuardAccess(w, username, "username", colors)
	if !accessResult.IsPassed {
		// GuardAccess already set the status. Preserve the existing response body.
		io.WriteString(w, accessResult.Response)
		return
	}

	// Check locale
	if locale != "" && !translations.IsLocaleAvailable(locale) {
		errorSVG := common.RenderError(common.ErrorOptions{
			Message:          "Something went wrong",
			SecondaryMessage: "Language not found",
			RenderOptions:    colors,
		})
		w.WriteHeader(http.StatusBadRequest)
		io.WriteString(w, errorSVG)
		return
	}

	// Parse parameters
	sizeWeightFloat := 1.0
	if sizeWeight != "" {
		if val, err := strconv.ParseFloat(sizeWeight, 64); err == nil {
			sizeWeightFloat = val
		}
	}

	countWeightFloat := 0.0
	if countWeight != "" {
		if val, err := strconv.ParseFloat(countWeight, 64); err == nil {
			countWeightFloat = val
		}
	}

	// Fetch top languages
	langs, err := fetchers.FetchTopLanguages(
		username,
		common.ParseArray(excludeRepo),
		sizeWeightFloat,
		countWeightFloat,
	)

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
		common.TopLangsCardTTL.Default,
		common.TopLangsCardTTL.Min,
		common.TopLangsCardTTL.Max,
	)
	common.SetCacheHeaders(w, cacheSecondsInt)

	// Parse options
	cardWidthInt := 0
	if cardWidth != "" {
		cardWidthInt, _ = strconv.Atoi(cardWidth)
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
	cardSVG := cards.RenderTopLanguages(langs, cards.TopLanguagesCardOptions{
		Hide:              common.ParseArray(hide),
		HideTitle:         common.ParseBoolean(hideTitle) != nil && *common.ParseBoolean(hideTitle),
		HideBorder:        common.ParseBoolean(hideBorder) != nil && *common.ParseBoolean(hideBorder),
		CardWidth:         cardWidthInt,
		TitleColor:        titleColor,
		TextColor:         textColor,
		BgColor:           bgColor,
		Theme:             theme,
		Layout:            layout,
		LangsCount:        langsCountInt,
		ExcludeRepo:       common.ParseArray(excludeRepo),
		SizeWeight:        sizeWeightFloat,
		CountWeight:       countWeightFloat,
		CustomTitle:       customTitle,
		Locale:            strings.ToLower(locale),
		BorderRadius:      borderRadiusFloat,
		BorderColor:       borderColor,
		DisableAnimations: common.ParseBoolean(disableAnimations) != nil && *common.ParseBoolean(disableAnimations),
		HideProgress:      common.ParseBoolean(hideProgress) != nil && *common.ParseBoolean(hideProgress),
		StatsFormat:       statsFormat,
	})

	w.WriteHeader(http.StatusOK)
	io.WriteString(w, cardSVG)
}
