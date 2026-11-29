package icmp

import	"net"		
	
// Socket udp4 não-privilegiado: Criar um ponto de conexão de comunicação 
func SocketUDP4(addr string) (net.PacketConn, error){
	
	// Abrir a conexão do socket com o protocolo udp para somente ipv4 sem privilégio
	// Caso não consiga estabelecer um conexão não persistente, retorne nil e o tipo de erro
	conCliente, erro := net.ListenPacket("udp4", addr)
	if erro != nil { 
		return nil, erro
	}	
	
	return conCliente, nil
	
} 
