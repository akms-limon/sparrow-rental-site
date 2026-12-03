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

func (s *JSONService) Fetch(url string, target any) error {
	data, err := s.getData(url)
	if err != nil {
		return err
	}

	return json.Unmarshal(data, target)
}

func (s *JSONService) getData(url string) ([]byte, error) {
	if data, found := s.cache.Get(url); found {
		return data, nil
	}

	result, err, _ := s.group.Do(url, func() (any, error) {
		if data, found := s.cache.Get(url); found {
			return data, nil
		}

		resp, err := s.client.Get(url)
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
				"unexpected CDN status: %d",
				resp.StatusCode,
			)
		}

		data, err := io.ReadAll(
			io.LimitReader(resp.Body, 10*1024*1024),
		)
		if err != nil {
			return nil, err
		}

		if !json.Valid(data) {
			return nil, fmt.Errorf("invalid JSON response")
		}

		s.cache.Set(url, data)

		return data, nil
	})

	if err != nil {
		return nil, err
	}

	return result.([]byte), nil
}