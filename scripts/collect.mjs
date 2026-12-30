import { copyFileSync, mkdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { createHash, createPublicKey, verify } from "node:crypto";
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
// Only display installers on the download page. MyGo fetches manifests
// and archives directly from the latest published GitHub release.
const downloads = [...files];
if (process.argv[3] === "--updates") {
  const { updates } = JSON.parse(readFileSync("mygo.json", "utf8"));
  const key = createPublicKey({
    key: { kty: "OKP", crv: "Ed25519", x: Buffer.from(updates.publicKey, "base64").toString("base64url") },
    format: "jwk",
  });
  for (const target of new Set(files.map(file => file.split("/")[0]))) {
    const manifest = target + "/update-" + target + ".json";
    const m = JSON.parse(readFileSync("dist/" + manifest, "utf8"));
    const name = `mymo-${version}-${target}.tar.gz`;
    const url = `https://github.com/${updates.github}/releases/download/v${version}/${name}`;
    const archive = target + "/" + name;
    const data = readFileSync("dist/" + archive);
    const digest = createHash("sha256").update(data).digest();
    if (m.version !== version || m.url !== url || m.size !== data.length || m.deltas?.length ||
        !verify(null, digest, key, Buffer.from(m.signature, "base64"))) {
      throw Error("Invalid update for " + target);
    }
    files.push(manifest);
    if (!files.includes(archive)) files.push(archive);
  }
}
const pages = process.argv[3] === "--pages";
const kit = `mymo-${version}-go.tar.gz`;
files.push("build-kit/" + kit);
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
  const links = downloads.filter(f => f.startsWith(prefix)).map(f => {
    const [platform, arch] = f.split("/")[0].split("-");
    const kind = platform === "linux" ? f.split(".").pop() : arch;
    const title = f.endsWith(".tar.gz") ? "tar.gz" : kind === "universal" ? "Universal" : kind;
    return `<a download href="${assets}/${basename(f)}">${title} ↓</a>`;
  });
  const guide = prefix === "darwin-"
    ? '<div class="guide"><a href="mac.html">Mac installation guide</a> · <a href="mac.html#ja" lang="ja">日本語</a></div>'
    : "";
  return `<div class="row"><h3>${label}</h3><div><div class="downloads">${links.join("")}</div>${guide}</div></div>`;
});
const mo = readFileSync(pages ? ".build/release.mod" : "go.mod", "utf8").match(/github\.com\/k1LoW\/mo\s+(v[\w.-]+)/)[1];
const page = readFileSync("docs/index.html", "utf8")
  .replace("{{version}}", "v" + version)
  .replace("{{mo}}", mo)
  .replace("{{assets}}", assets)
  .replace("{{kit}}", assets + "/" + kit)
  .replace("{{downloads}}", html.join("\n"));
writeFileSync(site + "/index.html", page);
for (const file of ["resources/icon.png", "docs/preview.png", "docs/og.png", "docs/mac.html", "docs/layout.css", "LICENSE", "LICENSE-mo"]) {
  copyFileSync(file, site + "/" + basename(file));
}
