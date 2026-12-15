package scanner

import (
	"net"
	"testing"
	"time"
)

func TestScanPortOpen(t *testing.T) {
	t.Log("Iniciando teste: verificar se a porta aberta é identificada")
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal("Erro ao iniciar servidor TCP:", err)
	}
	defer ln.Close()

	port := ln.Addr().(*net.TCPAddr).Port

	t.Logf("Testando porta TCP %d", port)

	got := ScanPort("127.0.0.1", port, time.Second)

	if got.State != Open {
		t.Fatalf("Falha: esperava %s, recebeu %s", Open, got.State)
	}

	t.Log("Sucesso: a porta foi identificada como aberta")
}
