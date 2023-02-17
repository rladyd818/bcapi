package bizmafiamngservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiamngcommon "bcapi/com/bizconst/mafiamng/mngcommon"
	bcnmafiamngnot "bcapi/com/bizconst/mafiamng/mngnot"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	bmlmafiamngnot "bcapi/com/bizmodels/mafiamng/mngnot"
	dbmlmafianot "bcapi/database/dbmodels/mafia/not"
	"bcapi/lib/utility"
	"database/sql"
	"gorm.io/gorm"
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
		resp         bmlmafiamngnot.NotiMttrListReply
		notiMttrList []bmlmafiamngnot.NotiMttrList
		sp           *utility.SimplyPageInfo
	)

	// 공지 사항 목록 조회
	d1 := db.Select(`nm.noti_no, nm.noti_title, nm.noti_ctt, nm.regdt, nm.moddt`)
	d1 = d1.Table(`noti_mttr nm`)
	d1 = d1.Where(`nm.noti_title LIKE ? || nm.noti_ctt LIKE ?`, "%"+strings.TrimSpace(pRequest.Srchw)+"%", "%"+strings.TrimSpace(pRequest.Srchw)+"%")
	d1 = d1.Order(`regdt desc`)

	err, sp := sp.SimplyPagination(d1, pRequest.PageNo, pRequest.Pagerecnum, &notiMttrList)
	if err != nil {
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "NotiMttrListInq-->notiMttrList-->Scan", err.Error())
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000900001, err.Error())
		return false, bcnmafiamngcommon.ME000900001, bcnmafiamngcommon.ME000900001Msg, bmlmafiamngnot.NotiMttrListReply{}
	}

	resp.NotiMttrList = notiMttrList
	resp.PageInfo = sp

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.NotiMttrList == nil {
		resp.NotiMttrList = make([]bmlmafiamngnot.NotiMttrList, 0)
	}

	return true, "", "", resp
}

// NotiMttrDtlsInfoInq : W-MNG-NOT-01-002 공지 사항 상세 정보 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngnot.NotiMttrDtlsInfoReq
// @Return bool, string, string, bmlmafiamngnot.NotiMttrDtlsInfoReply
func NotiMttrDtlsInfoInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngnot.NotiMttrDtlsInfoReq) (bool, string, string, bmlmafiamngnot.NotiMttrDtlsInfoReply) {
	var resp bmlmafiamngnot.NotiMttrDtlsInfoReply

	d1 := db.Select(`nm.noti_no, nm.noti_title, nm.noti_ctt, nm.regdt, nm.moddt`)
	d1 = d1.Table(`noti_mttr nm`)
	d1 = d1.Where(`nm.noti_no = ?`, pRequest.NotiNo)
	d1 = d1.Limit(1).Find(&resp)

	err := d1.Error
	if err != nil {
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "NotiMttrDtlsInfoInq-->Find", err.Error())
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000900002, err.Error())
		return false, bcnmafiamngcommon.ME000900002, bcnmafiamngcommon.ME000900002Msg, bmlmafiamngnot.NotiMttrDtlsInfoReply{}
	}

	// 공지사항이 존재하지 않을 경우 오류
	if d1.RowsAffected == 0 {
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "NotiMttrDtlsInfoInq-->Find result", "notiNo: ", pRequest.NotiNo)
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000900003)
		return false, bcnmafiamngcommon.ME000900003, bcnmafiamngcommon.ME000900003Msg, bmlmafiamngnot.NotiMttrDtlsInfoReply{}
	}

	return true, "", "", resp
}

