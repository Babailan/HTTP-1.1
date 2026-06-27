package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func main() {

	udp, err := net.ResolveUDPAddr("udp", "localhost:42069")
	if err == nil {
		udpCon, err := net.DialUDP("udp", nil, udp)

		if err == nil {
			defer udpCon.Close()
			fmt.Println("connected", udpCon)
			reader := bufio.NewReader(os.Stdin)
			for {
				fmt.Print(">")
				d, _ := reader.ReadString(byte('\n'))
				udpCon.Write([]byte(d))
			}
		}
	}

}
