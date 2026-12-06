package storage

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStageCommitResolveDelete(t *testing.T) {
	dir := t.TempDir()
	store, err := New(dir, "/media")
	if err != nil {
		t.Fatal(err)
	}
	staged, err := store.Stage(strings.NewReader("hello"), 10)
	if err != nil {
		t.Fatal(err)
	}
	key, err := store.Commit(staged, "brand", ".png")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(key, "brand/") || !strings.HasSuffix(key, ".png") {
		t.Fatalf("key = %q", key)
	}
	full, err := store.Resolve(key)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(full)
	if err != nil || string(data) != "hello" {
		t.Fatalf("read: %q %v", data, err)
	}
	if store.URL(key) != "/media/"+key {
		t.Fatalf("url = %q", store.URL(key))
	}
	if err := store.Delete(key); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(full); !os.IsNotExist(err) {
		t.Fatal("file not deleted")
	}
}

func TestStageTooLargeAndDiscard(t *testing.T) {
	store, err := New(t.TempDir(), "/media")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Stage(bytes.NewReader(make([]byte, 11)), 10); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("err = %v", err)
	}
	staged, err := store.Stage(strings.NewReader("ok"), 10)
	if err != nil {
		t.Fatal(err)
	}
	store.Discard(staged)
	if _, err := os.Stat(staged.Path); !os.IsNotExist(err) {
		t.Fatal("temp file not removed")
	}
}

func TestResolveRejectsTraversalAndBadKeys(t *testing.T) {
	store, err := New(t.TempDir(), "/media")
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{
		"", "../etc/passwd", "/abs.png", "brand/../../etc/passwd",
		"brand/not-a-uuid.png", "other/00000000-0000-0000-0000-000000000000.png",
		"brand/00000000-0000-0000-0000-000000000000.svg",
	} {
		if _, err := store.Resolve(key); err == nil {
			t.Fatalf("Resolve(%q) should fail", key)
		}
	}
}

func TestCommitRejectsBadKindAndExtension(t *testing.T) {
	store, err := New(t.TempDir(), "/media")
	if err != nil {
		t.Fatal(err)
	}
	staged, err := store.Stage(strings.NewReader("x"), 10)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Commit(staged, "other", ".png"); !errors.Is(err, ErrInvalidKind) {
		t.Fatalf("err = %v", err)
	}
	if _, err := store.Commit(staged, "brand", ".exe"); !errors.Is(err, ErrInvalidExt) {
		t.Fatalf("err = %v", err)
	}
	store.Discard(staged)
}

func TestNewCleansStaleTempFiles(t *testing.T) {
	dir := t.TempDir()
	store, err := New(dir, "/media")
	if err != nil {
		t.Fatal(err)
	}
	stale := filepath.Join(store.Root(), ".tmp", "stale-upload")
	if err := os.WriteFile(stale, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := New(dir, "/media"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Fatal("stale temp file not cleaned")
	}
}

func TestResolveRejectsSymlinkEscape(t *testing.T) {
	dir := t.TempDir()
	store, err := New(dir, "/media")
	if err != nil {
		t.Fatal(err)
	}
	key := "brand/00000000-0000-0000-0000-000000000000.png"
	link := filepath.Join(store.Root(), filepath.FromSlash(key))
	if err := os.Symlink("/etc/passwd", link); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Resolve(key); err == nil {
		t.Fatal("symlink escape accepted")
	}
}

func TestNewRejectsFileAsRoot(t *testing.T) {
	file := filepath.Join(t.TempDir(), "not-a-dir")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := New(file, "/media"); err == nil {
		t.Fatal("file accepted as storage root")
	}
}

func TestStageReadErrorCleansTempFile(t *testing.T) {
	store, err := New(t.TempDir(), "/media")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Stage(errorReader{}, 10); err == nil {
		t.Fatal("read error accepted")
	}
	entries, err := os.ReadDir(filepath.Join(store.Root(), ".tmp"))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("failed stage left %d temp files", len(entries))
	}
}

func TestStageEmptyFileRejected(t *testing.T) {
	store, err := New(t.TempDir(), "/media")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Stage(strings.NewReader(""), 10); err == nil {
		t.Fatal("empty upload accepted")
	}
}

func TestDeleteMissingFileIsNoop(t *testing.T) {
	store, err := New(t.TempDir(), "/media")
	if err != nil {
		t.Fatal(err)
	}
	key := "brand/00000000-0000-0000-0000-000000000000.png"
	if err := store.Delete(key); err != nil {
		t.Fatalf("delete missing file: %v", err)
	}
}

func TestRemoveUnreferencedKeepsKnownAndIgnoresForeignFiles(t *testing.T) {
	store, err := New(t.TempDir(), "/media")
	if err != nil {
		t.Fatal(err)
	}
	keepStaged, err := store.Stage(strings.NewReader("keep"), 10)
	if err != nil {
		t.Fatal(err)
	}
	keepKey, err := store.Commit(keepStaged, "brand", ".png")
	if err != nil {
		t.Fatal(err)
	}
	dropStaged, err := store.Stage(strings.NewReader("drop"), 10)
	if err != nil {
		t.Fatal(err)
	}
	dropKey, err := store.Commit(dropStaged, "portfolio", ".png")
	if err != nil {
		t.Fatal(err)
	}
	foreign := filepath.Join(store.Root(), "brand", "notes.txt")
	if err := os.WriteFile(foreign, []byte("keep me"), 0o600); err != nil {
		t.Fatal(err)
	}

	removed, err := store.RemoveUnreferenced(map[string]bool{keepKey: true})
	if err != nil {
		t.Fatal(err)
	}
	if removed != 1 {
		t.Fatalf("removed = %d, want 1", removed)
	}
	if _, err := store.Resolve(keepKey); err != nil {
		t.Fatalf("referenced file removed: %v", err)
	}
	if _, err := store.Resolve(dropKey); !errors.Is(err, ErrNotFound) {
		t.Fatalf("orphan file still present: %v", err)
	}
	if _, err := os.Stat(foreign); err != nil {
		t.Fatalf("foreign file removed: %v", err)
	}
}

type errorReader struct{}

func (errorReader) Read([]byte) (int, error) { return 0, io.ErrUnexpectedEOF }
