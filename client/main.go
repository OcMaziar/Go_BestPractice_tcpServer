package main

import (
	"fmt"
	"log"
	"net"
	"os"
)

func main() {
	fmt.Println("command", os.Args[0])
	message := "default message"
	if len(os.Args) > 1 {
		message = os.Args[1]
	}
	connection, err := net.Dial("tcp", "localhost:8080")
	if err != nil {
		log.Fatal("can't dial the given addr", err)
	}
	defer connection.Close()
	numberOfWrittenBytes, wErr := connection.Write([]byte(message))
	if wErr != nil {
		log.Fatal("can't write data to connection", wErr)
	}
	fmt.Println("number of bytes written", numberOfWrittenBytes)
	fmt.Println("local addr", connection.LocalAddr())
	
	var data = make([]byte, 1024)
	_, rErr := connection.Read(data)
	if rErr != nil {
		log.Fatal("can't read data from connection", rErr)

	}
	fmt.Println("server response: ", string(data))
}
