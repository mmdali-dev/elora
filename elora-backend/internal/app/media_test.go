package app_test

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"

	"elora/internal/config"
)

func TestBrandImageLifecycle(t *testing.T) {
	e := newEnv(t, nil)
	token, _ := e.register("+989121234567")

	pngData := pngBytes(t, 8, 8, false)
	status, body := e.uploadPut("/api/v1/me/brand-image", token, []uploadPart{
		{Field: "file", Filename: "logo.png", Content: pngData, ContentType: "image/png"},
	})
	mustStatus(t, status, http.StatusOK, body)
	profile := dataMap(t, body)
	brand := profile["brand_image"].(map[string]any)
	if brand["mime_type"] != "image/png" || brand["media_type"] != "image" {
		t.Fatalf("unexpected brand media: %v", brand)
	}
	oldURL := brand["url"].(string)
	oldPath := e.resolveURL(t, oldURL)
	if _, err := os.Stat(oldPath); err != nil {
		t.Fatalf("brand file missing: %v", err)
	}

	jpegData := jpegBytes(t, 8, 8)
	status, body = e.uploadPut("/api/v1/me/brand-image", token, []uploadPart{
		{Field: "file", Filename: "logo.jpg", Content: jpegData, ContentType: "image/jpeg"},
	})
	mustStatus(t, status, http.StatusOK, body)
	brand = dataMap(t, body)["brand_image"].(map[string]any)
	if brand["mime_type"] != "image/jpeg" {
		t.Fatalf("replacement mime = %v", brand["mime_type"])
	}
	newURL := brand["url"].(string)
	if newURL == oldURL {
		t.Fatal("brand URL did not change")
	}
	newPath := e.resolveURL(t, newURL)
	if _, err := os.Stat(oldPath); !os.IsNotExist(err) {
		t.Fatalf("old brand file not removed: %v", err)
	}
	if _, err := os.Stat(newPath); err != nil {
		t.Fatalf("new brand file missing: %v", err)
	}

	status, body = e.do("DELETE", "/api/v1/me/brand-image", nil, "", token)
	mustStatus(t, status, http.StatusNoContent, body)
	if _, err := os.Stat(newPath); !os.IsNotExist(err) {
		t.Fatalf("brand file not removed on delete: %v", err)
	}
	status, body = e.do("DELETE", "/api/v1/me/brand-image", nil, "", token)
	mustStatus(t, status, http.StatusNotFound, body)
}

