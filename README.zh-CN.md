# OpenBridge

[English](./README.md) · **简体中文**

OpenBridge 让 AI 直接操作你日常使用的 Chrome。把扩展装在平时登录网站的 Chrome 个人资料里，AI 就能沿用已有的登录状态，打开项目看板、读取分配给你的任务，也能点击按钮、填写表单。需要处理页面数据时，你还可以授权 AI 在网页中执行 JavaScript。

[安装 Chrome 扩展](https://chromewebstore.google.com/detail/openbridge/mdoemfmcfdgoehpcnjiecocecjcmmblh) · [产品主页与使用指南](https://60ke.github.io/openBridge/)

## 第一次用 AI 操作浏览器

1. **安装扩展。** 在你常用的 Chrome 个人资料中安装 OpenBridge，保持浏览器打开。
2. **启动本机服务。** 在同一台 macOS 或 Linux 电脑上准备好 Bash、Node.js 22 和 npm，然后在终端运行下面的命令。安装程序会构建 OpenBridge、在后台启动服务，并为 Codex 安装 `openbridge-webbridge` 技能。[查看安装脚本](./install.sh)

   ```bash
   curl -fsSL https://raw.githubusercontent.com/60ke/openBridge/master/install.sh | bash
   ```

3. **确认连接。** 点击 Chrome 工具栏里的 OpenBridge 图标。弹窗显示 **Connected to local daemon** 和 **Authorized**，表示浏览器已连上本机服务并完成授权。
4. **让 AI 打开一个网页。** 在 Codex 里新开对话。如果你使用通过 stdio 接入 MCP 的客户端，先把安装程序输出的 **Optional MCP config** 加入客户端的本地 MCP 配置，重新加载客户端。然后发送下面这句话：

   > 用 OpenBridge 在新标签页打开 https://example.com，告诉我网页标题。

   如果 Chrome 打开了网页，AI 返回的标题包含 **Example Domain**，就完成了第一次操作。这个例子在 JavaScript 执行权限关闭时也能运行。

<img src="./docs/images/popup.png" width="320" alt="OpenBridge 扩展弹窗显示已连接并完成授权，JavaScript 执行开关处于关闭状态。">

## 在自己的网页上试一试

| 想做什么 | 可以这样告诉 AI |
| --- | --- |
| 读取已登录的页面 | “用下面的网址打开我的项目看板，列出分配给我的任务。”扩展需要装在已登录该网站的 Chrome 个人资料中。若登录已过期，在浏览器中重新登录后让 AI 继续。 |
| 填写表单 | “用这些信息填写活动报名表，填好后停在提交前，等我检查。” [查看填表截图](./docs/images/form-fill.png) |
| 操作 AI 网页 | “打开我已登录的 AI 绘图网站，输入这段提示词并发送，等生成后让我看结果。” [查看绘图示例](./docs/images/ai-web.png) |
| 保存网页 | “打开这份报告，等表格加载完成后，把页面导出为 PDF。”也可以让 AI 截取页面。 |
| 执行 JavaScript | 在扩展弹窗开启 **Allow JavaScript Execution**，再告诉 AI：“在刚才的 example.com 标签页调用 `browser_evaluate`，执行 `document.title` 并返回结果。”这项权限默认关闭。 |

AI 还可以查找标签页、按任务分组、读取页面的无障碍快照、发送快捷键、上传文件和观察网络请求。需要暂停时，打开扩展弹窗里的 **Pause AI Control**。[浏览器工具及参数](./skills/openbridge-webbridge/SKILL.md.template) · [隐私政策](./PRIVACY.md)

## 连接方式与排查

Chrome 扩展连接运行在你电脑上的 OpenBridge 服务。Codex 技能通过本地 HTTP API 发送操作指令；MCP 客户端则启动一个 stdio 适配器，连接同一服务。WebSocket 默认端口为 `10087`，HTTP 默认端口为 `10088`，都监听 `127.0.0.1`。

如果扩展弹窗显示 **Disconnected**，请保持 Chrome 打开，在默认安装目录中检查服务状态。如果服务已停止，把下面命令中的 `status` 换成 `start`。需要查看连接诊断时换成 `doctor`。

```bash
cd "$HOME/.openbridge/repo"
node packages/daemon/dist/cli/index.js status
```

在同一目录运行 `node packages/daemon/dist/cli/index.js logs --follow` 可查看实时日志。命令行也支持 `stop`、`restart` 和 `reset-pairing`。

如果要编写脚本，可以在同一目录读取当前服务实际使用的 HTTP 端口，检查健康状态并列出标签页。

```bash
API_PORT="$(node -p "require('./.openbridge-data/runtime.json').apiPort")"
curl -fsS "http://127.0.0.1:${API_PORT}/health"
curl -fsS "http://127.0.0.1:${API_PORT}/command" \
  -H 'Content-Type: application/json' \
  -d '{"toolName":"browser_list_tabs","args":{}}'
```

## 从源码安装与开发

```bash
git clone https://github.com/60ke/openBridge.git
cd openBridge
./install.sh
```

使用 `--no-skill` 可以跳过技能安装，使用 `--no-start` 可以跳过服务启动。网络安装还支持用 `OPENBRIDGE_INSTALL_DIR` 指定安装目录。请使用专门的目录，重新安装会替换其中的内容。

开发扩展时，在仓库根目录依次运行 `pnpm install`、`pnpm typecheck` 和 `pnpm build`。打开 `chrome://extensions`，开启**开发者模式**，选择**加载已解压的扩展程序**，指向 `packages/extension/.output/chrome-mv3`。重新构建后，在扩展管理页点击重新加载。

如果只想通过 npm 安装本机服务，可以运行 `npm install -g @openbridge-org/daemon`，然后在终端运行 `openbridge serve`。Chrome 扩展和客户端连接需要单独配置。

## Roadmap / TODO

- 网页能力封装与多模态扩展：
  - 把每个网页视为一个“能力单元”。
  - 通过 CDP 和页面探测识别表单、上传控件、Prompt 输入框、生成按钮、媒体查看器等交互接口。
  - 把页面工作流封装成结构化工具，例如 `send_message()`、`generate_image()`、`upload_file()`、`summarize_video()`。
  - 当用户已经在浏览器登录 Gemini、OpenAI 等网页版产品时，让 Agent 像调用本地函数一样调用这些网页能力，不额外要求 API Key。
  - 增加常见页面模式的验证用例：聊天输入、文件上传、图像生成、视频理解、结果下载、权限弹窗。
- 精细化标签管理：
  - 当前状态：基于 session 的 Chrome 标签组和颜色区分已经实现了一部分。
  - 新增独立的 tag 层，用于 Agent 按语义角色寻址标签页，和 Chrome 标签组解耦。
  - 支持类似 `list_tabs(tag="login-page")`、`find_tab(tags=["search-result"])`、`close_tabs(tags=["temp"])` 的精确过滤和批量清理。
  - 保持两层模型：标签组负责任务生命周期和用户可见边界；tag 负责角色寻址和精确查找。
  - tag 元数据需要能跨 extension service worker 重启保留，并在 local API、MCP、skill 文档中保持一致。

## 设计致谢

OpenBridge 的三层架构（守护进程 + 扩展 + 本地 API）借鉴了 [Kimi WebBridge](https://kimi.moonshot.cn)（月之暗面）已验证的成熟模型。会话管理和标签租约（Tab Leases）等设计参考了 [CodeX](https://codex.openai.com)（OpenAI），工具注册表模式参考了 Kimi WebBridge。OpenBridge 在这些设计理念的基础上，作为一个独立的开源项目进行实现。
