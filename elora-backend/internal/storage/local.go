package storage

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	ErrTooLarge    = errors.New("file too large")
	ErrInvalidKey  = errors.New("invalid storage key")
	ErrNotFound    = errors.New("media not found")
	ErrInvalidKind = errors.New("invalid asset kind")
	ErrInvalidExt  = errors.New("invalid file extension")
)

var keyPattern = regexp.MustCompile(`^(brand|portfolio)/[0-9a-f-]{36}\.(jpg|jpeg|png|webp|mp4|webm)$`)

type Staged struct {
	Path string
	Size int64
}

type Local struct {
	root       string
	tmpDir     string
	publicBase string
}

func New(root, publicBase string) (*Local, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	tmp := filepath.Join(abs, ".tmp")
	for _, dir := range []string{abs, tmp, filepath.Join(abs, "brand"), filepath.Join(abs, "portfolio")} {
		if err := os.MkdirAll(dir, 0o750); err != nil {
			return nil, fmt.Errorf("create storage dir: %w", err)
		}
		if err := os.Chmod(dir, 0o750); err != nil {
			return nil, fmt.Errorf("secure storage dir: %w", err)
		}
	}
	if entries, err := os.ReadDir(tmp); err == nil {
		for _, entry := range entries {
			if !entry.IsDir() {
				_ = os.Remove(filepath.Join(tmp, entry.Name()))
			}
		}
	}
	return &Local{root: abs, tmpDir: tmp, publicBase: strings.TrimSuffix(publicBase, "/")}, nil
}

func (s *Local) Stage(r io.Reader, limit int64) (*Staged, error) {
	f, err := os.CreateTemp(s.tmpDir, "upload-*")
	if err != nil {
		return nil, fmt.Errorf("create temp upload: %w", err)
	}
	name := f.Name()
	n, err := io.Copy(f, io.LimitReader(r, limit+1))
	closeErr := f.Close()
	if err != nil {
		_ = os.Remove(name)
		return nil, fmt.Errorf("write temp upload: %w", err)
	}
	if closeErr != nil {
		_ = os.Remove(name)
		return nil, fmt.Errorf("close temp upload: %w", closeErr)
	}
	if n > limit {
		_ = os.Remove(name)
		return nil, ErrTooLarge
	}
	if n == 0 {
		_ = os.Remove(name)
		return nil, errors.New("empty upload")
	}
	return &Staged{Path: name, Size: n}, nil
}

func (s *Local) Commit(st *Staged, kind, ext string) (string, error) {
	if kind != "brand" && kind != "portfolio" {
		return "", ErrInvalidKind
	}
	ext = strings.ToLower(ext)
	switch ext {
	case ".jpg", ".jpeg", ".png", ".webp", ".mp4", ".webm":
	default:
		return "", ErrInvalidExt
	}
	name, err := newKeyID()
	if err != nil {
		return "", fmt.Errorf("generate storage key: %w", err)
	}
	name += ext
	dest := filepath.Join(s.root, kind, name)
	if err := os.Rename(st.Path, dest); err != nil {
		return "", fmt.Errorf("commit upload: %w", err)
	}
	if err := os.Chmod(dest, 0o640); err != nil {
		_ = os.Remove(dest)
		return "", fmt.Errorf("chmod upload: %w", err)
	}
	return kind + "/" + name, nil
}

func (s *Local) Discard(st *Staged) {
	if st != nil && st.Path != "" {
		_ = os.Remove(st.Path)
	}
}

func (s *Local) Delete(key string) error {
	full, err := s.Resolve(key)
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := os.Remove(full); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func (s *Local) Resolve(key string) (string, error) {
	if !keyPattern.MatchString(key) {
		return "", ErrInvalidKey
	}
	clean := path.Clean(key)
	if clean != key {
		return "", ErrInvalidKey
	}
	full := filepath.Join(s.root, filepath.FromSlash(clean))
	rel, err := filepath.Rel(s.root, full)
	if err != nil || strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) {
		return "", ErrInvalidKey
	}
	if _, err := os.Lstat(full); errors.Is(err, os.ErrNotExist) {
		return "", ErrNotFound
	}
	real, err := filepath.EvalSymlinks(full)
	if err != nil {
		return "", ErrInvalidKey
	}
	rel, err = filepath.Rel(s.root, real)
	if err != nil || strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) {
		return "", ErrInvalidKey
	}
	return real, nil
}

func (s *Local) URL(key string) string {
	if key == "" {
		return ""
	}
	return s.publicBase + "/" + key
}

func (s *Local) Root() string { return s.root }

// RemoveUnreferenced deletes generated media files that are not present in
// keep. It only touches files matching the generated key pattern.
func (s *Local) RemoveUnreferenced(keep map[string]bool) (int, error) {
	removed := 0
	for _, kind := range []string{"brand", "portfolio"} {
		dir := filepath.Join(s.root, kind)
		entries, err := os.ReadDir(dir)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return removed, err
		}
		for _, entry := range entries {
			if !entry.Type().IsRegular() {
				continue
			}
			key := kind + "/" + entry.Name()
			if !keyPattern.MatchString(key) || keep[key] {
				continue
			}
			if err := os.Remove(filepath.Join(dir, entry.Name())); err != nil && !errors.Is(err, os.ErrNotExist) {
				return removed, err
			}
			removed++
		}
	}
	return removed, nil
}

func newKeyID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}
