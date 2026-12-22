package utils

import (
	"fmt"
	"net/url"
	"strings"

	"sparrow-rental-site/models"
)

func BuildPropertyCards(
	items []models.PropertyItem,
	imageBaseURL string,
) []models.PropertyCard {

	cards := make([]models.PropertyCard, 0, len(items))

	for _, item := range items {
		property := item.Property

		card := models.PropertyCard{
			ID:          item.ID,
			URL:         PropertyURL(item.Partner),
			Name:        property.PropertyName,
			Type:        property.PropertyType,
			ImageURL:    PropertyImageURL(imageBaseURL, property.FeatureImage),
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

// Temporary image used for all property cards until the image service is fixed.
const temporaryPropertyImageURL = "https://cf.bstatic.com/xdata/images/xphoto/max1200/369712006.jpg?k=8706c693988eee15b0e64d6c4b4036264bd0a5332ceae797f860278d6336fdba&o="

func PropertyImageURL(baseURL, image string) string {
	return temporaryPropertyImageURL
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
