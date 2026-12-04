# Interactive UX verification with disposable internal previews

Execute focused browser verification of a frontend change through an internal development page that mounts the real production components. Give the agent and reviewer a short, repeatable path to the exact behavior being changed, even when the surrounding application journey is incomplete.

Use this reference when a workflow or user asks to prepare or execute interactive UX checks with an available Playwright CLI or equivalent browser automation. This optional capability is not bundled; discover the installed CLI's public `--help` and stop if no suitable browser tool is available. Do not load a companion skill or install tools as part of this reference. For a human checklist without browser execution, use [testing_fe.md](testing_fe.md). For repository test/lint/build commands, use [checks.md](checks.md).

## Outcome and boundaries

- Render actual feature components and their relevant production composition, not a wireframe or a second implementation of the feature.
- Make each behavior directly reachable at a development URL such as `/internal/<task>`. Reuse the app layout as a shell when it helps assess the real placement and dimensions.
- Keep task previews, fixtures, local API handlers/adapters, request recording, scenario controls, temporary browser scripts, and their setup/cleanup inside the app's ignored `pages.client/internal/<task>/` directory, or the repository's established equivalent.
- Keep durable production component contracts, shared domain logic, and `data-testid` identifiers in their normal source owners. Components must work through the same public contract in production and verification.
- Dispose the task preview after merge. This workflow does not require persistent stories, a new scenario framework, or an additional permanent integration-test suite. Retain only regression tests justified by the production change and repository policy.
- Work within the requested task or workflow step. Browser feedback is not permission to implement every pending feature, rewrite unrelated architecture, change authentication, publish tickets, or deploy.
- Do not edit workflow metadata or add a mandatory human approval gate unless the user or dispatched workflow explicitly asks for it. Update only the plan/checklist state this execution owns, after its acceptance criteria are met.

## 1. Establish the verification target

Read the applicable repository instructions, current task/iteration specification, active plan, workflow record, and relevant implementation/check evidence. Then inspect actual affected source.

Confirm the source checkout/worktree separately from the task artifact directory: metadata, older plan paths, and source may point to different locations. Run the preview against the checkout being modified, not another worktree with a similar branch name.

Build a source-grounded inventory. Use one top-level item per feature, with nested fields:

- **Feature / acceptance criterion:** the behavior and observable result.
  - **Owners:** exact file paths, exported components, hooks, helpers, and composition root responsible for it.
  - **Dependencies:** identity/project context, parent components, providers, query cache, API operations, feature flags, permission decisions, rendering resources, and refresh/event paths actually used.
  - **Readiness:** implemented, partly implemented, absent, or externally blocked, based on source. A completed workflow checkbox or an existing test file does not establish runtime correctness.
  - **Visual entry:** the smallest real component composition that shows the behavior without unrelated navigation.
  - **Connected journey:** the actual component-to-component transition and persistence/refresh effect to verify.
  - **Verification boundary:** controlled presentation, local API contract, or live backend.
  - **Selectors / evidence:** existing and required stable identifiers, expected requests, and useful visual captures.

Trace callbacks and state ownership through the whole composition. A child that works alone may still fail because its parent drops a callback, supplies the wrong identity, closes too early, loses dirty state, or never refreshes its consumers.

If requested, write `verification_plan.md` in the task folder before implementation. Define the landing strategy before its execution checklist. Mark existing versus proposed components/contracts explicitly, and put decoupling or contract repairs before dependent browser journeys.

Do not depend on a full end-to-end journey merely to inspect an editor, card, list, or dialog. Conversely, do not call an isolated component render proof of the full journey.

## 2. State what each check establishes