func TestPortfolioLifecycleAndOwnership(t *testing.T) {
	e := newEnv(t, nil)
	tokenA, profileA := e.createProfile("+989121234567", "Portfolio Studio")
	tokenB, _ := e.register("+989121234568")

	// The brand consumes an asset ID but not a portfolio ID. The first asset's
	// ID will match the SECOND portfolio row, reproducing the original ambiguity.
	status, body := e.uploadPut("/api/v1/me/brand-image", tokenA, []uploadPart{
		{Field: "file", Filename: "brand.png", Content: pngBytes(t, 4, 4, false), ContentType: "image/png"},
	})
	mustStatus(t, status, http.StatusOK, body)
	status, body = e.upload("/api/v1/me/portfolio", tokenA, []uploadPart{
		{Field: "file", Filename: "photo.png", Content: pngBytes(t, 4, 4, false), ContentType: "image/png"},
	}, nil)
	mustStatus(t, status, http.StatusCreated, body)
	first := dataMap(t, body)
	if first["media_type"] != "image" {
		t.Fatalf("unexpected media: %v", first)
	}
	firstPath := e.resolveURL(t, first["url"].(string))

	status, body = e.upload("/api/v1/me/portfolio", tokenA, []uploadPart{
		{Field: "file", Filename: "clip.mp4", Content: fakeMP4(2048), ContentType: "video/mp4"},
	}, nil)
	mustStatus(t, status, http.StatusCreated, body)
	second := dataMap(t, body)
	if second["media_type"] != "video" || second["mime_type"] != "video/mp4" {
		t.Fatalf("unexpected video: %v", second)
	}

	if first["id"] == first["portfolio_media_id"] || first["id"] != second["portfolio_media_id"] {
		t.Fatalf("fixture must have overlapping ID spaces: first=%v second=%v", first, second)
	}
	status, body = e.do("GET", "/api/v1/me/portfolio?page=2&limit=1", nil, "", tokenA)
	mustStatus(t, status, http.StatusOK, body)
	if len(listValue(t, body)) != 1 || metaMap(t, body)["total"].(float64) != 2 {
		t.Fatalf("own portfolio pagination failed: %s", body)
	}

	listed := listValue(t, body)[0].(map[string]any)
	if listed["portfolio_media_id"] != first["portfolio_media_id"] || listed["id"] != first["id"] {
		t.Fatalf("owner list/upload mismatch: %s", body)
	}
	status, body = e.do("GET", "/api/v1/profiles/"+itoa(profileA), nil, "", "")
	mustStatus(t, status, http.StatusOK, body)
	if dataMap(t, body)["portfolio_count"].(float64) != 2 {
		t.Fatalf("portfolio_count wrong: %s", body)
	}

	status, body = e.do("GET", "/api/v1/profiles/"+itoa(profileA)+"/portfolio?limit=1", nil, "", "")
	mustStatus(t, status, http.StatusOK, body)
	if len(listValue(t, body)) != 1 || metaMap(t, body)["total"].(float64) != 2 {
		t.Fatalf("public portfolio pagination failed: %s", body)
	}
	if _, ok := listValue(t, body)[0].(map[string]any)["portfolio_media_id"]; ok {
		t.Fatal("public portfolio unexpectedly included owner delete ID")
	}
	status, body = e.do("GET", "/api/v1/profiles/"+itoa(profileA)+"/portfolio?page=99&limit=1", nil, "", "")
	mustStatus(t, status, http.StatusOK, body)
	if len(listValue(t, body)) != 0 || metaMap(t, body)["has_previous"].(bool) != true {
		t.Fatalf("public portfolio out-of-range page failed: %s", body)
	}

	mediaID := uint(listed["portfolio_media_id"].(float64))
	status, body = e.do("DELETE", "/api/v1/me/portfolio/"+itoa(mediaID), nil, "", tokenB)
	mustStatus(t, status, http.StatusNotFound, body)
	if _, err := os.Stat(firstPath); err != nil {
		t.Fatalf("other user's delete removed file: %v", err)
	}

	status, body = e.do("DELETE", "/api/v1/me/portfolio/"+itoa(mediaID), nil, "", tokenA)
	mustStatus(t, status, http.StatusNoContent, body)
	if _, err := os.Stat(firstPath); !os.IsNotExist(err) {
		t.Fatalf("portfolio file not removed: %v", err)
	}
	if _, err := os.Stat(e.resolveURL(t, second["url"].(string))); err != nil {
		t.Fatalf("unselected file lost: %v", err)
	}
	status, body = e.do("GET", "/api/v1/me/portfolio", nil, "", tokenA)
	mustStatus(t, status, http.StatusOK, body)
	remaining := listValue(t, body)
	if len(remaining) != 1 || remaining[0].(map[string]any)["id"] != second["id"] {
		t.Fatalf("wrong portfolio item survived: %s", body)
	}
	status, body = e.do("DELETE", "/api/v1/me/portfolio/"+itoa(mediaID), nil, "", tokenA)
	mustStatus(t, status, http.StatusNotFound, body)
}

