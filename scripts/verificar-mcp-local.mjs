import assert from 'node:assert/strict';
import { randomUUID } from 'node:crypto';
import { mkdir, writeFile } from 'node:fs/promises';
import { resolve } from 'node:path';

// Solo utiliza cuentas ficticias de una instalación local y nunca imprime sesiones.
const help = `Ensayo MCP/WebSocket con Node 22 o posterior.
Uso: node --env-file=<archivo privado> scripts/verificar-mcp-local.mjs --confirmar-entorno-local
Variables: LEALCAFE_ENSAYO_API (por defecto http://localhost:8080),
DEMO_CLIENT_PASSWORD y DEMO_ADMIN_PASSWORD.
Opcionales: LEALCAFE_ENSAYO_CLIENTE, LEALCAFE_ENSAYO_OTRO_CLIENTE,
LEALCAFE_ENSAYO_ADMIN, LEALCAFE_ENSAYO_SUCURSAL y LEALCAFE_ENSAYO_INFORME.
Crea y confirma un canje: descuenta puntos ficticios y conserva los datos del ensayo.`;
const args = process.argv.slice(2);
if (args.includes('--help')) {
  console.log(help);
  process.exit(0);
}
if (args.length !== 1 || args[0] !== '--confirmar-entorno-local') {
  console.error(help);
  process.exit(1);
}

const results = [];
const sockets = [];
let base;
try { base = new URL(process.env.LEALCAFE_ENSAYO_API || 'http://localhost:8080'); }
catch {
  console.error('La dirección de la API local no es una URL válida.');
  process.exit(1);
}
if (base.protocol !== 'http:' || !['localhost', '127.0.0.1', '[::1]'].includes(base.hostname)
    || base.username || base.password || base.search || base.hash || base.pathname !== '/') {
  console.error('La API debe ser HTTP en localhost, 127.0.0.1 o [::1], sin credenciales ni ruta.');
  process.exit(1);
}
for (const key of ['DEMO_CLIENT_PASSWORD', 'DEMO_ADMIN_PASSWORD']) {
  if (!process.env[key]) {
    console.error(`Falta ${key} en el entorno privado.`);
    process.exit(1);
  }
}
const branchId = Number(process.env.LEALCAFE_ENSAYO_SUCURSAL || 1);
assert.ok(Number.isSafeInteger(branchId) && branchId > 0, 'Sucursal local inválida');
const reportPath = resolve(process.env.LEALCAFE_ENSAYO_INFORME
  || '.hito3-auditoria/mcp-websocket-local.json');
const note = (test, detail) => {
  results.push({ hora: new Date().toISOString(), prueba: test, resultado: 'PASS', detalle: detail });
  console.log(`PASS ${test}`);
};
const pause = ms => new Promise(done => setTimeout(done, ms));

async function request(path, { token, body, status = 200 } = {}) {
  const response = await fetch(new URL(path, base), {
    method: body ? 'POST' : 'GET',
    headers: {
      ...(body ? { 'Content-Type': 'application/json' } : {}),
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
    },
    body: body ? JSON.stringify(body) : undefined,
    signal: AbortSignal.timeout(10000),
    redirect: 'error',
  });
  assert.equal(response.status, status, `HTTP inesperado en ${path}: ${response.status}; esperado ${status}`);
  const text = await response.text();
  return text && response.headers.get('content-type')?.includes('application/json')
    ? JSON.parse(text) : text;
}

async function rpc(method, params, token) {
  const id = randomUUID();
  const response = await fetch(new URL('/mcp', base), {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json', Accept: 'application/json, text/event-stream',
      'MCP-Protocol-Version': '2025-06-18', Authorization: `Bearer ${token}`,
    },
    body: JSON.stringify({ jsonrpc: '2.0', id, method, params }),
    signal: AbortSignal.timeout(10000),
    redirect: 'error',
  });
  assert.equal(response.status, 200, `HTTP MCP inesperado en ${method}`);
  const text = await response.text();
  const payload = response.headers.get('content-type')?.includes('text/event-stream')
    ? text.split(/\r?\n/).filter(line => line.startsWith('data:')).map(line => line.slice(5).trim()).join('\n')
    : text;
  const message = JSON.parse(payload);
  assert.equal(message.id, id, 'La respuesta MCP no corresponde a la petición');
  assert.ok(message.result && !message.error, `Error JSON-RPC en ${method}`);
  return message.result;
}

async function connect(token, events) {
  const url = new URL('/ws', base);
  url.protocol = 'ws:';
  url.searchParams.set('token', token);
  const socket = new WebSocket(url);
  sockets.push(socket);
  socket.addEventListener('message', event => {
    try { events.push({ hora: Date.now(), ...JSON.parse(event.data) }); }
    catch { events.push({ invalido: true }); }
  });
  await new Promise((done, fail) => {
    const timer = setTimeout(() => fail(new Error('Tiempo agotado al conectar WebSocket local')), 8000);
    socket.addEventListener('open', () => { clearTimeout(timer); done(); }, { once: true });
    socket.addEventListener('error', () => {
      clearTimeout(timer);
      fail(new Error('No abrió WebSocket local'));
    }, { once: true });
  });
  return socket;
}

async function login(user, password) {
  const session = await request('/login', { body: { usuario: user, password } });
  assert.ok(session.token, 'Inicio de sesión sin token de ensayo');
  return session;
}

