package icmp

import "testing"

func TestCallUDP_Pass(t *testing.T ){
	conCliente, erro := SocketICMP4("0.0.0.0")
	if erro != nil { 
		t.Fatalf("Sem conexão, erro %v ", erro) 
	}
	// fechar conexão
	
	defer conCliente.Close()
	t.Logf("Socket conectado no endereço: %s ", conCliente.LocalAddr())
	
}

func TestCallUDP_Fail(t *testing.T ){
	conCliente, erro := SocketICMP4("endereco_invalido")

	if erro == nil {
		if conCliente != nil { defer conCliente.Close()}
		
		t.Fatalf("[Teste Invalidado] Erro não esperado, o socket não deveria conectar no endereço: %v ", erro)
	}
	
	if conCliente != nil{ 
		defer conCliente.Close()
		t.Errorf("[Teste Invalido] Erro não esperado, a conexão deveria ser nil, mas recebeu: %v", conCliente)
	}

	t.Logf("[Teste Valido] Erro esperado %v ", erro)

}

