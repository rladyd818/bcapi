package bizcomservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	"bcapi/lib/utility"
	"gorm.io/gorm"
)

func init() {
}

// GetComCdList : 공통코드 목록 조회
// @Summary :
// @Description :
// @Param
// @Return []dbmlcommon.SearchComGrpCdList, bool, string, string
func GetComCdList(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pComGrpCd string) (bool, string, string, bmlcommon.ComCdInqReply) {

	var (
		errCd         string // 오류코드
		errMsg        string // 오류메시지
		comCdInqReply bmlcommon.ComCdInqReply
		comCdInfo     bmlcommon.ComCdInfo
	)

	d := db.Select("com_cd,com_cd_nm")
	d = d.Table("com_cd_info")
	d = d.Where("com_cd_grp_id = ?", pComGrpCd)
	d = d.Where("use_yn = 'Y'")
	d = d.Order("srt_seq")
	if err := d.Scan(&comCdInfo).Error; err != nil {
		utility.PrintLog(pMmbInfo.SessionToken, pMmbInfo.MmbNo, bcncommon.SystemLogError, "GetComCdList-->comCdInqReply", err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, comCdInqReply
	}
	comCdInqReply.ComCdList = append(comCdInqReply.ComCdList, comCdInfo)

	return true, errCd, errMsg, comCdInqReply
}

// GetMenuComCdList : 화면별 공통코드 목록 조회
// @Summary :
// @Description :
// @Param
// @Return []dbmlcommon.SearchComGrpCdList, bool, string, string
func GetMenuComCdList(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMenuCd string) (bool, string, string, []bmlcommon.ComGrpCdList) {

	var (
		errCd        string // 오류코드
		errMsg       string // 오류메시지
		comCdGrpList []bmlcommon.ComCdGrp
		comCdGrpInfo bmlcommon.ComCdGrp
		comGrpCdList []bmlcommon.ComGrpCdList
		comCdList    []bmlcommon.ComCdInfo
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
		utility.PrintLog(pMmbInfo.SessionToken, pMmbInfo.MmbNo, bcncommon.SystemLogError, "GetComCdList-->comCdGrpList", err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, comGrpCdList
	}

	for rows.Next() {
		if err := db.ScanRows(rows, &comCdGrpInfo).Error; err != nil {
			utility.PrintLog(pMmbInfo.SessionToken, pMmbInfo.MmbNo, bcncommon.SystemLogError, "GetComCdList-->comCdGrpList", err)
			return false, bcncommon.E000100001, bcncommon.E000100001Msg, comGrpCdList
		}
		d1 := db.Select("com_cd,com_cd_nm")
		d1 = d1.Table("com_cd_info")
		d1 = d1.Where("com_cd_grp_id = ?", comCdGrpInfo.ComCdGrpCd)
		d1 = d1.Where("use_yn = 'Y'")
		d1 = d1.Order("srt_seq")
		if err := d1.Scan(&comCdList).Error; err != nil {
			utility.PrintLog(pMmbInfo.SessionToken, pMmbInfo.MmbNo, bcncommon.SystemLogError, "GetComCdList-->comCdList", err.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg, comGrpCdList
		}

		dummyComGrpCdList := bmlcommon.ComGrpCdList{
			ComCdGrpCd: comCdGrpInfo.ComCdGrpCd,
			ComCdGrpNm: comCdGrpInfo.ComCdGrpNm,
			ComCdList:  comCdList,
		}
		comGrpCdList = append(comGrpCdList, dummyComGrpCdList)
	}

	return true, errCd, errMsg, comGrpCdList
}
