// Genera únicamente archivos públicos. Nunca copia .env, Go, respaldos o logs.
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";
const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const out = path.join(root, ".hito3-auditoria", "cliente-publicable");
const source = path.join(root, "cliente");
const api = process.env.URL_API_PUBLICA || "";
const client = process.env.URL_CLIENTE_PUBLICA || "";
const analytics = process.env.CLOUDFLARE_ANALYTICS_TOKEN || "";
for (const value of [api, client]) {
  if (value) {
    const u = new URL(value);
    if (u.protocol !== "https:" || u.username || u.password || u.search || u.hash || u.pathname !== "/") throw new Error("Las URLs públicas deben ser orígenes HTTPS, sin rutas ni credenciales.");
  }
}
if (analytics && !/^[a-f0-9]{32}$/.test(analytics)) throw new Error("El identificador público de Cloudflare no es válido.");
const privacy = fs.readFileSync(path.join(source, "privacidad.html"), "utf8");
if (api && (!privacy.includes("Google Gemini") || !privacy.includes("Groq"))) throw new Error("Falta aprobar el aviso de privacidad de IA antes de preparar la publicación.");
if (analytics && !privacy.includes("Cloudflare Web Analytics")) throw new Error("Falta aprobar el aviso de analítica antes de activarla.");
fs.mkdirSync(out, { recursive: true });
for (const file of ["index.html", "privacidad.html", "estilos.css", "app.js", "hito3.js"]) fs.copyFileSync(path.join(source, file), path.join(out, file));
fs.cpSync(path.join(source, "assets"), path.join(out, "assets"), { recursive: true });
let html = fs.readFileSync(path.join(out, "index.html"), "utf8");
if (api) html = html.replace('<meta name="lealcafe-api" content="">', `<meta name="lealcafe-api" content="${new URL(api).origin}">`);
if (client) html = html.replace('content="/assets/lealcafe.jpg"', `content="${new URL("/assets/lealcafe.jpg", client).href}"`);
if (analytics) html = html.replace("</head>", `<script defer src="https://static.cloudflareinsights.com/beacon.min.js" data-cf-beacon='${JSON.stringify({token:analytics})}'></script>\n</head>`);
fs.writeFileSync(path.join(out, "index.html"), html);
fs.writeFileSync(path.join(out, "hito3-config.js"), '"use strict";\nwindow.lealcafeHito3Config = Object.freeze(' + JSON.stringify({ cloudflareToken: analytics }) + ');\n');
fs.mkdirSync(path.join(out, "docs"), { recursive: true });
for (const file of ["api.html", "openapi.yaml", "esquema.graphql"]) fs.copyFileSync(path.join(root, "docs", file), path.join(out, "docs", file));
process.stdout.write("Cliente público preparado con archivos estáticos; no se ha desplegado.\n");
