package bizmafiamngservice

import (
	bcnmafiamngcommon "bcapi/com/bizconst/mafiamng/mngcommon"
	bcnmafiamngstk "bcapi/com/bizconst/mafiamng/mngstk"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	bmlmafiamngstk "bcapi/com/bizmodels/mafiamng/mngstk"
	"bcapi/lib/utility"
	"bcapi/lib/utility/page"
	"gorm.io/gorm"
)

func init() {
}

// StkPlcyListInq : W-MNG-STK-02-001	스테이킹 정책 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiamngstk.StkPlcyListInqReq
// @Return bmlmafiamngstk.StkPlcyListInqReply, bool, string, string
func StkPlcyListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngstk.StkPlcyListInqReq) (bmlmafiamngstk.StkPlcyListInqReply, bool, string, string) {
	var (
		reply bmlmafiamngstk.StkPlcyListInqReply

		crdValid, subQry, subRnQry *gorm.DB
		sp                         *page.SimplyPageInfo

		enc *utility.ErrNCode
		err error
	)

	subQry = db.Select(`sp.blkchn_dv_cd      BlkchnDvCd
							, ccidc.com_cd_nm      BlkchnNm
							, sp.coin_tkn_cd       CoinTknCd
							, ccitc.com_cd_nm      CoinTknNm
							, smi.smctrt_cd        SmctrtCd
							, smi.smctrt_nm        SmctrtNm
							, sp.rwrd_limt_yn      RwrdLimtYn
							, sp.max_rwrd_coin_qnt MaxRwrdCoinQnt
							, sp.cur_rwrd_coin_qnt CurRwrdCoinQnt
							, sp.regdt             Regdt
							, sp.moddt             Moddt
							`).
		// 스테이킹 정책 : 블록체인 구분코드,
		Table(`(select * from stk_plcy
								where if(? = '' or ? is null, 1=1, blkchn_dv_cd = ?)
									and if(? = '' or ? is null, 1=1, coin_tkn_cd = ?)
									and if(? <> 'CM00900001' && ? <> 'CM00900002', 1=1,
											if(? = 'CM00900001',
											date_format(regdt, '%Y-%m-%d') >= ? and date_format(regdt, '%Y-%m-%d') <= ?,
											date_format(moddt, '%Y-%m-%d') >= ? and date_format(moddt, '%Y-%m-%d') <= ?))) sp`,
			pRequest.BlkchnDvCd, pRequest.BlkchnDvCd, pRequest.BlkchnDvCd,
			pRequest.CoinTknCd, pRequest.CoinTknCd, pRequest.CoinTknCd,
			pRequest.TrmSrchDvCd, pRequest.TrmSrchDvCd,
			pRequest.TrmSrchDvCd,
			pRequest.SrchStrdt, pRequest.SrchStrdt,
			pRequest.SrchEnddt, pRequest.SrchEnddt).
		Joins(`inner join (select * from stk_rwrd_plcy) srp
                                on srp.blkchn_dv_cd = sp.blkchn_dv_cd and srp.coin_tkn_cd = sp.coin_tkn_cd`).
		Joins(`inner join (select * from smctrt_info where smctrt_st_cd = ?) smi on smi.blkchn_dv_cd = srp.blkchn_dv_cd`, bcnmafiamngstk.SmctrtStReg).
		Joins(`inner join com_cd_info ccidc on ccidc.com_cd = sp.blkchn_dv_cd`).
		Joins(`inner join com_cd_info ccitc on ccitc.com_cd = sp.coin_tkn_cd`)

	subRnQry = db.Select(`row_number() over (partition by SmctrtCd, MaxRwrdCoinQnt, CurRwrdCoinQnt order by SmctrtCd) rn
							, a.BlkchnDvCd
							, a.BlkchnNm
							, a.CoinTknCd
							, a.CoinTknNm
							, a.SmctrtCd
							, a.SmctrtNm
							, a.RwrdLimtYn
							, a.MaxRwrdCoinQnt
							, a.CurRwrdCoinQnt
							, a.Regdt
							, a.Moddt
							`).Table(`(?) a`, subQry)

	crdValid = db.Table(`(?) b`, subRnQry).Where(`b.rn = 1`)

	err, sp = page.NewSimplyPageBySize(pRequest.PageNo, pRequest.Pagerecnum).SimplyMustNewPagination(crdValid, &reply.StkPlcyList)
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartListInq --> Find(&cartList)", bcnmafiamngcommon.ME001700001, bcnmafiamngcommon.ME001700001Caus, bcnmafiamngcommon.ME001700001Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.PageInfo = sp

	if len(reply.StkPlcyList) < 1 || reply.StkPlcyList == nil {
		reply.StkPlcyList = make([]bmlmafiamngstk.StkPlcyListForStkPlcyListInqReq, 0)
	}

	return reply, true, "", ""
}

