# Hito 3 · LealCafé

Hoja del Hito 3 con las direcciones públicas y las comprobaciones de la compra simulada desde la solicitud hasta el resultado.

## 1. Direcciones y acceso

La entrega principal se trabaja en `hito3` y se integra en `main`, la rama de publicación indicada por el equipo en Render. API y Pagos responden HTTP 200 en `/salud`. La portada, el contrato, la privacidad y la imagen social también se comprobaron con HTTPS.

| Pieza | Local con Compose completo | HTTPS publicado |
| --- | --- | --- |
| API | http://localhost:8080 | [Salud de la API](https://lealcafe-api.onrender.com/salud) |
| Pagos | http://localhost:8081 | [Salud de Pagos](https://lealcafe-pagos.onrender.com/salud) |
| Cliente | http://localhost:5173 | [LealCafé web](https://lealcafe-web.onrender.com) |
| MCP | http://localhost:8080/mcp; salud en /salud de la API | [`/mcp`](https://lealcafe-api.onrender.com/mcp), con la [salud de la API](https://lealcafe-api.onrender.com/salud) según la guía 3 |
| Contrato | http://localhost:5173/docs/api.html con el complemento Compose | [Contrato OpenAPI en Redoc](https://lealcafe-web.onrender.com/docs/api.html) |
| Registro | Cliente /#cuenta; API POST /registro | [Crear cuenta](https://lealcafe-web.onrender.com/#cuenta) |
| Privacidad | /privacidad.html en el cliente | [Privacidad](https://lealcafe-web.onrender.com/privacidad.html) |

Las cuentas sintéticas locales son cliente y cliente2 (rol cliente, personas distintas) y admin (administrador), creadas por la semilla solo con DEMO_DATA=true. Las contraseñas se configuran en el entorno privado. En Neon se creó un administrador dedicado y su acceso se conserva en privado. El acceso de demostración para el docente queda pendiente de coordinación. La prueba publicada de compra usó una cuenta ficticia con `ref=prueba`.

Petición de cambio de estado: administrador, `PATCH /canjes/{id}/estado`, cuerpo `{"estado":"confirmado"}` o `{"estado":"cancelado"}`. Usar un canje solicitado real del ensayo. Un cliente en esa misma ruta recibe 403. Sin token, una ruta protegida recibe 401.

Excepción legítima a «Datos creíbles»: **prueba**, exclusivamente por la pasarela simulada y las tarjetas ficticias que el propio docente exige mostrar como «Pago de prueba» (guía 1 §5 y enunciado §4.1). `ref=prueba` corresponde al ensayo automático; no se cuenta como campaña real. No se autoriza usar «test», «asdf» u otros textos de relleno.


## 2. El cliente

El cliente es una web adaptable con código en `cliente/`. La [portada de prueba](http://localhost:5173/?ref=prueba) muestra el combo de café con pastel por USD 5,00 y el cupón `BIENVENIDA10`. El registro pide nombre, correo y contraseña, y enlaza la página de privacidad. El acceso al panel usa el rol que devuelve la API al iniciar sesión. La [guía de arranque](hito3/pagos.md) describe cómo levantar la web, la API y Pagos.

En la compra el cliente elige una sucursal y un medio de pago simulado. El cupón válido baja el total a USD 4,50. La API registra la solicitud en estado pendiente y la web vuelve a consultar el saldo al aprobarse. El panel de administración tiene cinco apartados. Abre en Canjes con el filtro «Por atender». Pagos muestra los cobros recientes, Mostrador registra ventas del local, Clientes reúne el perfil y los puntos, y Reportes muestra ventas y recompensas canjeadas por periodo.

El registro guarda la etiqueta de origen válida recibida por el enlace. `ref=prueba` identifica el ensayo. La campaña pública, las métricas y la evaluación de usabilidad se documentarán a partir de las pruebas reales.

| Pantalla o sección (rol) | API | Carga | Sin datos | Error general |
| --- | --- | --- | --- | --- |
| /#compra (cliente) | GET /productos | Cargando productos… | Aún no hay productos disponibles. | No pudimos cargar el catálogo. |
| `/#cuenta` · iniciar sesión (público) | `POST /login` | Iniciando sesión… | Formulario en blanco | No pudimos iniciar sesión. Inténtalo de nuevo. |
| `/#cuenta` · crear cuenta (público) | `POST /registro` | Creando la cuenta… | Formulario en blanco | No pudimos crear la cuenta. Inténtalo de nuevo. |
| `/#compra` · sucursal (ambos roles) | `GET /sucursales` | Cargando sucursales… | No hay sucursales activas. | No se pudieron cargar las sucursales. |
| `/#compra` · pedido (cliente) | `POST /compras/solicitudes`, `GET /compras/solicitudes/{id}`, `/ws` | Enviando solicitud de pago… / Pago pendiente | Aún no tienes un pago en esta sesión. | No pudimos confirmar el envío. Reintenta sin cambiar la solicitud. / No pudimos consultar el estado. Volveremos a intentarlo automáticamente. |
| `/#compra` · cupón de bienvenida (cliente) | `GET /compras/cupon-bienvenida` | Consultando tu cupón… | Cupón disponible. | No pudimos consultar tu cupón. Se validará al pagar. |
| `/#mis-puntos` · mis puntos (cliente) | `GET /clientes/{id}/puntos` | Cargando puntos… | Aún no hay movimientos de puntos. | No pudimos cargar los puntos. Inténtalo de nuevo. |
| `/#canjear` · catálogo y canje (cliente) | `GET /recompensas`, `POST /canjes` | Cargando recompensas… / Solicitando canje… | Aún no hay recompensas disponibles. | No pudimos cargar las recompensas. Inténtalo de nuevo. / No pudimos solicitar el canje. Inténtalo de nuevo. |
| `/#seguimiento-canje` · Mis canjes (cliente) | `GET /mis-canjes`, `/ws` | Cargando tus canjes… | Aún no tienes canjes. Cuando solicites una recompensa, aparecerá aquí. / No tienes canjes con este estado. | No pudimos cargar tus canjes. Inténtalo de nuevo. |
| `/#seguimiento-canje` · detalle de un canje (cliente) | `GET /canjes/{id}`, `/ws` | Consultando canje… | Selecciona un canje para ver el detalle. | No pudimos consultar el canje. Inténtalo de nuevo. |
| `/#titulo-admin-pagos` · pagos recientes (administrador) | `GET /compras/solicitudes` | Cargando pagos… | Aún no hay pagos en línea. / No hay pagos para este filtro. | No pudimos cargar los pagos. Inténtalo de nuevo. |
| `/#titulo-admin-canjes` · canjes (administrador) | `GET /canjes`, `PATCH /canjes/{id}/estado`, `GET /recompensas`, `/ws` | Cargando canjes… / Actualizando canje… | No hay canjes para este filtro. | No pudimos cargar los canjes. Inténtalo de nuevo. / No pudimos actualizar el canje. Inténtalo de nuevo. |
| `/#titulo-venta` · venta de mostrador (administrador) | `GET /sucursales`, `POST /compras` | Registrando venta… | Formulario en blanco, con número de factura automático | No pudimos confirmar la venta. Reintenta con los mismos datos. |
| `/#titulo-puntos-admin` · perfil y puntos (administrador) | `GET /clientes/{id}`, `GET /clientes/{id}/puntos` | Cargando perfil… / Cargando puntos… | Aún no hay movimientos de puntos. | No pudimos cargar el perfil. Inténtalo de nuevo. / No pudimos cargar los puntos. Inténtalo de nuevo. |

La [atención presencial](hito3/atencion-presencial.md) permite registrar una ficha con nombre y teléfono, acreditar puntos mediante una venta y entregar una recompensa. Administración puede recuperar la ficha con el número de cliente o mediante `POST /clientes/presenciales/busqueda`. La vista de búsqueda usa «Buscando clientes…», «No encontramos clientes presenciales con ese teléfono.» y «No pudimos buscar el cliente. Inténtalo de nuevo.». El registro y el canje conservan una referencia para los reintentos. La migración `002_mostrador` se verificó en Neon con permisos de lectura e inserción para la API.

Los formularios muestran el mensaje de la API cuando una validación específica impide completar la acción. La página `/privacidad.html` es estática.

En la comprobación local con PostgreSQL se creó una cuenta de prueba desde el navegador, se verificaron ambos roles y se comprobó el aviso de pago con el trabajador detenido y reiniciado. El cupón dejó el cobro en USD 4,50 y acreditó cuatro puntos. El rechazo mantuvo el saldo. También se registró una venta de mostrador y se confirmó un canje, con aviso y saldo actualizado en la pantalla del cliente.

En Render se verificó por HTTP el registro, la sesión y una compra simulada con `BIENVENIDA10`. La solicitud devolvió HTTP 202 y la consulta devolvió HTTP 200 con estado `pagada` y monto de USD 4,50. Repetir la misma solicitud conservó el pago y la compra. El saldo pasó de cero a cuatro puntos una sola vez. La validación completa de las pantallas de ambos roles y la evaluación de usabilidad siguen pendientes en publicación.

### Ampliación integrada con autorización

| Pantalla o sección (rol) | API | Carga | Sin datos | Error general |
| --- | --- | --- | --- | --- |
| Botón Mi cuenta · ventana del cliente | GET /clientes/{id} | Cargando tu cuenta… | Aún no hay datos para mostrar en tu cuenta. | No pudimos cargar tu cuenta. Inténtalo de nuevo. |
| /#compra · Ver dirección de la sucursal (cliente) | GET /sucursales/{id} | Cargando la dirección… | Esta sucursal todavía no tiene una dirección registrada. | No pudimos consultar la sucursal. Inténtalo de nuevo. |
| /#titulo-puntos-admin · Consultar dirección de una sucursal (administrador) | GET /sucursales, GET /sucursales/{id} | Cargando dirección… | Sin dirección registrada. | No pudimos cargar la dirección. Inténtalo de nuevo. |
| /#asistente-hito3 · sección Recompensas (cliente) | POST /recompensas/recomendar | Buscando una recompensa para ti… | No hay recompensas disponibles en este momento. | No pudimos recomendarte una recompensa. Puedes consultar el catálogo. |
| /#asistente-hito3 · ¿Qué me alcanza? (cliente) | GET /clientes/{id}/puntos; GET /recompensas | Consultando tu saldo y las recompensas… | No hay recompensas disponibles en este momento. | No pudimos consultar tu saldo y las recompensas. Inténtalo de nuevo. |
| /#reportes-hito3 (administrador) | POST /graphql, ambas consultas de la parte 6 | Cargando reportes… | No hay operaciones en este periodo. | No pudimos cargar los reportes. Inténtalo de nuevo. |
| Portada y registro (público/cliente) | POST /embudo/visitas; POST /embudo/asociar al ingresar | El flujo de registro conserva sus estados originales | Sin referencia reconocida no se registra llegada de campaña | Un fallo de medición no impide registrarse ni comprar |
| MCP Inspector o Claude (actor autenticado) | POST /mcp | Estado del cliente MCP | Catálogo o consulta vacía según negocio | Rechazo 401/403/422 según sesión, permiso o transición |

Después de consultar un periodo con operaciones, «Guardar como PDF» abre el diálogo del navegador con la fecha y las dos tablas del informe. El formulario de Mostrador genera un número de factura de prueba y lo conserva si se reintenta con los mismos datos tras un fallo de conexión.

Los componentes nuevos reutilizan las clases CSS existentes. La sesión continúa en memoria y se retiran sus paneles al salir. El contrato canónico nuevo es docs/openapi.yaml y su HTML docs/api.html; el contrato recibido en el módulo se conserva como corte histórico.

El cliente cambia entre las vistas **Pedir**, **Recompensas**, **Mis puntos** y **Mis canjes**. El pedido anticipa subtotal, descuento y total estimado y permite desplegar la dirección de la sucursal elegida. El comprobante de compra simulada ofrece un acceso al saldo y se puede imprimir o guardar como PDF desde el navegador. El catálogo indica cuántos puntos faltan. Al solicitar una recompensa se abre **Mis canjes**, junto a **Mis puntos** en la navegación. Allí se listan las solicitudes propias por fecha, recompensa y estado. La lista y el detalle se actualizan cuando llega el aviso de la API. **Mi cuenta** abre una ventana con el número de cliente y los datos del perfil.

## 3. Matriz rol × ruta

En **Mis canjes**, el selector «Estado del canje» filtra la lista cargada entre todos, solicitados, confirmados y cancelados, sin enviar una nueva petición. El filtro se conserva al actualizar y al recibir avisos por WebSocket; al cerrar sesión vuelve a «Todos». Durante la carga queda deshabilitado. Los errores de carga conservan su mensaje y permiten reintentar con «Actualizar».

Rutas disponibles en este corte local. El servidor aplica los permisos en cada petición.

| Ruta de la API | Acceso | Pantalla o uso |
| --- | --- | --- |
| `GET /salud` | Público | Comprobación operativa de la API y su base. |
| `POST /registro` | Público | Crear cuenta. |
| `POST /login` | Público | Iniciar sesión. |
| `GET /clientes/{id}/puntos` | Cliente dueño y administrador | Mis puntos y consulta por número de cliente. |
| `GET /sucursales` | Cliente y administrador | Sucursal de compra, canje o venta de mostrador. |
| `GET /recompensas` | Cliente y administrador | Recompensas del cliente. |
| `GET /productos` | Cliente | Consultar el menú y los precios antes de elegir. |
| `POST /compras/solicitudes` | Cliente | Pedir un producto del menú con pago simulado. |
| `GET /compras/solicitudes/{id}` | Cliente dueño y administrador | Estado de un pago. |
| `GET /compras/solicitudes` | Administrador | Pagos de prueba recientes. |
| `POST /compras` | Administrador | Registrar venta de mostrador. |
| `POST /canjes` | Cliente | Solicitar una recompensa. |
| `GET /canjes/{id}` | Cliente dueño y administrador | Consultar un canje por número. |
| `GET /mis-canjes` | Cliente autenticado | Listar sus canjes recientes para elegir uno y ver el detalle. |
| `GET /compras/cupon-bienvenida` | Cliente autenticado | Consultar si su cupón está disponible, pendiente o usado. |
| `GET /canjes` | Administrador | Listar y filtrar canjes. |
| `PATCH /canjes/{id}/estado` | Administrador | Confirmar o cancelar canje. |
| `GET /ws` | Cliente y administrador con sesión | Avisos de pagos y canjes. |

### Rutas añadidas

| Ruta de la API | Acceso | Pantalla o uso |
| --- | --- | --- |
| GET /clientes/{id} | Cliente dueño y administrador | Información de cuenta |
| POST /clientes/presenciales/busqueda | Administrador | Recuperar el número de una ficha presencial por teléfono |
| GET /sucursales/{id} | Cliente y administrador | Información de sucursal |
| POST /graphql | Administrador | Reportes |
| POST /recompensas/recomendar | Cliente | Asistente de recompensas |
| POST /embudo/visitas | Público, limitado por IP | Llegada a portada con referencia |
| POST /embudo/asociar | Cliente del token | Entrada a sesión tras registro |
| POST /mcp | Actor autenticado; permisos en el servicio | Inspector/Claude, herramientas de la parte 7 |

## 4. Los mensajes de pagos

En este corte la API recibe la compra en `POST /compras/solicitudes`, guarda la solicitud y su mensaje en una transacción y responde `202` con `pago_id` y estado `pendiente`. La API calcula el monto bruto con el catálogo del servidor. El cliente genera `solicitud_id` una vez por cada intento de compra y lo conserva si tiene que reenviar la solicitud. El mismo identificador y contenido devuelven el pago ya registrado mientras el cliente y la sucursal sigan activos. Usar ese identificador con otro contenido da `409`. El dueño y el administrador pueden consultar `GET /compras/solicitudes/{id}`.

La cola inicial es la tabla de PostgreSQL `eventos_pago`. Pagos usa su propia base para los cobros y el rol `lealcaf_cola` para comunicarse con la API. Ese rol tiene acceso a la tabla de eventos, sin permisos sobre las tablas de negocio de la API.

### pago_solicitado

Lo publica la API y lo consume el microservicio de Pagos. El JSON se guarda en `eventos_pago.datos` con estos campos.

| Campo | Tipo | Significado |
| --- | --- | --- |
| `version` | entero | Versión del contrato. Valor actual: 1. |
| `event_id` | texto | Identificador único del mensaje. |
| `tipo` | texto | Siempre `pago_solicitado`. |
| `pago_id` | texto | Identificador único de la solicitud, generado en la API. |
| `monto_centavos` | entero | Precio bruto en centavos que calcula la API. |
| `moneda` | texto | `USD`. |
| `cupon` | texto | Código normalizado o vacío. |
| `medio_prueba` | texto | `aprobacion` o `rechazo`. La API traduce las tarjetas de prueba a estos alias. |
| `ocurrido_en` | fecha y hora | RFC 3339 en UTC. |

La cola no lleva el número de tarjeta ni los datos de la cuenta del cliente. La API conserva por separado a qué cliente pertenece el pago.

### pago_aprobado y pago_rechazado

Los publica Pagos y los consume la API principal. El resultado incluye:

| Campo | Tipo | Significado |
| --- | --- | --- |
| `version` | entero | Valor actual: 1. |
| `event_id` | texto | Identificador de resultado único, formado por el prefijo `resultado-` y el `pago_id`. |
| `tipo` | texto | `pago_aprobado` o `pago_rechazado`. |
| `pago_id` | texto | Identificador de la solicitud original. |
| `monto_centavos` | entero | Monto final si se aprobó, o cero si se rechazó. |
| `moneda` | texto | `USD`. |
| `ocurrido_en` | fecha y hora | RFC 3339 en UTC. |
| `motivo_codigo` | texto opcional | Solo en el rechazo. `cupon_invalido` o `tarjeta_rechazada`. |

La clave de idempotencia es `pago_id`, clave primaria de `cobros` en la base de Pagos. La prueba `TestPostgresReintentoDevuelveElMismoCobro` envía dos eventos para esa clave, recupera el primer resultado y confirma una sola fila. La API también verifica la transición desde pendiente para guardar una compra y acreditar una sola vez. Si el pago se rechaza, guarda el motivo y no suma puntos.

## 5. Los avisos del WebSocket

`ws://localhost:8080/ws` usa la sesión del usuario. Después de guardar el resultado, la API avisa solo al cliente dueño de la solicitud. El JSON incluye `tipo` (`pago_aprobado` o `pago_rechazado`), `pago_id` y `estado`. En una aprobación incluye también el `id` de la compra.

El aviso `canje_nuevo` llega al personal administrador cuando se solicita una recompensa. `estado_cambiado` llega al cliente dueño cuando el administrador confirma o cancela su canje. El cliente vuelve a consultar la API para mostrar datos confirmados.

Ampliación autorizada del formato: cuando un rechazo no tiene compra, `id` contiene su `pago_id` de texto. Las compras aprobadas y los canjes mantienen su identificador numérico. Todos los avisos de pago conservan `pago_id`. La lectura Go admite ambos formatos.

## 6. Los reportes de GraphQL

POST /graphql, con Bearer y rol administrador. Sin sesión: 401; cliente: 403. Ambas consultas usan PostgreSQL del negocio, sin leer las tablas de Pagos.

```graphql
query Reportes($desde: String!, $hasta: String!) {
  ventas(desde: $desde, hasta: $hasta) { fecha estado cantidad totalCentavos }
  recompensasMasCanjeadas(desde: $desde, hasta: $hasta) { id nombre cantidad }
}
```

Variables ilustrativas: `{"desde":"2026-12-01","hasta":"2026-12-03"}`. Las fechas son inclusivas en Ecuador; el filtro opcional estado de ventas admite pagada, pendiente o rechazada. Solo se suman ingresos de compras aprobadas; las solicitudes pendientes/rechazadas no generan ingresos ni duplican las compras. El ranking cuenta canjes confirmados.

El esquema está en docs/esquema.graphql. Profundidad máxima 8 y complejidad máxima 200 sobre el árbol sintáctico, incluidas expansiones de fragmentos. El esquema es plano: no permite anidación arbitraria; el ensayo de complejidad envía 201 alias de un reporte para superar el límite. Prueba: TestGraphQLRechazaComplejidadFragmentosYCiclos. Rechaza también ciclos de fragmentos y más de una operación por petición.

En Render se inició sesión con el administrador dedicado y se comprobó que ambas consultas autenticadas devolvieran HTTP 200.

## 7. La IA

Función: recomendar recompensas del catálogo según los puntos actuales. Cliente autenticado, `POST /recompensas/recomendar`, cuerpo `{"texto":"Quiero una recompensa de café"}`. La respuesta devuelve saldo, recomendada_id y opciones con puntos_faltantes/puede_canjear. No guarda canjes ni modifica puntos; identificadores ajenos al catálogo se rechazan.

Proveedores: Google Gemini y Groq. Selección: PROVEEDOR_IA=gemini o groq; modelos GEMINI_MODELO y GROQ_MODELO. Claves GEMINI_API_KEY/GROQ_API_KEY solo en el servidor. Sin clave configurada, 503 sin enviar la preferencia. Tiempo máximo al modelo: 4 segundos. Cuota: LIMITE_IA_POR_HORA, valor predeterminado **10 llamadas por hora por cuenta**, configurable de 1 a 20; la siguiente da 429 y otra cuenta conserva su propia cuota. La cuota es local al proceso y se reinicia al reiniciar la instancia; no se afirma un límite distribuido.

Los formatos de ambas APIs se probaron con proveedores falsos. La verificación con claves reales sigue pendiente y no se sustituye por esos ensayos.

MCP: /mcp dentro de la API, SDK oficial v1.8.0, Streamable HTTP. Acepta Bearer o ?token=; valida el mismo JWT y oculta la credencial antes del registro. El endpoint de salud es /salud de la API.

| Herramienta | Hace | Escribe | Argumentos ilustrativos | Restricción |
| --- | --- | --- | --- | --- |
| consultar_puntos | Saldo de la persona autenticada | No | `{}` | Solo cuenta con cliente asociado; no recibe otro cliente_id |
| listar_recompensas | Catálogo activo | No | `{}` | Requiere sesión |
| ver_canje | Consulta un canje permitido | No | `{"id":1}` | Un cliente no ve canjes ajenos |
| solicitar_canje | Solicita a nombre del actor | Sí | `{"recompensa_id":1,"sucursal_id":1}` | Solo cliente; reglas de saldo y sucursal existentes |
| cambiar_estado_canje | Confirma o cancela | Sí | `{"id":1,"estado":"confirmado"}` | Solo administrador; transición inválida 422 |

Los identificadores del ejemplo deben sustituirse por registros existentes del ensayo. Las herramientas llaman al servicio, no a la base. En Render se verificaron por HTTP `initialize`, `tools/list` con cinco herramientas y una llamada autenticada a `listar_recompensas`. Queda pendiente la demostración desde Inspector o Claude y una acción en lenguaje natural. Procedimiento en docs/hito3/mcp.md.

## 8. El embudo

El cliente está publicado con Cloudflare Web Analytics. El 5 de diciembre de 2026, el panel del sitio mostraba 7 visitas y 7 vistas de página en las últimas 24 horas. La [comprobación inicial de Cloudflare](hito3/red_social/evidencias.md#comprobación-inicial-de-cloudflare) precede al registro de las métricas de la campaña social.

La campaña ya tiene una [publicación pública en Facebook](https://www.facebook.com/permalink.php?story_fbid=pfbid02jTNLvpnCwKAcMCym6fDLQUDdxRjyCVkj1ko6oCmSucLDWFgXMbD5sy3rigcx9CZil&id=61597358725830) que enlaza al cliente con `?ref=facebook`. Las [métricas y capturas de la campaña](hito3/red_social/evidencias.md) distinguen los cortes anteriores y la consulta de los paneles.

Se persiste el primer origen reconocido en el navegador sin guardar JWT. La tabla eventos_conversion guarda origen, llegada_en, registro_en y operacion_en. La asociación usa el cliente del token y la fecha/origen del registro. Solo un cambio a pagada con BIENVENIDA10 registra conversión; los rechazos no cuentan, y se conserva la primera conversión por cliente.

| Corte anterior conservado; no es el cierre final | Base propia | Analítica externa | Red social |
| --- | --- | --- | --- |
| Llegadas y visitas | 1 llegada atribuida a Facebook | 4 visitas con referente Facebook de 12 totales | 2 clics en el enlace |
| Registros | 0 | — | — |
| Usuarios que completaron con cupón | 0 | — | — |

### Actualización de estadísticas del 6 de diciembre

La [evidencia nueva y su comparación con el corte anterior](hito3/red_social/evidencias.md#actualización-recibida-el-6-de-diciembre-de-2026) registra estos valores:

| Indicador | Cloudflare | Facebook |
| --- | --- | --- |
| Visitas | 25, agregado «todos los sitios» | — |
| Vistas de página | 25, agregado «todos los sitios» | — |
| Visualizaciones de la publicación | — | 39, antes 29 |
| Espectadores de la publicación | — | 6, sin variación |
| Clics generales | — | 3, antes 2 |
| Referente Facebook y clics en el enlace actuales | No aparecen en el PDF nuevo | No se identifican en la captura nueva |

En la [consulta en vivo](hito3/red_social/evidencias.md#consulta-en-vivo-de-los-paneles), Cloudflare y Neon usaron el mismo intervalo hasta el 6 de diciembre a las 16:36 de Ecuador. Cloudflare registró **21 visitas al sitio**, **7 con referente Facebook**. La base propia registró **6 llegadas atribuidas, 1 registro y 0 compras con cupón**. Meta informó **4 clics en enlaces** de la publicación con el alcance de su propio panel. El corte definitivo requiere extender el intervalo hasta el cierre y confirmar la zona horaria de Meta.

La consulta de conteo excluye el origen `prueba`, incluida la compra simulada verificada en Render. Los ensayos locales se hicieron en bases separadas. El equipo y el curso no cuentan como usuarios reales. Las capturas y fechas de campaña van en docs/hito3/red_social/. Se registraron las [cinco respuestas SUS](hito3/pruebas/sus.md) y los [resultados comunicados por el equipo](hito3/pruebas/resultados.md). Las mejoras derivadas de los comentarios se detallan en el [registro de problemas](hito3/pruebas/problemas.md).

## 9. El cambio anunciado

Esta sección describe la rama `cambio-del-cliente` y su PR abierto. Efectivo y DeUna permanecen separados de la entrega principal y no se publican en `main` mediante esta integración.

El registro que se paga es el pedido identificado por `solicitud_id` para cada cliente. `pago_id` identifica un intento. Si un pago manual vence, el mismo pedido admite un intento nuevo. Si se cancela con el pago pendiente, ese intento queda anulado y el pedido permanece cancelado.

La [predicción](hito3/prediccion.md) se publicó sola en el commit `ca179ab`. El commit `4c007af` marca el fin de los criterios 8 y 9. El trabajo de DeUna va después de ese marcador.

| Archivo (relativo a `Trabajo_autonomo_Lealcaf_hito2/internal/`) | Predicho | Tocado hasta el marcador | Motivo |
| --- | --- | --- | --- |
| `fidelizacion/pago_manual.go` | Sí | Sí | Reglas de efectivo y cancelación. |
| `fidelizacion/pago_manual_gorm.go` | Sí | Sí | Transacciones para intentos y cambios de estado. |
| `fidelizacion/repositorio.go` | Sí | Sí | Operaciones que usa el servicio. |
| `fidelizacion/solicitud_pago.go` | Sí | Sí | Identidad del pedido y del intento. |
| `fidelizacion/solicitud_pago_gorm.go` | Sí | Sí | Reintento con tarjeta y consulta del pedido. |
| `fidelizacion/resultado_pago.go` | Sí | Sí | Ignorar resultados tardíos y reutilizar el aviso de pago. |
| `fidelizacion/db.go` | Sí | Sí | Migración del índice y de las solicitudes existentes. |
| `fidelizacion/permisos.sql` | Sí | No | Los criterios 8 y 9 usan los permisos ya concedidos. |
| `transporte/pago_manual_http.go` | Sí | Sí | Solicitar, confirmar y cancelar. |
| `transporte/rutas_http_hito3.go` | Sí | Sí | Registro de rutas y roles. |
| `transporte/pago_manual_http_test.go` | Sí | Sí | Pruebas de aceptación de efectivo y cancelación. |
| `fidelizacion/resultado_pago_gorm.go` | No | Sí | El consumidor de tarjeta debía aplicar el mismo orden de bloqueo que las nuevas transiciones. |
| `transporte/pagos_http_hito3.go` | No | Sí | La consulta HTTP existente debía mostrar el estado del pedido y el vencimiento. |

En el corte de efectivo y cancelación coincidieron 10 de 12 archivos tocados (83,3 %) y 10 de 11 previstos (90,9 %). Esa medición parcial compara `a58b28d` con el marcador de la etapa y registra 561 líneas agregadas y 67 borradas.

En el diff completo del PR, desde su ancestro común `01c8881` hasta `3eec0bc`, se tocaron 17 archivos fuera de `docs/` y `go.sum`. Coincidieron 11 de 17 (64,7 %) y los 11 archivos previstos se tocaron. Se agregaron 746 líneas y se borraron 84. La parte adicional incluye reportes de medios de pago, la aceptación de DeUna y ajustes del flujo de tarjeta. Se conserva la predicción original `ca179ab`; el 64,7 % es el valor que se contrasta con el umbral de la rúbrica para el PR completo.

[Pull request #1 · Cambio del cliente](https://github.com/uleam-web-2026-2/web2A-fuentes-anchundia/pull/1)

### Demostración con Compose

En el ensayo local con Docker Compose y PostgreSQL se comprobó la confirmación por WebSocket, el reintento de DeUna vencido y el reporte con DeUna, efectivo, tarjeta y mostrador.

1. Como cliente, enviar `POST /compras/solicitudes/deuna` con `solicitud_id`, `sucursal_id` y `producto`. Mostrar `referencia`, `estado` y `estado_pedido`.
2. Conectar `/ws` con el token de ese cliente. Como administrador, enviar `POST /compras/solicitudes/{pago_id}/confirmar-deuna` con `{"comprobante":"FICTICIO-0001"}`. Mostrar el pedido pagado y el aviso `pago_aprobado`.
3. Consultar un segundo intento DeUna preparado con fecha local de hace más de 24 horas. Confirmar que figura vencido y repetir la solicitud conservando su `solicitud_id`. Mostrar el nuevo `pago_id`.
4. Como administrador, consultar `POST /graphql` y mostrar el desglose por medio. Cambiar las fechas por el día del ensayo en Ecuador.

```graphql
{
  ventas(desde: "2026-12-06", hasta: "2026-12-06", estado: "pagada") {
    fecha
    cantidad
    totalCentavos
    porMedio {
      metodo
      cantidad
      totalCentavos
    }
  }
}
```

## 10. Recuadro de cumplimiento

- ☑ API, Pagos, cliente, contrato y MCP publicados con HTTPS. MCP comparte la salud de la API.
- ☑ Contrato canónico nuevo sin «(plan)», validado localmente sin errores ni avisos.
- ☐ Cliente completo de los dos roles verificado en publicación; sí probado localmente con navegador y datos sintéticos.
- ☐ Cinco pruebas con sus cambios reales.
- ☐ Embudo medido con analítica de un tercero.
- ☑ Pagos aparte, con su cola, verificado en entorno local aislado.
- ☑ Pendiente con Pagos caído y cobro una sola vez, verificado localmente.
- ☑ WebSocket con sesión y aislamiento, verificado en Render con dos clientes y la confirmación de un canje.
- ☑ Los dos reportes GraphQL autenticados respondieron en Render. El límite se verificó localmente con PostgreSQL.
- ☑ 401, 403, CORS y 429 verificados desde Render. Véanse [comprobaciones del despliegue](despliegue.md#5-comprobaciones-desde-fuera).
- ☐ IA desde servidor con dos proveedores reales; adaptadores y manejo de fallos probados con proveedores falsos.
- ☐ MCP publicado con HTTP 401 sin sesión y cinco herramientas visibles con sesión. Pendiente la demostración en un asistente. Permisos y transporte probados localmente.
- ☐ PR del cambio con predicción previa.
- ☑ Como evidencia histórica, el commit `64fae86` pasó [CI](https://github.com/uleam-web-2026-2/web2A-fuentes-anchundia/actions/runs/47469945154) y [Verificación del Hito 3](https://github.com/uleam-web-2026-2/web2A-fuentes-anchundia/actions/runs/47469945074) en la rama `hito3`.

Las marcas locales no declaran cumplidas las comprobaciones públicas o humanas. Véanse auditoria.md y pruebas-y-seguridad.md.
