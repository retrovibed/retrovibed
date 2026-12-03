package goosex

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"sync"
	"time"

	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/database"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/shallows/internal/langx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqlx"
)

type DuckdbStore struct {
	// table tracking the applied migrations, may be qualified with a catalog, defaults to goose.DefaultTablename.
	table string
}

func (t DuckdbStore) Tablename() string {
	if t.table == "" {
		return goose.DefaultTablename
	}

	return t.table
}

func (t DuckdbStore) CreateVersionTable(ctx context.Context, db database.DBTxConn) error {
	q := fmt.Sprintf(`CREATE SEQUENCE %s_seq;
		CREATE TABLE %s (
		id integer PRIMARY KEY DEFAULT NEXTVAL('%s_seq'),
		version_id bigint NOT NULL,
		is_applied boolean NOT NULL,
		tstamp timestamp NOT NULL DEFAULT now()
	)`, t.Tablename(), t.Tablename(), t.Tablename())
	_, err := db.ExecContext(ctx, q)
	return err
}

func (t DuckdbStore) Insert(ctx context.Context, db database.DBTxConn, req database.InsertRequest) error {
	q := fmt.Sprintf(`INSERT INTO %s (version_id, is_applied) VALUES ($1, $2)`, t.Tablename())
	row := db.QueryRowContext(ctx, q, req.Version, true)
	return row.Err()
}

func (t DuckdbStore) Delete(ctx context.Context, db database.DBTxConn, version int64) error {
	q := fmt.Sprintf(`DELETE FROM %s WHERE version_id=$1`, t.Tablename())
	row := db.QueryRowContext(ctx, q, version)
	return row.Err()
}

func (t DuckdbStore) GetMigration(ctx context.Context, db database.DBTxConn, version int64) (*database.GetMigrationResult, error) {
	q := fmt.Sprintf(`SELECT tstamp, is_applied FROM %s WHERE version_id=$1 ORDER BY tstamp DESC LIMIT 1`, t.Tablename())
	var timestamp time.Time
	var isApplied bool
	err := db.QueryRowContext(ctx, q, version).Scan(&timestamp, &isApplied)
	if err != nil {
		return nil, err
	}

	return &database.GetMigrationResult{
		IsApplied: isApplied,
		Timestamp: timestamp,
	}, nil
}

func (t DuckdbStore) GetLatestVersion(ctx context.Context, db database.DBTxConn) (id int64, err error) {
	q := fmt.Sprintf(`SELECT version_id from %s ORDER BY id DESC LIMIT 1`, t.Tablename())
	err = db.QueryRowContext(ctx, q).Scan(&id)
	return id, err
}

func (t DuckdbStore) ListMigrations(ctx context.Context, db database.DBTxConn) ([]*database.ListMigrationsResult, error) {
	q := fmt.Sprintf(`SELECT version_id, is_applied from %s ORDER BY id DESC`, t.Tablename())
	rows, err := db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var migrations []*database.ListMigrationsResult
	for rows.Next() {
		var version int64
		var isApplied bool
		if err := rows.Scan(&version, &isApplied); err != nil {
			return nil, err
		}
		migrations = append(migrations, &database.ListMigrationsResult{
			Version:   version,
			IsApplied: isApplied,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return migrations, nil
}

var m sync.Mutex

// how many times migrations are restarted after the connection was lost to the owner of a shared database.
const migrationretries = 3

func InitializeDatabase(ctx context.Context, db *sql.DB, migrations fs.FS, opts ...Option) (err error) {
	m.Lock()
	defer m.Unlock()

	cfg := langx.Clone(config{}, opts...)

	if version, err := sqlx.String(ctx, db, "SELECT library_version FROM pragma_version()"); err != nil {
		return err
	} else {
		log.Println("detected duckdb", version)
	}

	mprov, err := goose.NewProvider(
		"",
		db,
		migrations,
		goose.WithStore(DuckdbStore{table: cfg.table}),
		goose.WithAllowOutofOrder(true),
		// serialize migrations between processes sharing the database, see duckdbLocker.
		goose.WithSessionLocker(newDuckdbLocker(cfg.pre, cfg.post)),
		// goose.WithVerbose(true),
	)
	if err != nil {
		return errorsx.Wrap(err, "unable to build migration provider")
	}

	// goose pins a single connection for the whole migration. when the database is shared between
	// processes (see duckshare) and the owner goes away mid-migration, that connection is dead and
	// database/sql can't replace it transparently. migrations are serialized and idempotent, so
	// start over on a fresh connection which takes over the file.
	for attempt := 0; ; attempt++ {
		_, err = mprov.Up(ctx)
		if err == nil {
			return nil
		}

		if attempt >= migrationretries || !errors.Is(err, sql.ErrConnDone) && !errors.Is(err, driver.ErrBadConn) {
			return errorsx.Wrap(err, "unable to run migrations")
		}

		log.Println("database connection lost during migrations, retrying", err)
	}
}
