import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { runInNewContext } from "node:vm";
import test from "node:test";
import * as React from "react";
import { jsx, jsxs } from "react/jsx-runtime";
import { act, create } from "react-test-renderer";
import { resolveNodePingSelection } from "../script/glass-ping-view.mjs";

globalThis.IS_REACT_ACT_ENVIRONMENT = true;
const dist = new URL("../../backend/web/public/bundledThemes/Glass/dist/", import.meta.url);
const html = readFileSync(new URL("index.html", dist), "utf8");
const name = html.match(/3859ru-[a-f0-9]{8}\.js/)[0];
const code = readFileSync(new URL(`_next/static/chunks/${name}`, dist), "utf8");
const nodes = [
  { uuid: "green", name: "greencloud", online: true, display_ping_task_ids: [3] },
  { uuid: "edge", name: "edge", online: false },
];
function homepage(storage, globals = {}) {
  const start = code.indexOf("function rW()");
  const end = code.indexOf("let rV=", start);
  return runInNewContext(`${code.slice(start, end)};({ rW, glassNodeTable })`, {
    R: React, L: { jsx, jsxs }, localStorage: storage,
    eB: () => ({ nodes, sitename: "Test Panel", metricRetention: { pingHours: 24 } }),
    rH: () => jsx("section", { children: "Overview" }),
    rz: props => jsx("div", { id: "nodes", ...props }),
    eS: () => 0, eA: value => value, eE: Math.max, resolveNodePingSelection,
    ...globals,
  });
}
const viewButton = (tree, name) => tree.root.findAllByType("button").find(button => button.props.children === name);

test("list defaults, search filters both views and saved cards preferences survive reopening", async () => {
  const saved = new Map();
  const { rW } = homepage({ getItem: key => saved.get(key), setItem: (key, value) => saved.set(key, value) });
  let tree;
  await act(() => { tree = create(jsx(rW, {})); });
  assert.equal(viewButton(tree, "List").props["aria-pressed"], true);
  await act(() => tree.root.findByType("input").props.onChange({ target: { value: " GREEN " } }));
  assert.deepEqual(tree.root.findByProps({ id: "nodes" }).props.visibleNodes, [nodes[0]]);
  await act(() => viewButton(tree, "Cards").props.onClick());
  assert.equal(viewButton(tree, "Cards").props["aria-pressed"], true);
  assert.deepEqual(tree.root.findByProps({ id: "nodes" }).props.visibleNodes, [nodes[0]]);
  assert.equal(saved.get("komari-glass-node-view"), "cards");
  await act(() => tree.unmount());
  await act(() => { tree = create(jsx(rW, {})); });
  assert.equal(viewButton(tree, "Cards").props["aria-pressed"], true);
  await act(() => tree.unmount());
});

test("invalid preferences and blocked storage leave a usable list and toggle", async () => {
  for (const storage of [
    { getItem: () => "invalid", setItem: () => {} },
    { getItem: () => { throw Error("disabled"); }, setItem: () => { throw Error("disabled"); } },
  ]) {
    let tree;
    await act(() => { tree = create(jsx(homepage(storage).rW, {})); });
    assert.equal(viewButton(tree, "List").props["aria-pressed"], true);
    await act(() => viewButton(tree, "Cards").props.onClick());
    assert.equal(viewButton(tree, "Cards").props["aria-pressed"], true);
    await act(() => tree.unmount());
  }
});

test("list columns show the same selected probe and one-hour window as the card", async () => {
  const { glassNodeTable } = homepage({}, {
    useGlassNodePing(uuid, enabled, hours, selection) {
      assert.equal(uuid, "green");
      assert.equal(enabled, true);
      assert.equal(hours, 1);
      assert.equal(selection.preferredId, 3);
      assert.equal(selection.showAll, false);
      return { selectedName: "CU", latencyDisplay: "885 ms", lossDisplay: "3.4%" };
    },
  });
  let tree;
  await act(() => { tree = create(jsx(glassNodeTable, {
    nodes: [nodes[0]], settings: { showCarrierPing: true }, pingEnabled: true,
  })); });
  assert.equal(tree.root.findByType("a").props.href, "/instance/green");
  const out = JSON.stringify(tree.toJSON());
  assert.match(out, /Latency · 1h avg/);
  assert.match(out, /"CU"/);
  assert.match(out, /"885 ms"/);
  assert.match(out, /"3.4%"/);
  assert.doesNotMatch(out, /"CT"|"CM"/);
  await act(() => tree.unmount());
});

