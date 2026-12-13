package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
)

func main() {
	root := "D:/go_img"             // Папка с фотками
	brokenDir := "D:/go_img_broken" // Куда складывать битые файлы

	os.MkdirAll(brokenDir, 0755)

	var wg sync.WaitGroup
	var brokenCount int64
	var processedCount int64

	// Канал для имён файлов (буфер 1000, чтобы не блокировать)
	files := make(chan string, 1000)

	// Запускаем 16 воркеров (можно больше, но диск не любит)
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for path := range files {
				if err := copyIfBroken(path, brokenDir); err != nil {
					atomic.AddInt64(&brokenCount, 1)
				}
				atomic.AddInt64(&processedCount, 1)
				// Каждые 1000 файлов — отчёт
				if atomic.LoadInt64(&processedCount)%1000 == 0 {
					fmt.Printf("Обработано: %d, битых: %d\n", processedCount, brokenCount)
				}
			}
		}()
	}

	// Обход папок
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(path))
		if ext == ".jpg" || ext == ".jpeg" || ext == ".png" {
			files <- path
		}
		return nil
	})
	if err != nil {
		fmt.Print("Ошибка обхода файлов", err)
	}

	close(files)
	wg.Wait()

	fmt.Printf("\n✅ Готово! Обработано %d файлов, битых: %d\n", processedCount, brokenCount)
	fmt.Printf("Битые файлы скопированы в: %s\n", brokenDir)
}

func copyIfBroken(srcPath, destDir string) error {
	// Пытаемся открыть и декодировать изображение
	f, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer f.Close()

	// Просто читаем первые 10 байт, чтобы убедиться, что файл не пустой
	buf := make([]byte, 10)
	_, err = f.Read(buf)
	if err != nil {
		return err
	}

	// Проверка сигнатуры для разных форматов
	// JPEG: FF D8; PNG: 89 50 4E 47
	if (buf[0] == 0xFF && buf[1] == 0xD8) ||
		(buf[0] == 0x89 && buf[1] == 0x50 && buf[2] == 0x4E && buf[3] == 0x47) {
		// Файл похож на картинку, но не копируем
		return nil
	}

	// Файл битый — копируем(перемещаем)
	destPath := filepath.Join(destDir, filepath.Base(srcPath))
	//перемещаем
	if err := os.Rename(srcPath, destPath); err != nil {
		fmt.Printf("Ошибка перемещения %s: %v\n", srcPath, err)
	}
	//copyFile(srcPath, destPath)
	return fmt.Errorf("broken file: %s", srcPath)
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}
