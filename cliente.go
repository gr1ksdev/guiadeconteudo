// Package guiadeconteudo é um SDK não oficial para pesquisar filmes e
// séries no guiadeconteudo.blog e receber os resultados em JSON ou
// tipados.
//
//	cli := guiadeconteudo.New()
//	saida, err := cli.BuscarJSON(ctx, "duna",
//		guiadeconteudo.OpcoesBusca{ComDetalhes: true})
package guiadeconteudo

import (
	"context"

	"fmt"
	"github.com/gr1ksdev/guiadeconteudo/internal/cache"
	"io"
	"net/http"
	"strings"
	"time"
)

const basePadrao = "https://guiadeconteudo.blog"

// Doer é quem faz as requisições HTTP. *http.Client satisfaz a
// interface; nos testes dá para injetar um fake.
type Doer interface {
	Do(req *http.Request) (*http.Response, error)
}

// Cliente fala com o site. Seguro para uso concorrente.
// As dependências entram pelo construtor, via Opcao.
type Cliente struct {
	base      string
	http      Doer
	userAgent string
	cache     *cache.Paginas
}

// Opcao configura o Cliente na criação (injeção de dependências).
type Opcao func(*Cliente)

// ComHTTP injeta o cliente HTTP (proxy, timeout próprio, fake...).
func ComHTTP(d Doer) Opcao {
	return func(c *Cliente) { c.http = d }
}

// ComBaseURL troca o endereço do site (testes, espelho...).
func ComBaseURL(base string) Opcao {
	return func(c *Cliente) { c.base = strings.TrimRight(base, "/") }
}

// ComCacheTTL define por quanto tempo uma página fica em cache.
// Zero desliga o cache.
func ComCacheTTL(ttl time.Duration) Opcao {
	return func(c *Cliente) { c.cache.TTL = ttl }
}

// ComUserAgent troca o User-Agent das requisições.
func ComUserAgent(ua string) Opcao {
	return func(c *Cliente) { c.userAgent = ua }
}

// New cria um cliente com os padrões: timeout de 20s e cache de
// 5 minutos. Passe Opcoes para injetar dependências.
func New(opcoes ...Opcao) *Cliente {
	c := &Cliente{
		base:      basePadrao,
		http:      &http.Client{Timeout: 20 * time.Second},
		userAgent: "Mozilla/5.0 (compatible; guiadeconteudo-sdk-go)",
		cache:     cache.Novo(5 * time.Minute),
	}
	for _, op := range opcoes {
		op(c)
	}
	return c
}

// NewComHTTP cria um cliente com http.Client próprio.
// Atalho para New(ComHTTP(h)).
func NewComHTTP(h *http.Client) *Cliente {
	return New(ComHTTP(h))
}

// buscarPagina faz GET num caminho do site, com cache.
func (c *Cliente) buscarPagina(ctx context.Context, caminho string) (string, error) {
	if pagina, ok := c.cache.Get(caminho); ok {
		return pagina, nil
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+caminho, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", c.userAgent)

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
	c.cache.Set(caminho, pagina)
	return pagina, nil
}
