package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
)

func handleConnection(cn net.Conn) {
	defer cn.Close()
	fmt.Println("Клиент подключился:", cn.RemoteAddr())

	for {
		msg, err := bufio.NewReader(cn).ReadString('\n')
		if err != nil {
			fmt.Printf("Клиент отключился: %v\n", err)
			return
		}
		fmt.Print("Сообщение: ", msg)
		nmsg := strings.ToUpper(msg)
		cn.Write([]byte(nmsg + "\n"))
	}
}

func main() {
	ln, err := net.Listen("tcp", ":8081")
	if err != nil {
		fmt.Printf("Ошибка запуска сервера: %v\n", err)
		return
	}
	defer ln.Close()
	fmt.Println("Запускаем сервер на порту 8081")

	for {
		cn, err := ln.Accept()
		if err != nil {
			fmt.Printf("Ошибка принятия соединения: %v\n", err)
			continue
		}
		go handleConnection(cn) // обрабатываем каждого клиента в отдельной горутине
	}
}
