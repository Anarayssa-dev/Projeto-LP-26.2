<h1 align="center"> :ping_pong:{Multiping}</h1>
<div align="center">
  <strong> 🦦 ⚙️ 🌐</strong>
</div>
<div align="center">
  <b>Um projeto incrível com Golang, Ping e Conceitos de LP!</b>
</div>
<br/>

Este repositório contém um projeto desenvolvido na disciplina Linguagens de Programação em 2026.2, sob a orientação do docente Marcelo Ladeira. O principal objetivo é  aplicar conceitos de paralelismo, controle de subprograma e dentre outros correlacionados na construção de uma ferramenta de <b>"Multiping"</b> em sistemas linux utilizando Golang como linguagem principal.

Neste arquivo README, você encontrará um guia passo a passo para abrir o projeto em seu ambiente local.
[Trabalho LP em GO - Multiping no Linux ](https://youtu.be/rMD92Oowuc4?si=D6YPpN91zIKhl5B8)
<div align="center">
  
| |[Home](#-ping_pongmultiping) ||[Propósito do Sistema](#propósito-do-sistema)||[Ferramentas Utilizadas](#ferramentas-utilizadas) || [Executando o Projeto](#executando-o-projeto) | | [Integrantes](#octocat-integrantes)|| [Wiki](https://github.com/Anarayssa-dev/Projeto-LP-26.2/wiki#wiki--projeto-multiping) | | [▶️Youtube](https://youtu.be/rMD92Oowuc4?si=D6YPpN91zIKhl5B8) ||
|--|--|--|--| -- | -- | -- | -- |-- |--|--| --|--|--|--|

</div>

## Propósito do Sistema

### Premissas de projeto
- **Concorrência nativa:** goroutines permitem executar múltiplos pings simultaneamente, sem depender de bibliotecas externas para isso.
- **Simplicidade:** sintaxe enxuta facilita a implementação e manutenção do código.
- **Eficiência:** compilação nativa e baixo consumo de recursos favorecem a execução de múltiplas operações de rede.

### Domínio de aplicação
- **Aplicações de rede:** Go oferece bibliotecas nativas para resolução DNS e comunicação de rede.
- **Ferramentas CLI:** possui suporte à criação de programas executados diretamente pelo terminal, com argumentos e flags.
- **Sistemas concorrentes:** é adequada para aplicações que precisam monitorar vários hosts simultaneamente.

### Usuário característico
- **Desenvolvedores e administradores de redes:** profissionais que precisam monitorar conectividade e diagnosticar problemas de comunicação.
- **Desenvolvedores de ferramentas de infraestrutura:** usuários que valorizam desempenho, portabilidade e facilidade de manutenção.
- **Programadores que trabalham com concorrência:** pessoas que precisam executar e coordenar múltiplas tarefas simultaneamente.

## Ferramentas Utilizadas

Antes de começar, certifique-se de que você tenha as seguintes ferramentas instaladas em sua máquina:

- Go instalado e configurado.
- Sistema operacional compatível com a implementação de sockets utilizada.
- Conexão de rede para realizar consultas a hosts externos.

### Executando o Projeto  

Siga as instruções abaixo para executar o projeto em seu ambiente local:


#### Configuração do Ambiente
<details>

<summary> Detalhes </summary>
  
1. **Baixe Go**
   Acesse o site oficial https://go.dev/learn/ e verifique no terminal `Ctrl+Alt+t` a versão mais recente.
   
3. **Clone o repositório:**

   ```
   https://github.com/Anarayssa-dev/Projeto-LP-26.2.git
   ```

4. **Navegue até o diretório do projeto:**

   ```
   cd ./Projeto-LP-26.2.git
   ```

5. **Verifique as dependências:**
   Verificar se há erros nas dependencias
   ```
   go vet ./...
   ```
   depois esse:

   ```
   go build ./...
   ```

  6. **Preparação no Linux**

Para utilizar sockets ICMP sem privilégios administrativos, é necessário configurar a permissão do grupo ping no sistema.
- Para liberar o grupo para usar sem o root:
```bash
sudo sysctl -w net.ipv4.ping_group_range="0 2147483647"
sysctl net.ipv4.ping_group_range
```
- Teste com o comando:
```bash 
go run -race ./pkg/cli 127.0.0.1 8.8.8.8
```

</details>


#### Execução e simulação 

<details>

<summary> Detalhes </summary>

1. **Execução**

Na pasta principal do projeto, execute:

```bash
go run .
```

Além dos IPs e domínios alvos, o usuário pode alterar as seguintes flags:

[-f arquivo.txt]: Fornece um arquivo com alvos a serem testados.

[-t int]: Define o tempo de timeout dos pacotes enviados, em milissegundos.

[-i int]: Define o intervalo de tempo entre o envio dos pacotes, em milissegundos.

[-c int]: Define a quantidade de pacotes que serão enviados para cada IP.

2. **Execução dos testes**

Para executar os testes unitários:

```bash
go test ./...
```

Para executar os testes com o detector de condições de corrida:

```bash
go test -race ./...
```

</details>


#### Exemplos
<details>

<summary> Detalhes </summary>
  
1. **Respostas possíveis:**

   ```
   $ go run -race ./pkg/cli 127.0.0.1 8.8.8.8
    ALVO       ENDEREÇOS RESOLVIDOS  STATUS
    127.0.0.1  127.0.0.1             RESOLVIDO
    8.8.8.8    8.8.8.8               RESOLVIDO
    
    Pings
    [127.0.0.1]: FALHA | RTT: 0s
    [8.8.8.8]: FALHA | RTT: 0s
   ```

</details>

## :octocat: Integrantes
Grupo formado no projeto disciplina LP

<table>
  <tr>
    <td align="center">
      <a href="https://github.com/Anarayssa-dev" title= "Analyce Rayssa Silva Nunes">
        <img src="https://avatars.githubusercontent.com/u/271531088?s=400&u=ed3043d35b20c5791863035cf80fb2540bf97647&v=4" width="100" alt="Foto da Analyce Rayssa  no GitHub"/><br>
        <sub>
          <b> Analyce Rayssa S. Nunes | @Anarayssa-dev </b>
        </sub>
      </a>
    </td>
    <td align="center">
      <a href="https://github.com/Jhumpter" title="Perfil do João Paulo Silva Mendes no GitHub">
        <img src="https://avatars.githubusercontent.com/u/166866912?v=4" width="100" alt="Foto do João Paulo Silva Mendes no GitHub"/><br>
        <sub>
          <b>João Paulo Silva Mendes | @Jhumpter</b>
        </sub>
      </a>
    </td>
    <td align="center">
      <a href="https://github.com/Pekrio" title="Perfil do Pedro Augusto Martins dos Santos no GitHub">
        <img src="https://avatars.githubusercontent.com/u/60829399?v=4" width="100" alt="Foto do Pedro Augusto Martins dos Santos no GitHub"/><br>
        <sub>
          <b>Pedro Augusto M. dos Santos | @Pekrio </b>
        </sub>
      </a>
    </td>
    <td align="center">
      <a href="https://github.com/PedroLucas1654" title="Perfil do Pedro Lucas Alves Cesário no GitHub">
        <img src="https://avatars.githubusercontent.com/u/242047883?v=4" width="100" alt="Foto do Pedro Lucas Alves Cesário no GitHub"/><br>
        <sub>
          <b>Pedro Lucas A. Cesário | @PedroLucas1654 </b>
        </sub>
      </a>
    </td>
  </tr>
</table>

## 📚  Fontes & Recursos
* [O que é GO?](https://go.dev/doc/)
*   [Writing Ping tools using Go](https://www.sobyte.net/post/2023-05/go-ping/)
*   [Beginner's Guide to Socket Programming in Go](https://dzone.com/articles/socket-programming-in-go)

