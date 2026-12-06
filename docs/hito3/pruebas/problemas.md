# Tabla de problemas

Formato del anexo B: «Problema» debe copiar literalmente la celda «Dónde se trabó» de una persona incluida en «Lo vieron». El commit debe existir, haberse subido después de la prueba y tocar código fuera de docs/.

| Problema | Lo vieron | Qué cambiamos | Commit | Antes / después |
| --- | --- | --- | --- | --- |
| Si pero tienes que hacer una mejor página donde me de factura donde se simule la compra pues............ | P3 | Al aprobarse el pago se muestra un comprobante de compra simulada, con opción de descarga, número de compra, referencia, producto, subtotal, descuento y total pagado. | `627dc8f` | [Antes](evidencias/antes-compra.png) / [Después](evidencias/despues-compra.png) |
| Sería bueno añadir imágenes a los productos para que sea algo mas interactivo | P4 | Se añadió una foto a la tarjeta de compra del combo de café con pastel. | `627dc8f` | [Antes](evidencias/antes-compra.png) / [Después](evidencias/despues-compra.png) |
| que el tiempo de respuesta de los procesos de pagos sea mas rápido porque demora un poco en verificarse | P5 | La página consulta el estado cada segundo durante las primeras cuatro consultas de respaldo. Si el pago sigue pendiente, consulta cada cuatro segundos. | `627dc8f` | [Antes](evidencias/antes-compra.png) / [Después](evidencias/despues-compra.png) / [Medición](evidencias/medicion.json) |

## Verificación técnica local

La versión publicada previa es el commit `3847687`. Se comparó su cliente con la versión local en Chromium, en tamaño de pantalla móvil, con la API, el microservicio de Pagos y dos bases PostgreSQL temporales. Se usó una cuenta de prueba distinta para cada recorrido. Las capturas muestran el estado final de dos compras simuladas con cupón.

En una comparación con WebSocket desactivado, la confirmación visible pasó de **4,43 s a 1,36 s**. Se midió desde «Solicitar pago» hasta que apareció «Pago aprobado». La prueba con WebSocket disponible y las pruebas de descarga, imagen y rechazo también pasaron. Estos son tiempos del ensayo técnico local. Los tiempos de las sesiones P1–P5 siguen como sin dato.

## Comentarios recibidos por WhatsApp

El equipo vinculó los tres puntos con P3 (comprobante), P4 (imágenes) y P5 (demora del pago), en ese orden. Las citas correspondientes quedaron en [la tabla de resultados](resultados.md).

> Si pero tienes que hacer una mejor página donde me de factura donde se simule la compra pues............

> Sería bueno añadir imágenes a los productos para que sea algo mas interactivo y que el tiempo de respuesta de los procesos de pagos sea mas rápido porque demora un poco en verificarse

## Observación adicional de P1

P1 comentó que la web solo tenía un producto a la venta. El menú local ahora ofrece café solo por USD 2,00, una porción de pastel por USD 3,50 y el combo de café con pastel por USD 5,00. La API proporciona el precio y lo vuelve a calcular al recibir la solicitud de compra.

En el ensayo local con PostgreSQL y Pagos, el cupón dejó los importes en USD 1,80, USD 3,15 y USD 4,50 respectivamente. El comprobante y el panel del administrador mostraron el nombre de cada producto comprado. [Vista con un solo producto](evidencias/despues-compra.png) · [Menú con las tres opciones](evidencias/menu-movil.png).
