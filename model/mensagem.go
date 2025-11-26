package model

import "time"

type TipoMensagem string

const (
	TipoMensagemEntrada TipoMensagem = "ENTRADA"
	TipoMensagemSaida   TipoMensagem = "SAIDA"
	TipoMensagemSistema TipoMensagem = "SISTEMA"
	TipoMensagemCliente TipoMensagem = "CLIENTE"
)

type Mensagem struct {
	Identificador        string       `json:"identificador" validate:"required"`
	Conteudo             string       `json:"conteudo" validate:"required"`
	IdentificadorSala    string       `json:"identificadorSala" validate:"required"`
	IdentidicadorCliente string       `json:"identificadorCliente" validate:"required"`
	DataHoraEnvio        string       `json:"dataHoraEnvio" validate:"required"`
	Tipo                 TipoMensagem `json:"tipo" validate:"required"`
}

func CriarNovaMensagem(identificador string, conteudo string, identificadorSala string, identificadorCliente string, tipo TipoMensagem) *Mensagem {
	mensagem := &Mensagem{
		Identificador:        identificador,
		Conteudo:             conteudo,
		IdentificadorSala:    identificadorSala,
		IdentidicadorCliente: identificadorCliente,
		DataHoraEnvio:        time.Now().Format("2006-01-02 15:04:05"),
		Tipo:                 tipo,
	}
	return mensagem
}

func CriarNovaMensagemSistema(identificador string, conteudo string, identificadorSala string) *Mensagem {
	return CriarNovaMensagem(identificador, conteudo, identificadorSala, "", TipoMensagemSistema)
}

func CriarNovaMensagemCliente(identificador string, conteudo string, identificadorSala string, identificadorCliente string) *Mensagem {
	return CriarNovaMensagem(identificador, conteudo, identificadorSala, identificadorCliente, TipoMensagemCliente)
}

func CriarNovaMensagemEntrada(identificadorSala string, identificadorCliente string) *Mensagem {
	conteudo := identificadorCliente + " entrou na sala " + identificadorSala
	return CriarNovaMensagem("0", conteudo, identificadorSala, identificadorCliente, TipoMensagemEntrada)
}

func CriarNovaMensagemSaida(identificadorSala string, identificadorCliente string) *Mensagem {
	conteudo := identificadorCliente + " saiu da sala " + identificadorSala
	return CriarNovaMensagem("0", conteudo, identificadorSala, identificadorCliente, TipoMensagemSaida)
}
