// Puts PDF and EPUB files into a Kavita book library, as /book/<title>/<file>.
package main

import (
	_ "embed"
	"errors"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

const root = "/book"

//go:embed index.html
var indexHTML string

var index = template.Must(template.New("index").Parse(indexHTML))

type httpError struct {
	status  int
	message string
}

func (e *httpError) Error() string { return e.message }

func main() {
	// Folders and files are group-writable (775 / 664), like the books already in the library.
	syscall.Umask(0o002)

	http.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		titles, err := titles()
		if err != nil {
			fail(w, err)
			return
		}
		if err := index.Execute(w, titles); err != nil {
			log.Print(err)
		}
	})
	http.HandleFunc("POST /{$}", func(w http.ResponseWriter, r *http.Request) {
		if err := upload(r); err != nil {
			fail(w, err)
			return
		}
		w.WriteHeader(http.StatusCreated)
	})
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func fail(w http.ResponseWriter, err error) {
	var he *httpError
	if errors.As(err, &he) {
		http.Error(w, he.message, he.status)
		return
	}
	log.Print(err)
	http.Error(w, "サーバーでエラーが起きました", http.StatusInternalServerError)
}

func titles() ([]string, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, entry := range entries {
		if entry.IsDir() {
			names = append(names, entry.Name())
		}
	}
	return names, nil
}

// The form sends title first, then the files. A file goes to disk as it arrives, never held in memory.
func upload(r *http.Request) error {
	parts, err := r.MultipartReader()
	if err != nil {
		return &httpError{http.StatusBadRequest, "フォームの形式が違います"}
	}

	part, err := parts.NextPart()
	if err != nil || part.FormName() != "title" {
		return &httpError{http.StatusBadRequest, "タイトルがありません"}
	}
	raw, err := io.ReadAll(io.LimitReader(part, 1024))
	if err != nil {
		return err
	}
	title := strings.TrimSpace(string(raw))
	if title == "" || strings.HasPrefix(title, ".") || strings.ContainsAny(title, "/\x00") {
		return &httpError{http.StatusBadRequest, "タイトルに使えない文字があります"}
	}

	dir := filepath.Join(root, title)
	if err := os.Mkdir(dir, 0o777); err != nil && !errors.Is(err, fs.ErrExist) {
		return err
	}
	// Leave no folder behind that got no book (a folder with a book in it is not removed).
	defer os.Remove(dir)

	for {
		part, err := parts.NextPart()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		name := part.FileName() // the base name only, any path is already dropped
		if strings.HasPrefix(name, ".") {
			return &httpError{http.StatusBadRequest, "ファイル名が使えません"}
		}
		switch strings.ToLower(filepath.Ext(name)) {
		case ".pdf", ".epub":
		default:
			return &httpError{http.StatusBadRequest, "PDF か EPUB だけ置けます"}
		}
		if err := save(dir, name, part); err != nil {
			return err
		}
		log.Printf("uploaded %q", filepath.Join(title, name))
	}
}

// Writes to a temporary file without an extension, so Kavita never sees a half-written book,
// then names it. Link fails when the name is taken, so a book already there is never overwritten.
func save(dir, name string, body io.Reader) error {
	tmp, err := os.CreateTemp(dir, ".upload-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()

	if _, err := io.Copy(tmp, body); err != nil {
		return err
	}
	if err := tmp.Chmod(0o664); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Link(tmp.Name(), filepath.Join(dir, name)); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return &httpError{http.StatusConflict, fmt.Sprintf("%s はもうあります", name)}
		}
		return err
	}
	return nil
}
