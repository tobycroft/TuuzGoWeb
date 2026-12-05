package Log

import (
	logger "log"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/tobycroft/gorose-pro"
	"main.go/config/app_conf"
)

// MaxLogSize 是单个日志文件的大小上限，超过后滚动到 .1 ~ .5。
const MaxLogSize = 32 << 20

func Write(file_name string, logs string, discript string, other string) {
	path, err := logPath(file_name)
	if err != nil {
		logger.Println("Log: 非法日志文件名", file_name)
		return
	}
	rotate(path)

	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		logger.Println("Log: 无法打开日志文件", path, err)
		return
	}
	defer file.Close()

	logger.New(file, "", logger.LstdFlags).Println(logs, discript, other)
}

// rotate 做最简单的按大小轮转：最多保留 5 个历史文件，避免日志无限增长写满磁盘。
func rotate(path string) {
	info, err := os.Stat(path)
	if err != nil || info.Size() < MaxLogSize {
		return
	}
	_ = os.Remove(path + ".5")
	for i := 5; i > 1; i-- {
		_ = os.Rename(path+"."+strconv.Itoa(i-1), path+"."+strconv.Itoa(i))
	}
	_ = os.Rename(path, path+".1")
}

// logPath 把文件名限制在 log/ 目录内，避免 file_name 里带 ../ 写到任意位置。
func logPath(file_name string) (string, error) {
	if file_name == "" {
		return "", os.ErrInvalid
	}
	base := filepath.Base(file_name)
	if base != file_name || strings.ContainsAny(base, `/\`) || base == "." || base == ".." {
		return "", os.ErrInvalid
	}
	return filepath.Join("log", base+".log"), nil
}

func Error(file_name string, err error) {
	if err != nil {
		Write(file_name, "", "", err.Error())
	}
}

func Err(err error) {
	if err != nil {
		Write("Error", "", "", err.Error())
	}
}

func Errs(err error, log string) {
	if err != nil {
		logger.Println(log, err)
		Write("Error", log, "", err.Error())
	}
}

// Database err
func Drr(err error) {
	if err != nil {
		Write("Database", "", "", err.Error())
	}
}

func Crr(logs error) {
	if logs != nil {
		Write("Common", "", "", logs.Error())
	}
}

func Crrs(logs error, discript string) {
	if logs != nil {
		logger.Println(logs, discript)
		Write("Common", "", discript, logs.Error())
	}
}

func Dbrr(err error, log string) {
	if err != nil {
		logger.Println(err, log)
		Write("Dberror", log, "", err.Error())
	}
}

// DBrrsql 默认只记录错误本身。完整 SQL 里可能带着 token、密码等字段值，
// 需要排查时再打开 app_conf.LogSql。
func DBrrsql(err error, db gorose.IOrm, discript string) {
	if err == nil {
		return
	}

	sql := ""
	if app_conf.LogSql {
		sql = db.GetISession().LastSql()
	}

	logger.Println(err, discript)
	Write("Dberror", discript, sql, err.Error())
}
