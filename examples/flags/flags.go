package flags

import (
	"flag"
	"log"
)

func flags() {
	var (
		port = flag.Int("port", 8080, "Порт для запуска сервера")
		mode = flag.String("mode", "dev", "Режим работы: dev или prod")
	)
	flag.Parse()

	log.Printf("Сервер запущен на порту: %d в режиме: %s", *port, *mode)
}
