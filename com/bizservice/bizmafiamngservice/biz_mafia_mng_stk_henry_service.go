package bizmafiamngservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiamngcommon "bcapi/com/bizconst/mafiamng/mngcommon"
	bcnmafiamngmem "bcapi/com/bizconst/mafiamng/mngmem"
	bcnmafiamngstk "bcapi/com/bizconst/mafiamng/mngstk"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	bmlmafiamngstk "bcapi/com/bizmodels/mafiamng/mngstk"
	dbmlcommon "bcapi/database/dbmodels/common"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	dbmlmafianft "bcapi/database/dbmodels/mafia/nft"
	dbmlmafiastk "bcapi/database/dbmodels/mafia/stk"
	"bcapi/lib/utility"
	"bcapi/lib/utility/page"
	"database/sql"
	"errors"
	"fmt"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"strings"
	"time"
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
							, date_format(sp.regdt, '%Y-%m-%d %H:%i:%S')             Regdt
							, date_format(sp.moddt, '%Y-%m-%d %H:%i:%S')             Moddt
							`).
		// 스테이킹 정책 : 블록체인 구분코드,
		Table(`(select * from stk_plcy
								where if(? = '' or ? is null, 1=1, blkchn_dv_cd = ?)
									and if(? = '' or ? is null, 1=1, coin_tkn_cd = ?)
									and if(? <> 'CM00900001' && ? <> 'CM00900002', 1=1,
											if(? = 'CM00900001',
											date_format(regdt, '%Y-%m-%d %H:%i:%S') >= ? and date_format(regdt, '%Y-%m-%d %H:%i:%S') <= ?,
											date_format(moddt, '%Y-%m-%d %H:%i:%S') >= ? and date_format(moddt, '%Y-%m-%d %H:%i:%S') <= ?))) sp`,
			pRequest.BlkchnDvCd, pRequest.BlkchnDvCd, pRequest.BlkchnDvCd,
			pRequest.CoinTknCd, pRequest.CoinTknCd, pRequest.CoinTknCd,
			pRequest.TrmSrchDvCd, pRequest.TrmSrchDvCd,
			pRequest.TrmSrchDvCd,
			pRequest.SrchStrdt, pRequest.SrchStrdt,
			pRequest.SrchEnddt, pRequest.SrchEnddt).
		Joins(`left join (select * from smctrt_info where smctrt_st_cd = ?) smi
								on smi.blkchn_dv_cd = sp.blkchn_dv_cd
									and smi.smctrt_reg_id = sp.smctrt_reg_id`, bcnmafiamngstk.SmctrtStReg).
		Joins(`inner join com_cd_info ccidc on ccidc.com_cd = sp.blkchn_dv_cd`).
		Joins(`inner join com_cd_info ccitc on ccitc.com_cd = sp.coin_tkn_cd`)

	subRnQry = db.Select(`row_number() over (partition by BlkchnDvCd, CoinTknCd, SmctrtCd order by SmctrtCd) rn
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
		enc = enc.NewTxSuccess(pAdmnInfo, "StkPlcyListInq --> Find(&reply.StkPlcyList)", bcnmafiamngcommon.ME001900001, "", bcnmafiamngcommon.ME001900001Msg, err)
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
							, date_format(sp.regdt, '%Y-%m-%d %H:%i:%S')             Regdt
							, date_format(sp.moddt, '%Y-%m-%d %H:%i:%S')             Moddt
							`).
		// 스테이킹 정책 : 블록체인 구분코드,
		Table(`(select * from stk_plcy
								where if(? = '' or ? is null, 1=1, blkchn_dv_cd = ?)
									and if(? = '' or ? is null, 1=1, coin_tkn_cd = ?)) sp`,
			pRequest.BlkchnDvCd, pRequest.BlkchnDvCd, pRequest.BlkchnDvCd,
			pRequest.CoinTknCd, pRequest.CoinTknCd, pRequest.CoinTknCd).
		Joins(`left join (select * from smctrt_info where smctrt_st_cd = ? and smctrt_cd = ?) smi
							on smi.blkchn_dv_cd = sp.blkchn_dv_cd
								and smi.smctrt_reg_id = sp.smctrt_reg_id`,
			bcnmafiamngstk.SmctrtStReg, pRequest.SmctrtCd).
		Joins(`inner join com_cd_info ccidc on ccidc.com_cd = sp.blkchn_dv_cd`).
		Joins(`inner join com_cd_info ccitc on ccitc.com_cd = sp.coin_tkn_cd`)

	subRnQry = db.Select(`row_number() over (partition by BlkchnDvCd, CoinTknCd, SmctrtCd order by SmctrtCd) rn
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
		enc = enc.NewTxSuccess(pAdmnInfo, "StkPlcyDtlsInfoInq --> Find(&reply)", bcnmafiamngcommon.ME001900002, "", bcnmafiamngcommon.ME001900002Msg, err)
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

		stkPlcy    dbmlmafianft.StkPlcy
		smctrtInfo dbmlmafianft.SmctrtInfo

		crdValid *gorm.DB

		enc *utility.ErrNCode
		err error

		srvrTime time.Time

		maxRwrdCoinQnt, curRwrdCoinQnt decimal.Decimal
	)

	maxRwrdCoinQnt, err = decimal.NewFromString(pRequest.MaxRwrdCoinQnt)
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkPlcyReg --> NewFromString(pRequest.MaxRwrdCoinQnt)", bcnmafiamngcommon.ME001900003, "", bcnmafiamngcommon.ME001900003Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	curRwrdCoinQnt, err = decimal.NewFromString(pRequest.CurRwrdCoinQnt)
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkPlcyReg --> NewFromString(pRequest.CurRwrdCoinQnt)", bcnmafiamngcommon.ME001900004, "", bcnmafiamngcommon.ME001900004Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	smctrtInfo.BlkchnDvCd = pRequest.BlkchnDvCd
	smctrtInfo.SmctrtCd = pRequest.SmctrtCd
	crdValid = db.Find(&smctrtInfo, &smctrtInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkPlcyReg --> Find(&smctrtInfo)", bcnmafiamngcommon.ME001900005, "", bcnmafiamngcommon.ME001900005Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkPlcyReg --> Find(&smctrtInfo)", bcnmafiamngcommon.ME001900006, "", bcnmafiamngcommon.ME001900006Msg, errors.New("스마트컨테륵트 조회 0"))
		return reply, false, enc.Code(), enc.Msg()
	}
	if len(smctrtInfo.SmctrtRegId) < 0 {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkPlcyReg --> Find(&smctrtInfo)", bcnmafiamngcommon.ME001900006, "", bcnmafiamngcommon.ME001900006Msg, errors.New("스마트컨테륵트 등록 아이디 가져오기 실패"))
		return reply, false, enc.Code(), enc.Msg()
	}
	// 스마트컨트랙트가 등록상태가 아니면, 그 상태를 안내
	if strings.Compare(smctrtInfo.SmctrtStCd, bcnmafiamngstk.SmctrtStReg) != 0 {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkPlcyReg --> Find(&smctrtInfo)", bcnmafiamngcommon.ME001900007, "", bcnmafiamngcommon.ME001900007Msg, errors.New("smctrtInfo.SmctrtStCd : "+smctrtInfo.SmctrtStCd))
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	srvrTime, _ = utility.GetSrvrTime(db)

	stkPlcy.BlkchnDvCd = pRequest.BlkchnDvCd
	stkPlcy.CoinTknCd = pRequest.CoinTknCd
	stkPlcy.SmctrtRegId = smctrtInfo.SmctrtRegId
	stkPlcy.RwrdLimtYn = pRequest.RwrdLimtYn
	stkPlcy.MaxRwrdCoinQnt = maxRwrdCoinQnt
	stkPlcy.CurRwrdCoinQnt = curRwrdCoinQnt
	stkPlcy.Regdt = srvrTime
	stkPlcy.Regr = pAdmnInfo.AdmnRegId

	crdValid = db.Create(&stkPlcy)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkPlcyReg --> Create(&stkPlcy)", bcnmafiamngcommon.ME001900008, "", bcnmafiamngcommon.ME001900008Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkPlcyReg --> Create(&stkPlcy)", bcnmafiamngcommon.ME001900009, "", bcnmafiamngcommon.ME001900009Msg, errors.New("등록 수 0"))
		return reply, false, enc.Code(), enc.Msg()
	}

	return reply, true, "", ""
}

