# Hito 3 · LealCafé

Borrador de trabajo del Hito 3. Este corte local abarca el cliente web y la compra simulada desde la solicitud hasta su resultado.

## 2. El cliente

El cliente es una web adaptable con código en `cliente/`. La [portada de prueba](http://localhost:5173/?ref=prueba) muestra el combo de café con pastel por USD 5,00 y el cupón `BIENVENIDA10`. El registro pide nombre, correo y contraseña, y enlaza la página de privacidad. El acceso al panel usa el rol que devuelve la API al iniciar sesión. La [guía de arranque](hito3/pagos.md) describe cómo levantar la web, la API y Pagos.

En la compra el cliente elige una sucursal y un medio de pago simulado. El cupón válido baja el total a USD 4,50. La API registra la solicitud en estado pendiente; la web actualiza el resultado y vuelve a consultar el saldo al aprobarse. El panel de administración consulta las solicitudes recientes, atiende canjes, registra ventas de mostrador y consulta el saldo de clientes.

El registro guarda la etiqueta de origen válida recibida por el enlace. `ref=prueba` identifica el ensayo. La campaña pública, las métricas y la evaluación de usabilidad se documentarán a partir de las pruebas reales.

| Pantalla o sección (rol) | API | Carga | Sin datos | Error general |
| --- | --- | --- | --- | --- |
| `/#cuenta` · iniciar sesión (público) | `POST /login` | Iniciando sesión… | Formulario en blanco | No pudimos iniciar sesión. Inténtalo de nuevo. |
| `/#cuenta` · crear cuenta (público) | `POST /registro` | Creando la cuenta… | Formulario en blanco | No pudimos crear la cuenta. Inténtalo de nuevo. |
| `/#compra` · sucursal (ambos roles) | `GET /sucursales` | Cargando sucursales… | No hay sucursales activas. | No se pudieron cargar las sucursales. |
| `/#compra` · pedido (cliente) | `POST /compras/solicitudes`, `GET /compras/solicitudes/{id}`, `/ws` | Enviando solicitud de pago… | Aún no tienes un pago en esta sesión. | No pudimos confirmar el envío. Reintenta sin cambiar la solicitud. / No pudimos consultar el estado del pago. Inténtalo de nuevo. |
| `/#movimientos` · mis puntos (cliente) | `GET /clientes/{id}/puntos` | Cargando puntos… | Aún no hay movimientos de puntos. | No pudimos cargar los puntos. Inténtalo de nuevo. |
| `/#recompensas` · catálogo y canje (cliente) | `GET /recompensas`, `POST /canjes` | Cargando recompensas… / Solicitando canje… | Aún no hay recompensas disponibles. | No pudimos cargar las recompensas. Inténtalo de nuevo. / No pudimos solicitar el canje. Inténtalo de nuevo. |
| `/#canje-propio` · consultar canje (cliente) | `GET /canjes/{id}`, `/ws` | Consultando canje… | Campo de número en blanco | No pudimos consultar el canje. Inténtalo de nuevo. |
| `/#admin-pagos` · pagos recientes (administrador) | `GET /compras/solicitudes` | Cargando pagos… | Aún no hay pagos de prueba. | No pudimos cargar los pagos. Inténtalo de nuevo. |
| `/#admin-canjes` · canjes (administrador) | `GET /canjes`, `PATCH /canjes/{id}/estado`, `/ws` | Cargando canjes… / Actualizando canje… | No hay canjes para este filtro. | No pudimos cargar los canjes. Inténtalo de nuevo. / No pudimos actualizar el canje. Inténtalo de nuevo. |
| `/#form-venta` · venta de mostrador (administrador) | `GET /sucursales`, `POST /compras` | Registrando venta… | Formulario en blanco | No pudimos registrar la venta. Inténtalo de nuevo. |
| `/#puntos-admin` · puntos de un cliente (administrador) | `GET /clientes/{id}/puntos` | Cargando puntos… | Aún no hay movimientos de puntos. | No pudimos cargar los puntos. Inténtalo de nuevo. |

Los formularios muestran el mensaje de la API cuando una validación específica impide completar la acción. La página `/privacidad.html` es estática.

En la comprobación local con PostgreSQL se creó una cuenta de prueba desde el navegador, se verificaron ambos roles y se comprobó el aviso de pago con el trabajador detenido y reiniciado. El cupón dejó el cobro en USD 4,50 y acreditó cuatro puntos. El rechazo mantuvo el saldo. También se registró una venta de mostrador y se confirmó un canje, con aviso y saldo actualizado en la pantalla del cliente.

## 3. Matriz rol × ruta

Rutas disponibles en este corte local. El servidor aplica los permisos en cada petición.

| Ruta de la API | Acceso | Pantalla o uso |
| --- | --- | --- |
| `GET /salud` | Público | Comprobación operativa de la API y su base. |
| `POST /registro` | Público | Crear cuenta. |
| `POST /login` | Público | Iniciar sesión. |
| `GET /clientes/{id}/puntos` | Cliente dueño y administrador | Mis puntos y consulta por número de cliente. |
| `GET /sucursales` | Cliente y administrador | Sucursal de compra, canje o venta de mostrador. |
| `GET /recompensas` | Cliente y administrador | Recompensas del cliente. |
| `POST /compras/solicitudes` | Cliente | Pedir el combo con pago simulado. |
| `GET /compras/solicitudes/{id}` | Cliente dueño y administrador | Estado de un pago. |
| `GET /compras/solicitudes` | Administrador | Pagos de prueba recientes. |
| `POST /compras` | Administrador | Registrar venta de mostrador. |
| `POST /canjes` | Cliente | Solicitar una recompensa. |
| `GET /canjes/{id}` | Cliente dueño y administrador | Consultar un canje por número. |
| `GET /canjes` | Administrador | Listar y filtrar canjes. |
| `PATCH /canjes/{id}/estado` | Administrador | Confirmar o cancelar canje. |
| `GET /ws` | Cliente y administrador con sesión | Avisos de pagos y canjes. |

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
