// Verify working SQL examples without touching the user's database. PostgreSQL
// and external client commands are deliberately excluded from execution.
package catalog

import (
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

const sqlFixture = `
CREATE TABLE users(id INTEGER PRIMARY KEY, name TEXT NOT NULL, email TEXT, active BOOLEAN DEFAULT TRUE, created_at TEXT);
CREATE TABLE orders(id INTEGER PRIMARY KEY, user_id INTEGER, total NUMERIC, status TEXT, created_at TEXT);
CREATE TABLE products(id INTEGER PRIMARY KEY, name TEXT, price NUMERIC, active BOOLEAN, stock INTEGER);
CREATE TABLE employees(id INTEGER PRIMARY KEY, name TEXT, department_id INTEGER, manager_id INTEGER);
CREATE TABLE departments(id INTEGER PRIMARY KEY, name TEXT);
CREATE TABLE archived_users(id INTEGER PRIMARY KEY, name TEXT);
INSERT INTO users VALUES (1,'Ada',NULL,TRUE,'2025-01-01'),(7,'Lin','lin@example.test',FALSE,'2025-02-01');
INSERT INTO orders VALUES (1,1,20,'paid','2025-01-01'),(2,1,80,'new','2025-02-02');
INSERT INTO products VALUES (1,'Mug',12.50,TRUE,2),(2,'Cup',20,TRUE,0);
INSERT INTO departments VALUES (1,'Data');
INSERT INTO employees VALUES (1,'Lin',1,NULL),(2,'Ada',1,1);
`

func TestSQLiteExamples(t *testing.T) {
	entries, err := Entries()
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, e := range entries {
		if e.Domain != "sql" || (e.Package != "PostgreSQL + SQLite" && e.Package != "SQLite") {
			continue
		}
		checked++
		t.Run(e.Name, func(t *testing.T) {
			db, err := sql.Open("sqlite", ":memory:")
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			db.SetMaxOpenConns(1)
			if _, err := db.Exec(sqlFixture); err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec(e.Usage); err != nil {
				t.Fatalf("example failed: %v\n%s", err, e.Usage)
			}
		})
	}
	if checked < 91 {
		t.Fatalf("expected at least 91 SQL examples, checked %d", checked)
	}
}