// StkPlcyInfoSave : W-MNG-STK-02-004	스테이킹 정책 정보 저장
// @Summary :
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiamngstk.StkPlcyInfoSaveReq
// @Return bmlmafiamngstk.StkPlcyInfoSaveReply, bool, string, string
func StkPlcyInfoSave(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngstk.StkPlcyInfoSaveReq) (bmlmafiamngstk.StkPlcyInfoSaveReply, bool, string, string) {
	var (
		reply              bmlmafiamngstk.StkPlcyInfoSaveReply
		stkPlcyNSmctrtInfo bmlmafiamngstk.StkPlcyNSmctrtInfo4StkPlcyInfoSaveReq

		stkPlcy dbmlmafianft.StkPlcy

		crdValid, subQry, subRnQry *gorm.DB

		enc *utility.ErrNCode
		err error

		srvrTime time.Time

		maxRwrdCoinQnt, curRwrdCoinQnt decimal.Decimal
	)

	maxRwrdCoinQnt, err = decimal.NewFromString(pRequest.MaxRwrdCoinQnt)
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkPlcyInfoSave --> Find(&reply.CartOpenReqInfo)", bcnmafiamngcommon.ME001900003, "", bcnmafiamngcommon.ME001900003Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	curRwrdCoinQnt, err = decimal.NewFromString(pRequest.CurRwrdCoinQnt)
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkPlcyInfoSave --> Find(&reply.CartOpenReqInfo)", bcnmafiamngcommon.ME001900004, "", bcnmafiamngcommon.ME001900004Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	subQry = db.Select(`sp.blkchn_dv_cd      BlkchnDvCd
							, sp.coin_tkn_cd        CoinTknCd
							, sp.rwrd_limt_yn       RwrdLimtYn
							, sp.max_rwrd_coin_qnt  MaxRwrdCoinQnt
							, sp.cur_rwrd_coin_qnt  CurRwrdCoinQnt
							, sp.regdt       		Regdt
							, sp.regr       		Regr
							, sp.moddt       		Moddt
							, sp.modifr       		Modifr
							, smi.smctrt_reg_id     SmctrtRegId
							, smi.smctrt_cd        	SmctrtCd
							, smi.smctrt_nm        	SmctrtNm
							, smi.smctrt_st_cd      SmctrtStCd
							, smi.trsn_id        	TrsnId
							, smi.smctrt_addr       SmctrtAddr
							`).
		// 스테이킹 정책 : 블록체인 구분코드,
		Table(`(select * from stk_plcy where blkchn_dv_cd = ? and coin_tkn_cd = ?) sp`,
			pRequest.BlkchnDvCd, pRequest.CoinTknCd).
		Joins(`inner join (select * from smctrt_info where smctrt_cd = ?) smi
								on smi.blkchn_dv_cd = sp.blkchn_dv_cd
									and smi.smctrt_reg_id = sp.smctrt_reg_id`,
			pRequest.SmctrtCd)

	subRnQry = db.Select(`row_number() over (partition by BlkchnDvCd, CoinTknCd, SmctrtCd order by SmctrtCd) rn
							, a.BlkchnDvCd
							, a.CoinTknCd
							, a.RwrdLimtYn
							, a.MaxRwrdCoinQnt
							, a.CurRwrdCoinQnt
							, a.Regdt
							, a.Regr
							, a.Moddt
							, a.Modifr
							, a.SmctrtRegId
							, a.SmctrtCd
							, a.SmctrtNm
							, a.SmctrtStCd
							, a.TrsnId
							, a.SmctrtAddr
							`).Table(`(?) a`, subQry)

	crdValid = db.Table(`(?) b`, subRnQry).Where(`b.rn = 1`)
	crdValid = crdValid.Find(&stkPlcyNSmctrtInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkPlcyInfoSave --> Find(&stkPlcyNSmctrtInfo)", bcnmafiamngcommon.ME001900005, "", bcnmafiamngcommon.ME001900005Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkPlcyInfoSave --> Find(&stkPlcyNSmctrtInfo)", bcnmafiamngcommon.ME001900006, "", bcnmafiamngcommon.ME001900006Msg, errors.New("조회 수 0"))
		return reply, false, enc.Code(), enc.Msg()
	}
	// 스마트컨트랙트가 등록상태가 아니면, 그 상태를 안내
	if strings.Compare(stkPlcyNSmctrtInfo.SmctrtStCd, bcnmafiamngstk.SmctrtStReg) != 0 {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkPlcyInfoSave --> Find(&stkPlcyNSmctrtInfo)", bcnmafiamngcommon.ME001900007, "", bcnmafiamngcommon.ME001900007Msg, errors.New("smctrtInfo.SmctrtStCd : "+stkPlcyNSmctrtInfo.SmctrtStCd))
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	srvrTime, _ = utility.GetSrvrTime(db)

	stkPlcy.BlkchnDvCd = stkPlcyNSmctrtInfo.BlkchnDvCd
	stkPlcy.CoinTknCd = stkPlcyNSmctrtInfo.CoinTknCd
	stkPlcy.SmctrtRegId = stkPlcyNSmctrtInfo.SmctrtRegId
	stkPlcy.RwrdLimtYn = stkPlcyNSmctrtInfo.RwrdLimtYn
	stkPlcy.MaxRwrdCoinQnt = maxRwrdCoinQnt
	stkPlcy.CurRwrdCoinQnt = curRwrdCoinQnt
	stkPlcy.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	stkPlcy.Modifr = sql.NullString{String: pAdmnInfo.AdmnRegId, Valid: true}

	crdValid = db.Updates(&stkPlcy)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkPlcyInfoSave --> Find(&reply.CartOpenReqInfo)", bcnmafiamngcommon.ME001900010, "", bcnmafiamngcommon.ME001900010Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkPlcyInfoSave --> Find(&reply.CartOpenReqInfo)", bcnmafiamngcommon.ME001900011, "", bcnmafiamngcommon.ME001900011Msg, errors.New("업데이트 수 0"))
		return reply, false, enc.Code(), enc.Msg()
	}

	return reply, true, "", ""
}

// StkPlcyInfoDel : W-MNG-STK-02-005	스테이킹 정책 삭제
// @Summary :
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiamngstk.StkPlcyInfoDelReq
// @Return bmlmafiamngstk.StkPlcyInfoDelReply, bool, string, string
func StkPlcyInfoDel(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngstk.StkPlcyInfoDelReq) (bmlmafiamngstk.StkPlcyInfoDelReply, bool, string, string) {
	var (
		reply              bmlmafiamngstk.StkPlcyInfoDelReply
		stkPlcyNSmctrtInfo bmlmafiamngstk.StkPlcyNSmctrtInfo4StkPlcyInfoSaveReq

		stkPlcy dbmlmafianft.StkPlcy

		crdValid, subQry, subRnQry *gorm.DB

		enc *utility.ErrNCode
		err error
	)

	subQry = db.Select(`sp.blkchn_dv_cd      BlkchnDvCd
							, sp.coin_tkn_cd        CoinTknCd
							, sp.rwrd_limt_yn       RwrdLimtYn
							, sp.max_rwrd_coin_qnt  MaxRwrdCoinQnt
							, sp.cur_rwrd_coin_qnt  CurRwrdCoinQnt
							, sp.regdt       		Regdt
							, sp.regr       		Regr
							, sp.moddt       		Moddt
							, sp.modifr       		Modifr
							, smi.smctrt_reg_id     SmctrtRegId
							, smi.smctrt_cd        	SmctrtCd
							, smi.smctrt_nm        	SmctrtNm
							, smi.smctrt_st_cd      SmctrtStCd
							, smi.trsn_id        	TrsnId
							, smi.smctrt_addr       SmctrtAddr
							`).
		// 스테이킹 정책 : 블록체인 구분코드,
		Table(`(select * from stk_plcy where blkchn_dv_cd = ? and coin_tkn_cd = ?) sp`,
			pRequest.BlkchnDvCd, pRequest.CoinTknCd).
		Joins(`inner join (select * from smctrt_info where smctrt_cd = ?) smi
							on smi.blkchn_dv_cd = sp.blkchn_dv_cd
								and smi.smctrt_reg_id = sp.smctrt_reg_id`,
			pRequest.SmctrtCd)

	subRnQry = db.Select(`row_number() over (partition by SmctrtCd, MaxRwrdCoinQnt, CurRwrdCoinQnt order by SmctrtCd) rn
							, a.BlkchnDvCd
							, a.CoinTknCd
							, a.RwrdLimtYn
							, a.MaxRwrdCoinQnt
							, a.CurRwrdCoinQnt
							, a.Regdt
							, a.Regr
							, a.Moddt
							, a.Modifr
							, a.SmctrtRegId
							, a.SmctrtCd
							, a.SmctrtNm
							, a.SmctrtStCd
							, a.TrsnId
							, a.SmctrtAddr
							`).Table(`(?) a`, subQry)

	crdValid = db.Table(`(?) b`, subRnQry).Where(`b.rn = 1`)
	crdValid = crdValid.Find(&stkPlcyNSmctrtInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkPlcyInfoDel --> Find(&stkPlcyNSmctrtInfo)", bcnmafiamngcommon.ME001900005, "", bcnmafiamngcommon.ME001900005Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkPlcyInfoDel --> Find(&stkPlcyNSmctrtInfo)", bcnmafiamngcommon.ME001900006, "", bcnmafiamngcommon.ME001900006Msg, errors.New("조회 수 0"))
		return reply, false, enc.Code(), enc.Msg()
	}
	// 스마트컨트랙트가 등록상태가 아니면, 그 상태를 안내
	if strings.Compare(stkPlcyNSmctrtInfo.SmctrtStCd, bcnmafiamngstk.SmctrtStReg) != 0 {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkPlcyInfoDel --> Find(&stkPlcyNSmctrtInfo)", bcnmafiamngcommon.ME001900007, "", bcnmafiamngcommon.ME001900007Msg, errors.New("smctrtInfo.SmctrtStCd : "+stkPlcyNSmctrtInfo.SmctrtStCd))
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	stkPlcy.BlkchnDvCd = stkPlcyNSmctrtInfo.BlkchnDvCd
	stkPlcy.CoinTknCd = stkPlcyNSmctrtInfo.CoinTknCd
	stkPlcy.SmctrtRegId = stkPlcyNSmctrtInfo.SmctrtRegId
	stkPlcy.RwrdLimtYn = stkPlcyNSmctrtInfo.RwrdLimtYn

	crdValid = db.Delete(&stkPlcy)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkPlcyInfoDel --> Delete(&stkPlcy)", bcnmafiamngcommon.ME001900012, "", bcnmafiamngcommon.ME001900012Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkPlcyInfoDel --> Delete(&stkPlcy)", bcnmafiamngcommon.ME001900013, "", bcnmafiamngcommon.ME001900013Msg, errors.New("삭제 수 0"))
		return reply, false, enc.Code(), enc.Msg()
	}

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
							, smi.smctrt_cd    	 SmctrtCd
							, srp.nft_crd_grd_cd NftCrdGrdCd
							, ccincg.com_cd_nm   NftCrdGrdNm
							, date_format(srp.hall_strdt, '%Y-%m-%d %H:%i:%S')     HallStrdt
							, date_format(srp.hall_enddt, '%Y-%m-%d %H:%i:%S')     HallEnddt
							, srp.rwrd_coin_qnt  RwrdCoinQnt
							, date_format(srp.regdt, '%Y-%m-%d %H:%i:%S')             Regdt
							, date_format(srp.moddt, '%Y-%m-%d %H:%i:%S')             Moddt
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
					and if(? = '' or ? is null, 1=1, smctrt_cd = ?)) smi
								on smi.blkchn_dv_cd = sp.blkchn_dv_cd
									and smi.smctrt_reg_id = sp.smctrt_reg_id`,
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
							, a.SmctrtCd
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
		enc = enc.NewTxSuccess(pAdmnInfo, "StkRwrdPlcyListInq --> Find(&reply.StkRwrdPlcyList)", bcnmafiamngcommon.ME001900014, "", bcnmafiamngcommon.ME001900014Msg, err)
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
							, date_format(srp.hall_strdt, '%Y-%m-%d %H:%i:%S')     HallStrdt
							, date_format(srp.hall_enddt, '%Y-%m-%d %H:%i:%S')     HallEnddt
							, srp.rwrd_coin_qnt  RwrdCoinQnt
							, date_format(srp.regdt, '%Y-%m-%d %H:%i:%S')             Regdt
							, date_format(srp.moddt, '%Y-%m-%d %H:%i:%S')             Moddt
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
					and if(? = '' or ? is null, 1=1, smctrt_cd = ?)) smi
							on smi.blkchn_dv_cd = sp.blkchn_dv_cd
								and smi.smctrt_reg_id = sp.smctrt_reg_id`,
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
		enc = enc.NewTxSuccess(pAdmnInfo, "CartDtlsInfoInq --> Find(&reply.CartOpenReqInfo)", bcnmafiamngcommon.ME001900015, "", bcnmafiamngcommon.ME001900015Msg, err)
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

		stkPlcy     dbmlmafianft.StkPlcy
		stkRwrdPlcy dbmlmafianft.StkRwrdPlcy
		comCdInfo   dbmlcommon.ComCdInfo

		crdValid *gorm.DB

		enc *utility.ErrNCode
		err error

		srvrTime, strDt, endDt time.Time

		rwrdCoinQnt decimal.Decimal
	)

	rwrdCoinQnt, err = decimal.NewFromString(pRequest.RwrdCoinQnt)
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkRwrdPlcyReg --> NewFromString(pRequest.RwrdCoinQnt)", bcnmafiamngcommon.ME001900016, "", bcnmafiamngcommon.ME001900016Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	strDt, err = time.Parse(bcncommon.TimeFormatHHMMSEC, pRequest.HallStrdt)
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkRwrdPlcyReg --> Parse(bcncommon.TimeFormatHHMMSECNOH, pRequest.HallStrdt)", bcnmafiamngcommon.ME001900023, "", bcnmafiamngcommon.ME001900023Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	endDt, err = time.Parse(bcncommon.TimeFormatHHMMSEC, pRequest.HallEnddt)
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkRwrdPlcyReg --> Parse(bcncommon.TimeFormatHHMMSECNOH, pRequest.HallEnddt)", bcnmafiamngcommon.ME001900023, "", bcnmafiamngcommon.ME001900023Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 스태이킹 정책 조회 - 스태이킹 보상은 스태이킹 정책이 선행되어야 등록 가능함.
	stkPlcy.BlkchnDvCd = pRequest.BlkchnDvCd
	stkPlcy.CoinTknCd = pRequest.CoinTknCd
	crdValid = db.Find(&stkPlcy, &stkPlcy)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkRwrdPlcyReg --> Find(&stkPlcy, &stkPlcy)", bcnmafiamngcommon.ME001900017, "", bcnmafiamngcommon.ME001900017Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkRwrdPlcyReg --> Find(&stkPlcy, &stkPlcy)", bcnmafiamngcommon.ME001900018, "", bcnmafiamngcommon.ME001900018Msg, errors.New("조회 수 0"))
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// NFT카드등급코드 조회
	comCdInfo.ComCd = pRequest.NftCrdGrdCd
	crdValid = db.Find(&comCdInfo, &comCdInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkRwrdPlcyReg --> Find(&comCdInfo, &comCdInfo)", bcnmafiamngcommon.ME001900019, "", bcnmafiamngcommon.ME001900019Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkRwrdPlcyReg --> Find(&comCdInfo, &comCdInfo)", bcnmafiamngcommon.ME001900020, "", bcnmafiamngcommon.ME001900020Msg, errors.New("조회 수 0"))
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	srvrTime, _ = utility.GetSrvrTime(db)

	stkRwrdPlcy.BlkchnDvCd = pRequest.BlkchnDvCd
	stkRwrdPlcy.CoinTknCd = pRequest.CoinTknCd
	stkRwrdPlcy.NftCrdGrdCd = pRequest.NftCrdGrdCd
	// 스태이킹보상정책 마지막등록순번 조회
	crdValid = db.Find(&stkRwrdPlcy, &stkRwrdPlcy)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkRwrdPlcyReg --> Find(&stkRwrdPlcy, &stkRwrdPlcy)", bcnmafiamngcommon.ME001900021, "", bcnmafiamngcommon.ME001900021Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		// 순번 초기값
		stkRwrdPlcy.RegSeq = 1
	} else {
		// 순번 증가
		stkRwrdPlcy.RegSeq = stkRwrdPlcy.RegSeq + 1
	}
	crdValid = nil

	stkRwrdPlcy.HallStrdt = strDt
	stkRwrdPlcy.HallEnddt = endDt
	stkRwrdPlcy.RwrdCoinQnt = rwrdCoinQnt
	stkRwrdPlcy.Regdt = srvrTime
	stkRwrdPlcy.Regr = pAdmnInfo.AdmnRegId
	stkRwrdPlcy.Moddt = sql.NullTime{}
	stkRwrdPlcy.Modifr = sql.NullString{}

	crdValid = db.Create(&stkRwrdPlcy)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkRwrdPlcyReg --> Create(&stkRwrdPlcy)", bcnmafiamngcommon.ME001900024, "", bcnmafiamngcommon.ME001900024Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkRwrdPlcyReg --> Create(&stkRwrdPlcy)", bcnmafiamngcommon.ME001900025, "", bcnmafiamngcommon.ME001900025Msg, errors.New("업데이트 수 0"))
		return reply, false, enc.Code(), enc.Msg()
	}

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

		stkPlcy     dbmlmafianft.StkPlcy
		stkRwrdPlcy dbmlmafianft.StkRwrdPlcy
		comCdInfo   dbmlcommon.ComCdInfo

		crdValid *gorm.DB

		enc *utility.ErrNCode
		err error

		srvrTime, strDt, endDt time.Time

		rwrdCoinQnt decimal.Decimal
	)

	rwrdCoinQnt, err = decimal.NewFromString(pRequest.RwrdCoinQnt)
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkRwrdPlcyReg --> NewFromString(pRequest.RwrdCoinQnt)", bcnmafiamngcommon.ME001900016, "", bcnmafiamngcommon.ME001900016Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	strDt, err = time.Parse(bcncommon.TimeFormatHHMMSEC, pRequest.HallStrdt)
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkRwrdPlcyReg --> Parse(bcncommon.TimeFormatHHMMSECNOH, pRequest.HallStrdt)", bcnmafiamngcommon.ME001900023, "", bcnmafiamngcommon.ME001900023Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	endDt, err = time.Parse(bcncommon.TimeFormatHHMMSEC, pRequest.HallEnddt)
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkRwrdPlcyReg --> Parse(bcncommon.TimeFormatHHMMSECNOH, pRequest.HallEnddt)", bcnmafiamngcommon.ME001900023, "", bcnmafiamngcommon.ME001900023Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 스태이킹 정책 조회 - 스태이킹 보상은 스태이킹 정책이 선행되어야 등록 가능함.
	stkPlcy.BlkchnDvCd = pRequest.BlkchnDvCd
	stkPlcy.CoinTknCd = pRequest.CoinTknCd
	crdValid = db.Find(&stkPlcy, &stkPlcy)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkRwrdPlcyReg --> Find(&stkPlcy, &stkPlcy)", bcnmafiamngcommon.ME001900017, "", bcnmafiamngcommon.ME001900017Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkRwrdPlcyReg --> Find(&stkPlcy, &stkPlcy)", bcnmafiamngcommon.ME001900018, "", bcnmafiamngcommon.ME001900018Msg, errors.New("조회 수 0"))
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// NFT카드등급코드 조회
	comCdInfo.ComCd = pRequest.NftCrdGrdCd
	crdValid = db.Find(&comCdInfo, &comCdInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkRwrdPlcyReg --> Find(&comCdInfo, &comCdInfo)", bcnmafiamngcommon.ME001900019, "", bcnmafiamngcommon.ME001900019Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkRwrdPlcyReg --> Find(&comCdInfo, &comCdInfo)", bcnmafiamngcommon.ME001900020, "", bcnmafiamngcommon.ME001900020Msg, errors.New("조회 수 0"))
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	srvrTime, _ = utility.GetSrvrTime(db)

	stkRwrdPlcy.BlkchnDvCd = pRequest.BlkchnDvCd
	stkRwrdPlcy.CoinTknCd = pRequest.CoinTknCd
	stkRwrdPlcy.NftCrdGrdCd = pRequest.NftCrdGrdCd
	// 스태이킹보상정책 마지막등록순번 조회
	crdValid = db.Find(&stkRwrdPlcy, &stkRwrdPlcy)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkRwrdPlcyReg --> Find(&stkRwrdPlcy, &stkRwrdPlcy)", bcnmafiamngcommon.ME001900021, "", bcnmafiamngcommon.ME001900021Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkRwrdPlcyReg --> Find(&stkRwrdPlcy, &stkRwrdPlcy)", bcnmafiamngcommon.ME001900022, "", bcnmafiamngcommon.ME001900022Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	stkRwrdPlcy.HallStrdt = strDt
	stkRwrdPlcy.HallEnddt = endDt
	stkRwrdPlcy.RwrdCoinQnt = rwrdCoinQnt
	stkRwrdPlcy.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	stkRwrdPlcy.Modifr = sql.NullString{String: pAdmnInfo.AdmnRegId, Valid: true}

	crdValid = db.Updates(&stkRwrdPlcy)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkRwrdPlcyReg --> Updates(&stkRwrdPlcy)", bcnmafiamngcommon.ME001900024, "", bcnmafiamngcommon.ME001900024Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkRwrdPlcyReg --> Updates(&stkRwrdPlcy)", bcnmafiamngcommon.ME001900025, "", bcnmafiamngcommon.ME001900025Msg, errors.New("업데이트 수 0"))
		return reply, false, enc.Code(), enc.Msg()
	}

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

		stkRwrdPlcy dbmlmafianft.StkRwrdPlcy

		crdValid *gorm.DB

		enc *utility.ErrNCode
		err error
	)

	stkRwrdPlcy.BlkchnDvCd = pRequest.BlkchnDvCd
	stkRwrdPlcy.CoinTknCd = pRequest.CoinTknCd
	stkRwrdPlcy.NftCrdGrdCd = pRequest.NftCrdGrdCd
	// 스태이킹보상정책 마지막등록순번 조회
	crdValid = db.Find(&stkRwrdPlcy, &stkRwrdPlcy)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkRwrdPlcyReg --> Find(&stkRwrdPlcy, &stkRwrdPlcy)", bcnmafiamngcommon.ME001900021, "", bcnmafiamngcommon.ME001900021Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkRwrdPlcyReg --> Find(&stkRwrdPlcy, &stkRwrdPlcy)", bcnmafiamngcommon.ME001900022, "", bcnmafiamngcommon.ME001900022Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	crdValid = db.Delete(&stkRwrdPlcy)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkRwrdPlcyReg --> Delete(&stkRwrdPlcy)", bcnmafiamngcommon.ME001900026, "", bcnmafiamngcommon.ME001900026Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkRwrdPlcyReg --> Delete(&stkRwrdPlcy)", bcnmafiamngcommon.ME001900027, "", bcnmafiamngcommon.ME001900027Msg, errors.New("삭제 수 0"))
		return reply, false, enc.Code(), enc.Msg()
	}

	return reply, true, "", ""
}

// SmctrtListInq : W-MNG-STK-02-011	스마트컨트랙트 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiamngstk.SmctrtCdListInqReq
// @Return bmlmafiamngstk.SmctrtCdListInqReply, bool, string, string
func SmctrtListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngstk.SmctrtListInqReq) (bmlmafiamngstk.SmctrtListInqReply, bool, string, string) {
	var (
		reply bmlmafiamngstk.SmctrtListInqReply

		smctrtInfo dbmlmafianft.SmctrtInfo

		crdValid *gorm.DB

		enc *utility.ErrNCode
		err error
	)

	smctrtInfo.SmctrtStCd = pRequest.SmctrtStCd
	smctrtInfo.BlkchnDvCd = pRequest.BlkchnDvCd
	crdValid = db.Select(`smctrt_info.smctrt_cd   SmctrtCd
							, smctrt_info.smctrt_addr SmctrtAddr
							, smctrt_info.smctrt_nm   SmctrtNm
							, smctrt_info.smctrt_st_cd
							`).
		Model(&smctrtInfo)
	crdValid = crdValid.Find(&reply.SmctrtList)
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "SmctrtCdListInq --> Find(&reply.SmctrtList)", bcnmafiamngcommon.ME001900001, "", bcnmafiamngcommon.ME001900001Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	if len(reply.SmctrtList) < 1 || reply.SmctrtList == nil {
		reply.SmctrtList = make([]bmlmafiamngstk.SmctrtList4SmctrtListInqReq, 0)
	}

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

		crdValid, subQry, subRnQry *gorm.DB
		sp                         *page.SimplyPageInfo

		enc *utility.ErrNCode
		err error
	)

	subQry = db.Select(`c.cart_nm             CartNm
							, csp.blkchn_dv_cd     BlkchnDvCd
							, ccidc.com_cd_nm       BlkchnNm
							, csp.coin_tkn_cd       CoinTknCd
							, ccitc.com_cd_nm       CoinTknNm
							, csi.cart_smctrt_cd    SmctrtCd
							, csi.smctrt_nm         SmctrtNm
							, csp.rwrd_limt_yn      RwrdLimtYn
							, csp.max_rwrd_coin_qnt MaxRwrdCoinQnt
							, csp.cur_rwrd_coin_qnt CurRwrdCoinQnt
							, date_format(csp.regdt, '%Y-%m-%d %H:%i:%S')             Regdt
							, date_format(csp.moddt, '%Y-%m-%d %H:%i:%S')             Moddt
							`).
		Table(`(select * from cart where cart_no = ?) c`, pRequest.CartNo).
		// 스테이킹 정책 : 블록체인 구분코드,
		Joins(`inner join (select * from cart_stk_plcy
								where if(? = '' or ? is null, 1=1, blkchn_dv_cd = ?)
									and if(? = '' or ? is null, 1=1, coin_tkn_cd = ?)) csp on csp.cart_reg_id = c.cart_reg_id`,
			pRequest.BlkchnDvCd, pRequest.BlkchnDvCd, pRequest.BlkchnDvCd,
			pRequest.CoinTknCd, pRequest.CoinTknCd, pRequest.CoinTknCd).
		Joins(`inner join (select * from cart_smctrt_info where smctrt_st_cd = ?) csi
								on csi.cart_reg_id = c.cart_reg_id
                                    and csi.blkchn_dv_cd = csp.blkchn_dv_cd
									and csi.smctrt_reg_id = csp.smctrt_reg_id`,
			bcnmafiamngstk.SmctrtStReg).
		Joins(`inner join com_cd_info ccidc on ccidc.com_cd = csp.blkchn_dv_cd`).
		Joins(`inner join com_cd_info ccitc on ccitc.com_cd = csp.coin_tkn_cd`)

	subRnQry = db.Select(`row_number() over (partition by SmctrtCd, MaxRwrdCoinQnt, CurRwrdCoinQnt order by SmctrtCd) rn
							, a.CartNm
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

	err, sp = page.NewSimplyPageBySize(pRequest.PageNo, pRequest.Pagerecnum).SimplyMustNewPagination(crdValid, &reply.CartStkPlcyList)
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartListInq --> Find(&cartList)", bcnmafiamngcommon.ME001900001, "", bcnmafiamngcommon.ME001900001Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.PageInfo = sp

	if len(reply.CartStkPlcyList) < 1 || reply.CartStkPlcyList == nil {
		reply.CartStkPlcyList = make([]bmlmafiamngstk.StkPlcyListForCartStkPlcyListInqReq, 0)
	}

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

		crdValid, subQry, subRnQry *gorm.DB

		enc *utility.ErrNCode
		err error
	)

	subQry = db.Select(`c.cart_nm             CartNm
							, csp.blkchn_dv_cd     BlkchnDvCd
							, ccidc.com_cd_nm       BlkchnNm
							, csp.coin_tkn_cd       CoinTknCd
							, ccitc.com_cd_nm       CoinTknNm
							, csi.cart_smctrt_cd    SmctrtCd
							, csi.smctrt_nm         SmctrtNm
							, csp.rwrd_limt_yn      RwrdLimtYn
							, csp.max_rwrd_coin_qnt MaxRwrdCoinQnt
							, csp.cur_rwrd_coin_qnt CurRwrdCoinQnt
							, date_format(csp.regdt, '%Y-%m-%d %H:%i:%S')             Regdt
							, date_format(csp.moddt, '%Y-%m-%d %H:%i:%S')             Moddt
							`).
		Table(`(select * from cart where cart_no = ?) c`, pRequest.CartNo).
		// 스테이킹 정책 : 블록체인 구분코드,
		Joins(`inner join (select * from cart_stk_plcy
								where if(? = '' or ? is null, 1=1, blkchn_dv_cd = ?)
									and if(? = '' or ? is null, 1=1, coin_tkn_cd = ?)) csp on csp.cart_reg_id = c.cart_reg_id`,
			pRequest.BlkchnDvCd, pRequest.BlkchnDvCd, pRequest.BlkchnDvCd,
			pRequest.CoinTknCd, pRequest.CoinTknCd, pRequest.CoinTknCd).
		Joins(`inner join (select * from cart_smctrt_info where smctrt_st_cd = ? and cart_smctrt_cd = ?) csi
								on csi.cart_reg_id = c.cart_reg_id
                                    and csi.blkchn_dv_cd = csp.blkchn_dv_cd
									and csi.smctrt_reg_id = csp.smctrt_reg_id`,
			bcnmafiamngstk.SmctrtStReg, pRequest.SmctrtCd).
		Joins(`inner join com_cd_info ccidc on ccidc.com_cd = csp.blkchn_dv_cd`).
		Joins(`inner join com_cd_info ccitc on ccitc.com_cd = csp.coin_tkn_cd`)

	subRnQry = db.Select(`row_number() over (partition by SmctrtCd, MaxRwrdCoinQnt, CurRwrdCoinQnt order by SmctrtCd) rn
							, a.CartNm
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
	crdValid = crdValid.Find(&reply)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartDtlsInfoInq --> Find(&reply.CartOpenReqInfo)", bcnmafiamngcommon.ME001900003, "", bcnmafiamngcommon.ME001900003Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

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

		cartStkPlcy    dbmlmafiastk.CartStkPlcy
		cartSmctrtInfo dbmlmafiacart.CartSmctrtInfo
		cart           dbmlmafiacart.Cart

		crdValid *gorm.DB

		enc *utility.ErrNCode
		err error

		srvrTime time.Time

		maxRwrdCoinQnt, curRwrdCoinQnt decimal.Decimal
	)

	maxRwrdCoinQnt, err = decimal.NewFromString(pRequest.MaxRwrdCoinQnt)
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartStkPlcyReg --> NewFromString(pRequest.MaxRwrdCoinQnt)", bcnmafiamngcommon.ME001900003, "", bcnmafiamngcommon.ME001900003Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	curRwrdCoinQnt, err = decimal.NewFromString(pRequest.CurRwrdCoinQnt)
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartStkPlcyReg --> NewFromString(pRequest.CurRwrdCoinQnt)", bcnmafiamngcommon.ME001900004, "", bcnmafiamngcommon.ME001900004Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 카르텔 조회
	cart.CartNo = pRequest.CartNo
	crdValid = db.Find(&cart, &cart)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkPlcyReg --> Find(&cart, &cart)", bcnmafiamngcommon.ME001900028, "", bcnmafiamngcommon.ME001900028Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkPlcyReg --> Find(&cart, &cart)", bcnmafiamngcommon.ME001900029, "", bcnmafiamngcommon.ME001900029Msg, errors.New("조회 0"))
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	cartSmctrtInfo.CartRegId = cart.CartRegId
	cartSmctrtInfo.BlkchnDvCd = pRequest.BlkchnDvCd
	cartSmctrtInfo.CartSmctrtCd = pRequest.SmctrtCd
	crdValid = db.Find(&cartSmctrtInfo, &cartSmctrtInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkPlcyReg --> Find(&smctrtInfo)", bcnmafiamngcommon.ME001900005, "", bcnmafiamngcommon.ME001900005Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkPlcyReg --> Find(&smctrtInfo)", bcnmafiamngcommon.ME001900006, "", bcnmafiamngcommon.ME001900006Msg, errors.New("스마트컨테륵트 조회 0"))
		return reply, false, enc.Code(), enc.Msg()
	}
	if len(cartSmctrtInfo.SmctrtRegId) < 0 {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkPlcyReg --> Find(&smctrtInfo)", bcnmafiamngcommon.ME001900006, "", bcnmafiamngcommon.ME001900006Msg, errors.New("스마트컨테륵트 등록 아이디 가져오기 실패"))
		return reply, false, enc.Code(), enc.Msg()
	}
	// 스마트컨트랙트가 등록상태가 아니면, 그 상태를 안내
	if strings.Compare(cartSmctrtInfo.SmctrtStCd, bcnmafiamngstk.SmctrtStReg) != 0 {
		enc = enc.NewTxSuccess(pAdmnInfo, "StkPlcyReg --> Find(&smctrtInfo)", bcnmafiamngcommon.ME001900007, "", bcnmafiamngcommon.ME001900007Msg, errors.New("smctrtInfo.SmctrtStCd : "+cartSmctrtInfo.SmctrtStCd))
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	srvrTime, _ = utility.GetSrvrTime(db)

	cartStkPlcy.CartRegId = cartSmctrtInfo.CartRegId
	cartStkPlcy.BlkchnDvCd = pRequest.BlkchnDvCd
	cartStkPlcy.CoinTknCd = pRequest.CoinTknCd
	cartStkPlcy.SmctrtRegId = cartSmctrtInfo.SmctrtRegId
	cartStkPlcy.RwrdLimtYn = pRequest.RwrdLimtYn
	cartStkPlcy.MaxRwrdCoinQnt = maxRwrdCoinQnt
	cartStkPlcy.CurRwrdCoinQnt = curRwrdCoinQnt
	cartStkPlcy.Regdt = srvrTime
	cartStkPlcy.Regr = pAdmnInfo.AdmnRegId

	crdValid = db.Create(&cartStkPlcy)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartStkPlcyReg --> Create(&cartStkPlcy)", bcnmafiamngcommon.ME001900008, "", bcnmafiamngcommon.ME001900008Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartStkPlcyReg --> Create(&cartStkPlcy)", bcnmafiamngcommon.ME001900009, "", bcnmafiamngcommon.ME001900009Msg, errors.New("등록 수 0"))
		return reply, false, enc.Code(), enc.Msg()
	}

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

		cartStkPlcy    dbmlmafiastk.CartStkPlcy
		cartSmctrtInfo dbmlmafiacart.CartSmctrtInfo

		crdValid *gorm.DB

		enc *utility.ErrNCode
		err error

		srvrTime time.Time

		maxRwrdCoinQnt, curRwrdCoinQnt decimal.Decimal
	)

	maxRwrdCoinQnt, err = decimal.NewFromString(pRequest.MaxRwrdCoinQnt)
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartStkPlcyInfoSave --> NewFromString(pRequest.MaxRwrdCoinQnt)", bcnmafiamngcommon.ME001900003, "", bcnmafiamngcommon.ME001900003Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	curRwrdCoinQnt, err = decimal.NewFromString(pRequest.CurRwrdCoinQnt)
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartStkPlcyInfoSave --> NewFromString(pRequest.CurRwrdCoinQnt)", bcnmafiamngcommon.ME001900004, "", bcnmafiamngcommon.ME001900004Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 카르텔 스마트컨트랙트 정보 조회
	crdValid = db.Select(`csi.cart_reg_id
							, csi.smctrt_reg_id
							, csi.smctrt_no
							, csi.blkchn_dv_cd
							, csi.cart_smctrt_cd
							, csi.smctrt_nm
							, csi.smctrt_st_cd
							, csi.trsn_id
							, csi.smctrt_addr
							, csi.abi_file_path
							, csi.regdt
							, csi.regr
							, csi.moddt
							, csi.modifr
							`).
		Table(`(select * from cart where cart_no = ?) c`, pRequest.CartNo).
		// 스테이킹 정책 : 블록체인 구분코드,
		Joins(`inner join (select * from cart_stk_plcy where blkchn_dv_cd = ? and coin_tkn_cd = ?) csp
								on csp.cart_reg_id = c.cart_reg_id`,
			pRequest.BlkchnDvCd, pRequest.CoinTknCd).
		Joins(`inner join (select * from cart_smctrt_info where smctrt_st_cd = ? and cart_smctrt_cd = ?) csi
								on csi.cart_reg_id = c.cart_reg_id
                                    and csi.blkchn_dv_cd = csp.blkchn_dv_cd
									and csi.smctrt_reg_id = csp.smctrt_reg_id`,
			bcnmafiamngstk.SmctrtStReg, pRequest.SmctrtCd)
	crdValid = crdValid.Find(&cartSmctrtInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartStkPlcyInfoSave --> Find(&cartSmctrtInfo)", bcnmafiamngcommon.ME001900005, "", bcnmafiamngcommon.ME001900005Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartStkPlcyInfoSave --> Find(&cartSmctrtInfo)", bcnmafiamngcommon.ME001900006, "", bcnmafiamngcommon.ME001900006Msg, errors.New("스마트컨테륵트 조회 0"))
		return reply, false, enc.Code(), enc.Msg()
	}
	if len(cartSmctrtInfo.SmctrtRegId) < 0 {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartStkPlcyInfoSave --> Find(&cartSmctrtInfo)", bcnmafiamngcommon.ME001900006, "", bcnmafiamngcommon.ME001900006Msg, errors.New("스마트컨테륵트 등록 아이디 가져오기 실패"))
		return reply, false, enc.Code(), enc.Msg()
	}
	// 스마트컨트랙트가 등록상태가 아니면, 그 상태를 안내
	if strings.Compare(cartSmctrtInfo.SmctrtStCd, bcnmafiamngstk.SmctrtStReg) != 0 {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartStkPlcyInfoSave --> Find(&smctrtInfo)", bcnmafiamngcommon.ME001900007, "", bcnmafiamngcommon.ME001900007Msg, errors.New("smctrtInfo.SmctrtStCd : "+cartSmctrtInfo.SmctrtStCd))
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 카르텔스태이킹정책 조회
	cartStkPlcy.BlkchnDvCd = pRequest.BlkchnDvCd
	cartStkPlcy.CartRegId = cartSmctrtInfo.CartRegId
	cartStkPlcy.CoinTknCd = pRequest.CoinTknCd
	crdValid = db.Find(&cartStkPlcy, &cartStkPlcy)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartStkPlcyInfoSave --> Find(&cartStkPlcy, &cartStkPlcy)", bcnmafiamngcommon.ME001900005, "", bcnmafiamngcommon.ME001900005Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	srvrTime, _ = utility.GetSrvrTime(db)

	cartStkPlcy.BlkchnDvCd = pRequest.BlkchnDvCd
	cartStkPlcy.CartRegId = cartSmctrtInfo.CartRegId
	cartStkPlcy.CoinTknCd = pRequest.CoinTknCd
	cartStkPlcy.SmctrtRegId = cartSmctrtInfo.SmctrtRegId
	cartStkPlcy.RwrdLimtYn = pRequest.RwrdLimtYn
	cartStkPlcy.MaxRwrdCoinQnt = maxRwrdCoinQnt
	cartStkPlcy.CurRwrdCoinQnt = curRwrdCoinQnt
	cartStkPlcy.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	cartStkPlcy.Modifr = sql.NullString{String: pAdmnInfo.AdmnRegId, Valid: true}

	crdValid = db.Updates(&cartStkPlcy)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartStkPlcyInfoSave --> Updates(&stkPlcy)", bcnmafiamngcommon.ME001900010, "", bcnmafiamngcommon.ME001900010Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartStkPlcyInfoSave --> Updates(&stkPlcy)", bcnmafiamngcommon.ME001900011, "", bcnmafiamngcommon.ME001900011Msg, errors.New("업데이트 수 0"))
		return reply, false, enc.Code(), enc.Msg()
	}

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

		cartStkPlcy    dbmlmafiastk.CartStkPlcy
		cartSmctrtInfo dbmlmafiacart.CartSmctrtInfo

		crdValid *gorm.DB

		enc *utility.ErrNCode
		err error
	)

	// 카르텔 스마트컨트랙트 정보 조회
	crdValid = db.Select(`csi.cart_reg_id
							, csi.smctrt_reg_id
							, csi.smctrt_no
							, csi.blkchn_dv_cd
							, csi.cart_smctrt_cd
							, csi.smctrt_nm
							, csi.smctrt_st_cd
							, csi.trsn_id
							, csi.smctrt_addr
							, csi.abi_file_path
							, csi.regdt
							, csi.regr
							, csi.moddt
							, csi.modifr
							`).
		Table(`(select * from cart where cart_no = ?) c`, pRequest.CartNo).
		// 스테이킹 정책 : 블록체인 구분코드,
		Joins(`inner join (select * from cart_stk_plcy where blkchn_dv_cd = ? and coin_tkn_cd = ?) csp
								on csp.cart_reg_id = c.cart_reg_id`,
			pRequest.BlkchnDvCd, pRequest.CoinTknCd).
		Joins(`inner join (select * from cart_smctrt_info where smctrt_st_cd = ? and cart_smctrt_cd = ?) csi
								on csi.cart_reg_id = c.cart_reg_id
                                    and csi.blkchn_dv_cd = csp.blkchn_dv_cd
									and csi.smctrt_reg_id = csp.smctrt_reg_id`,
			bcnmafiamngstk.SmctrtStReg, pRequest.SmctrtCd)
	crdValid = crdValid.Find(&cartSmctrtInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartStkPlcyInfoSave --> Find(&cartSmctrtInfo)", bcnmafiamngcommon.ME001900005, "", bcnmafiamngcommon.ME001900005Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartStkPlcyInfoSave --> Find(&cartSmctrtInfo)", bcnmafiamngcommon.ME001900006, "", bcnmafiamngcommon.ME001900006Msg, errors.New("스마트컨테륵트 조회 0"))
		return reply, false, enc.Code(), enc.Msg()
	}
	if len(cartSmctrtInfo.SmctrtRegId) < 0 {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartStkPlcyInfoSave --> Find(&cartSmctrtInfo)", bcnmafiamngcommon.ME001900006, "", bcnmafiamngcommon.ME001900006Msg, errors.New("스마트컨테륵트 등록 아이디 가져오기 실패"))
		return reply, false, enc.Code(), enc.Msg()
	}
	// 스마트컨트랙트가 등록상태가 아니면, 그 상태를 안내
	if strings.Compare(cartSmctrtInfo.SmctrtStCd, bcnmafiamngstk.SmctrtStReg) != 0 {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartStkPlcyInfoSave --> Find(&smctrtInfo)", bcnmafiamngcommon.ME001900007, "", bcnmafiamngcommon.ME001900007Msg, errors.New("smctrtInfo.SmctrtStCd : "+cartSmctrtInfo.SmctrtStCd))
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 카르텔스태이킹정책 조회
	cartStkPlcy.BlkchnDvCd = pRequest.BlkchnDvCd
	cartStkPlcy.CartRegId = cartSmctrtInfo.CartRegId
	cartStkPlcy.CoinTknCd = pRequest.CoinTknCd
	cartStkPlcy.SmctrtRegId = cartSmctrtInfo.SmctrtRegId

	crdValid = db.Delete(&cartStkPlcy, &cartStkPlcy)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartStkPlcyInfoSave --> Delete(&stkPlcy)", bcnmafiamngcommon.ME001900026, "", bcnmafiamngcommon.ME001900026Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartStkPlcyInfoSave --> Delete(&stkPlcy)", bcnmafiamngcommon.ME001900027, "", bcnmafiamngcommon.ME001900027Msg, errors.New("삭제 수 0"))
		return reply, false, enc.Code(), enc.Msg()
	}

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

		crdValid, subQry, subRnQry *gorm.DB
		sp                         *page.SimplyPageInfo

		enc *utility.ErrNCode
		err error
	)

	subQry = db.Select(`c.cart_nm          CartNm
							, csrp.blkchn_dv_cd  BlkchnDvCd
							, ccidc.com_cd_nm    BlkchnNm
							, csrp.coin_tkn_cd   CoinTknCd
							, ccitc.com_cd_nm    CoinTknNm
							, csi.cart_smctrt_cd SmctrtCd
							, cnk.nft_kind_no    NftKindNo
							, cnk.nft_kind_nm    NftKindNm
							, date_format(csrp.hall_strdt, '%Y-%m-%d %H:%i:%S')    HallStrdt
							, date_format(csrp.hall_enddt, '%Y-%m-%d %H:%i:%S')    HallEnddt
							, csrp.rwrd_coin_qnt RwrdCoinQnt
							, date_format(csrp.regdt, '%Y-%m-%d %H:%i:%S')             Regdt
							, date_format(csrp.moddt, '%Y-%m-%d %H:%i:%S')             Moddt
							`).
		Table(`(select * from cart where cart_no = ?) c`, pRequest.CartNo).
		// 스테이킹 정책 : 블록체인 구분코드,
		Joins(`inner join (select * from cart_stk_plcy
								where if(? = '' or ? is null, 1=1, blkchn_dv_cd = ?)
									and if(? = '' or ? is null, 1=1, coin_tkn_cd = ?)) csp on csp.cart_reg_id = c.cart_reg_id`,
			pRequest.BlkchnDvCd, pRequest.BlkchnDvCd, pRequest.BlkchnDvCd,
			pRequest.CoinTknCd, pRequest.CoinTknCd, pRequest.CoinTknCd).
		Joins(`inner join (select * from cart_stk_rwrd_plcy) csrp
                                on csrp.cart_reg_id = c.cart_reg_id
                                    and csrp.blkchn_dv_cd = csp.blkchn_dv_cd
                                    and csrp.coin_tkn_cd = csp.coin_tkn_cd`).
		Joins(`inner join (select * from cart_smctrt_info where smctrt_st_cd = ?) csi
								on csi.cart_reg_id = c.cart_reg_id
                                    and csi.blkchn_dv_cd = csp.blkchn_dv_cd
									and csi.smctrt_reg_id = csp.smctrt_reg_id`,
			bcnmafiamngstk.SmctrtStReg).
		Joins(`inner join com_cd_info ccidc on ccidc.com_cd = csp.blkchn_dv_cd`).
		Joins(`inner join com_cd_info ccitc on ccitc.com_cd = csp.coin_tkn_cd`).
		Joins(`inner join (select * from cart_nft_kind) cnk
                                on cnk.cart_reg_id = c.cart_reg_id
                                    and cnk.cart_nft_kind_reg_id = csrp.cart_nft_kind_reg_id`)

	subRnQry = db.Select(`row_number() over (partition by NftKindNo, RwrdCoinQnt order by NftKindNo) rn
							, a.CartNm
							, a.BlkchnDvCd
							, a.BlkchnNm
							, a.CoinTknCd
							, a.CoinTknNm
							, a.SmctrtCd
							, a.NftKindNo
							, a.NftKindNm
							, a.HallStrdt
							, a.HallEnddt
							, a.RwrdCoinQnt
							, a.Regdt
							, a.Moddt
							`).Table(`(?) a`, subQry)

	crdValid = db.Table(`(?) b`, subRnQry).Where(`b.rn = 1`)

	err, sp = page.NewSimplyPageBySize(pRequest.PageNo, pRequest.Pagerecnum).SimplyMustNewPagination(crdValid, &reply.StkRwrdPlcyList)
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartStkRwrdPlcyListInq --> Find(&StkRwrdPlcyList)", bcnmafiamngcommon.ME001900014, "", bcnmafiamngcommon.ME001900014Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.PageInfo = sp

	if len(reply.StkRwrdPlcyList) < 1 || reply.StkRwrdPlcyList == nil {
		reply.StkRwrdPlcyList = make([]bmlmafiamngstk.StkRwrdPlcyListCartStkRwrdPlcyListInqReq, 0)
	}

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

		crdValid, subQry, subRnQry *gorm.DB

		enc *utility.ErrNCode
		err error
	)

	subQry = db.Select(`c.cart_nm          CartNm
							, csrp.blkchn_dv_cd  BlkchnDvCd
							, ccidc.com_cd_nm    BlkchnNm
							, csrp.coin_tkn_cd   CoinTknCd
							, ccitc.com_cd_nm    CoinTknNm
							, csi.cart_smctrt_cd      SmctrtCd
							, cnk.nft_kind_no    NftKindNo
							, cnk.nft_kind_nm    NftKindNm
							, date_format(csrp.hall_strdt, '%Y-%m-%d %H:%i:%S')    HallStrdt
							, date_format(csrp.hall_enddt, '%Y-%m-%d %H:%i:%S')    HallEnddt
							, csrp.rwrd_coin_qnt RwrdCoinQnt
							, date_format(csrp.regdt, '%Y-%m-%d %H:%i:%S')             Regdt
							, date_format(csrp.moddt, '%Y-%m-%d %H:%i:%S')             Moddt
							`).
		Table(`(select * from cart where cart_no = ?) c`, pRequest.CartNo).
		// 스테이킹 정책 : 블록체인 구분코드,
		Joins(`inner join (select * from cart_stk_plcy
								where if(? = '' or ? is null, 1=1, blkchn_dv_cd = ?)
									and if(? = '' or ? is null, 1=1, coin_tkn_cd = ?)) csp on csp.cart_reg_id = c.cart_reg_id`,
			pRequest.BlkchnDvCd, pRequest.BlkchnDvCd, pRequest.BlkchnDvCd,
			pRequest.CoinTknCd, pRequest.CoinTknCd, pRequest.CoinTknCd).
		Joins(`inner join (select * from cart_stk_rwrd_plcy) csrp
                                on csrp.cart_reg_id = c.cart_reg_id
                                    and csrp.blkchn_dv_cd = csp.blkchn_dv_cd
                                    and csrp.coin_tkn_cd = csp.coin_tkn_cd`).
		Joins(`inner join (select * from cart_smctrt_info where smctrt_st_cd = ?) csi
								on csi.cart_reg_id = c.cart_reg_id
                                    and csi.blkchn_dv_cd = csp.blkchn_dv_cd
									and csi.smctrt_reg_id = csp.smctrt_reg_id`,
			bcnmafiamngstk.SmctrtStReg).
		Joins(`inner join com_cd_info ccidc on ccidc.com_cd = csp.blkchn_dv_cd`).
		Joins(`inner join com_cd_info ccitc on ccitc.com_cd = csp.coin_tkn_cd`).
		Joins(`inner join (select * from cart_nft_kind where nft_kind_no = ?) cnk
                                on cnk.cart_reg_id = c.cart_reg_id
                                    and cnk.cart_nft_kind_reg_id = csrp.cart_nft_kind_reg_id`, pRequest.NftKindNo)

	subRnQry = db.Select(`row_number() over (partition by NftKindNo, RwrdCoinQnt order by NftKindNo) rn
							, a.CartNm
							, a.BlkchnDvCd
							, a.BlkchnNm
							, a.CoinTknCd
							, a.CoinTknNm
							, a.SmctrtCd
							, a.NftKindNo
							, a.NftKindNm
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
		enc = enc.NewTxSuccess(pAdmnInfo, "CartStkRwrdPlcyDtlsInfoInq --> Find(&reply)", bcnmafiamngcommon.ME001900015, "", bcnmafiamngcommon.ME001900015Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	return reply, true, "", ""
}

// CartStkRwrdPlcyReg : W-MNG-STK-03-008	카르텔 스테이킹 보상 정책 등록
// @Summary :
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiamngstk.CartStkRwrdPlcyRegReq
// @Return bmlmafiamngstk.CartStkRwrdPlcyRegReply, bool, string, string
func CartStkRwrdPlcyReg(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngstk.CartStkRwrdPlcyRegReq) (bmlmafiamngstk.CartStkRwrdPlcyRegReply, bool, string, string) {
	var (
		reply        bmlmafiamngstk.CartStkRwrdPlcyRegReply
		cartNNftKind bmlmafiamngstk.CartNNftKind4CartStkRwrdPlcyRegReq

		cartStkRwrdPlcy dbmlmafiastk.CartStkRwrdPlcy

		crdValid *gorm.DB

		enc *utility.ErrNCode
		err error

		srvrTime, strDt, endDt time.Time

		rwrdCoinQnt decimal.Decimal
	)

	rwrdCoinQnt, err = decimal.NewFromString(pRequest.RwrdCoinQnt)
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartStkRwrdPlcyReg --> NewFromString(pRequest.RwrdCoinQnt)", bcnmafiamngcommon.ME001900016, "", bcnmafiamngcommon.ME001900016Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	strDt, err = time.Parse(bcncommon.TimeFormatHHMMSEC, pRequest.HallStrdt)
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartStkRwrdPlcyReg --> Parse(bcncommon.TimeFormatHHMMSECNOH, pRequest.HallStrdt)", bcnmafiamngcommon.ME001900023, "", bcnmafiamngcommon.ME001900023Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	endDt, err = time.Parse(bcncommon.TimeFormatHHMMSEC, pRequest.HallEnddt)
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartStkRwrdPlcyReg --> Parse(bcncommon.TimeFormatHHMMSECNOH, pRequest.HallEnddt)", bcnmafiamngcommon.ME001900023, "", bcnmafiamngcommon.ME001900023Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 카르텔 및 스태이킹 종류 정책 조회
	crdValid = db.Select(`c.cart_reg_id			CartRegId
							, c.cart_no					CartNo
							, cnk.cart_nft_kind_reg_id	CartNftKindRegId
							, cnk.nft_kind_nm			NftKindNm
							, cnk.use_yn				UseYn
							, cnk.nft_kind_no			NftKindNo
							`).
		Table(`(select * from cart where cart_no = ?) c`, pRequest.CartNo).
		Joins(`inner join (select * from cart_stk_plcy where blkchn_dv_cd = ? and coin_tkn_cd = ?) csp on csp.cart_reg_id = c.cart_reg_id`, pRequest.BlkchnDvCd, pRequest.CoinTknCd).
		Joins(`inner join (select * from cart_nft_kind where nft_kind_no = ?) cnk on cnk.cart_reg_id = c.cart_reg_id`,
			pRequest.NftKindNo)
	crdValid = crdValid.Find(&cartNNftKind)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartStkRwrdPlcyReg --> Find(&stkPlcy, &stkPlcy)", bcnmafiamngcommon.ME001900030, "", bcnmafiamngcommon.ME001900030Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartStkRwrdPlcyReg --> Find(&stkPlcy, &stkPlcy)", bcnmafiamngcommon.ME001900031, "", bcnmafiamngcommon.ME001900031Msg, errors.New("조회 수 0"))
		return reply, false, enc.Code(), enc.Msg()
	}
	if strings.Compare(cartNNftKind.UseYn, bcnmafiamngmem.FlagN) == 0 {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartStkRwrdPlcyReg --> Find(&stkPlcy, &stkPlcy)", bcnmafiamngcommon.ME001900033, "", bcnmafiamngcommon.ME001900033Msg, errors.New(fmt.Sprint("스테이킹 종류 사용여부", cartNNftKind.UseYn)))
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	cartStkRwrdPlcy.CartRegId = cartNNftKind.CartRegId
	cartStkRwrdPlcy.BlkchnDvCd = pRequest.BlkchnDvCd
	cartStkRwrdPlcy.CoinTknCd = pRequest.CoinTknCd
	cartStkRwrdPlcy.CartNftKindRegId = cartNNftKind.CartNftKindRegId
	crdValid = db.Find(&cartStkRwrdPlcy, &cartStkRwrdPlcy)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartStkRwrdPlcyReg --> Find(&stkPlcy, &stkPlcy)", bcnmafiamngcommon.ME001900021, "", bcnmafiamngcommon.ME001900021Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		cartStkRwrdPlcy.RegSeq = 1
	} else {
		cartStkRwrdPlcy.RegSeq = cartStkRwrdPlcy.RegSeq + 1
	}
	crdValid = nil

	srvrTime, _ = utility.GetSrvrTime(db)

	cartStkRwrdPlcy.RwrdCoinQnt = rwrdCoinQnt
	cartStkRwrdPlcy.HallStrdt = strDt
	cartStkRwrdPlcy.HallEnddt = endDt
	cartStkRwrdPlcy.Regdt = srvrTime
	cartStkRwrdPlcy.Regr = pAdmnInfo.AdmnRegId

	crdValid = db.Create(&cartStkRwrdPlcy)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartStkRwrdPlcyReg --> Create(&cartStkRwrdPlcy)", bcnmafiamngcommon.ME001900024, "", bcnmafiamngcommon.ME001900024Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartStkRwrdPlcyReg --> Create(&cartStkRwrdPlcy)", bcnmafiamngcommon.ME001900025, "", bcnmafiamngcommon.ME001900025Msg, errors.New("등록 수 0"))
		return reply, false, enc.Code(), enc.Msg()
	}

	return reply, true, "", ""
}

