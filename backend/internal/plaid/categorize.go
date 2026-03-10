package plaid

import "github.com/zachlefevre/ledger/backend/internal/domain"

type AccountMapping struct {
	DebitAccount  string
	DebitType     domain.AccountType
	CreditAccount string
	CreditType    domain.AccountType
}

// CategoryMap maps Plaid's personal_finance_category.primary to ledger accounts.
// Positive Plaid amounts = money out (expense), negative = money in (income).
var CategoryMap = map[string]AccountMapping{
	"FOOD_AND_DRINK": {
		DebitAccount: "Food & Dining", DebitType: domain.AccountTypeExpense,
		CreditAccount: "Checking", CreditType: domain.AccountTypeAsset,
	},
	"TRANSPORTATION": {
		DebitAccount: "Transportation", DebitType: domain.AccountTypeExpense,
		CreditAccount: "Checking", CreditType: domain.AccountTypeAsset,
	},
	"GENERAL_MERCHANDISE": {
		DebitAccount: "Shopping", DebitType: domain.AccountTypeExpense,
		CreditAccount: "Checking", CreditType: domain.AccountTypeAsset,
	},
	"ENTERTAINMENT": {
		DebitAccount: "Entertainment", DebitType: domain.AccountTypeExpense,
		CreditAccount: "Checking", CreditType: domain.AccountTypeAsset,
	},
	"RENT_AND_UTILITIES": {
		DebitAccount: "Rent & Utilities", DebitType: domain.AccountTypeExpense,
		CreditAccount: "Checking", CreditType: domain.AccountTypeAsset,
	},
	"PERSONAL_CARE": {
		DebitAccount: "Personal Care", DebitType: domain.AccountTypeExpense,
		CreditAccount: "Checking", CreditType: domain.AccountTypeAsset,
	},
	"MEDICAL": {
		DebitAccount: "Healthcare", DebitType: domain.AccountTypeExpense,
		CreditAccount: "Checking", CreditType: domain.AccountTypeAsset,
	},
	"TRAVEL": {
		DebitAccount: "Travel", DebitType: domain.AccountTypeExpense,
		CreditAccount: "Checking", CreditType: domain.AccountTypeAsset,
	},
	"LOAN_PAYMENTS": {
		DebitAccount: "Loan Payments", DebitType: domain.AccountTypeExpense,
		CreditAccount: "Checking", CreditType: domain.AccountTypeAsset,
	},
	"TRANSFER_IN": {
		DebitAccount: "Checking", DebitType: domain.AccountTypeAsset,
		CreditAccount: "Transfer In", CreditType: domain.AccountTypeIncome,
	},
	"TRANSFER_OUT": {
		DebitAccount: "Transfer Out", DebitType: domain.AccountTypeExpense,
		CreditAccount: "Checking", CreditType: domain.AccountTypeAsset,
	},
	"INCOME": {
		DebitAccount: "Checking", DebitType: domain.AccountTypeAsset,
		CreditAccount: "Salary Income", CreditType: domain.AccountTypeIncome,
	},
}

// DefaultExpenseMapping is used when the Plaid category is unknown.
var DefaultExpenseMapping = AccountMapping{
	DebitAccount: "General Expenses", DebitType: domain.AccountTypeExpense,
	CreditAccount: "Checking", CreditType: domain.AccountTypeAsset,
}

// Categorize returns the account mapping for a Plaid category.
// For income (negative amounts), it swaps to the income mapping.
func Categorize(category string, amountCents int64) AccountMapping {
	// Negative Plaid amount = money in (income)
	if amountCents < 0 {
		if m, ok := CategoryMap["INCOME"]; ok {
			return m
		}
	}

	if m, ok := CategoryMap[category]; ok {
		return m
	}
	return DefaultExpenseMapping
}
