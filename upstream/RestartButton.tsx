import { openMarkdown } from "./EmptyGroupMessage";

// Use mo's server restart control slot for the desktop file picker.
export function RestartButton() {
  return (
    <button
      className="fixed bottom-4 right-4 flex items-center justify-center bg-gh-bg border border-gh-border rounded-md p-1.5 text-gh-text-secondary cursor-pointer hover:bg-gh-bg-hover"
      onClick={openMarkdown}
      title="Open Markdown…"
      aria-label="Open Markdown"
    >
      <svg className="size-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinejoin="round">
        <path d="M3 19V6a2 2 0 0 1 2-2h5l3 3h6a1 1 0 0 1 1 1v3M3 19l3-8h16l-3 8H3Z" />
      </svg>
    </button>
  );
}
