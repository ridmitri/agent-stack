---
name: Go backend rules
description: Basic rules for Go code
globs: "*.go"
alwaysApply: false
---

# Go backend rules

## 1. Skip unmapped enum values before a SQL `IN` filter

Drop a value when its DB mapping is empty. An unspecified-only check still inserts unknown enums as `""`.

Good:

```go
var dbKind dbElementTypeKindMapper
dbKind.MapElement(kind)
if dbKind == "" {
    continue
}
dbKinds = append(dbKinds, dbKind)
```

Bad:

```go
if kind == client.UNSPECIFIED {
    continue
}
var dbKind dbElementTypeKindMapper
dbKind.MapElement(kind)
dbKinds = append(dbKinds, dbKind)
```

## 2. Case-insensitive text filters use `ILIKE`

Do not lowercase the column or the parameter with `LOWER`, and do not `strings.ToLower` the argument. Do not add redundant `ESCAPE` clauses in PostgreSQL queries (`\` is already the default escape character).

Good:

```go
if name := strings.TrimSpace(req.GetNameLike()); name != "" {
    query = append(query, "name ILIKE ?")
    args = append(args, likeContainsPattern(name))
}
```

Bad:

```go
if name := strings.ToLower(strings.TrimSpace(req.GetNameLike())); name != "" {
    query = append(query, "LOWER(name) LIKE ?")
    args = append(args, "%"+name+"%")
}
```

```go
// Redundant ESCAPE clause causing visual noise and review confusion:
query = append(query, "name ILIKE ? ESCAPE '\\'")
```

## 3. Escape `LIKE` wildcards in user text

Escape `\`, then `%`, then `_` in user-provided text. Do not add an explicit `ESCAPE '\\'` SQL clause—PostgreSQL uses backslash as the default escape character. A helper owns the pattern formatting so callers do not concatenate raw wildcards.

Good:

```go
func likeContainsPattern(value string) string {
    value = strings.ReplaceAll(value, `\`, `\\`)
    value = strings.ReplaceAll(value, `%`, `\%`)
    value = strings.ReplaceAll(value, `_`, `\_`)
    return "%" + value + "%"
}
```

Bad:

```go
args = append(args, "%"+name+"%")
```

```go
// Over-specifying default SQL escape in queries:
query = append(query, "name ILIKE ? ESCAPE '\\'")
```

## 4. A nil list request returns an error

Return `InvalidArgument` when the request pointer is nil. Nil options on a non-nil request may still use `ListOptions` defaults.

Good:

```go
if req == nil {
    return nil, nil, errors.InvalidArgument("missing request")
}
```

Bad:

```go
if req == nil {
    req = &client.ListElementTypeRequest{}
}
```

## 5. Default list order is created time ascending

Use `internal_created_date ASC` with `id ASC` as the tie-breaker.

Good:

```go
Order("internal_created_date ASC, id ASC")
```

Bad:

```go
Order("internal_created_date DESC, id DESC")
```

## 6. Keep a comment that still explains the assertion

When a test rewrite leaves the fixture unchanged, keep the comment that states what the count is made of.

Good:

```go
assert.Len(t, resp, 6) // 5 items + 1 bundle
```

Bad:

```go
assert.Len(t, resp, 6)
```

## 7. Do not qualify columns with table names when the query has no joins

Omit table name prefixes in `WHERE` and `ORDER BY` clauses when querying a single table/model without joins.

Good:

```go
query = append(query, "kind IN (?)")
query = append(query, "name ILIKE ?")
db.Order("internal_created_date ASC, id ASC")
```

Bad:

```go
query = append(query, "element_type.kind IN (?)")
query = append(query, "element_type.name ILIKE ?")
db.Order("element_type.internal_created_date ASC, element_type.id ASC")
```

## 8. Group request edge cases as subtests within the main test function

Place input validation checks (such as nil request tests) as `t.Run` subtests within the main `Test<Method>` function rather than creating standalone top-level test functions.

Good:

```go
func TestListElementType(t *testing.T) {
    t.Run("nil request", func(t *testing.T) {
        var m Models
        _, _, err := m.ListElementType(context.Background(), nil)
        require.Error(t, err)
        assert.True(t, errors.IsInvalidArgument(err))
    })

    ctx := context.Background()
    m, db := GetTestProviderAndDatabase(t, ctx)
    // ...
}
```

Bad:

```go
func TestListElementTypeNilRequest(t *testing.T) {
    var m Models
    _, _, err := m.ListElementType(context.Background(), nil)
    require.Error(t, err)
    assert.True(t, errors.IsInvalidArgument(err))
}

func TestListElementType(t *testing.T) {
    // ...
}
```
