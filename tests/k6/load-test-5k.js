import http from 'k6/http';
import { check, sleep } from 'k6';
import { Trend, Counter, Rate } from 'k6/metrics';

// 1. Load Pre-generated Pools of 300 Unique Session Keys and OIDC Persona Tokens
let sessionKeys = [];
try {
  sessionKeys = JSON.parse(open('/scripts/session_keys_pool.json'));
} catch (e) {
  sessionKeys = ['default-session-key-base64'];
}

let tokens = [];
try {
  tokens = JSON.parse(open('/scripts/tokens_pool.json'));
} catch (e) {
  tokens = [];
}

// 2. Custom Banking Performance Metrics
const fleBankingDuration = new Trend('fle_banking_duration_ms');
const fleSuccessCount = new Counter('fle_banking_success_total');
const fleErrorRate = new Rate('fle_banking_error_rate');

// 3. Progressive 5,000 Concurrent Users Stage Configuration
export const options = {
  stages: [
    { duration: '10s', target: 1000 }, // Rampa a 1,000 usuarios
    { duration: '15s', target: 1000 }, // Sostener 1k
    { duration: '10s', target: 2000 }, // Rampa a 2,000 usuarios
    { duration: '15s', target: 2000 }, // Sostener 2k
    { duration: '10s', target: 3000 }, // Rampa a 3,000 usuarios
    { duration: '15s', target: 3000 }, // Sostener 3k
    { duration: '10s', target: 4000 }, // Rampa a 4,000 usuarios
    { duration: '15s', target: 4000 }, // Sostener 4k
    { duration: '15s', target: 5000 }, // Rampa a 5,000 usuarios (Pico Máximo)
    { duration: '20s', target: 5000 }, // Sostener 5,000 usuarios concurrentes
    { duration: '15s', target: 0 },    // Enfriamiento ordenado (Ramp-down)
  ],
  thresholds: {
    'http_req_duration': ['p(95)<500'],      // 95% de peticiones bajo 500ms a 5K VUs
    'fle_banking_error_rate': ['rate<0.01'], // Menos del 1% de error tolerado
    'http_req_failed': ['rate<0.01'],
  },
};

const ROUTER_URL = __ENV.ROUTER_URL || 'http://localhost:4000/';

export default function () {
  // Asignación determinista de llave de sesión y token JWT por usuario virtual
  const keyIndex = ((__VU - 1) * 37 + __ITER) % sessionKeys.length;
  const sessionKey = sessionKeys[keyIndex];

  const tokenIndex = ((__VU - 1) + __ITER) % (tokens.length || 1);
  const jwtToken = tokens[tokenIndex] || '';

  // Distribución de Casuística Bancaria Real:
  // - 50% Consulta de Saldos y Cuentas Propias (accountsByOwner)
  // - 30% Consulta de Perfil de Usuario con FLE AES-256 (user by ID)
  // - 20% Búsqueda en Directorio de Contactos (users limit 5)
  const rand = Math.random();
  let query = '';
  let flowType = '';

  const ownerId = String(((__VU % 3) + 1)); // IDs 1, 2 o 3

  if (rand < 0.50) {
    // Flujo A (50%): Mis Cuentas y Saldos
    flowType = 'accounts_flow';
    query = `
      query GetMyAccounts {
        accounts(ownerId: "${ownerId}") {
          id
          accountNumber
          accountType
          balance
          currency
          status
        }
      }
    `;
  } else if (rand < 0.80) {
    // Flujo B (30%): Mi Perfil Personal con Campos Sensibles Cifrados
    flowType = 'profile_flow';
    query = `
      query GetUserProfile {
        user(id: "${ownerId}") {
          id
          name
          email
          ssn
          salary
          department
        }
      }
    `;
  } else {
    // Flujo C (20%): Directorio y Búsqueda de Contactos
    flowType = 'directory_flow';
    query = `
      query GetDirectory {
        users(limit: 5) {
          id
          name
          email
          ssn
          salary
          department
        }
      }
    `;
  }

  const payload = JSON.stringify({ query });

  const headers = {
    'Content-Type': 'application/json',
    'X-Encrypted-Session-Key': sessionKey,
    'APP-CODE': 'APP-001',
  };

  if (jwtToken) {
    headers['Authorization'] = `Bearer ${jwtToken}`;
  }

  const start = Date.now();
  const res = http.post(ROUTER_URL, payload, { headers });
  fleBankingDuration.add(Date.now() - start);

  const isOk = check(res, {
    'status is 200': (r) => r.status === 200,
    'valid graphql response': (r) => {
      try {
        const body = JSON.parse(r.body);
        if (body.errors && body.errors.length > 0) return false;
        if (flowType === 'accounts_flow') {
          return Array.isArray(body.data?.accounts) && body.data.accounts.length > 0;
        }
        if (flowType === 'profile_flow') {
          const u = body.data?.user;
          return u && u.id && u.email && !u.email.includes('@'); // email está cifrado en Base64
        }
        if (flowType === 'directory_flow') {
          return Array.isArray(body.data?.users) && body.data.users.length > 0;
        }
        return true;
      } catch (e) {
        return false;
      }
    },
  });

  if (isOk) {
    fleSuccessCount.add(1);
    fleErrorRate.add(0);
  } else {
    fleErrorRate.add(1);
  }

  // Think Time Humano Realista: entre 400ms y 900ms entre operaciones
  sleep(0.4 + Math.random() * 0.5);
}
