package handler

import (
	"bytes"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"tolqyn/backend/internal/apperr"
	"tolqyn/backend/internal/web"
)

// Uploads configures where event posters are stored and the public address they are served
// from. Files live on this server (in Kazakhstan, next to the database).
type Uploads struct {
	Dir string
	// PublicURL is the API's own address, e.g. https://api.tolqynapp.kz. Empty: taken from
	// the request (local development).
	PublicURL string
}

const maxUploadSize = 5 << 20 // 5 MB

// imageTypes maps the sniffed content type of an accepted picture to its file extension.
var imageTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

var uploadName = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\.(jpg|png|webp)$`)

// uploadImage stores one picture sent as multipart field "file" and answers its URL.
func (h *Handler) uploadImage(w http.ResponseWriter, r *http.Request) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize+64<<10) // room for the multipart envelope
	file, _, err := r.FormFile("file")
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			return apperr.New(http.StatusRequestEntityTooLarge, "Файл больше 5 МБ")
		}
		return apperr.BadRequest("Пришлите картинку в поле file")
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, maxUploadSize+1))
	if err != nil {
		return apperr.BadRequest("Не удалось прочитать файл")
	}
	if len(data) > maxUploadSize {
		return apperr.New(http.StatusRequestEntityTooLarge, "Файл больше 5 МБ")
	}
	ext, ok := imageTypes[http.DetectContentType(data)]
	if !ok {
		return apperr.BadRequest("Поддерживаются картинки JPEG, PNG и WebP")
	}

	name := uuid.NewString() + ext
	if err := writeFileAtomic(filepath.Join(h.uploads.Dir, name), data); err != nil {
		return err
	}
	slog.Info("image uploaded", "name", name, "bytes", len(data), "by", principal(r).ID)
	web.OK(w, map[string]string{"url": h.publicURL(r) + "/uploads/" + name})
	return nil
}

func (h *Handler) publicURL(r *http.Request) string {
	if h.uploads.PublicURL != "" {
		return strings.TrimSuffix(h.uploads.PublicURL, "/")
	}
	scheme := "http"
	if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}

// serveUpload answers a stored picture. Names are random, so a file never changes: it may be
// cached for good.
func (h *Handler) serveUpload(w http.ResponseWriter, r *http.Request) {
	name := chi.URLParam(r, "name")
	if !uploadName.MatchString(name) {
		web.ErrorStatus(w, r, http.StatusNotFound, "Ресурс не найден")
		return
	}
	f, err := os.Open(filepath.Join(h.uploads.Dir, name))
	if err != nil {
		web.ErrorStatus(w, r, http.StatusNotFound, "Ресурс не найден")
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		web.ErrorStatus(w, r, http.StatusNotFound, "Ресурс не найден")
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	w.Header().Set("Content-Security-Policy", "default-src 'none'")
	http.ServeContent(w, r, name, info.ModTime(), f)
}

func writeFileAtomic(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".upload-*")
	if err != nil {
		return err
	}
	if _, err := io.Copy(tmp, bytes.NewReader(data)); err != nil {
		tmp.Close()
		os.Remove(tmp.Name())
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	if err := os.Chmod(tmp.Name(), 0o644); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	return os.Rename(tmp.Name(), path)
}
