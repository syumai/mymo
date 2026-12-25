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
const pages = process.argv[3] === "--pages";
const site = pages ? ".build/pages" : "dist";
const assets = pages ? `https://github.com/syumai/mymo/releases/download/v${version}` : "assets";
if (pages) {
  // Only the page and its illustrations and notices go to Pages. Never
  // upload the release binaries or the authenticated API response.
  const release = JSON.parse(readFileSync(".build/release.json", "utf8"));
  if (release.isDraft !== false || release.tagName !== "v" + version) {
    throw Error("Expected a matching published release");
  }
  const names = new Set(release.assets.map(asset => asset.name));
  for (const name of [...files.map(file => basename(file)), "SHA256SUMS"]) {
    if (!names.has(name)) throw Error("Missing release asset " + name);
  }
  rmSync(site, { recursive: true, force: true });
  mkdirSync(site, { recursive: true });
} else {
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
}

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
    return `<a download href="${assets}/${basename(f)}">${title} ↓</a>`;
  });
  return `<div class="row"><h3>${label}</h3><div class="downloads">${links.join("")}</div></div>`;
});
const mo = readFileSync(pages ? ".build/release.mod" : "go.mod", "utf8").match(/github\.com\/k1LoW\/mo\s+(v[\w.-]+)/)[1];
const page = readFileSync("docs/index.html", "utf8")
  .replace("{{version}}", "v" + version)
  .replace("{{mo}}", mo)
  .replace("{{access}}", pages ? "<p>Downloads require a GitHub account with access to the private mymo repository.</p>" : "")
  .replace("{{assets}}", assets)
  .replace("{{downloads}}", html.join("\n"));
writeFileSync(site + "/index.html", page);
for (const file of ["resources/icon.png", "docs/preview.png", "LICENSE", "LICENSE-mo"]) {
  copyFileSync(file, site + "/" + basename(file));
}
