const els = {
  updaterStatus: document.getElementById("updaterStatus"),
  navMainBtn: document.getElementById("navMainBtn"),
  navSettingsBtn: document.getElementById("navSettingsBtn"),
  mainView: document.getElementById("mainView"),
  settingsView: document.getElementById("settingsView"),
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
  downloadList: document.getElementById("downloadList"),
  emptyState: document.getElementById("emptyState"),
  clearHistoryBtn: document.getElementById("clearHistoryBtn"),
  history: document.getElementById("history"),
  themeBtns: document.querySelectorAll(".theme-btn"),
  qualitySelect: document.getElementById("qualitySelect"),
  ytDlpVerLabel: document.getElementById("ytDlpVerLabel"),
  ffmpegVerLabel: document.getElementById("ffmpegVerLabel"),
  binDirLabel: document.getElementById("binDirLabel"),
  updateBinariesBtn: document.getElementById("updateBinariesBtn"),
  appVersionLabel: document.getElementById("appVersionLabel"),
  footerStatusDot: document.getElementById("footerStatusDot"),
  footerStatusText: document.getElementById("footerStatusText"),
  footerDownloadCount: document.getElementById("footerDownloadCount"),
  footerFolderBtn: document.getElementById("footerFolderBtn"),
  updateBanner: document.getElementById("updateBanner"),
  updateBannerText: document.getElementById("updateBannerText"),
  updateAppBtn: document.getElementById("updateAppBtn"),
  dismissUpdateBtn: document.getElementById("dismissUpdateBtn"),
  checkAppUpdateBtn: document.getElementById("checkAppUpdateBtn"),
  appUpdateStatusLabel: document.getElementById("appUpdateStatusLabel"),
};

let state = {
  format: "video_best",
  outputDir: localStorage.getItem("yt_dlp_folder") || "",
  ytDlpReady: false,
  downloading: false,
  currentUrl: "",
  downloads: loadStoredDownloads(),
  theme: localStorage.getItem("yt_dlp_theme") || "dark",
  quality: localStorage.getItem("yt_dlp_quality") || "best",
};

let appUpdateAssetURL = "";

function checkForAppUpdates(manual = false) {
  if (!window.go?.main?.App?.CheckAppUpdate) return;
  if (els.appUpdateStatusLabel && manual) {
    els.appUpdateStatusLabel.textContent = "Checking…";
  }
  window.go.main.App.CheckAppUpdate()
    .then((info) => {
      if (info && info.update_available && info.asset_url) {
        appUpdateAssetURL = info.asset_url;
        if (els.updateBannerText) {
          els.updateBannerText.textContent = `New version available (${info.latest_version})`;
        }
        if (els.updateBanner) {
          els.updateBanner.classList.remove("hidden");
        }
        if (els.appUpdateStatusLabel) {
          els.appUpdateStatusLabel.textContent = `Update available: ${info.latest_version}`;
        }
      } else {
        if (els.appUpdateStatusLabel) {
          els.appUpdateStatusLabel.textContent = "Up to date";
        }
        if (manual) {
          addHistory("yt-dlp GUI is up to date");
        }
      }
    })
    .catch((err) => {
      if (els.appUpdateStatusLabel) {
        els.appUpdateStatusLabel.textContent = "Check failed";
      }
      if (manual) {
        addHistory(`App update check failed: ${err}`, true);
      }
    });
}

if (els.checkAppUpdateBtn) {
  els.checkAppUpdateBtn.addEventListener("click", () => {
    checkForAppUpdates(true);
  });
}

if (els.updateAppBtn) {
  els.updateAppBtn.addEventListener("click", () => {
    if (!appUpdateAssetURL || !window.go?.main?.App?.ApplyAppUpdate) return;
    els.updateAppBtn.disabled = true;
    els.updateAppBtn.textContent = "Downloading…";
    window.go.main.App.ApplyAppUpdate(appUpdateAssetURL).catch((err) => {
      alert("Update failed: " + err);
      els.updateAppBtn.disabled = false;
      els.updateAppBtn.textContent = "Update";
    });
  });
}

if (els.dismissUpdateBtn) {
  els.dismissUpdateBtn.addEventListener("click", () => {
    if (els.updateBanner) {
      els.updateBanner.classList.add("hidden");
    }
  });
}

if (window.runtime?.EventsOn) {
  window.runtime.EventsOn("app:update:progress", (p) => {
    if (p && p.total > 0 && els.updateAppBtn) {
      const pct = Math.round((p.downloaded / p.total) * 100);
      els.updateAppBtn.textContent = `${pct}%`;
    }
  });
}

