package engine

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/Anarayssa-dev/Projeto-LP-26.2/pkg/icmp"
)

func TestPingSingleHost_LoopbackICMPWithoutPrivileges(t *testing.T) {
	// Garante que o socket ICMP datagrama está liberado no ambiente (ping_group_range).
	probeConn, err := icmp.SocketICMP4("0.0.0.0")
	if err != nil {
		t.Skipf("socket ICMP datagrama indisponível sem privilégio neste ambiente: %v", err)
	}
	probeConn.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	res := PingSingleHost(ctx, net.ParseIP("127.0.0.1"), 1, 4000*time.Millisecond)

	if res.Target != "127.0.0.1" {
		t.Fatalf("Target = %q; esperado %q", res.Target, "127.0.0.1")
	}
	if !res.Success {
		t.Fatalf("esperava Success=true no loopback 127.0.0.1, veio false")
	}
	if res.RTT <= 0 {
		t.Fatalf("esperava RTT > 0, veio %v", res.RTT)
	}
	if res.RTT > 2*time.Second {
		t.Fatalf("RTT inesperado: %v", res.RTT)
	}
}
