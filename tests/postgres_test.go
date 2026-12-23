package bochka_test

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/kaatinga/bochka"
)

func Test_PostgreDatabase(t *testing.T) {
	run := func(t *testing.T, wantPort uint16, opts ...bochka.Option) {
		ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
		defer cancel()

		helper := bochka.NewPostgres(t, ctx, opts...)
		if err := helper.Start(); err != nil {
			t.Fatalf("failed to start container: %v", err)
		}
		t.Cleanup(func() {
			if err := helper.Close(); err != nil {
				t.Logf("failed to close helper: %v", err)
			}
		})
		t.Logf("Started container on port %d", helper.Service().Port())
		if wantPort != 0 && helper.Service().Port() != wantPort {
			t.Errorf("Port() = %d, want %d", helper.Service().Port(), wantPort)
		}

		conn, err := pgx.Connect(ctx, helper.Service().DSN())
		if err != nil {
			t.Fatalf("failed to connect to postgres: %v", err)
		}
		t.Cleanup(func() {
			if err := conn.Close(context.Background()); err != nil {
				t.Logf("failed to close conn: %v", err)
			}
		})

		_, err = conn.Exec(ctx, `CREATE TABLE IF NOT EXISTS test_table (id SERIAL PRIMARY KEY, name TEXT)`)
		if err != nil {
			t.Fatalf("failed to create table: %v", err)
		}
		_, err = conn.Exec(ctx, `INSERT INTO test_table (name) VALUES ($1)`, "testname")
		if err != nil {
			t.Fatalf("failed to insert row: %v", err)
		}
		var name string
		err = conn.QueryRow(ctx, `SELECT name FROM test_table WHERE name=$1`, "testname").Scan(&name)
		if err != nil {
			t.Fatalf("failed to query row: %v", err)
		}
		if name != "testname" {
			t.Errorf("expected name 'testname', got '%s'", name)
		}
	}

	t.Run("default port", func(t *testing.T) {
		run(t, 0)
	})

	t.Run("custom port", func(t *testing.T) {
		port := freePort(t)
		run(t, port, bochka.WithPort(strconv.Itoa(int(port))))
	})
}

func Test_PostgresWithCmdAndFiles(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()

	helper := bochka.NewPostgres(t, ctx,
		bochka.WithCmd("postgres", "-c", "max_connections=42"),
		bochka.WithFiles(map[string]string{
			"/docker-entrypoint-initdb.d/init.sql": "CREATE TABLE seeded (id INT); INSERT INTO seeded VALUES (7);",
		}),
	)
	defer func() {
		if err := helper.Close(); err != nil {
			t.Errorf("failed to close helper: %v", err)
		}
	}()
	if err := helper.Start(); err != nil {
		t.Fatalf("failed to start container: %v", err)
	}

	conn, err := pgx.Connect(ctx, helper.Service().DSN())
	if err != nil {
		t.Fatalf("failed to connect to postgres: %v", err)
	}
	defer func() { _ = conn.Close(ctx) }()

	var maxConnections string
	if err := conn.QueryRow(ctx, "SHOW max_connections").Scan(&maxConnections); err != nil {
		t.Fatalf("failed to query max_connections: %v", err)
	}
	if maxConnections != "42" {
		t.Errorf("WithCmd was not applied: max_connections = %s, want 42", maxConnections)
	}

	var id int
	if err := conn.QueryRow(ctx, "SELECT id FROM seeded").Scan(&id); err != nil {
		t.Fatalf("WithFiles was not applied: %v", err)
	}
	if id != 7 {
		t.Errorf("seeded id = %d, want 7", id)
	}
}
