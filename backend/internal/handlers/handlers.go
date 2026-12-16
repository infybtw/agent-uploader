package handlers

import (
	"bufio"
	"bytes"
	"crypto/subtle"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"agent-uploader/internal/config"
	"agent-uploader/internal/sse"
	"agent-uploader/internal/store"

	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	cfg    config.Config
	store  *store.Store
	broker *sse.Broker
}

type FileResponse struct {
	store.FileRecord
	DownloadURL string `json:"downloadUrl"`
	PreviewURL  string `json:"previewUrl"`
	UIURL       string `json:"uiUrl"`
}

func New(cfg config.Config, s *store.Store, broker *sse.Broker) *Handler {
	return &Handler{
		cfg:    cfg,
		store:  s,
		broker: broker,
	}
}

func (h *Handler) Register(app *fiber.App) {
	api := app.Group("/api")

	api.Get("/health", h.Health)
	api.Get("/config", h.Config)
	api.Get("/events", h.Events)

	api.Get("/files", h.ListFiles)
	api.Get("/files/:id", h.GetFile)
	api.Get("/files/:id/download", h.DownloadFile)
	api.Get("/files/:id/preview", h.PreviewFile)

	// Write endpoints (optionally protected by API_TOKEN)
	api.Post("/files", h.requireWriteAuth, h.UploadMultipart)
	api.Put("/upload/:filename", h.requireWriteAuth, h.UploadRaw)
	api.Delete("/files/:id", h.requireWriteAuth, h.DeleteFile)
}

func (h *Handler) requireWriteAuth(c *fiber.Ctx) error {
	if h.cfg.APIToken == "" {
		return c.Next()
	}

	token := strings.TrimSpace(c.Get("X-API-Key"))
	if token == "" {
		auth := strings.TrimSpace(c.Get("Authorization"))
		if strings.HasPrefix(strings.ToLower(auth), "bearer ") {
			token = strings.TrimSpace(auth[7:])
		}
	}

	if subtle.ConstantTimeCompare([]byte(token), []byte(h.cfg.APIToken)) != 1 {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized: valid X-API-Key or Bearer token required",
		})
	}
	return c.Next()
}

func (h *Handler) baseURL(c *fiber.Ctx) string {
	if h.cfg.PublicURL != "" {
		return h.cfg.PublicURL
	}
	return strings.TrimRight(c.BaseURL(), "/")
}

func (h *Handler) toResponse(c *fiber.Ctx, rec store.FileRecord) FileResponse {
	base := h.baseURL(c)
	return FileResponse{
		FileRecord:  rec,
		DownloadURL: fmt.Sprintf("%s/api/files/%s/download", base, rec.ID),
		PreviewURL:  fmt.Sprintf("%s/api/files/%s/preview", base, rec.ID),
		UIURL:       base + "/",
	}
}

func (h *Handler) Health(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"status": "ok",
		"time":   time.Now().UTC(),
	})
}

func (h *Handler) Config(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"publicUrl":    h.baseURL(c),
		"maxUploadMB":  h.cfg.MaxUploadMB,
		"authRequired": h.cfg.APIToken != "",
	})
}

func (h *Handler) ListFiles(c *fiber.Ctx) error {
	q := c.Query("q")
	tag := c.Query("tag")

	records := h.store.List(q, tag)
	items := make([]FileResponse, 0, len(records))
	var totalBytes int64
	tagSet := make(map[string]struct{})
	tags := make([]string, 0)

	for _, rec := range records {
		items = append(items, h.toResponse(c, rec))
		totalBytes += rec.Size
		for _, t := range rec.Tags {
			key := strings.ToLower(t)
			if _, ok := tagSet[key]; !ok {
				tagSet[key] = struct{}{}
				tags = append(tags, t)
			}
		}
	}

	return c.JSON(fiber.Map{
		"files":      items,
		"total":      len(items),
		"totalBytes": totalBytes,
		"tags":       tags,
	})
}

func (h *Handler) GetFile(c *fiber.Ctx) error {
	rec, err := h.store.Get(c.Params("id"))
	if errors.Is(err, store.ErrNotFound) {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "file not found"})
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(h.toResponse(c, rec))
}

