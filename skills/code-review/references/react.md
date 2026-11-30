---
globs: "*.tsx,*.ts"
alwaysApply: false
---
# React Component Rules

## No `React.FC` — type props directly

```tsx
// ❌
const MyComponent: React.FC<MyProps> = ({ title }) => <div>{title}</div>;

// ✅
const MyComponent = ({ title }: MyProps) => <div>{title}</div>;
```

## Use `PropsWithChildren` for component children

```tsx
// ❌
const Auth0Boundary = ({ children }: { children: ReactNode }) => {

// ✅
const Auth0Boundary = ({ children }: PropsWithChildren) => {
```

## Use `ReactElement` instead of `JSX.Element`

```tsx
// ❌
type Slots = { overlay?: () => JSX.Element };

// ✅
import type { ReactElement } from 'react';
type Slots = { overlay?: () => ReactElement };
```

## No `useMemo` for table columns

Define column arrays directly in the component body or at module scope if static. `useMemo` overhead exceeds the cost of recreating the array.

```tsx
// ❌
const columns = useMemo<ColumnDef<User>[]>(() => [
  { header: 'Name', accessorKey: 'name' },
], []);

// ✅
const columns: ColumnDef<User>[] = [
  { header: 'Name', accessorKey: 'name' },
];
```

## No render helpers — single return at bottom

- No `renderX()` functions inside components
- No JSX assigned to variables (`let content = <... />`)
- Main body has a single `return` at the bottom
- Exception: fail-fast guards (loading, error, missing data) may return early at the top as one-liners

```tsx
// ❌
const MyComponent = () => {
  const renderContent = () => {
    if (loading) return <Loading />;
    return <Content />;
  };
  return <Box>{renderContent()}</Box>;
};

// ✅
const MyComponent = ({ data, loading, error }: Props) => {
  if (loading) return <Loading />;
  if (error) return <Alarm message={error.message} />;
  if (!data) return null;

  const items = data.items.filter(Boolean);
  return (
    <Box>
      <Content items={items} />
    </Box>
  );
};
```

## React Hooks

- Never pass hook calls as arguments — assign to a variable first
  ```typescript
  // ❌
  return useFetchPage(useQuery({ ... }));

  // ✅
  const query = useQuery({ ... });
  return useFetchPage(query);
  ```

- `useCallback` only when: passed as prop to memoized child, used in hook dependency array, or profiler shows a problem

- Pure helpers used in multiple places → move to module scope

## Extract long inline JSX handlers

If the callback is more than a one-liner, extract to a named handler.

```tsx
// ❌
<EditableSection onSubmit={async () => {
  try { await createItem({ name }); await refetch(); }
  catch (error) { showError(error); }
}} />

// ✅
const handleSubmit = async () => {
  try { await createItem({ name }); await refetch(); }
  catch (error) { showError(error); }
};
<EditableSection onSubmit={handleSubmit} />
```

## No prop-proxy components

Don't create wrappers that only forward props 1:1 to another component. Use the underlying component directly.

A wrapper is justified only when it encapsulates domain logic, complex setup, or is reused in multiple places.
