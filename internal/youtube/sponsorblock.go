package youtube

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

type SponsorSegment struct {
	Category string    `json:"category"`
	Segment  []float64 `json:"segment"` // [start, end]
	UUID     string    `json:"UUID"`
}

// FetchSponsorSegments queries the public SponsorBlock API for a YouTube video ID.
func (c *Client) FetchSponsorSegments(ctx context.Context, videoID string) ([]SponsorSegment, error) {
	cats := `["sponsor","intro","outro","selfpromo","interaction"]`
	u := fmt.Sprintf("https://sponsor.ajay.app/api/skipSegments?videoID=%s&categories=%s",
		url.QueryEscape(videoID), url.QueryEscape(cats))

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "FasyMedia/0.1")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return []SponsorSegment{}, nil
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("SponsorBlock HTTP %d", resp.StatusCode)
	}

	var segs []SponsorSegment
	if err := json.NewDecoder(resp.Body).Decode(&segs); err != nil {
		return []SponsorSegment{}, nil
	}
	return segs, nil
}
