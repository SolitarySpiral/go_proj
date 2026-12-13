package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
)

func main() {
	root := "D:/ghd/Фотки/SORTED" //"D:/go_img"
	brokenDir := "D:/go_img_broken"

	os.MkdirAll(brokenDir, 0755)

	var wg sync.WaitGroup
	var brokenCount int64
	var processedCount int64

	files := make(chan string, 1000)

	for range 16 {
		wg.Go(func() {
			for path := range files {
				if isBroken(path) {
					dest := filepath.Join(brokenDir, filepath.Base(path))
					os.Rename(path, dest) // Перемещаем битый файл
					atomic.AddInt64(&brokenCount, 1)
				}
				atomic.AddInt64(&processedCount, 1)
				if atomic.LoadInt64(&processedCount)%1000 == 0 {
					fmt.Printf("Обработано: %d, битых: %d\n", processedCount, brokenCount)
				}
			}
		})
	}

	filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(path))
		if ext == ".jpg" || ext == ".jpeg" || ext == ".png" {
			files <- path
		}
		return nil
	})

	close(files)
	wg.Wait()
	fmt.Printf("\n✅ Готово! Обработано %d, битых перемещено: %d\n", processedCount, brokenCount)
}

func isBroken(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()

	buf := make([]byte, 12)
	n, _ := f.Read(buf)
	if n < 12 {
		return true // слишком маленький файл — скорее всего битый
	}

	// JPEG: FF D8
	if buf[0] == 0xFF && buf[1] == 0xD8 {
		return false
	}
	// PNG: 89 50 4E 47
	if buf[0] == 0x89 && buf[1] == 0x50 && buf[2] == 0x4E && buf[3] == 0x47 {
		return false
	}
	// Если не похоже на изображение — битый
	return true
}
