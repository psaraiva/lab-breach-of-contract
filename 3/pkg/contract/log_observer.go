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

// Notify registra todas as violações do grupo em um único evento de log,
// tagueado com api e action de origem. Nível ERROR se qualquer violação for
// bloqueante, WARN caso todas sejam não-bloqueantes. Grupos vazios são ignorados.
func (o *LogObserver) Notify(group ViolationGroup) {
	if len(group.Violations) == 0 {
		return
	}

	hasBlocking := false
	for _, v := range group.Violations {
		if v.Blocking {
			hasBlocking = true
			break
		}
	}

	details := make([]map[string]any, len(group.Violations))
	for i, v := range group.Violations {
		details[i] = map[string]any{
			"field":    v.Field,
			"message":  v.Message,
			"blocking": v.Blocking,
		}
	}

	attrs := []any{
		slog.String("api", group.API),
		slog.String("action", group.Action),
		slog.Any("violations", details),
	}

	if hasBlocking {
		o.logger.Error("contract violation", attrs...)
	} else {
		o.logger.Warn("contract violation", attrs...)
	}
}
