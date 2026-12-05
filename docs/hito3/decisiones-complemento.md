### 3. WebSocket frente a SSE y sondeo

**Qué elegimos**
Conservar el WebSocket del compañero: una conexión autenticada, varias pestañas por cuenta y selección del destinatario en el servidor.

**Qué descartamos**
Reemplazarlo por sondeo o SSE. SSE podría cubrir avisos unidireccionales, pero el enunciado exige WebSocket.

**Por qué**
El cliente se entera del cambio después del commit y consulta el dato confirmado. No necesita repetir consultas para descubrir cada cambio, y otro cliente no recibe el aviso. El sondeo que ya existe se conserva como recuperación del estado de un pago si se pierde la conexión.

### 4. Reportes por GraphQL y el resto por REST

**Qué elegimos**
GraphQL para ventas y recompensas más canjeadas; REST para las operaciones existentes.

**Qué descartamos**
Reescribir compras, pagos y canjes como mutaciones GraphQL o construir un endpoint distinto para cada combinación de campos del reporte.

**Por qué**
El administrador pide los campos de sus dos reportes en una consulta. La máquina de estados y sus códigos HTTP existentes conservan su contrato. Se limita el árbol sintáctico a profundidad 8 y complejidad 200, incluyendo fragmentos y rechazando ciclos; el periodo máximo del reporte es de 366 días.

### 5. La plataforma del cliente

**Qué elegimos**
Conservar HTML, CSS y JavaScript del cliente recibido, añadiendo componentes que usan sus mismas clases y sesión en memoria.

**Qué descartamos**
Cambiar a otro framework, rediseñar el producto o volver a implementar el recorrido de compra.

**Por qué**
El cliente ya permite registrarse, comprar y canjear desde un navegador. La ampliación mantiene esa experiencia y evita una instalación adicional para las personas que llegan desde una red social.

### 6. Cambios encontrados en las pruebas con usuarios

**Qué cambiamos**
Pendiente: todavía no se han ejecutado las cinco pruebas con personas reales. Los ajustes técnicos de Codex y los ensayos con cuentas ficticias no se atribuyen a usuarios.

**Por qué**
Las mejoras se decidirán después de observar dificultades reales, con su texto, fecha, commit y capturas antes/después. No se inventa esta evidencia para completar el apartado.

### 7. Los dos proveedores de IA

**Qué elegimos**
La interfaz Modelo y los adaptadores REST Gemini/Groq de la guía 2, adaptados a recompensas. PROVEEDOR_IA elige gemini o groq; GEMINI_MODELO y GROQ_MODELO cambian el modelo sin tocar el negocio.

**Qué descartamos**
Llamar al proveedor desde el navegador, exponer claves al cliente o creer sin validar el catálogo propuesto por un modelo.

**Por qué**
El proveedor recibe preferencia, saldo y catálogo, sin nombre ni correo de la cuenta. El servidor comprueba el identificador y calcula las opciones y puntos faltantes. La IA no escribe puntos ni canjes. El timeout es de 4 segundos y la cuota predeterminada 10/hora por cuenta. Se probaron ambos adaptadores con proveedores falsos; falta la verificación con claves reales.

### 8. Herramientas del servidor MCP

**Qué elegimos**
consultar_puntos, listar_recompensas, ver_canje, solicitar_canje y cambiar_estado_canje. Las dos últimas escriben con los permisos del actor y pasan por el mismo servicio que REST.

**Qué descartamos**
Cobrar o recibir números de tarjeta desde un asistente, eliminar cuentas, borrar recompensas y consultar directamente la base desde las herramientas.

**Por qué**
La guía exige otra puerta al mismo negocio y al mismo WebSocket. El token validado determina la identidad; el servicio rechaza permisos y transiciones antes de escribir. Las herramientas registran nombre, usuario y resultado, sin credenciales. /mcp vive dentro de la API con el SDK oficial v1.8.0 y Streamable HTTP stateless.
