package newsapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

type Article struct {
	UUID        string   `json:"uuid"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Categories  []string `json:"categories"`
}

type apiResponse struct {
	Data []Article `json:"data"`
}

// Fetch returns articles about local events published since the 1st of the current month.
func Fetch(ctx context.Context, token string) ([]Article, error) {
	now := time.Now().UTC()
	firstOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC).Format("2006-01-02")

	q := url.Values{
		"api_token":       {token},
		"search":          {"Singapore events OR Singapore festival OR Singapore exhibition OR Singapore pop-up OR Singapore limited-time"},
		"categories":      {"entertainment"},
		"published_after": {firstOfMonth},
		"language":        {"en"},
		"locale":          {"sg"},
		"limit":           {"5"},
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		"https://api.thenewsapi.com/v1/news/all?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("news api status %d", resp.StatusCode)
	}

	var r apiResponse
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return nil, err
	}
	return r.Data, nil
}
