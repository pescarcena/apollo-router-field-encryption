/**
 * Demo Bank FLE Demo — Interactive Controller
 * Handles: Authentication, Scenario Execution, UI Updates, Flow Animation
 */

// ============================================================
// State
// ============================================================
const state = {
  token: null,
  selectedScenario: 'happy_path',
  isExecuting: false,
};

// ============================================================
// DOM Elements
// ============================================================
const $ = (sel) => document.querySelector(sel);
const $$ = (sel) => document.querySelectorAll(sel);

const els = {
  btnLogin: $('#btnLogin'),
  btnExecute: $('#btnExecute'),
  userSelect: $('#userSelect'),
  passwordInput: $('#passwordInput'),
  tokenInfo: $('#tokenInfo'),
  tokenBadge: $('#tokenBadge'),
  tokenClaims: $('#tokenClaims'),
  limitInput: $('#limitInput'),
  offsetInput: $('#offsetInput'),
  timeline: $('#timeline'),
  timelineSteps: $('#timelineSteps'),
  comparison: $('#comparison'),
  encryptedJson: $('#encryptedJson'),
  decryptedJson: $('#decryptedJson'),
  cryptoDetails: $('#cryptoDetails'),
  reqHeadersJson: $('#reqHeadersJson'),
  reqQueryBody: $('#reqQueryBody'),
  reqCurlCmd: $('#reqCurlCmd'),
  reqEndpointVal: $('#reqEndpointVal'),
  btnCopyHeaders: $('#btnCopyHeaders'),
  btnCopyQuery: $('#btnCopyQuery'),
  btnCopyCurl: $('#btnCopyCurl'),
  btnCopyCurlTop: $('#btnCopyCurlTop'),
  timingBar: $('#timingBar'),
  timingItems: $('#timingItems'),
  themeToggle: $('#themeToggle'),
};

// ============================================================
// Theme Toggle
// ============================================================
els.themeToggle.addEventListener('click', () => {
  const html = document.documentElement;
  const current = html.getAttribute('data-theme');
  const next = current === 'dark' ? 'light' : 'dark';
  html.setAttribute('data-theme', next);
  els.themeToggle.textContent = next === 'dark' ? '🌙' : '☀️';
});

// ============================================================
// Health Check
// ============================================================
async function checkHealth() {
  try {
    const resp = await fetch('/api/health/check');
    const data = await resp.json();
    $$('.health-dot').forEach(dot => {
      const component = dot.dataset.component;
      const info = data[component] || data.identity_provider;
      if (info) {
        dot.classList.toggle('health-dot--up', info.status.includes('UP'));
        dot.classList.toggle('health-dot--down', info.status.includes('DOWN'));
        dot.title = `${component}: ${info.status}${info.latency_ms ? ` (${info.latency_ms}ms)` : ''}`;
      }
    });
  } catch (e) {
    console.warn('Health check failed:', e);
  }
}

checkHealth();
setInterval(checkHealth, 15000);

// ============================================================
// Authentication
// ============================================================
els.btnLogin.addEventListener('click', async () => {
  els.btnLogin.textContent = '⏳ Autenticando...';
  els.btnLogin.disabled = true;

  try {
    const resp = await fetch('/api/auth/login', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        username: els.userSelect.value,
        password: els.passwordInput.value,
      }),
    });

    const data = await resp.json();

    if (data.access_token) {
      state.token = data.access_token;
      els.tokenInfo.style.display = 'block';
      els.tokenBadge.textContent = `✅ Token (${data.provider}) — ${data.elapsed_ms}ms`;
      els.tokenBadge.className = 'badge badge--success';
      els.tokenClaims.textContent = JSON.stringify(data.decoded, null, 2);
      els.btnExecute.disabled = false;
    } else {
      els.tokenInfo.style.display = 'block';
      els.tokenBadge.textContent = `❌ ${data.error}`;
      els.tokenBadge.className = 'badge badge--error';
    }
  } catch (e) {
    els.tokenInfo.style.display = 'block';
    els.tokenBadge.textContent = `❌ Error: ${e.message}`;
    els.tokenBadge.className = 'badge badge--error';
  }

  els.btnLogin.textContent = '🔑 Obtener Token JWT';
  els.btnLogin.disabled = false;
});

// ============================================================
// Scenario Selection
// ============================================================
$$('.scenario-btn').forEach(btn => {
  btn.addEventListener('click', () => {
    $$('.scenario-btn').forEach(b => b.classList.remove('scenario-btn--active'));
    btn.classList.add('scenario-btn--active');
    state.selectedScenario = btn.dataset.scenario;
  });
});

// ============================================================
// Flow Animation
// ============================================================
function resetFlowDiagram() {
  $$('.flow-node').forEach(n => {
    n.classList.remove('flow-node--active', 'flow-node--error');
  });
  $$('.flow-arrow').forEach(a => {
    a.classList.remove('flow-arrow--active');
  });
}

function animateNode(nodeId, isError = false) {
  const node = $(`#${nodeId}`);
  if (node) {
    node.classList.add(isError ? 'flow-node--error' : 'flow-node--active');
  }
}

