package transporte

import (
	"context"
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
	"gorm.io/gorm/logger"
)

const rutaPagoPrueba = "/compras/solicitudes"
const efectivoPrueba = `{"solicitud_id":"pedido-uno","sucursal_id":1,"producto":"cafe_solo"}`
const tarjetaPrueba = `{"solicitud_id":"pedido-uno","sucursal_id":1,"producto":"cafe_solo","tarjeta_prueba":"4242424242424242"}`

type ensayoPago struct {
	db       *gorm.DB
	api      *gin.Engine
	servicio *fidelizacion.Servicio
	cliente  string
	admin    string
}

func iniciarEnsayoPago(t *testing.T) ensayoPago {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "pagos.db")), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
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
	cliente := fidelizacion.Cliente{Nombre: "Cliente de prueba", Cedula: "0900000011", Correo: "cliente@example.invalid", Activo: true}
	if err := db.Create(&cliente).Error; err != nil {
		t.Fatal(err)
	}
	auth, err := fidelizacion.NuevaAutenticacion(db, strings.Repeat("x", 40), time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	cuentas := []fidelizacion.Cuenta{
		{Usuario: "cliente", Rol: fidelizacion.RolCliente, ClienteID: &cliente.ID},
		{Usuario: "admin", Rol: fidelizacion.RolAdministrador},
	}
	if err := db.Create(&cuentas).Error; err != nil {
		t.Fatal(err)
	}
	tokenCliente, err := auth.EmitirToken(cuentas[0])
	if err != nil {
		t.Fatal(err)
	}
	tokenAdmin, err := auth.EmitirToken(cuentas[1])
	if err != nil {
		t.Fatal(err)
	}
	servicio := &fidelizacion.Servicio{Repo: &fidelizacion.RepositorioGORM{DB: db}}
	avisos := fidelizacion.NuevosAvisos(auth)
	servicio.AvisarCon(avisos)
	api := gin.New()
	RegistrarREST(api, servicio, auth, avisos, time.Hour)
	return ensayoPago{db: db, api: api, servicio: servicio, cliente: tokenCliente, admin: tokenAdmin}
}

func (e ensayoPago) pedir(t *testing.T, metodo, ruta, token, cuerpo string, estado int) map[string]any {
	t.Helper()
	peticion := httptest.NewRequest(metodo, ruta, strings.NewReader(cuerpo))
	peticion.Header.Set("Authorization", "Bearer "+token)
	peticion.Header.Set("Content-Type", "application/json")
	respuesta := httptest.NewRecorder()
	e.api.ServeHTTP(respuesta, peticion)
	if respuesta.Code != estado {
		t.Fatalf("%s %s devolvió %d, se esperaba %d: %s", metodo, ruta, respuesta.Code, estado, respuesta.Body.String())
	}
	var datos map[string]any
	if err := json.Unmarshal(respuesta.Body.Bytes(), &datos); err != nil {
		t.Fatal(err)
	}
	return datos
}

func (e ensayoPago) comprobarCompras(t *testing.T, esperadas int64) {
	t.Helper()
	for _, entidad := range []any{&fidelizacion.Compra{}, &fidelizacion.MovimientoPuntos{}} {
		var filas int64
		if err := e.db.Model(entidad).Count(&filas).Error; err != nil || filas != esperadas {
			t.Fatalf("%T: se esperaban %d filas, hay %d: %v", entidad, esperadas, filas, err)
		}
	}
}

func (e ensayoPago) recibirResultadoTarjeta(t *testing.T, id string) {
	t.Helper()
	instante := time.Now().UTC()
	resultado := fidelizacion.ResultadoPago{
		Version: 1, EventoID: "resultado-" + id, Tipo: "pago_aprobado",
		PagoID: id, MontoCentavos: 200, Moneda: "USD", OcurridoEn: instante,
	}
	datos, err := json.Marshal(resultado)
	if err != nil {
		t.Fatal(err)
	}
	mensaje := fidelizacion.MensajeColaPago{ID: resultado.EventoID, Tipo: resultado.Tipo, Datos: string(datos), CreadoEn: instante}
	if err := e.db.Create(&mensaje).Error; err != nil {
		t.Fatal(err)
	}
	procesado, err := e.servicio.ProcesarResultadoPago(context.Background())
	if err != nil || !procesado {
		t.Fatalf("no se recogió el resultado de tarjeta: %v", err)
	}
}

