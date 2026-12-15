-- The rest of the budget as the budget app (YNAB) has it: its accounts, who
-- is paid, every transaction of the year that is kept with its split, and
-- what is scheduled to come. Each is found again by the budget app's own id
-- (outside_ref); a row names another by that id, not by ours, so they can be
-- read in any order and a thing the budget app deleted takes nothing with
-- it. Amounts are whole milliunits and are never sent to a screen.

-- +goose Up
CREATE TABLE money_accounts (
    id                      BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    outside_ref             TEXT        NOT NULL CHECK (length(outside_ref) BETWEEN 1 AND 100),
    name                    TEXT        NOT NULL CHECK (length(name) <= 200),
    -- The budget app's word for it: checking, savings, creditCard, ...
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
    -- The account it stands for, when paying it is a transfer. '' otherwise.
    transfer_account_ref TEXT        NOT NULL CHECK (length(transfer_account_ref) <= 100),
    created_at           TIMESTAMPTZ NOT NULL,
    updated_at           TIMESTAMPTZ NOT NULL
);
CREATE UNIQUE INDEX money_payees_ref_key ON money_payees (outside_ref);

-- A transaction, or one line of a split: a line has its transaction's id in
-- parent_ref and takes its day and account from it.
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
    approved             BOOLEAN     NOT NULL,
    flag                 TEXT        NOT NULL CHECK (length(flag) <= 20),
    transfer_account_ref TEXT        NOT NULL CHECK (length(transfer_account_ref) <= 100),
    created_at           TIMESTAMPTZ NOT NULL,
    updated_at           TIMESTAMPTZ NOT NULL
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
    -- The budget app's word for how often: never, monthly, everyOtherWeek, ...
    frequency     TEXT        NOT NULL CHECK (length(frequency) <= 40),
    amount_milli  BIGINT      NOT NULL,
    payee_name    TEXT        NOT NULL CHECK (length(payee_name) <= 300),
    category_name TEXT        NOT NULL CHECK (length(category_name) <= 200),
    memo          TEXT        NOT NULL CHECK (length(memo) <= 600),
    created_at    TIMESTAMPTZ NOT NULL,
    updated_at    TIMESTAMPTZ NOT NULL
);
CREATE UNIQUE INDEX money_scheduled_ref_key ON money_scheduled (outside_ref);

-- How far each kind of thing has been read: the budget app counts its
-- changes, and a read that says how far it got is sent only what came
-- after. A parent who picks another budget starts each again from nothing.
CREATE TABLE money_reads (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    kind       TEXT        NOT NULL CHECK (kind IN ('accounts', 'payees', 'transactions')),
    budget     TEXT        NOT NULL CHECK (length(budget) BETWEEN 1 AND 100),
    knowledge  BIGINT      NOT NULL CHECK (knowledge >= 0),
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
