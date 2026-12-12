package cache_key

// 这里面就只需要专注于获取key即可
// 如果有业务参数的调整，可以在获取Key之前进行参数的调整

func KUserInfo(userID int64) (string, KeyTTL) {
	return Key(KeyUserInfo, userID)
}

func KWaveInviteQualification(waveID int64) (string, KeyTTL) {
	return Key(KeyWaveInviteQualification, waveID)
}
