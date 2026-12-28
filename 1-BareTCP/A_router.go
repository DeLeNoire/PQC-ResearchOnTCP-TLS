package main

import "fmt"
import "net"

func main() {
	
	listener, err := net.Listen("tcp", "127.0.0.1:9339")
	if err != nil {
		panic(err)
	}

	conn, err := listener.Accept()
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	buf := make([]byte, 1024)
	n, err := conn.Read(buf)
	if err != nil {
		panic(err)
	}
	fmt.Println("router got:", string(buf[:n]))

	conn.Write([]byte("optical-power=-3.2dBm"))
}