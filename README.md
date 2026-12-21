# kvcache

Cache chave-valor em memória escrito em Go, construído com TDD como projeto de estudo.

Hoje o pacote `internal/store` guarda pares `string → string` com `Set` e `Get`. O plano é chegar a uma API HTTP com TTL, LRU, acesso concorrente e métricas.

## Rodar

```bash
go run ./cmd/kvcache
go test ./... -v
```

## Estrutura

```
cmd/kvcache/       ponto de entrada
internal/store/    o Store e os testes
```
