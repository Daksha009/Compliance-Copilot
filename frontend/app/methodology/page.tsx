"use client";

import { Reveal } from "@/components/Reveal";

export default function MethodologyPage() {
  return (
    <div className="space-y-4 pt-2">
      {/* Hero */}
      <Reveal className="section-panel panel-purple p-5 sm:p-8" delay={0.04}>
        <div data-reveal-item>
          <div className="eyebrow text-violet-100/80">Approach</div>
          <h1 className="mt-2.5 max-w-3xl font-display text-[2.1rem] leading-tight text-white sm:text-[2.65rem]">
            Solution methodology
          </h1>
          <p className="mt-3 max-w-2xl text-sm leading-7 text-violet-100/85 sm:text-[0.95rem]">
            This platform was designed and delivered using an Agile methodology, iterating from
            domain research through solution design, implementation, and continuous improvement.
            Each sprint focused on delivering measurable business value while maintaining technical excellence.
          </p>
        </div>
      </Reveal>

      {/* Process Flow */}
      <Reveal className="section-panel p-5 sm:p-6" delay={0.08}>
        <section>
          <div data-reveal-item className="eyebrow">Pipeline</div>
          <h2 data-reveal-item className="mt-2.5 font-display text-2xl text-white sm:text-[1.75rem]">
            Automated compliance pipeline
          </h2>
          <p data-reveal-item className="mt-1.5 max-w-xl text-sm leading-7 text-violet-100/70">
            End-to-end data flow from regulatory source to stakeholder notification
          </p>

          <div className="mt-6 grid gap-3 md:grid-cols-2 xl:grid-cols-3">
            {PIPELINE_STEPS.map((step, i) => (
              <div
                key={step.title}
                data-reveal-item
                className="process-step card p-5 transition-all duration-300 hover:-translate-y-1 hover:bg-[var(--surface-2)]"
              >
                <div className="flex items-start gap-4">
                  <div className="flex h-10 w-10 shrink-0 items-center justify-center rounded-2xl bg-violet-500/20 text-lg font-bold text-violet-300">
                    {i + 1}
                  </div>
                  <div>
                    <div className="text-sm font-semibold text-white">{step.title}</div>
                    <p className="mt-1.5 text-sm leading-6 text-violet-100/65">{step.description}</p>
                    <div className="mt-3 flex flex-wrap gap-1.5">
                      {step.tags.map((tag) => (
                        <span key={tag} className="chip">{tag}</span>
                      ))}
                    </div>
                  </div>
                </div>
              </div>
            ))}
          </div>
        </section>
      </Reveal>

      {/* Before / After */}
      <Reveal className="grid gap-3 lg:grid-cols-2" delay={0.12}>
        <section data-reveal-item className="section-panel p-5 sm:p-6">
          <div className="flex items-center gap-2">
            <span className="badge badge-muted">Before</span>
            <div className="eyebrow">Manual process</div>
          </div>
          <h2 className="mt-3 font-display text-xl text-white sm:text-[1.35rem]">
            Traditional compliance workflow
          </h2>

          <div className="mt-5 space-y-3">
            {BEFORE_STEPS.map((step) => (
              <div key={step.label} className="flex items-start gap-3 rounded-xl border border-red-500/15 bg-red-950/10 px-4 py-3">
                <span className="mt-0.5 text-red-400" aria-hidden="true">✕</span>
                <div>
                  <div className="text-sm font-medium text-violet-100/90">{step.label}</div>
                  <div className="mt-0.5 text-xs text-violet-100/55">{step.detail}</div>
                </div>
              </div>
            ))}
          </div>

          <div className="mt-5 rounded-xl border border-red-500/20 bg-red-950/15 px-4 py-3 text-center">
            <div className="text-2xl font-bold text-red-300">~40 hrs/week</div>
            <div className="mt-1 text-xs text-red-400/70">Estimated manual effort for compliance team</div>
          </div>
        </section>

        <section data-reveal-item className="section-panel p-5 sm:p-6">
          <div className="flex items-center gap-2">
            <span className="badge badge-low">After</span>
            <div className="eyebrow">Automated process</div>
          </div>
          <h2 className="mt-3 font-display text-xl text-white sm:text-[1.35rem]">
            AI-powered compliance pipeline
          </h2>

          <div className="mt-5 space-y-3">
            {AFTER_STEPS.map((step) => (
              <div key={step.label} className="flex items-start gap-3 rounded-xl border border-emerald-500/15 bg-emerald-950/10 px-4 py-3">
                <span className="mt-0.5 text-emerald-400" aria-hidden="true">✓</span>
                <div>
                  <div className="text-sm font-medium text-violet-100/90">{step.label}</div>
                  <div className="mt-0.5 text-xs text-violet-100/55">{step.detail}</div>
                </div>
              </div>
            ))}
          </div>

          <div className="mt-5 rounded-xl border border-emerald-500/20 bg-emerald-950/15 px-4 py-3 text-center">
            <div className="text-2xl font-bold text-emerald-300">~4 hrs/week</div>
            <div className="mt-1 text-xs text-emerald-400/70">Review + exception handling only</div>
          </div>
        </section>
      </Reveal>

      {/* Technology Stack */}
      <Reveal className="section-panel p-5 sm:p-6" delay={0.14}>
        <section>
          <div data-reveal-item className="eyebrow">Stack</div>
          <h2 data-reveal-item className="mt-2.5 font-display text-2xl text-white sm:text-[1.75rem]">
            Technology decisions
          </h2>
          <p data-reveal-item className="mt-1.5 max-w-xl text-sm leading-7 text-violet-100/70">
            Each technology was selected based on fit-for-purpose evaluation, balancing performance,
            developer experience, and enterprise readiness.
          </p>

          <div className="mt-6 grid gap-3 sm:grid-cols-2 xl:grid-cols-3">
            {TECH_STACK.map((tech) => (
              <div key={tech.name} data-reveal-item className="card p-5 transition-all duration-300 hover:-translate-y-1 hover:bg-[var(--surface-2)]">
                <div className="flex items-center gap-3">
                  <div className={`flex h-10 w-10 shrink-0 items-center justify-center rounded-2xl ${tech.bgColor} text-lg`}>
                    {tech.icon}
                  </div>
                  <div>
                    <div className="text-sm font-semibold text-white">{tech.name}</div>
                    <div className="text-xs text-violet-100/50">{tech.category}</div>
                  </div>
                </div>
                <p className="mt-3 text-sm leading-6 text-violet-100/65">{tech.rationale}</p>
              </div>
            ))}
          </div>
        </section>
      </Reveal>

      {/* Agile Delivery */}
      <Reveal className="section-panel p-5 sm:p-6" delay={0.16}>
        <section>
          <div data-reveal-item className="eyebrow">Delivery</div>
          <h2 data-reveal-item className="mt-2.5 font-display text-2xl text-white sm:text-[1.75rem]">
            Agile delivery model
          </h2>
          <p data-reveal-item className="mt-1.5 max-w-xl text-sm leading-7 text-violet-100/70">
            Iterative sprint-based delivery ensuring continuous feedback and incremental value
          </p>

          <div className="mt-6 grid gap-3 md:grid-cols-2 xl:grid-cols-4">
            {SPRINTS.map((sprint) => (
              <div key={sprint.name} data-reveal-item className="card p-5">
                <div className="flex items-center gap-2">
                  <span className={`badge ${sprint.status === "Completed" ? "badge-low" : "badge-muted"}`}>
                    {sprint.status}
                  </span>
                </div>
                <div className="mt-3 text-sm font-semibold text-white">{sprint.name}</div>
                <div className="mt-1 text-xs text-violet-100/50">{sprint.focus}</div>
                <ul className="mt-3 space-y-1.5">
                  {sprint.deliverables.map((d) => (
                    <li key={d} className="flex items-start gap-2 text-xs leading-5 text-violet-100/65">
                      <span className="mt-1.5 h-1 w-1 shrink-0 rounded-full bg-violet-400/50" />
                      {d}
                    </li>
                  ))}
                </ul>
              </div>
            ))}
          </div>
        </section>
      </Reveal>

      {/* Skills Mapping */}
      <Reveal className="section-panel p-5 sm:p-6" delay={0.18}>
        <section>
          <div data-reveal-item className="eyebrow">Alignment</div>
          <h2 data-reveal-item className="mt-2.5 font-display text-2xl text-white sm:text-[1.75rem]">
            Consulting competency mapping
          </h2>
          <p data-reveal-item className="mt-1.5 max-w-xl text-sm leading-7 text-violet-100/70">
            How each feature demonstrates core consulting technology analyst competencies
          </p>

          <div className="mt-6 overflow-hidden rounded-[1.35rem] border border-violet-400/15 bg-[var(--surface-2)]/35">
            <div className="hidden grid-cols-2 gap-4 border-b border-violet-400/15 bg-[var(--surface-2)]/45 px-6 py-3.5 text-[0.68rem] font-medium uppercase tracking-[0.22em] text-violet-200/80 lg:grid">
              <div>Competency</div>
              <div>Demonstrated By</div>
            </div>

            {SKILL_MAP.map((row) => (
              <div key={row.skill} className="grid grid-cols-1 gap-3 border-b border-violet-400/15 px-5 py-4 last:border-b-0 hover:bg-white/[0.02] lg:grid-cols-2 lg:px-6">
                <div className="text-sm font-medium text-white">{row.skill}</div>
                <div className="text-sm leading-6 text-violet-100/70">{row.demo}</div>
              </div>
            ))}
          </div>
        </section>
      </Reveal>
    </div>
  );
}

