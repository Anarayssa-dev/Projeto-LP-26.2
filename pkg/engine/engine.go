package engine

import(
	"context"
    "errors"
	"fmt"
	"net"
	"os"
	"time"

	"github.com/Anarayssa-dev/Projeto-LP-26.2/pkg/icmp"
	)
	
	
//  Função que envia a requisão ICMP, recebe a resposta, calcula o RTT(tempo de ida e volta) e define um timeout do contexto
func PingSingleHost(ctx context.Context, target net.IP, seq int, timeout time.Duration) PingResult{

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
			Error:	fmt.Errorf("erro ao abrir o socket ICMP: %w", erro),
		}
	}
	
	defer conCliente.Close()

    // Desbloqueia ReadFrom imediatamente se o contexto for cancelado (Ctrl+C)
	doneRead := make(chan struct{})
	defer close(doneRead)
	go func() {
		select {
		case <-ctx.Done():
			_ = conCliente.Close()
		case <-doneRead:
		}
	}()
	
	
	// Estabeleceu conexão, gere uma mensagem Echo Request  
	
	id := os.Getpid() & 0xffff // ID compativel com a porta local
	
	pacote, erro := icmp.MarshalEchoRequest(id, seq, []byte("ping"))
	if erro != nil { 
		return PingResult{
		    Target:    target.String(),
		    Success:  false,
		    Timestamp: time.Now(),
			Error:	fmt.Errorf("erro ao enviar o pacote Echo Request: %w", erro),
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
			Error:	fmt.Errorf("erro ao enviar o pacote: %w", erro),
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
				Error:	fmt.Errorf("erro ao configurar o tempo limite da leitura: %w", erro),
			}
		}
	}

	// Leia os dados vindo do Cliente
	buffer := make([]byte, 1500)
	for {
		dadosReply, _, erro := conCliente.ReadFrom(buffer)
		
		if erro != nil { 
            if errors.Is(ctx.Err(), context.Canceled) {
				return PingResult{
					Target:    target.String(),
					Success:   false,
					Timestamp: start,
					Error:     fmt.Errorf("operação cancelada pelo usuário"),
				}
			}
			if netErr, ok := erro.(net.Error); ok && netErr.Timeout() {
				return PingResult{
					Target:    target.String(),
					Success:   false,
					Timestamp: start,
					Error:     fmt.Errorf("timeout aguardando resposta após %s: %w", timeout, erro),
				}
			}

			return PingResult{
				Target:    target.String(),
				Success:   false,
				Timestamp: start,
				Error:     fmt.Errorf("erro ao ler resposta ICMP: %w", erro),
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

