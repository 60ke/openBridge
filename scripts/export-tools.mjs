import { getToolDefinitions } from "../packages/daemon/dist/mcp/tools.js";
import { writeFileSync } from "node:fs";
const tools = getToolDefinitions().map(({name, description, inputSchema}) => ({name, description, inputSchema}));
writeFileSync(new URL("../cmd/openbridge/tools.json", import.meta.url), JSON.stringify(tools, null, 2) + "\n");
