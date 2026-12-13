import http from 'k6/http';
import { check } from 'k6';
import { Rate, Trend } from 'k6/metrics';

const K6_VERSION = '2.4.0';
const BASE_URL = ( __ENV.BASE_URL || 'http://127.0.0.1:8080' ).replace(/\/$/, '');
const RUN_ID = __ENV.RUN_ID || 'manual-run';
const RUN_PHASE = __ENV.RUN_PHASE || 'measure';
const JOURNEYS_PER_SEC = positiveInteger('JOURNEYS_PER_SEC', 20);
const TODO_CYCLES = positiveInteger('TODO_CYCLES', 1);
const WARMUP_SECONDS = positiveInteger('WARMUP_SECONDS', 30);
const HOLD_SECONDS = positiveInteger('HOLD_SECONDS', 60);
const JOURNEY_P99_LIMIT_MS = positiveInteger('JOURNEY_P99_LIMIT_MS', 500);
const EXPECTED_JWT_TTL_SECONDS = positiveInteger('JWT_TTL_SECONDS', 1800);
const INCLUDE_ADMIN_LIST = __ENV.INCLUDE_ADMIN_LIST === 'true';
const RESULTS_DIR = __ENV.RESULTS_DIR || `results/${RUN_ID}`;

if (!['warmup', 'measure'].includes(RUN_PHASE)) {
  throw new Error('RUN_PHASE must be warmup or measure');
}
if (!/^[A-Za-z0-9._-]+$/.test(RUN_ID)) {
  throw new Error('RUN_ID may contain only letters, digits, dot, underscore, and hyphen');
}

const durationSeconds = RUN_PHASE === 'warmup' ? WARMUP_SECONDS : HOLD_SECONDS;
// Estimate concurrent iterations from the target rate and the 500 ms journey
// p99 budget, then reserve 2x that concurrency before the scenario starts.
// No maxVUs fallback is used: dynamic VU allocation can skew the generator.
const defaultPreAllocatedVUs = Math.max(
  1,
  Math.ceil(JOURNEYS_PER_SEC * JOURNEY_P99_LIMIT_MS / 1000 * 2),
);
const preAllocatedVUs = positiveInteger('K6_PRE_ALLOCATED_VUS', defaultPreAllocatedVUs);

if (preAllocatedVUs > 1000) {
  throw new Error('K6_PRE_ALLOCATED_VUS cannot exceed the 1000 seeded user accounts');
}

export const options = {
  // Do not export per-todo URLs as metric labels; request names are bounded.
  systemTags: ['method', 'name', 'status', 'scenario', 'expected_response', 'error', 'error_code', 'proto', 'check', 'group'],
  summaryTrendStats: ['avg', 'min', 'med', 'max', 'p(90)', 'p(95)', 'p(99)'],
  summaryTimeUnit: 'ms',
  scenarios: {
    todo_lifecycle: {
      executor: 'constant-arrival-rate',
      rate: JOURNEYS_PER_SEC,
      timeUnit: '1s',
      duration: `${durationSeconds}s`,
      preAllocatedVUs,
      exec: 'todoJourney',
    },
  },
  thresholds: {
    http_req_failed: ['rate<=0.001'],
    journey_success: ['rate>=0.999'],
    journey_duration: ['p(95)<=250', 'p(99)<=500'],
    dropped_iterations: ['count==0'],
  },
};

const journeySuccess = new Rate('journey_success');
const journeyDuration = new Trend('journey_duration', true);
const requestMetrics = {
  login: requestMetric('request_01_login'),
  refresh: requestMetric('request_02_refresh'),
  create: requestMetric('request_03_create_todo'),
  list: requestMetric('request_04_list_todos'),
  get: requestMetric('request_05_get_todo'),
  cachedGet: requestMetric('request_06_repeat_get'),
  patch: requestMetric('request_07_patch_todo'),
  verify: requestMetric('request_08_verify_patch'),
  put: requestMetric('request_09_replace_todo'),
  verifyPut: requestMetric('request_10_verify_replace'),
  admin: requestMetric('request_admin_list_users'),
  delete: requestMetric('request_11_delete_todo'),
  logout: requestMetric('request_12_logout'),
};

