# Qué pide el ingeniero y por qué se preparó cada parche

El docente **no exige entregar archivos .patch**. Exige un producto y documentos que cumplan las comprobaciones de su rúbrica. Los parches son propuestas de Codex para hacer revisables los cambios a archivos originales, conforme a la misión del usuario. No deben presentarse como material proporcionado por el ingeniero.

## Estado de las autorizaciones

- Grupo A: autorizado expresamente por el usuario y aplicado sobre diez originales.
- Grupo B: autorizado expresamente por el usuario; corrección aditiva del aviso y actualización dirigida de seguridad aplicada.
- Grupo C: aplicado después de entregar esta trazabilidad y recibir la instrucción posterior «RU HAZ LO QUE EL INGENIERO PIDA». Se mantuvieron explícitamente pendientes las evidencias humanas y externas.
- Frontera HTTP (3.4): añadida bajo esa última instrucción, con un ajuste en la composición de main.go y sin mover ni borrar originales. Se conservan manejadores heredados; ver la salvedad de revisión literal en arquitectura.md.
- Guía 1, paso 1.6: resultado_pago_gorm.go corrige el bloqueo por mensajes inválidos; conserva reintento de errores reales. Ajuste explicado bajo la instrucción posterior, no una aprobación individual del grupo A/B.

## Grupo C: los tres documentos existentes

### C1. docs/hito3_hoja.md

**Qué exige el ingeniero.** Enunciado/rúbrica, apartado 8, páginas 12–13: la hoja debe tener diez partes con los títulos indicados. La página 12 enumera las partes 1–7 y la página 13 las partes 8–10. Los criterios 1.1, 1.2, 1.4, 2.1, 2.2, 2.4, 2.6 y 2.7 usan datos de esa hoja para la revisión automática o del repositorio.

**Qué se recibió.** Un borrador con las partes 2, 3, 4 y 5: cliente, matriz de rutas, mensajes de pagos y WebSocket. Ese contenido se conserva.

**Qué propone el parche.** Añadir la parte 1 y las partes 6–10; ampliar las tablas de pantallas/rutas con GraphQL, IA, consultas y embudo; aclarar el id del rechazo ya corregido con autorización B. Las URLs reales, credenciales públicas de demostración, publicación social, SUS, estadísticas y PR siguen pendientes. No se completan con datos inventados.

**Qué es decisión de implementación.** Los nombres de las dos consultas, la cuota concreta 10/hora, los nombres de cinco herramientas y las rutas adaptadas a LealCafé son decisiones del proyecto dentro de los límites del docente. El profesor exige dos reportes, máximo 20 llamadas en el periodo elegido y tres o más herramientas con al menos una de escritura; no prescribe esos nombres para LealCafé.

**Fragmento exacto revisable.** [hito3_hoja.md.patch](propuestas-documentacion/hito3_hoja.md.patch). El texto nuevo se conserva también en hoja-parte1.md y hoja-partes6a10.md. Alternativa sin tocar el original: mantener estos complementos separados, sabiendo que el revisor busca la información en docs/hito3_hoja.md y podría no encontrarla.

### C2. docs/decisiones.md

**Qué exige el ingeniero.** Enunciado/rúbrica, apartado 5.4, páginas 10–11: una sección «Hito 3» que responda ocho preguntas. Para cada una exige «Qué elegimos», «Qué descartamos» y «Por qué»; para la pregunta 6, «Qué cambiamos» y «Por qué». Lo comprueba el criterio 3.4, página 19. El tema WebSocket también aparece en §4.3, página 7; los proveedores en guía 2 paso 2.4, página 8; las herramientas en guía 3 paso 3.3, página 8.

**Qué se recibió.** La sección Hito 3 con las decisiones 1 y 2: cola e idempotencia.

**Qué propone el parche.** Conservar ambas y añadir las decisiones 3–8: WebSocket, GraphQL, plataforma, cambios por pruebas humanas, proveedores de IA y herramientas MCP. La decisión 6 declara expresamente que las pruebas humanas están pendientes: no atribuye los cambios técnicos de Codex a observaciones de personas.

**Qué es decisión de implementación.** La justificación concreta de conservar el cliente HTML/CSS/JS y las herramientas elegidas es del equipo/proyecto, no una cita del profesor. La estructura y las ocho preguntas sí son obligatorias.

**Fragmento exacto revisable.** [decisiones.md.patch](propuestas-documentacion/decisiones.md.patch). Texto añadido: decisiones-complemento.md. Alternativa: conservar el complemento sin integrarlo; quedaría incompleta la comprobación que busca ocho decisiones en docs/decisiones.md.

### C3. cliente/privacidad.html

**Qué exige el ingeniero.** Enunciado/rúbrica §3.2, página 4: aviso en página propia, enlazado desde registro, con estos seis títulos exactos: «Qué datos pedimos», «Para qué los usamos», «Quién los ve», «Analítica», «Inteligencia artificial» y «Contacto»; el contacto debe ser opcional. §4.6, página 8, y guía 2 paso 2.4, página 8: informar el envío de datos a un proveedor de IA. Criterios 1.2 y 2.6, páginas 17–18.

