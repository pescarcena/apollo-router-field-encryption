/**
 * Demo Bank FLE Client — Native Web Crypto API Implementation
 * Zero-Trust in-browser Field-Level Encryption & Decryption
 */

// Helper: Convert PEM string to ArrayBuffer (SPKI)
function pemToArrayBuffer(pem: string): ArrayBuffer {
  const b64 = pem
    .replace(/-----BEGIN [A-Z ]+-----/g, '')
    .replace(/-----END [A-Z ]+-----/g, '')
    .replace(/\s+/g, '');
  const byteStr = window.atob(b64);
  const bytes = new Uint8Array(byteStr.length);
  for (let i = 0; i < byteStr.length; i++) {
    bytes[i] = byteStr.charCodeAt(i);
  }
  return bytes.buffer;
}

// Helper: ArrayBuffer / Uint8Array to Base64
function bufferToBase64(buffer: ArrayBuffer | Uint8Array): string {
  const bytes = buffer instanceof Uint8Array ? buffer : new Uint8Array(buffer);
  let binary = '';
  for (let i = 0; i < bytes.byteLength; i++) {
    binary += String.fromCharCode(bytes[i]);
  }
  return window.btoa(binary);
}

// Helper: Base64 to Uint8Array
function base64ToBytes(base64: string): Uint8Array {
  const binary = window.atob(base64.trim());
  const bytes = new Uint8Array(binary.length);
  for (let i = 0; i < binary.length; i++) {
    bytes[i] = binary.charCodeAt(i);
  }
  return bytes;
}

export interface FLESession {
  aesKey: CryptoKey;
  aesKeyHex: string;
  encryptedSessionKeyB64: string;
  appCode: string;
}

export interface NetworkLogEntry {
  id: string;
  timestamp: string;
  operationName: string;
  url: string;
  requestHeaders: Record<string, string>;
  rawEncryptedResponse: any;
  decryptedResponse: any;
  latencyMs: number;
}

// List of sensitive fields that the Coprocessor encrypts
const SENSITIVE_FIELDS = new Set([
  'email',
  'ssn',
  'phone',
  'salary',
  'accountnumber',
  'account_number',
  'accountNumber',
  'balance',
]);

export class FLEClient {
  private rsaPublicKey: CryptoKey | null = null;
  private session: FLESession | null = null;
  private networkLogs: NetworkLogEntry[] = [];
  private logListeners: ((logs: NetworkLogEntry[]) => void)[] = [];

  /**
   * Initializes the FLE engine by fetching the RSA public key and generating the ephemeral AES-256 session key
   */
  public async initializeSession(appCode: string = 'APP-001'): Promise<FLESession> {
    // 1. Fetch RSA Public Key from Gateway/Coprocessor
    const resp = await fetch(`/api/crypto/public-key?appCode=${encodeURIComponent(appCode)}`);
    if (!resp.ok) {
      throw new Error(`Failed to fetch public key for ${appCode}: HTTP ${resp.status}`);
    }
    const data = await resp.json();
    const spkiBuffer = pemToArrayBuffer(data.publicKeyPem);

    // 2. Import RSA-OAEP Public Key
    this.rsaPublicKey = await window.crypto.subtle.importKey(
      'spki',
      spkiBuffer,
      {
        name: 'RSA-OAEP',
        hash: 'SHA-256',
      },
      false,
      ['encrypt']
    );

    // 3. Generate Ephemeral AES-256-GCM Session Key in Browser Memory
    const aesKey = await window.crypto.subtle.generateKey(
      {
        name: 'AES-GCM',
        length: 256,
      },
      true, // extractable only to wrap with RSA
      ['encrypt', 'decrypt']
    );

    // 4. Export Raw AES Key and Convert to Hex (for telemetry)
    const rawKeyBuffer = await window.crypto.subtle.exportKey('raw', aesKey);
    const rawBytes = new Uint8Array(rawKeyBuffer);
    const aesKeyHex = Array.from(rawBytes)
      .map((b) => b.toString(16).padStart(2, '0'))
      .join('');

    // 5. Encrypt (Wrap) the AES Key using RSA-OAEP with SHA-256
    const encryptedKeyBuffer = await window.crypto.subtle.encrypt(
      {
        name: 'RSA-OAEP',
      },
      this.rsaPublicKey,
      rawKeyBuffer
    );
    const encryptedSessionKeyB64 = bufferToBase64(encryptedKeyBuffer);

    this.session = {
      aesKey,
      aesKeyHex,
      encryptedSessionKeyB64,
      appCode,
    };

    return this.session;
  }

  public getSession(): FLESession | null {
    return this.session;
  }

