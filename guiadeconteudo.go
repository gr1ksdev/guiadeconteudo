// Package guiadeconteudo é um SDK não oficial para pesquisar filmes e
// séries no guiadeconteudo.blog e receber os resultados tipados.
//
//	cli := guiadeconteudo.New()
//	res, err := cli.Buscar(ctx, "duna", guiadeconteudo.OpcoesBusca{Tipo: guiadeconteudo.Filme})
package guiadeconteudo

import (
	"context"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

const basePadrao = "https://guiadeconteudo.blog"

// Tipo de conteúdo.
type Tipo string

const (
	Filme Tipo = "filme"
	Serie Tipo = "serie"
	Canal Tipo = "canal"
)

// Item é um resultado de busca ou de lançamentos.
type Item struct {
	Tipo      Tipo   `json:"tipo"`
	Titulo    string `json:"titulo"`
	ID        string `json:"id"`
	URL       string `json:"url"`
	Poster    string `json:"poster,omitempty"`
	Qualidade string `json:"qualidade,omitempty"`
	Categoria string `json:"categoria,omitempty"`
	// Preenchidos só em episódio.
	Temporada int `json:"temporada,omitempty"`
	Episodio  int `json:"episodio,omitempty"`
}

// Detalhe é a página de um filme ou série.
type Detalhe struct {
	Tipo    Tipo   `json:"tipo"`
	Titulo  string `json:"titulo"`
	Sinopse string `json:"sinopse,omitempty"`
	Poster  string `json:"poster,omitempty"`
	URL     string `json:"url"`
}

// OpcoesBusca filtra e pagina a busca. Zero value busca tudo, página 1.
type OpcoesBusca struct {
	Tipo   Tipo // vazio = filmes, séries e canais
	Pagina int  // 0 ou 1 = primeira
}

// Cliente fala com o site. Seguro para uso concorrente.
type Cliente struct {
	base string
	http *http.Client

	mu    sync.Mutex
	cache map[string]entradaCache
}

type entradaCache struct {
	quando time.Time
	corpo  string
}

// CacheTTL é por quanto tempo uma página fica em cache. 0 desliga.
var CacheTTL = 5 * time.Minute

// New cria um cliente com timeout de 20s.
func New() *Cliente {
	return &Cliente{
		base:  basePadrao,
		http:  &http.Client{Timeout: 20 * time.Second},
		cache: map[string]entradaCache{},
	}
}

// NewComHTTP cria um cliente com http.Client próprio (proxy, testes...).
func NewComHTTP(h *http.Client) *Cliente {
	c := New()
	c.http = h
	return c
}

func (c *Cliente) buscarPagina(ctx context.Context, caminho string) (string, error) {
	if CacheTTL > 0 {
		c.mu.Lock()
		if e, ok := c.cache[caminho]; ok && time.Since(e.quando) < CacheTTL {
			c.mu.Unlock()
			return e.corpo, nil
		}
		c.mu.Unlock()
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+caminho, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; guiadeconteudo-sdk-go)")

	resp, err := c.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("guiadeconteudo: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("guiadeconteudo: site respondeu %s", resp.Status)
	}
	corpo, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return "", err
	}
	pagina := string(corpo)

	if CacheTTL > 0 {
		c.mu.Lock()
		c.cache[caminho] = entradaCache{quando: time.Now(), corpo: pagina}
		c.mu.Unlock()
	}
	return pagina, nil
}

var (
	reCard = regexp.MustCompile(
		`(?s)class="modern-card is-(\w+)".*?href="(/(?:movie|serie|channel)/[^"]+)"` +
			`(?:.*?src="([^"]+)")?.*?alt="([^"]*)"(.*)`)
	reQualidade = regexp.MustCompile(`quality-indicator[^>]*>([^<]+)<`)
	reCategoria = regexp.MustCompile(`category-tag[^>]*>\s*<a[^>]*title="([^"]+)"`)
	reEpisodio  = regexp.MustCompile(`(?i)Temp:\s*(\d+)\s*-\s*Ep:\s*(\d+)`)
	reTitulo    = regexp.MustCompile(`<title>([^<|]+)`)
)

func limpar(s string) string {
	return strings.TrimSpace(html.UnescapeString(s))
}

func (c *Cliente) parseCards(pagina string) []Item {
	var itens []Item
	vistos := map[string]bool{}
	// Cada card é analisado no seu pedaço da página: o regex do card
	// anterior não pode engolir o cabeçalho do próximo.
	partes := strings.Split(pagina, `class="modern-card is-`)
	for _, parte := range partes[1:] {
		m := reCard.FindStringSubmatch(`class="modern-card is-` + parte)
		if m == nil {
			continue
		}
		href := html.UnescapeString(m[2])
		if vistos[href] {
			continue
		}
		vistos[href] = true

		tipo := map[string]Tipo{"movie": Filme, "series": Serie, "channel": Canal}[m[1]]
		item := Item{
			Tipo:   tipo,
			Titulo: limpar(m[4]),
			ID:     href[strings.LastIndex(href, "/")+1:],
			URL:    c.base + href,
			Poster: m[3],
		}
		if q := reQualidade.FindStringSubmatch(m[5]); q != nil {
			item.Qualidade = limpar(q[1])
		}
		if cat := reCategoria.FindStringSubmatch(m[5]); cat != nil {
			item.Categoria = limpar(cat[1])
		}
		if ep := reEpisodio.FindStringSubmatch(item.Titulo); ep != nil {
			item.Temporada, _ = strconv.Atoi(ep[1])
			item.Episodio, _ = strconv.Atoi(ep[2])
		}
		itens = append(itens, item)
	}
	return itens
}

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
	itens := c.parseCards(htmlPagina)
	if op.Tipo == "" {
		return itens, nil
	}
	filtrados := itens[:0]
	for _, item := range itens {
		if item.Tipo == op.Tipo {
			filtrados = append(filtrados, item)
		}
	}
	return filtrados, nil
}

// Categoria de lançamentos para Novos.
type Categoria string

const (
	NovosCanais    Categoria = "canais"
	NovosFilmes    Categoria = "filmes"
	NovosEpisodios Categoria = "episodios"
	NovosSeries    Categoria = "series"
)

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
	return c.parseCards(pagina), nil
}

func meta(pagina, prop string) string {
	re := regexp.MustCompile(`property="` + prop + `" content="([^"]*)"`)
	if m := re.FindStringSubmatch(pagina); m != nil {
		return limpar(m[1])
	}
	return ""
}

func (c *Cliente) detalhe(ctx context.Context, caminho string, tipo Tipo, id string) (*Detalhe, error) {
	pagina, err := c.buscarPagina(ctx, caminho+"/"+id)
	if err != nil {
		return nil, err
	}
	d := &Detalhe{
		Tipo:    tipo,
		Sinopse: meta(pagina, "og:description"),
		Poster:  meta(pagina, "og:image"),
		URL:     c.base + caminho + "/" + id,
	}
	if m := reTitulo.FindStringSubmatch(pagina); m != nil {
		d.Titulo = strings.Title(strings.ToLower(limpar(m[1])))
	}
	return d, nil
}

// Filme devolve o detalhe de um filme pelo ID vindo da busca.
func (c *Cliente) Filme(ctx context.Context, id string) (*Detalhe, error) {
	return c.detalhe(ctx, "/movie", Filme, id)
}

// Serie devolve o detalhe de uma série pelo ID vindo da busca.
func (c *Cliente) Serie(ctx context.Context, id string) (*Detalhe, error) {
	return c.detalhe(ctx, "/serie", Serie, id)
}
