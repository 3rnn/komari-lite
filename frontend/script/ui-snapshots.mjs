import { mkdirSync } from "node:fs";
import { chromium } from "playwright";

const [base, outDir, username, password] = process.argv.slice(2);
if (!base || !outDir || !username || !password) {
  throw new Error("usage: ui-snapshots.mjs <base-url> <out-dir> <username> <password>");
}

const adminRoutes = [
  "/admin",
  "/admin/servers",
  "/admin/sessions",
  "/admin/account",
  "/admin/settings/site",
  "/admin/settings/dashboard",
  "/admin/settings/custom",
  "/admin/settings/notification",
  "/admin/settings/general",
  "/admin/settings/metrics",
  "/admin/settings/account-security",
  "/admin/notification/offline",
  "/admin/notification/load",
  "/admin/notification/general",
  "/admin/notification/traffic-report",
  "/admin/notification/ping-loss",
  "/admin/ping",
  "/admin/logs",
];

const viewports = {
  desktop: { width: 1440, height: 900 },
  mobile: { width: 390, height: 844 },
};

mkdirSync(outDir, { recursive: true });
const browser = await chromium.launch();
const failures = [];

for (const scheme of ["dark", "light"]) {
  for (const [device, viewport] of Object.entries(viewports)) {
    const context = await browser.newContext({ viewport, colorScheme: scheme, locale: "en-US" });
    await context.addInitScript((appearance) => {
      localStorage.setItem("appearance", JSON.stringify(appearance));
    }, scheme);
    const page = await context.newPage();
    page.on("pageerror", (error) => failures.push(`${scheme}/${device} ${page.url()}: ${error.message}`));

    const shoot = async (route, name) => {
      const response = await page.goto(base + route, { waitUntil: "networkidle" });
      if (!response || response.status() >= 400) failures.push(`${route} returned ${response?.status()}`);
      await page.screenshot({ path: `${outDir}/${scheme}-${device}-${name}.png`, fullPage: true });
    };

    await shoot("/", "public");
    await shoot("/admin", "login");
    const login = await context.request.post(`${base}/api/login`, {
      data: { username, password },
      headers: { Origin: base },
    });
    if (!login.ok()) throw new Error(`login failed: ${login.status()} ${await login.text()}`);
    for (const route of adminRoutes) {
      await shoot(route, route.slice(1).replaceAll("/", "_"));
    }
    await context.close();
  }
}

await browser.close();
if (failures.length) {
  console.error(failures.join("\n"));
  process.exit(1);
}
