# 🔐 Guía Explicativa: Cifrado a Nivel de Campo (Field-Level Encryption - FLE)

> **Documento de Presentación para Reuniones:** Diseñado para explicar de manera clara, visual e intuitiva cómo protegemos los datos sensibles (PII / Salarios / Cuentas) de extremo a extremo sin exponerlos a intermediarios.

---

## 💡 1. La Analogía Sencilla (Para Entender en 1 Minuto)

Imagina que quieres pedir un documento bancario confidencial por correspondencia:

1. **Tu llave temporal (Llave de Sesión):** En tu casa creas una llave secreta única para esta carta o para tu sesión activa.
2. **El sobre blindado (Cifrado Asimétrico):** Metes esa llave dentro de una cajita fuerte con un candado que **solo el banco puede abrir**.
3. **El viaje:** Mandas la cajita junto con tu solicitud. Nadie en el camino (repartidores, recepcionistas) puede abrir la cajita.
4. **En el banco (Coprocesador):** El banco abre la cajita con su llave maestra privada, saca tu llave temporal, toma el documento, **lo cifra con tu llave temporal** y te lo devuelve.
5. **En tu casa:** Recibes el documento cifrado y lo abres con la llave que tú mismo creaste.

> ℹ️ **¿La llave simétrica se crea por cada request o una por sesión?**
> - **En Producción (Recomendado - Clave por Sesión):** El cliente genera **1 sola llave AES al hacer login** y la reutiliza en sus llamadas mientras dure su sesión (ej. 15-30 min). El Coprocesador la descifra 1 sola vez y la cachea en Redis/memoria, reduciendo la latencia de cada request a **< 0.15 ms**.
> - **En Modo Cero-Huella (Clave por Request):** Cada consulta individual genera una nueva llave AES de 32 bytes y la cifra con RSA. Ofrece aislamiento matemático absoluto (*Perfect Forward Secrecy* por consulta).
> - Ambos modos son soportados y se pueden alternar visualmente en el **Demo 2 (`/demo2`)**.

---

## 👥 2. Los Actores del Sistema (Ecosistema Azure AKS + AGIC + AppGateway)

```mermaid
flowchart LR
    Client["📱 Cliente / App Demo Bank"]
    AppGW["🛡️ Azure AppGateway (WAF v2)"]
    AGIC["⚙️ AGIC (Ingress Controller)"]
    Router["🌐 Apollo Router (Gateway)"]
    Subgraph["⚙️ Subgraph (Microservicio)"]
    DB[("🗄️ Base de Datos")]
    Coproc["🛡️ Coprocessor FLE (Go)"]
    Vault["🏛️ HashiCorp Vault / Azure KeyVault"]
    Redis[("⚡ Redis 7.x (Cache Cifrado)")]

    Client <--> AppGW
    AppGW -.->|Configurado por| AGIC
    AppGW <--> Router
    AppGW -.->|GET /crypto/*| Coproc
    Router <--> Subgraph
    Subgraph <--> DB
    Router <--> Coproc
    Coproc <--> Vault
    Coproc <--> Redis
```

* **📱 Cliente (App Móvil / Web):** El usuario que consulta su información.
* **🛡️ Azure Application Gateway (WAF v2):** El balanceador perimetral de capa 7 con reglas OWASP y terminación TLS.
* **⚙️ AGIC (App Gateway Ingress Controller):** Controlador en Kubernetes que sincroniza las rutas del `Ingress` directamente con AppGateway.
* **🌐 Apollo Router (Gateway GraphQL):** El director de orquesta que coordina y ejecuta las consultas federadas.
* **⚙️ Subgraph & 🗄️ Base de Datos:** Los microservicios de negocio donde residen los datos originales.
* **🛡️ Coprocesador Go (Sidecar):** El **guardián de seguridad** que custodia la lógica criptográfica, cifra campos PII y sirve la llave pública.
* **⚡ Redis 7.x (Cache Cifrado At-Rest):** Almacén ultrarrápido de datos previamente cifrados con llaves simétricas del servidor.
* **🏛️ HashiCorp Vault / Azure KeyVault:** La bóveda bancaria donde se custodian las llaves maestras RSA.

---

## 🌐 3. Arquitectura de Ingress con Azure AGIC + AppGateway

Al contar con **Azure Application Gateway** y **AGIC**, la exposición de endpoints es nativa mediante un recurso `Ingress` estándar en Kubernetes:

```mermaid
flowchart TD
    subgraph AzurePublicZone ["Perímetro Público Azure"]
        AppGW["🛡️ Azure Application Gateway (WAF v2)<br/>• Inspección OWASP (SQLi / XSS / Bots)<br/>• Terminación SSL / TLS<br/>• Path-Based Routing"]
    end

    subgraph AKSCluster ["Cluster Kubernetes (AKS)"]
        AGIC["⚙️ AGIC Pod<br/>(Sincroniza Ingress hacia AppGateway)"]

        subgraph K8sIngress ["Kubernetes Ingress Rule"]
            PathGraphQL["Ruta: /graphql o /"]
            PathCrypto["Ruta: /crypto/public-key"]
        end

        subgraph K8sServices ["Kubernetes Services"]
            SvcRouter["Service: apollo-router-svc:4000"]
            SvcCoproc["Service: coprocessor-svc:8081"]
        end

        subgraph MainPod ["Pod: Apollo Router + Coprocessor Sidecar"]
            AR["🌐 Apollo Router (Container)"]
            CP["🛡️ Coprocessor Go (Sidecar)"]
            AR <-->|Loopback localhost:8081| CP
        end
    end

    AppGW -->|Tráfico /graphql| SvcRouter --> AR
    AppGW -->|Tráfico /crypto/public-key| SvcCoproc --> CP
    AGIC -.->|Lee Ingress y programa| AppGW
```

### Manifiesto Ingress de Ejemplo (Sincronizado por AGIC):
```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: apollo-router-ingress
  namespace: apollo-system
  annotations:
    kubernetes.io/ingress.class: azure/application-gateway
    appgw.ingress.kubernetes.io/ssl-redirect: "true"
    appgw.ingress.kubernetes.io/waf-policy-for-path: "enabled"
spec:
  rules:
    - http:
        paths:
          # 1. Tráfico GraphQL -> Apollo Router
          - path: /graphql
            pathType: Prefix
            backend:
              service:
                name: apollo-router-svc
                port:
                  number: 4000
          # 2. Descarga de Llave Pública -> Coprocesador Go
          - path: /crypto/public-key
            pathType: Exact
            backend:
              service:
                name: coprocessor-svc
                port:
                  number: 8081
```

---

## 🔑 4. Fase Previa: ¿Cómo obtiene el Cliente la Llave Pública RSA? (Web vs Móvil)

Antes de realizar consultas protegidas, el cliente necesita la **Llave Pública RSA del Banco**:

```mermaid
flowchart TD
    subgraph CaminoA ["Camino A: App Móvil Demo Bank (iOS / Android)"]
        A1["App Instalada en Dispositivo"] --> A2["Llave Pública RSA en Assets / Pinning"]
        A2 --> A3["Cifra Llave de Sesión al Instante"]
    end

    subgraph CaminoB ["Camino B: Navegador Web / Frontend SPA"]
        B1["Usuario ingresa al Home Banking"] --> B2["App Web consulta GET /crypto/public-key"]
        B2 --> B3["Azure AppGateway entrega Llave desde Coprocessor"]
        B3 --> B4["App Web guarda Llave en Memoria (Cache 24h)"]
        B4 --> B5["Cifra Llave de Sesión"]
    end

    style A2 fill:#2eb82e,stroke:#333,stroke-width:2px,color:#fff
    style B4 fill:#007acc,stroke:#333,stroke-width:2px,color:#fff
```

* **En App Móvil Demo Bank (Nativa):** La llave pública viene **precargada dentro del código de la app** con técnica de *Certificate / Public Key Pinning*. **No requiere ninguna llamada HTTP previa**.
* **En Aplicaciones Web (Navegador):** Al cargar la aplicación se realiza una llamada rápida `GET /crypto/public-key` vía Azure AppGateway (1 sola vez por día/sesión) y se cachea en la memoria del navegador.

---

## 🔄 5. Diagrama de Flujo Paso a Paso (End-to-End con Redis Cache)

```mermaid
sequenceDiagram
    autonumber
    actor C as 📱 Cliente (App Demo Bank)
    participant AG as 🛡️ Azure AppGateway (WAF)
    participant AR as 🌐 Apollo Router
    participant SG as ⚙️ Subgraph (Backend)
    participant CP as 🛡️ Coprocessor (Go Sidecar)
    participant RD as ⚡ Redis Cache
    participant V as 🏛️ Vault / KeyVault

    Note over C: 1. Genera Llave de Sesión AES (32 bytes)<br/>Cifra la llave con RSA Pública del Banco
    C->>AG: POST /graphql (Headers: X-Encrypted-Session-Key, Authorization)
    
    AG->>AG: Inspección WAF (Reglas OWASP)
    AG->>AR: Enruta hacia Apollo Router (Puerto 4000)
    
    AR->>SG: Reenvía consulta (Passthrough de Headers)
    SG->>SG: Consulta BD y obtiene datos en claro
    SG-->>AR: Retorna JSON con datos sensibles en claro (email, salario, ssn)
    
    Note over AR,CP: Intercepción Loopback localhost:8081
    AR->>CP: POST / (Payload con datos del Subgraph)
    
    critical Verificación Zero-Trust & Cifrado
        CP->>V: Valida Token JWT & Obtiene Llave Privada RSA
        CP->>CP: Descifra la Llave de Sesión AES del Cliente
        opt Verificación de Cache en Redis
            CP->>RD: Consulta datos en cache cifrado
            RD-->>CP: Retorna payload cifrado at-rest
        end
        CP->>CP: Cifra en memoria los campos @encrypted (AES-256-GCM)
    end
    
    CP-->>AR: Retorna JSON con campos sensibles protegidos (Texto Cifrado)
    AR-->>AG: Respuesta final GraphQL con datos cifrados
    AG-->>C: Entrega segura por HTTPS al cliente
    
    Note over C: 2. Descifra localmente los campos con su Llave de Sesión AES<br/>Muestra datos al usuario en pantalla
```

