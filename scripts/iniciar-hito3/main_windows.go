package main

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	archivoEntorno = ".env.hito3"
	clienteLocal   = "http://localhost:5173/?ref=prueba"
	contextoDocker = "desktop-linux"
	nombreProyecto = "lealcaf-hito3"
)

var clavesPrivadas = []string{
	"DB_MIGRATION_PASSWORD", "DB_API_PASSWORD", "JWT_SECRET",
	"DEMO_CLIENT_PASSWORD", "DEMO_ADMIN_PASSWORD", "DB_COLA_PASSWORD",
	"DB_PAGOS_MIGRATION_PASSWORD", "DB_PAGOS_API_PASSWORD",
}

var archivosCompose = []string{"compose.yaml", "compose.hito3.yaml", "compose.extensiones.yaml"}

func main() {
	verificar := len(os.Args) == 2 && os.Args[1] == "--verificar"
	fmt.Println("LealCafé · Hito 3")
	if err := ejecutar(verificar); err != nil {
		fmt.Fprintln(os.Stderr, err)
		if !verificar {
			fmt.Println("\nPresiona Enter para cerrar.")
			_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
		}
		os.Exit(1)
	}
}

func ejecutar(verificar bool) error {
	programa, err := os.Executable()
	if err != nil {
		return errors.New("No pude ubicar el ejecutable.")
	}
	directorio := filepath.Dir(programa)
	archivosNecesarios := append([]string{"cliente/index.html"}, archivosCompose...)
	for _, nombre := range archivosNecesarios {
		if _, err := os.Stat(filepath.Join(directorio, nombre)); err != nil {
			return fmt.Errorf("Falta %s. Abre el ejecutable desde la carpeta del Hito 3, junto a compose.yaml.", nombre)
		}
	}
	docker, err := exec.LookPath("docker.exe")
	if err != nil {
		return errors.New("Docker Desktop no está disponible. Ábrelo o instálalo y vuelve a ejecutar este archivo.")
	}
	creado, err := prepararEntorno(directorio)
	if err != nil {
		return err
	}
	if creado {
		fmt.Println("Configuración local creada en .env.hito3.")
	}
	ctx, cancelar := context.WithTimeout(context.Background(), 25*time.Minute)
	defer cancelar()
	proyecto := proyectoLocal{docker: docker, directorio: directorio, entorno: entornoDocker()}
	if err := proyecto.compose(ctx, "config", "--quiet").Run(); err != nil {
		return errors.New("Docker Compose no pudo validar la configuración. Revisa .env.hito3 desde el Bloc de notas.")
	}
	if verificar {
		fmt.Println("Configuración de Docker Compose válida.")
		return nil
	}
	if err := proyecto.iniciarDocker(ctx); err != nil {
		return err
	}
	fmt.Println("Iniciando LealCafé. La primera vez Docker puede tardar varios minutos.")
	levantar := proyecto.compose(ctx, "up", "-d", "--build")
	levantar.Stdout, levantar.Stderr = os.Stdout, os.Stderr
	if err := levantar.Run(); err != nil {
		return errors.New("LealCafé no pudo iniciar. Revisa el mensaje de Docker que aparece arriba.")
	}
	puerto, err := proyecto.compose(ctx, "port", "pagos", "8081").Output()
	if err != nil {
		return errors.New("Docker no pudo indicar el puerto de Pagos.")
	}
	_, numero, err := net.SplitHostPort(strings.TrimSpace(string(puerto)))
	if err != nil {
		return errors.New("Docker devolvió un puerto de Pagos inválido.")
	}
	if err := esperarWeb(ctx, []string{
		"http://127.0.0.1:8080/salud",
		"http://127.0.0.1:" + numero + "/salud",
		clienteLocal,
	}); err != nil {
		estado := proyecto.compose(ctx, "ps", "-a")
		estado.Stdout, estado.Stderr = os.Stdout, os.Stderr
		_ = estado.Run()
		return err
	}
	fmt.Println("LealCafé listo en " + clienteLocal)
	navegador := exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", clienteLocal)
	if err := navegador.Start(); err != nil {
		return errors.New("Abre la dirección anterior en tu navegador.")
	}
	_ = navegador.Process.Release()
	return nil
}

