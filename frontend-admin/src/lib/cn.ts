/** Joins conditional class names, dropping falsy values. A tiny, dependency-free
 * stand-in for `clsx` — enough for the class composition this app needs. */
export function cn(...parts: Array<string | false | null | undefined>): string {
  return parts.filter(Boolean).join(' ')
}
