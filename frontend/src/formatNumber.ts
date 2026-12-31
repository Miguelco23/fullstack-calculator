/**
 * Formats an API result for display, hiding float64 noise such as 0.30000000000000004.
 *
 * Keeps up to 9 decimals and 15 significant digits. Numbers below 1 keep 9
 * significant digits instead, so tiny values are not shown as 0. More decimals
 * would show the noise of subtractions such as 1000.01 - 1000.
 */
export function formatNumber(value: number): string {
  const size = Math.abs(value)
  // From 1e12, 15 digits would cut real decimals: 1234567890123456.5 must stay whole.
  // From 1e21, JavaScript switches to exponents and rounding is safe again.
  if (size >= 1e12 && size < 1e21) {
    return String(value)
  }
  const integerDigits = size < 1 ? 0 : String(Math.trunc(size)).length
  const significantDigits = Math.min(9 + integerDigits, 15)
  const rounded = Number(value.toPrecision(significantDigits))
  // Rounding up the very largest numbers overflows.
  return String(Number.isFinite(rounded) ? rounded : value)
}
