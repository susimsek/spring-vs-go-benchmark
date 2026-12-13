import http from 'k6/http';
import { check } from 'k6';
import { Rate, Trend } from 'k6/metrics';

const baseUrl = (__ENV.BASE_URL || 'http://127.0.0.1:8080').replace(/\/$/, '');
const journeysPerSecond = positiveInteger('JOURNEYS_PER_SEC', 20);
const durationSeconds = positiveInteger('DURATION_SECONDS', 60);
const repeatReads = positiveInteger('CACHE_READ_REPETITIONS', 3);
const journeyP99BudgetMs = positiveInteger('JOURNEY_P99_LIMIT_MS', 500);
const preAllocatedVUs = Math.max(1, Math.ceil(journeysPerSecond * journeyP99BudgetMs / 1000 * 2));

export const options = {
  systemTags: ['method', 'name', 'status', 'scenario', 'expected_response', 'error', 'error_code', 'proto', 'check', 'group'],
  summaryTrendStats: ['avg', 'min', 'med', 'max', 'p(90)', 'p(95)', 'p(99)'],
  summaryTimeUnit: 'ms',
  scenarios: {
    cache_lifecycle: {
      executor: 'constant-arrival-rate',
      rate: journeysPerSecond,
      timeUnit: '1s',
      duration: `${durationSeconds}s`,
      preAllocatedVUs,
      exec: 'cacheJourney',
    },
  },
  thresholds: {
    http_req_failed: ['rate<=0.001'],
    cache_journey_success: ['rate>=0.999'],
    dropped_iterations: ['count==0'],
  },
};

const journeySuccess = new Rate('cache_journey_success');
const journeyDuration = new Trend('cache_journey_duration', true);
const firstReadDuration = new Trend('cache_first_read_duration', true);
const repeatReadDuration = new Trend('cache_repeat_read_duration', true);
const afterPatchReadDuration = new Trend('cache_after_patch_read_duration', true);
const afterPutReadDuration = new Trend('cache_after_put_read_duration', true);

