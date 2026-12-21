// SPDX-License-Identifier: Apache-2.0

/**
 * The address an MCP client connects to. `apiUrl` is the origin of the API from the settings, empty
 * when the API lives on the host of the app, below `/api`. `origin` is the origin of the page.
 */
export function mcpEndpoint(apiUrl: string, origin: string): string {
  return `${apiUrl || origin}/api/mcp`
}
