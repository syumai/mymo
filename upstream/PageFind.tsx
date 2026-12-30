import { useEffect, useLayoutEffect, useRef, useState } from "react";

const ja = document.documentElement.lang === "ja";
const title = ja ? "ページ内検索" : "Find in Page";

// Search the rendered article, including text split by inline markup or
// syntax highlighting. Never rewrite mo's DOM to insert highlight spans.
function find(article: Element, term: string): Range[] {
  const pattern = new RegExp(term.replace(/[.*+?^${}()|[\]\\]/g, "\\$&"), "giu");
  const walker = document.createTreeWalker(article, NodeFilter.SHOW_TEXT);
  const result: Range[] = [];
  let block: Element | null = null;
  let text = "";
  const nodes: { node: Text; start: number }[] = [];
  function flush() {
    let i = 0;
    for (const hit of text.matchAll(pattern)) {
      const end = hit.index + hit[0].length;
      while (nodes[i + 1]?.start <= hit.index) i++;
      const range = new Range();
      range.setStart(nodes[i].node, hit.index - nodes[i].start);
      while (nodes[i + 1]?.start < end) i++;
      range.setEnd(nodes[i].node, end - nodes[i].start);
      if (range.getClientRects().length) result.push(range);
    }
    nodes.length = 0;
    text = "";
  }
  while (walker.nextNode()) {
    const node = walker.currentNode as Text;
    const parent = node.parentElement;
    if (!node.length || !parent || parent.closest("script,style,[hidden],[aria-hidden=true]")) continue;
    const next = parent.closest("p,li,pre,td,th,h1,h2,h3,h4,h5,h6,div,summary,blockquote");
    if (next !== block) flush();
    block = next;
    nodes.push({ node, start: text.length });
    text += node.data;
  }
  flush();
  return result;
}

