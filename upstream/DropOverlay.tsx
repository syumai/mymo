export function DropOverlay() {
  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-gh-bg/80 pointer-events-none">
      <span className="rounded-lg border-2 border-dashed border-gh-border bg-gh-bg p-8 text-lg font-medium">
        Drop Markdown files or folders here
      </span>
    </div>
  );
}
