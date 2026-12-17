//go:build !windows

package main

import (
	"fmt"
	"os"
	"os/signal"
)

// Bản không phải Windows: chỉ dùng để test, in URL rồi chờ.
func runUI(url string) {
	fmt.Println("URL", url)
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt)
	<-c
}

func reveal(path string) {}
