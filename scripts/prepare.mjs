import { execFileSync } from "node:child_process";
import { chmodSync, cpSync, existsSync, mkdirSync, readFileSync, readdirSync, rmSync, writeFileSync } from "node:fs";
import { join } from "node:path";

const go = (...args) => execFileSync("go", args, { encoding: "utf8" }).trim();
const mod = JSON.parse(go("mod", "edit", "-json"));
const mo = mod.Require.find(m => m.Path === "github.com/k1LoW/mo");
const source = JSON.parse(go("mod", "download", "-json", mo.Path + "@" + mo.Version));
const dest = ".build/mo";
const frontend = join(dest, "internal/frontend");

// Go's module cache is read-only. Keep the disposable copy out of git.
rmSync(dest, { recursive: true, force: true });
cpSync(source.Dir, dest, { recursive: true });
chmodSync(dest, 0o755);
for (const path of readdirSync(dest, { recursive: true, withFileTypes: true })) {
  chmodSync(join(path.parentPath, path.name), path.isDirectory() ? 0o755 : 0o644);
}

mkdirSync(join(dest, "desktop"));
cpSync("upstream/bridge.go.in", join(dest, "desktop/bridge.go"));
for (const file of ["components/RestartButton.tsx", "components/EmptyGroupMessage.tsx", "hooks/useFileDrop.ts"]) {
  const target = join(frontend, "src", file);
  if (!existsSync(target)) throw Error("mo integration changed at " + file);
  cpSync(join("upstream", file.split("/").pop()), target);
}
cpSync("resources/icon.png", join(frontend, "public/mymo.png"));

const run = args => execFileSync("pnpm", args, { cwd: frontend, stdio: "inherit" });
run(["install", "--frozen-lockfile"]);
run(["run", "build"]);

const notices = ".build/notices";
mkdirSync(notices, { recursive: true });
cpSync(join(frontend, "CREDITS_FRONTEND"), join(notices, "frontend.txt"));
const root = go("env", "GOROOT");
const license = [join(root, "LICENSE"), join(root, "..", "LICENSE")].find(existsSync);
let text = "Go\n" + readFileSync(license, "utf8");
const modules = go("list", "-deps", "-f", "{{with .Module}}{{.Path}}\t{{.Version}}\t{{.Dir}}{{end}}", ".");
for (const entry of [...new Set(modules.split("\n"))].sort()) {
  const [name, version, dir] = entry.split("\t");
  if (!name || name === mod.Module.Path) continue;
  text += "\n\n" + name + " " + version + "\n" + readFileSync(join(dir, "LICENSE"), "utf8");
}
writeFileSync(join(notices, "go.txt"), text);
