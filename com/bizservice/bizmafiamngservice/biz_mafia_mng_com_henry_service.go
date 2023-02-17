package bizmafiamngservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiamngcommon "bcapi/com/bizconst/mafiamng/mngcommon"
	bmlmafiamngcommon "bcapi/com/bizmodels/mafiamng/mngcommon"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	"bcapi/lib/utility"
	"gorm.io/gorm"
)

func init() {
}

// BrdListInq : W-MNG-COM-01-004	게시판 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntListInqReq
// @Return bmlmafiamngmem.MmbMgntListInqReply, bool, string, string
func BrdListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcommon.BrdListInqReq) (bmlmafiamngcommon.BrdListInqReply, bool, string, string) {
	var (
		reply bmlmafiamngcommon.BrdListInqReply
		brds  []bmlmafiamngcommon.BrdList

		crdValid *gorm.DB

		enc *utility.ErrNCode
		err error
	)

	// 회원 목록 조회
	crdValid = db.
		Select(`c.cart_no			CartNo,
					cb.brd_no 			BrdNo,
					cb.brd_nm 			BrdNm,
					cb.brd_st_cd		BrdStCd,
					ccist.com_cd_nm		BrdStNm,
					cb.brd_typ_cd		BrdTypCd,
					ccityp.com_cd_nm	BrdTypNm
					`).
		Table(`cart_brd cb`).
		Joins(`inner join cart c on c.cart_reg_id = cb.cart_reg_id and c.cart_no = ?`, pRequest.CartNo).
		Joins(`inner join com_cd_info ccist on ccist.com_cd = cb.brd_st_cd`).
		Joins(`inner join com_cd_info ccityp on ccityp.com_cd = cb.brd_typ_cd`).
		Where(`brd_st_cd = ?`, bcnmafiamngcommon.CartBrdUsing)
	crdValid = crdValid.Find(&brds)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewErrNCode("MmbMgntListInq --> Find(&brds)", bcnmafiamngcommon.ME000101001, bcnmafiamngcommon.ME000101001Caus, bcnmafiamngcommon.ME000101001Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pAdmnInfo.SessionToken, pAdmnInfo.AdmnNo, bcncommon.SystemLogDebug, "MmbMgntListInq --> Find(&brds)", brds)

	reply.Brds = brds

	if len(reply.Brds) < 1 || reply.Brds == nil {
		reply.Brds = make([]bmlmafiamngcommon.BrdList, 0)
	}

	return reply, true, "", ""
}
