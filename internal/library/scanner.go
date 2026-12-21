package library

import (
	"context"
	"database/sql"
	"encoding/json"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Brembo001/Fasy-Media/internal/models"
	"github.com/Brembo001/Fasy-Media/internal/streaming"
)

var videoExts = map[string]bool{
	".mp4": true, ".mkv": true, ".avi": true, ".mov": true,
	".webm": true, ".m4v": true, ".ts": true, ".wmv": true,
}

var audioExts = map[string]bool{
	".mp3": true, ".flac": true, ".m4a": true, ".wav": true,
	".ogg": true, ".opus": true, ".aac": true,
}

var imageNames = []string{"poster.jpg", "poster.png", "poster.webp", "folder.jpg", "cover.jpg", "cover.png"}
var backdropNames = []string{"backdrop.jpg", "backdrop.png", "fanart.jpg", "fanart.png"}

type Scanner struct {
	db         *sql.DB
	ffprobeBin string
}

func NewScanner(db *sql.DB, ffprobeBin string) *Scanner {
	return &Scanner{db: db, ffprobeBin: ffprobeBin}
}

// ScanLibrary walks the library's filesystem path, indexes media files, and removes missing ones.
func (s *Scanner) ScanLibrary(ctx context.Context, lib models.Library) (int, error) {
	if strings.Contains(lib.Path, "..") {
		return 0, os.ErrInvalid
	}
	cleanRoot := filepath.Clean(lib.Path)
	if !filepath.IsAbs(cleanRoot) {
		return 0, os.ErrInvalid
	}
	if _, err := os.Stat(cleanRoot); err != nil {
		return 0, err
	}

	seenPaths := make(map[string]bool)
	count := 0

	err := filepath.WalkDir(cleanRoot, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if d.IsDir() {
			if strings.HasPrefix(d.Name(), ".") && path != lib.Path {
				return filepath.SkipDir
			}
			return nil
		}

		ext := strings.ToLower(filepath.Ext(d.Name()))
		isVideo := videoExts[ext]
		isAudio := audioExts[ext]
		if lib.MediaType == "music" && !isAudio {
			return nil
		}
		if lib.MediaType != "music" && !isVideo && !isAudio {
			return nil
		}

		seenPaths[path] = true
		info, err := d.Info()
		if err != nil {
			return nil
		}

		meta := ParseFileMetadata(lib.MediaType, lib.Path, path)
		probe := streaming.Probe(ctx, s.ffprobeBin, path)

		// Detect external subtitles (.srt, .vtt) next to media file
		subs := append(probe.Subtitles, findExternalSubtitles(path, len(probe.Subtitles))...)
		subsJSON, _ := json.Marshal(subs)
		audioJSON, _ := json.Marshal(probe.AudioTracks)

		poster := findArtwork(path, imageNames)
		backdrop := findArtwork(path, backdropNames)

		_, err = s.db.ExecContext(ctx, `
			INSERT INTO media_items (
				library_id, media_type, title, sort_title, year,
				series_name, season_number, episode_number, artist, album,
				file_path, file_size, duration_seconds, video_codec, audio_codec,
				width, height, poster_path, backdrop_path, subtitles_json, audio_tracks_json
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT(file_path) DO UPDATE SET
				library_id = excluded.library_id,
				media_type = excluded.media_type,
				title = excluded.title,
				sort_title = excluded.sort_title,
				year = excluded.year,
				series_name = excluded.series_name,
				season_number = excluded.season_number,
				episode_number = excluded.episode_number,
				artist = excluded.artist,
				album = excluded.album,
				file_size = excluded.file_size,
				duration_seconds = CASE WHEN excluded.duration_seconds > 0 THEN excluded.duration_seconds ELSE media_items.duration_seconds END,
				video_codec = CASE WHEN excluded.video_codec != '' THEN excluded.video_codec ELSE media_items.video_codec END,
				audio_codec = CASE WHEN excluded.audio_codec != '' THEN excluded.audio_codec ELSE media_items.audio_codec END,
				width = CASE WHEN excluded.width > 0 THEN excluded.width ELSE media_items.width END,
				height = CASE WHEN excluded.height > 0 THEN excluded.height ELSE media_items.height END,
				poster_path = excluded.poster_path,
				backdrop_path = excluded.backdrop_path,
				subtitles_json = excluded.subtitles_json,
				audio_tracks_json = excluded.audio_tracks_json
		`,
			lib.ID, meta.MediaType, meta.Title, meta.SortTitle, meta.Year,
			meta.SeriesName, meta.SeasonNumber, meta.EpisodeNumber, meta.Artist, meta.Album,
			path, info.Size(), probe.DurationSeconds, probe.VideoCodec, probe.AudioCodec,
			probe.Width, probe.Height, poster, backdrop, string(subsJSON), string(audioJSON),
		)
		if err != nil {
			log.Printf("scan upsert error for %s: %v", path, err)
			return nil
		}
		count++
		return nil
	})
	if err != nil {
		return count, err
	}

	// Prune deleted files from this library
	rows, err := s.db.QueryContext(ctx, `SELECT id, file_path FROM media_items WHERE library_id = ?`, lib.ID)
	if err == nil {
		var toDelete []int64
		for rows.Next() {
			var id int64
			var fp string
			if err := rows.Scan(&id, &fp); err == nil && !seenPaths[fp] {
				toDelete = append(toDelete, id)
			}
		}
		rows.Close()
		for _, id := range toDelete {
			_, _ = s.db.ExecContext(ctx, `DELETE FROM media_items WHERE id = ?`, id)
		}
	}

	_, _ = s.db.ExecContext(ctx, `UPDATE libraries SET last_scanned_at = ? WHERE id = ?`, time.Now().UTC(), lib.ID)
	return count, nil
}

func findArtwork(mediaPath string, candidates []string) string {
	dir := filepath.Dir(mediaPath)
	stem := strings.TrimSuffix(filepath.Base(mediaPath), filepath.Ext(mediaPath))

	for _, ext := range []string{".jpg", ".png", ".webp"} {
		specific := filepath.Join(dir, stem+"-poster"+ext)
		if _, err := os.Stat(specific); err == nil {
			return specific
		}
		exact := filepath.Join(dir, stem+ext)
		if _, err := os.Stat(exact); err == nil {
			return exact
		}
	}
	for _, name := range candidates {
		p := filepath.Join(dir, name)
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

func findExternalSubtitles(mediaPath string, startIdx int) []models.SubtitleTrack {
	dir := filepath.Dir(mediaPath)
	stem := strings.TrimSuffix(filepath.Base(mediaPath), filepath.Ext(mediaPath))
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}

	var tracks []models.SubtitleTrack
	idx := startIdx
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		ext := strings.ToLower(filepath.Ext(name))
		if ext != ".srt" && ext != ".vtt" {
			continue
		}
		if !strings.HasPrefix(name, stem) {
			continue
		}
		lang := "und"
		rest := strings.TrimSuffix(strings.TrimPrefix(name, stem), ext)
		rest = strings.TrimPrefix(rest, ".")
		if rest != "" {
			lang = rest
		}
		tracks = append(tracks, models.SubtitleTrack{
			Index:    idx,
			Language: lang,
			Title:    "External (" + lang + ")",
			Format:   strings.TrimPrefix(ext, "."),
			External: true,
			FilePath: filepath.Join(dir, name),
		})
		idx++
	}
	return tracks
}
