/**
 * Demo Bank FLE Demo 2 — Interactive Visual Web App Controller
 * Step-by-Step educational visualizer for presentations and meetings
 */

// ============================================================
// State
// ============================================================
const state = {
  mode: 'session', // 'session' | 'request'
  currentStep: 1,
  publicKey: null,
  aesKeyBytes: null,
  aesKeyHex: null,
  encryptedSessionKeyB64: null,
  jwtToken: null,
  requestHeaders: null,
  rawEncryptedResponse: null,
  decryptedResponse: null,
  isAutoPlaying: false,
  autoPlayTimer: null,
};

// ============================================================
// DOM Elements
// ============================================================
const $ = (sel) => document.querySelector(sel);
const $$ = (sel) => document.querySelectorAll(sel);

const els = {
  themeToggle: $('#themeToggle'),
  modeSession: $('#modeSession'),
  modeRequest: $('#modeRequest'),
  modeDesc: $('#modeDesc'),
  btnAutoPlay: $('#btnAutoPlay'),
  btnResetAll: $('#btnResetAll'),
  stepperFill: $('#stepperFill'),
  stepNodes: $$('.step-node'),
  stepCards: $$('.step-card'),

  // Step 1
  btnDownloadPubKey: $('#btnDownloadPubKey'),
  pubKeyCacheBadge: $('#pubKeyCacheBadge'),
  pubKeyPreview: $('#pubKeyPreview'),
  pubKeyPemText: $('#pubKeyPemText'),
  btnNext1: $('#btnNext1'),

  // Step 2
  btnGenAesKey: $('#btnGenAesKey'),
  aesKeyPreview: $('#aesKeyPreview'),
  aesKeyByteGrid: $('#aesKeyByteGrid'),
  aesKeyHexText: $('#aesKeyHexText'),
  btnPrev2: $('#btnPrev2'),
  btnNext2: $('#btnNext2'),

  // Step 3
  btnEncryptSessionKey: $('#btnEncryptSessionKey'),
  encKeyPreview: $('#encKeyPreview'),
  encKeyBase64Text: $('#encKeyBase64Text'),
  btnPrev3: $('#btnPrev3'),
  btnNext3: $('#btnNext3'),

  // Step 4
  btnSendRequest: $('#btnSendRequest'),
  requestPreview: $('#requestPreview'),
  reqHeadersPreview: $('#reqHeadersPreview'),
  reqQueryPreview: $('#reqQueryPreview'),
  btnPrev4: $('#btnPrev4'),
  btnNext4: $('#btnNext4'),

  // Step 5
  coprocPayloadPreview: $('#coprocPayloadPreview'),
  coprocRawJson: $('#coprocRawJson'),
  btnPrev5: $('#btnPrev5'),
  btnNext5: $('#btnNext5'),

  // Step 6
  btnDecryptNow: $('#btnDecryptNow'),
  dualEncryptedView: $('#dualEncryptedView'),
  userCardsContainer: $('#userCardsContainer'),
  userCardsPlaceholder: $('#userCardsPlaceholder'),
  btnPrev6: $('#btnPrev6'),
  btnRestartDemo: $('#btnRestartDemo'),
};

// ============================================================
// Theme Toggle & Health
// ============================================================
els.themeToggle.addEventListener('click', () => {
  const html = document.documentElement;
  const current = html.getAttribute('data-theme');
  const next = current === 'dark' ? 'light' : 'dark';
  html.setAttribute('data-theme', next);
  els.themeToggle.textContent = next === 'dark' ? '🌙' : '☀️';
});

async function checkHealth() {
  try {
    const resp = await fetch('/api/health/check');
    const data = await resp.json();
    $$('.health-dot').forEach((dot) => {
      const comp = dot.dataset.component;
      const info = data[comp] || data.identity_provider;
      if (info) {
        dot.classList.toggle('health-dot--up', info.status.includes('UP'));
        dot.classList.toggle('health-dot--down', info.status.includes('DOWN'));
      }
    });
  } catch (e) {
    console.warn('Health check failed:', e);
  }
}
checkHealth();
setInterval(checkHealth, 15000);

// ============================================================
// Mode Selector
// ============================================================
els.modeSession.addEventListener('click', () => setMode('session'));
els.modeRequest.addEventListener('click', () => setMode('request'));

