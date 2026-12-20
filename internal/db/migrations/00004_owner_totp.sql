-- SPDX-License-Identifier: Apache-2.0

-- +goose Up
-- The second factor of an owner: a TOTP secret and recovery codes.

-- One row per owner, which the unique owner_id keeps. The secret is encrypted by the server with AES-256-GCM before it is stored,
-- so a copy of the database alone does not open an account. The row is pending while confirmed_at
-- is NULL: login ignores it until a code of the secret was accepted.
--
-- last_used_step is the step of 30 seconds of the last code that was accepted. A code is only
-- accepted for a larger step, so a code works once. The failed attempts and the lock are per
-- account, and they live here so every replica of the API sees them.
CREATE TABLE owner_totp (
    id uuid PRIMARY KEY,
    owner_id uuid NOT NULL UNIQUE REFERENCES owners (id) ON DELETE CASCADE,
    secret_ciphertext bytea NOT NULL,
    confirmed_at timestamptz,
    last_used_step bigint NOT NULL DEFAULT 0,
    failed_attempts int NOT NULL DEFAULT 0 CHECK (failed_attempts >= 0),
    locked_until timestamptz,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL
);

-- A recovery code has 50 bits of randomness, so only its SHA-256 hash is stored, like a session
-- token. used_at is set when the code was spent.
CREATE TABLE owner_recovery_codes (
    id uuid PRIMARY KEY,
    owner_id uuid NOT NULL REFERENCES owners (id) ON DELETE CASCADE,
    code_hash bytea NOT NULL CHECK (octet_length(code_hash) = 32),
    used_at timestamptz,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    UNIQUE (owner_id, code_hash)
);

CREATE INDEX owner_recovery_codes_owner_id_idx ON owner_recovery_codes (owner_id);

-- +goose Down
DROP TABLE owner_recovery_codes;
DROP TABLE owner_totp;
