-- SPDX-License-Identifier: Apache-2.0

-- +goose Up
-- The pictures of wishes. The server downloads a picture from the page of a shop when the owner
-- fills a wish from a link, and keeps the bytes here, so a browser never loads anything from the
-- shop. A picture belongs to the owner who fetched it. It is on no wish until the owner saves
-- the wish, and one that stays on none is removed by the next preview of that owner.

CREATE TABLE wish_images (
    id uuid PRIMARY KEY,
    owner_id uuid NOT NULL REFERENCES owners (id) ON DELETE CASCADE,
    content_type text NOT NULL CHECK (content_type IN ('image/jpeg', 'image/png', 'image/webp', 'image/gif')),
    data bytea NOT NULL CHECK (octet_length(data) BETWEEN 1 AND 2097152),
    created_at timestamptz NOT NULL,
    -- A picture is never changed. The column is there because every table has it.
    updated_at timestamptz NOT NULL
);

CREATE INDEX wish_images_owner_idx ON wish_images (owner_id, created_at);

ALTER TABLE wishes ADD COLUMN image_id uuid REFERENCES wish_images (id) ON DELETE SET NULL;

CREATE INDEX wishes_image_idx ON wishes (image_id);
