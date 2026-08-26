package downloader

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

type Format string

const (
	FormatVideoBest Format = "video_best" // best video+audio, muxed
	FormatAudioMP3  Format = "audio_mp3"  // extract audio as mp3
)

type Options struct {
	URL        string
	Format     Format
	Quality    string // e.g. "best", "1080p", "720p", "480p", "360p"
	OutputDir  string
	FFmpegPath string // optional; if empty, yt-dlp falls back to PATH or skips merging/audio extraction
}

type Progress struct {
	Percent  float64 `json:"percent"`
	Speed    string  `json:"speed"`
	ETA      string  `json:"eta"`
	Status   string  `json:"status"` // "downloading" | "postprocessing" | "done" | "error"
	Line     string  `json:"line"`
	Filename string  `json:"filename,omitempty"`
	FilePath string  `json:"filePath,omitempty"`
}

var progressRe = regexp.MustCompile(`\[download\]\s+(\d+\.\d)%.*?of.*?(?:at\s+([\d.]+\S*iB/s))?.*?(?:ETA\s+(\S+))?`)

// Run downloads a single URL with yt-dlp, emitting "download:progress" events
// to the frontend as it goes. ctx is the Wails context (for event emission);
// cancelCtx is used to allow stopping the download early.
func Run(ctx context.Context, cancelCtx context.Context, ytDlpPath string, opts Options) error {
	args := buildArgs(opts)

	cmd := exec.CommandContext(cancelCtx, ytDlpPath, args...)
	cmd.Env = append(os.Environ(), "PYTHONIOENCODING=utf-8")
	hideWindow(cmd)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	cmd.Stderr = cmd.Stdout // yt-dlp writes progress to stdout with --newline

	if err := cmd.Start(); err != nil {
		return err
	}

	scanner := bufio.NewScanner(stdout)
	var lastFilePath string
	var lastFilename string
	for scanner.Scan() {
		line := scanner.Text()
		p := parseLine(line)
		if p.FilePath != "" {
			lastFilePath = p.FilePath
		}
		if p.Filename != "" {
			lastFilename = p.Filename
		}
		wailsruntime.EventsEmit(ctx, "download:progress", p)
	}

	err = cmd.Wait()
	if err != nil {
		if cancelCtx.Err() != nil {
			// Cancelled by the user (context killed the process) — not a real error.
			wailsruntime.EventsEmit(ctx, "download:progress", Progress{Status: "cancelled"})
			return nil
		}
		wailsruntime.EventsEmit(ctx, "download:progress", Progress{Status: "error", Line: err.Error()})
		return err
	}

	wailsruntime.EventsEmit(ctx, "download:progress", Progress{
		Status:   "done",
		Percent:  100,
		Filename: lastFilename,
		FilePath: lastFilePath,
	})
	return nil
}

func buildArgs(opts Options) []string {
	args := []string{
		"--newline",
		"--encoding", "utf-8",
		"--no-mtime",
		"-o", opts.OutputDir + "/%(title)s.%(ext)s",
	}

	if opts.FFmpegPath != "" {
		args = append(args, "--ffmpeg-location", opts.FFmpegPath)
	}

	switch opts.Format {
	case FormatAudioMP3:
		args = append(args, "-x", "--audio-format", "mp3")
	default: // FormatVideoBest (default mp4)
		formatSelector := "bv*+ba/b"
		switch opts.Quality {
		case "2160p", "4k":
			formatSelector = "bv*[height<=2160]+ba/b[height<=2160]"
		case "1440p", "2k":
			formatSelector = "bv*[height<=1440]+ba/b[height<=1440]"
		case "1080p":
			formatSelector = "bv*[height<=1080]+ba/b[height<=1080]"
		case "720p":
			formatSelector = "bv*[height<=720]+ba/b[height<=720]"
		case "480p":
			formatSelector = "bv*[height<=480]+ba/b[height<=480]"
		case "360p":
			formatSelector = "bv*[height<=360]+ba/b[height<=360]"
		}
		args = append(args, "-f", formatSelector, "--merge-output-format", "mp4")
	}

	args = append(args, opts.URL)
	return args
}

var (
	destRe   = regexp.MustCompile(`\[download\]\s+Destination:\s+(.+)`)
	mergedRe = regexp.MustCompile(`\[Merger\]\s+Merging formats into "(.+)"`)
	ffmpegRe = regexp.MustCompile(`\[ExtractAudio\]\s+Destination:\s+(.+)`)
	alreadyRe = regexp.MustCompile(`\[download\]\s+(.+)\s+has already been downloaded`)
)

func parseLine(line string) Progress {
	var filePath, filename string
	if m := destRe.FindStringSubmatch(line); m != nil {
		filePath = strings.TrimSpace(m[1])
	} else if m := mergedRe.FindStringSubmatch(line); m != nil {
		filePath = strings.TrimSpace(m[1])
	} else if m := ffmpegRe.FindStringSubmatch(line); m != nil {
		filePath = strings.TrimSpace(m[1])
	} else if m := alreadyRe.FindStringSubmatch(line); m != nil {
		filePath = strings.TrimSpace(m[1])
	}

	if filePath != "" {
		filename = filepath.Base(filePath)
	}

	if strings.Contains(line, "[download]") {
		if m := progressRe.FindStringSubmatch(line); m != nil {
			pct, _ := strconv.ParseFloat(m[1], 64)
			return Progress{
				Percent:  pct,
				Speed:    m[2],
				ETA:      m[3],
				Status:   "downloading",
				Line:     line,
				FilePath: filePath,
				Filename: filename,
			}
		}
	}
	if strings.Contains(line, "[ExtractAudio]") || strings.Contains(line, "[Merger]") || strings.Contains(line, "[ffmpeg]") {
		return Progress{
			Status:   "postprocessing",
			Line:     line,
			FilePath: filePath,
			Filename: filename,
		}
	}
	return Progress{
		Status:   "downloading",
		Line:     line,
		FilePath: filePath,
		Filename: filename,
	}
}
func FormatFromString(s string) (Format, error) {
	switch s {
	case string(FormatVideoBest):
		return FormatVideoBest, nil
	case string(FormatAudioMP3):
		return FormatAudioMP3, nil
	default:
		return "", fmt.Errorf("unknown format: %s", s)
	}
}
