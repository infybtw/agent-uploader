package store

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

var ErrNotFound = errors.New("file not found")

type FileRecord struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Size        int64     `json:"size"`
	ContentType string    `json:"contentType"`
	SHA256      string    `json:"sha256"`
	Note        string    `json:"note,omitempty"`
	Tags        []string  `json:"tags,omitempty"`
	CreatedAt   time.Time `json:"createdAt"`
}

type Store struct {
	mu       sync.RWMutex
	dataDir  string
	filesDir string
	metaPath string
	records  map[string]FileRecord
}

func New(dataDir string) (*Store, error) {
	filesDir := filepath.Join(dataDir, "files")
	if err := os.MkdirAll(filesDir, 0o755); err != nil {
		return nil, err
	}

	s := &Store{
		dataDir:  dataDir,
		filesDir: filesDir,
		metaPath: filepath.Join(dataDir, "metadata.json"),
		records:  make(map[string]FileRecord),
	}

	if err := s.load(); err != nil {
		return nil, err
	}

	return s, nil
}

func (s *Store) load() error {
	raw, err := os.ReadFile(s.metaPath)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if len(strings.TrimSpace(string(raw))) == 0 {
		return nil
	}

	var list []FileRecord
	if err := json.Unmarshal(raw, &list); err != nil {
		return err
	}

	for _, rec := range list {
		// Only keep entries whose file still exists on disk
		if _, err := os.Stat(s.FilePath(rec.ID)); err == nil {
			s.records[rec.ID] = rec
		}
	}
	return nil
}

func (s *Store) persistLocked() error {
	list := make([]FileRecord, 0, len(s.records))
	for _, rec := range s.records {
		list = append(list, rec)
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].CreatedAt.After(list[j].CreatedAt)
	})

	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}

	tmpPath := s.metaPath + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmpPath, s.metaPath)
}

func (s *Store) FilePath(id string) string {
	return filepath.Join(s.filesDir, filepath.Base(id))
}

func (s *Store) Save(filename, contentType, note string, tags []string, r io.Reader) (FileRecord, error) {
	id, err := randomID(6)
	if err != nil {
		return FileRecord{}, err
	}

	cleanName := sanitizeFilename(filename)
	dstPath := s.FilePath(id)

	f, err := os.OpenFile(dstPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return FileRecord{}, err
	}

	hasher := sha256.New()
	var sniffBuf [512]byte
	sniffed := 0

	// Read first 512 bytes for MIME sniffing if needed
	n, readErr := io.ReadFull(r, sniffBuf[:])
	if readErr != nil && !errors.Is(readErr, io.EOF) && !errors.Is(readErr, io.ErrUnexpectedEOF) {
		f.Close()
		os.Remove(dstPath)
		return FileRecord{}, readErr
	}
	sniffed = n

	mw := io.MultiWriter(f, hasher)
	var totalSize int64

	if sniffed > 0 {
		written, err := mw.Write(sniffBuf[:sniffed])
		totalSize += int64(written)
		if err != nil {
			f.Close()
			os.Remove(dstPath)
			return FileRecord{}, err
		}
	}

	if readErr == nil {
		copied, err := io.Copy(mw, r)
		totalSize += copied
		if err != nil {
			f.Close()
			os.Remove(dstPath)
			return FileRecord{}, err
		}
	}

	if err := f.Close(); err != nil {
		os.Remove(dstPath)
		return FileRecord{}, err
	}

	resolvedType := resolveContentType(cleanName, contentType, sniffBuf[:sniffed])

	rec := FileRecord{
		ID:          id,
		Name:        cleanName,
		Size:        totalSize,
		ContentType: resolvedType,
		SHA256:      hex.EncodeToString(hasher.Sum(nil)),
		Note:        strings.TrimSpace(note),
		Tags:        normalizeTags(tags),
		CreatedAt:   time.Now().UTC(),
	}

	s.mu.Lock()
	s.records[rec.ID] = rec
	err = s.persistLocked()
	s.mu.Unlock()
	if err != nil {
		os.Remove(dstPath)
		return FileRecord{}, err
	}

	return rec, nil
}

func (s *Store) List(query, tag string) []FileRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()

	q := strings.ToLower(strings.TrimSpace(query))
	t := strings.ToLower(strings.TrimSpace(tag))

	result := make([]FileRecord, 0, len(s.records))
	for _, rec := range s.records {
		if q != "" {
			haystack := strings.ToLower(rec.Name + " " + rec.Note + " " + strings.Join(rec.Tags, " "))
			if !strings.Contains(haystack, q) {
				continue
			}
		}
		if t != "" {
			matched := false
			for _, recTag := range rec.Tags {
				if strings.ToLower(recTag) == t {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
		}
		result = append(result, rec)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].CreatedAt.After(result[j].CreatedAt)
	})
	return result
}

func (s *Store) Get(id string) (FileRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	rec, ok := s.records[id]
	if !ok {
		return FileRecord{}, ErrNotFound
	}
	return rec, nil
}

func (s *Store) Delete(id string) error {
	s.mu.Lock()
	if _, ok := s.records[id]; !ok {
		s.mu.Unlock()
		return ErrNotFound
	}
	delete(s.records, id)
	err := s.persistLocked()
	s.mu.Unlock()
	if err != nil {
		return err
	}

	if removeErr := os.Remove(s.FilePath(id)); removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
		return removeErr
	}
	return nil
}

func randomID(numBytes int) (string, error) {
	b := make([]byte, numBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func sanitizeFilename(name string) string {
	name = strings.TrimSpace(name)
	name = strings.ReplaceAll(name, "\\", "/")
	name = filepath.Base(name)
	name = strings.Map(func(r rune) rune {
		if r < 32 || r == 127 {
			return -1
		}
		return r
	}, name)
	if name == "" || name == "." || name == "/" {
		return "unnamed-file"
	}
	return name
}

func normalizeTags(raw []string) []string {
	seen := make(map[string]struct{})
	out := make([]string, 0, len(raw))
	for _, entry := range raw {
		for _, part := range strings.Split(entry, ",") {
			tag := strings.TrimSpace(part)
			if tag == "" {
				continue
			}
			key := strings.ToLower(tag)
			if _, exists := seen[key]; exists {
				continue
			}
			seen[key] = struct{}{}
			out = append(out, tag)
		}
	}
	return out
}

func resolveContentType(filename, headerType string, sample []byte) string {
	// Prefer explicit extension mapping for common formats like pptx, md, pdf, etc.
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".pptx":
		return "application/vnd.openxmlformats-officedocument.presentationml.presentation"
	case ".ppt":
		return "application/vnd.ms-powerpoint"
	case ".docx":
		return "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	case ".xlsx":
		return "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	case ".md", ".markdown":
		return "text/markdown; charset=utf-8"
	case ".json":
		return "application/json; charset=utf-8"
	case ".csv":
		return "text/csv; charset=utf-8"
	case ".yaml", ".yml":
		return "text/yaml; charset=utf-8"
	}

	if ext != "" {
		if byExt := mime.TypeByExtension(ext); byExt != "" {
			return byExt
		}
	}

	headerType = strings.TrimSpace(headerType)
	if headerType != "" && headerType != "application/octet-stream" {
		return headerType
	}

	if len(sample) > 0 {
		return http.DetectContentType(sample)
	}
	return "application/octet-stream"
}
