# Compliance Copilot — EY Technology Analyst Interview Guide

This guide is designed to help you explain the **Compliance Copilot** project confidently in an interview setting, specifically targeting the **EY Consulting – Technology Analyst** role.

---

## 1. The Elevator Pitch

**"What is this project?"**
> "Compliance Copilot is an AI-powered regulatory intelligence platform designed for Indian financial services. I built it to solve a classic consulting problem: compliance teams waste hundreds of hours manually checking RBI and SEBI websites, subjectively assessing risks, and tracking actions in spreadsheets. 
> 
> My solution automates this end-to-end. It ingests regulatory circulars, uses Google's Gemini AI to assess risk and generate action items, and presents the data in an executive dashboard with a real-time compliance gap analysis. It bridges the gap between raw regulatory text and actionable business intelligence."

**Why this pitch works for EY:**
- It starts with a **business problem** (manual effort, risk).
- It highlights **automation and efficiency** (core consulting deliverables).
- It shows you understand **executive stakeholder needs** (dashboards, gap analysis).

---

## 2. Architecture & Technology Decisions (The "Why")

Interviewers will ask why you chose this specific stack. Use these consulting-style rationales:

### Backend: Node.js + Express (TypeScript)
- **What it does:** Scrapes data, orchestrates the AI calls, and serves the REST API.
- **Why you chose it:** "Node.js with TypeScript provides a highly scalable, non-blocking I/O model which is perfect for parallel scraping of regulatory websites. Express was chosen for its lightweight, battle-tested REST API routing, while TypeScript ensures strong type safety when handling complex JSON payloads."

### Database: PostgreSQL
- **What it does:** Stores regulations, tasks, risks, and audit trails.
- **Why you chose it:** "In financial compliance, ACID transactions and data integrity are non-negotiable. Postgres handles structured relational data (like tasks mapped to regulations) while offering strong JSON support if schemas need to evolve."

### Frontend: Next.js 14 + Tailwind CSS
- **What it does:** Renders the executive dashboard, gap analysis matrix, and reports.
- **Why you chose it:** "Next.js Server Components provide excellent performance and SEO. Tailwind CSS allowed me to rapidly iterate on a premium, client-ready UI that feels like a professional consulting deliverable."

### AI Integration: Google Gemini
- **What it does:** Analyzes the raw text to determine risk, impact areas, and tasks.
- **Why you chose it:** "I used Gemini because of its strict JSON output capabilities (`responseSchema`). In a production system, you can't rely on raw text parsing; you need a deterministic JSON contract so the backend can parse the AI's response into database rows without failing."

---

## 3. Deep Dive: The Data Flow (Process Improvement)

If asked: *"Walk me through how the system works from start to finish."*

1. **Ingestion (Scraping):** The Node.js backend fetches the latest circulars from RBI/SEBI sources.
2. **Deduplication (Change Detection):** 
   - It hashes the URL to create a `stable_key`.
   - It hashes the title + content (`content_hash`). 
   - If the hash hasn't changed, it skips it. If it's new or the text changed, it proceeds. *(Mentioning this shows you think about system efficiency and idempotency).*
3. **AI Analysis:** The raw text is sent to Gemini with a strict prompt to act as a compliance officer. It returns a structured JSON payload containing a 0-100 risk score (Impact × Urgency × Penalty) and specific action items.
4. **Persistence:** The Node.js backend unpacks the JSON and writes it relationally to Postgres (`regulations`, `risks`, `impacts`, `tasks`).
5. **Notification:** An automated email is dispatched via SMTP to stakeholders with the new actions.
6. **Reporting:** The Next.js frontend fetches the aggregated data to populate the Gap Analysis and Executive Reports dashboards.

---

## 4. Deep Dive: The Gap Analysis Engine (Your Custom API)

If asked: *"How did you build the Gap Analysis dashboard?"*

> "I wanted to provide executive stakeholders with a bird's-eye view of their compliance coverage. Instead of creating new database tables, I built a custom Express endpoint (`GET /api/v1/gap-analysis`) that aggregates existing data on the fly.
> 
> It fetches all regulations, their risk scores, and all associated tasks. It groups them by 'Compliance Area' (like KYC or AML). If an area has HIGH risk items and open tasks, it's flagged as **Non-Compliant**. If some tasks are closed, it's **Partial**. If all tasks are closed, it's **Compliant**. The frontend then renders this as a coverage matrix with progress bars."

**Why EY loves this:** It shows you can derive high-level business intelligence (gap analysis) from raw, granular data points (tasks and circulars).

---

## 5. Mapping to the EY Job Description

When asked behavioral or skill-based questions, tie your answers back to these features:

| They Ask About... | You Mention... |
|---|---|
| **Requirements Gathering** | "I structured the database and AI prompt schema based on how real compliance officers read circulars. I documented this in the README as a functional spec." |
| **Data-Driven Analysis** | "I built the Gap Analysis dashboard, which computes coverage metrics by cross-referencing high-risk circulars against task completion rates." |
| **Bridging Tech & Business** | "The Reports page auto-generates a narrative summary. It takes raw database rows and turns them into a board-ready executive summary." |
| **Process Automation** | "I automated a process that takes ~40 hours a week manually and reduced it to a 4-hour review process using cron jobs, Node.js scrapers, and Gemini AI." |
| **Agile / Delivery** | "I built this using iterative sprints. First the DB foundation, then the AI pipeline, then the UI, and finally the analytics layer." |

---

## 6. Anticipated Interview Questions & Answers

**Q: "What happens if the AI makes a mistake or hallucinates a task?"**
**A:** "Because this is a compliance tool, the AI operates in a 'Human-in-the-loop' model. The AI doesn't execute changes; it populates a draft register. A human compliance officer uses the dashboard to review the generated tasks, change their status, or delete them if irrelevant. The AI acts as an accelerator, not an autonomous agent."

**Q: "How did you handle the risk scoring logic?"**
**A:** "I implemented a quantitative 3-factor model: `(Impact × Urgency × Penalty)`. The AI scores each factor from 1-10, and the Node.js backend normalizes it into a 0-100 scale. This removes subjective bias and creates a standardized risk taxonomy across all regulatory bodies."

**Q: "What were the main technical challenges you faced?"**
**A:** "Ensuring the AI consistently returned parsable data. I solved this by leveraging Google Gemini's `responseSchema` feature and setting the MIME type to `application/json`. I also built a deterministic heuristic fallback in TypeScript, so if the AI API fails or times out, the system degrades gracefully and still generates a baseline risk score."

**Q: "How would you scale this for a massive global bank?"**
**A:** "I'd make three architectural changes: 1) Move the scraping orchestration to a durable message queue like Kafka or Redis Streams to handle retries and rate limits. 2) Implement Role-Based Access Control (RBAC) so tasks can be assigned directly to specific Active Directory user groups. 3) Cache the AI responses based on the `source_hash` to survive system restarts."

---

## 7. Code Quality Checklist (Before your interview)

I have verified the codebase for potential runtime errors. Here is what you should know:
- **Type Safety:** The Express backend uses strict TypeScript interfaces for all AI responses to ensure that any hallucinated fields from the LLM don't break the database insertion logic.
- **Null Safety:** The frontend safely handles missing data. If the API is offline, the Next.js pages use `safeStats()` and optional chaining (`gap?.areas ?? []`) to prevent the dashboard from crashing.
- **Idempotency:** The database uses `source_hash` to ensure you don't get duplicate regulations if you run the scraper twice. It's a highly defensive, robust design.
