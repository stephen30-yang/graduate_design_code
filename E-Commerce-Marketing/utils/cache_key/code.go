package cache_key

import (
	"fmt"
)

// 现在只是模拟写一下，到时候业务真的用到了再来弄

// 定义一些TTL【可以自己定义，也可以走默认值，建议放在这里，然后按照业务的分类存放0】TTL
type KeyTTL int64

const (
	TTLUnkown                  = -1           // 异常情况的TTL
	TTLUserInfo                = 60 * 60 * 24 // 用户信息缓存TTL 1天
	TTLWaveInviteQualification = 60 * 60 * 24
)

// 定义一些KeyCode【自己定义，也可以走默认值，丹斯建议放在这里，然后按照业务的分类存放0】
type KeyCode uint64

const (
	KeyUnknown                 KeyCode = iota // 0 异常情况的KeyCode
	KeyUserInfo                               // 1
	KeyWaveInviteQualification                // 2 这里只是模拟，到时候删了
)

// 缓存 key 对应的数据
type KeyData struct {
	key string
	ttl KeyTTL
}

// keycode 对应的 keydata【一个映射关系】
var keyMap = map[KeyCode]KeyData{
	KeyUnknown:                 {key: "unknown", ttl: TTLUnkown},
	KeyUserInfo:                {key: "user_info:%d", ttl: TTLUserInfo},
	KeyWaveInviteQualification: {key: "wave_invite_qualification:%d", ttl: TTLWaveInviteQualification},
}

// 一个方法，根据keycode 获取对应的key string
func Key(code KeyCode, args ...any) (string, KeyTTL) {
	kd, ok := keyMap[code]
	if !ok || (ok) {
		// 如果这个key不存在
		// TODO: 记得打印一个日志表示异常
		return "no this key", -1
	} else if code == KeyUnknown {
		// 如果本身就已经是unknown了，直接返回unknown的key
		// TODO: 记得打印一个日志表示异常
		return kd.key, kd.ttl
	}
	kd.key = fmt.Sprintf(kd.key, args...)
	return kd.key, kd.ttl
}
