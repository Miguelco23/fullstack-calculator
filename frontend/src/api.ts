// Client for the calculator API. The contract is in docs/api.md.

const TIMEOUT_MS = 10_000

const UNAVAILABLE =
  'The calculator service is not available. Please try again in a moment.'

export const add = (a: number, b: number) => post('add', { a, b })

export const subtract = (a: number, b: number) => post('subtract', { a, b })

export const multiply = (a: number, b: number) => post('multiply', { a, b })

export const divide = (a: number, b: number) => post('divide', { a, b })

export const power = (a: number, b: number) => post('power', { a, b })

export const sqrt = (value: number) => post('sqrt', { value })

export const percentage = (percent: number, value: number) =>
  post('percentage', { percent, value })

/** Returns the result, or throws an Error whose message can be shown to the user. */
async function post(
  operation: string,
  operands: Record<string, number>,
): Promise<number> {
  const controller = new AbortController()
  const timer = setTimeout(() => controller.abort(), TIMEOUT_MS)
  let body
  try {
    const response = await fetch(`/api/v1/${operation}`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(operands),
      signal: controller.signal,
    })
    body = await response.json()
  } catch {
    // The service is down, timed out, or a proxy answered with something that is not JSON.
    throw new Error(
      controller.signal.aborted
        ? 'The calculator service took too long to answer. Please try again.'
        : UNAVAILABLE,
    )
  } finally {
    clearTimeout(timer)
  }
  if (typeof body?.result === 'number') {
    return body.result
  }
  throw new Error(body?.error?.message ?? UNAVAILABLE)
}
