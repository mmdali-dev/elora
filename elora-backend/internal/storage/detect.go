package storage

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"os"

	_ "image/jpeg"
	_ "image/png"

	_ "golang.org/x/image/webp"
)

var ErrUnsupportedMedia = errors.New("unsupported media")

const maxImageDimension = 20000

type MediaInfo struct {
	MediaType string
	MIME      string
	Ext       string
}

func DetectImage(filePath string) (MediaInfo, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return MediaInfo{}, err
	}
	defer f.Close()

	cfg, format, err := image.DecodeConfig(f)
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 ||
		cfg.Width > maxImageDimension || cfg.Height > maxImageDimension {
		return MediaInfo{}, ErrUnsupportedMedia
	}
	switch format {
	case "jpeg":
		return MediaInfo{MediaType: "image", MIME: "image/jpeg", Ext: ".jpg"}, nil
	case "png":
		return MediaInfo{MediaType: "image", MIME: "image/png", Ext: ".png"}, nil
	case "webp":
		return MediaInfo{MediaType: "image", MIME: "image/webp", Ext: ".webp"}, nil
	default:
		return MediaInfo{}, ErrUnsupportedMedia
	}
}

func DetectVideo(filePath string) (MediaInfo, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return MediaInfo{}, err
	}
	defer f.Close()

	head := make([]byte, 64)
	n, err := f.Read(head)
	if err != nil && n == 0 {
		return MediaInfo{}, ErrUnsupportedMedia
	}
	head = head[:n]

	if len(head) >= 12 && string(head[4:8]) == "ftyp" {
		boxSize := binary.BigEndian.Uint32(head[:4])
		if boxSize >= 16 && boxSize <= 4096 {
			return MediaInfo{MediaType: "video", MIME: "video/mp4", Ext: ".mp4"}, nil
		}
	}
	if len(head) >= 4 && bytes.Equal(head[:4], []byte{0x1a, 0x45, 0xdf, 0xa3}) &&
		bytes.Contains(head, []byte("webm")) {
		return MediaInfo{MediaType: "video", MIME: "video/webm", Ext: ".webm"}, nil
	}
	return MediaInfo{}, ErrUnsupportedMedia
}
