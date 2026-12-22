package services

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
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
	baseURL      string
	jsonService  *JSONService
	tilesService *TilesService
	offlineMode  bool
}

func NewPageService(
	baseURL string,
	jsonService *JSONService,
	tilesService *TilesService,
	offlineMode bool,
) *PageService {
	return &PageService{
		baseURL:      baseURL,
		jsonService:  jsonService,
		tilesService: tilesService,
		offlineMode:  offlineMode,
	}
}

func (s *PageService) Load(requestPath string) (*PageData, error) {

	pageURL, err := utils.BuildJSONURL(
		s.baseURL,
		requestPath,
	)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidPath, err)
	}

	headerURL, err := utils.BuildJSONURL(s.baseURL, "header")
	if err != nil {
		return nil, err
	}

	footerURL, err := utils.BuildJSONURL(s.baseURL, "footer")
	if err != nil {
		return nil, err
	}

	isHome := strings.Trim(requestPath, "/") == "home" || strings.Trim(requestPath, "/") == ""

	var data PageData

	var pageErr, headerErr, footerErr error

	var wg sync.WaitGroup

	wg.Add(3)

	go func() {
		defer wg.Done()

		if isHome {
			raw, err := os.ReadFile("data/home.json")
			if err != nil {
				pageErr = fmt.Errorf("load prepared home: %w", err)
				return
			}
			pageErr = json.Unmarshal(raw, &data.Page)
			return
		}
		if s.offlineMode {
			name := strings.Trim(requestPath, "/")
			if name == "" {
				name = "home"
			}
			if strings.Contains(name, "/") || strings.Contains(name, "..") {
				pageErr = ErrInvalidPath
				return
			}
			raw, err := os.ReadFile("data/" + name + ".json")
			if os.IsNotExist(err) {
				pageErr = ErrNotFound
				return
			}
			if err != nil {
				pageErr = err
				return
			}
			pageErr = json.Unmarshal(raw, &data.Page)
			return
		}
		pageErr = s.jsonService.Fetch(pageURL, &data.Page)
	}()

	go func() {
		defer wg.Done()

		if s.offlineMode {
			raw, err := os.ReadFile("data/header.json")
			if err != nil {
				headerErr = err
				return
			}
			headerErr = json.Unmarshal(raw, &data.Header)
			return
		}
		headerErr = s.jsonService.Fetch(headerURL, &data.Header)
	}()

	go func() {
		defer wg.Done()

		if s.offlineMode {
			raw, err := os.ReadFile("data/footer.json")
			if err != nil {
				footerErr = err
				return
			}
			footerErr = json.Unmarshal(raw, &data.Footer)
			return
		}
		footerErr = s.jsonService.Fetch(footerURL, &data.Footer)
	}()

	wg.Wait()

	if pageErr != nil {
		return nil, pageErr
	}

	if headerErr != nil {
		return nil, fmt.Errorf(
			"failed to load header: %w",
			headerErr,
		)
	}

	if footerErr != nil {
		return nil, fmt.Errorf(
			"failed to load footer: %w",
			footerErr,
		)
	}

	if len(data.Page.TilesComponent) > 0 {

		var content string
		var err error
		if isHome {
			content, err = s.tilesService.RenderHome(data.Page.Body.Content, data.Page.TilesComponent)
		} else {
			content, err = s.tilesService.ReplaceTiles(data.Page.Body.Content, data.Page.TilesComponent)
		}

		if err != nil {
			return nil, fmt.Errorf(
				"failed to process property tiles: %w",
				err,
			)
		}

		data.Page.Body.Content = content
	}

	return &data, nil
}
