package mngtmp

type ChangeSessionExpireTimeReq struct {
	ExpireTimeOfAdminToken         string `json:"expire_time_admin_token"`
	ExpireTimeDurationOfAdminToken string `json:"expire_time_duration_admin_token"`
}
type ChangeSessionExpireTimeReply struct {
	ExpireTimeOfAdminToken         string `json:"expire_time_admin_token"`
	ExpireTimeDurationOfAdminToken string `json:"expire_time_duration_admin_token"`
}
