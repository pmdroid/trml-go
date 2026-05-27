// Shape of one device returned from the Go server — matches
// DeviceStatus in api_devices.go.
export type DeviceStatus = {
  mac: string;
  friendly_id: string;
  first_seen: string;
  last_seen: string;
  firmware_version: string;
  model: string;
  battery_voltage: number;
  percent_charged: number;
  rssi: number;
  refresh_rate: number;             // device-reported (from headers/logs)
  configured_refresh_rate: number;  // what the server tells the device to use
  width: number;
  height: number;
  wake_reason: string;
  message: string;
  has_custom_image: boolean;
  custom_image_at?: string;
};

async function jsonFetch<T>(url: string, init?: RequestInit): Promise<T> {
  const r = await fetch(url, init);
  if (!r.ok) {
    const body = await r.text();
    throw new Error(`${r.status} ${r.statusText}: ${body}`);
  }
  return r.json() as Promise<T>;
}

export async function listDevices(): Promise<DeviceStatus[]> {
  const r = await jsonFetch<{ devices: DeviceStatus[] }>("/api/devices");
  return r.devices ?? [];
}

export function getDevice(mac: string): Promise<DeviceStatus> {
  return jsonFetch<DeviceStatus>(`/api/devices/${mac}`);
}

export async function putImage(mac: string, blob: Blob): Promise<DeviceStatus> {
  const r = await fetch(`/api/devices/${mac}/image`, {
    method: "PUT",
    headers: { "Content-Type": blob.type || "application/octet-stream" },
    body: blob,
  });
  if (!r.ok) throw new Error(`${r.status} ${r.statusText}: ${await r.text()}`);
  const data = (await r.json()) as { device: DeviceStatus };
  return data.device;
}

export async function clearImage(mac: string): Promise<DeviceStatus> {
  const data = await jsonFetch<{ device: DeviceStatus }>(`/api/devices/${mac}/image`, {
    method: "DELETE",
  });
  return data.device;
}

export async function setRefreshRate(mac: string, seconds: number): Promise<DeviceStatus> {
  const data = await jsonFetch<{ device: DeviceStatus }>(`/api/devices/${mac}/refresh-rate`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ seconds }),
  });
  return data.device;
}

// previewUrl returns the URL of the PNG preview with a cache-buster so <img>
// reliably refreshes when the underlying image changes.
export function previewUrl(d: DeviceStatus): string {
  const key = d.custom_image_at ?? d.last_seen;
  const cacheBust = key ? new Date(key).getTime() : Date.now();
  return `/api/devices/${d.mac}/preview.png?t=${cacheBust}`;
}