function animateArrow(arrowId) {
  const arrow = $(`#${arrowId}`);
  if (arrow) arrow.classList.add('flow-arrow--active');
}

async function animateFlow(steps, hasError) {
  resetFlowDiagram();

  const sequence = [
    { node: 'nodeClient', arrow: 'arrow1', delay: 200 },
    { node: 'nodeIdP', arrow: 'arrow2', delay: 300 },
    { node: 'nodeRouter', arrow: 'arrow3', delay: 300 },
    { node: 'nodeCoprocessor', arrow: 'arrow4', delay: 400 },
    { node: 'nodeVault', arrow: 'arrow5', delay: 300 },
    { node: 'nodeDB', arrow: null, delay: 200 },
  ];

  for (let i = 0; i < sequence.length; i++) {
    const s = sequence[i];
    const isLast = i === sequence.length - 1;
    const nodeError = hasError && i >= 3; // Error appears at coprocessor stage

    animateNode(s.node, nodeError);
    if (s.arrow) animateArrow(s.arrow);

    await sleep(s.delay);

    if (nodeError && i === 3) break; // Stop animation at error point
  }
}

// ============================================================
// Execute Flow
// ============================================================
els.btnExecute.addEventListener('click', async () => {
  if (state.isExecuting || !state.token) return;
  state.isExecuting = true;

  els.btnExecute.classList.add('loading');
  els.btnExecute.querySelector('span:last-child').textContent = 'Ejecutando...';

  // Reset UI
  els.timelineSteps.innerHTML = '';
  els.timeline.style.display = 'block';
  els.comparison.style.display = 'none';
  els.timingBar.style.display = 'none';
  resetFlowDiagram();

  try {
    const resp = await fetch('/api/fle/execute', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        token: state.token,
        scenario: state.selectedScenario,
        limit: parseInt(els.limitInput.value) || 10,
        offset: parseInt(els.offsetInput.value) || 0,
      }),
    });

    const result = await resp.json();
    const hasError = result.error || (result.encrypted_response?.errors?.length > 0);

    // Animate flow diagram
    animateFlow(result.steps, hasError);

    // Render timeline steps
    for (let i = 0; i < result.steps.length; i++) {
      await sleep(150);
      const step = result.steps[i];
      const stepEl = document.createElement('div');
      stepEl.className = 'timeline__step';
      stepEl.innerHTML = `
        <span>${step.status}</span>
        <span class="timeline__step-name">${step.step}</span>
        <span class="timeline__step-detail">${step.detail || ''}</span>
      `;
      els.timelineSteps.appendChild(stepEl);
    }

    // Render comparison view
    els.comparison.style.display = 'block';
    showTab('encrypted');

    // Outgoing Request Details
    if (result.outgoing_request) {
      if (els.reqEndpointVal) els.reqEndpointVal.textContent = result.outgoing_request.url;
      if (els.reqHeadersJson) els.reqHeadersJson.innerHTML = highlightJson(result.outgoing_request.headers, false);
      if (els.reqQueryBody) els.reqQueryBody.textContent = result.outgoing_request.query;
      if (els.reqCurlCmd) els.reqCurlCmd.textContent = result.outgoing_request.curl;
    }

    // Encrypted response
    if (result.encrypted_response) {
      els.encryptedJson.innerHTML = highlightJson(result.encrypted_response, true);
    } else if (result.error) {
      els.encryptedJson.innerHTML = `<span class="json-encrypted">ERROR: ${escapeHtml(result.error)}</span>`;
    }

    // Decrypted response
    if (result.decrypted_response) {
      els.decryptedJson.innerHTML = highlightJson(result.decrypted_response, false);
    } else {
      els.decryptedJson.innerHTML = '<span class="json-encrypted">No se pudo descifrar (ver paso con error arriba)</span>';
    }

    // Crypto details
    renderCryptoDetails(result);

    // Timing bar
    if (result.timings && Object.keys(result.timings).length > 0) {
      els.timingBar.style.display = 'block';
      els.timingItems.innerHTML = '';
      const labels = {
        key_gen_ms: 'AES Key Gen',
        rsa_encrypt_ms: 'RSA Encrypt',
        router_total_ms: 'Router Total',
        client_decrypt_ms: 'Client Decrypt',
      };
      for (const [key, val] of Object.entries(result.timings)) {
        const item = document.createElement('div');
        item.className = 'timing-item';
        item.innerHTML = `
          <div class="timing-item__value">${val}ms</div>
          <div class="timing-item__label">${labels[key] || key}</div>
        `;
        els.timingItems.appendChild(item);
      }
    }

  } catch (e) {
    const errStep = document.createElement('div');
    errStep.className = 'timeline__step';
    errStep.innerHTML = `<span>❌</span><span class="timeline__step-name">Error</span><span class="timeline__step-detail">${e.message}</span>`;
    els.timelineSteps.appendChild(errStep);
  }

  state.isExecuting = false;
  els.btnExecute.classList.remove('loading');
  els.btnExecute.querySelector('span:last-child').textContent = 'Ejecutar Flujo Zero-Trust';
});

