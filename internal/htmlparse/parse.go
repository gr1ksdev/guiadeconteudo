// Package htmlparse extrai os dados das páginas do site.
// É interno: quem usa o SDK só vê os tipos públicos.
package htmlparse

import (
	"encoding/base64"
	"html"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

// Card é um resultado cru da página, antes de virar guiadeconteudo.Item.
type Card struct {
	Kind       string // movie, series ou channel
	Href       string
	ID         string
	IDNumerico int64
	Titulo     string
	Poster     string
	Qualidade  string
	Categoria  string
	Temporada  int
	Episodio   int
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

func Limpar(s string) string {
	return strings.TrimSpace(html.UnescapeString(s))
}

// IDNumerico decodifica o ID da URL (base64 do número interno).
func IDNumerico(id string) int64 {
	limpo, err := url.PathUnescape(id)
	if err != nil {
		limpo = id
	}
	b, err := base64.StdEncoding.DecodeString(limpo)
	if err != nil {
		return 0
	}
	n, _ := strconv.ParseInt(string(b), 10, 64)
	return n
}

// Cards extrai os cards (filme/série/canal) de uma página.
func Cards(pagina string) []Card {
	var cards []Card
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

		id := href[strings.LastIndex(href, "/")+1:]
		card := Card{
			Kind:       m[1],
			Href:       href,
			ID:         id,
			IDNumerico: IDNumerico(id),
			Titulo:     Limpar(m[4]),
			Poster:     m[3],
		}
		if q := reQualidade.FindStringSubmatch(m[5]); q != nil {
			card.Qualidade = Limpar(q[1])
		}
		if cat := reCategoria.FindStringSubmatch(m[5]); cat != nil {
			card.Categoria = Limpar(cat[1])
		}
		if ep := reEpisodio.FindStringSubmatch(card.Titulo); ep != nil {
			card.Temporada, _ = strconv.Atoi(ep[1])
			card.Episodio, _ = strconv.Atoi(ep[2])
		}
		cards = append(cards, card)
	}
	return cards
}

// Meta lê uma meta property (og:...) da página.
func Meta(pagina, prop string) string {
	re := regexp.MustCompile(`property="` + prop + `" content="([^"]*)"`)
	if m := re.FindStringSubmatch(pagina); m != nil {
		return Limpar(m[1])
	}
	return ""
}

// Titulo lê o <title> da página, sem o sufixo do site.
func Titulo(pagina string) string {
	if m := reTitulo.FindStringSubmatch(pagina); m != nil {
		return Limpar(m[1])
	}
	return ""
}
