// The tests one job reported: outcome counts, failures with messages, slowest.
addStyle(`
  .stack { display: flex; gap: 2px; height: 8px; margin: 10px 0 4px; }
  .stack div { border-radius: 3px; min-width: 4px; background: currentColor; }
  .counts { display: flex; gap: 14px; flex-wrap: wrap; }
  .tests { max-height: 440px; }
  .test { display: flex; gap: 8px; align-items: center; padding: 5px 8px; border-bottom: 1px solid var(--rule); }
  .test.open, .test.fails { cursor: pointer; }
  .test .name { flex: 1; overflow-wrap: anywhere; }
  .test .name small { color: var(--ink-2); font-size: inherit; }
  .why { margin: 0; padding: 8px 10px 8px 32px; background: var(--bg-2); border-bottom: 1px solid var(--rule); font: 12px/1.5 var(--mono); white-space: pre-wrap; overflow-wrap: anywhere; }
`);
const VIEW = { name: "tests", has: (d) => Array.isArray(d.data), render };
const OUTCOMES = [["failed", "bad"], ["errored", "bad"], ["passed", "good"], ["skipped", "muted"]];
const view = { query: "", only: "all" };
const open = new Set();
let list = null, note = null;

function render() {
  const counts = data.counts || {}, stack = el("div", "stack"), legend = el("div", "counts");
  for (const [outcome, kind] of OUTCOMES) {
    if (!counts[outcome]) continue;
    const part = el("div", kind);
    part.style.flex = counts[outcome];
    stack.append(part);
    const item = el("span");
    item.append(icon(outcome === "passed" ? "success" : outcome), " " + counts[outcome] + " " + outcome);
    legend.append(item);
  }
  data.data.filter((test) => test.failure_summary).slice(0, 2).forEach((test) => open.add(test));
  const search = el("input", "grow", null, { type: "search", placeholder: "Filter tests by name", "aria-label": "Filter tests" });
  search.addEventListener("input", () => { view.query = search.value.toLowerCase(); fill(); });
  const tools = el("div", "tools"), filters = el("span");
  const redo = () => filters.replaceChildren(chips([["all", "All"], ["failing", "Failing"], ["slowest", "Slowest"]], view.only, (value) => { view.only = value; redo(); fill(); }));
  redo();
  note = el("span", "dim num");
  tools.append(search, filters, note);
  list = el("div", "tests scroll");
  const failing = (counts.failed || 0) + (counts.errored || 0);
  root.replaceChildren(
    heading(failing ? failing + " failing tests" : "No failing tests", ["Job " + data.job_id, (data.commit_sha || "").slice(0, 7), "reports " + data.reporting_state].join(" · "), failing ? "failure" : "success",
      failing && button("Ask the agent about the failures", () => say("Explain the failing tests of job " + data.job_id + " and what they have in common."))),
    stack, legend, tools, list);
  fill();
}

function fill() {
  const bad = (test) => test.outcome === "failed" || test.outcome === "errored";
  let rows = data.data.filter((test) => (view.only !== "failing" || bad(test)) &&
    (!view.query || [test.suite, test.class_name, test.name].join(" ").toLowerCase().includes(view.query)));
  rows.sort((a, b) => (view.only === "slowest" ? 0 : bad(b) - bad(a)) || (b.duration_ms || 0) - (a.duration_ms || 0));
  const top = Math.max(1, ...data.data.map((test) => test.duration_ms || 0)), nodes = [];
  for (const test of rows.slice(0, 300)) {
    const line = el("div", "test" + (test.failure_summary ? " fails" : "")), name = el("span", "name"), bar = meter((test.duration_ms || 0) / top);
    bar.style.cssText = "width: 60px; flex: none";
    name.append(test.name || "unknown", " ", el("small", "", [test.class_name, test.suite].filter(Boolean).join(" · ")));
    line.append(icon(test.outcome === "passed" ? "success" : test.outcome), name, bar, el("span", "dim num", test.duration_ms === null || test.duration_ms === undefined ? "" : test.duration_ms >= 1000 ? (test.duration_ms / 1000).toFixed(1) + "s" : Math.round(test.duration_ms) + "ms"));
    nodes.push(line);
    if (!test.failure_summary) continue;
    line.addEventListener("click", () => { if (open.has(test)) open.delete(test); else open.add(test); fill(); });
    if (open.has(test)) nodes.push(el("pre", "why", test.failure_summary));
  }
  list.replaceChildren(...(nodes.length ? nodes : [el("div", "empty test", "No tests match.")]));
  note.textContent = rows.length + " of " + data.data.length + " loaded" + (data.total_count > data.data.length ? " · " + data.total_count + " recorded" : "");
}
