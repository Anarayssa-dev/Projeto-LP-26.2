package engine

import (
	"context"
	"encoding/binary"
	"net"
	"testing"
	"time"

	"github.com/Anarayssa-dev/Projeto-LP-26.2/pkg/icmp"
)

func startEchoUDPServer(t *testing.T, count int) (net.PacketConn, int) {
	t.Helper()

	srv, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("falha ao abrir servidor UDP local: %v", err)
	}

	go func() {
		buf := make([]byte, 1024)
		for i := 0; i < count; i++ {
			n, addr, err := srv.ReadFrom(buf)
			if err != nil || n < 8 {
				return
			}

			reply := append([]byte(nil), buf[:n]...)
			reply[0] = icmp.TypeEchoReply
			binary.BigEndian.PutUint16(reply[2:4], 0)
			chk := icmp.CalculateChecksum(reply)
			binary.BigEndian.PutUint16(reply[2:4], chk)

			_, _ = srv.WriteTo(reply, addr)
		}
	}()

	return srv, srv.LocalAddr().(*net.UDPAddr).Port
}

func TestMultiPingConcentrador_SuccessWithoutPrivileges(t *testing.T) {
	const numTargets = 3
	srv, port := startEchoUDPServer(t, numTargets)
	defer srv.Close()

	targets := []net.IP{
		net.ParseIP("127.0.0.1"),
		net.ParseIP("127.0.0.1"),
		net.ParseIP("127.0.0.1"),
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	resultsChan := make(chan PingResult, numTargets)
	go func() {
		MultiPingWithPort(ctx, targets, resultsChan, port)
	}()

	received := 0
	for res := range resultsChan {
		received++
		if !res.Success {
			t.Fatalf("alvo %s retornou Success=false", res.Target)
		}
		if res.RTT <= 0 {
			t.Fatalf("alvo %s retornou RTT inválido: %v", res.Target, res.RTT)
		}
	}

	if received != numTargets {
		t.Fatalf("esperava %d resultados, recebeu %d", numTargets, received)
	}
}