func (h *Handler) UploadMultipart(c *fiber.Ctx) error {
	form, err := c.MultipartForm()
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "expected multipart/form-data with 'file' field",
		})
	}

	fileHeaders := form.File["file"]
	if len(fileHeaders) == 0 {
		fileHeaders = form.File["files"]
	}
	if len(fileHeaders) == 0 {
		// Fallback: take files from any multipart file field
		for _, headers := range form.File {
			fileHeaders = append(fileHeaders, headers...)
		}
	}
	if len(fileHeaders) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "no file uploaded",
		})
	}

	note := c.FormValue("note")
	if note == "" {
		note = c.FormValue("description")
	}
	tags := form.Value["tags"]
	if len(tags) == 0 {
		if single := c.FormValue("tag"); single != "" {
			tags = []string{single}
		}
	}

	uploaded := make([]FileResponse, 0, len(fileHeaders))
	for _, fh := range fileHeaders {
		src, err := fh.Open()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		ct := fh.Header.Get("Content-Type")
		rec, saveErr := h.store.Save(fh.Filename, ct, note, tags, src)
		src.Close()
		if saveErr != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": saveErr.Error()})
		}
		uploaded = append(uploaded, h.toResponse(c, rec))
	}

	h.broker.Publish("uploaded")

	if len(uploaded) == 1 {
		return c.Status(fiber.StatusCreated).JSON(fiber.Map{
			"file":  uploaded[0],
			"files": uploaded,
		})
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"files": uploaded,
	})
}

func (h *Handler) UploadRaw(c *fiber.Ctx) error {
	rawName, err := url.PathUnescape(c.Params("filename"))
	if err != nil || strings.TrimSpace(rawName) == "" {
		rawName = "upload.bin"
	}

	body := c.Body()
	if len(body) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "empty request body"})
	}

	note := c.Query("note")
	if note == "" {
		note = c.Query("description")
	}
	var tags []string
	if rawTags := c.Query("tags"); rawTags != "" {
		tags = []string{rawTags}
	}

	rec, err := h.store.Save(rawName, c.Get("Content-Type"), note, tags, bytes.NewReader(body))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	h.broker.Publish("uploaded")

	resp := h.toResponse(c, rec)
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"file":  resp,
		"files": []FileResponse{resp},
	})
}

func (h *Handler) DownloadFile(c *fiber.Ctx) error {
	rec, err := h.store.Get(c.Params("id"))
	if errors.Is(err, store.ErrNotFound) {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "file not found"})
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	c.Set("Content-Type", rec.ContentType)
	c.Set("Content-Disposition", buildContentDisposition("attachment", rec.Name))
	return c.SendFile(h.store.FilePath(rec.ID))
}

func (h *Handler) PreviewFile(c *fiber.Ctx) error {
	rec, err := h.store.Get(c.Params("id"))
	if errors.Is(err, store.ErrNotFound) {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "file not found"})
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	c.Set("Content-Type", rec.ContentType)
	c.Set("Content-Disposition", buildContentDisposition("inline", rec.Name))
	return c.SendFile(h.store.FilePath(rec.ID))
}

func (h *Handler) DeleteFile(c *fiber.Ctx) error {
	err := h.store.Delete(c.Params("id"))
	if errors.Is(err, store.ErrNotFound) {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "file not found"})
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	h.broker.Publish("deleted")
	return c.JSON(fiber.Map{"deleted": true})
}

func (h *Handler) Events(c *fiber.Ctx) error {
	c.Set("Content-Type", "text/event-stream")
	c.Set("Cache-Control", "no-cache")
	c.Set("Connection", "keep-alive")
	c.Set("X-Accel-Buffering", "no")

	ch := h.broker.Subscribe()

	c.Context().SetBodyStreamWriter(func(w *bufio.Writer) {
		defer h.broker.Unsubscribe(ch)

		// Initial handshake event
		fmt.Fprintf(w, "event: connected\ndata: ok\n\n")
		if err := w.Flush(); err != nil {
			return
		}

		ticker := time.NewTicker(25 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case evt, ok := <-ch:
				if !ok {
					return
				}
				if _, err := fmt.Fprintf(w, "event: files_changed\ndata: %s\n\n", evt); err != nil {
					return
				}
				if err := w.Flush(); err != nil {
					return
				}
			case <-ticker.C:
				if _, err := fmt.Fprintf(w, ": ping\n\n"); err != nil {
					return
				}
				if err := w.Flush(); err != nil {
					return
				}
			}
		}
	})

	return nil
}

func buildContentDisposition(disposition, filename string) string {
	escaped := url.PathEscape(filename)
	asciiFallback := strings.Map(func(r rune) rune {
		if r < 32 || r > 126 || r == '"' || r == '\\' {
			return '_'
		}
		return r
	}, filename)
	if asciiFallback == "" {
		asciiFallback = "file"
	}
	return fmt.Sprintf(`%s; filename="%s"; filename*=UTF-8''%s`, disposition, asciiFallback, escaped)
}
