package finance

import (
	"errors"
	"testing"
	"time"
)

type mockFinanceRepo struct {
	accounts       []Account
	balances       map[uint]int64
	weeklyTxs      []Transaction
	createdTx      *Transaction
	createTxErr    error
	updateCalled   bool
	lastUpdateID   uint
	lastUpdateDiff int64
}

func (m *mockFinanceRepo) GetAccounts() ([]Account, error) {
	return m.accounts, nil
}

func (m *mockFinanceRepo) GetTransactions(accountID uint) ([]Transaction, error) {
	return m.weeklyTxs, nil
}

func (m *mockFinanceRepo) CreateTransaction(tx *Transaction) error {
	if m.createTxErr != nil {
		return m.createTxErr
	}
	m.createdTx = tx
	return nil
}

func (m *mockFinanceRepo) GetBalance(accountID uint) (int64, error) {
	return m.balances[accountID], nil
}

func (m *mockFinanceRepo) FindWeeklyTransactions(accountID uint, start, end time.Time) ([]Transaction, error) {
	return m.weeklyTxs, nil
}

func (m *mockFinanceRepo) UpdateBalance(accountID uint, delta int64) error {
	m.updateCalled = true
	m.lastUpdateID = accountID
	m.lastUpdateDiff = delta
	if m.balances == nil {
		m.balances = make(map[uint]int64)
	}
	m.balances[accountID] += delta
	return nil
}

func TestAddTransaction(t *testing.T) {
	t.Run("DEBIT increments balance without concrete repo panic", func(t *testing.T) {
		repo := &mockFinanceRepo{balances: map[uint]int64{1: 1000}}
		svc := NewService(repo)

		err := svc.AddTransaction(&Transaction{AccountID: 1, Type: "DEBIT", Amount: 500})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !repo.updateCalled || repo.lastUpdateID != 1 || repo.lastUpdateDiff != 500 {
			t.Fatalf("unexpected UpdateBalance call: called=%v id=%d delta=%d", repo.updateCalled, repo.lastUpdateID, repo.lastUpdateDiff)
		}
		if repo.balances[1] != 1500 {
			t.Fatalf("balance = %d, want 1500", repo.balances[1])
		}
	})

	t.Run("CREDIT decrements balance", func(t *testing.T) {
		repo := &mockFinanceRepo{balances: map[uint]int64{2: 2000}}
		svc := NewService(repo)

		err := svc.AddTransaction(&Transaction{AccountID: 2, Type: "CREDIT", Amount: 750})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if repo.lastUpdateDiff != -750 || repo.balances[2] != 1250 {
			t.Fatalf("delta=%d balance=%d, want -750 and 1250", repo.lastUpdateDiff, repo.balances[2])
		}
	})

	t.Run("CreateTransaction error prevents UpdateBalance", func(t *testing.T) {
		repo := &mockFinanceRepo{createTxErr: errors.New("db insert failed")}
		svc := NewService(repo)

		err := svc.AddTransaction(&Transaction{AccountID: 1, Type: "DEBIT", Amount: 100})
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if repo.updateCalled {
			t.Fatal("UpdateBalance must not be called when CreateTransaction fails")
		}
	})
}

func TestWeeklyReportsAndSummary(t *testing.T) {
	repo := &mockFinanceRepo{
		accounts: []Account{
			{ID: 1, Name: "Kas Umum", Description: "Operasional"},
			{ID: 2, Name: "Kas Pembangunan", Description: "Gedung"},
		},
		balances: map[uint]int64{
			1: 10000,
			2: 25000,
		},
		weeklyTxs: []Transaction{
			{ID: 10, AccountID: 1, Date: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC), Type: "DEBIT", Amount: 3000, Description: "Persembahan"},
			{ID: 11, AccountID: 1, Date: time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC), Type: "CREDIT", Amount: 1000, Description: "Listrik"},
		},
	}
	svc := NewService(repo)

	summaries, err := svc.GetWeeklySummary()
	if err != nil {
		t.Fatalf("GetWeeklySummary error: %v", err)
	}
	if len(summaries) != 2 || summaries[0].AccountName != "Kas Umum" || summaries[0].ClosingBalance != 10000 {
		t.Fatalf("unexpected summaries: %+v", summaries)
	}

	report, err := svc.GetWeeklyReport(1)
	if err != nil {
		t.Fatalf("GetWeeklyReport error: %v", err)
	}
	if report.AccountName != "Kas Umum" || report.OpeningBalance != 10000 || report.ClosingBalance != 12000 {
		t.Fatalf("unexpected report: %+v", report)
	}

	dtos, _, _, err := svc.GetWeeklyTransactions(1)
	if err != nil {
		t.Fatalf("GetWeeklyTransactions error: %v", err)
	}
	if len(dtos) != 2 || dtos[0].Date != "2026-12-01" {
		t.Fatalf("unexpected transaction DTOs: %+v", dtos)
	}
}
