package mngcommon

import "time"

// ScrnBascInfoReq : 화면기준정보요청
type ScrnBascInfoReq struct {
	AdmnNo     string `json:"admin_number" binding:"required"`    //관리자번호
	AdmnMenuCd string `json:"admin_menu_code" binding:"required"` //관리자메뉴코드
}

// ScrnBascInfoReply : 화면기준정보회신
type ScrnBascInfoReply struct {
	ComCdGrpList []ComCdGrpInfo `json:"common_code_group_list"` //공통코드그룹목록
}

// ComCdGrpInfo : 공통코드 그룹 정보
type ComCdGrpInfo struct {
	ComCdGrpId string      `json:"common_code_group_id"`   //공통코드그룹ID
	ComCdGrpNm string      `json:"common_code_group_name"` //공통코드그룹명
	ComCdList  []ComCdInfo `json:"common_code_list"`       //공통코드목록
}

// ComCdInfo : 공통코드 정보
type ComCdInfo struct {
	ComCd      string `json:"common_code"`       //공통코드
	ComCdNm    string `json:"common_code_name"`  //공통코드명
	RefnValue1 string `json:"reference_value_1"` //참조값1
	RefnValue2 string `json:"reference_value_2"` //참조값2
	RefnValue3 string `json:"reference_value_3"` //참조값3
	RefnValue4 string `json:"reference_value_4"` //참조값4
}

// MngTokenInfo : 토큰 정보
type MngTokenInfo struct {
	TokenAdmnNo     string        //관리자번호
	TokenAdmnRegId  string        //관리자등록ID
	TokenAdmnCntnIp string        //관리자접속IP
	TokenAuthGrpCd  string        //권한그룹코드
	TokenTimeStamp  string        //timestamp
	TokenTimeGap    time.Duration //time gap
}

// NewNoInfo : 신규 번호
type NewNoInfo struct {
	NewNo string `json:"new_number" gorm:"column:new_no"` //신규번호
}
