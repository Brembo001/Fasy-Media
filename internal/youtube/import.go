package youtube

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"encoding/xml"
	"io"
	"net/url"
	"strings"
)

type ImportedChannel struct {
	ChannelID string
	Title     string
	URL       string
}

// ParseSubscriptionsImport parses Google Takeout CSV, NewPipe JSON, or OPML XML.
func ParseSubscriptionsImport(filename string, data []byte) ([]ImportedChannel, error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return nil, nil
	}

	lower := strings.ToLower(filename)
	if strings.HasSuffix(lower, ".json") || trimmed[0] == '{' || trimmed[0] == '[' {
		return parseNewPipeOrTakeoutJSON(trimmed)
	}
	if strings.HasSuffix(lower, ".opml") || strings.HasSuffix(lower, ".xml") || trimmed[0] == '<' {
		return parseOPML(trimmed)
	}
	return parseTakeoutCSV(trimmed)
}

func parseNewPipeOrTakeoutJSON(data []byte) ([]ImportedChannel, error) {
	var newPipe struct {
		Subscriptions []struct {
			URL  string `json:"url"`
			Name string `json:"name"`
		} `json:"subscriptions"`
	}
	if err := json.Unmarshal(data, &newPipe); err == nil && len(newPipe.Subscriptions) > 0 {
		var out []ImportedChannel
		for _, s := range newPipe.Subscriptions {
			cid := extractUCFromString(s.URL)
			out = append(out, ImportedChannel{
				ChannelID: cid,
				Title:     strings.TrimSpace(s.Name),
				URL:       strings.TrimSpace(s.URL),
			})
		}
		return out, nil
	}

	var arr []struct {
		Snippet struct {
			Title      string `json:"title"`
			ResourceID struct {
				ChannelID string `json:"channelId"`
			} `json:"resourceId"`
		} `json:"snippet"`
	}
	if err := json.Unmarshal(data, &arr); err == nil && len(arr) > 0 {
		var out []ImportedChannel
		for _, item := range arr {
			cid := item.Snippet.ResourceID.ChannelID
			if cid != "" {
				out = append(out, ImportedChannel{
					ChannelID: cid,
					Title:     item.Snippet.Title,
					URL:       "https://www.youtube.com/channel/" + cid,
				})
			}
		}
		return out, nil
	}

	return nil, nil
}

func parseOPML(data []byte) ([]ImportedChannel, error) {
	type outline struct {
		Text     string    `xml:"text,attr"`
		Title    string    `xml:"title,attr"`
		XMLURL   string    `xml:"xmlUrl,attr"`
		HTMLURL  string    `xml:"htmlUrl,attr"`
		Outlines []outline `xml:"outline"`
	}
	var doc struct {
		Body struct {
			Outlines []outline `xml:"outline"`
		} `xml:"body"`
	}
	if err := xml.Unmarshal(data, &doc); err != nil {
		return nil, err
	}

	var out []ImportedChannel
	var walk func(list []outline)
	walk = func(list []outline) {
		for _, o := range list {
			if o.XMLURL != "" || o.HTMLURL != "" {
				cid := extractUCFromString(o.XMLURL)
				if cid == "" {
					cid = extractUCFromString(o.HTMLURL)
				}
				title := o.Title
				if title == "" {
					title = o.Text
				}
				targetURL := o.HTMLURL
				if targetURL == "" && cid != "" {
					targetURL = "https://www.youtube.com/channel/" + cid
				}
				if cid != "" || targetURL != "" {
					out = append(out, ImportedChannel{
						ChannelID: cid,
						Title:     strings.TrimSpace(title),
						URL:       targetURL,
					})
				}
			}
			walk(o.Outlines)
		}
	}
	walk(doc.Body.Outlines)
	return out, nil
}

func parseTakeoutCSV(data []byte) ([]ImportedChannel, error) {
	r := csv.NewReader(bytes.NewReader(data))
	r.FieldsPerRecord = -1
	var out []ImportedChannel
	headerSkipped := false
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil || len(rec) < 2 {
			continue
		}
		if !headerSkipped && strings.Contains(strings.ToLower(rec[0]), "channel") {
			headerSkipped = true
			continue
		}
		cid := strings.TrimSpace(rec[0])
		rawURL := ""
		title := ""
		if len(rec) >= 3 {
			rawURL = strings.TrimSpace(rec[1])
			title = strings.TrimSpace(rec[2])
		} else {
			rawURL = strings.TrimSpace(rec[1])
		}
		if cid == "" {
			cid = extractUCFromString(rawURL)
		}
		if cid != "" || rawURL != "" {
			out = append(out, ImportedChannel{
				ChannelID: cid,
				Title:     title,
				URL:       rawURL,
			})
		}
	}
	return out, nil
}

func extractUCFromString(s string) string {
	if u, err := url.Parse(s); err == nil {
		if cid := u.Query().Get("channel_id"); reChannelID.MatchString(cid) {
			return cid
		}
	}
	if m := reCanonicalUC.FindStringSubmatch(s); len(m) == 2 {
		return m[1]
	}
	if reChannelID.MatchString(strings.TrimSpace(s)) {
		return strings.TrimSpace(s)
	}
	return ""
}
