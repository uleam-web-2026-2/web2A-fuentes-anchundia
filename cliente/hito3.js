"use strict";

// La portada comprueba disponibilidad sin mostrar diagnósticos técnicos.
fetch(new URL("/salud", origenAPI), { credentials: "omit", cache: "no-store", signal: AbortSignal.timeout(5000) })
  .then((response) => { if (!response.ok) throw new Error("sin conexión"); })
  .catch(() => {
    const message = document.createElement("p");
    message.className = "mensaje"; message.setAttribute("role", "status");
    message.textContent = "No pudimos conectar con LealCafé. Inténtalo de nuevo en un momento.";
    document.querySelector("#principal").prepend(message);
  });

// Extensión aditiva: reutiliza pedir(), sesion y las clases visuales existentes.
// Requiere cargar hito3-config.js y este archivo después de app.js.
const hito3Visits = (() => {
  const storageKey = "lealcafe-origen-hito3";
  const allowed = new Set(["tiktok", "instagram", "facebook", "linkedin", "prueba"]);
  let stored = null;
  try { stored = JSON.parse(localStorage.getItem(storageKey)); } catch { /* Sin almacenamiento, se conserva en memoria. */ }
  if (!allowed.has(stored?.origen)) stored = null;
  const ref = new URLSearchParams(location.search).get("ref")?.toLowerCase();
  if (!stored && allowed.has(ref)) stored = { origen: ref };
  const save = () => { try { if (stored) localStorage.setItem(storageKey, JSON.stringify(stored)); } catch { /* Privacidad del navegador. */ } };
  save();
  const ready = (async () => {
    if (!stored || stored.visita_id) return;
    try {
      const r = await fetch(new URL("/embudo/visitas", origenAPI), {
        method: "POST", credentials: "omit", redirect: "error",
        headers: { "Content-Type": "application/json" }, body: JSON.stringify({ origen: stored.origen }),
        signal: AbortSignal.timeout(5000),
      });
      if (r.ok) { stored.visita_id = (await r.json()).visita_id; save(); }
    } catch { /* La analítica no debe impedir usar la aplicación. */ }
  })();
  return {
    get origen() { return stored?.origen || ""; },
    async associate(account) {
      await ready;
      if (!stored?.visita_id || account.rol !== "cliente") return;
      // pedir() espera JSON; esta operación devuelve 204.
      try { await fetch(new URL("/embudo/asociar", origenAPI), {
        method: "POST", credentials: "omit", redirect: "error",
        headers: { "Content-Type": "application/json", Authorization: `Bearer ${account.token}` },
        body: JSON.stringify({ visita_id: stored.visita_id }), signal: account.controlador.signal,
      }); } catch { /* No se fabrican conversiones si falla la asociación. */ }
    },
  };
})();

// Solo se carga una analítica autorizada por el apartado 3.4 y con ID real.
const hito3AnalyticsToken = window.lealcafeHito3Config?.cloudflareToken;
if (typeof hito3AnalyticsToken === "string" && /^[a-f0-9]{32}$/.test(hito3AnalyticsToken) && !document.querySelector("script[data-cf-beacon]")) {
  const script = document.createElement("script");
  script.defer = true;
  script.src = "https://static.cloudflareinsights.com/beacon.min.js";
  script.dataset.cfBeacon = JSON.stringify({ token: hito3AnalyticsToken });
  document.head.append(script);
}

function cerrarExtrasHito3() {
  document.querySelectorAll("[data-hito3-panel]").forEach((element) => element.remove());
}

