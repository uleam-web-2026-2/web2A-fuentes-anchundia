"use strict";

const $ = (selector) => document.querySelector(selector);
const formulariosPanel = document.querySelectorAll(".panel form");
const selectoresSucursal = document.querySelectorAll("select[data-sucursales]");
const reintentosSucursal = document.querySelectorAll("[data-recargar-sucursales]");
const direccionConfigurada = $('meta[name="lealcafe-api"]').content.trim();
const origenAPI = new URL(direccionConfigurada || (
  location.port === "5173" && location.hostname === "localhost"
    ? `${location.protocol}//${location.hostname}:8080`
    : location.origin
), location.origin).origin;
const direccionPagos = $('meta[name="lealcafe-pagos"]')?.content.trim();
const referenciasValidas = new Set(["tiktok", "instagram", "facebook", "linkedin", "prueba"]);
const referenciaURL = new URLSearchParams(location.search).get("ref")?.toLowerCase();
const origenRegistro = referenciasValidas.has(referenciaURL) ? referenciaURL : "";
const codigoBienvenida = "BIENVENIDA10";
const formatoUSD = new Intl.NumberFormat("es-EC", { style: "currency", currency: "USD", currencyDisplay: "code" });
const formatoEntero = new Intl.NumberFormat("es-EC");
const formatoFecha = new Intl.DateTimeFormat("es-EC", { dateStyle: "medium", timeStyle: "short", timeZone: "America/Guayaquil" });
const estadoPago = { pendiente: "Pago pendiente", pagada: "Pago aprobado", rechazada: "Pago rechazado" };
const estadoCanje = { solicitado: "Solicitado", confirmado: "Confirmado", cancelado: "Cancelado" };

let sesion = null;
let cuponPorAplicar = "";
let ultimaActivacionPagos = -Infinity;

function nodo(etiqueta, texto = "", clase = "") {
  const elemento = document.createElement(etiqueta);
  elemento.textContent = texto;
  elemento.className = clase;
  return elemento;
}

function mensaje(selector, texto = "", error = false) {
  const elemento = $(selector);
  elemento.textContent = texto;
  elemento.classList.toggle("error", error);
  elemento.hidden = !texto;
}

function estadoLista(selector, texto, error = false) {
  $(selector).replaceChildren(nodo("p", texto, error ? "ayuda texto-error" : "ayuda"));
}

function enfocar(selector) {
  $(selector).focus();
}

function detalleError(error, texto) {
  return error.estatus >= 400 && error.estatus < 500 ? error.message : texto;
}

async function pedir(ruta, { metodo = "GET", cuerpo, cuenta, signal = cuenta?.controlador.signal } = {}) {
  const cabeceras = { Accept: "application/json" };
  if (cuerpo) cabeceras["Content-Type"] = "application/json";
  if (cuenta) cabeceras.Authorization = `Bearer ${cuenta.token}`;
  const respuesta = await fetch(new URL(ruta, origenAPI), {
    method: metodo,
    headers: cabeceras,
    body: cuerpo ? JSON.stringify(cuerpo) : undefined,
    cache: "no-store",
    credentials: "omit",
    redirect: "error",
    signal,
  });
  const datos = await respuesta.json().catch(() => null);
  if (cuenta && sesion !== cuenta) throw new DOMException("La sesión cambió", "AbortError");
  if (cuenta && respuesta.status === 401) cerrarSesion("Tu sesión terminó. Inicia sesión de nuevo.");
  if (!respuesta.ok || !datos) {
    const error = new Error(datos?.error || "No pudimos completar la solicitud.");
    error.estatus = respuesta.status;
    error.codigo = datos?.codigo;
    throw error;
  }
  return datos;
}

function mostrarCuenta(registro, texto = "", moverFoco = true) {
  $("#form-login").hidden = registro;
  $("#form-registro").hidden = !registro;
  $("#titulo-cuenta").textContent = registro ? "Crear cuenta" : "Iniciar sesión";
  $("#detalle-cuenta").textContent = registro
    ? "Regístrate para ganar puntos y elegir recompensas."
    : "Pide, consulta tus puntos o solicita un canje.";
  mensaje("#cuenta-mensaje", texto);
  if (moverFoco) enfocar("#titulo-cuenta");
}

function bloquearCuenta(bloquear) {
  for (const selector of ["#form-login button", "#form-registro button", "#muestra-login", "#muestra-registro", "#empezar-compra", "[data-cupon]"]) {
    $(selector).disabled = bloquear;
  }
  if (!bloquear && sesion?.rol === "cliente") pintarCuponBienvenida(sesion);
}

async function ingresar(evento) {
  evento.preventDefault();
  const formulario = evento.currentTarget;
  bloquearCuenta(true);
  mensaje("#cuenta-mensaje", "Iniciando sesión…");
  try {
    const datos = await pedir("/login", {
      metodo: "POST",
      cuerpo: { usuario: formulario.elements.usuario.value.trim(), password: formulario.elements.password.value },
    });
    formulario.reset();
    abrirSesion(datos);
  } catch (error) {
    mensaje("#cuenta-mensaje", detalleError(error, "No pudimos iniciar sesión. Inténtalo de nuevo."), true);
  } finally {
    bloquearCuenta(false);
  }
}

async function registrar(evento) {
  evento.preventDefault();
  const formulario = evento.currentTarget;
  const { nombre, correo, password, acepta_contacto: aceptaContacto } = formulario.elements;
  bloquearCuenta(true);
  mensaje("#cuenta-mensaje", "Creando la cuenta…");
  try {
    const email = correo.value.trim();
    await pedir("/registro", {
      metodo: "POST",
      cuerpo: { nombre: nombre.value.trim(), correo: email, password: password.value, origen: hito3Visits.origen || origenRegistro, acepta_contacto: aceptaContacto.checked },
    });
    formulario.reset();
    $("#form-login").elements.usuario.value = email;
    mostrarCuenta(false, "Cuenta creada. Inicia sesión con tu correo.");
  } catch (error) {
    mensaje("#cuenta-mensaje", detalleError(error, "No pudimos crear la cuenta. Inténtalo de nuevo."), true);
  } finally {
    bloquearCuenta(false);
  }
}

function mostrarSesion(rol = "") {
  const invitado = !rol;
  $("#portada").hidden = !invitado;
  $("#promocion").hidden = rol === "administrador";
  $("#cuenta").hidden = !invitado;
  $("#muestra-login").hidden = !invitado;
  $("#muestra-registro").hidden = !invitado;
  $("#cerrar-sesion").hidden = invitado;
  $("#rol-sesion").hidden = rol !== "administrador";
  $("#rol-sesion").textContent = rol === "administrador" ? "Administrador" : "";
  $("#abrir-mi-cuenta").hidden = rol !== "cliente";
  $("#panel-cliente").hidden = rol !== "cliente";
  $("#panel-admin").hidden = rol !== "administrador";
}

function mostrarVistaPanel(rol, hash) {
  const admin = rol === "administrador";
  const contenido = admin ? "data-contenido-admin" : "data-contenido-cliente";
  const atributoEnlace = admin ? "data-vista-admin" : "data-vista-cliente";
  const destino = document.getElementById(hash.slice(1));
  const seccion = destino?.closest(`[${contenido}]`) ?? $(admin ? '[data-contenido-admin="canjes"]' : "#compra");
  const vista = seccion.getAttribute(contenido);
  const estabaOculta = seccion.hidden;
  for (const elemento of document.querySelectorAll(`[${contenido}]`)) elemento.hidden = elemento.getAttribute(contenido) !== vista;
  for (const enlace of document.querySelectorAll(`.navegacion-cliente [${atributoEnlace}]`)) {
    if (enlace.getAttribute(atributoEnlace) === vista) enlace.setAttribute("aria-current", "location");
    else enlace.removeAttribute("aria-current");
  }
  return estabaOculta ? destino : null;
}

function mostrarVistaCliente(hash = location.hash) {
  const destino = mostrarVistaPanel("cliente", hash);
  if (!$("#compra").hidden) prepararServicioPagos();
  return destino;
}

function mostrarVistaAdmin(hash = location.hash) {
  const destino = mostrarVistaPanel("administrador", hash);
  if ($('[data-contenido-admin="pagos"]').contains(destino)) cargarPagosAdmin(sesion);
  return destino;
}

