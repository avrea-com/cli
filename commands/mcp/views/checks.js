// The checks of one commit, as a pull request lists them.
addStyle(`
  .stack { display: flex; gap: 2px; height: 8px; margin: 10px 0 4px; }
  .stack div { border-radius: 3px; min-width: 4px; background: currentColor; }
  .counts { display: flex; gap: 14px; flex-wrap: wrap; }
  .check { display: flex; gap: 8px; align-items: center; padding: 5px 6px; border-bottom: 1px solid var(--rule); cursor: pointer; }
  .check:hover { background: var(--bg-2); }
  .check .name { flex: 1; overflow-wrap: anywhere; }
  .check.job { padding-left: 28px; }
  .check.flow { font-weight: 600; }
  .list { max-height: 460px; overflow: auto; }
`);
const VIEW = { name: "checks", has: (d) => Array.isArray(d.runs), render };
const ORDER = ["bad", "warn", "good", "muted"], LABEL = { bad: "failing", warn: "in progress", good: "successful", muted: "skipped or cancelled" };
let only = "all";

function render() {
  const jobs = data.runs.flatMap((run) => run.jobs.map((job) => ({ ...job, run })));
  const counts = { bad: 0, warn: 0, good: 0, muted: 0 };
  for (const job of jobs) counts[tone(stateOf(job))]++;
  const overall = counts.bad ? "failure" : counts.warn ? "in_progress" : "success";
  const headline = counts.bad ? "Some checks failed" : counts.warn ? "Checks are still running" : "All checks passed";
  const stack = el("div", "stack"), legend = el("div", "counts");
  for (const kind of ORDER) {
    if (!counts[kind]) continue;
    const part = el("div", kind);
    part.style.flex = counts[kind];
    stack.append(part);
    const item = el("span");
    item.append(icon({ bad: "failure", warn: "in_progress", good: "success", muted: "skipped" }[kind]), " " + counts[kind] + " " + LABEL[kind]);
    legend.append(item);
  }
  const options = [["all", "All " + jobs.length]].concat(ORDER.filter((kind) => counts[kind]).map((kind) => [kind, LABEL[kind][0].toUpperCase() + LABEL[kind].slice(1)]));
  const tools = el("div", "tools"), list = el("div", "list");
  tools.append(chips(options, only, (value) => { only = value; render(); }));
  const runs = data.runs.slice().sort((a, b) => ORDER.indexOf(tone(stateOf(a))) - ORDER.indexOf(tone(stateOf(b))));
  for (const run of runs) {
    const shown = run.jobs.filter((job) => only === "all" || tone(stateOf(job)) === only)
      .sort((a, b) => ORDER.indexOf(tone(stateOf(a))) - ORDER.indexOf(tone(stateOf(b))));
    if (!shown.length && (only !== "all" || run.jobs.length)) continue;
    const flow = el("div", "check flow");
    flow.append(icon(stateOf(run)), el("span", "name", run.workflow_name), el("span", "dim", run.event), el("span", "dim num", duration(run.duration_seconds)));
    flow.addEventListener("click", () => openLink(data.run_url_prefix && data.run_url_prefix + run.run_id));
    list.append(flow);
    for (const job of shown) {
      const row = el("div", "check job"), state = stateOf(job);
      row.append(icon(state), el("span", "name", job.job_name), el("span", tone(state), state.replace(/_/g, " ")), el("span", "dim num", duration(job.duration_seconds)));
      row.addEventListener("click", () => openLink(data.job_url_prefix && data.job_url_prefix + job.job_id));
      list.append(row);
    }
  }
  const failing = jobs.filter((job) => tone(stateOf(job)) === "bad");
  root.replaceChildren(
    heading(headline, [data.title, data.repository, data.branch, (data.head_sha || "").slice(0, 7)].filter(Boolean).join(" · "), overall,
      failing.length && button("Ask the agent about the failures", () => say("Diagnose the failing checks of commit " + data.head_sha.slice(0, 7) + " in " + data.repository + ": " +
        [...new Set(failing.map((job) => job.run.run_id))].join(", ") + "."))),
    stack, legend, tools, list);
}
