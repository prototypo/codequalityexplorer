# Code Quality Report

Generated: 2026-11-27 by quality-report v0.8.0

## Summary

- Languages analyzed: Python, JavaScript
- Files analyzed: 6 (all under `skills/quality-report/scripts/`)
- Not analyzed: `test-fixtures/` — these files are bad on purpose, and the
  tests assert their planted problems. Rust and TypeScript exist only
  there, so no Rust or TypeScript code was measured.
- Tools used:
  - radon 6.0.1
  - ruff 0.17.6
  - vulture 2.16
  - function_metrics.py (bundled)
  - function_metrics.mjs (bundled, typescript 6.0.3)
  - eslint 9.39.5
  - jscpd 5.4.3
- Tools missing: none
- Findings: 0 open

## Metrics

| Metric | Threshold | Status | Compliance | Source |
|---|---|---|---|---|
| Cyclomatic complexity | > 10 | 🟢 100% pass | 🟢 70 · 🟡 1 · 🔴 0 | tool |
| Function length | > 50 lines | 🟢 100% pass | 🟢 71 · 🟡 0 · 🔴 0 | tool |
| Nesting depth | > 4 levels | 🟢 100% pass | 🟢 71 · 🟡 0 · 🔴 0 | tool |
| Argument count | > 5 | 🟢 100% pass | 🟢 71 · 🟡 0 · 🔴 0 | tool |
| Code duplication | blocks ≥ 5 lines | 🟢 0% | 🟢 0% (0 of 896 lines, 0 clones) | tool + judgment |
| Dead code | any | 🟢 100% used | 🟢 100% (71/71) | tool |
| Error-handling smells | bare `except:` / swallowing `catch` | 🟢 0 / 1k lines | 🟢 0 / 1k lines (0 in 896 lines) | tool |
| File size | > 500 lines | 🟢 100% pass | 🟢 6 · 🟡 0 · 🔴 0 | tool |
| Comment quality | WHAT, not HOW (functions > 10 lines) | 🟢 100% pass | 🟢 24 · 🔴 0 | tool (presence) + judgment |
| Reusability | duplicated logic | 🟢 0% | 🟢 0 duplicate-block groups | judgment |

Comment counts are parsed from every function in the code base; comment
*quality* and the other judgment metrics (reusability, suppressed
problems) were judged on all 6 files, because the code base is small.
No count in this report is estimated. No suppression markers (`# noqa`,
`// eslint-disable`, `@ts-ignore`) were found.

Complexity note: radon measures a nested function on its own. ruff folds
nested functions into the enclosing function. Both tools report no
function over the limit.

## Distribution

| Metric | Compliance | Worst | Median | Std dev |
|---|---|---|---|---|
| Cyclomatic complexity | 100% (71/71) | 10 | 3 | 2.3 |
| Function length | 100% (71/71) | 33 | 7 | 6.5 |
| Nesting depth | 100% (71/71) | 3 | 0 | 0.7 |
| Argument count | 100% (71/71) | 3 | 1 | 0.7 |
| File size | 100% (6/6) | 299 | 152 | 110.1 |

Compliance is the ratio, and it is the headline number. A fix can add
functions or files, so a raw count of violations can rise while the code
improves. Compare ratios, worst values, and standard deviations between
runs, not counts.

### Change since the previous report (same day, before the 5 fixes)

| | before | after |
|---|---|---|
| functions | 72 | 71 |
| complexity compliance | 98.6% (71/72) | 100% (71/71) |
| complexity worst | 11 | 10 |
| complexity std dev | 2.4 | 2.3 |
| function length worst | 39 | 33 |
| comment quality | 87.5% (21/24) | 100% (24/24) |
| duplicated lines | 1.8% (1 clone) | 0% (0 clones) |
| files | 5 | 6 |

The function count fell by one: the fixes added three functions
(`child_blocks`, `run_script`, `by_name`) and removed four copied
helpers. The file count rose by one (`script_helpers.py`).

## Findings (worst first)

None. Every metric is inside its threshold.

## Marginal (🟡) — close to the limit, no action required

- Cyclomatic complexity 10 (limit 10) — skills/quality-report/scripts/function_metrics.mjs:58 `sourceFiles`

## Top recommendations

1. No change is necessary now.
2. Watch `sourceFiles` in `function_metrics.mjs`: it is exactly at the complexity limit, so one more branch puts it over.
