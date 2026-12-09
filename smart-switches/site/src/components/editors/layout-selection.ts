// Pure helpers for picking a button in the layout editor. No React.

export const DEFAULT_COMMAND: { cmd: string; color: number[] } = { cmd: "", color: [0, 0, 255] }

// Adds `name` with the default command when it is not configured yet. Returns whether it added one.
export function ensureButton<T extends { cmd?: string; color?: number[] | null }>(
  buttons: Record<string, T>,
  name: string,
): boolean {
  if (buttons[name]) return false

  buttons[name] = { cmd: DEFAULT_COMMAND.cmd, color: [...DEFAULT_COMMAND.color] } as T
  return true
}

export const rowDomId = (name: string): string => `layout-row-${name}`
