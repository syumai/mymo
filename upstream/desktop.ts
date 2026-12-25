import "./desktop.css";

// Resolve MyGo's language before importing modules with static UI labels.
async function start() {
  try {
    const response = await fetch("/mymo/locale");
    const { locale, choice } = await response.json();
    document.documentElement.lang = locale;
    document.documentElement.dataset.locale = choice;
  } catch {
    document.documentElement.lang = "en";
  }
  await import("./main");
}
void start();

// Embedded WebViews do not all give modifier clicks a browser tab.
// Keep plain clicks in mo and route modified document links through MyGo.
function openBeside(event: MouseEvent) {
  if (event.defaultPrevented || !event.isTrusted || !(event.target instanceof Element)) return;
  if (event.button !== 1 && !(event.button === 0 && (event.metaKey || event.ctrlKey))) return;
  const link = event.target.closest("a[href]");
  const href = link?.getAttribute("href");
  if (!href?.startsWith("/") || href.startsWith("//")) return;
  const url = new URL(href, location.href);
  if (!url.searchParams.has("file") && !url.searchParams.has("from")) return;
  event.preventDefault();
  window.open(url.href, "_blank");
}
document.addEventListener("click", openBeside);
document.addEventListener("auxclick", openBeside);
