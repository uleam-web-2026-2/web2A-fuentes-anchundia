package extensiones

import (
	"crypto/rand"
	"encoding/json"
	"fidelizacion/internal/fidelizacion"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestFronteraHTTPMantieneSeisPeticionesHito2(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open("file:"+rand.Text()+"?mode=memory&cache=shared"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, _ := db.DB()
	t.Cleanup(func() { _ = sqlDB.Close() })
	if err := fidelizacion.Migrar(db); err != nil {
		t.Fatal(err)
	}
	cliente := fidelizacion.Cliente{ID: 1, Cedula: "W123456789", Nombre: "Cuenta de auditoría", Correo: "cuenta@example.invalid", Activo: true}
	if err := db.Create(&cliente).Error; err != nil {
		t.Fatal(err)
	}
	vence := time.Now().AddDate(0, 1, 0)
	if err := db.Create(&fidelizacion.MovimientoPuntos{ClienteID: 1, Tipo: fidelizacion.TipoAcumulacion, Puntos: 100, Fecha: time.Now(), FechaVencimiento: &vence}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&fidelizacion.Recompensa{ID: 1, Nombre: "Café", PuntosNecesarios: 40, Activa: true}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&fidelizacion.Canje{ID: 1, ClienteID: 1, SucursalID: 1, RecompensaID: 1, PuntosUtilizados: 40, Fecha: time.Now(), Estado: fidelizacion.EstadoSolicitado}).Error; err != nil {
		t.Fatal(err)
	}
	hash, _ := bcrypt.GenerateFromPassword([]byte("ficticia-controlada"), bcrypt.MinCost)
	for _, c := range []fidelizacion.Cuenta{{Usuario: "cliente", PasswordHash: string(hash), Rol: fidelizacion.RolCliente, ClienteID: &cliente.ID}, {Usuario: "admin", PasswordHash: string(hash), Rol: fidelizacion.RolAdministrador}} {
		if err := db.Create(&c).Error; err != nil {
			t.Fatal(err)
		}
	}
	auth, err := fidelizacion.NuevaAutenticacion(db, rand.Text()+rand.Text(), time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	r := gin.New()
	ConectarNegocio(r, &fidelizacion.RepositorioGORM{DB: db}, auth, time.Hour)
	request := func(method, path, body, token string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.RemoteAddr = "127.0.0.1:1234"
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}
	if w := request("GET", "/clientes/1/puntos", "", ""); w.Code != 401 {
		t.Fatal(w.Code)
	}
	login := func(usuario string) string {
		w := request("POST", "/login", `{"usuario":"`+usuario+`","password":"ficticia-controlada"}`, "")
		if w.Code != 200 {
			t.Fatalf("login: %d %s", w.Code, w.Body)
		}
		var data struct {
			Token string `json:"token"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &data); err != nil {
			t.Fatal(err)
		}
		return data.Token
	}
	clienteToken := login("cliente")
	adminToken := login("admin")
	if w := request("GET", "/clientes/1/puntos", "", clienteToken); w.Code != 200 {
		t.Fatal(w.Code)
	}
	if w := request("PATCH", "/canjes/1/estado", `{"estado":"confirmado"}`, clienteToken); w.Code != 403 {
		t.Fatal(w.Code)
	}
	if w := request("PATCH", "/canjes/1/estado", `{"estado":"confirmado"}`, adminToken); w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if w := request("PATCH", "/canjes/1/estado", `{"estado":"cancelado"}`, adminToken); w.Code != 422 {
		t.Fatal(w.Code)
	}
	saldo, err := (&fidelizacion.Servicio{Repo: &fidelizacion.RepositorioGORM{DB: db}}).ConsultarPuntos(1, fidelizacion.RolCliente, 1)
	if err != nil || saldo.Saldo != 60 {
		t.Fatalf("saldo=%d error=%v", saldo.Saldo, err)
	}
}
