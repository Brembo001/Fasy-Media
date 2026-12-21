package youtube

import (
	"strings"
	"testing"
)

func TestParseAtomFeed(t *testing.T) {
	xmlData := `<?xml version="1.0" encoding="UTF-8"?>
<feed xmlns:yt="http://www.youtube.com/xml/schemas/2015" xmlns:media="http://search.yahoo.com/mrss/" xmlns="http://www.w3.org/2005/Atom">
  <title>Test Channel</title>
  <author>
    <name>Test Channel</name>
    <uri>https://www.youtube.com/channel/UC1234567890123456789012</uri>
  </author>
  <entry>
    <id>yt:video:abc123XYZ</id>
    <yt:videoId>abc123XYZ</yt:videoId>
    <yt:channelId>UC1234567890123456789012</yt:channelId>
    <title>First Video</title>
    <link rel="alternate" href="https://www.youtube.com/watch?v=abc123XYZ"/>
    <published>2026-12-20T12:00:00+00:00</published>
    <media:group>
      <media:thumbnail url="https://i.ytimg.com/vi/abc123XYZ/hqdefault.jpg"/>
      <media:description>Hello world</media:description>
    </media:group>
  </entry>
  <entry>
    <id>yt:video:short123</id>
    <yt:videoId>short123</yt:videoId>
    <yt:channelId>UC1234567890123456789012</yt:channelId>
    <title>A Short Video</title>
    <link rel="alternate" href="https://www.youtube.com/shorts/short123"/>
    <published>2026-12-20T13:00:00+00:00</published>
  </entry>
</feed>`

	feed, err := ParseAtomFeed(strings.NewReader(xmlData))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if feed.ChannelTitle != "Test Channel" {
		t.Fatalf("expected Test Channel, got %q", feed.ChannelTitle)
	}
	if len(feed.Videos) != 1 {
		t.Fatalf("expected 1 video, got %d", len(feed.Videos))
	}
	v := feed.Videos[0]
	if v.VideoID != "abc123XYZ" || v.Title != "First Video" {
		t.Fatalf("unexpected video: %+v", v)
	}
}
