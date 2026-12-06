// Prueba aislada del filtro, sin servicios publicados.
const { chromium } = require(process.env.LEALCAFE_PLAYWRIGHT || 'playwright');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const http = require('node:http');
const path = require('node:path');
const root = path.resolve(__dirname, '../cliente');
const results = [];
const note = name => { results.push(name); console.log('PASS ' + name); };
const fixture = (id, estado) => ({ id, estado, recompensa_id: 1, recompensa_nombre: 'Café de cortesía', puntos_utilizados: 40, sucursal_id: 1, cliente_id: 1, fecha: '2026-12-06T18:00:00Z' });
let rows = [fixture(11, 'solicitado'), fixture(22, 'confirmado'), fixture(33, 'cancelado')];
let delay = 0, failure = false, reads = 0, socket;
const staticFiles = new Set(['index.html', 'app.js', 'hito3.js', 'hito3-config.js', 'estilos.css', 'assets/lealcafe.jpg']);
const server = http.createServer((req, res) => {
  const file = new URL(req.url, 'http://localhost').pathname.slice(1) || 'index.html';
  if (!staticFiles.has(file)) { res.writeHead(404); res.end(); return; }
  const types = { '.js': 'text/javascript', '.html': 'text/html', '.css': 'text/css', '.jpg': 'image/jpeg' };
  res.writeHead(200, { 'Content-Type': types[path.extname(file)] });
  res.end(fs.readFileSync(path.join(root, file)));
});

