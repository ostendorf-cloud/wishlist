-- SPDX-License-Identifier: Apache-2.0

-- +goose Up
-- Sign-in through an OpenID Connect provider. An owner who came in that way has no password.
ALTER TABLE owners ALTER COLUMN password_hash DROP NOT NULL;

-- The identity of a sign-in is the pair of issuer and subject. It is never the email address: an
-- address can change or move to another person at the provider, the subject does not.
CREATE TABLE owner_identities (
    id uuid PRIMARY KEY,
    issuer text NOT NULL,
    subject text NOT NULL,
    owner_id uuid NOT NULL REFERENCES owners (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    UNIQUE (issuer, subject),
    CHECK (length(issuer) > 0 AND length(subject) > 0)
);

CREATE INDEX owner_identities_owner_id_idx ON owner_identities (owner_id);

-- +goose Down
DROP TABLE owner_identities;
DELETE FROM owners WHERE password_hash IS NULL;
ALTER TABLE owners ALTER COLUMN password_hash SET NOT NULL;
