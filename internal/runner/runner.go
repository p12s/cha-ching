package runner

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/robfig/cron/v3"

	"github.com/p12s/cha-ching/internal/config"
	"github.com/p12s/cha-ching/internal/model"
	"github.com/p12s/cha-ching/internal/repository/postgres"
	"github.com/p12s/cha-ching/internal/usecase"
)

type Runner struct {
	cfg  *config.Schedule
	cron *cron.Cron
	repo *postgres.Repo
	uc   *usecase.UseCase
}

//go:generate options-gen -out-filename=runner_options.gen.go -from-struct=Options
type Options struct {
	cfg  *config.Schedule `validate:"required"`
	repo *postgres.Repo   `validate:"required"`
	uc   *usecase.UseCase `validate:"required"`
}

func NewRunner(opts Options) *Runner {
	return &Runner{
		cfg:  opts.cfg,
		cron: cron.New(),
		repo: opts.repo,
		uc:   opts.uc,
	}
}

func (r *Runner) StartIncome(c context.Context) error {
	_, err := r.cron.AddFunc(r.cfg.Income, func() {
		r.incomeNotify(c)
	})
	if err != nil {
		return fmt.Errorf("income notify: %v", err)
	}

	r.cron.Start()

	return nil
}

func (r *Runner) Stop() {
	r.cron.Stop()
}

func (r *Runner) incomeNotify(c context.Context) {
	since := time.Now().Add(-24 * time.Hour)

	incomes, err := r.repo.GetIncomes(c, since)
	if err != nil {
		return
	}

	if len(incomes) == 0 {
		return
	}

	message := r.formatIncomeMessage(incomes)

	err = r.uc.Notify(c, message)
	if err != nil {
		return
	}
}

func (r *Runner) formatIncomeMessage(incomes []*model.Income) string {
	var builder strings.Builder

	builder.WriteString("📊 <b>Income report for the last 24 hours</b>\n\n")

	totalAmount := 0.0
	currencyMap := make(map[string]float64)

	for _, income := range incomes {
		builder.WriteString(fmt.Sprintf(
			"💰 <b>%.2f %s</b>\n"+
				"📅 Day: %s\n"+
				"🕐 Created: %s\n\n",
			income.Amount.InexactFloat64(),
			income.CurrencyCode,
			income.Date,
			income.CreatedAt,
		))

		currencyMap[income.CurrencyCode] += income.Amount.InexactFloat64()
		totalAmount += income.Amount.InexactFloat64()
	}

	builder.WriteString("<b>📈 Sum:</b>\n")

	for currency, amount := range currencyMap {
		builder.WriteString(fmt.Sprintf("• %.2f %s\n", amount, currency))
	}

	builder.WriteString(fmt.Sprintf("\n<b>📊 Total records:</b> %d", len(incomes)))

	return builder.String()
}
