-- The budget in Money's own words, whichever app it is read from (YNAB
-- today, Actual Budget next): internal/money/source names each word. The
-- tables before this held YNAB's words as YNAB sent them (its account types,
-- its goal codes, its words for how often); each app's package now says
-- them in Money's.
--
-- Nothing here is kept but what the budget app has, so the tables start
-- empty and the next sync reads the budget whole. Amounts are whole
-- thousandths of the budget's currency ("milli": YNAB's own unit, ten to a
-- cent) and are never sent to a screen. Each thing is found again by the
-- app's own id (outside_ref), and a row names another by that id.

-- +goose Up
DROP TABLE money_reads;
DROP TABLE money_scheduled;
DROP TABLE money_transactions;
DROP TABLE money_payees;
DROP TABLE money_accounts;
DROP TABLE money_categories;

-- Each category in each month: what was set aside, what went out of it,
-- what is left, and what it aims for.
CREATE TABLE money_categories (
    id             BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    outside_ref    TEXT        NOT NULL CHECK (length(outside_ref) BETWEEN 1 AND 100),
    -- The first day of the month the numbers are for.
    month          DATE        NOT NULL CHECK (EXTRACT(DAY FROM month) = 1),
    -- The app's id for the group, which a rename leaves alone.
    group_ref      TEXT        NOT NULL CHECK (length(group_ref) <= 100),
    group_name     TEXT        NOT NULL CHECK (length(group_name) <= 120),
    name           TEXT        NOT NULL CHECK (length(name) BETWEEN 1 AND 120),
    hidden         BOOLEAN     NOT NULL,
    budgeted_milli BIGINT      NOT NULL,
    -- Above zero for money spent from it.
    spent_milli    BIGINT      NOT NULL,
    balance_milli  BIGINT      NOT NULL,
    -- What it aims for: '' for nothing; spend and set_aside are limits,
    -- balance, balance_by and debt are pots.
    target_kind    TEXT        NOT NULL
        CHECK (target_kind IN ('', 'spend', 'set_aside', 'balance', 'balance_by', 'debt')),
    target_milli   BIGINT      NOT NULL CHECK (target_milli >= 0),
    target_percent INT         NOT NULL CHECK (target_percent BETWEEN 0 AND 100),
    sort_order     INT         NOT NULL DEFAULT 0,
    created_at     TIMESTAMPTZ NOT NULL,
    updated_at     TIMESTAMPTZ NOT NULL
);
CREATE UNIQUE INDEX money_categories_month_key ON money_categories (month, outside_ref);

CREATE TABLE money_accounts (
    id                      BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    outside_ref             TEXT        NOT NULL CHECK (length(outside_ref) BETWEEN 1 AND 100),
    name                    TEXT        NOT NULL CHECK (length(name) <= 200),
    kind                    TEXT        NOT NULL CHECK (kind IN ('checking', 'savings', 'cash', 'credit_card',
        'line_of_credit', 'mortgage', 'loan', 'investment', 'other_asset', 'other_liability')),
    on_budget               BOOLEAN     NOT NULL,
    closed                  BOOLEAN     NOT NULL,
    balance_milli           BIGINT      NOT NULL,
    cleared_balance_milli   BIGINT      NOT NULL,
    uncleared_balance_milli BIGINT      NOT NULL,
    created_at              TIMESTAMPTZ NOT NULL,
    updated_at              TIMESTAMPTZ NOT NULL
);
CREATE UNIQUE INDEX money_accounts_ref_key ON money_accounts (outside_ref);

CREATE TABLE money_payees (
    id                   BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    outside_ref          TEXT        NOT NULL CHECK (length(outside_ref) BETWEEN 1 AND 100),
    name                 TEXT        NOT NULL CHECK (length(name) <= 300),
    -- The account it stands for, when paying it is a transfer. '' otherwise.
    transfer_account_ref TEXT        NOT NULL CHECK (length(transfer_account_ref) <= 100),
    created_at           TIMESTAMPTZ NOT NULL,
    updated_at           TIMESTAMPTZ NOT NULL
);
CREATE UNIQUE INDEX money_payees_ref_key ON money_payees (outside_ref);

