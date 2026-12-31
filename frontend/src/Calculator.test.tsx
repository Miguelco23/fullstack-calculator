import { act, cleanup, fireEvent, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, test, vi } from 'vitest'
import { Calculator } from './Calculator.tsx'

const fetchMock = vi.fn<typeof fetch>()

beforeEach(() => {
  vi.stubGlobal('fetch', fetchMock)
  render(<Calculator />)
})

afterEach(() => {
  cleanup()
  fetchMock.mockReset()
  vi.unstubAllGlobals()
  vi.useRealTimers()
})

const respondWith = (body: unknown, status = 200) =>
  fetchMock.mockResolvedValueOnce(Response.json(body, { status }))

/** Leaves the next request waiting until the returned function answers it. */
function holdResponse() {
  let resolve: (response: Response) => void
  fetchMock.mockReturnValueOnce(new Promise((r) => (resolve = r)))
  return (result: number) => act(async () => resolve(Response.json({ result })))
}

const chooseOperation = (name: string) =>
  userEvent.selectOptions(screen.getByLabelText('Operation'), name)

async function fill(label: string, value: string) {
  await userEvent.clear(screen.getByLabelText(label))
  await userEvent.type(screen.getByLabelText(label), value)
}

const calculate = () =>
  userEvent.click(screen.getByRole('button', { name: 'Calculate' }))

const resultText = () => screen.getByRole('status').textContent
const alertText = () =>
  screen
    .getAllByRole('alert')
    .map((alert) => alert.textContent)
    .join('')

describe('operations', () => {
  test.each([
    {
      operation: 'Add',
      inputs: { 'First number': '0.1', 'Second number': '0.2' },
      path: 'add',
      body: { a: 0.1, b: 0.2 },
      result: 0.30000000000000004,
      shown: '0.1 + 0.2 = 0.3',
    },
    {
      operation: 'Subtract',
      inputs: { 'First number': '5', 'Second number': '8' },
      path: 'subtract',
      body: { a: 5, b: 8 },
      result: -3,
      shown: '5 - 8 = -3',
    },
    {
      operation: 'Multiply',
      inputs: { 'First number': '6', 'Second number': '7' },
      path: 'multiply',
      body: { a: 6, b: 7 },
      result: 42,
      shown: '6 × 7 = 42',
    },
    {
      operation: 'Divide',
      inputs: { 'First number': '10', 'Second number': '4' },
      path: 'divide',
      body: { a: 10, b: 4 },
      result: 2.5,
      shown: '10 ÷ 4 = 2.5',
    },
    {
      operation: 'Power',
      inputs: { Base: '-2', Exponent: '2' },
      path: 'power',
      body: { a: -2, b: 2 },
      result: 4,
      shown: '(-2) ^ 2 = 4',
    },
    {
      operation: 'Power',
      inputs: { Base: '10', Exponent: '33' },
      path: 'power',
      body: { a: 10, b: 33 },
      result: 1.0000000000000001e33,
      shown: '10 ^ 33 = 1e+33',
    },
    {
      operation: 'Square root',
      inputs: { Number: '9' },
      path: 'sqrt',
      body: { value: 9 },
      result: 3,
      shown: '√9 = 3',
    },
    {
      operation: 'Percentage',
      inputs: { Percent: '7', 'Of value': '100' },
      path: 'percentage',
      body: { percent: 7, value: 100 },
      result: 7,
      shown: '7% of 100 = 7',
    },
  ])(
    '$operation shows $shown',
    async ({ operation, inputs, path, body, result, shown }) => {
      respondWith({ result })
      await chooseOperation(operation)
      expect(screen.getAllByRole('spinbutton')).toHaveLength(
        Object.keys(inputs).length,
      )
      for (const [label, value] of Object.entries(inputs)) {
        await fill(label, value)
      }
      await calculate()

      expect(resultText()).toBe(shown)
      const [url, request] = fetchMock.mock.lastCall!
      expect(url).toBe(`/api/v1/${path}`)
      expect(request?.method).toBe('POST')
      expect(JSON.parse(request?.body as string)).toEqual(body)
    },
  )
})

