package models

type PropertyResponse struct {
	Result PropertyResult `json:"Result"`
}

type PropertyResult struct {
	NextCursor string            `json:"NextCursor"`
	Count      int               `json:"Count"`
	Items      []PropertyItem    `json:"Items"`
	Sections   []PropertySection `json:"Sections"`
}

type PropertySection struct {
	Items []PropertyItem `json:"Items"`
}

type PropertyItem struct {
	ID        string          `json:"ID"`
	Feed      int             `json:"Feed"`
	Published bool            `json:"Published"`
	GeoInfo   PropertyGeoInfo `json:"GeoInfo"`
	Property  PropertyDetails `json:"Property"`
	Partner   PropertyPartner `json:"Partner"`
}

type PropertyPartner struct {
	URL      string `json:"URL"`
	CacheURL string `json:"CacheURL"`
}

type PropertyGeoInfo struct {
	Display string `json:"Display"`
}

type PropertyDetails struct {
	Description    string         `json:"Description"`
	PropertyName   string         `json:"PropertyName"`
	PropertyType   string         `json:"PropertyType"`
	FeatureImage   string         `json:"FeatureImage"`
	Price          float64        `json:"Price"`
	ReviewScore    float64        `json:"ReviewScore"`
	StarRating     float64        `json:"StarRating"`
	TopAmenities   []string       `json:"TopAmenities"`
	Counts         PropertyCounts `json:"Counts"`
	EcoFriendly    bool           `json:"EcoFriendly"`
	IsActivityType bool           `json:"IsActivityType"`
}

type PropertyCounts struct {
	Bedrooms  int `json:"Bedrooms"`
	Bathrooms int `json:"Bathrooms"`
	Guests    int `json:"Guests"`
	Reviews   int `json:"Reviews"`
}

// PropertyCard contains data required by the HTML template.
type PropertyCard struct {
	ID          string
	Name        string
	Type        string
	ImageURL    string
	Price       string
	Rating      string
	StarRating  int
	ReviewCount int
	Amenities   []string
	Location    string
	EcoFriendly bool
	Provider    string
	ButtonText  string
	URL         string
}
