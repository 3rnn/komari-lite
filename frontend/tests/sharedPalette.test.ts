import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";

const read = (path: string) => readFileSync(new URL(path, import.meta.url), "utf8");

function tokens(css: string, selector: ":root" | ".dark"): Map<string, string> {
  const pattern = new RegExp(`(?:^|\\n)${selector.replace(".", "\\.")}\\s*\\{([^}]*)\\}`, "g");
  for (const block of css.matchAll(pattern)) {
    if (!block[1].includes("--background:")) continue;
    return new Map([...block[1].matchAll(/(--[\w-]+):\s*([^;]+);/g)].map((m) => [m[1], m[2].trim().toLowerCase()]));
  }
  throw new Error(`no ${selector} palette block`);
}

const shared: Array<[admin: string, glass: string]> = [
  ["--background", "--background"],
  ["--foreground", "--foreground"],
  ["--card", "--card-solid"],
  ["--card-foreground", "--card-foreground"],
  ["--primary", "--primary"],
  ["--primary-foreground", "--primary-foreground"],
  ["--muted", "--muted"],
  ["--muted-foreground", "--muted-foreground"],
  ["--border", "--border"],
  ["--ring", "--ring"],
];

for (const mode of [":root", ".dark"] as const) {
  test(`admin UI and public Glass dashboard share one ${mode === ":root" ? "light" : "dark"} palette`, () => {
    const admin = tokens(read("../src/global.css"), mode);
    const glass = tokens(read("../script/glass-visual.css"), mode);
    for (const [adminToken, glassToken] of shared) {
      assert.equal(
        admin.get(adminToken),
        glass.get(glassToken),
        `${adminToken} must equal Glass ${glassToken}; change both palettes together`,
      );
    }
  });
}
