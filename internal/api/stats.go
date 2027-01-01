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

// StatsHandler handles the /api route
func StatsHandler(w http.ResponseWriter, req *http.Request) {
	query := req.URL.Query()
	username := query.Get("username")
	hide := query.Get("hide")
	hideTitle := query.Get("hide_title")
	hideBorder := query.Get("hide_border")
	cardWidth := query.Get("card_width")
	hideRank := query.Get("hide_rank")
	showIcons := query.Get("show_icons")
	includeAllCommits := query.Get("include_all_commits")
	commitsYear := query.Get("commits_year")
	lineHeight := query.Get("line_height")
	titleColor := query.Get("title_color")
	ringColor := query.Get("ring_color")
	iconColor := query.Get("icon_color")
	textColor := query.Get("text_color")
	textBold := query.Get("text_bold")
	bgColor := query.Get("bg_color")
	theme := query.Get("theme")
	cacheSeconds := query.Get("cache_seconds")
	excludeRepo := query.Get("exclude_repo")
	customTitle := query.Get("custom_title")
	locale := query.Get("locale")
	disableAnimations := query.Get("disable_animations")
	borderRadius := query.Get("border_radius")
	numberFormat := query.Get("number_format")
	numberPrecision := query.Get("number_precision")
	borderColor := query.Get("border_color")
	rankIcon := query.Get("rank_icon")
	show := query.Get("show")

	// Set content type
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
	showStats := common.ParseArray(show)
	includeMergedPRs := containsString(showStats, "prs_merged") || containsString(showStats, "prs_merged_percentage")
	includeDiscussions := containsString(showStats, "discussions_started")
	includeDiscussionsAnswers := containsString(showStats, "discussions_answered")

	var commitsYearInt *int
	if commitsYear != "" {
		year, err := strconv.Atoi(commitsYear)
		if err == nil {
			commitsYearInt = &year
		}
	}

	// Fetch stats
	stats, err := fetchers.FetchStats(
		username,
		common.ParseBoolean(includeAllCommits) != nil && *common.ParseBoolean(includeAllCommits),
		common.ParseArray(excludeRepo),
		includeMergedPRs,
		includeDiscussions,
		includeDiscussionsAnswers,
		commitsYearInt,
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
		func() int {
			if cacheSeconds == "" {
				return 0
			}
			val, _ := strconv.Atoi(cacheSeconds)
			return val
		}(),
		common.StatsCardTTL.Default,
		common.StatsCardTTL.Min,
		common.StatsCardTTL.Max,
	)
	common.SetCacheHeaders(w, cacheSecondsInt)

	// Parse options
	hideArray := common.ParseArray(hide)
	cardWidthInt := 0
	if cardWidth != "" {
		cardWidthInt, _ = strconv.Atoi(cardWidth)
	}
	lineHeightInt := 25
	if lineHeight != "" {
		lineHeightInt, _ = strconv.Atoi(lineHeight)
	}
	numberPrecisionInt := 0
	if numberPrecision != "" {
		numberPrecisionInt, _ = strconv.Atoi(numberPrecision)
	}
	borderRadiusFloat := 4.5
	if borderRadius != "" {
		if val, err := strconv.ParseFloat(borderRadius, 64); err == nil {
			borderRadiusFloat = val
		}
	}

	// Render card
	cardSVG := cards.RenderStatsCard(stats, cards.StatsCardOptions{
		Hide:              hideArray,
		ShowIcons:         common.ParseBoolean(showIcons) != nil && *common.ParseBoolean(showIcons),
		HideTitle:         common.ParseBoolean(hideTitle) != nil && *common.ParseBoolean(hideTitle),
		HideBorder:        common.ParseBoolean(hideBorder) != nil && *common.ParseBoolean(hideBorder),
		CardWidth:         cardWidthInt,
		HideRank:          common.ParseBoolean(hideRank) != nil && *common.ParseBoolean(hideRank),
		IncludeAllCommits: common.ParseBoolean(includeAllCommits) != nil && *common.ParseBoolean(includeAllCommits),
		CommitsYear:       commitsYearInt,
		LineHeight:        lineHeightInt,
		TitleColor:        titleColor,
		RingColor:         ringColor,
		IconColor:         iconColor,
		TextColor:         textColor,
		TextBold:          common.ParseBoolean(textBold) != nil && *common.ParseBoolean(textBold),
		BgColor:           bgColor,
		Theme:             theme,
		CustomTitle:       customTitle,
		BorderRadius:      borderRadiusFloat,
		BorderColor:       borderColor,
		NumberFormat:      numberFormat,
		NumberPrecision:   numberPrecisionInt,
		Locale:            strings.ToLower(locale),
		DisableAnimations: common.ParseBoolean(disableAnimations) != nil && *common.ParseBoolean(disableAnimations),
		RankIcon:          rankIcon,
		Show:              showStats,
	})

	w.WriteHeader(http.StatusOK)
	io.WriteString(w, cardSVG)
}

func containsString(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
