package boilscope_test

import (
	"testing"

	"github.com/volatiletech/sqlboiler/v4/queries/qm"

	"github.com/mickamy/boilscope"
)

func TestApply(t *testing.T) {
	t.Parallel()

	scope1 := boilscope.Where("active = ?", true)
	scope2 := boilscope.OrderBy("created_at DESC")

	mods := boilscope.Apply(scope1, scope2)

	if len(mods) != 2 {
		t.Errorf("expected 2 mods, got %d", len(mods))
	}
}

func TestApplyEmpty(t *testing.T) {
	t.Parallel()

	mods := boilscope.Apply()

	if len(mods) != 0 {
		t.Errorf("expected 0 mods, got %d", len(mods))
	}
}

func TestCombine(t *testing.T) {
	t.Parallel()

	scope1 := boilscope.Where("active = ?", true)
	scope2 := boilscope.Where("role = ?", "admin")

	combined := boilscope.Combine(scope1, scope2)
	mods := combined()

	if len(mods) != 2 {
		t.Errorf("expected 2 mods, got %d", len(mods))
	}
}

func TestCombineNested(t *testing.T) {
	t.Parallel()

	scope1 := boilscope.Where("active = ?", true)
	scope2 := boilscope.Where("role = ?", "admin")
	combined1 := boilscope.Combine(scope1, scope2)

	scope3 := boilscope.OrderBy("created_at DESC")
	combined2 := boilscope.Combine(combined1, scope3)

	mods := combined2()

	if len(mods) != 3 {
		t.Errorf("expected 3 mods, got %d", len(mods))
	}
}

func TestWhere(t *testing.T) {
	t.Parallel()

	scope := boilscope.Where("status = ?", "active")
	mods := scope()

	if len(mods) != 1 {
		t.Errorf("expected 1 mod, got %d", len(mods))
	}
}

func TestAnd(t *testing.T) {
	t.Parallel()

	scope := boilscope.And("role = ?", "admin")
	mods := scope()

	if len(mods) != 1 {
		t.Errorf("expected 1 mod, got %d", len(mods))
	}
}

func TestOr(t *testing.T) {
	t.Parallel()

	scope := boilscope.Or("status = ?", "pending")
	mods := scope()

	if len(mods) != 1 {
		t.Errorf("expected 1 mod, got %d", len(mods))
	}
}

func TestOrderBy(t *testing.T) {
	t.Parallel()

	scope := boilscope.OrderBy("created_at DESC")
	mods := scope()

	if len(mods) != 1 {
		t.Errorf("expected 1 mod, got %d", len(mods))
	}
}

func TestLimit(t *testing.T) {
	t.Parallel()

	scope := boilscope.Limit(10)
	mods := scope()

	if len(mods) != 1 {
		t.Errorf("expected 1 mod, got %d", len(mods))
	}
}

func TestOffset(t *testing.T) {
	t.Parallel()

	scope := boilscope.Offset(20)
	mods := scope()

	if len(mods) != 1 {
		t.Errorf("expected 1 mod, got %d", len(mods))
	}
}

func TestInnerJoin(t *testing.T) {
	t.Parallel()

	scope := boilscope.InnerJoin("posts ON posts.user_id = users.id")
	mods := scope()

	if len(mods) != 1 {
		t.Errorf("expected 1 mod, got %d", len(mods))
	}
}

func TestLeftOuterJoin(t *testing.T) {
	t.Parallel()

	scope := boilscope.LeftOuterJoin("posts ON posts.user_id = users.id")
	mods := scope()

	if len(mods) != 1 {
		t.Errorf("expected 1 mod, got %d", len(mods))
	}
}

func TestLoad(t *testing.T) {
	t.Parallel()

	scope := boilscope.Load("Posts")
	mods := scope()

	if len(mods) != 1 {
		t.Errorf("expected 1 mod, got %d", len(mods))
	}
}

func TestLoadWithMods(t *testing.T) {
	t.Parallel()

	scope := boilscope.Load("Posts", qm.OrderBy("created_at DESC"), qm.Limit(5))
	mods := scope()

	if len(mods) != 1 {
		t.Errorf("expected 1 mod, got %d", len(mods))
	}
}

