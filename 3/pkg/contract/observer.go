package contract

import "errors"

// ErrBlockingViolation é retornado pelo client quando uma ou mais violações
// bloqueantes são detectadas. O observer já foi notificado antes do retorno.
var ErrBlockingViolation = errors.New("contract: violação bloqueante detectada")

// Violation descreve uma incompatibilidade detectada entre o contrato esperado
// e a resposta recebida da API.
//
// Blocking indica se a ausência ou incompatibilidade do campo impede a entrega
// de valor ao cliente. Campos obrigatórios geram violações bloqueantes.
type Violation struct {
	Field    string
	Message  string
	Blocking bool
}

// ViolationGroup agrupa todas as violações detectadas em uma única chamada de API.
// API identifica o serviço externo (ex: "books-api") e Action identifica a
// operação chamada (ex: "list-books"). Permite correlacionar um evento de
// observabilidade com a origem exata da quebra de contrato.
type ViolationGroup struct {
	API        string
	Action     string
	Violations []Violation
}

// ContractObserver recebe as violações detectadas e decide como tratá-las
// (log, métrica, alerta). Recebe um ViolationGroup com todas as violações
// da chamada, tagueado com a API e a Action de origem.
type ContractObserver interface {
	Notify(group ViolationGroup)
}