export function todoJourney() {
  const startedAt = Date.now();
  let successful = false;
  let accessToken;
  let refreshToken;
  let todoUrl;

  try {
    const accountNumber = ((__VU - 1) % 1000) + 1;
    const username = `benchuser${String(accountNumber).padStart(4, '0')}`;
    const unique = `${username}-${__VU}-${__ITER}-${startedAt}`;
    const createdTitle = `k6-created-${unique}`;
    const patchedTitle = `k6-patched-${unique}`;
    const replacedTitle = `k6-replaced-${unique}`;

    const loginResponse = http.post(
      `${BASE_URL}/api/auth/login`,
      JSON.stringify({ username, password: 'benchmark123' }),
      requestParams('01 login', { 'Content-Type': 'application/json' }),
    );
    const loginBody = jsonOrNull(loginResponse);
    accessToken = loginBody?.accessToken;
    refreshToken = loginBody?.refreshToken;
    if (!recordRequest('login', loginResponse, {
      'login status is 200': (response) => response.status === 200,
      'login returns a bearer token': () => loginBody?.tokenType === 'Bearer'
        && typeof loginBody.accessToken === 'string'
        && loginBody.accessToken.length > 0,
      'login returns a refresh token': () => typeof refreshToken === 'string' && refreshToken.length > 0,
      'login token lifetime matches configuration': () => loginBody?.expiresIn === EXPECTED_JWT_TTL_SECONDS,
    })) return;

    const previousRefreshToken = refreshToken;
    const refreshResponse = http.post(
      `${BASE_URL}/api/auth/refresh`,
      JSON.stringify({ refreshToken }),
      requestParams('02 refresh token', { 'Content-Type': 'application/json' }),
    );
    const refreshBody = jsonOrNull(refreshResponse);
    if (typeof refreshBody?.refreshToken === 'string' && refreshBody.refreshToken.length > 0) {
      refreshToken = refreshBody.refreshToken;
    }
    if (!recordRequest('refresh', refreshResponse, {
      'refresh status is 200': (response) => response.status === 200,
      'refresh rotates both tokens': () => refreshBody?.tokenType === 'Bearer'
        && typeof refreshBody.accessToken === 'string' && refreshBody.accessToken.length > 0
        && refreshToken !== previousRefreshToken,
    })) return;
    accessToken = refreshBody.accessToken;
    const auth = { Authorization: `Bearer ${accessToken}` };
    for (let cycle = 0; cycle < TODO_CYCLES; cycle += 1) {
      const createResponse = http.post(
        `${BASE_URL}/api/todos`,
        JSON.stringify({ title: createdTitle }),
        requestParams('03 create todo', { ...auth, 'Content-Type': 'application/json' }),
      );
      const createBody = jsonOrNull(createResponse);
      if (Number.isInteger(createBody?.id) && createBody.id > 0) {
        todoUrl = `${BASE_URL}/api/todos/${createBody.id}`;
      }
      if (!recordRequest('create', createResponse, {
        'create status is 201': (response) => response.status === 201,
        'create returns a todo id': () => Number.isInteger(createBody?.id) && createBody.id > 0,
        'created title matches': () => createBody?.title === createdTitle,
        'created todo defaults to incomplete': () => createBody?.completed === false,
      })) return;

      const listResponse = http.get(
        `${BASE_URL}/api/todos?size=100&page=0`,
        requestParams('04 list todos', auth),
      );
      const listBody = jsonOrNull(listResponse);
      if (!recordRequest('list', listResponse, {
        'list status is 200': (response) => response.status === 200,
        'list returns a content array': () => Array.isArray(listBody?.content),
        'list returns the requested page size': () => listBody?.page?.size === 100,
        'list returns the requested page number': () => listBody?.page?.number === 0,
        'list returns a total element count': () => Number.isInteger(listBody?.page?.totalElements),
      })) return;

      const getResponse = http.get(todoUrl, requestParams('05 get todo', auth));
      const getBody = jsonOrNull(getResponse);
      if (!recordRequest('get', getResponse, {
        'get status is 200': (response) => response.status === 200,
        'get title matches created title': () => getBody?.title === createdTitle,
        'get todo is incomplete': () => getBody?.completed === false,
      })) return;

      const cachedResponse = http.get(todoUrl, requestParams('06 repeat get', auth));
      const cachedBody = jsonOrNull(cachedResponse);
      if (!recordRequest('cachedGet', cachedResponse, {
        'repeat get returns the original values': (response) => response.status === 200
          && cachedBody?.title === createdTitle && cachedBody?.completed === false,
      })) return;

      const patchResponse = http.patch(
        todoUrl,
        JSON.stringify({ title: patchedTitle, completed: true }),
        requestParams('07 patch todo', { ...auth, 'Content-Type': 'application/json' }),
      );
      const patchBody = jsonOrNull(patchResponse);
      if (!recordRequest('patch', patchResponse, {
        'patch status is 200': (response) => response.status === 200,
        'patch returns the updated title': () => patchBody?.title === patchedTitle,
        'patch returns completed true': () => patchBody?.completed === true,
      })) return;

      const verifyResponse = http.get(todoUrl, requestParams('08 verify patched todo', auth));
      const verifyBody = jsonOrNull(verifyResponse);
      if (!recordRequest('verify', verifyResponse, {
        'verify status is 200': (response) => response.status === 200,
        'verify reads persisted title': () => verifyBody?.title === patchedTitle,
        'verify reads persisted completion state': () => verifyBody?.completed === true,
      })) return;

      const putResponse = http.put(
        todoUrl,
        JSON.stringify({ title: replacedTitle, completed: false }),
        requestParams('09 replace todo', { ...auth, 'Content-Type': 'application/json' }),
      );
      const putBody = jsonOrNull(putResponse);
      if (!recordRequest('put', putResponse, {
        'replace returns the updated values': (response) => response.status === 200
          && putBody?.title === replacedTitle && putBody?.completed === false,
      })) return;

      const verifyPutResponse = http.get(todoUrl, requestParams('10 verify replaced todo', auth));
      const verifyPutBody = jsonOrNull(verifyPutResponse);
      if (!recordRequest('verifyPut', verifyPutResponse, {
        'verify reads replaced values': (response) => response.status === 200
          && verifyPutBody?.title === replacedTitle && verifyPutBody?.completed === false,
      })) return;

      if (TODO_CYCLES > 1) {
        const deleted = http.del(todoUrl, null, requestParams('11 delete todo', auth));
        if (!recordRequest('delete', deleted, {
          'delete status is 204': (response) => response.status === 204,
        })) return;
        todoUrl = undefined;
      }
    }

    if (INCLUDE_ADMIN_LIST && accountNumber === 1) {
      const users = http.get(`${BASE_URL}/api/admin/users?size=20&page=0`, requestParams('admin list users', auth));
      const page = jsonOrNull(users);
      if (!recordRequest('admin', users, {
        'admin list returns a page': (response) => response.status === 200
          && Array.isArray(page?.content) && page?.page?.size === 20 && page?.page?.number === 0,
      })) return;
    }

    successful = true;
  } finally {
    if (todoUrl && accessToken) {
      const deleted = http.del(todoUrl, null, requestParams('11 delete todo', { Authorization: `Bearer ${accessToken}` }));
      successful = recordRequest('delete', deleted, {
        'delete status is 204': (response) => response.status === 204,
      }) && successful;
    }
    if (refreshToken) {
      const logout = http.post(
        `${BASE_URL}/api/auth/logout`, JSON.stringify({ refreshToken }),
        requestParams('12 logout', { 'Content-Type': 'application/json' }),
      );
      successful = recordRequest('logout', logout, {
        'logout status is 204': (response) => response.status === 204,
      }) && successful;
    }
    journeySuccess.add(successful);
    journeyDuration.add(Date.now() - startedAt);
  }
}