// Check update after startup delay
setTimeout(() => checkForAppUpdates(false), 3500);

if (els.qualitySelect) {
  els.qualitySelect.value = state.quality;
  els.qualitySelect.addEventListener("change", (e) => {
    state.quality = e.target.value;
    localStorage.setItem("yt_dlp_quality", state.quality);
  });
}

applyTheme(state.theme);

renderDownloadList();


// Re-check file existence when window regains focus or periodically
window.addEventListener("focus", () => checkDownloadedFilesStatus());
setInterval(() => checkDownloadedFilesStatus(), 5000);
// -- app version & footer init ------------------------------------------

if (window.go?.main?.App?.GetAppVersion) {
  window.go.main.App.GetAppVersion().then((ver) => {
    if (els.appVersionLabel) {
      els.appVersionLabel.textContent = ver.startsWith("v") ? ver : `v${ver}`;
    }
  });
}

if (els.footerFolderBtn) {
  els.footerFolderBtn.addEventListener("click", () => {
    if (state.outputDir && window.go?.main?.App?.OpenFolder) {
      window.go.main.App.OpenFolder(state.outputDir);
    }
  });
}

function updateFooter() {
  if (els.footerDownloadCount) {
    const count = state.downloads ? state.downloads.length : 0;
    els.footerDownloadCount.textContent = `${count} ${count === 1 ? "file" : "files"}`;
  }
  if (els.footerStatusDot && els.footerStatusText) {
    if (state.downloading) {
      els.footerStatusDot.className = "status-dot";
      els.footerStatusText.textContent = "Downloading…";
    } else if (state.ytDlpReady) {
      els.footerStatusDot.className = "status-dot is-ready";
      els.footerStatusText.textContent = "Engine ready";
    } else {
      els.footerStatusDot.className = "status-dot";
      els.footerStatusText.textContent = "Initializing…";
    }
  }
}

if (els.clearHistoryBtn) {
  els.clearHistoryBtn.addEventListener("click", () => {
    state.downloads = [];
    saveStoredDownloads();
    renderDownloadList();
  });
}

// -- navigation ---------------------------------------------------------

els.navMainBtn.addEventListener("click", () => switchTab("main"));
els.navSettingsBtn.addEventListener("click", () => {
  switchTab("settings");
  refreshBinaryInfo();
});

function switchTab(tab) {
  if (tab === "main") {
    els.navMainBtn.classList.add("is-active");
    els.navSettingsBtn.classList.remove("is-active");
    els.mainView.classList.remove("hidden");
    els.settingsView.classList.add("hidden");
  } else {
    els.navSettingsBtn.classList.add("is-active");
    els.navMainBtn.classList.remove("is-active");
    els.settingsView.classList.remove("hidden");
    els.mainView.classList.add("hidden");
  }
}

// -- theme management ----------------------------------------------------

els.themeBtns.forEach((btn) => {
  btn.addEventListener("click", () => {
    const theme = btn.dataset.theme;
    state.theme = theme;
    localStorage.setItem("yt_dlp_theme", theme);
    applyTheme(theme);
  });
});

function applyTheme(theme) {
  els.themeBtns.forEach((btn) => {
    btn.classList.toggle("is-active", btn.dataset.theme === theme);
  });

  let effectiveTheme = theme;
  if (theme === "system") {
    effectiveTheme = window.matchMedia("(prefers-color-scheme: light)").matches ? "light" : "dark";
  }
  document.body.setAttribute("data-theme", effectiveTheme);
}

// -- binary info and manual updater -------------------------------------

async function refreshBinaryInfo() {
  if (!window.go?.main?.App?.GetBinaryInfo) return;
  try {
    const info = await window.go.main.App.GetBinaryInfo();
    els.ytDlpVerLabel.textContent = info.ytDlpVersion || "Not downloaded";
    els.ffmpegVerLabel.textContent = info.ffmpegVersion || "Not downloaded";
    els.binDirLabel.textContent = shortenPath(info.binDir || "-");
    els.binDirLabel.title = info.binDir || "";
  } catch (err) {
    els.ytDlpVerLabel.textContent = "Error reading info";
  }
}

if (els.updateBinariesBtn) {
  els.updateBinariesBtn.addEventListener("click", async () => {
    els.updateBinariesBtn.disabled = true;
    els.updateBinariesBtn.textContent = "Updating…";
    try {
      await window.go.main.App.CheckAndUpdateBinaries();
      await refreshBinaryInfo();
    } catch (err) {
      addHistory(`Binary update failed: ${err}`, true);
    } finally {
      els.updateBinariesBtn.disabled = false;
      els.updateBinariesBtn.textContent = "Check & Update";
    }
  });
}

