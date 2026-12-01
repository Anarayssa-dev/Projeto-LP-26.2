package engine

import (
	"context"
	"net"
	"sync"
	"time"
)

// Função
func MultiPing(ctx context.Context, targets []net.IP, resultsChan chan<- PingResult, times int, delay time.Duration, timeout time.Duration){
	
	defer close(resultsChan)
	
	// Usando sync.WaitGroup para ter uma espera pra cada goroutines
	var wg sync.WaitGroup
	
	for i:=0;i<times;i++{
		// Criando uma goroutine para cada IP e enviar os resultados pelo canal
		for _, target := range targets {
			// Verificar o ctx.Done() em caso de Ctrl+C antes de iterar
			if ctx.Err() != nil {break}
			
			wg.Add(1)   // Incrementar o contador wg
			
			go func(ip net.IP, seq int) {
				defer wg.Done()  // Decrementa o contador
				
				pingReply := PingSingleHost(ctx, ip, seq, timeout) 
				select{
					// Fechar o resultsChan depois do processo das goroutine e verificar o ctx.Done() em caso de Ctrl+C
					case resultsChan <- pingReply: 
					case <- ctx.Done():
				}
			}(target, i+1)
		}
		if i != times-1{
			select {
			case <-time.After(delay):
			case <-ctx.Done():
				break
			}
		}
	}
	
	// Espere cada chamada
	wg.Wait()
}
