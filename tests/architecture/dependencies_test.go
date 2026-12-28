package architecture

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

// Cada camada lista o que não pode importar. O domínio também não conhece a AWS.
var proibidos = map[string][]string{
	"domain":      {"/internal/", "github.com/aws/", "github.com/jackc/", "github.com/golang-jwt/"},
	"application": {"/internal/infrastructure", "/internal/presentation", "github.com/aws/", "github.com/jackc/", "github.com/golang-jwt/"},
}

func TestDirecaoDasDependencias(t *testing.T) {
	raiz := filepath.Join("..", "..", "internal")
	err := filepath.WalkDir(raiz, func(caminho string, entrada fs.DirEntry, err error) error {
		if err != nil || entrada.IsDir() || !strings.HasSuffix(caminho, ".go") {
			return err
		}
		relativo, err := filepath.Rel(raiz, caminho)
		if err != nil {
			return err
		}
		camada := strings.Split(filepath.ToSlash(relativo), "/")[0]
		arquivo, err := parser.ParseFile(token.NewFileSet(), caminho, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, importado := range arquivo.Imports {
			for _, proibido := range proibidos[camada] {
				if strings.Contains(importado.Path.Value, proibido) {
					t.Errorf("%s nao pode importar %s", caminho, importado.Path.Value)
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
