// Spec 026 (PK-01…PK-03): open/close state shared by the pickers. Closes on a click outside and
// gives the focus back to the field button when the popover closes with the keyboard.
import { useCallback, useEffect, useRef, useState } from "react";

export default function usePopover() {
  const [open, setOpen] = useState(false);
  const root = useRef(null);
  const button = useRef(null);

  useEffect(() => {
    if (!open) return undefined;
    const outside = (event) => {
      if (root.current && !root.current.contains(event.target)) setOpen(false);
    };
    document.addEventListener("mousedown", outside);
    return () => document.removeEventListener("mousedown", outside);
  }, [open]);

  const close = useCallback((refocus = true) => {
    setOpen(false);
    if (refocus) button.current?.focus();
  }, []);

  return { open, setOpen, close, root, button };
}