// StkPlcyDtlsInfoInq : W-MNG-STK-02-002	스테이킹 정책 상세 정보 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiamngstk.StkPlcyDtlsInfoInqReq
// @Return bmlmafiamngstk.StkPlcyDtlsInfoInqReply, bool, string, string
func StkPlcyDtlsInfoInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngstk.StkPlcyDtlsInfoInqReq) (bmlmafiamngstk.StkPlcyDtlsInfoInqReply, bool, string, string) {
	var (
		reply bmlmafiamngstk.StkPlcyDtlsInfoInqReply

		crdValid, subQry, subRnQry *gorm.DB

		enc *utility.ErrNCode
		err error
	)

	subQry = db.Select(`sp.blkchn_dv_cd      BlkchnDvCd
							, ccidc.com_cd_nm      BlkchnNm
							, sp.coin_tkn_cd       CoinTknCd
							, ccitc.com_cd_nm      CoinTknNm
							, smi.smctrt_cd        SmctrtCd
							, smi.smctrt_nm        SmctrtNm
							, sp.rwrd_limt_yn      RwrdLimtYn
							, sp.max_rwrd_coin_qnt MaxRwrdCoinQnt
							, sp.cur_rwrd_coin_qnt CurRwrdCoinQnt
							, sp.regdt             Regdt
							, sp.moddt             Moddt
							`).
		// 스테이킹 정책 : 블록체인 구분코드,
		Table(`(select * from stk_plcy
								where if(? = '' or ? is null, 1=1, blkchn_dv_cd = ?)
									and if(? = '' or ? is null, 1=1, coin_tkn_cd = ?)) sp`,
			pRequest.BlkchnDvCd, pRequest.BlkchnDvCd, pRequest.BlkchnDvCd,
			pRequest.CoinTknCd, pRequest.CoinTknCd, pRequest.CoinTknCd).
		Joins(`inner join (select * from stk_rwrd_plcy) srp
                                on srp.blkchn_dv_cd = sp.blkchn_dv_cd and srp.coin_tkn_cd = sp.coin_tkn_cd`).
		Joins(`inner join (select * from smctrt_info where smctrt_st_cd = ? and smctrt_cd = ?) smi on smi.blkchn_dv_cd = srp.blkchn_dv_cd`,
			bcnmafiamngstk.SmctrtStReg, pRequest.SmctrtCd).
		Joins(`inner join com_cd_info ccidc on ccidc.com_cd = sp.blkchn_dv_cd`).
		Joins(`inner join com_cd_info ccitc on ccitc.com_cd = sp.coin_tkn_cd`)

	subRnQry = db.Select(`row_number() over (partition by SmctrtCd, MaxRwrdCoinQnt, CurRwrdCoinQnt order by SmctrtCd) rn
							, a.BlkchnNm
							, a.CoinTknNm
							, a.SmctrtNm
							, a.RwrdLimtYn
							, a.MaxRwrdCoinQnt
							, a.CurRwrdCoinQnt
							, a.Regdt
							, a.Moddt
							`).Table(`(?) a`, subQry)

	crdValid = db.Table(`(?) b`, subRnQry).Where(`b.rn = 1`)
	crdValid = crdValid.Find(&reply)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartDtlsInfoInq --> Find(&reply.CartOpenReqInfo)", bcnmafiamngcommon.ME001700003, bcnmafiamngcommon.ME001700003Caus, bcnmafiamngcommon.ME001700003Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	return reply, true, "", ""
}

// StkPlcyReg : W-MNG-STK-02-003	스테이킹 정책 등록
// @Summary :
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiamngstk.StkPlcyRegReq
// @Return bmlmafiamngstk.StkPlcyRegReply, bool, string, string
func StkPlcyReg(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngstk.StkPlcyRegReq) (bmlmafiamngstk.StkPlcyRegReply, bool, string, string) {
	var (
		reply bmlmafiamngstk.StkPlcyRegReply
	)

	return reply, true, "", ""
}

