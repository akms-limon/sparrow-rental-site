package models

type Page struct {
	Head           PageHead         `json:"head"`
	Body           PageBody         `json:"body"`
	TilesComponent []TilesComponent `json:"tiles_component"`
}

type PageHead struct {
	Title        string   `json:"title"`
	MetaInfo     MetaInfo `json:"meta_info"`
	JSFile       string   `json:"js_file"`
	CSSFile      string   `json:"css_file"`
	CanonicalURL string   `json:"canonical_url"`
}

type PageBody struct {
	Content string `json:"content"`
}

type MetaInfo struct {
	MetaDescription string `json:"meta_description"`
	MetaKeywords    string `json:"meta_keywords"`
	OGTitle         string `json:"og_title"`
	OGDescription   string `json:"og_description"`
	OGImage         string `json:"og_image"`
	OGURL           string `json:"og_url"`
}
