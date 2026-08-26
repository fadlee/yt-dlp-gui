# yt-dlp GUI

Minimal Wails wrapper around [yt-dlp](https://github.com/yt-dlp/yt-dlp). Auto-downloads
the latest yt-dlp binary on first run (and keeps it updated), then gives you a
one-screen UI: paste URL → pick video/audio → download.

## Setup (belum pernah dijalankan sama sekali di sandbox ini — perlu di-build di mesin kamu)

1. Install Go 1.22+ and the Wails CLI:
   ```bash
   go install github.com/wailsapp/wails/v2/cmd/wails@latest
   ```
2. Di folder project:
   ```bash
   go mod tidy
   wails dev      # jalanin dengan hot-reload buat testing
   wails build    # build production binary ke build/bin/
   ```

Frontend sengaja plain HTML/CSS/JS (no bundler) supaya nggak perlu step
`npm install` — `frontend/dist` sudah jadi source langsung.

## Cara kerja auto-update

`internal/updater` cek `api.github.com/repos/yt-dlp/yt-dlp/releases/latest`
setiap startup, bandingkan versi yang tersimpan di
`<UserConfigDir>/yt-dlp-gui/bin/yt-dlp.version`, dan cuma download ulang kalau
ada rilis baru. Kalau lagi offline, otomatis fallback ke binary yang sudah
di-cache.

## ffmpeg

`internal/updater/ffmpeg.go` pakai pola yang sama persis dengan updater
yt-dlp, tapi ambil dari
[eugeneware/ffmpeg-static](https://github.com/eugeneware/ffmpeg-static)
karena rilisnya berupa binary polos per OS/arch (nggak perlu extract
zip/tar seperti kebanyakan distribusi ffmpeg lain). Path-nya dipass ke
yt-dlp lewat `--ffmpeg-location`.

Kalau ffmpeg gagal di-download (mis. offline dan belum pernah ke-cache),
app tetap jalan — cuma merge kualitas tinggi & extract MP3 yang bakal gagal.
Warning-nya muncul di history list, bukan blocking error.

## Cancel

Tombol Cancel muncul di bawah progress bar begitu download jalan. Klik
Cancel akan `context.CancelFunc()` proses `yt-dlp` yang lagi jalan
(`os/exec` otomatis kirim kill signal lewat `CommandContext`), dan
frontend nampilin status "Cancelled" di history — bukan dianggap error.

## Yang masih perlu ditambahin

- **App icon**: ganti `build/appicon.png` (belum diisi).
- **Error saat parse `--newline` yt-dlp**: regex progress di
  `internal/downloader/downloader.go` cocok buat output default yt-dlp saat
  ini — kalau yt-dlp ganti format log-nya, sesuaikan `progressRe`.
- **ffmpeg-static release cadence**: repo itu jarang di-update (rilis
  ffmpeg lama tapi stabil) — cukup buat kebutuhan merge/extract standar,
  tapi kalau butuh fitur ffmpeg paling baru, ganti sumbernya.
