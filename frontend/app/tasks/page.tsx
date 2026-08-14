import Link from "next/link";
import { Reveal } from "@/components/Reveal";
import { StatCard } from "@/components/StatCard";
import { api } from "@/lib/api";
import { TasksTable } from "./TasksTable";

export const metadata = { title: "Tasks · Compliance Copilot" };

export default async function TasksPage({
  searchParams,
}: {
  searchParams: { status?: string };
}) {
  const status = (searchParams.status || "").toUpperCase();
  const [data, stats] = await Promise.all([
    api.listTasks(status || undefined),
    safeStats(),
  ]);

  const filterSummary =
    status === "PENDING"
      ? "Awaiting assignment or start"
      : status === "IN_PROGRESS"
        ? "Active workstreams"
        : status === "COMPLETED"
          ? "Closed items only"
          : "All statuses";

  return (
    <div className="space-y-4 pt-2">
      
      <Reveal className="section-panel p-5 sm:p-6" delay={0.08}>
        <div className="flex flex-col gap-5 border-b border-violet-400/15 pb-5 lg:flex-row lg:items-end lg:justify-between">
          <div>
            <div className="eyebrow">Directory</div>
            <h2 className="mt-2.5 font-display text-2xl text-white sm:text-[1.75rem]">
              Action index
            </h2>
            <p className="mt-1.5 max-w-xl text-sm leading-7 text-violet-100/70">
              Rows reflect the active status filter. Status changes are written to the register
              immediately and may be audited downstream.
            </p>
          </div>

          <nav
            className="flex flex-wrap gap-1.5 rounded-[1.25rem] border border-violet-400/15 bg-[var(--surface-2)]/50 p-1.5"
            aria-label="Filter by task status"
          >
            <FilterPill label="All" href="/tasks" active={!status} />
            <FilterPill label="Pending" href="/tasks?status=PENDING" active={status === "PENDING"} />
            <FilterPill
              label="In progress"
              href="/tasks?status=IN_PROGRESS"
              active={status === "IN_PROGRESS"}
            />
            <FilterPill
              label="Completed"
              href="/tasks?status=COMPLETED"
              active={status === "COMPLETED"}
            />
          </nav>
        </div>

        <TasksTable initial={data.items} activeStatus={status} />
      </Reveal>
    </div>
  );
}

async function safeStats() {
  try {
    return await api.stats();
  } catch {
    return null;
  }
}

function FilterPill({ label, href, active }: { label: string; href: string; active: boolean }) {
  return (
    <Link
      href={href}
      className={
        active
          ? "nav-pill nav-pill-active px-4 py-2 text-sm"
          : "nav-pill px-4 py-2 text-sm text-violet-100/80 hover:text-white"
      }
    >
      {label}
    </Link>
  );
}