describe('input validation', () => {
  test('a blank input is an error, not zero', async () => {
    await fill('First number', '5')
    await calculate()

    const input = screen.getByRole('spinbutton', {
      name: 'Second number',
      description: 'Enter a valid number.',
    })
    expect(document.activeElement).toBe(input)
    expect(alertText()).toBe('Enter a valid number.')
    expect(fetchMock).not.toHaveBeenCalled()
  })

  test('an incomplete number is an error', async () => {
    await fill('First number', '1e')
    await fill('Second number', '2')
    await calculate()

    screen.getByRole('spinbutton', {
      name: 'First number',
      description: 'Enter a valid number.',
    })
    expect(fetchMock).not.toHaveBeenCalled()
  })

  test('fixing an input removes its error', async () => {
    await calculate()
    expect(screen.getAllByText('Enter a valid number.')).toHaveLength(2)
    await fill('First number', '5')
    expect(screen.getAllByText('Enter a valid number.')).toHaveLength(1)
  })

  test('zero, decimals, negatives and exponents are valid', async () => {
    respondWith({ result: -1500 })
    await fill('First number', '-1.5e3')
    await fill('Second number', '0')
    await calculate()
    expect(resultText()).toBe('-1500 + 0 = -1500')
  })

  test('the mouse wheel leaves the input, so it cannot change the value', async () => {
    const input = screen.getByLabelText<HTMLInputElement>('First number')
    await fill('First number', '5')
    expect(document.activeElement).toBe(input)
    fireEvent.wheel(input, { deltaY: 100 })
    expect(document.activeElement).not.toBe(input)
    expect(input.value).toBe('5')
  })
})

describe('errors from the service', () => {
  const unavailable =
    'The calculator service is not available. Please try again in a moment.'

  beforeEach(async () => {
    await chooseOperation('Divide')
    await fill('First number', '1')
    await fill('Second number', '0')
  })

  test('shows the message from the API', async () => {
    const message = 'Cannot divide by zero.'
    respondWith({ error: { code: 'division_by_zero', message } }, 422)
    await calculate()
    expect(alertText()).toBe(message)
    expect(resultText()).toBe('')
  })

  test.each([
    [
      'the service cannot be reached',
      () => fetchMock.mockRejectedValueOnce(new TypeError('Failed to fetch')),
    ],
    [
      'the answer is not JSON',
      () => fetchMock.mockResolvedValueOnce(new Response('', { status: 500 })),
    ],
    ['the JSON has another shape', () => respondWith({ status: 'ok' })],
    ['the JSON is null', () => respondWith(null)],
  ])('when %s, shows a message and allows a retry', async (_, fail) => {
    fail()
    await calculate()
    expect(alertText()).toBe(unavailable)

    respondWith({ result: 2 })
    await calculate()
    expect(alertText()).toBe('')
    expect(resultText()).toBe('1 ÷ 0 = 2')
  })

  test('when the service takes too long, stops waiting and allows a retry', async () => {
    vi.useFakeTimers()
    fetchMock.mockImplementationOnce(
      (_, request) =>
        new Promise((_, reject) => {
          const signal = request!.signal!
          signal.addEventListener('abort', () => reject(signal.reason))
        }),
    )
    fireEvent.click(screen.getByRole('button'))
    expect(resultText()).toBe('Calculating…')
    await act(() => vi.advanceTimersByTimeAsync(10_000))
    expect(alertText()).toBe(
      'The calculator service took too long to answer. Please try again.',
    )

    vi.useRealTimers()
    respondWith({ result: 2 })
    await calculate()
    expect(resultText()).toBe('1 ÷ 0 = 2')
  })
})

describe('results always match the form', () => {
  beforeEach(async () => {
    await fill('First number', '1')
    await fill('Second number', '2')
  })

  const changes: [string, () => Promise<void>][] = [
    ['an input', () => fill('First number', '9')],
    ['the operation', () => chooseOperation('Subtract')],
  ]

  test.each(changes)('changing %s clears the result', async (_, change) => {
    respondWith({ result: 3 })
    await calculate()
    expect(resultText()).toBe('1 + 2 = 3')
    await change()
    expect(resultText()).toBe('')
  })

  test.each(changes)(
    'changing %s while waiting ignores the late answer',
    async (_, change) => {
      const answer = holdResponse()
      await calculate()
      await change()
      await answer(3)
      expect(resultText()).toBe('')
      expect(alertText()).toBe('')
    },
  )

  test('a late answer does not replace a newer one', async () => {
    const answerFirst = holdResponse()
    await calculate()
    await fill('First number', '9')
    const answerSecond = holdResponse()
    await calculate()
    await answerFirst(3)
    expect(resultText()).toBe('Calculating…')
    await answerSecond(11)
    expect(resultText()).toBe('9 + 2 = 11')
  })

  test('submitting twice sends one request', async () => {
    const answer = holdResponse()
    await userEvent.dblClick(screen.getByRole('button'))
    await userEvent.type(screen.getByLabelText('Second number'), '{Enter}')
    expect(fetchMock).toHaveBeenCalledTimes(1)
    await answer(3)
    expect(resultText()).toBe('1 + 2 = 3')
  })
})

test('works with only the keyboard', async () => {
  respondWith({ result: 3 })
  await userEvent.tab()
  expect(document.activeElement).toBe(screen.getByLabelText('Operation'))
  await userEvent.tab()
  await userEvent.keyboard('1')
  await userEvent.tab()
  await userEvent.keyboard('2{Enter}')
  expect(resultText()).toBe('1 + 2 = 3')
})
