package main

import "fmt"
import "net"

func main() {
	conn, err := net.Dial("tcp", "127.0.0.1:9339")
	if err != nil {
		panic(err)
	}
	defer conn.Close()
	conn.Write([]byte("get-optical-power"))
	if err != nil {
		panic(err)
	}
	buf := make([]byte, 1024)
	n, err := conn.Read(buf)
	if err != nil {
		panic(err)
	}
	fmt.Println("connector got:", string(buf[:n]))
}