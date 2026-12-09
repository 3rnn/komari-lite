import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";

const source = readFileSync("src/components/PriceTags.tsx", "utf8");
const css = readFileSync("src/global.css", "utf8");

test("billing tags treat a missing expiry as long term", () => {
  assert.match(source, /expired_at === null \|\| expired_at === undefined/);
  assert.match(source, /expirationDays === null \|\| expirationDays > 36500/);
  assert.match(source, /t\("common\.long_term"\)/);
});

test("billing prices do not expose floating point noise", () => {
  assert.match(source, /price\.toFixed\(2\)/);
  assert.match(source, /\$\{displayPrice\}/);
});

test("billing reads as text: color only marks an expiry within 15 days", () => {
  assert.doesNotMatch(source, /<Badge/);
  assert.match(source, /expirationDays <= 7 \? "danger" : expirationDays <= 15 \? "warning" : "normal"/);
  assert.match(css, /\.admin-billing-expiry\[data-tone="warning"\] \{[\s\S]*color: var\(--amber-11\)/);
  assert.match(css, /\.admin-billing-expiry\[data-tone="danger"\] \{[\s\S]*color: var\(--red-11\)/);
  assert.match(source, /className="admin-billing-line admin-billing-meta"/, "expiry and tags share the second line");
  assert.match(css, /\.admin-billing-tags \{[\s\S]*?text-overflow: ellipsis/);
});
