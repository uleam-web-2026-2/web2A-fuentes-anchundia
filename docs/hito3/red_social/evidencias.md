# Evidencias del embudo

Criterio 1.4, apartado 3.4 del enunciado.

## Comprobación inicial de Cloudflare

El [informe de Cloudflare del 4 al 5 de diciembre de 2026](cloudflare-reporte-inicial.pdf) muestra **7 visitas y 7 vistas de página**. La [ficha de `lealcafe-web.onrender.com`](cloudflare-verificacion-inicial.png), consultada el 5 de diciembre, identifica el sitio medido y muestra los mismos totales. Esta revisión documenta que la medición estaba activa.

## Publicación y corte anterior de campaña

- Red social: Facebook, página LealCafé.
- Publicación pública: [Conoce LealCafé ☕](https://www.facebook.com/permalink.php?story_fbid=pfbid02jTNLvpnCwKAcMCym6fDLQUDdxRjyCVkj1ko6oCmSucLDWFgXMbD5sy3rigcx9CZil&id=61597358725830).
- Enlace de la campaña: [LealCafé con `?ref=facebook`](https://lealcafe-web.onrender.com/?ref=facebook).
- Fecha de publicación visible en Facebook: 5 de diciembre de 2026. El panel mostraba «Hace 10 horas» al tomar las capturas. La hora exacta y su zona horaria quedan sin confirmar.
- Proveedor de analítica configurado: Cloudflare Web Analytics, comprobado el 5 de diciembre de 2026.
- Evidencia de la publicación y las métricas de Facebook: [Insights del post](facebook-metricas-corte.png) y [clics en el enlace](facebook-clics-corte.png). El panel mostró 29 visualizaciones y 6 espectadores. Se conserva el nombre «Espectadores» que aparece en la fuente.
- [Reporte de Cloudflare del 5 al 6 de diciembre](cloudflare-reporte-corte.pdf), impreso el 6 de diciembre a las 01:40 CET. El extracto conserva el periodo, el gráfico y los desgloses de tráfico. Registra 12 visitas en total, de las cuales 4 tienen `www.facebook.com` como referente y 8 aparecen como directas.
- [Resultado agregado de Neon](neon-corte-facebook.csv) para `origen = 'facebook'` y llegadas entre el 5 de diciembre a las 00:00 UTC y el 6 de diciembre a las 00:40 UTC. Incluye 1 llegada, 0 registros y 0 compras con cupón.

| Indicador en el corte del 6 de diciembre | Tabla propia | Cloudflare | Facebook |
| --- | --- | --- | --- |
| Clics en el enlace de la publicación | — | — | 2 |
| Llegadas y visitas atribuidas a Facebook | 1 llegada por origen registrado | 4 visitas por referente | — |
| Visitas totales del sitio | — | 12 | — |
| Registros atribuidos a Facebook | 0 | — | — |
| Usuarios con compra aprobada y cupón, atribuidos a Facebook | 0 | — | — |
| Visualizaciones y espectadores de la publicación | — | — | 29 visualizaciones y 6 espectadores |

Facebook acumula las interacciones de la publicación. Cloudflare agrupa visitas al sitio por referente y la base atribuye las llegadas por el origen registrado en la aplicación. El corte cubre el día de la publicación y la consulta de la madrugada siguiente. Para fijar un intervalo idéntico en las tres fuentes queda por confirmar la hora exacta de la publicación. La consulta interna filtra `facebook` y excluye el origen `prueba`. Las compras de las sesiones P1–P5 se documentan en usabilidad y su atribución a esta campaña no está confirmada.

## Actualización recibida el 6 de diciembre de 2026

Se incorporan los archivos originales aportados por el usuario, conservando las evidencias anteriores. No se consultaron los paneles en vivo ni se generaron visitas o conversiones de ensayo para esta actualización. El [registro de la actualización](actualizacion-2026-12-06.json) incluye los valores y el SHA-256 de cada archivo.

### Facebook

La [nueva captura de Insights](facebook-metricas-actualizacion-2026-12-06.png) muestra **39 visualizaciones**, **6 espectadores**, **3 clics**, 2 reacciones, 0 comentarios y 0 veces compartido. Las visualizaciones aumentaron en 10 respecto de las 29 del corte anterior. Los clics generales de la tarjeta de interacciones pasan de 2 a 3. La publicación aparece con antigüedad «1 d», que no permite recuperar su hora exacta.

La etiqueta de esta captura es «Clics». No identifica esos 3 como «Clics en el enlace». La última evidencia específica de clics en el enlace sigue siendo la [captura anterior de 2](facebook-clics-corte.png); queda pendiente el valor actualizado de esa métrica.

### Cloudflare

El [nuevo PDF de Cloudflare](cloudflare-reporte-actualizacion-2026-12-06.pdf) muestra el periodo **5/12/2026–6/12/2026**, **25 visitas** y **25 vistas de página**. Su encabezado es «Análisis web para todos los sitios»: no identifica el dominio ni incluye el desglose de referentes. Por ello, estos 25 se documentan como agregado de la cuenta; no se atribuyen todos a LealCafé ni a Facebook sin verificar ese alcance. Tampoco se calculan 13 visitas adicionales de LealCafé comparándolo con el reporte anterior del dominio.

Los metadatos del PDF indican creación el 7 de diciembre a las 00:05:34 UTC, equivalente al **6 de diciembre a las 19:05:34 de Ecuador**. Esa es la fecha de creación del archivo, no una certificación de la hora de cierre del filtro del panel.

| Indicador | Corte anterior | Evidencia nueva | Alcance o pendiente |
| --- | --- | --- | --- |
| Visualizaciones de Facebook | 29 | 39 | Misma publicación; aumento de 10. |
| Espectadores de Facebook | 6 | 6 | Sin variación. |
| Clics generales de Facebook | 2 | 3 | No equivalen automáticamente a clics en el enlace. |
| Clics en el enlace | 2 | Sin dato actualizado | Falta el desglose específico. |
| Visitas de Cloudflare | 12 del dominio LealCafé | 25 de todos los sitios | Confirmar el sitio filtrado antes de comparar. |
| Vistas de página de Cloudflare | No documentadas en ese corte | 25 de todos los sitios | No son usuarios únicos ni conversiones. |
| Visitas con referente Facebook | 4 del dominio LealCafé | Sin dato actualizado | Falta el desglose por referente. |
| Base propia: llegadas / registros / conversiones | 1 / 0 / 0 | Sin consulta nueva | Se conserva el CSV anterior; no se presenta como un conteo actual. |

Este es un corte de avance. Para cerrar el embudo de la entrega todavía se necesitan el filtro de LealCafé y sus referentes, clics en el enlace y consulta propia para el mismo intervalo desde la publicación hasta el cierre, con zona horaria explícita. El PDF de la encuesta adjuntado en esta sesión no es una fuente de tráfico ni actualiza esos conteos.

### Consulta de Neon del corte anterior

```sql
WITH periodo AS (
  SELECT TIMESTAMPTZ '2026-12-05 00:00:00+00' AS inicio,
         TIMESTAMPTZ '2026-12-06 00:40:00+00' AS cierre
)
SELECT count(*) AS llegadas,
       count(DISTINCT cliente_id) FILTER (WHERE registro_en >= inicio AND registro_en < cierre) AS registros,
       count(DISTINCT cliente_id) FILTER (WHERE operacion_en >= inicio AND operacion_en < cierre) AS compras_con_cupon
FROM public.eventos_conversion CROSS JOIN periodo
WHERE origen = 'facebook' AND llegada_en >= inicio AND llegada_en < cierre;
```
