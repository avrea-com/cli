// Job log viewer: scroll, search with next and previous, filter by step and level.
addStyle(`
  .log { height: 440px; font-family: var(--mono); font-size: 12px; line-height: 1.5; background: var(--bg-2); }
  .ln { display: flex; gap: 10px; padding: 0 8px; }
  .ln:hover { background: var(--bg); }
  .ln .n, .ln .t { color: var(--muted); flex: none; user-select: none; }
  .ln .n { min-width: 5ch; text-align: right; }
  .ln .x { white-space: pre; }
  .wrap .ln .x { white-space: pre-wrap; overflow-wrap: anywhere; }
  .ln.error .x { color: var(--bad); } .ln.warning .x { color: var(--warn); } .ln.debug .x { color: var(--muted); }
  .ln.command .x { color: var(--series); } .ln.group .x { font-weight: 600; }
  .ln.current { box-shadow: inset 3px 0 var(--series); background: var(--bg); }
  .stephead { position: sticky; top: 0; z-index: 1; display: flex; gap: 6px; align-items: center; padding: 3px 8px;
    background: var(--bg); border-bottom: 1px solid var(--rule); font: 600 12px var(--font-sans, system-ui, sans-serif); }
  .steps { max-height: 440px; overflow: auto; }
`);
const VIEW = { name: "logs", has: (d) => Array.isArray(d.lines), render };
const filter = { query: "", only: false, level: "all", step: -1, wrap: false };
let parts = {}, matches = [], current = -1;

function parse(line, number) {
  let text = String(line[3]).replace(/\x1b\[[0-9;]*[A-Za-z]/g, ""), kind = line[1] || "";
  const tag = /^(?:##)?\[(group|endgroup|command|error|warning|debug|notice|section)\]/.exec(text);
  if (tag) { text = text.slice(tag[0].length); kind = { group: "group", command: "command", error: "error", warning: "warning", debug: "debug" }[tag[1]] || tag[1]; }
  return { step: line[0], kind, time: line[2], text, number, lower: text.toLowerCase() };
}

function render() {
  data.parsed = data.lines.map((line, i) => parse(line, data.first_line + i)).filter((line) => line.kind !== "endgroup");
  const search = el("input", "grow", null, { type: "search", placeholder: "Search the log", "aria-label": "Search the log" });
  search.addEventListener("input", () => { filter.query = search.value; current = -1; fill(); });
  search.addEventListener("keydown", (event) => { if (event.key === "Enter") jump(event.shiftKey ? -1 : 1); });
  parts = { search, count: el("span", "dim num"), log: el("div", "log scroll"), steps: el("div", "steps"), levels: el("span"), toggles: el("span", "chips") };
  const sub = data.lines.length + " of " + data.total_lines + " lines" + (data.first_line > 1 ? " (the end of the log)" : "") + " · " + duration(data.duration_seconds);
  const tools = el("div", "tools");
  tools.append(search, parts.count, button("Previous", () => jump(-1)), button("Next", () => jump(1)), parts.toggles);
  const cols = el("div", "cols");
  cols.append(parts.steps, parts.log);
  root.replaceChildren(
    heading(data.job_name || data.job_id, sub, stateOf(data), button("Share matches with the agent", share), data.url && button("Open in Avrea", () => openLink(data.url))),
    tools, parts.levels, cols);
  fill();
  parts.log.scrollTop = parts.log.scrollHeight;
}

function fill() {
  const query = filter.query.toLowerCase();
  const wanted = { all: null, warnings: ["warning", "error"], errors: ["error"] }[filter.level];
  const inScope = data.parsed.filter((line) => (filter.step < 0 || line.step === filter.step) && (!wanted || wanted.includes(line.kind)));
  const shown = filter.only && query ? inScope.filter((line) => line.lower.includes(query)) : inScope;
  const rows = [];
  matches = [];
  let step = -2;
  for (const line of shown) {
    if (line.step !== step) {
      step = line.step;
      const head = el("div", "stephead"), meta = data.steps[step] || {};
      head.append(icon(meta.conclusion || "unknown"), meta.name || "");
      rows.push(head);
    }
    const row = el("div", "ln " + line.kind), body = el("span", "x");
    if (query && line.lower.includes(query)) {
      for (let from = 0, at; from < line.text.length; from = at + query.length) {
        at = line.lower.indexOf(query, from);
        if (at < 0) { body.append(line.text.slice(from)); break; }
        body.append(line.text.slice(from, at), el("mark", "", line.text.slice(at, at + query.length)));
      }
      matches.push({ row, line });
    } else body.textContent = line.text || " ";
    row.append(el("span", "n", line.number), el("span", "t", line.time), body);
    rows.push(row);
  }
  parts.log.classList.toggle("wrap", filter.wrap);
  parts.log.replaceChildren(...(rows.length ? rows : [el("div", "empty ln", "No lines match.")]));
  parts.count.textContent = query ? matches.length + (matches.length === 1 ? " match" : " matches") : "";
  parts.toggles.replaceChildren(
    button("Only matches", () => { filter.only = !filter.only; fill(); }, filter.only),
    button("Wrap", () => { filter.wrap = !filter.wrap; fill(); }, filter.wrap));
  parts.levels.replaceChildren(chips([["all", "All levels"], ["warnings", "Warnings and errors"], ["errors", "Errors"]], filter.level, (level) => { filter.level = level; fill(); }));

  const counts = new Map();
  for (const line of data.parsed) counts.set(line.step, (counts.get(line.step) || 0) + 1);
  const item = (index, state, name, detail) => {
    const node = el("div", "item", null, { role: "option", "aria-selected": String(filter.step === index), tabindex: 0 });
    if (state) node.append(icon(state));
    node.append(el("span", "name", name), el("span", "dim num", detail));
    node.title = name;
    node.addEventListener("click", () => { filter.step = index; current = -1; fill(); parts.log.scrollTop = 0; });
    return node;
  };
  parts.steps.replaceChildren(item(-1, null, "All steps", data.parsed.length + " lines"),
    ...data.steps.map((step, index) => counts.has(index) || step.conclusion ? item(index, step.conclusion || "unknown", step.name, duration(between(step.started_at, step.completed_at))) : null).filter(Boolean));
  if (query && matches.length && current < 0) jump(1);
}

function jump(direction) {
  if (!matches.length) return;
  if (matches[current]) matches[current].row.classList.remove("current");
  current = (current + direction + matches.length) % matches.length;
  const row = matches[current].row;
  row.classList.add("current");
  parts.log.scrollTop = row.offsetTop - parts.log.clientHeight / 2;
  parts.count.textContent = (current + 1) + " of " + matches.length;
}

// Puts what the user found in front of the model, without a new message.
function share() {
  const lines = (filter.query ? matches.map((match) => match.line) : data.parsed.filter((line) => line.kind === "error")).slice(0, 60);
  const what = filter.query ? "searched for \"" + filter.query + "\" (" + matches.length + " matches)" : "is looking at the error lines";
  tellModel("In the log of job " + data.job_name + " (" + data.job_id + ") the user " + what + ":\n" +
    lines.map((line) => line.number + " [" + (data.steps[line.step] || {}).name + "] " + line.text).join("\n"));
  parts.count.textContent = "Shared " + lines.length + " lines";
}
