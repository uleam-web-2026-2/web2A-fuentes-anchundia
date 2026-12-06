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
  if (account.rol === "cliente") {
    mostrarRecomendadorCliente(account);
    return;
  }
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
  {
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
  }
  form.append(button); section.append(title, form, output);
}

function mostrarRecomendadorCliente(cuenta) {
  const seccion = nodo("section", "", "recomendador-cliente");
  seccion.id = "asistente-hito3";
  seccion.dataset.hito3Panel = "";
  const titulo = nodo("h3", "¿Qué te gustaría canjear con tus puntos?");
  const formulario = nodo("form", "", "formulario");
  const campo = nodo("label", "Escribe qué te apetece");
  const entrada = nodo("input");
  entrada.name = "preferencia";
  entrada.type = "text";
  entrada.required = true;
  entrada.maxLength = 300;
  entrada.placeholder = "Por ejemplo, algo dulce";
  campo.append(entrada);
  const ejemplos = nodo("div", "", "acciones-cliente ejemplos-recomendacion");
  const consultaSaldo = "¿Qué me alcanza?";
  for (const frase of ["Quiero un café", "Algo dulce", consultaSaldo]) {
    const ejemplo = nodo("button", frase, "boton boton-borde");
    ejemplo.type = "button";
    ejemplo.addEventListener("click", () => {
      entrada.value = frase;
      entrada.focus();
    });
    ejemplos.append(ejemplo);
  }
  const enviar = nodo("button", "Ver recomendación", "boton boton-oscuro");
  enviar.type = "submit";
  const resultado = nodo("div", "", "resultado-recomendacion");
  resultado.setAttribute("role", "status");
  formulario.append(campo, ejemplos, enviar);
  formulario.addEventListener("submit", async (evento) => {
    evento.preventDefault();
    if (enviar.disabled) return;
    const texto = entrada.value.trim();
    if (!texto) {
      resultado.textContent = "Escribe qué te apetece o elige un ejemplo.";
      entrada.focus();
      return;
    }
    const porSaldo = /^¿?qu[eé]\s+me\s+alcanza\??$/i.test(texto);
    enviar.disabled = true;
    resultado.textContent = porSaldo ? "Consultando tu saldo y las recompensas…" : "Buscando una recompensa para ti…";
    try {
      if (porSaldo) {
        await mostrarRecompensasPorSaldo(cuenta, resultado);
        return;
      }
      const respuesta = await pedir("/recompensas/recomendar", { metodo: "POST", cuenta, cuerpo: { texto } });
      const opcion = respuesta.opciones.find(({ id }) => id === respuesta.recomendada_id);
      if (!opcion) {
        resultado.textContent = "No hay recompensas disponibles en este momento.";
        return;
      }
      resultado.replaceChildren(tarjetaRecomendacion(opcion, opcion.puntos_faltantes));
    } catch (error) {
      if (sesion !== cuenta) return;
      if (porSaldo) {
        resultado.textContent = "No pudimos consultar tu saldo y las recompensas. Inténtalo de nuevo.";
        return;
      }
      if (error.estatus === 422) {
        resultado.textContent = "No encontramos una sugerencia para lo que escribiste. Puedes cambiar tu preferencia o consultar el catálogo.";
        return;
      }
      resultado.textContent = error.estatus === 429
        ? "Alcanzaste el límite de recomendaciones. Puedes seguir usando el catálogo."
        : detalleError(error, "No pudimos recomendarte una recompensa. Puedes consultar el catálogo.");
    } finally {
      enviar.disabled = false;
    }
  });
  seccion.append(titulo, formulario, resultado);
  $("#recomendador-cliente").append(seccion);
}

function tarjetaRecomendacion(recompensa, faltantes) {
  const tarjeta = nodo("div", "", "recompensa-recomendada");
  const enlace = nodo("a", "Ver recompensa", "boton boton-borde");
  const id = `#recompensa-${recompensa.id}`;
  enlace.href = $(id) ? id : "#form-canje";
  tarjeta.append(
    nodo("strong", recompensa.nombre),
    nodo("p", faltantes > 0 ? textoPuntosFaltantes(faltantes) : "Puedes canjearla"),
    enlace,
  );
  return tarjeta;
}