export function PageFind() {
  const [open, setOpen] = useState(false);
  const [value, setValue] = useState("");
  const [composing, setComposing] = useState(false);
  const [hits, setHits] = useState<Range[] | null>(null);
  const term = open && !composing && value.trim() ? value : "";
  const [index, setIndex] = useState(0);
  const input = useRef<HTMLInputElement>(null);

  useEffect(() => {
    function show() {
      if (document.querySelector("dialog[open]")) return;
      setOpen(true);
      input.current?.select();
    }
    function shortcut(e: KeyboardEvent) {
      if ((e.metaKey || e.ctrlKey) && !e.altKey && !e.shiftKey && e.key.toLowerCase() === "f") {
        e.preventDefault();
        show();
      }
    }
    window.addEventListener("keydown", shortcut);
    window.addEventListener("mymo-find", show);
    return () => {
      window.removeEventListener("keydown", shortcut);
      window.removeEventListener("mymo-find", show);
    };
  }, []);

  useEffect(() => {
    if (open) input.current?.select();
  }, [open]);

  useLayoutEffect(() => {
    // Clear the old ranges before paint, including while an IME is composing.
    // null means pending or idle. Only a completed search can have zero hits.
    setHits(null);
    const container = document.querySelector("main > .overflow-y-auto");
    if (!container || !term) return;
    // Coalesce document changes without postponing a pending search. Hidden
    // WebViews can suspend animation frames even when the document changes.
    let timer = 0;
    function schedule() {
      if (timer) return;
      timer = window.setTimeout(() => {
        timer = 0;
        const article = container?.querySelector("article.markdown-body");
        setIndex(0);
        setHits(article ? find(article, term) : []);
      }, 40);
    }
    schedule();
    const watcher = new MutationObserver(schedule);
    watcher.observe(container, { childList: true, characterData: true, subtree: true });
    return () => { watcher.disconnect(); clearTimeout(timer); };
  }, [term]);

  useLayoutEffect(() => {
    if (!CSS.highlights || !hits?.length) return;
    const all = new Highlight();
    for (const range of hits) all.add(range);
    CSS.highlights.set("mymo-matches", all);
    return () => { CSS.highlights.delete("mymo-matches"); };
  }, [hits]);

  useLayoutEffect(() => {
    const hit = hits?.[index];
    if (!hit) return;
    const box = document.querySelector("main > .overflow-y-auto");
    if (box) {
      const bounds = box.getBoundingClientRect();
      const rect = hit.getBoundingClientRect();
      if (rect.top < bounds.top || rect.bottom > bounds.bottom) {
        box.scrollTop += rect.top - bounds.top - bounds.height / 2;
      }
    }
    if (CSS.highlights) {
      const current = new Highlight(hit);
      current.priority = 1;
      CSS.highlights.set("mymo-current", current);
      return () => { CSS.highlights.delete("mymo-current"); };
    }
    const selection = window.getSelection();
    selection?.removeAllRanges();
    selection?.addRange(hit);
    return () => { if (selection?.rangeCount && selection.getRangeAt(0) === hit) selection.removeAllRanges(); };
  }, [hits, index]);

  if (!open) return null;
  function dismiss() {
    setComposing(false);
    setOpen(false);
  }
  function step(delta: number) {
    if (hits?.length) setIndex(i => (i + delta + hits.length) % hits.length);
    input.current?.focus();
  }
  const previous = ja ? "前の一致" : "Previous match";
  const next = ja ? "次の一致" : "Next match";
  const close = ja ? "ページ内検索を閉じる" : "Close find bar";
  return (
    <div id="mymo-find" role="search" aria-label={title}
      className="flex shrink-0 items-center gap-2 border-b border-gh-header-border bg-gh-header-bg px-4 py-1.5 text-sm text-gh-header-text"
      onKeyDown={e => {
        if (composing || e.nativeEvent.isComposing || e.nativeEvent.keyCode === 229) return;
        if (e.key === "Escape") { e.preventDefault(); dismiss(); }
        if (e.key === "Enter" && e.target === input.current) {
          e.preventDefault();
          step(e.shiftKey ? -1 : 1);
        }
      }}>
      <div className="find-field flex min-w-0 flex-1 items-center gap-2 rounded-md border border-gh-border bg-gh-bg px-2">
        <svg aria-hidden="true" className="shrink-0 text-gh-text-secondary" viewBox="0 0 24 24">
          <circle cx="11" cy="11" r="7" />
          <path d="m16.5 16.5 4.5 4.5" />
        </svg>
        <input ref={input} value={value} placeholder={title} aria-label={title}
          className="h-8 min-w-0 flex-1 bg-transparent text-gh-text placeholder:text-gh-text-secondary outline-none"
          spellCheck={false} autoComplete="off" autoCapitalize="off" autoCorrect="off"
          onChange={e => setValue(e.currentTarget.value)}
          onCompositionStart={() => setComposing(true)}
          onCompositionEnd={e => {
            setValue(e.currentTarget.value);
            setComposing(false);
          }}/>
        <output aria-live="polite" className="truncate text-xs text-gh-text-secondary tabular-nums">
          {hits && (hits.length ? `${index + 1} / ${hits.length}` : ja ? "一致なし" : "No matches")}
        </output>
      </div>
      <div className="flex shrink-0 rounded-md border border-gh-border">
        <button type="button" disabled={!hits?.length} aria-label={previous}
          title={previous + " (Shift+Enter)"} onClick={() => step(-1)}>
          <svg aria-hidden="true" viewBox="0 0 24 24"><path d="m6 15 6-6 6 6" /></svg>
        </button>
        <button type="button" disabled={!hits?.length} aria-label={next}
          title={next + " (Enter)"} onClick={() => step(1)}>
          <svg aria-hidden="true" viewBox="0 0 24 24"><path d="m6 9 6 6 6-6" /></svg>
        </button>
      </div>
      <button type="button" aria-label={close} title={close + " (Esc)"}
        className="shrink-0 rounded-md border border-gh-border" onClick={dismiss}>
        <svg aria-hidden="true" viewBox="0 0 24 24"><path d="m6 6 12 12M18 6 6 18" /></svg>
      </button>
    </div>
  );
}
