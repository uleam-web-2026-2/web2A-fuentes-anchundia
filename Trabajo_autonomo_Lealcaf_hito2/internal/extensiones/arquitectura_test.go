package extensiones

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestTransportesActivosNoImportanPersistencia(t *testing.T) {
	for _, dir := range []string{"../transporte", "../herramientas"} {
		files, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, file := range files {
			if !strings.HasSuffix(file.Name(), ".go") || strings.HasSuffix(file.Name(), "_test.go") {
				continue
			}
			tree, err := parser.ParseFile(token.NewFileSet(), filepath.Join(dir, file.Name()), nil, parser.ImportsOnly)
			if err != nil {
				t.Fatal(err)
			}
			for _, i := range tree.Imports {
				path, _ := strconv.Unquote(i.Path.Value)
				if path == "database/sql" || strings.HasPrefix(path, "gorm.io/") || strings.HasPrefix(path, "fidelizacion/internal/almacen") {
					t.Errorf("%s importa persistencia %s", file.Name(), path)
				}
			}
		}
	}
}