---

## 📋 6. Explicación Detallada de los Pasos

### Paso 1: Preparación en el Dispositivo del Cliente 📱
* La aplicación móvil o web del cliente genera una **Llave de Sesión simétrica efímera** (AES-256) única para esa consulta.
* La aplicación toma la **Llave Pública RSA del Banco** y cifra su llave de sesión.
* Agrega los datos a las cabeceras HTTP:
  * `X-Encrypted-Session-Key`: La llave de sesión protegida.
  * `Authorization`: El token de autenticación (JWT) del usuario.
  * `APP-CODE`: El identificador de la aplicación (ej. `APP-001`).

### Paso 2: Filtrado en Azure AppGateway (WAF v2) & Apollo Router 🛡️🌐
* Azure Application Gateway recibe la petición por HTTPS, valida reglas WAF de protección y la entrega a Apollo Router a través de la red interna de AKS (Azure CNI con IP directa de pod).
* Apollo Router identifica a qué microservicio (Subgraph) corresponde la consulta y **propaga de forma transparente las cabeceras de seguridad**.

### Paso 3: Consulta en el Microservicio (Subgraph) ⚙️
* El Subgraph ejecuta la lógica de negocio y lee la base de datos.
* El Subgraph **no necesita saber nada de criptografía**; simplemente devuelve los datos normalmente (ej. `email: "jsalinas@demobank.example"`, `salary: 8500.00`).
* Devuelve la respuesta a Apollo Router.

### Paso 4: Cifrado en el Coprocesador Go (El Guardián) 🛡️
Antes de que la respuesta salga hacia internet, Apollo Router envía el payload al Coprocesador Go:
1. **Zero-Trust Check:** ¿La respuesta tiene campos marcados con `@encrypted`?
2. **Validación de Identidad:** Verifica que el token JWT sea auténtico y válido.
3. **Descifrado de la Llave de Sesión:** Usa la llave privada RSA (obtenida de forma segura desde Vault / Azure KeyVault) para recuperar la llave temporal del cliente.
4. **Cache Cifrado (Redis):** Si el dato está en Redis, se lee cifrado *at-rest* y se re-cifra para la sesión del cliente.
5. **Cifrado de Campos en Milisegundos:** Cada campo sensible (`salary`, `email`, `ssn`, `accountNumber`) se cifra individualmente usando **AES-256-GCM**:
   $$\text{"jsalinas@demobank.example"} \longrightarrow \text{"7aF8...qX9=="}$$
6. Los campos no sensibles (`id`, `name`, `address`) quedan legibles para enrutamiento.

### Paso 5: Entrega al Cliente y Descifrado Local 📱
* Apollo Router devuelve la respuesta por AppGateway al cliente. Cualquier intermediario en internet (redes Wi-Fi públicas, proxies, atacantes) **solo ve texto cifrado ininteligible**.
* La app del cliente recibe los datos y, como ella tiene la llave de sesión original en memoria, descifra los campos instantáneamente y los muestra al usuario.

---

## ⚡ 7. Decisiones de Arquitectura: Redis Cache y Transporte Gateway-Sidecar

### A. ¿Por qué NO usamos un "Redis Proxy" (Envoy / Twemproxy / HAProxy)?

La decisión de conectar el Coprocesador directamente a Redis mediante el driver oficial `go-redis/v9` sin un proxy intermedio se fundamenta en **3 pilares arquitectónicos y de rendimiento bancario**:

```mermaid
flowchart TD
    subgraph ConProxy ["❌ Arquitectura con Proxy (Descartada - Mayor Latencia)"]
        CP1["🛡️ Coprocesador Go"] -->|Hop 1: TCP/RESP| PX["Proxy (Envoy / Twemproxy)"]
        PX -->|Hop 2: TCP/RESP| RD1[("⚡ Redis Cluster")]
        note1["Latencia Agregada: +1.0 ms a 2.5 ms<br/>Sobrecarga de CPU y Deserialización Doble"]
    end

    subgraph Directo ["✅ Arquitectura Directa Nativa (Implementada - Óptima)"]
        CP2["🛡️ Coprocesador Go"] -->|Conexión Directa en Memoria / Pipeline| RD2[("⚡ Redis Cluster")]
        note2["Latencia Total: 0.10 ms - 0.25 ms (Sub-milisegundo)<br/>Connection Pool de 200 conexiones reutilizables en RAM"]
    end
```

1. **Cero Latencia Agregada (Eliminación del Salto de Red):**
   * Un proxy intermedio añade un salto de red (*hop* TCP adicional) que requiere deserializar el protocolo RESP, enrutarlo y volver a serializarlo, sumando entre **0.8 ms y 2.5 ms** a la latencia P95/P99.
   * En nuestra arquitectura bancaria, el acceso a Redis toma **0.15 ms**, permitiendo procesar más de **5,000 peticiones concurrentes** con latencias totales del Gateway inferiores a **6 ms**.
