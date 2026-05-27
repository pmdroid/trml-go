import { useState } from "react";
import type { DeviceStatus } from "../lib/api";
import { clearImage, previewUrl, putImage, setRefreshRate } from "../lib/api";
import { UploadDrop } from "./UploadDrop";
import { RefreshRateField } from "./RefreshRateField";

type Props = {
  device: DeviceStatus;
  onChanged: (d: DeviceStatus) => void;
};

function fmtDate(s: string): string {
  if (!s || s.startsWith("0001")) return "—";
  return new Date(s).toLocaleString();
}

export function DeviceDetail({ device, onChanged }: Props) {
  const [busy, setBusy] = useState(false);

  const wrap = async (fn: () => Promise<DeviceStatus>) => {
    setBusy(true);
    try {
      const d = await fn();
      onChanged(d);
    } catch (e) {
      alert(String(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="detail">
      <header>
        <div>
          <h2>{device.mac}</h2>
          <span className="friendly">{device.friendly_id}</span>
        </div>
        <button
          className="danger"
          disabled={busy || !device.has_custom_image}
          onClick={() => wrap(() => clearImage(device.mac))}
        >
          Clear custom image
        </button>
      </header>

      <div className="grid">
        <img
          key={device.custom_image_at ?? device.last_seen}
          className="preview"
          src={previewUrl(device)}
          alt="current screen"
        />
        <div className="stats">
          <dl>
            <dt>Firmware</dt><dd>{device.firmware_version || "—"}</dd>
            <dt>Model</dt><dd>{device.model || "—"}</dd>
            <dt>Battery</dt>
            <dd>{device.battery_voltage > 0 ? `${device.battery_voltage.toFixed(2)} V` : "—"} {device.percent_charged ? `(${device.percent_charged}%)` : ""}</dd>
            <dt>Wi-Fi</dt><dd>{device.rssi ? `${device.rssi} dBm` : "—"}</dd>
            <dt>Refresh</dt>
            <dd>
              <RefreshRateField
                value={device.configured_refresh_rate}
                disabled={busy}
                onCommit={(n) => wrap(() => setRefreshRate(device.mac, n))}
              />
              <small style={{ color: "var(--text-dim)" }}>
                device reports {device.refresh_rate}s
              </small>
            </dd>
            <dt>Size</dt><dd>{device.width || "?"}×{device.height || "?"}</dd>
            <dt>Wake</dt><dd>{device.wake_reason || "—"}</dd>
            <dt>Last seen</dt><dd>{fmtDate(device.last_seen)}</dd>
            <dt>Image</dt><dd>{device.has_custom_image ? `custom (${fmtDate(device.custom_image_at ?? "")})` : "dynamic render"}</dd>
          </dl>
        </div>
      </div>

      <div className="upload-area">
        <UploadDrop
          disabled={busy}
          onUpload={(file) => wrap(() => putImage(device.mac, file))}
        />
      </div>
    </div>
  );
}