func TestSelect(t *testing.T) {
	t.Parallel()

	scope := boilscope.Select("id", "name", "email")
	mods := scope()

	if len(mods) != 1 {
		t.Errorf("expected 1 mod, got %d", len(mods))
	}
}

func TestFrom(t *testing.T) {
	t.Parallel()

	scope := boilscope.From("users")
	mods := scope()

	if len(mods) != 1 {
		t.Errorf("expected 1 mod, got %d", len(mods))
	}
}

func TestGroupBy(t *testing.T) {
	t.Parallel()

	scope := boilscope.GroupBy("status")
	mods := scope()

	if len(mods) != 1 {
		t.Errorf("expected 1 mod, got %d", len(mods))
	}
}

func TestHaving(t *testing.T) {
	t.Parallel()

	scope := boilscope.Having("count(*) > ?", 5)
	mods := scope()

	if len(mods) != 1 {
		t.Errorf("expected 1 mod, got %d", len(mods))
	}
}

func TestPagination(t *testing.T) {
	t.Parallel()

	paginate := func(page, perPage int) boilscope.Scope {
		return boilscope.Combine(
			boilscope.Limit(perPage),
			boilscope.Offset((page-1)*perPage),
		)
	}

	scope := paginate(2, 10)
	mods := scope()

	if len(mods) != 2 {
		t.Errorf("expected 2 mods, got %d", len(mods))
	}
}

func TestIfTrue(t *testing.T) {
	t.Parallel()

	scope := boilscope.If(true, boilscope.Where("active = ?", true))
	mods := scope()

	if len(mods) != 1 {
		t.Errorf("expected 1 mod, got %d", len(mods))
	}
}

func TestIfFalse(t *testing.T) {
	t.Parallel()

	scope := boilscope.If(false, boilscope.Where("active = ?", true))
	mods := scope()

	if len(mods) != 0 {
		t.Errorf("expected 0 mods, got %d", len(mods))
	}
}

func TestUnlessTrue(t *testing.T) {
	t.Parallel()

	scope := boilscope.Unless(true, boilscope.Where("active = ?", true))
	mods := scope()

	if len(mods) != 0 {
		t.Errorf("expected 0 mods, got %d", len(mods))
	}
}

func TestUnlessFalse(t *testing.T) {
	t.Parallel()

	scope := boilscope.Unless(false, boilscope.Where("active = ?", true))
	mods := scope()

	if len(mods) != 1 {
		t.Errorf("expected 1 mod, got %d", len(mods))
	}
}

func TestIfWithApply(t *testing.T) {
	t.Parallel()

	includeInactive := false
	mods := boilscope.Apply(
		boilscope.Where("role = ?", "admin"),
		boilscope.If(!includeInactive, boilscope.Where("active = ?", true)),
		boilscope.OrderBy("created_at DESC"),
	)

	if len(mods) != 3 {
		t.Errorf("expected 3 mods, got %d", len(mods))
	}
}

func TestIfWithApplySkipped(t *testing.T) {
	t.Parallel()

	includeInactive := true
	mods := boilscope.Apply(
		boilscope.Where("role = ?", "admin"),
		boilscope.If(!includeInactive, boilscope.Where("active = ?", true)),
		boilscope.OrderBy("created_at DESC"),
	)

	if len(mods) != 2 {
		t.Errorf("expected 2 mods, got %d", len(mods))
	}
}

func TestCompositeScope(t *testing.T) {
	t.Parallel()

	active := boilscope.Where("active = ?", true)
	byRole := func(role string) boilscope.Scope {
		return boilscope.Where("role = ?", role)
	}

	activeAdmins := boilscope.Combine(active, byRole("admin"))
	mods := boilscope.Apply(activeAdmins, boilscope.OrderBy("created_at DESC"))

	if len(mods) != 3 {
		t.Errorf("expected 3 mods, got %d", len(mods))
	}
}
