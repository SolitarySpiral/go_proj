package downloader

import (
	"context"
	"fmt"
	"image"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"go_proj/services/vk/conf"
	"go_proj/services/vk/utils"

	"golang.org/x/time/rate"
)

// Глобальный лимитер на сами скачивания: 1 запрос в 2 секунды
var downloadLimiter = rate.NewLimiter(rate.Every(100*time.Millisecond), 1)

type PhotoTask struct {
	URL        string
	AlbumTitle string
	Filename   string
	ItemType   string
	Client     *http.Client
}

// прогресс
type DownloadStats struct {
	Created   int64 // всего создано задач
	Completed int64 // обработано (успешно или пропущено)
	Active    int64 // активных горутин
	Failed    int64 //ошибочные
	mu        sync.Mutex
}

func (s *DownloadStats) AddCreated() {
	atomic.AddInt64(&s.Created, 1)
}

func (s *DownloadStats) AddCompleted() {
	atomic.AddInt64(&s.Completed, 1)
	atomic.AddInt64(&s.Active, -1)
}
func (s *DownloadStats) AddFailed() {
	atomic.AddInt64(&s.Failed, 1)
	atomic.AddInt64(&s.Active, -1)
}

func (s *DownloadStats) AddActive() {
	atomic.AddInt64(&s.Active, 1)
}

func StartDownloaders(photoTasks <-chan PhotoTask, videoTasks <-chan PhotoTask, stats *DownloadStats) {
	var wg sync.WaitGroup

	// Воркеры для фото
	for range conf.PhotoWorkers {
		wg.Go(func() {
			for task := range photoTasks {
				stats.AddActive()

				var filepathStr string
				if task.AlbumTitle == "" {
					filepathStr = filepath.Join(conf.DownloadDir, task.Filename)
				} else {
					filepathStr = filepath.Join(conf.DownloadDir, task.AlbumTitle, task.Filename)
				}
				os.MkdirAll(filepath.Dir(filepathStr), 0755)
				success, err := DownloadPhoto(task.URL, filepathStr)
				if !success || err != nil {
					fmt.Printf("\nФото не загружено(%s) Ошибка:%v", task.Filename, err)
					stats.AddFailed()
				} else {
					stats.AddCompleted()
				}
			}
		})
	}

	// Воркеры для видео (2 штуки)
	for range conf.VideoWorkers {
		wg.Go(func() {
			for task := range videoTasks {
				stats.AddActive()
				var filepathStr string
				if task.AlbumTitle == "" {
					filepathStr = filepath.Join(conf.DownloadDir, task.Filename)
				} else {
					filepathStr = filepath.Join(conf.DownloadDir, task.AlbumTitle, task.Filename)
				}
				os.MkdirAll(filepath.Dir(filepathStr), 0755)
				success, err := DownloadVKVideo(task.URL, filepathStr)
				if !success || err != nil {
					fmt.Printf("\nВидео не загружено(%s) Ошибка: %v", task.Filename, err)
					stats.AddFailed()
				} else {
					stats.AddCompleted()
				}

			}
		})
	}

	wg.Wait()
}

