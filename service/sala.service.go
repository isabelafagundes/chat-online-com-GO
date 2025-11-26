package service

import "chat-online/model"

type SalaService struct {
}

func InstanciarSalaService() *SalaService {
	service := &SalaService{}
	return service
}

type SalaNaoExiste struct{}

func (erro SalaNaoExiste) Error() string {
	return "A sala não existe!"
}

func (salaService SalaService) VerificarExistencia(identificador string) (bool, error) {
	return true, nil
}

func (salaService SalaService) ObterSala(identificador string) (*model.Sala, error) {
	return nil, nil
}
