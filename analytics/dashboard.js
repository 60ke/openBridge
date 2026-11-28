import css from "./dashboard.css";
import brand from "../docs/openbridge.svg";

const labels = {
  install: "安装 Chrome 扩展", guide: "使用指南", repository: "GitHub 仓库", installer: "安装脚本",
  signed_in: "沿用登录状态", form_fill: "自动填写表单", ai_web: "操作 AI 网页", javascript: "执行 JavaScript",
  connection: "连接示例", mcp: "MCP 配置", privacy: "隐私政策", issues: "问题反馈",
};
const periods = new Map([[1, "今天"], [7, "近 7 天"], [30, "近 30 天"]]);
const countries = new Intl.DisplayNames(["zh-CN"], { type: "region" });
const number = new Intl.NumberFormat("zh-CN");
const format = value => number.format(value);
const escape = value => String(value).replace(/[&<>"']/g, c => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[c]);
const sum = (rows, field) => rows.reduce((n, row) => n + row[field], 0);

function countryName(code) {
  if (code === "T1") return "Tor 网络";
  if (code === "XX" || !/^[A-Z]{2}$/.test(code)) return "未知地区";
  return countries.of(code);
}

function metric(label, value, note) {
  return `<article><h2>${label}</h2><strong>${format(value)}</strong><small>${note}</small></article>`;
}

function trend(rows) {
  const ceiling = Math.max(1, ...rows.map(r => Math.max(r.page_views, r.visitors)));
  const bars = rows.map(r => {
    const description = `${r.day} · 浏览 ${r.page_views} · 访客 ${r.visitors}`;
    return `<div class="pair" title="${description}" aria-label="${description}">
      <i style="height:${r.page_views / ceiling * 100}%"></i><i style="height:${r.visitors / ceiling * 100}%"></i></div>`;
  }).join("");
  const table = rows.slice().reverse().map(r => `<tr><td>${r.day}</td><td>${format(r.page_views)}</td><td>${format(r.visitors)}</td></tr>`).join("");
  return `<section><div class="panelhead"><h2>访问趋势</h2><div class="legend"><b></b>浏览量<b></b>访客数</div></div>
    <div class="plot"><div class="axis"><span>${format(ceiling)}</span><span>0</span></div><div class="bars">${bars}</div></div>
    <div class="dates"><span>${rows[0].day}</span>${rows.length > 1 ? `<span>${rows.at(-1).day}</span>` : ""}</div>
    <details><summary>查看每日明细</summary><table><thead><tr><th>日期</th><th>浏览量</th><th>访客数</th></tr></thead><tbody>${table}</tbody></table></details></section>`;
}

function regions(rows) {
  if (!rows.length) return "<p class=empty>所选时段暂无访问记录</p>";
  return `<table><thead><tr><th>国家或地区</th><th>访客人次</th><th>浏览量</th></tr></thead><tbody>${rows.map(r =>
    `<tr><td>${escape(countryName(r.country))} <small>${escape(r.country)}</small></td><td>${format(r.visitors)}</td><td>${format(r.page_views)}</td></tr>`
  ).join("")}</tbody></table>`;
}

function ranking(rows) {
  if (!rows.length) return "<p class=empty>所选时段暂无入口点击</p>";
  return `<ol>${rows.map(r => `<li><div><span>${escape(labels[r.event] ?? r.event)}</span><b>${format(r.clicks)}</b></div>
    <div class="track"><i style="width:${100 * r.clicks / rows[0].clicks}%"></i></div></li>`).join("")}</ol>`;
}

function render(days, daily, regionRows, clicks) {
  const range = [...periods].map(([n, label]) => `<a href="?days=${n}" ${days === n ? 'aria-current="page"' : ""}>${label}</a>`).join("");
  return `<!doctype html><html lang="zh-CN"><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
    <title>访问统计 · OpenBridge</title><style>${css}</style><header><div class="wrap top">
    <span class="brand">${brand} OpenBridge</span><a href="https://60ke.github.io/openBridge/" rel="noreferrer">打开产品页 ↗</a></div></header>
    <main class="wrap"><div class="intro"><div><h1>产品页访问统计</h1><p>${daily[0].day} 至 ${daily.at(-1).day} · 北京时间</p></div>
    <nav aria-label="统计时段">${range}</nav></div>
    <div class="metrics">${metric("页面浏览量", sum(daily, "page_views"), "产品页打开和刷新次数")}
    ${metric("访客人次", sum(daily, "visitors"), "同一浏览器每天计一次")}
    ${metric("入口点击", sum(clicks, "clicks"), "指南、示例及其他入口")}
    ${metric("安装入口点击", sum(daily, "install_clicks"), "前往 Chrome 应用商店")}</div>
    ${trend(daily)}<div class="bottom"><section><h2>访客来源</h2><p>按访问 IP 的出口地区统计</p>${regions(regionRows)}</section>
    <section><h2>入口点击排行</h2><p>按所选时段内的点击次数排序</p>${ranking(clicks)}</section></div></main></html>`;
}

export async function dashboard(request, env) {
  const headers = new Headers({
    "Cache-Control": "private, no-store", "Vary": "Authorization", "Referrer-Policy": "no-referrer",
    "X-Robots-Tag": "noindex, nofollow", "X-Content-Type-Options": "nosniff",
    "Content-Security-Policy": "default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'",
  });
  if (!env.DASHBOARD_PASSWORD) return new Response(null, { status: 503, headers });
  const authorization = request.headers.get("Authorization") || "";
  const expected = "Basic " + btoa("openbridge:" + env.DASHBOARD_PASSWORD);
  const encoder = new TextEncoder();
  if (encoder.encode(authorization).length !== expected.length || !crypto.subtle.timingSafeEqual(encoder.encode(authorization), encoder.encode(expected))) {
    headers.set("WWW-Authenticate", 'Basic realm="OpenBridge Analytics", charset="UTF-8"');
    return new Response("请使用统计面板账号登录。", { status: 401, headers });
  }
  if (request.method !== "GET") return new Response(null, { status: 405, headers });
  const selected = Number(new URL(request.url).searchParams.get("days"));
  const days = periods.has(selected) ? selected : 7;
  const now = Date.now() + 8 * 3600000;
  const dates = Array.from({ length: days }, (_, index) => new Date(now - (days - index - 1) * 86400000).toISOString().slice(0, 10));
  const bindRange = sql => env.DB.prepare(sql).bind(dates[0], dates.at(-1));
  const [daily, regions, clicks] = await env.DB.batch([
    bindRange("SELECT * FROM daily_report WHERE day BETWEEN ? AND ?"),
    bindRange("SELECT country, SUM(visitors) AS visitors, SUM(page_views) AS page_views FROM region_report WHERE day BETWEEN ? AND ? GROUP BY country ORDER BY visitors DESC, page_views DESC, country"),
    bindRange("SELECT event, SUM(clicks) AS clicks FROM click_report WHERE day BETWEEN ? AND ? GROUP BY event ORDER BY clicks DESC, event"),
  ]);
  const byDate = new Map(daily.results.map(row => [row.day, row]));
  const rows = dates.map(day => byDate.get(day) || { day, visitors: 0, page_views: 0, install_clicks: 0 });
  headers.set("Content-Type", "text/html; charset=utf-8");
  return new Response(render(days, rows, regions.results, clicks.results), { headers });
}
