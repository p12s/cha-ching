//go:build integration

package integration

import (
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	psql "github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/p12s/cha-ching/internal/repository/postgres"
)

type DBSuite struct {
	ContextSuite

	PsqlContainer *psql.PostgresContainer
	PsqlDB        *sqlx.DB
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

	ds.PsqlDB, err = postgres.New(cfg)
	ds.Require().NoError(err)

	ds.PsqlRepo = postgres.NewRepo(ds.PsqlDB)
}

func (ds *DBSuite) TearDownSuite() {
	if err := ds.PsqlDB.Close(); err != nil {
		ds.T().Logf("testcontainer db connection close: %v", err)
		return
	}

	if err := ds.PsqlContainer.Terminate(ds.SuiteCtx); err != nil {
		ds.T().Logf("testcontainer db terminate: %v", err)
		return
	}

	ds.ContextSuite.TearDownSuite()
}
