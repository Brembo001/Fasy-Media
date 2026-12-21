package youtube

import (
	"encoding/xml"
	"fmt"
	"io"
	"strings"
	"time"
)

type atomFeed struct {
	Title   string      `xml:"title"`
	Author  atomAuthor  `xml:"author"`
	Entries []atomEntry `xml:"entry"`
}

type atomAuthor struct {
	Name string `xml:"name"`
	URI  string `xml:"uri"`
}

type atomEntry struct {
	ID        string     `xml:"id"`
	VideoID   string     `xml:"http://www.youtube.com/xml/schemas/2015 videoId"`
	ChannelID string     `xml:"http://www.youtube.com/xml/schemas/2015 channelId"`
	Title     string     `xml:"title"`
	Link      atomLink   `xml:"link"`
	Published string     `xml:"published"`
	Updated   string     `xml:"updated"`
	Group     mediaGroup `xml:"http://search.yahoo.com/mrss/ group"`
}

type atomLink struct {
	Href string `xml:"href,attr"`
}

type mediaGroup struct {
	Description string         `xml:"http://search.yahoo.com/mrss/ description"`
	Thumbnail   mediaThumbnail `xml:"http://search.yahoo.com/mrss/ thumbnail"`
}

type mediaThumbnail struct {
	URL string `xml:"url,attr"`
}

type ParsedVideo struct {
	VideoID      string
	ChannelID    string
	Title        string
	Description  string
	ThumbnailURL string
	VideoURL     string
	PublishedAt  time.Time
}

type ParsedFeed struct {
	ChannelTitle string
	ChannelURL   string
	Videos       []ParsedVideo
}

// ParseAtomFeed parses a YouTube channel's official Atom RSS XML feed.
func ParseAtomFeed(r io.Reader) (*ParsedFeed, error) {
	var feed atomFeed
	if err := xml.NewDecoder(r).Decode(&feed); err != nil {
		return nil, fmt.Errorf("decode youtube atom feed: %w", err)
	}

	out := &ParsedFeed{
		ChannelTitle: strings.TrimSpace(feed.Title),
		ChannelURL:   strings.TrimSpace(feed.Author.URI),
	}

	for _, e := range feed.Entries {
		vid := strings.TrimSpace(e.VideoID)
		if vid == "" {
			vid = strings.TrimPrefix(e.ID, "yt:video:")
		}
		if vid == "" {
			continue
		}

		pub, err := time.Parse(time.RFC3339, strings.TrimSpace(e.Published))
		if err != nil {
			pub = time.Now().UTC()
		}

		thumb := strings.TrimSpace(e.Group.Thumbnail.URL)
		if thumb == "" {
			thumb = fmt.Sprintf("https://i.ytimg.com/vi/%s/hqdefault.jpg", vid)
		}

		link := strings.TrimSpace(e.Link.Href)
		if strings.Contains(link, "/shorts/") {
			// Skip YouTube Shorts
			continue
		}
		if link == "" {
			link = fmt.Sprintf("https://www.youtube.com/watch?v=%s", vid)
		}

		out.Videos = append(out.Videos, ParsedVideo{
			VideoID:      vid,
			ChannelID:    strings.TrimSpace(e.ChannelID),
			Title:        strings.TrimSpace(e.Title),
			Description:  strings.TrimSpace(e.Group.Description),
			ThumbnailURL: thumb,
			VideoURL:     link,
			PublishedAt:  pub.UTC(),
		})
	}

	return out, nil
}
