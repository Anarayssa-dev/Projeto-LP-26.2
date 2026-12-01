package icmp

import (
	"encoding/binary"
	"testing"
)

func TestPacketStructure(t *testing.T) {
	msg := Message{
		Header: ICMPHeader{
			Type:     TypeEchoRequest,
			Code:     0,
			Checksum: 0,
			ID:       1234,
			Sequence: 1,
		},
		Data: []byte("PING-DATA"),
	}

	if msg.Header.Type != 8 {
		t.Errorf("Esperado tipo 8 (Echo Request), recebido %d", msg.Header.Type)
	}

	_, err := Marshal(msg)
	if err != nil {
		t.Fatalf("Marshal retornou erro inesperado: %v", err)
	}

	_, err = ParseMessage([]byte{})
	if err != nil && err != ErrBufferTooShort {
	}
}

func TestMarshal(t *testing.T) {
	msg := Message{
		Header: ICMPHeader{
			Type:     TypeEchoRequest,
			Code:     0,
			Checksum: 0,
			ID:       0x1234,
			Sequence: 0x0001,
		},
		Data: []byte("HELLO"),
	}

	raw, err := Marshal(msg)
	if err != nil {
		t.Fatalf("Erro ao executar Marshal: %v", err)
	}

	if len(raw) != 13 {
		t.Errorf("Tamanho do buffer incorreto. Esperado 13, obtido %d", len(raw))
	}

	if raw[0] != TypeEchoRequest || raw[1] != 0 {
		t.Errorf("Header Type/Code incorretos: type=%d, code=%d", raw[0], raw[1])
	}

	idParsed := binary.BigEndian.Uint16(raw[4:6])
	if idParsed != 0x1234 {
		t.Errorf("ID incorreto: esperado 0x1234, obtido 0x%x", idParsed)
	}

	verifyChk := CalculateChecksum(raw)
	if verifyChk != 0 {
		t.Errorf("Checksum inválido! A verificação do pacote gerado retornou 0x%x (esperado 0x0000)", verifyChk)
	}
}

func TestChecksumOddLength(t *testing.T) {
	// Teste de integridade com payload de tamanho ímpar
	data := []byte{0x08, 0x00, 0x00, 0x00, 0x00, 0x01, 0x00, 0x01, 0x41} // 9 bytes
	chk := CalculateChecksum(data)
	if chk == 0 {
		t.Errorf("Checksum calculado não pode ser zero para dados não nulos")
	}
}

func TestParseMessageValid(t *testing.T) {
	// Mensagem Teste
	originalMsg := Message{
		Header: ICMPHeader{
			Type:     TypeEchoReply,
			Code:     0,
			ID:       0xABCD,
			Sequence: 0x0005,
		},
		Data: []byte("TEST-PAYLOAD"),
	}

	// Serializa com Marshal
	raw, err := Marshal(originalMsg)
	if err != nil {
		t.Fatalf("Erro ao executar Marshal: %v", err)
	}

	// Executa o ParseMessage
	parsedMsg, err := ParseMessage(raw)
	if err != nil {
		t.Fatalf("Erro ao executar ParseMessage: %v", err)
	}

	// Verifica se volta igual ao original
	if parsedMsg.Header.Type != TypeEchoReply {
		t.Errorf("Tipo incorreto: esperado %d, obtido %d", TypeEchoReply, parsedMsg.Header.Type)
	}
	if parsedMsg.Header.ID != 0xABCD {
		t.Errorf("ID incorreto: esperado 0xABCD, obtido 0x%x", parsedMsg.Header.ID)
	}
	if parsedMsg.Header.Sequence != 0x0005 {
		t.Errorf("Sequence incorreta: esperada 0x0005, obtida 0x%x", parsedMsg.Header.Sequence)
	}
	if string(parsedMsg.Data) != "TEST-PAYLOAD" {
		t.Errorf("Payload incorreto: esperado 'TEST-PAYLOAD', obtido '%s'", string(parsedMsg.Data))
	}
}

func TestParseMessageCorruptedChecksum(t *testing.T) {
	msg := Message{
		Header: ICMPHeader{Type: TypeEchoReply, ID: 1, Sequence: 1},
		Data:   []byte("DATA"),
	}

	raw, _ := Marshal(msg)

	// Corrompe um byte do payload de propósito
	raw[len(raw)-1] ^= 0xFF

	_, err := ParseMessage(raw)
	if err != ErrChecksumMismatch {
		t.Errorf("Esperado erro ErrChecksumMismatch para pacote corrompido, obtido %v", err)
	}
}

func TestParseMessageTooShort(t *testing.T) {
	// Contem apenas 3 bytes (O mínimo é 8)
	shortBuffer := []byte{0x00, 0x01, 0x02}
	_, err := ParseMessage(shortBuffer)
	if err != ErrBufferTooShort {
		t.Errorf("Esperado erro ErrBufferTooShort, obtido %v", err)
	}
}
