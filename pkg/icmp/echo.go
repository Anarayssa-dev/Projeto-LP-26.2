package icmp

import (
	"errors"
	"fmt"
)

var ErrNotEchoReply = errors.New("pacote ICMP não é Echo Reply")

// MarshalEchoRequest monta e serializa um pacote ICMPv4 Echo Request
func MarshalEchoRequest(id, seq int, payload []byte) ([]byte, error) {
	msg := Message{
		Header: ICMPHeader{
			Type:     TypeEchoRequest,
			Code:     0,
			Checksum: 0,
			ID:       uint16(id),
			Sequence: uint16(seq),
		},
		Data: payload,
	}

	b, err := Marshal(msg)
	if err != nil {
		return nil, fmt.Errorf("falha ao serializar Echo Request: %w", err)
	}

	return b, nil
}

// ParseEchoReply lê os bytes recebidos via ParseMessage e retorna ID, Seq e payload
// caso a mensagem seja um ICMPv4 Echo Reply válido.
func ParseEchoReply(raw []byte) (id int, seq int, data []byte, err error) {
	msg, err := ParseMessage(raw)
	if err != nil {
		return 0, 0, nil, fmt.Errorf("falha ao interpretar pacote ICMP: %w", err)
	}

	if msg.Header.Type != TypeEchoReply {
		return 0, 0, nil, fmt.Errorf("%w: tipo recebido %d", ErrNotEchoReply, msg.Header.Type)
	}

	return int(msg.Header.ID), int(msg.Header.Sequence), msg.Data, nil
}
