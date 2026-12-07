import { chromium } from 'playwright';
import assert from 'node:assert/strict';
import { randomBytes, randomUUID } from 'node:crypto';
import { mkdtemp, readFile, rm } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { execFileSync } from 'node:child_process';

const base = process.env.BASE_URL || 'http://localhost:5175';
const directory = await mkdtemp(join(tmpdir(), 'si-select-html-'));
const archive = join(directory, 'choice-html.siq');
const xml = `<package name="Выбор и HTML" version="5.0"><rounds><round name="Раунд"><themes><theme name="Совместимость"><questions>
<question price="100"><params><param name="question" type="content"><item type="text">Кто создал картину?</item></param><param name="answerType">select</param><param name="answerOptions" type="group"><param name="A" type="content"><item type="text">Художник</item></param><param name="B" type="content"><item type="text">Нейросеть</item></param></param></params><right><answer>A</answer></right></question>
<question price="200"><params><param name="question" type="content"><item type="html" isRef="true">question.html</item></param></params><right><answer>Закрытый ответ HTML</answer></right></question>
</questions></theme></themes></round></rounds></package>`;
const html = '<!doctype html><h1>HTML готов</h1><script>parent.__unsafeHTML=true</script>';
execFileSync('python3', ['-c', 'import sys,zipfile\nwith zipfile.ZipFile(sys.argv[1],"w",zipfile.ZIP_DEFLATED) as z:\n z.writestr("content.xml",sys.argv[2]); z.writestr("Html/question.html",sys.argv[3])', archive, xml, html]);
const browser = await chromium.launch();
const contexts = [], pageErrors = [];
const password = randomBytes(24).toString('hex');
let owner, host;
async function request(context, method, path, data, token) {
  const response = await context.request.fetch(base + '/api' + path, { method, data, ...(token ? { headers: { Authorization: `Bearer ${token}` } } : {}) });
  assert.ok(response.ok(), `${method} ${path}: ${response.status()} ${await response.text()}`);
  return response.status() === 204 ? null : response.json();
}
async function until(predicate, message, timeout = 20000) {
  const deadline = Date.now() + timeout;
  while (Date.now() < deadline) {
    if (await predicate()) return;
    await new Promise(resolve => setTimeout(resolve, 50));
  }
  throw new Error(message);
}
async function client(context, credentials) {
  await context.addInitScript(({ credentials }) => { if (window === window.top) sessionStorage.setItem('room:' + credentials.room_id, JSON.stringify(credentials)); }, { credentials });
  const page = await context.newPage();
  const result = { page, state: null, mediaURL: '' };
  page.on('pageerror', error => pageErrors.push(error.message));
  page.on('request', request => { if (/\/api\/rooms\/[^/]+\/media\//.test(request.url())) result.mediaURL = request.url(); });
  page.on('websocket', socket => socket.on('framereceived', ({ payload }) => {
    try { const message = JSON.parse(payload.toString()); if (message.state && (!result.state || message.state.seq >= result.state.seq)) result.state = message.state; } catch {}
  }));
  await page.goto(`${base}/rooms/${credentials.room_id}`);
  await until(() => result.state?.gameplay?.version === 2, 'room snapshot missing');
  await page.getByRole('status').filter({ hasText: 'В сети' }).waitFor();
  return result;
}
try {
  owner = await browser.newContext(); contexts.push(owner);
  await request(owner, 'POST', '/account/register', { username: 'choice_' + randomBytes(8).toString('hex'), password, display_name: 'Проверка совместимости' });
  const data = await readFile(archive);
  let job = await request(owner, 'POST', '/uploads', { name: 'choice-html.siq', size: data.length });
  const chunk = await owner.request.patch(`${base}/api/uploads/${job.id}`, { data, headers: { 'Content-Type': 'application/octet-stream', 'Upload-Offset': '0' } });
  assert.equal(chunk.status(), 200, await chunk.text());
  await request(owner, 'POST', `/uploads/${job.id}/complete`);
  await until(async () => { job = await request(owner, 'GET', `/uploads/${job.id}`); assert.notEqual(job.status, 'failed', job.error); return job.status === 'ready'; }, 'HTML import did not finish');
  const draft = await request(owner, 'GET', `/drafts/${job.draft_id}`);
  assert.equal(draft.issues.filter(i => i.severity === 'error').length, 0);
  assert.equal(draft.play_issues.length, 0);
  const rules = { preset: 'custom', auto_open: true, reading_seconds: 5, selection_seconds: 30, answer_seconds: 30, special_seconds: 30, wager_seconds: 30, final_seconds: 60, penalties: true, buzzer_mode: 'first', window_ms: 200, false_start: false, false_start_seconds: 2, no_risk_multiplier: 2 };
  const credentials = await request(owner, 'POST', '/rooms', { host_name: 'Ведущий', pack_id: draft.card.id, revision: 1, rules });
  host = await client(owner, credentials);
  const players = [];
  for (const name of ['Игрок 1', 'Игрок 2']) {
    const context = await browser.newContext(); contexts.push(context);
    const guest = await request(context, 'POST', `/rooms/${credentials.room_id}/participants`, { name, role: 'player', invite_token: credentials.invite_token });
    const player = await client(context, guest);
    await player.page.getByRole('button', { name: 'Готов к игре', exact: true }).click();
    players.push(player);
  }
  await host.page.getByText('Готовы 2 из 2', { exact: true }).waitFor();
  await host.page.getByRole('button', { name: 'Начать раунд', exact: true }).click();
  await until(() => host.state.phase === 'running' && host.state.gameplay.round?.id === 'r1' && host.state.gameplay.stage.kind === 'select_question', 'round did not start');
  await request(owner, 'POST', `/rooms/${credentials.room_id}/select`, { question_id: 'r1-t1-q1', command_id: randomUUID(), expected_seq: host.state.seq }, credentials.token);
  await until(() => players[0].state.gameplay.stage.kind === 'buzz_open', 'buzzer did not open');
  assert.equal(players[0].state.gameplay.question.answer, undefined);
  assert.deepEqual(players[0].state.gameplay.question.answer_options, [{ id: 'A', text: 'Художник' }, { id: 'B', text: 'Нейросеть' }]);
  await players[0].page.getByRole('button', { name: 'Знаю ответ!', exact: true }).click();
  await players[0].page.reload();
  await players[0].page.locator('input[type="radio"][value="A"]').check();
  await players[0].page.getByRole('button', { name: 'Отправить ответ', exact: true }).click();
  await until(() => host.state.gameplay.stage.kind === 'judge', 'selected answer was not received');
  await host.page.getByRole('button', { name: /^✓ Верно/ }).click();
  await until(() => players[0].state.participants.some(p => p.name === 'Игрок 1' && p.score === 100), 'selected answer was not scored');
  await until(() => host.state.gameplay.stage.kind === 'resolved', 'question did not resolve');
  await request(owner, 'POST', `/rooms/${credentials.room_id}/select`, { question_id: 'r1-t1-q2', command_id: randomUUID(), expected_seq: host.state.seq }, credentials.token);
  const frame = players[0].page.frameLocator('iframe[title="HTML-фрагмент вопроса"]');
  await frame.getByRole('heading', { name: 'HTML готов', exact: true }).waitFor();
  await until(() => players[0].state.gameplay.stage.kind === 'present_question', 'HTML was not synchronized');
  assert.equal(await players[0].page.evaluate(() => window.__unsafeHTML), undefined);
  assert.equal(await frame.locator('body').evaluate(() => { try { return parent.document.body.tagName; } catch { return 'blocked'; } }), 'blocked');
  assert.equal(players[0].state.gameplay.question.answer, undefined);
  const response = await owner.request.get(players[0].mediaURL);
  assert.equal(response.status(), 200);
  assert.match(response.headers()['content-security-policy'], /^sandbox;/);
  assert.equal(response.headers()['content-type'], 'text/html');
  assert.deepEqual(pageErrors, []);
  console.log(JSON.stringify({ siq_import: true, choice_ui: true, choice_reconnect: true, choice_scoring: 100, html_synchronized: true, html_sandbox: true, answer_private: true, page_errors: 0 }));
} catch (error) {
  console.error(JSON.stringify({ pageErrors }));
  console.error(JSON.stringify(host?.state));
  console.error(await host?.page.locator('main').innerText().catch(() => ''));
  throw error;
} finally {
  if (owner) await owner.request.delete(base + '/api/account/me', { data: { password } }).catch(() => {});
  await Promise.all(contexts.map(context => context.close()));
  await browser.close();
  await rm(directory, { recursive: true, force: true });
}