// NotiMttrSave : W-MNG-NOT-01-003 공지 사항 저장
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngnot.NotiMttrDtlsInfoReq
// @Return bool, string, string
func NotiMttrSave(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngnot.NotiMttrSaveReq) (bool, string, string) {

	var (
		srvrTime time.Time
		notiMttr dbmlmafianot.NotiMttr
	)

	// 제목 또는 내용이 없는 공지사항 등록시 오류
	if len(strings.TrimSpace(pRequest.NotiTitle)) < 1 || len(strings.TrimSpace(pRequest.NotiCtt)) < 1 {
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "NotiMttrSave", "pRequest.NotiTitle : ", pRequest.NotiTitle, "pRequest.NotiCtt : ", pRequest.NotiCtt)
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000900004)
		return false, bcnmafiamngcommon.ME000900004, bcnmafiamngcommon.ME000900004Msg
	}

	srvrTime, _ = utility.GetSrvrTime(db)

	// 수정 프로세스
	if len(pRequest.NotiNo) > 0 {
		d1 := db.Table("noti_mttr nm").Where("nm.noti_no = ?", pRequest.NotiNo)
		d1 = d1.Limit(1).Find(&notiMttr)

		err := d1.Error
		if err != nil {
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "NotiMttrSave->Find", err.Error())
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000900003, err.Error())
			return false, bcnmafiamngcommon.ME000900003, bcnmafiamngcommon.ME000900003Msg
		}

		// 공지사항이 존재하지 않을 경우 오류
		if d1.RowsAffected == 0 {
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "NotiMttrSave-->Find result", "notiNo: ", pRequest.NotiNo)
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000900003)
			return false, bcnmafiamngcommon.ME000900003, bcnmafiamngcommon.ME000900003Msg
		}

		err = d1.Model(&notiMttr).Updates(map[string]interface{}{
			"noti_title": pRequest.NotiTitle,
			"noti_ctt":   pRequest.NotiCtt,
			"moddt":      srvrTime,
			"modifr":     pAdmnInfo.AdmnRegId,
		}).Error

		if err != nil {
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "NotiMttrSave->Updates", err.Error())
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000900004, err.Error())
			return false, bcnmafiamngcommon.ME000900004, bcnmafiamngcommon.ME000900004Msg
		}

	} else { // 등록 프로세스
		notiMttr := dbmlmafianot.NotiMttr{
			NotiMttrRegId: utility.MakeBizID(bcnmafiamngnot.PrefixRegIdNoticemttrs, bcnmafiamngnot.SuffixRegIdNoticemttrs), //공지사항등록ID
			NotiNo:        utility.MakeBizNumber(bcnmafiamngnot.PrefixString, bcnmafiamngnot.SuffixNumber),                 //공지번호
			NotiTitle:     pRequest.NotiTitle,                                                                              //공지제목
			NotiCtt:       pRequest.NotiCtt,                                                                                //공지내용
			Regdt:         srvrTime,                                                                                        //등록일
			Regr:          pAdmnInfo.AdmnRegId,                                                                             //등록자
			Moddt:         sql.NullTime{},                                                                                  //수정일
			Modifr:        sql.NullString{},                                                                                //수정자
		}

		if err := db.Create(&notiMttr).Error; err != nil {
			utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "NotiMttrSave->Create", err.Error())
			return false, bcnmafiamngcommon.ME000900004, bcnmafiamngcommon.ME000900004Msg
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

	d1 := db.Table(`noti_mttr`).Where(`noti_no`, pRequest.NotiNo).Limit(1).Find(&notiMttr)

	err := db.Error
	if err != nil {
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "NotiMttrDel->Find")
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000900005)
		return false, bcnmafiamngcommon.ME000900005, bcnmafiamngcommon.ME000900005Msg
	}

	// 공지사항이 존재하지 않을 경우 오류
	if d1.RowsAffected == 0 {
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "NotiMttrDel->Find result", "notiNo: ", pRequest.NotiNo)
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000900003)
		return false, bcnmafiamngcommon.ME000900003, bcnmafiamngcommon.ME000900003Msg
	}

	err = d1.Where("noti_no", pRequest.NotiNo).Delete(&dbmlmafianot.NotiMttr{}).Error
	if err != nil {
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, "NotiMttrDel->Delete", err.Error())
		utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000900005)
		return false, bcnmafiamngcommon.ME000900005, bcnmafiamngcommon.ME000900005Msg
	}

	return true, "", ""
}
