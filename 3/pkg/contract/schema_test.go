package contract_test

import (
	"testing"

	"lab-breach-of-contract/pkg/contract"
)

// testBook é a struct de contrato compartilhada por todos os testes do pacote.
// Campos com jsonschema:"required" geram violações bloqueantes quando ausentes.
type testBook struct {
	ID    string  `json:"id"    jsonschema:"required"`
	Title string  `json:"title" jsonschema:"required"`
	Price float64 `json:"price"` // opcional: violação não-bloqueante
}

func TestRegister(t *testing.T) {
	const validJSON = `{"id":"1","title":"Go in Action","price":49.9}`

	tests := []struct {
		name     string
		register func()
	}{
		{
			name:     "tipo valor registra e habilita validação",
			register: contract.Register[testBook],
		},
		{
			name:     "tipo ponteiro desempacota e registra corretamente",
			register: contract.Register[*testBook],
		},
		{
			name:     "tipo slice desempacota e registra corretamente",
			register: contract.Register[[]testBook],
		},
		{
			name: "registro idempotente não corrompe validação subsequente",
			register: func() {
				contract.Register[testBook]()
				contract.Register[testBook]()
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.register()

			violations := contract.ValidateRaw([]byte(validJSON), &testBook{})
			if violations != nil {
				t.Errorf("expected no violations after Register, got %v", violations)
			}
		})
	}
}
