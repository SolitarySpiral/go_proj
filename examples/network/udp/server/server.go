package main

import (
	"fmt"
	"net"
)

func main() {
	udp, err := net.ResolveUDPAddr("udp", ":8081")
	if err != nil {
		fmt.Print("Ошибка: ", err)
		return
	}
	conn, err := net.ListenUDP("udp", udp)
	if err != nil {
		fmt.Printf("Ошибка запуска сервера: %v\n", err)
		return
	}
	defer conn.Close()
	fmt.Println("Запускаем сервер на порту 8081")

	for {
		var buf [512]byte
		_, addr, err := conn.ReadFromUDP(buf[0:])
		if err != nil {
			fmt.Printf("Ошибка принятия соединения: %v\n", err)
			return
		}
		fmt.Print("> ", string(buf[0:]))
		conn.WriteToUDP([]byte("привет udp!\n"), addr)
		//go handleConnection(cn) // обрабатываем каждого клиента в отдельной горутине
	}
}
