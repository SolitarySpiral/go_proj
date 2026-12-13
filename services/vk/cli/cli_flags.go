package cli

import (
	"flag"
	"fmt"
	"os"
	"time"
)

type Flags struct {
	OwnerID  string
	IsChat   bool
	IsPhotos bool
	Wall     bool
	Chanel   bool
	Date     time.Time
}

func ParseFlags() *Flags {
	// Определяем флаги
	ownerIDs := flag.String("owner", "", "ID пользователя/группы VK")
	isChat := flag.Bool("ischat", false, "ownerId указан как чат (true/false)")
	IsPhotos := flag.Bool("isphotos", false, "собрать и скачать фото из альбомов (true/false)")
	wall := flag.Bool("wall", false, "собрать и скачать со стены напрямую (true/false)")
	chanel := flag.Bool("channel", false, "собрать и скачать вложения чата (true/false)")
	dateStr := flag.String("date", "1900-01-01", "дата сбора данных (до)")

	// Парсим флаги
	flag.Parse()

	// Проверяем обязательные аргументы
	if *ownerIDs == "" {
		fmt.Println("Ошибка: не указан ID пользователя/группы")
		flag.PrintDefaults()
		os.Exit(1) // Завершаем программу
	}

	// Парсим дату
	date, err := time.Parse("2006-01-02", *dateStr)
	if err != nil {
		fmt.Printf("Ошибка парсинга даты: %v\n", err)
		os.Exit(1)
	}

	return &Flags{
		OwnerID:  *ownerIDs,
		IsChat:   *isChat,
		IsPhotos: *IsPhotos,
		Wall:     *wall,
		Chanel:   *chanel,
		Date:     date,
	}
}
