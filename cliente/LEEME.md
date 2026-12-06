# Cliente LealCafé

Se conserva el cliente HTML/CSS/JavaScript recibido. `hito3.js` añade reportes administrativos, recomendaciones e información de perfil/sucursal con las clases CSS existentes. El token sigue en memoria y los paneles se retiran al salir.

El cliente está en [LealCafé web](https://lealcafe-web.onrender.com) y el contrato en [Redoc](https://lealcafe-web.onrender.com/docs/api.html). Para desarrollo, abre [el cliente local](http://localhost:5173/?ref=prueba) con los tres Compose indicados en README_HITO3.md.

Cliente: crear cuenta, iniciar sesión, elegir café solo, una porción de pastel o el combo del menú, comprar con cupón y tarjeta simulada, consultar puntos, solicitar canje y consultar recomendaciones. El menú y los precios se cargan desde la API. Administrador: pagos, canjes, venta de mostrador, puntos y reportes. No usar tarjetas reales.

La URL API del HTML se configura al preparar el sitio estático. Desde la raíz, `node scripts/preparar-cliente.mjs` genera una carpeta pública aislada; para Render se configuran URL_API_PUBLICA, URL_CLIENTE_PUBLICA y, una vez obtenido, CLOUDFLARE_ANALYTICS_TOKEN. No son variables de proveedor IA: ninguna clave privada va al navegador.

Las consultas GraphQL están literalmente en hito3.js; el esquema canónico está en docs/esquema.graphql. La privacidad mantiene los seis encabezados oficiales y se enlaza desde registro.
