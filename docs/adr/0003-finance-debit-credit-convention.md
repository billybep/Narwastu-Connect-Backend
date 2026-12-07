# ADR-0003: Finance `DEBIT`/`CREDIT` Convention vs. Admin Dashboard Trend Query

- **Date:** 2026-12-07
- **Status:** Accepted (Pending Frontend Alignment)

## Context

Code inspection across the finance and dashboard modules revealed an inverted `DEBIT`/`CREDIT` interpretation:
- `internal/finance/service.go` (`AddTransaction`, `GetWeeklyReport`) and `internal/finance/admin/service.go` (`CreateIncome`, `CreateExpense`) treat **`DEBIT` as income (`+amount`)** and **`CREDIT` as expense (`-amount`)** (matching bank-account/cash-book terminology).
- `internal/admin/dashboard/repository.go` (`GetFinanceTrend`) sums **`CREDIT` as `income`** and **`DEBIT` as `expense`**.

## Decision

Under Strict Backward Compatibility API v1, **do not silently flip** the SQL aggregation in `GetFinanceTrend` until the live Admin Dashboard frontend is verified to confirm whether its chart UI currently swaps or expects the existing `income`/`expense` field values.

Meanwhile, `AddTransaction`, `CreateIncome`, and `CreateExpense` have been hardened with atomic `db.Transaction` updates (`balance = balance + ?`) preserving the existing `DEBIT` = `+amount`, `CREDIT` = `-amount` balance semantics.

## Consequences

- Existing balance calculations and dashboard charts remain consistent with historical production behavior.
- Changing `GetFinanceTrend` in the future requires coordinated verification with the Admin Dashboard UI (and a targeted migration or API release note if needed).
