import { defineConfig } from "wxt";

export default defineConfig({
  manifest: {
    name: "OpenBridge",
    description: "让 AI 操作你正在使用的 Chrome，沿用网站登录状态，点击、填写表单，并在授权后执行页面 JavaScript。",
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
