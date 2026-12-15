// Package media stores uploaded images.
//
// The rule that matters: the name a browser sends is never used as a path. It
// is kept as file_name metadata so the library can show what an editor
// uploaded, and the bytes are written under a name generated here. A filename
// of ../../.env is then just an unusual label rather than a write outside the
// media directory.
package media

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"

	"cms-backend/internal/apierr"
	"cms-backend/internal/config"
)

// allowed lists the types the marketing site renders. SVG is included
// deliberately (the existing artwork is SVG) and is served from the same
// origin as the dashboard, so uploads are restricted to signed-in users.
var allowed = map[string]string{
	"image/png":     ".png",
	"image/jpeg":    ".jpg",
	"image/webp":    ".webp",
	"image/gif":     ".gif",
	"image/svg+xml": ".svg",
	"image/avif":    ".avif",
}

type Stored struct {
	URL          string
	AbsolutePath string
	ByteSize     int64
	MimeType     string
}

type Storage struct{ cfg *config.Config }

// New creates a new Media storage handler with the given configuration.
func New(cfg *config.Config) *Storage { return &Storage{cfg: cfg} }

// Store saves an uploaded file to disk under a generated UUID name and returns metadata.
// Security: browser-provided filename is never used as path (only stored as metadata).
// Validates: file type against allowed MIME types (PNG, JPEG, WebP, GIF, SVG, AVIF).
// Verifies: file content matches declared type for raster formats (prevents script uploads).
// Checks: file size against configured limit (default 5MB).
// Creates: year/month subdirectories for organization; returns public URL and absolute path.
// Returns error if validation fails; file is not stored on error.
func (s *Storage) Store(fh *multipart.FileHeader) (*Stored, error) {
	mimeType := fh.Header.Get("Content-Type")
	ext, ok := allowed[mimeType]
	if !ok {
		shown := mimeType
		if shown == "" {
			shown = "of unknown type"
		}
		return nil, apierr.Validation(map[string]string{"file": "Unsupported file type."},
			"Upload a PNG, JPEG, WebP, GIF, AVIF or SVG. That file is "+shown+".")
	}
	if fh.Size <= 0 {
		return nil, apierr.Validation(map[string]string{"file": "That file is empty."}, "")
	}
	if fh.Size > s.cfg.MediaMaxBytes {
		return nil, apierr.Validation(map[string]string{
			"file": fmt.Sprintf("Too large. The limit is %dMB.", s.cfg.MediaMaxBytes/1024/1024),
		}, "")
	}

	src, err := fh.Open()
	if err != nil {
		return nil, err
	}
	defer src.Close()

	// The declared type is the browser's word. For the raster formats, check
	// the bytes agree so a script cannot be uploaded as image/png.
	head := make([]byte, 512)
	n, _ := io.ReadFull(src, head)
	head = head[:n]
	if sniffed := http.DetectContentType(head); mimeType != "image/svg+xml" && mimeType != "image/avif" && sniffed != mimeType {
		return nil, apierr.Validation(map[string]string{"file": "The file's contents do not match its type."}, "")
	}
	// SVG is XML that browsers will execute: an uploaded .svg opened directly
	// runs its scripts on this site's origin. AVIF is not recognised by Go's
	// sniffer, so its container header is checked by hand.
	switch mimeType {
	case "image/svg+xml":
		whole, err := io.ReadAll(io.LimitReader(src, s.cfg.MediaMaxBytes+1))
		if err != nil {
			return nil, err
		}
		if reason := unsafeSVG(whole); reason != "" {
			return nil, apierr.Validation(map[string]string{"file": "This SVG contains " + reason + ", which is not allowed."}, "")
		}
	case "image/avif":
		if len(head) < 12 || string(head[4:8]) != "ftyp" || !strings.Contains(string(head[8:min(len(head), 32)]), "avi") {
			return nil, apierr.Validation(map[string]string{"file": "The file's contents do not match its type."}, "")
		}
	}
	if _, err := src.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	folder := fmt.Sprintf("%04d/%02d", now.Year(), int(now.Month()))
	name := uuid.NewString() + ext

	dir := filepath.Join(s.cfg.MediaDir, filepath.FromSlash(folder))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	abs := filepath.Join(dir, name)

	dst, err := os.OpenFile(abs, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return nil, err
	}
	if _, err := io.Copy(dst, src); err != nil {
		dst.Close()
		os.Remove(abs)
		return nil, err
	}
	if err := dst.Close(); err != nil {
		os.Remove(abs)
		return nil, err
	}

	return &Stored{
		URL:          s.cfg.MediaPublicPath + "/" + folder + "/" + name,
		AbsolutePath: abs,
		ByteSize:     fh.Size,
		MimeType:     mimeType,
	}, nil
}

// Discard removes a file written moments ago when its database row could not
// be made. Failing the request over a leftover would report the wrong problem.
// Discard removes a file that was just written to disk.
// Called when storing the file was successful but its database row creation failed.
// Silently ignores removal errors (file may have already been deleted).
// Ensures failed transactions don't leave orphaned files.
func (s *Storage) Discard(path string) { _ = os.Remove(path) }

var (
	svgActive = regexp.MustCompile(`(?is)<\s*(script|foreignobject|iframe|object|embed|animate|set|handler)\b`)
	svgEvent  = regexp.MustCompile(`(?is)\son[a-z]+\s*=`)
	svgRef    = regexp.MustCompile(`(?is)\b(?:xlink:)?(?:href|src)\s*=\s*["']\s*([^"']*)["']`)
	svgImage  = regexp.MustCompile(`(?i)^data:image/(png|jpe?g|webp|gif);base64,`)
	svgJS     = regexp.MustCompile(`(?is)(javascript|vbscript)\s*:`)
)

// unsafeSVG names what makes an SVG executable or able to pull in remote
// content, or "" when it has none. It refuses rather than rewrites: a changed
// file is no longer the artwork the editor chose.
func unsafeSVG(b []byte) string {
	switch {
	case svgActive.Match(b):
		return "scripts or embedded content"
	case svgEvent.Match(b):
		return "event handlers"
	case svgJS.Match(b):
		return "script links"
	case externalRef(b):
		return "links to other resources"
	case !bytes.Contains(bytes.ToLower(b), []byte("<svg")):
		return "no SVG element"
	}
	return ""
}

// externalRef reports a reference that leaves the file. In-file references
// (#id, used by gradients and <use>) and embedded raster images are what real
// artwork contains; anything else - a URL, another data: type - is refused.
func externalRef(b []byte) bool {
	for _, m := range svgRef.FindAllSubmatch(b, -1) {
		v := strings.TrimSpace(string(m[1]))
		if v == "" || strings.HasPrefix(v, "#") || svgImage.MatchString(v) {
			continue
		}
		return true
	}
	return false
}
