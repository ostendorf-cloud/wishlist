-- SPDX-License-Identifier: Apache-2.0

-- +goose Up
-- What guests pledged towards a wish. Only the queries in internal/db/queries/guest.sql name this
-- table: the owner of a list never learns what was pledged (ADR 0001 of the old repository), and a
-- test fails when another query file names it.
--
-- guest_key_hash is the SHA-256 of the key in the cookie of the guest. The key lets somebody
-- change or withdraw their own pledge without an account, and nothing else. The amount is in the
-- currency of the wish. The cap at the price and the exclusion with reservations are kept by the
-- guest service under the lock of the wish row, not by this table.

CREATE TABLE pledges (
    id uuid PRIMARY KEY,
    wish_id uuid NOT NULL REFERENCES wishes (id) ON DELETE CASCADE,
    guest_key_hash bytea NOT NULL CHECK (octet_length(guest_key_hash) = 32),
    guest_name text NOT NULL DEFAULT '',
    amount_cents bigint NOT NULL,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    CONSTRAINT pledges_amount_positive CHECK (amount_cents >= 1),
    CONSTRAINT pledges_name_length CHECK (char_length(guest_name) <= 60)
);

-- One pledge per guest and wish: a second one changes the first. It also indexes the wish_id
-- foreign key. It is no cap on a person: somebody with the link can clear the cookie and come back
-- as a new guest, which is inherent to guests without an account.
CREATE UNIQUE INDEX pledges_wish_guest_idx ON pledges (wish_id, guest_key_hash);

-- +goose Down
DROP TABLE pledges;
