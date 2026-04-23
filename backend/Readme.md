# ✨ Echo Chamber: AI-Driven Voice Cloning & TTS Engine

[![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://golang.org/)
[![Python](https://img.shields.io/badge/Python-3776AB?style=for-the-badge&logo=python&logoColor=white)](https://www.python.org/)
[![FastAPI](https://img.shields.io/badge/FastAPI-005571?style=for-the-badge&logo=fastapi)](https://fastapi.tiangolo.com/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-316192?style=for-the-badge&logo=postgresql&logoColor=white)](https://www.postgresql.org/)
[![Modal](https://img.shields.io/badge/Modal-000000?style=for-the-badge&logo=modal&logoColor=white)](https://modal.com/)
[![Cloudflare R2](https://img.shields.io/badge/Cloudflare_R2-F38020?style=for-the-badge&logo=cloudflare&logoColor=white)](https://www.cloudflare.com/products/r2/)

**Echo Chamber** is a high-performance, distributed backend infrastructure designed for real-time Text-to-Speech (TTS) generation and instant voice cloning. By bridging a high-concurrency Go orchestration layer with a serverless, GPU-accelerated Python AI engine, Echo Chamber delivers low-latency speech synthesis at scale.

---

## 🏗️ System Architecture

Echo Chamber utilizes a modern **hybrid-cloud architecture** to balance performance, cost, and scalability.

- **Orchestration Layer (Go)**: Handles user authentication, metadata persistence, storage orchestration, and API routing.
- **Inference Engine (Python/Modal)**: A serverless GPU container that dynamically loads models and processes audio samples on-demand using NVIDIA A10G hardware.
- **Storage Strategy**: Centralized audio assets stored in Cloudflare R2 (S3-compatible), providing a unified access point for both the Go backend and the AI containers.

### High-Level Workflow

```mermaid
graph TD
    subgraph "Client Layer"
        Client["Web Frontend (Next.js)"]
    end

    subgraph "Orchestration Layer (Go)"
        API["API Gateway (Chi)"]
        Svc["Service Layer"]
        Auth["Clerk Authenticator"]
        DB[(PostgreSQL/SQLC)]
    end

    subgraph "Infrastructure & Storage"
        R2["Cloudflare R2 Bucket"]
    end

    subgraph "AI Inference Engine (Modal)"
        MdlApp["Modal Serverless App"]
        GPU["NVIDIA A10G GPU"]
        Model["Chatterbox Turbo TTS"]
    end

    Client -- "1. Request Generation" --> API
    API -- "2. Verify Session" --> Auth
    API -- "3. Store Metadata" --> DB
    API -- "4. Trigger Inference" --> Svc
    Svc -- "5. Mount Audio Samples" --> R2
    Svc -- "6. API Call" --> MdlApp
    MdlApp -- "7. Pull Voice Sample" --> R2
    MdlApp -- "8. Heavy Inference" --> GPU
    GPU -- "9. Run Model" --> Model
    MdlApp -- "10. Stream Audio" --> Svc
    Svc -- "11. Binary Response" --> Client
```

---

## 🚀 Key Features

- **⚡ Low-Latency Synthesis**: Leverages the "Chatterbox Turbo" model for near-instant speech generation.
- **🎙️ Zero-Shot Voice Cloning**: Clone any voice by providing a short audio sample (managed via R2 storage).
- **🔒 Enterprise-Grade Auth**: Integrated with Clerk for secure, robust user management and JWT-based protection.
- **💾 Durable Metadata**: PostgreSQL with `sqlc` ensures type-safe, transactional consistency for all generation history.
- **☁️ Serverless Scaling**: The AI engine scales to zero when not in use and bursts instantly on Modal's GPU infrastructure.
- **🛡️ Type-Safety**: End-to-end type safety using Go's strong typing and Python's Pydantic models.

---

## 🛠️ Technology Stack

| Component | Technology | Description |
| :--- | :--- | :--- |
| **Language** | Go (1.22+) | Core backend services and orchestration. |
| **AI Language** | Python (3.10) | Deep learning inference and model management. |
| **Database** | PostgreSQL | Relational data storing user metadata and histories. |
| **ORM/SQL** | sqlc | Generates type-safe Go code from raw SQL. |
| **Serverless AI** | Modal | Compute-optimized GPU hosting for TTS models. |
| **Storage** | Cloudflare R2 | S3-compatible object storage for audio assets. |
| **Auth** | Clerk | External identity provider for secure access. |
| **API Framework**| Chi (Go), FastAPI (Python) | Lightweight, performant routing systems. |

---

## 📡 API Reference (v1)

### Voices
- `GET /api/v1/voices` - List available voice clones.
- `GET /api/v1/voices/{voiceID}` - Retrieve original audio sample.
- `DELETE /api/v1/voices/{voiceID}` - Remove a voice clone.

### Generations
- `POST /api/v1/generations` - Trigger a new TTS generation.
- `GET /api/v1/generations` - List all previous generations.
- `GET /api/v1/generations/{id}` - Fetch detailed metadata for a specific generation.

### Audio
- `GET /api/v1/audio/{generationID}` - Stream the generated `.wav` file.

---

## ⚙️ Environment Configuration

The backend requires the following variables in a `.env` file:

```env
# clerk secret key
CLERK_SECRET_KEY=....

# allowed origins
ALLOWED_ORIGINS=....

# database connection url
POSTGRESQL_CONN_STRING=....

# r2 configuration variables
BUCKET_NAME=....
R2_ACCOUNT_ID=....
R2_ACCESS_KEY_ID=....
R2_ACCESS_KEY_SECRET=....

# chatterbox secrets
CHATTERBOX_API_KEY=....
CHATTERBOX_API_URL=....
```

---

## 🏃 Local Development

1. **Install Dependencies**:
   ```bash
   go mod download
   pip install modal
   ```

2. **Database Migrations**:
   Ensure PostgreSQL is running and apply schemas via your preferred migration tool (or via `sqlc` generate).

3. **Run the Go Server**:
   ```bash
   # Using air for hot-reloading
   air
   ```

4. **Deploy/Run AI Engine (Modal)**:
   ```bash
   modal serve chatterbox_tts.py
   ```

---

## 🗺️ Roadmap & Future Enhancements

- [ ] **WS Streaming**: Implement WebSocket-based streaming for real-time word-to-audio feedback.
- [ ] **Multi-Model Support**: Integration with Bark and ElevenLabs as alternative providers.
- [ ] **Voice Fine-Tuning**: Allow users to fine-tune clones on larger datasets directly through the interface.
- [ ] **Caching Layer**: Redis integration to cache frequent text prompts and reduce GPU costs.

---