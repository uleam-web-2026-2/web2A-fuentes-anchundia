package fidelizacion

import (
	"context"
	"errors"
	"testing"
)

const referenciaRegistroMostrador = "10000000-0000-4000-8000-000000000001"
const referenciaCanjeMostrador = "20000000-0000-4000-8000-000000000001"

func TestMostradorRegistroSinCuentaCompraYCanjeIdempotente(t *testing.T) {
	e := nuevoEntorno(t)
	s := &Servicio{Repo: &RepositorioGORM{DB: e.db}}
	ctx := context.Background()
	admin := Quien{Administra: true}
	entrada := EntradaClientePresencial{SolicitudID: referenciaRegistroMostrador, Nombre: " Ana presencial ", Telefono: "099 123 4567"}
	if _, err := s.RegistrarClientePresencial(ctx, Quien{ClienteID: 1}, entrada); !errors.Is(err, ErrProhibido) {
		t.Fatal("un cliente pudo registrar a otro", err)
	}
	id, err := s.RegistrarClientePresencial(ctx, admin, entrada)
	if err != nil {
		t.Fatal(err)
	}
	repetido, err := s.RegistrarClientePresencial(ctx, admin, entrada)
	if err != nil || repetido != id {
		t.Fatal("duplicó el registro", repetido, err)
	}
	entrada.Nombre = "Otra persona"
	if _, err := s.RegistrarClientePresencial(ctx, admin, entrada); !errors.Is(err, ErrSolicitudMostrador) {
		t.Fatal("reutilizó referencia con otros datos", err)
	}
	var cuentas int64
	e.db.Model(&Cuenta{}).Where("cliente_id = ?", id).Count(&cuentas)
	if cuentas != 0 {
		t.Fatal("el registro presencial creó una cuenta web")
	}
	if _, err := s.RegistrarCompraPor(admin, EntradaCompra{ClienteID: id, SucursalID: 1, Total: 60, NumeroFactura: "MOSTRADOR-UNICA"}); err != nil {
		t.Fatal(err)
	}
	recompensa := Recompensa{Nombre: "Café", PuntosNecesarios: 40}
	if err := e.db.Create(&recompensa).Error; err != nil {
		t.Fatal(err)
	}
	peticion := EntradaCanjeMostrador{SolicitudID: referenciaCanjeMostrador, RecompensaID: recompensa.ID, SucursalID: 1, PuntosEsperados: 40}
	if _, _, err := s.CanjearEnMostrador(ctx, Quien{ClienteID: id}, id, peticion); !errors.Is(err, ErrProhibido) {
		t.Fatal("el cliente accedió al canje administrativo", err)
	}
	avisos := &avisadorFalso{verificar: func() {
		saldo, err := s.Repo.Saldo(id)
		if err != nil || saldo != 20 {
			t.Fatal("aviso antes del commit", saldo, err)
		}
	}}
	s.AvisarCon(avisos)
	canje, rep, err := s.CanjearEnMostrador(ctx, admin, id, peticion)
	if err != nil || rep || canje.Estado != EstadoConfirmado {
		t.Fatal(canje, rep, err)
	}
	segundo, rep, err := s.CanjearEnMostrador(ctx, admin, id, peticion)
	if err != nil || !rep || segundo.ID != canje.ID {
		t.Fatal("el reintento no recuperó el mismo canje", segundo, rep, err)
	}
	saldo, err := s.Repo.Saldo(id)
	if err != nil || saldo != 20 {
		t.Fatal("saldo incorrecto", saldo, err)
	}
	var movimientos int64
	e.db.Model(&MovimientoPuntos{}).Where("canje_id = ?", canje.ID).Count(&movimientos)
	if len(avisos.entregas) != 1 || avisos.entregas[0].propietario != id {
		t.Fatal("aviso duplicado o enviado a otro cliente", avisos.entregas)
	}
	if movimientos != 1 {
		t.Fatal("descuento duplicado", movimientos)
	}
	peticion.SucursalID = e.norte.ID
	if _, _, err := s.CanjearEnMostrador(ctx, admin, id, peticion); !errors.Is(err, ErrSolicitudMostrador) {
		t.Fatal("aceptó un reintento alterado", err)
	}
	peticion.SucursalID = 1
	peticion.SolicitudID = "20000000-0000-4000-8000-000000000002"
	if _, _, err := s.CanjearEnMostrador(ctx, admin, id, peticion); !errors.Is(err, ErrPuntosInsuficientes) {
		t.Fatal("permitió gastar más que el saldo", err)
	}
	historial, err := s.ListarCanjesPropios(ctx, Quien{ClienteID: id})
	if err != nil || len(historial) != 1 || historial[0].ID != canje.ID {
		t.Fatal("el canje no aparece en el historial", historial, err)
	}
}

