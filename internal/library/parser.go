package library

import (
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

var (
	reMovieYear = regexp.MustCompile(`^(.+?)\s*[\(\[]?((?:19|20)\d{2})[\)\]]?(?:\b|$)`)
	reEpisode   = regexp.MustCompile(`(?i)(.+?)[.\s_-]+S(\d{1,2})E(\d{1,3})`)
	reEpisodeAlt = regexp.MustCompile(`(?i)(.+?)[.\s_-]+(\d{1,2})x(\d{1,3})`)
)

type ParsedMetadata struct {
	MediaType     string
	Title         string
	SortTitle     string
	Year          int
	SeriesName    string
	SeasonNumber  int
	EpisodeNumber int
	Artist        string
	Album         string
}

// ParseFileMetadata infers structured metadata from library type, path, and filename.
func ParseFileMetadata(libraryType, rootPath, filePath string) ParsedMetadata {
	base := strings.TrimSuffix(filepath.Base(filePath), filepath.Ext(filePath))
	cleanBase := strings.NewReplacer(".", " ", "_", " ").Replace(base)
	cleanBase = strings.TrimSpace(cleanBase)

	rel, _ := filepath.Rel(rootPath, filePath)
	relParts := strings.Split(filepath.ToSlash(rel), "/")

	switch libraryType {
	case "shows":
		if m := reEpisode.FindStringSubmatch(base); len(m) == 4 {
			series := cleanName(m[1])
			s, _ := strconv.Atoi(m[2])
			e, _ := strconv.Atoi(m[3])
			return ParsedMetadata{
				MediaType:     "episode",
				Title:         cleanBase,
				SortTitle:     strings.ToLower(cleanBase),
				SeriesName:    series,
				SeasonNumber:  s,
				EpisodeNumber: e,
			}
		}
		if m := reEpisodeAlt.FindStringSubmatch(base); len(m) == 4 {
			series := cleanName(m[1])
			s, _ := strconv.Atoi(m[2])
			e, _ := strconv.Atoi(m[3])
			return ParsedMetadata{
				MediaType:     "episode",
				Title:         cleanBase,
				SortTitle:     strings.ToLower(cleanBase),
				SeriesName:    series,
				SeasonNumber:  s,
				EpisodeNumber: e,
			}
		}
		series := "Unknown Series"
		if len(relParts) >= 2 {
			series = cleanName(relParts[0])
		}
		return ParsedMetadata{
			MediaType:     "episode",
			Title:         cleanBase,
			SortTitle:     strings.ToLower(cleanBase),
			SeriesName:    series,
			SeasonNumber:  1,
			EpisodeNumber: 1,
		}

	case "music":
		artist := "Unknown Artist"
		album := "Unknown Album"
		if len(relParts) >= 3 {
			artist = relParts[0]
			album = relParts[1]
		} else if len(relParts) == 2 {
			artist = relParts[0]
		}
		return ParsedMetadata{
			MediaType: "track",
			Title:     cleanBase,
			SortTitle: strings.ToLower(cleanBase),
			Artist:    artist,
			Album:     album,
		}

	case "videos":
		return ParsedMetadata{
			MediaType: "video",
			Title:     cleanBase,
			SortTitle: strings.ToLower(cleanBase),
		}

	default: // movies
		title := cleanBase
		year := 0
		if m := reMovieYear.FindStringSubmatch(cleanBase); len(m) == 3 {
			title = strings.TrimSpace(m[1])
			year, _ = strconv.Atoi(m[2])
		}
		return ParsedMetadata{
			MediaType: "movie",
			Title:     title,
			SortTitle: strings.ToLower(title),
			Year:      year,
		}
	}
}

func cleanName(s string) string {
	s = strings.NewReplacer(".", " ", "_", " ", "-", " ").Replace(s)
	return strings.TrimSpace(s)
}