function abrirSesion(datos) {
  if (!datos.token || !["cliente", "administrador"].includes(datos.rol)) throw new Error("Sesión incompleta");
  const cuenta = {
    token: datos.token,
    rol: datos.rol,
    clienteId: datos.cliente_id,
    controlador: new AbortController(),
    sucursales: new Map(),
    productos: new Map(),
    venceEn: Date.now() + datos.expira_en * 1000,
  };
  sesion = cuenta;
  mostrarSesion(cuenta.rol);
  iniciarExtrasHito3(cuenta);
  cuenta.consultaSucursales = cargarSucursales(cuenta);
  conectarAvisos(cuenta);
  if (cuenta.rol === "administrador") {
    cuenta.canjesMostradorPendientes = new Map();
    cuenta.catalogoAdmin = pedir("/recompensas", { cuenta })
      .then(({ recompensas }) => new Map(recompensas.map(({ id, nombre }) => [id, nombre])))
      .catch(() => new Map());
    const destino = mostrarVistaAdmin();
    cargarCanjesAdmin(cuenta);
    if (destino) destino.scrollIntoView();
    else enfocar("#titulo-admin");
    return;
  }
  const destino = mostrarVistaCliente(cuponPorAplicar ? "#compra" : location.hash);
  cajaCompra(cuenta, cuponPorAplicar);
  cargarCuponBienvenida(cuenta);
  $("#numero-cliente").textContent = formatoEntero.format(cuenta.clienteId);
  cargarProductosCompra(cuenta);
  cargarPuntos(cuenta);
  cargarRecompensas(cuenta);
  cargarCanjesCliente(cuenta);
  if (cuponPorAplicar) {
    if (location.hash) location.hash = "#compra";
    enfocar("#titulo-compra");
  } else if (destino) destino.scrollIntoView();
  else enfocar("#titulo-cliente");
}

function cerrarSesion(texto = "Sesión cerrada.") {
  const cuenta = sesion;
  if (!cuenta) return;
  sesion = null;
  $("#ventana-mi-cuenta").close();
  cerrarExtrasHito3();
  cuenta.controlador.abort();
  clearTimeout(cuenta.reconsultaPago);
  clearTimeout(cuenta.reconexion);
  cuenta.socket?.close();
  cuponPorAplicar = "";
  for (const formulario of formulariosPanel) formulario.reset();
  for (const id of ["#compra-mensaje", "#canje-mensaje", "#admin-canje-mensaje", "#venta-mensaje"]) mensaje(id);
  cerrarCanjeMostrador();
  mensaje("#registro-presencial-mensaje");
  $("#buscar-cliente-telefono").open = false;
  $("#form-buscar-telefono button").disabled = false;
  $("#resultados-busqueda-telefono").replaceChildren();
  $("#campos-cliente-presencial").disabled = false;
  $("#registrar-cliente-presencial").disabled = false;
  $("#registrar-cliente-presencial").textContent = "Registrar cliente presencial";
  $("#form-puntos-admin button").disabled = false;
  $("#form-puntos-admin input").disabled = false;
  for (const id of ["#movimientos", "#recompensas", "#mis-canjes", "#canje-propio", "#admin-pagos", "#admin-canjes", "#perfil-admin", "#sucursal-admin"]) $(id).replaceChildren();
  $("#opciones-producto").replaceChildren();
  $("#filtro-canjes").value = "solicitado";
  $("#filtro-mis-canjes").value = "";
  $("#filtro-mis-canjes").disabled = false;
  $("#filtro-pagos-admin").value = "";
  $("#actualizar-pagos-admin").disabled = false;
  $("#actualizar-canjes-admin").disabled = false;
  $("#form-venta button").disabled = false;
  $("#form-puntos-admin button").disabled = false;
  $("#form-sucursal-admin button").disabled = false;
  $("#panel-admin .admin-sucursal").open = false;
  estadoLista("#puntos-admin", "Ingresa el número de cliente para ver su saldo.");
  $("#saldo-puntos").textContent = "—";
  $("#numero-cliente").textContent = "—";
  $("#datos-cliente").replaceChildren();
  $("#recargar-perfil").hidden = true;
  $("#detalle-sucursales").open = false;
  $("#direccion-sucursal").replaceChildren();
  $("#recargar-direccion").hidden = true;
  $("#canje-propio").hidden = true;
  estadoLista("#canje-propio", "Selecciona un canje para ver el detalle.");
  $("#seguimiento-canje details").open = false;
  $(".documento-impresion")?.remove();
  pintarPago(null);
  pintarCuponBienvenida(null);
  mostrarSesion();
  mostrarCuenta(false, texto);
}

function conectarAvisos(cuenta) {
  if (sesion !== cuenta) return;
  const url = new URL("/ws", origenAPI);
  url.protocol = url.protocol === "https:" ? "wss:" : "ws:";
  url.searchParams.set("token", cuenta.token);
  const socket = new WebSocket(url);
  cuenta.socket = socket;
  socket.addEventListener("open", () => {
    if (sesion !== cuenta) return;
    if (cuenta.pago?.estado === "pendiente") consultarPago(cuenta);
    if (cuenta.rol === "cliente" && cuenta.yaConectado) {
      cargarCanjesCliente(cuenta);
      if (cuenta.canjeConsultado) consultarCanje(cuenta, cuenta.canjeConsultado);
      cargarPuntos(cuenta);
    }
    if (cuenta.rol === "administrador" && cuenta.yaConectado) cargarCanjesAdmin(cuenta);
    cuenta.yaConectado = true;
  });
  socket.addEventListener("message", ({ data }) => {
    if (sesion !== cuenta) return;
    let aviso;
    try {
      aviso = JSON.parse(data);
    } catch {
      return;
    }
    if (["pago_aprobado", "pago_rechazado"].includes(aviso.tipo) && aviso.pago_id === cuenta.pago?.pago_id) {
      consultarPago(cuenta);
    }
    if (aviso.tipo === "estado_cambiado" && cuenta.rol === "cliente") {
      if (aviso.id === cuenta.canjeConsultado) consultarCanje(cuenta, aviso.id);
      cargarCanjesCliente(cuenta);
      cargarPuntos(cuenta);
    }
    if (aviso.tipo === "canje_nuevo" && cuenta.rol === "administrador") cargarCanjesAdmin(cuenta);
  });
  socket.addEventListener("close", () => {
    if (sesion === cuenta && Date.now() < cuenta.venceEn) {
      cuenta.reconexion = setTimeout(() => conectarAvisos(cuenta), 5000);
    }
  });
}

async function cargarSucursales(cuenta) {
  const seleccionAnterior = Array.from(selectoresSucursal, (selector) => selector.value);
  for (const boton of reintentosSucursal) boton.hidden = true;
  for (const selector of selectoresSucursal) {
    selector.disabled = true;
    selector.replaceChildren(new Option("Cargando sucursales…", ""));
  }
  try {
    const { sucursales } = await pedir("/sucursales", { cuenta });
    cuenta.sucursales = new Map(sucursales.map(({ id, nombre }) => [id, nombre]));
    selectoresSucursal.forEach((selector, indice) => {
      selector.replaceChildren(...sucursales.map(({ id, nombre }) => new Option(nombre, id)));
      if (!sucursales.length) selector.add(new Option("No hay sucursales activas.", ""));
      selector.disabled = !sucursales.length;
      if (cuenta.sucursales.has(Number(seleccionAnterior[indice]))) selector.value = seleccionAnterior[indice];
    });
  } catch {
    if (sesion === cuenta) {
      for (const selector of selectoresSucursal) selector.replaceChildren(new Option("No se pudieron cargar las sucursales.", ""));
      for (const boton of reintentosSucursal) boton.hidden = false;
    }
  } finally {
    if (sesion === cuenta && cuenta.rol === "cliente") {
      cajaCompra(cuenta);
      if ($("#detalle-sucursales").open) consultarSucursalCliente(cuenta);
    }
  }
}

async function cargarProductosCompra(cuenta) {
  const estado = $("#catalogo-mensaje");
  const reintentar = $("#recargar-catalogo");
  estado.hidden = false;
  estado.textContent = "Cargando productos…";
  reintentar.hidden = true;
  try {
    const { productos } = await pedir("/productos", { cuenta });
    cuenta.productos = new Map(productos.map((producto) => [producto.id, producto]));
    $("#opciones-producto").replaceChildren(...productos.map((producto, indice) => crearOpcionCompra(producto, indice === 0)));
    estado.hidden = productos.length > 0;
    if (!productos.length) estado.textContent = "Aún no hay productos disponibles.";
  } catch {
    if (sesion !== cuenta) return;
    estado.textContent = "No pudimos cargar el catálogo.";
    reintentar.hidden = false;
  } finally {
    if (sesion === cuenta) cajaCompra(cuenta);
  }
}

