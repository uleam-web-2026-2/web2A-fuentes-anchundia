package fidelizacion

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"
)

// Solo la base explícita de pruebas: cada ejecución crea y limpia su propio esquema.
func TestPostgresMostradorConcurrenciaGormYSqlc(t *testing.T) {
	db := postgresTaller10(t)
	recompensa := Recompensa{Nombre: "Café presencial", PuntosNecesarios: 40}
	if err := db.Create(&recompensa).Error; err != nil {
		t.Fatal(err)
	}
	for _, adaptador := range []string{"gorm", "sqlc"} {
		for _, caso := range []string{"mismo-reintento", "dos-canjes", "mezcla-con-web"} {
			t.Run(adaptador+"/"+caso, func(t *testing.T) {
				cliente := Cliente{Cedula: fmt.Sprintf("M%09d", time.Now().UnixNano()%1000000000), Nombre: "Concurrencia", Correo: adaptador + caso + "@example.invalid"}
				if err := db.Create(&cliente).Error; err != nil {
					t.Fatal(err)
				}
				vence := time.Now().AddDate(0, 6, 0)
				if err := db.Create(&MovimientoPuntos{ClienteID: cliente.ID, Tipo: TipoAcumulacion, Puntos: 60, Fecha: time.Now(), FechaVencimiento: &vence}).Error; err != nil {
					t.Fatal(err)
				}
				servicio := &Servicio{Repo: repositorioPrueba(t, db, adaptador)}
				entrada := EntradaCanjeMostrador{SolicitudID: referenciaCanjeMostrador, RecompensaID: recompensa.ID, SucursalID: 1, PuntosEsperados: 40}
				var pendiente Canje
				var err error
				if caso == "mezcla-con-web" {
					pendiente, err = servicio.SolicitarCanje(cliente.ID, EntradaCanje{RecompensaID: recompensa.ID, SucursalID: 1})
					if err != nil {
						t.Fatal(err)
					}
				}
				inicio := make(chan struct{})
				resultados := make(chan error, 2)
				ctx, cancelar := context.WithTimeout(context.Background(), 15*time.Second)
				defer cancelar()
				for i := 0; i < 2; i++ {
					go func(i int) {
						<-inicio
						if caso == "mezcla-con-web" && i == 1 {
							_, err := servicio.ActualizarEstadoCanje(pendiente.ID, EstadoConfirmado)
							resultados <- err
							return
						}
						e := entrada
						if caso == "dos-canjes" && i == 1 {
							e.SolicitudID = "20000000-0000-4000-8000-000000000002"
						}
						_, _, err := servicio.CanjearEnMostrador(ctx, Quien{Administra: true}, cliente.ID, e)
						resultados <- err
					}(i)
				}
				close(inicio)
				exitos := 0
				for i := 0; i < 2; i++ {
					err := <-resultados
					if err == nil {
						exitos++
					} else if !errors.Is(err, ErrPuntosInsuficientes) {
						t.Fatal(err)
					}
				}
				esperados := 1
				if caso == "mismo-reintento" {
					esperados = 2
				}
				if exitos != esperados {
					t.Fatal("resultado concurrente incorrecto", exitos)
				}
				saldo, err := servicio.Repo.Saldo(cliente.ID)
				if err != nil || saldo != 20 {
					t.Fatal("saldo incorrecto", saldo, err)
				}
				var descuentos int64
				db.Model(&MovimientoPuntos{}).Where("cliente_id = ? AND tipo = ?", cliente.ID, TipoCanje).Count(&descuentos)
				if descuentos != 1 {
					t.Fatal("debe existir un solo descuento", descuentos)
				}
			})
		}
	}
}

func TestPostgresMigracionMostradorEsAditivaYRepetible(t *testing.T) {
	db := postgresTaller10(t)
	var existe bool
	if err := db.Raw("SELECT EXISTS (SELECT 1 FROM pg_roles WHERE rolname='lealcaf_api')").Scan(&existe).Error; err != nil {
		t.Fatal(err)
	}
	if !existe {
		t.Skip("la prueba de permisos necesita el rol lealcaf_api en PostgreSQL de pruebas")
	}
	cliente := Cliente{Cedula: "M987654321", Nombre: "Histórico", Correo: "historico@example.invalid"}
	db.Create(&cliente)
	recompensa := Recompensa{Nombre: "Histórica", PuntosNecesarios: 10}
	db.Create(&recompensa)
	canje := Canje{ClienteID: cliente.ID, RecompensaID: recompensa.ID, SucursalID: 1, Estado: EstadoSolicitado, PuntosUtilizados: 10, Fecha: time.Now()}
	if err := db.Create(&canje).Error; err != nil {
		t.Fatal(err)
	}
	// Solo la tabla vacía del esquema efímero de esta prueba, para simular la instalación anterior.
	if err := db.Exec("DROP TABLE canjes_mostrador").Error; err != nil {
		t.Fatal(err)
	}
	migracion, err := os.ReadFile("../../db/hito3/002_mostrador.sql")
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := db.Exec(string(migracion)).Error; err != nil {
			t.Fatal(err)
		}
	}
	var anterior Canje
	if err := db.First(&anterior, canje.ID).Error; err != nil || anterior.Estado != EstadoSolicitado || anterior.PuntosUtilizados != 10 {
		t.Fatal("la migración modificó el canje anterior", err)
	}
	var veces int64
	db.Table("hito3_migraciones").Where("version = ?", "002_mostrador").Count(&veces)
	if veces != 1 {
		t.Fatal("versión duplicada", veces)
	}
	var permisos struct{ Lectura, Insercion, Actualizacion, Borrado bool }
	if err := db.Raw(`SELECT has_table_privilege('lealcaf_api','canjes_mostrador','SELECT') AS lectura,
 has_table_privilege('lealcaf_api','canjes_mostrador','INSERT') AS insercion,
 has_table_privilege('lealcaf_api','canjes_mostrador','UPDATE') AS actualizacion,
 has_table_privilege('lealcaf_api','canjes_mostrador','DELETE') AS borrado`).Scan(&permisos).Error; err != nil {
		t.Fatal(err)
	}
	if !permisos.Lectura || !permisos.Insercion || permisos.Actualizacion || permisos.Borrado {
		t.Fatal("privilegios incorrectos", permisos)
	}
}
