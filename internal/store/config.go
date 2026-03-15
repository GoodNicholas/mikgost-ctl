package store

import "database/sql"

func (d *DB) GetConfig(key string) (string, error) {
	var val string
	err := d.QueryRow(`SELECT value FROM config WHERE key = ?`, key).Scan(&val)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return val, err
}

func (d *DB) SetConfig(key, value string) error {
	_, err := d.Exec(`INSERT INTO config (key, value) VALUES (?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = CURRENT_TIMESTAMP`, key, value)
	return err
}

func (d *DB) DeleteConfig(key string) error {
	_, err := d.Exec(`DELETE FROM config WHERE key = ?`, key)
	return err
}
