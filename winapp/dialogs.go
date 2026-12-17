package main

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/ncruces/zenity"
)

// NDS_STUB_DIR: chỉ dùng khi test tự động (không có hộp thoại)
func stub() string { return os.Getenv("NDS_STUB_DIR") }

func isCancel(err error) bool { return errors.Is(err, zenity.ErrCanceled) }

func dialogOpen(title string) (string, error) {
	if s := stub(); s != "" {
		if f := os.Getenv("NDS_STUB_OPEN"); f != "" {
			os.Unsetenv("NDS_STUB_OPEN")
			return f, nil
		}
		return os.Getenv("NDS_STUB_OPEN2"), nil
	}
	return zenity.SelectFile(zenity.Title(title),
		zenity.FileFilters{{Name: "SQLite database", Patterns: []string{"*.db", "*.sqlite", "*.sqlite3"}, CaseFold: true}, {Name: "Tất cả", Patterns: []string{"*"}}})
}

func dialogSave(title, name string) (string, error) {
	if s := stub(); s != "" {
		return filepath.Join(s, name), nil
	}
	return zenity.SelectFileSave(zenity.Title(title), zenity.Filename(name), zenity.ConfirmOverwrite())
}

func dialogDir(title, start string) (string, error) {
	if s := stub(); s != "" {
		return s, nil
	}
	opts := []zenity.Option{zenity.Title(title), zenity.Directory()}
	if start != "" {
		opts = append(opts, zenity.Filename(start+string(os.PathSeparator)))
	}
	return zenity.SelectFile(opts...)
}

func fatal(msg string) {
	if stub() == "" {
		zenity.Error(msg, zenity.Title(appName))
	}
	println(msg)
	os.Exit(1)
}