// -- updater status -----------------------------------------------------

if (window.runtime?.EventsOn) {
  window.runtime.EventsOn("updater:status", (status) => {
    els.updaterStatus.textContent = status;
  });

  window.runtime.EventsOn("updater:ready", () => {
    state.ytDlpReady = true;
    els.updaterStatus.textContent = "ready";
    updateDownloadButton();
    updateFooter();
    refreshBinaryInfo();
  });

  window.runtime.EventsOn("updater:error", (msg) => {
    els.updaterStatus.textContent = "update failed";
    addHistory(`Couldn't prepare yt-dlp: ${msg}`, true);
    if (els.footerStatusDot && els.footerStatusText) {
      els.footerStatusDot.className = "status-dot is-error";
      els.footerStatusText.textContent = "Engine error";
    }
  });

  window.runtime.EventsOn("updater:warning", (msg) => {
    // Non-fatal (e.g. ffmpeg unavailable) — app stays usable, just note it.
    refreshBinaryInfo();
    addHistory(`Warning: ${msg}`, true);
  });
}

// -- default folder -------------------------------------------------------

if (state.outputDir) {
  els.folderLabel.textContent = shortenPath(state.outputDir);
} else if (window.go?.main?.App?.DefaultDownloadFolder) {
  window.go.main.App.DefaultDownloadFolder().then((dir) => {
    if (!state.outputDir) {
      state.outputDir = dir;
      els.folderLabel.textContent = shortenPath(dir);
    }
  });
}

els.folderBtn.addEventListener("click", async () => {
  if (window.go?.main?.App?.PickDownloadFolder) {
    const dir = await window.go.main.App.PickDownloadFolder();
    if (dir) {
      state.outputDir = dir;
      localStorage.setItem("yt_dlp_folder", dir);
      els.folderLabel.textContent = shortenPath(dir);
    }
  }
});

if (els.urlInput) {
  els.urlInput.addEventListener("input", updateDownloadButton);
}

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

  state.currentUrl = url;
  state.downloading = true;
  updateDownloadButton();
  updateFooter();
  els.progressSection.classList.remove("hidden");
  setProgress(0, "", "");

  try {
    await window.go.main.App.StartDownload(url, state.format, state.quality, state.outputDir);
  } catch (err) {
    addHistory(`Failed to start: ${err}`, true);
    state.downloading = false;
    updateDownloadButton();
    updateFooter();
  }
});

els.cancelBtn.addEventListener("click", async () => {
  await window.go.main.App.CancelDownload();
  els.progressExtra.textContent = "Cancelling…";
});
if (window.runtime?.EventsOn) {
  window.runtime.EventsOn("download:progress", (p) => {
    if (p.status === "downloading") {
      setProgress(p.percent || 0, p.speed || "", p.eta ? `ETA ${p.eta}` : "");
    } else if (p.status === "postprocessing") {
      els.progressExtra.textContent = "Converting…";
    } else if (p.status === "done") {
      setProgress(100, "", "");
      const name = p.filename || p.filePath || state.currentUrl;
      addDownloadItem({
        name: name,
        path: p.filePath || (state.outputDir ? `${state.outputDir}/${name}` : name),
        url: state.currentUrl,
        time: new Date().toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" }),
      });
      els.urlInput.value = "";
      state.currentUrl = "";
      finishDownload();
    } else if (p.status === "cancelled") {
      addHistory("Cancelled", true);
      finishDownload();
    } else if (p.status === "error") {
      addHistory(`Download failed: ${p.line}`, true);
      finishDownload();
    }
  });
}
function finishDownload() {
  state.downloading = false;
  updateDownloadButton();
  updateFooter();
  setTimeout(() => els.progressSection.classList.add("hidden"), 1500);
}

