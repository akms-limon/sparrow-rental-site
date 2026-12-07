package services

import (
	"net/url"
	"strings"
	"sync"

	"sparrow-rental-site/models"
	"sparrow-rental-site/utils"
)

const propertyLimit = 12

type PropertyService struct {
	baseURL         string
	origin          string
	imageBaseURL    string
	jsonService     *JSONService
	locationService *LocationService
	imageService    *PropertyImageService
}

func NewPropertyService(
	baseURL string,
	origin string,
	imageBaseURL string,
	jsonService *JSONService,
	locationService *LocationService,
	imageService *PropertyImageService,
) *PropertyService {
	return &PropertyService{
		baseURL:         baseURL,
		origin:          origin,
		imageBaseURL:    imageBaseURL,
		jsonService:     jsonService,
		locationService: locationService,
		imageService:    imageService,
	}
}

func (s *PropertyService) LoadProperties(
	keyword string,
) ([]models.PropertyItem, error) {
	slug, err := s.locationService.ResolveLocation(keyword)
	if err != nil {
		return nil, err
	}

	location := strings.ReplaceAll(slug, "/", ":")

	params := url.Values{}

	params.Set("items", "1")
	params.Set("sections", "1")
	params.Set("locationDetails", "1")

	apiURL := utils.TravelAPIURL(
		s.baseURL,
		"/category/details/"+location,
		params,
	)

	var response models.PropertyResponse

	err = s.jsonService.Fetch(
		apiURL,
		&response,
		s.origin,
	)
	if err != nil {
		return nil, err
	}

	candidates := collectProperties(response.Result)

	return s.filterValidProperties(candidates), nil
}

func collectProperties(
	result models.PropertyResult,
) []models.PropertyItem {
	properties := make([]models.PropertyItem, 0)

	seen := make(map[string]bool)

	addProperties := func(items []models.PropertyItem) {
		for _, item := range items {

			if item.ID == "" {
				continue
			}

			if seen[item.ID] {
				continue
			}

			if !item.Published {
				continue
			}

			if item.Property.IsActivityType {
				continue
			}

			if strings.TrimSpace(
				item.Property.FeatureImage,
			) == "" {
				continue
			}

			seen[item.ID] = true

			properties = append(properties, item)
		}
	}

	addProperties(result.Items)

	for _, section := range result.Sections {
		addProperties(section.Items)
	}

	return properties
}

func (s *PropertyService) filterValidProperties(
	candidates []models.PropertyItem,
) []models.PropertyItem {
	properties := make(
		[]models.PropertyItem,
		0,
		propertyLimit,
	)

	for start := 0; start < len(candidates); {
		remaining := propertyLimit - len(properties)

		if remaining <= 0 {
			break
		}

		batchSize := imageConcurrency

		if remaining < batchSize {
			batchSize = remaining
		}

		end := start + batchSize

		if end > len(candidates) {
			end = len(candidates)
		}

		batch := candidates[start:end]

		results := make([]bool, len(batch))

		var wg sync.WaitGroup

		for i, item := range batch {
			wg.Add(1)

			go func(
				index int,
				property models.PropertyItem,
			) {
				defer wg.Done()

				imageURL := utils.PropertyImageURL(
					s.imageBaseURL,
					property.Property.FeatureImage,
				)

				results[index] = s.imageService.IsValid(
					imageURL,
				)
			}(i, item)
		}

		wg.Wait()

		for i, valid := range results {
			if !valid {
				continue
			}

			properties = append(
				properties,
				batch[i],
			)

			if len(properties) == propertyLimit {
				return properties
			}
		}

		start = end
	}

	return properties
}