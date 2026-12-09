// Injected into the pinned Glass module with its React runtime and formatters.
function rW() {
  const { nodes, metricRetention } = eB();
  const [view, setView] = R.useState("list");
  const [search, setSearch] = R.useState("");
  R.useEffect(() => {
    try {
      const saved = localStorage.getItem("komari-glass-node-view");
      if (saved === "cards" || saved === "list") setView(saved);
    } catch { /* The default view is usable with storage disabled. */ }
  }, []);
  function selectView(next) {
    setView(next);
    try { localStorage.setItem("komari-glass-node-view", next); } catch { /* Optional preference. */ }
  }
  const query = search.trim().toLowerCase();
  const visibleNodes = query
    ? nodes.filter(node => node.name.toLowerCase().includes(query))
    : nodes;
  const pingEnabled = metricRetention.pingHours >= 1;

  return L.jsxs("div", {
    className: "glass-node-home",
    "data-node-view": view,
    children: [
      L.jsx(rH, {}),
      L.jsxs("section", { "aria-labelledby": "glass-nodes", children: [
        L.jsxs("div", {
          className: "node-view-toolbar",
          children: [
            L.jsx("h2", { id: "glass-nodes", className: "glass-section-title", children: "Nodes" }),
            L.jsxs("div", { className: "node-view-controls", children: [
              L.jsx("input", { className: "node-view-search", type: "search", "aria-label": "Find a node",
                placeholder: "Find a node", value: search, onChange: event => setSearch(event.target.value) }),
              L.jsx("div", { className: "node-view-switch", role: "group", "aria-label": "Node view", children:
                [["list", "List"], ["cards", "Cards"]].map(([value, label]) => L.jsx("button", {
                  type: "button", "aria-pressed": value === view, onClick: () => selectView(value), children: label,
                }, value)),
              }),
            ] }),
          ],
        }),
        L.jsx(rz, { visibleNodes, view, pingEnabled }),
      ] }),
    ],
  });
}

const glassSortStorageKey = "komari-glass-node-sort";
const glassMonthNames = ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"];

function glassNextTrafficReset(resetDay, now = Date.now()) {
  const day = Math.trunc(Number(resetDay));
  if (!(day >= 1 && day <= 31)) return null;
  const parts = Object.fromEntries(new Intl.DateTimeFormat("en-CA", { timeZone: "Asia/Shanghai", year: "numeric", month: "numeric", day: "numeric" })
    .formatToParts(new Date(now)).map(part => [part.type, Number(part.value)]));
  const resetIn = (year, month) => Math.min(day, new Date(Date.UTC(year, month, 0)).getUTCDate());
  let [year, month] = [parts.year, parts.month];
  if (parts.day >= resetIn(year, month)) [year, month] = month === 12 ? [year + 1, 1] : [year, month + 1];
  const target = resetIn(year, month);
  const days = Math.round((Date.UTC(year, month - 1, target) - Date.UTC(parts.year, parts.month - 1, parts.day)) / 86400000);
  return { label: `${glassMonthNames[month - 1]} ${target}`, days };
}

function glassNodeSortValue(node, key, latencies) {
  if (key === "name") return node.name.toLowerCase();
  if (key === "reset") return glassNextTrafficReset(node.traffic_reset_day)?.days ?? null;
  if (!node.online) return null;
  const ratio = (used, total) => total > 0 && Number.isFinite(used) ? used / total : null;
  if (key === "uptime") return Number.isFinite(node.uptime) ? node.uptime : null;
  if (key === "cpu") return Number.isFinite(node.cpu) ? node.cpu : null;
  if (key === "memory") return ratio(node.ram, node.mem_total);
  if (key === "disk") return ratio(node.disk, node.disk_total);
  if (key === "traffic") {
    const used = eE(node.net_total_up, node.net_total_down, node.traffic_limit_type);
    return node.traffic_limit > 0 ? ratio(used, node.traffic_limit) : null;
  }
  if (key === "latency") return Number.isFinite(latencies[node.uuid]) ? latencies[node.uuid] : null;
  return null;
}

