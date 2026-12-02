package main

import (
	"fmt"
	"net"
	"os"
	"strconv"
)

func main() {
	port_opens_count := 0

	fmt.Println("--------TCP PORTS--------")

	for i := 1; i <= 65535; i++ {

		target := os.Args[1] + ":" + strconv.Itoa(i)
		conn, err := net.Dial("tcp", target)
		if err != nil {
			continue
		}
		defer conn.Close()

		port_opens_count++
		fmt.Println("Port:" + strconv.Itoa(i) + " is Open")

	}

	if port_opens_count <= 0 {
		fmt.Println("We did not find any  open port  :(")
	}
}
