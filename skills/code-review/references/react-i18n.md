---
description: Use for react i18n keys
globs:
alwaysApply: false
---
# React i18n Key Typing

Hook: `const t = useTranslation()`

## Prefer enum values in template literal keys

Embed enum values directly into template literals with `as const` to keep keys in sync with the enum.

```ts
// ❌ plain string drifts out of sync
const ANNOUNCED = 'pages.feature.state.announced' as const;

// ✅
const ANNOUNCED = `pages.feature.state.${SomeApi.State.ANNOUNCED}` as const;
```

## Lookup maps: assert each value `as const`

Assert every string value `as const` so `t(map[key])` resolves to a string literal union instead of `string`.

```ts
export const stateI18nKeys = {
  [STATE_ALL]: 'pages.feature.state.all' as const,
  [SomeApi.State.ANNOUNCED]: `pages.feature.state.${SomeApi.State.ANNOUNCED}` as const,
  [SomeApi.State.PROCESSING]: `pages.feature.state.${SomeApi.State.PROCESSING}` as const,
};

// Works — map values are string literal unions
<span>{t(stateI18nKeys[id])}</span>
```

Without `as const` on each value, the map values widen to `string` and fail i18next type checking.
