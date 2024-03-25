package bizpubcomservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	"bcapi/lib/utility"
	"gorm.io/gorm"
)

func init() {
}

// GetComCdList : COM-05-001 공통코드조회
// @Summary :
// @Description :
func GetComCdList(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pComGrpCd string) (bool, string, string, bmlcommon.ComCdInqReply) {

	var (
		errCd         string // 오류코드
		errMsg        string // 오류메시지
		comCdInqReply bmlcommon.ComCdInqReply
	)

	d := db.Select("com_cd,com_cd_nm")
	d = d.Table("com_cd_info")
	d = d.Where("com_cd_grp_id = ?", pComGrpCd)
	d = d.Where("use_yn = 'Y'")
	d = d.Order("srt_seq")
	if err := d.Scan(&comCdInqReply.ComCdList).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "GetComCdList-->comCdInqReply", err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, comCdInqReply
	}

	if comCdInqReply.ComCdList == nil {
		comCdInqReply.ComCdList = make([]bmlcommon.ComCdInfo, 0)
	}

	return true, errCd, errMsg, comCdInqReply
}
