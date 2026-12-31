// Package web serves the built frontend.
package web

import (
	"io/fs"
	"net/http"
	"path"
)

// NewHandler serves the files in dir. Directories are never listed: a directory
// without an index.html is answered with 404, like any unknown path.
func NewHandler(dir string) http.Handler {
	return http.FileServer(unlistedDir{http.Dir(dir)})
}

type unlistedDir struct {
	files http.FileSystem
}

func (d unlistedDir) Open(name string) (http.File, error) {
	file, err := d.files.Open(name)
	if err != nil {
		return nil, err
	}
	info, err := file.Stat()
	if err != nil {
		file.Close()
		return nil, err
	}
	if info.IsDir() && !d.hasIndex(name) {
		file.Close()
		return nil, fs.ErrNotExist
	}
	return file, nil
}

func (d unlistedDir) hasIndex(name string) bool {
	index, err := d.files.Open(path.Join(name, "index.html"))
	if err != nil {
		return false
	}
	index.Close()
	return true
}
