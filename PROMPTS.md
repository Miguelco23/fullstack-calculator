# Prompts

I planned the project and the prompts in a separate Claude session, then reviewed each result before merging.

These are the prompts I typed in Claude Code, in order and verbatim. The only change is in the first one: the pasted assignment text is replaced with a link to [docs/assignment.md](docs/assignment.md). The commands `/model` and `/clear` are left out. `/clear` was used between prompts 9 and 10.

## 1. Assignment

> Create docs/assignment.md from the assignment text below. Keep the wording and every requirement exactly as written; only format it as clean Markdown.
>
> [The assignment text I pasted here is in [docs/assignment.md](docs/assignment.md).]

**Result:** Created [docs/assignment.md](docs/assignment.md), committed to `main` in `c657a93`. No PR.

## 2. Contract and project rules

> Read docs/assignment.md. Create only two files, CLAUDE.md and docs/api.md. No application code yet.
>
> Decisions already made:
> - Monorepo: backend/ (Go, standard library only) and frontend/ (React + TypeScript, Vite).
> - One POST endpoint per operation under /api/v1: add, subtract, multiply, divide, power, sqrt, percentage. Each operation has its own explicit contract.
> - Request bodies: {"a", "b"} for binary operations, {"value"} for sqrt, {"percent", "value"} for percentage (percent % of value).
> - Success: 200 {"result": number}. Errors: {"error": {"code", "message"}}.
> - 400 for malformed input, including wrong types and unknown fields. 413 for oversized bodies. 422 for valid input with no valid result: division by zero, negative square root, power with no real result (0^-1, (-8)^0.5), overflow.
> - A missing or null operand is an error, never zero.
> - Numbers are float64. The API returns the unrounded result; the UI formats it for display. Document the precision trade-off.
> - Decoding, validation and error responses live in one shared place, not in each handler.
> - Same origin, no CORS: Vite proxies /api in development, and the Go server serves the built frontend in Docker.
>
> docs/api.md: the contract, with one request/response example per endpoint and a table of error cases.
>
> CLAUDE.md: under 40 lines, with structure, commands and these rules:
> - Prefer the simplest solution that fully meets the requirement. No new dependency without asking.
> - Math logic never depends on HTTP.
> - Every behavior in docs/api.md has a test.
> - Run formatters, linters and tests before saying something is done, and show the output.
> - Small conventional commits, without AI attribution lines. Never push without my approval.
>
> If anything is ambiguous or you disagree with a decision, tell me before writing the files.

**Result:** No files yet: Claude answered with questions, which the next prompt settles. No PR.

## 3. Decisions on the contract

> Good catches. Decisions:
>
> 1. Dev dependencies: approved, except ESLint and its plugins. The current Vite react-ts template ships TypeScript 7 and Oxlint, and typescript-eslint does not support TypeScript 7 yet. Keep Oxlint and add Prettier for formatting. Backend tooling approved as proposed.
> 2. 1e999 as an operand: 400 number_out_of_range. Approved.
> 3. Underflow: 200 with 0, documented. Approved.
> 4. JSON for 404 and 405 under /api/: approved. A wrong method on an existing endpoint must return 405 with an Allow header, not fall into the 404 catch-all. No 415.
> 5. Remove 500 internal_error from the contract. No known input can trigger it, and every documented behavior needs a real test. Do not add recovery middleware.
> 6. One addition: never return negative zero. 0 * -5 must return 0, because Go encodes -0 as "-0" in JSON.
>
> All other defaults are approved. Write the two files now. Do not commit yet.

**Result:** Created [docs/api.md](docs/api.md) and [CLAUDE.md](CLAUDE.md), committed to `main` in `c657a93` after the next prompt. No PR.

## 4. Backend

> Reviewed. The contract is good. One change, then build the backend.
>
> Step 1, on main:
> - Match field names exactly: "A" is an unknown_field. Read the body into a map of raw fields and check it against the names each operation expects. This gives one shared decoder and avoids matching the text of Go's "unknown field" error, which has no typed error. Update docs/api.md. Keep the note that the last duplicate field wins.
> - Add .gitattributes (LF line endings) and a .gitignore for Go, Node and coverage output.
> - Commit the base: assignment, contract, CLAUDE.md and these files.
>
> Step 2, on a new branch feat/backend:
> - internal/calculator: one small pure function per operation, with sentinel errors for the 422 cases. Never return NaN, infinity or negative zero.
> - internal/api: a table of routes. Each entry declares its path, field names and operation. Decoding, validation and error mapping are shared.
> - main.go: port from PORT, default 8080, with sensible server timeouts. Do not serve the frontend yet.
> - Percentage: 7% of 100 must return exactly 7 (dividing by 100 first gives 7.000000000000001), and 1e308% of 10 must not overflow.
>
> Tests:
> - Table-driven, standard library only.
> - Calculator tests cover normal and edge cases for each operation.
> - API tests go through the real router with httptest and cover every example and every error row in docs/api.md. Include the body limit at exactly 1024 and 1025 bytes, and 405 with its Allow header.
>
> When finished, run gofmt, go vet and the tests with coverage. Then start the server and run every example from docs/api.md with curl. Show me the output of both.
>
> Commit in small logical steps. Do not push. Finish by telling me the weakest part of this implementation.

