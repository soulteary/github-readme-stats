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

// PinHandler handles the /api/pin route
func PinHandler(w http.ResponseWriter, req *http.Request) {
	query := req.URL.Query()
	username := query.Get("username")
	repo := query.Get("repo")
	hideBorder := query.Get("hide_border")
	titleColor := query.Get("title_color")
	iconColor := query.Get("icon_color")
	textColor := query.Get("text_color")
	bgColor := query.Get("bg_color")
	theme := query.Get("theme")
	showOwner := query.Get("show_owner")
	cacheSeconds := query.Get("cache_seconds")
	locale := query.Get("locale")
	borderRadius := query.Get("border_radius")
	borderColor := query.Get("border_color")
	descriptionLinesCount := query.Get("description_lines_count")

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

	// Fetch repo data
	repoData, err := fetchers.FetchRepo(username, repo)
	if err != nil {
		common.SetErrorCacheHeaders(w)
		showRepoLink := true
		if _, ok := err.(*common.MissingParamError); ok {
			showRepoLink = false
		}
		errorSVG := common.RenderError(common.ErrorOptions{
			Message:          err.Error(),
			SecondaryMessage: common.RetrieveSecondaryMessage(err),
			RenderOptions:    colors,
			ShowRepoLink:     showRepoLink,
		})
		w.WriteHeader(http.StatusOK)
		io.WriteString(w, errorSVG)
		return
	}

	// Resolve cache seconds
	cacheSecondsInt := common.ResolveCacheSeconds(
		func() int {
			if cacheSeconds == "" {
				return 0
			}
			val, _ := strconv.Atoi(cacheSeconds)
			return val
		}(),
		common.PinCardTTL.Default,
		common.PinCardTTL.Min,
		common.PinCardTTL.Max,
	)
	common.SetCacheHeaders(w, cacheSecondsInt)

	// Parse options
	borderRadiusFloat := 4.5
	if borderRadius != "" {
		if val, err := strconv.ParseFloat(borderRadius, 64); err == nil {
			borderRadiusFloat = val
		}
	}

	descriptionLinesCountInt := 0
	if descriptionLinesCount != "" {
		descriptionLinesCountInt, _ = strconv.Atoi(descriptionLinesCount)
	}

	// Render card
	cardSVG := cards.RenderRepoCard(repoData, cards.RepoCardOptions{
		HideBorder:            common.ParseBoolean(hideBorder) != nil && *common.ParseBoolean(hideBorder),
		TitleColor:            titleColor,
		IconColor:             iconColor,
		TextColor:             textColor,
		BgColor:               bgColor,
		ShowOwner:             common.ParseBoolean(showOwner) != nil && *common.ParseBoolean(showOwner),
		Theme:                 theme,
		BorderRadius:          borderRadiusFloat,
		BorderColor:           borderColor,
		Locale:                strings.ToLower(locale),
		DescriptionLinesCount: descriptionLinesCountInt,
	})

	w.WriteHeader(http.StatusOK)
	io.WriteString(w, cardSVG)
}
