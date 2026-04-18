package client

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

// Горутина для приема сообщений. Бесконечно читает из соединения и выводит на экран.
func receiveMessage(conn net.Conn) {
	reader := bufio.NewScanner(conn)
	for reader.Scan() {
		fmt.Println(reader.Text())
		fmt.Print("> ")
	}
}

func Start() {
	// Подключается к серверу по TCP на локальном порту 9009
	conn, err := net.Dial("tcp", "127.0.0.1:9009")
	if err != nil {
		panic(err)
	}

	fmt.Println("=================\nConnected to chat\n=================")
	fmt.Print("> ")
	go receiveMessage(conn)

	input := bufio.NewScanner(os.Stdin)
	for input.Scan() {
		text := input.Text()
		if len(text) > 0 {
			conn.Write([]byte(text + "\n"))
			if text == "/exit" {
				return
			}
		}
		fmt.Print("> ")
	}
}
