package preprocess

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/net/html"
	"sparrow-rental-site/models"
)

// Placeholder is the exact marker shared by preparation and rendering.
func Placeholder(id string) string {
	return `{{template "property-tiles" (index .Sections ` + strconv.Quote(id) + `)}}`
}

type span struct {
	start, end int
	id         string
}
type openBlock struct {
	start, depth int
	id, tag      string
}

// Home preserves every JSON value except body.content and edits only the
// original byte ranges inside explicitly closed property elements.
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
	var components []models.TilesComponent
	if err := json.Unmarshal(root["tiles_component"], &components); err != nil {
		return nil, err
	}
	wanted := map[string]bool{}
	for _, c := range components {
		if c.TilesComponentType != "property" {
			continue
		}
		id := c.TilesBlockID
		if id == "" || wanted[id] {
			return nil, fmt.Errorf("empty or duplicate property block ID %q", id)
		}
		for _, r := range id {
			if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_') {
				return nil, fmt.Errorf("unsupported block ID %q", id)
			}
		}
		wanted[id] = true
	}
	if len(wanted) == 0 {
		return raw, nil
	}
	z := html.NewTokenizer(strings.NewReader(content))
	seen := map[string]bool{}
	var active *openBlock
	var spans []span
	offset := 0
	for {
		typ := z.Next()
		if typ == html.ErrorToken {
			if z.Err() != io.EOF {
				return nil, z.Err()
			}
			break
		}
		start := offset
		offset += len(z.Raw())
		if typ != html.StartTagToken && typ != html.EndTagToken && typ != html.SelfClosingTagToken {
			continue
		}
		token := z.Token()
		if typ == html.EndTagToken {
			if active != nil && token.Data == active.tag {
				active.depth--
				if active.depth == 0 {
					spans = append(spans, span{active.start, start, active.id})
					active = nil
				}
			}
			continue
		}
		id := ""
		for _, a := range token.Attr {
			if a.Key == "id" && wanted[a.Val] {
				id = a.Val
				break
			}
		}
		if id != "" {
			if seen[id] || active != nil || typ == html.SelfClosingTagToken {
				return nil, fmt.Errorf("duplicate, nested or self-closing property block %q", id)
			}
			seen[id] = true
			active = &openBlock{offset, 1, id, token.Data}
		} else if active != nil && typ == html.StartTagToken && token.Data == active.tag {
			active.depth++
		}
	}
	if active != nil || len(spans) != len(wanted) {
		return nil, fmt.Errorf("missing or unclosed property block")
	}
	sort.Slice(spans, func(i, j int) bool { return spans[i].start > spans[j].start })
	for _, s := range spans {
		marker := Placeholder(s.id)
		if strings.Contains(content, marker) {
			return nil, fmt.Errorf("existing placeholder %q", s.id)
		}
		content = content[:s.start] + marker + content[s.end:]
	}
	var err error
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