// StkPlcyInfoSave : W-MNG-STK-02-004	스테이킹 정책 정보 저장
// @Summary :
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiamngstk.StkPlcyInfoSaveReq
// @Return bmlmafiamngstk.StkPlcyInfoSaveReply, bool, string, string
func StkPlcyInfoSave(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngstk.StkPlcyInfoSaveReq) (bmlmafiamngstk.StkPlcyInfoSaveReply, bool, string, string) {
	var (
		reply bmlmafiamngstk.StkPlcyInfoSaveReply
	)

	return reply, true, "", ""
}

// StkPlcyInfoDel : W-MNG-STK-02-005	스테이킹 정책 삭제
// @Summary :
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiamngstk.StkPlcyInfoDelReq
// @Return bmlmafiamngstk.StkPlcyInfoDelReply, bool, string, string
func StkPlcyInfoDel(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngstk.StkPlcyInfoDelReq) (bmlmafiamngstk.StkPlcyInfoDelReply, bool, string, string) {
	var (
		reply bmlmafiamngstk.StkPlcyInfoDelReply
	)

	return reply, true, "", ""
}

// StkRwrdPlcyListInq : W-MNG-STK-02-006	스테이킹 보상 정책 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiamngstk.StkRwrdPlcyListInqReq
// @Return bmlmafiamngstk.StkRwrdPlcyListInqReply, bool, string, string
func StkRwrdPlcyListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngstk.StkRwrdPlcyListInqReq) (bmlmafiamngstk.StkRwrdPlcyListInqReply, bool, string, string) {
	var (
		reply bmlmafiamngstk.StkRwrdPlcyListInqReply

		crdValid, subQry, subRnQry *gorm.DB
		sp                         *page.SimplyPageInfo

		enc *utility.ErrNCode
		err error
	)

	subQry = db.Select(`srp.blkchn_dv_cd   BlkchnDvCd
							, ccidc.com_cd_nm    BlkchnNm
							, srp.coin_tkn_cd    CoinTknCd
							, ccitc.com_cd_nm    CoinTknNm
							, srp.nft_crd_grd_cd NftCrdGrdCd
							, ccincg.com_cd_nm   NftCrdGrdNm
							, srp.hall_strdt     HallStrdt
							, srp.hall_enddt     HallEnddt
							, srp.rwrd_coin_qnt  RwrdCoinQnt
							, srp.regdt          Regdt
							, srp.moddt          Moddt
							`).
		// 스테이킹 정책 : 블록체인 구분코드,
		Table(`(select * from stk_plcy
								where if(? = '' or ? is null, 1=1, blkchn_dv_cd = ?)
									and if(? = '' or ? is null, 1=1, coin_tkn_cd = ?)) sp`,
			pRequest.BlkchnDvCd, pRequest.BlkchnDvCd, pRequest.BlkchnDvCd,
			pRequest.CoinTknCd, pRequest.CoinTknCd, pRequest.CoinTknCd).
		Joins(`inner join (select * from stk_rwrd_plcy) srp
                                on srp.blkchn_dv_cd = sp.blkchn_dv_cd and srp.coin_tkn_cd = sp.coin_tkn_cd`).
		Joins(`inner join (select * from smctrt_info where smctrt_st_cd = ?
					and if(? = '' or ? is null, 1=1, smctrt_cd = ?)) smi on smi.blkchn_dv_cd = srp.blkchn_dv_cd`,
			bcnmafiamngstk.SmctrtStReg,
			pRequest.SmctrtCd, pRequest.SmctrtCd, pRequest.SmctrtCd).
		Joins(`inner join com_cd_info ccidc on ccidc.com_cd = sp.blkchn_dv_cd`).
		Joins(`inner join com_cd_info ccitc on ccitc.com_cd = sp.coin_tkn_cd`).
		Joins(`inner join com_cd_info ccincg on ccincg.com_cd = srp.nft_crd_grd_cd`)

	subRnQry = db.Select(`row_number() over (partition by NftCrdGrdCd, RwrdCoinQnt order by NftCrdGrdCd) rn
							, a.BlkchnDvCd
							, a.BlkchnNm
							, a.CoinTknCd
							, a.CoinTknNm
							, a.NftCrdGrdCd
							, a.NftCrdGrdNm
							, a.HallStrdt
							, a.HallEnddt
							, a.RwrdCoinQnt
							, a.Regdt
							, a.Moddt
							`).Table(`(?) a`, subQry)

	crdValid = db.Table(`(?) b`, subRnQry).Where(`b.rn = 1`)

	err, sp = page.NewSimplyPageBySize(pRequest.PageNo, pRequest.Pagerecnum).SimplyMustNewPagination(crdValid, &reply.StkRwrdPlcyList)
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartListInq --> Find(&cartList)", bcnmafiamngcommon.ME001700001, bcnmafiamngcommon.ME001700001Caus, bcnmafiamngcommon.ME001700001Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.PageInfo = sp

	if len(reply.StkRwrdPlcyList) < 1 || reply.StkRwrdPlcyList == nil {
		reply.StkRwrdPlcyList = make([]bmlmafiamngstk.StkRwrdPlcyListForStkRwrdPlcyListInqReq, 0)
	}

	return reply, true, "", ""
}

