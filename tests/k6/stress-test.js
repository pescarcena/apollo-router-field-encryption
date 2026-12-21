import http from 'k6/http';
import { check, sleep } from 'k6';

let sessionKeys = [];
try {
  sessionKeys = JSON.parse(open('/scripts/session_keys_pool.json'));
} catch (e) {
  sessionKeys = ['c3RyZXNzLXRlc3Qtc2Vzc2lvbi1rZXktYmFzZTY0'];
}

let tokens = [];
try {
  tokens = JSON.parse(open('/scripts/tokens_pool.json'));
} catch (e) {
  tokens = [];
}

export const options = {
  stages: [
    { duration: '15s', target: 50 },
    { duration: '30s', target: 100 },
    { duration: '30s', target: 200 },
    { duration: '15s', target: 0 },
  ],
  thresholds: {
    'http_req_duration': ['p(95)<400'],
    'http_req_failed': ['rate<0.02'],
  },
};

const ROUTER_URL = __ENV.ROUTER_URL || 'http://localhost:4000/';

export default function () {
  const keyIndex = ((__VU - 1) * 37 + __ITER) % sessionKeys.length;
  const sessionKey = sessionKeys[keyIndex];

  const tokenIndex = ((__VU - 1) + __ITER) % (tokens.length || 1);
  const jwtToken = tokens[tokenIndex] || '';

  const query = `
    query GetAllUsers {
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
    'X-Encrypted-Session-Key': sessionKey,
    'APP-CODE': 'APP-001',
  };

  if (jwtToken) {
    headers['Authorization'] = `Bearer ${jwtToken}`;
  }

  const params = { headers };

  const res = http.post(ROUTER_URL, payload, params);

  check(res, {
    'status is 200': (r) => r.status === 200,
    'has users array': (r) => {
      try {
        const body = JSON.parse(r.body);
        return Array.isArray(body.data?.users);
      } catch (e) {
        return false;
      }
    },
  });

  sleep(0.05);
}
