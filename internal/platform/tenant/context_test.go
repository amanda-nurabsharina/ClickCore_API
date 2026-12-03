package tenant

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"strings"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type noopDriver struct{}
type noopConn struct{}

func (noopDriver) Open(string) (driver.Conn, error)           { return noopConn{}, nil }
func (noopConn) Prepare(string) (driver.Stmt, error)          { return nil, nil }
func (noopConn) Close() error                                 { return nil }
func (noopConn) Begin() (driver.Tx, error)                    { return nil, nil }

func init() {
	sql.Register("noop_pg", noopDriver{})
}

func newDryRunDB(t *testing.T) *gorm.DB {
	t.Helper()
	sqlDB, err := sql.Open("noop_pg", "")
	if err != nil {
		t.Fatalf("open noop sql db: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })

	db, err := gorm.Open(postgres.New(postgres.Config{
		Conn:                 sqlDB,
		PreferSimpleProtocol: true,
	}), &gorm.Config{
		DryRun:               true,
		DisableAutomaticPing: true,
	})
	if err != nil {
		t.Fatalf("open gorm dryrun: %v", err)
	}
	return db
}

func TestScopeFailClosedWithoutTenant(t *testing.T) {
	db := newDryRunDB(t)

	stmt := db.Session(&gorm.Session{DryRun: true}).
		Table("roles").
		Scopes(Scope(context.Background())).
		Find(&[]map[string]any{}).Statement

	sqlStr := stmt.SQL.String()
	if !strings.Contains(sqlStr, "1 = 0") {
		t.Fatalf("expected fail-closed '1 = 0' in SQL when tenant missing, got: %s", sqlStr)
	}
}

func TestScopeFiltersByTenantID(t *testing.T) {
	db := newDryRunDB(t)

	ctx := WithContext(context.Background(), Info{ID: 42, Slug: "masc", Type: "club"})
	stmt := db.Session(&gorm.Session{DryRun: true}).
		Table("roles").
		Scopes(Scope(ctx)).
		Find(&[]map[string]any{}).Statement

	sqlStr := stmt.SQL.String()
	if !strings.Contains(sqlStr, "tenant_id = $1") {
		t.Fatalf("expected 'tenant_id = $1' in SQL, got: %s", sqlStr)
	}
	if len(stmt.Vars) != 1 || stmt.Vars[0] != uint64(42) {
		t.Fatalf("expected tenant_id var 42, got: %#v", stmt.Vars)
	}
}