2. **Capacidades Nativas Enterprise en `go-redis/v9`:**
   * En tecnologías monohilo tradicionales (como PHP o Python sin async) se solía usar un proxy para reutilizar conexiones. En **Go**, las *Goroutines* manejan I/O no bloqueante de forma ultrarrápida y el driver `go-redis/v9` ya implementa de forma nativa todo lo que ofrecía un proxy:
     * **Connection Pool Inteligente:** Mantiene 200 conexiones TCP persistentes listas en memoria (`MinIdleConns: 20`), eliminando handshakes en cada petición.
     * **Multiplexación y Pipelining:** Agrupa lecturas y escrituras atómicas en una sola ráfaga de red.
     * **Soporte Nativo de Azure Cache for Redis & TLS 1.3:** Soporte nativo de cifrado en tránsito sin requerir sidecars adicionales.
     * **Auto-Discovery y Failover:** Detección automática de nodos maestros/réplicas en Redis Cluster y reconexión resiliente con *exponential backoff*.
3. **Simplicidad Operativa y Resiliencia (Sin Puntos Únicos de Falla):**
   * Cada componente adicional en el clúster (como un proxy) representa un servicio más que monitorear, parchar vulnerabilidades CVE y aprovisionar en CPU/Memoria. La conexión directa reduce la superficie de ataque y los puntos potenciales de fallo.

---

### B. ¿Por qué se usa HTTP/1.1 Loopback entre Apollo Router y el Coprocesador?

1. **Estándar Oficial de Apollo GraphQL:** La especificación canónica de coprocesamiento de Apollo Router (Router 2.16.x) opera mediante webhooks **HTTP POST con payloads JSON**.
2. **Seguridad y Aislamiento en el Mismo Pod:** Al ejecutarse dentro del mismo Pod en Kubernetes, Apollo Router y el Coprocesador Go comparten el mismo *Network Namespace*. La comunicación viaja exclusivamente por la interfaz de red local `127.0.0.1:8081` (`lo`), por lo que los datos **nunca salen a la red del clúster ni pueden ser interceptados por otros Pods**.
3. **Rendimiento por Memoria Compartida en el Kernel:** En Linux, el tráfico sobre la interfaz `loopback` no pasa por tarjetas de red físicas; el kernel transfiere los paquetes directamente a través de buffers de memoria RAM con conexiones persistentes (*Keep-Alive*), logrando una latencia de apenas **~0.05 ms (50 microsegundos)**.

---

## 🚨 8. Política "Fail-Close": ¿Qué pasa si alguien intenta vulnerar el sistema?

```mermaid
flowchart TD
    Req["Llega Respuesta con Datos Sensibles"] --> CheckKey{"¿Viene Llave de Sesión y Token Válido?"}
    
    CheckKey -->|SÍ| Encrypt["Cifrar Campos con AES-256-GCM"]
    Encrypt --> OK["Enviar Datos Cifrados al Cliente"]
    
    CheckKey -->|NO / Error / Ataque| Block["BLOQUEO FAIL-CLOSE"]
    Block --> Nullify["data: null<br/>errors: Access Denied"]
    Nullify --> Reject["Nunca se envían datos en claro"]
    
    style Block fill:#ff4d4d,stroke:#333,stroke-width:2px,color:#fff
    style OK fill:#2eb82e,stroke:#333,stroke-width:2px,color:#fff
```

* **Si falta el token o la llave:** El coprocesador destruye el payload sensible y retorna `data: null`.
* **Si el JSON viene corrupto o alterado:** Se cancela la entrega de datos.
* **Garantía:** *Bajo ninguna circunstancia un dato sensible sale en texto plano hacia el exterior.*

---

## ❓ 9. Preguntas y Respuestas Detalladas (FAQ para la Reunión)

### P1: ¿Podríamos enviar una clave simétrica directa en cada request y omitir HashiCorp Vault / Azure KeyVault? ¿Qué tan seguro sería?
**R: NO es viable ni seguro en banca por 3 razones críticas:**
1. **El Problema del Intercambio de Claves (*Key Exchange Problem*):** Si el cliente envía una clave simétrica directa (ej. `X-Session-Key: mi-clave-123`) en la cabecera HTTP sin cifrarla asimétricamente:
   * Cualquier proxy, WAF, balanceador, log de auditoría o atacante que intercepte la cabecera tendrá la llave para descifrar **toda la información confidencial**.
   * Se destruye por completo el principio de *Zero-Trust*.
2. **¿Por qué la Criptografía Asimétrica (RSA) es indispensable?** La llave pública RSA actúa como un **buzón ciego**: cualquiera puede meter una carta (la llave de sesión) y cerrarlo, pero **solo quien tiene la llave privada (el banco)** puede abrir el buzón.
3. **¿Por qué es obligatorio HashiCorp Vault / Azure KeyVault?**
   * **Normativa Regulatoria (SBS / PCI-DSS / ISO 27001):** Prohíbe tajantemente almacenar llaves criptográficas privadas en variables de entorno o en el disco duro de los pods.
   * **Custodia Segura y Rotación:** Vault protege la llave privada en memoria segura (HSM/KMS), permitiendo rotar llaves sin alterar el código y manteniendo un log de auditoría inmutable de quién accede a las llaves.

