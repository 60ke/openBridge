(() => {
  const endpoint = document.currentScript?.dataset.endpoint;
  if (!endpoint || location.origin !== "https://60ke.github.io") return;

  function dailyVisitor() {
    const day = new Date(Date.now() + 8 * 3600000).toISOString().slice(0, 10);
    const key = "openbridge:daily-visitor";
    try {
      const saved = localStorage.getItem(key)?.split("|");
      if (saved?.[0] === day) return saved[1];
      const id = crypto.randomUUID();
      localStorage.setItem(key, day + "|" + id);
      return id;
    } catch {
      return "";
    }
  }

  function record(event, visitor = "") {
    const body = event + "|" + visitor;
    fetch(endpoint, { method: "POST", body, credentials: "omit", keepalive: true }).catch(() => {});
  }

  record("page_view", dailyVisitor());
  function recordClick(event) {
    if (event.type === "auxclick" && event.button !== 1) return;
    const element = event.target.closest?.("[data-event]");
    if (element) record(element.dataset.event);
  }
  document.addEventListener("click", recordClick);
  document.addEventListener("auxclick", recordClick);
})();
