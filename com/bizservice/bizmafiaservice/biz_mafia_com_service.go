package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	dbmlcommon "bcapi/database/dbmodels/common"
	"bcapi/lib/utility"

	"gorm.io/gorm"
)

func init() {
}

// GetComCdList : 화면별 공통코드 목록 조회
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param
// @Success 200 {object}
// @Failure 400 {string}
// @Router
func GetComCdList(db *gorm.DB, pMenuCd string) ([]dbmlcommon.SearchComGrpCdList, bool, string, string) {

	var (
		errCd        string // 오류코드
		errMsg       string // 오류메시지
		comCdGrpList []dbmlcommon.SearchComCdGrp
		comCdGrpInfo dbmlcommon.SearchComCdGrp
		comGrpCdList []dbmlcommon.SearchComGrpCdList
		comCdList    []dbmlcommon.SearchComCdInfo
	)

	d := db.Select("com_cd_grp_id,com_cd_grp_nm")
	d = d.Table("com_cd_grp")

	switch pMenuCd {
	case "CM00400003":
		d = d.Where("com_cd_grp_id IN (?)", []string{"IC001", "IC002", "IC003"}) //보험사관리
	default:
	}

	d = d.Where("use_yn = 'Y'")
	rows, err := d.Scan(&comCdGrpList).Rows()
	defer rows.Close()
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "GetComCdList-->comCdGrpList", err.Error())
		return comGrpCdList, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	for rows.Next() {
		db.ScanRows(rows, &comCdGrpInfo)

		d1 := db.Select("com_cd,com_cd_nm")
		d1 = d1.Table("com_cd_info")
		d1 = d1.Where("com_cd_grp_id = ?", comCdGrpInfo.ComCdGrpCd)
		d1 = d1.Where("use_yn = 'Y'")
		d1 = d1.Order("srt_seq")
		if err := d1.Scan(&comCdList).Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "GetComCdList-->comCdList", err.Error())
			return comGrpCdList, false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		dummyComGrpCdList := dbmlcommon.SearchComGrpCdList{
			ComCdGrpCd: comCdGrpInfo.ComCdGrpCd,
			ComCdGrpNm: comCdGrpInfo.ComCdGrpNm,
			ComCdList:  comCdList,
		}
		comGrpCdList = append(comGrpCdList, dummyComGrpCdList)
	}

	return comGrpCdList, true, errCd, errMsg
}

// AppSessTkn : 앱 세션 토큰 생성
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param db *gorm.DB,
// @Success 200 {object}
// @Failure 400 {string}
func AppSessTkn(db *gorm.DB) (bool, string, string) {

	return true, "", ""
}
