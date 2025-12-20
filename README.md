# Go REST API – Personalidades

API REST escrita em **Go**, utilizando **Gorm** e **PostgreSQL**, organizada em camadas seguindo uma arquitetura idiomática para Go (handlers, services e repositories).

Este projeto foi desenvolvido com foco em **boas práticas**, separação de responsabilidades e clareza arquitetural, sendo ideal para estudo e como item de portfólio.

---

## 📌 Tecnologias utilizadas

- **Go**
- **Gorm** (ORM)
- **PostgreSQL**
- **Gorilla Mux**
- **Docker & Docker Compose**
- **Postman** (para testes das requisições HTTP)

---

## 📂 Estrutura do projeto

```text
go-exercicio-rest-api
├── cmd/
│   └── api/
│       └── main.go
├── internal/
│   ├── database/
│   │   └── db.go
│   ├── model/
│   │   └── personalidade.go
│   ├── repository/
│   │   └── personalidade_repository.go
│   ├── service/
│   │   └── personalidade_service.go
│   └── http/
│       ├── handlers/
│       │   └── personalidade_handler.go
│       └── routes.go
├── middleware/
│   └── middleware.go
├── migration/
│   └── docker-database-initial.sql
├── docker-compose.yml
└── README.md
```

---

## 🧱 Arquitetura (visão geral)

O projeto **não utiliza o MVC clássico**.  
Em vez disso, adota uma separação **idiomática em Go**, focada em responsabilidades bem definidas.

### 🔹 Handler (HTTP)

- Responsável apenas por HTTP
- Converte request e response
- Não contém regras de negócio

### 🔹 Service (Regras de negócio)

- Centraliza validações e regras do domínio
- Orquestra chamadas ao repository
- Retorna erros de domínio claros

### 🔹 Repository (Persistência)

- Isola o acesso ao banco de dados
- Encapsula o uso do Gorm
- Não contém lógica de negócio

### 🔹 Model

- Representa a entidade do domínio
- Não conhece banco nem HTTP

### 🔁 Fluxo típico

```pgsql
HTTP → Handler → Service → Repository → Database
```

---

## ✅ Regras de negócio implementadas

- Nome é obrigatório
- História deve ter no mínimo 10 caracteres
- Dados são normalizados (`strings.TrimSpace`)
- Erros de domínio padronizados (`ErrNotFound`, `ErrNomeObrigatorio`, etc.)

Essas regras ficam **exclusivamente no service**, mantendo o handler e o repository simples.

---

## 🔌 Endpoints disponíveis

| Método | Endpoint                      | Descrição               |
|--------|-------------------------------|-------------------------|
| GET    | `/api/personalidades`         | Lista todas             |
| GET    | `/api/personalidades/{id}`    | Busca por ID            |
| POST   | `/api/personalidades`         | Cria nova               |
| PUT    | `/api/personalidades/{id}`    | Atualiza existente      |
| DELETE | `/api/personalidades/{id}`    | Remove                  |

---

## 📮 Exemplos de requisições

### Criar nova personalidade
POST /api/personalidades

Body (JSON):
```json
{
  "nome": "Exemplo",
  "historia": "Uma história com pelo menos 10 caracteres"
}
```

### Atualizar personalidade
PUT /api/personalidades/{id}

Body (JSON):
```json
{
  "nome": "Novo nome",
  "historia": "Nova história válida"
}
```

---

## 🐳 Executando com Docker

### 1️⃣ Subir banco de dados

```bash
docker-compose up -d
```

Isso irá subir:

- PostgreSQL
- pgAdmin
- Executar o script inicial de migração

---

### 2️⃣ Rodar a API

```bash
go run cmd/api/main.go
```

O servidor será iniciado em:

``` arduino
http://localhost:8000
```

---

## 🎯 Objetivo do projeto

- Praticar Go para APIs REST
- Aplicar arquitetura limpa e idiomática
- Evitar MVC clássico
- Separar regras de negócio de infraestrutura
- Utilizar Gorm de forma controlada
- Servir como base para integração com frontend (Node.js, React, etc.)

---

## 🔗 Integrações

Este backend foi projetado para ser consumido por um frontend separado (ex.: Node.js), **mantendo backend e frontend como projetos independentes**.