// StkRwrdPlcyDtlsInfoInq : W-MNG-STK-02-007	스테이킹 보상 정책 상세 정보 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiamngstk.StkRwrdPlcyDtlsInfoInqReq
// @Return bmlmafiamngstk.StkRwrdPlcyDtlsInfoInqReply, bool, string, string
func StkRwrdPlcyDtlsInfoInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngstk.StkRwrdPlcyDtlsInfoInqReq) (bmlmafiamngstk.StkRwrdPlcyDtlsInfoInqReply, bool, string, string) {
	var (
		reply bmlmafiamngstk.StkRwrdPlcyDtlsInfoInqReply

		crdValid, subQry, subRnQry *gorm.DB

		enc *utility.ErrNCode
		err error
	)

	subQry = db.Select(`srp.blkchn_dv_cd   BlkchnDvCd
							, ccidc.com_cd_nm    BlkchnNm
							, srp.coin_tkn_cd    CoinTknCd
							, ccitc.com_cd_nm    CoinTknNm
							, srp.nft_crd_grd_cd NftCrdGrdCd
							, ccincg.com_cd_nm   NftCrdGrdNm
							, srp.hall_strdt     HallStrdt
							, srp.hall_enddt     HallEnddt
							, srp.rwrd_coin_qnt  RwrdCoinQnt
							, srp.regdt          Regdt
							, srp.moddt          Moddt
							`).
		// 스테이킹 정책 : 블록체인 구분코드,
		Table(`(select * from stk_plcy
								where if(? = '' or ? is null, 1=1, blkchn_dv_cd = ?)
									and if(? = '' or ? is null, 1=1, coin_tkn_cd = ?)) sp`,
			pRequest.BlkchnDvCd, pRequest.BlkchnDvCd, pRequest.BlkchnDvCd,
			pRequest.CoinTknCd, pRequest.CoinTknCd, pRequest.CoinTknCd).
		Joins(`inner join (select * from stk_rwrd_plcy where if(? = '' or ? is null, 1=1, nft_crd_grd_cd = ?)) srp
                                on srp.blkchn_dv_cd = sp.blkchn_dv_cd and srp.coin_tkn_cd = sp.coin_tkn_cd`,
			pRequest.NftCrdGrdCd, pRequest.NftCrdGrdCd, pRequest.NftCrdGrdCd).
		Joins(`inner join (select * from smctrt_info where smctrt_st_cd = ?
					and if(? = '' or ? is null, 1=1, smctrt_cd = ?)) smi on smi.blkchn_dv_cd = srp.blkchn_dv_cd`,
			bcnmafiamngstk.SmctrtStReg,
			pRequest.SmctrtCd, pRequest.SmctrtCd, pRequest.SmctrtCd).
		Joins(`inner join com_cd_info ccidc on ccidc.com_cd = sp.blkchn_dv_cd`).
		Joins(`inner join com_cd_info ccitc on ccitc.com_cd = sp.coin_tkn_cd`).
		Joins(`inner join com_cd_info ccincg on ccincg.com_cd = srp.nft_crd_grd_cd`)

	subRnQry = db.Select(`row_number() over (partition by NftCrdGrdCd, RwrdCoinQnt order by NftCrdGrdCd) rn
							, a.BlkchnDvCd
							, a.BlkchnNm
							, a.CoinTknCd
							, a.CoinTknNm
							, a.NftCrdGrdCd
							, a.NftCrdGrdNm
							, a.HallStrdt
							, a.HallEnddt
							, a.RwrdCoinQnt
							, a.Regdt
							, a.Moddt
							`).Table(`(?) a`, subQry)

	crdValid = db.Table(`(?) b`, subRnQry).Where(`b.rn = 1`)
	crdValid = crdValid.Find(&reply)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartDtlsInfoInq --> Find(&reply.CartOpenReqInfo)", bcnmafiamngcommon.ME001700003, bcnmafiamngcommon.ME001700003Caus, bcnmafiamngcommon.ME001700003Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	return reply, true, "", ""
}

