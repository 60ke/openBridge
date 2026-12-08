---
name: openbridge-webbridge
description: |
  Use OpenBridge to control the user's real Chrome browser through the local OpenBridge daemon. Trigger when the user mentions OpenBridge, asks to control the browser with OpenBridge, compare OpenBridge with Kimi WebBridge, open tabs, navigate, search, click, fill, screenshot, or inspect pages using OpenBridge. This skill uses the daemon HTTP API directly and does not require an MCP server to appear in the current session.
---

# OpenBridge WebBridge

Use the installed OpenBridge executable (default `~/.openbridge/bin/openbridge`, or `%USERPROFILE%\.openbridge\bin\openbridge.exe` on Windows). For a custom installation use the executable path printed by the installer.

Run `openbridge doctor` before browser operations. If the service is stopped run `openbridge start`. If the extension is disconnected open the Chrome profile containing the extension and check the popup. Check the target website's account separately.

Use `openbridge api-port` to discover the local API port. Send commands as JSON to `POST http://127.0.0.1:<port>/command`, with a toolName and args object. Pass the task sessionId inside args for tab grouping. MCP clients can launch the same executable with the argument `mcp`.

## Tools

| Tool | Args | Notes |
|------|------|-------|
| `browser_list_tabs` | `{}` | List tabs with group information. Each tab includes a `label` field (e.g. `🤖-001`) to identify extension-controlled tabs |
| `browser_new_tab` | `{url?,sessionId?,groupTitle?,groupColor?}` | Open a new tab, optionally in a colored session group |
| `browser_select_tab` | `{tabId,sessionId?,groupTitle?,groupColor?}` | Select and attach to an existing tab |
| `browser_navigate` | `{url,newTab?,sessionId?,groupTitle?,waitUntil?,timeoutMs?}` | Navigate current or new tab |
| `browser_snapshot` | `{mode?,maxNodes?,includeHidden?}` | Default compact accessibility snapshot with `backend-*` refs |
| `browser_click` | `{selector? ref?}` | Click CSS selector or snapshot backend ref |
| `browser_mouse_click` | `{x,y,button?,clickCount?}` | Coordinate click via CDP |
| `browser_fill` | `{selector,value}` | Fill a form field |
| `browser_type` | `{text}` | Type into focused field |
| `browser_key_type` | `{text}` | Insert text via CDP `Input.insertText` |
| `browser_send_keys` | `{keys}` | Send key combo such as `Enter` |
| `browser_screenshot` | `{}` | Returns base64 image data; avoid unless needed |
| `browser_evaluate` | `{expression}` | Requires evaluate toggle enabled in popup |
| `browser_close_tab` | `{tabId}` | Close a tab |
| `browser_close_session` | `{sessionId,closeTabs?}` | Close tabs managed by a session |
| `browser_find_tab` | `{query?,urlContains?,titleContains?,sessionId?,activate?}` | Find or activate tabs |
| `browser_upload` | `{selector,paths}` | Set files on an input |
| `browser_save_as_pdf` | `{printBackground?}` | Return PDF as base64 |
| `browser_close_all_managed_tabs` | `{}` | Close every tab that the extension has opened or controlled. Use this at the end of a task to ensure no leftover tabs remain |
| `browser_network` | `{action,limit?}` | `start`, `stop`, `get`, or `clear` network events |

## Workflow

- Prefer `browser_navigate` with `newTab:true` and a task-specific `sessionId` for new work.
- Use `browser_snapshot` to inspect pages and get stable `backend-*` refs.
- Use `browser_click` with refs from the latest snapshot when possible.
- Use `browser_close_session` at the end of a task to clean up tabs created for that session.
- Use `browser_evaluate` only when the popup toggle is explicitly enabled.

## Benchmarking

For latency, measure individual HTTP calls with timestamps. For token pressure, use response byte size and an approximate `bytes / 4` estimate. This is not exact model token accounting; it measures tool-response context pressure.