function crearOpcionCompra(producto, seleccionado) {
  const opcion = nodo("label", "", "opcion-producto");
  const radio = nodo("input");
  radio.type = "radio";
  radio.name = "producto";
  radio.value = producto.id;
  radio.checked = seleccionado;
  const foto = nodo("span", "", "foto-producto");
  foto.dataset.producto = producto.id;
  const imagen = nodo("img");
  imagen.src = "assets/lealcafe.jpg";
  imagen.alt = "";
  imagen.width = 1200;
  imagen.height = 800;
  imagen.loading = "lazy";
  foto.append(imagen);
  opcion.append(radio, foto, nodo("span", producto.nombre), nodo("strong", formatoUSD.format(producto.precio_centavos / 100)));
  return opcion;
}

function cajaCompra(cuenta, cupon = "") {
  const formulario = $("#form-compra");
  const producto = cuenta.productos.get(formulario.elements.producto?.value);
  const pendiente = cuenta.pago?.estado === "pendiente";
  if (cupon && !cuenta.intento && !pendiente && !["usado", "pendiente"].includes(cuenta.estadoCupon)) formulario.elements.cupon.value = cupon;
  $("#campos-compra").disabled = Boolean(cuenta.intento) || pendiente;
  const botonPago = $("#solicitar-pago");
  botonPago.disabled = cuenta.enviandoPago || pendiente || !cuenta.sucursales.size || !producto;
  botonPago.textContent = "Pagar pedido";
  if (cuenta.enviandoPago) botonPago.textContent = "Enviando…";
  else if (cuenta.intento) botonPago.textContent = "Reintentar envío";
  else if (pendiente) botonPago.textContent = "Esperando el resultado";
  const subtotal = producto?.precio_centavos;
  const cuponValido = formulario.elements.cupon.value.trim().toUpperCase() === codigoBienvenida &&
    !["usado", "pendiente"].includes(cuenta.estadoCupon);
  const descuento = producto && cuponValido ? Math.floor(subtotal / 10) : 0;
  $("#subtotal-compra").textContent = producto ? formatoUSD.format(subtotal / 100) : "—";
  $("#descuento-compra").textContent = producto ? formatoUSD.format(descuento / 100) : "—";
  $("#total-compra").textContent = producto ? formatoUSD.format((subtotal - descuento) / 100) : "—";
}

function pintarCuponBienvenida(cuenta) {
  const texto = {
    usado: "Ya usaste el cupón de bienvenida.",
    pendiente: "El cupón de bienvenida está en un pago pendiente.",
  }[cuenta?.estadoCupon] ?? "";
  mensaje("#estado-cupon-bienvenida", texto);
  mensaje("#estado-cupon-pedido", texto || (cuenta?.estadoCupon === "disponible" ? "Cupón disponible." : ""));
  $("[data-cupon]").disabled = Boolean(texto);
  const campo = $("#form-compra").elements.cupon;
  campo.placeholder = texto ? "" : codigoBienvenida;
  if (texto && !cuenta.intento && campo.value.trim().toUpperCase() === codigoBienvenida) campo.value = "";
  if (cuenta) cajaCompra(cuenta);
}

async function cargarCuponBienvenida(cuenta) {
  const consulta = Symbol();
  cuenta.consultaCupon = consulta;
  mensaje("#estado-cupon-pedido", "Consultando tu cupón…");
  try {
    const { estado } = await pedir("/compras/cupon-bienvenida", { cuenta });
    if (cuenta.consultaCupon !== consulta) return;
    cuenta.estadoCupon = estado;
    pintarCuponBienvenida(cuenta);
  } catch {
    if (sesion === cuenta && cuenta.consultaCupon === consulta) {
      mensaje("#estado-cupon-pedido", "No pudimos consultar tu cupón. Se validará al pagar.", true);
    }
  }
}

function iniciarCompra(cupon = "") {
  if (cupon) cuponPorAplicar = cupon;
  if (sesion?.rol === "cliente") {
    cajaCompra(sesion, cupon);
    mostrarVistaCliente("#compra");
    location.hash = "#compra";
    enfocar("#titulo-compra");
    return;
  }
  if (!sesion) prepararServicioPagos();
  mostrarCuenta(false, cupon ? "Cupón listo. Inicia sesión para aplicarlo a tu pedido." : "Inicia sesión para elegir tu pedido.");
}

function prepararServicioPagos() {
  if (!direccionPagos || performance.now() - ultimaActivacionPagos < 60_000) return;
  ultimaActivacionPagos = performance.now();
  // La solicitud HTTP despierta el servicio. El resultado del pago siempre se consulta en la API.
  fetch(new URL("/salud", direccionPagos), {
    mode: "no-cors", credentials: "omit", referrerPolicy: "no-referrer", cache: "no-store",
    signal: AbortSignal.timeout(70_000),
  }).catch(() => {});
}

function pintarPago(pago) {
  $("#consultar-pago").hidden = pago?.estado !== "pendiente";
  if (!pago) {
    estadoLista("#pago-actual", "Aún no tienes un pago en esta sesión.");
    return;
  }
  const titulo = nodo("strong", estadoPago[pago.estado], `estado-${pago.estado}`);
  titulo.dataset.estado = pago.estado;
  const referencia = nodo("p", `Referencia: ${pago.pago_id}`, "ayuda referencia");
  const panel = $("#pago-actual");
  if (pago.estado === "pagada") {
    panel.replaceChildren(titulo, crearComprobante(pago));
    return;
  }
  if (pago.estado === "pendiente") {
    const progreso = nodo("span", "", "pago-progreso");
    progreso.setAttribute("aria-hidden", "true");
    titulo.prepend(progreso);
    const espera = nodo("p", "Tu pedido está guardado. Estamos confirmando el pago automáticamente.");
    espera.dataset.esperaPago = "";
    panel.replaceChildren(titulo, espera, referencia);
    return;
  }
  const texto = pago.motivo_codigo === "cupon_invalido" ? "El cupón ingresado no es válido." : "El pago simulado fue rechazado. Puedes intentarlo de nuevo.";
  panel.replaceChildren(titulo, nodo("p", texto), referencia);
}

function crearComprobante(pago) {
  const campos = [
    ["Compra", `#${pago.compra_id}`],
    ["Factura de prueba", `PAGO-${pago.pago_id}`],
    ["Producto", pago.producto_nombre ?? sesion.productos.get(pago.producto)?.nombre ?? pago.producto],
    ["Sucursal", sesion.sucursales.get(pago.sucursal_id) ?? `Sucursal n.º ${pago.sucursal_id}`],
    ["Referencia", pago.pago_id],
    ["Subtotal", formatoUSD.format(pago.monto_centavos / 100)],
    ["Descuento", formatoUSD.format((pago.monto_centavos - pago.monto_pagado_centavos) / 100)],
    ["Total pagado", formatoUSD.format(pago.monto_pagado_centavos / 100)],
  ];
  const comprobante = nodo("section", "", "comprobante");
  const encabezado = nodo("div", "", "comprobante-encabezado");
  encabezado.append(nodo("p", "LealCafé", "comprobante-marca"), nodo("h3", "Comprobante de compra simulada"));
  const detalle = nodo("dl");
  for (const [nombre, valor] of campos) {
    const total = nombre === "Total pagado" ? "comprobante-total" : "";
    detalle.append(nodo("dt", nombre, total), nodo("dd", valor, total));
  }
  const imprimir = nodo("button", "Imprimir o guardar como PDF", "boton boton-borde");
  imprimir.type = "button";
  imprimir.addEventListener("click", () => {
    const copia = comprobante.cloneNode(true);
    copia.classList.add("comprobante-impresion");
    copia.querySelector(".acciones-cliente").remove();
    imprimirDocumento(copia);
  });
  const puntos = nodo("a", "Ver mis puntos", "boton boton-simple");
  puntos.href = "#mis-puntos";
  puntos.dataset.vistaCliente = "puntos";
  const acciones = nodo("div", "", "acciones-cliente");
  acciones.append(imprimir, puntos);
  comprobante.append(encabezado, detalle, acciones);
  return comprobante;
}

function imprimirDocumento(documento, nombre = document.title) {
  if ($(".documento-impresion")) return;
  const tituloAnterior = document.title;
  documento.classList.add("documento-impresion");
  document.body.append(documento);
  document.title = nombre;
  window.addEventListener("afterprint", () => {
    documento.remove();
    document.title = tituloAnterior;
  }, { once: true });
  window.print();
}

