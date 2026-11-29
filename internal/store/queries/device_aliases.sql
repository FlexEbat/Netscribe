-- name: GetDeviceAlias :one
SELECT device_id FROM device_aliases WHERE value = ?;
