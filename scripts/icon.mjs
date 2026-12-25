// Keep the shape and fill of mo's MIT-licensed logo. Only the tile is ours.
import { readFileSync, writeFileSync } from "node:fs";
import { execFileSync } from "node:child_process";

const logo = readFileSync(".build/mo/images/logo.svg", "utf8");
const mark = logo.match(/<path [^>]*\/>/g);
if (mark?.length !== 1 || !logo.includes('viewBox="0 0 1200 1200"')) {
  throw Error("Check mo's new logo before regenerating the app icon");
}
const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="1024" height="1024" viewBox="0 0 1024 1024">
  <defs>
    <linearGradient id="tile" x1=".4" y1="0" x2=".6" y2="1">
      <stop stop-color="#334654"/><stop offset="1" stop-color="#15222d"/>
    </linearGradient>
    <linearGradient id="rim" x1="0" y1="0" x2="0" y2="1">
      <stop stop-color="#617481"/><stop offset="1" stop-color="#101b26"/>
    </linearGradient>
  </defs>
  <rect x="96" y="108" width="832" height="832" rx="191" fill="#0d1720" opacity=".18"/>
  <rect x="96" y="96" width="832" height="832" rx="191" fill="url(#rim)"/>
  <rect x="100" y="100" width="824" height="824" rx="187" fill="url(#tile)"/>
  <g transform="translate(92 92) scale(.7)" fill-rule="evenodd">${mark[0]}</g>
</svg>`;
writeFileSync(".build/icon.svg", svg);
execFileSync("sips", ["-s", "format", "png", ".build/icon.svg", "--out", "resources/icon.png"]);
