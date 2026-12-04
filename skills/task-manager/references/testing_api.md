# Manual API testing script

Use this reference together with [the shared CLI testing guidance](testing_cli.md).
`testing_cli.md` owns shell setup, preflight, isolated fixtures, independent case
execution, failure aggregation, reruns, and safe teardown. Apply that runner
contract to API scripts; this reference supplies API-specific source analysis,
request construction, response checks, logging, and manual environment
requirements. Do not copy the shared setup or runner instructions into an API
script. Do not call a live API while generating the script, and never write
secrets or credentials into generated files.

## Inputs and contract discovery

Read these artifacts and the current implementation before writing tests:

- `.work/<task-name>/spec.md`
- `.work/<task-name>/plan.md` for initial work, or the explicit current
  `.work/<task-name>/iteration_N.md` for iteration N
- The explicit `.work/<task-name>/.meta.<task-name>.yml` path supplied in
  inputs
- Relevant available final implementation, checks, and cleanup evidence
- The applicable API contract and backend handler/query builder, if available
  in the supplied repository or explicitly identified source inputs. Stop and
  report missing contract sources rather than assuming an external repository
  path.

Derive endpoint paths, protobuf JSON field names, enum names, filters, and
expected boundaries from the contract and implementation. Do not invent fields
or behavior. Cover default and unspecified values: an omitted enum is `0`
(`*_UNSPECIFIED`), which usually means no extra filter. Check boundaries the
implementation actually uses, such as `<` versus `<=` and `TRUE`, `FALSE`, or
unspecified filter values.

Use protobuf JSON names (grpc-gateway camelCase) and string enum names, for
example `"SORT_BY_LAST_MODIFIED_AT"` and `"BOOL_FILTER_TRUE"`. Assert only what
the first response page can establish. If a fixture may fall beyond that page,
choose a source-supported sort or filter that includes it, or assert a property
of the returned page instead of a particular ID.

## Testing links and API environment

Read optional `task.testUrl` and `task.testURLs` from metadata. Include the
scalar and every list URL unchanged, including query strings and fragments, in
the script's manual header and usage notes as clickable Markdown links. If no
URL was supplied, state “No testing URL was supplied” and make obtaining a
manual testing link a human prerequisite. Never invent a link or infer
`API_URL` or `ENDPOINT_PATH` from a UI deep link; derive API request
configuration from source and explicitly authorized task context.

The generated script must be runnable with `bash` and use the shared CLI
runner. Write only the declared task-local script (`testing.sh` initially,
`testing_N.sh` for iteration N, or the distinct path declared for repeated
verification). Create `.work/<task-name>/testing_env.sh` only if it is missing;
never overwrite existing local overrides or prior testing evidence. Keep
`AUTH0_TOKEN` unset in the script. The human supplies the raw token without a
`Bearer ` prefix through the local environment file or exported environment;
the request helper adds one prefix and must never print the token. Set
non-secret defaults as overridable environment variables, including `API_URL`,
`ENDPOINT_PATH`, project/fixture IDs, and pagination values. Require an
explicitly authorized API environment before running requests.

Use `curl` and `jq` as API-specific prerequisites. Do not make live calls while
generating the script. API testing links remain separate from endpoint and
credential configuration.

## Request payloads

Use readable JSON payloads for literal values. For shell values, use `jq -cn` with typed arguments: `--arg` for strings and `--argjson` for numbers, booleans, arrays, or objects. Never interpolate shell variables into raw JSON.

For example:

```bash
# Role bindings list (generic)
PAYLOAD='{
  "options": {
    "size": 10
  },
  "query": {
    "subject": {
      "group": {
        "id": "112"
      }
    },
    "resource": {
      "project": {
        "id": "*"
      }
    }
  }
}'

curl 'https://api.example.dev/api/list' \
  -H "authorization: Bearer $AUTH0_TOKEN" \
  -H 'content-type: application/json' \
  --data-raw "$PAYLOAD" | jq .

# List group project role bindings (internal)
GROUP_ID="${GROUP_ID:-123}"
LIST_PAYLOAD='{
  "options": {
    "size": 25,
    "page": 0
  }
}'

curl "https://api.example.io/api/v1/group/${GROUP_ID}/list" \
  -H "authorization: Bearer $AUTH0_TOKEN" \
  -H 'content-type: application/json' \
  --data-raw "$LIST_PAYLOAD" | jq .
```

These snippets illustrate payload formatting, not the complete request helper or runnable suite. Use the actual contract and authorized environment; do not copy the example URLs as defaults.

Pass the completed payload as one quoted curl argument, for example
`--data "$payload"`. Format it for readable logs with `jq .` and retain the
request and response in a per-scenario log under the shared suite fixture root.
Never include the `Authorization` header or token in logs. The shared
`KEEP_TEST_FIXTURES=1` behavior can retain those logs for investigation.

## API request and assertion helpers

Add API-specific helpers to the script structure supplied by
`testing_cli.md`. Adapt the HTTP method, URL, headers, response envelope and jq
projections to the actual contract. Keep transport failure, HTTP failure and
JSON assertion failure visible to the shared case runner as a nonzero return;
do not call `exit` inside these helpers, since that would prevent the runner
from reporting other independent case failures.

An API request helper should:

- Accept the already serialized JSON payload as one argument.
- Build curl options as a Bash array so each header, URL, and payload remains a
  single argument.
- Use `--silent --show-error`, the contract's HTTP method, a content type, and
  `--write-out` to capture the HTTP status separately from the response body.
- Add `Authorization: Bearer $AUTH0_TOKEN` only when a raw token was supplied.
- Record URL, pretty-printed request JSON, HTTP status, and pretty-printed
  response JSON in the scenario's fixture directory, with no credentials.
- Return nonzero for curl transport errors, non-2xx statuses, or invalid
  response content, after printing a useful `FAIL [<case>]: ...` message to
  stderr that points to the log.
- Print only the response body on success so the caller can capture it.

Build assertion helpers from the actual response shape. For a response with an
`.items` array, `jq -e --arg item_id "$item_id" '.items | any(.[]?; .id == $item_id)'`
can check presence; use an appropriate predicate for absence or collection
properties. Have helpers return nonzero with a case-specific diagnostic rather
than terminating the whole script.

## Scenario integration

Keep one `test_<behavior>` function per API behavior and state its expected
result in a short comment. Each function should build a typed payload, call the
API request helper, check the contract-derived response, and print a concise
projection of useful returned fields. Expose one human-adjustable input per
scenario through a `TEST_<FIELD>` override where practical. In the case runner
from `testing_cli.md`, invoke API scenarios like other independent cases; a
failed request or assertion must count toward the suite's nonzero result while
allowing other independent scenarios to run.

Keep pagination-sensitive scenarios available for targeted runs, and invoke
only scenarios whose fixtures are prepared. Preserve the shared runner's
selection, status/stdout/stderr capture, pass/fail count, and final exit status.
API helpers should return failure to that runner rather than printing a final
suite-wide success message themselves.

## Output and completion

Write only the declared task-local script and create `testing_env.sh` only when
missing. Do not edit source, workflow metadata, or statuses. Never overwrite
existing environment overrides or prior iteration artifacts. Report output
paths and concise human usage notes, including every supplied testing link.
Script generation makes the script ready for human use; it does not establish
that manual checks passed.
