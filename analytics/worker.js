import { dashboard } from "./dashboard.js";

const origin = "https://60ke.github.io";
const events = new Set([
  "page_view", "install", "guide", "repository", "installer", "signed_in",
  "form_fill", "ai_web", "javascript", "connection", "mcp", "privacy", "issues",
]);

export default {
  async fetch(request, env) {
    const path = new URL(request.url).pathname;
    if (path === "/dashboard" || path === "/dashboard/") return dashboard(request, env);
    if (path !== "/event") return new Response(null, { status: 404 });
    if (request.method !== "POST") return new Response(null, { status: 405 });
    if (request.headers.get("Origin") !== origin) return new Response(null, { status: 403 });

    // Plain text lets the browser send navigation clicks without a preflight.
    if (!request.headers.get("Content-Type")?.startsWith("text/plain"))
      return new Response(null, { status: 415 });
    if (Number(request.headers.get("Content-Length")) > 100)
      return new Response(null, { status: 413 });
    const body = await request.text();
    const [event, visitor, extra] = body.split("|");
    if (extra !== undefined || !events.has(event) || visitor === undefined ||
        (visitor !== "" && !/^[a-f0-9-]{36}$/.test(visitor)))
      return new Response(null, { status: 400 });

    const day = new Date(Date.now() + 8 * 3600000).toISOString().slice(0, 10);
    const region = request.cf?.country || "XX";
    const statements = [
      env.DB.prepare("INSERT INTO counts(day,country,event,total) VALUES (?,?,?,1) ON CONFLICT(day,country,event) DO UPDATE SET total=total+1").bind(day, region, event),
    ];
    if (event === "page_view" && visitor) {
      statements.push(env.DB.prepare("DELETE FROM seen WHERE day < ?").bind(day));
      statements.push(env.DB.prepare("INSERT OR IGNORE INTO seen(day,visitor,country) VALUES (?,?,?)").bind(day, visitor, region));
    }
    await env.DB.batch(statements);
    return new Response(null, { status: 204, headers: { "Access-Control-Allow-Origin": origin } });
  },
};