(async () => {
  await new Promise(done => server.listen(0, '127.0.0.1', done));
  const origin = `http://127.0.0.1:${server.address().port}`;
  const browser = await chromium.launch({ headless: true, executablePath: process.env.LEALCAFE_CHROMIUM });
  try {
    const context = await browser.newContext({ viewport: { width: 1280, height: 900 } });
    const page = await context.newPage();
    const errors = [];
    page.on('pageerror', error => errors.push(error.message));
    await page.routeWebSocket('**/ws?*', route => { socket = route; });
    await page.route('**/*', async route => {
      const url = new URL(route.request().url());
      if (url.origin !== origin) { errors.push('Petición externa bloqueada'); await route.abort(); return; }
      const pathname = url.pathname;
      if (staticFiles.has(pathname.slice(1)) || pathname === '/') { await route.continue(); return; }
      let body;
      let status = 200;
      switch (pathname) {
        case '/salud': body = { estado: 'ok' }; break;
        case '/login': body = { token: 'sesion-ficticia-local', rol: 'cliente', cliente_id: 1, expira_en: 3600 }; break;
        case '/sucursales': body = { sucursales: [{ id: 1, nombre: 'Centro' }] }; break;
        case '/productos': body = { productos: [{ id: 'combo_cafe_pastel', nombre: 'Café con pastel', precio_centavos: 500 }] }; break;
        case '/compras/cupon-bienvenida': body = { estado: 'disponible' }; break;
        case '/clientes/1/puntos': body = { saldo: 80, movimientos: [] }; break;
        case '/recompensas': body = { recompensas: [{ id: 1, nombre: 'Café de cortesía', puntos_necesarios: 40, activa: true }] }; break;
        case '/canjes': body = fixture(55, 'solicitado'); rows.unshift(body); status = 201; break;
        case '/mis-canjes':
          reads++;
          body = failure ? { error: 'Fallo de ensayo' } : { canjes: rows.map(row => ({ ...row })) };
          status = failure ? 500 : 200;
          if (delay) await new Promise(done => setTimeout(done, delay));
          break;
        default:
          if (/^\/canjes\/\d+$/.test(pathname)) body = rows.find(row => row.id === Number(pathname.split('/').at(-1)));
          else { errors.push('Ruta local inesperada: ' + pathname); body = {}; status = 404; }
      }
      await route.fulfill({ status, contentType: 'application/json', body: JSON.stringify(body) }).catch(() => {});
    });
    const ready = () => page.waitForFunction(() => !document.querySelector('#filtro-mis-canjes').disabled);
    const count = () => page.locator('#mis-canjes button').count();
    const filter = page.locator('#filtro-mis-canjes');
    const login = async () => {
      await page.locator('#form-login input[name="usuario"]').fill('cliente-local');
      await page.locator('#form-login input[name="password"]').fill('clave-ficticia-local');
      await page.locator('#form-login button').click();
      await page.locator('#panel-cliente').waitFor({ state: 'visible' });
      await ready();
      await page.locator('a[data-vista-cliente="canjes"]').click();
    };
    await page.goto(origin);
    await login();
    const search = page.locator('.buscar-canje');
    const manual = page.locator('#form-consulta-canje');
    assert.ok(await manual.isHidden());
    assert.ok(await search.evaluate(element => Boolean(element.compareDocumentPosition(document.querySelector('#mis-canjes')) & Node.DOCUMENT_POSITION_FOLLOWING)));
    await search.getByText('Buscar por número', { exact: true }).click();
    await manual.getByLabel('Número de canje').fill('11');
    await manual.getByRole('button', { name: 'Consultar canje' }).click();
    await page.locator('#canje-propio').getByText('Canje #11', { exact: false }).waitFor();
    await search.getByText('Buscar por número', { exact: true }).click();
    note('Búsqueda por número plegada al inicio, antes del historial y con detalle accesible');
    assert.equal(await count(), 3);
    note('Todos muestra los tres estados');
    const initialReads = reads;
    for (const state of ['solicitado', 'confirmado', 'cancelado']) {
      await filter.selectOption(state);
      assert.equal(await count(), 1);
      assert.ok((await page.locator('#mis-canjes').innerText()).toLowerCase().includes(state));
    }
    assert.equal(reads, initialReads);
    note('Los tres filtros funcionan sin nuevas peticiones');
    rows = rows.filter(row => row.estado !== 'cancelado');
    await page.locator('#actualizar-mis-canjes').click(); await ready();
    assert.equal(await filter.inputValue(), 'cancelado');
    assert.equal((await page.locator('#mis-canjes').innerText()).trim(), 'No tienes canjes con este estado.');
    note('Actualizar conserva filtro y distingue el resultado vacío');
    await filter.selectOption('solicitado');
    rows[0].estado = 'confirmado';
    const beforeWS = reads;
    socket.send(JSON.stringify({ tipo: 'estado_cambiado', id: 11, estado: 'confirmado' }));
    await page.waitForFunction(() => document.querySelector('#mis-canjes').textContent.includes('No tienes canjes con este estado.'));
    assert.ok(reads > beforeWS);
    assert.equal(await filter.inputValue(), 'solicitado');
    note('El aviso WebSocket simulado actualiza respetando el filtro');
    await filter.selectOption('confirmado');
    await page.getByRole('button', { name: 'Ver detalle de Canje #11', exact: true }).click();
    await page.waitForFunction(() => document.querySelector('#canje-propio').textContent.includes('Canje #11'));
    note('Ver detalle sigue funcionando después de filtrar');
    await filter.selectOption('cancelado');
    assert.ok(await page.locator('#canje-propio').isHidden());
    await filter.selectOption('confirmado');
    note('Cambiar el filtro oculta el detalle que deja de coincidir');
    failure = true;
    await page.locator('#actualizar-mis-canjes').click(); await ready();
    const errorText = await page.locator('#mis-canjes').innerText();
    assert.ok(errorText.includes('No pudimos cargar tus canjes'));
    await filter.selectOption('cancelado');
    assert.equal(await page.locator('#mis-canjes').innerText(), errorText);
    failure = false;
    await page.locator('#actualizar-mis-canjes').click(); await ready();
    assert.ok(!(await page.locator('#mis-canjes').innerText()).includes('No pudimos'));
    note('Error sin datos obsoletos y reintento correcto');
    rows = [];
    await page.locator('#actualizar-mis-canjes').click(); await ready();
    assert.ok((await page.locator('#mis-canjes').innerText()).includes('Aún no tienes canjes.'));
    note('Historial vacío tiene su propio mensaje');
    delay = 400;
    await page.locator('#actualizar-mis-canjes').click();
    assert.equal(await filter.isDisabled(), true);
    await page.locator('#cerrar-sesion').click();
    assert.equal(await filter.inputValue(), ''); assert.equal(await filter.isDisabled(), false);
    delay = 0;
    rows = [fixture(44, 'solicitado')];
    await login();
    assert.equal(await filter.inputValue(), '');
    assert.equal(await count(), 1);
    note('Carga bloquea selector; salir y entrar restablece Todos sin reutilizar datos');
    await filter.selectOption('confirmado');
    await page.locator('a[data-vista-cliente="recompensas"]').click();
    await page.locator('#form-canje [name=sucursal_id]').selectOption('1');
    await page.getByRole('button', { name: 'Solicitar canje de Café de cortesía', exact: true }).click();
    await page.waitForFunction(() => document.querySelector('#mis-canjes').textContent.includes('Canje #55'));
    await ready();
    assert.equal(await filter.inputValue(), '');
    assert.ok(await page.locator('#canje-propio').isVisible());
    note('Solicitar una recompensa restablece Todos y muestra el canje recién creado');
    await page.setViewportSize({ width: 390, height: 844 });
    await filter.scrollIntoViewIfNeeded();
    assert.ok(await filter.isVisible());
    assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
    if (process.env.LEALCAFE_QA_CAPTURA) await page.screenshot({ path: process.env.LEALCAFE_QA_CAPTURA, fullPage: true });
    note('Vista móvil sin desbordamiento horizontal');
    assert.deepEqual(errors, []);
    note('Sin errores JavaScript ni tráfico a servicios externos');
  } finally { await browser.close(); }
})().catch(error => { console.error(error); process.exitCode = 1; }).finally(() => {
  server.close();
});
