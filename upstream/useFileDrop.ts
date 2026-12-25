import { useEffect, useState } from "react";

// Leave file paths and drop handling to MyGo. mo only needs the overlay.
export function useFileDrop(_group: string) {
  const [isDragging, setDragging] = useState(false);
  useEffect(() => {
    let depth = 0;
    function enter(e: DragEvent) {
      if (e.dataTransfer?.types.includes("Files") && ++depth === 1) setDragging(true);
    }
    function leave() {
      if (depth > 0 && --depth === 0) setDragging(false);
    }
    function reset() {
      depth = 0;
      setDragging(false);
    }
    window.addEventListener("dragenter", enter, true);
    window.addEventListener("dragleave", leave, true);
    window.addEventListener("drop", reset, true);
    window.addEventListener("dragend", reset, true);
    return () => {
      window.removeEventListener("dragenter", enter, true);
      window.removeEventListener("dragleave", leave, true);
      window.removeEventListener("drop", reset, true);
      window.removeEventListener("dragend", reset, true);
    };
  }, []);
  return { isDragging };
}
