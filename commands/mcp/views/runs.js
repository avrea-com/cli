// Recent workflow runs as the console lists them, with filters and search.
addStyle(`
  .runs { max-height: 460px; }
  .runs td { padding-left: 6px; }
  .runs .what b { font-weight: 600; overflow-wrap: anywhere; }
  .runs .what div { color: var(--ink-2); overflow-wrap: anywhere; }
  .runs td.bar { width: 90px; vertical-align: middle; }
  @media (max-width: 640px) { .runs td.bar { display: none; } }
`);
const VIEW = { name: "runs", has: (d) => Array.isArray(d.runs), render };
const view = { query: "", only: "all" };
const LABEL = { bad: "Failed", warn: "Running", good: "Passed", muted: "Other" };
let body = null, note = null;

function render() {
  const counts = {};
  for (const run of data.runs) counts[tone(stateOf(run))] = (counts[tone(stateOf(run))] || 0) + 1;
  const search = el("input", "grow", null, { type: "search", placeholder: "Filter by title, workflow, branch or commit", "aria-label": "Filter runs" });
  search.addEventListener("input", () => { view.query = search.value.toLowerCase(); fill(); });
  const tools = el("div", "tools"), filters = el("span");
  const options = [["all", "All " + data.runs.length]].concat(["bad", "warn", "good", "muted"].filter((kind) => counts[kind]).map((kind) => [kind, LABEL[kind] + " " + counts[kind]]));
  const redo = () => filters.replaceChildren(chips(options, view.only, (value) => { view.only = value; redo(); fill(); }));
  redo();
  note = el("span", "dim num");
  tools.append(search, filters, note);
  const scroll = el("div", "runs scroll"), table = el("table");
  body = el("tbody");
  table.append(body);
  scroll.append(table);
  root.replaceChildren(heading("Workflow runs", "Newest first. Click a run to open its page here."), tools, scroll);
  fill();
}

function fill() {
  const top = Math.max(1, ...data.runs.map((run) => run.duration_seconds || 0));
  const rows = data.runs.filter((run) => (view.only === "all" || tone(stateOf(run)) === view.only) &&
    (!view.query || [run.display_title, run.workflow_name, run.head_branch, run.head_sha, (run.repository || {}).full_name].join(" ").toLowerCase().includes(view.query)));
  body.replaceChildren(...rows.map((run) => {
    const line = el("tr", "pick"), what = el("td", "what"), time = el("td", "num", duration(run.duration_seconds) || stateOf(run).replace(/_/g, " ")), bar = el("td", "bar"), acts = el("td", "num");
    bar.append(meter((run.duration_seconds || 0) / top));
    what.append(el("b", "", run.display_title || run.workflow_name),
      el("div", "", [run.workflow_name, (run.repository || {}).full_name, run.head_branch, (run.head_sha || "").slice(0, 7), run.event].filter(Boolean).join(" · ")));
    const first = el("td");
    first.append(icon(stateOf(run)));
    if (tone(stateOf(run)) === "bad") acts.append(button("Diagnose", (event) => { event.stopPropagation(); say("Diagnose Avrea run " + run.run_id + "."); }));
    if (data.run_url_prefix) acts.append(" ", button("Open", (event) => { event.stopPropagation(); openLink(data.run_url_prefix + run.run_id); }));
    line.append(first, what, time, bar, el("td", "num dim", ago(run.created_at)), acts);
    line.addEventListener("click", () => say("Show Avrea run " + run.run_id + "."));
    return line;
  }));
  note.textContent = rows.length + " of " + data.runs.length;
}