const PIPELINE_STEPS = [
  {
    title: "Regulatory scraping",
    description: "Automated ingestion of circulars from RBI and SEBI websites with configurable mock fixtures for development.",
    tags: ["Go", "HTTP", "Mock fixtures"],
  },
  {
    title: "Deduplication",
    description: "Content hashing (SHA-256) compares title + excerpt to detect new publications and textual changes to existing circulars.",
    tags: ["SHA-256", "Idempotent", "Delta detection"],
  },
  {
    title: "AI analysis",
    description: "Google Gemini produces structured JSON with risk scores, affected areas, rationale, and recommended action items.",
    tags: ["Gemini", "Structured JSON", "Heuristic fallback"],
  },
  {
    title: "Risk scoring",
    description: "Three-factor model (Impact × Urgency × Penalty) produces a 0–100 risk score with automatic HIGH/MEDIUM/LOW classification.",
    tags: ["Quantitative", "3-factor model", "Calibrated"],
  },
  {
    title: "Task generation",
    description: "AI-recommended action items with ownership, descriptions, and deadline projections are persisted to the task register.",
    tags: ["Auto-generated", "Owner assignment", "Deadlines"],
  },
  {
    title: "Stakeholder alerts",
    description: "HTML email notifications dispatched to configured recipients with team-level impact summaries and action deadlines.",
    tags: ["SMTP", "HTML email", "Team-mapped"],
  },
];

