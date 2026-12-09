package preprocess

import (
	"encoding/json"
	"fmt"
	"html/template"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"sparrow-rental-site/models"
)

// Home preserves unknown JSON fields and replaces only property block contents.
func Home(raw []byte) ([]byte, error) {
	var root map[string]json.RawMessage
	if err := json.Unmarshal(raw, &root); err != nil {
		return nil, err
	}
	var body map[string]json.RawMessage
	if err := json.Unmarshal(root["body"], &body); err != nil {
		return nil, err
	}
	var content string
	if err := json.Unmarshal(body["content"], &content); err != nil {
		return nil, err
	}
	if strings.Contains(content, "{{") {
		return nil, fmt.Errorf("source contains template delimiters")
	}
	var components []models.TilesComponent
	if err := json.Unmarshal(root["tiles_component"], &components); err != nil {
		return nil, err
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(content))
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for _, c := range components {
		if c.TilesComponentType != "property" {
			continue
		}
		id := c.TilesBlockID
		if strings.TrimSpace(id) == "" || seen[id] {
			return nil, fmt.Errorf("empty or duplicate property block ID %q", id)
		}
		seen[id] = true
		block := doc.Find("[id]").FilterFunction(func(_ int, s *goquery.Selection) bool { v, _ := s.Attr("id"); return v == id })
		if block.Length() != 1 {
			return nil, fmt.Errorf("expected exactly one block %q", id)
		}
		// SetText escapes HTML; restrict IDs so template syntax survives serialization.
		for _, r := range id {
			if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_') {
				return nil, fmt.Errorf("unsupported block ID %q", id)
			}
		}
		block.SetText(`{{template "property-tiles" (index .Sections ` + strconv.Quote(id) + `)}}`)
	}
	if len(seen) == 0 {
		return nil, fmt.Errorf("no property blocks found")
	}
	content, err = doc.Find("body").Html()
	if err != nil {
		return nil, err
	}
	// HTML text serialization may escape quotes; restore only our exact actions.
	for id := range seen {
		action := `{{template "property-tiles" (index .Sections ` + strconv.Quote(id) + `)}}`
		content = strings.ReplaceAll(content, strings.ReplaceAll(action, `"`, "&#34;"), action)
		content = strings.ReplaceAll(content, strings.ReplaceAll(action, `"`, "&quot;"), action)
		if strings.Count(content, action) != 1 {
			return nil, fmt.Errorf("missing placeholder %q", id)
		}
	}
	if _, err := template.New("home").Parse(content); err != nil {
		return nil, err
	}
	body["content"], err = json.Marshal(content)
	if err != nil {
		return nil, err
	}
	root["body"], err = json.Marshal(body)
	if err != nil {
		return nil, err
	}
	return json.MarshalIndent(root, "", "  ")
}
