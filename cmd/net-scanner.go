package main

import (
	"fmt"
	"time"

	"github.com/LucasSantiago00110001/net-scanner/internal/scanner"
)

func main() {
	fmt.Println("net-scanner")

	r := scanner.ScanPort(
		"192.168.0.1",
		8000,
		5*time.Second,
	)

	fmt.Printf("%s:%d -> %s\n", r.Host, r.Port, r.State)
}