-- A transaction, or one line of a split: a line has its transaction's id in
-- parent_ref and takes its day, account, state and payee from it.
CREATE TABLE money_transactions (
    id                   BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    outside_ref          TEXT        NOT NULL CHECK (length(outside_ref) BETWEEN 1 AND 100),
    parent_ref           TEXT        NOT NULL CHECK (length(parent_ref) <= 100),
    account_ref          TEXT        NOT NULL CHECK (length(account_ref) <= 100),
    happened_on          DATE        NOT NULL,
    -- Negative is money out.
    amount_milli         BIGINT      NOT NULL,
    payee_ref            TEXT        NOT NULL CHECK (length(payee_ref) <= 100),
    payee_name           TEXT        NOT NULL CHECK (length(payee_name) <= 300),
    category_ref         TEXT        NOT NULL CHECK (length(category_ref) <= 100),
    category_name        TEXT        NOT NULL CHECK (length(category_name) <= 200),
    memo                 TEXT        NOT NULL CHECK (length(memo) <= 600),
    cleared              TEXT        NOT NULL CHECK (cleared IN ('uncleared', 'cleared', 'reconciled')),
    -- A parent has looked at it in the app. True where the app asks nobody.
    approved             BOOLEAN     NOT NULL,
    transfer_account_ref TEXT        NOT NULL CHECK (length(transfer_account_ref) <= 100),
    created_at           TIMESTAMPTZ NOT NULL,
    updated_at           TIMESTAMPTZ NOT NULL
);
CREATE UNIQUE INDEX money_transactions_ref_key ON money_transactions (outside_ref);
CREATE INDEX money_transactions_day_idx ON money_transactions (happened_on);
CREATE INDEX money_transactions_parent_idx ON money_transactions (parent_ref) WHERE parent_ref <> '';

-- What is set to come, and a row for each line of a split one.
CREATE TABLE money_scheduled (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    outside_ref   TEXT        NOT NULL CHECK (length(outside_ref) BETWEEN 1 AND 100),
    parent_ref    TEXT        NOT NULL CHECK (length(parent_ref) <= 100),
    account_ref   TEXT        NOT NULL CHECK (length(account_ref) <= 100),
    first_on      DATE        NOT NULL,
    next_on       DATE        NOT NULL,
    frequency     TEXT        NOT NULL CHECK (frequency IN ('once', 'daily', 'weekly', 'every_other_week',
        'twice_a_month', 'every_4_weeks', 'monthly', 'every_other_month', 'every_3_months', 'every_4_months',
        'twice_a_year', 'yearly', 'every_other_year', 'other')),
    amount_milli  BIGINT      NOT NULL,
    payee_ref     TEXT        NOT NULL CHECK (length(payee_ref) <= 100),
    payee_name    TEXT        NOT NULL CHECK (length(payee_name) <= 300),
    category_ref  TEXT        NOT NULL CHECK (length(category_ref) <= 100),
    category_name TEXT        NOT NULL CHECK (length(category_name) <= 200),
    memo          TEXT        NOT NULL CHECK (length(memo) <= 600),
    created_at    TIMESTAMPTZ NOT NULL,
    updated_at    TIMESTAMPTZ NOT NULL
);
CREATE UNIQUE INDEX money_scheduled_ref_key ON money_scheduled (outside_ref);

-- How far each kind of thing has been read, from which app's budget: the
-- app's own cursor, kept untouched and handed back. A budget read from
-- another app, or another budget, starts each again from nothing.
CREATE TABLE money_reads (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    kind       TEXT        NOT NULL CHECK (kind IN ('accounts', 'payees', 'transactions')),
    app        TEXT        NOT NULL CHECK (app ~ '^[a-z][a-z0-9_]{0,39}$'),
    budget     TEXT        NOT NULL CHECK (length(budget) BETWEEN 1 AND 100),
    cursor     TEXT        NOT NULL CHECK (length(cursor) <= 200),
    -- When it was last read whole; NULL for never.
    filled_at  TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);
CREATE UNIQUE INDEX money_reads_kind_key ON money_reads (kind);

-- +goose Down
DROP TABLE money_reads;
DROP TABLE money_scheduled;
DROP TABLE money_transactions;
DROP TABLE money_payees;
DROP TABLE money_accounts;
DROP TABLE money_categories;

CREATE TABLE money_categories (
    id                BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    outside_ref       TEXT        NOT NULL CHECK (length(outside_ref) BETWEEN 1 AND 100),
    month             DATE        NOT NULL CHECK (EXTRACT(DAY FROM month) = 1),
    group_name        TEXT        NOT NULL CHECK (length(group_name) <= 120),
    name              TEXT        NOT NULL CHECK (length(name) BETWEEN 1 AND 120),
    hidden            BOOLEAN     NOT NULL,
    budgeted_milli    BIGINT      NOT NULL,
    spent_milli       BIGINT      NOT NULL,
    sort_order        INT         NOT NULL DEFAULT 0,
    created_at        TIMESTAMPTZ NOT NULL,
    updated_at        TIMESTAMPTZ NOT NULL,
    balance_milli     BIGINT      NOT NULL DEFAULT 0,
    goal_type         TEXT        NOT NULL DEFAULT '' CHECK (length(goal_type) <= 20),
    goal_target_milli BIGINT      NOT NULL DEFAULT 0,
    goal_percent      INT         NOT NULL DEFAULT 0 CHECK (goal_percent BETWEEN 0 AND 100),
    group_ref         TEXT        NOT NULL DEFAULT '' CHECK (length(group_ref) <= 100)
);
CREATE UNIQUE INDEX money_categories_month_key ON money_categories (month, outside_ref);

