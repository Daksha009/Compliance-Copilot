// Thin typed fetcher for the Go backend. Used by both Server and Client
// Components. `cache: "no-store"` keeps the dashboard live — adjust with ISR
// tags if you want deterministic caching.

export const API_BASE =
  process.env.NEXT_PUBLIC_API_BASE || "http://localhost:8080/api/v1";

export type RiskLevel = "LOW" | "MEDIUM" | "HIGH";
export type TaskStatus = "PENDING" | "IN_PROGRESS" | "COMPLETED";

export interface RegulationListItem {
  id: number;
  source: "RBI" | "SEBI";
  title: string;
  url: string;
  published_date?: string | null;
  summary: string;
  created_at: string;
  risk_level?: RiskLevel | "";
  risk_score?: number;
  affected_areas?: string[];
}

export interface Risk {
  id: number;
  regulation_id: number;
  risk_level: RiskLevel;
  risk_score: number;
  impact_factor: number;
  urgency_factor: number;
  penalty_factor: number;
  rationale?: string;
  created_at: string;
}

export interface Task {
  id: number;
  regulation_id: number;
  title: string;
  description: string;
  owner: string;
  deadline?: string | null;
  status: TaskStatus;
  created_at: string;
  updated_at: string;
}

export interface RegulationDetail extends RegulationListItem {
  source_hash: string;
  raw_excerpt?: string;
  ai_processed: boolean;
  affected_areas: string[];
  risk?: Risk;
  tasks: Task[];
}

export interface TaskListItem extends Task {
  regulation_title: string;
  regulation_source: string;
  risk_level?: string;
}

export interface Stats {
  total_regulations: number;
  high_risk_count: number;
  open_tasks: number;
  completed_tasks: number;
  by_source: Record<string, number>;
  by_risk: Record<string, number>;
}

async function http<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, {
    cache: "no-store",
    ...init,
    headers: { "Content-Type": "application/json", ...(init?.headers || {}) },
  });
  if (!res.ok) {
    const body = await res.text();
    throw new Error(`API ${path} failed (${res.status}): ${body}`);
  }
  return res.json() as Promise<T>;
}

export const api = {
  stats: () => http<Stats>("/stats"),
  listRegulations: (params: { limit?: number; offset?: number; source?: string } = {}) => {
    const q = new URLSearchParams();
    if (params.limit) q.set("limit", String(params.limit));
    if (params.offset) q.set("offset", String(params.offset));
    if (params.source) q.set("source", params.source);
    const qs = q.toString();
    return http<{ items: RegulationListItem[]; limit: number; offset: number }>(
      `/regulations${qs ? "?" + qs : ""}`
    );
  },
  topRisks: (limit = 6) =>
    http<{ items: RegulationListItem[] }>(`/regulations/top-risks?limit=${limit}`),
  getRegulation: (id: number | string) => http<RegulationDetail>(`/regulations/${id}`),
  listTasks: (status?: string) => {
    const qs = status ? `?status=${status}` : "";
    return http<{ items: TaskListItem[] }>(`/tasks${qs}`);
  },
  updateTask: (id: number, status: TaskStatus) =>
    http<Task>(`/tasks/${id}`, { method: "PATCH", body: JSON.stringify({ status }) }),
  runIngest: () =>
    http<{
      fetched: number;
      new: number;
      updated: number;
      unchanged: number;
      email_sent: number;
      failed: number;
    }>("/ingest/run", { method: "POST" }),
  gapAnalysis: () => http<GapAnalysis>("/gap-analysis"),
};

export interface GapArea {
  area: string;
  status: "Compliant" | "Partial" | "Non-Compliant";
  regulation_count: number;
  high_risk_count: number;
  open_tasks: number;
  completed_tasks: number;
  regulation_titles: string[];
}

export interface GapAnalysis {
  total_areas: number;
  compliant_areas: number;
  partial_areas: number;
  non_compliant_areas: number;
  coverage_percent: number;
  critical_gaps: number;
  areas: GapArea[];
}

