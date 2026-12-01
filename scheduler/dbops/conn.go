package dbops

import (
	"database/sql"

	_ "github.com/go-sql-driver/mysql"
)

var (
	dbConn *sql.DB
	err    error
)

// init函数在包被加载时执行，主要用于初始化数据库连接
func init() {
	dbConn, err = sql.Open("mysql", "root:123456@tcp(localhost:3306)/vedio_server?charset=utf8")
	if err != nil {
		panic(err.Error())
	}
}
