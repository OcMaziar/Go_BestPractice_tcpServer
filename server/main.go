package main

import (
	"fmt"
	"log"
	"net"
)

const (
	network = "tcp"
	address = "localhost:8080"
)

func main() {
	// create new listener
	listener, err := net.Listen(network, address)
	if err != nil {
		log.Fatal("can't listen on given address", address, err)
	}
	defer listener.Close()
	fmt.Println("listener addr", listener.Addr())

	// listen for new connection
	connection, aErr := listener.Accept()
	if aErr != nil {
		log.Fatal("can't accept connection", aErr)
	}
	fmt.Println("connection addr", connection.RemoteAddr(), connection.LocalAddr())

	// process request
}
