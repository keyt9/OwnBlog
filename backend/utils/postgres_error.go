package utils

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

// IsUniqueViolation 判断是否唯一约束冲突（PostgreSQL 错误码 23505）。
// 用类型断言而不是匹配错误文案：文案会变、正文里出现这串数字也会误判。
func IsUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23505"
	}
	return false
}
