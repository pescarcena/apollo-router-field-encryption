# Apollo Router + Field-Level Encryption (FLE) Go Coprocessor

Solución completa de enrutamiento GraphQL con **Apollo Router**, coprocesador en Go para **Field-Level Encryption (FLE)** desplegado como sidecar container en Kubernetes (**Kind**), base de datos **PostgreSQL** con datos sembrados, autenticación OIDC/JWKS (**Keycloak** y **Mock-Auth**), **Redis** para cache encriptado, soporte multi-proveedor de claves (**HashiCorp Vault**, **Azure KeyVault**, **MinIO**), observabilidad con **Prometheus + Grafana** y pruebas de carga con **k6**.

---

## 🏗 Arquitectura

```mermaid
flowchart TD
    subgraph K8S ["☸️ Kubernetes Cluster (Kind)"]
        subgraph NS_APOLLO ["Namespace: apollo-system"]
            subgraph POD_ROUTER ["Pod: Apollo Router"]
                AR["🌐 Apollo Router<br/>(Port 4000 / NodePort 30080)"]
                CP["🛡️ FLE Coprocessor Sidecar<br/>(Port 8081 / Metrics 9091)"]
                AR <-->|Loopback localhost:8081| CP
            end

            subgraph POD_BACKEND ["Servicios de Datos y Negocio"]
                SG["⚙️ Subgraph GraphQL<br/>(Port 4001)"]
                PG[("🗄️ PostgreSQL 16<br/>(demo_banking :5432 / :30432)")]
                RD[("⚡ Redis 7.x Cache Cifrado<br/>(Port 6379)")]
                SG <-->|SQL| PG
            end

            subgraph POD_AUTH ["Identidad & Autenticación"]
                KC["🔐 Keycloak OIDC (Port 30180)"]
                MA["🔑 Mock-Auth JWKS (Port 8080)"]
            end
        end

        subgraph NS_VAULT ["Namespace: vault"]
            HV["🏛️ HashiCorp Vault<br/>(Port 8200)"]
        end

        subgraph NS_MONITORING ["Namespace: monitoring"]
            PM["📊 Prometheus (:9090)"]
            GF["📈 Grafana (:3000)"]
            PM -->|Dashboards| GF
        end
    end

    CLIENT["📱 Cliente / k6 / Demos"] -->|1. GraphQL Query + Headers| AR
    AR -->|2. Forward Query| SG
    SG -->|3. Plaintext Data| AR
    AR -->|4. RouterResponse Hook| CP
    CP -->|Valida JWT / JWKS| MA
    CP -->|Fetch Clave Privada RSA| HV
    CP -->|Cache de Llaves / Datos| RD
    CP -->|5. Payload Cifrado AES-GCM| AR
    AR -->|6. Respuesta Cifrada| CLIENT

    PM -.->|scrape| AR
    PM -.->|scrape| CP
```

---

## 🔄 Diagrama de Secuencia: Flujo End-to-End de Cifrado (FLE)

El siguiente diagrama detalla la interacción paso a paso desde la obtención de credenciales y llaves hasta el descifrado final en el cliente:

