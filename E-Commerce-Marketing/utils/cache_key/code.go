package cache_key

import (
	"fmt"
)

// 现在只是模拟写一下，到时候业务真的用到了再来弄

// 定义一些TTL【可以自己定义，也可以走默认值，建议放在这里，然后按照业务的分类存放0】
const (
	TTLUserInfo                = 60 * 60 * 24 // 用户信息缓存TTL 1天
	TTLWaveInviteQualification = 60 * 60 * 24
)

// 定义一些KeyCode【自己定义，也可以走默认值，丹斯建议放在这里，然后按照业务的分类存放0】
type KeyCode uint64

const (
	KeyUserInfo                = iota // 0
	KeyWaveInviteQualification        // 1 这里只是模拟，到时候删了
)

// keycode 对应的 key string【一个映射关系】
var keyMap = map[KeyCode]string{
	KeyUserInfo:                "user_info:%d",
	KeyWaveInviteQualification: "wave_invite_qualification:%d",
}

// 一个方法，根据keycode 获取对应的key string
func GetKey(keyCode KeyCode, args ...any) string {
	key, ok := keyMap[keyCode]
	if !ok {
		// TODO: 记得打印一个日志
		return ""
	}
	return fmt.Sprintf(key, args...)
}
