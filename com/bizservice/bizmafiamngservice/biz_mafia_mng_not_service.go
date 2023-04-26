package bizmafiamngservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiamngcommon "bcapi/com/bizconst/mafiamng/mngcommon"
	bcnmafiamngnot "bcapi/com/bizconst/mafiamng/mngnot"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	bmlmafiamngnot "bcapi/com/bizmodels/mafiamng/mngnot"
	dbmlmafianot "bcapi/database/dbmodels/mafia/not"
	"bcapi/lib/utility"
	"bcapi/lib/utility/page"
	"gorm.io/gorm"
	"strconv"
	"strings"
	"time"
)

func init() {
}

// NotiMttrListInq : W-MNG-NOT-01-001 공지 사항 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngnot.NotiMttrListReq
// @Return bool, string, string, bmlmafiamngnot.NotiMttrListReply
func NotiMttrListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngnot.NotiMttrListReq) (bool, string, string, bmlmafiamngnot.NotiMttrListReply) {

	var (
		resp bmlmafiamngnot.NotiMttrListReply
		sp   *page.SimplyPageInfo
	)

	// 공지 사항 목록 조회
	notiMttrList := db.Table(`noti_mttr`)
	notiMttrList = notiMttrList.Order(`regdt desc`)

	if strings.Compare(pRequest.Srchw, "") != 0 {
		notiMttrList.Where("noti_ctt LIKE ? || noti_title LIKE ?", "%"+strings.TrimSpace(pRequest.Srchw)+"%", "%"+strings.TrimSpace(pRequest.Srchw)+"%")
	}

	err, sp := sp.SimplyPagination(notiMttrList, pRequest.PageNo, pRequest.Pagerecnum, &resp.NotiMttrList)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "NotiMttrListInq-->notiMttrList-->Scan", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000900001, err.Error())
		return false, bcnmafiamngcommon.ME000900001, bcnmafiamngcommon.ME000900001Msg, bmlmafiamngnot.NotiMttrListReply{}
	}

	resp.PageInfo = sp

	return true, "", "", resp
}

// NotiMttrDtlsInfoInq : W-MNG-NOT-01-002 공지 사항 상세 정보 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngnot.NotiMttrDtlsInfoReq
// @Return bool, string, string, bmlmafiamngnot.NotiMttrDtlsInfoReply
func NotiMttrDtlsInfoInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngnot.NotiMttrDtlsInfoReq) (bool, string, string, bmlmafiamngnot.NotiMttrDtlsInfoReply) {
	var resp bmlmafiamngnot.NotiMttrDtlsInfoReply

	notiMttrDtls := db.Table("noti_mttr").Where("noti_no = ?", pRequest.NotiNo).Take(&resp)
	if err := notiMttrDtls.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "NotiMttrListInq-->notiMttrList-->Scan", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000900003, err.Error())
		return false, bcnmafiamngcommon.ME000900003, bcnmafiamngcommon.ME000900003Msg, resp
	}

	return true, "", "", resp
}