```mermaid
sequenceDiagram
    autonumber
    actor C as 📱 Cliente
    participant IDP as 🔐 Keycloak / Auth
    participant AR as 🌐 Apollo Router
    participant SG as ⚙️ Subgraph
    participant PG as 🗄️ PostgreSQL
    participant CP as 🛡️ FLE Coprocessor
    participant RD as ⚡ Redis Cache
    participant V as 🏛️ HashiCorp Vault

    %% 1. Autenticación y Llave Pública
    Note over C,IDP: 1. Autenticación & Llave Pública
    C->>IDP: Login (Usuario / Password)
    IDP-->>C: Retorna Token JWT firmado
    C->>CP: GET /crypto/public-key?appCode=APP-001
    CP-->>C: Retorna Llave Pública RSA (2048-bit PEM)

    %% 2. Generación de Llave de Sesión
    Note over C: 2. Cifrado de Llave de Sesión
    C->>C: Genera Llave Simétrica AES-256 (32 bytes)
    C->>C: Cifra Llave AES con RSA Pública (RSA-OAEP SHA-256)

    %% 3. Consulta GraphQL
    Note over C,PG: 3. Ejecución GraphQL & Subgraph
    C->>AR: POST /graphql (Headers: Authorization, X-Encrypted-Session-Key, APP-CODE)
    AR->>SG: Reenvía Query + Propaga Headers
    SG->>PG: SQL: SELECT * FROM users WHERE id = 1
    PG-->>SG: Filas con datos en texto plano
    SG-->>AR: Retorna JSON con campos en claro

    %% 4. Intercepción y Cifrado Loopback
    Note over AR,V: 4. Cifrado FLE en Coprocesador (Zero-Trust Loopback)
    AR->>CP: POST / (RouterResponse Hook con JSON + Headers)
    CP->>IDP: Valida firma de Token JWT vía JWKS
    
    alt Clave de Sesión en Cache Redis
        CP->>RD: GET session_key:<hash>
        RD-->>CP: Llave AES descifrada en memoria
    else Miss de Cache
        CP->>V: Obtiene Llave Privada RSA
        V-->>CP: Retorna Llave Privada RSA
        CP->>CP: Descifra Llave AES del Cliente con RSA-OAEP
        CP->>RD: SETEX session_key:<hash> (TTL 5 min - Cifrado At-Rest)
    end

    CP->>CP: Cifra campos @encrypted con AES-256-GCM ("jsalinas@demobank.example" → "7aF8...qX9==")
    CP-->>AR: Retorna JSON con campos sensibles cifrados

    %% 5. Entrega y Descifrado
    Note over C,AR: 5. Entrega Segura y Descifrado en Cliente
    AR-->>C: Respuesta GraphQL con payload cifrado
    C->>C: Descifra campos locales con su Llave AES-256
    Note over C: Muestra datos en claro en la App/Web
```

---

## 🔌 Comunicación Gateway-Coprocesador (TCP Loopback en Kubernetes)

La comunicación entre el **Apollo Router** y el **Coprocesador en Go** se realiza a través de **HTTP/1.1 sobre TCP en la interfaz loopback local (`http://127.0.0.1:8081`)**, siguiendo el estándar oficial de Apollo GraphQL para arquitecturas de microservicios y sidecars en Kubernetes.

### 📚 Referencias a la Documentación Oficial de Apollo GraphQL y Guía Técnica

