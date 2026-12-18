package main

import (
	"fmt"
	"net"
	"os"
	"sync"
)

func startConnection(l net.Listener) {
	conn, err := l.Accept()
	if err != nil {
		fmt.Println("Error accepting connection: ", err.Error())
		os.Exit(1)
	}
	for {
		buff := make([]byte, 1024)
		_, err := conn.Read(buff)
		if err != nil {
			fmt.Println("Error reading from connection: ", err.Error())
			break
		}
		response := []byte("+PONG\r\n")
		_, err = conn.Write(response)
		if err != nil {
			fmt.Println("Error reading from connection: ", err.Error())
			break
		}
	}
}

func main() {
	// You can use print statements as follows for debugging, they'll be visible when running tests.
	fmt.Println("Logs from your program will appear here!")

	// Uncomment the code below to pass the first stage
	l, err := net.Listen("tcp", "0.0.0.0:6379")
	if err != nil {
		fmt.Println("Failed to bind to port 6379")
		os.Exit(1)
	}
	numConnections := 5
	var wg sync.WaitGroup
	for range numConnections {
		wg.Go(func() {
			startConnection(l)
		})
	}
	wg.Wait()
}
