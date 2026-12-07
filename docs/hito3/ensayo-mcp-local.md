# Ensayo local de MCP y WebSocket

Este recorrido crea y confirma un canje con cuentas ficticias. Consume puntos del cliente local, conserva el canje y no elimina datos. No necesita claves de IA, Claude, estadísticas ni Render. Requiere Node 22 o posterior con WebSocket integrado y el entorno local del [README del hito](../../README_HITO3.md) iniciado con dos clientes, un administrador, una sucursal y recompensas activas. El primer cliente debe tener puntos suficientes. No usar cuentas ni bases de producción.

## Ejecutar

Usar el archivo privado del entorno local que contiene `DEMO_CLIENT_PASSWORD` y `DEMO_ADMIN_PASSWORD`. Ambos clientes ficticios deben compartir esa contraseña de ensayo. El archivo debe permanecer fuera del control de versiones; `.env` y `.env.*` ya están excluidos. No pegar claves en argumentos ni en capturas.

Desde la raíz del repositorio, en PowerShell:

```powershell
$env:LEALCAFE_ENSAYO_API = 'http://localhost:8080'
node --env-file=.env.hito3 scripts/verificar-mcp-local.mjs --confirmar-entorno-local
```

Si la API utiliza otro puerto local, modificar esa variable. El script acepta únicamente HTTP en `localhost`, `127.0.0.1` o `[::1]`, rechaza URLs con credenciales y no sigue redirecciones HTTP. La bandera confirma que se trata de una base de ensayo: que la API sea local no garantiza que su base también lo sea; revisar la configuración de Docker antes de ejecutar.

Las cuentas predeterminadas son `cliente`, `cliente2` y `admin`; la sucursal es `1`. Se pueden cambiar con `LEALCAFE_ENSAYO_CLIENTE`, `LEALCAFE_ENSAYO_OTRO_CLIENTE`, `LEALCAFE_ENSAYO_ADMIN` y `LEALCAFE_ENSAYO_SUCURSAL`. Consultar las opciones con `node scripts/verificar-mcp-local.mjs --help`.

## Qué comprueba

1. Crea un canje solicitado con saldo ficticio suficiente.
2. MCP sin sesión devuelve 401.
3. Inicializa MCP con tres identidades y lista cinco herramientas con descripción y esquema.
4. Un cliente consulta sus puntos mediante MCP.
5. El cliente no confirma: obtiene 403 y el estado sigue solicitado.
6. Otro cliente no puede consultar ese canje.
7. El administrador confirma mediante MCP; el dueño recibe `estado_cambiado` en menos de cinco segundos y se descuenta el coste correcto.
8. Repetir la confirmación devuelve 422 y no descuenta puntos otra vez.
9. El segundo cliente permanece conectado cinco segundos y no recibe el aviso ajeno.

Genera `.hito3-auditoria/mcp-websocket-local.json`, excluido de Git. Incluye fechas, resultados, identificador del canje y latencia; no guarda JWT ni contraseñas. Devuelve código de salida distinto de cero si falla una comprobación. Las tres autenticaciones cuentan para el límite de cinco intentos por minuto: esperar al menos un minuto antes de repetir. Cada ejecución exitosa consume los puntos de una recompensa; un fallo posterior al alta también puede dejar un canje solicitado. Consultar el informe y el entorno antes de repetir; no reponer puntos en producción.

## Alcance para la defensa

El 5 de diciembre de 2026, a las 22:41 de Ecuador (03:41 UTC del día 6), el script completó las nueve comprobaciones contra Docker local con bases exclusivas. El canje ficticio `4` pasó de solicitado a confirmado, descontó 40 puntos una vez y produjo el aviso en 19 ms. El [informe conservado](evidencias-tecnicas/mcp-websocket-local.json) contiene únicamente datos sintéticos y no incluye sesiones. Corresponde al código de aplicación `3847687`, antes del commit que incorpora este script y su documentación. La evidencia no garantiza el resultado de futuras ejecuciones.

Explicar: «MCP obtiene la identidad de la sesión y llama al mismo servicio de negocio. La autorización rechaza al cliente antes de escribir; la confirmación del administrador descuenta una vez y el servicio avisa al dueño después del commit».

Este ensayo usa llamadas JSON-RPC por HTTP y WebSocket reales. No es el Inspector oficial ni una conversación con Claude. Esos recorridos requieren su propia evidencia. Tampoco sustituye las cinco pruebas humanas, las respuestas SUS o las estadísticas de campaña.