func TestUploadRejectsSpoofedAndUnsupportedContent(t *testing.T) {
	e := newEnv(t, nil)
	token, _ := e.register("+989121234567")

	cases := []struct {
		name        string
		content     []byte
		filename    string
		contentType string
	}{
		{"html-as-png", []byte("<html><script>alert(1)</script></html>"), "evil.png", "image/png"},
		{"svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`), "evil.svg", "image/svg+xml"},
		{"gif", gifBytes(t), "anim.gif", "image/gif"},
		{"executable", []byte{0x7f, 'E', 'L', 'F', 2, 1, 1, 0}, "evil.png", "image/png"},
	}
	for _, tc := range cases {
		status, body := e.uploadPut("/api/v1/me/brand-image", token, []uploadPart{
			{Field: "file", Filename: tc.filename, Content: tc.content, ContentType: tc.contentType},
		})
		mustStatus(t, status, http.StatusUnsupportedMediaType, body)
		if errorCode(t, body) != "UNSUPPORTED_MEDIA_TYPE" {
			t.Fatalf("%s: unexpected error: %s", tc.name, body)
		}
	}
	if files := e.storageFiles(t); files != 0 {
		t.Fatalf("rejected uploads left %d files", files)
	}

	// Brand images must be images, not videos.
	status, body := e.uploadPut("/api/v1/me/brand-image", token, []uploadPart{
		{Field: "file", Filename: "clip.mp4", Content: fakeMP4(1024), ContentType: "video/mp4"},
	})
	mustStatus(t, status, http.StatusUnsupportedMediaType, body)

	// Missing file field.
	status, body = e.upload("/api/v1/me/portfolio", token, []uploadPart{
		{Field: "other", Filename: "x.png", Content: pngBytes(t, 2, 2, false), ContentType: "image/png"},
	}, nil)
	mustStatus(t, status, http.StatusBadRequest, body)

	// Wrong content type.
	status, body = e.do("POST", "/api/v1/me/portfolio", []byte("{}"), "application/json", token)
	mustStatus(t, status, http.StatusUnsupportedMediaType, body)

	// WebM is accepted for portfolio.
	status, body = e.upload("/api/v1/me/portfolio", token, []uploadPart{
		{Field: "file", Filename: "clip.webm", Content: fakeWebM(1024), ContentType: "video/webm"},
	}, nil)
	mustStatus(t, status, http.StatusCreated, body)
	if dataMap(t, body)["mime_type"] != "video/webm" {
		t.Fatalf("webm mime: %s", body)
	}
}

func TestUploadSizeLimits(t *testing.T) {
	e := newEnv(t, func(c *config.Config) {
		c.MaxImageBytes = 1024
		c.MaxVideoBytes = 1024
		c.MaxRequestBytes = 3 << 20
	})
	token, _ := e.register("+989121234567")

	bigPNG := pngBytes(t, 120, 120, true)
	if len(bigPNG) <= 1024 {
		t.Fatalf("test image too small: %d", len(bigPNG))
	}
	status, body := e.uploadPut("/api/v1/me/brand-image", token, []uploadPart{
		{Field: "file", Filename: "big.png", Content: bigPNG, ContentType: "image/png"},
	})
	mustStatus(t, status, http.StatusRequestEntityTooLarge, body)
	if errorCode(t, body) != "PAYLOAD_TOO_LARGE" {
		t.Fatalf("unexpected error: %s", body)
	}

	status, body = e.upload("/api/v1/me/portfolio", token, []uploadPart{
		{Field: "file", Filename: "big.mp4", Content: fakeMP4(2048), ContentType: "video/mp4"},
	}, nil)
	mustStatus(t, status, http.StatusRequestEntityTooLarge, body)

	if files := e.storageFiles(t); files != 0 {
		t.Fatalf("oversized uploads left %d files", files)
	}
}

func TestUploadCleanupWhenDatabaseFails(t *testing.T) {
	e := newEnv(t, nil)
	token, account := e.register("+989121234567")
	profileID := uint(account["profile"].(map[string]any)["id"].(float64))

	if err := e.db.Exec("DELETE FROM business_profiles WHERE id = ?", profileID).Error; err != nil {
		t.Fatalf("delete profile: %v", err)
	}

	status, body := e.uploadPut("/api/v1/me/brand-image", token, []uploadPart{
		{Field: "file", Filename: "logo.png", Content: pngBytes(t, 4, 4, false), ContentType: "image/png"},
	})
	mustStatus(t, status, http.StatusNotFound, body)
	if files := e.storageFiles(t); files != 0 {
		t.Fatalf("failed DB operation left %d files", files)
	}

	status, body = e.upload("/api/v1/me/portfolio", token, []uploadPart{
		{Field: "file", Filename: "photo.png", Content: pngBytes(t, 4, 4, false), ContentType: "image/png"},
	}, nil)
	mustStatus(t, status, http.StatusNotFound, body)
	if files := e.storageFiles(t); files != 0 {
		t.Fatalf("failed portfolio DB operation left %d files", files)
	}
}

func TestMediaServingAndTraversal(t *testing.T) {
	e := newEnv(t, nil)
	token, _ := e.register("+989121234567")
	status, body := e.uploadPut("/api/v1/me/brand-image", token, []uploadPart{
		{Field: "file", Filename: "logo.png", Content: pngBytes(t, 4, 4, false), ContentType: "image/png"},
	})
	mustStatus(t, status, http.StatusOK, body)
	url := dataMap(t, body)["brand_image"].(map[string]any)["url"].(string)

	status, body, headers := e.doHeaders("GET", url, nil, "", "")
	mustStatus(t, status, http.StatusOK, body)
	if !bytes.HasPrefix(body, []byte{0x89, 'P', 'N', 'G'}) {
		t.Fatalf("unexpected served bytes: %x", body[:min(8, len(body))])
	}
	if headers.Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("missing nosniff: %v", headers)
	}
	if !strings.Contains(headers.Get("Cache-Control"), "immutable") {
		t.Fatalf("unexpected cache-control: %q", headers.Get("Cache-Control"))
	}
	if !strings.Contains(headers.Get("Content-Type"), "image/png") {
		t.Fatalf("unexpected content type: %q", headers.Get("Content-Type"))
	}
	req := httptest.NewRequest("GET", url, nil)
	req.Header.Set("Range", "bytes=0-3")
	resp, err := e.app.Test(req, fiber.TestConfig{Timeout: 30 * time.Second, FailOnTimeout: true})
	if err != nil {
		t.Fatalf("range request: %v", err)
	}
	defer resp.Body.Close()
	partial, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read range response: %v", err)
	}
	if resp.StatusCode != http.StatusPartialContent {
		t.Fatalf("range status = %d, want 206", resp.StatusCode)
	}
	if got, want := resp.Header.Get("Content-Range"), fmt.Sprintf("bytes 0-3/%d", len(body)); got != want {
		t.Fatalf("content-range = %q, want %q", got, want)
	}
	if !bytes.Equal(partial, body[:4]) {
		t.Fatalf("unexpected range bytes: %x", partial)
	}

	for _, path := range []string{
		"/media/../etc/passwd",
		"/media/brand/../../etc/passwd",
		"/media/brand/..%2f..%2fetc%2fpasswd",
		"/media/",
		"/media/brand/not-a-key.png",
	} {
		status, _ = e.do("GET", path, nil, "", "")
		if status != http.StatusNotFound {
			t.Fatalf("%s status = %d, want 404", path, status)
		}
	}
}

