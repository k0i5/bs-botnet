// interno/tipos.go
package interno

type Registro struct {
	ID     string `json:"id"`
	SO     string `json:"so"`
	Arq    string `json:"arq"`
	Host   string `json:"host"`
	IP     string `json:"ip"`
	Versao string `json:"versao"`
}

type Tarefa struct {
	ID      string `json:"id"`
	Comando string `json:"comando"`
}

type Resultado struct {
	TarefaID string `json:"tarefa_id"`
	BotID    string `json:"bot_id"`
	Saida    string `json:"saida"`
	Erro     string `json:"erro,omitempty"`
	Duracao  int64  `json:"duracao_ms"`
}