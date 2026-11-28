import assert from "node:assert/strict";
import * as cfg from "./mcp-config.ts";

const t = { url: "https://cc.example.com/api/v1/mcp", token: "ccpat_abc" };

// Endpoint
assert.equal(cfg.mcpUrl("https://cc.example.com"), "https://cc.example.com/api/v1/mcp");
assert.equal(cfg.mcpUrl("https://cc.example.com///"), "https://cc.example.com/api/v1/mcp");

// Plain HTTP is only flagged off-loopback
assert.equal(cfg.isInsecureRemote("http://10.0.0.5:8080/api/v1/mcp"), true);
assert.equal(cfg.isInsecureRemote("http://localhost:8080/api/v1/mcp"), false);
assert.equal(cfg.isInsecureRemote("http://127.0.0.1/api/v1/mcp"), false);
assert.equal(cfg.isInsecureRemote(t.url), false);
assert.equal(cfg.isInsecureRemote("not a url"), false);

// Cursor and Windsurf carry the header inline
const cursor = JSON.parse(cfg.cursorJson(t));
assert.deepEqual(cursor.mcpServers.croncompose, { url: t.url, headers: { Authorization: "Bearer ccpat_abc" } });
const windsurf = JSON.parse(cfg.windsurfJson(t));
assert.equal(windsurf.mcpServers.croncompose.serverUrl, t.url);
assert.equal(windsurf.mcpServers.croncompose.headers.Authorization, "Bearer ccpat_abc");

// Cursor deeplink decodes back to the same server config
const link = new URL(cfg.cursorDeeplink(t));
assert.equal(link.protocol, "cursor:");
assert.equal(link.searchParams.get("name"), "croncompose");
const decoded = JSON.parse(Buffer.from(link.searchParams.get("config") ?? "", "base64").toString());
assert.deepEqual(decoded, { url: t.url, headers: { Authorization: "Bearer ccpat_abc" } });

// Claude Code
const cc = cfg.claudeCodeCommand(t);
assert.match(cc, /^claude mcp add --transport http --scope user croncompose https:\/\/cc\.example\.com\/api\/v1\/mcp/);
assert.match(cc, /--header "Authorization: Bearer ccpat_abc"/);

// Claude Desktop goes through mcp-remote with the token in env, not args
const desktop = JSON.parse(cfg.claudeDesktopJson(t)).mcpServers.croncompose;
assert.equal(desktop.command, "npx");
assert.deepEqual(desktop.args, ["-y", "mcp-remote", t.url, "--header", "Authorization:${CRONCOMPOSE_AUTH}"]);
assert.equal(desktop.env.CRONCOMPOSE_AUTH, "Bearer ccpat_abc");
assert.ok(!JSON.stringify(desktop.args).includes("ccpat_abc"));
const insecure = JSON.parse(cfg.claudeDesktopJson({ ...t, url: "http://10.0.0.5/api/v1/mcp" })).mcpServers.croncompose;
assert.equal(insecure.args.at(-1), "--allow-http");

// Codex never writes the token into config
assert.equal(cfg.codexToml(t), `[mcp_servers.croncompose]\nurl = "${t.url}"\nbearer_token_env_var = "CRONCOMPOSE_TOKEN"`);
assert.ok(!cfg.codexToml(t).includes("ccpat_abc"));
assert.equal(cfg.codexCommand(t), `codex mcp add croncompose --url ${t.url} --bearer-token-env-var CRONCOMPOSE_TOKEN`);
assert.equal(cfg.shellExport(t), 'export CRONCOMPOSE_TOKEN="ccpat_abc"');
assert.match(cfg.powershellExport(t), /SetEnvironmentVariable\("CRONCOMPOSE_TOKEN", "ccpat_abc", "User"\)/);

// VS Code prompts for the token instead of embedding it
const vscode = JSON.parse(cfg.vscodeJson(t));
assert.equal(vscode.servers.croncompose.type, "http");
assert.equal(vscode.servers.croncompose.headers.Authorization, "Bearer ${input:croncompose-token}");
assert.equal(vscode.inputs[0].password, true);
assert.ok(!cfg.vscodeJson(t).includes("ccpat_abc"));

// curl check
assert.match(cfg.curlCheck(t), /"method":"tools\/list"/);

console.log("mcp-config: ok");
