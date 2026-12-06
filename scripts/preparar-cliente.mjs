// Genera únicamente archivos públicos. Nunca copia .env, Go, respaldos o logs.
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";
const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const out = path.join(root, ".hito3-auditoria", "cliente-publicable");
const source = path.join(root, "cliente");
const docs = path.join(out, "docs");
const redoc = path.join(root, "Trabajo_autonomo_Lealcaf_hito2", "docs", "assets");
const archivosCliente = ["index.html", "privacidad.html", "estilos.css", "app.js", "hito3.js"];
const archivosRedoc = ["redoc.standalone.js", "redoc.standalone.js.LICENSE.txt"];
const directoriosPublicos = new Set(["assets", "docs", "docs/assets"]);
const archivosPublicos = new Set([
  ...archivosCliente, "hito3-config.js", "assets/lealcafe.jpg", "docs/api.html",
  "docs/openapi.yaml", "docs/esquema.graphql", ...archivosRedoc.map((file) => `docs/assets/${file}`),
]);
const api = process.env.URL_API_PUBLICA || "";
const client = process.env.URL_CLIENTE_PUBLICA || "";
const pagos = process.env.URL_PAGOS_PUBLICA || (api.replace(/\/$/, "") === "https://lealcafe-api.onrender.com"
  ? "https://lealcafe-pagos.onrender.com" : "");
const analytics = process.env.CLOUDFLARE_ANALYTICS_TOKEN || "";
for (const value of [api, client, pagos]) {
  if (value) {
    const u = new URL(value);
    if (u.protocol !== "https:" || u.username || u.password || u.search || u.hash || u.pathname !== "/") throw new Error("Las URLs públicas deben ser orígenes HTTPS, sin rutas ni credenciales.");
  }
}
if (analytics && !/^[a-f0-9]{32}$/.test(analytics)) throw new Error("El identificador público de Cloudflare no es válido.");
const privacy = fs.readFileSync(path.join(source, "privacidad.html"), "utf8");
if (api && (!privacy.includes("Google Gemini") || !privacy.includes("Groq"))) throw new Error("Falta aprobar el aviso de privacidad de IA antes de preparar la publicación.");
if (analytics && !privacy.includes("Cloudflare Web Analytics")) throw new Error("Falta aprobar el aviso de analítica antes de activarla.");

function comprobarSalida(directorio = "") {
  for (const entry of fs.readdirSync(path.join(out, directorio), { withFileTypes: true })) {
    const ruta = path.posix.join(directorio, entry.name);
    if (entry.isDirectory() && directoriosPublicos.has(ruta)) {
      comprobarSalida(ruta);
    } else if (!entry.isFile() || !archivosPublicos.has(ruta)) {
      throw new Error("La carpeta de publicación contiene archivos ajenos a la compilación. Usa una salida limpia.");
    }
  }
}
const salidaAnterior = fs.lstatSync(out, { throwIfNoEntry: false });
if (salidaAnterior) {
  if (!salidaAnterior.isDirectory()) throw new Error("La salida debe ser una carpeta del proyecto.");
  comprobarSalida();
}
fs.mkdirSync(out, { recursive: true });
for (const file of archivosCliente) fs.copyFileSync(path.join(source, file), path.join(out, file));
fs.mkdirSync(path.join(out, "assets"), { recursive: true });
fs.copyFileSync(path.join(source, "assets", "lealcafe.jpg"), path.join(out, "assets", "lealcafe.jpg"));
let html = fs.readFileSync(path.join(out, "index.html"), "utf8");
if (api) html = html.replace('<meta name="lealcafe-api" content="">', `<meta name="lealcafe-api" content="${new URL(api).origin}">`);
if (pagos) html = html.replace('<meta name="lealcafe-pagos" content="">', `<meta name="lealcafe-pagos" content="${new URL(pagos).origin}">`);
if (client) html = html.replace('content="/assets/lealcafe.jpg"', `content="${new URL("/assets/lealcafe.jpg", client).href}"`);
if (analytics) html = html.replace("</head>", `<script defer src="https://static.cloudflareinsights.com/beacon.min.js" data-cf-beacon='${JSON.stringify({token:analytics})}'></script>\n</head>`);
fs.writeFileSync(path.join(out, "index.html"), html);
fs.writeFileSync(path.join(out, "hito3-config.js"), '"use strict";\nwindow.lealcafeHito3Config = Object.freeze(' + JSON.stringify({ cloudflareToken: analytics }) + ');\n');

const spec = JSON.parse(fs.readFileSync(path.join(root, "docs", "openapi.yaml"), "utf8"));
if (api) {
  spec.servers = [{ url: new URL(api).origin, description: "API publicada de LealCafé" }];
  spec.info.description = spec.info.description.replace(" Las URLs públicas quedan pendientes de despliegue autorizado.", "");
}
const specInHTML = JSON.stringify(spec).replaceAll("<", "\\u003c");
fs.mkdirSync(path.join(docs, "assets"), { recursive: true });
fs.writeFileSync(path.join(docs, "openapi.yaml"), JSON.stringify(spec, null, 2) + "\n");
fs.copyFileSync(path.join(root, "docs", "esquema.graphql"), path.join(docs, "esquema.graphql"));
for (const file of archivosRedoc) {
  fs.copyFileSync(path.join(redoc, file), path.join(docs, "assets", file));
}
fs.writeFileSync(path.join(docs, "api.html"), `<!doctype html>
<html lang="es">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>LealCafé | Contrato de la API</title>
  <style>body { margin: 0; }</style>
</head>
<body>
  <main id="redoc"></main>
  <script id="contrato" type="application/json">${specInHTML}</script>
  <script src="assets/redoc.standalone.js"></script>
  <script>
    Redoc.init(JSON.parse(document.querySelector("#contrato").textContent), {}, document.querySelector("#redoc"));
  </script>
</body>
</html>
`);
process.stdout.write("Cliente público preparado con archivos estáticos; no se ha desplegado.\n");
