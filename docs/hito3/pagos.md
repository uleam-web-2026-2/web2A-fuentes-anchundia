# Pagos simulados · LealCafé

## Cómo se reparten el trabajo la API y Pagos

1. La API guarda una solicitud y el evento `pago_solicitado` en la misma transacción. Devuelve `202` con `pago_id`, estado y la ruta de consulta. La API no llama por HTTP a Pagos.
2. Pagos lee la cola `eventos_pago` con `lealcaf_cola`. Procesa exclusivamente tarjetas simuladas y guarda el resultado en su base propia, en `cobros`. El `pago_id` es la clave primaria. La tarjeta de prueba aprobada con el cupón `BIENVENIDA10` baja el combo de 500 a 450 centavos.
3. Pagos publica el resultado y marca el mensaje de entrada en una transacción de la cola. Si recibe de nuevo la misma clave, reutiliza el primer cobro guardado.
4. La API procesa el resultado. Una aprobación registra una compra y sus puntos una sola vez. Un rechazo deja la solicitud en `rechazada` y no acredita puntos. Después de guardar, avisa solo al dueño conectado.

Al abrir Pedir, la web publicada llama a la ruta pública `/salud` de Pagos para adelantar el arranque tras un periodo de inactividad. El navegador consulta el resultado de la compra en la API. La compilación reconoce el servicio de LealCafé en Render y admite otro origen HTTPS mediante `URL_PAGOS_PUBLICA`.

## Cómo arrancar el corte local

### En Windows con doble clic

1. Ten Docker Desktop instalado y configurado para contenedores Linux.
2. En la carpeta del proyecto, abre `Iniciar Hito 3.exe`. Déjalo en la misma carpeta que `compose.yaml`, `compose.hito3.yaml` y `compose.extensiones.yaml`.
3. El ejecutable crea el archivo privado `.env.hito3` la primera vez y reutiliza su configuración en los siguientes arranques. Espera a que abra [la web local con el cupón de prueba](http://localhost:5173/?ref=prueba). La primera compilación puede tardar mientras Docker descarga las imágenes.

Si el motor Linux no inicia automáticamente, abre Docker Desktop desde el menú Inicio. Cuando termine de cargar, vuelve a abrir el ejecutable.

Para entrar al panel local, usa el usuario `admin` y el valor de `DEMO_ADMIN_PASSWORD` en tu archivo `.env.hito3`. Consulta ese archivo en privado.

En una copia nueva de Git, compila el ejecutable con Go desde la raíz del proyecto.

```powershell
go build -trimpath -o "Iniciar Hito 3.exe" .\scripts\iniciar-hito3
```

Desde la raíz del proyecto, puedes validar los tres archivos de Compose sin levantar los servicios.

```powershell
& ".\Iniciar Hito 3.exe" --verificar
```

### Arranque manual en PowerShell

Abre PowerShell en la raíz del proyecto, junto a los tres archivos de Compose. Pega únicamente las líneas de comando del bloque. Si `.env.hito3` aún no existe, copia `.env.example` con ese nombre en la carpeta del proyecto y completa las credenciales privadas. Usa valores hexadecimales distintos para las contraseñas de la cola y la base de Pagos.

```powershell
docker compose --env-file .env.hito3 -f compose.yaml -f compose.hito3.yaml -f compose.extensiones.yaml config --quiet
docker compose --env-file .env.hito3 -f compose.yaml -f compose.hito3.yaml -f compose.extensiones.yaml up -d --build
docker compose --env-file .env.hito3 -f compose.yaml -f compose.hito3.yaml -f compose.extensiones.yaml ps -a
```

El proyecto de Compose se llama `lealcaf-hito3` y conserva sus propios volúmenes. Abre [el cliente local con el cupón de prueba](http://localhost:5173/?ref=prueba). Para esta prueba deja el puerto de la API en 8080 y usa `localhost` en la dirección del cliente, que es el origen permitido por CORS y WebSocket. La API responde en `http://127.0.0.1:8080/salud` y Pagos en `http://127.0.0.1:8081/salud`. La API comprueba su propia base y sigue atendiendo si Pagos está apagado.

El siguiente comando detiene el entorno y conserva los datos. Ejecútalo desde la misma carpeta.

```powershell
docker compose --env-file .env.hito3 -f compose.yaml -f compose.hito3.yaml -f compose.extensiones.yaml stop
```

## Cómo demostrar el comportamiento

- En la web, crea una cuenta de prueba, inicia sesión con su correo, pulsa el cupón de bienvenida y solicita el combo con la tarjeta simulada aprobada. El resultado debe mostrar USD 4,50 y cuatro puntos adicionales. Puedes entrar al panel con el usuario de prueba `admin` y la contraseña `DEMO_ADMIN_PASSWORD` que configuraste en tu archivo local.
- Inicia sesión como cliente con los datos de tu entorno. Envía `POST /compras/solicitudes` con el ejemplo de [OpenAPI](../openapi.yaml) y consulta el identificador devuelto en `GET /compras/solicitudes/{id}`. Usa una `solicitud_id` distinta para una compra nueva.
- En el caso aprobado con cupón, el total pagado es 450 centavos y el saldo aumenta cuatro puntos. La tarjeta de rechazo retorna `rechazada` y el saldo se queda igual.
- Detén solo `pagos` con `docker compose --env-file .env.hito3 -f compose.yaml -f compose.hito3.yaml -f compose.extensiones.yaml stop pagos`. Haz una compra nueva y comprueba que se mantenga pendiente y que la API responda. Inicia de nuevo `pagos` con los mismos archivos de Compose y comprueba que el pago se resuelva sin volver a solicitarlo.
- Las pruebas locales corren con `go -C Trabajo_autonomo_Lealcaf_hito2 test ./...` y `go -C pagos test ./...`. La prueba `TestPostgresReintentoDevuelveElMismoCobro` se ejecuta con `PAGOS_TEST_DATABASE_URL` apuntando a una base de pruebas PostgreSQL. El módulo usa una tabla temporal para no alterar los datos de esa base.
