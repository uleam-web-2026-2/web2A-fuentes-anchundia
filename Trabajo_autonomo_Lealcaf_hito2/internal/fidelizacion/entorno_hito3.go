package fidelizacion

import (
	"errors"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"net"
	"net/url"
	"os"
	"strings"
)

// ConectarEntorno conserva el arranque local y añade la URI TLS de la guía.
func ConectarEntorno() (*gorm.DB, error) {
	if os.Getenv("DATABASE_URL") == "" {
		return Conectar()
	}
	return conectarURLHito3(os.Getenv("DATABASE_URL"))
}
func ConectarMigracionEntorno() (*gorm.DB, error) {
	if os.Getenv("DATABASE_URL_MIGRACION") == "" {
		return ConectarMigracion()
	}
	return conectarURLHito3(os.Getenv("DATABASE_URL_MIGRACION"))
}
func conectarURLHito3(texto string) (*gorm.DB, error) {
	u, err := url.Parse(texto)
	if err != nil || u.Hostname() == "" || u.User == nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") {
		return nil, errors.New("DATABASE_URL no es una URI PostgreSQL válida")
	}
	q := u.Query()
	if tls := q.Get("sslmode"); tls != "require" && tls != "verify-ca" && tls != "verify-full" {
		return nil, errors.New("DATABASE_URL requiere TLS: sslmode=require o verificación de certificado")
	}
	// Se preserva channel_binding. pgx v5.10.0 ya reconoce este parámetro.
	if q.Get("connect_timeout") == "" {
		q.Set("connect_timeout", "5")
	}
	if q.Get("statement_timeout") == "" {
		q.Set("statement_timeout", "5000")
	}
	u.RawQuery = q.Encode()
	db, err := gorm.Open(postgres.Open(u.String()), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		return nil, errors.New("no se pudo abrir PostgreSQL con la URI configurada")
	}
	return db, nil
}

// OrigenesFront se comparte entre CORS y el handshake WebSocket.
const OrigenFront = "http://localhost:5173"

func OrigenesFront() []string {
	valor := os.Getenv("ORIGENES_PERMITIDOS")
	if valor == "" {
		return []string{OrigenFront}
	}
	salida := []string{}
	for _, o := range strings.Split(valor, ",") {
		o = strings.TrimSpace(o)
		u, err := url.Parse(o)
		if err == nil && u.Host != "" && u.User == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Path == "" && u.RawQuery == "" && u.Fragment == "" && !strings.Contains(o, "*") {
			salida = append(salida, o)
		}
	}
	return salida
}

// ResolverIPDeUsuario usa la cabecera de proxy solo en el modo de despliegue configurado.
func ResolverIPDeUsuario(direccion, ipProxy string) (string, error) {
	if os.Getenv("CABECERA_IP") == "CF-Connecting-IP" {
		if ip := net.ParseIP(ipProxy); ip != nil {
			return ip.String(), nil
		}
	}
	host, _, err := net.SplitHostPort(direccion)
	if err != nil || net.ParseIP(host) == nil {
		return "", errors.New("dirección de conexión inválida")
	}
	return net.ParseIP(host).String(), nil
}

func ValidarConfiguracionPublicacion() error {
	if len(OrigenesFront()) == 0 {
		return errors.New("ORIGENES_PERMITIDOS requiere al menos un origen válido, sin rutas ni comodines")
	}
	if v := os.Getenv("CABECERA_IP"); v != "" && v != "CF-Connecting-IP" {
		return errors.New("CABECERA_IP debe quedar vacía en local o ser CF-Connecting-IP en Render")
	}
	return nil
}