func TestMostradorValidacionesYReversionDelDescuento(t *testing.T) {
	e := nuevoEntorno(t)
	s := &Servicio{Repo: &RepositorioGORM{DB: e.db}}
	ctx := context.Background()
	admin := Quien{Administra: true}
	for _, entrada := range []EntradaClientePresencial{
		{SolicitudID: referenciaRegistroMostrador, Nombre: " "},
		{SolicitudID: "incorrecta", Nombre: "Ana"},
		{SolicitudID: referenciaRegistroMostrador, Nombre: "Ana", Telefono: "<script>"},
		{SolicitudID: referenciaRegistroMostrador, Nombre: "Ana"},
	} {
		if _, err := s.RegistrarClientePresencial(ctx, admin, entrada); !errors.Is(err, ErrDatosInvalidos) {
			t.Fatal("aceptó datos inválidos", err)
		}
	}
	id, err := s.RegistrarClientePresencial(ctx, admin, EntradaClientePresencial{SolicitudID: referenciaRegistroMostrador, Nombre: "Ana", Telefono: "099 123 4567"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.RegistrarCompraPor(admin, EntradaCompra{ClienteID: id, SucursalID: 1, Total: 60, NumeroFactura: "MOSTRADOR-REVERSION"}); err != nil {
		t.Fatal(err)
	}
	recompensa := Recompensa{Nombre: "Café", PuntosNecesarios: 40}
	e.db.Create(&recompensa)
	entrada := EntradaCanjeMostrador{SolicitudID: referenciaCanjeMostrador, RecompensaID: recompensa.ID, SucursalID: 1, PuntosEsperados: 39}
	if _, _, err := s.CanjearEnMostrador(ctx, admin, id, entrada); !errors.Is(err, ErrDatosInvalidos) {
		t.Fatal("aceptó precio obsoleto", err)
	}
	entrada.PuntosEsperados = 40
	e.db.Model(&Cliente{}).Where("id = ?", id).Update("activo", false)
	if _, _, err := s.CanjearEnMostrador(ctx, admin, id, entrada); !errors.Is(err, ErrClienteInactivo) {
		t.Fatal("aceptó cliente inactivo", err)
	}
	e.db.Model(&Cliente{}).Where("id = ?", id).Update("activo", true)
	e.db.Model(&Sucursal{}).Where("id = ?", 1).Update("activa", false)
	if _, _, err := s.CanjearEnMostrador(ctx, admin, id, entrada); !errors.Is(err, ErrSucursalInactiva) {
		t.Fatal("aceptó sucursal inactiva", err)
	}
	e.db.Model(&Sucursal{}).Where("id = ?", 1).Update("activa", true)
	if err := e.db.Exec(`CREATE TRIGGER impedir_descuento BEFORE INSERT ON movimiento_puntos WHEN NEW.tipo = 'canje' BEGIN SELECT RAISE(ABORT, 'fallo simulado'); END`).Error; err != nil {
		t.Fatal(err)
	}
	avisos := &avisadorFalso{}
	s.AvisarCon(avisos)
	if _, _, err := s.CanjearEnMostrador(ctx, admin, id, entrada); err == nil {
		t.Fatal("ignoró el fallo del descuento")
	}
	var canjes int64
	e.db.Model(&Canje{}).Where("cliente_id = ?", id).Count(&canjes)
	saldo, err := s.Repo.Saldo(id)
	var referencias int64
	e.db.Model(&ReferenciaCanjeMostrador{}).Where("cliente_id = ?", id).Count(&referencias)
	if len(avisos.entregas) != 0 || referencias != 0 {
		t.Fatal("persistió la referencia o avisó pese al rollback")
	}
	if err != nil || saldo != 60 || canjes != 0 {
		t.Fatal("no revirtió toda la operación", saldo, canjes, err)
	}
}