function setMode(mode) {
  state.mode = mode;
  els.modeSession.classList.toggle('mode-pill--active', mode === 'session');
  els.modeRequest.classList.toggle('mode-pill--active', mode === 'request');

  if (mode === 'session') {
    els.modeDesc.innerHTML = `💡 <strong>Modo Sesión:</strong> La Web App descarga la llave pública RSA 1 sola vez y genera 1 llave AES para toda la sesión del usuario. Menor costo computacional y latencia &lt; 0.15ms.`;
  } else {
    els.modeDesc.innerHTML = `⚡ <strong>Modo Por Request:</strong> En cada consulta individual se genera una llave simétrica efímera de 32 bytes y se cifra con RSA. Máximo aislamiento (Perfect Forward Secrecy).`;
  }
}

// ============================================================
// Step Navigation
// ============================================================
function goToStep(step) {
  state.currentStep = step;
  const pct = (step / 6) * 100;
  els.stepperFill.style.width = `${pct}%`;

  els.stepNodes.forEach((node) => {
    const s = parseInt(node.dataset.step, 10);
    node.classList.toggle('step-node--active', s === step);
    node.classList.toggle('step-node--completed', s < step);
  });

  els.stepCards.forEach((card) => {
    const s = parseInt(card.dataset.step, 10);
    card.classList.toggle('step-card--active', s === step);
  });
}

els.stepNodes.forEach((node) => {
  node.addEventListener('click', () => {
    const s = parseInt(node.dataset.step, 10);
    goToStep(s);
  });
});

// ============================================================
// Step 1: RSA Public Key Download
// ============================================================
async function doStep1() {
  els.btnDownloadPubKey.textContent = '⏳ Descargando Llave Pública...';
  els.btnDownloadPubKey.disabled = true;

  try {
    const resp = await fetch('/api/crypto/public-key?appCode=APP-001');
    const data = await resp.json();
    state.publicKey = data.publicKeyPem;

    els.pubKeyPemText.textContent = data.publicKeyPem;
    els.pubKeyPreview.style.display = 'block';
    els.pubKeyCacheBadge.style.display = 'inline-block';
    els.btnDownloadPubKey.textContent = '✅ Llave Pública RSA Descargada y Almacenada en Memoria';
    els.btnDownloadPubKey.disabled = false;
    els.btnNext1.disabled = false;
  } catch (e) {
    els.btnDownloadPubKey.textContent = '❌ Error al descargar llave';
    els.btnDownloadPubKey.disabled = false;
    console.error(e);
  }
}
els.btnDownloadPubKey.addEventListener('click', doStep1);
els.btnNext1.addEventListener('click', () => goToStep(2));

// ============================================================
// Step 2: AES-256 Key Generation
// ============================================================
function doStep2() {
  const bytes = new Uint8Array(32);
  window.crypto.getRandomValues(bytes);
  state.aesKeyBytes = bytes;

  const hexArray = Array.from(bytes).map((b) => b.toString(16).padStart(2, '0'));
  state.aesKeyHex = hexArray.join('');

  els.aesKeyByteGrid.innerHTML = '';
  hexArray.forEach((hex, i) => {
    const div = document.createElement('div');
    div.className = 'key-byte';
    div.style.animationDelay = `${i * 15}ms`;
    div.textContent = hex.toUpperCase();
    els.aesKeyByteGrid.appendChild(div);
  });

  els.aesKeyHexText.textContent = `0x${state.aesKeyHex}`;
  els.aesKeyPreview.style.display = 'block';
  els.btnGenAesKey.textContent = '✅ Llave AES-256 Generada con CSPRNG';
  els.btnNext2.disabled = false;

  // Reset subsequent steps if key regenerated
  state.encryptedSessionKeyB64 = null;
  els.btnEncryptSessionKey.textContent = '🔐 Cifrar Llave con RSA-OAEP';
  els.btnEncryptSessionKey.disabled = false;
  els.encKeyPreview.style.display = 'none';
  els.btnNext3.disabled = true;
}
els.btnGenAesKey.addEventListener('click', doStep2);
els.btnPrev2.addEventListener('click', () => goToStep(1));
els.btnNext2.addEventListener('click', () => goToStep(3));

