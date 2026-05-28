// scripts/loadtest/k6-scenario.js
import http from 'k6/http';
import { check, sleep, group } from 'k6';
import { Rate, Trend } from 'k6/metrics';

// ========== Configuration ==========
const BASE_URL = __ENV.BASE_URL || 'http://localhost:51311';
const GAME_ID = __ENV.GAME_ID || '00000000-0000-0000-0000-000000000001';

// Custom metrics
const errorRate = new Rate('errors');
const authDuration = new Trend('auth_duration', true);
const bannerDuration = new Trend('banner_duration', true);
const gameInitDuration = new Trend('game_init_duration', true);
const analyticsTrackDuration = new Trend('analytics_track_duration', true);

// ========== Test Scenarios ==========
export const options = {
  scenarios: {
    // Scenario 1: Smoke test (sanity check)
    smoke: {
      executor: 'constant-vus',
      vus: 5,
      duration: '30s',
      tags: { scenario: 'smoke' },
      exec: 'smokeTest',
    },
    // Scenario 2: Load test (normal traffic)
    load: {
      executor: 'ramping-vus',
      startVUs: 0,
      stages: [
        { duration: '1m', target: 50 },   // ramp up
        { duration: '3m', target: 50 },   // sustained
        { duration: '1m', target: 0 },    // ramp down
      ],
      tags: { scenario: 'load' },
      exec: 'loadTest',
      startTime: '35s',
    },
    // Scenario 3: Stress test (high traffic)
    stress: {
      executor: 'ramping-vus',
      startVUs: 0,
      stages: [
        { duration: '1m', target: 100 },
        { duration: '2m', target: 200 },
        { duration: '1m', target: 300 },
        { duration: '1m', target: 0 },
      ],
      tags: { scenario: 'stress' },
      exec: 'loadTest',
      startTime: '6m',
    },
    // Scenario 4: Rate limit test
    rateLimit: {
      executor: 'constant-arrival-rate',
      rate: 150,           // 150 rps (rate limit is 100 rps)
      timeUnit: '1s',
      duration: '30s',
      preAllocatedVUs: 200,
      tags: { scenario: 'rate_limit' },
      exec: 'rateLimitTest',
      startTime: '12m',
    },
  },
  thresholds: {
    http_req_duration: ['p(95)<500', 'p(99)<1000'],  // 95th < 500ms, 99th < 1s
    errors: ['rate<0.1'],                             // error rate < 10%
    auth_duration: ['p(95)<200'],
    banner_duration: ['p(95)<100'],
    game_init_duration: ['p(95)<300'],
  },
};

// ========== Helper Functions ==========

// Guest login to get access token
function getAccessToken() {
  const deviceId = `loadtest-device-${__VU}-${Date.now()}`;
  const res = http.post(`${BASE_URL}/v1/auth/login/guest`, JSON.stringify({
    device_id: deviceId,
    platform: 'android',
    app_version: '1.0.0',
  }), {
    headers: { 'Content-Type': 'application/json' },
  });

  if (res.status === 200 || res.status === 201) {
    const body = JSON.parse(res.body);
    return body.data.access_token;
  }
  return null;
}

function authHeaders(token) {
  return {
    'Content-Type': 'application/json',
    'Authorization': `Bearer ${token}`,
  };
}

// ========== Test Functions ==========

// Smoke test: basic health and public endpoints
export function smokeTest() {
  group('Health Check', () => {
    const res = http.get(`${BASE_URL}/health`);
    check(res, {
      'health status 200': (r) => r.status === 200,
    });
    errorRate.add(res.status !== 200);
  });

  group('Readiness Check', () => {
    const res = http.get(`${BASE_URL}/ready`);
    check(res, {
      'ready status 200': (r) => r.status === 200,
    });
    errorRate.add(res.status !== 200);
  });

  sleep(1);
}

// Load test: authenticated user flow
export function loadTest() {
  let token = getAccessToken();
  if (!token) {
    errorRate.add(true);
    sleep(1);
    return;
  }

  const headers = authHeaders(token);

  // Game Init
  group('Game Init', () => {
    const start = Date.now();
    const res = http.get(`${BASE_URL}/v1/games/${GAME_ID}/init`, { headers });
    gameInitDuration.add(Date.now() - start);
    check(res, {
      'game init success': (r) => r.status === 200,
    });
    errorRate.add(res.status >= 400 && res.status !== 429);
  });

  // Banner List
  group('Banner List', () => {
    const start = Date.now();
    const res = http.get(`${BASE_URL}/v1/games/${GAME_ID}/banners`, { headers });
    bannerDuration.add(Date.now() - start);
    check(res, {
      'banners success': (r) => r.status === 200,
    });
    errorRate.add(res.status >= 400 && res.status !== 429);
  });

  // Event List
  group('Event List', () => {
    const res = http.get(`${BASE_URL}/v1/games/${GAME_ID}/events`, { headers });
    check(res, {
      'events success': (r) => r.status === 200,
    });
    errorRate.add(res.status >= 400 && res.status !== 429);
  });

  // Product List
  group('Product List', () => {
    const res = http.get(`${BASE_URL}/v1/games/${GAME_ID}/products`, { headers });
    check(res, {
      'products success': (r) => r.status === 200,
    });
    errorRate.add(res.status >= 400 && res.status !== 429);
  });

  // Analytics Event Track
  group('Analytics Track', () => {
    const start = Date.now();
    const payload = JSON.stringify({
      events: [
        {
          event_name: 'level_clear',
          properties: { level: Math.floor(Math.random() * 100) + 1 },
          platform: 'android',
          app_version: '1.0.0',
        },
        {
          event_name: 'login',
          properties: {},
          platform: 'android',
          app_version: '1.0.0',
        },
      ],
    });
    const res = http.post(`${BASE_URL}/v1/games/${GAME_ID}/analytics/events`, payload, { headers });
    analyticsTrackDuration.add(Date.now() - start);
    check(res, {
      'analytics track success': (r) => r.status === 204,
    });
    errorRate.add(res.status >= 400 && res.status !== 429);
  });

  sleep(Math.random() * 2 + 1); // 1-3s random sleep
}

// Rate limit test: hammer a single endpoint to verify rate limiting
export function rateLimitTest() {
  const res = http.get(`${BASE_URL}/health`);
  check(res, {
    'not server error': (r) => r.status < 500,
  });
  // We expect some 429 responses, which is correct behavior
}