- **Controlled presentation:** real components receive deterministic props or generated records seeded into a fresh local cache. This verifies visible states, accessibility, layout, and local interactions. It does not verify fetching, payload serialization, backend persistence, or cache invalidation/refetch.
- **Local contract-backed integration:** real containers, hooks, clients, mutation handlers, and query cache run against a task-local contract-compatible API adapter. This verifies the frontend workflow and its use of the modeled contract. It does not prove that a deployed backend implements that contract correctly.
- **Live integration:** the real application uses an identified deployed environment with authorized test data. This verifies the observed service behavior and refresh path for that environment and case. A local handler that imitates a rejection cannot prove the real service's authorization or topology rules.

Use only the boundaries needed for the current acceptance criteria. Start with the smallest useful one and add the connected path where the change crosses components or data boundaries. Do not require all three for a visual-only change.

Record the boundary beside every result. Never turn a seeded-cache screenshot or local mock success into a live end-to-end pass.

## 3. Use one production component contract

Prefer existing props, callbacks, query hooks, and contexts. Introduce a narrow production seam only when an actual hidden dependency or broken contract prevents meaningful verification.

The useful separation is:

```text
Production page                          Disposable internal page
       |                                           |
Real production composition <----------- same components/contracts
       |                                           |
Production runtime adapter               Task-local runtime adapter
       |                                           |
Real service                             Controlled data or local API
```

- **Identity:** supply explicit persisted entity kind, ID, and owning project/tenant as required. Distinguish unsaved/create targets. Display labels, row indices, feature discriminators, and backing geometry IDs are not substitutes for entity identity.
- **Read state:** distinguish loading, known empty, known values, and unavailable/error. Keep partly resolved labels or incomplete catalogs separate from an empty association set. If stale values remain visible during refresh, define that behavior rather than implying they are fresh.
- **Commands:** document inputs, pending/error behavior, successful output, and which owner updates state, invalidates caches, closes the UI, or navigates. Distinguish ordinary Save from save-before-opening-another-dialog when their lifecycle differs.
- **Capabilities:** use the production permission/readiness model for editable, read-only, disabled, and blocked states. A preview must not independently invent eligibility rules.
- **Dirty and persisted state:** keep unsaved form values separate from authoritative persisted identity/baseline or geometry. Background refresh or a secondary command must not silently reset unrelated edits.
- **Dependencies:** choose runtime adapters at the page/provider boundary. Do not thread test transport props through every field or add conditional hook implementations.

No feature component should inspect `/internal`, import fixtures, read a playground environment flag, or branch on `isTest`/`mockMode`. Do not create a testing-only event bus, duplicate query cache, alternate save path, or a production `window.__test__` API.

Useful limited extractions include a shared state resolver used by several metadata surfaces, a controlled view with explicit inputs, a bounded read coordinator, or an existing transport provider accepting a typed value. Avoid broad abstractions whose only purpose is making a screenshot possible.

## 4. Keep routing and providers correct

Use the app's established internal entry. An ignored file remains visible to TypeScript and the bundler when imported; Git ignore rules do not make a route discoverable or exclude code from a production bundle.

- Keep the optional-file bootstrap at the existing routing/error composition boundary. Put task discovery, preview selection, fixtures, and adapters inside `internal/`.
- In development, opening `/internal/<task>` must retain that pathname and reach the intended preview directly. Preserve query/fragment state needed by the feature.
- If a 404 boundary is the entry mechanism, inspect the current pathname there. Do not redirect to `/error/404` and render the preview based on old navigation state: `/error/404` must always mean the ordinary error page.
- Production internal paths must follow the normal not-found behavior, without preview content or development help. Similar prefixes such as `/internal-other` must not match accidentally.
- Missing or removed ignored entry files must not break a clean checkout or build. An optional glob/discovery mechanism must tolerate zero matches; a required static import of a deleted ignored module will not.
- A development rendering guard does not guarantee bundle exclusion. Remove disposable content before the final clean production build/handoff, or use the repository's established build-time exclusion if it has one.

Trace the actual rendered provider tree. A root ErrorBoundary can replace the normal root component, bypassing its theme, localization, snackbar, URL, query, authentication, and domain-state providers. Do not assume those providers are inherited merely because the normal app uses them.

