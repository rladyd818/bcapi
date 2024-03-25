package common

// AppVerInfoReq : COM-05-006 앱버전 정보조회 요청
type AppVerInfoReq struct {
	CntnDvCd string `json:"conn_div_code" binding:"omitempty"`     // 접속구분코드
	Udid     string `json:"uniq_device_id" binding:"omitempty"`    // UDID
	MbleOsCd string `json:"mobile_opsys_code" binding:"omitempty"` // 모바일OS코드
	AppVer   string `json:"app_version" binding:"omitempty"`       // 앱버전
}
