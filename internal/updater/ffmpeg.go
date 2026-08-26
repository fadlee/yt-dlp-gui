package updater

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// ffmpeg-static ships plain, ready-to-run binaries per OS/arch — no zip/tar
// to extract, which keeps this identical in shape to the yt-dlp updater.
const ffmpegReleaseAPI = "https://api.github.com/repos/eugeneware/ffmpeg-static/releases/latest"

// FFmpegBinaryName returns the ffmpeg-static release asset name for the
// current OS/arch.
func FFmpegBinaryName() (string, error) {
	switch runtime.GOOS {
	case "windows":
		return "ffmpeg-win32-x64.exe", nil
	case "darwin":
		if runtime.GOARCH == "arm64" {
			return "ffmpeg-darwin-arm64", nil
		}
		return "ffmpeg-darwin-x64", nil
	case "linux":
		if runtime.GOARCH == "arm64" {
			return "ffmpeg-linux-arm64", nil
		}
		return "ffmpeg-linux-x64", nil
	default:
		return "", fmt.Errorf("unsupported OS: %s", runtime.GOOS)
	}
}

// EnsureFFmpeg checks GitHub for the latest ffmpeg-static release, downloads
// it into binDir if needed, and returns the path to the binary. Same
// cache/fallback behaviour as EnsureLatest for yt-dlp.
func EnsureFFmpeg(binDir string, onProgress ProgressFunc) (string, error) {
	if onProgress == nil {
		onProgress = func(string) {}
	}
	if err := os.MkdirAll(binDir, 0755); err != nil {
		return "", err
	}

	assetName, err := FFmpegBinaryName()
	if err != nil {
		return "", err
	}
	binPath := filepath.Join(binDir, assetName)
	versionFile := filepath.Join(binDir, "ffmpeg.version")

	onProgress("Checking for ffmpeg updates…")
	rel, err := fetchRelease(ffmpegReleaseAPI)
	if err != nil {
		if _, statErr := os.Stat(binPath); statErr == nil {
			onProgress("Offline — using cached ffmpeg")
			return binPath, nil
		}
		return "", fmt.Errorf("could not check for ffmpeg updates and no cached binary exists: %w", err)
	}

	current, _ := os.ReadFile(versionFile)
	if string(current) == rel.TagName {
		if _, statErr := os.Stat(binPath); statErr == nil {
			onProgress("ffmpeg is up to date (" + rel.TagName + ")")
			return binPath, nil
		}
	}

	var downloadURL string
	for _, a := range rel.Assets {
		if a.Name == assetName {
			downloadURL = a.BrowserDownloadURL
			break
		}
	}
	if downloadURL == "" {
		return "", fmt.Errorf("no ffmpeg asset named %q in release %s", assetName, rel.TagName)
	}

	onProgress("Downloading ffmpeg " + rel.TagName + "…")
	tmpPath := binPath + ".tmp"
	if err := downloadFile(downloadURL, tmpPath); err != nil {
		return "", err
	}
	if err := os.Chmod(tmpPath, 0755); err != nil {
		return "", err
	}
	if err := os.Rename(tmpPath, binPath); err != nil {
		return "", err
	}
	if err := os.WriteFile(versionFile, []byte(rel.TagName), 0644); err != nil {
		return "", err
	}

	onProgress("Updated ffmpeg to " + rel.TagName)
	return binPath, nil
}
