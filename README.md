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

<div align="center">
  
| |[Home](#-ping_pongmultiping) || [Ferramentas Utilizadas](#ferramentas-utilizadas) || [Executando o Projeto](#executando-o-projeto) | | [Integrantes](#octocat-integrantes)||
|--|-- | -- | -- | -- | -- |-- |--|--|

</div>


## Ferramentas Utilizadas

Antes de começar, certifique-se de que você tenha as seguintes ferramentas instaladas em sua máquina:

- Golang (versão 1.5+)🦦
- Linux (distro utilizada foi Ubuntu, mas pode ser outras ) 🐧
- [...]

## Executando o Projeto  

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

</details>


#### Execução e simulação 

<details>

<summary> Detalhes </summary>
  

1. **Execute o servidor:**

   ```
   go run -race ./pkg/cli [Endereço a ser pingado] [127.0.0.1] [8.8.8.8]
   ```

2. **Acesse a aplicação:**

   Abra o seu navegador e digite o seguinte endereço:

   ```
   http://localhost:5000
   ```

   Agora você pode começar a utilizar a aplicação, criar, visualizar, atualizar e excluir tarefas.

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
*   <img alt="GO" height="30" width="30" src="https://github.com/gui-bus/TechIcons/blob/main/Light/GO.svg">