**Result:** Committed the base to `main` in `c657a93`, then the calculator, the API and the server in `1e4cf32`, `4dc42e1` and `e82b9a6`. [PR #1](https://github.com/Miguelco23/fullstack-calculator/pull/1).

## 5. Backend pull request

> Reviewed and approved. Yes, add the line about power precision to docs/api.md and commit it on feat/backend. Leave the error mapping as it is.
>
> Then I approve these actions:
> 1. Create a private GitHub repo named fullstack-calculator under my account with gh.
> 2. Push main and feat/backend.
> 3. Open a PR from feat/backend to main. Keep the description short: what it does, the main design decisions, how it was tested, and known limits. No AI attribution lines.
>
> Do not merge. Give me the PR link.

**Result:** Added the note about power precision in `7593eff` and opened [PR #1](https://github.com/Miguelco23/fullstack-calculator/pull/1), now merged.

## 6. Frontend

> Build the frontend on a new branch feat/frontend, from the updated main. Read docs/api.md first.
>
> Setup: Vite react-ts template in frontend/, with the dev dependencies already approved. Remove template leftovers. Plain CSS, no UI library. Vite proxies /api to localhost:8080.
>
> Structure:
> - API client: one typed function per operation, over one shared request helper.
> - Number formatting: a pure function in its own file.
> - UI: one form. The user picks an operation, and the labelled inputs change to match it: two numbers, one for square root, "Percent" and "Of value" for percentage.
>
> Behavior:
> - The client checks only that each input is a valid number. A blank input is an error, never zero. Math rules such as division by zero stay in the API, and the UI shows the API's message.
> - Use number inputs that accept decimals, negatives and exponents. Scrolling the mouse wheel must not change a value.
> - Show the calculation next to its result, with negative bases in parentheses: (-2) ^ 2 = 4.
> - A result must never appear next to inputs or an operation it does not belong to. Prevent double submits.
> - If the API is down, times out or returns something that is not JSON, show a clear message and let the user retry. The Vite proxy returns a non-JSON error when the backend is stopped.
> - Display format: 0.1 + 0.2 shows 0.3; 10.1 - 10 shows 0.1; 1234567890123456 + 0.5 shows 1234567890123456.5; 9007199254740992 is shown in full; 10 ^ 33 shows 1e+33; 1e-20 is not shown as 0.
> - Accessible: real labels, errors linked to their input, results and errors announced to screen readers, visible focus, full keyboard use.
> - Works at 320px wide without horizontal scrolling, even with long results.
>
> Tests: Vitest and Testing Library. Mock only fetch. Test what the user sees, not implementation details. Cover every operation and every behavior above that jsdom can check.
>
> When finished, run format, lint, build and tests with coverage. Then start the backend and frontend and use Playwright to check in a real browser: all seven operations, an API error, the backend stopped, the mouse wheel, and the layout at 320px and desktop. Show me the output and screenshots, and leave no screenshots or browser files in the repo.
>
> Commit in small logical steps. Do not push. Finish by telling me the weakest part of this implementation.

**Result:** Added the app, number formatting, API client and form in `1022ae4`, `31dafef`, `3813177` and `20681d4`. [PR #2](https://github.com/Miguelco23/fullstack-calculator/pull/2).

## 7. Frontend pull request

> Reviewed and approved. Keep "=": showing "0.1 + 0.2 ≈ 0.3" would confuse users more than it helps. We will document the display rounding as a known limit in the README.
>
> I approve these actions: push feat/frontend and open a PR to main. Same style as the previous PR: what it does, main design decisions, how it was tested, known limits. No AI attribution lines. Do not merge. Give me the PR link.

**Result:** Opened [PR #2](https://github.com/Miguelco23/fullstack-calculator/pull/2), now merged.

## 8. Docker and CI

> Add Docker and CI on a new branch feat/docker-ci, from the updated main.
>
> Docker:
> - One multi-stage Dockerfile at the root: build the frontend, build a static Go binary, and run both from a minimal non-root image. Use current stable base images with pinned versions, not "latest". Add a .dockerignore.
> - The Go server serves the built frontend from the directory in STATIC_DIR. Without STATIC_DIR it serves only the API, as it does now.
> - Unknown paths return 404, and directories are never listed, including /assets/. Everything under /api/ behaves exactly as before.
> - docker stop must exit quickly and cleanly, and let requests in progress finish.
> - Keep this logic testable, and test the static file behavior.
>
> CI, with GitHub Actions on pull requests and pushes to main:
> - Backend job: gofmt check, go vet, tests with coverage.
> - Frontend job: npm ci, format check, lint, build, tests with coverage.
> - Docker job: build the image, start it, and check that the page loads and one calculation works.
> - Read-only permissions. The jobs run in parallel.
>
> Verify locally before pushing: build the image, run it, and use Playwright to do one calculation and one error in the container. Check the 404s, the directory listing, the user it runs as, and how long docker stop takes. Show me the output. Remove the containers you created and leave no browser files in the repo.
>
> Then I approve: push the branch and open a PR in the same style as before. Wait for CI and show me the result. If it fails, find the cause and fix it; do not weaken a check to make it pass. Do not merge.
>
> Finish by telling me the weakest part.

**Result:** Added the static file handler, clean shutdown, Docker image and CI in `18efc7c`, `be096e4`, `835f275` and `1c6d53f`. Opened [PR #3](https://github.com/Miguelco23/fullstack-calculator/pull/3).

## 9. Docker checks in CI

> Reviewed and approved. Add two of the three checks to the Docker job: the container runs as a non-root user, and docker stop ends with exit code 0. Skip the /assets/ one: the Go tests already cover it, and the Docker job should only check what the image itself can break.
>
> I approve: commit, push to this PR, update its description if needed, and wait for CI. Show me the result. Do not merge.

**Result:** Added both checks in `9754b26`. CI passed, and [PR #3](https://github.com/Miguelco23/fullstack-calculator/pull/3) is now merged.

## 10. Code review

> /code-review high backend frontend/src Dockerfile .github/workflows

**Result:** Reported two problems, F1 and F2, both in `frontend/src/formatNumber.ts`. They are the first two known limits in the [README](README.md#known-limits). No commits and no PR.

## 11. Reproduce the findings and check the requirements

> Do not fix anything yet. For each finding, reproduce it with a failing test or a command and show me the evidence. Drop the ones you cannot reproduce.
>
> Then compare the whole repo against docs/assignment.md and docs/api.md. List every requirement as met, partly met or missing, with the file that proves it. The README and the prompt log are still pending, so leave those out.
>
> For each confirmed problem, tell me how likely it is in real use, the smallest fix, and whether you would fix it or accept it. I will decide.

**Result:** Reproduced F1 and F2, and found two more: F3, noise in ordinary subtractions, and F4, a plain-text error for malformed URLs. No commits and no PR.

## 12. Fix the display rounding

> Great report. Decisions:
>
> - F3: fix it with your smallest change, 12 to 9 in formatNumber.ts. Write the failing tests first: 1000.01 - 1000 shows 0.01, and 87183.77 - 93308.98 shows -6125.21. All the display examples I gave you before must still pass.
> - F1 and F2: accept. They are limits of the UI, not of the API, so they go in the README, not in docs/api.md.
> - F4: accept. Add one sentence to docs/api.md: a malformed URL is rejected by Go's HTTP server before it reaches the API, with a plain-text 400.
> - Coverage report: we will cover it in the README.
>
> Work on a new branch fix/display-rounding from main. Run all frontend checks and show me the output.
>
> Then I approve: commit, push and open a PR in the same style as before. Wait for CI. Do not merge.

**Result:** Fixed F3 for everyday numbers in `ab4de49` and documented F4 in `e2bb375`. [PR #4](https://github.com/Miguelco23/fullstack-calculator/pull/4), now merged. What is left of F3 is in the [README](README.md#known-limits).

## 13. README and prompts

> Write README.md and PROMPTS.md on a new branch docs/readme, from the updated main.
>
> README.md, in plain and short English:
> - What it is, in two sentences, and the stack.
> - Quick start with Docker.
> - Setup and how to run the backend and the frontend for development, with the required Go and Node versions.
> - API examples with curl: one success for a binary operation, one for square root, one for percentage, and one error. Link to docs/api.md for the full contract.
> - Tests and coverage: the commands, a table with the current figures measured now, and how to open the HTML report for both parts.
> - Design decisions and assumptions, each with its reason and its cost: one endpoint per operation, POST, 400 and 422, float64, math rules only in the API, same origin instead of CORS, the meaning of percentage, standard library only.
> - Known limits, including the display limits F1 and F2 and what is left of F3, with real examples. Say that money would need integer cents or a decimal type, and that rounding to the operands' decimals would be the next improvement for sums and subtractions.
> - A link to PROMPTS.md.
>
> PROMPTS.md:
> - Start with this sentence, exactly: "I planned the project and the prompts in a separate Claude session, then reviewed each result before merging."
> - Then every prompt I typed in this project, in order and verbatim, including this one and the /code-review command. Read them from the session files in ~/.claude/projects/ for this folder. There are two files because I used /clear. Leave out tool output, notifications and the pasted_content tags.
> - In the first prompt, replace the pasted assignment text with a link to docs/assignment.md and say so.
> - After each prompt, add one line with its result and the PR link, if there is one. State only facts you can check in the repo.
> - Check for emails, names, private links and local paths before committing. Tell me what you find.
>
> Verify: clone the branch into a temporary folder and follow the README from start to finish, with every command exactly as written. Fix anything that fails, and show me the output.
>
> Then I approve: commit, push and open a PR in the same style as before. Wait for CI. Do not merge.

**Result:** Added [README.md](README.md) and this file. [PR #5](https://github.com/Miguelco23/fullstack-calculator/pull/5).