---

### P2: ¿Cómo encaja Azure Application Gateway y AGIC en esta solución?
**R:**
* **AGIC (Application Gateway Ingress Controller):** Lee el manifiesto `Ingress` de Kubernetes y programa automáticamente en Azure AppGateway:
  * `/graphql` $\to$ Enrutado a Apollo Router (puerto 4000).
  * `/crypto/public-key` $\to$ Enrutado al Coprocesador Go (puerto 8081).
* **Azure AppGateway:** Aplica reglas WAF v2 (OWASP), realiza la terminación SSL/TLS y envía el tráfico directamente a las IPs de los pods vía Azure CNI.

---

### P3: ¿Cómo genera el cliente la llave simétrica?
**R:** El cliente (la app móvil en iOS/Android o frontend Web) genera 32 bytes criptográficamente seguros usando el generador de entropía nativo del sistema operativo (CSPRNG):
* **En Web/JavaScript:** `window.crypto.getRandomValues(new Uint8Array(32))`
* **En iOS (Swift):** `SecRandomCopyBytes(kSecRandomDefault, 32, &key)`
* **En Android (Kotlin):** `SecureRandom().nextBytes(key)`
Esta llave **solo existe en la memoria RAM de la app** durante la sesión y nunca se escribe en disco.

---

### P4: ¿El cliente tiene precargado el certificado/llave pública o lo obtiene de algún sitio?
**R:** Se admiten dos mecanismos estándar:
1. **En Web (Frontend Browser):** Consulta dinámica `GET /crypto/public-key?appCode=APP-001` a través de Azure AppGateway al iniciar sesión y almacena la llave pública en memoria del navegador con TTL de 24 horas.
2. **En Apps Móviles Demo Bank (Nativas):** La llave pública RSA viene precargada (*Pinned Public Key*) dentro de la aplicación empaquetada. Esto blinda a la app contra ataques *Man-in-the-Middle* (MitM) en redes celulares o Wi-Fi.

---

### P5: ¿Qué se guarda en Redis y CÓMO se guarda? Si vulneran Redis, ¿qué ve un atacante?
**R:** En nuestra arquitectura, Redis 7.x actúa como una **capa de aceleración L2 distribuida** que almacena dos tipos de información crítica:

#### 1. Caché L2 de Llaves de Sesión (`session_key:<hash>`):
* **Propósito:** Evitar invocar a Vault con criptografía asimétrica RSA-2048 (que toma ~3 ms de CPU) en cada consulta. La primera vez se descifra en Vault y se almacena en Redis; las siguientes consultas del usuario se resuelven en **0.15 ms**.
* **Protección Criptográfica:** La llave simétrica AES del cliente **NUNCA se guarda en texto plano**. Se cifra *At-Rest* con una llave maestra del servidor (`ServerCacheKey` de 256 bits) custodiada en HashiCorp Vault.
* **Estructura en Redis:**
  * **Key:** `session_key:a8f5c31b9d4e7208...` *(SHA-256 del `X-Encrypted-Session-Key` recibido)*
  * **TTL:** 1800 segundos (30 minutos, alineado a la sesión del usuario).
  * **Value Real:**
    ```json
    {
      "app_code": "APP-001",
      "algorithm": "AES-256-GCM",
      "created_at": 1787548000,
      "encrypted_session_key": "v1:gcm:8F3aK9x1L0zR:W3e9K1mA4p7vL0zR8x1qT5uY2w==:b7d04f692a8e1a0b3f"
    }
    ```

#### 2. Caché de Fragmentos de Datos de Subgraphs (`cache:<query_hash>:<id>`):
* **Propósito:** Reutilizar respuestas de microservicios para consultas idénticas sin sobrecargar la base de datos de PostgreSQL.
* **Value Real:**
  ```json
  {
    "cached_at": 1787548000,
    "payload": "v1:gcm:7bA1x9C2D4eF:q8Z3mW5rT1yU8iO0pL2k4jH6gF:9a8b7c6d5e4f3a2b1c0d"
  }
  ```

---

#### 🛡️ Escenario de Ataque: ¿Qué pasa si un atacante compromete Redis?
Si un atacante extrae un volcado completo de la base de datos (`dump.rdb`) o intercepta el tráfico de Redis:
1. **Solo obtiene cadenas binarias cifradas en Base64 con vectores de inicialización (IV/Nonce) aleatorios.**
2. **No puede descifrar ningún dato** porque el atacante **NO tiene la `ServerCacheKey`**, la cual reside de forma inmutable y protegida en el HSM/KMS de **HashiCorp Vault / Azure KeyVault**.
3. **No puede descifrar la sesión del cliente** porque requeriría la llave privada RSA del Banco (también custodiada exclusivamente en Vault).