function sortGlassNodes(nodes, sort, latencies = {}) {
  if (!sort) return nodes;
  const direction = sort.direction === "desc" ? -1 : 1;
  return nodes.map((node, index) => ({ node, index, value: glassNodeSortValue(node, sort.key, latencies) }))
    .sort((a, b) => {
      if (a.value === null || b.value === null) return (a.value === null) - (b.value === null) || a.index - b.index;
      const order = typeof a.value === "string" ? a.value.localeCompare(b.value) : a.value - b.value;
      return order * direction || a.index - b.index;
    })
    .map(entry => entry.node);
}

function readGlassNodeSort() {
  try {
    const saved = JSON.parse(localStorage.getItem(glassSortStorageKey) ?? "null");
    if (saved && typeof saved.key === "string" && (saved.direction === "asc" || saved.direction === "desc")) return saved;
  } catch {
    return null;
  }
  return null;
}

function glassNodeTable({ nodes, settings, pingEnabled, goInstance }) {
  const [sort, setSort] = R.useState(readGlassNodeSort);
  const [latencies, setLatencies] = R.useState({});
  const reportLatency = R.useCallback((uuid, value) => setLatencies(previous =>
    previous[uuid] === value ? previous : { ...previous, [uuid]: value }), []);
  const columns = [
    ["Node", "", "name"], ["Uptime", "node-cell-secondary", "uptime"], ["CPU", "node-cell-metric", "cpu"],
    ["Memory", "node-cell-metric", "memory"], ["Disk", "node-cell-metric", "disk"],
    ["Traffic", "node-cell-traffic", "traffic"], ["Reset", "node-cell-reset node-cell-secondary", "reset"],
    ...(pingEnabled ? [["Latency · 1h avg", "node-cell-latency", "latency"], ["Loss · 1h", "", null]] : []),
  ];
  function selectSort(key) {
    const first = key === "name" || key === "reset" ? "asc" : "desc";
    const next = sort?.key !== key ? { key, direction: first }
      : sort.direction === first ? { key, direction: first === "asc" ? "desc" : "asc" } : null;
    setSort(next);
    try {
      if (next) localStorage.setItem(glassSortStorageKey, JSON.stringify(next));
      else localStorage.removeItem(glassSortStorageKey);
    } catch {
      return;
    }
  }
  const header = ([label, className, key]) => {
    if (!key) return L.jsx("th", { scope: "col", className, children: label }, label);
    const active = sort?.key === key;
    return L.jsx("th", { scope: "col", className, "aria-sort": active ? (sort.direction === "asc" ? "ascending" : "descending") : "none",
      children: L.jsxs("button", { type: "button", className: "node-sort", onClick: () => selectSort(key),
        title: `Sort by ${label}`, children: [label, L.jsx("span", { className: "node-sort-mark", "aria-hidden": true,
          children: active ? (sort.direction === "asc" ? "▲" : "▼") : "" })] }),
    }, label);
  };
  return L.jsx("div", { className: "node-table-panel", children: L.jsxs("table", {
    className: "node-table", "aria-labelledby": "glass-nodes", children: [
      L.jsx("thead", { children: L.jsx("tr", { children: columns.map(header) }) }),
      L.jsx("tbody", { children: sortGlassNodes(nodes, sort, latencies).map(node =>
        L.jsx(GlassNodeRow, { node, settings, pingEnabled, goInstance, reportLatency }, node.uuid)),
      }),
    ],
  }) });
}

