import { useEffect, useRef, useState } from "react";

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
  const [hits, setHits] = useState<Range[]>([]);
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

  useEffect(() => {
    const container = document.querySelector("main > .overflow-y-auto");
    if (!container || !open || !value.trim()) {
      setHits([]);
      return;
    }
    function refresh() {
      const article = container?.querySelector("article.markdown-body");
      setIndex(0);
      setHits(article ? find(article, value) : []);
    }
    let timer = window.setTimeout(refresh, 60);
    const watcher = new MutationObserver(() => {
      clearTimeout(timer);
      timer = window.setTimeout(refresh, 60);
    });
    watcher.observe(container, { childList: true, characterData: true, subtree: true });
    return () => { watcher.disconnect(); clearTimeout(timer); };
  }, [open, value]);

  useEffect(() => {
    if (!CSS.highlights || !hits.length) return;
    const all = new Highlight();
    for (const range of hits) all.add(range);
    CSS.highlights.set("mymo-matches", all);
    return () => { CSS.highlights.delete("mymo-matches"); };
  }, [hits]);

  useEffect(() => {
    const hit = hits[index];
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
  function step(delta: number) {
    if (hits.length) setIndex(i => (i + delta + hits.length) % hits.length);
    input.current?.focus();
  }
  return (
    <div id="mymo-find" role="search" aria-label={title}
      className="flex items-center gap-2 border-b border-gh-border bg-gh-bg px-3 py-2 text-sm"
      onKeyDown={e => {
        if (e.nativeEvent.isComposing) return;
        if (e.key === "Escape") { e.preventDefault(); setOpen(false); }
        if (e.key === "Enter" && e.target === input.current) {
          e.preventDefault();
          step(e.shiftKey ? -1 : 1);
        }
      }}>
      <input ref={input} value={value} placeholder={title} aria-label={title}
        className="min-w-0 flex-1 bg-transparent" onChange={e => setValue(e.target.value)}/>
      <output aria-live="polite" className="text-gh-text-secondary tabular-nums">
        {hits.length ? `${index + 1} / ${hits.length}` : value.trim() && (ja ? "一致なし" : "No matches")}
      </output>
      <button disabled={!hits.length} aria-label={ja ? "前の一致" : "Previous match"} onClick={() => step(-1)}>↑</button>
      <button disabled={!hits.length} aria-label={ja ? "次の一致" : "Next match"} onClick={() => step(1)}>↓</button>
      <button aria-label={ja ? "ページ内検索を閉じる" : "Close find bar"} onClick={() => setOpen(false)}>×</button>
    </div>
  );
}
