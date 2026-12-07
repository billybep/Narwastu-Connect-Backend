package admin

import (
	"app/internal/finance"
	"testing"
	"time"
)

type mockFinanceAdminRepo struct {
	accounts          []finance.Account
	balances          map[uint]int64
	atomicCalls       int
	lastTx            *finance.Transaction
	lastDelta         int64
	getBalanceCalls   int
	batchSummaryCalls int
}

func (m *mockFinanceAdminRepo) CreateTransaction(tx *finance.Transaction) error {
	m.lastTx = tx
	return nil
}

func (m *mockFinanceAdminRepo) CreateTransactionAndUpdateBalance(tx *finance.Transaction, delta int64) error {
	m.atomicCalls++
	m.lastTx = tx
	m.lastDelta = delta
	if m.balances == nil {
		m.balances = make(map[uint]int64)
	}
	m.balances[tx.AccountID] += delta
	return nil
}

func (m *mockFinanceAdminRepo) GetTransactions(accountID uint) ([]finance.Transaction, error) {
	return nil, nil
}

func (m *mockFinanceAdminRepo) UpdateBalance(accountID uint, delta int64) error {
	return nil
}

func (m *mockFinanceAdminRepo) GetAccounts() ([]finance.Account, error) {
	return m.accounts, nil
}

func (m *mockFinanceAdminRepo) GetBalance(accountID uint) (int64, error) {
	m.getBalanceCalls++
	return m.balances[accountID], nil
}

func (m *mockFinanceAdminRepo) GetAccountsWithBalances() ([]finance.WeeklySummary, error) {
	m.batchSummaryCalls++
	summaries := make([]finance.WeeklySummary, 0, len(m.accounts))
	for _, acc := range m.accounts {
		summaries = append(summaries, finance.WeeklySummary{
			AccountID:      acc.ID,
			AccountName:    acc.Name,
			Description:    acc.Description,
			ClosingBalance: m.balances[acc.ID],
		})
	}
	return summaries, nil
}

func (m *mockFinanceAdminRepo) FindWeeklyTransactions(accountID uint, start, end time.Time) ([]finance.Transaction, error) {
	return nil, nil
}

func TestFinanceAdminServiceAtomicAndBatch(t *testing.T) {
	repo := &mockFinanceAdminRepo{
		accounts: []finance.Account{
			{ID: 1, Name: "Kas", Description: "Utama"},
		},
		balances: map[uint]int64{1: 5000},
	}
	svc := NewService(repo)

	if err := svc.CreateIncome(1, 2000, "Persembahan"); err != nil {
		t.Fatalf("CreateIncome error: %v", err)
	}
	if repo.atomicCalls != 1 || repo.lastDelta != 2000 || repo.balances[1] != 7000 {
		t.Fatalf("unexpected income state: calls=%d delta=%d balance=%d", repo.atomicCalls, repo.lastDelta, repo.balances[1])
	}

	if err := svc.CreateExpense(1, 1500, "Operasional"); err != nil {
		t.Fatalf("CreateExpense error: %v", err)
	}
	if repo.atomicCalls != 2 || repo.lastDelta != -1500 || repo.balances[1] != 5500 {
		t.Fatalf("unexpected expense state: calls=%d delta=%d balance=%d", repo.atomicCalls, repo.lastDelta, repo.balances[1])
	}

	if err := svc.CreateIncome(1, 0, "Invalid"); err == nil {
		t.Fatal("expected error for zero amount")
	}

	summaries, err := svc.GetWeeklySummary()
	if err != nil {
		t.Fatalf("GetWeeklySummary error: %v", err)
	}
	if repo.batchSummaryCalls != 1 || repo.getBalanceCalls != 0 {
		t.Fatalf("batch=%d getBalance=%d, want 1 and 0", repo.batchSummaryCalls, repo.getBalanceCalls)
	}
	if len(summaries) != 1 || summaries[0].ClosingBalance != 5500 {
		t.Fatalf("unexpected summaries: %+v", summaries)
	}
}
