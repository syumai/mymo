import { localize } from "./localize.mjs";
import { execFileSync } from "node:child_process";
import { chmodSync, cpSync, existsSync, mkdirSync, readFileSync, readdirSync, rmSync, writeFileSync } from "node:fs";
import { join } from "node:path";

const go = (...args) => execFileSync("go", args, { encoding: "utf8" }).trim();
const mod = JSON.parse(go("mod", "edit", "-json"));
const mo = mod.Require.find(m => m.Path === "github.com/k1LoW/mo");
const source = JSON.parse(execFileSync("go", ["mod", "download", "-json", mo.Path], {
  env: { ...process.env, GOWORK: "off" }, encoding: "utf8",
}));
if (source.Version !== mo.Version) throw Error("Unexpected mo version");
const dest = ".build/mo";
const frontend = join(dest, "internal/frontend");

// Go's module cache is read-only. Keep the disposable copy out of git.
rmSync(dest, { recursive: true, force: true });
cpSync(source.Dir, dest, { recursive: true });
chmodSync(dest, 0o755);
for (const path of readdirSync(dest, { recursive: true, withFileTypes: true })) {
  chmodSync(join(path.parentPath, path.name), path.isDirectory() ? 0o755 : 0o644);
}

// A build-only override keeps the real mo dependency visible to Dependabot.
writeFileSync("go.work", `go ${mod.Go}\n\nuse .\n\nreplace ${mo.Path} => ./${dest}\n`);
cpSync(join(frontend, "src/hooks/useSSE.ts"), join(frontend, "src/hooks/useMoSSE.ts"));
for (const file of ["components/GroupDropdown.tsx", "hooks/useSSE.ts", "components/RestartButton.tsx", "components/EmptyGroupMessage.tsx", "hooks/useFileDrop.ts", "components/DropOverlay.tsx"]) {
  const target = join(frontend, "src", file);
  if (!existsSync(target)) throw Error("mo integration changed at " + file);
  cpSync(join("upstream", file.split("/").pop()), target);
}
cpSync("resources/icon.png", join(frontend, "public/mymo.png"));
// Share mo's list without letting a file added by another window steal
// the current selection. Route key presses through mo's own history logic.
const appPath = join(frontend, "src/App.tsx");
let app = readFileSync(appPath, "utf8");
for (const [marker, replacement] of [
  ['<main className="flex-1 flex flex-col overflow-hidden">', '<main className="flex-1 flex flex-col overflow-hidden"><PageFind />'],
  ["import { GroupDropdown }", "import { GroupDropdown, useDesktopGroups }"],
  ["const [groups, setGroups] = useState<Group[]>([]);", "const [groups, setGroups] = useDesktopGroups();"],
  ["setActiveFileId(matched[matched.length - 1].id);",
   "setActiveFileId(current => current ?? matched[matched.length - 1].id);"],
  ["  const handleFileOpened = useCallback(",
   "  usePageKeys(activeGroupData, activeFileId, currentViewMode, handleFileSelect, !!searchQuery);\n\n  const handleFileOpened = useCallback("],
]) {
  if (app.split(marker).length !== 2) throw Error("Review mo navigation change: " + marker);
  app = app.replace(marker, replacement);
}
cpSync("upstream/PageFind.tsx",join(frontend,"src/PageFind.tsx"));
writeFileSync(appPath, 'import { PageFind } from "./PageFind";\nimport { usePageKeys } from "./hooks/usePageKeys";\n' + app);
// Keep user labels (including non-ASCII text) out of the asset namespace.
const paths = join(frontend, "src/utils/groups.ts");
const original = readFileSync(paths, "utf8");
const adapted = original
  .replace('return path || "default";', 'return path.startsWith("g/") ? decodeURIComponent(path.slice(2)) : "default";')
  .replace('`/${groupName}`', '`/g/${encodeURIComponent(groupName)}`');
if (!adapted.includes('decodeURIComponent') || !adapted.includes('/g/')) throw Error("Review mo group paths");
writeFileSync(paths, adapted);
cpSync("upstream/usePageKeys.ts", join(frontend, "src/hooks/usePageKeys.ts"));
cpSync("upstream/Settings.tsx", join(frontend, "src/components/Settings.tsx"));
cpSync("upstream/desktop.ts", join(frontend, "src/desktop.ts"));
cpSync("upstream/desktop.css", join(frontend, "src/desktop.css"));
const index = join(frontend, "index.html");
const html = readFileSync(index, "utf8");
if (!html.includes("/src/main.tsx")) throw Error("mo entry point changed");
writeFileSync(index, html.replace("/src/main.tsx", "/src/desktop.ts"));

const run = args => execFileSync("pnpm", args, { cwd: frontend, stdio: "inherit", shell: process.platform === "win32" });
run(["install", "--frozen-lockfile"]);
localize(frontend);
run(["run", "build"]);

const notices = ".build/notices";
mkdirSync(notices, { recursive: true });
cpSync("LICENSE", join(notices, "mymo.txt"));
cpSync(join(dest, "LICENSE"), join(notices, "mo.txt"));
const elk = JSON.parse(readFileSync(join(frontend, "node_modules/.pnpm/node_modules/elkjs/package.json"), "utf8"));
writeFileSync(join(notices, "README.txt"), `mymo is powered by k1LoW/mo ${mo.Version}.
Markdown rendering, search, live preview and logo by k1LoW and the mo project.
https://github.com/k1LoW/mo
See mo.txt for mo's MIT license.

Mermaid includes elkjs ${elk.version}. Its source is available under the
Eclipse Public License 2.0 at https://github.com/kieler/elkjs/tree/${elk.version}
See frontend.txt for the license.

Desktop integration by syumai using MyGo (https://github.com/egoist/mygo).
See mymo.txt, go.txt and frontend.txt for licenses and credits.
`);
cpSync(join(frontend, "CREDITS_FRONTEND"), join(notices, "frontend.txt"));
const root = go("env", "GOROOT");
const license = [join(root, "LICENSE"), join(root, "..", "LICENSE")].find(existsSync);
let text = "Go\n" + readFileSync(license, "utf8");
const modules = go("list", "-deps", "-f", "{{with .Module}}{{.Path}}\t{{.Version}}\t{{.Dir}}{{end}}", ".");
for (const entry of [...new Set(modules.split(/\r?\n/))].sort()) {
  const [name, version, dir] = entry.split("\t");
  if (!name || name === mod.Module.Path || name === "github.com/k1LoW/mo/desktop") continue;
  text += "\n\n" + name + " " + version + "\n" + readFileSync(join(dir, "LICENSE"), "utf8");
}
writeFileSync(join(notices, "go.txt"), text);
