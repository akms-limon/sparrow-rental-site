package utils

import (
	"fmt"
	"math/rand"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"sparrow-rental-site/models"
)

func BuildPropertyCards(
	items []models.PropertyItem,
	images []string,
) []models.PropertyCard {

	cards := make([]models.PropertyCard, 0, len(items))

	for _, item := range items {
		property := item.Property

		card := models.PropertyCard{
			ID:          item.ID,
			URL:         "/property/" + url.PathEscape(strings.NewReplacer(" ", "-", "/", "-", "?", "-", "#", "-").Replace(strings.ToLower(strings.TrimSpace(property.PropertyName)))) + "/" + url.PathEscape(item.ID),
			Name:        property.PropertyName,
			Type:        property.PropertyType,
			ImageURL:    RandomPropertyImage(images),
			Price:       FormatPropertyPrice(property.Price),
			Rating:      FormatPropertyRating(property.ReviewScore),
			StarRating:  int(property.StarRating),
			ReviewCount: property.Counts.Reviews,
			Amenities:   FormatPropertyAmenities(property.TopAmenities),
			Location:    FormatPropertyLocation(item.GeoInfo.Display),
			EcoFriendly: property.EcoFriendly,
			Provider:    PropertyProvider(item.ID),
		}

		cards = append(cards, card)
	}

	return cards
}

// DiscoverPropertyImages reads the dedicated local property image directory.
func DiscoverPropertyImages() ([]string, error) {
	const dir = "static/img/property-slider"
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var images []string
	for _, entry := range entries {
		if !entry.Type().IsRegular() {
			continue
		}
		switch strings.ToLower(filepath.Ext(entry.Name())) {
		case ".jpg", ".jpeg", ".png", ".webp", ".avif", ".gif":
			images = append(images, "/"+dir+"/"+url.PathEscape(entry.Name()))
		}
	}
	if len(images) == 0 {
		return nil, fmt.Errorf("no property images in %s", dir)
	}
	return images, nil
}

func RandomPropertyImage(images []string) string {
	if len(images) == 0 {
		return ""
	}
	return images[rand.Intn(len(images))]
}

func FormatPropertyPrice(price float64) string {
	if price <= 0 {
		return ""
	}

	return fmt.Sprintf("From $%.0f", price)
}

func FormatPropertyRating(rating float64) string {
	if rating <= 0 {
		return ""
	}

	return fmt.Sprintf("%.1f", rating)
}

func FormatPropertyAmenities(amenities []string) []string {
	const limit = 3

	if len(amenities) > limit {
		return amenities[:limit]
	}

	return amenities
}

func FormatPropertyLocation(display string) string {
	parts := strings.Split(display, ",")

	locations := make([]string, 0, len(parts))

	for _, part := range parts {
		part = strings.TrimSpace(part)

		if part != "" {
			locations = append(locations, part)
		}
	}

	if len(locations) <= 2 {
		return strings.Join(locations, " > ")
	}

	return strings.Join(locations[:2], " > ")
}

func PropertyProvider(id string) string {
	prefix, _, _ := strings.Cut(id, "-")

	switch strings.ToUpper(prefix) {
	case "BC":
		return "Booking.com"

	case "HA":
		return "Vrbo"

	case "EP":
		return "Expedia"

	default:
		return ""
	}
}

// PropertyURL returns the first valid absolute HTTPS/HTTP partner destination.
func PropertyURL(partner models.PropertyPartner) string {
	for _, raw := range []string{partner.URL, partner.CacheURL} {
		u, err := url.Parse(strings.TrimSpace(raw))
		if err == nil && u.Hostname() != "" && u.User == nil && (u.Scheme == "https" || u.Scheme == "http") {
			return u.String()
		}
	}
	return ""
}
