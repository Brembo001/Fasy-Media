package metadata

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type EnrichResult struct {
	Title        string
	Overview     string
	Year         int
	PosterPath   string
	BackdropPath string
	Source       string
}

type ProviderConfig struct {
	TMDBKey          string `json:"tmdb_api_key"`
	OMDBKey          string `json:"omdb_api_key"`
	OpenSubtitlesKey string `json:"opensubtitles_api_key"`
	AutoEnrich       bool   `json:"auto_enrich"`
}

type Client struct {
	httpClient *http.Client
	artworkDir string
}

func NewClient(dataDir string) *Client {
	artDir := filepath.Join(dataDir, "artwork")
	_ = os.MkdirAll(artDir, 0o750)
	return &Client{
		httpClient: &http.Client{Timeout: 15 * time.Second},
		artworkDir: artDir,
	}
}

func (c *Client) Enrich(ctx context.Context, cfg ProviderConfig, mediaID int64, mediaType, title, seriesName string, year int) (*EnrichResult, error) {
	queryTitle := title
	if mediaType == "episode" && seriesName != "" {
		queryTitle = seriesName
	}

	if strings.TrimSpace(cfg.TMDBKey) != "" {
		if res, err := c.fetchTMDB(ctx, cfg.TMDBKey, mediaID, mediaType, queryTitle, year); err == nil {
			return res, nil
		}
	}
	if strings.TrimSpace(cfg.OMDBKey) != "" {
		if res, err := c.fetchOMDB(ctx, cfg.OMDBKey, mediaID, mediaType, queryTitle, year); err == nil {
			return res, nil
		}
	}

	if strings.TrimSpace(cfg.TMDBKey) == "" && strings.TrimSpace(cfg.OMDBKey) == "" {
		return nil, fmt.Errorf("no metadata API key configured (add TMDb or OMDb key in Settings)")
	}
	return nil, fmt.Errorf("no metadata match found for %q", queryTitle)
}

func (c *Client) fetchTMDB(ctx context.Context, apiKey string, mediaID int64, mediaType, query string, year int) (*EnrichResult, error) {
	kind := "movie"
	if mediaType == "episode" || mediaType == "shows" {
		kind = "tv"
	}

	u := fmt.Sprintf("https://api.themoviedb.org/3/search/%s?api_key=%s&query=%s",
		kind, url.QueryEscape(apiKey), url.QueryEscape(query))
	if year > 0 && kind == "movie" {
		u += fmt.Sprintf("&year=%d", year)
	}

	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("TMDb HTTP %d", resp.StatusCode)
	}

	var body struct {
		Results []struct {
			Title        string `json:"title"`
			Name         string `json:"name"`
			Overview     string `json:"overview"`
			ReleaseDate  string `json:"release_date"`
			FirstAirDate string `json:"first_air_date"`
			PosterPath   string `json:"poster_path"`
			BackdropPath string `json:"backdrop_path"`
		} `json:"results"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil || len(body.Results) == 0 {
		return nil, fmt.Errorf("no TMDb results")
	}

	top := body.Results[0]
	out := &EnrichResult{
		Title:    top.Title,
		Overview: top.Overview,
		Source:   "tmdb",
	}
	if out.Title == "" {
		out.Title = top.Name
	}
	dateStr := top.ReleaseDate
	if dateStr == "" {
		dateStr = top.FirstAirDate
	}
	if len(dateStr) >= 4 {
		out.Year, _ = strconv.Atoi(dateStr[:4])
	}

	if top.PosterPath != "" {
		if p, err := c.downloadImage(ctx, "https://image.tmdb.org/t/p/w500"+top.PosterPath, fmt.Sprintf("%d_poster.jpg", mediaID)); err == nil {
			out.PosterPath = p
		}
	}
	if top.BackdropPath != "" {
		if p, err := c.downloadImage(ctx, "https://image.tmdb.org/t/p/w1280"+top.BackdropPath, fmt.Sprintf("%d_backdrop.jpg", mediaID)); err == nil {
			out.BackdropPath = p
		}
	}

	return out, nil
}

func (c *Client) fetchOMDB(ctx context.Context, apiKey string, mediaID int64, mediaType, query string, year int) (*EnrichResult, error) {
	u := fmt.Sprintf("https://www.omdbapi.com/?apikey=%s&t=%s", url.QueryEscape(apiKey), url.QueryEscape(query))
	if year > 0 {
		u += fmt.Sprintf("&y=%d", year)
	}
	if mediaType == "episode" {
		u += "&type=series"
	}

	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var body struct {
		Response string `json:"Response"`
		Title    string `json:"Title"`
		Year     string `json:"Year"`
		Plot     string `json:"Plot"`
		Poster   string `json:"Poster"`
		Error    string `json:"Error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil || body.Response != "True" {
		return nil, fmt.Errorf("no OMDb results")
	}

	out := &EnrichResult{
		Title:    body.Title,
		Overview: body.Plot,
		Source:   "omdb",
	}
	if len(body.Year) >= 4 {
		out.Year, _ = strconv.Atoi(body.Year[:4])
	}
	if body.Poster != "" && body.Poster != "N/A" {
		if p, err := c.downloadImage(ctx, body.Poster, fmt.Sprintf("%d_poster.jpg", mediaID)); err == nil {
			out.PosterPath = p
		}
	}
	return out, nil
}

func (c *Client) downloadImage(ctx context.Context, imgURL, filename string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, imgURL, nil)
	if err != nil {
		return "", err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("image HTTP %d", resp.StatusCode)
	}

	dest := filepath.Join(c.artworkDir, filename)
	f, err := os.Create(dest)
	if err != nil {
		return "", err
	}
	defer f.Close()
	if _, err := io.Copy(f, io.LimitReader(resp.Body, 10<<20)); err != nil {
		return "", err
	}
	return dest, nil
}
