# The next-list run of 2026-12-22/23: its index, and a repair to the list

Session: `4af01257-1c23-4be3-8517-8a803b00312d`

## Ask

"Move N-188 and N-345 to the roadmap for now, then /work-next-list", and at the
end `/sw`. The run was over at the eleventh wrap
(`2026-1223-1241-n376-n379-n380-n213-targets-gap-end-of-run`). This doc has what
came after it, and says where to find the rest.

## What was done after the last wrap

### Ten Validate items had moved into Closed (`75df015`)

- The script that closed N-213 took an item to end at the next blank line.
  Validate has none between its items, so N-215, N-217, N-221, N-223, N-224,
  N-227, N-234, N-246, N-308 and N-312 went into Closed with it. That was
  pushed in `70b4654` and stood in the list until `75df015`. The doc of
  12:41 does not mention it.
- It showed when the final count of Validate was 13, where it should have
  been 23.
- They are back between N-212 and N-315. Every item of the list was then
  compared with the list as it was before (`28dab02`): only the six that were
  meant to change differ (N-213, N-308, N-341, N-376, N-379, N-380).
- **For a script that edits the list:** an item ends at the next `- **N-` or
  `## ` line, not at a blank line. Compare the IDs per section before and after.

### Cleanup

- The two throwaway database containers of the live suites are stopped.
- Three `dbc web` test servers were still up. Each had begun within a minute
  of a narrow browser run of this session that `go test`'s time limit ended,
  which skips the harness's cleanup. Those three were stopped by process id.

## The run

35 items closed: N-347 to N-377, N-378 to N-380 (raised on the way), and N-213
from Validate. N-188 and N-345 are in the Roadmap (`e391d18`).

| session doc | items |
|---|---|
| `2026-1222-1315-n347-n349-n351-n353-uiux-phase-1` | N-347, N-348, N-349, N-351, N-352, N-353 |
| `2026-1222-1337-n350-n377-n354-tabs-info-line-connection-mark` | N-350, N-377, N-354 |
| `2026-1222-1421-n355-n356-n357-read-only-ask-first-real-transaction` | N-355, N-356, N-357 |
| `2026-1222-1518-n358-n378-n359-command-table-palette-toolbar` | N-358, N-378, N-359 |
| `2026-1222-1544-n374-n373-n375-small-windows-log-fold-plan-header` | N-374, N-373, N-375 |
| `2026-1222-1605-n360-n361-n362-quiet-line-first-run-panes-by-key` | N-360, N-361, N-362 |
| `2026-1223-1052-n363-n364-n365-rest-filter-totals` | N-363, N-364, N-365 |
| `2026-1223-1126-n367-n366-n368-column-types-copy-as-sql-zoom` | N-367, N-366, N-368 |
| `2026-1223-1152-n369-n370-sidebar-columns-error-marks` | N-369, N-370 |
| `2026-1223-1221-n371-n372-parameters-history` | N-371, N-372 |
| `2026-1223-1241-n376-n379-n380-n213-targets-gap-end-of-run` | N-376, N-379, N-380, N-213 |

## Still unchecked

- Most of the new web screens in the light theme.
- Safari and `dbc.app`: the new web work was only run in headless Chrome.
- The browser and terminal suites under `-race`.
- The live suites after N-380, which touches no database code.

Validate holds 23 items, nearly all checks by hand. N-106 (completion on the
real ProdDr connection) is the only one of high value.

## Tests

None were run for this doc: only the list changed since `70b4654`, whose full
check passed.

## Next

Closed: None. Declined: None. Raised: None.
Deferred: None. Promoted: None. Moved: None.
Updated: None. Full list: `ai_docs/todo/next-list.md`.
