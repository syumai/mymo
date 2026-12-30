import { useEffect, useRef, useState } from "react";

const ja = document.documentElement.lang === "ja";
const title = ja ? "設定" : "Settings";
const key = "mymo-fonts";
const defaults = { body: "", code: "" };
type Fonts = typeof defaults;

function readFonts(): Fonts {
  try {
    const saved = JSON.parse(localStorage.getItem(key) || "{}");
    if (typeof saved.body === "string" && typeof saved.code === "string") return saved;
  } catch { /* Use the defaults if storage is unavailable. */ }
  return defaults;
}

function applyFonts(fonts: Fonts) {
  document.documentElement.toggleAttribute("data-mo-font", fonts.body === ":mo");
  for (const part of ["body", "code"] as const) {
    const name = fonts[part];
    const fallback = part === "body" ? "sans-serif" : "monospace";
    document.documentElement.style.setProperty(
      "--mymo-" + part, name && name !== ":mo" ? JSON.stringify(name) + ", " + fallback : "",
    );
  }
}
applyFonts(readFonts());

export function Settings() {
  const dialog = useRef<HTMLDialogElement>(null);
  const [fonts, setFonts] = useState(defaults);
  const [families, setFamilies] = useState<string[]>([]);
  const [choice, setChoice] = useState(document.documentElement.dataset.locale || "system");
  const [failed, setFailed] = useState(false);

  useEffect(() => {
    function sync() { applyFonts(readFonts()); }
    window.addEventListener("storage", sync);
    window.addEventListener("focus", sync);
    return () => {
      window.removeEventListener("storage", sync);
      window.removeEventListener("focus", sync);
    };
  }, []);

  function open() {
    setFailed(false);
    setFonts(readFonts());
    setChoice(document.documentElement.dataset.locale || "system");
    dialog.current?.showModal();
    if (!families.length) {
      void fetch("/mymo/fonts").then(r => r.json()).then(setFamilies).catch(() => setFailed(true));
    }
  }

  async function save() {
    try {
      localStorage.setItem(key, JSON.stringify(fonts));
      applyFonts(fonts);
      if (choice !== document.documentElement.dataset.locale) {
        const res = await fetch("/mymo/locale/" + choice, { method: "POST" });
        if (!res.ok) throw Error();
        document.documentElement.dataset.locale = choice;
      }
      dialog.current?.close();
    } catch {
      setFailed(true);
    }
  }

  return (
    <>
      <button type="button" id="mymo-preferences" onClick={open} title={title} aria-label={title}
        className="flex items-center justify-center bg-gh-bg border border-gh-border rounded-md p-1.5 text-gh-text-secondary cursor-pointer hover:bg-gh-bg-hover">
        <svg className="size-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round">
          <path d="M3 6h3m4 0h11M3 12h11m4 0h3M3 18h5m4 0h9" />
          <circle cx="8" cy="6" r="2"/><circle cx="16" cy="12" r="2"/><circle cx="10" cy="18" r="2"/>
        </svg>
      </button>
      <dialog ref={dialog} id="mymo-settings" aria-labelledby="mymo-settings-title">
        <h2 id="mymo-settings-title" className="text-lg font-semibold">{title}</h2>
        <label>{ja ? "表示言語" : "Language"}
          <select value={choice} onChange={e => setChoice(e.target.value)}>
            <option value="system">{ja ? "システム設定に従う" : "System default"}</option>
            <option value="en">English</option>
            <option value="ja">日本語</option>
          </select>
        </label>
        {(["body", "code"] as const).map(part => (
          <label key={part}>
            {part === "body" ? (ja ? "本文と見出し" : "Body and headings") : (ja ? "コード" : "Code")}
            <select value={fonts[part]} onChange={e => setFonts({ ...fonts, [part]: e.target.value })}>
              <option value="">{ja ? "自動" : "Automatic"}</option>
              {part === "body" && <option value=":mo">{ja ? "mo の標準フォント" : "mo default"}</option>}
              {families.map(name => <option key={name}>{name}</option>)}
            </select>
          </label>
        ))}
        <div className="mt-4 rounded-md border border-gh-border p-3 bg-gh-bg-secondary">
          <div lang="ja" data-preview={fonts.body || "auto"} style={{fontFamily: fonts.body && fonts.body !== ":mo" ? JSON.stringify(fonts.body) : "var(--preview-body)"}}>
            <strong className="text-lg">Markdown 見出し</strong>
            <p className="text-base">日本語の文章を読む。Aa 123</p>
          </div>
          <code style={{fontFamily: fonts.code ? JSON.stringify(fonts.code) : undefined}}>const count = 1234567890</code>
        </div>
        <button type="button" className="mt-4 cursor-pointer text-gh-accent underline" onClick={() => {
          void fetch("/mymo/update-settings", { method: "POST" })
            .then(r => { if (!r.ok) setFailed(true); }).catch(() => setFailed(true));
        }}>{ja ? "アップデート設定…" : "Update Settings…"}</button>
        {failed && <p role="alert">{ja ? "設定を読み書きできませんでした。" : "Could not load or save settings."}</p>}
        <div className="mt-5 flex justify-end gap-3">
          <button type="button" className="cursor-pointer px-3 py-2" onClick={() => dialog.current?.close()}>{ja ? "キャンセル" : "Cancel"}</button>
          <button type="button" className="cursor-pointer rounded-md bg-[#314753] text-white px-5 py-2" onClick={save}>{ja ? "保存" : "Save"}</button>
        </div>
      </dialog>
    </>
  );
}