func TestWebPUpload(t *testing.T) {
	const sample = "UklGRrIBAABXRUJQVlA4TKUBAAAvSsAYAA8w//M///MfeJAkbXvaSG7m8Q3GfYSBJekwQztm/IcZlgwnmWImn2BK7aFmBtnVir6q//8VOkFE/xm4baTIu8c48ArEo6+B3zFKYln3pqClSCKX0begFTAXFOLXHSyF8cCNcZEG4OywuA4KVVfJCiArU7GAgJI8+lJP/OKMT/fBAjevg1cYB7YVkFuWga2lyPi5I0HFy5YTpWIHg0RZpkniRVW9odHAKOwosWuOGdxIyn2OvaCDvhg/we6TwadPBPbqBV58MsLmMJ8yZnOWk8SRz4N+QoyPL+MnamzMvcE1rHNEr91F9GKZPVUcS9w7PhhH36suB9qPeYb/oLk6cuTiJ0wOK3m5h1cKjW6EVZCYMK7dxcKCBdgP9HkKr9gkAO2P8GKZGWVdIAatQa+1IDpt6qyorVwdy01xdW8Jkfk6xjEXmVQQ+HQdFr6OKhIN34dXWq0+0qr6EJSCeeVLH9+gvGTLyqM65PQ44ihzlTXxQKjKbAvshXgir7Lil9w4L2bvMycmjQcqXaMCO6BlY28i+FOLzbfI1vEqxAhotocAAA=="
	data, err := base64.StdEncoding.DecodeString(sample)
	if err != nil {
		t.Fatal(err)
	}
	e := newEnv(t, nil)
	token, _ := e.register("+989121234567")
	status, body := e.uploadPut("/api/v1/me/brand-image", token, []uploadPart{
		{Field: "file", Filename: "logo.webp", Content: data, ContentType: "image/webp"},
	})
	mustStatus(t, status, http.StatusOK, body)
	brand := dataMap(t, body)["brand_image"].(map[string]any)
	if brand["mime_type"] != "image/webp" {
		t.Fatalf("mime = %v", brand["mime_type"])
	}
}

