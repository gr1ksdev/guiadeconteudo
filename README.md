# guiadeconteudo — SDK em Go

SDK não oficial para pesquisar filmes e séries no
[guiadeconteudo.blog](https://guiadeconteudo.blog), direto do teu
programa Go, sem depender da API em Python. Zero dependências.

## Uso

```go
package main

import (
	"context"
	"fmt"

	gc "github.com/gr1ksdev/guiadeconteudo"
)

func main() {
	cli := gc.New()

	// Busca geral (filmes, séries e canais)
	itens, err := cli.Buscar(context.Background(), "duna", gc.OpcoesBusca{})
	if err != nil {
		panic(err)
	}
	for _, item := range itens {
		fmt.Println(item.Tipo, item.Titulo, item.Qualidade, item.URL)
	}

	// Só filmes, página 2
	filmes, _ := cli.Buscar(context.Background(), "duna",
		gc.OpcoesBusca{Tipo: gc.Filme, Pagina: 2})

	// Detalhe pelo ID que veio na busca
	detalhe, _ := cli.Filme(context.Background(), filmes[0].ID)
	fmt.Println(detalhe.Titulo, detalhe.Sinopse)

	// Lançamentos
	novos, _ := cli.Novos(context.Background(), gc.NovosFilmes)
	_ = novos
}
```

## O que tem

- `Buscar(ctx, termo, OpcoesBusca{Tipo, Pagina})` → `[]Item`
- `Filme(ctx, id)` / `Serie(ctx, id)` → `*Detalhe` (título, sinopse, pôster)
- `Novos(ctx, categoria)` → lançamentos
- `Item` traz tipo, título, ID, URL, pôster, qualidade, categoria e,
  em episódio, temporada e episódio
- Cache em memória de 5 minutos (`gc.CacheTTL = 0` desliga)
- Cliente seguro para uso concorrente, `context.Context` em tudo

## Testar

```bash
go test ./...
go run ./examples/busca duna
```

Para usar em outro projeto, copia a pasta ou publica no GitHub e
`go get github.com/gr1ksdev/guiadeconteudo`.
