package guiadeconteudo

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

const paginaBusca = `
<article class="modern-card is-movie">
  <a class="card-main-link" href="/movie/MzQwNzI%3D">
    <img src="https://lgfp.one/RCB0" alt="duna">
    <div class='quality-indicator'>FHD</div>
  </a>
  <div class="category-tag movie"><a href="/movie?category=MzU%3D" title="Dublado">Dublado</a></div>
</article>
<article class="modern-card is-series">
  <a class="card-main-link" href="/serie/OTM4MA%3D%3D">
    <img src="https://lgfp.one/XYZ" alt="duna [l] FHD Temp: 1 - Ep: 3">
    <div class='quality-indicator'>FHD</div>
  </a>
</article>`

func clienteTeste(t *testing.T, handler http.HandlerFunc) *Cliente {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	c := New()
	c.base = srv.URL
	return c
}

func TestBuscar(t *testing.T) {
	CacheTTL = 0
	c := clienteTeste(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/search" || r.URL.Query().Get("search") != "duna" {
			t.Errorf("rota inesperada: %s", r.URL)
		}
		w.Write([]byte(paginaBusca))
	})

	itens, err := c.Buscar(context.Background(), "duna", OpcoesBusca{})
	if err != nil {
		t.Fatal(err)
	}
	if len(itens) != 2 {
		t.Fatalf("esperava 2 itens, veio %d", len(itens))
	}
	if itens[0].Tipo != Filme || itens[0].Titulo != "duna" || itens[0].Qualidade != "FHD" || itens[0].Categoria != "Dublado" {
		t.Errorf("filme errado: %+v", itens[0])
	}
	if itens[1].Tipo != Serie || itens[1].Temporada != 1 || itens[1].Episodio != 3 {
		t.Errorf("serie errada: %+v", itens[1])
	}

	soFilmes, err := c.Buscar(context.Background(), "duna", OpcoesBusca{Tipo: Filme})
	if err != nil {
		t.Fatal(err)
	}
	if len(soFilmes) != 1 {
		t.Errorf("filtro filme: esperava 1, veio %d", len(soFilmes))
	}
}

func TestFilmeDetalhe(t *testing.T) {
	CacheTTL = 0
	c := clienteTeste(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`<title>DUNA | Guia</title>
			<meta property="og:description" content="Paul Atreides em Arrakis.">
			<meta property="og:image" content="https://lgfp.one/RCB0">`))
	})
	d, err := c.Filme(context.Background(), "MzQwNzI%3D")
	if err != nil {
		t.Fatal(err)
	}
	if d.Titulo != "Duna" || d.Sinopse == "" || d.Poster == "" {
		t.Errorf("detalhe errado: %+v", d)
	}
}
