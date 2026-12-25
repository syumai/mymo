import { Settings } from "./Settings";
import { openPicker, pickers } from "./EmptyGroupMessage";

// Use mo's server restart control slot for the desktop pickers.
export function RestartButton() {
  return (
    <div className="fixed bottom-4 right-4 flex flex-col gap-2">
      {pickers.map(({ label, shortcut, path, icon }) => (
        <button
          key={path}
          type="button"
          className="flex items-center justify-center bg-gh-bg border border-gh-border rounded-md p-1.5 text-gh-text-secondary cursor-pointer hover:bg-gh-bg-hover"
          onClick={() => openPicker(path)}
          title={`${label} (${shortcut})`}
          aria-label={label}
        >
          <svg className="size-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinejoin="round" strokeLinecap="round">
            <path d={icon} />
          </svg>
        </button>
      ))}
      <Settings />
    </div>
  );
}
