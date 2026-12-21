package library

import "testing"

func TestParseFileMetadata(t *testing.T) {
	m := ParseFileMetadata("movies", "/media/movies", "/media/movies/Inception (2010).mp4")
	if m.MediaType != "movie" || m.Title != "Inception" || m.Year != 2010 {
		t.Fatalf("unexpected movie metadata: %+v", m)
	}

	ep := ParseFileMetadata("shows", "/media/shows", "/media/shows/Dark/Season 01/Dark.S01E03.mkv")
	if ep.MediaType != "episode" || ep.SeriesName != "Dark" || ep.SeasonNumber != 1 || ep.EpisodeNumber != 3 {
		t.Fatalf("unexpected episode metadata: %+v", ep)
	}

	tr := ParseFileMetadata("music", "/media/music", "/media/music/Pink Floyd/Animals/01 Dogs.flac")
	if tr.MediaType != "track" || tr.Artist != "Pink Floyd" || tr.Album != "Animals" {
		t.Fatalf("unexpected track metadata: %+v", tr)
	}
}
