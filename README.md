# short-url-golang-learning

Projeto de estudo: um encurtador de URLs escrito em Go. O objetivo principal não é o encurtador em si, mas usá-lo como pretexto para entender na prática os mecanismos da linguagem (ponteiros, interfaces, tratamento de erros, structs, generics) e conceitos de arquitetura que costumo aplicar em outras linguagens, como:

- Integração com banco de dados (PostgreSQL via GORM, com migrations automáticas);
- Organização em **arquitetura hexagonal** (ports & adapters): as regras de negócio (`domain`, `usecases`) não conhecem detalhes de infraestrutura (Gin, GORM), e dependem apenas de interfaces (`application/services`), que são implementadas nas camadas de infra (`infra/orm`, `infra/services`);
- Middleware centralizado de tratamento de erros no Gin;
- Testes automatizados (unitários e de integração) cobrindo usecases, validators, handlers e o repositório.

## Stack

- Go 1.25
- Gin (HTTP)
- GORM + PostgreSQL
- go-playground/validator

## Rodando localmente

```bash
docker-compose up -d   # sobe o Postgres
go run ./src           # sobe a API em :8080
```

## Endpoints disponíveis

### Criar uma URL encurtada

```bash
curl --request POST \
  --url http://localhost:8080/url/create \
  --header 'Content-Type: application/json' \
  --data '{
    "longUrl": "https://exemplo.com.br/caminho/bem/longo"
}'
```

### Buscar uma URL

```bash
curl --request GET \
  --url http://localhost:8080/url/find \
  --header 'Content-Type: application/json' \
  --data '{
    "id": "uuid-retornado-na-criacao"
}'
```

> O `find` também aceita `longUrl` ou `shortUrl` no lugar de `id`.
