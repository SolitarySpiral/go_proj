package vk

import (
	"flag"
	"fmt"
	"os"
)

type Flags struct {
	OwnerID  string
	IsChat   bool
	IsPhotos bool
	Wall     bool
	Chanel   bool
}

func ParseFlags() *Flags {
	// Определяем флаги
	ownerIDs := flag.String("owner", "", "ID пользователя/группы VK")
	isChat := flag.Bool("ischat", false, "ownerId указан как чат (true/false)")
	IsPhotos := flag.Bool("isphotos", false, "собрать и скачать фото из альбомов (true/false)")
	wall := flag.Bool("wall", false, "собрать и скачать со стены напрямую (true/false)")
	chanel := flag.Bool("chanel", false, "собрать и скачать вложения чата (true/false)")

	// Парсим флаги
	flag.Parse()

	// Проверяем обязательные аргументы
	if *ownerIDs == "" {
		fmt.Println("Ошибка: не указан ID пользователя/группы")
		flag.PrintDefaults()
		os.Exit(1) // Завершаем программу
	}

	return &Flags{
		OwnerID:  *ownerIDs,
		IsChat:   *isChat,
		IsPhotos: *IsPhotos,
		Wall:     *wall,
		Chanel:   *chanel,
	}
}
