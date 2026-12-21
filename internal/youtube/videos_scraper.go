package youtube

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	reYTInitialData = regexp.MustCompile(`var ytInitialData\s*=\s*(\{.+?\});</script>`)
	reInnertubeKey  = regexp.MustCompile(`"INNERTUBE_API_KEY"\s*:\s*"([^"]+)"`)
	reClientVersion = regexp.MustCompile(`"INNERTUBE_CLIENT_VERSION"\s*:\s*"([^"]+)"`)
	reRelTime       = regexp.MustCompile(`(?i)(\d+)\s+(second|minute|hour|day|week|month|year)s?\s+ago`)
)

// FetchChannelVideos fetches regular long-form videos from a channel's /videos tab
// (which naturally excludes YouTube Shorts), paginating via YouTube's public browse endpoint.
// No API key is required.
func (c *Client) FetchChannelVideos(ctx context.Context, channelID string, maxPages int) ([]ParsedVideo, error) {
	if maxPages <= 0 {
		maxPages = 1
	}

	pageURL := fmt.Sprintf("https://www.youtube.com/channel/%s/videos", channelID)
	resp, err := c.doGetWithRetry(ctx, pageURL, "text/html,application/xhtml+xml")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("/videos page returned HTTP %d", resp.StatusCode)
	}

	bodyBytes, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	body := string(bodyBytes)

	mData := reYTInitialData.FindStringSubmatch(body)
	if len(mData) != 2 {
		return nil, fmt.Errorf("could not extract ytInitialData from /videos")
	}

	var initial interface{}
	if err := json.Unmarshal([]byte(mData[1]), &initial); err != nil {
		return nil, fmt.Errorf("parse ytInitialData: %w", err)
	}

	var videos []ParsedVideo
	seen := make(map[string]bool)
	contToken := extractVideosAndContinuation(initial, channelID, &videos, seen)

	apiKey := ""
	if m := reInnertubeKey.FindStringSubmatch(body); len(m) == 2 {
		apiKey = m[1]
	}
	clientVer := "2.20250101.00.00"
	if m := reClientVersion.FindStringSubmatch(body); len(m) == 2 {
		clientVer = m[1]
	}

	for page := 1; page < maxPages && contToken != "" && apiKey != ""; page++ {
		if ctx.Err() != nil {
			break
		}
		nextData, err := c.fetchBrowseContinuation(ctx, apiKey, clientVer, contToken)
		if err != nil {
			break
		}
		contToken = extractVideosAndContinuation(nextData, channelID, &videos, seen)
	}

	return videos, nil
}

func (c *Client) fetchBrowseContinuation(ctx context.Context, apiKey, clientVer, token string) (interface{}, error) {
	payload := map[string]interface{}{
		"context": map[string]interface{}{
			"client": map[string]interface{}{
				"clientName":    "WEB",
				"clientVersion": clientVer,
				"hl":            "en",
				"gl":            "US",
			},
		},
		"continuation": token,
	}
	b, _ := json.Marshal(payload)

	u := "https://www.youtube.com/youtubei/v1/browse?key=" + apiKey
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("browse continuation HTTP %d", resp.StatusCode)
	}

	var out interface{}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&out); err != nil {
		return nil, err
	}
	return out, nil
}

// extractVideosAndContinuation recursively walks ytInitialData / browse JSON
// to collect videoRenderer items (excluding Shorts) and the next continuation token.
func extractVideosAndContinuation(node interface{}, channelID string, out *[]ParsedVideo, seen map[string]bool) string {
	var nextToken string

	var walk func(v interface{})
	walk = func(v interface{}) {
		switch val := v.(type) {
		case map[string]interface{}:
			if lu, ok := val["lockupViewModel"].(map[string]interface{}); ok {
				if pv, ok := parseLockupViewModel(lu, channelID); ok && !seen[pv.VideoID] {
					seen[pv.VideoID] = true
					*out = append(*out, pv)
				}
				return
			}
			if vr, ok := val["videoRenderer"].(map[string]interface{}); ok {
				if pv, ok := parseVideoRenderer(vr, channelID); ok && !seen[pv.VideoID] {
					seen[pv.VideoID] = true
					*out = append(*out, pv)
				}
				return
			}
			if cr, ok := val["continuationItemRenderer"].(map[string]interface{}); ok {
				if ce, ok := cr["continuationEndpoint"].(map[string]interface{}); ok {
					if cc, ok := ce["continuationCommand"].(map[string]interface{}); ok {
						if tok, ok := cc["token"].(string); ok && tok != "" {
							nextToken = tok
						}
					}
				}
				return
			}
			for _, child := range val {
				walk(child)
			}
		case []interface{}:
			for _, item := range val {
				walk(item)
			}
		}
	}

	walk(node)
	return nextToken
}

