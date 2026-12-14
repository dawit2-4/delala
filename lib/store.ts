// localStorage demo persistence was removed during the Delala completion work
// (2026-12-14). Auth tokens are managed in lib/api.ts; all marketplace data
// comes from the Go backend. Kept as a no-op module so stale imports do not
// silently resurrect mock state.
export function readStore<T>(_key: string, fallback: T): T {
  return fallback;
}

export function writeStore(_key: string, _value: unknown): void {
  // intentionally no-op
}

export function uid(prefix: string): string {
  return `${prefix}-${Math.random().toString(36).slice(2, 10)}`;
}
