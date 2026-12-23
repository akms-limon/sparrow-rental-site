package services

import (
	"net/url"
	"sparrow-rental-site/models"
	"sparrow-rental-site/utils"
	"strconv"
	"strings"
)

func Locations() []string { return append([]string(nil), locationPool[:]...) }
func ResolveSlug(raw string) string {
	raw = strings.ToLower(strings.TrimSpace(raw))
	raw = strings.ReplaceAll(raw, "/", ":")
	for _, slug := range locationPool {
		parts := strings.Split(slug, ":")
		if raw == slug || raw == strings.ReplaceAll(parts[len(parts)-1], "-", " ") {
			return slug
		}
	}
	return ""
}
func (s *PropertyService) Browse(slug string, params url.Values) (models.PropertyResult, error) {
	if ResolveSlug(slug) != slug || slug == "" {
		return models.PropertyResult{}, ErrInvalidPath
	}
	q := url.Values{"items": {"1"}, "limit": {"20"}}
	for _, k := range []string{"cursor", "guests", "min_price", "max_price", "amenities", "property_type", "pet_friendly", "eco_friendly"} {
		if v := params.Get(k); v != "" {
			q.Set(k, v)
		}
	}
	var response models.PropertyResponse
	err := s.jsonService.Fetch(utils.TravelAPIURL(s.baseURL, "/v1/category/details/"+slug, q), &response, s.origin)
	return response.Result, err
}

// FindProperty uses the existing listing API, including pagination, without assuming a details endpoint.
func (s *PropertyService) FindProperty(id string) (models.PropertyItem, error) {
	q := url.Values{}
	seen := map[string]bool{}
	for {
		r, e := s.Browse("usa", q)
		if e != nil {
			return models.PropertyItem{}, e
		}
		for _, p := range r.Items {
			if p.ID == id {
				return p, nil
			}
		}
		if r.NextCursor == "" || seen[r.NextCursor] {
			break
		}
		seen[r.NextCursor] = true
		q.Set("cursor", r.NextCursor)
	}
	return models.PropertyItem{}, ErrNotFound
}
func LocationLabel(slug string) string {
	parts := strings.Split(slug, ":")
	for i, p := range parts {
		parts[i] = strings.Title(strings.ReplaceAll(p, "-", " "))
	}
	return strings.Join(parts, " > ")
}
func NextURL(q url.Values, cursor string) string {
	if cursor == "" {
		return ""
	}
	q.Set("cursor", cursor)
	return "/refine?" + q.Encode()
}
func CountLabel(n int) string { return strconv.Itoa(n) }
