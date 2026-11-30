---
description: Frontend API specific rules
globs:
  - "**/*.{ts,tsx}"
alwaysApply: false
---

# API related features

## Timestamp

Each project has an internal utility for timestamp handling. The file is usually named
`timeFormatting.ts` (or similar).
When you need to format or convert protobuf timestamps:
- Try to find the existing utility file. If it is missing, create it.
- Try to find an existing helper function. If it is missing, create it.

### Applicability
Apply this rule only when changed code:
- handles protobuf timestamp fields (`seconds`/`nanos`)
- builds API requests/responses with timestamp fields
- formats timestamps for UI, exports, or filtering

### Must Fix

1. Reuse shared time helpers from `@utils/timeFormatting` for parsing/formatting/conversion.
2. For protobuf request payloads, create timestamps via
   `timestampApi.Timestamp.fromDate(...)` or shared helper `toTimestamp(...)`.
3. Do not duplicate timestamp parsing or formatting logic in feature files when equivalent shared helpers exist.
4. Do not introduce ad-hoc protobuf timestamp model types in application code.

#### Forbidden protobuf timestamp shape in application code
```ts
type TimestampLike = {
  seconds: bigint | number | string;
  nanos: number;
} | null;
```

#### Preferred pattern
```ts
import { timestampApi } from 'api';
import { fromTimestamp, localizeTimestampApi, toIsoTimestamp, toTimestamp } from '@utils/timeFormatting';

const createdAt = timestampApi.Timestamp.fromDate(new Date());
const createdAtLabel = localizeTimestampApi(createdAt);
```

### Allowed Exceptions
- Tests and fixtures may use local timestamp-like shapes.
- Boundary adapters may use temporary local shapes only when converting external non-protobuf payloads.
- Exception code must keep conversion local and must not propagate local timestamp shape across app layers.

### Review Checklist
- [ ] No duplicate timestamp parser/formatter exists in changed app code.
- [ ] Protobuf timestamp payloads are created through `timestampApi` or `toTimestamp`.
- [ ] Shared helpers from `@utils/timeFormatting` are reused when applicable.
- [ ] Any exception is explicit and constrained to test/adapter boundaries.

## Infinite Query

Each project has an internal utility for infinite queries. The file is usually named
`usePaginationHelpers.ts` (or similar).
When you need to work with infinite queries:
- Try to find the existing utility file. If it is missing, create it.
- Try to find an existing helper function. If it is missing, create it.

Query keys may break when they receive `bigint` values in payloads.
Fix this by sanitizing the payload with the `stringifyBigInt` helper, usually located in
`stringifyBigInt.ts`.

```ts
export const stringifyBigInt = <T>(input: T) => {
  const serialized = JSON.stringify(input, (_, value) =>
    typeof value === 'bigint' ? value.toString() + 'n' : value,
  );

  return JSON.parse(serialized) as T;
};
```

## Parallel Promises

When dispatching multiple concurrent requests or asynchronous operations using `Promise.all` with `.map()`, avoid using an `async` callback inside the `.map()` whenever possible. Instead, map directly to the returned promise.

This pattern reduces unnecessary `async/await` overhead, avoids intermediate wrapping, and ensures clean, parallel execution. If you need to transform or flatten the output, do so on the resolved results.

### Applicability
Apply this rule when changed code:
- Uses `Promise.all` alongside `.map()` over a collection.
- Wraps API calls or other asynchronous operations in `async/await` inside the map iterator unnecessarily.

### Must Fix

1. Do not use an `async` iterator in `.map()` just to `await` a single asynchronous call and extract its result.
2. Return the promise directly from the map function.
3. Use `flatMap` on the resolved array instead of flattening after extracting an array within the async iterator.

#### Forbidden pattern
```ts
const promises = Object.entries(byProject).map(async ([projectId, customerId]) => {
  const res = await client.listItems({
    projectId,
    customerId,
  }).response;

  return res.items;
});

const results = await Promise.all(promises);
const allItems = results.flat();
```

#### Preferred pattern
```ts
const promises = Object.entries(byProject).map(([projectId, customerId]) =>
  client.listItems({
    projectId,
	customerId,
  }).response
);

const results = await Promise.all(promises);
const allItems = results.flatMap((res) => res.items);
```

### Review Checklist
- [ ] Collections mapped to asynchronous operations return the promise directly instead of wrapping in an `async` callback.
- [ ] Post-processing (like extracting nested properties or flattening arrays) is done on the resolved results of `Promise.all`.

## Protobuf Enums (No Magic Numbers)

When building API payloads (including mocks/fixtures) for protobuf-generated request/response shapes, use the generated enum members instead of raw numeric values.

### Applicability
Apply this rule when changed code:
- Builds protobuf API payloads (requests, responses, MSW mocks, fixtures)
- Sets any enum field (e.g. `kind`, `status`, `sortOrder`, `state`, etc.)

### Must Fix
1. Replace numeric enum literals (`0`, `1`, `2`, …) with the corresponding generated enum member.
2. Import the enum from the generated protobuf API package (e.g. `client.CategoryKind`), and use that in payloads.

#### Forbidden pattern
```ts
const payload = {
  categoryKind: 0,
};
```

#### Preferred pattern
```ts
import { client } from 'api';

const payload = {
  categoryKind: client.CategoryKind.UNSPECIFIED,
};
```

### Review Checklist
- [ ] No protobuf enum fields are set via magic numbers in changed payloads.
- [ ] Generated enum members are used consistently across production code and mocks/fixtures.

