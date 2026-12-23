package services

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"sparrow-rental-site/cache"

	"golang.org/x/sync/singleflight"
)

var ErrNotFound = errors.New("page not found")

type JSONService struct {
	client *http.Client
	cache  *cache.Cache
	group  singleflight.Group
}

func NewJSONService(
	client *http.Client,
	cacheStore *cache.Cache,
) *JSONService {
	return &JSONService{
		client: client,
		cache:  cacheStore,
	}
}

func (s *JSONService) Fetch(
	url string,
	target any,
	origin ...string,
) error {
	requestOrigin := ""

	if len(origin) > 0 {
		requestOrigin = origin[0]
	}

	data, err := s.getData(url, requestOrigin)
	if err != nil {
		return err
	}

	return json.Unmarshal(data, target)
}

func (s *JSONService) getData(
	url string,
	origin string,
) ([]byte, error) {

	cacheKey := url

	if origin != "" {
		cacheKey = origin + "|" + url
	}

	if data, found := s.cache.Get(cacheKey); found {
		return data, nil
	}

	result, err, _ := s.group.Do(cacheKey, func() (any, error) {

		if data, found := s.cache.Get(cacheKey); found {
			return data, nil
		}

		req, err := http.NewRequest(http.MethodGet, url, nil)
		if err != nil {
			return nil, err
		}

		req.Header.Set("Accept", "application/json")

		if origin != "" {
			req.Header.Set("Origin", origin)
		}

		resp, err := s.client.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()

		if resp.StatusCode == http.StatusNotFound ||
			resp.StatusCode == http.StatusForbidden {
			return nil, ErrNotFound
		}

		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf(
				"unexpected response status: %d",
				resp.StatusCode,
			)
		}

		data, err := io.ReadAll(
			io.LimitReader(resp.Body, 10*1024*1024+1),
		)
		if err != nil {
			return nil, err
		}

		if len(data) > 10*1024*1024 {
			return nil, fmt.Errorf("JSON response exceeds 10 MiB")
		}

		if !json.Valid(data) {
			return nil, fmt.Errorf("invalid JSON response")
		}

		s.cache.Set(cacheKey, data)

		return data, nil
	})

	if err != nil {
		return nil, err
	}

	return result.([]byte), nil
}
