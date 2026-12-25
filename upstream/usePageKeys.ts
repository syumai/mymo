import { useEffect } from "react";
import type { Group } from "./useApi";
import { buildTree, type TreeNode } from "../utils/buildTree";
import type { ViewMode } from "../components/ViewModeToggle";

function treeIds(node: TreeNode): string[] {
  return node.file ? [node.file.id] : node.children.flatMap(treeIds);
}

export function usePageKeys(
  group: Group | undefined,
  current: string | null,
  mode: ViewMode,
  select: (id: string) => void,
  searching: boolean,
) {
  useEffect(() => {
    if (!group || !current || searching) return;
    const { files } = group;
    const activeId = current;
    function navigate(event: KeyboardEvent) {
      if (event.key !== "ArrowLeft" && event.key !== "ArrowRight") return;
      if (event.defaultPrevented || event.isComposing || event.altKey || event.ctrlKey ||
          event.metaKey || event.shiftKey) return;
      const target = event.target;
      if (target instanceof HTMLElement && (target.isContentEditable ||
          target.closest("input, textarea, select, [role=textbox], [role=slider], video, audio"))) return;
      if (document.querySelector('dialog[open], [role="dialog"], [role="menu"], aside button[aria-expanded="true"]') ||
          window.getSelection()?.type === "Range") return;

      // The mounted tree already reflects mo's ordering and folded folders.
      // With the sidebar hidden, use the same tree builder as mo.
      const nav = document.querySelector("aside nav");
      let ids: string[];
      if (mode === "flat") {
        ids = files.map(f => f.id);
      } else if (!nav) {
        ids = treeIds(buildTree(files));
      } else {
        ids = Array.from(nav.querySelectorAll<HTMLAnchorElement>("a[href]"),
          a => new URLSearchParams(a.search).get("file") || "");
        // The reader may have folded the folder containing this page.
        if (!ids.includes(activeId)) {
          const visible = new Set([...ids, activeId]);
          ids = treeIds(buildTree(files)).filter(id => visible.has(id));
        }
      }
      const index = ids.indexOf(activeId);
      if (index < 0) return;
      const next = ids[index + (event.key === "ArrowRight" ? 1 : -1)];
      if (!next) return;
      event.preventDefault();
      select(next);
      requestAnimationFrame(() => {
        const link = nav?.querySelector<HTMLAnchorElement>('a[aria-current="page"]');
        link?.scrollIntoView({ block: "nearest" });
        if (target instanceof Element && target.closest("aside nav a")) link?.focus();
      });
    }
    window.addEventListener("keydown", navigate);
    return () => window.removeEventListener("keydown", navigate);
  }, [group, current, mode, select, searching]);
}
