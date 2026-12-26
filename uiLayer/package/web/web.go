package web

import (
	"embed"
	"io/fs"
	"mime"
	"path"
	"strings"
)

//go:embed all:dist
var files embed.FS

type File struct {
	Content     []byte
	ContentType string
	IsUnchanged bool
}

type Web interface {
	Open(requestPath string) (file File, ok bool)
}

type web struct {
	files fs.FS
}

func NewWeb() (Web, error) {
	dist, err := fs.Sub(files, "dist")
	if err != nil {
		return nil, err
	}
	return &web{files: dist}, nil
}

func (w *web) Open(requestPath string) (File, bool) {
	name := strings.TrimPrefix(path.Clean("/"+requestPath), "/")
	if path.Ext(name) == "" {
		name = "index.html"
	}
	content, err := fs.ReadFile(w.files, name)
	if err != nil {
		return File{}, false
	}
	contentType := mime.TypeByExtension(path.Ext(name))
	switch path.Ext(name) {
	case ".js":
		contentType = "text/javascript; charset=utf-8"
	case ".css":
		contentType = "text/css; charset=utf-8"
	case ".html":
		contentType = "text/html; charset=utf-8"
	case ".svg":
		contentType = "image/svg+xml"
	case ".woff2":
		contentType = "font/woff2"
	}
	return File{Content: content, ContentType: contentType, IsUnchanged: strings.HasPrefix(name, "assets/")}, true
}
