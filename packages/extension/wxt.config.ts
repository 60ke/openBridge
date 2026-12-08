import { defineConfig } from "wxt";

export default defineConfig({
  manifest: {
    name: "OpenBridge",
    description: "通过 OpenBridge 本机服务，让 AI 在已登录的 Chrome 中打开网页、填写表单和截图。可授权执行 JavaScript。",
    homepage_url: "https://60ke.github.io/openBridge/",
    version: "0.1.0",
    permissions: ["tabs", "activeTab", "debugger", "storage", "alarms", "tabGroups", "windows"],
    host_permissions: ["<all_urls>"],
    icons: {
      16: "/icons/icon-16.png",
      32: "/icons/icon-32.png",
      48: "/icons/icon-48.png",
      128: "/icons/icon-128.png",
    },
    action: {
      default_icon: {
        16: "/icons/icon-16.png",
        32: "/icons/icon-32.png",
        48: "/icons/icon-48.png",
        128: "/icons/icon-128.png",
      },
    },
  },
});
