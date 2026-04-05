package contract

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"sync"
)

type fieldMeta struct {
	JSONName string
	Kind     reflect.Kind
	Required bool         // true quando a tag contract:"required" está presente
	ElemType reflect.Type // não-nil apenas para Kind == Struct ou Slice/Array de Struct
}

// schemaCache evita reflexão repetida para o mesmo tipo.
var schemaCache sync.Map // map[reflect.Type][]fieldMeta

// extractFieldMeta percorre os campos exportados da struct e extrai metadados
// de nome JSON, kind, obrigatoriedade e tipo do elemento (para recursão).
//
// Ciclos são interrompidos via sentinel: LoadOrStore registra uma entrada vazia
// antes de processar os campos. Se o mesmo tipo aparecer durante a recursão,
// o segundo Load retorna o sentinel (slice vazio) e a recursão para.
func extractFieldMeta(t reflect.Type) []fieldMeta {
	for t.Kind() == reflect.Ptr || t.Kind() == reflect.Slice {
		t = t.Elem()
	}

	if t.Kind() != reflect.Struct {
		return nil
	}

	// sentinel de ciclo: registra entrada vazia antes de processar.
	// Se o tipo já está em cache (ou em processamento), retorna imediatamente.
	sentinel := []fieldMeta{}
	if actual, loaded := schemaCache.LoadOrStore(t, sentinel); loaded {
		return actual.([]fieldMeta)
	}

	var fields []fieldMeta
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)

		jsonTag := f.Tag.Get("json")
		jsonName := strings.SplitN(jsonTag, ",", 2)[0]
		if jsonName == "" {
			jsonName = f.Name
		}
		if jsonName == "-" {
			continue
		}

		// desempacota ponteiros até o tipo concreto do campo
		ft := f.Type
		for ft.Kind() == reflect.Ptr {
			ft = ft.Elem()
		}

		kind := ft.Kind()

		// resolve ElemType para Struct e Slice/Array de Struct
		var elemType reflect.Type
		switch kind {
		case reflect.Struct:
			elemType = ft
		case reflect.Slice, reflect.Array:
			et := ft.Elem()
			for et.Kind() == reflect.Ptr {
				et = et.Elem()
			}
			if et.Kind() == reflect.Struct {
				elemType = et
			}
		}

		contractTag := f.Tag.Get("contract")
		required := strings.Contains(contractTag, "required")

		fields = append(fields, fieldMeta{
			JSONName: jsonName,
			Kind:     kind,
			Required: required,
			ElemType: elemType,
		})
	}

	schemaCache.Store(t, fields)
	return fields
}

// validateObject compara um objeto JSON decodificado contra os metadados da struct.
// Campos ausentes ou nulos em campos obrigatórios geram violações bloqueantes.
// Incompatibilidades de tipo em qualquer campo geram violações com Blocking
// herdado da obrigatoriedade do campo.
// Para campos do tipo Struct ou Slice-de-Struct, recursiona nos elementos filhos.
//
// Pontos de parada da recursão:
//   - f.ElemType == nil: campo não é struct nem slice-de-struct, não recursiona
//   - kindCompatible falhou: tipo errado, violação reportada, não recursiona no valor incorreto
//   - extractFieldMeta retorna vazio: struct sem campos exportados ou ciclo detectado via sentinel
func validateObject(obj map[string]any, fields []fieldMeta) []Violation {
	var violations []Violation

	for _, f := range fields {
		val, present := obj[f.JSONName]

		if !present || val == nil {
			if f.Required {
				violations = append(violations, Violation{
					Field:    f.JSONName,
					Message:  "campo obrigatório ausente ou nulo",
					Blocking: true,
				})
			}
			// campo opcional ausente não gera violação
			continue
		}

		if !kindCompatible(val, f.Kind) {
			violations = append(violations, Violation{
				Field:    f.JSONName,
				Message:  fmt.Sprintf("tipo incompatível: esperado %s, recebido %T", f.Kind, val),
				Blocking: f.Required,
			})
			// tipo incompatível: não recursiona em valor de tipo errado
			continue
		}

		// recursão em struct aninhada
		if f.Kind == reflect.Struct && f.ElemType != nil {
			if nested, ok := val.(map[string]any); ok {
				nestedFields := extractFieldMeta(f.ElemType)
				for _, v := range validateObject(nested, nestedFields) {
					v.Field = f.JSONName + "." + v.Field
					violations = append(violations, v)
				}
			}
		}

		// recursão em slice/array de structs
		if (f.Kind == reflect.Slice || f.Kind == reflect.Array) && f.ElemType != nil {
			if arr, ok := val.([]any); ok {
				nestedFields := extractFieldMeta(f.ElemType)
				for i, elem := range arr {
					if nested, ok := elem.(map[string]any); ok {
						for _, v := range validateObject(nested, nestedFields) {
							v.Field = fmt.Sprintf("%s[%d].%s", f.JSONName, i, v.Field)
							violations = append(violations, v)
						}
					}
				}
			}
		}
	}

	return violations
}

// kindCompatible verifica se o valor decodificado pelo encoding/json é compatível
// com o Kind esperado. O decoder padrão representa todos os números como float64.
func kindCompatible(val any, kind reflect.Kind) bool {
	switch kind {
	case reflect.String:
		_, ok := val.(string)
		return ok
	case reflect.Float32, reflect.Float64:
		_, ok := val.(float64)
		return ok
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		_, ok := val.(float64) // inteiros chegam como float64 via json.Unmarshal
		return ok
	case reflect.Bool:
		_, ok := val.(bool)
		return ok
	case reflect.Map, reflect.Struct:
		_, ok := val.(map[string]any)
		return ok
	case reflect.Slice, reflect.Array:
		_, ok := val.([]any)
		return ok
	}
	return true
}

// ValidateRaw valida o []byte bruto contra os campos da struct apontada por target.
// target deve ser um ponteiro para uma struct ou para um slice de structs.
// Retorna todas as violações encontradas, bloqueantes e não bloqueantes.
func ValidateRaw(raw []byte, target any) []Violation {
	t := reflect.TypeOf(target)
	fields := extractFieldMeta(t)

	trimmed := strings.TrimSpace(string(raw))
	if strings.HasPrefix(trimmed, "[") {
		var arr []map[string]any
		if err := json.Unmarshal(raw, &arr); err != nil {
			return []Violation{{
				Field:    "_root",
				Message:  "JSON inválido: " + err.Error(),
				Blocking: true,
			}}
		}
		var all []Violation
		for i, obj := range arr {
			for _, v := range validateObject(obj, fields) {
				v.Field = fmt.Sprintf("[%d].%s", i, v.Field)
				all = append(all, v)
			}
		}
		return all
	}

	var obj map[string]any
	if err := json.Unmarshal(raw, &obj); err != nil {
		return []Violation{{
			Field:    "_root",
			Message:  "JSON inválido: " + err.Error(),
			Blocking: true,
		}}
	}
	return validateObject(obj, fields)
}
