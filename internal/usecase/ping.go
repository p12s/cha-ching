package usecase

var _ Ping = (*PingUC)(nil)

type Ping interface {
	Pings() []error
}

type PingUC struct{}

func NewPingUC() *PingUC {
	return &PingUC{}
}

func (s *PingUC) Pings() []error {
	var errs []error

	// add ping here

	return errs
}
