export function RiskBadge({ level, score }: { level?: string | null; score?: number | null }) {
  if (!level) return <span className="badge badge-muted">Unscored</span>;

  const cls =
    level === "HIGH" ? "badge-high" : level === "MEDIUM" ? "badge-medium" : "badge-low";

  return (
    <span className={`badge ${cls}`}>
      <Dot />
      {level}
      {typeof score === "number" && score > 0 ? ` ${score}` : ""}
    </span>
  );
}

function Dot() {
  return <span className="h-1.5 w-1.5 rounded-full bg-violet-200" />;
}

export function SourceBadge({ source }: { source: string }) {
  return (
    <span
      className="badge border"
      style={{
        backgroundColor: source === "RBI" ? "rgba(124, 58, 237, 0.18)" : "var(--surface-2)",
        color: "var(--text)",
      }}
    >
      {source}
    </span>
  );
}
