package guiadeconteudo

// Tipo de conteúdo.
type Tipo string

const (
	Filme Tipo = "filme"
	Serie Tipo = "serie"
	Canal Tipo = "canal"
)

// Item é um resultado de busca ou de lançamentos.
type Item struct {
	Tipo   Tipo   `json:"tipo"`
	Titulo string `json:"titulo"`
	ID     string `json:"id"`
	// IDNumerico é o ID interno do site, decodificado do ID da URL.
	IDNumerico int64  `json:"id_numerico,omitempty"`
	URL        string `json:"url"`
	Poster     string `json:"poster,omitempty"`
	Qualidade  string `json:"qualidade,omitempty"`
	Categoria  string `json:"categoria,omitempty"`
	// Sinopse só vem com OpcoesBusca.ComDetalhes.
	Sinopse string `json:"sinopse,omitempty"`
	// Preenchidos só em episódio.
	Temporada int `json:"temporada,omitempty"`
	Episodio  int `json:"episodio,omitempty"`
}

// Detalhe é a página de um filme ou série.
type Detalhe struct {
	Tipo       Tipo   `json:"tipo"`
	IDNumerico int64  `json:"id_numerico,omitempty"`
	Titulo     string `json:"titulo"`
	Sinopse    string `json:"sinopse,omitempty"`
	Poster     string `json:"poster,omitempty"`
	URL        string `json:"url"`
}

// OpcoesBusca filtra e pagina a busca. Zero value busca tudo, página 1.
type OpcoesBusca struct {
	Tipo   Tipo // vazio = filmes, séries e canais
	Pagina int  // 0 ou 1 = primeira
	// ComDetalhes busca a sinopse de cada filme/série na página dele.
	// Mais lento: uma requisição por resultado (em paralelo, até 6).
	ComDetalhes bool
}

// Categoria de lançamentos para Novos.
type Categoria string

const (
	NovosCanais    Categoria = "canais"
	NovosFilmes    Categoria = "filmes"
	NovosEpisodios Categoria = "episodios"
	NovosSeries    Categoria = "series"
)