// StkRwrdPlcyReg : W-MNG-STK-02-008	스테이킹 보상 정책 등록
// @Summary :
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiamngstk.StkRwrdPlcyRegReq
// @Return bmlmafiamngstk.StkRwrdPlcyRegReply, bool, string, string
func StkRwrdPlcyReg(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngstk.StkRwrdPlcyRegReq) (bmlmafiamngstk.StkRwrdPlcyRegReply, bool, string, string) {
	var (
		reply bmlmafiamngstk.StkRwrdPlcyRegReply
	)

	return reply, true, "", ""
}

// StkRwrdPlcySave : W-MNG-STK-02-009	스테이킹 보상 정책 저장
// @Summary :
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiamngstk.StkRwrdPlcySaveReq
// @Return bmlmafiamngstk.StkRwrdPlcySaveReply, bool, string, string
func StkRwrdPlcySave(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngstk.StkRwrdPlcySaveReq) (bmlmafiamngstk.StkRwrdPlcySaveReply, bool, string, string) {
	var (
		reply bmlmafiamngstk.StkRwrdPlcySaveReply
	)

	return reply, true, "", ""
}

// StkRwrdPlcyDel : W-MNG-STK-02-010	스테이킹 보상 정책 삭제
// @Summary :
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiamngstk.StkRwrdPlcyDelReq
// @Return bmlmafiamngstk.StkRwrdPlcyDelReply, bool, string, string
func StkRwrdPlcyDel(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngstk.StkRwrdPlcyDelReq) (bmlmafiamngstk.StkRwrdPlcyDelReply, bool, string, string) {
	var (
		reply bmlmafiamngstk.StkRwrdPlcyDelReply
	)

	return reply, true, "", ""
}

// CartStkPlcyListInq : W-MNG-STK-03-001	카르텔 스테이킹 정책 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiamngstk.CartStkPlcyListInqReq
// @Return bmlmafiamngstk.CartStkPlcyListInqReply, bool, string, string
func CartStkPlcyListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngstk.CartStkPlcyListInqReq) (bmlmafiamngstk.CartStkPlcyListInqReply, bool, string, string) {
	var (
		reply bmlmafiamngstk.CartStkPlcyListInqReply
	)

	return reply, true, "", ""
}

// CartStkPlcyDtlsInfoInq : W-MNG-STK-03-002	카르텔 스테이킹 정책 상세 정보 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiamngstk.CartStkPlcyDtlsInfoInqReq
// @Return bmlmafiamngstk.CartStkPlcyDtlsInfoInqReply, bool, string, string
func CartStkPlcyDtlsInfoInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngstk.CartStkPlcyDtlsInfoInqReq) (bmlmafiamngstk.CartStkPlcyDtlsInfoInqReply, bool, string, string) {
	var (
		reply bmlmafiamngstk.CartStkPlcyDtlsInfoInqReply
	)

	return reply, true, "", ""
}

// CartStkPlcyReg : W-MNG-STK-03-003	카르텔 스테이킹 정책 등록
// @Summary :
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiamngstk.CartStkPlcyRegReq
// @Return bmlmafiamngstk.CartStkPlcyRegReply, bool, string, string
func CartStkPlcyReg(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngstk.CartStkPlcyRegReq) (bmlmafiamngstk.CartStkPlcyRegReply, bool, string, string) {
	var (
		reply bmlmafiamngstk.CartStkPlcyRegReply
	)

	return reply, true, "", ""
}