const BEFORE_STEPS = [
  { label: "Manual website monitoring", detail: "Compliance officers check RBI/SEBI sites daily" },
  { label: "Subjective risk assessment", detail: "Risk determined by individual judgment, no scoring model" },
  { label: "Email-based task assignment", detail: "Action items distributed via ad hoc email chains" },
  { label: "Spreadsheet tracking", detail: "Task status tracked in shared Excel files" },
  { label: "No change detection", detail: "Updates to existing circulars often missed entirely" },
];

const AFTER_STEPS = [
  { label: "Automated scraping pipeline", detail: "New circulars detected and processed within minutes" },
  { label: "AI-powered risk scoring", detail: "Quantitative 3-factor model with consistent calibration" },
  { label: "Automated task generation", detail: "Action items with owners and deadlines created by AI" },
  { label: "Centralized dashboard", detail: "Single source of truth with real-time KPIs" },
  { label: "Content hash change detection", detail: "Textual changes trigger re-analysis and delta alerts" },
];

const TECH_STACK = [
  {
    name: "Go 1.22",
    category: "Backend Runtime",
    icon: "🔷",
    bgColor: "bg-cyan-500/20",
    rationale: "High-concurrency runtime ideal for parallel scraping and API serving. Single binary deployment simplifies operations.",
  },
  {
    name: "Gin Framework",
    category: "HTTP Framework",
    icon: "⚡",
    bgColor: "bg-yellow-500/20",
    rationale: "Lightweight, battle-tested HTTP framework with middleware support. Minimal overhead for REST API patterns.",
  },
  {
    name: "PostgreSQL 16",
    category: "Database",
    icon: "🐘",
    bgColor: "bg-blue-500/20",
    rationale: "ACID compliance critical for regulatory audit trails. Rich query capabilities with JSON support for flexible reporting.",
  },
  {
    name: "Google Gemini",
    category: "AI / LLM",
    icon: "🤖",
    bgColor: "bg-purple-500/20",
    rationale: "Structured JSON output via responseSchema eliminates parsing uncertainty. Automatic heuristic fallback ensures pipeline reliability.",
  },
  {
    name: "Next.js 14",
    category: "Frontend Framework",
    icon: "▲",
    bgColor: "bg-neutral-500/20",
    rationale: "Server Components for dashboard performance. App Router provides clean file-based routing with streaming support.",
  },
  {
    name: "Docker",
    category: "Infrastructure",
    icon: "🐳",
    bgColor: "bg-sky-500/20",
    rationale: "Containerized database for consistent development environments. Cloud-ready architecture for production deployment.",
  },
];

