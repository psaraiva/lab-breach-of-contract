package contract

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

// ErrBlockingViolation é retornado quando uma ou mais violações bloqueantes são
// detectadas. O observer já foi notificado antes do retorno do erro.
var ErrBlockingViolation = errors.New("contract: violação bloqueante detectada")

// ContractAwareClient é um wrapper sobre *http.Client que intercepta toda resposta
// HTTP, valida o contrato do JSON recebido e reporta violações via ContractObserver.
//
// Política de resposta:
//   - Todas as violações (bloqueantes e não bloqueantes) são sempre enviadas ao observer.
//   - Se houver violações bloqueantes, o fluxo é interrompido e ErrBlockingViolation
//     é retornado antes da deserialização.
//   - Se houver apenas violações não bloqueantes, o fluxo continua normalmente.
type ContractAwareClient struct {
	http     *http.Client
	observer ContractObserver
}

// NewContractAwareClient cria um ContractAwareClient com o observer injetado.
func NewContractAwareClient(observer ContractObserver) *ContractAwareClient {
	return &ContractAwareClient{
		http:     &http.Client{},
		observer: observer,
	}
}

// GetJSON realiza um GET no endpoint, valida o contrato do []byte recebido
// contra o tipo de target e, se não houver violações bloqueantes, deserializa
// o resultado em target.
func (c *ContractAwareClient) GetJSON(url string, target any) error {
	resp, err := c.http.Get(url)
	if err != nil {
		return fmt.Errorf("http get %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("http get %s: status %d", url, resp.StatusCode)
	}

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("leitura do body %s: %w", url, err)
	}

	violations := ValidateRaw(raw, target)

	if len(violations) > 0 {
		// observer recebe todas as violações, bloqueantes e não bloqueantes
		c.observer.Notify(violations)

		for _, v := range violations {
			if v.Blocking {
				return fmt.Errorf("%w: campo=%s motivo=%s", ErrBlockingViolation, v.Field, v.Message)
			}
		}
	}

	if err := json.Unmarshal(raw, target); err != nil {
		return fmt.Errorf("deserialização %s: %w", url, err)
	}

	return nil
}
