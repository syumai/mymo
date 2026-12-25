import { readFileSync, readdirSync, writeFileSync } from "node:fs";
import { createRequire } from "node:module";
import { join, resolve } from "node:path";

// Only adapt literal UI strings in the disposable build. Never translate
// rendered DOM text: a document, filename or heading can match a label.
export function localize(frontend) {
  const { parseSync } = createRequire(resolve(frontend, "package.json"))("vite");
  const translations = JSON.parse(readFileSync("upstream/ja.json", "utf8"));
  const unused = new Set(Object.keys(translations));
  const src = join(frontend, "src");
  const files = ["App.tsx", ...readdirSync(join(src, "components")).filter(f =>
    f.endsWith(".tsx") && !f.includes(".test.") && f !== "Settings.tsx"
  ).map(f => join("components", f))];
  for (const file of files) {
    const path = join(src, file);
    let code = readFileSync(path, "utf8");
    if (file.endsWith("FileContextMenu.tsx")) {
      code = code.replace("Open in new tab", "Open in new window");
    }
    if (file.endsWith("MarkdownViewer.tsx")) {
      const marker = 'className={`markdown-body ';
      if (!code.includes(marker)) throw Error("mo Markdown container changed");
      code = code.replace(marker, 'lang={/[ぁ-ゖァ-ヺ]/.test(content) ? "ja" : undefined} ' + marker);
    }
    if (file.endsWith("FontSizeToggle.tsx")) {
      code = code.replace('Text size: ${LABELS', '${"Text size"}: ${LABELS');
    }
    const { program, errors } = parseSync(file, code);
    if (errors.length) throw Error("Cannot parse " + file);
    const edits = [];
    function visit(node, parent) {
      if (!node || typeof node !== "object") return;
      if ((node.type === "Literal" || node.type === "JSXText") && typeof node.value === "string") {
        const text = node.value.trim();
        if (!Object.hasOwn(translations, text)) return;
        unused.delete(text);
        const expr = `(document.documentElement.lang === "ja" ? ${JSON.stringify(translations[text])} : ${JSON.stringify(text)})`;
        const jsx = node.type === "JSXText" || parent.type === "JSXAttribute";
        edits.push([node.start, node.end, jsx ? "{" + expr + "}" : expr]);
      } else {
        for (const value of Object.values(node)) visit(value, node);
      }
    }
    visit(program);
    for (const [start, end, value] of edits.sort((a, b) => b[0] - a[0])) code = code.slice(0, start) + value + code.slice(end);
    writeFileSync(path, code);
  }
  if (unused.size) throw Error("Review changed mo labels: " + [...unused].join(", "));
}