function programarConsultaPago(cuenta) {
  clearTimeout(cuenta.reconsultaPago);
  if (sesion !== cuenta || cuenta.pago?.estado !== "pendiente") return;
  const consultaRapida = cuenta.consultasRapidasPago > 0;
  cuenta.reconsultaPago = setTimeout(() => {
    if (consultaRapida) cuenta.consultasRapidasPago -= 1;
    consultarPago(cuenta);
  }, consultaRapida ? 1000 : 4000);
}

async function solicitarPago(evento) {
  evento.preventDefault();
  const cuenta = sesion;
  if (!cuenta || cuenta.enviandoPago || cuenta.pago?.estado === "pendiente" || !cuenta.sucursales.size) return;
  const formulario = evento.currentTarget;
  if (!cuenta.intento) {
    const producto = formulario.elements.producto?.value;
    if (!cuenta.productos.has(producto)) return;
    cuenta.intento = {
      solicitud_id: crypto.randomUUID(),
      sucursal_id: Number(formulario.elements.sucursal_id.value),
      producto,
      cupon: formulario.elements.cupon.value.trim(),
      tarjeta_prueba: formulario.elements.tarjeta_prueba.value,
    };
  }
  prepararServicioPagos();
  cuenta.enviandoPago = true;
  cajaCompra(cuenta);
  mensaje("#compra-mensaje", "Enviando solicitud de pago…");
  try {
    cuenta.pago = await pedir("/compras/solicitudes", { metodo: "POST", cuerpo: cuenta.intento, cuenta });
    cuenta.pagoConBienvenida = cuenta.intento.cupon.toUpperCase() === codigoBienvenida;
    cuenta.intento = null;
    cuenta.consultasRapidasPago = 4;
    cuenta.pagoPendienteDesde = performance.now();
    pintarPago(cuenta.pago);
    mensaje("#compra-mensaje");
    if (cuenta.pago.estado === "pagada") cargarPuntos(cuenta);
    if (cuenta.pagoConBienvenida) cargarCuponBienvenida(cuenta);
    programarConsultaPago(cuenta);
  } catch (error) {
    if (sesion !== cuenta) return;
    const huboRespuesta = error.estatus >= 400 && error.estatus < 500;
    if (huboRespuesta) cuenta.intento = null;
    if (["cupon_ya_usado", "cupon_pendiente"].includes(error.codigo)) {
      cuenta.consultaCupon = null;
      cuenta.estadoCupon = error.codigo === "cupon_ya_usado" ? "usado" : "pendiente";
      pintarCuponBienvenida(cuenta);
    }
    mensaje("#compra-mensaje", detalleError(error, "No pudimos confirmar el envío. Reintenta sin cambiar la solicitud."), true);
  } finally {
    cuenta.enviandoPago = false;
    if (sesion === cuenta) cajaCompra(cuenta);
  }
}

async function consultarPago(cuenta, manual = false) {
  const pago = cuenta?.pago;
  if (pago?.estado !== "pendiente" || cuenta.consultandoPago === pago.pago_id) return;
  if (manual) prepararServicioPagos();
  const espera = $("[data-espera-pago]");
  const demora = "El pago está tardando más de lo habitual. Tu pedido sigue guardado y la pantalla se actualizará sola.";
  if (espera && performance.now() - cuenta.pagoPendienteDesde >= 10_000 && espera.textContent !== demora) {
    espera.textContent = demora;
  }
  cuenta.consultandoPago = pago.pago_id;
  $("#consultar-pago").disabled = true;
  clearTimeout(cuenta.reconsultaPago);
  try {
    const signal = AbortSignal.any([cuenta.controlador.signal, AbortSignal.timeout(8000)]);
    const resultado = await pedir(`/compras/solicitudes/${encodeURIComponent(pago.pago_id)}`, { cuenta, signal });
    if (cuenta.pago?.pago_id !== pago.pago_id) return;
    cuenta.pago = resultado;
    if (resultado.estado !== pago.estado) pintarPago(resultado);
    if (!cuenta.intento) mensaje("#compra-mensaje");
    if (resultado.estado === "pagada" && pago.estado !== "pagada") cargarPuntos(cuenta);
    if (cuenta.pagoConBienvenida && pago.estado === "pendiente" && resultado.estado !== "pendiente") cargarCuponBienvenida(cuenta);
  } catch {
    if (manual && sesion === cuenta && !cuenta.intento && cuenta.pago?.pago_id === pago.pago_id) {
      mensaje("#compra-mensaje", "No pudimos consultar el estado. Volveremos a intentarlo automáticamente.", true);
    }
  } finally {
    if (cuenta.consultandoPago === pago.pago_id) cuenta.consultandoPago = null;
    if (sesion === cuenta && cuenta.pago?.pago_id === pago.pago_id) {
      $("#consultar-pago").disabled = false;
      cajaCompra(cuenta);
      programarConsultaPago(cuenta);
    }
  }
}

function lista(elementos) {
  const ul = nodo("ul", "", "lista");
  ul.append(...elementos);
  return ul;
}

function fila(titulo, lateral) {
  const li = nodo("li", "", "elemento");
  const encabezado = nodo("div", "", "elemento-top");
  encabezado.append(nodo("strong", titulo));
  if (lateral) encabezado.append(lateral);
  li.append(encabezado);
  return li;
}

function textoFecha(valor) {
  const instante = new Date(valor);
  return Number.isNaN(instante.valueOf()) || !valor ? "" : formatoFecha.format(instante);
}

function mostrarPuntos(selector, datos) {
  const renglones = datos.movimientos.slice(0, 12).map((movimiento) => {
    const titulo = movimiento.compra_id ? `Compra #${movimiento.compra_id}` : movimiento.canje_id ? `Canje #${movimiento.canje_id}` : "Movimiento";
    const puntos = `${movimiento.puntos > 0 ? "+" : ""}${formatoEntero.format(movimiento.puntos)} pts`;
    const item = fila(titulo, nodo("strong", puntos));
    item.append(nodo("p", textoFecha(movimiento.fecha), "ayuda"));
    return item;
  });
  const resultado = renglones.length ? lista(renglones) : nodo("p", "Aún no hay movimientos de puntos.", "ayuda");
  if (selector === "#movimientos") {
    $("#saldo-puntos").textContent = formatoEntero.format(datos.saldo);
    $(selector).replaceChildren(resultado);
  } else {
    $(selector).replaceChildren(nodo("p", `${datos.nombre} · ${formatoEntero.format(datos.saldo)} puntos`), resultado);
  }
}

async function cargarPuntos(cuenta, clienteId = cuenta.clienteId, selector = "#movimientos") {
  const consulta = Symbol();
  cuenta.consultaPuntos = consulta;
  estadoLista(selector, "Cargando puntos…");
  try {
    const datos = await pedir(`/clientes/${clienteId}/puntos`, { cuenta });
    if (cuenta.consultaPuntos !== consulta) return;
    mostrarPuntos(selector, datos);
    if (selector === "#movimientos") {
      cuenta.saldoPuntos = datos.saldo;
      ajustarCanjesAlSaldo(cuenta);
    }
    return datos;
  } catch (error) {
    if (sesion === cuenta && cuenta.consultaPuntos === consulta) {
      estadoLista(selector, detalleError(error, "No pudimos cargar los puntos. Inténtalo de nuevo."), true);
    }
  }
}

async function cargarRecompensas(cuenta) {
  estadoLista("#recompensas", "Cargando recompensas…");
  try {
    const { recompensas } = await pedir("/recompensas", { cuenta });
    const disponibles = recompensas.filter(({ activa }) => activa);
    if (!disponibles.length) {
      estadoLista("#recompensas", "Aún no hay recompensas disponibles.");
      return;
    }
    $("#recompensas").replaceChildren(lista(disponibles.map((recompensa) => {
      const item = fila(recompensa.nombre, nodo("strong", `${recompensa.puntos_necesarios} pts`));
      item.id = `recompensa-${recompensa.id}`;
      item.tabIndex = -1;
      item.dataset.costoPuntos = recompensa.puntos_necesarios;
      const boton = nodo("button", "Solicitar canje", "boton boton-oscuro");
      boton.type = "submit";
      boton.value = recompensa.id;
      boton.setAttribute("aria-label", `Solicitar canje de ${recompensa.nombre}`);
      item.append(nodo("p", recompensa.descripcion, "ayuda"), nodo("p", "", "disponibilidad-canje"), boton);
      return item;
    })));
    ajustarCanjesAlSaldo(cuenta);
  } catch {
    if (sesion === cuenta) estadoLista("#recompensas", "No pudimos cargar las recompensas. Inténtalo de nuevo.", true);
  }
}