async function mostrarRecompensasPorSaldo(cuenta, resultado) {
  const [{ saldo }, { recompensas }] = await Promise.all([
    pedir(`/clientes/${cuenta.clienteId}/puntos`, { cuenta }),
    pedir("/recompensas", { cuenta }),
  ]);
  if (sesion !== cuenta) return;
  const disponibles = recompensas.filter(({ activa }) => activa);
  disponibles.sort((a, b) => a.puntos_necesarios - b.puntos_necesarios);
  if (!disponibles.length) {
    resultado.textContent = "No hay recompensas disponibles en este momento.";
    return;
  }
  const alcanzan = disponibles.filter(({ puntos_necesarios }) => puntos_necesarios <= saldo);
  if (alcanzan.length) {
    resultado.replaceChildren(
      nodo("p", "Puedes canjear estas recompensas con tus puntos."),
      ...alcanzan.map((recompensa) => tarjetaRecomendacion(recompensa, 0)),
    );
    return;
  }
  const masCercana = disponibles[0];
  resultado.replaceChildren(
    nodo("p", "Aún no te alcanzan los puntos. Esta es la recompensa más cercana."),
    tarjetaRecomendacion(masCercana, masCercana.puntos_necesarios - saldo),
  );
}

async function cargarPerfilCliente(cuenta) {
  const reintentar = $("#recargar-perfil");
  reintentar.hidden = true;
  estadoLista("#datos-cliente", "Cargando tu cuenta…");
  try {
    const perfil = await pedir(`/clientes/${cuenta.clienteId}`, { cuenta });
    if (perfil.nombre) {
      const datos = nodo("dl", "", "perfil-cliente");
      datos.append(nodo("dt", "Nombre"), nodo("dd", perfil.nombre));
      if (perfil.correo) datos.append(nodo("dt", "Correo electrónico"), nodo("dd", perfil.correo));
      $("#datos-cliente").replaceChildren(datos);
    } else {
      estadoLista("#datos-cliente", "Aún no hay datos para mostrar en tu cuenta.");
    }
  } catch {
    if (sesion === cuenta) {
      estadoLista("#datos-cliente", "No pudimos cargar tu cuenta. Inténtalo de nuevo.", true);
      reintentar.hidden = false;
    }
  }
}

async function consultarSucursalCliente(cuenta) {
  if (!cuenta || sesion !== cuenta) return;
  const consulta = Symbol();
  cuenta.consultaDireccion = consulta;
  const sucursalId = $("#form-compra").elements.sucursal_id.value;
  const reintentar = $("#recargar-direccion");
  reintentar.hidden = true;
  if (!sucursalId) {
    estadoLista("#direccion-sucursal", "Elige una sucursal para ver su dirección.");
    return;
  }
  estadoLista("#direccion-sucursal", "Cargando la dirección…");
  try {
    const sucursal = await pedir(`/sucursales/${sucursalId}`, { cuenta });
    if (cuenta.consultaDireccion !== consulta) return;
    estadoLista("#direccion-sucursal", sucursal.direccion ? `${sucursal.nombre}: ${sucursal.direccion}` : "Esta sucursal todavía no tiene una dirección registrada.");
  } catch {
    if (sesion === cuenta && cuenta.consultaDireccion === consulta) {
      estadoLista("#direccion-sucursal", "No pudimos consultar la sucursal. Inténtalo de nuevo.", true);
      reintentar.hidden = false;
    }
  }
}

function mostrarConsultasHito3(account) {
  const section = document.createElement("section");
  section.dataset.hito3Panel = ""; section.className = "tarjeta"; section.id = "informacion-hito3";
  const title = document.createElement("h2"); title.textContent = "Información de cuenta y sucursal";
  const form = document.createElement("form"); form.className = "formulario";
  const label = document.createElement("label"); label.textContent = "Número de cliente";
  const customer = document.createElement("input"); customer.type = "number"; customer.min = "1"; customer.required = true;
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
  document.querySelector("#panel-admin").append(section);
}
