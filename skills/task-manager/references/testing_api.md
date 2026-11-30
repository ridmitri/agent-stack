# Manual API testing script

Create an executable bash script that a human can run against an explicitly authorized API environment. Do not call the live API while generating the script. Do not write secrets, tokens, or credentials into any generated file.

## 1. Implementation details

### Inputs

Read these artifacts and the current implementation before writing tests:

- `.work/<task-name>/spec.md`
- `.work/<task-name>/plan.md` for initial work, or the explicit current
  `.work/<task-name>/iteration_N.md` for iteration N
- The explicit `.work/<task-name>/.meta.<task-name>.yml` path supplied in inputs
- Relevant available final implementation, checks, and cleanup evidence
- The applicable API contract and backend handler/query builder, if available in
  the supplied repository or explicitly identified source inputs. Stop and report
  missing contract sources rather than assuming an external repository path.

Derive the endpoint path, JSON field names, enum names, filter matrix, and expected boundaries from that code. Do not invent fields or semantics.

### Testing links from metadata

Read optional `task.testUrl` (one URL) and `task.testURLs` (a URL list). If both
are supplied, retain the scalar and every list entry in the script's manual
header instructions and usage notes as clickable Markdown links. Preserve every
full URL exactly, including queries and fragments; angle-bracket Markdown
link destinations can preserve special characters. These links let the human
reach supplied test environments or UI fixtures; they must not be substituted
for `API_URL` or `ENDPOINT_PATH`, which remain derived from the API source and
existing configuration. Never infer an API base from a UI deep link.

If neither field supplies a URL, say “No testing URL was supplied” in the header
and usage notes and leave obtaining the missing testing link as a human
prerequisite. Do not invent a metadata testing link. Source-derived API request
configuration is separate from this missing-link prerequisite.

### Output files

Write both files into `.work/<task-name>/`:

- The declared script path: defaults are `testing.sh` for initial work and
  `testing_N.sh` for iteration N. For repeated on-demand verification use the
  distinct task-local path declared by the workflow record; never overwrite
  prior verification evidence.
- `testing_env.sh`: local, non-committed setup. Create only when missing; never
  overwrite an existing file.

The declared script must be runnable with `bash`. Use `set -euo pipefail`.

### Script shape

1. Header comment: what the change is, which fixtures the human must prepare, how to run the script, and every supplied testing link (or the missing-link prerequisite).
2. `source` `testing_env.sh` from the script directory when that file exists.
3. Shared configuration as overridable environment variables. Put non-secret defaults here (URL, project id, fixture ids, timestamps). Leave `AUTH0_TOKEN` unset in the script.
4. Helpers copied from the templates below: `preflight`, `api_request`, `write_request_log`, `assert_item_present`, `assert_item_absent`, `print_items`.
5. One function per scenario. Name it `test_<behavior>`. Put a one-line comment above it that states the expected result.
6. `main` runs preflight, then the scenarios that are valid against the first page of results.

### Scenario rules

- Cover the implemented contract, including default / unspecified values. An omitted enum is `0` (`*_UNSPECIFIED`); that is usually "no extra filter", not "exclude the optional set".
- Cover boundary cases the implementation actually uses (`<` vs `<=`, `TRUE` vs `FALSE` vs unspecified).
- Use protobuf JSON names (grpc-gateway camelCase) and string enum names (`"SORT_BY_LAST_MODIFIED_AT"`, `"BOOL_FILTER_TRUE"`).
- Build payloads with `jq -cn`. Do not embed raw JSON with unquoted shell variables.
- Each scenario may override a single input through `TEST_<FIELD>` so the human can rerun it without editing the script.
- Assert only what the first page can prove. If a fixture can fall off page 0, sort or filter so it appears, or assert a property of the page (for example "contains both assigned and unassigned items") instead of a specific id.
- Log every request and response to `.work/<task-name>/<script-stem>_<function-name>.log`.
- On failure print `FAIL [<function>]: ...` to stderr and exit 1. On success print `PASS: all <TASK_ID> API checks completed.`

### Artifact completion and report

Write only the declared task-local script and create `testing_env.sh` only if
missing. Do not edit source, workflow metadata, or statuses. Never overwrite
existing environment overrides or prior iteration artifacts.

Report the output paths and usage notes from section 3, retaining all supplied
testing links. Generation is complete when the script is ready for human use;
it does not establish that manual checks passed.

