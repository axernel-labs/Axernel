package handlers

import (
	"mime"
	"net/http"
	"os"
	"path/filepath"
)

func (h *RunHandler) DownloadCheckpoint(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	checkpoint, err := h.service.GetCheckpoint(r.Context(), r.PathValue("runId"))
	if err != nil {
		writeCheckpointError(w, err)
		return
	}
	file, err := os.Open(checkpoint.Path)
	if err != nil {
		writeCheckpointError(w, err)
		return
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		writeCheckpointError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/gzip")
	w.Header().Set("Content-Disposition", mime.FormatMediaType(
		"attachment",
		map[string]string{"filename": filepath.Base(checkpoint.Path)},
	))
	http.ServeContent(w, r, info.Name(), info.ModTime(), file)
}
