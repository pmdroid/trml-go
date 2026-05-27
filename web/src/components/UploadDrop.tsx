import { useRef, useState } from "react";

type Props = {
  onUpload: (file: File) => Promise<void>;
  disabled?: boolean;
};

export function UploadDrop({ onUpload, disabled }: Props) {
  const ref = useRef<HTMLInputElement | null>(null);
  const [over, setOver] = useState(false);
  const [status, setStatus] = useState<string>("");

  const handle = async (f: File) => {
    setStatus(`Uploading ${f.name} (${Math.round(f.size / 1024)} KB)…`);
    try {
      await onUpload(f);
      setStatus(`Sent ${f.name}.`);
    } catch (e) {
      setStatus(`Failed: ${String(e)}`);
    }
  };

  return (
    <div>
      <div
        className={`dropzone${over ? " over" : ""}`}
        onClick={() => !disabled && ref.current?.click()}
        onDragOver={(e) => { e.preventDefault(); setOver(true); }}
        onDragLeave={() => setOver(false)}
        onDrop={(e) => {
          e.preventDefault();
          setOver(false);
          if (disabled) return;
          const f = e.dataTransfer.files[0];
          if (f) handle(f);
        }}
      >
        Drop a PNG / JPEG / GIF / BMP here, or click to choose a file.
        <br />
        <small>Server will resize + Floyd-Steinberg dither to 800×480 1-bit.</small>
      </div>
      <input
        ref={ref}
        type="file"
        accept="image/png,image/jpeg,image/gif,image/bmp"
        style={{ display: "none" }}
        onChange={(e) => {
          const f = e.target.files?.[0];
          if (f) handle(f);
          e.target.value = "";
        }}
      />
      {status && <div className="status-line">{status}</div>}
    </div>
  );
}