function GlassNodeRow({ node, settings, pingEnabled, goInstance, reportLatency }) {
  const selection = resolveNodePingSelection(settings.showCarrierPing, { preferredId: settings.preferredPingTaskId },
    node.display_ping_task_ids, node.display_ping_task_id);
  const ping = useGlassNodePing(node.uuid, pingEnabled, 1, selection);
  const reportedLatency = Number.isFinite(ping.avgLatency) ? ping.avgLatency : null;
  R.useEffect(() => { reportLatency?.(node.uuid, reportedLatency); }, [reportLatency, node.uuid, reportedLatency]);
  const tasks = ping.showAll ? ping.tasks : [{
    id: "selected", name: ping.selectedName, avgLatency: ping.avgLatency,
    latencyDisplay: ping.latencyDisplay, lossDisplay: ping.lossDisplay,
  }];
  const meter = percent => L.jsx("span", { className: "node-meter", "aria-hidden": true, children:
    L.jsx("span", { style: { width: `${eA(percent)}%` } }),
  });
  const valueCell = (value, available = true) => {
    const percent = node.online && available && Number.isFinite(value) ? value : null;
    return L.jsxs("td", { className: "node-cell-metric", children: [
      L.jsx("span", { children: percent === null ? "—" : `${percent.toFixed(1)}%` }),
      percent === null ? null : meter(percent),
    ] });
  };
  const uptime = node.online && Number.isFinite(node.uptime) && node.uptime >= 0
    ? `${Math.floor(node.uptime / 86400)}d ${Math.floor(node.uptime / 3600) % 24}h`
    : "—";
  const traffic = eE(node.net_total_up, node.net_total_down, node.traffic_limit_type);
  const hasTraffic = (node.online || node.updated_at_live) && Number.isFinite(traffic) && traffic >= 0;
  const hasQuota = node.traffic_limit > 0;
  const trafficPercent = hasTraffic && hasQuota ? eA(eS(traffic, node.traffic_limit)) : null;
  const reset = glassNextTrafficReset(node.traffic_reset_day);
  const trafficDetails = hasTraffic ? `${eO(traffic)} / ${hasQuota ? eO(node.traffic_limit) : "∞"}` : undefined;
  const probeValues = (valueKey) => tasks.length ? tasks.map(task => L.jsxs("span", {
    className: "node-probe-value", children: [
      task.name && (valueKey === "latencyDisplay" || ping.showAll)
        ? L.jsx("span", { className: "node-probe-name", title: task.name, children: task.name }) : null,
      L.jsx("span", { className: valueKey === "latencyDisplay" && task.avgLatency > 200 ? "node-latency-high" : undefined,
        children: task[valueKey] === "-" ? "—" : task[valueKey] }),
    ],
  }, task.id)) : (ping.loading ? "Loading" : "—");
  return L.jsxs("tr", { children: [
    L.jsx("th", { scope: "row", children: L.jsxs("a", {
      className: "node-table-link", href: `/instance/${encodeURIComponent(node.uuid)}`,
      "aria-label": `View ${node.name} details`,
      onClick: event => {
        if (event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) return;
        event.preventDefault();
        goInstance(node.uuid);
      },
      children: [
        L.jsx("span", { className: "node-status-dot", role: "img", "aria-label": node.online ? "Online" : "Offline",
          "data-online": node.online }),
        L.jsx("span", { className: "node-table-name", title: node.name, children: node.name }),
        L.jsx("span", { className: "glass-spearhead", "aria-hidden": true }),
      ],
    }) }),
    L.jsx("td", { className: "node-cell-secondary", children: uptime }),
    valueCell(node.cpu),
    valueCell(eS(node.ram, node.mem_total), node.mem_total > 0),
    valueCell(eS(node.disk, node.disk_total), node.disk_total > 0),
    L.jsx("td", { className: "node-cell-traffic", title: trafficDetails, children:
      L.jsxs("span", { className: "node-traffic-value", children: [
        L.jsx("span", { children: trafficPercent === null
          ? (hasTraffic ? eO(traffic, 1) : "—") : `${trafficPercent.toFixed(1)}%` }),
        trafficPercent === null
          ? (hasTraffic ? L.jsx("span", { className: "node-traffic-cap", children: "no cap" }) : null)
          : meter(trafficPercent),
      ] }),
    }),
    L.jsx("td", { className: "node-cell-reset node-cell-secondary",
      title: reset ? `Traffic resets on day ${node.traffic_reset_day} of each month` : undefined,
      children: reset ? L.jsxs("span", { className: "node-reset-value", children: [
        L.jsx("span", { children: reset.label }),
        L.jsx("span", { className: "node-reset-in", children: reset.days === 1 ? "tomorrow" : `in ${reset.days}d` }),
      ] }) : "—" }),
    ...(pingEnabled ? [
      L.jsx("td", { className: "node-probes", children: probeValues("latencyDisplay") }),
      L.jsx("td", { className: "node-probes", children: probeValues("lossDisplay") }),
    ] : []),
  ] });
}