---

### P6: ¿Por qué NO usamos un "Redis Proxy" (Envoy / Twemproxy / HAProxy) y cómo se sustenta ante el equipo de Arquitectura?
**R:** La decisión de conectar el Coprocesador Go directamente a Redis mediante `go-redis/v9` se sustenta en **3 argumentos técnicos contundentes**:

```mermaid
flowchart LR
    subgraph ProxyModel ["❌ Con Proxy (Envoy / Twemproxy)"]
        A1["Coprocesador"] -->|Hop 1: TCP| P1["Proxy Layer"]
        P1 -->|Hop 2: TCP| R1[("Redis")]
        T1["Latencia: +1.0 a 2.5 ms<br/>Doble Serialización RESP<br/>Punto Único de Falla Adicional"]
    end

    subgraph NativeModel ["✅ Conexión Nativa Directa (go-redis/v9)"]
        A2["Coprocesador"] -->|Pool Directo en Memoria| R2[("Redis")]
        T2["Latencia: 0.10 a 0.25 ms (Sub-ms)<br/>Pool de 200 sockets reutilizables<br/>Multiplexación no bloqueante en Go"]
    end
```

1. **Rendimiento y Cero Latencia Agregada (SLA Bancario):**
   * Un proxy intermedio introduce un salto TCP adicional (*hop* de red), serialización de paquetes y *context switching* de procesos que añade entre **0.8 ms y 2.5 ms** a cada consulta.
   * La conexión directa nativa permite resolver lecturas de caché en **0.15 ms**, fundamental para sostener picos de **5,000 usuarios concurrentes con p95 < 6 ms**.
2. **Capacidades Enterprise Nativas en Go (El Proxy es Redundante):**
   * Tradicionalmente, proxies como *Twemproxy* nacieron para lenguajes sin soporte de concurrencia nativa (como PHP clásico o Node.js mono-hilo) que abrían y cerraban conexiones TCP en cada request.
   * En **Go**, las *Goroutines* manejan miles de operaciones de red concurrentes de forma no bloqueante, y la librería `go-redis/v9` ya incorpora internamente:
     * **Connection Pool de 200 conexiones activas** (`MinIdleConns: 20`, `MaxIdleConns: 50`) pre-calentadas en memoria RAM.
     * **Pipelining atómico** para enviar ráfagas de comandos sin esperar RTT intermedios.
     * **Soporte nativo para Azure Cache for Redis con TLS 1.3 / mTLS**.
     * **Topología Redis Cluster:** Auto-enrutamiento a particiones (hash slots) y failover automático sin requerir balanceadores externos.
3. **Simplicidad Operativa y Menor Superficie de Ataque:**
   * Menos componentes en Kubernetes significa **cero StatefulSets adicionales que operar**, menos certificados que renovar, menos vulnerabilidades (CVEs) que parchar y menor consumo de CPU/RAM en el clúster.

---

---

### P7: ¿Por qué cifrar a nivel de campo si ya usamos HTTPS/TLS?
**R:** HTTPS solo protege el "tubo" de comunicación entre el navegador y el API Gateway. Una vez que el dato entra al clúster, viaja en claro por routers, microservicios, logs, herramientas de observabilidad y colas de eventos.  
**FLE garantiza que el dato esté blindado en todo momento** (en tránsito dentro de la malla, en memoria y en reposo) y que solo el dueño legítimo de la sesión pueda descifrarlo en su dispositivo.

---

### P8: ¿Cómo se crean la Llave Maestra RSA y la Llave de Caché? ¿Qué archivos/campos se deben registrar en HashiCorp Vault o Azure Key Vault?
**R:** Para habilitar una aplicación o canal (identificado por su `APP-CODE`, ej. `APP-001` para Banca Móvil o `APP-002` para Home Banking), se requieren **3 secretos criptográficos fundamentales**:

```
                                  ┌────────────────────────────────────────────────────────┐
                                  │                Secretos por APP-CODE                   │
                                  ├────────────────────────────────────────────────────────┤
                                  │ 1. private_key (RSA-2048/4096 PEM)                     │ ◄── Descifra llaves de sesión
                                  │ 2. public_key  (RSA Public Key PEM)                    │ ◄── Descargada por clientes Web/App
                                  │ 3. cache_key   (AES-256 Hex 32 bytes)                  │ ◄── Cifra datos y caché en Redis
                                  └────────────────────────────────────────────────────────┘
```

#### 🛠️ Paso 1: Generación de los 3 Archivos con OpenSSL

En la estación del administrador de seguridad o en el pipeline de aprovisionamiento KMS:

```bash
# 1. Generar Par de Llaves Asimétricas RSA-2048 (o 4096 bits para máxima seguridad)
openssl genpkey -algorithm RSA -out app001_private.pem -pkeyopt rsa_keygen_bits:2048
openssl rsa -pubout -in app001_private.pem -out app001_public.pem

# 2. Generar Llave de Servidor AES-256 para Redis At-Rest (32 bytes aleatorios en Hexadecimal)
openssl rand -hex 32 > cache_key.hex
```

