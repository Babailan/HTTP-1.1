package main

import (
	"fmt"
	"httpfromtcp/internal/request"
	"net"
)

const inputFilePath = "messages.txt"

func main() {

	listener, _ := net.Listen("tcp", ":42069")

	for {
		Conn, err := listener.Accept()
		if err != nil {
			continue
		}
		request, err := request.RequestFromReader(Conn)
		fmt.Println(request.RequestLine)
	}
}
