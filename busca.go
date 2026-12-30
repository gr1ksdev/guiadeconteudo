package guiadeconteudo

import (
	"context"

	"encoding/json"
	"github.com/gr1ksdev/guiadeconteudo/internal/htmlparse"
	"net/url"
	"strconv"
	"sync"
)

// Buscar pesquisa filmes, séries e canais pelo termo.
func (c *Cliente) Buscar(ctx context.Context, termo string, op OpcoesBusca) ([]Item, error) {
	pagina := op.Pagina
	if pagina < 1 {
		pagina = 1
	}
	qs := url.Values{"search": {termo}, "page": {strconv.Itoa(pagina)}}
	htmlPagina, err := c.buscarPagina(ctx, "/search?"+qs.Encode())
	if err != nil {
		return nil, err
	}
	itens := c.itensDe(htmlPagina)
	if op.Tipo != "" {
		filtrados := itens[:0]
		for _, item := range itens {
			if item.Tipo == op.Tipo {
				filtrados = append(filtrados, item)
			}
		}
		itens = filtrados
	}
	if op.ComDetalhes {
		c.enriquecer(ctx, itens)
	}
	return itens, nil
}

// BuscarJSON é o Buscar já serializado em JSON indentado, pronto para
// responder numa API ou imprimir.
func (c *Cliente) BuscarJSON(ctx context.Context, termo string, op OpcoesBusca) ([]byte, error) {
	itens, err := c.Buscar(ctx, termo, op)
	if err != nil {
		return nil, err
	}
	return json.MarshalIndent(map[string]any{
		"busca":      termo,
		"total":      len(itens),
		"resultados": itens,
	}, "", "  ")
}

// Novos lista os lançamentos recentes, opcionalmente por categoria
// (vazio = tudo).
func (c *Cliente) Novos(ctx context.Context, categoria Categoria) ([]Item, error) {
	codigos := map[Categoria]int{
		NovosCanais: 1, NovosFilmes: 2, NovosEpisodios: 3, NovosSeries: 4,
	}
	caminho := "/new"
	if cod, ok := codigos[categoria]; ok {
		caminho += "?category=" + strconv.Itoa(cod)
	}
	pagina, err := c.buscarPagina(ctx, caminho)
	if err != nil {
		return nil, err
	}
	return c.itensDe(pagina), nil
}

// enriquecer preenche a sinopse de cada filme/série, em paralelo.
func (c *Cliente) enriquecer(ctx context.Context, itens []Item) {
	sem := make(chan struct{}, 6)
	var wg sync.WaitGroup
	for i := range itens {
		if itens[i].Tipo != Filme && itens[i].Tipo != Serie {
			continue
		}
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			var d *Detalhe
			var err error
			if itens[i].Tipo == Filme {
				d, err = c.Filme(ctx, itens[i].ID)
			} else {
				d, err = c.Serie(ctx, itens[i].ID)
			}
			if err == nil {
				itens[i].Sinopse = d.Sinopse
				if itens[i].Poster == "" {
					itens[i].Poster = d.Poster
				}
			}
		}(i)
	}
	wg.Wait()
}

// itensDe converte os cards crus da página nos tipos públicos.
func (c *Cliente) itensDe(pagina string) []Item {
	cards := htmlparse.Cards(pagina)
	itens := make([]Item, 0, len(cards))
	for _, card := range cards {
		itens = append(itens, Item{
			Tipo:       map[string]Tipo{"movie": Filme, "series": Serie, "channel": Canal}[card.Kind],
			Titulo:     card.Titulo,
			ID:         card.ID,
			IDNumerico: card.IDNumerico,
			URL:        c.base + card.Href,
			Poster:     card.Poster,
			Qualidade:  card.Qualidade,
			Categoria:  card.Categoria,
			Temporada:  card.Temporada,
			Episodio:   card.Episodio,
		})
	}
	return itens
}