## 2. Code chunks for test calls

Copy these helpers and adapt names, paths, and jq projections to the API under test. Keep the logging and assertion pattern.

### Header, paths, and env

```bash
#!/usr/bin/env bash
# Manual API verification for <TASK_ID>: <one-line description>.
#
# Prepare fixtures described below, then:
#   <FIXTURE_ID>=... ./testing.sh
#
# Override one input without editing the script:
#   TEST_<FIELD>=<value> ./testing.sh
#
# Testing links: insert each supplied full URL as a Markdown link here.
# If absent: No testing URL was supplied; obtain it before manual verification.
# These links are not API_URL or ENDPOINT_PATH configuration.
#
# AUTH0_TOKEN is not set here. Source testing_env.sh or export it first.

set -euo pipefail

SCRIPT_DIRECTORY="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SCRIPT_NAME="$(basename "${BASH_SOURCE[0]}" .sh)"

if [[ -f "$SCRIPT_DIRECTORY/testing_env.sh" ]]; then
  # shellcheck source=/dev/null
  source "$SCRIPT_DIRECTORY/testing_env.sh"
fi

API_URL="${API_URL:?Set API_URL to the explicitly authorized API base URL}"
ENDPOINT_PATH="${ENDPOINT_PATH:?Set ENDPOINT_PATH from the API contract}"
PROJECT_ID="${PROJECT_ID:-}"
PAGE_SIZE="${PAGE_SIZE:-100}"
```

### `testing_env.sh` (create only when missing)

```bash
# Local overrides for manual API testing. Do not put this file in git.
# AUTH0_TOKEN is the raw token only; the helper adds exactly one Bearer prefix.
# Set API_URL and ENDPOINT_PATH explicitly from authorized task context.

export AUTH0_TOKEN="${AUTH0_TOKEN:-}"
export API_URL="${API_URL:?Set API_URL to the explicitly authorized API base URL}"
export ENDPOINT_PATH="${ENDPOINT_PATH:?Set ENDPOINT_PATH from the API contract}"
export PROJECT_ID="${PROJECT_ID:-}"
```

### Preflight

```bash
require_command() {
  command -v "$1" >/dev/null 2>&1 || {
    printf 'Required command is not available: %s\n' "$1" >&2
    exit 1
  }
}

require_value() {
  local name="$1"
  local value="$2"

  [[ -n "$value" ]] || {
    printf 'FAIL [preflight]: set %s before running this script.\n' "$name" >&2
    exit 1
  }
}

preflight() {
  require_command curl
  require_command jq
  require_value PROJECT_ID "$PROJECT_ID"
  # require_value each fixture id the scenarios assert on
}
```

### Request helper and request log

```bash
api_request() {
  local payload="$1"
  local test_name="${FUNCNAME[1]:-unknown}"
  local log_file="$SCRIPT_DIRECTORY/${SCRIPT_NAME}_${test_name}.log"
  local curl_output http_status response
  local curl_options=(
    --silent
    --show-error
    --request POST "$API_URL$ENDPOINT_PATH"
    --header 'Content-Type: application/json'
    --data "$payload"
    --write-out $'\n%{http_code}'
  )

  if [[ -n "${AUTH0_TOKEN:-}" ]]; then
    curl_options+=(--header "Authorization: Bearer $AUTH0_TOKEN")
  fi

  if ! curl_output="$(curl "${curl_options[@]}")"; then
    write_request_log "$log_file" "$API_URL$ENDPOINT_PATH" "$payload" '' 'request failed'
    printf 'FAIL [%s]: request failed; see %s.\n' "$test_name" "$log_file" >&2
    return 1
  fi

  http_status="${curl_output##*$'\n'}"
  response="${curl_output%$'\n'*}"
  write_request_log "$log_file" "$API_URL$ENDPOINT_PATH" "$payload" "$response" "$http_status"

  if [[ ! "$http_status" =~ ^2[0-9]{2}$ ]]; then
    printf 'FAIL [%s]: HTTP %s; see %s.\n' "$test_name" "$http_status" "$log_file" >&2
    return 1
  fi

  printf '%s' "$response"
}

write_request_log() {
  local log_file="$1"
  local url="$2"
  local payload="$3"
  local response="$4"
  local http_status="$5"

  {
    printf 'URL:\n%s\n\nrequest:\n' "$url"
    if ! jq . 2>/dev/null <<<"$payload"; then
      printf '%s\n' "$payload"
    fi
    printf '\nresponse:\nHTTP status: %s\n' "$http_status"
    if ! jq . 2>/dev/null <<<"$response"; then
      printf '%s\n' "$response"
    fi
  } > "$log_file"
}
```

