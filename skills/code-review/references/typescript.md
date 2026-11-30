# TypeScript Coding Guidelines

## Always use `type`, never `interface`

```typescript
// ❌
interface User { id: string; name: string }

// ✅
type User = { id: string; name: string };
```

## Import vendor types from .d.ts as type-only

If a vendor module only ships `.d.ts`, use `import type`. For enum values, create a local const with the literal value annotated with the enum type.

```typescript
// ❌ Runtime import breaks bundlers
import { NullValue } from '@vendor/pkg/path/to/struct';

// ✅
import type { NullValue } from '@vendor/pkg/path/to/struct';
const NULL_VALUE: NullValue = 0;
```

## Import types from vendor libraries; do not recreate them

Always import types from vendor packages (MUI, protobuf clients, etc.). Never define local types that duplicate vendor signatures.

IGNORE test files, e.g. *.test.ts, *.test.tsx

```typescript
// ❌ Duplicates MUI's SxProps
type SxProps = Record<string, unknown> | ((theme: Theme) => Record<string, unknown>);

// ✅
import type { SxProps, Theme } from '@mui/material/styles';
```

## Never use `any`

Use `unknown`, generics, union types, or `Record<string, unknown>` instead.

```typescript
// ❌
function processData(data: any): any { return data.map((item: any) => item.name); }

// ✅
function processData(data: User[]): string[] { return data.map(item => item.name); }
```

### No double assertions through `unknown`

Do not use `as unknown as SomeType` to silence type errors. If a direct assertion doesn't compile, fix the source type or narrow with type guards.

```typescript
// ❌
const queueControl = control as unknown as Control<QueueFieldFormData>;

// ✅
const queueControl = control as Control<QueueFieldFormData>;
```

## Define variables close to their use

No code blocks between assignment and use. Move guards and side effects above variable definitions.

```typescript
// ❌ Variables defined too early
function processUser(userId: string) {
  const userName = users.find(u => u.id === userId)?.name;
  const userRole = roles.find(r => r.userId === userId);
  if (!userId) return null;
  if (!checkActive(userId)) return null;
  logActivity('user_check', userId);
  return { name: userName, role: userRole };
}

// ✅
function processUser(userId: string) {
  if (!userId) return null;
  if (!checkActive(userId)) return null;
  logActivity('user_check', userId);
  const userName = users.find(u => u.id === userId)?.name;
  const userRole = roles.find(r => r.userId === userId);
  return { name: userName, role: userRole };
}
```

## Avoid redundant mutable variables

If each branch produces its own value and uses it immediately, use independent branches instead of `let` + reassign.

```typescript
// ❌
let taskQueueId = selection.taskQueueId;
if (selection.queueName) {
  const created = await createQueue({ name: selection.queueName });
  taskQueueId = created.id;
}
await assignQueue({ taskQueueId: taskQueueId ?? '' });

// ✅
if (selection.taskQueueId) {
  await assignQueue({ taskQueueId: selection.taskQueueId });
} else if (selection.queueName) {
  const created = await createQueue({ name: selection.queueName });
  await assignQueue({ taskQueueId: created.id });
}
```

## Never use infinite loops

No `for (;;)` or `while (true)`. Express termination in the loop condition. If truly unavoidable, ask for confirmation first.

```typescript
// ❌
for (;;) {
  const response = await client.getTimeSeries(buildRequest({ page, pageSize })).response;
  items.push(...response.items);
  page += 1;
}

// ✅
let hasNextPage = true;
while (hasNextPage) {
  const response = await client.getTimeSeries(buildRequest({ page, pageSize })).response;
  items.push(...response.items);
  hasNextPage = response.items.length === pageSize;
  page += 1;
}
```

## Flatten nested try/catch

When the outer catch handles all errors uniformly, flatten nested try/catch into a single block.

## Avoid overcomplicated types

- Union types requiring type guards (`TypeA | TypeB` with `isTypeA()`) → unify into a single type with a boolean discriminator
- Discriminated unions with `kind` (`{ kind: 'none' } | { kind: 'existing'; id }`) → prefer flat optional fields (`{ id?: string; name?: string }`) when consumers just check individual fields

## Extract complex expressions to named variables

Chained operations, complex ternaries, and inline transformations → extract to a named variable.

```typescript
// ❌
return { data: query.data?.map(x => x.url).filter((u): u is string => !!u) || [] };

// ✅
const urls = query.data?.map(x => x.url).filter((u): u is string => !!u) || [];
return { data: urls };
```

## Never use nested ternary

Use `if/else`, early returns, or a lookup object instead.

```typescript
// ❌
const label = status === 'a' ? 'Alpha' : status === 'b' ? 'Beta' : 'Unknown';

// ✅
const LABELS: Record<string, string> = { a: 'Alpha', b: 'Beta', c: 'Gamma' };
const label = LABELS[status] ?? 'Unknown';
```

## Prefer `.at(-1)` for last array element

```typescript
// ❌
const lastItem = items[items.length - 1];

// ✅
const lastItem = items.at(-1);
```

## Prefer string constants over numeric constants

```typescript
// ❌
const LABELING_TYPE_FULL = 1;

// ✅
const LABELING_TYPE_FULL = 'LABELING_TYPE_FULL';
```

## Naming: max 4 words per identifier

Keep identifiers concise. Drop generic words (data, info, details, current, system) first. Use file/module context to reduce verbosity.

Common abbreviations: `config`, `auth`, `msg`, `img`, `calc`, `gen`.

Patterns: `isX`/`hasX`/`canX` for booleans, `verb + entity` for functions (`updateFilters`, `removePhoto`).

```typescript
// ❌
const userProfileDataForCurrentSession = getUserData();
function calculateUserAccountBalanceAfterTransactions() { }
type UserAccountVerificationStatusResponse = { status: string };

// ✅
const userData = getUserData();
function calcBalance() { }
type VerifyResponse = { status: string };
```
