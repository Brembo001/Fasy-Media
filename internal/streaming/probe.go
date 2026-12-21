package streaming

import (
	"context"
	"encoding/json"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/Brembo001/Fasy-Media/internal/models"
)

type ProbeResult struct {
	DurationSeconds float64
	VideoCodec      string
	AudioCodec      string
	Width           int
	Height          int
	AudioTracks     []models.AudioTrack
	Subtitles       []models.SubtitleTrack
}

type ffprobeOutput struct {
	Format struct {
		Duration string `json:"duration"`
	} `json:"format"`
	Streams []struct {
		Index     int               `json:"index"`
		CodecType string            `json:"codec_type"`
		CodecName string            `json:"codec_name"`
		Width     int               `json:"width"`
		Height    int               `json:"height"`
		Channels  int               `json:"channels"`
		Tags      map[string]string `json:"tags"`
	} `json:"streams"`
}

// IsFFmpegAvailable checks if ffmpeg/ffprobe can be executed.
func IsFFmpegAvailable(bin string) bool {
	_, err := exec.LookPath(bin)
	return err == nil
}

// Probe extracts media streams and duration using ffprobe when available.
func Probe(ctx context.Context, ffprobeBin, filePath string) ProbeResult {
	var res ProbeResult
	if !IsFFmpegAvailable(ffprobeBin) {
		return res
	}

	cmd := exec.CommandContext(ctx, ffprobeBin,
		"-v", "quiet",
		"-print_format", "json",
		"-show_format",
		"-show_streams",
		filePath,
	)
	out, err := cmd.Output()
	if err != nil {
		return res
	}

	var parsed ffprobeOutput
	if err := json.Unmarshal(out, &parsed); err != nil {
		return res
	}

	if d, err := strconv.ParseFloat(parsed.Format.Duration, 64); err == nil {
		res.DurationSeconds = d
	}

	audioIdx := 0
	subIdx := 0
	for _, s := range parsed.Streams {
		lang := s.Tags["language"]
		if lang == "" {
			lang = "und"
		}
		title := s.Tags["title"]

		switch s.CodecType {
		case "video":
			if res.VideoCodec == "" && s.CodecName != "mjpeg" && s.CodecName != "png" {
				res.VideoCodec = s.CodecName
				res.Width = s.Width
				res.Height = s.Height
			}
		case "audio":
			if res.AudioCodec == "" {
				res.AudioCodec = s.CodecName
			}
			res.AudioTracks = append(res.AudioTracks, models.AudioTrack{
				Index:    audioIdx,
				Language: lang,
				Title:    title,
				Codec:    s.CodecName,
				Channels: s.Channels,
			})
			audioIdx++
		case "subtitle":
			res.Subtitles = append(res.Subtitles, models.SubtitleTrack{
				Index:    subIdx,
				Language: lang,
				Title:    title,
				Format:   s.CodecName,
				External: false,
			})
			subIdx++
		}
	}

	return res
}

// CanDirectPlay determines whether a browser can natively play the file via HTTP Range.
func CanDirectPlay(filePath, videoCodec, audioCodec string) bool {
	ext := strings.ToLower(filepath.Ext(filePath))
	switch ext {
	case ".mp3", ".wav", ".ogg", ".opus", ".flac", ".m4a", ".aac":
		return true
	case ".mp4", ".m4v":
		if videoCodec == "" || videoCodec == "h264" || videoCodec == "vp9" || videoCodec == "av1" {
			if audioCodec == "" || audioCodec == "aac" || audioCodec == "mp3" || audioCodec == "opus" || audioCodec == "flac" {
				return true
			}
		}
		return false
	case ".webm":
		return videoCodec == "" || videoCodec == "vp8" || videoCodec == "vp9" || videoCodec == "av1"
	default:
		return false
	}
}