func parseLockupViewModel(lu map[string]interface{}, channelID string) (ParsedVideo, bool) {
	vid, _ := lu["contentId"].(string)
	if vid == "" {
		return ParsedVideo{}, false
	}
	if ct, _ := lu["contentType"].(string); ct != "" && ct != "LOCKUP_CONTENT_TYPE_VIDEO" {
		return ParsedVideo{}, false
	}

	metaWrap, _ := lu["metadata"].(map[string]interface{})
	lm, _ := metaWrap["lockupMetadataViewModel"].(map[string]interface{})
	titleObj, _ := lm["title"].(map[string]interface{})
	title, _ := titleObj["content"].(string)
	title = strings.TrimSpace(title)
	if title == "" {
		return ParsedVideo{}, false
	}

	pubText := ""
	if innerMeta, ok := lm["metadata"].(map[string]interface{}); ok {
		if cm, ok := innerMeta["contentMetadataViewModel"].(map[string]interface{}); ok {
			if rows, ok := cm["metadataRows"].([]interface{}); ok {
				for _, r := range rows {
					rm, _ := r.(map[string]interface{})
					parts, _ := rm["metadataParts"].([]interface{})
					for _, p := range parts {
						pm, _ := p.(map[string]interface{})
						if txt, ok := pm["text"].(map[string]interface{}); ok {
							if c, ok := txt["content"].(string); ok && c != "" {
								pubText = c
							}
						}
					}
				}
			}
		}
	}

	thumb := fmt.Sprintf("https://i.ytimg.com/vi/%s/hqdefault.jpg", vid)
	if ci, ok := lu["contentImage"].(map[string]interface{}); ok {
		if tv, ok := ci["thumbnailViewModel"].(map[string]interface{}); ok {
			if img, ok := tv["image"].(map[string]interface{}); ok {
				if srcs, ok := img["sources"].([]interface{}); ok && len(srcs) > 0 {
					if last, ok := srcs[len(srcs)-1].(map[string]interface{}); ok {
						if u, ok := last["url"].(string); ok && u != "" {
							thumb = u
						}
					}
				}
			}
		}
	}

	return ParsedVideo{
		VideoID:      vid,
		ChannelID:    channelID,
		Title:        title,
		ThumbnailURL: thumb,
		VideoURL:     fmt.Sprintf("https://www.youtube.com/watch?v=%s", vid),
		PublishedAt:  parseRelativeTime(pubText),
	}, true
}

func parseVideoRenderer(vr map[string]interface{}, channelID string) (ParsedVideo, bool) {
	vid, _ := vr["videoId"].(string)
	if vid == "" {
		return ParsedVideo{}, false
	}

	// Skip Shorts if navigationEndpoint points to reelWatchEndpoint or /shorts/
	if nav, ok := vr["navigationEndpoint"].(map[string]interface{}); ok {
		if _, isReel := nav["reelWatchEndpoint"]; isReel {
			return ParsedVideo{}, false
		}
	}

	title := extractText(vr["title"])
	if title == "" {
		return ParsedVideo{}, false
	}

	desc := extractText(vr["descriptionSnippet"])
	pubText := extractText(vr["publishedTimeText"])
	pubAt := parseRelativeTime(pubText)

	thumb := fmt.Sprintf("https://i.ytimg.com/vi/%s/hqdefault.jpg", vid)
	if th, ok := vr["thumbnail"].(map[string]interface{}); ok {
		if arr, ok := th["thumbnails"].([]interface{}); ok && len(arr) > 0 {
			if last, ok := arr[len(arr)-1].(map[string]interface{}); ok {
				if u, ok := last["url"].(string); ok && u != "" {
					thumb = u
				}
			}
		}
	}

	return ParsedVideo{
		VideoID:      vid,
		ChannelID:    channelID,
		Title:        title,
		Description:  desc,
		ThumbnailURL: thumb,
		VideoURL:     fmt.Sprintf("https://www.youtube.com/watch?v=%s", vid),
		PublishedAt:  pubAt,
	}, true
}

func extractText(node interface{}) string {
	m, ok := node.(map[string]interface{})
	if !ok {
		return ""
	}
	if s, ok := m["simpleText"].(string); ok {
		return strings.TrimSpace(s)
	}
	if runs, ok := m["runs"].([]interface{}); ok {
		var sb strings.Builder
		for _, r := range runs {
			if rm, ok := r.(map[string]interface{}); ok {
				if t, ok := rm["text"].(string); ok {
					sb.WriteString(t)
				}
			}
		}
		return strings.TrimSpace(sb.String())
	}
	return ""
}

func parseRelativeTime(s string) time.Time {
	now := time.Now().UTC()
	m := reRelTime.FindStringSubmatch(s)
	if len(m) != 3 {
		return now
	}
	n, _ := strconv.Atoi(m[1])
	unit := strings.ToLower(m[2])
	switch unit {
	case "second":
		return now.Add(-time.Duration(n) * time.Second)
	case "minute":
		return now.Add(-time.Duration(n) * time.Minute)
	case "hour":
		return now.Add(-time.Duration(n) * time.Hour)
	case "day":
		return now.AddDate(0, 0, -n)
	case "week":
		return now.AddDate(0, 0, -n*7)
	case "month":
		return now.AddDate(0, -n, 0)
	case "year":
		return now.AddDate(-n, 0, 0)
	default:
		return now
	}
}
