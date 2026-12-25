import type { Group } from "../hooks/useApi";

const mac = navigator.platform.startsWith("Mac");

export const pickers = [
  { label: "Open Files…", shortcut: mac ? "⌘ O" : "Ctrl O", path: "/mymo/open",
    icon: "M8 3h8l4 4v12a2 2 0 0 1-2 2H8a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2Zm7 0v5h5M9 12h8m-8 4h6" },
  { label: "Open Folders…", shortcut: mac ? "⇧ ⌘ O" : "Ctrl Shift O", path: "/mymo/open-folder",
    icon: "M3 19V6a2 2 0 0 1 2-2h5l3 3h6a1 1 0 0 1 1 1v3M3 19l3-8h16l-3 8H3Z" },
];

export function openPicker(path: string) {
  void fetch(path, { method: "POST" });
}

export function EmptyGroupMessage(_props: { group?: Group }) {
  return (
    <div className="flex flex-col items-center justify-center min-h-full pb-10">
      <img src="/mymo.png" width="112" height="112" alt="" />
      <h1 className="mt-2 text-3xl font-semibold tracking-tight">mymo</h1>
      <p className="mt-2 text-sm text-gh-text-secondary">Drop Markdown files or folders anywhere in this window.</p>
      <div className="mt-6 flex flex-wrap justify-center gap-3">
        {pickers.map(({ label, shortcut, path }, i) => (
          <button
            key={path}
            type="button"
            onClick={() => openPicker(path)}
            className={`inline-flex items-center gap-4 px-4 py-2.5 rounded-lg border cursor-pointer text-sm font-medium shadow-sm ${i === 0
              ? "bg-[#314753] border-transparent hover:bg-[#41606f] text-white"
              : "bg-gh-bg border-gh-border hover:bg-gh-bg-hover"}`}
          >
            {label}
            <kbd className="text-xs font-sans opacity-80">{shortcut}</kbd>
          </button>
        ))}
      </div>
    </div>
  );
}
