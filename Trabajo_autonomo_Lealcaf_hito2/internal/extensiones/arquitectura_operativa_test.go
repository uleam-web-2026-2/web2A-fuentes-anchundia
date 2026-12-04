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

func TestNegocioDeProduccionNoContieneAdaptadoresHTTP(t *testing.T) {
	const directorio = "../fidelizacion"
	archivos, err := os.ReadDir(directorio)
	if err != nil {
		t.Fatal(err)
	}
	for _, archivo := range archivos {
		nombre := archivo.Name()
		if archivo.IsDir() || !strings.HasSuffix(nombre, ".go") || strings.HasSuffix(nombre, "_test.go") {
			continue
		}
		arbol, err := parser.ParseFile(token.NewFileSet(), filepath.Join(directorio, nombre), nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, entrada := range arbol.Imports {
			ruta, _ := strconv.Unquote(entrada.Path.Value)
			if ruta == "net/http" || ruta == "github.com/gin-gonic/gin" || strings.HasPrefix(ruta, "github.com/coder/websocket") {
				t.Errorf("%s incorpora el adaptador HTTP %s al paquete que usa persistencia", nombre, ruta)
			}
		}
	}
}
