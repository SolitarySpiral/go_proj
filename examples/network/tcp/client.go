package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func main() {
	cn, _ := net.Dial("tcp", "127.0.0.1:8081")
	for {
		rd := bufio.NewReader(os.Stdin)
		fmt.Print("Отправить: ")
		txt, _ := rd.ReadString('\n')
		fmt.Fprint(cn, txt+"\n")
		msg, _ := bufio.NewReader(cn).ReadString('\n')
		fmt.Println("Сообщение от сервера: ", msg)
	}
}