func TestCriterio8_EfectivoConfirmaSinComprobante(t *testing.T) {
	e := iniciarEnsayoPago(t)
	pago := e.pedir(t, http.MethodPost, rutaPagoPrueba+"/efectivo", e.cliente, efectivoPrueba, 202)
	id := pago["pago_id"].(string)
	if pago["estado"] != "pendiente" || pago["estado_pedido"] != "pendiente" || pago["metodo"] != "efectivo" {
		t.Fatalf("pago nuevo inesperado: %v", pago)
	}
	e.comprobarCompras(t, 0)
	ruta := rutaPagoPrueba + "/" + id + "/confirmar-efectivo"
	e.pedir(t, http.MethodPost, ruta, e.cliente, "", 403)
	confirmado := e.pedir(t, http.MethodPost, ruta, e.admin, "", 200)
	if confirmado["estado_pedido"] != "pagado" || confirmado["estado"] != "pagada" {
		t.Fatalf("el pedido no quedó pagado: %v", confirmado)
	}
	e.pedir(t, http.MethodPost, ruta, e.admin, "", 409)
	e.pedir(t, http.MethodPost, rutaPagoPrueba+"/efectivo", e.cliente, efectivoPrueba, 409)
	e.pedir(t, http.MethodPost, rutaPagoPrueba, e.cliente, tarjetaPrueba, 409)
	e.comprobarCompras(t, 1)
}

func TestCriterio8_VenceEnDosHorasYAdmiteTarjeta(t *testing.T) {
	e := iniciarEnsayoPago(t)
	pago := e.pedir(t, http.MethodPost, rutaPagoPrueba+"/efectivo", e.cliente, efectivoPrueba, 202)
	id := pago["pago_id"].(string)
	var persistido fidelizacion.SolicitudPago
	if err := e.db.Take(&persistido, "pago_id = ?", id).Error; err != nil {
		t.Fatal(err)
	}
	vence, err := time.Parse(time.RFC3339Nano, pago["vence_en"].(string))
	if err != nil || vence.Sub(persistido.Fecha) != 2*time.Hour {
		t.Fatalf("vigencia incorrecta: %s (%v)", vence, err)
	}
	if err := e.db.Model(&persistido).Update("fecha", time.Now().Add(-2*time.Hour-time.Minute)).Error; err != nil {
		t.Fatal(err)
	}
	ruta := rutaPagoPrueba + "/" + id
	vencido := e.pedir(t, http.MethodGet, ruta, e.cliente, "", 200)
	if vencido["estado"] != "vencida" || vencido["estado_pedido"] != "pendiente" {
		t.Fatalf("el pedido no quedó disponible: %v", vencido)
	}
	e.pedir(t, http.MethodPost, ruta+"/confirmar-efectivo", e.admin, "", 409)
	reintento := e.pedir(t, http.MethodPost, rutaPagoPrueba, e.cliente, tarjetaPrueba, 202)
	if reintento["pago_id"] == id || reintento["solicitud_id"] != pago["solicitud_id"] || reintento["metodo"] != "tarjeta" {
		t.Fatalf("se esperaba un nuevo intento para el mismo pedido: %v", reintento)
	}
	e.comprobarCompras(t, 0)
}

func TestCriterio9_CancelarInvalidaLaConfirmacionPendiente(t *testing.T) {
	for _, caso := range []struct {
		medio, ruta, cuerpo string
	}{
		{"efectivo", rutaPagoPrueba + "/efectivo", efectivoPrueba},
		{"tarjeta", rutaPagoPrueba, tarjetaPrueba},
	} {
		t.Run(caso.medio, func(t *testing.T) {
			e := iniciarEnsayoPago(t)
			pago := e.pedir(t, http.MethodPost, caso.ruta, e.cliente, caso.cuerpo, 202)
			id := pago["pago_id"].(string)
			ruta := rutaPagoPrueba + "/" + id
			e.pedir(t, http.MethodPost, ruta+"/cancelar", e.cliente, "", 200)
			if caso.medio == "tarjeta" {
				e.recibirResultadoTarjeta(t, id)
			}
			e.pedir(t, http.MethodPost, ruta+"/confirmar-efectivo", e.admin, "", 409)
			actual := e.pedir(t, http.MethodGet, ruta, e.cliente, "", 200)
			if actual["estado"] != "anulada" || actual["estado_pedido"] != "cancelado" {
				t.Fatalf("el pedido debe seguir cancelado: %v", actual)
			}
			e.pedir(t, http.MethodPost, rutaPagoPrueba, e.cliente, tarjetaPrueba, 409)
			e.comprobarCompras(t, 0)
		})
	}
}
