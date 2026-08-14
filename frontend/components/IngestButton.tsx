"use client";

import { useRouter } from "next/navigation";
import { useState, useTransition, useRef } from "react";
import { api } from "@/lib/api";

export function IngestButton() {
  const router = useRouter();
  const [loading, setLoading] = useState(false);
  const [result, setResult] = useState<string | null>(null);
  const [isPending, startTransition] = useTransition();
  const runTokenRef = useRef(0);
  const outputKeyRef = useRef(0);

  const busy = loading || isPending;

  async function run() {
    const token = ++runTokenRef.current;
    setResult(null);
    setLoading(true);

    try {
      const response = await api.runIngest();
      if (runTokenRef.current !== token) return;

      outputKeyRef.current += 1;
      setResult(formatSyncSummary(response));

      requestAnimationFrame(() => {
        startTransition(() => {
          router.refresh();
        });
      });
    } catch (error: unknown) {
      if (runTokenRef.current !== token) return;
      outputKeyRef.current += 1;
      setResult(
        error instanceof Error
          ? error.message
          : "Synchronization could not be completed. Verify the API is available."
      );
    } finally {
      if (runTokenRef.current === token) {
        setLoading(false);
      }
    }
  }

  return (
    <div className="rounded-[1.35rem] border border-white/15 bg-black/10 p-3 sm:min-w-[22rem]">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <button
          type="button"
          className="btn-primary min-w-[12rem] justify-center px-5 py-2.5 transition-[opacity,transform] duration-200 ease-out disabled:scale-[0.99]"
          onClick={run}
          disabled={busy}
          aria-busy={busy}
        >
          {busy ? (
            <>
              <Spinner />
              Synchronizing…
            </>
          ) : (
            <>
              <PlayIcon />
              Synchronize sources
            </>
          )}
        </button>
        <p className="px-1 text-xs leading-relaxed text-violet-100/75 sm:max-w-[14rem] sm:text-right">
          Retrieves the latest regulatory feed, updates the register, and queues notifications where
          configured.
        </p>
      </div>

      <div
        className="grid transition-[grid-template-rows] duration-300 ease-[cubic-bezier(0.22,1,0.36,1)]"
        style={{ gridTemplateRows: result ? "1fr" : "0fr" }}
      >
        <div className="min-h-0 overflow-hidden">
          {result && (
            <output
              key={outputKeyRef.current}
              aria-live="polite"
              className="ingest-status-enter mt-3 block rounded-xl border border-white/12 bg-black/15 px-3 py-2.5 text-left text-xs leading-relaxed text-violet-100/90"
            >
              {result}
            </output>
          )}
        </div>
      </div>
    </div>
  );
}

function formatSyncSummary(r: {
  fetched: number;
  new: number;
  updated: number;
  unchanged: number;
  email_sent: number;
  failed: number;
}) {
  const parts = [
    `Processed ${r.fetched} record${r.fetched === 1 ? "" : "s"}`,
    `${r.new} new`,
    `${r.updated} updated`,
    `${r.unchanged} unchanged`,
    `${r.email_sent} notification${r.email_sent === 1 ? "" : "s"} dispatched`,
  ];
  if (r.failed > 0) {
    parts.push(`${r.failed} item${r.failed === 1 ? "" : "s"} failed`);
  }
  return parts.join(" · ") + ".";
}

function PlayIcon() {
  return (
    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" aria-hidden="true">
      <path d="M6 4l14 8-14 8V4z" fill="currentColor" />
    </svg>
  );
}

function Spinner() {
  return (
    <svg width="14" height="14" viewBox="0 0 24 24" className="animate-spin" aria-hidden="true">
      <circle cx="12" cy="12" r="9" stroke="currentColor" strokeWidth="3" strokeOpacity="0.25" />
      <path
        d="M21 12a9 9 0 0 0-9-9"
        stroke="currentColor"
        strokeWidth="3"
        strokeLinecap="round"
      />
    </svg>
  );
}