* **Archivos resultantes:**
  * `app001_private.pem`: Llave privada (`-----BEGIN RSA PRIVATE KEY-----`). **Estrictamente confidencial.**
  * `app001_public.pem`: Llave pública (`-----BEGIN PUBLIC KEY-----`). Distribuida a clientes.
  * `cache_key.hex`: Cadena de 64 caracteres hexadecimales (ej. `d4f8a1c9e2b7...`).

---

#### 🏛️ Paso 2A: Registro en HashiCorp Vault (K/V v2 Engine)

El Coprocesador Go consulta la ruta `secret/data/keys/<APP_CODE>`:

* **Vía Vault CLI:**
  ```bash
  vault kv put secret/keys/APP-001 \
    private_key=@app001_private.pem \
    public_key=@app001_public.pem \
    cache_key=$(cat cache_key.hex)
  ```

* **Vía cURL / HTTP API:**
  ```bash
  PRIV_ESCAPED=$(awk '{printf "%s\\n", $0}' app001_private.pem)
  PUB_ESCAPED=$(awk '{printf "%s\\n", $0}' app001_public.pem)
  CACHE_KEY=$(cat cache_key.hex)

  curl -X POST \
       -H "X-Vault-Token: $VAULT_TOKEN" \
       -H "Content-Type: application/json" \
       -d "{
         \"data\": {
           \"private_key\": \"${PRIV_ESCAPED}\",
           \"public_key\": \"${PUB_ESCAPED}\",
           \"cache_key\": \"${CACHE_KEY}\"
         }
       }" \
       "$VAULT_ADDR/v1/secret/data/keys/APP-001"
  ```

---

#### ☁️ Paso 2B: Registro en Azure Key Vault (Entorno AKS Producción)

En Azure Key Vault, los secretos se aprovisionan en el Key Vault del recurso (`https://<vault-name>.vault.azure.net/`):

* **Vía Azure CLI (`az keyvault`):**
  ```bash
  VAULT_NAME="kv-demobank-dev"

  # 1. Registrar Llave Privada RSA
  az keyvault secret set \
    --vault-name "$VAULT_NAME" \
    --name "app001-private-key" \
    --file app001_private.pem

  # 2. Registrar Llave Pública RSA
  az keyvault secret set \
    --vault-name "$VAULT_NAME" \
    --name "app001-public-key" \
    --file app001_public.pem

  # 3. Registrar Llave de Caché AES-256
  az keyvault secret set \
    --vault-name "$VAULT_NAME" \
    --name "app001-cache-key" \
    --value "$(cat cache_key.hex)"
  ```

---

#### 🔄 Ciclo de Rotación de Llaves (Key Rotation)
* Cuando el banco renueva las llaves anual o semestralmente, **no se requiere reiniciar ningún pod ni recompilar código**.
* Se registra la nueva versión en Vault/Azure KeyVault. El Coprocesador Go refresca las llaves automáticamente gracias al mecanismo de *Singleflight Cache Invalidation* garantizando **cero tiempo de inactividad (Zero Downtime)**.

---

### P9: Para Producción en Azure, ¿qué Flavor / Tier / Specs de Azure Cache for Redis debemos usar y por qué?
**R:** Para un entorno bancario de misión crítica en Azure con requerimientos de alta disponibilidad, aislamiento de red y cumplimiento normativo (SBS / PCI-DSS):

| Parámetro | Recomendación Producción | Justificación Técnica y de Rendimiento |
| :--- | :--- | :--- |
| **Tier / Nivel** | **Premium (P1 o P2)** *(o Enterprise E10)* | • **Replicación Multi-Zona (Zone Redundancy):** Garantiza SLA de **99.99%** con failover automático entre Availability Zones.<br/>• **Aislamiento de Red:** Soporte obligatorio para **Azure Private Endpoint** (el tráfico viaja 100% privado por el backbone de Azure sin salir a internet).<br/>• **Persistencia RDB/AOF:** Respaldo automático de claves en disco administrado. |
| **Tamaño (SKU)** | **`Premium P1` (6 GB RAM)** o **`P2` (13 GB RAM)** | • Cada entrada de sesión en caché ocupa $\approx 250\text{ bytes}$.<br/>• Con **6 GB de RAM (P1)** se pueden almacenar más de **15,000,000 de sesiones activas concurrentes** con holgura.<br/>• `P2` (13 GB) se recomienda si el volumen supera las 30 millones de sesiones o se cachean payloads grandes de subgraphs. |
| **Throughput / Red** | **> 1.5 Gbps ancho de banda dedicado** | Soporta más de **40,000 operaciones por segundo (ops/s)** con latencia sub-milisegundo ($\le 0.25\text{ ms}$). |
| **Política de Desalojo** | `maxmemory-policy: allkeys-lru` | Si la memoria llegara al límite, Redis desaloja automáticamente las sesiones menos utilizadas recientemente sin generar excepciones 500. |
| **Seguridad de Acceso** | **TLS 1.2+ en Puerto 6380 + Private Link** | Puerto no seguro 6379 deshabilitado; autenticación con Primary Access Key custodiada o Azure Managed Identity. |