  /**
   * Decrypts a single AES-256-GCM Base64 string produced by Go Coprocessor
   * Format: Nonce (12 bytes) + Ciphertext + Tag (16 bytes)
   */
  public async decryptField(ciphertextB64: string): Promise<string> {
    if (!this.session) {
      return ciphertextB64;
    }

    try {
      const fullBytes = base64ToBytes(ciphertextB64);
      if (fullBytes.length <= 28) {
        // Less than nonce (12) + tag (16)
        return ciphertextB64;
      }

      const nonce = fullBytes.slice(0, 12);
      const data = fullBytes.slice(12);

      const decryptedBuffer = await window.crypto.subtle.decrypt(
        {
          name: 'AES-GCM',
          iv: nonce,
        },
        this.session.aesKey,
        data
      );

      return new TextDecoder().decode(decryptedBuffer);
    } catch (e) {
      console.warn('Failed to decrypt field (may be plaintext):', e);
      return ciphertextB64;
    }
  }

  /**
   * Recursively decrypts any encrypted fields in a GraphQL response tree
   */
  public async decryptResponseTree(node: any): Promise<any> {
    if (node === null || node === undefined) {
      return node;
    }

    if (Array.isArray(node)) {
      return Promise.all(node.map((item) => this.decryptResponseTree(item)));
    }

    if (typeof node === 'object') {
      const result: Record<string, any> = {};
      for (const [key, val] of Object.entries(node)) {
        if (typeof val === 'string' && (SENSITIVE_FIELDS.has(key) || SENSITIVE_FIELDS.has(key.toLowerCase()))) {
          // Attempt decryption if looks like base64 ciphertext
          if (val.length > 30 && /^[A-Za-z0-9+/=]+$/.test(val)) {
            result[key] = await this.decryptField(val);
          } else {
            result[key] = val;
          }
        } else if (typeof val === 'object' && val !== null) {
          result[key] = await this.decryptResponseTree(val);
        } else {
          result[key] = val;
        }
      }
      return result;
    }

    return node;
  }

  /**
   * Executes a GraphQL query through the FLE secure pipeline
   */
  public async executeGraphQL<T = any>(
    query: string,
    jwtToken: string,
    variables?: Record<string, any>,
    operationName?: string
  ): Promise<{ data: T; rawEncrypted: any; latencyMs: number }> {
    if (!this.session) {
      await this.initializeSession();
    }

    const headers: Record<string, string> = {
      'Content-Type': 'application/json',
      Authorization: `Bearer ${jwtToken}`,
      'X-Encrypted-Session-Key': this.session!.encryptedSessionKeyB64,
      'APP-CODE': this.session!.appCode,
      'X-Demo-Channel': 'WEB-BANKING',
    };

    const startTime = performance.now();
    const resp = await fetch('/api/graphql', {
      method: 'POST',
      headers,
      body: JSON.stringify({
        query,
        variables,
        operationName,
      }),
    });

    const latencyMs = Math.round(performance.now() - startTime);

    if (!resp.ok) {
      throw new Error(`GraphQL request failed: HTTP ${resp.status} ${resp.statusText}`);
    }

    const rawEncrypted = await resp.json();

    // Deep clone to preserve the exact raw network payload before client decryption
    const rawCloned = JSON.parse(JSON.stringify(rawEncrypted));

    // Decrypt the payload in browser RAM
    let decryptedData = null;
    if (rawEncrypted.data) {
      decryptedData = await this.decryptResponseTree(rawEncrypted.data);
    }

    // Record network inspection entry
    const opMatch = query.match(/(?:query|mutation)\s+([A-Za-z0-9_]+)/);
    const opName = operationName || (opMatch ? opMatch[1] : 'GraphQLQuery');

    const logEntry: NetworkLogEntry = {
      id: Math.random().toString(36).substring(2, 9),
      timestamp: new Date().toLocaleTimeString(),
      operationName: opName,
      url: '/api/graphql (Apollo Router)',
      requestHeaders: { ...headers },
      rawEncryptedResponse: rawCloned,
      decryptedResponse: { data: decryptedData, errors: rawEncrypted.errors },
      latencyMs,
    };

    this.addNetworkLog(logEntry);

    return {
      data: decryptedData as T,
      rawEncrypted: rawCloned,
      latencyMs,
    };
  }

  public getNetworkLogs(): NetworkLogEntry[] {
    return this.networkLogs;
  }

  public onNetworkLogsChange(listener: (logs: NetworkLogEntry[]) => void): () => void {
    this.logListeners.push(listener);
    return () => {
      this.logListeners = this.logListeners.filter((l) => l !== listener);
    };
  }

  private addNetworkLog(entry: NetworkLogEntry) {
    this.networkLogs = [entry, ...this.networkLogs].slice(0, 30);
    this.logListeners.forEach((fn) => fn(this.networkLogs));
  }
}

// Global Singleton FLE Client instance
export const fleClient = new FLEClient();
