import { useEffect, useState } from "react";
import type { DeviceStatus } from "./lib/api";
import { listDevices } from "./lib/api";
import { DeviceList } from "./components/DeviceList";
import { DeviceDetail } from "./components/DeviceDetail";

const POLL_MS = 5_000;

// useDevices polls GET /api/devices on an interval and exposes the latest
// snapshot. A manual refresh is also returned so UI actions that mutate
// state (upload, clear) can trigger an immediate re-read.
function useDevices() {
  const [devices, setDevices] = useState<DeviceStatus[]>([]);
  const [error, setError] = useState<string | null>(null);

  const refresh = async () => {
    try {
      setDevices(await listDevices());
      setError(null);
    } catch (e) {
      setError(String(e));
    }
  };

  useEffect(() => {
    refresh();
    const id = window.setInterval(refresh, POLL_MS);
    return () => window.clearInterval(id);
  }, []);

  return { devices, error, refresh, setDevices };
}

export default function App() {
  const { devices, error, refresh, setDevices } = useDevices();
  const [selected, setSelected] = useState<string | null>(null);

  // Auto-select the first device if nothing's chosen yet.
  useEffect(() => {
    if (!selected && devices.length > 0) setSelected(devices[0].mac);
  }, [devices, selected]);

  const current = devices.find((d) => d.mac === selected) ?? null;

  // When DeviceDetail does something that mutates state server-side, it
  // returns the new DeviceStatus; splice it into our cached list so the
  // sidebar and preview update immediately without waiting for the poll.
  const onChanged = (d: DeviceStatus) => {
    setDevices((prev) => prev.map((p) => (p.mac === d.mac ? d : p)));
    refresh();
  };

  return (
    <div className="app">
      <aside className="sidebar">
        <h1>
          <span>trml-go</span>
          <span className="sub">BYOS</span>
        </h1>
        <DeviceList devices={devices} selected={selected} onSelect={setSelected} />
        {error && <p style={{ color: "var(--danger)", fontSize: "0.8rem" }}>{error}</p>}
      </aside>
      <main className="main">
        {current
          ? <DeviceDetail device={current} onChanged={onChanged} />
          : <div className="empty">Select a device on the left.</div>}
      </main>
    </div>
  );
}
