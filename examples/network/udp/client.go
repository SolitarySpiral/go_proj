package main

import (
	"bufio"
	"fmt"
	"net"
)

func main() {
	udp, err := net.ResolveUDPAddr("udp", ":8081")
	if err != nil {
		fmt.Printf("Ошибка резолва адреса udp: %v\n", err)
		return
	}
	conn, err := net.DialUDP("udp", nil, udp)
	if err != nil {
		fmt.Printf("Ошибка принятия соединения: %v\n", err)
		return
	}
	_, err = conn.Write([]byte("Привет udp сервер\n"))
	fmt.Print("Отправка...")
	if err != nil {
		fmt.Printf("Ошибка отправки сообщения: %v\n", err)
		return
	}
	data, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		fmt.Printf("Ошибка чтения сообщения: %v\n", err)
		return
	}
	fmt.Print("> ", string(data))

}
