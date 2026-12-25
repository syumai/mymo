// MyGo delivers real paths through OnFileDrop, preserving relative links
// and file watching. Avoid mo's second, in-memory upload of the same file.
export function useFileDrop(_group: string) {
  return { isDragging: false };
}