test("list headers sort by value, keep offline nodes last, and remember the choice", async () => {
  const saved = new Map();
  const storage = { getItem: key => saved.get(key) ?? null, setItem: (key, value) => saved.set(key, value), removeItem: key => saved.delete(key) };
  const fleet = [
    { uuid: "b", name: "beta", online: true, cpu: 10 },
    { uuid: "a", name: "alpha", online: true, cpu: 70 },
    { uuid: "z", name: "zulu", online: false, cpu: 99 },
  ];
  const { glassNodeTable } = homepage(storage, { useGlassNodePing: () => ({ tasks: [] }) });
  let tree;
  await act(() => { tree = create(jsx(glassNodeTable, { nodes: fleet, settings: {}, pingEnabled: false })); });
  const names = () => tree.root.findAllByType("a").map(link => link.props.href.split("/").pop());
  const sortButton = label => tree.root.findAll(node => node.type === "button" && node.props.title === `Sort by ${label}`)[0];
  assert.deepEqual(names(), ["b", "a", "z"], "configured order until a header is chosen");
  await act(() => sortButton("CPU").props.onClick());
  assert.deepEqual(names(), ["a", "b", "z"], "highest CPU first, offline last");
  await act(() => sortButton("CPU").props.onClick());
  assert.deepEqual(names(), ["b", "a", "z"]);
  assert.equal(JSON.parse(saved.get("komari-glass-node-sort")).direction, "asc");
  await act(() => sortButton("Node").props.onClick());
  assert.deepEqual(names(), ["a", "b", "z"]);
  await act(() => tree.unmount());
  await act(() => { tree = create(jsx(glassNodeTable, { nodes: fleet, settings: {}, pingEnabled: false })); });
  assert.deepEqual(names(), ["a", "b", "z"], "sort survives reopening");
  await act(() => tree.unmount());
});

test("the Reset column shows the next traffic reset in Shanghai time and sorts soonest first", async () => {
  const fixed = Date.UTC(2026, 11, 9, 4);
  class FixedDate extends Date {
    constructor(...args) { super(...(args.length ? args : [fixed])); }
    static now() { return fixed; }
  }
  const fleet = [
    { uuid: "late", name: "late", online: true, traffic_reset_day: 7 },
    { uuid: "soon", name: "soon", online: true, traffic_reset_day: 10 },
    { uuid: "short", name: "short", online: true, traffic_reset_day: 31 },
    { uuid: "none", name: "none", online: true, traffic_reset_day: 0 },
  ];
  const storage = { getItem: () => null, setItem() {}, removeItem() {} };
  const { glassNodeTable } = homepage(storage, { useGlassNodePing: () => ({ tasks: [] }), Date: FixedDate });
  let tree;
  await act(() => { tree = create(jsx(glassNodeTable, { nodes: fleet, settings: {}, pingEnabled: false })); });
  const cells = () => tree.root.findAll(node => node.type === "td" && node.props.className === "node-cell-reset node-cell-secondary");
  const text = cell => cell.findAll(node => node.type === "span" && typeof node.props.children === "string").map(span => span.props.children).join(" ") || cell.props.children;
  assert.deepEqual(cells().map(text), ["Jan 7 in 29d", "Dec 10 tomorrow", "Dec 31 in 22d", "—"]);
  const sortButton = tree.root.findAll(node => node.type === "button" && node.props.title === "Sort by Reset")[0];
  await act(() => sortButton.props.onClick());
  assert.deepEqual(tree.root.findAllByType("a").map(link => link.props.href.split("/").pop()), ["soon", "short", "late", "none"]);
  await act(() => tree.unmount());
});
