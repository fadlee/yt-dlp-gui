const els = {
  updaterStatus: document.getElementById("updaterStatus"),
  urlInput: document.getElementById("urlInput"),
  formatBtns: document.querySelectorAll(".format-btn"),
  folderLabel: document.getElementById("folderLabel"),
  folderBtn: document.getElementById("folderBtn"),
  downloadBtn: document.getElementById("downloadBtn"),
  cancelBtn: document.getElementById("cancelBtn"),
  progressSection: document.getElementById("progressSection"),
  progressBar: document.getElementById("progressBar"),
  progressPct: document.getElementById("progressPct"),
  progressExtra: document.getElementById("progressExtra"),
  history: document.getElementById("history"),
};

let state = {
  format: "video_best",
  outputDir: "",
  ytDlpReady: false,
  downloading: false,
};

// -- updater status -----------------------------------------------------

window.runtime.EventsOn("updater:status", (status) => {
  els.updaterStatus.textContent = status;
});

window.runtime.EventsOn("updater:ready", () => {
  state.ytDlpReady = true;
  els.updaterStatus.textContent = "ready";
  updateDownloadButton();
});

window.runtime.EventsOn("updater:error", (msg) => {
  els.updaterStatus.textContent = "update failed";
  addHistory(`Couldn't prepare yt-dlp: ${msg}`, true);
});

window.runtime.EventsOn("updater:warning", (msg) => {
  // Non-fatal (e.g. ffmpeg unavailable) — app stays usable, just note it.
  addHistory(`Warning: ${msg}`, true);
});

// -- default folder -------------------------------------------------------

window.go.main.App.DefaultDownloadFolder().then((dir) => {
  state.outputDir = dir;
  els.folderLabel.textContent = shortenPath(dir);
});

els.folderBtn.addEventListener("click", async () => {
  const dir = await window.go.main.App.PickDownloadFolder();
  if (dir) {
    state.outputDir = dir;
    els.folderLabel.textContent = shortenPath(dir);
  }
});

// -- format toggle ----------------------------------------------------------

els.formatBtns.forEach((btn) => {
  btn.addEventListener("click", () => {
    els.formatBtns.forEach((b) => b.classList.remove("is-active"));
    btn.classList.add("is-active");
    state.format = btn.dataset.format;
  });
});

// -- download ---------------------------------------------------------------

els.downloadBtn.addEventListener("click", async () => {
  const url = els.urlInput.value.trim();
  if (!url || state.downloading) return;

  state.downloading = true;
  updateDownloadButton();
  els.progressSection.classList.remove("hidden");
  setProgress(0, "", "");

  try {
    await window.go.main.App.StartDownload(url, state.format, state.outputDir);
  } catch (err) {
    addHistory(`Failed to start: ${err}`, true);
    state.downloading = false;
    updateDownloadButton();
  }
});

els.cancelBtn.addEventListener("click", async () => {
  await window.go.main.App.CancelDownload();
  els.progressExtra.textContent = "Cancelling…";
});

window.runtime.EventsOn("download:progress", (p) => {
  if (p.status === "downloading") {
    setProgress(p.percent || 0, p.speed || "", p.eta ? `ETA ${p.eta}` : "");
  } else if (p.status === "postprocessing") {
    els.progressExtra.textContent = "Converting…";
  } else if (p.status === "done") {
    setProgress(100, "", "");
    addHistory(els.urlInput.value.trim());
    els.urlInput.value = "";
    finishDownload();
  } else if (p.status === "cancelled") {
    addHistory("Cancelled", true);
    finishDownload();
  } else if (p.status === "error") {
    addHistory(`Download failed: ${p.line}`, true);
    finishDownload();
  }
});

function finishDownload() {
  state.downloading = false;
  updateDownloadButton();
  setTimeout(() => els.progressSection.classList.add("hidden"), 1500);
}

// -- helpers ------------------------------------------------------------

function updateDownloadButton() {
  if (!state.ytDlpReady) {
    els.downloadBtn.textContent = "Getting yt-dlp ready…";
    els.downloadBtn.disabled = true;
  } else if (state.downloading) {
    els.downloadBtn.textContent = "Downloading…";
    els.downloadBtn.disabled = true;
  } else {
    els.downloadBtn.textContent = "Download";
    els.downloadBtn.disabled = false;
  }
}

function setProgress(pct, speed, eta) {
  els.progressBar.style.width = `${pct}%`;
  els.progressPct.textContent = `${Math.round(pct)}%`;
  els.progressExtra.textContent = [speed, eta].filter(Boolean).join(" · ");
}

function addHistory(text, isError = false) {
  const li = document.createElement("li");
  li.textContent = text;
  if (isError) li.classList.add("is-error");
  els.history.prepend(li);
}

function shortenPath(p) {
  const parts = p.split(/[\\/]/).filter(Boolean);
  return parts.length > 2 ? `…/${parts.slice(-2).join("/")}` : p;
}
