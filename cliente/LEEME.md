# Cliente LealCafé

Se conserva el cliente HTML/CSS/JavaScript recibido. `hito3.js` añade reportes administrativos, recomendaciones e información de perfil/sucursal con las clases CSS existentes. El token sigue en memoria y los paneles se retiran al salir.

Local: [http://localhost:5173](http://localhost:5173/?ref=prueba) con los tres Compose indicados en README_HITO3.md. Publicado: **pendiente de URL real**, no se inventa un enlace.

Cliente: crear cuenta, iniciar sesión, comprar con cupón/tarjeta simulada, consultar puntos, solicitar canje y consultar recomendaciones. Administrador: pagos, canjes, venta de mostrador, puntos y reportes. No usar tarjetas reales.

La URL API del HTML se configura al preparar el sitio estático. Desde la raíz, `node scripts/preparar-cliente.mjs` genera una carpeta pública aislada; para Render se configuran URL_API_PUBLICA, URL_CLIENTE_PUBLICA y, una vez obtenido, CLOUDFLARE_ANALYTICS_TOKEN. No son variables de proveedor IA: ninguna clave privada va al navegador.

Las consultas GraphQL están literalmente en hito3.js; el esquema canónico está en docs/esquema.graphql. La privacidad mantiene los seis encabezados oficiales y se enlaza desde registro.