function iniciarExtrasHito3(account) {
  cerrarExtrasHito3();
  hito3Visits.associate(account);
	mostrarConsultasHito3(account);
  const section = document.createElement("section");
  section.dataset.hito3Panel = "";
  section.className = "tarjeta";
  const title = document.createElement("h2");
  const form = document.createElement("form");
  form.className = "formulario";
  const output = document.createElement("div");
  output.setAttribute("role", "status");
  output.setAttribute("aria-live", "polite");
  const button = document.createElement("button");
  button.className = "boton boton-oscuro";
  button.type = "submit";
  const field = (labelText, name, type) => {
    const label = document.createElement("label");
    label.append(document.createTextNode(labelText));
    const input = document.createElement("input");
    input.name = name; input.type = type; input.required = true;
    label.append(input); form.append(label); return input;
  };
  if (account.rol === "administrador") {
    section.id = "reportes-hito3";
    title.textContent = "Reportes";
    const from = field("Desde", "desde", "date");
    const to = field("Hasta", "hasta", "date");
    const today = new Date().toLocaleDateString("en-CA", { timeZone: "America/Guayaquil" });
    from.value = `${today.slice(0, 7)}-01`; to.value = today;
    button.textContent = "Consultar reportes";
    output.textContent = "Elige un periodo para consultar los reportes.";
    form.addEventListener("submit", async (event) => {
      event.preventDefault(); button.disabled = true; output.textContent = "Cargando reportes…";
      try {
        const query = `query Reportes($desde: String!, $hasta: String!) {
          ventas(desde: $desde, hasta: $hasta) { fecha estado cantidad totalCentavos }
          recompensasMasCanjeadas(desde: $desde, hasta: $hasta) { id nombre cantidad }
        }`;
        const result = await pedir("/graphql", { metodo: "POST", cuenta: account, cuerpo: { query, variables: { desde: from.value, hasta: to.value } } });
        if (result.errors) throw new Error("reporte no disponible");
        output.replaceChildren();
        const rows = [
          ...result.data.ventas.map((v) => `${v.fecha} · ${v.estado} · ${v.cantidad} operaciones · USD ${(v.totalCentavos / 100).toFixed(2)}`),
          ...result.data.recompensasMasCanjeadas.map((r) => `${r.nombre} · ${r.cantidad} canjes confirmados`),
        ];
        if (!rows.length) output.textContent = "No hay operaciones en este periodo.";
        for (const text of rows) { const p = document.createElement("p"); p.textContent = text; output.append(p); }
      } catch { if (sesion === account) output.textContent = "No pudimos cargar los reportes. Inténtalo de nuevo."; }
      finally { button.disabled = false; }
    });
    document.querySelector("#panel-admin").append(section);
  } else {
    section.id = "asistente-hito3";
    title.textContent = "Elige tu recompensa";
    const input = field("Cuéntanos qué te gustaría disfrutar", "texto", "text");
    input.maxLength = 300;
    button.textContent = "Recomendar recompensa";
    output.textContent = "Cuéntanos qué recompensa te gustaría disfrutar.";
    form.addEventListener("submit", async (event) => {
      event.preventDefault(); button.disabled = true; output.textContent = "Consultando recomendaciones…";
      try {
        const result = await pedir("/recompensas/recomendar", { metodo: "POST", cuenta: account, cuerpo: { texto: input.value } });
        output.replaceChildren();
        if (!result.opciones.length) output.textContent = "No hay recompensas disponibles en este momento.";
        for (const r of result.opciones) {
          const p = document.createElement("p");
          p.textContent = `${r.id === result.recomendada_id ? "Recomendada: " : ""}${r.nombre} · ${r.puede_canjear ? "Puedes canjearla" : `Te faltan ${r.puntos_faltantes} puntos`}`;
          output.append(p);
        }
      } catch (error) { if (sesion === account) output.textContent = detalleError(error, "El asistente no está disponible. Puedes consultar el catálogo."); }
      finally { button.disabled = false; }
    });
    document.querySelector("#panel-cliente").append(section);
  }
  form.append(button); section.append(title, form, output);
}

function mostrarConsultasHito3(account) {
  const section = document.createElement("section");
  section.dataset.hito3Panel = ""; section.className = "tarjeta"; section.id = "informacion-hito3";
  const title = document.createElement("h2"); title.textContent = "Información de cuenta y sucursal";
  const form = document.createElement("form"); form.className = "formulario";
  const label = document.createElement("label"); label.textContent = "Número de cliente";
  const customer = document.createElement("input"); customer.type = "number"; customer.min = "1"; customer.required = true;
  if (account.rol === "cliente") { customer.value = account.clienteId; customer.readOnly = true; }
  label.append(customer); form.append(label);
  const branchLabel = document.createElement("label"); branchLabel.textContent = "Número de sucursal";
  const branch = document.createElement("input"); branch.type = "number"; branch.min = "1"; branch.required = true; branch.value = "1";
  branchLabel.append(branch); form.append(branchLabel);
  const button = document.createElement("button"); button.type = "submit"; button.className = "boton boton-borde"; button.textContent = "Consultar información"; form.append(button);
  const output = document.createElement("p"); output.setAttribute("role", "status"); output.textContent = "Indica los números para consultar la información.";
  form.addEventListener("submit", async (event) => {
    event.preventDefault(); button.disabled = true; output.textContent = "Cargando información…";
    try {
      const [profile, locationInfo] = await Promise.all([
        pedir(`/clientes/${encodeURIComponent(customer.value)}`, { cuenta: account }),
        pedir(`/sucursales/${encodeURIComponent(branch.value)}`, { cuenta: account }),
      ]);
      output.textContent = `${profile.nombre} · ${profile.correo} · ${locationInfo.nombre}: ${locationInfo.direccion || "Sin dirección registrada."}`;
    } catch (error) { if (sesion === account) output.textContent = detalleError(error, "No pudimos consultar la información. Inténtalo de nuevo."); }
    finally { button.disabled = false; }
  });
  section.append(title, form, output);
  document.querySelector(account.rol === "administrador" ? "#panel-admin" : "#panel-cliente").append(section);
}
