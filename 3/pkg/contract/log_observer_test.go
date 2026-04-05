package contract_test

import (
	"context"
	"log/slog"
	"sync"
	"testing"

	"lab-breach-of-contract/pkg/contract"
)

// logCapture implementa slog.Handler capturando registros em memória.
// Permite inspecionar nível, mensagem e atributos sem depender de I/O.
type logCapture struct {
	mu      sync.Mutex
	entries []capturedEntry
}

type capturedEntry struct {
	level   slog.Level
	message string
	attrs   map[string]any
}

func (h *logCapture) Enabled(_ context.Context, _ slog.Level) bool { return true }

func (h *logCapture) Handle(_ context.Context, r slog.Record) error {
	attrs := make(map[string]any, r.NumAttrs())
	r.Attrs(func(a slog.Attr) bool {
		attrs[a.Key] = a.Value.Any()
		return true
	})
	h.mu.Lock()
	h.entries = append(h.entries, capturedEntry{
		level:   r.Level,
		message: r.Message,
		attrs:   attrs,
	})
	h.mu.Unlock()
	return nil
}

func (h *logCapture) WithAttrs(_ []slog.Attr) slog.Handler { return h }
func (h *logCapture) WithGroup(_ string) slog.Handler      { return h }

func TestLogObserver_Notify(t *testing.T) {
	tests := []struct {
		name       string
		group      contract.ViolationGroup
		wantCount  int
		wantLevel  slog.Level
		wantAPI    string
		wantAction string
	}{
		{
			name: "grupo vazio não gera nenhum registro",
			group: contract.ViolationGroup{
				API:        "books-api",
				Action:     "list-books",
				Violations: []contract.Violation{},
			},
			wantCount: 0,
		},
		{
			name: "violação bloqueante gera um único ERROR com api e action",
			group: contract.ViolationGroup{
				API:    "books-api",
				Action: "list-books",
				Violations: []contract.Violation{
					{Field: "id", Message: "campo obrigatório ausente", Blocking: true},
				},
			},
			wantCount:  1,
			wantLevel:  slog.LevelError,
			wantAPI:    "books-api",
			wantAction: "list-books",
		},
		{
			name: "violação não-bloqueante gera um único WARN com api e action",
			group: contract.ViolationGroup{
				API:    "books-api",
				Action: "list-books",
				Violations: []contract.Violation{
					{Field: "price", Message: "expected number", Blocking: false},
				},
			},
			wantCount:  1,
			wantLevel:  slog.LevelWarn,
			wantAPI:    "books-api",
			wantAction: "list-books",
		},
		{
			name: "mix de bloqueantes e não-bloqueantes gera um único ERROR",
			group: contract.ViolationGroup{
				API:    "books-api",
				Action: "list-books",
				Violations: []contract.Violation{
					{Field: "id",    Message: "ausente",       Blocking: true},
					{Field: "price", Message: "tipo inválido", Blocking: false},
					{Field: "title", Message: "ausente",       Blocking: true},
				},
			},
			wantCount:  1,
			wantLevel:  slog.LevelError,
			wantAPI:    "books-api",
			wantAction: "list-books",
		},
		{
			name: "apenas não-bloqueantes gera um único WARN",
			group: contract.ViolationGroup{
				API:    "inventory-api",
				Action: "get-item",
				Violations: []contract.Violation{
					{Field: "score", Message: "tipo inválido", Blocking: false},
					{Field: "tags",  Message: "tipo inválido", Blocking: false},
				},
			},
			wantCount:  1,
			wantLevel:  slog.LevelWarn,
			wantAPI:    "inventory-api",
			wantAction: "get-item",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := &logCapture{}
			obs := contract.NewLogObserver(slog.New(h))

			obs.Notify(tt.group)

			if len(h.entries) != tt.wantCount {
				t.Fatalf("log entries count = %d, want %d", len(h.entries), tt.wantCount)
			}

			if tt.wantCount == 0 {
				return
			}

			got := h.entries[0]

			if got.level != tt.wantLevel {
				t.Errorf("level = %v, want %v", got.level, tt.wantLevel)
			}
			if got.message != "contract violation" {
				t.Errorf("message = %q, want %q", got.message, "contract violation")
			}
			if v, ok := got.attrs["api"]; !ok || v != tt.wantAPI {
				t.Errorf("attr api = %v, want %q", v, tt.wantAPI)
			}
			if v, ok := got.attrs["action"]; !ok || v != tt.wantAction {
				t.Errorf("attr action = %v, want %q", v, tt.wantAction)
			}
			details, ok := got.attrs["violations"].([]map[string]any)
			if !ok {
				t.Fatalf("attr violations ausente ou tipo incorreto")
			}
			if len(details) != len(tt.group.Violations) {
				t.Errorf("violations count = %d, want %d", len(details), len(tt.group.Violations))
			}
		})
	}
}
