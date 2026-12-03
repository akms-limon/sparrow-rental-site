package services

import (
	"errors"
	"fmt"
	"sync"

	"sparrow-rental-site/models"
	"sparrow-rental-site/utils"
)

var ErrInvalidPath = errors.New("invalid request path")

type PageData struct {
	Header models.Header
	Page   models.Page
	Footer models.Footer
}

type PageService struct {
	baseURL     string
	jsonService *JSONService
}

func NewPageService(
	baseURL string,
	jsonService *JSONService,
) *PageService {
	return &PageService{
		baseURL:     baseURL,
		jsonService: jsonService,
	}
}

func (s *PageService) Load(requestPath string) (*PageData, error) {
	pageURL, err := utils.BuildJSONURL(s.baseURL, requestPath)
	if err != nil {
		return nil, ErrInvalidPath
	}

	headerURL, err := utils.BuildJSONURL(s.baseURL, "/header")
	if err != nil {
		return nil, err
	}

	footerURL, err := utils.BuildJSONURL(s.baseURL, "/footer")
	if err != nil {
		return nil, err
	}

	var data PageData
	var wg sync.WaitGroup

	var headerErr, pageErr, footerErr error

	wg.Add(3)

	go func() {
		defer wg.Done()
		headerErr = s.jsonService.Fetch(headerURL, &data.Header)
	}()

	go func() {
		defer wg.Done()
		pageErr = s.jsonService.Fetch(pageURL, &data.Page)
	}()

	go func() {
		defer wg.Done()
		footerErr = s.jsonService.Fetch(footerURL, &data.Footer)
	}()

	wg.Wait()

	if pageErr != nil {
		return nil, pageErr
	}

	if headerErr != nil {
		return nil, fmt.Errorf("header fetch failed: %v", headerErr)
	}

	if footerErr != nil {
		return nil, fmt.Errorf("footer fetch failed: %v", footerErr)
	}

	return &data, nil
}