try {
  await request('/salud');
  const client = await login(process.env.LEALCAFE_ENSAYO_CLIENTE || 'cliente', process.env.DEMO_CLIENT_PASSWORD);
  const other = await login(process.env.LEALCAFE_ENSAYO_OTRO_CLIENTE || 'cliente2', process.env.DEMO_CLIENT_PASSWORD);
  const admin = await login(process.env.LEALCAFE_ENSAYO_ADMIN || 'admin', process.env.DEMO_ADMIN_PASSWORD);
  assert.ok(client.cliente_id > 0 && other.cliente_id > 0, 'Las cuentas de ensayo deben tener rol cliente');
  assert.notEqual(client.cliente_id, other.cliente_id, 'Se necesitan dos clientes diferentes');
  const initial = await request(`/clientes/${client.cliente_id}/puntos`, { token: client.token });
  const catalog = await request('/recompensas', { token: client.token });
  const reward = catalog.recompensas.find(item => item.activa && item.puntos_necesarios <= initial.saldo);
  assert.ok(reward, 'Se necesita una recompensa activa y saldo ficticio suficiente');
  const redemption = await request('/canjes', {
    token: client.token, body: { recompensa_id: reward.id, sucursal_id: branchId }, status: 201,
  });
  assert.equal(redemption.estado, 'solicitado');
  note('Canje local preparado', { canje: redemption.id, saldo_inicial: initial.saldo });
  await request('/mcp', { status: 401 });
  note('MCP sin sesión devuelve 401');
  for (const token of [client.token, other.token, admin.token]) {
    await rpc('initialize', {
      protocolVersion: '2025-06-18', capabilities: {},
      clientInfo: { name: 'lealcafe-ensayo-local', version: '1.0' },
    }, token);
  }
  const { tools } = await rpc('tools/list', {}, client.token);
  assert.equal(tools.length, 5);
  assert.ok(tools.every(tool => tool.description && tool.inputSchema));
  note('Inicialización y cinco herramientas MCP', tools.map(tool => tool.name));
  const points = await rpc('tools/call', { name: 'consultar_puntos', arguments: {} }, client.token);
  assert.ok(!points.isError);
  note('Consulta MCP de puntos propios');
  const changeArgs = { name: 'cambiar_estado_canje', arguments: { id: redemption.id, estado: 'confirmado' } };
  const denied = await rpc('tools/call', changeArgs, client.token);
  assert.ok(denied.isError && JSON.stringify(denied).includes('403'));
  assert.equal((await request(`/canjes/${redemption.id}`, { token: client.token })).estado, 'solicitado');
  note('Cliente no confirma: 403 sin cambio de estado');
  const alien = await rpc('tools/call', { name: 'ver_canje', arguments: { id: redemption.id } }, other.token);
  assert.ok(alien.isError);
  note('Otro cliente no puede consultar el canje');
  const events = [], alienEvents = [];
  const ownerSocket = await connect(client.token, events);
  const otherSocket = await connect(other.token, alienEvents);
  const start = Date.now();
  assert.ok(!(await rpc('tools/call', changeArgs, admin.token)).isError);
  while (!events.some(event => event.tipo === 'estado_cambiado' && event.id === redemption.id)
    && Date.now() - start < 5000) await pause(50);
  const event = events.find(item => item.tipo === 'estado_cambiado' && item.id === redemption.id);
  assert.ok(event && event.hora - start < 5000, 'Falta aviso al dueño en menos de cinco segundos');
  assert.equal(event.estado, 'confirmado');
  assert.equal((await request(`/canjes/${redemption.id}`, { token: client.token })).estado, 'confirmado');
  const balance = await request(`/clientes/${client.cliente_id}/puntos`, { token: client.token });
  assert.equal(balance.saldo, initial.saldo - reward.puntos_necesarios);
  note('Administrador confirma y el dueño recibe WebSocket', {
    canje: redemption.id, latencia_ms: event.hora - start, saldo_final: balance.saldo,
  });
  const replay = await rpc('tools/call', changeArgs, admin.token);
  assert.ok(replay.isError && JSON.stringify(replay).includes('422'));
  assert.equal((await request(`/clientes/${client.cliente_id}/puntos`, { token: client.token })).saldo, balance.saldo);
  note('Repetir confirmación no descuenta puntos otra vez');
  await pause(Math.max(0, 5000 - (Date.now() - start)));
  assert.equal(ownerSocket.readyState, WebSocket.OPEN, 'Se perdió la conexión del dueño');
  assert.equal(otherSocket.readyState, WebSocket.OPEN, 'Se perdió la conexión del segundo cliente');
  assert.ok(!events.some(item => item.invalido) && !alienEvents.some(item => item.invalido));
  assert.ok(!alienEvents.some(item => item.id === redemption.id));
  note('Segundo cliente conectado sin aviso ajeno durante cinco segundos');
} catch (error) {
  // Evita volcar respuestas, URL de WS, claves o sesiones en el informe.
  const detail = error instanceof assert.AssertionError ? error.message.split('\n')[0]
    : 'Falló el protocolo o la conexión local; revisar el servicio y sus logs redactados.';
  results.push({ hora: new Date().toISOString(), prueba: 'Ensayo local', resultado: 'FAIL', detalle: detail });
  console.error(`FAIL ${detail}`);
  process.exitCode = 1;
} finally {
  for (const socket of sockets) socket.close();
  await mkdir(resolve(reportPath, '..'), { recursive: true });
  await writeFile(reportPath, JSON.stringify({
    entorno: 'Local con cuentas ficticias; no Claude ni producción ni pruebas humanas',
    api: base.origin, resultados: results,
  }, null, 2) + '\n');
  console.log(`Informe sin sesiones: ${reportPath}`);
}
