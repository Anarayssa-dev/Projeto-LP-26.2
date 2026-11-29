package engine

import (
	"context"
	"encoding/binary"
	"net"
	"testing"
	"time"

	"github.com/Anarayssa-dev/Projeto-LP-26.2/pkg/icmp"
)

func TestPingWithPort_SuccessWithoutPrivileges(t *testing.T) {
	srv, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("falha ao abrir servidor UDP local: %v", err)
	}
	defer srv.Close()

	go func() {
		buf := make([]byte, 1024)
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
	}()

	port := srv.LocalAddr().(*net.UDPAddr).Port
	res := PingSingleWithPort(context.Background(), net.ParseIP("127.0.0.1"), port)

	if !res.Success {
		t.Fatalf("esperava Success=true, veio false")
	}
	if res.RTT <= 0 {
		t.Fatalf("esperava RTT > 0, veio %v", res.RTT)
	}
	if res.RTT > 2*time.Second {
		t.Fatalf("RTT inesperado: %v", res.RTT)
	}
}
