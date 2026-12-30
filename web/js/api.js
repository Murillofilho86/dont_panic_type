// HTTP client for the local server. Every method throws an Error with a readable message.
export function createApi(fetchFn = (...args) => fetch(...args)) {
  async function request(method, path, body) {
    const init = { method, headers: {} };
    if (method !== 'GET') init.headers['X-Dont-Panic-Type'] = '1';
    if (body !== undefined) {
      init.headers['Content-Type'] = 'application/json';
      init.body = JSON.stringify(body);
    }

    let response;
    try {
      response = await fetchFn(path, init);
    } catch {
      throw new Error("Cannot reach Don't panic type!. Check that it is still running.");
    }
    if (!response.ok) {
      const data = await response.json().catch(() => null);
      throw new Error(data?.error || `Request failed with status ${response.status}.`);
    }
    return response.status === 204 ? null : response.json();
  }

  return {
    getData: () => request('GET', '/api/data'),
    // level: a level, 'code' or '' for all prose. keyboard: the help of the sessions compared, or ''.
    getStats: (level = '', keyboard = '') => {
      const query = new URLSearchParams(Object.entries({ level, keyboard }).filter(([, value]) => value)).toString();
      return request('GET', `/api/stats${query && `?${query}`}`);
    },
    getLayout: () => request('GET', '/api/layout'),
    getTheme: () => request('GET', '/api/theme'),
    saveCv: (cv) => request('PUT', '/api/cv', { cv }),
    saveText: (title, body, kind, points) => request('POST', '/api/texts', { title, kind, body, points }),
    updateText: (id, title, body, kind, points) => (
      request('PUT', `/api/texts/${encodeURIComponent(id)}`, { title, body, kind, points })),
    getStatus: () => request('GET', '/api/status'),
    // The server ignores the level for feedback, but always gets a valid one.
    generate: (kind, input, level = 'intermediate', context = '') => (
      request('POST', '/api/generate', { kind, input, context, level, model: '' })),
    saveSession: (session) => request('POST', '/api/sessions', session),
    deleteText: (id) => request('DELETE', `/api/texts/${encodeURIComponent(id)}`),
    saveSpoken: (spoken) => request('PUT', '/api/sessions/spoken', spoken),
    getToday: () => request('GET', '/api/today'),
    saveInterview: (interviewDate) => request('PUT', '/api/interview', { interviewDate }),
    setPlan: (id, on) => request('PUT', `/api/texts/${encodeURIComponent(id)}/plan`, { on }),
    setCameUp: (id, cameUp) => request('PUT', `/api/texts/${encodeURIComponent(id)}/came-up`, { cameUp }),
  };
}
