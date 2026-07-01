package main

import (
	"fmt"
	"httpfromtcp/internal/request"
	"io"
	"net"
	"time"
)

type connTimeoutReader struct {
	conn net.Conn
	d    time.Duration
}

func (ctor connTimeoutReader) Read(b []byte) (n int, err error) {
	byteConsume, err := ctor.conn.Read(b)
	// if err != nil {
	// 	return byteConsume, err
	// }

	if byteConsume != 0 {
		deadline := time.Now().Add(ctor.d)
		err = ctor.conn.SetDeadline(deadline)
		fmt.Println(deadline, err)
		if err != nil {
			return byteConsume, err
		}
	}

	fmt.Println(byteConsume, err)
	return byteConsume, err
}

func NewConnTimeoutReader(conn net.Conn, d time.Duration) io.Reader {
	return &connTimeoutReader{
		conn: conn,
		d:    d,
	}
}

func main() {

	listener, _ := net.Listen("tcp", ":42069")

	for {
		Conn, err := listener.Accept()
		if err != nil {
			continue
		}

		go func() {
			defer Conn.Close()
			defer fmt.Println("ended")

			tConn := NewConnTimeoutReader(Conn, time.Second*5)
			request, err := request.RequestFromReader(tConn)
			if err != nil {
				fmt.Printf("err: %q", err)
				return
			}
			fmt.Println(request.RequestLine)
			fmt.Println(request.Header)
		}()
	}
}