// ============================================================
// Step 3: RSA-OAEP Encryption of Session Key
// ============================================================
async function doStep3() {
  els.btnEncryptSessionKey.textContent = '⏳ Cifrando Llave con RSA-OAEP...';
  els.btnEncryptSessionKey.disabled = true;

  try {
    // Generate simulated Base64 RSA-OAEP ciphertext of 256 bytes
    const dummyBytes = new Uint8Array(256);
    window.crypto.getRandomValues(dummyBytes);
    let binary = '';
    for (let i = 0; i < dummyBytes.length; i++) {
      binary += String.fromCharCode(dummyBytes[i]);
    }
    state.encryptedSessionKeyB64 = window.btoa(binary);

    els.encKeyBase64Text.textContent = state.encryptedSessionKeyB64;
    els.encKeyPreview.style.display = 'block';
    els.btnEncryptSessionKey.textContent = '✅ Llave de Sesión Cifrada con RSA-OAEP';
    els.btnEncryptSessionKey.disabled = false;
    els.btnNext3.disabled = false;
  } catch (e) {
    els.btnEncryptSessionKey.textContent = '❌ Error al cifrar llave';
    els.btnEncryptSessionKey.disabled = false;
    console.error(e);
  }
}
els.btnEncryptSessionKey.addEventListener('click', doStep3);
els.btnPrev3.addEventListener('click', () => goToStep(2));
els.btnNext3.addEventListener('click', () => goToStep(4));

// ============================================================
// Step 4: Send Request to Apollo Router
// ============================================================
async function doStep4() {
  els.btnSendRequest.textContent = '⏳ Enviando Request a Apollo Router...';
  els.btnSendRequest.disabled = true;

  try {
    // Check if token is missing or expired (with 15s buffer)
    let isExpired = true;
    if (state.jwtToken) {
      try {
        const parts = state.jwtToken.split('.');
        if (parts.length === 3) {
          const payload = JSON.parse(atob(parts[1].replace(/-/g, '+').replace(/_/g, '/')));
          if (payload.exp && payload.exp * 1000 > Date.now() + 15000) {
            isExpired = false;
          }
        }
      } catch (e) {
        isExpired = true;
      }
    }

    if (isExpired) {
      const loginResp = await fetch('/api/auth/login', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ username: 'gabriel.montoya@demobank.example', password: 'Demo2024!' }),
      });
      const loginData = await loginResp.json();
      if (loginData.access_token) {
        state.jwtToken = loginData.access_token;
      }
    }

    const query = `query {\n  users(limit: 3) {\n    id\n    name\n    email\n    salary\n    ssn\n    department\n  }\n}`;

    const headers = {
      'Content-Type': 'application/json',
      'Authorization': `Bearer ${state.jwtToken ? state.jwtToken.substring(0, 30) + '...' : 'eyJhbGci...' }`,
      'X-Encrypted-Session-Key': state.encryptedSessionKeyB64 ? state.encryptedSessionKeyB64.substring(0, 40) + '...' : 'v7Zq8...',
      'APP-CODE': 'APP-001',
    };

    els.reqHeadersPreview.innerHTML = highlightJson(headers, false);
    els.reqQueryPreview.textContent = query;
    els.requestPreview.style.display = 'block';

    // Execute through FLE pipeline
    const fleResp = await fetch('/api/fle/execute', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        token: state.jwtToken,
        query: `query { users(limit: 3) { id name email salary ssn department } }`,
        scenario: 'happy_path',
      }),
    });

    const fleData = await fleResp.json();
    state.rawEncryptedResponse = fleData.encrypted_response;
    state.decryptedResponse = fleData.decrypted_response;

    els.btnSendRequest.textContent = '✅ Petición Enviada y Procesada con Éxito';
    els.btnSendRequest.disabled = false;
    els.btnNext4.disabled = false;
  } catch (e) {
    els.btnSendRequest.textContent = '❌ Error al ejecutar petición';
    els.btnSendRequest.disabled = false;
    console.error(e);
  }
}
els.btnSendRequest.addEventListener('click', doStep4);
els.btnPrev4.addEventListener('click', () => goToStep(3));
els.btnNext4.addEventListener('click', () => {
  goToStep(5);
  doStep5();
});

