-- +goose Up
-- The MACs and addresses a device had before another device was merged into it (slice 49).
-- A scan that meets one of them finds the device that took them over, instead of making
-- the merged device again. The value is a lower case MAC, an IPv4 or an IPv6 address.
CREATE TABLE device_aliases (
	value     TEXT PRIMARY KEY,
	device_id INTEGER NOT NULL REFERENCES devices(id) ON DELETE CASCADE
);
CREATE INDEX device_aliases_device ON device_aliases(device_id);

-- +goose Down
DROP TABLE device_aliases;
