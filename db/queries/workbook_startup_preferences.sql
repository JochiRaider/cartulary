-- name: GetDefaultWorkbookPreferences :one
SELECT
    incident_id,
    default_sheet_ref,
    created_at,
    updated_at,
    updated_by_user_id
FROM incident_workbook_preferences
WHERE incident_id = $1;

-- name: PutDefaultWorkbookPreferences :one
UPDATE incident_workbook_preferences
SET
    default_sheet_ref = sqlc.narg(default_sheet_ref)::jsonb,
    updated_at = CASE
        WHEN default_sheet_ref IS NOT DISTINCT FROM sqlc.narg(default_sheet_ref)::jsonb
        THEN updated_at
        ELSE sqlc.arg(changed_at)::timestamptz
    END,
    updated_by_user_id = CASE
        WHEN default_sheet_ref IS NOT DISTINCT FROM sqlc.narg(default_sheet_ref)::jsonb
        THEN updated_by_user_id
        ELSE sqlc.arg(actor_user_id)::uuid
    END
WHERE incident_id = sqlc.arg(incident_id)
RETURNING
    incident_id,
    default_sheet_ref,
    created_at,
    updated_at,
    updated_by_user_id;

-- name: GetUserWorkbookPreferences :one
SELECT
    incident_id,
    user_id,
    home_sheet_ref,
    created_at,
    updated_at
FROM user_workbook_preferences
WHERE incident_id = $1
  AND user_id = $2;

-- name: PutUserWorkbookPreferences :one
UPDATE user_workbook_preferences
SET
    home_sheet_ref = sqlc.narg(home_sheet_ref)::jsonb,
    updated_at = CASE
        WHEN home_sheet_ref IS NOT DISTINCT FROM sqlc.narg(home_sheet_ref)::jsonb
        THEN updated_at
        ELSE sqlc.arg(changed_at)::timestamptz
    END
WHERE incident_id = sqlc.arg(incident_id)
  AND user_id = sqlc.arg(user_id)
RETURNING
    incident_id,
    user_id,
    home_sheet_ref,
    created_at,
    updated_at;

-- name: GetUserWorkbookPreferenceRefForUpdate :one
SELECT home_sheet_ref
FROM user_workbook_preferences
WHERE incident_id = $1
  AND user_id = $2
FOR UPDATE;

-- name: GetDefaultWorkbookPreferenceRefForUpdate :one
SELECT default_sheet_ref
FROM incident_workbook_preferences
WHERE incident_id = $1
FOR UPDATE;

-- name: ClearUserWorkbookPreferenceRef :execrows
UPDATE user_workbook_preferences
SET
    home_sheet_ref = NULL,
    updated_at = $4
WHERE incident_id = $1
  AND user_id = $2
  AND home_sheet_ref IS NOT DISTINCT FROM $3::jsonb;

-- name: ClearDefaultWorkbookPreferenceRef :execrows
UPDATE incident_workbook_preferences
SET
    default_sheet_ref = NULL,
    updated_at = $4,
    updated_by_user_id = $3
WHERE incident_id = $1
  AND default_sheet_ref IS NOT DISTINCT FROM $2::jsonb;

-- name: InsertIncidentWorkbookPreferencesBootstrap :exec
INSERT INTO incident_workbook_preferences (
    incident_id,
    default_sheet_ref,
    created_at,
    updated_at,
    updated_by_user_id
)
VALUES ($1, NULL, $2, $2, $3);

-- name: EnsureUserWorkbookPreferences :exec
INSERT INTO user_workbook_preferences (
    incident_id,
    user_id,
    home_sheet_ref,
    created_at,
    updated_at
)
VALUES ($1, $2, NULL, $3, $3)
ON CONFLICT (incident_id, user_id) DO NOTHING;