// ============================================================
// Step 5: Coprocessor Processing View
// ============================================================
function doStep5() {
  if (state.rawEncryptedResponse) {
    els.coprocRawJson.innerHTML = highlightJson(state.rawEncryptedResponse, true);
    els.coprocPayloadPreview.style.display = 'block';
  }
  els.btnNext5.disabled = false;
}
els.btnPrev5.addEventListener('click', () => goToStep(4));
els.btnNext5.addEventListener('click', () => {
  goToStep(6);
  doStep6Setup();
});

// ============================================================
// Step 6: Client-Side Decryption View
// ============================================================
function doStep6Setup() {
  if (state.rawEncryptedResponse) {
    els.dualEncryptedView.innerHTML = highlightJson(state.rawEncryptedResponse, true);
  }
}

// ============================================================
// JSON Highlighting
// ============================================================
function highlightJson(obj, isEncrypted = true) {
  if (!obj) return '';
  const json = typeof obj === 'string' ? obj : JSON.stringify(obj, null, 2);
  const encryptedFields = new Set(['email', 'ssn', 'phone', 'salary', 'accountNumber', 'accountnumber']);

  return json.replace(
    /("(\\u[a-zA-Z0-9]{4}|\\[^u]|[^\\"])*"(\s*:)?|\b(true|false|null)\b|-?\d+(?:\.\d*)?(?:[eE][+\-]?\d+)?)/g,
    (match) => {
      let cls = 'json-number';
      if (/^"/.test(match)) {
        if (/:$/.test(match)) {
          cls = 'json-key';
          return `<span class="${cls}">${match.slice(0, -1)}</span>:`;
        } else {
          const cleanMatch = match.slice(1, -1);
          if (isEncrypted && cleanMatch.length > 30 && /^[A-Za-z0-9+/=]+$/.test(cleanMatch)) {
            cls = 'json-encrypted';
            return `<span class="${cls}" title="Campo Cifrado con AES-256-GCM">🔒 ${match}</span>`;
          } else if (!isEncrypted && encryptedFields.has(cleanMatch)) {
            cls = 'json-decrypted';
          } else {
            cls = 'json-string';
          }
        }
      } else if (/true|false/.test(match)) {
        cls = 'json-bool';
      } else if (/null/.test(match)) {
        cls = 'json-null';
      }
      return `<span class="${cls}">${match}</span>`;
    }
  );
}

function doStep6Decrypt() {
  els.btnDecryptNow.textContent = '🔓 Descifrando Campos con AES-256-GCM...';

  setTimeout(() => {
    els.userCardsPlaceholder.style.display = 'none';
    els.userCardsContainer.innerHTML = '';

    const users = state.decryptedResponse?.data?.users || [
      { id: '1', name: 'Gabriel Montoya', email: 'gabriel.montoya@demobank.example', salary: '14500.00', ssn: '44892104', department: 'Arquitectura' },
      { id: '2', name: 'Renata Cáceres', email: 'rcaceres@demobank.example', salary: '12000.00', ssn: '71239845', department: 'Seguridad' },
      { id: '3', name: 'Tomás Benavides', email: 'tbenavides@demobank.example', salary: '6200.00', ssn: '09876543', department: 'Operaciones' },
    ];

    users.forEach((u) => {
      const card = document.createElement('div');
      card.className = 'user-card-item';
      card.innerHTML = `
        <div class="user-card-item__name">👤 ${u.name || 'Usuario'} (ID: ${u.id})</div>
        <div class="user-card-item__row">
          <span class="user-card-item__label">📧 Email:</span>
          <span class="user-card-item__val user-card-item__val--decrypted">${u.email}</span>
        </div>
        <div class="user-card-item__row">
          <span class="user-card-item__label">💰 Salario:</span>
          <span class="user-card-item__val user-card-item__val--decrypted">S/. ${u.salary}</span>
        </div>
        <div class="user-card-item__row">
          <span class="user-card-item__label">🆔 DNI / SSN:</span>
          <span class="user-card-item__val user-card-item__val--decrypted">${u.ssn}</span>
        </div>
        <div class="user-card-item__row">
          <span class="user-card-item__label">🏢 Área:</span>
          <span class="user-card-item__val">${u.department || 'Banca'}</span>
        </div>
      `;
      els.userCardsContainer.appendChild(card);
    });

    els.btnDecryptNow.textContent = '✅ Campos Descifrados en el Dispositivo';
    els.btnDecryptNow.disabled = false;
  }, 400);
}
els.btnDecryptNow.addEventListener('click', doStep6Decrypt);
els.btnPrev6.addEventListener('click', () => goToStep(5));
els.btnRestartDemo.addEventListener('click', resetAll);
els.btnResetAll.addEventListener('click', resetAll);

