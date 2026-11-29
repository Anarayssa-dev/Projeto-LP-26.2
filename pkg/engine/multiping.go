package engine 

import (
	"net"
	"context"
	"sync"
	)

func MultiPing(ctx context.Context, targets []net.IP, resultsChan chan<- PingResult){
	MultiPingWithPort(ctx, targets, resultsChan, 33434)
}


// Função 
func MultiPingWithPort(ctx context.Context, targets []net.IP, resultsChan chan<- PingResult, port int){
	
	defer close(resultsChan)
	
	// Usando sync.WaitGroup para ter uma espera pra cada goroutines
	var wg sync.WaitGroup
	
	// Criando uma goroutine para cada IP e enviar os resultados pelo canal
	for _, target := range targets {
		// Verificar o ctx.Done() em caso de Ctrl+C antes de iterar
		if ctx.Err() != nil {break}
		// Incrementar o contador wg
		wg.Add(1) 
		
		go func(ip net.IP) {
			// Decrementa o contador
			defer wg.Done() 
			pingReply := PingSingleWithPort(ctx, ip, port) 
			select{
				// Fechar o resultsChan depois do processo das goroutine e verificar o ctx.Done() em caso de Ctrl+C
				case resultsChan <- pingReply: 
				case <- ctx.Done():
			}
		}(target)
	}
	// Espere cada chamada
	wg.Wait()
}
