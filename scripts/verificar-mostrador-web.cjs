// Prueba aislada del cliente con API simulada; nunca usa servicios publicados.
const { chromium } = require(process.env.LEALCAFE_PLAYWRIGHT || 'playwright');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const http = require('node:http');
const path = require('node:path');
const root = path.resolve(__dirname, '../cliente');
const files = new Set(['index.html', 'app.js', 'hito3.js', 'hito3-config.js', 'estilos.css', 'assets/lealcafe.jpg']);
const results = [];
const pass = text => { results.push(text); console.log('PASS ' + text); };
const server = http.createServer((req, res) => {
  const file = new URL(req.url, 'http://localhost').pathname.slice(1) || 'index.html';
  if (!files.has(file)) return res.writeHead(404).end();
  const mime = { '.js': 'text/javascript', '.html': 'text/html', '.css': 'text/css', '.jpg': 'image/jpeg' };
  res.writeHead(200, { 'Content-Type': mime[path.extname(file)] });
  res.end(file === 'hito3-config.js' ? 'window.lealcafeHito3Config = {};' : fs.readFileSync(path.join(root, file)));
});
(async () => {
  await new Promise(done => server.listen(0, '127.0.0.1', done));
  const origin = `http://127.0.0.1:${server.address().port}`;
  const browser = await chromium.launch({ headless: true, executablePath: process.env.LEALCAFE_CHROMIUM });
  try {
    const context = await browser.newContext({ viewport: { width: 390, height: 844 } });
    const page = await context.newPage();
    const errors = [], registrations = [], redemptions = [];
    let balance = 0, redeemed = false, insufficient = false, registrationGate;
    const reward = { id: 1, nombre: 'Café de cortesía', puntos_necesarios: 40, activa: true };
    const redemption = { id: 73, estado: 'confirmado', recompensa_id: 1, cliente_id: 42, sucursal_id: 1,
      puntos_utilizados: 40, fecha: '2026-12-06T18:00:00Z' };
    page.on('pageerror', error => errors.push(error.message));
    await page.routeWebSocket('**/ws?*', () => {});
    await page.route('**/*', async route => {
      const url = new URL(route.request().url());
      if (url.origin !== origin) { errors.push('Tráfico externo bloqueado'); return route.abort(); }
      if (files.has(url.pathname.slice(1)) || url.pathname === '/') return route.continue();
      let body, status = 200;
      switch (url.pathname) {
        case '/salud': body = { estado: 'ok' }; break;
        case '/login': body = { token: 'sesion-ficticia-local', rol: 'administrador', expira_en: 3600 }; break;
        case '/sucursales': body = { sucursales: [{ id: 1, nombre: 'Centro' }] }; break;
        case '/recompensas': await new Promise(done => setTimeout(done, 120)); body = { recompensas: [reward] }; break;
        case '/canjes': body = { canjes: redeemed ? [redemption] : [] }; break;
        case '/clientes/presenciales':
          registrations.push(route.request().postDataJSON());
          if (registrationGate) await registrationGate;
          if (registrations.length === 1) return route.abort();
          body = { cliente_id: 42 }; status = 201; break;
        case '/clientes/presenciales/busqueda':
          body = { clientes: route.request().postDataJSON().telefono === '0991234567'
            ? [{ id: 41, nombre: 'Otra ficha' }, { id: 42, nombre: 'Ana presencial' }]
            : [] };
          break;
        case '/clientes/42': body = { id: 42, nombre: 'Ana presencial', correo: '', telefono: '0991234567', activo: true }; break;
        case '/clientes/42/puntos': body = { nombre: 'Ana presencial', saldo: balance, movimientos: [] }; break;
        case '/compras':
          const sale = route.request().postDataJSON();
          assert.equal(sale.cliente_id, 42); assert.equal(sale.total, 80);
          balance += 80; body = { compra: { id: 15, numero_factura: sale.numero_factura }, puntos_generados: 80 }; status = 201; break;
        case '/clientes/42/canjes/mostrador':
          redemptions.push(route.request().postDataJSON());
          if (insufficient) { status = 422; body = { error: 'puntos insuficientes' }; break; }
          if (!redeemed) { redeemed = true; balance -= 40; return route.abort(); }
          body = redemption; break;
        default: errors.push('Ruta inesperada: ' + url.pathname); status = 404; body = {};
      }
      return route.fulfill({ status, contentType: 'application/json', body: JSON.stringify(body) }).catch(() => {});
    });
    const login = async () => {
      await page.locator('#form-login [name=usuario]').fill('admin-local');
      await page.locator('#form-login [name=password]').fill('clave-ficticia-local');
      await page.locator('#form-login button').click();
      await page.locator('#panel-admin').waitFor({ state: 'visible' });
      await page.locator('[data-vista-admin=clientes]').click();
    };
    await page.goto(origin);
    await login();
    await page.getByText('Registrar cliente presencial', { exact: true }).first().click();
    const register = page.locator('#form-cliente-presencial');
    await register.locator('[name=nombre]').fill('Ana presencial');
    await register.getByRole('button').click();
    assert.equal(await register.locator('[name=telefono]').evaluate(input => input.validity.valueMissing), true);
    assert.deepEqual(registrations, []);
    await register.locator('[name=telefono]').fill('0991234567');
    await register.getByRole('button').click();
    await page.getByText('No pudimos comprobar el registro.', { exact: false }).waitFor();
    assert.ok(await register.locator('[name=nombre]').isDisabled());
    await register.getByRole('button', { name: 'Reintentar el mismo registro' }).click();
    await page.getByText('Cliente registrado. Su número es 42.', { exact: false }).waitFor();
    assert.deepEqual(registrations[0], registrations[1]);
    assert.equal(await page.locator('#form-venta [name=cliente_id]').inputValue(), '42');
    await page.locator('#perfil-admin').getByText('Ana presencial', { exact: true }).waitFor();
    pass('Registro presencial con teléfono obligatorio; reintento con el mismo identificador y número');
    const search = page.locator('#form-puntos-admin');
    const criterion = search.locator('[name=criterio]');
    const value = search.locator('[name=valor]');
    assert.equal(await criterion.inputValue(), 'numero');
    assert.equal(await value.inputValue(), '42');
    await criterion.selectOption('telefono');
    assert.equal(await value.inputValue(), '');
    await search.getByLabel('Teléfono del cliente').fill('0999999999');
    await search.getByRole('button').click();
    await page.getByText('No encontramos clientes presenciales con ese teléfono.').waitFor();
    await value.fill('0991234567');
    await search.getByRole('button').click();
    const matches = page.locator('#resultados-busqueda-telefono');
    await matches.getByRole('button', { name: 'Ver perfil de Otra ficha, cliente 41' }).waitFor();
    await matches.getByRole('button', { name: 'Ver perfil de Ana presencial, cliente 42' }).click();
    await page.locator('#perfil-admin').getByText('Ana presencial', { exact: true }).waitFor();
    assert.equal(await value.inputValue(), '0991234567');
    await criterion.selectOption('numero');
    assert.equal(await value.inputValue(), '');
    await search.getByLabel('Número de cliente', { exact: true }).fill('42');
    await search.getByRole('button').click();
    await page.locator('#perfil-admin').getByText('Ana presencial', { exact: true }).waitFor();
    assert.equal(await page.getByText('Consultar dirección de una sucursal', { exact: true }).count(), 0);
    pass('Un solo buscador permite elegir teléfono o número de cliente, con selección de ficha y estado sin coincidencias');
    await page.locator('[data-vista-admin=ventas]').click();
    await page.locator('#form-venta [name=sucursal_id]').selectOption('1');
    await page.locator('#form-venta [name=total]').fill('80');
    await page.locator('#form-venta button').click();
    await page.getByText('Se acreditaron 80 puntos.', { exact: false }).waitFor();
    pass('Venta de mostrador acredita puntos al cliente registrado');
    await page.locator('[data-vista-admin=clientes]').click();
    await page.waitForFunction(() => document.querySelector('#puntos-admin').textContent.includes('80 puntos'));
    await page.getByText('Canjear en mostrador', { exact: true }).click();
    const redeem = page.locator('#form-canje-mostrador');
    await redeem.locator('[name=recompensa_id]').selectOption('1');
    await redeem.locator('[name=sucursal_id]').selectOption('1');
    await page.getByText('Ana presencial usará 40 puntos. Le quedarán 40.', { exact: true }).waitFor();
    pass('Canje muestra recompensa, sucursal, costo y saldo restante antes de confirmar');
    await redeem.getByRole('button', { name: 'Confirmar canje', exact: true }).click();
    await page.getByText('No pudimos comprobar si el canje se confirmó.', { exact: false }).waitFor();
    assert.ok(await redeem.locator('[name=recompensa_id]').isDisabled());
    await redeem.getByRole('button', { name: 'Reintentar el mismo canje' }).click();
    await page.getByText('Canje #73 confirmado.', { exact: false }).waitFor();
    assert.deepEqual(redemptions[0], redemptions[1]); assert.equal(balance, 40);
    await page.waitForFunction(() => document.querySelector('#puntos-admin').textContent.includes('40 puntos'));
    pass('Respuesta perdida permite recuperar el mismo canje y actualizar el saldo');
    insufficient = true;
    await page.getByText('Canjear en mostrador', { exact: true }).click();
    await redeem.locator('[name=recompensa_id]').selectOption('1');
    await redeem.locator('[name=sucursal_id]').selectOption('1');
    await redeem.getByRole('button', { name: 'Confirmar canje', exact: true }).click();
    await page.locator('#mensaje-canje-mostrador').getByText('puntos insuficientes', { exact: true }).waitFor();
    await page.waitForFunction(() => !document.querySelector('#campos-canje-mostrador').disabled);
    pass('Error de saldo del servidor se muestra y permite volver a elegir');
    assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
    if (process.env.LEALCAFE_QA_CAPTURA) await page.screenshot({ path: process.env.LEALCAFE_QA_CAPTURA, fullPage: true });
    pass('Vista móvil sin desbordamiento horizontal');
    // Cerrar sesión durante un registro lento no debe escribir en la sesión siguiente.
    let release;
    registrationGate = new Promise(done => { release = done; });
    await register.locator('[name=nombre]').fill('Otra persona');
    await register.locator('[name=telefono]').fill('0991122334');
    await register.getByRole('button').click();
    await page.waitForFunction(() => document.querySelector('#registrar-cliente-presencial').disabled);
    await page.locator('#cerrar-sesion').click(); release(); registrationGate = null;
    await login();
    assert.equal(await page.locator('#perfil-admin').textContent(), '');
    assert.ok(!(await page.locator('#registrar-cliente-presencial').isDisabled()));
    assert.ok(!(await page.locator('#form-puntos-admin input').isDisabled()));
    pass('Cerrar sesión limpia el cliente consultado y restablece los formularios');
    assert.deepEqual(errors, []);
    pass('Sin errores JavaScript ni llamadas a servicios externos');
  } finally { await browser.close(); }
})().catch(error => { console.error(error); process.exitCode = 1; }).finally(() => server.close());
