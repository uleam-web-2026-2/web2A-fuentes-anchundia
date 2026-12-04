package fidelizacion

import (
	_ "embed"
	"strings"

	"gorm.io/gorm"
)

//go:embed permisos.sql
var permisosSQL string

// PrepararConPermisos solo se invoca con las credenciales de migración.
func PrepararConPermisos(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := PrepararBase(tx); err != nil {
			return err
		}
		for _, statement := range strings.Split(permisosSQL, ";") {
			if strings.TrimSpace(statement) != "" {
				if err := tx.Exec(statement).Error; err != nil {
					return err
				}
			}
		}
		return permisosColaSiExiste(tx)
	})
}

// Las instalaciones anteriores a pagos todavía no tienen este rol.
func permisosColaSiExiste(db *gorm.DB) error {
	var existe bool
	if err := db.Raw("SELECT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = ?)", "lealcaf_cola").Scan(&existe).Error; err != nil {
		return err
	}
	if !existe {
		return nil
	}
	for _, sentencia := range []string{
		"GRANT USAGE ON SCHEMA public TO lealcaf_cola",
		"REVOKE ALL ON ALL TABLES IN SCHEMA public FROM lealcaf_cola",
		"REVOKE ALL ON ALL SEQUENCES IN SCHEMA public FROM lealcaf_cola",
		"GRANT SELECT, INSERT ON eventos_pago TO lealcaf_cola",
		"GRANT UPDATE (procesado_en) ON eventos_pago TO lealcaf_cola",
	} {
		if err := db.Exec(sentencia).Error; err != nil {
			return err
		}
	}
	return nil
}
