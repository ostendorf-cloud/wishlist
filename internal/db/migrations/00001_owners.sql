-- SPDX-License-Identifier: Apache-2.0

-- +goose Up
-- The owners of lists and their web sessions.

-- The address is shown as typed. The key is its lower case form and is unique, so
-- two spellings of one address cannot make two accounts.
CREATE TABLE owners (
    id uuid PRIMARY KEY,
    email text NOT NULL,
    email_key text NOT NULL UNIQUE CHECK (email_key = lower(email_key)),
    password_hash text NOT NULL,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL
);

-- The token of a session is random and is only ever stored as its SHA-256 hash, and so is
-- the CSRF token. Sessions live in the database, so any replica of the API can serve a request.
CREATE TABLE sessions (
    id uuid PRIMARY KEY,
    token_hash bytea NOT NULL UNIQUE CHECK (octet_length(token_hash) = 32),
    csrf_hash bytea NOT NULL CHECK (octet_length(csrf_hash) = 32),
    owner_id uuid NOT NULL REFERENCES owners (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    expires_at timestamptz NOT NULL
);

CREATE INDEX sessions_owner_id_idx ON sessions (owner_id);
CREATE INDEX sessions_expires_at_idx ON sessions (expires_at);
