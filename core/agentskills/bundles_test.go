package agentskills

import (
	"archive/zip"
	"bytes"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestPortableArchive(t *testing.T) {
	w := httptest.NewRecorder()
	Download(w, httptest.NewRequest("GET", DownloadPath, nil))
	zipFile, err := zip.NewReader(bytes.NewReader(w.Body.Bytes()), int64(w.Body.Len()))
	if err != nil {
		t.Fatal(err)
	}
	if len(zipFile.File) != 3 {
		t.Fatal("unexpected skill archive")
	}
	for _, name := range []string{"SKILL.md", "manifest.json", "references/shapes.md"} {
		file, err := zipFile.Open(Placeholder + "/" + name)
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(file)
		file.Close()
		expected, e := os.ReadFile(filepath.Join("..", "..", "agent-bundle", Placeholder, name))
		if err != nil || e != nil || !bytes.Equal(data, expected) {
			t.Fatalf("mismatch for %s", name)
		}
	}
}
