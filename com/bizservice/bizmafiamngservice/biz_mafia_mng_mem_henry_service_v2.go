package bizmafiamngservice

import (
	bcnmafiamngcommon "bcapi/com/bizconst/mafiamng/mngcommon"
	bcnmafiamngmem "bcapi/com/bizconst/mafiamng/mngmem"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	bmlmafiamngmem "bcapi/com/bizmodels/mafiamng/mngmem"
	"bcapi/lib/utility"
	"gorm.io/gorm"
)

// MmbMgntWltDtlsInfoInq_v2 : W-MNG-MEM-06-002 회원 관리 지갑 상세 정보 조회 v110
// @Summary :
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiamngmem.MmbMgntWltDtlsInfoInqReq_v2
// @Return bmlmafiamngmem.MmbMgntWltDtlsInfoInqReply_v2, bool, string, string
func MmbMgntWltDtlsInfoInq_v2(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntWltDtlsInfoInqReq_v2) (bmlmafiamngmem.MmbMgntWltDtlsInfoInqReply_v2, bool, string, string) {
	var (
		reply bmlmafiamngmem.MmbMgntWltDtlsInfoInqReply_v2

		enc      *utility.ErrNCode
		crdValid *gorm.DB
		err      error
	)

	crdValid = db.Select(`mw.blkchn_dv_cd
								, ccidv.com_cd_nm 						BlkchnDvNm
								, mw.coin_tkn_cd
								, ccitkn.com_cd_nm 						CoinTknDvNm
								, mw.wlt_nm WltNm
								, mw.wlt_st_cd
								, ccist.com_cd_nm 						StNm
								, mw.wlt_addr WltAddr
								, mw.hold_coin_qnt 						HoldCoinQnt
								, mw.biz_wlt_reg_id
								, bw.wlt_addr 							BizWltAddr
								, if(? = ?, bw.hold_coin_qnt, if(? = ?, bw.hold_tkn_qnt, '코인토큰코드오류')) BizWltHoldCoinTknQnt
								, date_format(mw.regdt, '%Y-%m-%d') 	Regdt
								, date_format(mw.moddt, '%Y-%m-%d') 	Moddt
								`,
		// 코인 토큰 구분에서 Klay일 경우 업무 지갑의 보유코인수량을 가져오면되고 mafi일 경우 보유토큰 수량을 가져오면됩니다
		pRequest.CoinTknCd, bcnmafiamngmem.CoinTknKlaytn, pRequest.CoinTknCd, bcnmafiamngmem.CoinTknMafi).
		Table(`(select * from mmb_info where mmb_no = ?) mi`, pRequest.MmbNo).
		Joins(`inner join (select * from mmb_wlt where wlt_addr = ? and blkchn_dv_cd = ? and coin_tkn_cd = ?) mw
					on mi.mmb_reg_id = mw.mmb_reg_id`, pRequest.WltAddr, pRequest.BlkchnDvCd, pRequest.CoinTknCd).
		Joins(`inner join com_cd_info ccidv
    				on ccidv.com_cd = mw.blkchn_dv_cd`).
		Joins(`inner join com_cd_info ccitkn
    				on ccitkn.com_cd = mw.coin_tkn_cd`).
		Joins(`inner join com_cd_info ccist
    				on ccist.com_cd = mw.wlt_st_cd`).
		Joins(`inner join biz_wlt bw
    				on mw.biz_wlt_reg_id = bw.biz_wlt_reg_id`)
	err = crdValid.Limit(1).Find(&reply).Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntWltDtlsInfoInq_v2 --> Find(&reply)", bcnmafiamngcommon.ME000301031, bcnmafiamngcommon.ME000301031Caus, bcnmafiamngcommon.ME000301031Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	return reply, true, "", ""
}
