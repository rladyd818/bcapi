package bizpubmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlmafiaevt "bcapi/com/bizmodels/mafia/evt"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlpubmafiaevt "bcapi/com/bizmodels/pubmafia/evt"
	dbmlmafiaevt "bcapi/database/dbmodels/mafia/evt"
	"bcapi/lib/utility"
	"gorm.io/gorm"
	"math"
)

func init() {
}

//SELECT
//ei.evnt_reg_id,
//ei.evnt_no,
//ei.evnt_title,
//ei.evnt_destn,
//ei.evnt_cd,
//ei.evnt_typ_cd,
//ei.evnt_st_cd,
//ei.evnt_strdt,
//ei.evnt_enddt,
//ei.evnt_prn_typ_cd,
//ei.evnt_page_url,
//ei.evnt_ctt,
//ei.regdt,
//ei.regr,
//ei.moddt,
//ei.modifr,
//ae.airdp_no,
//ae.blkchn_dv_cd,
//ae.coin_tkn_cd,
//ae.airdp_qnt,
//es.lnk_scrn_cd,
//tcmne.cart_reg_id,
//tcmne.cart_no,
//tve.vot_evnt_no,
//tve.vot_evnt_typ_cd,
//tve.vot_evnt_opto_typ_cd,
//tve.vot_evnt_item_cnt,
//tve.opto_no,
//tve.item_nm,
//tve.rcgn_value,
//tve.srt_seq
//FROM evnt_info ei
//LEFT OUTER JOIN airdp_evnt ae ON ei.evnt_reg_id = ae.evnt_reg_id AND ei.evnt_st_cd = ''
//LEFT OUTER JOIN evnt_scrn es ON ei.evnt_reg_id = es.evnt_reg_id
//LEFT OUTER JOIN (
//SELECT cmne.evnt_reg_id,
//cmne.cart_reg_id,
//ct.cart_no
//FROM cart_mmb_ntry_evnt cmne
//INNER JOIN cart ct ON cmne.cart_reg_id = cmne.cart_reg_id AND ct.cart_st_cd = ''
//) tcmne ON ei.evnt_reg_id = tcmne.evnt_reg_id
//LEFT OUTER JOIN (
//SELECT
//ve.evnt_reg_id,
//ve.vot_evnt_no,
//ve.vot_evnt_typ_cd,
//ve.vot_evnt_opto_typ_cd,
//ve.vot_evnt_item_cnt,
//veo.opto_no,
//veo.item_nm,
//veo.rcgn_value,
//veo.srt_seq
//FROM vot_evnt ve
//INNER JOIN vot_evnt_opto veo ON ve.evnt_reg_id = veo.evnt_reg_id
//) tve ON ei.evnt_reg_id = tve.evnt_reg_id

