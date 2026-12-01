package engine

import(
	"context"
	"net"
	"time"
	"os"

	"github.com/Anarayssa-dev/Projeto-LP-26.2/pkg/icmp"
	)
	
	
//  Função que envia a requisão ICMP, recebe a resposta, calcula o RTT(tempo de ida e volta) e define um timeout do contexto
func PingSingleHost(ctx context.Context, target net.IP, timeout time.Duration) PingResult{

	// Definir um tempo limite para o subcontexto
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	// Abrir a conexão do socket com o endereço local 
	conCliente, erro := icmp.SocketICMP4("0.0.0.0")
	if erro != nil { 
		return PingResult{
		    Target:    target.String(),
		    Success:  false,
		    Timestamp: time.Now(),
		}
	}
	
	defer conCliente.Close()
	
	
	// Estabeleceu conexão, gere uma mensagem Echo Request  
	
	id := os.Getpid() & 0xffff // ID compativel com a porta local
	seq := 1
	
	pacote, erro := icmp.MarshalEchoRequest(id, seq, []byte("ping"))
	if erro != nil { 
		return PingResult{
		    Target:    target.String(),
		    Success:  false,
		    Timestamp: time.Now(),
		}
	}
	
	// Endereço de destino para ipv4
	addrCliente := &net.UDPAddr{IP: target}
	
	// Ping: Enviar uma mensagem ICMP e iniciar o time
	start := time.Now()
	
	_, erro = conCliente.WriteTo(pacote, addrCliente)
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
	buffer := make([]byte, 1500)
	for {
		dadosReply, _, erro := conCliente.ReadFrom(buffer)
		
		if erro != nil { 
			return PingResult{
			    Target:    target.String(),
			    Success:  false,
			    Timestamp: start,
			}
			
		}
		
		// Parsing do pacotes ICMP
		_, seqReply, _, erro := icmp.ParseEchoReply(buffer[:dadosReply])
		
		// Se não for um Echo Reply, continue até o deadline
		if erro != nil ||  seqReply != seq { continue } 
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

