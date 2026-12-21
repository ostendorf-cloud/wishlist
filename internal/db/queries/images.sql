-- SPDX-License-Identifier: Apache-2.0

-- The pictures of wishes, scoped to the owner who fetched them.

-- name: CreateImage :exec
INSERT INTO wish_images (id, owner_id, content_type, data, created_at, updated_at)
VALUES (@id, @owner_id, @content_type, @data, @now, @now);

-- name: GetOwnerImage :one
SELECT content_type, data
FROM wish_images
WHERE id = @id AND owner_id = @owner_id;

-- name: OwnerImageExists :one
SELECT EXISTS (
    SELECT 1 FROM wish_images WHERE id = @id AND owner_id = @owner_id
) AS image_exists;

-- name: DeleteStaleImages :execrows
-- Removes the pictures of the owner that no wish uses and that are older than the cutoff.
DELETE FROM wish_images i
WHERE i.owner_id = @owner_id
  AND i.created_at < @cutoff
  AND NOT EXISTS (SELECT 1 FROM wishes w WHERE w.image_id = i.id);
