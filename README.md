# Todo Golang

API REST simples de tarefas (todos) feita em Go puro, sem frameworks externos. O objetivo do projeto é didático: praticar os conceitos fundamentais de uma aplicação web idiomática em Go.

## Como rodar

```bash
go run ./cmd/api
```

Servidor sobe em `http://localhost:8003`.

## Endpoints

| Método | Rota          | Descrição              |
|--------|---------------|------------------------|
| GET    | `/todos`      | Lista todos os todos   |
| GET    | `/todos/{id}` | Busca um todo pelo ID  |
| POST   | `/todos`      | Cria um todo           |
| PUT    | `/todos/{id}` | Atualiza título/status |
| DELETE | `/todos/{id}` | Remove um todo         |

Exemplo:

```bash
curl -X POST http://localhost:8003/todos -d '{"title":"Estudar Go"}'
curl http://localhost:8003/todos
curl -X PUT http://localhost:8003/todos/1 -d '{"title":"Estudar Go","done":true}'
curl -X DELETE http://localhost:8003/todos/1
```

## Conceitos praticados

### 1. Layout padrão de projeto Go (`cmd/` + `internal/`)

- `cmd/api/` contém o `main.go` — o ponto de entrada do binário. Se houvesse outro binário (ex.: CLI, worker), entraria como `cmd/cli/`.
- `internal/` é uma pasta especial reconhecida pelo compilador: pacotes dentro dela **só podem ser importados pelo próprio módulo**. Isso impede que código externo dependa de detalhes internos.

### 2. Separação em camadas

Mesmo num projeto pequeno, há divisão clara de responsabilidades dentro de `internal/todo/`:

- `todo.go` — a **entidade** (`struct Todo`) com tags JSON.
- `store.go` — a **camada de persistência** (in-memory por enquanto). Expõe `Create`, `Get`, `List`, `Update`, `Delete`.
- `handler.go` — a **camada HTTP**. Traduz request/response e delega regra ao `Store`.

Trocar o `Store` por um Postgres no futuro não exige mexer no handler.

### 3. Roteamento nativo do Go 1.22+

O `net/http.ServeMux` ganhou suporte a método e path params:

```go
mux.HandleFunc("GET /todos/{id}", h.Get)
```

E `r.PathValue("id")` extrai o parâmetro. Não precisa de `gorilla/mux` nem `chi` pra um CRUD básico.

### 4. Injeção de dependência manual

O `Handler` recebe o `Store` no construtor (`NewHandler(store)`) em vez de criar internamente. Isso facilita testes (basta passar um store fake) e deixa explícita a dependência.

### 5. Erros como valores (`errors.Is`)

O `Store` retorna `ErrNotFound` (uma `var` exportada criada com `errors.New`). O handler compara com `errors.Is(err, ErrNotFound)` para decidir entre 404 e 500. É o padrão idiomático em Go para sinalizar erros tipados sem exceptions.

### 6. Encoding/decoding de JSON

- `json.NewDecoder(r.Body).Decode(&input)` lê o corpo da request direto em uma struct anônima.
- `json.NewEncoder(w).Encode(data)` serializa a resposta.
- As tags `json:"campo"` na struct `Todo` controlam o nome dos campos no payload.

### 7. Status HTTP corretos

Cada operação devolve o status semanticamente certo:
- `201 Created` ao criar
- `200 OK` ao listar/buscar/atualizar
- `204 No Content` ao deletar
- `400 Bad Request` para ID inválido ou JSON malformado
- `404 Not Found` quando o recurso não existe
- `422 Unprocessable Entity` quando o payload é válido mas o conteúdo não (ex.: título vazio)

### 8. Ponteiros vs valores

- `*Store` e `*Handler` são passados como ponteiro porque guardam estado mutável (o map de todos, o contador `nextID`).
- `Todo` é retornado por valor — é um dado pequeno e imutável da perspectiva do chamador.

## Próximos passos sugeridos

- Substituir o `Store` em memória por um banco real (SQLite ou Postgres) mantendo a mesma interface.
- Adicionar testes (`store_test.go`, `handler_test.go` com `httptest`).
- Extrair uma `interface Store` para permitir mock nos testes do handler.
- Validação de input mais rica (tamanho máximo do título, etc).
