package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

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
	return wailsruntime.OpenDirectoryDialog(a.ctx, wailsruntime.OpenDialogOptions{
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
// quality is "best", "1080p", "720p", "480p", etc.
func (a *App) StartDownload(url, formatStr, quality, outputDir string) error {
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
			Quality:    quality,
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

// OpenFile opens the downloaded file with the default system application.
func (a *App) OpenFile(filePath string) error {
	if filePath == "" {
		return nil
	}
	filePath = filepath.Clean(filepath.FromSlash(filePath))
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", "", filePath)
	case "darwin":
		cmd = exec.Command("open", filePath)
	default: // linux, bsd
		cmd = exec.Command("xdg-open", filePath)
	}
	return cmd.Start()
}

// CheckFilesExist checks whether each given file path still exists on disk.
func (a *App) CheckFilesExist(filePaths []string) map[string]bool {
	result := make(map[string]bool, len(filePaths))
	for _, p := range filePaths {
		if p == "" {
			result[p] = false
			continue
		}
		cleanPath := filepath.Clean(filepath.FromSlash(p))
		_, err := os.Stat(cleanPath)
		result[p] = err == nil
	}
	return result
}

// OpenFolder reveals the file in the file manager or opens its directory.
func (a *App) OpenFolder(filePath string) error {
	if filePath == "" {
		return nil
	}
	filePath = filepath.Clean(filepath.FromSlash(filePath))

	fi, statErr := os.Stat(filePath)
	isDir := statErr == nil && fi.IsDir()

	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		if isDir {
			cmd = exec.Command("explorer", filePath)
		} else if statErr == nil {
			cmd = exec.Command("explorer", "/select,", filePath)
		} else {
			cmd = exec.Command("explorer", filepath.Dir(filePath))
		}
	case "darwin":
		if isDir {
			cmd = exec.Command("open", filePath)
		} else {
			cmd = exec.Command("open", "-R", filePath)
		}
	default: // linux
		dir := filePath
		if !isDir {
			dir = filepath.Dir(filePath)
		}
		cmd = exec.Command("xdg-open", dir)
	}
	return cmd.Start()
}

// GetBinaryInfo returns current installed versions of yt-dlp and ffmpeg.
func (a *App) GetBinaryInfo() updater.BinaryInfo {
	return updater.GetInfo(a.binDir)
}

// CheckAndUpdateBinaries forces checking and updating yt-dlp and ffmpeg.
func (a *App) CheckAndUpdateBinaries() error {
	onProgress := func(status string) {
		wailsruntime.EventsEmit(a.ctx, "updater:status", status)
	}

	ytDlpPath, err := updater.EnsureLatest(a.binDir, onProgress)
	if err != nil {
		wailsruntime.EventsEmit(a.ctx, "updater:error", "yt-dlp: "+err.Error())
		return err
	}
	a.ytDlpPath = ytDlpPath

	ffmpegPath, err := updater.EnsureFFmpeg(a.binDir, onProgress)
	if err != nil {
		wailsruntime.EventsEmit(a.ctx, "updater:warning", "ffmpeg: "+err.Error())
	} else {
		a.ffmpegPath = ffmpegPath
	}

	wailsruntime.EventsEmit(a.ctx, "updater:ready", ytDlpPath)
	return nil
}

// GetAppVersion returns the current application version.
func (a *App) GetAppVersion() string {
	return Version
}

// CheckAppUpdate queries GitHub Releases for a new app version.
func (a *App) CheckAppUpdate() (*updater.AppUpdateInfo, error) {
	u := updater.NewAppUpdater(updater.AppRepo)
	return u.CheckAppUpdate(a.ctx, Version)
}

// ApplyAppUpdate downloads the new release asset and launches it.
func (a *App) ApplyAppUpdate(assetURL string) error {
	u := updater.NewAppUpdater(updater.AppRepo)
	tmpPath, err := u.DownloadAppAsset(a.ctx, assetURL, func(downloaded, total int64) {
		wailsruntime.EventsEmit(a.ctx, "app:update:progress", map[string]int64{
			"downloaded": downloaded,
			"total":      total,
		})
	})
	if err != nil {
		return err
	}
	if err := updater.LaunchAppInstaller(tmpPath); err != nil {
		return err
	}
	wailsruntime.Quit(a.ctx)
	return nil
}
