import http from 'k6/http';
import { check, sleep } from 'k6';
import { Trend, Rate, Counter } from 'k6/metrics';

// Custom metrics
const encryptionLatency = new Trend('fle_request_duration_ms');
const successfulEncryptions = new Counter('fle_successful_encryptions');
const failedChecks = new Rate('fle_failed_rate');

export const options = {
  stages: [
    { duration: '10s', target: 20 },  // Ramp-up to 20 users
    { duration: '30s', target: 20 },  // Steady load
    { duration: '10s', target: 50 },  // Ramp-up to 50 users
    { duration: '20s', target: 50 },  // Steady load
    { duration: '10s', target: 0 },   // Ramp-down
  ],
  thresholds: {
    'http_req_duration': ['p(95)<300'], // 95% of requests must complete below 300ms
    'fle_failed_rate': ['rate<0.01'],   // Failure rate under 1%
    'http_req_failed': ['rate<0.01'],
  },
};

const ROUTER_URL = __ENV.ROUTER_URL || 'http://localhost:4000/';

// Sample pre-encrypted session key for APP-001 for high-throughput testing
const SAMPLE_ENCRYPTED_SESSION_KEY = 'dGVzdC1lbmNyeXB0ZWQtc2Vzc2lvbi1rZXktYmFzZTY0LWZvci1rNi1sb2Fk';

export default function () {
  const query = `
    query GetUserAndAccount($userId: ID!, $accountId: ID!) {
      user(id: $userId) {
        id
        name
        email
        ssn
        phone
        address
        salary
      }
      account(id: $accountId) {
        id
        accountNumber
        balance
        ownerId
      }
    }
  `;

  const payload = JSON.stringify({
    query: query,
    variables: {
      userId: '1',
      accountId: 'acc-101'
    }
  });

  const params = {
    headers: {
      'Content-Type': 'application/json',
      'X-Encrypted-Session-Key': SAMPLE_ENCRYPTED_SESSION_KEY,
      'APP-CODE': 'APP-001',
    },
  };

  const start = Date.now();
  const res = http.post(ROUTER_URL, payload, params);
  const duration = Date.now() - start;
  encryptionLatency.add(duration);

  const isOk = check(res, {
    'status is 200': (r) => r.status === 200,
    'has data.user': (r) => {
      try {
        const body = JSON.parse(r.body);
        return body.data && body.data.user && body.data.user.id === '1';
      } catch (e) {
        return false;
      }
    },
    'email field is present': (r) => {
      try {
        const body = JSON.parse(r.body);
        return body.data && body.data.user && body.data.user.email !== undefined;
      } catch (e) {
        return false;
      }
    },
  });

  if (isOk) {
    successfulEncryptions.add(1);
    failedChecks.add(0);
  } else {
    failedChecks.add(1);
  }

  sleep(0.1);
}
