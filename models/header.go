package models

type Header struct {
	SiteName        string `json:"site_name"`
	Language        string `json:"language"`
	Favicon         string `json:"favicon"`
	Header          string `json:"header"`
	CSSFile         string `json:"css_file"`
	TemplateCSSFile string `json:"template_css_file"`
	JSFile          string `json:"js_file"`
}
