// A repository's build cache: use against the quota, by type, and entries.
addStyle(`
  .types { display: grid; grid-template-columns: auto 1fr auto auto; gap: 4px 12px; align-items: center; margin-top: 10px; }
  .entries { max-height: 360px; }
  .entries table { min-width: 560px; }
  .entries th { position: sticky; top: 0; background: var(--bg); }
  .entries td, .entries th { padding-left: 8px; }
  td.key { font-family: var(--mono); font-size: 12px; overflow-wrap: anywhere; }
  td.bar { width: 90px; vertical-align: middle; }
  td.type { white-space: nowrap; }
  .types .track { min-width: 40px; }
  @media (max-width: 640px) { td.bar, th.bar { display: none; } .entries table { min-width: 0; } }
`);
const VIEW = { name: "cache", has: (d) => Array.isArray(d.entries), render };
const view = { query: "", only: "all", sort: "size_bytes", down: true };
let body = null, count = null;

function render() {
  const usage = data.usage || {}, total = usage.total_size_bytes || 0;
  const types = el("div", "types");
  for (const type of (usage.by_type || []).slice().sort((a, b) => b.size_bytes - a.size_bytes)) {
    types.append(el("span", "", type.cache_type), meter(total ? type.size_bytes / total : 0), el("span", "num", bytes(type.size_bytes)), el("span", "num dim", type.entry_count + " entries"));
  }
  const gauge = meter(usage.quota_bytes ? total / usage.quota_bytes : 0);
  gauge.style.cssText = "height: 10px; margin-top: 10px";
  const search = el("input", "grow", null, { type: "search", placeholder: "Filter by key or ref", "aria-label": "Filter entries" });
  search.addEventListener("input", () => { view.query = search.value.toLowerCase(); fill(); });
  const tools = el("div", "tools"), filters = el("span");
  count = el("span", "dim num");
  const redo = () => { filters.replaceChildren(chips([["all", "All"], ["unread", "Never read"]], view.only, (value) => { view.only = value; redo(); fill(); })); };
  redo();
  tools.append(search, filters, count);
  const table = el("table"), head = el("tr"), scroll = el("div", "entries scroll");
  for (const [key, label] of [["key", "Key"], ["cache_type", "Type"], ["size_bytes", "Size"], ["hit_count", "Reads"], ["created_at", "Created"], ["last_accessed_at", "Last read"]]) {
    const cell = el("th", key === "key" || key === "cache_type" ? "" : "num", label, { "data-sort": key });
    cell.addEventListener("click", () => { view.down = view.sort === key ? !view.down : key !== "key"; view.sort = key; fill(); });
    head.append(cell);
    if (key === "size_bytes") head.append(el("th", "bar"));
  }
  body = el("tbody");
  table.append(el("thead"), body);
  table.firstChild.append(head);
  scroll.append(table);
  root.replaceChildren(
    heading("Build cache · " + data.repository, bytes(total) + " of " + bytes(usage.quota_bytes || 0) + " used" + (usage.over_quota ? " · over quota" : ""), null,
      button("Share with the agent", share)),
    gauge, types, tools, scroll);
  fill();
}

function shown() {
  const rows = data.entries.filter((entry) => (view.only === "all" || !entry.hit_count) &&
    (!view.query || (entry.key + " " + (entry.ref || "")).toLowerCase().includes(view.query)));
  const order = view.down ? -1 : 1;
  return rows.sort((a, b) => { const x = a[view.sort] ?? "", y = b[view.sort] ?? ""; return (x > y ? 1 : x < y ? -1 : 0) * order; });
}

function fill() {
  const rows = shown(), top = Math.max(1, ...data.entries.map((entry) => entry.size_bytes));
  body.replaceChildren(...rows.slice(0, 300).map((entry) => {
    const line = el("tr"), bar = el("td", "bar");
    bar.append(meter(entry.size_bytes / top));
    line.append(el("td", "key", entry.key + (entry.ref ? "  @" + entry.ref : "")), el("td", "type", entry.cache_type), el("td", "num", bytes(entry.size_bytes)), bar, el("td", "num", entry.hit_count || 0),
      el("td", "num dim", ago(entry.created_at)), el("td", "num dim", entry.last_accessed_at ? ago(entry.last_accessed_at) : "never"));
    return line;
  }));
  count.textContent = rows.length + " of " + data.entries.length + " entries · " + bytes(rows.reduce((sum, entry) => sum + entry.size_bytes, 0));
}

function share() {
  const rows = shown();
  tellModel("In the build cache of " + data.repository + " the user filtered to " + rows.length + " entries (" + (view.only === "unread" ? "never read" : "all") +
    (view.query ? ", matching \"" + view.query + "\"" : "") + "), " + bytes(rows.reduce((sum, entry) => sum + entry.size_bytes, 0)) + " together. Largest:\n" +
    rows.slice().sort((a, b) => b.size_bytes - a.size_bytes).slice(0, 40).map((entry) => entry.cache_type + " " + entry.key + " " + bytes(entry.size_bytes) + " reads " + (entry.hit_count || 0)).join("\n"));
  count.textContent = "Shared " + rows.length + " entries";
}
