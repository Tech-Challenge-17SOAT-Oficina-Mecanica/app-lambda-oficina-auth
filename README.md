# app-lambda-oficina-auth

Função serverless que autentica o cliente da oficina mecânica pelo CPF: valida o número, confere se o cliente existe e
está ativo e devolve um JWT.

> **Em construção.** Este repositório tem a estrutura, a validação do CPF e a CI. A função e o deploy seguem a RFC-003,
> em revisão na [PR #91](https://github.com/Tech-Challenge-17SOAT-Oficina-Mecanica/pos-fiap-oficina-mecanica/pull/91).

## Estrutura

| Pasta | Conteúdo | Situação |
| --- | --- | --- |
| `internal/domain` | Validação e máscara do CPF | Pronto |
| `internal/application` | Caso de uso e contratos | A fazer |
| `internal/infrastructure` | Consulta ao banco e geração do JWT | A fazer |
| `internal/presentation` | Evento da Lambda e respostas | A fazer |
| `cmd` | Composição da função | A fazer |
| `infra` | Terraform da função | A fazer |
| `tests/architecture` | Direção das dependências entre as camadas | Pronto |

## CI/CD

| Evento | O que acontece |
| --- | --- |
| Pull request | Build, testes, arquitetura e cobertura mínima de 80% |
| Merge na `homolog` ou na `main` | As mesmas validações. O deploy entra junto com o Terraform da função |

Este é o último repositório da ordem de deploy, depois de `infra-oficina-k8s`, `infra-oficina-db` e
`pos-fiap-oficina-mecanica`.

## Testes

```bash
go test ./...
```
