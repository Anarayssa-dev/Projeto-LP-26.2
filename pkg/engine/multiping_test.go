package engine

import (
	"context"
	"net"
	"testing"
	"time"
)

func TestMultiPingConcentrador(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	targets := []net.IP{
		net.ParseIP("127.0.0.1"),
		net.ParseIP("8.8.8.8"),
		net.ParseIP("1.1.1.1"),
	}

	// Canal concentrador centraliza os envios das várias goroutines
	resultsChan := make(chan PingResult)

	go MultiPing(ctx, targets, resultsChan)

	count := 0
	for res := range resultsChan {
		count++
		t.Logf("[%d] Chegou resultado em tempo real: %+v", count, res)
	}

	if count == 0 {
		t.Fatal("esperava receber ao menos um PingResult pelo canal concentrador")
	}
}