// CartStkPlcyInfoSave : W-MNG-STK-03-004	카르텔 스테이킹 정책 정보 저장
// @Summary :
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiamngstk.CartStkPlcyInfoSaveReq
// @Return bmlmafiamngstk.CartStkPlcyInfoSaveReply, bool, string, string
func CartStkPlcyInfoSave(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngstk.CartStkPlcyInfoSaveReq) (bmlmafiamngstk.CartStkPlcyInfoSaveReply, bool, string, string) {
	var (
		reply bmlmafiamngstk.CartStkPlcyInfoSaveReply
	)

	return reply, true, "", ""
}

// CartStkPlcyInfoDel : W-MNG-STK-03-005	카르텔 스테이킹 정책 삭제
// @Summary :
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiamngstk.CartStkPlcyInfoDelReq
// @Return bmlmafiamngstk.CartStkPlcyInfoDelReply, bool, string, string
func CartStkPlcyInfoDel(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngstk.CartStkPlcyInfoDelReq) (bmlmafiamngstk.CartStkPlcyInfoDelReply, bool, string, string) {
	var (
		reply bmlmafiamngstk.CartStkPlcyInfoDelReply
	)

	return reply, true, "", ""
}

// CartStkRwrdPlcyListInq : W-MNG-STK-03-006	카르텔 스테이킹 보상 정책 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiamngstk.CartStkRwrdPlcyListInqReq
// @Return bmlmafiamngstk.CartStkRwrdPlcyListInqReply, bool, string, string
func CartStkRwrdPlcyListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngstk.CartStkRwrdPlcyListInqReq) (bmlmafiamngstk.CartStkRwrdPlcyListInqReply, bool, string, string) {
	var (
		reply bmlmafiamngstk.CartStkRwrdPlcyListInqReply
	)

	return reply, true, "", ""
}

// CartStkRwrdPlcyDtlsInfoInq : W-MNG-STK-03-007	카르텔 스테이킹 보상 정책 상세 정보 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiamngstk.CartStkRwrdPlcyDtlsInfoInqReq
// @Return bmlmafiamngstk.CartStkRwrdPlcyDtlsInfoInqReply, bool, string, string
func CartStkRwrdPlcyDtlsInfoInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngstk.CartStkRwrdPlcyDtlsInfoInqReq) (bmlmafiamngstk.CartStkRwrdPlcyDtlsInfoInqReply, bool, string, string) {
	var (
		reply bmlmafiamngstk.CartStkRwrdPlcyDtlsInfoInqReply
	)

	return reply, true, "", ""
}

// CartStkRwrdPlcyReg : W-MNG-STK-03-008	카르텔 스테이킹 보상 정책 등록
// @Summary :
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiamngstk.CartStkRwrdPlcyRegReq
// @Return bmlmafiamngstk.CartStkRwrdPlcyRegReply, bool, string, string
func CartStkRwrdPlcyReg(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngstk.CartStkRwrdPlcyRegReq) (bmlmafiamngstk.CartStkRwrdPlcyRegReply, bool, string, string) {
	var (
		reply bmlmafiamngstk.CartStkRwrdPlcyRegReply
	)

	return reply, true, "", ""
}

// CartStkRwrdPlcySave : W-MNG-STK-03-009	카르텔 스테이킹 보상 정책 저장
// @Summary :
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiamngstk.CartStkRwrdPlcySaveReq
// @Return bmlmafiamngstk.CartStkRwrdPlcySaveReply, bool, string, string
func CartStkRwrdPlcySave(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngstk.CartStkRwrdPlcySaveReq) (bmlmafiamngstk.CartStkRwrdPlcySaveReply, bool, string, string) {
	var (
		reply bmlmafiamngstk.CartStkRwrdPlcySaveReply
	)

	return reply, true, "", ""
}

// CartStkRwrdPlcyDel : W-MNG-STK-03-010	카르텔 스테이킹 보상 정책 삭제
// @Summary :
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiamngstk.CartStkRwrdPlcyDelReq
// @Return bmlmafiamngstk.CartStkRwrdPlcyDelReply, bool, string, string
func CartStkRwrdPlcyDel(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngstk.CartStkRwrdPlcyDelReq) (bmlmafiamngstk.CartStkRwrdPlcyDelReply, bool, string, string) {
	var (
		reply bmlmafiamngstk.CartStkRwrdPlcyDelReply
	)

	return reply, true, "", ""
}
