// server.go
package main

import (
	"fmt"
	"net"
)

func main() {
	ln, _ := net.Listen("tcp", "127.0.0.1:8080")
	fmt.Println("Listening on :8080")
	for {
		conn, _ := ln.Accept()
		buf := make([]byte, 1024)
		n, _ := conn.Read(buf)
		fmt.Printf("Got: %s\n", string(buf[:n]))
		conn.Write([]byte("PONG"))
		conn.Close()
	}
}
