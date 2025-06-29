package runner

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/mymmrac/telego"

	"github.com/robfig/cron/v3"

	"github.com/p12s/cha-ching/internal/config"
	"github.com/p12s/cha-ching/internal/model"
	"github.com/p12s/cha-ching/internal/repository/postgres"
	"github.com/p12s/cha-ching/internal/usecase"
)

const pullPeriodInMinutes = 1 * time.Minute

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

func (r *Runner) Run(c context.Context) error {
	_, err := r.cron.AddFunc(r.cfg.Income, func() {
		r.incomeNotify(c)
	})
	if err != nil {
		return fmt.Errorf("income notify: %v", err)
	}

	r.cron.Start()

	go r.pullTgUpdates(c)

	return nil
}

func (r *Runner) Stop() {
	r.cron.Stop()
}

func (r *Runner) incomeNotify(c context.Context) {
	incomes, err := r.repo.GetIncomes(c, time.Now())
	if err != nil {
		fmt.Println("income notify, get incomes:", err)
		return
	}

	if len(incomes) == 0 {
		fmt.Println("income notify, get incomes == 0")
		return
	}

	message := r.formatIncomeMessage(incomes)
	var chatID int64 = 1
	err = r.uc.Notify(c, message, chatID)
	if err != nil {
		fmt.Println("income notify, notify:", err)
		return
	}
}

func (r *Runner) formatIncomeMessage(incomes []*model.Income) string {
	var builder strings.Builder

	builder.WriteString("📊 <b>Income report for today</b>\n\n")

	totalAmount := 0.0
	currencyMap := make(map[string]float64)

	for _, income := range incomes {
		builder.WriteString(fmt.Sprintf(
			"💰 <b>%.2f %s</b>\n"+
				"📅 Day: %s\n"+
				"🕐 Created: %s\n\n",
			income.Amount.InexactFloat64(),
			income.CurrencyCode,
			income.Date.Format("2006-01-02"),
			income.CreatedAt.Format("2006-01-02 15:04:05"),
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

func (r *Runner) pullTgUpdates(c context.Context) {
	offset := 0

	for {
		select {
		case <-c.Done():
			return
		default:
			items, err := r.uc.Chat.GetUpdates(c, offset)
			if err != nil {
				fmt.Println("pull tg updates, get updates:", err)
				continue
			}
			if 0 == len(items) {
				continue
			}

			for _, item := range items {
				err := r.handleUpdate(c, item)
				if err != nil {
					fmt.Println("pull tg updates, handle update:", err)
				}
			}

			offset = items[len(items)-1].UpdateID + 1

			time.Sleep(pullPeriodInMinutes)
		}
	}
}

// handleUpdate обрабатывает разные типы обновлений от Telegram
func (r *Runner) handleUpdate(c context.Context, update telego.Update) error {
	var err error

	switch {
	case update.Message != nil:
		fallthrough
	case update.EditedMessage != nil:
		err = r.handleMessage(update.Message)

	default:
		err = fmt.Errorf("unhandled update type: %+v\n", update)
	}

	return err
}

func (r *Runner) handleMessage(message *telego.Message) error {
	if message.From != nil {
		fmt.Printf("💬 Message from user:\n")
		fmt.Printf("  ID: %d\n", message.From.ID)
		fmt.Printf("  Username: %s\n", message.From.Username)
		fmt.Printf("  FirstName: %s\n", message.From.FirstName)
		fmt.Printf("  LastName: %s\n", message.From.LastName)
	}
	fmt.Printf("  Text: %s\n\n", message.Text)

	return nil
}