func TestCustomMediaBasePath(t *testing.T) {
	e := newEnv(t, func(c *config.Config) {
		c.MediaBasePath = "/assets"
	})
	token, _ := e.register("+989121234567")
	status, body := e.uploadPut("/api/v1/me/brand-image", token, []uploadPart{
		{Field: "file", Filename: "logo.png", Content: pngBytes(t, 4, 4, false), ContentType: "image/png"},
	})
	mustStatus(t, status, http.StatusOK, body)
	url := dataMap(t, body)["brand_image"].(map[string]any)["url"].(string)
	if !strings.HasPrefix(url, "/assets/") {
		t.Fatalf("url = %q", url)
	}
	status, body = e.do("GET", url, nil, "", "")
	mustStatus(t, status, http.StatusOK, body)
}

func (e *testEnv) resolveURL(t *testing.T, u string) string {
	t.Helper()
	key := strings.TrimPrefix(u, e.cfg.MediaBasePath+"/")
	full, err := e.store.Resolve(key)
	if err != nil {
		t.Fatalf("resolve %q: %v", u, err)
	}
	return full
}

func (e *testEnv) storageFiles(t *testing.T) int {
	t.Helper()
	count := 0
	err := filepath.Walk(e.cfg.StorageDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			if info.Name() == ".tmp" {
				return filepath.SkipDir
			}
			return nil
		}
		count++
		return nil
	})
	if err != nil {
		t.Fatalf("walk storage: %v", err)
	}
	return count
}

func pngBytes(t testing.TB, w, h int, noise bool) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	rng := rand.New(rand.NewSource(42))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if noise {
				img.Set(x, y, color.RGBA{uint8(rng.Intn(256)), uint8(rng.Intn(256)), uint8(rng.Intn(256)), 255})
			} else {
				img.Set(x, y, color.RGBA{10, 20, 30, 255})
			}
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}

func jpegBytes(t testing.TB, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{200, 100, 50, 255})
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 80}); err != nil {
		t.Fatalf("encode jpeg: %v", err)
	}
	return buf.Bytes()
}

func gifBytes(t testing.TB) []byte {
	t.Helper()
	img := image.NewPaletted(image.Rect(0, 0, 2, 2), color.Palette{color.Black, color.White})
	var buf bytes.Buffer
	if err := gif.Encode(&buf, img, nil); err != nil {
		t.Fatalf("encode gif: %v", err)
	}
	return buf.Bytes()
}

func fakeMP4(size int) []byte {
	head := []byte{0, 0, 0, 0x18, 'f', 't', 'y', 'p', 'i', 's', 'o', 'm', 0, 0, 2, 0, 'i', 's', 'o', 'm', 'i', 's', 'o', '2', 'a', 'v', 'c', '1'}
	if size < len(head) {
		size = len(head)
	}
	return append(head, bytes.Repeat([]byte{0}, size-len(head))...)
}

func fakeWebM(size int) []byte {
	head := []byte{0x1a, 0x45, 0xdf, 0xa3, 0x9f, 0x42, 0x86, 0x81, 0x01, 0x42, 0x82, 0x84, 'w', 'e', 'b', 'm'}
	if size < len(head) {
		size = len(head)
	}
	return append(head, bytes.Repeat([]byte{0}, size-len(head))...)
}