Mount the minimal existing production providers required by the preview at its composition boundary. Fix genuine normal-error-page provider defects at the existing root/error boundary. Keep scenario data, authentication setup for the local adapter, and feature-specific providers inside the internal task directory.

Check client/server boundaries too. In an app with `.client` modules, a server-side route/error render may see undefined client-only exports. Use the established client-hydration mechanism before rendering them. Verify a hard URL load as well as in-app navigation; a component unit test with mocked theme/router providers will not establish this boundary.

Do not invent fake credentials, globally disable authorization, or change production authentication to make the preview load. Use existing authorized development authentication or an explicitly supplied local runtime adapter. A local capability fixture demonstrates UI behavior only, not real access control.

## 5. Build the smallest useful internal page

Example layout; names are illustrative, not required files:

```text
app/pages.client/internal/
  index.tsx                    # existing local discovery/entry
  <task>/
    page.tsx                   # real feature composition and direct entry
    runtime.tsx                # local providers and session lifetime
    fixtures.ts                # generated, coherent input records
    api.ts                     # only if connected API behavior is needed
    browser-check.js           # optional disposable CLI assertions
```

- Start at the feature state under review: selected item, open editor, populated list, or other relevant entry. Use production interaction callbacks after that entry point.
- Use the actual parent composition that owns the behavior. For dialog integration, mount the real dialog/panel/editor chain rather than reconstructing its footer and save sequence in the preview.
- Add a small number of meaningful choices: representative input/state, reset, and failure/delay when needed. Keep harness controls outside the product surface so they do not distort the UX being assessed.
- Reuse the app layout shell when panel placement, scrolling, resizing, or responsive behavior matters. A full map/workspace/authenticated page is unnecessary for a standalone form unless it owns behavior being verified.
- State which parts are controlled. A cached/generated-data preview should say that it does not verify API persistence. Keep such explanations in the temporary harness, not production components.
- Give every session a fresh query client and isolated domain/session state. All connected children within that session share the same instance. Reset data and caches together; do not mask isolation failures by forcing global reloads.
- Own timers, listeners, streams, subscriptions, map instances, handlers, and request recording. Dispose them on unmount, navigation, and HMR. Cancel or ignore late responses from an old target/project/session.

Implement only the behavior needed to verify the assigned scope. An absent future feature is a readiness finding, not a reason to implement the rest of the plan in this step.

## 6. Model API behavior without creating inconsistent data

For local connected verification, define the operations the real frontend calls. Reuse generated API types and clients where the repository provides them. Do not hand-rewrite their contracts or invent an endpoint to fit the preview.

For each required operation, record:

- Request identity/project, parameters, optional-field semantics, pagination/filter behavior, and actual response type.
- Success, pending, not-found, permission/error, and refresh behavior relevant to the feature.
- Persisted state affected by a mutation and which later reads/events must reflect it.
- Unknown or deployment-dependent semantics that the local adapter cannot establish.

Use one deterministic fixture graph for related detail, catalog, list, hierarchy, and feature data. A successful write updates that graph once; all subsequent reads/projections derive from it. A rejected write leaves it unchanged. Unknown IDs return not-found rather than an arbitrary first record.

Use generated request/response creation and JSON conversion at the correct transport boundary. Generated codecs may default omitted repeated/scalar fields, erasing presence information. Type safety alone does not prove that omitted, empty, false, unknown, and failed-read states are semantically distinguishable. Verify the actual contract before relying on those distinctions; do not invent a mock field and present it as deployed behavior.

Prefer an existing typed transport injection seam when it keeps the adapter and lifecycle local. If MSW or browser request interception is more appropriate, use task-scoped handlers/origin and explicit teardown. Do not register task handlers in the global application mock registry or change shared environment flags to activate one preview.

Block unexpected task requests from reaching live services. Allow only known infrastructure traffic needed by the harness, such as local modules/assets and deliberately used authentication. Record enough request evidence to verify operation order, relevant payload fields, identity, and outcome without dumping tokens, cookies, or unrelated sensitive data.

