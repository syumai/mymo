import type { Group } from "../hooks/useApi";

export function openMarkdown() {
  void fetch("/mymo/open", { method: "POST" });
}

export function EmptyGroupMessage(_props: { group?: Group }) {
  const shortcut = navigator.platform.startsWith("Mac") ? "⌘ O" : "Ctrl O";
  return (
    <div className="flex flex-col items-center justify-center min-h-full pb-10">
      <img src="/mymo.png" width="112" height="112" alt="" />
      <h1 className="mt-2 text-3xl font-semibold tracking-tight">mymo</h1>
      <p className="mt-2 text-sm text-gh-text-secondary">Drop Markdown files here to read them.</p>
      <button
        type="button"
        onClick={openMarkdown}
        className="mt-6 inline-flex items-center gap-4 px-4 py-2.5 rounded-lg bg-[#314753] hover:bg-[#41606f] text-white cursor-pointer text-sm font-medium shadow-sm"
      >
        Open Markdown…
        <kbd className="text-xs font-sans opacity-80">{shortcut}</kbd>
      </button>
    </div>
  );
}
