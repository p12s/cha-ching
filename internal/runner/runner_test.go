package runner

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"

	"github.com/p12s/cha-ching/internal/repository/postgres"
)

func TestFormatIncomeMessage(t *testing.T) {
	logger := zap.NewNop()
	runner := &Runner{logger: logger}

	incomes := []postgres.IncomeWithSource{
		{
			Income: postgres.Income{
				ID:           1,
				Amount:       1000.50,
				CurrencyCode: "USD",
				Date:         "2025-01-07",
				SourceID:     1,
				CreatedAt:    "2025-01-07T08:00:00Z",
			},
			SourceName:        "Зарплата",
			SourceDescription: "Основная работа",
		},
		{
			Income: postgres.Income{
				ID:           2,
				Amount:       500.00,
				CurrencyCode: "USD",
				Date:         "2025-01-07",
				SourceID:     2,
				CreatedAt:    "2025-01-07T09:00:00Z",
			},
			SourceName:        "Фриланс",
			SourceDescription: "Дополнительный доход",
		},
	}

	message := runner.formatIncomeMessage(incomes)

	assert.Contains(t, message, "📊 <b>Income report for the last 24 hours</b>")
	assert.Contains(t, message, "1000.50 USD")
	assert.Contains(t, message, "500.00 USD")
	assert.Contains(t, message, "Зарплата")
	assert.Contains(t, message, "Фриланс")
	assert.Contains(t, message, "1500.50 USD")
	assert.Contains(t, message, "<b>📊 Total records:</b> 2")
}

func TestFormatIncomeMessageEmpty(t *testing.T) {
	logger := zap.NewNop()
	runner := &Runner{logger: logger}

	incomes := []postgres.IncomeWithSource{}
	message := runner.formatIncomeMessage(incomes)

	assert.Contains(t, message, "📊 <b>Income report for the last 24 hours</b>")
	assert.Contains(t, message, "<b>📊 Total records:</b> 0")
}
