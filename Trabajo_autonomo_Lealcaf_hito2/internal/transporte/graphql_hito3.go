package transporte

import (
	"context"
	"errors"
	"fidelizacion/internal/fidelizacion"
	"fidelizacion/internal/reportes"
	"github.com/gin-gonic/gin"
	"github.com/graphql-go/graphql"
	"github.com/graphql-go/graphql/language/ast"
	"github.com/graphql-go/graphql/language/parser"
	"net/http"
	"time"
)

// NuevoGraphQL registra un motor real de GraphQL sobre el servicio de reportes.
func NuevoGraphQL(s reportes.Servicio) (gin.HandlerFunc, error) {
	medio := graphql.NewObject(graphql.ObjectConfig{Name: "VentaPorMedio", Fields: graphql.Fields{
		"metodo": {Type: graphql.NewNonNull(graphql.String)}, "cantidad": {Type: graphql.NewNonNull(graphql.Int)},
		"totalCentavos": {Type: graphql.NewNonNull(graphql.Float)},
	}})
	venta := graphql.NewObject(graphql.ObjectConfig{Name: "Venta", Fields: graphql.Fields{
		"fecha": {Type: graphql.NewNonNull(graphql.String)}, "estado": {Type: graphql.NewNonNull(graphql.String)},
		"cantidad": {Type: graphql.NewNonNull(graphql.Int)}, "totalCentavos": {Type: graphql.NewNonNull(graphql.Float)},
		"porMedio": {Type: graphql.NewNonNull(graphql.NewList(graphql.NewNonNull(medio)))},
	}})
	recompensa := graphql.NewObject(graphql.ObjectConfig{Name: "RecompensaCanjeada", Fields: graphql.Fields{
		"id": {Type: graphql.NewNonNull(graphql.ID)}, "nombre": {Type: graphql.NewNonNull(graphql.String)}, "cantidad": {Type: graphql.NewNonNull(graphql.Int)},
	}})
	argumentos := func() graphql.FieldConfigArgument {
		return graphql.FieldConfigArgument{"desde": {Type: graphql.NewNonNull(graphql.String)}, "hasta": {Type: graphql.NewNonNull(graphql.String)}}
	}
	filtro := func(p graphql.ResolveParams) reportes.Filtro {
		f := reportes.Filtro{Desde: p.Args["desde"].(string), Hasta: p.Args["hasta"].(string)}
		f.Estado, _ = p.Args["estado"].(string)
		return f
	}
	argsVentas := argumentos()
	argsVentas["estado"] = &graphql.ArgumentConfig{Type: graphql.String}
	seguro := func(v any, err error) (any, error) {
		if err == nil {
			return v, nil
		}
		if errors.Is(err, reportes.ErrFiltro) {
			return nil, reportes.ErrFiltro
		}
		return nil, errors.New("No pudimos consultar el reporte. Inténtalo de nuevo.")
	}
	esquema, err := graphql.NewSchema(graphql.SchemaConfig{Query: graphql.NewObject(graphql.ObjectConfig{Name: "Query", Fields: graphql.Fields{
		"ventas": {Type: graphql.NewNonNull(graphql.NewList(graphql.NewNonNull(venta))), Args: argsVentas, Resolve: func(p graphql.ResolveParams) (any, error) {
			v, e := s.Ventas(p.Context, true, filtro(p))
			return seguro(v, e)
		}},
		"recompensasMasCanjeadas": {Type: graphql.NewNonNull(graphql.NewList(graphql.NewNonNull(recompensa))), Args: argumentos(), Resolve: func(p graphql.ResolveParams) (any, error) {
			v, e := s.Recompensas(p.Context, true, filtro(p))
			return seguro(v, e)
		}},
	}})})
	if err != nil {
		return nil, err
	}
	return func(c *gin.Context) {
		// Defensa adicional si se registra sin SoloRol por accidente.
		if c.GetString("rol") != fidelizacion.RolAdministrador {
			c.JSON(403, gin.H{"error": "Solo administración puede consultar reportes."})
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 32768)
		var entrada struct {
			Query         string         `json:"query"`
			Variables     map[string]any `json:"variables"`
			OperationName string         `json:"operationName"`
		}
		if c.ShouldBindJSON(&entrada) != nil || entrada.Query == "" {
			c.JSON(400, gin.H{"errors": []gin.H{{"message": "Envía una consulta GraphQL válida."}}})
			return
		}
		if err := validarConsulta(entrada.Query); err != nil {
			c.JSON(400, gin.H{"errors": []gin.H{{"message": err.Error()}}})
			return
		}
		ctx, cancelar := context.WithTimeout(c.Request.Context(), 4*time.Second)
		defer cancelar()
		c.JSON(200, graphql.Do(graphql.Params{Schema: esquema, RequestString: entrada.Query, VariableValues: entrada.Variables, OperationName: entrada.OperationName, Context: ctx}))
	}, nil
}

// Se cuenta el árbol sintáctico, incluyendo expansiones de fragmentos. No se
// cuentan llaves dentro de strings ni se puede eludir con alias o fragmentos.
func validarConsulta(texto string) error {
	doc, err := parser.Parse(parser.ParseParams{Source: texto})
	if err != nil {
		return errors.New("La consulta GraphQL no es válida.")
	}
	fragmentos := map[string]*ast.FragmentDefinition{}
	var operaciones []*ast.OperationDefinition
	for _, d := range doc.Definitions {
		switch v := d.(type) {
		case *ast.FragmentDefinition:
			fragmentos[v.Name.Value] = v
		case *ast.OperationDefinition:
			operaciones = append(operaciones, v)
		}
	}
	if len(operaciones) != 1 || operaciones[0].Operation != "query" {
		return errors.New("Envía una sola consulta de reportes.")
	}
	campos := 0
	var recorrer func(*ast.SelectionSet, int, map[string]bool) error
	recorrer = func(ss *ast.SelectionSet, nivel int, activos map[string]bool) error {
		if ss == nil {
			return nil
		}
		if nivel > 8 {
			return errors.New("La consulta supera la profundidad máxima de 8.")
		}
		for _, sel := range ss.Selections {
			campos++
			if campos > 200 {
				return errors.New("La consulta supera la complejidad máxima de 200.")
			}
			switch v := sel.(type) {
			case *ast.Field:
				if err := recorrer(v.SelectionSet, nivel+1, activos); err != nil {
					return err
				}
			case *ast.InlineFragment:
				if err := recorrer(v.SelectionSet, nivel, activos); err != nil {
					return err
				}
			case *ast.FragmentSpread:
				nombre := v.Name.Value
				f := fragmentos[nombre]
				if f == nil || activos[nombre] {
					return errors.New("Fragmento desconocido o cíclico.")
				}
				activos[nombre] = true
				if err := recorrer(f.SelectionSet, nivel, activos); err != nil {
					return err
				}
				delete(activos, nombre)
			}
		}
		return nil
	}
	return recorrer(operaciones[0].SelectionSet, 1, map[string]bool{})
}
