---
description: Use for React Query hooks and cache operations
globs:
  - "**/*.{ts,tsx}"
alwaysApply: false
---
# React Query Rules

## Inline string-array query keys only

Query keys must be array literals with hard-coded string segments. Dynamic values allowed only as trailing items.

Do not create query key constants, helper functions, or cross-file key builders.

```ts
// ❌
const TASK_KEY = ['dashboard', 'item'] as const;
const getTaskKey = (id?: string) => [...TASK_KEY, id] as const;
useQuery({ queryKey: getTaskKey(queueId), queryFn: fetchNextTask });

// ✅
useQuery({
  queryKey: ['dashboard', 'item', 'next', queueId],
  queryFn: fetchNextTask,
});

queryClient.invalidateQueries({
  queryKey: ['dashboard', 'item-count'],
});
```

## Serialize bigint in query keys

`bigint` is not JSON-serializable. Use `stringifyBigInt` for any key segment that is or contains `bigint`.

```ts
// ❌
useQuery({ queryKey: ['dashboard', 'itemList', request], ... });

// ✅
import { stringifyBigInt } from '@utils/stringifyBigInt';
useQuery({ queryKey: ['dashboard', 'itemList', stringifyBigInt(request)], ... });
```

Applies to protobuf fields (e.g. `seconds` as `bigint` in timestamps) and any structurally-bigint value.

## API error handling

Use the shared `getErrorMessage` helper  to extract a human-readable message from API errors. It handles `HttpError`, plain `Error`, and unknown types with a fallback.

```typescript
import { getErrorMessage } from 'utils';

try {
  await apiCall();
  showMessage({ message: t('operation.success'), type: 'success' });
} catch (error) {
  showMessage({
    message: getErrorMessage(error, t('common.unknownError')),
    type: 'error',
  });
}
```