Do not blindly implement every endpoint in the application. Add only dependencies invoked by the real mounted composition, and make unexpected calls visible.

For mutation verification, compare observed requests with independent expected inputs/results from the acceptance criteria. A mock that accepts any body and returns success can conceal a broken frontend. Include follow-up reads/consumer views when refresh convergence is part of the change.

Treat successful mutation followed by failed refresh as two different outcomes. Do not replay a create, erase successful local state, or report the write as rejected simply because a subsequent read failed.

## 7. Add durable selectors to real controls

Keep stable `data-testid` identifiers in production source so the same queries work with Vitest, Playwright, the internal preview, and the production runtime.

- Retain existing identifiers unless changing them is part of the task. Add only missing identifiers needed for stable queries.
- Use feature/action names, not task IDs, translated labels, CSS classes, array indices, or fixture names.
- Put surface IDs on the real dialog/card/list root and control IDs on the actual button, input, or checkbox. With MUI, use the supported input slot so an input query targets the native input rather than its wrapper.
- For repeated options/rows, use stable entity identity attributes such as `data-entity-id`, `data-entity-kind`, and project identity where necessary. Distinct entities can have identical display labels.
- Scope queries to the relevant surface. MUI dialogs and popovers can be portaled outside the invoking component's DOM subtree; query the actual portal root.
- Prefer accessible role/name queries when they express the behavior clearly. Test IDs support durability; they do not replace assertions about accessible names, checked/disabled/expanded/busy state, focus, or keyboard operation.
- Expose domain state only when it follows the actual production state. Do not add a hidden testing-only state mirror to make assertions easier.

For WebGL/canvas content, a feature is not a DOM element and cannot receive a meaningful DOM test ID. Use stable source/layer/feature identities and the real renderer/picking pipeline. The internal composition can hold the real renderer reference for inspection; do not add hidden fake feature buttons or a parallel production picking API.

## 8. Run Playwright CLI against the preview

Use the installed `playwright-cli`, or an already installed local equivalent. Check `--help` for commands/options as needed; do not assume an API test runner and the interactive CLI are interchangeable. Do not install tooling globally or modify dependencies just because a preferred executable is missing without considering the task's scope and environment rules.

First identify the running local server, its working directory, and its runtime version. Respect host/port and authentication constraints established by the supplied project instructions or application configuration; do not assume a particular product, hostname, or port.

Reuse a healthy server for the correct checkout. Do not kill someone else's server to free a port. If a production build needs a separate preview, start a task-owned process on an available port and stop only that process afterward.

Keep browser profiles, CLI output, socket/temp files, and screenshots in permitted task/workspace locations. Use a named browser session so cleanup is scoped. From the task artifact directory, a typical sequence is:

```sh
playwright-cli -s=ux-task open http://127.0.0.1:3000/internal/example --browser=chrome
playwright-cli -s=ux-task snapshot
playwright-cli -s=ux-task click "getByTestId('example-open-editor')"
playwright-cli -s=ux-task snapshot
playwright-cli -s=ux-task console warning
playwright-cli -s=ux-task requests
```

Use snapshot refs for exploration. For repeatable checks, prefer stable locators and `run-code --filename=<internal-task-script>` so complex quoting and multiline code do not live in shell arguments. The script is a function expression receiving `page`; imports/`require` and Playwright Test's `expect` are not automatically available in that CLI execution context.

Example assertion style, to adapt to the actual component contract:

```javascript
async (page) => {
  const errors = [];
  const onPageError = (error) => errors.push(error.message);
  page.on('pageerror', onPageError);

  try {
    await page.goto('http://127.0.0.1:3000/internal/example');
    await page.getByTestId('example-open-editor').click();
    const dialog = page.getByTestId('example-editor-dialog');
    await dialog.waitFor({ state: 'visible' });

    const save = dialog.getByTestId('example-save');
    if (!(await save.isDisabled())) throw new Error('Clean form unexpectedly allows Save');
    await dialog.getByTestId('example-name').fill('Changed value');
    await page.waitForFunction(() => {
      const button = document.querySelector('[data-testid="example-save"]');
      return button instanceof HTMLButtonElement && !button.disabled;
    });

    await dialog.screenshot({ path: 'editor-dirty.png', animations: 'disabled' });
    await dialog.getByTestId('example-cancel').click();
    await dialog.waitFor({ state: 'hidden' });
    if (errors.length) throw new Error(JSON.stringify(errors));

    return {
      passed: ['Clean Save disabled', 'Editing enables Save', 'Cancel closes'],
      browserExceptions: errors.length,
      boundary: 'controlled presentation',
    };
  } finally {
    page.off('pageerror', onPageError);
  }
}
```

The example proves presentation transitions only. A Save/cancel persistence check additionally needs the modeled/live mutation request, stored result, and subsequent consumer state to match the expected contract.

Run and preserve the explicit result:

```sh
playwright-cli -s=ux-task run-code --filename="<APP_ROOT>/pages.client/internal/example/browser-check.js"
```

Return a structured result rather than relying on `console.log` inside `run-code`. Inspect `### Result`, `### Error`, and relevant logs: a CLI wrapper's process exit status alone is insufficient evidence that every assertion ran and passed. Report completed assertions and failures, not just “browser opened.”

Wait for observable readiness: visible dialog/field, enabled control, expected request completion, refreshed label, or renderer state. Avoid arbitrary sleeps, especially around hydration and transitions. If an assertion races a state update, poll the actual condition instead of weakening the assertion.

Choose the intended locale/viewport at session setup and record them. Do not globally alter the user's browser state. Keep accessible assertions meaningful even when IDs avoid translated-text instability.

## 9. Verify the interactions the change owns

Select applicable cases from the actual feature and acceptance criteria. Do not turn this into a requirement to test every state for every minor change.

- **Task clarity:** the entry action, title, current target, primary action, and resulting state match the user's intent. A user can tell what is editable, why an action is unavailable, whether a write completed, and what to do after a failure. A clickable control is not sufficient evidence of a usable flow.
- **Initial/read states:** loading, known empty, populated, partly unresolved, denied/error, and retry; do not classify unavailable as empty.
- **Editing:** clean/dirty controls, validation, read-only/blocked behavior, keyboard/focus, long content, scrolling, and the relevant responsive layout. Check field-level messages and correction without losing entered data.
- **Dialog/overlay behavior:** focus enters the intended control, keyboard navigation remains usable, Escape/backdrop dismissal follows the intended dirty/pending policy, and focus returns sensibly on close. Check portals, stacking, clipped menus, and whether important actions remain reachable with a scrolled or narrow panel.
- **Submission:** correct payload/identity, pending controls, duplicate-click prevention, successful completion effect, rejection retaining user input, and retry.
- **Multi-step integration:** save-before-open, persisted identity adoption, nested-dialog cancellation, ordinary Save versus secondary action, and no duplicate create after partial success.
- **Propagation:** the real detail/card/list/hierarchy or other affected consumer converges after mutation. Do not reopen, pan, reload, or reseed the cache to hide broken refresh unless that is the intended production behavior.
- **Isolation/lifecycle:** switch target/project while reads are pending; leave/reenter/reset; ensure no old data, late updates, listeners, handlers, or credentials leak into another session.
- **Collection behavior:** pagination completeness, duplicate labels with distinct IDs, closed/unavailable options, search/selection preservation, and bounded visible/expanded-row reads when relevant.
- **Rendering behavior:** for map/canvas changes, verify actual geometry, layers, styles, selection/hover, and picking across relevant zoom/visibility states. HTML filter controls and expression unit tests alone do not prove rendered interaction parity.
- **Visual readability:** inspect the actual settled view for clipped labels, indistinguishable statuses, misleading disabled styling, obscured feedback, and actions placed outside the expected surface. Follow the repository's design/component-library rules; do not redesign the product just to build the harness.
- **Routes/runtime:** hard-load the internal URL, in-app navigation, ordinary `/error/404`, similar nonmatching prefixes, and production internal behavior. After disposable files are removed, verify the committed app still builds.

