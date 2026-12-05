package extensiones

import (
	"crypto/rand"
	"fidelizacion/internal/fidelizacion"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRutasIntegradasExigenSesionYRol(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open("file:"+rand.Text()+"?mode=memory&cache=shared"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if err := fidelizacion.Migrar(db); err != nil {
		t.Fatal(err)
	}
	cliente := fidelizacion.Cliente{Cedula: "W123456789", Nombre: "Cuenta de auditoría", Correo: "cuenta@example.invalid", Activo: true}
	if err := db.Create(&cliente).Error; err != nil {
		t.Fatal(err)
	}
	auth, err := fidelizacion.NuevaAutenticacion(db, rand.Text()+rand.Text(), time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	r := gin.New()
	s := ConectarNegocio(r, &fidelizacion.RepositorioGORM{DB: db}, auth, time.Hour)
	if err := Registrar(r, sqlDB, s, auth); err != nil {
		t.Fatal(err)
	}
	for _, ruta := range []string{"/graphql", "/recompensas/recomendar", "/embudo/asociar", "/mcp"} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("POST", ruta, strings.NewReader(`{}`)))
		if w.Code != 401 {
			t.Fatalf("%s sin sesión: %d", ruta, w.Code)
		}
	}
	for _, caso := range []struct{ rol, ruta string }{{fidelizacion.RolCliente, "/graphql"}, {fidelizacion.RolAdministrador, "/recompensas/recomendar"}, {fidelizacion.RolAdministrador, "/embudo/asociar"}} {
		cuenta := fidelizacion.Cuenta{Usuario: rand.Text(), PasswordHash: "no-se-utiliza-en-este-ensayo", Rol: caso.rol}
		if caso.rol == fidelizacion.RolCliente {
			cuenta.ClienteID = &cliente.ID
		}
		if err := db.Create(&cuenta).Error; err != nil {
			t.Fatal(err)
		}
		token, err := auth.EmitirToken(cuenta)
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest("POST", caso.ruta, strings.NewReader(`{}`))
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != 403 {
			t.Fatalf("%s con %s: %d", caso.ruta, caso.rol, w.Code)
		}
	}
}
