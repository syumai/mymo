import { useEffect, useMemo, useRef, useState } from "react";
import type { Group } from "../hooks/useApi";

const ja = document.documentElement.lang === "ja";
const prefix = "mymo-group:";
const changed = "mymo-groups-changed";
const newLabel = ja ? "新規グループ" : "New Group";
const removeLabel = ja ? "空のグループを削除" : "Remove empty group";

// mo removes empty groups. Remember their names separately, so a new
// group can be selected before the user adds any files.
function names() {
  const saved = ["default"];
  try {
    for (const key of Object.keys(localStorage)) {
      if (key.startsWith(prefix)) saved.push(key.slice(prefix.length));
    }
  } catch { /* File-backed groups remain available. */ }
  return saved.sort();
}

export function useDesktopGroups() {
  const [files, setFiles] = useState<Group[]>([]);
  const [saved, setSaved] = useState(names);
  useEffect(() => {
    function sync() {
      const next = names();
      setSaved(prev => prev.length === next.length && next.every((n, i) => n === prev[i]) ? prev : next);
    }
    for (const event of ["storage", "focus", changed]) window.addEventListener(event, sync);
    return () => {
      for (const event of ["storage", "focus", changed]) window.removeEventListener(event, sync);
    };
  }, []);
  const groups = useMemo(() => {
    const existing = new Set(files.map(g => g.name));
    return [...files, ...saved.filter(name => !existing.has(name)).map(name => ({ name, files: [] }))];
  }, [files, saved]);
  return [groups, setFiles] as const;
}

interface GroupDropdownProps {
  groups: Group[];
  activeGroup: string;
  onGroupChange: (name: string) => void;
}

export function GroupDropdown({ groups, activeGroup, onGroupChange }: GroupDropdownProps) {
  const dialog = useRef<HTMLDialogElement>(null);
  const field = useRef<HTMLInputElement>(null);
  const [error, setError] = useState("");
  const active = groups.find(g => g.name === activeGroup);
  const removable = active && active.name !== "default" && active.files.length === 0;
  const label = ja ? "グループ" : "Group";

  function change(remove: boolean) {
    const name = field.current?.value.trim().normalize("NFC") ?? "";
    if (!remove) {
      if (!name || /[\\/?#\x00-\x1f\x7f-\x9f]/.test(name) || ["_", ".", ".."].includes(name) || Object.hasOwn(Object.prototype, name)) {
        setError(ja ? "別の名前を入力してください。/、\\、?、# は使えません。" : "Choose another name without /, \\, ? or #.");
        return;
      }
      if (groups.some(g => g.name === name)) {
        setError(ja ? "同じ名前のグループがあります。" : "A group with this name already exists.");
        return;
      }
    }
    try {
      if (remove) localStorage.removeItem(prefix + activeGroup);
      else localStorage.setItem(prefix + name, "1");
      window.dispatchEvent(new Event(changed));
      onGroupChange(remove ? "default" : name);
      dialog.current?.close();
    } catch {
      setError(ja ? "グループを保存できませんでした。" : "Could not save groups.");
    }
  }

  return (
    <div className="flex min-w-0 items-center rounded-md border border-gh-border text-gh-header-text">
      <select id="mymo-groups" aria-label={label} title={label} value={activeGroup}
        onChange={e => onGroupChange(e.target.value)}
        className="min-w-0 max-w-32 cursor-pointer bg-transparent p-1.5 text-sm">
        {[...groups].sort((a, b) => a.name === "default" ? -1 : b.name === "default" ? 1 : a.name.localeCompare(b.name))
          .map(g => <option className="bg-gh-bg text-gh-text" key={g.name} value={g.name}>
            {g.name === "default" ? (ja ? "デフォルト" : "Default") : g.name}
          </option>)}
      </select>
      <button type="button" id="mymo-new-group" aria-label={newLabel} title={newLabel}
        className="cursor-pointer p-2 hover:bg-gh-bg-hover border-l border-gh-border"
        onClick={() => {
          setError("");
          if (field.current) field.current.value = "";
          dialog.current?.showModal();
          field.current?.focus();
        }}>
        <svg width="16" height="16" viewBox="0 0 16 16" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round"><path d="M8 2v12M2 8h12"/></svg>
      </button>
      {removable && <button type="button" aria-label={removeLabel} title={removeLabel}
        className="cursor-pointer p-2 hover:bg-gh-bg-hover" onClick={() => change(true)}>
        <svg width="16" height="16" viewBox="0 0 16 16" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round"><path d="M4 4l8 8M4 12l8-8"/></svg>
      </button>}
      <dialog id="mymo-group-dialog" ref={dialog} aria-labelledby="mymo-group-title">
        <form onSubmit={e => { e.preventDefault(); change(false); }}>
          <h2 id="mymo-group-title" className="text-lg font-semibold">{newLabel}</h2>
          <label>{ja ? "グループ名" : "Group name"}
            <input ref={field} required maxLength={80} autoComplete="off" onChange={() => setError("")}/>
          </label>
          {error && <p className="mt-2" role="alert">{error}</p>}
          <div className="mt-5 flex justify-end gap-3">
            <button type="button" className="cursor-pointer px-3 py-2" onClick={() => dialog.current?.close()}>{ja ? "キャンセル" : "Cancel"}</button>
            <button type="submit" className="cursor-pointer rounded-md bg-[#314753] text-white px-5 py-2">{ja ? "作成" : "Create"}</button>
          </div>
        </form>
      </dialog>
    </div>
  );
}
