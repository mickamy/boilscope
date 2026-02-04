// Package boilscope provides reusable query scopes for sqlboiler.
package boilscope

import "github.com/volatiletech/sqlboiler/v4/queries/qm"

// Scope is a reusable query condition that returns a slice of QueryMod.
type Scope func() []qm.QueryMod

// Apply converts multiple Scopes into a single []qm.QueryMod.
// Use with spread operator: models.Users(boilscope.Apply(scope1, scope2)...).All(ctx, db)
func Apply(scopes ...Scope) []qm.QueryMod {
	var mods []qm.QueryMod
	for _, s := range scopes {
		mods = append(mods, s()...)
	}
	return mods
}

// Combine merges multiple Scopes into a single Scope.
// Useful for creating composite scopes from smaller building blocks.
func Combine(scopes ...Scope) Scope {
	return func() []qm.QueryMod {
		return Apply(scopes...)
	}
}
