// Step-by-step setup guides for each supported AI tool, built from mcp-config.
import * as cfg from "./mcp-config";

export type GuideStep = {
  title: string;
  body: string;
  /** Optional copyable snippet for this step. */
  snippet?: string;
  /** Optional link the step points at (e.g. a one-click install). */
  link?: { href: string; label: string };
};

export type McpGuide = {
  id: string;
  label: string;
  summary: string;
  steps: GuideStep[];
};

function cursorGuide(t: cfg.McpTarget): McpGuide {
  return {
    id: "cursor",
    label: "Cursor",
    summary: "Cursor talks to the endpoint directly over HTTP.",
    steps: [
      {
        title: "Install with one click",
        body: "Opens Cursor and pre-fills the server. Approve the prompt in Cursor.",
        link: { href: cfg.cursorDeeplink(t), label: "Add to Cursor" },
      },
      {
        title: "Or add it by hand",
        body: "Paste into ~/.cursor/mcp.json for every project, or .cursor/mcp.json for one repo. Merge with any servers already listed.",
        snippet: cfg.cursorJson(t),
      },
      {
        title: "Turn it on",
        body: "Open Cursor Settings → MCP & Integrations and check that croncompose shows a green dot and its tools. Then ask the agent, for example: “Which of my jobs failed in the last day?”",
      },
    ],
  };
}

function claudeCodeGuide(t: cfg.McpTarget): McpGuide {
  return {
    id: "claude-code",
    label: "Claude Code",
    summary: "One command registers the server for every project on this machine.",
    steps: [
      {
        title: "Add the server",
        body: "Run in any terminal. Use --scope project instead to write a shared .mcp.json (keep the token out of git).",
        snippet: cfg.claudeCodeCommand(t),
      },
      {
        title: "Check the connection",
        body: "Inside Claude Code run /mcp. croncompose should be listed as connected with its tools.",
        snippet: "claude mcp list",
      },
    ],
  };
}

function claudeDesktopGuide(t: cfg.McpTarget): McpGuide {
  return {
    id: "claude-desktop",
    label: "Claude Desktop",
    summary: "Claude Desktop reaches the endpoint through the mcp-remote bridge, which needs Node.js 18+.",
    steps: [
      {
        title: "Open the config file",
        body: "In Claude Desktop: Settings → Developer → Edit Config. On macOS the file is ~/Library/Application Support/Claude/claude_desktop_config.json; on Windows %APPDATA%\\Claude\\claude_desktop_config.json.",
      },
      {
        title: "Add the server",
        body: "Merge this into the file. The token lives in env so the header survives argument quoting on Windows.",
        snippet: cfg.claudeDesktopJson(t),
      },
      {
        title: "Restart Claude Desktop",
        body: "Quit fully and reopen. The tools icon in the chat box should list the CronCompose tools.",
      },
    ],
  };
}

function codexGuide(t: cfg.McpTarget): McpGuide {
  return {
    id: "codex",
    label: "Codex",
    summary: "Codex (CLI and IDE extension) reads the token from an environment variable, so it never sits in config.toml.",
    steps: [
      {
        title: "Store the token",
        body: "Add to your shell profile (~/.zshrc or ~/.bashrc) and open a new terminal.",
        snippet: cfg.shellExport(t),
      },
      {
        title: "On Windows (PowerShell)",
        body: "Sets the variable for your user. Restart the terminal or IDE afterwards.",
        snippet: cfg.powershellExport(t),
      },
      {
        title: "Add the server",
        body: "Either run this command…",
        snippet: cfg.codexCommand(t),
      },
      {
        title: "…or edit ~/.codex/config.toml",
        body: "Add this table. Older Codex builds also need experimental_use_rmcp_client = true at the top of the file.",
        snippet: cfg.codexToml(t),
      },
      {
        title: "Check the connection",
        body: "Run codex mcp list, or /mcp inside a Codex session.",
        snippet: "codex mcp list",
      },
    ],
  };
}

function vscodeGuide(t: cfg.McpTarget): McpGuide {
  return {
    id: "vscode",
    label: "VS Code",
    summary: "GitHub Copilot agent mode in VS Code. The token is prompted once and kept in VS Code's secret storage.",
    steps: [
      {
        title: "Add the server",
        body: "Create .vscode/mcp.json in your workspace (or run “MCP: Open User Configuration” for all workspaces) with:",
        snippet: cfg.vscodeJson(t),
      },
      {
        title: "Start it",
        body: "Click Start above the server in mcp.json and paste your token when asked. Then pick the CronCompose tools in Copilot Chat's tool picker (agent mode).",
      },
    ],
  };
}

function windsurfGuide(t: cfg.McpTarget): McpGuide {
  return {
    id: "windsurf",
    label: "Windsurf",
    summary: "Windsurf's Cascade agent connects over HTTP.",
    steps: [
      {
        title: "Add the server",
        body: "Open ~/.codeium/windsurf/mcp_config.json (Cascade → MCP servers → View raw config) and merge in:",
        snippet: cfg.windsurfJson(t),
      },
      {
        title: "Refresh",
        body: "Press Refresh in the Cascade MCP panel. croncompose should list its tools.",
      },
    ],
  };
}

function otherGuide(t: cfg.McpTarget): McpGuide {
  return {
    id: "other",
    label: "Other / test",
    summary: "Any client that supports Streamable HTTP MCP with a bearer header works. Use this to check the endpoint first.",
    steps: [
      { title: "Endpoint", body: "Transport: Streamable HTTP. Auth: Authorization: Bearer <token>.", snippet: t.url },
      { title: "Test with curl", body: "Should return the list of CronCompose tools.", snippet: cfg.curlCheck(t) },
    ],
  };
}

/** Every guide, in the order the tabs show them. */
export function buildGuides(t: cfg.McpTarget): McpGuide[] {
  return [cursorGuide, claudeCodeGuide, codexGuide, claudeDesktopGuide, vscodeGuide, windsurfGuide, otherGuide]
    .map((g) => g(t));
}
