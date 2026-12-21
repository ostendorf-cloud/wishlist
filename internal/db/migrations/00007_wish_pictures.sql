-- SPDX-License-Identifier: Apache-2.0

-- +goose Up
-- The picture of a wish lives in the object store. The column holds its object key, random and made
-- by the server. An empty string means the wish has no picture. The key is never sent to a client.

ALTER TABLE wishes ADD COLUMN image_key text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE wishes DROP COLUMN image_key;
