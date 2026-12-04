package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
)

type conexionSalud interface {
	Ping(context.Context) error
}

func servidor(pagos, cola conexionSalud) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /salud", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		ctx, cancelar := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancelar()
		if pagos.Ping(ctx) != nil || cola.Ping(ctx) != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"estado":"no_disponible"}`))
			return
		}
		_, _ = w.Write([]byte(`{"estado":"ok"}`))
	})
	return mux
}

func ejecutar(ctx context.Context, args []string, logger *slog.Logger) error {
	if len(args) > 1 || (len(args) == 1 && args[0] != "migrar") {
		return errors.New("comando inválido: use pagos o pagos migrar")
	}

	base, err := abrirBase(ctx, "PAGOS_DATABASE_URL", os.Getenv("PAGOS_DATABASE_URL"))
	if err != nil {
		return err
	}
	defer base.Close()
	if len(args) == 1 {
		migracion, cancelar := context.WithTimeout(ctx, 15*time.Second)
		defer cancelar()
		return migrarCobros(migracion, base)
	}

	cola, err := abrirBase(ctx, "COLA_DATABASE_URL", os.Getenv("COLA_DATABASE_URL"))
	if err != nil {
		return err
	}
	defer cola.Close()

	puerto := os.Getenv("PORT")
	if puerto == "" {
		puerto = "8081"
	}
	n, err := strconv.Atoi(puerto)
	if err != nil || n < 1 || n > 65535 {
		return errors.New("PORT debe ser un puerto válido")
	}
	listener, err := net.Listen("tcp", net.JoinHostPort("", puerto))
	if err != nil {
		return errors.New("no se pudo abrir el puerto de pagos")
	}
	defer listener.Close()

	httpServer := &http.Server{
		Handler: servidor(base, cola), ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second,
	}
	workerCtx, detenerWorker := context.WithCancel(ctx)
	p := procesador{cola: cola, cobros: cobrosPostgres{base: base}, log: logger}
	finWorker := make(chan struct{})
	go func() {
		defer close(finWorker)
		p.ejecutar(workerCtx)
	}()
	defer func() {
		detenerWorker()
		<-finWorker
	}()

	finHTTP := make(chan error, 1)
	go func() { finHTTP <- httpServer.Serve(listener) }()
	logger.Info("servicio de pagos iniciado", "puerto", puerto)
	select {
	case <-ctx.Done():
		cierre, cancelar := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancelar()
		if err := httpServer.Shutdown(cierre); err != nil {
			_ = httpServer.Close()
			return errors.New("no se pudo apagar el servidor de pagos normalmente")
		}
	case err := <-finHTTP:
		if !errors.Is(err, http.ErrServerClosed) {
			return errors.New("se interrumpió el servidor de pagos")
		}
	}
	return nil
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	ctx, cancelar := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancelar()
	if err := ejecutar(ctx, os.Args[1:], logger); err != nil {
		logger.Error("servicio de pagos detenido", "error", err.Error())
		os.Exit(1)
	}
}
