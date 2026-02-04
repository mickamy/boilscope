package boilscope

import "github.com/volatiletech/sqlboiler/v4/queries/qm"

// Where creates a scope with a WHERE clause.
func Where(clause string, args ...any) Scope {
	return func() []qm.QueryMod {
		return []qm.QueryMod{qm.Where(clause, args...)}
	}
}

// And creates a scope with an AND clause.
func And(clause string, args ...any) Scope {
	return func() []qm.QueryMod {
		return []qm.QueryMod{qm.And(clause, args...)}
	}
}

// Or creates a scope with an OR clause.
func Or(clause string, args ...any) Scope {
	return func() []qm.QueryMod {
		return []qm.QueryMod{qm.Or(clause, args...)}
	}
}

// OrderBy creates a scope with an ORDER BY clause.
func OrderBy(clause string) Scope {
	return func() []qm.QueryMod {
		return []qm.QueryMod{qm.OrderBy(clause)}
	}
}

// Limit creates a scope that limits the number of results.
func Limit(n int) Scope {
	return func() []qm.QueryMod {
		return []qm.QueryMod{qm.Limit(n)}
	}
}

// Offset creates a scope that skips n results.
func Offset(n int) Scope {
	return func() []qm.QueryMod {
		return []qm.QueryMod{qm.Offset(n)}
	}
}

// InnerJoin creates a scope with an INNER JOIN clause.
func InnerJoin(clause string, args ...any) Scope {
	return func() []qm.QueryMod {
		return []qm.QueryMod{qm.InnerJoin(clause, args...)}
	}
}

// LeftOuterJoin creates a scope with a LEFT OUTER JOIN clause.
func LeftOuterJoin(clause string, args ...any) Scope {
	return func() []qm.QueryMod {
		return []qm.QueryMod{qm.LeftOuterJoin(clause, args...)}
	}
}

// Load creates a scope that eager loads a relationship.
func Load(rel string, mods ...qm.QueryMod) Scope {
	return func() []qm.QueryMod {
		return []qm.QueryMod{qm.Load(rel, mods...)}
	}
}

// Select creates a scope that specifies columns to select.
func Select(cols ...string) Scope {
	return func() []qm.QueryMod {
		return []qm.QueryMod{qm.Select(cols...)}
	}
}

// From creates a scope that specifies the FROM clause.
func From(table string) Scope {
	return func() []qm.QueryMod {
		return []qm.QueryMod{qm.From(table)}
	}
}

// GroupBy creates a scope with a GROUP BY clause.
func GroupBy(clause string) Scope {
	return func() []qm.QueryMod {
		return []qm.QueryMod{qm.GroupBy(clause)}
	}
}

// Having creates a scope with a HAVING clause.
func Having(clause string, args ...any) Scope {
	return func() []qm.QueryMod {
		return []qm.QueryMod{qm.Having(clause, args...)}
	}
}

// If applies the scope only when the condition is true.
func If(cond bool, scope Scope) Scope {
	return func() []qm.QueryMod {
		if cond {
			return scope()
		}
		return nil
	}
}

// Unless applies the scope only when the condition is false.
func Unless(cond bool, scope Scope) Scope {
	return If(!cond, scope)
}