// CartStkRwrdPlcySave : W-MNG-STK-03-009	카르텔 스테이킹 보상 정책 저장
// @Summary :
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiamngstk.CartStkRwrdPlcySaveReq
// @Return bmlmafiamngstk.CartStkRwrdPlcySaveReply, bool, string, string
func CartStkRwrdPlcySave(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngstk.CartStkRwrdPlcySaveReq) (bmlmafiamngstk.CartStkRwrdPlcySaveReply, bool, string, string) {
	var (
		reply        bmlmafiamngstk.CartStkRwrdPlcySaveReply
		cartNNftKind bmlmafiamngstk.CartNNftKind4CartStkRwrdPlcyRegReq

		cartStkRwrdPlcy dbmlmafiastk.CartStkRwrdPlcy

		crdValid *gorm.DB

		enc *utility.ErrNCode
		err error

		srvrTime, strDt, endDt time.Time

		rwrdCoinQnt decimal.Decimal
	)

	rwrdCoinQnt, err = decimal.NewFromString(pRequest.RwrdCoinQnt)
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartStkRwrdPlcyReg --> NewFromString(pRequest.RwrdCoinQnt)", bcnmafiamngcommon.ME001900016, "", bcnmafiamngcommon.ME001900016Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	strDt, err = time.Parse(bcncommon.TimeFormatHHMMSEC, pRequest.HallStrdt)
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartStkRwrdPlcyReg --> Parse(bcncommon.TimeFormatHHMMSECNOH, pRequest.HallStrdt)", bcnmafiamngcommon.ME001900023, "", bcnmafiamngcommon.ME001900023Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	endDt, err = time.Parse(bcncommon.TimeFormatHHMMSEC, pRequest.HallEnddt)
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartStkRwrdPlcyReg --> Parse(bcncommon.TimeFormatHHMMSECNOH, pRequest.HallEnddt)", bcnmafiamngcommon.ME001900023, "", bcnmafiamngcommon.ME001900023Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 카르텔 및 스태이킹 종류 정책 조회
	crdValid = db.Select(`c.cart_reg_id			CartRegId
							, c.cart_no					CartNo
							, cnk.cart_nft_kind_reg_id	CartNftKindRegId
							, cnk.nft_kind_nm			NftKindNm
							, cnk.use_yn				UseYn
							, cnk.nft_kind_no			NftKindNo
							`).
		Table(`(select * from cart where cart_no = ?) c`, pRequest.CartNo).
		Joins(`inner join (select * from cart_stk_plcy where blkchn_dv_cd = ? and coin_tkn_cd = ?) csp on csp.cart_reg_id = c.cart_reg_id`, pRequest.BlkchnDvCd, pRequest.CoinTknCd).
		Joins(`inner join (select * from cart_nft_kind where nft_kind_no = ?) cnk on cnk.cart_reg_id = c.cart_reg_id`,
			pRequest.NftKindNo)
	crdValid = crdValid.Find(&cartNNftKind)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartStkRwrdPlcyReg --> Find(&stkPlcy, &stkPlcy)", bcnmafiamngcommon.ME001900030, "", bcnmafiamngcommon.ME001900030Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartStkRwrdPlcyReg --> Find(&stkPlcy, &stkPlcy)", bcnmafiamngcommon.ME001900031, "", bcnmafiamngcommon.ME001900031Msg, errors.New("조회 수 0"))
		return reply, false, enc.Code(), enc.Msg()
	}
	if strings.Compare(cartNNftKind.UseYn, bcnmafiamngmem.FlagN) == 0 {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartStkRwrdPlcyReg --> Find(&stkPlcy, &stkPlcy)", bcnmafiamngcommon.ME001900033, "", bcnmafiamngcommon.ME001900033Msg, errors.New(fmt.Sprint("스테이킹 종류 사용여부", cartNNftKind.UseYn)))
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	cartStkRwrdPlcy.CartRegId = cartNNftKind.CartRegId
	cartStkRwrdPlcy.BlkchnDvCd = pRequest.BlkchnDvCd
	cartStkRwrdPlcy.CoinTknCd = pRequest.CoinTknCd
	cartStkRwrdPlcy.CartNftKindRegId = cartNNftKind.CartNftKindRegId
	crdValid = db.Find(&cartStkRwrdPlcy, &cartStkRwrdPlcy)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartStkRwrdPlcyReg --> Find(&stkPlcy, &stkPlcy)", bcnmafiamngcommon.ME001900021, "", bcnmafiamngcommon.ME001900021Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		cartStkRwrdPlcy.RegSeq = 1
	} else {
		cartStkRwrdPlcy.RegSeq = cartStkRwrdPlcy.RegSeq + 1
	}
	crdValid = nil

	srvrTime, _ = utility.GetSrvrTime(db)

	cartStkRwrdPlcy.RwrdCoinQnt = rwrdCoinQnt
	cartStkRwrdPlcy.HallStrdt = strDt
	cartStkRwrdPlcy.HallEnddt = endDt
	cartStkRwrdPlcy.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	cartStkRwrdPlcy.Modifr = sql.NullString{String: pAdmnInfo.AdmnRegId, Valid: true}

	crdValid = db.Updates(&cartStkRwrdPlcy)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartStkRwrdPlcyReg --> Create(&cartStkRwrdPlcy)", bcnmafiamngcommon.ME001900024, "", bcnmafiamngcommon.ME001900024Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartStkRwrdPlcyReg --> Create(&cartStkRwrdPlcy)", bcnmafiamngcommon.ME001900025, "", bcnmafiamngcommon.ME001900025Msg, errors.New("등록 수 0"))
		return reply, false, enc.Code(), enc.Msg()
	}

	return reply, true, "", ""
}

