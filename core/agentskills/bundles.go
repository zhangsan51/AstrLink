// Package agentskills supplies the same portable skills to the desktop,
// the command-line launcher and the web console. Debug access is desktop-only.
package agentskills

import (
	"archive/zip"
	"bytes"
	"embed"
	"io/fs"
	"net/http"
)

//go:embed bundle
var Bundles embed.FS

const Placeholder = "redaction-placeholders"
const DownloadPath = "/console/v1/skills/" + Placeholder + ".zip"

// Download exposes only static, unconfigured skill content. It never reads a
// user's files, credentials or request history.
func Download(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", 405)
		return
	}
	var b bytes.Buffer
	zw := zip.NewWriter(&b)
	root, err := fs.Sub(Bundles, "bundle")
	if err == nil {
		err = fs.WalkDir(root, Placeholder, func(name string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			data, err := fs.ReadFile(root, name)
			if err != nil {
				return err
			}
			f, err := zw.Create(name)
			if err != nil {
				return err
			}
			_, err = f.Write(data)
			return err
		})
	}
	if zw.Close() != nil || err != nil {
		http.Error(w, "cannot package skill", 500)
		return
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", "attachment; filename="+Placeholder+".zip")
	w.Header().Set("Cache-Control", "no-store")
	if r.Method == http.MethodGet {
		_, _ = w.Write(b.Bytes())
	}
}