function ajustarCanjesAlSaldo(cuenta) {
  for (const item of document.querySelectorAll("#recompensas [data-costo-puntos]")) {
    const saldoDisponible = Number.isInteger(cuenta.saldoPuntos);
    const faltantes = saldoDisponible ? Math.max(0, Number(item.dataset.costoPuntos) - cuenta.saldoPuntos) : 0;
    const disponibilidad = item.querySelector(".disponibilidad-canje");
    disponibilidad.textContent = !saldoDisponible ? "" : faltantes ? textoPuntosFaltantes(faltantes) : "Puedes canjearla";
    item.querySelector("button").disabled = faltantes > 0;
  }
}

function textoPuntosFaltantes(faltantes) {
  return faltantes === 1 ? "Te falta 1 punto" : `Te faltan ${formatoEntero.format(faltantes)} puntos`;
}

async function solicitarCanje(evento) {
  evento.preventDefault();
  const cuenta = sesion;
  const recompensaId = Number(evento.submitter?.value);
  if (!cuenta || cuenta.solicitandoCanje || !recompensaId) return;
  const sucursalId = Number(evento.currentTarget.elements.sucursal_id.value);
  if (!sucursalId) {
    mensaje("#canje-mensaje", "Selecciona una sucursal activa para el canje.", true);
    return;
  }
  cuenta.solicitandoCanje = true;
  mensaje("#canje-mensaje", "Solicitando canje…");
  try {
    const canje = await pedir("/canjes", { metodo: "POST", cuerpo: { recompensa_id: recompensaId, sucursal_id: sucursalId }, cuenta });
    mensaje("#canje-mensaje", `Canje #${canje.id} solicitado.`);
    $("#filtro-mis-canjes").value = "";
    cuenta.canjeConsultado = canje.id;
    mostrarCanje(canje, cuenta);
    mostrarVistaCliente("#seguimiento-canje");
    location.hash = "#seguimiento-canje";
    enfocar("#seguimiento-canje");
    cargarCanjesCliente(cuenta);
    cargarPuntos(cuenta);
  } catch (error) {
    if (sesion === cuenta) mensaje("#canje-mensaje", detalleError(error, "No pudimos solicitar el canje. Inténtalo de nuevo."), true);
  } finally {
    cuenta.solicitandoCanje = false;
  }
}

async function cargarCanjesCliente(cuenta) {
  if (!cuenta || sesion !== cuenta) return;
  const consulta = Symbol();
  cuenta.consultaMisCanjes = consulta;
  const actualizar = $("#actualizar-mis-canjes");
  const filtro = $("#filtro-mis-canjes");
  actualizar.disabled = true;
  filtro.disabled = true;
  cuenta.misCanjes = null;
  estadoLista("#mis-canjes", "Cargando tus canjes…");
  try {
    const { canjes } = await pedir("/mis-canjes", { cuenta });
    if (cuenta.consultaMisCanjes !== consulta) return;
    cuenta.misCanjes = new Map(canjes.map((canje) => [canje.id, canje]));
    mostrarCanjesCliente(cuenta);
  } catch (error) {
    if (sesion === cuenta && cuenta.consultaMisCanjes === consulta) {
      estadoLista("#mis-canjes", detalleError(error, "No pudimos cargar tus canjes. Inténtalo de nuevo."), true);
    }
  } finally {
    if (sesion === cuenta && cuenta.consultaMisCanjes === consulta) {
      actualizar.disabled = false;
      filtro.disabled = false;
    }
  }
}

function mostrarCanjesCliente(cuenta) {
  if (!cuenta || sesion !== cuenta || !cuenta.misCanjes) return;
  const canjes = [...cuenta.misCanjes.values()];
  if (!canjes.length) {
    estadoLista("#mis-canjes", "Aún no tienes canjes. Cuando solicites una recompensa, aparecerá aquí.");
    return;
  }
  const estado = $("#filtro-mis-canjes").value;
  const consultado = cuenta.misCanjes.get(cuenta.canjeConsultado);
  if (estado && consultado && consultado.estado !== estado) {
    cuenta.canjeConsultado = null;
    cuenta.consultaCanje = null;
    $("#canje-propio").hidden = true;
  }
  const visibles = estado ? canjes.filter((canje) => canje.estado === estado) : canjes;
  if (!visibles.length) {
    estadoLista("#mis-canjes", "No tienes canjes con este estado.");
    return;
  }
  $("#canje-propio").hidden = !cuenta.canjeConsultado;
  $("#mis-canjes").replaceChildren(lista(visibles.map((canje) => {
    const identificador = `Canje #${canje.id}`;
    const item = fila(canje.recompensa_nombre || identificador,
      nodo("strong", estadoCanje[canje.estado], `estado-${canje.estado}`));
    const boton = nodo("button", "Ver detalle", "boton boton-borde");
    boton.type = "button";
    boton.setAttribute("aria-label", `Ver detalle de ${identificador}`);
    boton.addEventListener("click", () => {
      consultarCanje(cuenta, canje.id);
      enfocar("#canje-propio");
    });
    item.append(nodo("p", `${identificador} · ${textoFecha(canje.fecha)}`, "ayuda"), boton);
    return item;
  })));
}

function mostrarCanje(canje, cuenta) {
  const numero = `Canje #${canje.id}`;
  const nombre = cuenta.misCanjes?.get(canje.id)?.recompensa_nombre;
  const filaCanje = fila(nombre || numero, nodo("strong", estadoCanje[canje.estado], `estado-${canje.estado}`));
  const sucursal = cuenta.sucursales.get(canje.sucursal_id);
  const instrucciones = {
    solicitado: "Te avisaremos aquí cuando la sucursal revise tu solicitud.",
    confirmado: "Tu canje está confirmado. Puedes retirarlo en la sucursal.",
    cancelado: "Este canje fue cancelado.",
  };
  filaCanje.append(
    nodo("p", `${nombre ? `${numero} · ` : ""}${canje.puntos_utilizados} puntos · ${textoFecha(canje.fecha)}`, "ayuda"),
    nodo("p", sucursal ? `Sucursal: ${sucursal}` : `Sucursal n.º ${canje.sucursal_id}`, "ayuda"),
    nodo("p", instrucciones[canje.estado] ?? "", "detalle-canje"),
  );
  const vista = $("#canje-propio");
  vista.hidden = false;
  vista.replaceChildren(lista([filaCanje]));
}

async function consultarCanje(cuenta, id) {
  const consulta = Symbol();
  cuenta.consultaCanje = consulta;
  cuenta.canjeConsultado = id;
  $("#canje-propio").hidden = false;
  estadoLista("#canje-propio", "Consultando canje…");
  try {
    const canje = await pedir(`/canjes/${id}`, { cuenta });
    if (cuenta.consultaCanje === consulta) mostrarCanje(canje, cuenta);
  } catch (error) {
    if (sesion === cuenta && cuenta.consultaCanje === consulta) {
      estadoLista("#canje-propio", detalleError(error, "No pudimos consultar el canje. Inténtalo de nuevo."), true);
    }
  }
}

async function cargarPagosAdmin(cuenta) {
  if (cuenta?.rol !== "administrador" || cuenta !== sesion || cuenta.consultaPagosAdmin) return;
  const boton = $("#actualizar-pagos-admin");
  cuenta.consultaPagosAdmin = true;
  boton.disabled = true;
  estadoLista("#admin-pagos", "Cargando pagos…");
  try {
    const { solicitudes } = await pedir("/compras/solicitudes", { cuenta });
    await cuenta.consultaSucursales;
    if (sesion !== cuenta) return;
    cuenta.pagosAdmin = solicitudes;
    mostrarPagosAdmin(cuenta);
  } catch {
    if (sesion === cuenta) estadoLista("#admin-pagos", "No pudimos cargar los pagos. Inténtalo de nuevo.", true);
  } finally {
    cuenta.consultaPagosAdmin = false;
    if (sesion === cuenta) boton.disabled = false;
  }
}