// ============================================================
// Comparison Tabs
// ============================================================
$$('.comparison__tab').forEach(tab => {
  tab.addEventListener('click', () => showTab(tab.dataset.tab));
});

function showTab(tabName) {
  $$('.comparison__tab').forEach(t => t.classList.toggle('comparison__tab--active', t.dataset.tab === tabName));
  const paneReq = $('#paneRequest');
  const paneEnc = $('#paneEncrypted');
  const paneDec = $('#paneDecrypted');
  const paneCry = $('#paneCrypto');
  if (paneReq) paneReq.style.display = tabName === 'request' ? 'block' : 'none';
  if (paneEnc) paneEnc.style.display = tabName === 'encrypted' ? 'block' : 'none';
  if (paneDec) paneDec.style.display = tabName === 'decrypted' ? 'block' : 'none';
  if (paneCry) paneCry.style.display = tabName === 'crypto' ? 'block' : 'none';
}

// ============================================================
// Clipboard Copy Helpers
// ============================================================
function copyToClipboard(text, btn) {
  if (!text) return;
  navigator.clipboard.writeText(text).then(() => {
    const orig = btn.textContent;
    btn.textContent = '✅ Copiado';
    setTimeout(() => { btn.textContent = orig; }, 2000);
  }).catch(() => {
    const textarea = document.createElement('textarea');
    textarea.value = text;
    document.body.appendChild(textarea);
    textarea.select();
    document.execCommand('copy');
    document.body.removeChild(textarea);
    const orig = btn.textContent;
    btn.textContent = '✅ Copiado';
    setTimeout(() => { btn.textContent = orig; }, 2000);
  });
}

if (els.btnCopyHeaders) {
  els.btnCopyHeaders.addEventListener('click', () => {
    copyToClipboard(els.reqHeadersJson ? els.reqHeadersJson.innerText : '', els.btnCopyHeaders);
  });
}

if (els.btnCopyQuery) {
  els.btnCopyQuery.addEventListener('click', () => {
    copyToClipboard(els.reqQueryBody ? els.reqQueryBody.innerText : '', els.btnCopyQuery);
  });
}

if (els.btnCopyCurl) {
  els.btnCopyCurl.addEventListener('click', () => {
    copyToClipboard(els.reqCurlCmd ? els.reqCurlCmd.innerText : '', els.btnCopyCurl);
  });
}

if (els.btnCopyCurlTop) {
  els.btnCopyCurlTop.addEventListener('click', () => {
    copyToClipboard(els.reqCurlCmd ? els.reqCurlCmd.innerText : '', els.btnCopyCurlTop);
  });
}

// ============================================================
// JSON Highlighting
// ============================================================
function highlightJson(obj, isEncrypted) {
  const json = JSON.stringify(obj, null, 2);
  const encrypted_fields = new Set(['email', 'ssn', 'phone', 'salary', 'accountNumber']);

  return json.replace(
    /("(\\u[a-zA-Z0-9]{4}|\\[^u]|[^\\"])*"(\s*:)?|\b(true|false|null)\b|-?\d+(?:\.\d*)?(?:[eE][+\-]?\d+)?)/g,
    (match) => {
      let cls = 'json-number';
      if (/^"/.test(match)) {
        if (/:$/.test(match)) {
          cls = 'json-key';
        } else {
          // Check if this is an encrypted field value (long base64-like string)
          const cleanMatch = match.slice(1, -1);
          if (isEncrypted && cleanMatch.length > 40 && /^[A-Za-z0-9+/=]+$/.test(cleanMatch)) {
            cls = 'json-encrypted';
          } else if (!isEncrypted && encrypted_fields.has(cleanMatch)) {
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

// ============================================================
// Crypto Details Panel
// ============================================================
function renderCryptoDetails(result) {
  const items = [];

  if (result.aes_key_hex) {
    items.push({ label: 'AES-256 Session Key (hex)', value: result.aes_key_hex });
  }
  if (result.http_status) {
    items.push({ label: 'HTTP Status', value: result.http_status });
  }
  if (result.encrypted_response?.errors) {
    items.push({ label: 'GraphQL Errors', value: JSON.stringify(result.encrypted_response.errors, null, 2) });
  }
  if (result.timings) {
    items.push({ label: 'Execution Timings', value: JSON.stringify(result.timings, null, 2) });
  }

  els.cryptoDetails.innerHTML = items.map(item => `
    <div class="crypto-item">
      <div class="crypto-item__label">${item.label}</div>
      <div class="crypto-item__value">${escapeHtml(String(item.value))}</div>
    </div>
  `).join('');
}

// ============================================================
// Utilities
// ============================================================
function sleep(ms) {
  return new Promise(resolve => setTimeout(resolve, ms));
}

function escapeHtml(str) {
  const div = document.createElement('div');
  div.textContent = str;
  return div.innerHTML;
}