// EvntInq : COM-05-007 이벤트 정보 조회
// @Summary :
// @Description :
func EvntInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pEvntInqReqInfo *bmlpubmafiaevt.EvntInqReqInfo) (bmlmafiaevt.EvntInqReplyInfo, bool, string, string) {
	var (
		evntInqReplyInfo    bmlmafiaevt.EvntInqReplyInfo      // 이벤트 조회 회신 정보
		evntInfo            dbmlmafiaevt.EvntInfo             // 이벤트 정보
		airdpEvntList       []bmlmafiaevt.AirdpEvntInfo       // 임시 에어드랍 이벤트 목록
		cartMmbNtryEvntList []bmlmafiaevt.CartMmbNtryEvntInfo // 임시 카르텔 회원 가입 이벤트 목록
		votEvntInfoTmp      bmlmafiaevt.VotEvntInfoTmp        // 임시 투표 이벤트 정보
		votEvntInfo         bmlmafiaevt.VotEvntInfo           // 투표 이벤트 정보
		votEvntOptoList     []bmlmafiaevt.VotEvntOptoInfo     // 임시 투표 선택지 목록
	)

	// 이벤트 조회
	d1 := db.Select(`
	ei.evnt_reg_id,
	ei.evnt_no,
	ei.evnt_title,
	ei.evnt_destn,
	ei.evnt_cd,
	ei.evnt_typ_cd,
	ei.evnt_st_cd,
	ei.evnt_strdt,
	ei.evnt_enddt,
	ei.evnt_prn_typ_cd,
	ei.evnt_page_url,
	ei.evnt_ctt
	`)
	d1 = d1.Table(`evnt_info ei`)
	d1 = d1.Where(`ei.evnt_st_cd = 'EV00300002'`)
	d1 = d1.Where(`now() BETWEEN ei.evnt_strdt AND ei.evnt_enddt`)
	d1 = d1.Where(`ei.evnt_cd = ?`, pEvntInqReqInfo.EvntCd)
	err := d1.Scan(&evntInfo).Error
	if err != nil {
		utility.PrintLog("", bcncommon.SystemLogError, "EvntInq-->evntInfo", err.Error())
		return evntInqReplyInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 에어드랍 회신 정보
	dAirdpEvntList := db.Select("ae.airdp_no, ae.blkchn_dv_cd, ae.coin_tkn_cd, cc1.com_cd_nm as coin_tkn_nm, ae.airdp_qnt")
	dAirdpEvntList = dAirdpEvntList.Table("airdp_evnt ae")
	dAirdpEvntList = dAirdpEvntList.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'BC002' AND use_yn = 'Y') cc1 ON cc1.com_cd = ae.coin_tkn_cd")
	dAirdpEvntList = dAirdpEvntList.Where("evnt_reg_id = ?", evntInfo.EvntRegId)
	dAirdpEvntList = dAirdpEvntList.Order("evnt_reg_id, reg_seq")
	if err := dAirdpEvntList.Scan(&airdpEvntList).Error; err != nil {
		utility.PrintLog("", bcncommon.SystemLogError, "EvntInq-->airdpEvntListTmp", err.Error())
		utility.PrintLog("", bcncommon.SystemLogError, "EvntInq-->airdpEvntListTmp:evntInfo.EvntRegId", evntInfo.EvntRegId)
		return evntInqReplyInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 카르텔 자동 가입 회신 정보
	dCartMmbNtryEvntList := db.Select("ct.cart_no, ct.cart_nm")
	dCartMmbNtryEvntList = dCartMmbNtryEvntList.Table("cart_mmb_ntry_evnt cmne")
	dCartMmbNtryEvntList = dCartMmbNtryEvntList.Joins("INNER JOIN cart ct ON cmne.cart_reg_id = ct.cart_reg_id AND ct.cart_st_cd = 'CA00100002'")
	dCartMmbNtryEvntList = dCartMmbNtryEvntList.Where("cmne.evnt_reg_id = ?", evntInfo.EvntRegId)
	if err := dCartMmbNtryEvntList.Scan(&cartMmbNtryEvntList).Error; err != nil {
		utility.PrintLog("", bcncommon.SystemLogError, "EvntInq-->cartMmbNtryEvntListTmp", err.Error())
		utility.PrintLog("", bcncommon.SystemLogError, "EvntInq-->cartMmbNtryEvntListTmp:evntInfo.EvntRegId", evntInfo.EvntRegId)
		return evntInqReplyInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 투표 정보
	dVotEvntInfo := db.Select("ve.vot_evnt_no, ve.vot_evnt_typ_cd, ve.vot_evnt_opto_typ_cd, ve.vot_evnt_item_cnt")
	dVotEvntInfo = dVotEvntInfo.Table("vot_evnt ve")
	dVotEvntInfo = dVotEvntInfo.Where("ve.evnt_reg_id = ?", evntInfo.EvntRegId)
	if err := dVotEvntInfo.Find(&votEvntInfoTmp).Error; err != nil {
		utility.PrintLog("", bcncommon.SystemLogError, "EvntInq-->votEvntInfoTmp", err.Error())
		utility.PrintLog("", bcncommon.SystemLogError, "EvntInq-->votEvntInfoTmp:evntInfo.EvntRegId", evntInfo.EvntRegId)
		return evntInqReplyInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 투표 선택지 정보
	dVotEvntOptoList := db.Select("veo.opto_no, veo.item_nm, veo.rcgn_value")
	dVotEvntOptoList = dVotEvntOptoList.Table("vot_evnt_opto veo")
	dVotEvntOptoList = dVotEvntOptoList.Where("veo.evnt_reg_id = ?", evntInfo.EvntRegId)
	dVotEvntOptoList = dVotEvntOptoList.Order("reg_seq")
	if err := dVotEvntOptoList.Scan(&votEvntOptoList).Error; err != nil {
		utility.PrintLog("", bcncommon.SystemLogError, "EvntInq-->votEvntOptoListTmp", err.Error())
		utility.PrintLog("", bcncommon.SystemLogError, "EvntInq-->votEvntOptoListTmp:evntInfo.EvntRegId", evntInfo.EvntRegId)
		return evntInqReplyInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	if len(airdpEvntList) == 0 {
		var airdpEvntListNull bmlmafiaevt.AirdpEvntInfo
		airdpEvntList = append(airdpEvntList, airdpEvntListNull)
	}

	if len(cartMmbNtryEvntList) == 0 {
		var cartMmbNtryEvntInfoEmpty bmlmafiaevt.CartMmbNtryEvntInfo
		cartMmbNtryEvntList = append(cartMmbNtryEvntList, cartMmbNtryEvntInfoEmpty)
	}

	if len(votEvntOptoList) == 0 {
		var votEvntOptoInfoEmpty bmlmafiaevt.VotEvntOptoInfo
		votEvntOptoList = append(votEvntOptoList, votEvntOptoInfoEmpty)
	}

	votEvntInfo.VotEvntNo = votEvntInfoTmp.VotEvntNo
	votEvntInfo.VotEvntTypCd = votEvntInfoTmp.VotEvntTypCd
	votEvntInfo.VotEvntOptoTypCd = votEvntInfoTmp.VotEvntOptoTypCd
	votEvntInfo.VotEvntItemCnt = votEvntInfoTmp.VotEvntItemCnt
	votEvntInfo.VotEvntOptoList = votEvntOptoList

	// 이벤트 회신 정보
	evntInfoTmp := bmlmafiaevt.EvntInfo{
		EvntPrnTypCd:        evntInfo.EvntPrnTypCd, //이벤트출력유형코드
		EvntPageUrl:         evntInfo.EvntPageUrl,  //이벤트페이지URL
		EvntCtt:             evntInfo.EvntCtt,      //이벤트내용
		AirdpEvntList:       airdpEvntList,         //에어드롭이벤트목록
		CartMmbNtryEvntList: cartMmbNtryEvntList,   //카르텔회원가입이벤트목록
		VotEvntInfo:         votEvntInfo,           //투표이벤트정보
	}
	evntInqReplyInfo.EvntInfo = evntInfoTmp

	return evntInqReplyInfo, true, "", ""
}

// ExtnEvntInq : COM-05-010 외부 이벤트 정보 조회 onus용
// @Summary :
// @Description :
func ExtnEvntInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pEvntInqReqInfo *bmlpubmafiaevt.ExtnEvntInqReqInfo) (bmlmafiaevt.ExtnEvntInqReplyInfo, bool, string, string) {
	var (
		evntInqReplyInfo   bmlmafiaevt.ExtnEvntInqReplyInfo  // 이벤트 조회 회신 정보
		evntInfo           dbmlmafiaevt.EvntInfo             // 이벤트 정보
		votEvntInfoTmp     bmlmafiaevt.VotEvntInfoTmp        // 임시 투표 이벤트 정보
		votEvntInfo        bmlmafiaevt.ExtnVotEvntInfo       // 투표 이벤트 정보
		votEvntOptoList    []dbmlmafiaevt.VotEvntOpto        // DB 투표 선택지 목록
		votEvntOptoRetList []bmlmafiaevt.ExtnVotEvntOptoInfo // 임시 투표 선택지 목록
	)

	// 이벤트 조회
	d1 := db.Select(`
	ei.evnt_reg_id,
	ei.evnt_no,
	ei.evnt_title,
	ei.evnt_destn,
	ei.evnt_cd,
	ei.evnt_typ_cd,
	ei.evnt_st_cd,
	ei.evnt_strdt,
	ei.evnt_enddt,
	ei.evnt_prn_typ_cd,
	ei.evnt_page_url,
	ei.evnt_ctt
	`)
	d1 = d1.Table(`evnt_info ei`)
	d1 = d1.Where(`ei.evnt_st_cd = 'EV00300002'`)
	d1 = d1.Where(`now() BETWEEN ei.evnt_strdt AND ei.evnt_enddt`)
	d1 = d1.Where(`ei.evnt_no = ?`, pEvntInqReqInfo.EvntNo)
	err := d1.Scan(&evntInfo).Error
	if err != nil {
		utility.PrintLog("", bcncommon.SystemLogError, "EvntInq-->evntInfo", err.Error())
		return evntInqReplyInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 투표 정보
	dVotEvntInfo := db.Select("ve.vot_evnt_no, ve.vot_evnt_typ_cd, ve.vot_evnt_opto_typ_cd, ve.vot_evnt_item_cnt")
	dVotEvntInfo = dVotEvntInfo.Table("vot_evnt ve")
	dVotEvntInfo = dVotEvntInfo.Where("ve.evnt_reg_id = ?", evntInfo.EvntRegId)
	if err := dVotEvntInfo.Find(&votEvntInfoTmp).Error; err != nil {
		utility.PrintLog("", bcncommon.SystemLogError, "EvntInq-->votEvntInfoTmp", err.Error())
		utility.PrintLog("", bcncommon.SystemLogError, "EvntInq-->votEvntInfoTmp:evntInfo.EvntRegId", evntInfo.EvntRegId)
		return evntInqReplyInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 투표 선택지 정보
	dVotEvntOptoList := db.Select("evnt_reg_id, reg_seq, opto_no, item_nm, rcgn_value, srt_seq, vot_cnt")
	dVotEvntOptoList = dVotEvntOptoList.Table("vot_evnt_opto")
	dVotEvntOptoList = dVotEvntOptoList.Where("evnt_reg_id = ?", evntInfo.EvntRegId)
	dVotEvntOptoList = dVotEvntOptoList.Order("reg_seq")
	if err := dVotEvntOptoList.Scan(&votEvntOptoList).Error; err != nil {
		utility.PrintLog("", bcncommon.SystemLogError, "EvntInq-->votEvntOptoListTmp", err.Error())
		utility.PrintLog("", bcncommon.SystemLogError, "EvntInq-->votEvntOptoListTmp:evntInfo.EvntRegId", evntInfo.EvntRegId)
		return evntInqReplyInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	if len(votEvntOptoList) == 0 {
	}

	// 총 투표 수 계산
	var totVotCnt int64 = 0
	for _, votEvntOptoInfo := range votEvntOptoList {
		totVotCnt = totVotCnt + votEvntOptoInfo.VotCnt
	}

	for _, votEvntOptoInfo := range votEvntOptoList {

		var votRt int64 = 0

		if votEvntOptoInfo.VotCnt > 0 {
			votRtTmp := (float64(votEvntOptoInfo.VotCnt) / float64(totVotCnt)) * 100
			votRt = int64(math.Round(votRtTmp))
		} else {
			votRt = 0
		}

		extnVotEvntOptoInfo := bmlmafiaevt.ExtnVotEvntOptoInfo{
			OptoNo:    votEvntOptoInfo.OptoNo,    //선택지번호
			ItemNm:    votEvntOptoInfo.ItemNm,    //항목명
			RcgnValue: votEvntOptoInfo.RcgnValue, //식별값
			VotRt:     votRt,                     //투표율
		}

		votEvntOptoRetList = append(votEvntOptoRetList, extnVotEvntOptoInfo)
	}

	votEvntInfo.VotEvntNo = votEvntInfoTmp.VotEvntNo
	votEvntInfo.VotEvntTypCd = votEvntInfoTmp.VotEvntTypCd
	votEvntInfo.VotEvntOptoTypCd = votEvntInfoTmp.VotEvntOptoTypCd
	votEvntInfo.VotEvntItemCnt = votEvntInfoTmp.VotEvntItemCnt
	votEvntInfo.VotEvntOptoList = votEvntOptoRetList

	// 이벤트 회신 정보
	evntInfoTmp := bmlmafiaevt.ExtnEvntInfo{
		VotEvntInfo: votEvntInfo, //투표이벤트정보
	}
	evntInqReplyInfo.EvntInfo = evntInfoTmp

	return evntInqReplyInfo, true, "", ""
}
