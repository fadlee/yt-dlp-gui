package updater

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const AppRepo = "fadlee/yt-dlp-gui"

// AppUpdateInfo holds details about an available app update.
type AppUpdateInfo struct {
	CurrentVersion  string `json:"current_version"`
	LatestVersion   string `json:"latest_version"`
	UpdateAvailable bool   `json:"update_available"`
	ReleaseNotes    string `json:"release_notes"`
	AssetURL        string `json:"asset_url"`
	AssetName       string `json:"asset_name"`
	AssetSize       int64  `json:"asset_size"`
}

type ghReleaseApp struct {
	TagName string       `json:"tag_name"`
	Body    string       `json:"body"`
	Assets  []ghAssetApp `json:"assets"`
}

type ghAssetApp struct {
	Name               string `json:"name"`
	Size               int64  `json:"size"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

// AppUpdater handles checking and updating the application executable.
type AppUpdater struct {
	repo       string
	httpClient *http.Client
}

func NewAppUpdater(repo string) *AppUpdater {
	return &AppUpdater{
		repo: repo,
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

// CheckAppUpdate queries GitHub Releases API to see if a newer version is available.
func (u *AppUpdater) CheckAppUpdate(ctx context.Context, currentVersion string) (*AppUpdateInfo, error) {
	apiURL := fmt.Sprintf("https://api.github.com/repos/%s/releases/latest", u.repo)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Accept", "application/vnd.github.v3+json")
	req.Header.Set("User-Agent", "yt-dlp-gui-updater")

	resp, err := u.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to check for updates: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("github api returned status %d", resp.StatusCode)
	}

	var rel ghReleaseApp
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return nil, fmt.Errorf("failed to decode release response: %w", err)
	}

	latestVer := strings.TrimPrefix(rel.TagName, "v")
	curVer := strings.TrimPrefix(currentVersion, "v")

	info := &AppUpdateInfo{
		CurrentVersion:  currentVersion,
		LatestVersion:   rel.TagName,
		ReleaseNotes:    rel.Body,
		UpdateAvailable: compareVersions(latestVer, curVer) > 0,
	}

	if info.UpdateAvailable {
		asset := matchAppAsset(rel.Assets, runtime.GOOS, runtime.GOARCH)
		if asset != nil {
			info.AssetURL = asset.BrowserDownloadURL
			info.AssetName = asset.Name
			info.AssetSize = asset.Size
		}
	}

	return info, nil
}

// DownloadAppAsset downloads the update file into a temp file and returns its path.
func (u *AppUpdater) DownloadAppAsset(ctx context.Context, assetURL string, progressFn func(downloaded, total int64)) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, assetURL, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("User-Agent", "yt-dlp-gui-updater")

	client := &http.Client{
		Timeout: 5 * time.Minute,
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to download update: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download returned status %d", resp.StatusCode)
	}

	tmpFile, err := os.CreateTemp("", "yt-dlp-gui-update-*"+filepath.Ext(filepath.Base(assetURL)))
	if err != nil {
		return "", fmt.Errorf("failed to create temp file: %w", err)
	}
	defer tmpFile.Close()

	totalSize := resp.ContentLength
	writer := &progressWriter{
		total:      totalSize,
		progressFn: progressFn,
		w:          tmpFile,
	}

	if _, err := io.Copy(writer, resp.Body); err != nil {
		os.Remove(tmpFile.Name())
		return "", fmt.Errorf("failed to save update file: %w", err)
	}

	return tmpFile.Name(), nil
}

// LaunchAppInstaller launches the downloaded installer/binary.
func LaunchAppInstaller(installerPath string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		exePath, err := os.Executable()
		if err != nil {
			// Fallback: langsung jalankan installer jika path executable gagal didapat
			cmd = exec.Command(installerPath)
			return cmd.Start()
		}

		// Buat script batch helper untuk menunggu proses saat ini exit, replace file .exe lama, lalu jalankan file baru
		batPath := filepath.Join(os.TempDir(), fmt.Sprintf("yt_dlp_gui_update_%d.bat", os.Getpid()))
		// Script loop ping 1 detik untuk jeda, coba overwrite file hingga berhasil, lalu jalankan exe baru dan hapus bat
		batContent := fmt.Sprintf(`@echo off
:retry
timeout /t 1 /nobreak >nul
move /Y "%s" "%s" >nul 2>&1
if errorlevel 1 (
    goto retry
)
start "" "%s"
del "%%~f0"
`, installerPath, exePath, exePath)

		if err := os.WriteFile(batPath, []byte(batContent), 0700); err != nil {
			cmd = exec.Command(installerPath)
			return cmd.Start()
		}

		cmd = exec.Command("cmd.exe", "/c", batPath)
		hideWindow(cmd)
		return cmd.Start()
	case "darwin":
		if strings.HasSuffix(installerPath, ".zip") {
			dir := filepath.Dir(installerPath)
			unzipCmd := exec.Command("unzip", "-q", "-o", installerPath, "-d", dir)
			if err := unzipCmd.Run(); err == nil {
				extractedApp := filepath.Join(dir, "yt-dlp-gui.app")
				if _, err := os.Stat(extractedApp); err == nil {
					// Target lokasi app yang sedang berjalan (biasanya /Applications/yt-dlp-gui.app)
					targetApp := "/Applications/yt-dlp-gui.app"
					if exePath, err := os.Executable(); err == nil {
						if idx := strings.Index(exePath, ".app"); idx != -1 {
							targetApp = exePath[:idx+4]
						}
					}
					// Ganti target bundle dengan versi baru
					_ = os.RemoveAll(targetApp)
					if cpErr := exec.Command("cp", "-R", extractedApp, targetApp).Run(); cpErr == nil {
						cmd = exec.Command("open", targetApp)
						return cmd.Start()
					}
					// Fallback jika tidak punya write permission ke target folder
					cmd = exec.Command("open", extractedApp)
					return cmd.Start()
				}
			}
		}
		cmd = exec.Command("open", installerPath)
	default:
		if err := os.Chmod(installerPath, 0755); err != nil {
			return err
		}
		cmd = exec.Command(installerPath)
	}
	return cmd.Start()
}

func matchAppAsset(assets []ghAssetApp, targetOS, targetArch string) *ghAssetApp {
	for _, a := range assets {
		name := strings.ToLower(a.Name)
		if targetOS == "windows" {
			if strings.Contains(name, "windows") && strings.HasSuffix(name, ".exe") {
				return &a
			}
		} else if targetOS == "linux" {
			if strings.Contains(name, "linux") {
				return &a
			}
		} else if targetOS == "darwin" {
			if strings.Contains(name, "darwin") || strings.Contains(name, "macos") {
				return &a
			}
		}
	}
	return nil
}

type progressWriter struct {
	total      int64
	downloaded int64
	progressFn func(downloaded, total int64)
	w          io.Writer
}

func (pw *progressWriter) Write(p []byte) (int, error) {
	n, err := pw.w.Write(p)
	pw.downloaded += int64(n)
	if pw.progressFn != nil {
		pw.progressFn(pw.downloaded, pw.total)
	}
	return n, err
}

func compareVersions(v1, v2 string) int {
	if v1 == v2 {
		return 0
	}
	parts1 := strings.Split(v1, ".")
	parts2 := strings.Split(v2, ".")

	maxLen := len(parts1)
	if len(parts2) > maxLen {
		maxLen = len(parts2)
	}

	for i := 0; i < maxLen; i++ {
		var n1, n2 int
		if i < len(parts1) {
			n1, _ = strconv.Atoi(leadingDigits(parts1[i]))
		}
		if i < len(parts2) {
			n2, _ = strconv.Atoi(leadingDigits(parts2[i]))
		}
		if n1 > n2 {
			return 1
		}
		if n1 < n2 {
			return -1
		}
	}
	return 0
}

func leadingDigits(s string) string {
	var digits []rune
	for _, r := range s {
		if r >= '0' && r <= '9' {
			digits = append(digits, r)
		} else {
			break
		}
	}
	if len(digits) == 0 {
		return "0"
	}
	return string(digits)
}
