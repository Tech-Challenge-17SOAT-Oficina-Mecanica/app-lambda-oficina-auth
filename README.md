# app-lambda-oficina-auth

Função serverless que autentica o cliente da oficina mecânica pelo CPF: valida o número, confere se o cliente existe e
está ativo e devolve um JWT.

> **Em construção.** Este repositório tem só a organização e a CI. O código da função e o deploy seguem a RFC-003,
> em revisão na [PR #91](https://github.com/Tech-Challenge-17SOAT-Oficina-Mecanica/pos-fiap-oficina-mecanica/pull/91).

## CI/CD

| Evento | O que acontece |
| --- | --- |
| Pull request | Valida os workflows. Quando houver código Go: build, testes e cobertura mínima de 80% |
| Merge na `homolog` ou na `main` | As mesmas validações. O deploy entra junto com o Terraform da função |

Este é o último repositório da ordem de deploy, depois de `infra-oficina-k8s`, `infra-oficina-db` e
`pos-fiap-oficina-mecanica`.
