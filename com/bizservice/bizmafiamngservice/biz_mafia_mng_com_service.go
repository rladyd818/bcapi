package bizmafiamngservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlmafiamngcommon "bcapi/com/bizmodels/mafiamng/mngcommon"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	"bcapi/lib/utility"
	"gorm.io/gorm"
)

func init() {
}

// AdmnLgn : 관리자 로그인
// @Summary :
// @Description :
// @Param db *gorm.DB, pCartRegReq *bmlmafiamnglgn.LgnReqInfo
// @Return bmlmafiamnglgn.LgnReplyInfo, bool, string, string
func AdmnLgn(db *gorm.DB, pCartRegReq *bmlmafiamnglgn.LgnReqInfo) (bmlmafiamnglgn.LgnReplyInfo, bool, string, string) {

	var (
		lgnReplyInfo bmlmafiamnglgn.LgnReplyInfo
	)

	return lgnReplyInfo, true, "", ""
}

// ScrnBascInfoInq : 화면 기준정보 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pCartRegReq *bmlmafiamngcommon.ScrnBascInfoReq
// @Return bmlmafiamngcommon.ScrnBascInfoReply, bool, string, string
func ScrnBascInfoInq(db *gorm.DB, pCartRegReq *bmlmafiamngcommon.ScrnBascInfoReq) (bmlmafiamngcommon.ScrnBascInfoReply, bool, string, string) {

	var (
		scrnBascInfoReply bmlmafiamngcommon.ScrnBascInfoReply // 회신정보
		comCdGrpList      []bmlmafiamngcommon.ComCdGrpInfo    // 공통 코드 그룹 목록
	)

	// 공통코드 그룹 조회 쿼리 설정
	d := db.Select("com_cd_grp_id,com_cd_grp_nm")
	d = d.Table("com_cd_grp")

	// 관리자 메뉴 코드 별 검색 조건 분기
	switch pCartRegReq.AdmnMenuCd {
	case "CM00400003":
		d = d.Where("com_cd_grp_id IN (?)", []string{"IC001", "IC002", "IC003"}) //
	default:
	}

	// 공통코드 그룹 조회
	d = d.Where("use_yn = 'Y'")
	rows, err := d.Scan(&comCdGrpList).Rows()
	defer rows.Close()
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "ScrnBascInfoInq-->comCdGrpList", err.Error())
		return scrnBascInfoReply, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 공통코드 그룹 loop
	for rows.Next() {

		var comCdGrpInfo bmlmafiamngcommon.ComCdGrpInfo // 공통코드 그룹 정보
		var comCdList []bmlmafiamngcommon.ComCdInfo     // 공통코드 목록

		err := db.ScanRows(rows, &comCdGrpInfo)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "ScrnBascInfoInq-->comCdGrpInfo", err.Error())
			return scrnBascInfoReply, false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		// 공통코드 조회
		d1 := db.Select("com_cd,com_cd_nm")
		d1 = d1.Table("com_cd_info")
		d1 = d1.Where("com_cd_grp_id = ?", comCdGrpInfo.ComCdGrpId)
		d1 = d1.Where("use_yn = 'Y'")
		d1 = d1.Order("srt_seq")
		if err := d1.Scan(&comCdList).Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "ScrnBascInfoInq-->comCdList", err.Error())
			return scrnBascInfoReply, false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		comCdGrpInfo.ComCdList = comCdList
		comCdGrpList = append(comCdGrpList, comCdGrpInfo)
	}

	// 화면 별 추가 비즈니스 기준 정보 조회
	switch pCartRegReq.AdmnMenuCd {
	case "CM00400003":
		// 스마트컨트랙트 조회
	default:
	}

	scrnBascInfoReply.ComCdGrpList = comCdGrpList

	return scrnBascInfoReply, true, "", ""
}
