# Evidencias del embudo

Criterio 1.4, apartado 3.4 del enunciado.

## Comprobación inicial de Cloudflare

El [informe de Cloudflare del 4 al 5 de diciembre de 2026](cloudflare-reporte-inicial.pdf) muestra **7 visitas y 7 vistas de página**. La [ficha de `lealcafe-web.onrender.com`](cloudflare-verificacion-inicial.png), consultada el 5 de diciembre, identifica el sitio medido y muestra los mismos totales. Esta revisión documenta que la medición estaba activa.

## Publicación y métricas de campaña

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

### Consulta de Neon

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
