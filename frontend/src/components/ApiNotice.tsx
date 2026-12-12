/** Shown in place of a data section when the backend can't be reached. */
export function ApiNotice({ className = "", dark = false }: { className?: string; dark?: boolean }) {
  return (
    <div
      role="status"
      className={`grid place-items-center rounded-[18px] border border-dashed p-6 text-center text-[15px] ${
        dark ? "border-navy-line text-white/70" : "border-line text-muted"
      } ${className}`}
    >
      This section couldn&apos;t load right now. Please refresh in a moment.
    </div>
  );
}
