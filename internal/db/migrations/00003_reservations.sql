-- SPDX-License-Identifier: Apache-2.0

-- +goose Up
-- What guests took. Only the queries in internal/db/queries/guest.sql name this table: the
-- owner of a list never learns what was taken (ADR 0001 of the old repository), and a test fails
-- when another query file names it.
--
-- guest_key_hash is the SHA-256 of the key in the cookie of the guest. The key lets somebody
-- undo their own entry without an account, and nothing else.

CREATE TABLE reservations (
    id uuid PRIMARY KEY,
    wish_id uuid NOT NULL REFERENCES wishes (id) ON DELETE CASCADE,
    guest_key_hash bytea NOT NULL CHECK (octet_length(guest_key_hash) = 32),
    guest_name text NOT NULL DEFAULT '',
    quantity integer NOT NULL DEFAULT 1,
    -- reserved: taken care of. bought: already in the cupboard. Both hide the wish from the
    -- other guests in the same way.
    state text NOT NULL DEFAULT 'reserved',
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    CONSTRAINT reservations_state CHECK (state IN ('reserved', 'bought')),
    CONSTRAINT reservations_quantity_positive CHECK (quantity >= 1),
    CONSTRAINT reservations_name_length CHECK (char_length(guest_name) <= 60)
);

-- One entry per guest and wish: a second click edits the first, so a reload cannot take a
-- wish twice. It also indexes the wish_id foreign key. It is no cap on a person: somebody with
-- the link can clear the cookie and come back as a new guest, which is inherent to guests
-- without an account.
CREATE UNIQUE INDEX reservations_wish_guest_idx ON reservations (wish_id, guest_key_hash);
