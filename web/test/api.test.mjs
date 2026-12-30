import assert from 'node:assert/strict';
import { test } from 'node:test';
import { createApi } from '../js/api.js';

function fakeApi(status, body) {
  const calls = [];
  const api = createApi(async (path, init) => {
    calls.push({ path, ...init });
    return new Response(body === undefined ? null : JSON.stringify(body), { status });
  });
  return { api, calls };
}

test('getData sends no state-changing header', async () => {
  const data = { cv: '', texts: [], sessions: [] };
  const { api, calls } = fakeApi(200, data);
  assert.deepEqual(await api.getData(), data);
  assert.deepEqual(calls, [{ path: '/api/data', method: 'GET', headers: {} }]);
});

test('saveCv sends the header and accepts 204', async () => {
  const { api, calls } = fakeApi(204);
  assert.equal(await api.saveCv('my résumé'), null);
  assert.equal(calls[0].path, '/api/cv');
  assert.equal(calls[0].method, 'PUT');
  assert.equal(calls[0].headers['X-Dont-Panic-Type'], '1');
  assert.equal(calls[0].headers['Content-Type'], 'application/json');
  assert.deepEqual(JSON.parse(calls[0].body), { cv: 'my résumé' });
});

test('saveText posts an own text and returns the saved object', async () => {
  const saved = { id: '1', title: 'T', kind: 'own', body: 'B' };
  const { api, calls } = fakeApi(201, saved);
  assert.deepEqual(await api.saveText('T', 'B', 'own'), saved);
  assert.equal(calls[0].method, 'POST');
  assert.equal(calls[0].headers['X-Dont-Panic-Type'], '1');
  assert.deepEqual(JSON.parse(calls[0].body), { title: 'T', kind: 'own', body: 'B' });
});

test('deleteText encodes the id', async () => {
  const { api, calls } = fakeApi(204);
  await api.deleteText('a/b c');
  assert.equal(calls[0].path, '/api/texts/a%2Fb%20c');
  assert.equal(calls[0].method, 'DELETE');
  assert.equal(calls[0].headers['X-Dont-Panic-Type'], '1');
});

test('errors use the server message', async () => {
  const { api } = fakeApi(404, { error: 'text not found' });
  await assert.rejects(api.deleteText('x'), { message: 'text not found' });
});

test('errors without a JSON body report the status', async () => {
  const api = createApi(async () => new Response('oops', { status: 500 }));
  await assert.rejects(api.getData(), { message: 'Request failed with status 500.' });
});

test('network failures are readable', async () => {
  const api = createApi(async () => { throw new TypeError('fetch failed'); });
  await assert.rejects(api.getData(), /Cannot reach/);
});

test('saveSession posts the result with the header', async () => {
  const session = { date: '2026-01-02T03:04:05.000Z', title: 'T', layout: '', wpm: 40, keys: { ' ': 1 } };
  const { api, calls } = fakeApi(201, session);
  assert.deepEqual(await api.saveSession(session), session);
  assert.equal(calls[0].path, '/api/sessions');
  assert.equal(calls[0].method, 'POST');
  assert.equal(calls[0].headers['X-Dont-Panic-Type'], '1');
  assert.deepEqual(JSON.parse(calls[0].body), session);
});

test('getLayout reads the detected layout', async () => {
  const detected = { layout: 'abnt2', source: 'hyprland' };
  const { api, calls } = fakeApi(200, detected);
  assert.deepEqual(await api.getLayout(), detected);
  assert.deepEqual(calls, [{ path: '/api/layout', method: 'GET', headers: {} }]);
});

test('getStats reads the summary of the sessions', async () => {
  const { api, calls } = fakeApi(200, { sessions: 2, trend: null });
  assert.deepEqual(await api.getStats(), { sessions: 2, trend: null });
  assert.deepEqual(calls, [{ path: '/api/stats', method: 'GET', headers: {} }]);
  await api.getStats('code');
  assert.equal(calls[1].path, '/api/stats?level=code');
  await api.getStats('beginner', 'mistake');
  assert.equal(calls[2].path, '/api/stats?level=beginner&keyboard=mistake');
  await api.getStats('', 'off');
  assert.equal(calls[3].path, '/api/stats?keyboard=off');
});

