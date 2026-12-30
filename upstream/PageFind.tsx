import { useEffect, useLayoutEffect, useRef, useState } from "react";

const ja = document.documentElement.lang === "ja";
const title = ja ? "ページ内検索" : "Find in Page";

// Search the rendered article, including text split by inline markup or
// syntax highlighting. Leave mo's text nodes intact.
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

type Match = { range: Range; group: HTMLDivElement };

// Paint in a disposable layer. Removing the layer removes every old match
// without relying on the WebView repainting deleted CSS highlight ranges.
// The Markdown, text selection and copy operations are left untouched.
function markMatches(article: HTMLElement, ranges: Range[]) {
  const layer = document.createElement("div");
  layer.className = "mymo-find-marks";
  layer.setAttribute("aria-hidden", "true");
  const matches: Match[] = ranges.map(range => ({
    range, group: layer.appendChild(document.createElement("div")),
  }));
  article.prepend(layer);

  function paint() {
    const origin = layer.getBoundingClientRect();
    // Read all geometry before writing. Code blocks and tables may scroll
    // horizontally independently of the article.
    const boxes = matches.map(({ range }) => {
      const start = range.startContainer.parentElement;
      const clip = start?.closest("pre, table")?.getBoundingClientRect();
      return Array.from(range.getClientRects(), rect => {
        const left = Math.max(rect.left, clip?.left ?? rect.left);
        const right = Math.min(rect.right, clip?.right ?? rect.right);
        const mark = document.createElement("span");
        mark.style.left = (left - origin.left) + "px";
        mark.style.top = (rect.top - origin.top) + "px";
        mark.style.width = Math.max(0, right - left) + "px";
        mark.style.height = rect.height + "px";
        return mark;
      });
    });
    matches.forEach(({ group }, i) => group.replaceChildren(...boxes[i]));
  }
  const resize = new ResizeObserver(paint);
  resize.observe(article);
  article.addEventListener("scroll", paint, true);
  paint();
  return {
    layer,
    matches,
    remove() {
      resize.disconnect();
      article.removeEventListener("scroll", paint, true);
      layer.remove();
    },
  };
}

export function PageFind() {
  const [open, setOpen] = useState(false);
  const [value, setValue] = useState("");
  const [composing, setComposing] = useState(false);
  const [hits, setHits] = useState<Match[] | null>(null);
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
    setHits(null);
    const container = document.querySelector("main > .overflow-y-auto");
    if (!container || !term) return;
    const currentArticle = () => container.querySelector<HTMLElement>("article.markdown-body");
    let article: HTMLElement | null = null;
    let marks: ReturnType<typeof markMatches> | undefined;
    let timer = 0;
    const schedule = () => {
      if (timer) return;
      timer = window.setTimeout(() => {
        timer = 0;
        watcher.disconnect();
        marks?.remove();
        const previous = article;
        article = currentArticle();
        const ranges = article ? find(article, term) : [];
        marks = article && ranges.length ? markMatches(article, ranges) : undefined;
        if (previous !== article || !ranges.length) setIndex(0);
        else setIndex(i => Math.min(i, ranges.length - 1));
        setHits(marks?.matches ?? []);
        watcher.observe(container, { childList: true, characterData: true, subtree: true });
      }, 40);
    };
    const watcher = new MutationObserver(records => {
      // The scroll container also holds mo's sticky title, which changes
      // while stepping through hits. Only search again for a new article
      // or edits to its content, never for title or highlight updates.
      if (article !== currentArticle() || records.some(({ target }) =>
        article?.contains(target) && !marks?.layer.contains(target)
      )) schedule();
    });
    schedule();
    return () => {
      watcher.disconnect();
      clearTimeout(timer);
      marks?.remove();
    };
  }, [term]);

  useLayoutEffect(() => {
    const hit = hits?.[index];
    if (!hit) return;
    hit.group.classList.add("current");
    const box = document.querySelector("main > .overflow-y-auto");
    if (box) {
      const bounds = box.getBoundingClientRect();
      const label = hit.range.startContainer.parentElement?.closest("article")?.previousElementSibling;
      const top = label?.classList.contains("sticky") ? label.getBoundingClientRect().bottom : bounds.top;
      const rect = hit.range.getBoundingClientRect();
      if (rect.top < top || rect.bottom > bounds.bottom) {
        box.scrollTop += (rect.top + rect.bottom - top - bounds.bottom) / 2;
      }
    }
    return () => { hit.group.classList.remove("current"); };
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
        <input ref={input} defaultValue={value} placeholder={title} aria-label={title}
          className="h-8 min-w-0 flex-1 bg-transparent text-gh-text placeholder:text-gh-text-secondary outline-none"
          spellCheck={false} autoComplete="off" autoCapitalize="off" autoCorrect="off"
          onInput={e => {
            // The DOM owns the edit buffer, including the marked text of an
            // IME. A plain input event also ends an interrupted composition.
            if (e.nativeEvent instanceof InputEvent) setComposing(e.nativeEvent.isComposing);
            setValue(e.currentTarget.value);
          }}
          onKeyUp={e => {
            if (!composing && !e.nativeEvent.isComposing) setValue(e.currentTarget.value);
          }}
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
