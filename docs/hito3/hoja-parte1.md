## 1. Direcciones y acceso

Estado: implementación local verificada; publicación externa pendiente de autorización y configuración real. No hay direcciones públicas inventadas.

| Pieza | Local con Compose completo | HTTPS publicado |
| --- | --- | --- |
| API | http://localhost:8080 | Pendiente |
| Pagos | http://localhost:8081 | Pendiente |
| Cliente | http://localhost:5173 | Pendiente |
| MCP | http://localhost:8080/mcp; salud en /salud de la API | Pendiente |
| Contrato | http://localhost:5173/docs/api.html con el complemento Compose | Pendiente |
| Registro | Cliente /#cuenta; API POST /registro | Pendiente |
| Privacidad | /privacidad.html en el cliente | Pendiente |

Las cuentas sintéticas locales son cliente y cliente2 (rol cliente, personas distintas) y admin (administrador), creadas por la semilla solo con DEMO_DATA=true. Las contraseñas se configuran en el entorno privado y no se publican aquí. Las cuentas dedicadas de la demostración pública y su acceso para el docente están pendientes; no usar cuentas personales.

Petición de cambio de estado: administrador, `PATCH /canjes/{id}/estado`, cuerpo `{"estado":"confirmado"}` o `{"estado":"cancelado"}`. Usar un canje solicitado real del ensayo. Un cliente en esa misma ruta recibe 403. Sin token, una ruta protegida recibe 401.

Excepción legítima a «Datos creíbles»: **prueba**, exclusivamente por la pasarela simulada y las tarjetas ficticias que el propio docente exige mostrar como «Pago de prueba» (guía 1 §5 y enunciado §4.1). `ref=prueba` corresponde al ensayo automático; no se cuenta como campaña real. No se autoriza usar «test», «asdf» u otros textos de relleno.
