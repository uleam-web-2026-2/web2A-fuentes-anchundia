# MCP de LealCafé

Referencia: guía 3, SDK oficial github.com/modelcontextprotocol/go-sdk v1.8.0. El servidor usa Streamable HTTP stateless en /mcp dentro de la API. /salud es el mismo de la API. No se accede a GORM, database/sql ni sqlc desde el paquete herramientas.

JWT: el mismo validador de la API; Bearer recomendado. Se acepta ?token= por compatibilidad con el procedimiento docente y se elimina de los logs. Cada herramienta recibe la identidad autenticada, llama al servicio y registra herramienta/usuario/resultado con slog JSON. Sin token se rechaza; un cliente no puede cambiar el estado de un canje y no puede consultar uno ajeno.

Herramientas y argumentos: parte 7 de la hoja. solicitar_canje y cambiar_estado_canje escriben; las restantes consultan. Un pago y una eliminación deliberadamente no se exponen a un asistente.

## Inspector

Con Node 20 o posterior y un token **nuevo** obtenido de /login, configurar las variables solo en el entorno privado:

```powershell
npx -y @modelcontextprotocol/inspector --cli $env:MCP_URL --transport http --header "Authorization: Bearer $env:MCP_JWT" --method tools/list
npx -y @modelcontextprotocol/inspector --cli $env:MCP_URL --transport http --header "Authorization: Bearer $env:MCP_JWT" --method tools/call --tool-name consultar_puntos
```

MCP_URL es la URL real /mcp, sin token. No pegar el JWT en este documento, capturas o argumentos guardados. Para la interfaz gráfica, seguir la guía con Streamable HTTP. Probar cliente/admin, consulta propia, consulta ajena, 401, 403 sin cambio y 422 con transición prohibida.

## Asistente de lenguaje natural

La guía indica Claude → Customize → Connectors → Add custom connector, con la URL real y el token de la persona (si no admite cabeceras, ?token= y No sign-in). El token vence: renovarlo según la sesión configurada. Si el conector no conserva el token en cada petición, comprobarlo con Inspector y registrar el fallo sin mostrar credenciales, como advierte la guía.

Ensayo de escritura: abrir el cliente dueño de un canje solicitado y, desde el asistente con un token de administrador, solicitar «confirma el canje <id>». El servicio confirma su estado una vez y el mismo hub envía el aviso al cliente. Una persona con rol cliente no puede hacer esa confirmación por MCP. No usar números inventados de canjes como si ya existieran.

Inspector contra publicación, Claude y la captura de respaldo real siguen pendientes de configuración externa. Las pruebas locales con el cliente oficial del SDK no se presentan como una demostración ya realizada con Claude.
