package cache_key

// 这里面就只需要专注于获取key即可

func UserInfoKey(userID int64) string {
	return GetKey(KeyUserInfo, userID)
}

func WaveInviteQualificationKey(waveID int64) string {
	return GetKey(KeyWaveInviteQualification, waveID)
}
