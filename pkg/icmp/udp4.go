package icmp

import	xicmp "golang.org/x/net/icmp"		
	
// Socket udp4 não-privilegiado: Criar um ponto de conexão de comunicação 
func SocketICMP4(addr string) (*xicmp.PacketConn, error){
	
	// Abrir a conexão do socket com o protocolo udp para somente ipv4 sem privilégio
	// Caso não consiga estabelecer um conexão não persistente, retorne nil e o tipo de erro
	conCliente, erro := xicmp.ListenPacket("udp4", addr)
	if erro != nil { 
		return nil, erro
	}	
	
	return conCliente, nil
	
} 
