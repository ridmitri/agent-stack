# Frontend Functionality Assessment Pattern

Assess what users can do in the app by tracing mounted routes to rendered screens, then tracing interactive elements to their actual effects.

Do not infer product behavior from component names alone. Every feature, scenario, and capability must cite code evidence. If evidence is incomplete, mark the item as `unknown`, `not found`, or `inferred`.

## Core Question

Answer:

> What can a user do with this frontend app?

Use this evidence chain:

1. Mounted route
2. Rendered page or layout
3. Visible interactive element
4. Handler or navigation target
5. State change, backend call, file action, or UI transition
6. Conditions: auth, role, permission, feature flag, disabled state, data presence

Report a user capability only when the effect is traceable.

## Discovery Order

1. Identify framework, router, build system, and UI libraries from `package.json` and config files.
2. Find actual routing entry points:
   - React Router route objects
   - Remix route files
   - Next.js `app` or `pages`
   - TanStack Router definitions
   - custom route registries
   - navigation config that maps to mounted routes
3. Build a route map from mounted routes only.
4. For each route, trace the rendered component tree far enough to identify page-level behavior.
5. Extract interactive affordances from rendered routes, dialogs, drawers, menus, tables, toolbars, forms, and shared components used by those routes.
6. Trace each affordance to its effect.
7. Group route-level capabilities into product features.
8. Convert product features into user scenarios.
9. Map API, data, permission, feature flag, and state dependencies.
10. List unknowns, dead ends, and validation gaps.

## Route Evidence

For every mounted route, capture:

- path or route id
- parent layout
- rendered page component
- route loader/action/data dependency, if present
- auth guard or permission guard
- feature flag gate
- navigation source, if discoverable
- empty, loading, error, and forbidden states
- code references

Ignore unmounted pages and unused components unless they are relevant as dead code or uncertain evidence.

## Interactive Affordance Evidence

Inspect user-facing interactive elements:

- `button`
- `a`
- router `Link` / `NavLink`
- `IconButton`
- `MenuItem`
- tabs
- table row actions
- toolbar actions
- context menu actions
- submit buttons
- inputs
- selects
- checkboxes
- switches
- radio groups
- sliders
- upload controls
- drag/drop zones
- map/chart/canvas controls
- custom interactive components

For each affordance, capture:

- route where it appears
- component where it is rendered
- visible label, `aria-label`, title, tooltip, icon name, or i18n key
- type of element
- hidden or disabled condition
- handler name
- navigation target, if any
- mutation/query/API call, if any
- local state change, if any
- modal, drawer, menu, tab, filter, or view transition, if any
- file upload/download/export/import behavior, if any
- code references
- confidence level

Do not report an affordance as a user capability unless at least one effect is identified:

- navigation
- modal/drawer/menu opening
- form submission
- filter/sort/search/pagination change
- local state change that changes visible behavior
- backend query or mutation
- file upload
- file download/export
- print/share/copy action
- map/chart/viewer interaction
- permission or feature flag change in visible UI

## Effect Classification

Classify each traced action as one of:

- `navigate`
- `open-ui`
- `close-ui`
- `create`
- `read`
- `update`
- `delete`
- `submit`
- `filter`
- `sort`
- `search`
- `paginate`
- `select`
- `upload`
- `download`
- `export`
- `import`
- `copy`
- `print`
- `toggle`
- `configure`
- `view-mode`
- `map-action`
- `chart-action`
- `media-action`
- `unknown`

Use `unknown` only when the element is clearly interactive but the effect cannot be traced.

## Product Feature Extraction

Group capabilities into features by user goal, not by component folder.

Good feature names:

- Manage users
- Review item details
- Filter a data list
- Export data
- Configure account settings
- Upload files

Weak feature names:

- Dashboard component
- Common table
- Settings page
- Button actions

Each feature must include:

- product area
- routes
- main components
- user capabilities
- backend/data dependencies
- permissions or feature flags
- primary states
- supporting code evidence
- confidence: `high`, `medium`, or `low`

Confidence rules:

- `high`: mounted route and effects are traced to handlers/API/state.
- `medium`: mounted UI is clear, but some effects or conditions are indirect.
- `low`: behavior is inferred from naming, i18n, tests, mocks, or partial references.

## User Scenario Extraction

Create scenarios from confirmed features.

Each scenario must include:

- scenario name
- user goal
- entry route
- preconditions
- main flow
- alternative states
- result
- supporting code references
- confidence
- open questions

Use concrete user actions. Avoid generic summaries.

Good:

```md
Scenario: User exports filtered list data

Entry route:
- `/items`

Preconditions:
- user is authenticated
- list data has loaded

Flow:
1. User opens the list page.
2. User filters the table.
3. User clicks the export action.
4. App calls the export endpoint and downloads a file.

Evidence:
- `src/routes/items.tsx`
- `src/features/items/ItemTable.tsx`
- `src/features/items/useExportItemsMutation.ts`

Confidence: high
```

Weak:

```md
The app lets users manage data.
```

## Required Output Tables

### Route Map

```md
| Route | Page/Layout | Guards | Data Dependencies | Main Capabilities | Evidence | Confidence |
|---|---|---|---|---|---|---|
```

### Route-Affordance Matrix

```md
| Route | Component | Element | Label/Icon | Condition | Handler/Target | Effect | Evidence | Confidence |
|---|---|---|---|---|---|---|---|---|
```

### Feature Inventory

```md
| Product Area | Feature | Routes | Capabilities | Dependencies | Guards/Flags | Evidence | Confidence |
|---|---|---|---|---|---|---|---|
```

### User Scenario Catalog

```md
| Scenario | Entry Route | Preconditions | User Flow Summary | Result | Evidence | Confidence |
|---|---|---|---|---|---|---|
```

### API/Data Dependency Map

```md
| Feature | Query/Mutation/API | Method/Operation | Data Used | Trigger | Evidence |
|---|---|---|---|---|---|
```

### Access Control Matrix

```md
| Route/Feature | Auth Required | Permission/Role | Feature Flag | Hidden/Disabled Behavior | Evidence |
|---|---|---|---|---|---|
```

Use `not found` when access control is not present or not discoverable.

## Code Search Targets

Search for routing:

- `createBrowserRouter`
- `RouterProvider`
- `Routes`
- `Route`
- `createFileRoute`
- `createRoute`
- `router`
- `routes`
- `loader`
- `action`
- `redirect`
- `NavLink`
- `Link`
- `href`
- `to=`

Search for interaction:

- `onClick`
- `onSubmit`
- `onChange`
- `onSelect`
- `onOpen`
- `onClose`
- `onConfirm`
- `onDelete`
- `onSave`
- `handle`
- `Button`
- `IconButton`
- `MenuItem`
- `Dialog`
- `Drawer`
- `Popover`
- `Menu`
- `Tooltip`
- `DataGrid`
- `Table`
- `form`
- `input`
- `select`

Search for data and effects:

- `useQuery`
- `useMutation`
- `queryFn`
- `mutationFn`
- `fetch`
- `axios`
- `graphql`
- `gql`
- `client.query`
- `client.mutate`
- `invalidateQueries`
- `setQueryData`
- `download`
- `export`
- `upload`
- `FormData`
- `Blob`
- `URL.createObjectURL`

Search for gates:

- `permission`
- `permissions`
- `role`
- `roles`
- `can`
- `cannot`
- `isAllowed`
- `authorize`
- `auth`
- `featureFlag`
- `flags`
- `enabled`
- `disabled`
- `hidden`

## Shared Component Rule

Shared components produce false positives.

Count an interaction only if the component is reachable from:

- a mounted route
- a mounted layout
- a dialog/drawer/menu opened from a mounted route
- a table/action renderer used by a mounted route
- a provider that affects visible user behavior

If reachability is unclear, mark it `low` confidence or exclude it.

## Tests, Stories, Mocks, And I18n

Use tests, stories, mocks, and translation keys as supporting evidence only.

They can reveal:

- labels
- expected flows
- edge cases
- role variants
- hidden states
- backend contracts

They cannot prove a production feature exists unless linked to mounted app code.

## Runtime Validation

If the app can run, validate the static findings in a browser.

Check:

- route renders
- navigation works
- main actions are visible
- dialogs/drawers/menus open
- forms expose expected fields
- empty/loading/error states appear where relevant
- role or feature-flag differences are visible if test accounts or mocks exist

Capture screenshots only when useful for evidence. Do not replace code evidence with screenshots.

## Reporting Rules

- Cite files and line numbers for important claims.
- Separate facts from inference.
- Prefer `not found` over speculation.
- Keep product language concrete and user-centered.
- Do not describe implementation internals as product features unless they create user-visible behavior.
- Do not include every low-level control if it does not change meaningful user capability.
- Consolidate repeated affordances into feature-level capabilities after evidence is collected.
- Surface gaps: unreachable routes, unknown permissions, unclear API effects, disabled actions without explanation, dead-looking UI.

## Final Report Shape

```md
# Frontend Functionality Assessment

## Summary

## Route Map

## Product Areas

## Feature Inventory

## User Scenarios

## Route-Affordance Matrix

## API And Data Dependencies

## Access Control And Feature Flags

## States And Edge Cases

## Unknowns And Risks

## Suggested Validation Steps
```
