// A workflow run as a page: jobs, the steps of the chosen job with logs on
// demand, and a timeline of queueing and running.
addStyle(`
  .step { display: flex; gap: 8px; align-items: center; padding: 5px 8px; border-bottom: 1px solid var(--rule); cursor: pointer; }
  .step:hover { background: var(--bg-2); }
  .step .name { flex: 1; overflow-wrap: anywhere; }
  .step .caret { width: 10px; color: var(--muted); }
  .steplog { margin: 0; padding: 8px 10px; max-height: 300px; overflow: auto; background: var(--bg-2); border-bottom: 1px solid var(--rule);
    font: 12px/1.5 var(--mono); white-space: pre-wrap; overflow-wrap: anywhere; }
  .jobhead { display: flex; gap: 8px; align-items: center; flex-wrap: wrap; padding: 0 0 8px; }
  .jobhead b { font-weight: 600; }
  .jobs { max-height: 420px; overflow: auto; }
  #gantt { display: block; width: 100%; }
  #gantt .bar { cursor: pointer; }
  #gantt .wait { fill: var(--muted); opacity: .35; }
`);
const VIEW = { name: "run", has: (d) => Array.isArray(d.jobs), render, resize: () => { if (tab === "timeline") render(); } };
let tab = "jobs", picked = null;
const logs = new Map();

function render() {
  if (!picked) picked = data.jobs.find((job) => tone(stateOf(job)) === "bad") || data.jobs[0];
  const failed = tone(stateOf(data)) === "bad";
  const sub = [data.workflow_name, data.repository, data.head_branch, (data.head_sha || "").slice(0, 7), data.event, duration(data.duration_seconds), ago(data.created_at)].filter(Boolean).join(" · ");
  const body = el("div");
  root.replaceChildren(
    heading(data.display_title || data.workflow_name, sub, stateOf(data),
      failed && button("Ask the agent why it failed", () => say("Diagnose Avrea run " + data.run_id + " and explain why it failed.")),
      data.url && button("Open in Avrea", () => openLink(data.url))),
    el("div", "tools"), body);
  root.querySelector(".tools").append(chips([["jobs", "Jobs (" + data.jobs.length + ")"], ["timeline", "Timeline"]], tab, (value) => { tab = value; render(); }));
  if (!data.jobs.length) body.append(el("div", "empty", "The run has no jobs yet."));
  else if (tab === "jobs") body.append(jobsTab());
  else body.append(timeline());
}

function jobsTab() {
  const cols = el("div", "cols"), list = el("div", "jobs"), detail = el("div");
  for (const job of data.jobs) {
    const item = el("div", "item", null, { "aria-selected": String(job === picked), title: job.job_name });
    item.append(icon(stateOf(job)), el("span", "name", job.job_name), el("span", "dim num", duration(job.duration_seconds)));
    item.addEventListener("click", () => { picked = job; render(); });
    list.append(item);
  }
  const head = el("div", "jobhead"), name = picked.job_name + " (" + picked.job_id + ")";
  head.append(el("b", "", picked.job_name), el("span", "pill " + (picked.running_on_avrea ? "good" : "muted"), picked.running_on_avrea ? "Avrea runner" : "Not on Avrea"),
    el("span", "dim", (picked.job_labels || []).join(", ")), el("span", "grow"),
    button("Logs", () => say("Show the logs of job " + name + ".")),
    button("Metrics", () => say("Chart the runner metrics of job " + name + ".")),
    button("Tests", () => say("Show the test results of job " + name + ".")));
  detail.append(head);
  const total = Math.max(1, picked.duration_seconds || 0);
  for (const step of picked.steps || []) {
    const seconds = between(step.started_at, step.completed_at), key = picked.job_id + "/" + step.name;
    const row = el("div", "step"), bar = meter((seconds || 0) / total);
    bar.style.width = "70px"; bar.style.flex = "none";
    row.append(el("span", "caret", logs.has(key) ? "▾" : "▸"), icon(step.conclusion || step.status || "unknown"), el("span", "name", step.name), bar, el("span", "dim num", duration(seconds)));
    row.addEventListener("click", () => toggle(key, step));
    detail.append(row);
    if (logs.has(key)) detail.append(el("pre", "steplog", logs.get(key)));
  }
  if (!(picked.steps || []).length) detail.append(el("div", "empty", "No steps recorded for this job."));
  cols.append(list, detail);
  return cols;
}

