package main

import (
	"fmt"
	"log"
	"net"
)

const (
	network = "tcp"
	address = "localhost:"
)

func main() {
	listener, err := net.Listen(network, address)
	if err != nil {
		log.Fatal("can't listen on given address", address, err)
	}
	defer listener.Close()
	fmt.Println("listener addr", listener.Addr())

}