func prepararEntorno(directorio string) (bool, error) {
	destino := filepath.Join(directorio, archivoEntorno)
	if _, err := os.Stat(destino); err == nil {
		return false, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return false, errors.New("No pude comprobar el archivo .env.hito3.")
	}
	plantilla, err := os.ReadFile(filepath.Join(directorio, ".env.example"))
	if err != nil {
		return false, errors.New("Falta .env.example para preparar la configuración local.")
	}
	privadas := make(map[string]bool, len(clavesPrivadas))
	for _, clave := range clavesPrivadas {
		privadas[clave] = true
	}
	lineas := strings.Split(strings.ReplaceAll(string(plantilla), "\r\n", "\n"), "\n")
	for i, linea := range lineas {
		clave, _, _ := strings.Cut(linea, "=")
		if privadas[clave] {
			var datos [24]byte
			if _, err := rand.Read(datos[:]); err != nil {
				return false, errors.New("No pude generar las contraseñas locales.")
			}
			lineas[i] = clave + "=" + hex.EncodeToString(datos[:])
			delete(privadas, clave)
		}
	}
	if len(privadas) != 0 {
		return false, errors.New("A .env.example le faltan variables del Hito 3.")
	}
	archivo, err := os.OpenFile(destino, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if errors.Is(err, os.ErrExist) {
		return false, nil
	}
	if err != nil {
		return false, errors.New("No pude crear .env.hito3 en la carpeta del proyecto.")
	}
	_, escritura := archivo.WriteString(strings.Join(lineas, "\n"))
	cierre := archivo.Close()
	if escritura != nil || cierre != nil {
		_ = os.Remove(destino)
		return false, errors.New("No pude guardar la configuración local.")
	}
	return true, nil
}

type proyectoLocal struct {
	docker     string
	directorio string
	entorno    []string
}

func entornoDocker() []string {
	var entorno []string
	for _, variable := range os.Environ() {
		clave, _, _ := strings.Cut(variable, "=")
		clave = strings.ToUpper(clave)
		switch {
		case strings.HasPrefix(clave, "DB_"), strings.HasPrefix(clave, "DEMO_"), strings.HasPrefix(clave, "COMPOSE_"),
			strings.HasPrefix(clave, "GEMINI_"), strings.HasPrefix(clave, "GROQ_"),
			clave == "JWT_SECRET", clave == "PAGOS_PORT", clave == "PORT", clave == "DOCKER_HOST", clave == "DOCKER_CONTEXT",
			clave == "PROVEEDOR_IA", clave == "LIMITE_IA_POR_HORA", clave == "ORIGENES_PERMITIDOS", clave == "CABECERA_IP":
			continue
		}
		entorno = append(entorno, variable)
	}
	return entorno
}

func (p proyectoLocal) comando(ctx context.Context, argumentos ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, p.docker, argumentos...)
	cmd.Dir, cmd.Env = p.directorio, p.entorno
	return cmd
}

func (p proyectoLocal) compose(ctx context.Context, operacion ...string) *exec.Cmd {
	args := []string{
		"--context", contextoDocker, "compose", "--project-name", nombreProyecto, "--env-file", archivoEntorno,
	}
	for _, archivo := range archivosCompose {
		args = append(args, "-f", archivo)
	}
	return p.comando(ctx, append(args, operacion...)...)
}

func (p proyectoLocal) iniciarDocker(ctx context.Context) error {
	ctxMotor, cancelar := context.WithTimeout(ctx, 2*time.Minute)
	defer cancelar()
	disponible := func() bool {
		ctxConsulta, cancelar := context.WithTimeout(ctxMotor, 5*time.Second)
		defer cancelar()
		salida, err := p.comando(ctxConsulta, "--context", contextoDocker, "info", "--format", "{{.OSType}}").Output()
		return err == nil && strings.TrimSpace(string(salida)) == "linux"
	}
	if disponible() {
		return nil
	}
	fmt.Println("Abriendo Docker Desktop y esperando el motor Linux…")
	salida, err := p.comando(ctxMotor, "desktop", "start", "--detach").CombinedOutput()
	if err != nil && !disponible() {
		detalle := strings.TrimSpace(string(salida))
		if detalle != "" {
			fmt.Fprintln(os.Stderr, detalle)
		}
		return errors.New("Abre Docker Desktop desde el menú Inicio. Cuando el motor Linux esté listo, vuelve a abrir este ejecutable.")
	}
	for ctxMotor.Err() == nil {
		if disponible() {
			return nil
		}
		time.Sleep(2 * time.Second)
	}
	return errors.New("El motor Linux de Docker Desktop no está listo. Revisa Docker Desktop y vuelve a abrir el ejecutable.")
}

func esperarWeb(ctx context.Context, urls []string) error {
	ctx, cancelar := context.WithTimeout(ctx, 90*time.Second)
	defer cancelar()
	cliente := &http.Client{
		Timeout:   2 * time.Second,
		Transport: &http.Transport{},
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	defer cliente.CloseIdleConnections()
	for _, direccion := range urls {
		for {
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, direccion, nil)
			if err != nil {
				return err
			}
			res, err := cliente.Do(req)
			if err == nil {
				_ = res.Body.Close()
				if res.StatusCode == http.StatusOK {
					break
				}
			}
			if ctx.Err() != nil {
				return fmt.Errorf("LealCafé aún no responde en %s. Revisa el estado de los servicios.", direccion)
			}
			time.Sleep(time.Second)
		}
	}
	return nil
}