**Qué se recibió.** Los seis títulos y el enlace desde registro ya existen. Sin embargo, los párrafos solo describen el corte anterior, sin analítica externa ni el asistente nuevo.

**Qué propone el parche.** Cambiar únicamente los párrafos de Analítica e Inteligencia artificial y añadir una aclaración en Contacto. No cambia títulos, estilos, formularios ni el diseño. Identifica qué datos envía el asistente, que no envía nombre/correo de la cuenta, y que el contacto es opcional. Cloudflare se describe como condicionado a su activación: el identificador real sigue vacío y no se afirma que ya se estén midiendo visitas externas.

**Qué es decisión de implementación.** Elegir Cloudflare entre las cuatro opciones admitidas por el apartado 3.4, página 5, es una propuesta del proyecto. Gemini y Groq sí están indicados por el enunciado y guía 2. La redacción del aviso es nueva, adaptada a los tratamientos reales de LealCafé; no es una plantilla textual del profesor.

**Precisión sobre proveedores.** Se consultaron las condiciones primarias para no copiar una afirmación genérica de la guía como si las políticas de ambos fueran idénticas. Google explica uso de contenidos de servicios gratuitos para mejorar sus productos; Groq explica retención limitada por fiabilidad/abuso y sus controles. Fuentes: [Gemini](https://aistudio.google.com/docs/terms#data-use-unpaid), [Groq](https://console.groq.com/docs/your-data), [Cloudflare](https://developers.cloudflare.com/web-analytics/about/). No se inventa un proveedor activo ni una credencial.

**Fragmento exacto revisable.** [privacidad.html.patch](propuestas-documentacion/privacidad.html.patch). Propuesta explicada en privacidad-propuesta.md. Alternativa: no activar servicios externos hasta integrar el aviso aprobado; la preparación de publicación lo comprueba.

## Grupos A y B ya autorizados: trazabilidad resumida

| Cambio autorizado | Exigencia del docente | Qué parte es propuesta de Codex |
| --- | --- | --- |
| Registrar GraphQL, IA y MCP en main.go | §4.4/4.6/4.7; guías 2 paso 2.2 y 3 paso 2.3 | Agrupar el cableado en un paquete nuevo extensiones; no es una carpeta prescrita literalmente para LealCafé. |
| SDK oficial MCP v1.8.0 | Guía 3 paso 2.1, página 4 | Ninguna sustitución de SDK. |
| graphql-go v0.8.1 | Dos reportes GraphQL con control de sesión/rol y límite, §4.4 | La biblioteca se eligió porque los archivos recibidos no incluyen una guía GraphQL separada ni una biblioteca prescrita. Se presentó al autorizar A. |
| CORS y WS por orígenes de entorno | Despliegue paso 1.4; 2.3 y 2.5 | Reutilizar una función nueva de configuración conservando localhost por defecto. |
| IP de login configurable | Despliegue paso 1.5, páginas 4–5 | Adaptación del ejemplo Chi al Gin existente; se conserva la cuota original. |
| Conexión DATABASE_URL con TLS | Despliegue pasos 1.2 y fase 2 | Funciones nuevas que conservan la conexión local y no reescriben db.go para esa integración. |
| SQL de secuencias sin concatenación | Criterio 2.5, página 18 | Siete consultas literales para los nombres reales recibidos; no se afirma que el escape original de PostgreSQL fuera una inyección explotable. |
| Carga de componentes nuevos del cliente | Integración del producto, 1.1, 2.4 y 2.6 | Dos scripts y tres puntos de conexión con la sesión, conservando CSS y tecnología. |
| Exclusión del respaldo de auditoría | Secretos fuera del repositorio, 2.5; conservación ordenada por el usuario | Nombre de carpeta local .hito3-auditoria. El profesor no exige ese nombre. |
| id del aviso rechazado | §4.3, página 7; guía 1 §5, página 14 | Serialización aditiva que usa pago_id si no existe compra, conservando los ids numéricos originales. |
| Go 1.27.4 y parches de dependencias | govulncheck sin vulnerabilidades alcanzables, 3.4 | Las versiones exactas proceden del escáner actual y su resolución de dependencias; no son números copiados como obligación de una guía antigua. |

## Lo que no se ha autorizado ni se presenta como terminado

No se han desplegado servicios, hecho push/merge, alterado datos del proyecto, creado evidencias humanas ni anticipado el cambio anunciado. La frontera HTTP activa cumple la separación y tiene prueba AST; los manejadores heredados siguen en el paquete original como compatibilidad, una salvedad que no se oculta. Los ensayos técnicos y las capturas locales no se hacen pasar por pruebas de cinco personas ni por evidencia de publicación.
