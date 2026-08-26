package updater

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
)

const releaseAPI = "https://api.github.com/repos/yt-dlp/yt-dlp/releases/latest"

type Release struct {
	TagName string  `json:"tag_name"`
	Assets  []Asset `json:"assets"`
}

type BinaryInfo struct {
	YtDlpVersion  string `json:"ytDlpVersion"`
	FFmpegVersion string `json:"ffmpegVersion"`
	BinDir        string `json:"binDir"`
}

func GetInfo(binDir string) BinaryInfo {
	ytVer, _ := os.ReadFile(filepath.Join(binDir, "yt-dlp.version"))
	ffVer, _ := os.ReadFile(filepath.Join(binDir, "ffmpeg.version"))
	return BinaryInfo{
		YtDlpVersion:  string(ytVer),
		FFmpegVersion: string(ffVer),
		BinDir:        binDir,
	}
}

type Asset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

// ProgressFunc is called with a human-readable status while updating.
type ProgressFunc func(status string)
// BinaryName returns the yt-dlp release asset name for the current OS/arch.
func BinaryName() (string, error) {
	switch runtime.GOOS {
	case "windows":
		return "yt-dlp.exe", nil
	case "darwin":
		return "yt-dlp_macos", nil
	case "linux":
		if runtime.GOARCH == "arm64" {
			return "yt-dlp_linux_aarch64", nil
		}
		return "yt-dlp_linux", nil
	default:
		return "", fmt.Errorf("unsupported OS: %s", runtime.GOOS)
	}
}

// EnsureLatest checks GitHub for the latest yt-dlp release, downloads it into
// binDir if a newer version is available (or nothing is cached yet), and
// returns the path to the ready-to-use binary.
func EnsureLatest(binDir string, onProgress ProgressFunc) (string, error) {
	if onProgress == nil {
		onProgress = func(string) {}
	}
	if err := os.MkdirAll(binDir, 0755); err != nil {
		return "", err
	}

	assetName, err := BinaryName()
	if err != nil {
		return "", err
	}
	binPath := filepath.Join(binDir, assetName)
	versionFile := filepath.Join(binDir, "yt-dlp.version")

	onProgress("Checking for updates…")
	rel, err := fetchRelease(releaseAPI)
	if err != nil {
		// Offline or rate-limited: fall back to whatever's cached, if any.
		if _, statErr := os.Stat(binPath); statErr == nil {
			onProgress("Offline — using cached yt-dlp")
			return binPath, nil
		}
		return "", fmt.Errorf("could not check for updates and no cached binary exists: %w", err)
	}

	current, _ := os.ReadFile(versionFile)
	if string(current) == rel.TagName {
		if _, statErr := os.Stat(binPath); statErr == nil {
			onProgress("yt-dlp is up to date (" + rel.TagName + ")")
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
		return "", fmt.Errorf("no asset named %q in release %s", assetName, rel.TagName)
	}

	onProgress("Downloading yt-dlp " + rel.TagName + "…")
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

	onProgress("Updated to " + rel.TagName)
	return binPath, nil
}

func fetchRelease(apiURL string) (*Release, error) {
	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("github api returned %d", resp.StatusCode)
	}

	var rel Release
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return nil, err
	}
	return &rel, nil
}

func downloadFile(url, dest string) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download failed: status %d", resp.StatusCode)
	}

	out, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	return err
}
