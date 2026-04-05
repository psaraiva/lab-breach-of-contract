package contract

import (
	"bytes"
	"encoding/json"
	"reflect"
	"sync"

	invopop "github.com/invopop/jsonschema"
	jsvalidate "github.com/santhosh-tekuri/jsonschema/v5"
)

type schemaEntry struct {
	compiled       *jsvalidate.Schema
	requiredFields map[string]bool
}

// registry mapeia reflect.Type → schemaEntry em memória.
// Populado na inicialização via Register.
var registry sync.Map

// Register gera e armazena o JSON Schema para o tipo T.
// Deve ser chamado uma vez por tipo no startup da aplicação, antes de qualquer
// chamada HTTP. Entra em pânico se a geração ou compilação do schema falhar,
// pois indica uma configuração inválida que não deve alcançar produção.
func Register[T any]() {
	var zero T
	base := reflect.TypeOf(&zero).Elem()
	for base.Kind() == reflect.Ptr || base.Kind() == reflect.Slice {
		base = base.Elem()
	}

	// Gera o schema a partir do tipo elemento desempacotado, garantindo que
	// Register[T], Register[*T] e Register[[]T] produzam sempre o mesmo schema
	// de objeto único — independente de como o tipo foi parametrizado.
	basePtr := reflect.New(base).Interface()

	r := &invopop.Reflector{
		// Apenas campos com jsonschema:"required" são marcados como obrigatórios.
		// Sem esta opção, invopop marca todos os campos não-ponteiro como required.
		RequiredFromJSONSchemaTags: true,
		// O BFF consome apenas parte do contrato da API — campos não mapeados
		// na struct são irrelevantes e não devem gerar violação.
		AllowAdditionalProperties: true,
	}
	schema := r.Reflect(basePtr)

	schemaBytes, err := json.Marshal(schema)
	if err != nil {
		panic("contract: falha ao serializar schema para " + base.Name() + ": " + err.Error())
	}

	requiredFields := collectRequired(schema)

	compiler := jsvalidate.NewCompiler()
	url := "schema://" + base.Name() + ".json"
	if err := compiler.AddResource(url, bytes.NewReader(schemaBytes)); err != nil {
		panic("contract: falha ao registrar schema para " + base.Name() + ": " + err.Error())
	}
	compiled, err := compiler.Compile(url)
	if err != nil {
		panic("contract: falha ao compilar schema para " + base.Name() + ": " + err.Error())
	}

	registry.Store(base, schemaEntry{
		compiled:       compiled,
		requiredFields: requiredFields,
	})
}

// collectRequired extrai os nomes dos campos obrigatórios do schema gerado.
// O invopop gera um schema com $ref apontando para $defs/<Tipo>; os campos
// required vivem dentro da definição, não na raiz.
func collectRequired(schema *invopop.Schema) map[string]bool {
	required := make(map[string]bool)
	for _, f := range schema.Required {
		required[f] = true
	}
	for _, def := range schema.Definitions {
		for _, f := range def.Required {
			required[f] = true
		}
	}
	return required
}

// lookupSchema retorna o schemaEntry registrado para o tipo apontado por t.
// Desempacota ponteiros e slices até encontrar o tipo base.
func lookupSchema(t reflect.Type) (schemaEntry, bool) {
	for t.Kind() == reflect.Ptr || t.Kind() == reflect.Slice {
		t = t.Elem()
	}
	v, ok := registry.Load(t)
	if !ok {
		return schemaEntry{}, false
	}
	return v.(schemaEntry), true
}
