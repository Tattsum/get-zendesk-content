package models

import "time"

type Article struct {
	ID                int       `json:"id"`
	URL               string    `json:"url"`
	HTMLURL           string    `json:"html_url"`
	AuthorID          int       `json:"author_id"`
	CommentsDisabled  bool      `json:"comments_disabled"`
	Draft             bool      `json:"draft"`
	Promoted          bool      `json:"promoted"`
	Position          int       `json:"position"`
	VoteSum           int       `json:"vote_sum"`
	VoteCount         int       `json:"vote_count"`
	SectionID         int       `json:"section_id"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
	Name              string    `json:"name"`
	Title             string    `json:"title"`
	SourceLocale      string    `json:"source_locale"`
	Locale            string    `json:"locale"`
	Outdated          bool      `json:"outdated"`
	OutdatedLocales   []string  `json:"outdated_locales"`
	EditedAt          time.Time `json:"edited_at"`
	UserSegmentID     *int      `json:"user_segment_id"`
	PermissionGroupID *int      `json:"permission_group_id"`
	LabelNames        []string  `json:"label_names"`
	Body              string    `json:"body"`
}

type ArticleResponse struct {
	Article Article `json:"article"`
}

type ArticlesResponse struct {
	Articles []Article `json:"articles"`
	Meta     Meta      `json:"meta"`
	Links    Links     `json:"links"`

	// Legacy fields for backward compatibility
	Page      string  `json:"page"`
	PageCount int     `json:"page_count"`
	PerPage   int     `json:"per_page"`
	Count     int     `json:"count"`
	NextPage  *string `json:"next_page"`
	PrevPage  *string `json:"previous_page"`
}

type Meta struct {
	HasMore      bool   `json:"has_more"`
	AfterCursor  string `json:"after_cursor"`
	BeforeCursor string `json:"before_cursor"`
}

type Links struct {
	First string  `json:"first"`
	Last  string  `json:"last"`
	Next  *string `json:"next"`
	Prev  *string `json:"prev"`
}

type Section struct {
	ID              int       `json:"id"`
	URL             string    `json:"url"`
	HTMLURL         string    `json:"html_url"`
	CategoryID      int       `json:"category_id"`
	Position        int       `json:"position"`
	Sorting         string    `json:"sorting"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
	Name            string    `json:"name"`
	Description     string    `json:"description"`
	Locale          string    `json:"locale"`
	SourceLocale    string    `json:"source_locale"`
	Outdated        bool      `json:"outdated"`
	ParentSectionID *int      `json:"parent_section_id"`
	ThemeTemplate   string    `json:"theme_template"`
}

type SectionsResponse struct {
	Sections  []Section `json:"sections"`
	Page      string    `json:"page"`
	PageCount int       `json:"page_count"`
	PerPage   int       `json:"per_page"`
	Count     int       `json:"count"`
	NextPage  *string   `json:"next_page"`
	PrevPage  *string   `json:"previous_page"`
}

type Category struct {
	ID           int       `json:"id"`
	URL          string    `json:"url"`
	HTMLURL      string    `json:"html_url"`
	Position     int       `json:"position"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	Name         string    `json:"name"`
	Description  string    `json:"description"`
	Locale       string    `json:"locale"`
	SourceLocale string    `json:"source_locale"`
	Outdated     bool      `json:"outdated"`
}

type CategoriesResponse struct {
	Categories []Category `json:"categories"`
	Page       string     `json:"page"`
	PageCount  int        `json:"page_count"`
	PerPage    int        `json:"per_page"`
	Count      int        `json:"count"`
	NextPage   *string    `json:"next_page"`
	PrevPage   *string    `json:"previous_page"`
}
