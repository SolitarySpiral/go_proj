package gorutines

import (
	"fmt"
	"time"
)

// Функция, которая эмулирует получение данных из сети.
func fetchDataFromService(dataChan chan<- string) {
	time.Sleep(1 * time.Second)     // Симулируем задержку
	dataChan <- "Data from service" // Отправляем результат в канал
}

// Функция, которая зависит от данных.
func processFetchedData(dataChan <-chan string) {
	// Это блокирующая операция. Городина будет ждать здесь, пока не получит данные.
	data := <-dataChan
	fmt.Println("Processing:", data)
}

func gorutines() {
	// Создаем канал для передачи строк.
	dataChannel := make(chan string)

	// Запускаем горутины.
	go fetchDataFromService(dataChannel)
	go processFetchedData(dataChannel)

	// Даем время горутинам выполниться.
	time.Sleep(2 * time.Second)
	fmt.Println("Main finished")
}