Express each journey as entry state → user actions → visible result → request/state result → boundary/limitations. A useful connected journey usually crosses the actual parent/child and data lifecycle, not a long chain of unrelated navigation steps.

## 10. Inspect visual evidence and runtime errors

Use snapshots for structure and accessible controls. Capture screenshots when they substantiate visual behavior such as read-only versus editable layout, popup/footer placement, clipping, legend parity, or selection styling.

Disable finite CSS animations for stable captures or wait for the real transition to finish. A screenshot taken during a dialog fade can look translucent or expose the page underneath even when the settled UI is correct. Inspect the image; a successful screenshot command does not establish a usable result.

Capture the relevant surface and enough surrounding context to judge the integration. Avoid unnecessary full-page dumps, duplicate captures, or screens containing credentials/private data. Store outputs in the task artifact directory with descriptive names.

Collect JavaScript page exceptions and relevant console/network errors. Expected HTTP not-found responses for an unmatched internal development path are different from rendering exceptions. Classify them rather than either ignoring all console errors or failing solely on an expected document 404.

Distinguish error-page content from HTTP status. A static SPA preview may serve its fallback with HTTP 200 while the application displays 404. State exactly what was verified; assert the server status separately when hosting behavior is part of the task.

## 11. Run source checks and handle failures proportionately

Use the repository's supported runtime and package manager. Run focused meaningful tests for the contracts/state transitions changed, then the required lint/typecheck/build checks appropriate to the scope. Re-run checks after material fixes that could invalidate earlier results.

- Fix failures caused by the current change within the assigned scope.
- Separate existing or unrelated failures from changed-file findings using concrete diagnostics/evidence. Do not claim a clean whole-project typecheck when it exits nonzero merely because the changed files have no diagnostics.
- A browser pass does not establish TypeScript correctness; a build may transpile code while a separate typecheck fails. Record both.
- A global test setup may mock the transport or another dependency. Connected checks must use the real path or explicitly remove the relevant test-level mock; otherwise label them component/state tests.
- Resolve contract mismatches in the owning production component. Do not patch the harness to ignore a dropped callback, manufacture Save readiness, replace a failing child, or fake a successful refresh.
- Do not expand into unrelated remediation or implement later feature tasks merely to make a broad suite green. Record the exact remaining blocker and which acceptance criteria it affects.
- Distinguish infrastructure failures from application failures. A sandbox-denied port bind, unavailable renderer, missing authorized environment, or unsupported runtime must not be reported as a passed UX check.

For backend-contract gaps, keep unsupported semantics explicitly blocked. Generated typing proves shape, not deployed availability, authorization, concurrency, or domain safeguards. Do not manufacture missing service behavior in a local adapter and mark the deployment ready.

## 12. Evidence, completion, and disposal

Write the declared execution artifact in the task folder. If no filename was assigned, use a clear phase-specific name such as `ux_checks_<phase>.md`. Keep the execution report distinct from a proposed verification plan and from the human checklist produced by `testing_fe.md`.

Use top-level records with nested fields rather than a large status table. Include:

- **Scope:** task/phase, source checkout and revision/worktree state where permitted, specification/plan, actual features/components changed, and pending work not executed.
- **Entry/setup:** exact internal URL, relevant supplied live URLs unchanged including query/fragment, locale/viewport, fixture scenario, and providers/adapters used.
- **Results:** each assertion/journey, passed/failed/blocked status, observable result, and controlled/local-contract/live boundary.
- **Contract evidence:** relevant request order/payload/result, persisted identity, cache/consumer update behavior, and unresolved API assumptions. Redact credentials.
- **Source checks:** exact commands, exit statuses, focused test counts where useful, warnings, and named remaining blockers. Do not inherit a pass from an earlier source revision.
- **Artifacts:** paths to structured CLI results, selected logs, snapshots/screenshots, and traces when they help diagnose a failure.
- **Lifecycle:** temporary page/scripts location, process/session ownership, cleanup performed, and disposal work remaining after merge.

