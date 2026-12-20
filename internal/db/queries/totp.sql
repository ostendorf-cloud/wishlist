-- SPDX-License-Identifier: Apache-2.0

-- The second factor of an owner. A row of owner_totp is pending while confirmed_at is NULL.

-- name: UpsertPendingTOTP :execrows
-- Starts a setup, or replaces the secret of a setup that is still pending. A confirmed row stays
-- as it is, and zero rows tell the caller that the second factor is already on.
INSERT INTO owner_totp (id, owner_id, secret_ciphertext, created_at, updated_at)
VALUES (@id, @owner_id, @secret_ciphertext, @now, @now)
ON CONFLICT (owner_id) DO UPDATE
SET secret_ciphertext = EXCLUDED.secret_ciphertext,
    failed_attempts = 0,
    locked_until = NULL,
    updated_at = EXCLUDED.updated_at
WHERE owner_totp.confirmed_at IS NULL;

-- name: GetTOTP :one
SELECT owner_id, secret_ciphertext, confirmed_at, last_used_step, failed_attempts, locked_until
FROM owner_totp
WHERE owner_id = @owner_id;

-- name: ConfirmTOTP :execrows
-- Turns a pending setup on. last_used_step is the step of the code that confirmed it, so that
-- code cannot sign in again.
UPDATE owner_totp
SET confirmed_at = @now::timestamptz,
    last_used_step = @step,
    failed_attempts = 0,
    locked_until = NULL,
    updated_at = @now
WHERE owner_id = @owner_id AND confirmed_at IS NULL;

-- name: DeleteTOTP :execrows
DELETE FROM owner_totp WHERE owner_id = @owner_id;

-- name: UseTOTPStep :execrows
-- Accepts a step only when it is larger than the last one and the account is not locked. Zero rows
-- mean a replay or a lock, and two requests with the same code cannot both pass.
UPDATE owner_totp
SET last_used_step = @step,
    failed_attempts = 0,
    locked_until = NULL,
    updated_at = @now
WHERE owner_id = @owner_id AND confirmed_at IS NOT NULL AND last_used_step < @step
  AND (locked_until IS NULL OR locked_until <= @now::timestamptz);

-- name: RecordTOTPFailure :one
-- Counts a wrong code. The account is locked once it has max_attempts of them.
UPDATE owner_totp
SET failed_attempts = failed_attempts + 1,
    locked_until = CASE WHEN failed_attempts + 1 >= @max_attempts THEN @lock_until::timestamptz ELSE locked_until END,
    updated_at = @now
WHERE owner_id = @owner_id
RETURNING failed_attempts, locked_until;

-- name: ResetTOTPFailures :exec
UPDATE owner_totp
SET failed_attempts = 0, locked_until = NULL, updated_at = @now
WHERE owner_id = @owner_id AND (failed_attempts > 0 OR locked_until IS NOT NULL);

-- name: InsertRecoveryCode :exec
INSERT INTO owner_recovery_codes (id, owner_id, code_hash, created_at, updated_at)
VALUES (@id, @owner_id, @code_hash, @now, @now);

-- name: UseRecoveryCode :execrows
UPDATE owner_recovery_codes AS c
SET used_at = @now::timestamptz, updated_at = @now::timestamptz
WHERE c.owner_id = @owner_id AND c.code_hash = @code_hash AND c.used_at IS NULL
  AND NOT EXISTS (
    SELECT 1 FROM owner_totp t
    WHERE t.owner_id = c.owner_id AND t.locked_until > @now::timestamptz
  );

-- name: DeleteRecoveryCodes :exec
DELETE FROM owner_recovery_codes WHERE owner_id = @owner_id;

-- name: CountUnusedRecoveryCodes :one
SELECT count(*)::int FROM owner_recovery_codes WHERE owner_id = @owner_id AND used_at IS NULL;
