import { useEffect, useState } from "react";

type Props = {
  value: number;
  onCommit: (seconds: number) => Promise<void>;
  disabled?: boolean;
};

// Quick presets cover the common use cases — testing, minutely dashboard,
// half-hour photo frame, hourly. Custom entry still works for anything else.
const PRESETS: { label: string; seconds: number }[] = [
  { label: "30s", seconds: 30 },
  { label: "1m", seconds: 60 },
  { label: "5m", seconds: 300 },
  { label: "15m", seconds: 900 },
  { label: "1h", seconds: 3600 },
];

export function RefreshRateField({ value, onCommit, disabled }: Props) {
  const [draft, setDraft] = useState(String(value));
  const [saving, setSaving] = useState(false);

  // Keep local draft in sync when the authoritative value changes from
  // outside (e.g. after another client updates it, or the poll returns).
  useEffect(() => {
    setDraft(String(value));
  }, [value]);

  const commit = async (seconds: number) => {
    if (seconds === value) return;
    setSaving(true);
    try { await onCommit(seconds); }
    finally { setSaving(false); }
  };

  const submitCustom = async (e: React.FormEvent) => {
    e.preventDefault();
    const n = Math.round(Number(draft));
    if (!Number.isFinite(n) || n < 15 || n > 3600) {
      alert("Refresh interval must be between 15 and 3600 seconds.");
      return;
    }
    await commit(n);
  };

  return (
    <div>
      <div className="row" style={{ flexWrap: "wrap", gap: 4 }}>
        {PRESETS.map((p) => (
          <button
            key={p.seconds}
            onClick={() => commit(p.seconds)}
            disabled={disabled || saving}
            className={p.seconds === value ? "primary" : ""}
            style={{ padding: "0.25rem 0.55rem", fontSize: "0.8rem" }}
          >
            {p.label}
          </button>
        ))}
      </div>
      <form onSubmit={submitCustom} className="row" style={{ marginTop: "0.35rem" }}>
        <input
          type="number"
          min={15}
          max={3600}
          value={draft}
          onChange={(e) => setDraft(e.target.value)}
          style={{ width: "5.5rem" }}
          disabled={disabled || saving}
        />
        <span style={{ color: "var(--text-dim)", fontSize: "0.8rem" }}>seconds</span>
        <button type="submit" disabled={disabled || saving || Number(draft) === value}>
          Save
        </button>
      </form>
    </div>
  );
}
