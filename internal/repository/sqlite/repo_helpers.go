package sqlite

import "database/sql"

// GetDB 返回底层 *sql.DB，便于其他包需要非事务查询。
func (r *Repository) GetDB() *sql.DB {
	return r.db
}

func nullableString(value string) interface{} {
	if value == "" {
		return nil
	}
	return value
}
