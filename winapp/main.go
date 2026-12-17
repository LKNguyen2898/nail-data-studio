package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	_ "embed"
)

//go:embed index.html
var indexHTML []byte

const appName = "Nail Data Studio"

var (
	token   string
	mu      sync.Mutex
	allowed = map[string]bool{} // các file người dùng đã chọn mở
)

func main() {
	b := make([]byte, 16)
	rand.Read(b)
	token = hex.EncodeToString(b)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		fatal("Không khởi động được: " + err.Error())
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(indexHTML)
	})
	api(mux, "/api/open", apiOpen)
	api(mux, "/api/read", apiRead)
	api(mux, "/api/stat", apiStat)
	api(mux, "/api/write", apiWrite)
	api(mux, "/api/saveas", apiSaveAs)
	api(mux, "/api/pickdir", apiPickDir)
	api(mux, "/api/reveal", apiReveal)
	go http.Serve(ln, mux)

	url := fmt.Sprintf("http://%s/?t=%s", ln.Addr().String(), token)
	runUI(url)
}

func api(mux *http.ServeMux, path string, h func(w http.ResponseWriter, r *http.Request) (any, error)) {
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		// chỉ trang của chính ứng dụng (có token) mới gọi được API
		t := r.Header.Get("X-Token")
		if t == "" {
			t = r.URL.Query().Get("t")
		}
		if t != token {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		res, err := h(w, r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if res != nil {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(res)
		}
	})
}

type fileInfo struct {
	Cancel bool   `json:"cancel,omitempty"`
	Path   string `json:"path,omitempty"`
	Name   string `json:"name,omitempty"`
	Dir    string `json:"dir,omitempty"`
	Size   int64  `json:"size,omitempty"`
	Mtime  int64  `json:"mtime,omitempty"`
}

func info(p string) (fileInfo, error) {
	st, err := os.Stat(p)
	if err != nil {
		return fileInfo{}, err
	}
	return fileInfo{Path: p, Name: filepath.Base(p), Dir: filepath.Dir(p), Size: st.Size(), Mtime: st.ModTime().UnixMilli()}, nil
}

func apiOpen(w http.ResponseWriter, r *http.Request) (any, error) {
	title := "Chọn file Nail_Data.db"
	if r.URL.Query().Get("kind") == "src" {
		title = "Chọn file nguồn để gộp"
	}
	p, err := dialogOpen(title)
	if err != nil {
		if isCancel(err) {
			return fileInfo{Cancel: true}, nil
		}
		return nil, err
	}
	fi, err := info(p)
	if err != nil {
		return nil, err
	}
	mu.Lock()
	allowed[p] = true
	mu.Unlock()
	return fi, nil
}

func checkAllowed(p string) error {
	mu.Lock()
	defer mu.Unlock()
	if !allowed[p] {
		return errors.New("file chưa được chọn mở")
	}
	return nil
}

func apiRead(w http.ResponseWriter, r *http.Request) (any, error) {
	p := r.URL.Query().Get("path")
	if err := checkAllowed(p); err != nil {
		return nil, err
	}
	f, err := os.Open(p)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	st, _ := f.Stat()
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", fmt.Sprint(st.Size()))
	io.Copy(w, f)
	return nil, nil
}

func apiStat(w http.ResponseWriter, r *http.Request) (any, error) {
	p := r.URL.Query().Get("path")
	if err := checkAllowed(p); err != nil {
		return nil, err
	}
	return info(p)
}

func safeName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || strings.ContainsAny(name, `\/:*?"<>|`) || name == "." || name == ".." {
		return "", errors.New("tên file không hợp lệ: " + name)
	}
	return name, nil
}

// ghi an toàn: ghi ra file tạm rồi đổi tên
func writeFile(dst string, body io.Reader) (int64, error) {
	tmp := dst + ".tmp-nds"
	f, err := os.Create(tmp)
	if err != nil {
		return 0, err
	}
	n, err := io.Copy(f, body)
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(tmp)
		return 0, err
	}
	if err := os.Rename(tmp, dst); err != nil {
		os.Remove(tmp)
		return 0, err
	}
	return n, nil
}

func isProtected(dst string) bool {
	mu.Lock()
	defer mu.Unlock()
	for p := range allowed {
		if strings.EqualFold(filepath.Clean(p), filepath.Clean(dst)) {
			return true
		}
	}
	return false
}

func apiWrite(w http.ResponseWriter, r *http.Request) (any, error) {
	q := r.URL.Query()
	name, err := safeName(q.Get("name"))
	if err != nil {
		return nil, err
	}
	dir := q.Get("dir")
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		return nil, errors.New("thư mục không tồn tại: " + dir)
	}
	dst := filepath.Join(dir, name)
	if isProtected(dst) {
		return nil, errors.New("không ghi đè lên file gốc đang mở: " + dst)
	}
	if _, err := os.Stat(dst); err == nil && q.Get("overwrite") != "1" {
		return nil, errors.New("file đã tồn tại: " + dst)
	}
	if _, err := writeFile(dst, r.Body); err != nil {
		return nil, err
	}
	return info(dst)
}

func apiSaveAs(w http.ResponseWriter, r *http.Request) (any, error) {
	name := r.URL.Query().Get("name")
	dst, err := dialogSave("Lưu file", name)
	if err != nil {
		io.Copy(io.Discard, r.Body)
		if isCancel(err) {
			return fileInfo{Cancel: true}, nil
		}
		return nil, err
	}
	if isProtected(dst) {
		io.Copy(io.Discard, r.Body)
		return nil, errors.New("không ghi đè lên file gốc đang mở")
	}
	if _, err := writeFile(dst, r.Body); err != nil {
		return nil, err
	}
	return info(dst)
}

func apiPickDir(w http.ResponseWriter, r *http.Request) (any, error) {
	p, err := dialogDir("Chọn thư mục lưu file", r.URL.Query().Get("dir"))
	if err != nil {
		if isCancel(err) {
			return fileInfo{Cancel: true}, nil
		}
		return nil, err
	}
	return fileInfo{Dir: p, Path: p}, nil
}

func apiReveal(w http.ResponseWriter, r *http.Request) (any, error) {
	reveal(r.URL.Query().Get("path"))
	return map[string]bool{"ok": true}, nil
}

var _ = time.Now
