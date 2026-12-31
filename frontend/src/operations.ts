import {
  add,
  divide,
  multiply,
  percentage,
  power,
  sqrt,
  subtract,
} from './api.ts'

export type Operation = {
  name: string
  /** One label per operand, in the order calculate takes them. */
  labels: string[]
  calculate: (...operands: number[]) => Promise<number>
  /** The calculation as text, shown next to its result. */
  describe: (...operands: number[]) => string
}

const TWO_NUMBERS = ['First number', 'Second number']

export const operations: Operation[] = [
  {
    name: 'Add',
    labels: TWO_NUMBERS,
    calculate: add,
    describe: (a, b) => `${a} + ${b}`,
  },
  {
    name: 'Subtract',
    labels: TWO_NUMBERS,
    calculate: subtract,
    describe: (a, b) => `${a} - ${b}`,
  },
  {
    name: 'Multiply',
    labels: TWO_NUMBERS,
    calculate: multiply,
    describe: (a, b) => `${a} × ${b}`,
  },
  {
    name: 'Divide',
    labels: TWO_NUMBERS,
    calculate: divide,
    describe: (a, b) => `${a} ÷ ${b}`,
  },
  {
    name: 'Power',
    labels: ['Base', 'Exponent'],
    calculate: power,
    // Without parentheses, -2 ^ 2 reads as -(2 ^ 2).
    describe: (a, b) => `${a < 0 ? `(${a})` : a} ^ ${b}`,
  },
  {
    name: 'Square root',
    labels: ['Number'],
    calculate: sqrt,
    describe: (value) => `√${value}`,
  },
  {
    name: 'Percentage',
    labels: ['Percent', 'Of value'],
    calculate: percentage,
    describe: (percent, value) => `${percent}% of ${value}`,
  },
]