function mostrarPagosAdmin(cuenta) {
  if (cuenta !== sesion || !cuenta?.pagosAdmin) return;
  const filtro = $("#filtro-pagos-admin").value;
  const pagos = cuenta.pagosAdmin.filter(({ estado }) => !filtro || estado === filtro);
  if (!pagos.length) {
    estadoLista("#admin-pagos", filtro ? "No hay pagos para este filtro." : "Aún no hay pagos en línea.");
    return;
  }
  $("#admin-pagos").replaceChildren(lista(pagos.map((pago) => {
    const producto = pago.producto_nombre ?? (pago.producto === "combo_cafe_pastel" ? "Café con pastel" : pago.producto);
    const item = fila(producto, nodo("strong", estadoPago[pago.estado], `estado-etiqueta estado-${pago.estado}`));
    item.dataset.pagoId = pago.pago_id;
    const aprobado = pago.estado === "pagada";
    const monto = aprobado ? pago.monto_pagado_centavos : pago.monto_centavos;
    const sucursal = cuenta.sucursales.get(pago.sucursal_id) ?? `Sucursal #${pago.sucursal_id}`;
    item.append(nodo("p", `Cliente #${pago.cliente_id} · ${sucursal} · ${textoFecha(pago.fecha)}`, "ayuda"),
      nodo("p", `${aprobado ? "Total pagado" : "Monto del pedido"}: ${formatoUSD.format(monto / 100)}`, "admin-monto"),
      nodo("p", `Referencia: ${pago.pago_id}`, "ayuda"));
    return item;
  })));
}

async function cargarCanjesAdmin(cuenta) {
  if (cuenta?.rol !== "administrador" || cuenta !== sesion) return;
  const filtro = $("#filtro-canjes").value;
  const consulta = Symbol();
  const boton = $("#actualizar-canjes-admin");
  cuenta.consultaCanjes = consulta;
  boton.disabled = true;
  estadoLista("#admin-canjes", "Cargando canjes…");
  try {
    const [{ canjes }, recompensas] = await Promise.all([
      pedir(filtro ? `/canjes?estado=${encodeURIComponent(filtro)}` : "/canjes", { cuenta }),
      cuenta.catalogoAdmin,
      cuenta.consultaSucursales,
    ]);
    if (sesion !== cuenta || cuenta.consultaCanjes !== consulta) return;
    if (!canjes.length) {
      estadoLista("#admin-canjes", "No hay canjes para este filtro.");
      return;
    }
    $("#admin-canjes").replaceChildren(lista(canjes.map((canje) => {
      const item = fila(`Canje #${canje.id}`, nodo("strong", estadoCanje[canje.estado], `estado-etiqueta estado-${canje.estado}`));
      item.dataset.canjeId = canje.id;
      const sucursal = cuenta.sucursales.get(canje.sucursal_id) ?? `Sucursal #${canje.sucursal_id}`;
      const recompensa = recompensas.get(canje.recompensa_id) ?? `Recompensa #${canje.recompensa_id}`;
      item.append(nodo("p", `Cliente #${canje.cliente_id} · ${sucursal} · ${textoFecha(canje.fecha)}`, "ayuda"),
        nodo("p", `${recompensa} · ${formatoEntero.format(canje.puntos_utilizados)} puntos`, "ayuda"));
      if (canje.estado === "solicitado") {
        const acciones = nodo("div", "", "acciones-canje");
        for (const [estado, etiqueta, clase] of [["confirmado", "Confirmar", "boton-oscuro"], ["cancelado", "Cancelar", "boton-borde"]]) {
          const boton = nodo("button", etiqueta, `boton ${clase}`);
          boton.type = "button";
          boton.setAttribute("aria-label", `${etiqueta} canje #${canje.id}`);
          boton.addEventListener("click", () => cambiarCanje(cuenta, canje.id, estado));
          acciones.append(boton);
        }
        item.append(acciones);
      }
      return item;
    })));
  } catch {
    if (sesion === cuenta && cuenta.consultaCanjes === consulta) {
      estadoLista("#admin-canjes", "No pudimos cargar los canjes. Inténtalo de nuevo.", true);
    }
  } finally {
    if (sesion === cuenta && cuenta.consultaCanjes === consulta) boton.disabled = false;
  }
}

async function cambiarCanje(cuenta, id, estado) {
  if (cuenta !== sesion || cuenta.cambiandoCanje) return;
  cuenta.cambiandoCanje = true;
  mensaje("#admin-canje-mensaje", "Actualizando canje…");
  try {
    const resultado = await pedir(`/canjes/${id}/estado`, { metodo: "PATCH", cuerpo: { estado }, cuenta });
    mensaje("#admin-canje-mensaje", `Canje #${id}: ${estadoCanje[resultado.estado].toLowerCase()}.`);
    cargarCanjesAdmin(cuenta);
  } catch (error) {
    if (sesion === cuenta) mensaje("#admin-canje-mensaje", detalleError(error, "No pudimos actualizar el canje. Inténtalo de nuevo."), true);
  } finally {
    cuenta.cambiandoCanje = false;
  }
}

async function consultarClienteAdmin(evento) {
  evento.preventDefault();
  const cuenta = sesion;
  if (cuenta?.rol !== "administrador") return;
  const formulario = evento.currentTarget;
  const boton = formulario.querySelector("button");
  const id = Number(formulario.elements.cliente_id.value);
  if (boton.disabled || cuenta.entregandoCanje) return;
  boton.disabled = true;
  formulario.elements.cliente_id.disabled = true;
  $("#registrar-cliente-presencial").disabled = true;
  cuenta.perfilMostrador = null;
  cerrarCanjeMostrador();
  estadoLista("#perfil-admin", "Cargando perfil…");
  const puntos = cargarPuntos(cuenta, id, "#puntos-admin");
  try {
    const perfil = await pedir(`/clientes/${id}`, { cuenta });
    if (sesion !== cuenta) return;
    $("#perfil-admin").replaceChildren(nodo("strong", perfil.nombre), nodo("p", `Cliente #${id} · ${perfil.correo || "Atención presencial"}${perfil.telefono ? " · " + perfil.telefono : ""}`, "ayuda"));
    const datos = await puntos;
    if (sesion === cuenta && ((perfil.activo && datos) || cuenta.canjesMostradorPendientes.has(id))) {
      cuenta.perfilMostrador = { id, nombre: perfil.nombre, saldo: datos?.saldo, recompensas: new Map() };
      $("#canje-mostrador").hidden = false;
    }
  } catch (error) {
    if (sesion === cuenta) estadoLista("#perfil-admin", detalleError(error, "No pudimos cargar el perfil. Inténtalo de nuevo."), true);
  } finally {
    await puntos;
    if (sesion === cuenta) {
      boton.disabled = false;
      formulario.elements.cliente_id.disabled = false;
      $("#registrar-cliente-presencial").disabled = Boolean(cuenta.registrandoPresencial || cuenta.entregandoCanje);
    }
  }
}

async function buscarClientePorTelefono(evento) {
  evento.preventDefault();
  const cuenta = sesion;
  const formulario = evento.currentTarget;
  const boton = formulario.querySelector("button");
  const destino = "#resultados-busqueda-telefono";
  if (cuenta?.rol !== "administrador" || boton.disabled) return;
  boton.disabled = true;
  estadoLista(destino, "Buscando clientes…");
  try {
    const { clientes } = await pedir("/clientes/presenciales/busqueda", {
      metodo: "POST", cuenta, cuerpo: { telefono: formulario.elements.telefono.value.trim() },
    });
    if (sesion !== cuenta) return;
    if (!clientes.length) {
      estadoLista(destino, "No encontramos clientes presenciales con ese teléfono.");
      return;
    }
    const resultados = clientes.map(({ id, nombre }) => {
      const item = fila(nombre, nodo("span", `Cliente #${id}`, "ayuda"));
      const abrir = nodo("button", "Ver perfil y puntos", "boton boton-borde");
      abrir.type = "button";
      abrir.setAttribute("aria-label", `Ver perfil de ${nombre}, cliente ${id}`);
      abrir.addEventListener("click", () => {
        const consulta = $("#form-puntos-admin");
        if (cuenta !== sesion || consulta.querySelector("button").disabled || cuenta.entregandoCanje) return;
        consulta.elements.cliente_id.value = id;
        $("#form-venta").elements.cliente_id.value = id;
        consulta.requestSubmit();
      });
      item.append(abrir);
      return item;
    });
    $(destino).replaceChildren(lista(resultados));
  } catch (error) {
    if (sesion === cuenta) estadoLista(destino, detalleError(error, "No pudimos buscar el cliente. Inténtalo de nuevo."), true);
  } finally {
    if (sesion === cuenta) boton.disabled = false;
  }
}

function cerrarCanjeMostrador() {
  const entrada = $("#canje-mostrador");
  entrada.open = false;
  entrada.hidden = true;
  $("#form-canje-mostrador").elements.recompensa_id.replaceChildren();
  $("#resumen-canje-mostrador").textContent = "";
  mensaje("#mensaje-canje-mostrador");
}