// CartStkRwrdPlcyDel : W-MNG-STK-03-010	카르텔 스테이킹 보상 정책 삭제
// @Summary :
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiamngstk.CartStkRwrdPlcyDelReq
// @Return bmlmafiamngstk.CartStkRwrdPlcyDelReply, bool, string, string
func CartStkRwrdPlcyDel(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngstk.CartStkRwrdPlcyDelReq) (bmlmafiamngstk.CartStkRwrdPlcyDelReply, bool, string, string) {
	var (
		reply        bmlmafiamngstk.CartStkRwrdPlcyDelReply
		cartNNftKind bmlmafiamngstk.CartNNftKind4CartStkRwrdPlcyRegReq

		cartStkRwrdPlcy dbmlmafiastk.CartStkRwrdPlcy

		crdValid *gorm.DB

		enc *utility.ErrNCode
		err error
	)

	cartStkRwrdPlcy.CartRegId = cartNNftKind.CartRegId
	cartStkRwrdPlcy.BlkchnDvCd = pRequest.BlkchnDvCd
	cartStkRwrdPlcy.CoinTknCd = pRequest.CoinTknCd
	cartStkRwrdPlcy.CartNftKindRegId = cartNNftKind.CartNftKindRegId
	crdValid = db.Find(&cartStkRwrdPlcy, &cartStkRwrdPlcy)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartStkRwrdPlcyDel --> Find(&stkPlcy, &stkPlcy)", bcnmafiamngcommon.ME001900015, "", bcnmafiamngcommon.ME001900015Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartStkRwrdPlcyDel --> Find(&stkPlcy, &stkPlcy)", bcnmafiamngcommon.ME001900032, "", bcnmafiamngcommon.ME001900032Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	crdValid = db.Delete(&cartStkRwrdPlcy)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartStkRwrdPlcyDel --> Delete(&cartStkRwrdPlcy)", bcnmafiamngcommon.ME001900026, "", bcnmafiamngcommon.ME001900026Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartStkRwrdPlcyDel --> Delete(&cartStkRwrdPlcy)", bcnmafiamngcommon.ME001900027, "", bcnmafiamngcommon.ME001900027Msg, errors.New("삭제 수 0"))
		return reply, false, enc.Code(), enc.Msg()
	}

	return reply, true, "", ""
}