test('key points and the time said aloud are sent', async () => {
  const { api, calls } = fakeApi(200, {});
  await api.saveText('T', 'B', 'own', 'One');
  await api.updateText('a', 'T', 'B', 'own', '');
  await api.saveSpoken({ date: 'd', textId: 'a', spoken: 75, natural: 0 });
  assert.deepEqual(calls.map(({ path, method, body }) => [method, path, JSON.parse(body)]), [
    ['POST', '/api/texts', { title: 'T', kind: 'own', body: 'B', points: 'One' }],
    ['PUT', '/api/texts/a', { title: 'T', body: 'B', kind: 'own', points: '' }],
    ['PUT', '/api/sessions/spoken', { date: 'd', textId: 'a', spoken: 75, natural: 0 }],
  ]);
});

test('the plan is read and changed', async () => {
  const { api, calls } = fakeApi(200, {});
  await api.getToday();
  await api.saveInterview('2027-01-05');
  await api.setPlan('a/b', true);
  await api.setCameUp('a', false);
  assert.deepEqual(calls.map(({ path, method, body }) => [method, path, body && JSON.parse(body)]), [
    ['GET', '/api/today', undefined],
    ['PUT', '/api/interview', { interviewDate: '2027-01-05' }],
    ['PUT', '/api/texts/a%2Fb/plan', { on: true }],
    ['PUT', '/api/texts/a/came-up', { cameUp: false }],
  ]);
  assert.ok(calls.slice(1).every((call) => call.headers['X-Dont-Panic-Type'] === '1'));
});

test('getStatus asks whether the LLM is available', async () => {
  const status = { available: true, model: 'claude-opus-5-5' };
  const { api, calls } = fakeApi(200, status);
  assert.deepEqual(await api.getStatus(), status);
  assert.deepEqual(calls, [{ path: '/api/status', method: 'GET', headers: {} }]);
});

test('generate posts kind, input, context, level and an empty model', async () => {
  const { api, calls } = fakeApi(200, { text: 'T', id: '1' });
  assert.deepEqual(await api.generate('topic', 'Bees', 'beginner'), { text: 'T', id: '1' });
  assert.equal(calls[0].path, '/api/generate');
  assert.equal(calls[0].method, 'POST');
  assert.equal(calls[0].headers['X-Dont-Panic-Type'], '1');
  assert.deepEqual(JSON.parse(calls[0].body), { kind: 'topic', input: 'Bees', context: '', level: 'beginner', model: '' });
  await api.generate('topic', 'Bees', 'beginner', 'For children');
  assert.equal(JSON.parse(calls[1].body).context, 'For children');
});

test('generate reports the server error', async () => {
  const { api } = fakeApi(504, { error: 'generation timed out' });
  await assert.rejects(api.generate('level', '', 'advanced'), { message: 'generation timed out' });
});

test('updateText puts title, body and kind on the same entry', async () => {
  const { api, calls } = fakeApi(200, { id: 'a/b' });
  await api.updateText('a/b', 'T', 'B', 'code');
  assert.equal(calls[0].path, '/api/texts/a%2Fb');
  assert.equal(calls[0].method, 'PUT');
  assert.equal(calls[0].headers['X-Dont-Panic-Type'], '1');
  assert.deepEqual(JSON.parse(calls[0].body), { title: 'T', body: 'B', kind: 'code' });
});

test('getTheme reads the theme colors', async () => {
  const theme = { colors: { accent: '#1e66f5' } };
  const { api, calls } = fakeApi(200, theme);
  assert.deepEqual(await api.getTheme(), theme);
  assert.deepEqual(calls, [{ path: '/api/theme', method: 'GET', headers: {} }]);
});