async function cargarCatalogoMostrador(cuenta) {
  const perfil = cuenta?.perfilMostrador;
  if (!perfil || perfil.cargandoRecompensas) return;
  const selector = $("#form-canje-mostrador").elements.recompensa_id;
  const seleccionPrevia = selector.value;
  perfil.cargandoRecompensas = true;
  selector.replaceChildren(new Option("Cargando recompensas…", ""));
  mostrarResumenMostrador(cuenta);
  try {
    const { recompensas } = await pedir("/recompensas", { cuenta });
    if (sesion !== cuenta || cuenta.perfilMostrador !== perfil) return;
    perfil.recompensas = new Map(recompensas.filter(({ activa }) => activa).map((recompensa) => [recompensa.id, recompensa]));
    const texto = perfil.recompensas.size ? "Elige una recompensa" : "No hay recompensas disponibles";
    selector.replaceChildren(new Option(texto, ""), ...Array.from(perfil.recompensas.values(), (r) => {
      const faltantes = r.puntos_necesarios - perfil.saldo;
      const detalle = faltantes > 0 ? ` · Faltan ${formatoEntero.format(faltantes)}` : "";
      const opcion = new Option(`${r.nombre} · ${formatoEntero.format(r.puntos_necesarios)} puntos${detalle}`, r.id);
      opcion.disabled = faltantes > 0;
      return opcion;
    }));
    const anterior = perfil.recompensas.get(Number(seleccionPrevia));
    if (anterior && anterior.puntos_necesarios <= perfil.saldo) selector.value = seleccionPrevia;
  } catch {
    if (sesion === cuenta && cuenta.perfilMostrador === perfil) {
      selector.replaceChildren(new Option("Cierra y vuelve a abrir para cargar las recompensas", ""));
    }
  } finally {
    perfil.cargandoRecompensas = false;
    if (sesion === cuenta && cuenta.perfilMostrador === perfil) mostrarResumenMostrador(cuenta);
  }
}

function mostrarResumenMostrador(cuenta) {
  const perfil = cuenta?.perfilMostrador;
  if (!perfil) return;
  const formulario = $("#form-canje-mostrador");
  const resumen = $("#resumen-canje-mostrador");
  const boton = $("#confirmar-canje-mostrador");
  const pendiente = cuenta.canjesMostradorPendientes.get(perfil.id);
  const recompensa = perfil.recompensas.get(Number(formulario.elements.recompensa_id.value));
  const sucursal = Number(formulario.elements.sucursal_id.value);
  const disponible = Number.isInteger(perfil.saldo) && recompensa && recompensa.puntos_necesarios <= perfil.saldo;
  $("#campos-canje-mostrador").disabled = Boolean(cuenta.entregandoCanje || pendiente || perfil.cargandoRecompensas);
  boton.disabled = Boolean(cuenta.entregandoCanje) || (!pendiente && (perfil.cargandoRecompensas || !disponible || !sucursal));
  boton.textContent = cuenta.entregandoCanje ? "Confirmando…" : pendiente ? "Reintentar el mismo canje" : "Confirmar canje";
  if (pendiente) {
    resumen.textContent = `${pendiente.recompensa} · ${pendiente.sucursal} · ${formatoEntero.format(pendiente.cuerpo.puntos_esperados)} puntos`;
  } else if (disponible) {
    resumen.textContent = `${perfil.nombre} usará ${formatoEntero.format(recompensa.puntos_necesarios)} puntos. Le quedarán ${formatoEntero.format(perfil.saldo - recompensa.puntos_necesarios)}.`;
  } else {
    resumen.textContent = Number.isInteger(perfil.saldo)
      ? `Saldo disponible de ${perfil.nombre}: ${formatoEntero.format(perfil.saldo)} puntos.`
      : "Vuelve a consultar el perfil para ver el saldo actualizado.";
  }
}

async function confirmarCanjeMostrador(evento) {
  evento.preventDefault();
  const cuenta = sesion;
  const perfil = cuenta?.perfilMostrador;
  if (!perfil || $("#confirmar-canje-mostrador").disabled) return;
  const formulario = evento.currentTarget;
  const pendiente = cuenta.canjesMostradorPendientes.get(perfil.id);
  let intento = pendiente;
  if (!intento) {
    const recompensa = perfil.recompensas.get(Number(formulario.elements.recompensa_id.value));
    const sucursalID = Number(formulario.elements.sucursal_id.value);
    if (!recompensa || !sucursalID || recompensa.puntos_necesarios > perfil.saldo) return;
    intento = {
      recompensa: recompensa.nombre,
      sucursal: cuenta.sucursales.get(sucursalID),
      cuerpo: { solicitud_id: crypto.randomUUID(), recompensa_id: recompensa.id, sucursal_id: sucursalID,
        puntos_esperados: recompensa.puntos_necesarios },
    };
  }
  cuenta.canjesMostradorPendientes.set(perfil.id, intento);
  cuenta.entregandoCanje = true;
  $("#form-puntos-admin button").disabled = true;
  $("#form-puntos-admin input").disabled = true;
  $("#registrar-cliente-presencial").disabled = true;
  mostrarResumenMostrador(cuenta);
  mensaje("#mensaje-canje-mostrador");
  try {
    const signal = AbortSignal.any([cuenta.controlador.signal, AbortSignal.timeout(12_000)]);
    const canje = await pedir(`/clientes/${perfil.id}/canjes/mostrador`, { metodo: "POST", cuenta, cuerpo: intento.cuerpo, signal });
    cuenta.canjesMostradorPendientes.delete(perfil.id);
    $("#canje-mostrador").open = false;
    formulario.reset();
    mensaje("#mensaje-canje-mostrador", `Canje #${canje.id} confirmado. Se descontaron ${formatoEntero.format(canje.puntos_utilizados)} puntos.`);
    cargarCanjesAdmin(cuenta);
  } catch (error) {
    if (sesion !== cuenta) return;
    if (error.estatus >= 400 && error.estatus < 500) cuenta.canjesMostradorPendientes.delete(perfil.id);
    mensaje("#mensaje-canje-mostrador", detalleError(error, "No pudimos comprobar si el canje se confirmó. Reintenta el mismo canje."), true);
  } finally {
    if (sesion === cuenta) {
      if (!cuenta.canjesMostradorPendientes.has(perfil.id)) {
        const actualizado = await cargarPuntos(cuenta, perfil.id, "#puntos-admin");
        perfil.saldo = actualizado?.saldo;
        if ($("#canje-mostrador").open && sesion === cuenta) await cargarCatalogoMostrador(cuenta);
      }
      if (sesion === cuenta) {
        cuenta.entregandoCanje = false;
        $("#registrar-cliente-presencial").disabled = Boolean(cuenta.registrandoPresencial);
        $("#form-puntos-admin button").disabled = false;
        $("#form-puntos-admin input").disabled = false;
        mostrarResumenMostrador(cuenta);
      }
    }
  }
}

async function consultarSucursalAdmin(evento) {
  evento.preventDefault();
  const cuenta = sesion;
  const formulario = evento.currentTarget;
  const boton = formulario.querySelector("button");
  const id = Number(formulario.elements.sucursal_id.value);
  if (cuenta?.rol !== "administrador" || boton.disabled || !id) return;
  boton.disabled = true;
  estadoLista("#sucursal-admin", "Cargando dirección…");
  try {
    const sucursal = await pedir(`/sucursales/${id}`, { cuenta });
    $("#sucursal-admin").replaceChildren(nodo("strong", sucursal.nombre),
      nodo("p", sucursal.direccion || "Sin dirección registrada.", "ayuda"));
  } catch (error) {
    if (sesion === cuenta) estadoLista("#sucursal-admin", detalleError(error, "No pudimos cargar la dirección. Inténtalo de nuevo."), true);
  } finally {
    if (sesion === cuenta) boton.disabled = false;
  }
}

