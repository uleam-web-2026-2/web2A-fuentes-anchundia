package transporte

import (
	"encoding/json"
	"fidelizacion/internal/fidelizacion"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestMostradorHTTPRolesRegistroSinLoginYReintento(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "mostrador.db")), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	pool, _ := db.DB()
	t.Cleanup(func() { pool.Close() })
	if err := fidelizacion.Migrar(db); err != nil {
		t.Fatal(err)
	}
	auth, err := fidelizacion.NuevaAutenticacion(db, strings.Repeat("x", 40), time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	token := func(usuario, rol string) string {
		cuenta := fidelizacion.Cuenta{Usuario: usuario, Rol: rol}
		if rol == fidelizacion.RolCliente {
			c := fidelizacion.Cliente{Nombre: "Cliente autenticado", Cedula: "W123456789", Correo: "http@example.invalid"}
			if err := db.Create(&c).Error; err != nil {
				t.Fatal(err)
			}
			cuenta.ClienteID = &c.ID
		}
		if err := db.Create(&cuenta).Error; err != nil {
			t.Fatal(err)
		}
		firmado, err := auth.EmitirToken(cuenta)
		if err != nil {
			t.Fatal(err)
		}
		return firmado
	}
	admin := token("admin", fidelizacion.RolAdministrador)
	cliente := token("cliente", fidelizacion.RolCliente)
	servicio := &fidelizacion.Servicio{Repo: &fidelizacion.RepositorioGORM{DB: db}}
	r := gin.New()
	RegistrarREST(r, servicio, auth, fidelizacion.NuevosAvisos(auth), time.Hour)
	RegistrarConsultas(r, servicio, auth)
	pedir := func(metodo, ruta, cuerpo, sesion string, esperado int) *httptest.ResponseRecorder {
		req := httptest.NewRequest(metodo, ruta, strings.NewReader(cuerpo))
		req.Header.Set("Content-Type", "application/json")
		if sesion != "" {
			req.Header.Set("Authorization", "Bearer "+sesion)
		}
		res := httptest.NewRecorder()
		r.ServeHTTP(res, req)
		if res.Code != esperado {
			t.Fatalf("%s %s: %d, esperado %d: %s", metodo, ruta, res.Code, esperado, res.Body)
		}
		return res
	}
	cuerpo := `{"solicitud_id":"30000000-0000-4000-8000-000000000001","nombre":"Ana presencial","telefono":"0991234567"}`
	pedir("POST", "/clientes/presenciales", cuerpo, "", 401)
	pedir("POST", "/clientes/presenciales", cuerpo, cliente, 403)
	respuesta := pedir("POST", "/clientes/presenciales", cuerpo, admin, 201)
	var registro struct {
		ClienteID uint `json:"cliente_id"`
	}
	json.Unmarshal(respuesta.Body.Bytes(), &registro)
	repetido := pedir("POST", "/clientes/presenciales", cuerpo, admin, 201)
	if respuesta.Body.String() != repetido.Body.String() {
		t.Fatal("registro duplicado")
	}
	ruta := "/clientes/" + jsonNumero(registro.ClienteID)
	perfil := pedir("GET", ruta, "", admin, 200)
	if strings.Contains(perfil.Body.String(), "@cliente.invalid") || !strings.Contains(perfil.Body.String(), `"correo":""`) {
		t.Fatal("expuso el identificador interno", perfil.Body)
	}
	canje := `{"solicitud_id":"40000000-0000-4000-8000-000000000001","recompensa_id":1,"sucursal_id":1,"puntos_esperados":10}`
	pedir("POST", ruta+"/canjes/mostrador", canje, "", 401)
	pedir("POST", ruta+"/canjes/mostrador", canje, cliente, 403)
	recompensa := fidelizacion.Recompensa{Nombre: "Café", PuntosNecesarios: 10}
	db.Create(&recompensa)
	pedir("POST", "/compras", `{"cliente_id":`+jsonNumero(registro.ClienteID)+`,"sucursal_id":1,"total":20,"numero_factura":"MOSTRADOR-HTTP"}`, admin, 201)
	primero := pedir("POST", ruta+"/canjes/mostrador", canje, admin, 201)
	segundo := pedir("POST", ruta+"/canjes/mostrador", canje, admin, 200)
	if primero.Body.String() != segundo.Body.String() {
		t.Fatal("reintento duplicó el canje")
	}
	pedir("POST", ruta+"/canjes/mostrador", `{"solicitud_id":"incorrecto"}`, admin, 400)
}
func jsonNumero(id uint) string { b, _ := json.Marshal(id); return string(b) }
