<img src="resources/icon.png" width="92" alt="mymo">

# mymo

**An unofficial desktop app for [k1LoW/mo](https://github.com/k1LoW/mo), the local Markdown viewer.**

[k1LoW](https://github.com/k1LoW) and the **mo** contributors built the viewer you see here. Markdown rendering, search, the table of contents, file watching and live preview all come from mo. Thank you for sharing both the code and the original logo.

mymo adds native windows, file dialogs, file associations and desktop installers using [MyGo](https://github.com/egoist/mygo). It is maintained independently by [syumai](https://github.com/syumai). For the original browser and command-line experience, [get mo directly](https://github.com/k1LoW/mo#readme).

[Download mymo](https://syumai.github.io/mymo/) · [Mac installation guide](https://syumai.github.io/mymo/mac.html) · [Installation and updates](DOWNLOAD.md) · [GitHub Releases](https://github.com/syumai/mymo/releases) · [Upstream mo](https://github.com/k1LoW/mo)

![A Markdown document rendered by mo inside mymo](docs/preview.png)

## Install with Homebrew

On macOS and Linux, [syumai’s Homebrew tap](https://github.com/syumai/homebrew-tap) builds mymo locally with Go. Linux requires GTK 3 and WebKitGTK 4.1.

```sh
brew install syumai/tap/mymo
mymo README.md
```

On Mac, you can also launch the app with `open "$(brew --prefix mymo)/mymo.app"`. For other installation methods, see the [download guide](DOWNLOAD.md).

## Read a document

- Drop any combination of Markdown files and folders anywhere in the window. Switch between documents in mo’s sidebar.
- Choose **Open Files…** (⌘O or Ctrl+O) or **Open Folders…** (⇧⌘O or Ctrl+Shift+O). Both pickers support multiple selections.
- Folders include nested Markdown files. A top-level `README.md` opens first when available. mymo applies mo’s Git ignore rules and skips `.git`, `node_modules` and symbolic links during scans.
- Reopen a folder to pick up newly created files. Documents that are already open stay in the sidebar without duplicates.
- Save changes in your editor to update the preview. Closing a document in mymo leaves the file on disk.
- Open **Help** to see the bundled mo version, visit the upstream project or read the licenses.

### Reading preferences and windows

Open **View → Settings…** (⌘, or Ctrl+,) or use the sliders in the lower right. The interface follows the system language, with English and Japanese available. Choose separate installed fonts for text and code. Automatic mode uses Japanese fallback fonts for Japanese text. Choose **mo default** for mo’s original font stack. The **A** button still controls text size.

Use **←** and **→** to read the previous or next document in sidebar order. Folded folders are skipped in the visible tree. The keys stop at the first and last documents and leave search fields and dialogs alone.

**File → New Window** (⌘N or Ctrl+N) opens another view of the current document. To compare two documents, choose **Open in new window** from a file’s menu or ⌘-click / Ctrl-click a Markdown link. Windows showing the same group share its file list, including additions, removals and reordering. Each window keeps its own selection, history and scroll position. Closing a window leaves the list intact.

The app includes mo and its frontend. Running it requires no separate installation of mo, Go or Node.js. MyGo routes requests to mo inside the app without opening a TCP port. As in mo, documents can load remote images and link to local files. Open documents you trust.

## Groups and page search

Use **+** beside the group selector to name a group. Files you pick or drop go into the selected group. Switch groups independently in each window, or move a file to another group from the sidebar. Click **×** beside an empty group to remove it. Group names are saved locally. Files are shared for the current app session.

Choose **View → Find in Page** (⌘F or Ctrl+F) to highlight text in the current document. Use Enter and Shift+Enter to move between matches and Escape to dismiss the bar. The magnifying glass in the toolbar still searches files across the current group.

**About mymo** shows the bundled version of mo with credits to k1LoW and links to the project and license notices.

## Updates

For Homebrew, run `brew update && brew upgrade syumai/tap/mymo`. For builds with in-app updates, open **Help → Check for Updates** or choose how to check in **View → Settings → Update Settings**. Background checks and automatic installation are opt-in. The app verifies signed updates from GitHub Releases. See [supported installations and OS security warnings](DOWNLOAD.md).

## Build from a release with Go

Extract `mymo-X.Y.Z-go.tar.gz` from [GitHub Releases](https://github.com/syumai/mymo/releases/latest), including the hidden `.build` directory. In the extracted directory, use the Go version in `go.mod` or later and your platform’s standard build tools.

```sh
go tool mygo build -skip-dmg -skip-installer
```

The result is in `dist/<platform>-<architecture>/`. This kit includes mo’s compiled frontend, the MyGo CLI source and vendored Go dependencies. Building it needs no Node.js, pnpm or module downloads. In-app updates are disabled. To change the frontend, build from the repository as described below.

## Development

Install Go 1.27.3 or later, Node.js 24 or later, pnpm 10 and make. The first build downloads dependencies.

```sh
make prepare
go run . docs/reading.md
make test
make smoke
```

The smoke test opens two real WebViews and checks the shared file list, independent navigation, arrow keys, relative links, live preview and language switching. Linux needs GTK 3 and WebKitGTK 4.1. On Windows without make, run `node scripts/prepare.mjs` followed by `go run .`.

## Keeping up with mo

- The root `go.mod` and `go.sum` pin mo. Dependabot checks daily and keeps mo updates in their own pull requests. Other Go dependencies have a seven-day cooldown for routine updates. Dependabot checks GitHub Actions weekly.
- `make prepare` copies mo from the verified Go module cache to `.build/mo` and generates a local `go.work`. It builds the frontend using mo's own frozen pnpm lockfile.
- The small local module in `upstream/` exposes the internal mo server APIs that mymo needs. Frontend adapters provide the desktop controls. `scripts/localize.mjs` translates matching UI literals in the temporary copy and reports changed labels during a build. Native messages live in `locales/`. Regenerate their Go accessors with the pinned MyGo CLI’s `generate` command after changing keys. On Windows, WebView2 buffers event streams, so mymo checks file metadata every half second. Other platforms use mo’s event stream. No upstream source tree or patch series is maintained here.
- After an update, run `make test smoke`. If mo changes its logo, run `make icon` on macOS and review the icon and [upstream notice](LICENSE-mo).

## Packaging and releases

On macOS, `make package` builds a universal DMG. Run `make build-kit` to create the Go archive in `dist/build-kit/`. To build every target, install NSIS with `brew install makensis` and run `make packages`. The resulting `dist/assets/` contains 11 packages, the Go archive and SHA256SUMS. Open `dist/index.html` for the offline download page.

After a stable release is published, the [tap workflow](https://github.com/syumai/homebrew-tap/actions/workflows/mymo.yml) checks for a new kit every six hours or on manual dispatch. Both macOS and Linux must pass installation tests before the formula is updated.

The [Test workflow](.github/workflows/ci.yml) runs unit tests, Go vet and a real WebView smoke test on macOS, Linux and Windows for every pull request and push to main. The macOS job also builds all seven targets and verifies the package checksums.

Releases are manual. After adding a version section to CHANGELOG.md and reviewing the changes, a maintainer pushes a `vX.Y.Z` tag. The [Release workflow](.github/workflows/release.yml) tests and packages that tag, then uses GoReleaser to create a **draft** on GitHub. Review the assets and signing status before publishing. Regular merges and dependency updates do not trigger a release. To create the draft locally, run `make release` at the tag with GoReleaser v2, GITHUB_TOKEN and MYGO_UPDATER_PRIVATE_KEY available. Use only one release path per tag.

The release environment is restricted to version tags. Its MYGO_UPDATER_PRIVATE_KEY secret matches the public key in mygo.json. Keep an offline backup. Changing the public key without a migration will strand existing installations. Release builds verify the full signed archives and manifests for seven targets before upload. The two Linux archives are also direct downloads. Publish the reviewed draft as the latest stable release to offer it to installed apps. OS signing and notarization are separate from update signing.

## GitHub Pages

The [Pages workflow](.github/workflows/pages.yml) runs only when started manually. It requires an existing published release tag such as `v1.2.3` and a repository configured for Pages with GitHub Actions as its source. It does not enable Pages. No push, merge or release deploys the site automatically.

The public page links directly to GitHub Release assets. The Pages artifact contains only the download page, the bilingual Mac guide, the icon, the screenshot and two license notices.

## Credits and licenses

mymo is [MIT licensed](LICENSE). The icon preserves the original shape and color of [mo's logo](https://github.com/k1LoW/mo/blob/main/images/logo.svg) and adds a desktop background. The [mo code and logo](LICENSE-mo) are MIT licensed. Each package includes notices for mo, MyGo and other dependencies.
