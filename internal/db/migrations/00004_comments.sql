-- SPDX-License-Identifier: Apache-2.0

-- +goose Up
-- What guests wrote on a wish and what the owner answered. A thread is private: only the guest who
-- wrote the comments and the owner of the list see it. The owner queries never read
-- guest_key_hash and nothing here joins to reservations, so the owner learns no more about a
-- guest than the name the guest typed for the comment (ADR 0001 of the old repository). A test
-- fails when an owner query names the column.

CREATE TABLE comments (
    id uuid PRIMARY KEY,
    wish_id uuid NOT NULL REFERENCES wishes (id) ON DELETE CASCADE,
    -- SHA-256 of the guest key. Only the guest queries read it; the owner queries never do.
    guest_key_hash bytea NOT NULL CHECK (octet_length(guest_key_hash) = 32),
    -- A name the guest typed for this comment. Never the name of a reservation.
    name text NOT NULL DEFAULT '',
    body text NOT NULL,
    created_at timestamptz NOT NULL,
    -- Nobody edits a comment. The column is there because every table has it, and equals created_at.
    updated_at timestamptz NOT NULL,
    CONSTRAINT comments_name_length CHECK (char_length(name) <= 60),
    CONSTRAINT comments_body_length CHECK (length(btrim(body)) > 0 AND char_length(body) <= 1000)
);

-- The thread of one guest on one wish, oldest first. It also indexes the wish_id foreign key.
CREATE INDEX comments_wish_guest_idx ON comments (wish_id, guest_key_hash, created_at);

CREATE TABLE comment_answers (
    id uuid PRIMARY KEY,
    comment_id uuid NOT NULL REFERENCES comments (id) ON DELETE CASCADE,
    body text NOT NULL,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    CONSTRAINT comment_answers_body_length CHECK (length(btrim(body)) > 0 AND char_length(body) <= 1000)
);

CREATE INDEX comment_answers_comment_idx ON comment_answers (comment_id, created_at);
