package scanner

import (
	"net"
	"strconv"
	"time"
)

type State string

const (
	Open     State = "open"
	Closed   State = "closed"
	Filtered State = "filtered"
)

type Result struct {
	Host  string
	Port  int
	State State
}

func ScanPort(host string, port int, timeout time.Duration) Result {
	addr := net.JoinHostPort(host, strconv.Itoa(port))
	conn, err := net.DialTimeout("tcp", addr, timeout)
	if err != nil {
		if ne, ok := err.(net.Error); ok && ne.Timeout() {
			return Result{host, port, Filtered}
		}
		return Result{host, port, Closed}
	}
	conn.Close()
	return Result{host, port, Open}
}
