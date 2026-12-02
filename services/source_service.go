package services

import (
    "encoding/json"
    "errors"
    "fmt"
    "net/http"
    "strings"
    "sync"
    "time"

    "travel/config"
)

var ErrNotFound = errors.New("json not found")

var cache sync.Map

var client = &http.Client{
    Timeout: 10 * time.Second,
}

func FetchJSON(fileName string) (json.RawMessage, error) {
    if data, exists := cache.Load(fileName); exists {
        return data.(json.RawMessage), nil
    }

    url := strings.TrimRight(config.AppConfig.BaseURL, "/") +
        "/" + fileName

    resp, err := client.Get(url)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    if resp.StatusCode == http.StatusNotFound {
        return nil, ErrNotFound
    }

    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf(
            "unexpected status: %d", resp.StatusCode,
        )
    }

    var data json.RawMessage

    if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
        return nil, err
    }

    cache.Store(fileName, data)

    return data, nil
}