// CartSmctrtDtlListInq : W-MNG-STK-03-011	카르텔 스마트컨트랙트 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiamngstk.CartSmctrtCdListInqReq
// @Return bmlmafiamngstk.CartSmctrtCdListInqReply, bool, string, string
func CartSmctrtDtlListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngstk.CartSmctrtListInqReq) (bmlmafiamngstk.CartSmctrtListInqReply, bool, string, string) {
	var (
		reply bmlmafiamngstk.CartSmctrtListInqReply

		cartSmctrtInfo dbmlmafiacart.CartSmctrtInfo

		crdValid *gorm.DB

		enc *utility.ErrNCode
		err error
	)

	cartSmctrtInfo.SmctrtStCd = pRequest.SmctrtStCd
	cartSmctrtInfo.BlkchnDvCd = pRequest.BlkchnDvCd
	crdValid = db.Select(`cart_smctrt_info.cart_smctrt_cd CartSmctrtCd
							, cart_smctrt_info.smctrt_addr    CartSmctrtAddr
							, cart_smctrt_info.smctrt_nm      CartSmctrtNm
							, cart_smctrt_info.smctrt_st_cd
							`).
		Model(&cartSmctrtInfo)
	crdValid = crdValid.Find(&reply.CartSmctrtList)
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartSmctrtCdListInq --> Find(&reply.CartSmctrtList)", bcnmafiamngcommon.ME001900001, "", bcnmafiamngcommon.ME001900001Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	if len(reply.CartSmctrtList) < 1 || reply.CartSmctrtList == nil {
		reply.CartSmctrtList = make([]bmlmafiamngstk.CartSmctrtList4CartSmctrtListInqReq, 0)
	}

	return reply, true, "", ""
}

