package services

import (
	"context"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"
)

const (
	imageConcurrency = 8
	imageTimeout     = 5 * time.Second
)

type imageCacheEntry struct {
	valid     bool
	expiresAt time.Time
}

type PropertyImageService struct {
	client *http.Client
	mu     sync.RWMutex
	cache  map[string]imageCacheEntry
	group  singleflight.Group
	slots  chan struct{}
}

func NewPropertyImageService(
	client *http.Client,
) *PropertyImageService {
	return &PropertyImageService{
		client: client,
		cache:  make(map[string]imageCacheEntry),
		slots:  make(chan struct{}, imageConcurrency),
	}
}

func (s *PropertyImageService) getCache(
	imageURL string,
) (bool, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	entry, found := s.cache[imageURL]

	if !found || time.Now().After(entry.expiresAt) {
		return false, false
	}

	return entry.valid, true
}

func (s *PropertyImageService) setCache(
	imageURL string,
	valid bool,
) {
	ttl := time.Hour

	if !valid {
		ttl = 5 * time.Minute
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.cache[imageURL] = imageCacheEntry{
		valid:     valid,
		expiresAt: time.Now().Add(ttl),
	}
}

func (s *PropertyImageService) IsValid(
	imageURL string,
) bool {
	imageURL = strings.TrimSpace(imageURL)

	if imageURL == "" {
		return false
	}

	if valid, found := s.getCache(imageURL); found {
		log.Printf("[IMAGE CACHE HIT] %t | %s", valid, imageURL)
		return valid
	}

	result, err, _ := s.group.Do(
		imageURL,
		func() (any, error) {
			if valid, found := s.getCache(imageURL); found {
				return valid, nil
			}

			s.slots <- struct{}{}

			defer func() {
				<-s.slots
			}()

			valid := s.validateImage(imageURL)

			s.setCache(imageURL, valid)

			return valid, nil
		},
	)

	if err != nil {
		return false
	}

	valid, ok := result.(bool)

	return ok && valid
}

func (s *PropertyImageService) validateImage(
	imageURL string,
) bool {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		imageTimeout,
	)
	defer cancel()

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodHead,
		imageURL,
		nil,
	)
	if err != nil {
		return false
	}

	req.Header.Set("Accept", "image/*")

	start := time.Now()

	log.Printf("[IMAGE REQUEST] HEAD %s", imageURL)

	resp, err := s.client.Do(req)
	if err != nil {
		log.Printf("[IMAGE ERROR] %s | %v", imageURL, err)
		return false
	}

	status := resp.StatusCode
	contentType := resp.Header.Get("Content-Type")

	resp.Body.Close()

	log.Printf(
		"[IMAGE RESPONSE] %d | %s | %v | %s",
		status,
		contentType,
		time.Since(start),
		imageURL,
	)

	if status == http.StatusMethodNotAllowed ||
		status == http.StatusNotImplemented {
		return s.validateWithGET(ctx, imageURL)
	}

	return status == http.StatusOK &&
		strings.HasPrefix(
			strings.ToLower(contentType),
			"image/",
		)
}

func (s *PropertyImageService) validateWithGET(
	ctx context.Context,
	imageURL string,
) bool {
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		imageURL,
		nil,
	)
	if err != nil {
		return false
	}

	req.Header.Set("Accept", "image/*")
	req.Header.Set("Range", "bytes=0-511")

	log.Printf("[IMAGE REQUEST] GET %s", imageURL)

	resp, err := s.client.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	contentType := resp.Header.Get("Content-Type")

	log.Printf(
		"[IMAGE RESPONSE] %d | %s | %s",
		resp.StatusCode,
		contentType,
		imageURL,
	)

	validStatus := resp.StatusCode == http.StatusOK ||
		resp.StatusCode == http.StatusPartialContent

	return validStatus &&
		strings.HasPrefix(
			strings.ToLower(contentType),
			"image/",
		)
}