Set `AUTH0_TOKEN` to the raw token without a prefix. The request helper adds exactly one `Bearer ` prefix; never print the token in logs.

### Assertions and readable output

Adapt `.items[].id` when the response envelope uses a different collection field.

```bash
assert_item_present() {
  local response="$1"
  local item_id="$2"
  local description="$3"
  local test_name="${FUNCNAME[1]:-unknown}"

  jq -e --arg item_id "$item_id" '.items | any(.[]?; .id == $item_id)' >/dev/null <<<"$response" || {
    printf 'FAIL [%s]: expected %s (%s) to be returned.\n' "$test_name" "$description" "$item_id" >&2
    exit 1
  }
}

assert_item_absent() {
  local response="$1"
  local item_id="$2"
  local description="$3"
  local test_name="${FUNCNAME[1]:-unknown}"

  jq -e --arg item_id "$item_id" '.items | all(.[]?; .id != $item_id)' >/dev/null <<<"$response" || {
    printf 'FAIL [%s]: expected %s (%s) to be excluded.\n' "$test_name" "$description" "$item_id" >&2
    exit 1
  }
}

print_items() {
  local response="$1"

  jq '{items: [.items[] | {id}], paginationInfo}' <<<"$response"
}
```

### Scenario function

Each test: build payload with `jq`, call `api_request`, assert, then `print_items`. Expose the values the human may override as `TEST_*` locals.

```bash
# <Expected result in one sentence.>
test_<behavior>() {
  local filter_value="${TEST_<FIELD>:-$DEFAULT_<FIELD>}"
  local fixture_id="${TEST_<FIXTURE>_ID:-$<FIXTURE>_ID}"
  local payload response

  payload="$(jq -cn \
    --arg project_id "$PROJECT_ID" \
    --arg filter_value "$filter_value" \
    --argjson page_size "$PAGE_SIZE" \
    '{projectIds: [$project_id], <filterField>: $filter_value, options: {pageSize: $page_size, page: 0, withPaginationInfo: true}}')"
  response="$(api_request "$payload")"
  assert_item_present "$response" "$fixture_id" 'the known fixture'
  print_items "$response"
}
```

Collection predicates use `jq -e` the same way:

```bash
jq -e 'all(.items[]?; (.assignedTo // null) == null)' >/dev/null <<<"$response" || {
  printf 'FAIL [%s]: expected every item to be unassigned.\n' "${FUNCNAME[0]}" >&2
  exit 1
}
```

### `main`

Call only the scenarios that the prepared fixtures can satisfy. Keep pagination-sensitive checks defined in the file; comment them in `main` so the human can uncomment a targeted run.

```bash
main() {
  preflight

  test_<behavior>
  # test_<pagination_sensitive_behavior>

  printf 'PASS: all <TASK_ID> API checks completed.\n'
}

main "$@"
```

## 3. How to use the manual testing script

The generating agent does not execute the script. A human uses it for manual
verification.
Include every supplied testing link in these usage notes unchanged; if absent,
state the missing-link prerequisite. Keep the links separate from API request
configuration and preserve any existing environment overrides.

1. Create or reuse fixtures named in the script header (project, boundary row, assigned/unassigned rows, or whatever the contract needs).
2. Put the raw token and authorized non-secret settings in `.work/<task-name>/testing_env.sh`. `AUTH0_TOKEN` must not include a `Bearer ` prefix; the helper adds it once.
3. From the task folder, run the whole suite, substituting the declared script
   name below when it differs from the default:

   ```bash
   chmod +x testing.sh
   ./testing.sh
   ```

4. Override one input for a targeted rerun:

   ```bash
   TEST_<FIELD>=<value> ./testing.sh
   ```

5. Inspect the log next to the script (`<script-stem>_<function>.log`). It contains URL, request body, HTTP status, and response.
6. A `FAIL [...]` line means that scenario did not match the implemented contract. Fix fixtures, pagination/sort, or the assertion; do not weaken the contract to match a bad first page.
7. A final `PASS: all <TASK_ID> API checks completed.` means every scenario `main` invoked succeeded.

Report these usage notes with the artifact paths after generation.
