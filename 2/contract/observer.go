package contract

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

// ContractObserver recebe as violações detectadas e decide como tratá-las
// (log, métrica, alerta). É notificado de todas as violações independentemente
// de serem bloqueantes ou não.
type ContractObserver interface {
	Notify(violations []Violation)
}
