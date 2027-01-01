package api

import (
	"io"
	"net/http"
	"strconv"

	"github.com/soulteary/github-readme-stats/internal/cards"
	"github.com/soulteary/github-readme-stats/internal/common"
	"github.com/soulteary/github-readme-stats/internal/fetchers"
)

// GistHandler handles the /api/gist route
func GistHandler(w http.ResponseWriter, req *http.Request) {
	query := req.URL.Query()
	id := query.Get("id")
	titleColor := query.Get("title_color")
	iconColor := query.Get("icon_color")
	textColor := query.Get("text_color")
	bgColor := query.Get("bg_color")
	theme := query.Get("theme")
	showOwner := query.Get("show_owner")
	cacheSeconds := query.Get("cache_seconds")
	borderRadius := query.Get("border_radius")
	borderColor := query.Get("border_color")
	hideBorder := query.Get("hide_border")

	w.Header().Set("Content-Type", "image/svg+xml")

	// Guard access
	colors := map[string]string{
		"title_color":  titleColor,
		"text_color":   textColor,
		"bg_color":     bgColor,
		"border_color": borderColor,
		"theme":        theme,
	}

	accessResult := common.GuardAccess(w, id, "gist", colors)
	if !accessResult.IsPassed {
		// GuardAccess already set the status. Preserve the existing response body.
		io.WriteString(w, accessResult.Response)
		return
	}

	// Fetch gist data
	gistData, err := fetchers.FetchGist(id)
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
		common.GistCardTTL.Default,
		common.GistCardTTL.Min,
		common.GistCardTTL.Max,
	)
	common.SetCacheHeaders(w, cacheSecondsInt)

	// Parse options
	borderRadiusFloat := 4.5
	if borderRadius != "" {
		if val, err := strconv.ParseFloat(borderRadius, 64); err == nil {
			borderRadiusFloat = val
		}
	}

	// Render card
	cardSVG := cards.RenderGistCard(gistData, cards.GistCardOptions{
		TitleColor:   titleColor,
		IconColor:    iconColor,
		TextColor:    textColor,
		BgColor:      bgColor,
		Theme:        theme,
		BorderRadius: borderRadiusFloat,
		BorderColor:  borderColor,
		ShowOwner:    common.ParseBoolean(showOwner) != nil && *common.ParseBoolean(showOwner),
		HideBorder:   common.ParseBoolean(hideBorder) != nil && *common.ParseBoolean(hideBorder),
	})

	w.WriteHeader(http.StatusOK)
	io.WriteString(w, cardSVG)
}
