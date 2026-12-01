package icmp

import (
	"errors"
	"fmt"

	xicmp "golang.org/x/net/icmp"
	"golang.org/x/net/ipv4"
)

const protocolICMPv4 = 1

var (
	ErrNotEchoReply = errors.New("pacote ICMP não é Echo Reply")
	ErrInvalidBody  = errors.New("corpo ICMP não é Echo")
)

// MarshalEchoRequest monta e serializa um pacote ICMPv4 Echo Request.
func MarshalEchoRequest(id, seq int, payload []byte) ([]byte, error) {
	msg := xicmp.Message{
		Type: ipv4.ICMPTypeEcho,
		Code: 0,
		Body: &xicmp.Echo{
			ID:   id,
			Seq:  seq,
			Data: payload,
		},
	}

	b, err := msg.Marshal(nil)
	if err != nil {
		return nil, fmt.Errorf("falha ao serializar Echo Request: %w", err)
	}

	return b, nil
}

// ParseEchoReply lê os bytes recebidos e retorna ID, Seq e payload se for Echo Reply.
func ParseEchoReply(raw []byte) (id int, seq int, data []byte, err error) {
	rm, err := xicmp.ParseMessage(protocolICMPv4, raw)
	if err != nil {
		return 0, 0, nil, fmt.Errorf("falha ao interpretar pacote ICMP: %w", err)
	}

	if rm.Type != ipv4.ICMPTypeEchoReply {
		return 0, 0, nil, fmt.Errorf("%w: tipo recebido %v", ErrNotEchoReply, rm.Type)
	}

	echo, ok := rm.Body.(*xicmp.Echo)
	if !ok {
		return 0, 0, nil, ErrInvalidBody
	}

	return echo.ID, echo.Seq, echo.Data, nil
}
