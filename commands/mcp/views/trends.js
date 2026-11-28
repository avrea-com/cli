// Small multiples: one chart of daily median duration per job or workflow, on
// a shared time axis with independent value axes, and marked events.
addStyle(`
  .panels { display: grid; grid-template-columns: repeat(auto-fill, minmax(280px, 1fr)); gap: 14px 18px; margin-top: 12px; }
  .panel { cursor: pointer; border-radius: 6px; padding: 4px; }
  .panel[aria-selected="true"] { background: var(--bg-2); }
  .panel .name { font-weight: 600; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .panel .stat { min-height: 1.4em; font-variant-numeric: tabular-nums; color: var(--ink-2); }
  .panel svg { display: block; width: 100%; height: 130px; touch-action: none; }
  .dot { fill: var(--series); } .dot.few { fill: var(--bg); stroke: var(--series); stroke-width: 1.5; }
  .dot.failed { stroke: var(--bad); stroke-width: 1.5; }
  .event { stroke: var(--ink-2); stroke-width: 1; stroke-dasharray: 2 3; }
  .cross { stroke: var(--ink); stroke-width: 1; }
  .events { display: flex; gap: 4px 16px; flex-wrap: wrap; margin-top: 8px; color: var(--ink-2); }
  .events b { color: var(--ink); }
`);
const VIEW = { name: "trends", has: (d) => Array.isArray(d.series) && d.series.length > 0, render, resize: () => panels.forEach(draw) };
const H = 130, M = { left: 44, right: 8, top: 16, bottom: 18 }, DAY = 86400;
let panels = [], range = null, chosen = null;

function ceiling(seconds) {
  return [10, 20, 30, 60, 90, 120, 180, 240, 300, 450, 600, 900, 1200, 1800, 2700, 3600, 5400, 7200, 10800, 14400, 21600, 43200].find((top) => top >= seconds) || Math.ceil(seconds / 86400) * 86400;
}

function render() {
  range = { start: Date.parse(data.since) / 1000, end: Date.parse(data.until) / 1000 };
  data.markers.forEach((marker) => { marker.time = Date.parse(marker.at) / 1000; });
  const events = el("div", "events");
  data.markers.forEach((marker, i) => { const item = el("span"); item.append(el("b", "", String(i + 1)), " " + day(marker.time * 1000) + " " + marker.label); events.append(item); });
  const grid = el("div", "panels");
  panels = data.series.map((series, i) => {
    const panel = { series, node: el("div", "panel"), stat: el("div", "stat"), chart: svg("svg", { role: "img", "aria-label": "Daily median duration of " + series.name }) };
    panel.node.append(el("div", "name", (i + 1) + ". " + series.name), panel.stat, panel.chart);
    panel.node.title = series.name;
    panel.chart.addEventListener("pointermove", (event) => hover(panel, event));
    panel.chart.addEventListener("pointerleave", () => hover(null));
    panel.node.addEventListener("click", () => choose(panel));
    grid.append(panel.node);
    return panel;
  });
  const sub = "Daily median over " + data.days + " days · each chart has its own scale · hollow points: fewer than 3 runs that day · red ring: a run failed" +
    (data.omitted ? " · " + data.omitted + " more with less run time not shown" : "");
  root.replaceChildren(heading("Duration by " + data.by + " · " + data.repository, sub), events, grid);
  panels.forEach(draw);
}

function summary(series) {
  const node = el("span"), earlier = series.earlier_median_seconds, recent = series.recent_median_seconds;
  node.append(duration(recent || earlier) + " median · " + series.runs + " runs");
  if (earlier > 0 && recent > 0) {
    const change = (recent - earlier) / earlier * 100;
    node.append(" · ", el("span", change > 10 ? "bad" : change < -10 ? "good" : "", (change >= 0 ? "▲ +" : "▼ ") + change.toFixed(0) + "% vs the older half"));
  }
  return node;
}

