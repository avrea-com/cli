// Status board: what avr status prints, as tiles, a run strip and two tables.
addStyle(`
  .tiles { display: grid; grid-template-columns: repeat(auto-fit, minmax(150px, 1fr)); gap: 10px; margin-top: 12px; }
  .tile { border: 1px solid var(--rule); border-radius: 8px; padding: 8px 10px; min-width: 0; }
  .tile .k { color: var(--ink-2); font-size: 12px; }
  .tile .v { font-size: 20px; font-weight: 600; font-variant-numeric: tabular-nums; }
  .tile .d { color: var(--ink-2); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .strip { display: flex; gap: 3px; flex-wrap: wrap; }
  .strip span { cursor: pointer; line-height: 0; }
  .two { display: grid; grid-template-columns: repeat(auto-fit, minmax(420px, 1fr)); gap: 0 24px; }
  .two > div { min-width: 0; }
  td.name { max-width: 0; width: 100%; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
`);
const VIEW = { name: "status", has: (d) => Array.isArray(d.runs), render };
let kind = "jobs", scope = "active";

// A job that was renamed or removed stays in the period's totals.
function stale(row) { return Boolean(row.last_run && data.stale_before && row.last_run < data.stale_before); }

function tile(label, value, detail, extra) {
  const node = el("div", "tile");
  node.append(el("div", "k", label), el("div", "v", value), el("div", "d", detail, { title: detail || "" }));
  if (extra) node.append(extra);
  return node;
}

function render() {
  const keep = (row) => scope === "all" || !stale(row);
  const slowest = data["slowest_" + kind].filter(keep), slowing = data[kind + "_slowing_down"].filter(keep);
  const hidden = data["slowest_" + kind].filter(stale).length;
  const sum = (key) => data.slowest_workflows.reduce((total, row) => total + (row[key] || 0), 0);
  const passed = sum("success_count"), failed = sum("failure_count"), cancelled = sum("cancelled_count");
  const cache = data.cache || {}, share = cache.quota_bytes ? cache.total_size_bytes / cache.quota_bytes : 0;
  const tiles = el("div", "tiles"), worst = slowing[0], slow = slowest.slice().sort((a, b) => b.median_duration_seconds - a.median_duration_seconds)[0];
  const gauge = meter(share);
  gauge.style.marginTop = "6px";
  tiles.append(
    tile("Runs passing, last " + data.since, passed + failed ? Math.round(passed / (passed + failed) * 100) + "%" : "n/a",
      failed + " failed" + (cancelled ? ", " + cancelled + " cancelled" : "") + " of " + (passed + failed + cancelled)),
    tile("Slowest " + kind.slice(0, -1), slow ? duration(slow.median_duration_seconds) : "n/a", slow ? slow.name : "No completed runs"),
    tile("Biggest slowdown", worst ? "+" + Math.round(worst._delta_pct) + "%" : "none", worst ? worst.name : "Nothing got slower"),
    tile("Cache", bytes(cache.total_size_bytes || 0), "of " + bytes(cache.quota_bytes || 0) + (cache.over_quota ? " · over quota" : ""), gauge));

  const strip = el("div", "strip");
  for (const run of data.runs.slice().reverse()) {
    const mark = el("span", "", null, { title: run.workflow_name + " · " + (run.display_title || "") + " · " + stateOf(run) + " · " + duration(run.duration_seconds) });
    mark.append(icon(stateOf(run)));
    mark.addEventListener("click", () => say("Show Avrea run " + run.run_id + "."));
    strip.append(mark);
  }

  const top = Math.max(1, ...slowest.map((row) => row.p95_duration_seconds || row.median_duration_seconds || 0));
  const left = el("div"), right = el("div"), table = el("table"), deltas = el("table");
  table.append(row(["Name", "Runs", "Last run", "Median, p95 mark", "Median", "p95"], "th"));
  for (const item of slowest.slice().sort((a, b) => b.median_duration_seconds - a.median_duration_seconds).slice(0, 10)) {
    const line = row([item.name, item.count, item.last_run ? ago(item.last_run) : "", meter(item.median_duration_seconds / top, item.p95_duration_seconds / top), duration(item.median_duration_seconds), duration(item.p95_duration_seconds)]);
    line.className = "pick";
    line.addEventListener("click", () => say("Chart the duration trends per " + kind.slice(0, -1) + (data.repository ? " for " + data.repository : "") + " and look at \"" + item.name + "\"."));
    table.append(line);
  }
  deltas.append(row(["Name", "Before", "Now", "Change"], "th"));
  for (const item of slowing.slice(0, 10)) {
    const change = el("span", "bad", "▲ +" + Math.round(item._delta_pct) + "%");
    const line = row([item.name, duration(item._prev_median), duration(item._cur_median), change]);
    line.className = "pick";
    line.addEventListener("click", () => say("Why did the " + kind.slice(0, -1) + " \"" + item.name + "\" get slower" + (data.repository ? " in " + data.repository : "") + "?"));
    deltas.append(line);
  }
  left.append(el("h2", "", "Slowest " + kind), slowest.length ? table : el("div", "empty", "No completed runs in the period."));
  right.append(el("h2", "", "Slowing down"), slowing.length ? deltas : el("div", "empty", "Nothing got slower against the period before."));
  const two = el("div", "two");
  two.append(left, right);
  root.replaceChildren(
    heading("CI status · " + (data.repository || data.org), "Last " + data.since + " against the period before it" +
      (hidden && scope === "active" ? " · " + hidden + " " + kind + " without recent runs hidden" : ""),
      null, hidden ? chips([["active", "Still running"], ["all", "All"]], scope, (value) => { scope = value; render(); }) : null, chips([["jobs", "Jobs"], ["workflows", "Workflows"]], kind, (value) => { kind = value; render(); })),
    tiles, el("h2", "", "Newest " + data.runs.length + " runs, oldest first"), data.runs.length ? strip : el("div", "empty", "No runs."), two);
}

function row(cells, tag) {
  const line = el("tr");
  cells.forEach((cell, i) => {
    const node = el(tag || "td", i === 0 ? "name" : "num");
    node.append(cell === undefined || cell === null ? "" : cell);
    if (i === 0) node.title = String(cell);
    line.append(node);
  });
  return line;
}
