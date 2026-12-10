package example_test

import (
	"database/sql"
	"testing"

	postgres "github.com/fergusstrange/embedded-postgres/v2"
	"github.com/fergusstrange/embedded-postgres/v2/eptest"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func TestEmbeddedPostgres(t *testing.T) {
	pg := eptest.Start(t, postgres.DefaultConfig().Port(0).Database("ci_test"))

	db, err := sql.Open("pgx", pg.ConnectionURL())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	})

	if _, err := db.Exec(`CREATE TABLE events (id serial PRIMARY KEY, name text NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO events (name) VALUES ('ci')`); err != nil {
		t.Fatal(err)
	}

	var count int
	if err := db.QueryRow(`SELECT count(*) FROM events`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("count = %d, want 1", count)
	}
}
