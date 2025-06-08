package runner

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/robfig/cron/v3"
	"go.uber.org/zap"

	"github.com/p12s/cha-ching/internal/client/telegram"
	"github.com/p12s/cha-ching/internal/repository/postgres"
)

type Runner struct {
	logger          *zap.Logger
	cron            *cron.Cron
	repo            *postgres.Repo
	telegramService *telegram.TelegramService
}

func NewRunner(
	logger *zap.Logger,
	repo *postgres.Repo,
	telegramService *telegram.TelegramService,
) *Runner {
	return &Runner{
		logger:          logger,
		cron:            cron.New(),
		repo:            repo,
		telegramService: telegramService,
	}
}

func (r *Runner) Start() error {
	_, err := r.cron.AddFunc("0 7 * * *", r.checkIncomeAndNotify)
	if err != nil {
		return fmt.Errorf("failed to add cron job: %w", err)
	}

	r.cron.Start()
	r.logger.Info("Runner started, cron job scheduled for 7:00 AM daily")

	return nil
}

func (r *Runner) Stop() {
	r.cron.Stop()
	r.logger.Info("Runner stopped")
}

func (r *Runner) checkIncomeAndNotify() {
	ctx := context.Background()

	since := time.Now().Add(-24 * time.Hour)

	incomes, err := r.repo.GetRecentIncome(ctx, since)
	if err != nil {
		r.logger.Error("Failed to get recent income", zap.Error(err))
		return
	}

	if len(incomes) == 0 {
		r.logger.Info("No recent income records found")
		return
	}

	message := r.formatIncomeMessage(incomes)

	err = r.telegramService.SendMessage(message)
	if err != nil {
		r.logger.Error("Failed to send telegram message", zap.Error(err))
		return
	}

	r.logger.Info("Income notification sent", zap.Int("records_count", len(incomes)))
}

func (r *Runner) formatIncomeMessage(incomes []postgres.IncomeWithSource) string {
	var builder strings.Builder

	builder.WriteString("📊 <b>Income report for the last 24 hours</b>\n\n")

	totalAmount := 0.0
	currencyMap := make(map[string]float64)

	for _, income := range incomes {
		builder.WriteString(fmt.Sprintf(
			"💰 <b>%.2f %s</b>\n"+
				"📅 Day: %s\n"+
				"📍 Source: %s\n"+
				"📝 Description: %s\n"+
				"🕐 Created: %s\n\n",
			income.Amount,
			income.CurrencyCode,
			income.Date,
			income.SourceName,
			income.SourceDescription,
			income.CreatedAt,
		))

		currencyMap[income.CurrencyCode] += income.Amount
		totalAmount += income.Amount
	}

	builder.WriteString("<b>📈 Sum:</b>\n")
	for currency, amount := range currencyMap {
		builder.WriteString(fmt.Sprintf("• %.2f %s\n", amount, currency))
	}

	builder.WriteString(fmt.Sprintf("\n<b>📊 Total records:</b> %d", len(incomes)))

	return builder.String()
}

// RunOnce - method for testing or manual execution
func (r *Runner) RunOnce() {
	r.logger.Info("Running income check manually")
	r.checkIncomeAndNotify()
}
