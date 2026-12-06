package fidelizacion

import (
	"context"
	"errors"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (r *RepositorioGORM) CrearClientePresencial(ctx context.Context, cliente Cliente) (uint, error) {
	err := r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		nuevo := cliente
		insercion := tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "correo"}}, DoNothing: true}).Create(&nuevo)
		if insercion.Error != nil {
			return insercion.Error
		}
		if insercion.RowsAffected > 0 {
			cliente = nuevo
			return nil
		}
		var anterior Cliente
		if err := tx.Where("correo = ?", cliente.Correo).First(&anterior).Error; err != nil {
			return err
		}
		telefonoAnterior, err := normalizarTelefonoMostrador(anterior.Telefono)
		if err != nil || anterior.OrigenRegistro != origenMostrador || anterior.Nombre != cliente.Nombre || telefonoAnterior != cliente.Telefono {
			return ErrSolicitudMostrador
		}
		cliente = anterior
		return nil
	})
	return cliente.ID, err
}

func (r *RepositorioGORM) ClientesPresencialesPorTelefono(ctx context.Context, numeros []string) ([]CoincidenciaClientePresencial, error) {
	coincidencias := make([]CoincidenciaClientePresencial, 0)
	// Las fichas anteriores pueden tener espacios o símbolos. El número sigue siendo un parámetro.
	const filtroTelefono = "REPLACE(REPLACE(REPLACE(REPLACE(REPLACE(telefono, '+', ''), ' ', ''), '-', ''), '(', ''), ')', '') IN ?"
	err := r.DB.WithContext(ctx).Model(&Cliente{}).Select("id", "nombre").
		Where("origen_registro = ?", origenMostrador).
		Where(filtroTelefono, numeros).
		Order("nombre, id").Limit(10).Find(&coincidencias).Error
	return coincidencias, err
}

func (r *RepositorioGORM) EnMostrador(ctx context.Context, f func(TransaccionMostrador) error) error {
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return f(&RepositorioGORM{DB: tx}) })
}

func (r *RepositorioGORM) GuardarReferenciaMostrador(ref ReferenciaCanjeMostrador) error {
	return r.DB.Create(&ref).Error
}
func (r *RepositorioGORM) BuscarCanjeMostrador(clienteID uint, referencia string) (Canje, bool, error) {
	var ref ReferenciaCanjeMostrador
	err := r.DB.Where("cliente_id = ? AND solicitud_id = ?", clienteID, referencia).First(&ref).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Canje{}, false, nil
	}
	if err != nil {
		return Canje{}, false, err
	}
	canje, err := r.Canje(ref.CanjeID, false)
	return canje, err == nil, err
}
