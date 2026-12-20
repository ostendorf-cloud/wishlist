-- SPDX-License-Identifier: Apache-2.0

-- +goose Up
-- The lists of an owner and the wishes on them. Nothing here refers to what a guest
-- took: that half of the schema is in the next migration, and the queries of the owner
-- never touch it.

CREATE TABLE lists (
    id uuid PRIMARY KEY,
    owner_id uuid NOT NULL REFERENCES owners (id) ON DELETE CASCADE,
    title text NOT NULL,
    occasion text NOT NULL DEFAULT '',
    event_date date,
    greeting text NOT NULL DEFAULT '',
    -- The guest link. NULL turns it off. A rotation is a new value, which ends every link
    -- handed out before.
    share_token text UNIQUE,
    -- Off closes the list for guests: they still see it and can give a wish back, but they
    -- cannot take a wish.
    reserve_open boolean NOT NULL DEFAULT true,
    archived boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    CONSTRAINT lists_title_not_empty CHECK (length(btrim(title)) > 0)
);

CREATE INDEX lists_owner_idx ON lists (owner_id, archived, created_at DESC);

CREATE TABLE wishes (
    id uuid PRIMARY KEY,
    list_id uuid NOT NULL REFERENCES lists (id) ON DELETE CASCADE,
    title text NOT NULL,
    description text NOT NULL DEFAULT '',
    url text NOT NULL DEFAULT '',
    shop text NOT NULL DEFAULT '',
    -- NULL is a wish without a price, which guests see as unknown rather than free.
    price_cents bigint,
    currency text NOT NULL DEFAULT 'EUR',
    -- 0 an idea, 1 normal, 2 the most wanted.
    priority smallint NOT NULL DEFAULT 1,
    quantity integer NOT NULL DEFAULT 1,
    -- The manual order inside the list, ascending, ties broken by the ID.
    position integer NOT NULL DEFAULT 0,
    archived boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    CONSTRAINT wishes_title_not_empty CHECK (length(btrim(title)) > 0),
    CONSTRAINT wishes_priority_range CHECK (priority BETWEEN 0 AND 2),
    CONSTRAINT wishes_quantity_positive CHECK (quantity >= 1),
    CONSTRAINT wishes_price_not_negative CHECK (price_cents IS NULL OR price_cents >= 0),
    CONSTRAINT wishes_currency_code CHECK (currency ~ '^[A-Z]{3}$')
);

CREATE INDEX wishes_list_idx ON wishes (list_id, archived, position, id);
