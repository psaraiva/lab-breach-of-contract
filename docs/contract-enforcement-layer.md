# Contract Enforcement Layer — Indicação de Uso

Documentação das abordagens selecionadas para implementação da camada de fiscalização de contrato no BFF.

---

## Contexto

O BFF consome diversas APIs internas cujos contratos podem ser alterados sem aviso prévio. A camada de fiscalização atua entre o `[]byte` bruto da resposta da API e a deserialização para a struct tipada, detectando violações antes que dados incorretos ou ausentes se propaguem para o cliente.

```
Handler → Client → HTTP call → []byte raw → [Fiscalização] → struct → Handler
```

---

## Sugestão 2 — Decorator sobre o client HTTP com Observer injetado

### Visão geral

Um wrapper ao redor do client HTTP intercepta toda resposta antes de retorná-la ao client específico de cada API. O wrapper recebe no construtor uma interface `ContractObserver`, responsável por reportar as violações detectadas. A validação ocorre automaticamente, sem intervenção manual em cada client.

```
ContractAwareClient (wrapper)
    ├── intercepta []byte da resposta
    ├── valida raw JSON vs struct esperada
    └── reporta violações via ContractObserver (interface)
```

### Quando usar

- Quando a prioridade é **centralização e padronização** do ponto de fiscalização.
- Quando a estratégia de observabilidade pode variar por ambiente (log local em dev, alerting em produção) e precisa ser desacoplada do mecanismo de validação.
- Quando há múltiplos clients HTTP no BFF e não é viável inserir chamadas de validação manuais em cada um.
- Quando se deseja que a fiscalização seja **transparente para a lógica de negócio** — handlers e orquestradores não precisam saber que ela existe.

### Fluxo de responsabilidades

| Componente | Responsabilidade |
|---|---|
| `ContractAwareClient` | Intercepta a resposta HTTP, aciona o validador e delega ao observer |
| Validador interno | Compara o `[]byte` com a struct esperada via reflexão |
| `ContractObserver` (interface) | Recebe a violação e decide o que fazer com ela |
| Implementação do Observer | Log estruturado, métrica, alerta — configurado fora do wrapper |

### Política de resposta à violação

O wrapper **não interrompe o fluxo por padrão**. A resposta segue para deserialização normalmente. O observer é notificado de forma assíncrona ou síncrona, conforme a implementação.

A decisão de fail fast deve ser centralizada no observer ou em uma política configurável no wrapper — não espalhada pelos clients.

### Pontos de atenção

- A validação interna usa reflexão: considerar cache do mapeamento de campos por tipo para reduzir custo por chamada.
- O observer deve ser thread-safe se operar de forma concorrente.
- Novos clients devem ser instanciados obrigatoriamente com o wrapper — considerar factory ou convenção de construção para evitar deriva.

### Complexidade de implementação

| Etapa | Complexidade |
|---|---|
| Interface `ContractObserver` e contrato de violação | Baixa |
| Wrapper `ContractAwareClient` | Baixa |
| Validador por reflexão (raw JSON vs struct) | Média |
| Implementação do observer (log estruturado) | Baixa |
| Migração dos clients existentes | Média (proporcional ao número de clients) |

**Complexidade geral: Média**

---

## Sugestão 3 — JSON Schema gerado a partir das structs

### Visão geral

Em tempo de inicialização da aplicação, um JSON Schema é gerado automaticamente para cada struct de resposta. A validação do `[]byte` bruto ocorre contra esse schema antes do `json.Unmarshal`. As structs continuam sendo a fonte única da verdade — o schema é um artefato derivado, não mantido manualmente.

```
Startup
    └── gera JSON Schema para cada struct de resposta

Por chamada
    ├── recebe []byte da API
    ├── valida contra JSON Schema correspondente
    ├── reporta violações via observer
    └── prossegue com json.Unmarshal normalmente
```

### Quando usar