function updateDownloadButton() {
  const hasUrl = els.urlInput && els.urlInput.value.trim().length > 0;
  if (!state.ytDlpReady) {
    els.downloadBtn.textContent = "Getting yt-dlp ready…";
    els.downloadBtn.disabled = true;
  } else if (state.downloading) {
    els.downloadBtn.textContent = "Downloading…";
    els.downloadBtn.disabled = true;
  } else {
    els.downloadBtn.textContent = "Download";
    els.downloadBtn.disabled = !hasUrl;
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

function loadStoredDownloads() {
  try {
    return JSON.parse(localStorage.getItem("yt_dlp_downloads") || "[]");
  } catch {
    return [];
  }
}

function saveStoredDownloads() {
  try {
    localStorage.setItem("yt_dlp_downloads", JSON.stringify(state.downloads.slice(0, 50)));
  } catch {}
}

function addDownloadItem(item) {
  state.downloads.unshift(item);
  saveStoredDownloads();
  renderDownloadList();
}

let fileStatusCache = {};

async function checkDownloadedFilesStatus() {
  if (!window.go?.main?.App?.CheckFilesExist || !state.downloads || state.downloads.length === 0) {
    return;
  }
  const paths = state.downloads.map((d) => d.path).filter(Boolean);
  if (paths.length === 0) return;
  try {
    const statusMap = await window.go.main.App.CheckFilesExist(paths);
    fileStatusCache = statusMap || {};
    updateMissingItemStyles();
  } catch (err) {
    console.error("Failed to check files status:", err);
  }
}

function updateMissingItemStyles() {
  if (!els.downloadList) return;
  const items = els.downloadList.querySelectorAll(".download-item");
  items.forEach((li) => {
    const path = li.dataset.path;
    if (!path || fileStatusCache[path] === undefined) return;
    const exists = fileStatusCache[path];
    const isMissing = !exists;
    li.classList.toggle("is-missing", isMissing);
    
    const nameEl = li.querySelector(".download-item__name");
    let tagEl = li.querySelector(".download-item__missing-tag");
    const openBtn = li.querySelector(".action-btn-open");
    if (isMissing) {
      if (!tagEl && nameEl) {
        tagEl = document.createElement("span");
        tagEl.className = "download-item__missing-tag";
        tagEl.textContent = "Moved / Deleted";
        nameEl.appendChild(tagEl);
      }
      if (openBtn) {
        openBtn.disabled = true;
        openBtn.title = "File has been moved or deleted";
      }
    } else {
      if (tagEl) tagEl.remove();
      if (openBtn) {
        openBtn.disabled = false;
        openBtn.title = "Play / Open file";
      }
    }
  });
}

function renderDownloadList() {
  updateFooter();
  if (!els.downloadList) return;
  els.downloadList.innerHTML = "";
  if (!state.downloads || state.downloads.length === 0) {
    if (els.clearHistoryBtn) els.clearHistoryBtn.classList.add("hidden");
    const empty = document.createElement("li");
    empty.className = "empty-state";
    empty.textContent = "No downloaded files yet";
    els.downloadList.appendChild(empty);
    return;
  }

  if (els.clearHistoryBtn) els.clearHistoryBtn.classList.remove("hidden");
  state.downloads.forEach((item) => {
    const li = document.createElement("li");
    li.className = "download-item";
    if (item.path) li.dataset.path = item.path;

    const exists = item.path ? fileStatusCache[item.path] : true;
    const isMissing = exists === false;
    if (isMissing) {
      li.classList.add("is-missing");
    }

    const info = document.createElement("div");
    info.className = "download-item__info";

    const name = document.createElement("span");
    name.className = "download-item__name";
    name.textContent = item.name || item.path || "Downloaded media";
    name.title = item.name || item.path || "";
    if (isMissing) {
      const tag = document.createElement("span");
      tag.className = "download-item__missing-tag";
      tag.textContent = "Moved / Deleted";
      name.appendChild(tag);
    }

    const meta = document.createElement("span");
    meta.className = "download-item__meta";
    meta.textContent = [item.time, shortenPath(item.path || "")].filter(Boolean).join(" · ");

    info.appendChild(name);
    info.appendChild(meta);

    const actions = document.createElement("div");
    actions.className = "download-item__actions";

    const openBtn = document.createElement("button");
    openBtn.className = "action-btn action-btn-open";
    openBtn.textContent = "Open";
    openBtn.title = isMissing ? "File has been moved or deleted" : "Play / Open file";
    if (isMissing) openBtn.disabled = true;
    openBtn.addEventListener("click", () => {
      if (item.path && window.go?.main?.App?.OpenFile) {
        window.go.main.App.OpenFile(item.path);
      }
    });

    const folderBtn = document.createElement("button");
    folderBtn.className = "action-btn action-btn-folder";
    folderBtn.textContent = "Folder";
    folderBtn.title = "Open containing folder";
    folderBtn.addEventListener("click", () => {
      if (item.path && window.go?.main?.App?.OpenFolder) {
        window.go.main.App.OpenFolder(item.path);
      }
    });

    actions.appendChild(openBtn);
    actions.appendChild(folderBtn);

    li.appendChild(info);
    li.appendChild(actions);
    els.downloadList.appendChild(li);
  });

  checkDownloadedFilesStatus();
}

function shortenPath(p) {
  const parts = p.split(/[\\/]/).filter(Boolean);
  return parts.length > 2 ? `…/${parts.slice(-2).join("/")}` : p;
}
