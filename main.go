package main

import (
	"chat-server/client"
	"chat-server/server"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Usage: go run main.go [--server or --client]")
		return
	}

	switch os.Args[1] {
	case "--server":
		server.Start()
	case "--client":
		client.Start()
	default:
		fmt.Println("Unknown command. Use --server or --client")
	}
}