// CartNftKindListInq : W-MNG-STK-03-012	카르텔 NFT 종류 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiamngstk.CartNftKindListInqReq
// @Return bmlmafiamngstk.CartNftKindListInqReply, bool, string, string
func CartNftKindListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngstk.CartNftKindListInqReq) (bmlmafiamngstk.CartNftKindListInqReply, bool, string, string) {
	var (
		reply bmlmafiamngstk.CartNftKindListInqReply

		cartSmctrtInfo dbmlmafiacart.CartNftKind

		crdValid *gorm.DB

		enc *utility.ErrNCode
		err error
	)

	crdValid = db.Select(`cart_nft_kind.nft_kind_no NftKindNo
							, cart_nft_kind.nft_kind_nm NftKindNm
							`).
		Model(&cartSmctrtInfo).
		Joins(`inner join cart c on c.cart_reg_id = cart_nft_kind.cart_reg_id and c.cart_no = ?`, pRequest.CartNo)
	crdValid = crdValid.Find(&reply.CartNftKindList)
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartSmctrtCdListInq --> Find(&reply.CartSmctrtList)", bcnmafiamngcommon.ME001900001, "", bcnmafiamngcommon.ME001900001Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	if len(reply.CartNftKindList) < 1 || reply.CartNftKindList == nil {
		reply.CartNftKindList = make([]bmlmafiamngstk.CartNftKindList4CartNftKindListInqReq, 0)
	}

	return reply, true, "", ""
}