async function registrarVenta(evento) {
  evento.preventDefault();
  const formulario = evento.currentTarget;
  const cuenta = sesion;
  const datos = new FormData(formulario);
  const sucursalId = Number(datos.get("sucursal_id"));
  if (!cuenta || cuenta.registrandoVenta) return;
  if (!sucursalId) {
    mensaje("#venta-mensaje", "Selecciona una sucursal activa para la venta.", true);
    return;
  }
  const venta = { cliente_id: Number(datos.get("cliente_id")), sucursal_id: sucursalId, total: Number(datos.get("total")) };
  const detalle = JSON.stringify(venta);
  if (cuenta.ventaPendiente?.detalle !== detalle) {
    cuenta.ventaPendiente = { detalle, numero: `MOST-${crypto.randomUUID().toUpperCase()}` };
  }
  cuenta.registrandoVenta = true;
  const boton = formulario.querySelector("button");
  boton.disabled = true;
  mensaje("#venta-mensaje", "Registrando venta…");
  try {
    const resultado = await pedir("/compras", {
      metodo: "POST", cuenta,
      cuerpo: { ...venta, numero_factura: cuenta.ventaPendiente.numero },
    });
    cuenta.ventaPendiente = null;
    formulario.reset();
    mensaje("#venta-mensaje", `Venta #${resultado.compra.id} registrada. Factura ${resultado.compra.numero_factura}. Se acreditaron ${resultado.puntos_generados} puntos.`);
    const perfil = cuenta.perfilMostrador;
    if (perfil?.id === venta.cliente_id) {
      const actualizado = await cargarPuntos(cuenta, perfil.id, "#puntos-admin");
      if (sesion === cuenta && cuenta.perfilMostrador === perfil) {
        perfil.saldo = actualizado?.saldo;
        if ($("#canje-mostrador").open) await cargarCatalogoMostrador(cuenta);
      }
    }
  } catch (error) {
    if (sesion !== cuenta) return;
    if (error.estatus === 409) {
      formulario.reset();
      cuenta.ventaPendiente = null;
      mensaje("#venta-mensaje", "Esta factura ya estaba registrada. Revisa el saldo del cliente antes de ingresar otra venta.");
    } else {
      mensaje("#venta-mensaje", detalleError(error, "No pudimos confirmar la venta. Reintenta con los mismos datos."), true);
    }
  } finally {
    cuenta.registrandoVenta = false;
    if (sesion === cuenta) boton.disabled = false;
  }
}

$("#promocion").dataset.origen = origenRegistro;
$("#muestra-login").addEventListener("click", () => mostrarCuenta(false));
$("#muestra-registro").addEventListener("click", () => mostrarCuenta(true));
$("#empezar-compra").addEventListener("click", () => iniciarCompra());
$("[data-cupon]").addEventListener("click", ({ currentTarget }) => iniciarCompra(currentTarget.dataset.cupon));
$("#form-login").addEventListener("submit", ingresar);
$("#form-registro").addEventListener("submit", registrar);
$("#cerrar-sesion").addEventListener("click", () => cerrarSesion());
document.addEventListener("click", (evento) => {
  if (!sesion || evento.ctrlKey || evento.metaKey || evento.shiftKey || evento.altKey) return;
  const admin = sesion.rol === "administrador";
  const enlace = evento.target.closest(admin ? "a[data-vista-admin]" : "a[data-vista-cliente]");
  if (enlace) (admin ? mostrarVistaAdmin : mostrarVistaCliente)(enlace.hash);
});
window.addEventListener("hashchange", () => {
  if (!sesion) return;
  const admin = sesion.rol === "administrador";
  const destino = document.getElementById(location.hash.slice(1));
  if (!location.hash || destino?.closest(admin ? "[data-contenido-admin]" : "[data-contenido-cliente]")) {
    (admin ? mostrarVistaAdmin : mostrarVistaCliente)()?.scrollIntoView();
  }
});
$("#form-compra").elements.cupon.addEventListener("input", () => cajaCompra(sesion));
$("#opciones-producto").addEventListener("change", () => cajaCompra(sesion));
$("#recargar-catalogo").addEventListener("click", () => cargarProductosCompra(sesion));
$("#form-compra").addEventListener("submit", solicitarPago);
$("#consultar-pago").addEventListener("click", () => consultarPago(sesion, true));
$("#actualizar-puntos").addEventListener("click", () => cargarPuntos(sesion));
$("#actualizar-recompensas").addEventListener("click", () => cargarRecompensas(sesion));
$("#abrir-mi-cuenta").addEventListener("click", () => {
  if (sesion?.rol !== "cliente") return;
  $("#ventana-mi-cuenta").showModal();
  cargarPerfilCliente(sesion);
});
$("#recargar-perfil").addEventListener("click", () => cargarPerfilCliente(sesion));
$("#detalle-sucursales").addEventListener("toggle", ({ currentTarget }) => {
  if (currentTarget.open && sesion?.rol === "cliente") consultarSucursalCliente(sesion);
});
$("#form-compra").elements.sucursal_id.addEventListener("change", () => {
  if ($("#detalle-sucursales").open) consultarSucursalCliente(sesion);
});
$("#recargar-direccion").addEventListener("click", () => consultarSucursalCliente(sesion));
for (const boton of reintentosSucursal) boton.addEventListener("click", () => cargarSucursales(sesion));
$("#form-canje").addEventListener("submit", solicitarCanje);
$("#actualizar-mis-canjes").addEventListener("click", () => cargarCanjesCliente(sesion));
$("#filtro-mis-canjes").addEventListener("change", () => mostrarCanjesCliente(sesion));
$("#form-consulta-canje").addEventListener("submit", (evento) => {
  evento.preventDefault();
  consultarCanje(sesion, Number(evento.currentTarget.elements.id.value));
  enfocar("#canje-propio");
});
$("#actualizar-canjes-admin").addEventListener("click", () => cargarCanjesAdmin(sesion));
$("#actualizar-pagos-admin").addEventListener("click", () => cargarPagosAdmin(sesion));
$("#filtro-pagos-admin").addEventListener("change", () => {
  if (sesion && !sesion.consultaPagosAdmin) mostrarPagosAdmin(sesion);
});
$("#filtro-canjes").addEventListener("change", () => cargarCanjesAdmin(sesion));
$("#form-venta").addEventListener("submit", registrarVenta);
$("#form-puntos-admin").addEventListener("submit", consultarClienteAdmin);
$("#form-buscar-telefono").addEventListener("submit", buscarClientePorTelefono);
$("#form-sucursal-admin").addEventListener("submit", consultarSucursalAdmin);

$("#canje-mostrador").addEventListener("toggle", ({ currentTarget }) => {
  if (currentTarget.open) cargarCatalogoMostrador(sesion);
});
$("#form-canje-mostrador").addEventListener("change", () => mostrarResumenMostrador(sesion));
$("#form-canje-mostrador").addEventListener("submit", confirmarCanjeMostrador);

async function registrarClientePresencial(evento) {
  evento.preventDefault();
  const cuenta = sesion;
  if (!cuenta || cuenta.rol !== "administrador" || cuenta.registrandoPresencial || cuenta.entregandoCanje || $("#form-puntos-admin button").disabled) return;
  const formulario = evento.currentTarget;
  let creado = false;
  cuenta.registroPresencialPendiente ||= { solicitud_id: crypto.randomUUID(),
    nombre: formulario.elements.nombre.value.trim(), telefono: formulario.elements.telefono.value.trim() };
  cuenta.registrandoPresencial = true;
  $("#form-puntos-admin button").disabled = true;
  $("#form-puntos-admin input").disabled = true;
  $("#campos-cliente-presencial").disabled = true;
  $("#registrar-cliente-presencial").disabled = true;
  mensaje("#registro-presencial-mensaje", "Registrando cliente…");
  try {
    const datos = await pedir("/clientes/presenciales", { metodo: "POST", cuenta,
      cuerpo: cuenta.registroPresencialPendiente,
      signal: AbortSignal.any([cuenta.controlador.signal, AbortSignal.timeout(12_000)]) });
    cuenta.registroPresencialPendiente = null;
    formulario.reset();
    $("#form-venta").elements.cliente_id.value = datos.cliente_id;
    $("#form-puntos-admin").elements.cliente_id.value = datos.cliente_id;
    mensaje("#registro-presencial-mensaje", `Cliente registrado. Su número es ${datos.cliente_id}. Guárdalo para próximas visitas. Ya puedes registrar su venta en «Mostrador».`);
    creado = true;
  } catch (error) {
    if (sesion !== cuenta) return;
    if (error.estatus >= 400 && error.estatus < 500) cuenta.registroPresencialPendiente = null;
    mensaje("#registro-presencial-mensaje", detalleError(error, "No pudimos comprobar el registro. Reintenta para recuperar el mismo número de cliente."), true);
  } finally {
    if (sesion === cuenta) {
      cuenta.registrandoPresencial = false;
      $("#form-puntos-admin button").disabled = false;
      $("#form-puntos-admin input").disabled = false;
      $("#campos-cliente-presencial").disabled = Boolean(cuenta.registroPresencialPendiente);
      $("#registrar-cliente-presencial").disabled = false;
      $("#registrar-cliente-presencial").textContent = cuenta.registroPresencialPendiente ? "Reintentar el mismo registro" : "Registrar cliente presencial";
      if (creado) $("#form-puntos-admin").requestSubmit();
    }
  }
}
$("#form-cliente-presencial").addEventListener("submit", registrarClientePresencial);
