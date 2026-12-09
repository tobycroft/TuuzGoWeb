package TokenModel

import (
	"time"

	"github.com/tobycroft/gorose-pro"
	"main.go/config/app_conf"
	"main.go/tuuz"
	"main.go/tuuz/Log"
)

const table = "token"

func Api_delete(uid interface{}) bool {
	db := tuuz.Db().Table(table)
	where := map[string]interface{}{
		"uid": uid,
	}
	db.Where(where)
	_, err := db.Delete()
	if err != nil {
		Log.DBrrsql(err, db, tuuz.FUNCTION_ALL())
		return false
	}
	return true
}

func Api_delete_byType(uid, Type interface{}) bool {
	db := tuuz.Db().Table(table)
	where := map[string]interface{}{
		"uid":  uid,
		"type": Type,
	}
	db.Where(where)
	_, err := db.Delete()
	if err != nil {
		Log.DBrrsql(err, db, tuuz.FUNCTION_ALL())
		return false
	}
	return true
}

func Api_insert(uid, token, Type interface{}) bool {
	db := tuuz.Db().Table(table)
	data := map[string]interface{}{
		"uid":       uid,
		"token":     token,
		"type":      Type,
		"expire_at": time.Now().Add(app_conf.TokenTTL),
	}
	db.Data(data)
	_, err := db.Insert()
	if err != nil {
		Log.DBrrsql(err, db, tuuz.FUNCTION_ALL())
		return false
	}
	return true
}

// Api_find 只返回未过期的 token。旧实现不校验有效期，token 一旦泄漏就永久可用。
func Api_find(uid, token interface{}) gorose.Data {
	db := tuuz.Db().Table(table)
	where := map[string]interface{}{
		"uid":   uid,
		"token": token,
	}
	db.Where(where)
	db.Where("expire_at", ">", time.Now())
	ret, err := db.First()
	if err != nil {
		Log.DBrrsql(err, db, tuuz.FUNCTION_ALL())
		return nil
	}
	return ret
}

func Api_find_type(uid, token, Type interface{}) gorose.Data {
	db := tuuz.Db().Table(table)
	where := map[string]interface{}{
		"uid":   uid,
		"token": token,
		"type":  Type,
	}
	db.Where(where)
	db.Where("expire_at", ">", time.Now())
	ret, err := db.First()
	if err != nil {
		Log.DBrrsql(err, db, tuuz.FUNCTION_ALL())
		return nil
	}
	return ret
}

// Api_delete_expired 清理已过期的 token，可以挂定时任务调用。
func Api_delete_expired() bool {
	db := tuuz.Db().Table(table)
	db.Where("expire_at", "<=", time.Now())
	_, err := db.Delete()
	if err != nil {
		Log.DBrrsql(err, db, tuuz.FUNCTION_ALL())
		return false
	}
	return true
}