1. **[Apollo Router: External Coprocessors Overview & Configuration](https://www.apollographql.com/docs/router/customizations/coprocessors/)**
   * Especificación canónica del protocolo de coprocesamiento. Apollo Router invoca coprocesadores externos mediante **peticiones HTTP POST con payloads JSON estructurados**.
2. **[Apollo Router: Deploying Coprocessors in Kubernetes Sidecars](https://www.apollographql.com/docs/graphos/routing/custom-logic/coprocessors/overview#deploying-a-coprocessor)**
   * Patrón de despliegue oficial: Apollo Router y el Coprocesador se despliegan como **contenedores sidecar dentro del mismo Pod**, comunicándose a través de `http://localhost:<port>` o `http://127.0.0.1:<port>`.
3. **[Apollo Router: Rhai Scripting Capabilities & Boundaries](https://www.apollographql.com/docs/router/custom-logic/rhai-scripting/)**
   * Rhai opera en un sandbox seguro para manipulaciones livianas en memoria; para operaciones criptográficas y llamadas de integración, la recomendación oficial de Apollo es desacoplar la lógica en un **Coprocesador Externo vía HTTP**.
4. **[Apollo Router Coprocessor JSON Schema & Specification (GitHub)](https://github.com/apollographql/router/blob/main/docs/coprocessor.md)**
   * Esquema JSON oficial de las etapas del ciclo de vida (`RouterRequest`, `RouterResponse`, `ExecutionRequest`, `ExecutionResponse`).
5. **[Guía Explicativa Detallada del Flujo FLE (docs/FLE_FLOW_EXPLAINER.md)](docs/FLE_FLOW_EXPLAINER.md)**
   * Documento técnico y de arquitectura para presentaciones, explicando decisiones Zero-Trust, manejo de llaves y comparativas de transporte.

### 🏗️ Justificación Arquitectónica: ¿Por qué TCP Loopback y no Sockets UNIX?

Basado en el análisis de arquitectura detallado en [`docs/FLE_FLOW_EXPLAINER.md`](docs/FLE_FLOW_EXPLAINER.md#L271-L277):

1. **Estándar Oficial del Motor de Apollo Router**: El cliente HTTP nativo en Rust de Apollo Router (*Hyper/Reqwest*) y la especificación de configuración `coprocessor.url` están diseñados exclusivamente para resolver endpoints HTTP/HTTPS estándar (`http://127.0.0.1:8081`).
2. **Aislamiento y Seguridad en Kubernetes (Zero-Trust)**: Al residir dentro del **mismo Pod**, ambos contenedores comparten el mismo *Network Namespace* de Linux. El tráfico viaja estrictamente por la interfaz local `127.0.0.1` (`lo`), sin salir a la red física o virtual del clúster ni exponer puertos fuera del Pod.
3. **Rendimiento por Memoria Compartida en el Kernel de Linux**: En Linux, el tráfico TCP sobre `127.0.0.1` evita los drivers y colas de tarjetas físicas de red. El kernel enruta los paquetes directamente a través de buffers de memoria RAM con conexiones persistentes (*HTTP Keep-Alive*), logrando una latencia de **sub-milisegundo ($\approx 0.05\text{ ms}$ / 50 microsegundos)**, equivalente al rendimiento de un socket Unix sin la fragilidad de gestionar volúmenes compartidos `emptyDir` o permisos de archivos `.sock` en contenedores *non-root* (`runAsUser: 10001`).

---

## 📦 Configuración del Deployment de Kubernetes (Sidecar Coprocessor)

Para habilitar el coprocesador FLE en Kubernetes, se agrega el contenedor sidecar dentro de la sección `spec.template.spec.containers` del `Deployment` de Apollo Router.

### 1. Manifiesto del Pod (Deployment YAML)

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: apollo-router
  namespace: apollo-system
spec:
  replicas: 3
  selector:
    matchLabels:
      app: apollo-router
  template:
    metadata:
      labels:
        app: apollo-router
    spec:
      securityContext:
        runAsNonRoot: true
        runAsUser: 10001
        runAsGroup: 10001
        fsGroup: 10001
      containers:
        # ============================================================
        # 1. Contenedor Principal: Apollo Router
        # ============================================================
        - name: router
          image: ghcr.io/apollographql/router:v2.16.0
          args:
            - "--config"
            - "/dist/config/router.yaml"
            - "--supergraph"
            - "/dist/config/supergraph.graphql"
          ports:
            - name: http
              containerPort: 4000
              protocol: TCP
            - name: router-metrics
              containerPort: 9090
              protocol: TCP
          env:
            - name: APOLLO_ROUTER_LOG
              value: "info"
          readinessProbe:
            httpGet:
              path: /health
              port: 8088
            initialDelaySeconds: 2
            periodSeconds: 5
          resources:
            limits:
              cpu: 500m
              memory: 512Mi
            requests:
              cpu: 100m
              memory: 128Mi
          volumeMounts:
            - name: router-config
              mountPath: /dist/config

        # ============================================================
        # 2. Contenedor Sidecar: FLE Coprocessor (Go)
        # ============================================================
        - name: coprocessor
          image: fle-coprocessor:latest
          imagePullPolicy: IfNotPresent
          securityContext:
            allowPrivilegeEscalation: false
            readOnlyRootFilesystem: true
            capabilities:
              drop:
                - ALL
          ports:
            - name: coproc-http
              containerPort: 8081
              protocol: TCP
            - name: coproc-metrics
              containerPort: 9091
              protocol: TCP
          readinessProbe:
            httpGet:
              path: /ready
              port: 8081
            initialDelaySeconds: 2
            periodSeconds: 5
          livenessProbe:
            httpGet:
              path: /health
              port: 8081
            initialDelaySeconds: 5
            periodSeconds: 10
          env:
            - name: PORT
              value: "8081"
            - name: METRICS_PORT
              value: "9091"
            - name: KEY_PROVIDER
              value: "hashicorp"
            - name: VAULT_ADDR
              value: "http://vault.vault.svc.cluster.local:8200"
            - name: VAULT_TOKEN
              value: "root-token"
            - name: REDIS_ADDR
              value: "redis.apollo-system.svc.cluster.local:6379"
            - name: REDIS_TLS
              value: "false"
            - name: DEFAULT_APP_CODE
              value: "APP-001"
            - name: JWKS_URL
              value: "http://keycloak.apollo-system.svc.cluster.local:8080/realms/demo-b2c/protocol/openid-connect/certs"
            - name: JWT_ISSUER
              value: "http://keycloak.apollo-system.svc.cluster.local:8080/realms/demo-b2c"
            - name: GOMEMLIMIT
              value: "220MiB"
            - name: GOGC
              value: "off"
          resources:
            limits:
              cpu: 250m
              memory: 256Mi
            requests:
              cpu: 50m
              memory: 64Mi

      volumes:
        - name: router-config
          configMap:
            name: apollo-router-config
```

### 2. Configuración en Apollo Router (`router.yaml` / `values.yaml`)

En Apollo Router (Enterprise), el coprocesador se declara de forma nativa en la configuración YAML, **sin scripts Rhai** (Rhai no puede hacer llamadas HTTP, por eso este repo no usa ninguno):

```yaml
coprocessor:
  url: http://127.0.0.1:8081
  router:
    response:
      body: true
      headers: true
      context: true
```

> [!NOTE]
> Con este bloque declarativo, el motor en Rust de Apollo Router intercepta automáticamente el ciclo de vida `RouterResponse`, enviando el payload y las cabeceras (`Authorization`, `X-Encrypted-Session-Key`, `App-Code`) al sidecar en `http://127.0.0.1:8081` y reemplazando los campos `@encrypted` por sus valores cifrados en tiempo de respuesta. No se requiere ninguna función adicional en Rhai.

---

## 🚀 Inicio Rápido

### Requisitos
- Docker Desktop / Rancher Desktop
- Kind (`brew install kind`)
- Helm (`brew install helm`)
- Kubectl (`brew install kubectl`)
- Go 1.21+ (`brew install go`)
- Python 3.10+ (para generación de datos k6 y demos)
- Node.js 18+ (para el frontend de Demo 3)

### Despliegue en 1 paso
```bash
make setup
```

### Comandos Principales del Makefile

| Comando | Descripción |
|---|---|
| `make setup` | Despliega todo el stack (Kind, PostgreSQL, DB seed, Vault, Redis, Keycloak, Prometheus, Grafana, Apollo Router y Coprocessor). |
| `make test` | Ejecuta las pruebas unitarias en Go para el coprocesador y subgraph. |
| `make test-k6` | Genera pools dinámicos de tokens y ejecuta pruebas de carga k6 realistas. |
| `make test-k6-5k` | Ejecuta prueba de estrés progresiva con hasta 5,000 usuarios concurrentes. |
| `make demo` | Inicia la suite interactiva de Demos 1 y 2 en `http://localhost:5050`. |
| `make demo3` | Inicia el Portal de Producción Demo Bank (React + FastAPI + FLE) en `http://localhost:5030`. |
| `make status` | Muestra el estado de pods y servicios en todos los namespaces del clúster. |
| `make logs` | Visualiza los logs en tiempo real de Apollo Router. |
| `make teardown` | Destruye el clúster Kind y limpia recursos. |

### Endpoints de Acceso Local

| Servicio | URL Local | Descripción |
|----------|-----------|-------------|
| **Apollo Router (GraphQL)** | `http://localhost:4000/` (o NodePort `30080`) | Gateway federado GraphQL |
| **HashiCorp Vault** | `http://localhost:8200` | UI / API (Token: `root-token`) |
| **Redis** | `localhost:6379` | Almacén de cache cifrado |
| **PostgreSQL** | `localhost:30432` | BD relacional (`demo_banking`, user: `demo_app`) con 1,000 usuarios y ~1,500 cuentas |
| **Keycloak (B2C OIDC)** | `http://localhost:30180` | Identity Provider B2C (User: `admin`, Pass: `admin`) |
| **Mock-Auth (JWKS)** | `http://localhost:8080` | Endpoint de claves públicas JWKS para validación de tokens |
| **Prometheus** | `http://localhost:9090` | Métricas y targets de observabilidad |
| **Grafana** | `http://localhost:3000` | Dashboards (User: `admin`, Pass: `admin`) |
| **Coprocessor Metrics** | `http://localhost:9091/metrics` | Prometheus metrics del coprocesador |
| **Coprocessor Public Key** | `http://localhost:8081/crypto/public-key?appCode=APP-001` | Descarga de llave pública RSA |

---

## 🔐 Flujo Criptográfico (Hybrid Encryption)

1. **Client** obtiene la clave pública RSA del servidor en `GET /crypto/public-key?appCode=APP-001`.
2. **Client** genera una clave de sesión simétrica aleatoria de 32 bytes (`AES-256`).
3. **Client** cifra la clave de sesión con la clave pública RSA usando **RSA-OAEP (SHA-256)** y la envía en el header `X-Encrypted-Session-Key`.
4. **Apollo Router** delega la consulta al Subgraph y recibe los datos en texto plano desde PostgreSQL.
5. **Coprocessor Sidecar** intercepta el evento `RouterResponse`:
   - Valida el token JWT contra el proveedor de identidad (Keycloak / Mock-Auth via JWKS).
   - Obtiene la clave privada RSA desde el Key Provider (Vault / Azure / MinIO).
   - Descifra la clave de sesión simétrica (`RSA-OAEP`).
   - Cifra los campos marcados con `@encrypted` (`email`, `ssn`, `phone`, `salary`, `accountNumber`) con **AES-256-GCM**.
6. **Apollo Router** entrega la respuesta al cliente con los campos cifrados.
7. **Client** descifra los campos protegidos en su lado con su clave de sesión.

### Directiva `@encrypted` en el Esquema GraphQL

```graphql
directive @encrypted on FIELD_DEFINITION

type User @key(fields: "id") {
  id: ID!
  name: String!
  email: String! @encrypted
  ssn: String! @encrypted
  phone: String! @encrypted
  address: String!
  salary: String! @encrypted
  department: String
}

type Account @key(fields: "id") {
  id: ID!
  accountNumber: String! @encrypted
  balance: Float!
  currency: String!
  accountType: String!
  ownerId: ID!
  status: String!
}
```

---

## 💾 Estrategia de Caché de Claves & Comparativa con Redis Proxy

Para optimizar el rendimiento, el coprocesador descifra la clave de sesión asimétrica (`RSA-OAEP`) una sola vez y la almacena en caché en Redis (con un TTL configurable de 5 minutos). 

Bajo la filosofía de **Zero-Trust**, implementamos el cifrado del caché a nivel de aplicación (dentro del propio Coprocesador en Go) antes de enviarlo a Redis en lugar de usar un **Redis Proxy** externo.

### Comparativa: Cifrado en Aplicación (Go Coprocessor) vs. Redis Proxy Externo

| Característica | Cifrado en Aplicación (Nuestra Solución) | Redis Proxy Externo (e.g. Envoy / Spiped) |
|:---|:---|:---|
| **Seguridad en Tránsito y Reposo** | **Máxima.** La clave de sesión se cifra con AES-GCM en la memoria del Coprocesador *antes* de salir hacia la red. | **Media.** La clave viaja en texto plano del Coprocesador al Proxy local, a menos que se configure TLS local mutuo. |
| **Complejidad de Infraestructura** | **Baja.** Cero dependencias adicionales. El ciclo de vida está autocontenido en el binario de Go. | **Alta.** Requiere desplegar, configurar y parchar contenedores proxy adicionales (sidecars) en Kubernetes. |
| **Latencia / Overhead** | **Mínimo.** Cifrado simétrico en Go acelerado por hardware (instrucciones AES-NI del CPU). | **Sensible.** Añade un salto de red loopback (TCP) adicional y parsing de protocolo Redis en el proxy por cada query. |
| **Administración de Llaves** | **Dinámica.** La llave maestra de cifrado se rota y gestiona dinámicamente con HashiCorp Vault. | **Estática.** El proxy suele requerir llaves pre-compartidas estáticas en archivos de configuración local. |
| **Aislamiento Zero-Trust** | **Total.** Si Redis es vulnerado en frío, todos los registros almacenados son ilegibles (texto cifrado AES-256-GCM). | **Perimetral.** Si se compromete el pod o se expone el puerto sin cifrar del proxy, se exponen las claves en texto plano. |

---

## 🧪 Pruebas de Carga (k6)

Se incluyen scripts k6 para validar rendimiento bajo escenarios de alta concurrencia con generación dinámica de llaves de sesión y tokens JWT:

```bash
# Prueba estándar de concurrencia y validación de cifrado
make test-k6

# Prueba de estrés progresiva hasta 5,000 usuarios concurrentes
make test-k6-5k
```

---

## 📱 Demos Interactivas para Presentaciones y Validación

El proyecto incluye tres aplicaciones interactivas para demostraciones técnicas, ejecutivas y pruebas end-to-end:

### Demos 1 y 2: Suite Interactiva Python / Web
```bash
make demo
# Disponible en: http://localhost:5050
```

| Demo | URL | Descripción |
|---|---|---|
| **Demo 1: Escenarios y Resiliencia** | `http://localhost:5050/` | Prueba 10 escenarios (Happy path, MITM, JWT expirado, firma manipulada, bypass fail-close) y muestra métricas de CPU/latencia. |
| **Demo 2: Simulador Visual Web App (Paso a Paso)** | `http://localhost:5050/demo2` | Diseñado para reuniones con stakeholders. Muestra paso a paso: descarga de llave pública RSA, generación de llave AES en navegador, cifrado con RSA-OAEP, envío y descifrado en vivo. Incluye botón **"▶️ Reproducir Flujo Automático"**. |

### Demo 3: Portal Banca por Internet (React + FastAPI + FLE)
```bash
make demo3
# Frontend React: http://localhost:5030
# Backend FastAPI: http://localhost:8050
```
* **Frontend React 18 + Vite + Tailwind/CSS:** Interfaz completa de Home Banking con inicio de sesión, visualización de cuentas de ahorro/corriente, tarjetas, movimientos y datos personales PII protegidos con FLE en tiempo real.
* **Inspección Criptográfica en Vivo:** Panel lateral que permite ver los datos en tránsito cifrados (`AES-256-GCM`) vs. los datos descifrados en el cliente.

---

## 📊 Dashboards de Grafana Pre-configurados

Accede a `http://localhost:3000` (credenciales `admin` / `admin`):

1. **Field-Level Encryption Overview**:
   - Total de encriptaciones de campos
   - Latencia p95 / p99 del coprocesador
   - Latencia de consulta a Vault
   - Ratio de aciertos/fallos de cache
2. **Apollo Router Performance**:
   - Tasa de peticiones por segundo (RPS)
   - Latencia p95 de ejecución
   - Errores por subgraph
3. **Redis Cache Performance**:
   - Clientes conectados, memoria utilizada, comandos por segundo y hits/misses.


## Licencia

Este proyecto se distribuye bajo la licencia [MIT](LICENSE).
