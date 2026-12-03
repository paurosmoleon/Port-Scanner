package main

import (
	"flag"
	"fmt"
	"net"
	"strconv"
)

var port_opens_count = 0

func main() {
	host := flag.String("host", "127.0.0.1", "host")
	port := flag.Int("port", 0, "port")
	all_port := flag.Bool("all_ports", false, "--all_ports")

	flag.Parse()

	fmt.Println("--------TCP PORTS--------")

	if *all_port {
		for i := 1; i <= 65535; i++ {
			scan(*host, i)
		}

	} else if *port > 0 {
		scan(*host, *port)
	}
	if port_opens_count <= 0 {
		fmt.Println("We did not find any  open port  :(")
	}
}

func scan(h string, i int) {
	target := h + ":" + strconv.Itoa(i)
	conn, err := net.Dial("tcp", target)

	if err != nil {
		return
	}
	port_opens_count++

	defer conn.Close()

	fmt.Println("Port:" + strconv.Itoa(i) + " is Open")
}
