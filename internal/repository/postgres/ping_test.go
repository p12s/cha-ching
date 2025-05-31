//go:build integration

package postgres_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/p12s/cha-ching/internal/integration"
)

type PingRepoSuite struct {
	integration.DBSuite
}

func TestPingRepoSuite(t *testing.T) {
	t.Parallel()
	suite.Run(t, &PingRepoSuite{DBSuite: integration.NewDBSuite()})
}

func (s *PingRepoSuite) SetupSuite() {
	s.DBSuite.SetupSuite()
}

func (s *PingRepoSuite) SetupTest() {
	s.DBSuite.SetupTest()
}

func (s *PingRepoSuite) TestPing() {
	// Action.
	err := s.PsqlRepo.Ping.Ping(s.Ctx)

	// Assert.
	s.Run("can ping db", func() {
		s.NoError(err)
	})

	// Arrange.
	stopInterval := 1 * time.Millisecond
	err = s.PsqlContainer.Stop(s.SuiteCtx, &stopInterval)
	s.NoError(err)

	// Action.
	err = s.PsqlRepo.Ping.Ping(s.Ctx)

	// Assert.
	s.Run("can throw err if postgres ping failed", func() {
		s.Error(err)
	})
}
