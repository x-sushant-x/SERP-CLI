package models

import (
	"encoding/json"
	"time"
)

type GoogleSearchResponse struct {
	SearchMetadata struct {
		ID               string    `json:"id"`
		Status           string    `json:"status"`
		CreatedAt        time.Time `json:"created_at"`
		RequestTimeTaken float64   `json:"request_time_taken"`
		ParsingTimeTaken float64   `json:"parsing_time_taken"`
		TotalTimeTaken   float64   `json:"total_time_taken"`
		RequestURL       string    `json:"request_url"`
		HTMLURL          string    `json:"html_url"`
		JSONURL          string    `json:"json_url"`
	} `json:"search_metadata"`
	SearchParameters struct {
		Engine string `json:"engine"`
		Q      string `json:"q"`
		Device string `json:"device"`
		Hl     string `json:"hl"`
		Gl     string `json:"gl"`
	} `json:"search_parameters"`
	SearchInformation struct {
		QueryDisplayed     string  `json:"query_displayed"`
		TotalResults       int     `json:"total_results"`
		TimeTakenDisplayed float64 `json:"time_taken_displayed"`
		DetectedLocation   string  `json:"detected_location"`
		HasNoResultsFor    bool    `json:"has_no_results_for"`
	} `json:"search_information"`
	AiOverview struct {
		Error      string "error"
		TextBlocks []struct {
			Type             string `json:"type"`
			Answer           string `json:"answer,omitempty"`
			ReferenceIndexes []int  `json:"reference_indexes,omitempty"`
			Items            []struct {
				Type             string `json:"type"`
				Answer           string `json:"answer"`
				ReferenceIndexes []int  `json:"reference_indexes,omitempty"`
			} `json:"items,omitempty"`
		} `json:"text_blocks"`
		Markdown       string `json:"markdown"`
		ReferenceLinks []struct {
			Index     int    `json:"index"`
			Title     string `json:"title"`
			Link      string `json:"link"`
			Snippet   string `json:"snippet"`
			Source    string `json:"source"`
			Favicon   string `json:"favicon"`
			Thumbnail string `json:"thumbnail,omitempty"`
			LinkToken string `json:"link_token,omitempty"`
		} `json:"reference_links"`
	} `json:"ai_overview"`
	Ads []struct {
		Position      int    `json:"position"`
		BlockPosition string `json:"block_position"`
		Title         string `json:"title"`
		Source        string `json:"source"`
		Domain        string `json:"domain"`
		DisplayedLink string `json:"displayed_link"`
		TrackingLink  string `json:"tracking_link"`
		Snippet       string `json:"snippet"`
		Sitelinks     struct {
			Expanded []struct {
				Title        string `json:"title"`
				Snippet      string `json:"snippet"`
				TrackingLink string `json:"tracking_link"`
			} `json:"expanded"`
		} `json:"sitelinks"`
		Favicon             string `json:"favicon"`
		AdvertiserInfoToken string `json:"advertiser_info_token"`
	} `json:"ads"`
	KnowledgeGraph json.RawMessage `json:"knowledge_graph"`
	OrganicResults []struct {
		Position                int      `json:"position"`
		Title                   string   `json:"title"`
		Link                    string   `json:"link"`
		LinkToken               string   `json:"link_token,omitempty"`
		Source                  string   `json:"source"`
		Domain                  string   `json:"domain"`
		DisplayedLink           string   `json:"displayed_link"`
		Snippet                 string   `json:"snippet"`
		SnippetHighlightedWords []string `json:"snippet_highlighted_words"`
		Sitelinks               struct {
			Expanded []struct {
				Title     string `json:"title"`
				Link      string `json:"link"`
				LinkToken string `json:"link_token"`
				Snippet   string `json:"snippet"`
			} `json:"expanded"`
		} `json:"sitelinks,omitempty"`
		Favicon string `json:"favicon"`
		Date    string `json:"date,omitempty"`
	} `json:"organic_results"`
	Perspectives []struct {
		Position     int       `json:"position"`
		Title        string    `json:"title"`
		Link         string    `json:"link"`
		LinkToken    string    `json:"link_token"`
		Author       string    `json:"author"`
		Source       string    `json:"source"`
		Date         string    `json:"date"`
		IsoDate      time.Time `json:"iso_date"`
		Reactions    string    `json:"reactions,omitempty"`
		Thumbnail    string    `json:"thumbnail,omitempty"`
		Topic        string    `json:"topic,omitempty"`
		Description  string    `json:"description,omitempty"`
		IsAiOverview bool      `json:"is_ai_overview,omitempty"`
	} `json:"perspectives"`
	InlineVideos []struct {
		Position   int    `json:"position"`
		Title      string `json:"title"`
		Link       string `json:"link"`
		Source     string `json:"source"`
		Channel    string `json:"channel"`
		Length     string `json:"length"`
		Image      string `json:"image"`
		KeyMoments []struct {
			Time      string `json:"time"`
			Seconds   int    `json:"seconds"`
			Title     string `json:"title"`
			Link      string `json:"link"`
			LinkToken string `json:"link_token"`
		} `json:"key_moments,omitempty"`
	} `json:"inline_videos"`
	RelatedSearches []struct {
		Query string `json:"query"`
		Link  string `json:"link"`
	} `json:"related_searches"`
	Pagination struct {
		Current int    `json:"current"`
		Next    string `json:"next"`
	} `json:"pagination"`
}
