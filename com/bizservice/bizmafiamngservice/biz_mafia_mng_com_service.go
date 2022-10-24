package bizmafiamngservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlmafiamngcommon "bcapi/com/bizmodels/mafiamng/mngcommon"
	"bcapi/lib/utility"
	"gorm.io/gorm"
)

func init() {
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
		comCdGrpInfoRet   []bmlmafiamngcommon.ComCdGrpInfoRet // 공통코드 그룹 정보

	)

	// 공통코드 그룹 조회 쿼리 설정
	d := db.Select("com_cd_grp_id,com_cd_grp_nm")
	d = d.Table("com_cd_grp")

	// 관리자 메뉴 코드 별 검색 조건 분기
	switch pCartRegReq.AdmnScrnId {
	case "WM-MEM-01-T1":
		d = d.Where("com_cd_grp_id IN (?)", []string{"MB005"}) //
	case "WM-MEM-01-T1-T3":
		d = d.Where("com_cd_grp_id IN (?)", []string{"NF004", "NF010"}) //
	case "WM-MEM-01-T2-T1":
		d = d.Where("com_cd_grp_id IN (?)", []string{"CM009", "CA009"}) //
	case "WM-MEM-01-T2-T1-T2":
		d = d.Where("com_cd_grp_id IN (?)", []string{"CM009"}) //
	case "WM-MEM-01-T3":
		d = d.Where("com_cd_grp_id IN (?)", []string{"CM006", "WL002"}) //
	case "WM-MEM-01-T5":
		d = d.Where("com_cd_grp_id IN (?)", []string{"AP004"}) //
	case "WM-NFT-01-T1":
		d = d.Where("com_cd_grp_id IN (?)", []string{"NF003", "NF011", "NF001", "NF002", "CM004", "NF009", "BC001"}) //
	case "WM-NFT-01-T3":
		d = d.Where("com_cd_grp_id IN (?)", []string{"NF010"}) //
	case "WM-WLT-01-T1":
		d = d.Where("com_cd_grp_id IN (?)", []string{"WL001", "BC001", "WL005", "WL001", "CM006", "WL002", "WL003", "WL004"}) //
	case "WM-WLT-02":
		d = d.Where("com_cd_grp_id IN (?)", []string{"WL003", "BC001", "WL006", "WL005", "WL003"}) //
	case "WM-CART-01-T1":
		d = d.Where("com_cd_grp_id IN (?)", []string{"BC001", "NF001", "NF002", "CM004"}) //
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

		var comCdGrpInfoTmp bmlmafiamngcommon.ComCdGrpInfo       // 공통코드 그룹 정보
		var comCdGrpInfoRetTmp bmlmafiamngcommon.ComCdGrpInfoRet // 공통코드 그룹 정보
		var comCdList []bmlmafiamngcommon.ComCdInfo              // 공통코드 목록

		err := db.ScanRows(rows, &comCdGrpInfoTmp)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "ScrnBascInfoInq-->comCdGrpInfo", err.Error())
			return scrnBascInfoReply, false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		// 공통코드 조회
		d1 := db.Select("com_cd,com_cd_nm")
		d1 = d1.Table("com_cd_info")
		d1 = d1.Where("com_cd_grp_id = ?", comCdGrpInfoTmp.ComCdGrpId)
		d1 = d1.Where("use_yn = 'Y'")
		d1 = d1.Order("srt_seq")
		if err := d1.Scan(&comCdList).Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "ScrnBascInfoInq-->comCdList", err.Error())
			return scrnBascInfoReply, false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		comCdGrpInfoRetTmp.ComCdList = comCdList
		comCdGrpInfoRetTmp.ComCdGrpId = comCdGrpInfoTmp.ComCdGrpId
		comCdGrpInfoRet = append(comCdGrpInfoRet, comCdGrpInfoRetTmp)
	}

	// 화면 별 추가 비즈니스 기준 정보 조회
	switch pCartRegReq.AdmnScrnId {
	case "WM-MEM-01-T2-T1":
		// 게시판목록
	case "WM-NFT-01-T1":
		// 스마트컨트랙트 목록
	default:
	}

	scrnBascInfoReply.ComCdGrpList = comCdGrpInfoRet

	return scrnBascInfoReply, true, "", ""
}