func DownloadPhoto(url string, filepath string) (bool, error) {
	// 1. Если файл уже есть — проверяем, что он не битый
	if utils.FileExists(filepath) {
		return true, nil
		// err := isImageValid(filepath)
		// if err != nil {
		// 	// Файл битый — удаляем и скачиваем заново
		// 	os.Remove(filepath)
		// } else {
		// 	return true, nil
		// }
	}

	// Ждём разрешения от глобального лимитера ПЕРЕД каждым скачиванием
	if err := downloadLimiter.Wait(context.Background()); err != nil {
		return false, fmt.Errorf("limiter error: %v", err)
	}

	// 2. Скачиваем с тремя повторными попытками
	var resp *http.Response
	var err error
	for attempt := 0; attempt < 3; attempt++ {
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return false, err
		}

		// Добавляем заголовки, чтобы CDN видел "браузер"
		req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/153.0.0.0 Safari/537.36 Edg/153.0.0.0")
		req.Header.Set("Referer", "https://vk.ru/")
		req.Header.Set("Accept", "image/avif,image/webp,image/apng,image/svg+xml,image/*,*/*;q=0.8")

		client := &http.Client{Timeout: 30 * time.Second}

		resp, err = client.Do(req)
		if err == nil && resp.StatusCode == 200 {
			break
		}
		if resp != nil {
			resp.Body.Close()
		}
		time.Sleep(time.Duration(attempt+1) * 500 * time.Millisecond)
	}

	// 3. Создаём временный файл для атомарной записи
	tmpPath := filepath + ".tmp"
	out, err := os.Create(tmpPath)
	if err != nil {
		return false, fmt.Errorf("ошибка создания tmp файла: %v", err)
	}

	// 4. Копируем с проверкой размера
	written, err := io.Copy(out, resp.Body)
	out.Close()
	if err != nil {
		os.Remove(tmpPath)
		return false, fmt.Errorf("ошибка копирования: %v", err)
	}

	// 5. Проверяем, что скачалось хоть что-то
	if written == 0 {
		os.Remove(tmpPath)
		return false, fmt.Errorf("скачано 0 байт")
	}

	// 6. Проверяем, что это валидное изображение
	// err = isImageValid(tmpPath)
	// if err != nil {
	// 	os.Remove(tmpPath)
	// 	return false, fmt.Errorf("файл повреждён или не изображение: %v", err)
	// }

	// 7. Перемещаем временный файл на место
	if err := os.Rename(tmpPath, filepath); err != nil {
		os.Remove(tmpPath)
		return false, fmt.Errorf("ошибка перемещения: %v", err)
	}

	return true, nil
}

func isImageValid(filepath string) error {
	f, err := os.Open(filepath)
	if err != nil {
		return err
	}
	defer f.Close()

	// Пробуем декодировать заголовок (без загрузки всей картинки)
	_, _, err = image.DecodeConfig(f)
	if err != nil {
		return err
	}
	return nil
}

// func DownloadPhoto(url, filepath string) (bool, error) {

// 	// Проверяем, существует ли файл
// 	if fileExists(filepath) {
// 		//fmt.Printf("Файл уже существует: %s\n", filepath)
// 		return true, nil
// 	}
// 	//получаем файл
// 	resp, err := http.Get(url)
// 	if err != nil {
// 		return false, fmt.Errorf("Ошибка загрузки %s: %v\n", url, err)
// 	}
// 	defer resp.Body.Close()
// 	var totalBytes int64
// 	atomic.AddInt64(&totalBytes, resp.ContentLength)

// 	out, err := os.Create(filepath)
// 	if err != nil {
// 		return false, fmt.Errorf("Ошибка создания файла %s: %v\n", filepath, err)
// 	}
// 	defer out.Close()

// 	_, err = io.Copy(out, resp.Body)
// 	if err != nil {
// 		fmt.Printf("Ошибка записи файла %s: %v\n", filepath, err)
// 	}
// 	return true, nil
// }

func DownloadVKVideo(videoURL, outputPath string) (bool, error) {
	if utils.FileExists(outputPath) {
		return true, nil
	}
	// yt-dlp умеет сам получать свежую ссылку, но мы передадим ему уже готовый URL.
	// Ключевое: нужно добавить заголовок Referer, чтобы сервер пустил.
	if strings.Contains(videoURL, "youtube.com") || strings.Contains(videoURL, "youtu.be") {
		return false, fmt.Errorf("Пропущено YouTube-видео: %s\n", videoURL)
	}
	cmd := exec.Command("yt-dlp",
		"-o", outputPath, // путь и имя файла
		videoURL,
	)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return false, fmt.Errorf("yt-dlp error: %w, output: %s", err, string(output))
	}
	return true, nil
}
