# boilscope

Reusable query scopes for [SQLBoiler](https://github.com/volatiletech/sqlboiler).

## Installation

```bash
go get github.com/mickamy/boilscope
```

## Usage

### Basic Example

```go
package main

import (
    "context"
    "database/sql"

    "github.com/mickamy/boilscope"
    "your-project/models"
)

func main() {
    ctx := context.Background()
    db, _ := sql.Open("postgres", "...")

    // Apply multiple scopes to build a query
    mods := boilscope.Apply(
        boilscope.Where("active = ?", true),
        boilscope.Where("role = ?", "admin"),
        boilscope.OrderBy("created_at DESC"),
        boilscope.Limit(10),
    )

    users, _ := models.Users(mods...).All(ctx, db)
}
```

### Creating Reusable Scopes

```go
// Define reusable scopes
func Active() boilscope.Scope {
    return boilscope.Where("active = ?", true)
}

func ByRole(role string) boilscope.Scope {
    return boilscope.Where("role = ?", role)
}

func RecentFirst() boilscope.Scope {
    return boilscope.OrderBy("created_at DESC")
}

func Paginate(page, perPage int) boilscope.Scope {
    return boilscope.Combine(
        boilscope.Limit(perPage),
        boilscope.Offset((page-1)*perPage),
    )
}

// Use them together
mods := boilscope.Apply(
    Active(),
    ByRole("admin"),
    RecentFirst(),
    Paginate(1, 20),
)
```

### Conditional Scopes

```go
func FilterUsers(role string, onlyActive bool) []qm.QueryMod {
    return boilscope.Apply(
        boilscope.If(role != "", boilscope.Where("role = ?", role)),
        boilscope.If(onlyActive, boilscope.Where("active = ?", true)),
        boilscope.Unless(onlyActive, boilscope.Where("deleted_at IS NULL")),
    )
}
```

### Combining Scopes

```go
// Combine merges multiple scopes into a single scope
adminScope := boilscope.Combine(
    boilscope.Where("role = ?", "admin"),
    boilscope.Where("active = ?", true),
)

// Use the combined scope
mods := boilscope.Apply(
    adminScope,
    boilscope.OrderBy("name ASC"),
)
```

## API Reference

### Core Functions

| Function                               | Description                                            |
|----------------------------------------|--------------------------------------------------------|
| `Apply(scopes ...Scope) []qm.QueryMod` | Converts multiple Scopes into a single `[]qm.QueryMod` |
| `Combine(scopes ...Scope) Scope`       | Merges multiple Scopes into a single Scope             |

### Query Builders

| Function                                         | Description                 |
|--------------------------------------------------|-----------------------------|
| `Where(clause string, args ...any)`              | Adds a WHERE clause         |
| `And(clause string, args ...any)`                | Adds an AND condition       |
| `Or(clause string, args ...any)`                 | Adds an OR condition        |
| `OrderBy(clause string)`                         | Adds ORDER BY clause        |
| `GroupBy(clause string)`                         | Adds GROUP BY clause        |
| `Having(clause string, args ...any)`             | Adds HAVING clause          |
| `Limit(limit int)`                               | Adds LIMIT clause           |
| `Offset(offset int)`                             | Adds OFFSET clause          |
| `Select(columns ...string)`                      | Specifies columns to select |
| `From(table string)`                             | Specifies the table         |
| `InnerJoin(clause string, args ...any)`          | Adds INNER JOIN             |
| `LeftOuterJoin(clause string, args ...any)`      | Adds LEFT OUTER JOIN        |
| `Load(relationship string, mods ...qm.QueryMod)` | Eager loads a relationship  |

### Conditional Helpers

| Function                              | Description                              |
|---------------------------------------|------------------------------------------|
| `If(condition bool, scope Scope)`     | Applies scope only if condition is true  |
| `Unless(condition bool, scope Scope)` | Applies scope only if condition is false |

### Debug Utilities

```go
// Wrap a scope to log when it's evaluated
debuggedScope := boilscope.Debug(myScope)

// Log all scopes during Apply
mods := boilscope.DebugApply(scope1, scope2, scope3)

// Count QueryMods a scope produces
count := boilscope.Count(myScope)

// Customize the logger
boilscope.Logger = func(format string, args ...any) {
    log.Printf("[SCOPE] "+format, args...)
}
```

## License

[MIT](./LICENSE)