CREATE TABLE money_accounts (
    id                      BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    outside_ref             TEXT        NOT NULL CHECK (length(outside_ref) BETWEEN 1 AND 100),
    name                    TEXT        NOT NULL CHECK (length(name) <= 200),
    kind                    TEXT        NOT NULL CHECK (length(kind) <= 40),
    on_budget               BOOLEAN     NOT NULL,
    closed                  BOOLEAN     NOT NULL,
    balance_milli           BIGINT      NOT NULL,
    cleared_balance_milli   BIGINT      NOT NULL,
    uncleared_balance_milli BIGINT      NOT NULL,
    created_at              TIMESTAMPTZ NOT NULL,
    updated_at              TIMESTAMPTZ NOT NULL
);
CREATE UNIQUE INDEX money_accounts_ref_key ON money_accounts (outside_ref);

CREATE TABLE money_payees (
    id                   BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    outside_ref          TEXT        NOT NULL CHECK (length(outside_ref) BETWEEN 1 AND 100),
    name                 TEXT        NOT NULL CHECK (length(name) <= 300),
    transfer_account_ref TEXT        NOT NULL CHECK (length(transfer_account_ref) <= 100),
    created_at           TIMESTAMPTZ NOT NULL,
    updated_at           TIMESTAMPTZ NOT NULL
);
CREATE UNIQUE INDEX money_payees_ref_key ON money_payees (outside_ref);

CREATE TABLE money_transactions (
    id                   BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    outside_ref          TEXT        NOT NULL CHECK (length(outside_ref) BETWEEN 1 AND 100),
    parent_ref           TEXT        NOT NULL CHECK (length(parent_ref) <= 100),
    account_ref          TEXT        NOT NULL CHECK (length(account_ref) <= 100),
    happened_on          DATE        NOT NULL,
    amount_milli         BIGINT      NOT NULL,
    payee_ref            TEXT        NOT NULL CHECK (length(payee_ref) <= 100),
    payee_name           TEXT        NOT NULL CHECK (length(payee_name) <= 300),
    category_ref         TEXT        NOT NULL CHECK (length(category_ref) <= 100),
    category_name        TEXT        NOT NULL CHECK (length(category_name) <= 200),
    memo                 TEXT        NOT NULL CHECK (length(memo) <= 600),
    cleared              TEXT        NOT NULL CHECK (cleared IN ('uncleared', 'cleared', 'reconciled')),
    approved             BOOLEAN     NOT NULL,
    flag                 TEXT        NOT NULL CHECK (length(flag) <= 20),
    transfer_account_ref TEXT        NOT NULL CHECK (length(transfer_account_ref) <= 100),
    created_at           TIMESTAMPTZ NOT NULL,
    updated_at           TIMESTAMPTZ NOT NULL,
    matched_ref          TEXT        NOT NULL DEFAULT '' CHECK (length(matched_ref) <= 100)
);
CREATE UNIQUE INDEX money_transactions_ref_key ON money_transactions (outside_ref);
CREATE INDEX money_transactions_day_idx ON money_transactions (happened_on);
CREATE INDEX money_transactions_parent_idx ON money_transactions (parent_ref) WHERE parent_ref <> '';

CREATE TABLE money_scheduled (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    outside_ref   TEXT        NOT NULL CHECK (length(outside_ref) BETWEEN 1 AND 100),
    account_ref   TEXT        NOT NULL CHECK (length(account_ref) <= 100),
    first_on      DATE        NOT NULL,
    next_on       DATE        NOT NULL,
    frequency     TEXT        NOT NULL CHECK (length(frequency) <= 40),
    amount_milli  BIGINT      NOT NULL,
    payee_name    TEXT        NOT NULL CHECK (length(payee_name) <= 300),
    category_name TEXT        NOT NULL CHECK (length(category_name) <= 200),
    memo          TEXT        NOT NULL CHECK (length(memo) <= 600),
    created_at    TIMESTAMPTZ NOT NULL,
    updated_at    TIMESTAMPTZ NOT NULL,
    parent_ref    TEXT        NOT NULL DEFAULT '' CHECK (length(parent_ref) <= 100)
);
CREATE UNIQUE INDEX money_scheduled_ref_key ON money_scheduled (outside_ref);

CREATE TABLE money_reads (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    kind       TEXT        NOT NULL CHECK (kind IN ('accounts', 'payees', 'transactions')),
    budget     TEXT        NOT NULL CHECK (length(budget) BETWEEN 1 AND 100),
    knowledge  BIGINT      NOT NULL CHECK (knowledge >= 0),
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    filled_at  TIMESTAMPTZ
);
CREATE UNIQUE INDEX money_reads_kind_key ON money_reads (kind);
