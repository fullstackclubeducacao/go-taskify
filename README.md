# Taskify

API RESTful para gerenciamento de tarefas desenvolvida em Go, seguindo princípios de Clean Architecture.

## Tecnologias

- **Go** 1.25.3
- **Arquitetura**: Clean Architecture
- **Armazenamento**: In-memory (sem banco de dados externo)
- **Dependência externa**: `github.com/google/uuid`

## Estrutura do Projeto

```
taskify/
├── internal/
│   ├── domain/        # Entidades e interfaces do domínio
│   ├── handler/       # Handlers HTTP (controllers)
│   ├── middleware/    # Middleware de autenticação
│   ├── usecase/       # Regras de negócio
│   └── helpers/       # Utilitários para respostas HTTP
├── repository/        # Implementações de repositório (in-memory)
├── pkg/
│   └── errors/        # Erros centralizados da aplicação
├── main.go            # Ponto de entrada
├── go.mod
└── go.sum
```

## Funcionalidades

### Usuários
- Cadastro com email e senha
- Login com geração de token

### Tarefas
- Criar tarefa
- Listar todas as tarefas do usuário
- Atualizar título da tarefa
- Marcar como concluída
- Desmarcar como concluída
- Deletar tarefa

## Endpoints da API

### Rotas Públicas

| Método | Endpoint | Descrição |
|--------|----------|-----------|
| POST | `/users` | Criar novo usuário |
| POST | `/login` | Autenticar usuário |
| GET | `/health` | Health check |

### Rotas Protegidas (requer autenticação)

| Método | Endpoint | Descrição |
|--------|----------|-----------|
| GET | `/tasks` | Listar tarefas do usuário |
| POST | `/tasks` | Criar nova tarefa |
| PUT | `/tasks/{id}` | Atualizar título da tarefa |
| PATCH | `/tasks/{id}/complete` | Marcar tarefa como concluída |
| PATCH | `/tasks/{id}/incomplete` | Desmarcar tarefa como concluída |
| DELETE | `/tasks/{id}` | Deletar tarefa |

## Autenticação

A API utiliza autenticação via Bearer Token. Após o login, o token retornado deve ser enviado no header das requisições protegidas:

```
Authorization: Bearer {token}
```

## Como Executar

```bash
# Clonar o repositório
git clone <repo-url>
cd taskify

# Executar a aplicação
go run main.go
```

O servidor iniciará na porta **8080**.

## Exemplos de Uso

### Criar usuário

```bash
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"email": "usuario@email.com", "password": "senha123"}'
```

### Login

```bash
curl -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d '{"email": "usuario@email.com", "password": "senha123"}'
```

### Criar tarefa

```bash
curl -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer {token}" \
  -d '{"title": "Minha primeira tarefa"}'
```

### Listar tarefas

```bash
curl http://localhost:8080/tasks \
  -H "Authorization: Bearer {token}"
```

### Marcar tarefa como concluída

```bash
curl -X PATCH http://localhost:8080/tasks/{id}/complete \
  -H "Authorization: Bearer {token}"
```

### Deletar tarefa

```bash
curl -X DELETE http://localhost:8080/tasks/{id} \
  -H "Authorization: Bearer {token}"
```

## Arquitetura

O projeto segue os princípios de **Clean Architecture**:

- **Domain**: Entidades de negócio (`User`, `Task`) e interfaces de repositório
- **Use Cases**: Regras de negócio e orquestração
- **Handlers**: Adaptadores HTTP para entrada/saída
- **Repository**: Implementação de persistência de dados

## Melhorias Futuras

- [ ] Implementar hash de senhas (bcrypt)
- [ ] Substituir token simples por JWT
- [ ] Adicionar persistência com banco de dados (PostgreSQL/MySQL)
- [ ] Implementar testes unitários e de integração
- [ ] Adicionar documentação Swagger/OpenAPI