// NotiMttrSave : W-MNG-NOT-01-003 공지 사항 저장
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngnot.NotiMttrSaveReq
// @Return bool, string, string
func NotiMttrSave(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngnot.NotiMttrSaveReq) (bool, string, string) {

	var notiMttr dbmlmafianot.NotiMttr

	if pRequest.NotiStrdt >= pRequest.NotiEnddt {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "NotiMttrSave", "NotiStrdt >= NotiEnddt")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000900006)
		return false, bcnmafiamngcommon.ME000900006, bcnmafiamngcommon.ME000900006Msg
	}

	if pRequest.NotiNo < 0 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "NotiMttrSave", "pRequest.NotiNo < 0")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000900007)
		return false, bcnmafiamngcommon.ME000900007, bcnmafiamngcommon.ME000900007Msg
	}

	srvrTime, _ := utility.GetSrvrTime(db)

	if pRequest.NotiNo == 0 { // 생성

		// noti_no는 1부터 사용
		var maxNotiNo string
		if err := db.Select("IFNULL(MAX(noti_no), 0)").Table("noti_mttr").Take(&maxNotiNo).Error; err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "NotiMttrSave -> Take(&maxNotiNo)", err)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000900007)
			return false, bcnmafiamngcommon.ME000900007, bcnmafiamngcommon.ME000900007Msg
		}
		maxNotiNum, _ := strconv.Atoi(maxNotiNo)

		notiStrdt, err := time.Parse(bcncommon.TimeFormatHHMMSEC, pRequest.NotiStrdt)
		if err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "NotiMttrSave -> time.Parse", err)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000900006)
			return false, bcnmafiamngcommon.ME000900006, bcnmafiamngcommon.ME000900006Msg
		}

		notiEnddt, err := time.Parse(bcncommon.TimeFormatHHMMSEC, pRequest.NotiEnddt)
		if err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "NotiMttrSave -> time.Parse", err)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000900006)
			return false, bcnmafiamngcommon.ME000900006, bcnmafiamngcommon.ME000900006Msg
		}

		notiMttr = dbmlmafianot.NotiMttr{
			NotiMttrRegId: utility.MakeBizID(bcnmafiamngnot.PrefixRegIdNoticemttrs, bcnmafiamngnot.SuffixRegIdNoticemttrs),
			NotiNo:        int64(maxNotiNum) + 1,
			NotiTitle:     pRequest.NotiTitle,
			NotiCtt:       pRequest.NotiCtt,
			MainBltnYn:    pRequest.MainBltnYn,
			NotiStrdt:     notiStrdt,
			NotiEnddt:     notiEnddt,
			Regdt:         srvrTime,
			Regr:          pAdmnInfo.AdmnRegId,
		}

		if err := db.Create(&notiMttr).Error; err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "NotiMttrSave -> Create(&notiMttr)", err)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000900007)
			return false, bcnmafiamngcommon.ME000900007, bcnmafiamngcommon.ME000900007Msg
		}
	} else { // 수정
		notiMttrUpdate := db.Model(&notiMttr).Where("noti_no = ?", pRequest.NotiNo).UpdateColumns(map[string]interface{}{
			"noti_title":   pRequest.NotiTitle,
			"noti_ctt":     pRequest.NotiCtt,
			"main_bltn_yn": pRequest.MainBltnYn,
			"noti_strdt":   pRequest.NotiStrdt,
			"noti_enddt":   pRequest.NotiEnddt,
			"moddt":        srvrTime,
			"modifr":       pAdmnInfo.AdmnRegId,
		})
		if err := notiMttrUpdate.Error; err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "NotiMttrSave -> UpdateColumns", err)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000900004)
			return false, bcnmafiamngcommon.ME000900004, bcnmafiamngcommon.ME000900004Msg
		}

		if notiMttrUpdate.RowsAffected != 1 {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "NotiMttrSave", "notiMttrUpdate.RowsAffected != 1")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000900003)
			return false, bcnmafiamngcommon.ME000900003, bcnmafiamngcommon.ME000900003Msg
		}
	}

	return true, "", ""
}

// NotiMttrDel : W-MNG-NOT-01-003 공지 사항 삭제
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngnot.NotiMttrDelReq
// @Return bool, string, string
func NotiMttrDel(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngnot.NotiMttrDelReq) (bool, string, string) {

	var notiMttr dbmlmafianot.NotiMttr

	if err := db.Table(`noti_mttr`).Where(`noti_no = ?`, pRequest.NotiNo).Take(&notiMttr).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "NotiMttrDel->Take", err)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000900005)
		return false, bcnmafiamngcommon.ME000900005, bcnmafiamngcommon.ME000900005Msg
	}

	if err := db.Where("noti_no = ?", pRequest.NotiNo).Delete(&dbmlmafianot.NotiMttr{}).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "NotiMttrDel->Delete", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000900005)
		return false, bcnmafiamngcommon.ME000900005, bcnmafiamngcommon.ME000900005Msg
	}

	return true, "", ""
}
