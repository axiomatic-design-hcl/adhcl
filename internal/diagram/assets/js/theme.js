/* Color theme: the saved choice or the system scheme, the switch, and token lookup for SVG. */
const THEME_KEY = "adhcl.workbench.theme";
const darkScheme = matchMedia("(prefers-color-scheme: dark)");
const themeSwitch = $("#theme-toggle");
const tokens = new Map();
const tok = (name) => {
  if (!tokens.has(name)) {
    const style = getComputedStyle(document.documentElement);
    tokens.set(name, style.getPropertyValue(name).trim());
  }
  return tokens.get(name);
};

/* Browser storage can be unavailable, for example in a sandboxed frame. */
function savedTheme() {
  try {
    const saved = localStorage.getItem(THEME_KEY);
    return saved === "dark" || saved === "light" ? saved : "";
  } catch {
    return "";
  }
}
function applyTheme(theme) {
  document.documentElement.dataset.theme = theme;
  tokens.clear();
  themeSwitch.setAttribute("aria-pressed", String(theme === "dark"));
}
const isDark = () => document.documentElement.dataset.theme === "dark";
function showTheme(theme) {
  applyTheme(theme);
  redraw();
}

applyTheme(savedTheme() || (darkScheme.matches ? "dark" : "light"));
themeSwitch.addEventListener("click", () => {
  const next = isDark() ? "light" : "dark";
  try {
    localStorage.setItem(THEME_KEY, next);
  } catch {
    /* the choice lasts for the open page */
  }
  showTheme(next);
});
darkScheme.addEventListener("change", (e) => {
  if (!savedTheme()) showTheme(e.matches ? "dark" : "light");
});

/* Printing uses the light theme, including the colors that SVG drawings resolved. */
let printTheme = "";
addEventListener("beforeprint", () => {
  if (!isDark()) return;
  printTheme = "dark";
  showTheme("light");
});
addEventListener("afterprint", () => {
  if (printTheme) showTheme(printTheme);
  printTheme = "";
});