- Quando a precisão da validação é crítica: campos obrigatórios, tipos específicos, formatos, valores de enum, intervalos numéricos.
- Quando os schemas gerados precisam ser **compartilhados com os times das APIs consumidas** — como contrato formal exportável.
- Quando há necessidade de validação de estruturas profundamente aninhadas que a reflexão simples não cobre com fidelidade.
- Como evolução da Sugestão 2: substituir o validador interno por reflexão pelo validador baseado em schema, mantendo o wrapper e o observer intactos.

### Fluxo de responsabilidades

| Componente | Responsabilidade |
|---|---|
| Gerador de schema | Deriva JSON Schema das structs Go na inicialização |
| Registro de schemas | Mapeia tipo Go → JSON Schema em memória |
| Validador | Valida `[]byte` contra o schema registrado para aquela struct |
| `ContractObserver` | Recebe violações (mesmo contrato da Sugestão 2) |

### Struct tags relevantes para enriquecimento do schema

As structs podem ser anotadas para enriquecer o schema gerado além do que o tipo Go expressa:

| Tag | Efeito no schema |
|---|---|
| `jsonschema:"required"` | Marca o campo como obrigatório |
| `jsonschema:"enum=a,b,c"` | Restringe valores permitidos |
| `jsonschema:"minimum=0"` | Valor mínimo para numéricos |
| `jsonschema:"format=date-time"` | Formato esperado para strings |

Estas anotações vivem na struct — a fonte da verdade permanece única.

### Pontos de atenção

- Tipos `interface{}` e `any` nas structs geram schemas permissivos — evitar nesses campos ou anotar explicitamente.
- Tipos customizados que implementam `json.Unmarshaler` podem não ser refletidos corretamente no schema gerado — requer revisão caso a caso.
- O custo de validação por schema é maior que reflexão simples; avaliar impacto em endpoints de alta frequência.
- Schemas devem ser gerados e validados em testes de build para detectar regressões na geração.

### Complexidade de implementação

| Etapa | Complexidade |
|---|---|
| Geração de schema (biblioteca externa) | Baixa |
| Registro de schemas na inicialização | Baixa |
| Validação do `[]byte` contra schema | Baixa (biblioteca externa) |
| Anotação das structs existentes | Média (proporcional ao número de structs) |
| Tratamento de tipos customizados | Média/Alta (caso a caso) |
| Integração com observer (mesmo da Sugestão 2) | Baixa |

**Complexidade geral: Média/Alta**

---

## Comparativo entre as abordagens

| Critério | Sugestão 2 (Decorator + Reflexão) | Sugestão 3 (JSON Schema) |
|---|---|---|
| Ponto de validação | Pré-unmarshal | Pré-unmarshal |
| Fonte da verdade | Struct Go | Struct Go (schema é derivado) |
| Precisão da validação | Média — presença e tipo básico | Alta — required, enum, formato, intervalo |
| Dependências externas | Nenhuma | 2 bibliotecas (geração + validação) |
| Exportável como contrato formal | Não diretamente | Sim (JSON Schema é padrão da indústria) |
| Custo por chamada | Médio (reflexão com cache) | Médio/Alto (validação de schema) |
| Complexidade de implantação | Média | Média/Alta |
| Compatibilidade com tipos customizados | Boa | Requer atenção |

---

## Trajetória recomendada

As duas abordagens são complementares, não excludentes.

**Fase 1 — Sugestão 2**
Implementar o wrapper com validação por reflexão e o observer. Cobre o problema central com complexidade controlada e sem dependências externas. Valida presença de campos e incompatibilidades de tipo básicas.

**Fase 2 — Sugestão 3 (evolução)**
Substituir o validador interno por reflexão pelo validador baseado em JSON Schema gerado das structs. O wrapper e o observer permanecem intactos — apenas o mecanismo de validação evolui. Adotar quando a precisão da Fase 1 se mostrar insuficiente ou quando houver demanda por exportação formal dos contratos.

Esta trajetória segue o princípio de entregar valor incremental sem reescrever o que já funciona.
