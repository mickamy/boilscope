package boilscope

import (
	"log"

	"github.com/volatiletech/sqlboiler/v4/queries/qm"
)

// Logger is the function used for debug output.
// Override this to customize logging behavior.
var Logger = log.Printf

// Debug wraps a scope and logs debug information when evaluated.
// Useful for tracking which scopes are being applied.
func Debug(name string, scope Scope) Scope {
	return func() []qm.QueryMod {
		mods := scope()
		Logger("[boilscope] %s: %d mod(s)", name, len(mods))
		return mods
	}
}

// DebugApply is like Apply but logs each scope as it's evaluated.
func DebugApply(scopes ...Scope) []qm.QueryMod {
	var mods []qm.QueryMod
	for i, s := range scopes {
		result := s()
		Logger("[boilscope] scope[%d]: %d mod(s)", i, len(result))
		mods = append(mods, result...)
	}
	Logger("[boilscope] total: %d mod(s)", len(mods))
	return mods
}

// Count returns the number of QueryMods a scope produces.
// Useful for testing and debugging.
func Count(scope Scope) int {
	return len(scope())
}
