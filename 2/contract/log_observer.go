package contract

import (
	"log/slog"
)

// LogObserver é uma implementação de ContractObserver que registra violações
// via slog estruturado. Violações bloqueantes são registradas como erro;
// não bloqueantes como aviso.
type LogObserver struct {
	logger *slog.Logger
}

// NewLogObserver cria um LogObserver com o logger fornecido.
func NewLogObserver(logger *slog.Logger) *LogObserver {
	return &LogObserver{logger: logger}
}

// Notify registra cada violação com seu nível de severidade.
// É sempre chamado com todas as violações da requisição, independentemente
// de serem bloqueantes ou não.
func (o *LogObserver) Notify(violations []Violation) {
	for _, v := range violations {
		attrs := []any{
			slog.String("field", v.Field),
			slog.String("message", v.Message),
			slog.Bool("blocking", v.Blocking),
		}
		if v.Blocking {
			o.logger.Error("contract violation", attrs...)
		} else {
			o.logger.Warn("contract violation", attrs...)
		}
	}
}
