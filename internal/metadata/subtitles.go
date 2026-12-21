package metadata

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var reSafeLang = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,10}$`)

type SubtitleSearchResult struct {
	FileID   int64  `json:"file_id"`
	FileName string `json:"file_name"`
	Language string `json:"language"`
	Release  string `json:"release"`
	Downloads int   `json:"downloads"`
}

// SearchOpenSubtitles queries OpenSubtitles REST API v1 for subtitles matching query & languages.
func (c *Client) SearchOpenSubtitles(ctx context.Context, apiKey, query, languages string) ([]SubtitleSearchResult, error) {
	if strings.TrimSpace(apiKey) == "" {
		return nil, fmt.Errorf("OpenSubtitles API key is not configured (add it in Settings)")
	}
	if languages == "" {
		languages = "bg,en"
	}
	u := fmt.Sprintf("https://api.opensubtitles.com/api/v1/subtitles?query=%s&languages=%s",
		url.QueryEscape(query), url.QueryEscape(languages))

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Api-Key", apiKey)
	req.Header.Set("User-Agent", "FasyMedia v0.1")
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("OpenSubtitles HTTP %d", resp.StatusCode)
	}

	var body struct {
		Data []struct {
			Attributes struct {
				Language      string `json:"language"`
				Release       string `json:"release"`
				DownloadCount int    `json:"download_count"`
				Files         []struct {
					FileID   int64  `json:"file_id"`
					FileName string `json:"file_name"`
				} `json:"files"`
			} `json:"attributes"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, err
	}

	var results []SubtitleSearchResult
	for _, d := range body.Data {
		if len(d.Attributes.Files) == 0 {
			continue
		}
		f := d.Attributes.Files[0]
		results = append(results, SubtitleSearchResult{
			FileID:    f.FileID,
			FileName:  f.FileName,
			Language:  d.Attributes.Language,
			Release:   d.Attributes.Release,
			Downloads: d.Attributes.DownloadCount,
		})
	}
	return results, nil
}

// DownloadOpenSubtitle requests a download link from OpenSubtitles and saves the .srt next to mediaPath.
func (c *Client) DownloadOpenSubtitle(ctx context.Context, apiKey string, fileID int64, mediaPath, lang string) (string, error) {
	if strings.TrimSpace(apiKey) == "" {
		return "", fmt.Errorf("OpenSubtitles API key is not configured")
	}
	payload, _ := json.Marshal(map[string]int64{"file_id": fileID})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.opensubtitles.com/api/v1/download", bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	req.Header.Set("Api-Key", apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "FasyMedia v0.1")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("OpenSubtitles download HTTP %d", resp.StatusCode)
	}

	var dl struct {
		Link string `json:"link"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&dl); err != nil || dl.Link == "" {
		return "", fmt.Errorf("missing subtitle download link")
	}

	subResp, err := c.httpClient.Get(dl.Link)
	if err != nil {
		return "", err
	}
	defer subResp.Body.Close()

	stem := strings.TrimSuffix(mediaPath, filepath.Ext(mediaPath))
	cleanLang := strings.TrimSpace(lang)
	if !reSafeLang.MatchString(cleanLang) {
		cleanLang = "und"
	}
	dest := filepath.Clean(fmt.Sprintf("%s.%s.srt", stem, cleanLang))
	if filepath.Dir(dest) != filepath.Dir(filepath.Clean(mediaPath)) {
		return "", fmt.Errorf("invalid subtitle destination path")
	}
	out, err := os.Create(dest)
	if err != nil {
		return "", err
	}
	defer out.Close()
	if _, err := io.Copy(out, io.LimitReader(subResp.Body, 5<<20)); err != nil {
		return "", err
	}
	return dest, nil
}
