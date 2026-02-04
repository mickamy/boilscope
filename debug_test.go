package boilscope_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/mickamy/boilscope"
)

// Note: TestDebug, TestDebugApply, and TestDebugWithCombine modify global state (Logger)
// and cannot run in parallel with each other.

func TestDebug(t *testing.T) {
	var logs []string
	boilscope.Logger = func(format string, args ...any) {
		logs = append(logs, fmt.Sprintf(format, args...))
	}
	defer func() {
		boilscope.Logger = nil
	}()

	scope := boilscope.Debug("ActiveUsers", boilscope.Where("active = ?", true))
	mods := scope()

	if len(mods) != 1 {
		t.Errorf("expected 1 mod, got %d", len(mods))
	}

	if len(logs) != 1 {
		t.Errorf("expected 1 log entry, got %d", len(logs))
	}

	if !strings.Contains(logs[0], "ActiveUsers") {
		t.Errorf("expected log to contain 'ActiveUsers', got %s", logs[0])
	}
}

func TestDebugApply(t *testing.T) {
	var logs []string
	boilscope.Logger = func(format string, args ...any) {
		logs = append(logs, fmt.Sprintf(format, args...))
	}
	defer func() {
		boilscope.Logger = nil
	}()

	mods := boilscope.DebugApply(
		boilscope.Where("active = ?", true),
		boilscope.OrderBy("created_at DESC"),
		boilscope.Limit(10),
	)

	if len(mods) != 3 {
		t.Errorf("expected 3 mods, got %d", len(mods))
	}

	// 3 scope logs + 1 total log
	if len(logs) != 4 {
		t.Errorf("expected 4 log entries, got %d", len(logs))
	}

	if !strings.Contains(logs[3], "total: 3") {
		t.Errorf("expected last log to contain 'total: 3', got %s", logs[3])
	}
}

func TestCount(t *testing.T) {
	t.Parallel()

	scope := boilscope.Where("active = ?", true)
	if boilscope.Count(scope) != 1 {
		t.Errorf("expected count 1, got %d", boilscope.Count(scope))
	}

	combined := boilscope.Combine(
		boilscope.Where("active = ?", true),
		boilscope.OrderBy("created_at DESC"),
	)
	if boilscope.Count(combined) != 2 {
		t.Errorf("expected count 2, got %d", boilscope.Count(combined))
	}
}

func TestDebugWithCombine(t *testing.T) {
	var logs []string
	boilscope.Logger = func(format string, args ...any) {
		logs = append(logs, fmt.Sprintf(format, args...))
	}
	defer func() {
		boilscope.Logger = nil
	}()

	activeUsers := boilscope.Debug("Active", boilscope.Where("active = ?", true))
	admins := boilscope.Debug("Admin", boilscope.Where("role = ?", "admin"))

	combined := boilscope.Combine(activeUsers, admins)
	mods := combined()

	if len(mods) != 2 {
		t.Errorf("expected 2 mods, got %d", len(mods))
	}

	if len(logs) != 2 {
		t.Errorf("expected 2 log entries, got %d", len(logs))
	}
}
