package youtube

import (
	"context"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

var (
	reChannelID     = regexp.MustCompile(`^UC[a-zA-Z0-9_-]{22}$`)
	reCanonicalUC   = regexp.MustCompile(`youtube\.com/channel/(UC[a-zA-Z0-9_-]{22})`)
	reRSSLink       = regexp.MustCompile(`feeds/videos\.xml\?channel_id=(UC[a-zA-Z0-9_-]{22})`)
	reExternalID    = regexp.MustCompile(`"externalId"\s*:\s*"(UC[a-zA-Z0-9_-]{22})"`)
	reJSONChannelID = regexp.MustCompile(`"channelId"\s*:\s*"(UC[a-zA-Z0-9_-]{22})"`)
	reMetaChannelID = regexp.MustCompile(`<meta\s+itemprop="identifier"\s+content="(UC[a-zA-Z0-9_-]{22})"`)
	reBrowseID      = regexp.MustCompile(`"browseId"\s*:\s*"(UC[a-zA-Z0-9_-]{22})"`)
	reOGImage       = regexp.MustCompile(`<meta\s+property="og:image"\s+content="([^"]+)"`)
	reOGDesc        = regexp.MustCompile(`<meta\s+property="og:description"\s+content="([^"]*)"`)
	reOGTitle       = regexp.MustCompile(`<meta\s+property="og:title"\s+content="([^"]*)"`)
)

type ResolvedChannel struct {
	ChannelID    string
	Handle       string
	Title        string
	Description  string
	ThumbnailURL string
	FeedURL      string
	ChannelURL   string
}

type Client struct {
	httpClient *http.Client
}

func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 20 * time.Second,
		},
	}
}

// FeedURLForChannel returns the official, API-key-free YouTube RSS feed URL.
func FeedURLForChannel(channelID string) string {
	return "https://www.youtube.com/feeds/videos.xml?channel_id=" + url.QueryEscape(channelID)
}

// ResolveChannel resolves any YouTube channel URL, video URL, @handle, or UC... channel ID
// without requiring an API key.
func (c *Client) ResolveChannel(ctx context.Context, rawInput string) (*ResolvedChannel, error) {
	input := strings.TrimSpace(rawInput)
	if input == "" {
		return nil, fmt.Errorf("channel URL, handle, or ID is required")
	}

	// Direct UC... channel ID
	if reChannelID.MatchString(input) {
		feedURL := FeedURLForChannel(input)
		res := &ResolvedChannel{
			ChannelID:  input,
			FeedURL:    feedURL,
			ChannelURL: "https://www.youtube.com/channel/" + input,
		}
		_ = c.enrichFromHTML(ctx, res.ChannelURL, res)
		feed, err := c.FetchFeed(ctx, feedURL)
		if err != nil {
			return nil, fmt.Errorf("fetch feed for %s: %w", input, err)
		}
		if res.Title == "" {
			res.Title = feed.ChannelTitle
		}
		return res, nil
	}

	// Normalize handle or URL
	targetURL := input
	var handle string
	if strings.HasPrefix(input, "@") {
		handle = input
		targetURL = "https://www.youtube.com/" + input
	} else if !strings.HasPrefix(input, "http://") && !strings.HasPrefix(input, "https://") {
		if strings.Contains(input, "youtube.com") || strings.Contains(input, "youtu.be") {
			targetURL = "https://" + input
		} else {
			handle = "@" + input
			targetURL = "https://www.youtube.com/@" + input
		}
	}

	parsedURL, err := url.Parse(targetURL)
	if err != nil {
		return nil, fmt.Errorf("invalid YouTube URL: %w", err)
	}

	// Validate host is YouTube
	host := strings.ToLower(parsedURL.Hostname())
	if host != "youtube.com" && host != "www.youtube.com" && host != "m.youtube.com" && host != "youtu.be" {
		return nil, fmt.Errorf("unsupported host %q: must be youtube.com or youtu.be", host)
	}

	// If URL path already contains /channel/UC...
	if strings.HasPrefix(parsedURL.Path, "/channel/") {
		seg := strings.Split(strings.TrimPrefix(parsedURL.Path, "/channel/"), "/")[0]
		if reChannelID.MatchString(seg) {
			channelID := seg
			res := &ResolvedChannel{
				ChannelID:  channelID,
				FeedURL:    FeedURLForChannel(channelID),
				ChannelURL: "https://www.youtube.com/channel/" + channelID,
			}
			_ = c.enrichFromHTML(ctx, res.ChannelURL, res)
			feed, err := c.FetchFeed(ctx, res.FeedURL)
			if err != nil {
				return nil, err
			}
			if res.Title == "" {
				res.Title = feed.ChannelTitle
			}
			return res, nil
		}
	}

	if strings.HasPrefix(parsedURL.Path, "/@") {
		parts := strings.Split(strings.TrimPrefix(parsedURL.Path, "/"), "/")
		if len(parts) > 0 && strings.HasPrefix(parts[0], "@") {
			handle = parts[0]
		}
	}

	// Fetch page HTML (works for /@handle, /c/..., /user/..., /watch?v=..., youtu.be/...)
	res := &ResolvedChannel{
		Handle:     handle,
		ChannelURL: targetURL,
	}
	if err := c.enrichFromHTML(ctx, targetURL, res); err != nil {
		return nil, err
	}
	if res.ChannelID == "" {
		return nil, fmt.Errorf("could not resolve YouTube channel ID from %q", rawInput)
	}

	res.FeedURL = FeedURLForChannel(res.ChannelID)
	res.ChannelURL = "https://www.youtube.com/channel/" + res.ChannelID

	// If we resolved from a video URL, fetch the actual channel page for clean avatar & title
	if strings.Contains(targetURL, "watch?v=") || strings.Contains(targetURL, "youtu.be/") || strings.Contains(targetURL, "/shorts/") {
		res.Title = ""
		res.ThumbnailURL = ""
		res.Description = ""
		_ = c.enrichFromHTML(ctx, res.ChannelURL, res)
	}

	feed, err := c.FetchFeed(ctx, res.FeedURL)
	if err != nil {
		return nil, fmt.Errorf("channel resolved (%s) but RSS feed failed: %w", res.ChannelID, err)
	}
	if res.Title == "" {
		res.Title = feed.ChannelTitle
	}
	return res, nil
}

