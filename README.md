# Compliance Copilot

**AI-Powered Regulatory Intelligence Platform for Indian Financial Services**

> A full-stack technology consulting solution that automates regulatory monitoring, risk assessment, and compliance gap analysis across RBI and SEBI publications — replacing manual circular tracking with an AI-driven pipeline that scores, triages, and alerts in real time.

![Architecture](https://img.shields.io/badge/backend-Node.js%20%7C%20Express-339933)
![Postgres](https://img.shields.io/badge/db-PostgreSQL-4169E1)
![AI](https://img.shields.io/badge/ai-Gemini-4285F4)
![Frontend](https://img.shields.io/badge/frontend-Next.js%2014-000000)
![Methodology](https://img.shields.io/badge/methodology-Agile%20Sprints-6366F1)

---

## Executive Summary

Financial institutions in India face a constantly evolving regulatory landscape across the Reserve Bank of India (RBI) and Securities and Exchange Board of India (SEBI). Compliance teams currently rely on **manual processes** — monitoring government websites, reading circulars, and distributing action items via email chains and spreadsheets — leading to:

- **Missed deadlines** due to delayed awareness of new circulars
- **Inconsistent risk assessment** across teams and business units
- **No centralized audit trail** for regulatory actions taken
- **Significant manual effort** consuming senior compliance officer time

**Compliance Copilot** addresses these gaps by providing an **end-to-end automated pipeline** that ingests regulatory publications, applies AI-powered risk analysis (Gemini), generates structured action items with ownership and deadlines, and dispatches targeted email alerts — all surfaced through a professional dashboard designed for executive stakeholder review.

---

## Business Problem → Solution Mapping

| Business Challenge | Solution Delivered | Technology Lever |
|---|---|---|
| Manual circular monitoring across regulators | Automated scraping + ingestion pipeline | Node.js scraper with deduplication via content hashing |
| Inconsistent, subjective risk assessment | AI-driven scoring with 3-factor model (Impact × Urgency × Penalty) | Gemini structured JSON + heuristic fallback |
| No gap visibility across compliance areas | Interactive Gap Analysis dashboard with coverage metrics | React-based matrix computed from regulatory data |
| Delayed stakeholder communication | Automated HTML email alerts on new/changed regulations | SMTP integration with team-level impact mapping |
| Scattered task tracking across spreadsheets | Centralized task register with status lifecycle | PostgreSQL-backed CRUD with audit trail |
| No executive-ready reporting | Board-ready Reports page with KPIs and risk distribution | Server-rendered analytics with professional layout |

---

## Skills Demonstrated

This project demonstrates competencies aligned with **Technology Analyst consulting roles**:

### Requirements Gathering & Documentation
- Elicited compliance pain points from domain research (RBI/SEBI regulatory landscape)
- Documented business requirements as structured data models (`regulations`, `risks`, `tasks`, `impacts`)
- Created functional specifications for the AI analysis contract (Gemini prompt schema)

### Solution Design & Delivery
- Designed a modular architecture: scraper → AI → DB → API → dashboard
- Built composable Node.js services with clean dependency injection (`IngestService` composes `Scraper`, `Analyzer`, `Repos`, `Notifier`)
- Implemented iterative delivery: seed → backend → frontend → gap analysis → reports

### Process Improvement & Automation
- **Before**: Manual monitoring of RBI/SEBI websites, ad hoc risk assessment, email-based task assignment
- **After**: Fully automated pipeline with AI analysis, quantified risk scoring, and automated stakeholder alerts
- Change detection via content hashing — only processes deltas, reducing noise

### Analytical & Problem-Solving
- Designed a quantitative risk model: `risk_score = round(impact × urgency × penalty × 100 / 1000)`
- Built compliance gap analysis deriving coverage metrics from regulation-area mappings
- Implemented data-driven dashboards with KPIs for executive decision support

### Technical Literacy
- **Cloud-ready architecture**: Dockerized PostgreSQL, environment-based configuration, stateless API
- **AI integration**: Google Gemini with structured JSON output, automatic heuristic fallback
- **Modern web stack**: Next.js 14 (App Router, Server Components), TypeScript, GSAP animations
- **Backend engineering**: Node.js, Express framework, pg connection pool, Knex migrations

### Stakeholder Communication
- Dashboard designed for executive stakeholder review (clean typography, risk-ranked priorities)
- Reports page generates board-ready compliance summaries
- Methodology page documents the delivery approach for client presentation

---

## Architecture at a Glance

```
Next.js Dashboard  ──HTTP──▶  Node.js API (Express)
                                │
                ┌───────────────┼───────────────┐
                ▼               ▼               ▼
             Scraper         Gemini AI       SMTP Email
           (mock / live)   (analysis + change diff)  (new + updated)
                │               │               │
                └──────┬────────┴────────┬──────┘
                       ▼                 ▼
                     PostgreSQL (regulations, impacts, risks, tasks, notifications)
```

**Pipeline**: scrape → lookup by stable key `sha256(source|url)` → compare `content_hash` of title+excerpt → if **new** or **changed**, run LLM (full analysis vs. change-diff schema) → upsert DB → **email** with team-level actions and deadlines (requires `SMTP_*` + `ALERT_RECIPIENTS`). `USE_MOCK_SCRAPER` defaults to **true**.

---

## Architecture Decision Records

| Decision | Choice | Rationale |
|---|---|---|
| Backend language | **Node.js (TypeScript)** | High concurrency for parallel scraping, extensive ecosystem, strict typing for reliability |
| Web framework | **Express** | Lightweight, battle-tested HTTP framework; minimal overhead for a REST API |
| Database | **PostgreSQL** | ACID compliance critical for regulatory audit trail; rich JSON support for flexible queries |
| AI provider | **Google Gemini** | Structured JSON output via `responseSchema` eliminates parsing uncertainty; generous free tier |
| Frontend | **Next.js 14** | Server Components for SEO + dashboard performance; App Router for clean file-based routing |
| Styling | **Tailwind CSS** | Utility-first approach enables rapid UI iteration; consistent design tokens across components |
| Animations | **GSAP** | Production-grade animation library; smoother than CSS transitions for orchestrated reveals |
| Email | **SMTP** | Universal protocol; works with Gmail, SES, Resend — no vendor lock-in |

---

## Agile Delivery Methodology

The project followed an iterative delivery model inspired by consulting engagement practices:

### Sprint 1 — Foundation
- Domain research: RBI/SEBI circular formats, compliance team workflows
- Data model design: `regulations`, `risks`, `impacts`, `tasks`, `notifications`
- Database schema with embedded migrations

### Sprint 2 — Core Pipeline
- Scraper implementation (mock + live)
- Gemini AI integration with structured prompts
- Content hashing for change detection
- Ingestion orchestrator (`IngestService`)

### Sprint 3 — Dashboard & API
- REST API with Gin (CRUD + stats + ingest trigger)
- Next.js dashboard with KPI cards, risk register, regulation list
- Task management with status lifecycle

### Sprint 4 — Intelligence & Reporting
- Compliance Gap Analysis dashboard
- Executive Reports page with risk distribution
- Process Methodology documentation page
- Email notification pipeline with change-diff analysis

---

## Repository Layout

```
compliance-copilot/
├── backend/
│   ├── cmd/
│   │   ├── server/   # HTTP server with background ingest ticker
│   │   ├── ingest/   # One-shot ingestion CLI (cron-friendly)
│   │   └── seed/     # Load mock fixtures + AI pipeline
│   ├── src/
│   │   ├── api/              # Express router, handlers, middleware, gap analysis
│   │   ├── ai/               # Gemini client + prompt + schema + heuristic fallback
│   │   ├── config/           # env loader
│   │   ├── db/               # pg pool, repositories, Knex migrations
│   │   ├── logger/           # winston setup
│   │   ├── models/           # shared domain types
│   │   ├── notifications/    # SMTP email
│   │   ├── regkeys/          # stable_key + content_hash helpers
│   │   ├── scraper/          # RBI + SEBI scraping + mock fixtures
│   │   └── services/         # ingestion orchestrator
│   └── .env.example
├── frontend/
│   ├── app/
│   │   ├── page.tsx              # Dashboard with KPIs + risk register
│   │   ├── regulations/          # Regulation index + detail views
│   │   ├── tasks/                # Task management with status lifecycle
│   │   ├── gap-analysis/         # Compliance coverage matrix + gap metrics
│   │   ├── reports/              # Executive summary + risk distribution
│   │   └── methodology/          # Process flow + technology stack + delivery model
│   ├── components/           # Risk badge, heatmap, stat cards, ingest button
│   ├── lib/                  # typed API client
│   └── .env.local.example
└── docker-compose.yml        # Postgres only
```

---

## Prerequisites

- Node 18+
- Node 18+
- Postgres 14+ (or Docker)
- (Optional) Gemini API key — without it the app uses a deterministic heuristic analyzer
- (Optional) SMTP credentials — without them regulatory alert emails are skipped (the API and DB still work)

---

## Setup

### 1. Start Postgres

```bash
docker compose up -d postgres
```

Or point `DATABASE_URL` at any Postgres you already have.

### 2. Configure the backend

```bash
cd backend
cp .env.example .env
# Edit .env — at minimum set DATABASE_URL.
# To enable real AI, set GEMINI_API_KEY.
# To enable alerts, fill SMTP_* and ALERT_RECIPIENTS.
```

### 3. Install Backend deps (first run only)

```bash
cd backend
npm install
```

### 4. Seed mock data (recommended for a first demo)

```bash
cd backend
npm run seed
```

This loads **fintech-oriented** mock circulars from `backend/data/mock_regulations.json` (with a small built-in fallback in `src/scraper/mock.ts` if the file is missing), runs them through the AI pipeline, and populates risks + impacts + tasks. Safe to re-run — unchanged content is skipped via **content hash** per stable URL.

**Hot-reload mock data (no server restart)**: with **`USE_MOCK_SCRAPER=true`** (default), each ingest **re-reads** `MOCK_REGULATIONS_FILE` (default `data/mock_regulations.json` relative to the directory you start the server from — use `cd backend` before `npm start`). Edit **`title`** or **`excerpt`** for an existing **`url`**, save the file, then click **Synchronize sources** in the UI or call **`POST /api/v1/ingest/run`** — the engine detects the new content hash, runs **change analysis**, refreshes tasks, and emails the delta (if SMTP is configured). Stable **`url`** must stay the same so the row is treated as an update, not a new regulation. Set **`MOCK_REGULATIONS_FILE=-`** to skip the file and use only the small built-in **`MockItems()`** list.

### 5. Start the backend

```bash
cd backend
npm run dev
# HTTP listening on :8080
```
The server also migrates the schema on startup and runs a background scrape every `INGEST_INTERVAL_MINUTES` (default 60m).

### 6. Start the frontend

```bash
cd frontend
cp .env.local.example .env.local
npm install
npm run dev
# http://localhost:3000
```

---

## API Reference

All endpoints under `/api/v1`:

| Method | Path                          | Description                                  |
| ------ | ----------------------------- | -------------------------------------------- |
| GET    | `/stats`                      | Dashboard KPIs                               |
| GET    | `/regulations`                | List, supports `?limit=`, `?offset=`, `?source=RBI|SEBI` |
| GET    | `/regulations/top-risks`      | Highest-scoring regulations                   |
| GET    | `/regulations/:id`            | Detail with impacts, risk, tasks             |
| GET    | `/tasks`                      | Tasks, supports `?status=PENDING|IN_PROGRESS|COMPLETED` |
| PATCH  | `/tasks/:id`                  | Body `{ "status": "IN_PROGRESS" }`           |
| POST   | `/ingest/run`                 | Trigger the full pipeline now                |
| GET    | `/gap-analysis`               | Compliance coverage metrics and gap data     |
| GET    | `/healthz`                    | Liveness probe                               |

---

## Gemini Prompt Contract

We force deterministic JSON via `responseMimeType=application/json` + an OpenAPI `responseSchema`. The model returns:

```json
{
  "summary": "...",
  "affected_areas": ["KYC", "Payments"],
  "risk_level": "HIGH",
  "risk_score": 85,
  "impact_factor": 9,
  "urgency_factor": 9,
  "penalty_factor": 7,
  "rationale": "...",
  "tasks": [
    { "title": "...", "description": "...", "owner": "Compliance Team", "deadline_days": 7 }
  ]
}
```

`risk_score = round(impact × urgency × penalty × 100 / 1000)`, clamped to 0–100. Level thresholds: `>=70` HIGH, `40–69` MEDIUM, `<40` LOW.

If `GEMINI_API_KEY` is unset, `ai.HeuristicAnalyzer` uses the same formula with keyword-derived factors — keeps the pipeline useful offline.

---

## Database Schema

- `regulations` — one row per circular, with a **unique `source_hash`** as the idempotency key.
- `impacts` — one row per (regulation, area); normalized so we can query "all HIGH-risk items touching KYC".
- `risks` — 1:1 with regulation; stores level + score + raw factors + rationale.
- `tasks` — many:1 to regulation; status enforced via CHECK constraint.
- `notifications` — audit trail of outbound emails.

Schema lives in `backend/internal/db/migrations/001_init.sql` and is embedded + applied automatically on server startup.

---

## Demo Script

1. `docker compose up -d postgres`
2. `cd backend && npm run seed`
3. `cd backend && npm run dev` in one terminal
4. `cd frontend && npm run dev` in another
5. Open `http://localhost:3000`
6. Browse: **Dashboard** → **Regulations** → **Tasks** → **Gap Analysis** → **Reports** → **Methodology**
7. Click **Synchronize sources** to simulate "new regulation detected" — the scraper will attempt RBI/SEBI live, fall back to mock fixtures if blocked, skip duplicates, and only emit new rows.
8. Change a task's status on the Tasks page — the dashboard KPIs update on refresh.

---

## Troubleshooting

### Dashboard shows many regulations that are not in the mock JSON

The UI reads **PostgreSQL**, not the fixture file. If you ever ran with **`USE_MOCK_SCRAPER=false`**, the DB filled with **live** RBI/SEBI rows; they stay until you delete them or use a fresh database. **`data/mock_regulations.json`** (or the built-in `MockItems()` fallback) only defines the URLs in that set — ingest updates those rows when their text changes; it does not remove old scraped rows.

To see **only** a clean mock dataset: use a new `DATABASE_URL` (new DB name) or truncate/drop tables, then run **`go run ./cmd/seed`** or ingest with **`USE_MOCK_SCRAPER=true`**.

### "UNSCORED" and empty "Top risks"

Risk badges need a row in **`risks`** (created after a **successful** ingest + AI pass for that regulation). Old rows that never got a risk, or failed ingest, show as unscored.

### Gemini `404` / `model … is not found`

The Generative Language API **retires or renames** models often. Set **`GEMINI_MODEL`** to a model your key supports (see [Gemini models](https://ai.google.dev/gemini-api/docs/models)). Defaults in this repo use **`gemini-2.0-flash`**. If your `.env` still has **`gemini-1.5-flash`**, update or remove that line so the default applies.

The server now uses **Gemini with automatic heuristic fallback**: if Gemini errors, ingest still completes and **emails can still send** (watch logs for `gemini_*_failed_using_heuristic`).

### `email_sent: 0` after ingest

Email runs only when **`SMTP_*`** and **`ALERT_RECIPIENTS`** are set **and** at least one item was **new** or **updated** (not all **unchanged**). If AI failed **before** fallback was added, nothing was persisted for that item — retry after pulling the latest code or fix **`GEMINI_MODEL`**.

---

## Scaling Notes (What I'd Do Next)

- Replace the `IF NOT EXISTS` migrations with `golang-migrate` + versioned tracking.
- Move ingestion to a durable queue (NATS / Redis Streams) so retries and rate limiting are first-class.
- Cache AI responses keyed by `source_hash` to survive reprocessing.
- Add Bayesian calibration on top of the model's risk scores using ground-truth outcomes.
- Swap SMTP for a transactional provider (SES / Resend) and add Slack/Teams webhooks via the `Notifier` interface.
- Add per-user team assignments, so `owner` in tasks becomes a real FK to a `teams` table.
- Implement role-based access control (RBAC) for multi-team compliance workflows.
- Add PDF export for Reports page deliverables.

---

## License

MIT
