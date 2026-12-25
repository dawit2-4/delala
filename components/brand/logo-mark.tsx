/**
 * Menoria home mark: a simple house (roof, walls, arched door) drawn with
 * rounded strokes so it stays legible from favicon size up. Color comes
 * from `currentColor`; callers place it on the brand-green tile.
 */
export function LogoMark({ className }: { className?: string }) {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth={2.4}
      strokeLinecap="round"
      strokeLinejoin="round"
      className={className}
      aria-hidden="true"
      focusable="false"
    >
      {/* Roof */}
      <path d="M3.5 11.5 12 4l8.5 7.5" />
      {/* Walls */}
      <path d="M6 9.8V20h12V9.8" />
      {/* Arched door */}
      <path d="M9.8 20v-3.8a2.2 2.2 0 0 1 4.4 0V20" />
    </svg>
  );
}
