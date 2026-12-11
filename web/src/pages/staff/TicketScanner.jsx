import { useEffect, useRef, useState } from "react";
import { isTicketId } from "./useValidation.js";

export default function TicketScanner({ onRead, onClose }) {
  const video = useRef(null);
  const callbacks = useRef({ onRead, onClose });
  useEffect(() => { callbacks.current = { onRead, onClose }; }, [onRead, onClose]);
  const [message, setMessage] = useState("Starting camera…");

  useEffect(() => {
    let disposed = false;
    let scanner;
    const element = video.current;
    async function start() {
      try {
        if (!window.isSecureContext || !navigator.mediaDevices?.getUserMedia) throw new Error();
        const { default: QrScanner } = await import("qr-scanner");
        if (disposed) return;
        scanner = new QrScanner(element, ({ data }) => {
          if (disposed) return;
          if (!isTicketId(data)) {
            setMessage("Not a ticket QR code. Try again or enter the ID manually.");
            return;
          }
          callbacks.current.onRead(data.toLowerCase());
        }, { returnDetailedScanResult: true, preferredCamera: "environment" });
        await scanner.start();
        if (disposed) { scanner.stop(); return; }
        setMessage("Point the camera at the ticket QR code.");
      } catch {
        if (!disposed) setMessage("Camera unavailable. Enter the ticket ID manually.");
        scanner?.destroy();
      }
    }
    start();
    return () => {
      disposed = true;
      scanner?.destroy();
      // FR13: even a camera permission prompt resolving after close cannot keep a stream open.
      element.srcObject?.getTracks?.().forEach(track => track.stop());
    };
  }, []);

  return (
    <section className="panel staff-scanner">
      <video ref={video} playsInline muted aria-label="Ticket scanner camera" />
      <p role="status">{message}</p>
      <button type="button" onClick={onClose}>Stop camera</button>
    </section>
  );
}
