package downloader

import (
	"context"
	"crypto/tls"
	"fmt"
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

// Глобальный лимитер на сами скачивания: 200 rps бурст 50
var downloadLimiter = rate.NewLimiter(200, 50) //rate.NewLimiter(rate.Every(100*time.Millisecond), 1)

// Один общий клиент: HTTP/1.1, keep-alive, без нового handshake на каждый файл
var downloadClient = &http.Client{
	Timeout: 120 * time.Second,
	Transport: &http.Transport{
		TLSNextProto:        make(map[string]func(string, *tls.Conn) http.RoundTripper), // выключает HTTP/2
		MaxIdleConnsPerHost: 100,
		MaxIdleConns:        1000,
		MaxConnsPerHost:     100,
		IdleConnTimeout:     90 * time.Second,
		ForceAttemptHTTP2:   false, // выключает HTTP/2
	},
}

var tmpCounter atomic.Int64
var inProgress sync.Map // filepath -> структура, защита от дублей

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
					fmt.Printf("\nФото не загружено(%s) Ошибка:%v\n", task.Filename, err)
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
					fmt.Printf("\nВидео не загружено(%s) Ошибка: %v\n", task.Filename, err)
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
	if utils.FileExists(filepath) {
		return true, nil
	}
	// этот же файл уже качает другой воркер — не дублируем
	if _, busy := inProgress.LoadOrStore(filepath, struct{}{}); busy {
		return true, nil
	}
	defer inProgress.Delete(filepath)

	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Duration(attempt) * time.Second)
		}
		ok, err := downloadOnce(url, filepath)
		if ok {
			return true, nil
		}
		lastErr = err
	}
	return false, lastErr
}

func downloadOnce(url, filepath string) (bool, error) {
	if err := downloadLimiter.Wait(context.Background()); err != nil {
		return false, fmt.Errorf("limiter error: %v", err)
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return false, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/153.0.0.0 Safari/537.36 Edg/153.0.0.0")
	req.Header.Set("Referer", "https://vk.ru/")
	req.Header.Set("Accept", "image/avif,image/webp,image/apng,image/svg+xml,image/*,*/*;q=0.8")

	resp, err := downloadClient.Do(req)
	if err != nil {
		return false, fmt.Errorf("запрос: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == 404 || resp.StatusCode == 410 {
		return false, fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	if resp.StatusCode != 200 {
		io.Copy(io.Discard, io.LimitReader(resp.Body, 4096)) // сливаем, чтобы соединение вернулось в пул
		return false, fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	tmpPath := fmt.Sprintf("%s.%d.tmp", filepath, tmpCounter.Add(1))
	out, err := os.Create(tmpPath)
	if err != nil {
		return false, fmt.Errorf("ошибка создания tmp файла: %v", err)
	}

	written, copyErr := io.Copy(out, resp.Body)
	out.Close() // закрываем всегда, даже при ошибке копирования
	if copyErr != nil {
		os.Remove(tmpPath)
		return false, fmt.Errorf("ошибка копирования: %v", copyErr)
	}
	if written == 0 {
		os.Remove(tmpPath)
		return false, fmt.Errorf("скачано 0 байт")
	}

	// ренейм с ретраями: антивирус/индексатор на Windows держит файл недолго
	var renameErr error
	for i := 0; i < 5; i++ {
		renameErr = os.Rename(tmpPath, filepath)
		if renameErr == nil {
			return true, nil
		}
		time.Sleep(200 * time.Millisecond)
	}
	os.Remove(tmpPath)
	// если пока ретраились, файл уже скачал другой воркер — считаем успехом
	if utils.FileExists(filepath) {
		return true, nil
	}
	return false, fmt.Errorf("ошибка перемещения: %v", renameErr)
}

func DownloadVKVideo(videoURL, outputPath string) (bool, error) {
	if utils.FileExists(outputPath) {
		return true, nil
	}
	// yt-dlp умеет сам получать свежую ссылку, но мы передадим ему уже готовый URL.
	// Ключевое: нужно добавить заголовок Referer, чтобы сервер пустил.
	if strings.Contains(videoURL, "youtube.com") || strings.Contains(videoURL, "youtu.be") {
		return false, fmt.Errorf("Пропущено YouTube-видео: %s", videoURL)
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
