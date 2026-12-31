import { useRef, useState, type SubmitEvent } from 'react'
import { formatNumber } from './formatNumber.ts'
import { operations } from './operations.ts'

type Outcome =
  | { status: 'idle' }
  | { status: 'loading' }
  | { status: 'success'; calculation: string; result: string }
  | { status: 'error'; message: string }

const isValidNumber = (input: string) =>
  input.trim() !== '' && Number.isFinite(Number(input))

export function Calculator() {
  const [operation, setOperation] = useState(operations[0])
  const [inputs, setInputs] = useState(['', ''])
  const [invalid, setInvalid] = useState([false, false])
  const [outcome, setOutcome] = useState<Outcome>({ status: 'idle' })
  // The request in progress, if its answer still matches what is on screen.
  const pendingRequest = useRef<symbol>(null)
  const inputRefs = useRef<(HTMLInputElement | null)[]>([])

  function clearOutcome() {
    pendingRequest.current = null
    setOutcome({ status: 'idle' })
  }

  function changeOperation(name: string) {
    setOperation(operations.find((option) => option.name === name)!)
    setInvalid([false, false])
    clearOutcome()
  }

  function changeInput(index: number, input: string) {
    setInputs(inputs.with(index, input))
    setInvalid(invalid.with(index, false))
    clearOutcome()
  }

  async function submit(event: SubmitEvent) {
    event.preventDefault()
    if (pendingRequest.current) return

    const operandInputs = inputs.slice(0, operation.labels.length)
    const invalidInputs = operandInputs.map((input) => !isValidNumber(input))
    if (invalidInputs.includes(true)) {
      setInvalid(invalidInputs)
      setOutcome({ status: 'idle' })
      inputRefs.current[invalidInputs.indexOf(true)]?.focus()
      return
    }

    const request = Symbol()
    pendingRequest.current = request
    setOutcome({ status: 'loading' })

    const operands = operandInputs.map(Number)
    let nextOutcome: Outcome
    try {
      const result = await operation.calculate(...operands)
      nextOutcome = {
        status: 'success',
        calculation: operation.describe(...operands),
        result: formatNumber(result),
      }
    } catch (error) {
      nextOutcome = { status: 'error', message: (error as Error).message }
    }

    // The user changed something while waiting, so this answer no longer applies.
    if (pendingRequest.current !== request) return
    pendingRequest.current = null
    setOutcome(nextOutcome)
  }

  return (
    <main>
      <h1>Calculator</h1>
      <form noValidate onSubmit={submit}>
        <div className="field">
          <label htmlFor="operation">Operation</label>
          <select
            id="operation"
            value={operation.name}
            onChange={(event) => changeOperation(event.target.value)}
          >
            {operations.map(({ name }) => (
              <option key={name}>{name}</option>
            ))}
          </select>
        </div>

        {operation.labels.map((label, index) => (
          <div className="field" key={index}>
            <label htmlFor={`operand-${index}`}>{label}</label>
            <input
              id={`operand-${index}`}
              ref={(element) => {
                inputRefs.current[index] = element
              }}
              type="number"
              step="any"
              autoComplete="off"
              value={inputs[index]}
              onChange={(event) => changeInput(index, event.target.value)}
              // Browsers change a focused number input when the wheel scrolls.
              onWheel={(event) => event.currentTarget.blur()}
              aria-invalid={invalid[index]}
              aria-describedby={
                invalid[index] ? `operand-${index}-error` : undefined
              }
            />
            {invalid[index] && (
              <p id={`operand-${index}-error`} className="error" role="alert">
                Enter a valid number.
              </p>
            )}
          </div>
        ))}

        {/* aria-disabled instead of disabled, so the button keeps keyboard focus. */}
        <button aria-disabled={outcome.status === 'loading'}>Calculate</button>
      </form>

      {/* Always rendered: screen readers only announce changes to existing regions. */}
      <output className="result">
        {outcome.status === 'loading' && 'Calculating…'}
        {outcome.status === 'success' && (
          <>
            {outcome.calculation} = <strong>{outcome.result}</strong>
          </>
        )}
      </output>
      <div role="alert" className="error">
        {outcome.status === 'error' && outcome.message}
      </div>
    </main>
  )
}
