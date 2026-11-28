# OpenBridge

**English** · [简体中文](./README.zh-CN.md)

OpenBridge lets your AI agent operate the Chrome browser you use every day. Install the extension in the profile where you’re signed in, and your agent can open your project board, read your tasks, click buttons, and fill out forms using your existing website session. You can also give the agent permission to run JavaScript on the page.

[Install the Chrome extension](https://chromewebstore.google.com/detail/openbridge/mdoemfmcfdgoehpcnjiecocecjcmmblh) · [Product page and setup guide (中文)](https://60ke.github.io/openBridge/)

## Make your first browser request

1. **Install the extension** in your usual Chrome profile. Keep Chrome open so the extension can connect.
2. **Start the local service** on the same computer. On macOS or Linux with Bash, Node.js 22, and npm, run the following command. The installer builds OpenBridge, starts the daemon in the background, and installs the `openbridge-webbridge` skill for Codex. [View the installer](./install.sh)

   ```bash
   curl -fsSL https://raw.githubusercontent.com/60ke/openBridge/master/install.sh | bash
   ```

3. **Check the connection.** Click OpenBridge in the Chrome toolbar. The popup should show **Connected to local daemon** and **Authorized**.
4. **Ask your agent to open a page.** Start a new Codex chat. For a client that uses MCP over stdio, first copy the **Optional MCP config** printed by the installer into the client’s local MCP settings and reload the client. Then send this request:

   > Use OpenBridge to open https://example.com in a new tab and tell me the page title.

   Chrome should open the tab, and the agent should return a title containing **Example Domain**. This check works with JavaScript execution turned off.

<img src="./docs/images/popup.png" width="320" alt="OpenBridge popup showing an authorized connection and JavaScript execution switched off.">

## Try it on your own pages

| Task | What to ask your agent |
| --- | --- |
| Read a signed-in page | “Open my project board at the URL below and list the tasks assigned to me.” Use the Chrome profile where you signed in. If the session has expired, sign in again and ask the agent to continue. |
| Fill a form | “Fill in the event form using these details and stop before submitting so I can review it.” [See the completed fields](./docs/images/form-fill.png) |
| Operate an AI website | “Open my signed-in image generator, enter this prompt, send it, and show me the result.” [See the AI website example](./docs/images/ai-web.png) |
| Capture a page | “Open this report, wait for the table to load, and export the page as a PDF.” Screenshots are also supported. |
| Run JavaScript | In the popup, enable **Allow JavaScript Execution**, then ask: “On the example.com tab, use `browser_evaluate` to run `document.title` and return the result.” This permission is off by default. |

The agent can also find and group tabs, inspect accessibility snapshots, send keyboard shortcuts, upload files, and observe network events. Use **Pause AI Control** in the extension popup to pause browser operations. [Browser tools and arguments](./skills/openbridge-webbridge/SKILL.md.template) · [Privacy policy](./PRIVACY.md)

## Connection and troubleshooting

The Chrome extension connects to a daemon on your computer. The Codex skill sends commands through its local HTTP API. MCP clients launch a stdio adapter that connects to the same daemon. The default WebSocket and HTTP ports are `10087` and `10088`, both on `127.0.0.1`.

If the popup shows **Disconnected**, keep Chrome open and run the following from the default installation directory. Use `start` if the daemon is stopped, or `doctor` to diagnose a connection problem.

```bash
cd "$HOME/.openbridge/repo"
node packages/daemon/dist/cli/index.js status
```

From the same directory, use `node packages/daemon/dist/cli/index.js logs --follow` to watch the daemon log. The CLI also accepts `stop`, `restart`, and `reset-pairing`.

For scripts, read the active HTTP port from the running installation. From that same directory:

```bash
API_PORT="$(node -p "require('./.openbridge-data/runtime.json').apiPort")"
curl -fsS "http://127.0.0.1:${API_PORT}/health"
curl -fsS "http://127.0.0.1:${API_PORT}/command" \
  -H 'Content-Type: application/json' \
  -d '{"toolName":"browser_list_tabs","args":{}}'
```

## Install from source

```bash
git clone https://github.com/60ke/openBridge.git
cd openBridge
./install.sh
```

Use `--no-skill` to skip skill installation or `--no-start` to skip starting the daemon. The network installer also accepts `OPENBRIDGE_INSTALL_DIR`. Choose a dedicated directory because reinstalling replaces its contents.

To develop the extension, run `pnpm install`, `pnpm typecheck`, and `pnpm build` from the repository root. In `chrome://extensions`, enable **Developer mode**, choose **Load unpacked**, and select `packages/extension/.output/chrome-mv3`. Reload the extension after rebuilding.

For a daemon-only installation via npm, use `npm install -g @openbridge-org/daemon` and run `openbridge serve` in a terminal. The Chrome extension and your client connection are set up separately.

## Roadmap / TODO

- Web capability packaging and multimodal expansion:
  - Treat each web page as a capability unit.
  - Use CDP and page inspection to detect forms, upload controls, prompt inputs, generation buttons, media viewers, and other interaction surfaces.
  - Package detected page workflows into structured tools such as `send_message()`, `generate_image()`, `upload_file()`, or `summarize_video()`.
  - Let agents call web products such as Gemini, OpenAI, and similar browser-based services as local-style functions when the user is already logged in, without requiring separate API keys.
  - Add validation fixtures for common page patterns: chat input, file upload, image generation, video understanding, result download, and permission prompts.
- Fine-grained tab role tagging:
  - Current status: session-based tab groups and color labels are already implemented.
  - Add a separate tag layer for agent-side role addressing, independent of Chrome tab groups.
  - Support examples such as `list_tabs(tag="login-page")`, `find_tab(tags=["search-result"])`, and `close_tabs(tags=["temp"])`.
  - Keep the model as: tab groups manage task lifecycle and visibility; tags manage semantic roles and precise tab lookup.
  - Persist tag metadata across extension service worker restarts and expose it consistently through local API, MCP, and skill documentation.

## Design Acknowledgments

OpenBridge's three-layer architecture (daemon + extension + local API) follows the proven model pioneered by [Kimi WebBridge](https://kimi.moonshot.cn) (Moonshot AI). Key design influences include session management patterns inspired by [CodeX](https://codex.openai.com) (OpenAI) and the tool-registry approach from Kimi WebBridge. OpenBridge builds on these concepts as an independent open-source project.
