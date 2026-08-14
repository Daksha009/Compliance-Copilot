"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState, useTransition } from "react";
import { RiskBadge, SourceBadge } from "@/components/RiskBadge";
import { api, type TaskListItem, type TaskStatus } from "@/lib/api";
import { daysUntil, formatDate } from "@/lib/format";

const STATUSES: { value: TaskStatus; label: string }[] = [
  { value: "PENDING", label: "Pending" },
  { value: "IN_PROGRESS", label: "In progress" },
  { value: "COMPLETED", label: "Completed" },
];

export function TasksTable({
  initial,
  activeStatus,
}: {
  initial: TaskListItem[];
  activeStatus: string;
}) {
  const router = useRouter();
  const [rows, setRows] = useState<TaskListItem[]>(initial);
  const [pending, startTransition] = useTransition();
  const [errMsg, setErrMsg] = useState<string | null>(null);

  function setStatus(id: number, status: TaskStatus) {
    const previous = rows;

    setRows(rows.map((row) => (row.id === id ? { ...row, status } : row)));

    startTransition(async () => {
      try {
        await api.updateTask(id, status);
        router.refresh();
      } catch (error) {
        setErrMsg(error instanceof Error ? error.message : "Update failed");
        setRows(previous);
      }
    });
  }

  return (
    <div className="mt-5 space-y-4">
      {errMsg && (
        <div
          className="rounded-[1rem] border border-violet-400/25 bg-violet-950/35 px-4 py-3 text-sm text-violet-100/85"
          role="alert"
        >
          {errMsg}
        </div>
      )}

      {rows.length === 0 ? (
        <div className="rounded-[1.25rem] border border-violet-400/15 bg-[var(--surface-2)]/30 px-6 py-12 text-center">
          <p className="text-sm font-medium text-violet-100/85">No actions for this filter</p>
          <p className="mx-auto mt-2 max-w-md text-sm leading-relaxed text-violet-100/65">
            Adjust the status filter or review the regulatory register to confirm that remediation
            items have been generated for in-scope publications.
          </p>
          {activeStatus ? (
            <Link href="/tasks" className="btn-ghost mt-6 inline-flex text-sm">
              Show all actions
            </Link>
          ) : null}
        </div>
      ) : (
        <div className="overflow-hidden rounded-[1.35rem] border border-violet-400/15 bg-[var(--surface-2)]/35">
          <div className="hidden grid-cols-12 gap-4 border-b border-violet-400/15 bg-[var(--surface-2)]/45 px-6 py-3.5 text-[0.68rem] font-medium uppercase tracking-[0.22em] text-violet-200/80 lg:grid">
            <div className="col-span-5">Action</div>
            <div className="col-span-2">Publication</div>
            <div className="col-span-2">Owner</div>
            <div className="col-span-1">Due date</div>
            <div className="col-span-2">Disposition</div>
          </div>

          {rows.map((task) => {
            const days = daysUntil(task.deadline);

            return (
              <div
                key={task.id}
                className="grid grid-cols-1 gap-5 border-b border-violet-400/15 px-5 py-5 transition-colors duration-200 last:border-b-0 hover:bg-white/[0.03] lg:grid-cols-12 lg:items-center lg:px-6"
              >
                <div className="lg:col-span-5">
                  <div className="text-[0.68rem] font-medium uppercase tracking-[0.22em] text-violet-200/70 lg:hidden">
                    Action
                  </div>
                  <div className="mt-1 text-sm font-semibold tracking-[0.01em] text-white sm:text-[0.95rem]">
                    {task.title}
                  </div>
                  {task.description ? (
                    <div className="mt-2 max-w-2xl text-sm leading-7 text-violet-100/68">
                      {task.description}
                    </div>
                  ) : null}
                </div>

                <div className="lg:col-span-2">
                  <div className="text-[0.68rem] font-medium uppercase tracking-[0.22em] text-violet-200/70 lg:hidden">
                    Publication
                  </div>
                  <Link href={`/regulations/${task.regulation_id}`} className="mt-1 block">
                    <div className="flex flex-wrap items-center gap-2">
                      <SourceBadge source={task.regulation_source} />
                      {task.risk_level ? <RiskBadge level={task.risk_level} /> : null}
                    </div>
                    <div className="mt-2 line-clamp-2 text-sm leading-6 text-violet-100/78 transition-colors hover:text-white">
                      {task.regulation_title}
                    </div>
                  </Link>
                </div>

                <div className="lg:col-span-2">
                  <div className="text-[0.68rem] font-medium uppercase tracking-[0.22em] text-violet-200/70 lg:hidden">
                    Owner
                  </div>
                  <div className="mt-1 text-sm text-violet-100/90">{task.owner}</div>
                </div>

                <div className="lg:col-span-1">
                  <div className="text-[0.68rem] font-medium uppercase tracking-[0.22em] text-violet-200/70 lg:hidden">
                    Due date
                  </div>
                  <div className="mt-1 text-sm tabular-nums text-violet-100/90">
                    {formatDate(task.deadline)}
                  </div>
                  {typeof days === "number" ? (
                    <div className="mt-1 text-xs text-violet-100/60">
                      {days < 0 ? `${Math.abs(days)}d overdue` : `${days}d remaining`}
                    </div>
                  ) : null}
                </div>

                <div className="lg:col-span-2">
                  <div className="text-[0.68rem] font-medium uppercase tracking-[0.22em] text-violet-200/70 lg:hidden">
                    Disposition
                  </div>
                  <label className="sr-only" htmlFor={`task-status-${task.id}`}>
                    Status for {task.title}
                  </label>
                  <select
                    id={`task-status-${task.id}`}
                    value={task.status}
                    disabled={pending}
                    onChange={(event) => setStatus(task.id, event.target.value as TaskStatus)}
                    className="select-field mt-1 w-full lg:max-w-[11rem]"
                  >
                    {STATUSES.map((s) => (
                      <option key={s.value} value={s.value}>
                        {s.label}
                      </option>
                    ))}
                  </select>
                </div>
              </div>
            );
          })}
        </div>
      )}
    </div>
  );
}
