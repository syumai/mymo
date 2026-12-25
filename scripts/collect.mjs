import { copyFileSync, mkdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { createHash } from "node:crypto";
import { basename } from "node:path";

// MyGo can skip a platform tool it cannot find. Fail before release if
// any expected asset is missing, even if the build exited successfully.
const version = process.argv[2];
if (!/^\d+\.\d+\.\d+$/.test(version)) throw Error("Expected version X.Y.Z");
const files = [];
for (const arch of ["arm64", "amd64"]) {
  const rpm = arch === "arm64" ? "aarch64" : "x86_64";
  files.push(
    `darwin-${arch}/mymo-${version}-${arch}.dmg`,
    `windows-${arch}/mymo-setup-${version}-${arch}.exe`,
    `linux-${arch}/mymo-${version}-linux-${arch}.tar.gz`,
    `linux-${arch}/mymo_${version}_${arch}.deb`,
    `linux-${arch}/mymo-${version}-1.${rpm}.rpm`,
  );
}
files.push(`darwin-universal/mymo-${version}.dmg`);
const out = "dist/assets";
rmSync(out, { recursive: true, force: true });
mkdirSync(out);
const sums = files.map(file => {
  const data = readFileSync("dist/" + file);
  if (!data.length) throw Error(file + " is empty");
  const name = basename(file);
  copyFileSync("dist/" + file, out + "/" + name);
  return createHash("sha256").update(data).digest("hex") + "  " + name;
});
writeFileSync(out + "/SHA256SUMS", sums.sort().join("\n") + "\n");

// Offline distribution page. Only link files from this build.
const rows = [
  ["macOS", "darwin-"],
  ["Windows", "windows-"],
  ["Linux · amd64", "linux-amd64"],
  ["Linux · arm64", "linux-arm64"],
];
const html = rows.map(([label, prefix]) => {
  const links = files.filter(f => f.startsWith(prefix)).map(f => {
    const [platform, arch] = f.split("/")[0].split("-");
    const kind = platform === "linux" ? f.split(".").pop() : arch;
    const title = f.endsWith(".tar.gz") ? "tar.gz" : kind === "universal" ? "Universal" : kind;
    return `<a download href="assets/${basename(f)}">${title} ↓</a>`;
  });
  return `<div class="row"><h3>${label}</h3><div class="downloads">${links.join("")}</div></div>`;
});
const mo = readFileSync("go.mod","utf8").match(/github\.com\/k1LoW\/mo\s+(v[\w.-]+)/)[1];
const page = readFileSync("docs/index.html", "utf8")
  .replace("{{version}}", "v" + version)
  .replace("{{mo}}", mo)
  .replace("{{downloads}}", html.join("\n"));
writeFileSync("dist/index.html", page);
for (const file of ["resources/icon.png", "docs/preview.png", "LICENSE", "LICENSE-mo"]) {
  copyFileSync(file, "dist/" + basename(file));
}
