// Package cache guarda páginas já baixadas por um tempo (TTL).
// TTL zero desliga o cache.
package cache

import (
	"sync"
	"time"
)

type entrada struct {
	quando time.Time
	corpo  string
}

// Paginas é um cache em memória, seguro para uso concorrente.
type Paginas struct {
	mu       sync.Mutex
	TTL      time.Duration
	entradas map[string]entrada
}

func Novo(ttl time.Duration) *Paginas {
	return &Paginas{TTL: ttl, entradas: map[string]entrada{}}
}

func (c *Paginas) Get(chave string) (string, bool) {
	if c.TTL <= 0 {
		return "", false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entradas[chave]
	if !ok || time.Since(e.quando) >= c.TTL {
		return "", false
	}
	return e.corpo, true
}

func (c *Paginas) Set(chave, corpo string) {
	if c.TTL <= 0 {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entradas[chave] = entrada{quando: time.Now(), corpo: corpo}
}
