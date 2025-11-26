package model

import (
	"github.com/gorilla/websocket"
	"time"
)

type Cliente struct {
	Identificador     string         `json:"identificador" validate:"required"`
	Nome              string         `json:"nome" validate:"required"`
	CanalComunicacao  websocket.Conn //Conexão websocket do cliente
	EnviarMensagem    chan Mensagem  //Canal de comunicação para enviar mensagens
	IdentificadorSala string         `json:"identificadorSala" validate:"required"`
}

func CriarNovoCliente(identificador string, nome string, canalComunicacao websocket.Conn, identificadorSala string) *Cliente {
	cliente := &Cliente{
		Identificador:     identificador,
		Nome:              nome,
		CanalComunicacao:  canalComunicacao,
		EnviarMensagem:    make(chan Mensagem),
		IdentificadorSala: identificadorSala,
	}
	return cliente
}

func (cliente *Cliente) EnviarMensagemCliente() {
	//ticker -> Mecanismo de temporização que dispara eventos em intervalos regulares no Go
	ticker := time.NewTicker(54 * time.Second)
	defer func() {
		ticker.Stop()
		cliente.CanalComunicacao.Close()
	}()

	for {
		//canais retornam dois valores, o conteúdo da mensagem e um booleano que indica se o canal está aberto ou fechado
		select {
		case mensagem, estaAberto := <-cliente.EnviarMensagem:
			if !estaAberto {
				//Se o canal estiver fechado, a conexão é encerrada
				cliente.CanalComunicacao.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			//SetWriteDeadline -> Define um prazo para a escrita da mensagem, caso o prazo seja excedido, a conexão é encerrada
			cliente.CanalComunicacao.SetWriteDeadline(time.Now().Add(10 * time.Second))

			//Escreve a mensagem no canal de comunicação
			if erro := cliente.CanalComunicacao.WriteJSON(mensagem); erro != nil {
				return
			}

		//Esse case é executado aos disparos do ticker (54 segundos), evitando que a conexão seja encerrada por inatividade
		case <-ticker.C:
			//Se o prazo para a escrita da mensagem for excedido, a conexão é encerrada
			cliente.CanalComunicacao.SetWriteDeadline(time.Now().Add(10 * time.Second))
			//Envia um ping para manter a conexão ativa
			if erro := cliente.CanalComunicacao.WriteMessage(websocket.PingMessage, nil); erro != nil {
				return
			}
		}
	}

}

/**
  func (c *Cliente) Escrever() {
  	ticker := time.NewTicker(54 * time.Second)
  	defer func() {
  		ticker.Stop()
  		c.Conexao.Close()
  	}()

  	for {
  		select {
  		case mensagem, ok := <-c.EnviarMsg:
  			// Se o canal foi fechado
  			if !ok {
  				c.Conexao.WriteMessage(websocket.CloseMessage, []byte{})
  				return
  			}

  			c.Conexao.SetWriteDeadline(time.Now().Add(10 * time.Second))

  			// Enviar a mensagem como JSON
  			if err := c.Conexao.WriteJSON(mensagem); err != nil {
  				log.Printf("Erro ao escrever mensagem: %v", err)
  				return
  			}

  		case <-ticker.C:
  			// Enviar ping para manter a conexão ativa
  			c.Conexao.SetWriteDeadline(time.Now().Add(10 * time.Second))
  			if err := c.Conexao.WriteMessage(websocket.PingMessage, nil); err != nil {
  				return
  			}
  		}
  	}
  }
*/
