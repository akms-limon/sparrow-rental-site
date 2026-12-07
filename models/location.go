package models

type LocationResponse struct {
	GeoInfo struct {
		LocationSlug string `json:"LocationSlug"`
	} `json:"GeoInfo"`
}
