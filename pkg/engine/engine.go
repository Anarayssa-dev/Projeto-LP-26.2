package engine

import(
	"context"
	"net"
	"time"

	"github.com/Anarayssa-dev/Projeto-LP-26.2/pkg/icmp"
	)
	
	
func PingSingleHost(ctx context.Context, target net.IP) PingResult{
	return PingSingleWithPort(ctx, target, 33434)
}
		
//  Função que envia a requisão ICMP, recebe a resposta, calcula o RTT(tempo de ida e volta) e define um timeout do contexto
func PingSingleWithPort(ctx context.Context, target net.IP, port int) PingResult{

	// Definir um tempo limite para o subcontexto
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	// Abrir a conexão do socket com o endereço local 
	conCliente, erro := icmp.SocketUDP4("0.0.0.0:0")
	
	if erro != nil { 
		return PingResult{
		    Target:    target.String(),
		    Success:  false,
		    Timestamp: time.Now(),
		}
	}
	
	defer conCliente.Close()
	
	
	// Estabeleceu conexão, gere uma mensagem Echo Request   
	msg := icmp.Message{
		Header: icmp.ICMPHeader{
			Type :    8,  // Tipo da mensagem Echo Request 
			Code:     0,  // Código da mensagem
			Checksum: 0,  // Auto explicativo
			ID:       1 ,// Identificador
			Sequence: 1, // Numero da sequencia do pacote,
		},
		
		Data: []byte("ping"),
	}
	
	// Preparar a mensagem para o Ping, em caso de erro, retorne o tipo de erro e feche a conexão
	dados, erro := icmp.Marshal(msg)
	if erro != nil { 
		return PingResult{
		    Target:    target.String(),
		    Success:  false,
		    Timestamp: time.Now(),
		}
	}
	
	// Endereço de destino com a porta 0 para ipv4
	addrCliente := &net.UDPAddr{IP: target, Port: port}
	
	// Ping: Enviar uma mensagem ICMP e iniciar o time
	start := time.Now()
	
	_, erro = conCliente.WriteTo(dados, addrCliente)
	if erro != nil { 
		return PingResult{
		    Target:    target.String(),
		    Success:  false,
		    Timestamp: start,
		}
	}
	
	// Definir o tempo de espera da resposta para evitar ser indefinidamente
	deadline, ok := ctx.Deadline()
	
	if ok {
		erro = conCliente.SetReadDeadline(deadline)
		
		if erro != nil { 
			return PingResult{
			    Target:    target.String(),
			    Success:  false,
			    Timestamp: start,
			}
		}
	}

	// Leia os dados vindo do Cliente
	buffer := make([]byte, 1024)
	for {
		dadosReply, _, erro := conCliente.ReadFrom(buffer)
		
		if erro != nil { 
			return PingResult{
			    Target:    target.String(),
			    Success:  false,
			    Timestamp: start,
			}
			
		}
		
		// Parsing ICMP packets
		msgReply, erro := icmp.ParseMessage(buffer[:dadosReply])
		
		// Se não for um Echo Reply, continue até o deadline
		if erro != nil || msgReply.Header.Type != icmp.TypeEchoReply { continue } 
		
		// Tempo de ida e volta
		duracao := time.Since(start)
		
		// return 
		return PingResult{
		    Target:    target.String(),
		    RTT:       duracao,
		    Success:   true,
		    Timestamp: start,
		}
	}
}

