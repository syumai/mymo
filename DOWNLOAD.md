# Download mymo

**Powered by [k1LoW/mo](https://github.com/k1LoW/mo)**

Thank you to [k1LoW](https://github.com/k1LoW) and the mo contributors for the Markdown viewer, search, live preview and [original logo](LICENSE-mo). mymo is an unofficial desktop app maintained by syumai and built with [MyGo](https://github.com/egoist/mygo).

[Browse mymo releases](https://github.com/syumai/mymo/releases) · [Get the original mo](https://github.com/k1LoW/mo/releases)

**[Install on Mac](https://syumai.github.io/mymo/mac.html)** · [Mac 版インストールガイド（日本語）](https://syumai.github.io/mymo/mac.html#ja)

## Homebrew on macOS and Linux

The [mymo formula](https://github.com/syumai/homebrew-tap/blob/main/Formula/mymo.rb) verifies the release archive and builds the app locally with Go. It includes the compiled web UI. On Linux, install GTK 3 and WebKitGTK 4.1 first.

```sh
brew install syumai/tap/mymo
mymo README.md
```

On macOS, Homebrew keeps the app in its own directory. Launch it with `open "$(brew --prefix mymo)/mymo.app"`. Quit the app before running `brew update && brew upgrade syumai/tap/mymo`. In-app updates are disabled for this build.

## Direct downloads

Use the [download page](https://syumai.github.io/mymo/) to choose the right installer. The `-go.tar.gz` archive is a [build kit](README.md#build-from-a-release-with-go). For v0.1.1 it has a separate `.sha256` file. Other extra archives and JSON files support in-app updates.

| System | Intel or AMD 64-bit | ARM 64-bit |
| --- | --- | --- |
| macOS | amd64.dmg | arm64.dmg |
| Windows | setup ending in amd64.exe | setup ending in arm64.exe |
| Linux | amd64.deb or x86_64.rpm | arm64.deb or aarch64.rpm |

- **macOS** — The universal DMG has no CPU suffix and runs on both Intel and Apple silicon. Open the disk image and drag mymo.app to Applications. Builds are signed ad hoc and have not been notarized by Apple. If Apple can’t verify mymo, click **Done** to keep the app. The [Mac installation guide](https://syumai.github.io/mymo/mac.html) explains how to review the warning and where to find **Open Anyway**. If macOS reports damage or malware, leave the app closed and check [Apple’s guidance](https://support.apple.com/en-us/102445).
- **Windows** — Run the installer for your processor. The app uses the WebView2 Runtime. Both the installer and app are unsigned. Windows may show an unknown publisher warning or block installation. Review the source before proceeding and respect your device policy.
- **Linux** — Install the package for your distribution. A tar.gz archive is also available for each architecture. Extract the archive to its own writable directory and run `./mymo` there. Keep the extracted files together. The app uses GTK 3 and WebKitGTK 4.1.

Use SHA256SUMS from the same release to verify your download. Open the Help menu in mymo to find the bundled version of mo, the upstream repository and license notices.

## In-app updates for direct downloads

On first launch, choose **Manually**, **Notify Me** or **Install Automatically**. Background checks are off until you opt in. You can change this under **View → Settings → Update Settings**. To check now, use **Help → Check for Updates**.

With checks enabled, mymo contacts GitHub after launch and daily while running. It checks the latest published stable release for your platform. MyGo verifies the downloaded archive against the update key embedded in mymo. Automatic installs take effect on the next launch. When restarting after an update, mymo tries to reopen the previous windows and local documents. It temporarily saves their paths in the app’s user data folder.

Install mymo in a writable location for in-app updates. For system-managed installations, including DEB and RPM, use your package manager to install the next release. If you have an earlier test build without an updater, install this release manually once.
