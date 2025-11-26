package model

import (
	"sync"
	"time"
)

type Sala struct {
	Identificador    string              `json:"identificador" validate:"required"`
	Nome             string              `json:"nome" validate:"required"`
	Clientes         map[string]*Cliente `json:"clientes"`
	Historico        []Mensagem          `json:"historico"`
	RegistrarCliente chan *Cliente
	RemoverCliente   chan *Cliente
	EnviarMensagem   chan Mensagem
	DataCriacao      string     `json:"dataCriacao" validate:"required"`
	UltimaAtividade  string     `json:"ultimaAtividade" validate:"required"`
	mutex            sync.Mutex //Assegura que apenas uma goroutine acesse a sala por vez
}

func CriarNovaSala(identificador string, nome string, dataCriacao string, ultimaAtividade string) *Sala {
	sala := &Sala{
		Identificador:    identificador,
		Nome:             nome,
		Clientes:         make(map[string]*Cliente),
		Historico:        make([]Mensagem, 0),
		RegistrarCliente: make(chan *Cliente),
		RemoverCliente:   make(chan *Cliente),
		EnviarMensagem:   make(chan Mensagem),
	}
	return sala
}

func (sala *Sala) RegistrarClienteSala(cliente *Cliente) {
	sala.mutex.Lock()
	defer sala.mutex.Unlock()
	sala.Clientes[cliente.Identificador] = cliente
	mensagemSaida := CriarNovaMensagemEntrada(sala.Identificador, cliente.Identificador)
	if mensagemSaida != nil {
		sala.EnviarMensagemSala(*mensagemSaida)
	}
	sala.atualizarUltimaAtividade()
}

func (sala *Sala) RemoverClienteSala(identificadorCliente string) {
	sala.mutex.Lock()
	defer sala.mutex.Unlock()
	cliente := sala.Clientes[identificadorCliente]

	if sala.Clientes[cliente.Identificador] != nil {
		close(cliente.EnviarMensagem)
		delete(sala.Clientes, cliente.Identificador)
		mensagemSaida := CriarNovaMensagemSaida(sala.Identificador, identificadorCliente)
		if mensagemSaida != nil {
			sala.EnviarMensagemSala(*mensagemSaida)
		}
	}

	sala.atualizarUltimaAtividade()
}

func (sala *Sala) EnviarMensagemSala(mensagem Mensagem) {
	sala.mutex.Lock()
	defer sala.mutex.Unlock()
	sala.adicionarMensagemHistorico(mensagem)
	sala.enviarParaClientes(mensagem)
	sala.atualizarUltimaAtividade()
}

func (sala *Sala) EnviarHistoricoMensagens() {
	sala.mutex.Lock()
	defer sala.mutex.Unlock()

	if len(sala.Historico) == 0 {
		return
	}

	for _, mensagem := range sala.Historico {
		sala.enviarParaClientes(mensagem)
	}
}

func (sala *Sala) enviarParaClientes(mensagem Mensagem) {
	for _, cliente := range sala.Clientes {
		select {
		case cliente.EnviarMensagem <- mensagem:
		default:
			sala.RemoverCliente <- cliente
		}
	}
}

func (sala *Sala) adicionarMensagemHistorico(mensagem Mensagem) {
	sala.Historico = append(sala.Historico, mensagem)
}

func (sala *Sala) atualizarUltimaAtividade() {
	sala.UltimaAtividade = time.Now().Format("2006-01-02 15:04:05")
}
