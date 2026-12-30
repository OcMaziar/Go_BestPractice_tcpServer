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

var connection net.Conn

func main() {
	// create new listener
	listener, err := net.Listen(network, address)
	if err != nil {
		log.Fatal("can't listen on given address", address, err)
	}
	defer listener.Close()

	fmt.Println("listener addr", listener.Addr())

	for {
		// listen for new connection
		connection, aErr := listener.Accept()
		if aErr != nil {
			log.Fatal("can't accept connection", aErr)
			continue
		}

		// process request
		var data = make([]byte, 1024)
		numberOfBytes, rErr := connection.Read(data)
		if rErr != nil {
			log.Println("can't read data from connection", rErr)
			continue
		}
		fmt.Println(connection.RemoteAddr(), connection.LocalAddr())
		fmt.Printf("client addr: %s, number of read bytes: %d, data: %s", connection.RemoteAddr(),
		 numberOfBytes, string(data))
		// fmt.Println("number of bytes", numberOfBytes)
		// fmt.Println("data", string(data))

		_, wErr := connection.Write([]byte("i love you too maziar 😍"))
		if wErr != nil {
			log.Println("can't write data to connection", wErr)
			continue
		}
	}


}
