// Uso: go run ./examples/busca duna
package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	gc "github.com/gr1ksdev/guiadeconteudo"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("uso: busca <termo>")
		os.Exit(2)
	}
	termo := strings.Join(os.Args[1:], " ")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	cli := gc.New()
	saida, err := cli.BuscarJSON(ctx, termo, gc.OpcoesBusca{ComDetalhes: true})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(string(saida))
}
