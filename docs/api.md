# Calculator API

Every operation is a `POST` under `/api/v1` with a JSON body and a JSON response.

| Operation | Endpoint | Request body | Result |
|---|---|---|---|
| Addition | `/api/v1/add` | `{"a", "b"}` | `a + b` |
| Subtraction | `/api/v1/subtract` | `{"a", "b"}` | `a - b` |
| Multiplication | `/api/v1/multiply` | `{"a", "b"}` | `a * b` |
| Division | `/api/v1/divide` | `{"a", "b"}` | `a / b` |
| Exponentiation | `/api/v1/power` | `{"a", "b"}` | `a` raised to `b` |
| Square root | `/api/v1/sqrt` | `{"value"}` | square root of `value` |
| Percentage | `/api/v1/percentage` | `{"percent", "value"}` | `percent` % of `value` |

## Responses

Success is always `200`:

```json
{"result": 5}
```

Every error under `/api/` has this shape:

```json
{"error": {"code": "division_by_zero", "message": "Cannot divide by zero."}}
```

`code` is stable and safe to match on. `message` is for people, and its wording may change.
A response reports one error, even if the request has several problems.
A malformed URL, such as `/api/%zz`, is rejected by Go's HTTP server before it reaches the API, with a plain-text `400`.

## Requests

- All operands are required JSON numbers. A missing or `null` operand is an error, never zero.
- Unknown fields are rejected.
- The body must be one JSON object of at most 1 KiB (1024 bytes), with nothing after it except whitespace.
- `Content-Type` is not checked.
- Field names match exactly, including case: `"A"` is an unknown field, not `"a"`.
- If a field is repeated, the last one wins.

## Examples

### Add

`POST /api/v1/add`

```json
{"a": 0.1, "b": 0.2}
```

```json
{"result": 0.30000000000000004}
```

### Subtract

`POST /api/v1/subtract`

```json
{"a": 5, "b": 8}
```

```json
{"result": -3}
```

### Multiply

`POST /api/v1/multiply`

```json
{"a": 6, "b": 7}
```

```json
{"result": 42}
```

### Divide

`POST /api/v1/divide`

```json
{"a": 10, "b": 4}
```

```json
{"result": 2.5}
```

### Power

`POST /api/v1/power`

```json
{"a": 2, "b": 10}
```

```json
{"result": 1024}
```

`0` raised to `0` returns `1`.

### Square root

`POST /api/v1/sqrt`

```json
{"value": 2}
```

```json
{"result": 1.4142135623730951}
```

### Percentage

`POST /api/v1/percentage`

```json
{"percent": 10, "value": 200}
```

```json
{"result": 20}
```

`percent` can be negative or above 100.

## Errors

`400` means the request is malformed. `422` means the request is valid but has no valid result.

| Status | Code | When | Example |
|---|---|---|---|
| 400 | `invalid_json` | The body is empty, is not valid JSON, or has extra data after the object | `{"a": 1,` |
| 400 | `invalid_type` | The body is not an object, or an operand is not a number | `{"a": "1", "b": 2}` |
| 400 | `unknown_field` | The body has a field the operation does not define | `{"a": 1, "b": 2, "c": 3}`, `{"A": 1, "b": 2}` |
| 400 | `missing_operand` | An operand is missing or `null`, or the whole body is `null` | `{"a": 1}` |
| 400 | `number_out_of_range` | An operand is too large for a float64 | `{"a": 1e999, "b": 2}` |
| 404 | `not_found` | No such path under `/api/` | `POST /api/v1/modulo` |
| 405 | `method_not_allowed` | The endpoint exists but the method is not `POST`. The response includes `Allow: POST` | `GET /api/v1/add` |
| 413 | `body_too_large` | The body is over 1 KiB | |
| 422 | `division_by_zero` | The divisor is zero, including `0 / 0` | divide `{"a": 1, "b": 0}` |
| 422 | `negative_square_root` | `value` is below zero | sqrt `{"value": -4}` |
| 422 | `undefined_power` | The power has no real result: zero raised to a negative exponent, or a negative base with a non-integer exponent | power `{"a": 0, "b": -1}`, `{"a": -8, "b": 0.5}` |
| 422 | `overflow` | The result is too large for a float64 | multiply `{"a": 1e308, "b": 10}` |

## Numbers and precision

Numbers are IEEE 754 double-precision floats (float64), the same type JavaScript uses. This keeps the API simple and the results consistent with the frontend, at the cost of exact decimal arithmetic:

- Some decimals have no exact representation, so `0.1 + 0.2` returns `0.30000000000000004`. The API returns the unrounded result, and the UI formats it for display.
- Integers are exact only up to 2^53. For example, `9007199254740993` is read as `9007199254740992`.
- Values too close to zero for a float64 become `0`. This applies to operands and results: `1e-200 * 1e-200` returns `200` with `{"result": 0}`.
- `power` can be off in the last digits: `10^33` may return `1.0000000000000001e+33` instead of `1e+33`.
- Negative zero is never returned: `0 * -5` returns `0`, not `-0`.

An application that needs exact decimals, such as accounting, would need a decimal type instead.
