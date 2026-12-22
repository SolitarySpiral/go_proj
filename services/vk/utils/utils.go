package utils

import (
	"fmt"
	"os"
	"path"
	"regexp"
	"strings"
	"time"

	"go_proj/services/vk/api/v2/contract"
)

func DateHuman(Unixdate int64) string {
	normaldate := time.Unix(Unixdate, 0).Format("2006-01-02 15:04:05")
	return normaldate
}

func getExtensionFromURL(rawURL string) string {

	// Отрезаем параметры запроса (всё после ?)
	if idx := strings.Index(rawURL, "?"); idx != -1 {
		rawURL = rawURL[:idx]
	}
	// Теперь извлекаем расширение
	ext := path.Ext(rawURL)
	if ext == "" {
		return ".mp4" // fallback для видео
	}
	return ext
}

func FileExists(filepath string) bool {
	_, err := os.Stat(filepath)
	return !os.IsNotExist(err)
}

// для вк
type PhotoItem struct {
	ID      string
	OwnerID string
	Date    int64
	URL     string
}

func FormatPhotoFilename(photoItem PhotoItem) string {
	dateHuman := time.Unix(int64(photoItem.Date), 0).Format("2006-01-02_15-04-05")
	ext := getExtensionFromURL(photoItem.URL)
	if ext == ".m3u8" {
		ext = ".mp4"
	}
	return fmt.Sprintf("%s_%s@%s%s", photoItem.OwnerID, photoItem.ID, dateHuman, ext)
}

func SanitizeFilename(name string) string {
	// Заменяем все недопустимые символы на "_"
	re := regexp.MustCompile(`[\\/*?:"<>|©®]`)
	return re.ReplaceAllString(name, "_")
}

func BestPhotoURL(p contract.PhotoItem) string {
	if p.OrigPhoto.URL != "" {
		return p.OrigPhoto.URL
	}
	var best string
	var bestArea int
	for _, s := range p.Sizes {
		if area := s.Width * s.Height; area > bestArea {
			bestArea = area
			best = s.URL
		}
	}
	return best
}
