package engine

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/Anarayssa-dev/Projeto-LP-26.2/pkg/icmp"
)

func TestMultiPing_LoopbackICMPWithoutPrivileges(t *testing.T) {
	probeConn, err := icmp.SocketICMP4("0.0.0.0")
	if err != nil {
		t.Skipf("socket ICMP datagrama indisponível sem privilégio neste ambiente: %v", err)
	}
	probeConn.Close()

	const numTargets = 3
	targets := []net.IP{
		net.ParseIP("127.0.0.1"),
		net.ParseIP("127.0.0.1"),
		net.ParseIP("127.0.0.1"),
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	resultsChan := make(chan PingResult, numTargets)
	go MultiPing(ctx, targets, resultsChan, 4, 0*time.Millisecond, 4000*time.Millisecond)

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

	if received != numTargets*4 {
		t.Fatalf("esperava %d resultados, recebeu %d", numTargets, received)
	}
}