// A step's log comes from the server through the host, when the user opens it.
function toggle(key, step) {
  if (logs.has(key)) { logs.delete(key); render(); return; }
  logs.set(key, "Loading the end of this step's log…");
  render();
  callTool("get_job_logs", { organization: data.organization, job: picked.job_id, step: step.name, tail_lines: 200 }).then((result) => {
    const content = result.structuredContent || {};
    const text = result.isError ? (result.content || []).map((part) => part.text).join("\n") : content.log;
    logs.set(key, (content.truncated ? "(the last " + content.lines + " of " + content.total_lines + " lines)\n" : "") + (text || "No log lines for this step."));
  }).catch((error) => logs.set(key, "This client did not let the view read the log: " + (error && error.message || "refused") + ". Ask the agent for the step's logs instead."))
    .finally(() => { if (logs.has(key)) render(); });
}

function timeline() {
  const jobs = data.jobs.filter((job) => job.created_at).sort((a, b) => Date.parse(a.created_at) - Date.parse(b.created_at));
  const start = Math.min(...jobs.map((job) => Date.parse(job.created_at)));
  const end = Math.max(start + 1000, ...jobs.map((job) => Date.parse(job.completed_at || job.started_at || job.created_at)));
  const width = Math.max(320, root.clientWidth), label = Math.min(220, width * 0.36), row = 22, height = jobs.length * row + 26;
  const x = (time) => label + (time - start) / (end - start) * (width - label - 8);
  const chart = svg("svg", { id: "gantt", viewBox: "0 0 " + width + " " + height, height, role: "img", "aria-label": "When each job waited and ran" });
  for (const share of [0, 0.25, 0.5, 0.75, 1]) {
    const at = x(start + (end - start) * share);
    chart.append(svg("line", { class: "grid", x1: at, x2: at, y1: 14, y2: height - 4 }),
      svg("text", { x: at, y: 10, "text-anchor": share === 1 ? "end" : share ? "middle" : "start" }, share ? duration((end - start) * share / 1000) : "0"));
  }
  jobs.forEach((job, i) => {
    const y = 20 + i * row, created = Date.parse(job.created_at), started = Date.parse(job.started_at || job.completed_at || job.created_at);
    const completed = Date.parse(job.completed_at || job.started_at || job.created_at), mark = icon(stateOf(job));
    mark.setAttribute("x", 0); mark.setAttribute("y", y); mark.setAttribute("width", 14); mark.setAttribute("height", 14);
    const name = svg("text", { x: 20, y: y + 11, style: "font-size: 12px; fill: var(--ink)" }, job.job_name.length > (label - 24) / 6.6 ? job.job_name.slice(0, Math.floor((label - 24) / 6.6) - 1) + "…" : job.job_name);
    const group = svg("g", { class: "bar" });
    group.append(svg("title", {}, job.job_name + ": waited " + duration((started - created) / 1000) + ", ran " + duration((completed - started) / 1000) + ", " + stateOf(job)),
      svg("rect", { class: "wait", x: x(created), y: y + 4, width: Math.max(0, x(started) - x(created)), height: 6, rx: 3 }),
      svg("rect", { x: x(started), y: y + 1, width: Math.max(3, x(completed) - x(started)), height: 12, rx: 4, fill: "var(--" + tone(stateOf(job)) + ")" }));
    group.addEventListener("click", () => { picked = job; tab = "jobs"; render(); });
    chart.append(mark, name, group);
  });
  const wrap = el("div"), key = el("div", "dim");
  key.textContent = "Thin gray: waiting for a runner. Thick: running, colored by result. Click a job for its steps.";
  wrap.append(chart, key);
  return wrap;
}