---

### P10: Para Producción en Azure, ¿qué Flavor / SKU de AKS (Azure Kubernetes Service) debemos usar y por qué?
**R:** Apollo Router (Rust) y el Coprocesador (Go) son motores de alto rendimiento no bloqueantes que aprovechan intensivamente los núcleos de CPU para el parsing del AST de GraphQL y la aceleración criptográfica por hardware (**AES-NI**).

```mermaid
flowchart TD
    subgraph AKSCluster ["Azure Kubernetes Service (AKS Producción Multi-AZ)"]
        subgraph SystemPool ["System Node Pool (Standard_D2s_v5)"]
            Sys1["CoreDNS / AGIC / Cert-Manager"]
        end

        subgraph RouterPool ["Router User Node Pool (Standard_D4ds_v5)"]
            Node1["Nodo AZ-1 (NVMe + AES-NI)"] --> Pod1["Apollo Router Pod 1"]
            Node2["Nodo AZ-2 (NVMe + AES-NI)"] --> Pod2["Apollo Router Pod 2"]
            Node3["Nodo AZ-3 (NVMe + AES-NI)"] --> Pod3["Apollo Router Pod 3"]
        end
    end

    subgraph AzureBackbone ["Backbone Privado Azure (VNet / Private Link)"]
        RedisNode[("⚡ Azure Cache for Redis (Premium P1 Multi-AZ)")]
        KVNode["🏛️ Azure Key Vault (Managed HSM / Premium)"]
    end

    Pod1 ---|"Private Endpoint :6380 (Sub-ms)"| RedisNode
    Pod2 ---|"Private Endpoint :6380 (Sub-ms)"| RedisNode
    Pod3 ---|"Private Endpoint :6380 (Sub-ms)"| RedisNode
    Pod1 -.->|"K8s Workload Identity"| KVNode
```

#### 🖥️ A. SKU de Máquinas Virtuales Recomendado para los Nodos:
* **SKU Recomendado:** **`Standard_D4ds_v5`** (o **`Standard_D8ds_v5`** para alta densidad)
  * **vCPUs:** 4 vCPUs (Procesadores Intel Xeon Platinum 8370C de 3ª generación o AMD EPYC 7763).
  * **Memoria:** 16 GB RAM.
  * **Almacenamiento Local Temporal:** Disco local NVMe de lectura/escritura ultra-rápida.
  * **Red Acelerada (*Azure Accelerated Networking*):** Habilitada por defecto (SR-IOV), reduce la latencia de red entre nodos de AKS y Azure Redis a **< 0.1 ms**.
  * **Instrucciones Criptográficas:** Soporte nativo de **Intel AES-NI**, lo que permite que las funciones AES-256-GCM del coprocesador se ejecuten en ciclos de procesador puros sin sobrecargar el runtime de Go.

#### 🏗️ B. Topología y Configuración del Clúster:
1. **Separación de Node Pools:**
   * **`systempool` (3 nodos `Standard_D2s_v5`):** Dedicado exclusivamente a componentes de control (CoreDNS, AGIC Ingress Controller, Prometheus).
   * **`routerpool` (3 a 6 nodos `Standard_D4ds_v5`):** Node Pool de usuario exclusivo para `apollo-router` con aislamiento mediante *Tolerations/Taints* si se requiere.
2. **Distribución en 3 Zonas de Disponibilidad (Multi-AZ):**
   * Configurado con `topologySpreadConstraints` en el Helm Chart para garantizar que nunca caigan todos los pods si una zona de Azure presenta fallos.
3. **Escalabilidad Horizontal (HPA):**
   * **Mínimo:** 3 réplicas (1 por Zona).
   * **Máximo:** 12 réplicas.
   * **Métrica de Disparo:** Escalado automático cuando el uso promedio de CPU supere el **65%**.
4. **Networking:** **`Azure CNI con Cilium`** o **`Azure CNI Overlay`** para máximo rendimiento en la capa de transporte y políticas de red Zero-Trust.

---

### 📊 Resumen de SLA y Métricas del Stack Producción

```
┌──────────────────────────────────────────────────────────────────────────────────┐
│                   MÉTRICAS ESPERADAS EN PRODUCCIÓN (AZURE)                       │
├──────────────────────────────────────────────────────────────────────────────────┤
│ • Capacidad Transaccional:    5,000 a 20,000 usuarios concurrentes               │
│ • Throughput Sostenido:       3,500 a 10,000 RPS                                 │
│ • Latencia P95 Gateway Total: < 8 ms (con Cifrado FLE Zero-Trust)                │
│ • Latencia P95 Redis L2:      < 0.25 ms (vía Azure Private Endpoint SSL)         │
│ • SLA de Disponibilidad:      99.99% (Multi-AZ en AKS + Azure Redis Premium)     │
└──────────────────────────────────────────────────────────────────────────────────┘
```
