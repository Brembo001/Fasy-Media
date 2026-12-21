package streaming

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"
)

type Transcoder struct {
	ffmpegBin    string
	transcodeDir string

	mu   sync.Mutex
	jobs map[int64]*transcodeJob
}

type transcodeJob struct {
	cmd  *exec.Cmd
	dir  string
	done chan struct{}
}

func NewTranscoder(ffmpegBin, transcodeDir string) *Transcoder {
	return &Transcoder{
		ffmpegBin:    ffmpegBin,
		transcodeDir: transcodeDir,
		jobs:         make(map[int64]*transcodeJob),
	}
}

// EnsureHLS starts an on-demand FFmpeg HLS transcode for the given media item
// using software or hardware acceleration (vaapi, nvenc, qsv).
func (t *Transcoder) EnsureHLS(ctx context.Context, mediaID int64, filePath, hwAccel string) (string, error) {
	if !IsFFmpegAvailable(t.ffmpegBin) {
		return "", fmt.Errorf("ffmpeg is not installed on the server")
	}

	outDir := filepath.Join(t.transcodeDir, fmt.Sprintf("%d", mediaID))
	playlist := filepath.Join(outDir, "master.m3u8")

	if _, err := os.Stat(playlist); err == nil {
		return outDir, nil
	}

	t.mu.Lock()
	if _, exists := t.jobs[mediaID]; !exists {
		if err := os.MkdirAll(outDir, 0o750); err != nil {
			t.mu.Unlock()
			return "", err
		}

		args := buildFFmpegHLSArgs(filePath, outDir, playlist, hwAccel)
		cmd := exec.Command(t.ffmpegBin, args...)
		if err := cmd.Start(); err != nil {
			t.mu.Unlock()
			return "", fmt.Errorf("start ffmpeg: %w", err)
		}

		job := &transcodeJob{
			cmd:  cmd,
			dir:  outDir,
			done: make(chan struct{}),
		}
		t.jobs[mediaID] = job

		go func() {
			_ = cmd.Wait()
			close(job.done)
			t.mu.Lock()
			delete(t.jobs, mediaID)
			t.mu.Unlock()
		}()
	}
	t.mu.Unlock()

	deadline := time.Now().Add(12 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(playlist); err == nil {
			return outDir, nil
		}
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(250 * time.Millisecond):
		}
	}

	return outDir, fmt.Errorf("timed out waiting for HLS playlist")
}

func buildFFmpegHLSArgs(filePath, outDir, playlist, hwAccel string) []string {
	var args []string
	switch hwAccel {
	case "vaapi":
		args = []string{
			"-y", "-hwaccel", "vaapi", "-hwaccel_device", "/dev/dri/renderD128",
			"-hwaccel_output_format", "vaapi", "-i", filePath,
			"-vf", "format=nv12|vaapi,hwupload",
			"-c:v", "h264_vaapi", "-qp", "22",
		}
	case "nvenc":
		args = []string{
			"-y", "-hwaccel", "cuda", "-i", filePath,
			"-c:v", "h264_nvenc", "-preset", "p4", "-cq", "23",
		}
	case "qsv":
		args = []string{
			"-y", "-hwaccel", "qsv", "-i", filePath,
			"-c:v", "h264_qsv", "-global_quality", "23",
		}
	default:
		args = []string{
			"-y", "-i", filePath,
			"-c:v", "libx264", "-preset", "veryfast", "-crf", "22",
		}
	}

	args = append(args,
		"-c:a", "aac", "-b:a", "192k", "-ac", "2",
		"-hls_time", "4", "-hls_list_size", "0",
		"-hls_segment_filename", filepath.Join(outDir, "seg_%05d.ts"),
		"-f", "hls", playlist,
	)
	return args
}