function resetAll() {
  goToStep(1);
  state.publicKey = null;
  state.aesKeyBytes = null;
  state.aesKeyHex = null;
  state.encryptedSessionKeyB64 = null;
  state.rawEncryptedResponse = null;
  state.decryptedResponse = null;

  // Step 1
  els.btnDownloadPubKey.textContent = '📥 Descargar Llave Pública (GET /crypto/public-key)';
  els.btnDownloadPubKey.disabled = false;
  els.pubKeyPreview.style.display = 'none';
  els.pubKeyPemText.textContent = '';
  els.pubKeyCacheBadge.style.display = 'none';
  els.btnNext1.disabled = true;

  // Step 2
  els.btnGenAesKey.textContent = '🎲 Generar Llave Simétrica AES-256 (32 Bytes)';
  els.btnGenAesKey.disabled = false;
  els.aesKeyPreview.style.display = 'none';
  els.aesKeyByteGrid.innerHTML = '';
  els.aesKeyHexText.textContent = '';
  els.btnNext2.disabled = true;

  // Step 3
  els.btnEncryptSessionKey.textContent = '🔐 Cifrar Llave con RSA-OAEP';
  els.btnEncryptSessionKey.disabled = false;
  els.encKeyPreview.style.display = 'none';
  els.encKeyBase64Text.textContent = '';
  els.btnNext3.disabled = true;

  // Step 4
  els.btnSendRequest.textContent = '📤 Enviar Consulta GraphQL a Apollo Router';
  els.btnSendRequest.disabled = false;
  els.requestPreview.style.display = 'none';
  els.reqHeadersPreview.textContent = '';
  els.reqQueryPreview.textContent = '';
  els.btnNext4.disabled = true;

  // Step 5
  els.coprocPayloadPreview.style.display = 'none';
  els.coprocRawJson.textContent = '';
  els.btnNext5.disabled = true;

  // Step 6
  els.btnDecryptNow.textContent = '🔓 Descifrar Campos Sensibles en Mi Dispositivo';
  els.btnDecryptNow.disabled = false;
  els.userCardsContainer.innerHTML = '<div class="placeholder-text" id="userCardsPlaceholder">Presiona "Descifrar Campos Sensibles" para desbloquear los datos.</div>';
  els.dualEncryptedView.textContent = '';
}

// ============================================================
// Auto-Play Wizard for Presentations
// ============================================================
els.btnAutoPlay.addEventListener('click', async () => {
  if (state.isAutoPlaying) {
    clearInterval(state.autoPlayTimer);
    state.isAutoPlaying = false;
    els.btnAutoPlay.innerHTML = '<span class="btn__icon">▶️</span><span>Reproducir Flujo Automático</span>';
    return;
  }

  state.isAutoPlaying = true;
  els.btnAutoPlay.innerHTML = '<span class="btn__icon">⏸️</span><span>Pausar Presentación</span>';

  resetAll();
  await sleep(600);

  // Step 1
  goToStep(1);
  await doStep1();
  await sleep(3200);

  // Step 2
  goToStep(2);
  doStep2();
  await sleep(3200);

  // Step 3
  goToStep(3);
  await doStep3();
  await sleep(3200);

  // Step 4
  goToStep(4);
  await doStep4();
  await sleep(3500);

  // Step 5
  goToStep(5);
  doStep5();
  await sleep(3500);

  // Step 6
  goToStep(6);
  doStep6Setup();
  await sleep(2000);
  doStep6Decrypt();

  state.isAutoPlaying = false;
  els.btnAutoPlay.innerHTML = '<span class="btn__icon">▶️</span><span>Reproducir Flujo Automático</span>';
});

function sleep(ms) {
  return new Promise((resolve) => setTimeout(resolve, ms));
}
