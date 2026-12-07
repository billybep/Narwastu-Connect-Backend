-- Performance indexes for hot queries across finance, events, members, and warta_jemaats.

CREATE INDEX IF NOT EXISTS idx_transactions_account_date
    ON transactions (account_id, date DESC);

CREATE INDEX IF NOT EXISTS idx_balances_account_id
    ON balances (account_id);

CREATE INDEX IF NOT EXISTS idx_events_date_time
    ON events (date_time);

CREATE INDEX IF NOT EXISTS idx_members_is_active
    ON members (is_active)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_members_full_name
    ON members (full_name)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_members_birthday_month_day
    ON members (
        (EXTRACT(MONTH FROM date_of_birth AT TIME ZONE 'UTC')),
        (EXTRACT(DAY FROM date_of_birth AT TIME ZONE 'UTC'))
    )
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_warta_jemaats_created_at
    ON warta_jemaats (created_at DESC);
