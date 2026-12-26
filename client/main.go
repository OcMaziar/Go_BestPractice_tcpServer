package main

import (
	"fmt"
	"log"
	"net"
)

func main() {
	connection, err := net.Dial("tcp", "localhost:8080")
	if err != nil {
		log.Fatal("can't dial the given addr", err)
	}
	defer connection.Close()
	fmt.Println("local addr", connection.LocalAddr())
}
