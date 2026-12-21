import http from 'k6/http';
import { check, sleep } from 'k6';
import { Trend, Counter, Rate } from 'k6/metrics';

let sessionKeys = [];
try {
  sessionKeys = JSON.parse(open('/scripts/session_keys_pool.json'));
} catch (e) {
  try {
    sessionKeys = [open('/scripts/session_key.b64').trim()];
  } catch (e2) {
    sessionKeys = ['default-key-base64'];
  }
}

let tokens = [];
try {
  tokens = JSON.parse(open('/scripts/tokens_pool.json'));
} catch (e) {
  try {
    tokens = [open('/scripts/session_token.jwt').trim()];
  } catch (e2) {
    tokens = [];
  }
}

const fleClientDuration = new Trend('fle_client_e2e_duration_ms');
const fleEncryptionSuccess = new Counter('fle_e2e_success_total');
const fleErrors = new Rate('fle_e2e_error_rate');

export const options = {
  stages: [
    { duration: '5s', target: 20 },
    { duration: '15s', target: 50 },
    { duration: '5s', target: 0 },
  ],
  thresholds: {
    'http_req_duration': ['p(95)<300'],
    'fle_e2e_error_rate': ['rate<0.01'],
    'http_req_failed': ['rate<0.01'],
  },
};

const ROUTER_URL = __ENV.ROUTER_URL || 'http://localhost:4000/';

export default function () {
  // Rotate unique AES-256 session keys per VU and request iteration
  const keyIndex = ((__VU - 1) * 37 + __ITER) % sessionKeys.length;
  const sessionKeyEnc = sessionKeys[keyIndex];

  // Rotate between authentic Demo Bank personas
  const tokenIndex = ((__VU - 1) + __ITER) % (tokens.length || 1);
  const jwtToken = tokens[tokenIndex] || '';

  const query = `
    query GetAllUsersWithFLE {
      users(limit: 10) {
        id
        name
        email
        ssn
        phone
        address
        salary
      }
    }
  `;

  const payload = JSON.stringify({ query });
  const headers = {
    'Content-Type': 'application/json',
    'X-Encrypted-Session-Key': sessionKeyEnc,
    'APP-CODE': 'APP-001',
  };

  if (jwtToken) {
    headers['Authorization'] = `Bearer ${jwtToken}`;
  }

  const params = { headers };

  const start = Date.now();
  const res = http.post(ROUTER_URL, payload, params);
  fleClientDuration.add(Date.now() - start);

  const isOk = check(res, {
    'status is 200': (r) => r.status === 200,
    'users data returned': (r) => {
      try {
        const body = JSON.parse(r.body);
        return Array.isArray(body.data?.users) && body.data.users.length > 0;
      } catch (e) {
        return false;
      }
    },
    'sensitive fields are protected': (r) => {
      try {
        const body = JSON.parse(r.body);
        const u = body.data?.users?.[0];
        return u && u.name && u.email && u.ssn && !u.email.includes('@') && u.email.length > 20;
      } catch (e) {
        return false;
      }
    },
  });

  if (isOk) {
    fleEncryptionSuccess.add(1);
    fleErrors.add(0);
  } else {
    fleErrors.add(1);
  }

  sleep(0.05);
}
