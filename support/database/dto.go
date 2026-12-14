/**
 * @author  zhaoliang.liang
 * @date  2026/7/17 14:53
 */

package database

type DBType string // 读写分离
const (
	DBType_READ  DBType = "read"
	DBType_WRITE DBType = "write"
)
