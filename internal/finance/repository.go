package finance

import (
	"time"

	"gorm.io/gorm"
)

type Repository interface {
	GetAccounts() ([]Account, error)
	GetTransactions(accountID uint) ([]Transaction, error)
	CreateTransaction(tx *Transaction) error
	CreateTransactionAndUpdateBalance(tx *Transaction, delta int64) error
	GetBalance(accountID uint) (int64, error)
	GetAccountsWithBalances() ([]WeeklySummary, error)
	FindWeeklyTransactions(accountID uint, start, end time.Time) ([]Transaction, error)
	UpdateBalance(accountID uint, delta int64) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db}
}

func (r *repository) GetAccounts() ([]Account, error) {
	var accounts []Account
	err := r.db.Find(&accounts).Error
	return accounts, err
}

func (r *repository) GetTransactions(accountID uint) ([]Transaction, error) {
	var transactions []Transaction
	err := r.db.Where("account_id = ?", accountID).Order("date DESC").Find(&transactions).Error
	return transactions, err
}

func (r *repository) CreateTransaction(tx *Transaction) error {
	return r.db.Create(tx).Error
}

// CreateTransactionAndUpdateBalance inserts a transaction and atomically applies the balance delta in a single DB transaction.
func (r *repository) CreateTransactionAndUpdateBalance(tx *Transaction, delta int64) error {
	return r.db.Transaction(func(txDB *gorm.DB) error {
		if err := txDB.Create(tx).Error; err != nil {
			return err
		}
		return ApplyBalanceDelta(txDB, tx.AccountID, delta)
	})
}

// GetAccountsWithBalances fetches all accounts and their current balances in a single LEFT JOIN query.
func (r *repository) GetAccountsWithBalances() ([]WeeklySummary, error) {
	var summaries []WeeklySummary
	err := r.db.Raw(`
		SELECT
			a.id AS account_id,
			a.name AS account_name,
			a.description AS description,
			COALESCE(b.balance, 0) AS closing_balance
		FROM accounts a
		LEFT JOIN (
			SELECT DISTINCT ON (account_id) account_id, balance
			FROM balances
			ORDER BY account_id, id ASC
		) b ON b.account_id = a.id
		ORDER BY a.id ASC
	`).Scan(&summaries).Error
	return summaries, err
}

func (r *repository) GetBalance(accountID uint) (int64, error) {
	var bal Balance
	err := r.db.Where("account_id = ?", accountID).FirstOrCreate(&bal, Balance{
		AccountID: accountID,
		Balance:   0,
	}).Error

	if err != nil {
		// kalau belum ada record balance, default 0
		if err == gorm.ErrRecordNotFound {
			return 0, nil
		}
		return 0, err
	}
	return bal.Balance, nil
}

// --- Weekly transactions per account
func (r *repository) FindWeeklyTransactions(accountID uint, start, end time.Time) ([]Transaction, error) {
	var txs []Transaction
	err := r.db.
		Where("account_id = ? AND DATE(date) BETWEEN ? AND ?", accountID,
			start.Format("2006-01-02"), end.Format("2006-01-02")).
		Order("date ASC").
		Find(&txs).Error
	return txs, err
}

// ApplyBalanceDelta atomically increments or initializes an account's balance row.
func ApplyBalanceDelta(db *gorm.DB, accountID uint, delta int64) error {
	now := time.Now()
	res := db.Model(&Balance{}).
		Where("account_id = ?", accountID).
		Updates(map[string]any{
			"balance":      gorm.Expr("balance + ?", delta),
			"last_updated": now,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		bal := Balance{
			AccountID:   accountID,
			Balance:     delta,
			LastUpdated: now,
		}
		return db.Create(&bal).Error
	}
	return nil
}

// Simpan / update saldo saat ada transaksi
func (r *repository) UpdateBalance(accountID uint, delta int64) error {
	return ApplyBalanceDelta(r.db, accountID, delta)
}
