import { expect, test } from 'vitest'
import { formatNumber } from './formatNumber.ts'

test.each([
  // Float64 noise is hidden.
  [0.1 + 0.2, '0.3'],
  [10.1 - 10, '0.1'],
  [1000.1 - 999, '1.1'],
  [1000.01 - 1000, '0.01'],
  [87183.77 - 93308.98, '-6125.21'],
  [123456.1 * 3, '370368.3'],
  [1.0000000000000001e33, '1e+33'],
  // Real digits are kept.
  [1234567890123456 + 0.5, '1234567890123456.5'],
  [123456789012345 + 0.5, '123456789012345.5'],
  [9007199254740992, '9007199254740992'],
  [123456789.123456, '123456789.123456'],
  [999999999999, '999999999999'],
  [1.5, '1.5'],
  [-3, '-3'],
  [0, '0'],
  // Long results are rounded.
  [2 / 3, '0.666666667'],
  [Math.SQRT2, '1.414213562'],
  // Very small and very large numbers use exponents.
  [1e-20, '1e-20'],
  [-1.23456789e-8, '-1.23456789e-8'],
  [5e-324, '5e-324'],
  [Number.MAX_VALUE, '1.7976931348623157e+308'],
])('formats %d as %s', (value, expected) => {
  expect(formatNumber(value)).toBe(expected)
})
