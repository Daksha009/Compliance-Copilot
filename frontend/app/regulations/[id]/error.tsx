"use client";

export default function RegulationDetailError({
  error,
  reset,
}: {
  error: Error & { digest?: string };
  reset: () => void;
}) {
  return (
    <div className="section-panel mx-auto max-w-2xl">
      <div className="eyebrow">Regulation</div>
      <h1 className="mt-3 font-display text-2xl text-white">Could not load this page</h1>
      <p className="mt-3 text-sm leading-7 text-violet-100/75">
        {error.message || "An unexpected error occurred. Check that the backend is running and try again."}
      </p>
      <button
        type="button"
        onClick={reset}
        className="btn-primary mt-6"
      >
        Try again
      </button>
    </div>
  );
}