export function cacheJourney() {
  const startedAt = Date.now();
  const accountNumber = ((__VU - 1) % 1000) + 1;
  const username = `benchuser${String(accountNumber).padStart(4, '0')}`;
  const unique = `${username}-${__VU}-${__ITER}-${startedAt}`;
  const createdTitle = `k6-cache-created-${unique}`;
  const patchedTitle = `k6-cache-patched-${unique}`;
  const replacedTitle = `k6-cache-replaced-${unique}`;
  let accessToken;
  let refreshToken;
  let todoUrl;
  let successful = false;

  try {
    const login = http.post(
      `${baseUrl}/api/auth/login`,
      JSON.stringify({ username, password: 'benchmark123' }),
      params('01 login', { 'Content-Type': 'application/json' }),
    );
    const loginBody = jsonOrNull(login);
    accessToken = loginBody?.accessToken;
    refreshToken = loginBody?.refreshToken;
    if (!check(login, {
      'login returns tokens': (r) => r.status === 200 && loginBody?.tokenType === 'Bearer'
        && typeof accessToken === 'string' && accessToken.length > 0
        && typeof refreshToken === 'string' && refreshToken.length > 0,
    })) return;

    const previousRefreshToken = refreshToken;
    const refresh = http.post(
      `${baseUrl}/api/auth/refresh`, JSON.stringify({ refreshToken }),
      params('02 refresh tokens', { 'Content-Type': 'application/json' }),
    );
    const refreshed = jsonOrNull(refresh);
    // Preserve the newest usable token for cleanup even when a later check fails.
    if (typeof refreshed?.refreshToken === 'string' && refreshed.refreshToken.length > 0) {
      refreshToken = refreshed.refreshToken;
    }
    if (!check(refresh, {
      'refresh rotates tokens': (r) => r.status === 200 && refreshed?.tokenType === 'Bearer'
        && typeof refreshed?.accessToken === 'string' && refreshed.accessToken.length > 0
        && refreshToken !== previousRefreshToken,
    })) return;
    accessToken = refreshed.accessToken;

    const authorization = { Authorization: `Bearer ${accessToken}` };
    const jsonHeaders = { ...authorization, 'Content-Type': 'application/json' };
    const create = http.post(
      `${baseUrl}/api/todos`,
      JSON.stringify({ title: createdTitle }),
      params('03 create todo', jsonHeaders),
    );
    const created = jsonOrNull(create);
    if (Number.isInteger(created?.id) && created.id > 0) {
      todoUrl = `${baseUrl}/api/todos/${created.id}`;
    }
    if (!check(create, {
      'create returns the owned todo': (r) => r.status === 201 && !!todoUrl
        && created?.title === createdTitle && created?.completed === false,
    })) return;

    const list = http.get(`${baseUrl}/api/todos?size=100&page=0`, params('04 list todos', authorization));
    const listed = jsonOrNull(list);
    if (!check(list, {
      'list returns a page': (r) => r.status === 200 && Array.isArray(listed?.content)
        && listed?.page?.size === 100 && listed?.page?.number === 0,
    })) return;

    if (!readTodo(todoUrl, authorization, createdTitle, false, '05 first read', firstReadDuration)) return;
    for (let i = 0; i < repeatReads; i++) {
      if (!readTodo(todoUrl, authorization, createdTitle, false, '06 repeated read', repeatReadDuration)) return;
    }

    const patch = http.patch(
      todoUrl,
      JSON.stringify({ title: patchedTitle, completed: true }),
      params('07 patch todo', jsonHeaders),
    );
    const patched = jsonOrNull(patch);
    if (!check(patch, {
      'patch returns updated values': (r) => r.status === 200
        && patched?.title === patchedTitle && patched?.completed === true,
    })) return;

    if (!readTodo(todoUrl, authorization, patchedTitle, true, '08 first read after patch', afterPatchReadDuration)) return;
    for (let i = 0; i < repeatReads; i++) {
      if (!readTodo(todoUrl, authorization, patchedTitle, true, '09 repeated read after patch', repeatReadDuration)) return;
    }

    const put = http.put(
      todoUrl,
      JSON.stringify({ title: replacedTitle, completed: false }),
      params('10 replace todo', jsonHeaders),
    );
    const replaced = jsonOrNull(put);
    if (!check(put, {
      'put returns replaced values': (r) => r.status === 200
        && replaced?.title === replacedTitle && replaced?.completed === false,
    })) return;
    if (!readTodo(todoUrl, authorization, replacedTitle, false, '11 read after put', afterPutReadDuration)) return;

    // Only the seeded administrator may access the admin endpoint.
    if (__ENV.INCLUDE_ADMIN_LIST === 'true' && accountNumber === 1) {
      const users = http.get(`${baseUrl}/api/admin/users?size=20&page=0`, params('admin list users', authorization));
      const page = jsonOrNull(users);
      if (!check(users, {
        'admin list returns a page': (r) => r.status === 200 && Array.isArray(page?.content)
          && page?.page?.size === 20 && page?.page?.number === 0,
      })) return;
    }

    successful = true;
  } finally {
    // Delete only the todo created by this iteration, including after failed checks.
    if (todoUrl && accessToken) {
      const deleted = http.del(todoUrl, null, params('12 delete todo', { Authorization: `Bearer ${accessToken}` }));
      successful = check(deleted, { 'delete returns 204': (r) => r.status === 204 }) && successful;
    }
    if (refreshToken) {
      const logout = http.post(
        `${baseUrl}/api/auth/logout`,
        JSON.stringify({ refreshToken }),
        params('13 logout', { 'Content-Type': 'application/json' }),
      );
      successful = check(logout, { 'logout returns 204': (r) => r.status === 204 }) && successful;
    }
    journeySuccess.add(successful);
    journeyDuration.add(Date.now() - startedAt);
  }
}

function readTodo(url, authorization, title, completed, name, duration) {
  const response = http.get(url, params(name, authorization));
  duration.add(response.timings.duration);
  const todo = jsonOrNull(response);
  return check(response, {
    [`${name} returns expected values`]: (r) => r.status === 200
      && todo?.title === title && todo?.completed === completed,
  });
}

function params(name, headers) {
  return { headers, tags: { name }, timeout: '5s' };
}

function jsonOrNull(response) {
  try {
    return response.json();
  } catch (_) {
    return null;
  }
}

function positiveInteger(name, fallback) {
  const raw = __ENV[name];
  const value = raw === undefined || raw === '' ? fallback : Number(raw);
  if (!Number.isInteger(value) || value <= 0) {
    throw new Error(`${name} must be a positive integer`);
  }
  return value;
}
