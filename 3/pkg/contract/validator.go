package contract

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"

	jsvalidate "github.com/santhosh-tekuri/jsonschema/v5"
)

// ValidateRaw valida o []byte bruto contra o JSON Schema registrado para o tipo
// de target. Se nenhum schema estiver registrado para o tipo, retorna nil (sem
// validação). target deve ser um ponteiro para uma struct ou para um slice de
// structs.
func ValidateRaw(raw []byte, target any) []Violation {
	t := reflect.TypeOf(target)
	entry, ok := lookupSchema(t)
	if !ok {
		return nil
	}

	trimmed := strings.TrimSpace(string(raw))
	if strings.HasPrefix(trimmed, "[") {
		return validateArray(raw, entry)
	}
	return validateSingle(raw, entry)
}

// validateSingle valida um único objeto JSON contra o schema.
func validateSingle(raw []byte, entry schemaEntry) []Violation {
	var instance any
	if err := json.Unmarshal(raw, &instance); err != nil {
		return []Violation{{
			Field:    "_root",
			Message:  "JSON inválido: " + err.Error(),
			Blocking: true,
		}}
	}

	if err := entry.compiled.Validate(instance); err != nil {
		var ve *jsvalidate.ValidationError
		if errors.As(err, &ve) {
			return extractViolations(ve, entry.requiredFields)
		}
		return []Violation{{Field: "_root", Message: err.Error(), Blocking: true}}
	}
	return nil
}

// validateArray valida cada elemento de um array JSON contra o schema.
func validateArray(raw []byte, entry schemaEntry) []Violation {
	var arr []json.RawMessage
	if err := json.Unmarshal(raw, &arr); err != nil {
		return []Violation{{
			Field:    "_root",
			Message:  "JSON inválido: " + err.Error(),
			Blocking: true,
		}}
	}

	var all []Violation
	for i, elem := range arr {
		for _, v := range validateSingle(elem, entry) {
			v.Field = fmt.Sprintf("[%d].%s", i, v.Field)
			all = append(all, v)
		}
	}
	return all
}

// extractViolations percorre a árvore de erros do santhosh-tekuri/jsonschema,
// coletando as folhas (erros sem sub-causas) e mapeando para []Violation.
func extractViolations(ve *jsvalidate.ValidationError, required map[string]bool) []Violation {
	var violations []Violation
	collectLeafErrors(ve, required, &violations)
	return violations
}

func collectLeafErrors(ve *jsvalidate.ValidationError, required map[string]bool, out *[]Violation) {
	if len(ve.Causes) == 0 {
		kw := lastPathSegment(ve.AbsoluteKeywordLocation)

		if kw == "required" {
			// A keyword "required" reporta campos ausentes no objeto pai.
			// A mensagem contém os nomes dos campos: "missing properties: 'id', 'name'"
			for _, field := range parseMissingFields(ve.Message) {
				*out = append(*out, Violation{
					Field:    field,
					Message:  "campo obrigatório ausente",
					Blocking: true,
				})
			}
			return
		}

		field := strings.TrimPrefix(ve.InstanceLocation, "/")
		if field == "" {
			field = "_root"
		}

		*out = append(*out, Violation{
			Field:    field,
			Message:  ve.Message,
			Blocking: required[field],
		})
		return
	}

	for _, cause := range ve.Causes {
		collectLeafErrors(cause, required, out)
	}
}

// lastPathSegment retorna o último segmento de um caminho separado por "/".
// Usado para extrair o nome da keyword de um AbsoluteKeywordLocation.
func lastPathSegment(s string) string {
	parts := strings.Split(s, "/")
	return parts[len(parts)-1]
}

// parseMissingFields extrai nomes de campos de uma mensagem de erro de required.
// Formato esperado: "missing properties: 'id', 'name'"
func parseMissingFields(msg string) []string {
	var fields []string
	rest := msg
	for {
		start := strings.Index(rest, "'")
		if start < 0 {
			break
		}
		rest = rest[start+1:]
		end := strings.Index(rest, "'")
		if end < 0 {
			break
		}
		fields = append(fields, rest[:end])
		rest = rest[end+1:]
	}
	if len(fields) == 0 {
		fields = append(fields, "_required")
	}
	return fields
}
