import type { DeviceStatus } from "../lib/api";

type Props = {
  devices: DeviceStatus[];
  selected: string | null;
  onSelect: (mac: string) => void;
};

function formatRelative(ts: string): string {
  if (!ts || ts.startsWith("0001")) return "never";
  const d = new Date(ts);
  const s = Math.round((Date.now() - d.getTime()) / 1000);
  if (s < 60) return `${s}s ago`;
  if (s < 3600) return `${Math.round(s / 60)}m ago`;
  return `${Math.round(s / 3600)}h ago`;
}

export function DeviceList({ devices, selected, onSelect }: Props) {
  if (devices.length === 0) {
    return <p style={{ color: "var(--text-dim)", fontSize: "0.85rem" }}>No devices seen yet. Point your TRMNL at this server.</p>;
  }
  return (
    <ul className="devlist">
      {devices.map((d) => (
        <li
          key={d.mac}
          className={d.mac === selected ? "active" : ""}
          onClick={() => onSelect(d.mac)}
        >
          <span className="mac">{d.friendly_id || d.mac}</span>
          <span className="meta">
            {d.has_custom_image ? "● custom" : "○ dynamic"} · seen {formatRelative(d.last_seen)}
          </span>
        </li>
      ))}
    </ul>
  );
}
