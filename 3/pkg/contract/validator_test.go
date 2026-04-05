package contract_test

import (
	"testing"

	"lab-breach-of-contract/pkg/contract"
)

func init() {
	// Registra o schema uma única vez antes de todos os testes deste arquivo.
	contract.Register[testBook]()
}

func TestValidateRaw(t *testing.T) {
	type wantViolation struct {
		field    string
		blocking bool
	}

	tests := []struct {
		name           string
		raw            []byte
		target         any
		wantViolations []wantViolation
	}{
		{
			name:           "tipo não registrado retorna nil sem validar",
			raw:            []byte(`{"foo":"bar"}`),
			target:         &struct{ Foo string }{},
			wantViolations: nil,
		},
		{
			name:           "objeto com todos os campos válidos não gera violações",
			raw:            []byte(`{"id":"1","title":"Go","price":49.9}`),
			target:         &testBook{},
			wantViolations: nil,
		},
		{
			name:           "campo opcional ausente não gera violação",
			raw:            []byte(`{"id":"1","title":"Go"}`),
			target:         &testBook{},
			wantViolations: nil,
		},
		{
			name:           "campos extras ignorados por AllowAdditionalProperties",
			raw:            []byte(`{"id":"1","title":"Go","unknown":"x"}`),
			target:         &testBook{},
			wantViolations: nil,
		},
		{
			name:   "JSON malformado gera violação bloqueante em _root",
			raw:    []byte(`{not valid`),
			target: &testBook{},
			wantViolations: []wantViolation{
				{field: "_root", blocking: true},
			},
		},
		{
			name:   "raw nil gera violação bloqueante em _root",
			raw:    nil,
			target: &testBook{},
			wantViolations: []wantViolation{
				{field: "_root", blocking: true},
			},
		},
		{
			name:   "campo obrigatório ausente gera violação bloqueante",
			raw:    []byte(`{"title":"Go"}`),
			target: &testBook{},
			wantViolations: []wantViolation{
				{field: "id", blocking: true},
			},
		},
		{
			name:   "dois campos obrigatórios ausentes geram duas violações bloqueantes",
			raw:    []byte(`{}`),
			target: &testBook{},
			wantViolations: []wantViolation{
				{blocking: true},
				{blocking: true},
			},
		},
		{
			name:   "tipo errado em campo obrigatório gera violação bloqueante",
			raw:    []byte(`{"id":123,"title":"Go"}`),
			target: &testBook{},
			wantViolations: []wantViolation{
				{field: "id", blocking: true},
			},
		},
		{
			name:   "tipo errado em campo opcional gera violação não-bloqueante",
			raw:    []byte(`{"id":"1","title":"Go","price":"not-a-number"}`),
			target: &testBook{},
			wantViolations: []wantViolation{
				{field: "price", blocking: false},
			},
		},
		{
			name:           "array vazio não gera violações",
			raw:            []byte(`[]`),
			target:         &[]testBook{},
			wantViolations: nil,
		},
		{
			name:           "array com todos os elementos válidos não gera violações",
			raw:            []byte(`[{"id":"1","title":"Go"},{"id":"2","title":"Rust","price":59.9}]`),
			target:         &[]testBook{},
			wantViolations: nil,
		},
		{
			name:   "elemento inválido em array inclui índice no campo da violação",
			raw:    []byte(`[{"id":"1","title":"Go"},{"title":"Rust"}]`),
			target: &[]testBook{},
			wantViolations: []wantViolation{
				{field: "[1].id", blocking: true},
			},
		},
		{
			name:   "JSON malformado em array gera violação bloqueante em _root",
			raw:    []byte(`[not valid`),
			target: &[]testBook{},
			wantViolations: []wantViolation{
				{field: "_root", blocking: true},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := contract.ValidateRaw(tt.raw, tt.target)

			if len(got) != len(tt.wantViolations) {
				t.Fatalf("violations count = %d, want %d\ngot: %+v", len(got), len(tt.wantViolations), got)
			}

			for i, want := range tt.wantViolations {
				// Para casos com múltiplos campos obrigatórios ausentes, a ordem
				// depende da mensagem do validator; verificamos apenas Blocking.
				if want.field != "" && got[i].Field != want.field {
					t.Errorf("[%d] Field = %q, want %q", i, got[i].Field, want.field)
				}
				if got[i].Blocking != want.blocking {
					t.Errorf("[%d] Blocking = %v, want %v", i, got[i].Blocking, want.blocking)
				}
			}
		})
	}
}
