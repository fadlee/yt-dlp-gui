package main

import (
	"context"
	"os"
	"path/filepath"

	"yt-dlp-gui/internal/downloader"
	"yt-dlp-gui/internal/updater"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx        context.Context
	cancel     context.CancelFunc
	ytDlpPath  string
	ffmpegPath string
	binDir     string
}

func NewApp() *App {
	return &App{}
}

// startup runs once the frontend is ready. It ensures yt-dlp is present and
// up to date before the user can do anything, showing progress as it goes.
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	home, _ := os.UserConfigDir()
	a.binDir = filepath.Join(home, "yt-dlp-gui", "bin")

	go func() {
		onProgress := func(status string) {
			wailsruntime.EventsEmit(a.ctx, "updater:status", status)
		}

		ytDlpPath, err := updater.EnsureLatest(a.binDir, onProgress)
		if err != nil {
			wailsruntime.EventsEmit(a.ctx, "updater:error", "yt-dlp: "+err.Error())
			return
		}
		a.ytDlpPath = ytDlpPath

		ffmpegPath, err := updater.EnsureFFmpeg(a.binDir, onProgress)
		if err != nil {
			// Non-fatal: plain downloads still work without ffmpeg, only
			// merging/audio-extraction will fail. Let the user proceed.
			wailsruntime.EventsEmit(a.ctx, "updater:warning", "ffmpeg: "+err.Error())
		} else {
			a.ffmpegPath = ffmpegPath
		}

		wailsruntime.EventsEmit(a.ctx, "updater:ready", ytDlpPath)
	}()
}

// PickDownloadFolder opens a native folder picker and returns the chosen path.
func (a *App) PickDownloadFolder() (string, error) {
	return wailsruntime.OpenDirectoryDialogWithOptions(a.ctx, wailsruntime.OpenDialogOptions{
		Title: "Choose download folder",
	})
}

// DefaultDownloadFolder returns the user's Downloads directory as a sane default.
func (a *App) DefaultDownloadFolder() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "."
	}
	return filepath.Join(home, "Downloads")
}

// StartDownload kicks off a download; progress comes back via the
// "download:progress" event. formatStr is "video_best" or "audio_mp3".
func (a *App) StartDownload(url, formatStr, outputDir string) error {
	format, err := downloader.FormatFromString(formatStr)
	if err != nil {
		return err
	}
	if outputDir == "" {
		outputDir = a.DefaultDownloadFolder()
	}

	var cancelCtx context.Context
	cancelCtx, a.cancel = context.WithCancel(a.ctx)

	go func() {
		defer func() { a.cancel = nil }()
		_ = downloader.Run(a.ctx, cancelCtx, a.ytDlpPath, downloader.Options{
			URL:        url,
			Format:     format,
			OutputDir:  outputDir,
			FFmpegPath: a.ffmpegPath,
		})
	}()
	return nil
}

// CancelDownload stops the currently running download, if any. Safe to call
// even if nothing is running.
func (a *App) CancelDownload() {
	if a.cancel != nil {
		a.cancel()
	}
}