function draw(panel) {
  const width = Math.max(200, panel.chart.clientWidth || 300), points = panel.series.points;
  const top = ceiling(Math.max(1, ...points.map((point) => point[1])));
  const x = (time) => M.left + (time - range.start) / (range.end - range.start) * (width - M.left - M.right);
  const y = (value) => H - M.bottom - value / top * (H - M.top - M.bottom);
  Object.assign(panel, { x, y, width });
  panel.chart.setAttribute("viewBox", "0 0 " + width + " " + H);
  const parts = [];
  for (const share of [0, 0.5, 1]) {
    parts.push(svg("line", { class: "grid", x1: M.left, x2: width - M.right, y1: y(top * share), y2: y(top * share) }),
      svg("text", { x: M.left - 6, y: y(top * share) + 3.5, "text-anchor": "end" }, duration(top * share) || "0s"));
  }
  const step = Math.max(1, Math.ceil(data.days / 4)) * DAY;
  for (let time = Math.ceil(range.start / DAY) * DAY + step / 2; time < range.end; time += step) {
    parts.push(svg("text", { x: x(time), y: H - 4, "text-anchor": "middle" }, day(time * 1000)));
  }
  data.markers.forEach((marker, i) => {
    if (!(marker.time >= range.start && marker.time <= range.end)) return;
    parts.push(svg("line", { class: "event", x1: x(marker.time), x2: x(marker.time), y1: M.top - 4, y2: H - M.bottom }),
      svg("text", { x: x(marker.time), y: 9, "text-anchor": "middle", style: "fill: var(--ink); font-weight: 600" }, String(i + 1)));
  });
  // A day without runs breaks the line instead of being bridged.
  let path = "";
  points.forEach((point, i) => { path += (i && point[0] - points[i - 1][0] <= DAY * 1.5 ? "L" : "M") + x(point[0] + DAY / 2).toFixed(1) + " " + y(point[1]).toFixed(1); });
  parts.push(svg("path", { class: "line", d: path }));
  for (const point of points) {
    parts.push(svg("circle", { class: "dot" + (point[2] < 3 ? " few" : "") + (point[3] > 0 ? " failed" : ""), cx: x(point[0] + DAY / 2).toFixed(1), cy: y(point[1]).toFixed(1), r: 3 }));
  }
  panel.cross = svg("line", { class: "cross", y1: M.top - 4, y2: H - M.bottom, visibility: "hidden" });
  parts.push(panel.cross);
  panel.chart.replaceChildren(...parts);
  panel.stat.replaceChildren(summary(panel.series));
}

// One day is read across every chart at once.
function hover(source, event) {
  let start = null;
  if (source) {
    const box = source.chart.getBoundingClientRect();
    const time = range.start + ((event.clientX - box.left) / box.width * source.width - M.left) / (source.width - M.left - M.right) * (range.end - range.start);
    start = Math.floor(time / DAY) * DAY;
  }
  for (const panel of panels) {
    const point = start === null ? null : panel.series.points.find((candidate) => candidate[0] === start);
    if (start === null) { panel.cross.setAttribute("visibility", "hidden"); panel.stat.replaceChildren(summary(panel.series)); continue; }
    panel.cross.setAttribute("x1", panel.x(start + DAY / 2)); panel.cross.setAttribute("x2", panel.x(start + DAY / 2));
    panel.cross.setAttribute("visibility", "visible");
    panel.stat.textContent = day(start * 1000) + ": " + (point ? duration(point[1]) + " median · " + point[2] + " runs" + (point[3] ? " · " + point[3] + " failed" : "") : "no runs");
  }
}

function choose(panel) {
  chosen = chosen === panel ? null : panel;
  panels.forEach((other) => other.node.setAttribute("aria-selected", String(other === chosen)));
  if (!chosen) return;
  const series = chosen.series;
  tellModel("In the duration trends of " + data.repository + " the user picked the " + data.by + " \"" + series.name + "\". Daily medians (UTC day, seconds, runs): " +
    series.points.map((point) => new Date(point[0] * 1000).toISOString().slice(0, 10) + " " + Math.round(point[1]) + " " + point[2]).join("; ") + ".");
}