const SPRINTS = [
  {
    name: "Sprint 1 — Foundation",
    focus: "Domain research & data modeling",
    status: "Completed",
    deliverables: [
      "RBI/SEBI domain analysis",
      "Database schema design",
      "Embedded SQL migrations",
      "Environment configuration",
    ],
  },
  {
    name: "Sprint 2 — Core Pipeline",
    focus: "Ingestion & AI analysis",
    status: "Completed",
    deliverables: [
      "Scraper implementation",
      "Gemini AI integration",
      "Content hashing & dedup",
      "Heuristic fallback analyzer",
    ],
  },
  {
    name: "Sprint 3 — Dashboard",
    focus: "API & user interface",
    status: "Completed",
    deliverables: [
      "REST API with Gin",
      "Next.js dashboard",
      "KPI stat cards",
      "Task management UI",
    ],
  },
  {
    name: "Sprint 4 — Intelligence",
    focus: "Analytics & reporting",
    status: "Completed",
    deliverables: [
      "Gap Analysis dashboard",
      "Executive Reports page",
      "Email notification pipeline",
      "Methodology documentation",
    ],
  },
];

const SKILL_MAP = [
  { skill: "Requirements Gathering & Documentation", demo: "Structured data models, AI prompt schema, README as functional spec" },
  { skill: "Solution Design & Delivery", demo: "Modular architecture with DI, composable services, iterative sprint delivery" },
  { skill: "Bridging Business & IT", demo: "Executive reports, gap analysis, consulting-language documentation" },
  { skill: "Testing & Quality Assurance", demo: "Task status lifecycle (UAT analog), content hash validation, fallback testing" },
  { skill: "Process Improvement & Automation", demo: "Manual → automated pipeline, 90% effort reduction, AI-driven analysis" },
  { skill: "Analytical & Problem-Solving", demo: "Quantitative risk model, compliance gap matrix, data-driven KPIs" },
  { skill: "Technical Literacy", demo: "Go microservice, Gemini AI, Docker, PostgreSQL, Next.js, TypeScript" },
  { skill: "Communication", demo: "Board-ready reports, professional dashboard design, stakeholder email alerts" },
  { skill: "Agile Methodology", demo: "Sprint-based delivery model, backlog prioritization, iterative improvement" },
];
