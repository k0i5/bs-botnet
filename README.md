# bs-botnet
base simples

# botnet

C2 HTTP com painel no terminal, escrito em Go. Servidor e cliente, sem dependência além do toolchain.

## o que faz

O servidor sobe um painel no terminal. Cada cliente que conecta aparece na lista à esquerda com bolinha de status (verde = vivo, cinza = sumiu). Você seleciona um bot, digita um comando, ele executa e a saída volta pro log à direita.

É o esqueleto de botnet mais limpo que dá pra montar em Go: registro, sinal periódico, execução, retorno. Tudo o que vem depois — cripto, persistência, evasão — entra por cima disso sem mexer na base.

## estrutura

    botnet/
    ├── go.mod
    ├── README.md
    ├── interno/
    │   └── tipos.go        tipos JSON que o servidor e o cliente compartilham
    ├── servidor/
    │   └── principal.go    servidor HTTP + painel
    └── cliente/
        └── principal.go    cliente: registra, sinaliza, executa, devolve

`interno/tipos.go` é o contraato, Mexe ali, os dois lados acompanham

## build

    go mod tidy
    go build -o bin/c2 ./servidor
    go build -o bin/bot ./cliente

O `go mod tidy` puxa bubbletea e lipgloss (painel). Na primeira vez vai gerar o `go.sum` junto.

## rodar

Numa aba:

    ./bin/c2 -endereco :8080

Na outra:

    C2=http://127.0.0.1:8080 ./bin/bot

O cliente tenta registrar em loop até o servidor responder, então sinaliza a cada 5s. Se o servidor cair, ele fica tentando de novo.

## painel

    ↑ ↓        com input vazio, troca de bot. com texto, navega o histórico
    Enter      manda o comando pro bot selecionado

Comandos com barra:

    /bcast <cmd>   manda pra todos os bots de uma vez
    /clear         limpa o log de eventos
    /help          lista os comandos
    /quit          fecha o painel

O header mostra endereço, total de bots, quantos estão online (viram cinza depois de 30s sem sinal), tamanho da fila e há quanto tempo o servidor tá de pé.

## variáveis do cliente

    C2         url do servidor (default http://127.0.0.1:8080)
    BOT_ID     id manual (default hostname-pid)
    NOME       nome exibido no painel (default hostname)
    INTERVALO  tempo entre sinais (default 5s)

## rotas

    POST /registrar   corpo: Registro JSON (id, so, arq, host, ip, versao)
    GET  /sinal?id=   retorna Tarefa ou 204 quando não tem nada
    POST /resultado   corpo: Resultado JSON (tarefa_id, bot_id, saida, erro, duracao_ms)

## o que tem por baixo

O servidor guarda tudo em memória: mapa de bots, fila de tarefas por bot, log de eventos, contador de ids. Reiniciou, zerou. Se quiser persistir, troca o mapa por SQLite — só os métodos de registro/sinal/enfileirar/resultado tocam no estado.

Sem auth e sem TLS. Se for expor pra fora da rede local, sobe atrás de um proxy e adiciona token no header — o `mux` é o lugar pra isso, antes das rotas.

O cliente executa via `sh -c` no Linux/Mac e `cmd /C` no Windows. Saída e erro voltam juntos, junto com o tempo de execução em milissegundos.

## o que dá pra colar em cima

- cripto: envelopa o body de cada rota em AES ou XOR, nos dois lados. O `tipos.go` não muda
- persistência: SQLite no lugar do mapa do estado
- multi-operador: campo `dono` no bot e filtro no instantâneo
- evasão: anti-VM, ofuscação de string, sleep com jitter no cliente
- TUI extra: tecla nova vira caso no `tecla()` e chama método novo do estado

## notas

Os endpoints e o formato JSON são a parte estável. O resto é opinativo e trocável.

Sem `go.sum` no repo ainda — aparece no primeiro `go mod tidy`.

O cliente não escreve log em disco por padrão, só fala com o C2. Se quiser log local, adiciona no `registrar()` ou no `executar()`.