function recordRequest(metricKey, response, assertions) {
  const passed = check(response, assertions);
  requestMetrics[metricKey].duration.add(response.timings.duration);
  requestMetrics[metricKey].success.add(passed);
  return passed;
}

function requestMetric(name) {
  return {
    duration: new Trend(`${name}_duration`, true),
    success: new Rate(`${name}_success`),
  };
}

function requestParams(name, headers) {
  return {
    headers,
    tags: { name },
    timeout: '5s',
  };
}

function jsonOrNull(response) {
  try {
    return response.json();
  } catch (_) {
    return null;
  }
}

function positiveInteger(name, fallback) {
  const value = __ENV[name];
  const parsed = value === undefined || value === '' ? fallback : Number(value);
  if (!Number.isInteger(parsed) || parsed <= 0) {
    throw new Error(`${name} must be a positive integer`);
  }
  return parsed;
}

function metricValue(data, metricName, key) {
  return data.metrics?.[metricName]?.values?.[key] ?? null;
}

export function handleSummary(data) {
  const metadata = {
    run_id: RUN_ID,
    phase: RUN_PHASE,
    base_url: BASE_URL,
    target_journeys_per_second: JOURNEYS_PER_SEC,
    warmup_seconds: WARMUP_SECONDS,
    ramp_seconds: 0,
    hold_seconds: RUN_PHASE === 'warmup' ? WARMUP_SECONDS : HOLD_SECONDS,
    measured_hold_seconds: HOLD_SECONDS,
    journey_http_requests: 3 + 9 * TODO_CYCLES,
    todo_cycles: TODO_CYCLES,
    admin_list_optional: INCLUDE_ADMIN_LIST,
    profile: 'login/refresh/(create/list/get/repeat/patch/get/put/get/delete)/logout',
    bcrypt_cost: 10,
    seed_hash_cost: 10,
    load_generator: `k6 ${K6_VERSION}`,
    executor: 'constant-arrival-rate',
    time_unit: '1s',
    pre_allocated_vus: preAllocatedVUs,
    vu_sizing_basis: __ENV.K6_PRE_ALLOCATED_VUS
      ? 'explicit K6_PRE_ALLOCATED_VUS override'
      : `2x target rate x ${JOURNEY_P99_LIMIT_MS}ms journey p99 budget`,
  };

  const summary = {
    run_metadata: metadata,
    metrics: data.metrics,
    root_group: data.root_group,
  };
  const stdout = [
    `k6 ${K6_VERSION}: ${RUN_ID} (${RUN_PHASE})`,
    `Target: ${JOURNEYS_PER_SEC} journey iterations/s for ${durationSeconds}s; preAllocatedVUs=${preAllocatedVUs}`,
    `Journey p95=${metricValue(data, 'journey_duration', 'p(95)')}ms; p99=${metricValue(data, 'journey_duration', 'p(99)')}ms`,
    `HTTP failed rate=${metricValue(data, 'http_req_failed', 'rate')}; dropped iterations=${metricValue(data, 'dropped_iterations', 'count')}`,
    `Summary: ${RESULTS_DIR}/summary.json`,
  ].join('\n');

  return {
    [`${RESULTS_DIR}/summary.json`]: JSON.stringify(summary, null, 2),
    [`${RESULTS_DIR}/run-metadata.json`]: JSON.stringify(metadata, null, 2),
    stdout,
  };
}
