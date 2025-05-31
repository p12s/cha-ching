//go:build integration

package integration

import (
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/lib/pq"
	psql "github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/p12s/cha-ching/internal/repository/postgres"
)

type DBSuite struct {
	ContextSuite

	PsqlContainer *psql.PostgresContainer
	PsqlDB        *pgxpool.Pool
	PsqlRepo      *postgres.Repo
}

func NewDBSuite() DBSuite {
	return DBSuite{}
}

func (ds *DBSuite) SetupSuite() {
	ds.ContextSuite.SetupSuite()

	ds.PsqlContainer = PrepareDB(ds.SuiteCtx, ds.T())
	cfg, err := ExtractPostgresConfig(ds.SuiteCtx, ds.PsqlContainer)
	ds.Require().NoError(err)

	ds.PsqlDB, err = postgres.New(ds.SuiteCtx, cfg)
	ds.Require().NoError(err)

	ds.PsqlRepo = postgres.NewRepo(ds.PsqlDB)
}

func (ds *DBSuite) TearDownSuite() {
	ds.PsqlDB.Close()

	if err := ds.PsqlContainer.Terminate(ds.SuiteCtx); err != nil {
		ds.T().Logf("testcontainer db terminate: %v", err)
		return
	}

	ds.ContextSuite.TearDownSuite()
}
