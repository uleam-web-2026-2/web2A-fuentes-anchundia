package main

import (
	"context"
	"errors"
	"fidelizacion/internal/fidelizacion"
	"fidelizacion/internal/extensiones"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"time"
)

func main() {
	fidelizacion.ConfigurarRegistroJSON()
	if configuracion := os.Getenv("ENV_FILE"); configuracion != "" {
		if err := godotenv.Load(configuracion); err != nil {
			log.Fatal("No se pudo leer ENV_FILE")
		}
	} else {
		_ = godotenv.Load()
	}
	migracion := len(os.Args) == 2 && os.Args[1] == "migrar"
	if len(os.Args) > 1 && !migracion {
		log.Fatal("uso: servidor [migrar]")
	}
	conectar := fidelizacion.ConectarEntorno
	if migracion {
		conectar = fidelizacion.ConectarMigracionEntorno
	}
	duracion := time.Hour
	if valor := os.Getenv("JWT_TTL"); valor != "" {
		var err error
		duracion, err = time.ParseDuration(valor)
		if err != nil || duracion <= 0 {
			log.Fatal("JWT_TTL debe ser una duración positiva, por ejemplo 1h")
		}
	}
	puerto := os.Getenv("PORT")
	if puerto == "" {
		puerto = "8080"
	}
	numero, err := strconv.Atoi(puerto)
	if err != nil || numero < 1 || numero > 65535 {
		log.Fatal("PORT debe estar entre 1 y 65535")
	}
	db, err := conectar()
	if err != nil {
		log.Fatalf("No se pudo conectar a la base: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal(err)
	}
	defer sqlDB.Close()
	if migracion {
		if err := fidelizacion.PrepararConPermisos(db); err != nil {
			log.Fatalf("No se pudo migrar y asignar permisos: %v", err)
		}
		log.Println("Migración, datos demo opcionales y permisos completados")
		return
	}
	auth, err := fidelizacion.NuevaAutenticacion(db, os.Getenv("JWT_SECRET"), duracion)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("PostgreSQL: base %s en %s:%s", os.Getenv("DB_NAME"), os.Getenv("DB_HOST"), os.Getenv("DB_PORT"))
	modo := os.Getenv("GIN_MODE")
	if modo == "" {
		modo = gin.ReleaseMode
	}
	gin.SetMode(modo)
	r := gin.New()
	r.Use(fidelizacion.CORS())
	r.Use(fidelizacion.OcultarTokenMCP(), fidelizacion.OcultarTokenWS(), fidelizacion.RegistroGinJSON(), gin.Recovery())
	_ = r.SetTrustedProxies(nil)
	r.Use(func(c *gin.Context) { c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20); c.Next() })
	// El servicio y el transporte solo reciben el puerto del negocio.
	var repo fidelizacion.Repositorio
	switch adaptador := os.Getenv("REPOSITORY_ADAPTER"); adaptador {
	case "", "sqlc":
		repo = fidelizacion.NuevoRepositorioSqlc(&fidelizacion.RepositorioGORM{DB: db}, sqlDB)
	case "gorm":
		repo = &fidelizacion.RepositorioGORM{DB: db}
	default:
		log.Fatal("REPOSITORY_ADAPTER debe ser sqlc o gorm")
	}
	ctx, cancelar := context.WithCancel(context.Background())
	defer cancelar()
	servicio := extensiones.ConectarNegocio(r, repo, auth, duracion)
	if err := extensiones.Registrar(r, sqlDB, servicio, auth); err != nil {
		log.Fatal(err)
	}
	go servicio.EscucharResultadosPago(ctx)
	r.GET("/salud", func(c *gin.Context) {
		pingCtx, fin := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer fin()
		if err := sqlDB.PingContext(pingCtx); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"estado": "sin conexión"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"estado": "ok"})
	})
	// El puerto publicado por Docker debe alcanzar al servidor en su interfaz de red.
	servidor := &http.Server{Addr: net.JoinHostPort(os.Getenv("BIND_HOST"), puerto), Handler: r, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 20 * time.Second, IdleTimeout: 60 * time.Second}
	log.Printf("LealCaf listo en http://localhost:%s", puerto)
	if err := servidor.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
