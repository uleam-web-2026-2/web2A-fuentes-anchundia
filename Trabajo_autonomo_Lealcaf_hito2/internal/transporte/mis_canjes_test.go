package transporte

import (
	"encoding/json"
	"fidelizacion/internal/fidelizacion"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestMisCanjesListaSoloLosDelClienteAutenticado(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "canjes.db")), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	conexion, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conexion.Close() })
	if err := fidelizacion.Migrar(db); err != nil {
		t.Fatal(err)
	}
	clientes := []fidelizacion.Cliente{
		{Nombre: "Ana", Cedula: "0900000011", Correo: "ana@example.invalid"},
		{Nombre: "Sofía", Cedula: "0900000012", Correo: "sofia@example.invalid"},
		{Nombre: "Luis", Cedula: "0900000013", Correo: "luis@example.invalid"},
	}
	if err := db.Create(&clientes).Error; err != nil {
		t.Fatal(err)
	}
	recompensa := fidelizacion.Recompensa{Nombre: "Café filtrado", PuntosNecesarios: 10}
	if err := db.Create(&recompensa).Error; err != nil {
		t.Fatal(err)
	}
	fecha := time.Now().UTC()
	canjes := []fidelizacion.Canje{
		{ClienteID: clientes[0].ID, SucursalID: 1, RecompensaID: recompensa.ID, Fecha: fecha, PuntosUtilizados: 10, Estado: fidelizacion.EstadoConfirmado},
		{ClienteID: clientes[1].ID, SucursalID: 1, RecompensaID: recompensa.ID, Fecha: fecha.Add(time.Minute), PuntosUtilizados: 10, Estado: fidelizacion.EstadoSolicitado},
		{ClienteID: clientes[0].ID, SucursalID: 1, RecompensaID: recompensa.ID, Fecha: fecha, PuntosUtilizados: 10, Estado: fidelizacion.EstadoCancelado},
	}
	if err := db.Create(&canjes).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&recompensa).Update("activa", false).Error; err != nil {
		t.Fatal(err)
	}
	auth, err := fidelizacion.NuevaAutenticacion(db, strings.Repeat("x", 40), time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	token := func(usuario, rol string, id *uint) string {
		t.Helper()
		cuenta := fidelizacion.Cuenta{Usuario: usuario, Rol: rol, ClienteID: id}
		if err := db.Create(&cuenta).Error; err != nil {
			t.Fatal(err)
		}
		firmado, err := auth.EmitirToken(cuenta)
		if err != nil {
			t.Fatal(err)
		}
		return firmado
	}
	servicio := &fidelizacion.Servicio{Repo: &fidelizacion.RepositorioGORM{DB: db}}
	r := gin.New()
	RegistrarREST(r, servicio, auth, fidelizacion.NuevosAvisos(auth), time.Hour)
	pedir := func(token string, estado int) *httptest.ResponseRecorder {
		t.Helper()
		peticion := httptest.NewRequest(http.MethodGet, "/mis-canjes", nil)
		if token != "" {
			peticion.Header.Set("Authorization", "Bearer "+token)
		}
		respuesta := httptest.NewRecorder()
		r.ServeHTTP(respuesta, peticion)
		if respuesta.Code != estado {
			t.Fatalf("GET /mis-canjes devolvió %d, se esperaba %d: %s", respuesta.Code, estado, respuesta.Body)
		}
		return respuesta
	}
	pedir("", http.StatusUnauthorized)
	pedir(token("admin", fidelizacion.RolAdministrador, nil), http.StatusForbidden)
	vacia := pedir(token("sin-canjes", fidelizacion.RolCliente, &clientes[2].ID), http.StatusOK)
	if vacia.Body.String() != `{"canjes":[]}` {
		t.Fatalf("se esperaba un arreglo vacío: %s", vacia.Body)
	}
	respuesta := pedir(token("ana", fidelizacion.RolCliente, &clientes[0].ID), http.StatusOK)
	var datos struct {
		Canjes []canjePropioRespuesta `json:"canjes"`
	}
	if err := json.Unmarshal(respuesta.Body.Bytes(), &datos); err != nil {
		t.Fatal(err)
	}
	if len(datos.Canjes) != 2 || datos.Canjes[0].ID != canjes[2].ID || datos.Canjes[1].ID != canjes[0].ID {
		t.Fatalf("se esperaban solo los canjes propios en orden descendente: %+v", datos.Canjes)
	}
	if datos.Canjes[0].RecompensaNombre != recompensa.Nombre || datos.Canjes[0].Estado != fidelizacion.EstadoCancelado {
		t.Fatalf("falta el nombre histórico o el estado: %+v", datos.Canjes[0])
	}
}
