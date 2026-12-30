package guiadeconteudo

import (
	"context"

	"encoding/json"
	"github.com/gr1ksdev/guiadeconteudo/internal/htmlparse"
	"strings"
)

// Filme devolve o detalhe de um filme pelo ID vindo da busca.
func (c *Cliente) Filme(ctx context.Context, id string) (*Detalhe, error) {
	return c.detalhe(ctx, "/movie", Filme, id)
}

// Serie devolve o detalhe de uma série pelo ID vindo da busca.
func (c *Cliente) Serie(ctx context.Context, id string) (*Detalhe, error) {
	return c.detalhe(ctx, "/serie", Serie, id)
}

// FilmeJSON e SerieJSON devolvem o detalhe já em JSON indentado.
func (c *Cliente) FilmeJSON(ctx context.Context, id string) ([]byte, error) {
	d, err := c.Filme(ctx, id)
	if err != nil {
		return nil, err
	}
	return json.MarshalIndent(d, "", "  ")
}

func (c *Cliente) SerieJSON(ctx context.Context, id string) ([]byte, error) {
	d, err := c.Serie(ctx, id)
	if err != nil {
		return nil, err
	}
	return json.MarshalIndent(d, "", "  ")
}

func (c *Cliente) detalhe(ctx context.Context, caminho string, tipo Tipo, id string) (*Detalhe, error) {
	pagina, err := c.buscarPagina(ctx, caminho+"/"+id)
	if err != nil {
		return nil, err
	}
	d := &Detalhe{
		Tipo:       tipo,
		IDNumerico: htmlparse.IDNumerico(id),
		Sinopse:    htmlparse.Meta(pagina, "og:description"),
		Poster:     htmlparse.Meta(pagina, "og:image"),
		URL:        c.base + caminho + "/" + id,
	}
	if titulo := htmlparse.Titulo(pagina); titulo != "" {
		d.Titulo = strings.Title(strings.ToLower(titulo))
	}
	return d, nil
}