func (c *Client) doGetWithRetry(ctx context.Context, targetURL string, accept string) (*http.Response, error) {
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(time.Duration(attempt) * 500 * time.Millisecond):
			}
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
		req.Header.Set("Accept-Language", "en-US,en;q=0.9")
		if accept != "" {
			req.Header.Set("Accept", accept)
		}
		// Bypass EU GDPR consent interstitial and request English metadata
		req.Header.Set("Cookie", "SOCS=CAESEwgDEgk0ODE3Nzk3MjQaAmVuIAEaBgiA_LyaBg; CONSENT=YES+cb; PREF=hl=en&gl=US")

		resp, err := c.httpClient.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		if resp.StatusCode >= 500 {
			resp.Body.Close()
			lastErr = fmt.Errorf("HTTP %d", resp.StatusCode)
			continue
		}
		return resp, nil
	}
	return nil, lastErr
}

func (c *Client) enrichFromHTML(ctx context.Context, pageURL string, res *ResolvedChannel) error {
	resp, err := c.doGetWithRetry(ctx, pageURL, "text/html,application/xhtml+xml")
	if err != nil {
		return fmt.Errorf("fetch channel page: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("channel page returned HTTP %d", resp.StatusCode)
	}

	// Read up to 3MB of HTML
	bodyBytes, err := io.ReadAll(io.LimitReader(resp.Body, 3<<20))
	if err != nil {
		return err
	}
	body := string(bodyBytes)

	if res.ChannelID == "" {
		for _, re := range []*regexp.Regexp{reRSSLink, reCanonicalUC, reMetaChannelID, reExternalID, reJSONChannelID, reBrowseID} {
			if m := re.FindStringSubmatch(body); len(m) == 2 {
				res.ChannelID = m[1]
				break
			}
		}
	}
	if m := reOGTitle.FindStringSubmatch(body); len(m) == 2 && res.Title == "" {
		res.Title = html.UnescapeString(strings.TrimSpace(m[1]))
	}
	if m := reOGImage.FindStringSubmatch(body); len(m) == 2 && res.ThumbnailURL == "" {
		res.ThumbnailURL = html.UnescapeString(strings.TrimSpace(m[1]))
	}
	if m := reOGDesc.FindStringSubmatch(body); len(m) == 2 && res.Description == "" {
		res.Description = html.UnescapeString(strings.TrimSpace(m[1]))
	}

	return nil
}

// FetchFeed downloads and parses a YouTube Atom RSS feed with retries.
func (c *Client) FetchFeed(ctx context.Context, feedURL string) (*ParsedFeed, error) {
	resp, err := c.doGetWithRetry(ctx, feedURL, "application/atom+xml,application/xml,text/xml")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("RSS feed returned HTTP %d", resp.StatusCode)
	}

	return ParseAtomFeed(resp.Body)
}
