package app

import (
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

// ErrNotLocalImage is returned for image sources that are not a relative
// path inside the project (remote URLs, data: URLs, empty sources).
var ErrNotLocalImage = errors.New("la imagen no es un archivo del proyecto")

// ErrNotImage is returned when the file extension is not a supported image.
var ErrNotImage = errors.New("solo se muestran imágenes png, jpg, gif, webp o svg")

// ErrImageTooLarge is returned when an image exceeds maxImageBytes.
var ErrImageTooLarge = errors.New("la imagen supera el tamaño máximo de 8 MB")

// maxImageBytes bounds how much of a single image is loaded.
const maxImageBytes = 8 << 20

var imageTypes = map[string]string{
	".png":  "image/png",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".gif":  "image/gif",
	".webp": "image/webp",
	".svg":  "image/svg+xml",
}

var uriScheme = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.-]*:`)

// ReadImage loads an image referenced from the markdown document docPath
// (project-relative) as a data: URL. src is resolved relative to the
// document, like a browser would; it must stay inside root, without links,
// and point to a supported image no larger than maxImageBytes. Nothing is
// written. The frontend shows the result in <img>, where an SVG cannot run
// scripts.
func ReadImage(root, docPath, src string) (string, error) {
	rel, err := imagePath(docPath, src)
	if err != nil {
		return "", err
	}
	mime, ok := imageTypes[strings.ToLower(path.Ext(rel))]
	if !ok {
		return "", fmt.Errorf("%s: %w", rel, ErrNotImage)
	}
	full, err := resolveFileInside(root, rel)
	if err != nil {
		return "", err
	}
	if throughExcludedDir(root, rel) {
		return "", fmt.Errorf("%s está en una carpeta que la app no lee: %w", rel, ErrPathOutsideProject)
	}
	if info, err := os.Lstat(full); err != nil || !info.Mode().IsRegular() {
		return "", fmt.Errorf("%s no es un archivo común", rel)
	}
	f, err := os.Open(full)
	if err != nil {
		return "", fmt.Errorf("no se pudo abrir %s: %w", rel, err)
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxImageBytes+1))
	if err != nil {
		return "", fmt.Errorf("no se pudo leer %s: %w", rel, err)
	}
	if len(data) > maxImageBytes {
		return "", fmt.Errorf("%s: %w", rel, ErrImageTooLarge)
	}
	return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data), nil
}

// imagePath turns src, as written in docPath, into a clean project-relative
// slash path, or explains why it cannot be one.
func imagePath(docPath, src string) (string, error) {
	if i := strings.IndexAny(src, "?#"); i >= 0 {
		src = src[:i]
	}
	if src == "" || strings.HasPrefix(src, "//") || strings.HasPrefix(src, `\\`) {
		return "", ErrNotLocalImage
	}
	if isAbsoluteLike(src) {
		return "", ErrPathOutsideProject
	}
	if uriScheme.MatchString(src) {
		return "", ErrNotLocalImage
	}
	decoded, err := url.PathUnescape(src)
	if err != nil {
		return "", ErrNotLocalImage
	}
	decoded = strings.ReplaceAll(decoded, `\`, "/")
	if isAbsoluteLike(decoded) {
		return "", ErrPathOutsideProject
	}
	doc := path.Clean(strings.ReplaceAll(docPath, `\`, "/"))
	if isAbsoluteLike(doc) || escapes(doc) {
		return "", ErrPathOutsideProject
	}
	rel := path.Clean(path.Join(path.Dir(doc), decoded))
	if escapes(rel) || hasExcludedSegment(rel) {
		return "", ErrPathOutsideProject
	}
	return rel, nil
}

// throughExcludedDir reports whether a folder on rel's way is .git,
// node_modules or vendor under any name the file system accepts for it
// (other case, trailing dot, Windows 8.3 alias). It compares file identity,
// not text.
func throughExcludedDir(root, rel string) bool {
	parts := strings.Split(rel, "/")
	cur := root
	for _, part := range parts[:len(parts)-1] {
		next := filepath.Join(cur, part)
		info, err := os.Lstat(next)
		if err != nil {
			return false
		}
		for name := range excludedDirs {
			if ex, err := os.Lstat(filepath.Join(cur, name)); err == nil && os.SameFile(info, ex) {
				return true
			}
		}
		cur = next
	}
	return false
}

func isAbsoluteLike(p string) bool {
	native := filepath.FromSlash(p)
	return strings.HasPrefix(p, "/") || strings.HasPrefix(p, `\`) || filepath.IsAbs(native) || filepath.VolumeName(native) != ""
}

func escapes(rel string) bool {
	return rel == ".." || strings.HasPrefix(rel, "../")
}
