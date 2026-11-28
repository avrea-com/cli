// How much of its runner each job of a run used, to right-size runners.
addStyle(`
  .sizing { max-height: 460px; }
  .sizing td { padding-left: 6px; vertical-align: middle; }
  .sizing .use { min-width: 130px; }
  .sizing .use .track { height: 8px; margin-bottom: 3px; }
  .sizing td.name { max-width: 220px; overflow-wrap: anywhere; }
`);
const VIEW = { name: "sizing", has: (d) => Array.isArray(d.jobs) && d.jobs.length > 0, render };
const VERDICT = { tight: ["Tight", "bad"], fits: ["Fits", "good"], roomy: ["Oversized", "warn"], unknown: ["Unknown", "muted"] };
let only = "all";

// Rules of thumb for a prototype, not a recommendation engine.
function judge(cpu, memory) {
  const used = memory && memory.capacity ? memory.peak / memory.capacity : null;
  if (!cpu || !cpu.peak) return "unknown";
  if (cpu.average > 0.85 || (used !== null && used > 0.9)) return "tight";
  if (cpu.peak < 0.5 && (used === null || used < 0.5)) return "roomy";
  return "fits";
}

function render() {
  const jobs = data.jobs.map((job) => {
    const cpu = job.series.find((series) => series.source === "cpu"), memory = job.series.find((series) => series.source === "memory");
    return { job, cpu, memory, verdict: judge(cpu, memory) };
  });
  const counts = {};
  for (const item of jobs) counts[item.verdict] = (counts[item.verdict] || 0) + 1;
  const options = [["all", "All " + jobs.length]].concat(Object.keys(VERDICT).filter((key) => counts[key]).map((key) => [key, VERDICT[key][0] + " " + counts[key]]));
  const tools = el("div", "tools"), scroll = el("div", "sizing scroll"), table = el("table"), head = el("tr");
  tools.append(chips(options, only, (value) => { only = value; render(); }));
  for (const name of ["Job", "Runner", "CPU: average, peak mark", "Memory: average, peak mark", ""]) head.append(el("th", "", name));
  table.append(head);
  for (const { job, cpu, memory, verdict } of jobs.filter((item) => only === "all" || item.verdict === only)) {
    const line = el("tr", "pick"), name = el("td", "name"), cpuCell = el("td", "use"), memoryCell = el("td", "use"), last = el("td");
    name.append(icon(job.conclusion), " " + job.name, el("div", "dim", duration(job.duration_seconds)));
    if (cpu && cpu.peak) cpuCell.append(meter(cpu.average, cpu.peak), el("span", "dim num", Math.round(cpu.average * 100) + "% average · " + Math.round(cpu.peak * 100) + "% peak"));
    else cpuCell.append(el("span", "dim", "no samples"));
    if (memory && memory.peak) {
      const limit = memory.capacity || memory.peak;
      memoryCell.append(meter(memory.average / limit, memory.peak / limit),
        el("span", "dim num", bytes(memory.peak) + " peak" + (memory.capacity ? " of " + bytes(memory.capacity) : "")));
    } else memoryCell.append(el("span", "dim", "no samples"));
    last.append(el("span", "pill " + VERDICT[verdict][1], VERDICT[verdict][0]));
    line.append(name, el("td", "dim", job.runner), cpuCell, memoryCell, last);
    line.addEventListener("click", () => say("Chart the runner metrics of job " + job.name + " (" + job.job_id + ")."));
    table.append(line);
  }
  scroll.append(table);
  const notes = [];
  if (data.jobs_without_samples) notes.push(data.jobs_without_samples + " jobs have no samples (not on Avrea runners)");
  if (data.jobs_omitted) notes.push(data.jobs_omitted + " of the shortest jobs left out");
  root.replaceChildren(
    heading("Runner sizing · " + data.workflow, [data.repository, data.title, duration(data.duration_seconds)].filter(Boolean).join(" · "), data.conclusion,
      counts.roomy && button("Ask the agent what to shrink", () => say("Which jobs of Avrea run " + data.run_id + " could use a smaller runner, and which need a larger one?"))),
    tools, scroll,
    el("div", "sub", ["Tight: average CPU above 85% or peak memory above 90% of the runner. Oversized: peak CPU and peak memory below 50%."].concat(notes).join(" · ")));
}
