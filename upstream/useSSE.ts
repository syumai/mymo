import { useEffect, useLayoutEffect, useRef } from "react";
import { useSSE as useMoSSE } from "./useMoSSE";

type Callbacks = Parameters<typeof useMoSSE>[0];
type Revisions = Record<string, string>;

// WebView2 buffers small scheme responses. Poll lightweight metadata on
// Windows and leave mo's streaming implementation intact everywhere else.
function useWindowsChanges(callbacks: Callbacks) {
  const current = useRef(callbacks);
  useLayoutEffect(() => { current.current = callbacks; });

  useEffect(() => {
    const controller = new AbortController();
    let timer: number;
    let previous: Revisions = {};
    async function check() {
      try {
        const response = await fetch("/mymo/revisions", { signal: controller.signal });
        if (!response.ok) return;
        const files: Revisions = await response.json();
        if (controller.signal.aborted) return;
        const changed = Object.keys(files).filter(id => files[id] !== previous[id]);
        const count = Object.keys(previous).length;
        if (changed.length || Object.keys(files).length !== count) {
          current.current.onUpdate();
          if (count) {
            for (const id of changed) current.current.onFileChanged?.(id);
          }
        }
        previous = files;
      } catch {
        // Retry after a transient failure unless the page closed.
      } finally {
        if (!controller.signal.aborted) timer = window.setTimeout(check, 500);
      }
    }
    void check();
    return () => { controller.abort(); clearTimeout(timer); };
  }, []);
}

export const useSSE = window.location.origin === "http://mygo.localhost"
  ? useWindowsChanges
  : useMoSSE;
