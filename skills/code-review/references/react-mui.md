---
description: when editing React components that use @mui
alwaysApply: false
---
# MUI Rules

## Stack over Box for flexbox

Always use `Stack` instead of `<Box display="flex">`.

```jsx
// ❌
<Box display="flex" gap={2} alignItems="center">
  <Button>Action 1</Button>
</Box>

// ✅
<Stack direction="row" spacing={2} alignItems="center">
  <Button>Action 1</Button>
</Stack>
```

## Component props over `sx`

Use direct props when available. Reserve `sx` for pseudo-selectors, responsive values, and theme calculations.

```jsx
// ❌
<Stack sx={{ gap: 2, padding: 3 }} />
<Typography sx={{ color: "primary" }} />

// x
<Box
  sx={{
    pb: 1,
    pt: 0.5,
  }}
>

// ✅
<Stack spacing={2} p={3} />
<Typography color="primary" />

// ✅ valid sx usage
<Box sx={{
  "&:hover": { bgcolor: "grey.100" },
  display: { xs: "none", md: "block" },
}} />
<Box pb={1} pt={0.5} />
```

## Theme colors

```ts
const t = useTheme();
```

Prefer MUI palette colors. 

## Extract Autocomplete onChange logic

Don't put branching logic in `onChange` — extract a pure conversion function at module scope.

```tsx
// ❌
<Autocomplete onChange={(_, value) => {
  if (typeof value === 'string') { setSelection({ kind: 'new', queueName: value.trim() }); return; }
  if (!value) { setSelection({ kind: 'none' }); return; }
  setSelection({ kind: 'existing', taskQueueId: value.id });
}} />

// ✅
const toSelection = (value: QueueOption): QueueSelection => {
  if (value.isNew) return { queueName: value.inputValue! };
  return { taskQueueId: value.id };
};

<Autocomplete onChange={(_, value) => onSelectionChange(toSelection(value as QueueOption))} />
```

## DataGrid server pagination

Use `totalItems ?? -1` for `rowCount` so pagination does not break while data is loading or undefined.

```tsx
// ❌
rowCount={Number(data?.paginationInfo?.totalItems)}

// ✅
const totalItems = data?.paginationInfo?.totalItems ?? -1;
const rowCount = Number.isFinite(Number(totalItems)) ? Number(totalItems) : -1;
// ...
rowCount={rowCount}
```

## Remove phantom form wrappers

- Drop `Controller` / form field bindings that write to fields no consumer reads
- If the parent drives state entirely through props/callbacks, the form wrapper is dead code
- Drop `react-hook-form` imports when no form fields remain
