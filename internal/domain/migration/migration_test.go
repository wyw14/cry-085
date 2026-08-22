package migration

import (
	"testing"
	"time"
)

func TestMigrationLifecycle(t *testing.T) {
	p := Plan{ID: "p", FromTemplate: "old", ToTemplate: "new", RepositoryIDs: []string{"r"}, Stage: Planned}
	if err := p.Preview([]Impact{{RepositoryID: "r", Risk: "low"}}); err != nil {
		t.Fatal(err)
	}
	if err := p.StartCanary(); err != nil {
		t.Fatal(err)
	}
	if err := p.Apply(time.Unix(10, 0)); err != nil {
		t.Fatal(err)
	}
	if err := p.Rollback(time.Unix(20, 0)); err != nil {
		t.Fatal(err)
	}
	if p.Stage != RolledBack {
		t.Fatal(p.Stage)
	}
}
