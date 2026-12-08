import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";
import { reloadForNewRelease } from "../src/utils/staleBuild.ts";

function memoryStorage() {
  const values = new Map<string, string>();
  return {
    getItem: (key: string) => values.get(key) ?? null,
    setItem: (key: string, value: string) => void values.set(key, value),
  };
}

test("a tab left open across a release reloads once when an old chunk is gone", () => {
  const storage = memoryStorage();
  let reloads = 0;
  assert.equal(reloadForNewRelease(storage, () => reloads++, 1_000_000), true);
  assert.equal(reloadForNewRelease(storage, () => reloads++, 1_005_000), false);
  assert.equal(reloads, 1);
});

test("a later release can trigger another recovery reload", () => {
  const storage = memoryStorage();
  let reloads = 0;
  reloadForNewRelease(storage, () => reloads++, 1_000_000);
  assert.equal(reloadForNewRelease(storage, () => reloads++, 1_020_000), true);
  assert.equal(reloads, 2);
});

test("the app installs stale-build recovery before rendering", () => {
  const main = readFileSync(new URL("../src/main.tsx", import.meta.url), "utf8");
  assert.ok(main.indexOf("installStaleBuildRecovery();") < main.indexOf("createRoot("));
});