Only mark the owned implementation/checklist item complete when its acceptance criteria are satisfied and its required evidence exists. If unrelated whole-project failures remain, state the narrower verified result explicitly. If a required criterion is blocked, leave the item incomplete and identify the dependency.

Leave a working internal URL for the user's review when useful. Close task-owned browser sessions and temporary production previews when finished; detach rather than close a user's attached browser. Do not use global close-all/kill-all operations or stop the user's development server.

After merge, delete the disposable task page, data, adapters, handlers, and browser scripts; remove any temporary registration outside the ignored folder; verify the app builds without those files and production internal routes remain ordinary not-found pages. Keep production contracts, shared logic, accessibility, durable IDs, and justified regression coverage. Retain or remove task artifacts according to the workspace's task-artifact convention.

Summarize the user-visible outcome, exact preview link, what passed, and material limitations. Link the evidence artifact. Do not call the feature fully integrated when only the internal presentation was verified.

## Common failure patterns from this workflow

- **Redirected URL still displays a playground:** dispatch was based on stale navigation state. Use the actual internal pathname at the existing boundary; ordinary `/error/404` remains ordinary.
- **Internal page loses styling or crashes reading theme:** a root error fallback bypassed normal providers. Repair that composition boundary, not every component.
- **Hard load fails but client navigation works:** client-only exports were rendered on the server or hydration setup differs. Exercise the real entry path.
- **A screenshot looks broken while assertions pass:** it may capture an opening transition, or assertions may cover structure only. Stabilize and inspect visual evidence.
- **A hook mock passes while the connected page fails:** callback/transport/cache/provider wiring was never executed. Mount the real composition and name the tested boundary accurately.
- **Every save reports success but labels disagree:** endpoints use independent canned responses. Derive all related reads and projections from one mutation-aware fixture store.
- **Unknown data looks unassigned:** normalization or generated decoding erased availability. Preserve/verify that distinction at the contract boundary.
- **A retry creates duplicates:** the UI failed to adopt persisted identity after a successful first step. Check create count and subsequent request identity, not only whether a dialog reopened.
- **All rows fetch immediately:** DOM-mounted is being treated as viewport-visible. Measure requested identities and concurrency; verify actual expansion/visibility semantics.
- **Playwright socket startup fails on macOS:** a deeply nested socket/temp path may exceed the Unix socket length limit. Use a short task-owned directory inside the permitted workspace for the supported daemon/temp overrides; do not assume an address-in-use message means another browser should be killed.
- **Local server connection fails under sandboxing:** determine whether access/binding is denied before starting duplicates. Use the environment's authorized escalation path when needed and explain an actual rejection; do not infer a product defect.
- **The tool ran but no assertions are recorded:** require an explicit structured completion result and inspect errors. A zero exit status, open browser, or captured image alone is not a verification pass.

## Persist verification for replay

After successful interactive verification:

- Collect the Playwright code corresponding to the successfully executed user journeys.
- Consolidate it into a replayable script within the task artifacts.
- Preserve the required initial application state, interactions, assertions and evidence collection.
- Exclude exploratory actions, unsuccessful attempts and debugging operations.
- Execute the generated script to confirm that it reproduces the successful verification.

During subsequent implementation or code review iterations that do not intentionally change application behaviour, execute the existing verification script instead of repeating interactive verification.

Do not modify verification expectations merely to accommodate implementation changes.

Resume interactive verification only when replay fails, the expected behaviour changes, or the existing evidence is insufficient.
