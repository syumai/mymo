# mymo releases

## 0.1.2

This release improves Find in Page. The viewer is powered by [k1LoW/mo v1.8.2](https://github.com/k1LoW/mo/tree/v1.8.2).

- Keep the current match in view when scrolling past the first heading. Enter and Shift+Enter now move through long documents without jumping back to the first match.
- Clear old highlights when typing or using an input method. Searching for `Go言語` no longer leaves `Go` highlighted in `Google`.
- Match the find bar to the viewer’s light and dark themes and show keyboard shortcuts on its buttons.
- Include the [Homebrew](https://github.com/syumai/homebrew-tap) build kit in the release checksums. It bundles the compiled web interface and Go dependencies for local builds.

## 0.1.1

The first desktop release of mymo is powered by [k1LoW/mo](https://github.com/k1LoW/mo). Thank you to k1LoW and the mo contributors for the viewer, live preview, search and original logo.

- Open Markdown files and folders with a picker or drag and drop.
- Create named groups from the toolbar. Each window can show a different group.
- Search the current page with Cmd+F or Ctrl+F and navigate matches with Enter or Shift+Enter.
- Compare documents in separate windows with a shared file tree.
- Navigate with the arrow keys and choose English or Japanese and your preferred fonts.
- Choose manual checks, update notifications or automatic installation on supported desktop installs.

The macOS app is signed ad hoc and has no Apple notarization. The Windows binaries are unsigned. See the [installation guide](https://github.com/syumai/mymo/blob/main/DOWNLOAD.md) before opening a download.
