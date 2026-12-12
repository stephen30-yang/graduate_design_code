package cache_key

// 这里面就只需要专注于获取key即可

func KUserInfo(userID int64) string {
	return Key(KeyUserInfo, userID)
}

func KWaveInviteQualification(waveID int64) string {
	return Key(KeyWaveInviteQualification, waveID)
}
