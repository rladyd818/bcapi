package bizmafiamngservice

import (
	bcncommon "bcapi/com/bizconst/common"
	"database/sql"

	// bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiamngcommon "bcapi/com/bizconst/mafiamng/mngcommon"
	// bmlmafiamngcommon "bcapi/com/bizmodels/mafiamng/mngcommon"
	dbmlmafiacommon "bcapi/database/dbmodels/mafia/common"
	dbmlmafiawlt "bcapi/database/dbmodels/mafia/wlt"

	// dbmlmafiamem "bcapi/database/dbmodels/mafia/mem"
	// dbmlmafianft "bcapi/database/dbmodels/mafia/nft"

	// klaytnsdkbmlcommon "bcapi/lib/klaytnsdk/bizmodels/common"

	"strings"

	// bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	// bmlmafiamngnft "bcapi/com/bizmodels/mafiamng/mngnft"
	bmlmafiamngwlt "bcapi/com/bizmodels/mafiamng/mngwlt"

	// "bcapi/lib/klaytnsdk/klaytnsdkservice"
	// "bcapi/lib/klaytnsdk/klaytnsdkutility"
	"bcapi/lib/utility"

	// "github.com/ethereum/go-ethereum/common"
	// "github.com/gochain/web3"
	"gorm.io/gorm"
)

func init() {
	useConfig = utility.GetConfig()
}

// MmbWltListInqReqInfo : 회원 지갑 목록 조회
// @Summary : 회원 지갑 목록을 가져온다.
// @Description :
// @Param db *gorm.DB, pMmbWltListInq *bmlmafiamngwlt.MmbWltListInq
// @Return bool, string, string, string, bmlmafiamngwlt.MmbWltListInqReply
func MmbWltListInqReqInfo(db *gorm.DB, pMmbWltListInq *bmlmafiamngwlt.MmbWltListInq) (bool, string, string, bmlmafiamngwlt.MmbWltListInqReply) {
	var ret bmlmafiamngwlt.MmbWltListInqReply

	// 회원이 보유중인 지갑을 모두 가져옴
	dbNftCrdInfo := db.Select(`
		CASE blkchn_dv_cd
			WHEN "BC00100001" THEN "Klaytn"
			WHEN "BC00100002" THEN "Ethereum"
			ELSE ""
		END as blkchn_dv_nm,
		coin_tkn_cd,
		blkchn_dv_cd,
		wlt_nm,
		hold_coin_qnt as hold_coin_tkn_qnt,
		CASE wlt_st_cd
			WHEN "WL00100001" THEN "사용"
			WHEN "WL00100001" THEN "미사용"
			WHEN "WL00100001" THEN "정지"
			ELSE ""
		END as wlt_st_nm,
		wlt_addr,
		regdt as wlt_regdt,
		extn_wdrw_tcnt,
		CASE extn_wdrw_proc_st_cd
			WHEN "WL00500001" THEN "안전출금대상"
			WHEN "WL00500002" THEN "바로출금가능"
			WHEN "WL00500003" THEN "출금정지"
			ELSE ""
		END as extn_wdrw_st_nm,
		mmb_wlt.mmb_reg_id
		`)
	dbNftCrdInfo = dbNftCrdInfo.Table("mmb_wlt")

	// 회원 확인
	if strings.Compare(pMmbWltListInq.MmbNm, "") != 0 {
		dbNftCrdInfo = dbNftCrdInfo.Joins("JOIN mmb_info ON mmb_info.mmb_reg_id = mmb_wlt.mmb_reg_id")
		dbNftCrdInfo = dbNftCrdInfo.Where("mmb_info.nick = ?", pMmbWltListInq.MmbNm)
	}

	// 지갑 상태 코드 확인
	if strings.Compare(pMmbWltListInq.WltStCd, "") != 0 {
		dbNftCrdInfo = dbNftCrdInfo.Where("wlt_st_cd = ?", pMmbWltListInq.WltStCd)
	}

	// 블록체인 구분 코드 확인
	if strings.Compare(pMmbWltListInq.BlkchnDvCd, "") != 0 {
		dbNftCrdInfo = dbNftCrdInfo.Where("blkchn_dv_cd = ?", pMmbWltListInq.BlkchnDvCd)
	}

	// 외부 출금 횟수 확인
	if pMmbWltListInq.ExtnWdrwTcnt != 0 {
		dbNftCrdInfo = dbNftCrdInfo.Where("extn_wdrw_tcnt = ?", pMmbWltListInq.ExtnWdrwTcnt)
	}

	// 외부 출금 처리 상태 코드 확인
	if strings.Compare(pMmbWltListInq.ExtnWdrwStCd, "") != 0 {
		dbNftCrdInfo = dbNftCrdInfo.Where("extn_wdrw_proc_st_cd = ?", pMmbWltListInq.ExtnWdrwStCd)
	}

	// 지갑 주소 확인
	if strings.Compare(pMmbWltListInq.WltAddr, "") != 0 {
		dbNftCrdInfo = dbNftCrdInfo.Where("wlt_addr = ?", pMmbWltListInq.WltAddr)
	}

	// 보유 코인 검색 시작 수량 확인
	if strings.Compare(pMmbWltListInq.HoldCoinSrchStrQnt, "") != 0 && strings.Compare(pMmbWltListInq.HoldCoinSrchEndQnt, "") != 0 {
		// 시작 & 종료 수량이 둘 다 있는 경우
		dbNftCrdInfo = dbNftCrdInfo.Where("hold_coin_qnt BETWEEN ? AND ?", pMmbWltListInq.HoldCoinSrchStrQnt, pMmbWltListInq.HoldCoinSrchEndQnt)
	} else if strings.Compare(pMmbWltListInq.HoldCoinSrchStrQnt, "") != 0 && strings.Compare(pMmbWltListInq.HoldCoinSrchEndQnt, "") == 0 {
		// 시작 수량만 있는 경우
		dbNftCrdInfo = dbNftCrdInfo.Where("hold_coin_qnt >= ?", pMmbWltListInq.HoldCoinSrchStrQnt)
	} else if strings.Compare(pMmbWltListInq.HoldCoinSrchStrQnt, "") == 0 && strings.Compare(pMmbWltListInq.HoldCoinSrchEndQnt, "") != 0 {
		// 종료 수량만 있는 경우
		dbNftCrdInfo = dbNftCrdInfo.Where("hold_coin_qnt <= ?", pMmbWltListInq.HoldCoinSrchEndQnt)
	}

	dbNftCrdInfo = dbNftCrdInfo.Where("regdt BETWEEN ? AND ?", pMmbWltListInq.WltRegdtSrchStrdt, pMmbWltListInq.WltRegdtSrchEnddt)
	dbNftCrdInfo = dbNftCrdInfo.Scopes(utility.MblePaginate(int(pMmbWltListInq.PageNo), int(pMmbWltListInq.Pagerecnum), "regdt DESC"))
	rows, err := dbNftCrdInfo.Rows()
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MmbMgntMafCrdListInqReq-->dbNftCrdInfo.Rows", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiamngcommon.ME000500001)
		return false, bcnmafiamngcommon.ME000500001, bcnmafiamngcommon.ME000500001Msg, bmlmafiamngwlt.MmbWltListInqReply{}
	}

	for rows.Next() {
		var (
			wltInfo  bmlmafiamngwlt.MmbWlt
			mmbRegId string
		)
		err := rows.Scan(&wltInfo.BlkchnDvNm, &wltInfo.CoinTknCd, &wltInfo.BlkchnDvCd, &wltInfo.WltNm, &wltInfo.HoldCoinTknQnt, &wltInfo.WltStNm, &wltInfo.WltAddr, &wltInfo.WltRegdt, &wltInfo.ExtnWdrwTcnt, &wltInfo.ExtnWdrwStNm, &mmbRegId)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MmbMgntMafCrdListInqReq-->dbNftCrdInfo.Scan", err.Error())
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiamngcommon.ME000500001)
			return false, bcnmafiamngcommon.ME000500001, bcnmafiamngcommon.ME000500001Msg, bmlmafiamngwlt.MmbWltListInqReply{}
		}

		// 닉네임, 회원상태명 가져옴
		dbMmbInfo := db.Select(`
		mmb_no,
		nick, 
		CASE mmb_st_cd
			WHEN "MB00500005" THEN "가입완료"
			WHEN "MB00500006" THEN "정지"
			WHEN "MB00500007" THEN "탈퇴"
			WHEN "MB00500008" THEN "휴면"
			ELSE ""
		END as mmb_st_nm`)
		dbMmbInfo = dbMmbInfo.Table("mmb_info")
		dbMmbInfo = dbMmbInfo.Where("mmb_reg_id = ?", mmbRegId)
		dbMmbInfo = dbMmbInfo.Take(&wltInfo)
		if err := dbMmbInfo.Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MmbMgntMafCrdListInqReq-->dbMmbInfo.Take", err.Error())
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiamngcommon.ME000500001)
			return false, bcnmafiamngcommon.ME000500001, bcnmafiamngcommon.ME000500001Msg, bmlmafiamngwlt.MmbWltListInqReply{}
		}

		ret.MmbWltList = append(ret.MmbWltList, wltInfo)
	}

	// null반환 방지 코드
	if ret.MmbWltList == nil {
		ret.MmbWltList = make([]bmlmafiamngwlt.MmbWlt, 0)
	}

	return true, "", "", ret
}

// MmbWltDtlsInfoInqReqInfo : 회원 지갑 상세 정보 조회
// @Summary : 회원 지갑 상세 정보를 가져온다.
// @Description :
// @Param db *gorm.DB, pMmbWltDtlsInfoInq *bmlmafiamngwlt.MmbWltDtlsInfoInq
// @Return bool, string, string, string, bmlmafiamngwlt.MmbWltDtlsInfoInqReply
func MmbWltDtlsInfoInqReqInfo(db *gorm.DB, pMmbWltDtlsInfoInq *bmlmafiamngwlt.MmbWltDtlsInfoInq) (bool, string, string, bmlmafiamngwlt.MmbWltDtlsInfoInqReply) {
	var ret bmlmafiamngwlt.MmbWltDtlsInfoInqReply

	// 회원 지갑 조회
	dbMmbWltInfo := db.Select(`
		(SELECT nick FROM mmb_info WHERE mmb_no = mi.mmb_no) as nick,
		CASE (SELECT mmb_st_cd FROM mmb_info WHERE mmb_no = mi.mmb_no)
			WHEN "MB00500005" THEN "가입완료"
			WHEN "MB00500006" THEN "정지"
			WHEN "MB00500007" THEN "탈퇴"
			WHEN "MB00500008" THEN "휴면"
			ELSE ""
		END as mmb_st_nm,
		DATE_FORMAT((SELECT ntrydt FROM mmb_info WHERE mmb_no = mi.mmb_no), '%Y.%m.%d %T') as ntrydt,
		CASE blkchn_dv_cd
			WHEN "BC00100001" THEN "Klaytn"
			WHEN "BC00100002" THEN "Ethereum"
			ELSE ""
		END as blkchn_dv_nm,
		blkchn_dv_cd,
		coin_tkn_cd,
		CASE coin_tkn_cd
			WHEN "BC00200001" THEN "ETH"
			WHEN "BC00200002" THEN "Klaytn"
			WHEN "BC00200003" THEN "Mafi"
			ELSE ""
		END as coin_tkn_dv_nm,
		wlt_nm,
		wlt_st_cd,
		wlt_addr,
		hold_coin_qnt as hold_coin_tkn_qnt,
		extn_wdrw_tcnt,
		extn_wdrw_proc_st_cd,
		extn_wdrw_proc_st_chgday as extn_wdrw_proc_st_chgdt,
		biz_wlt_reg_id
	`)
	dbMmbWltInfo = dbMmbWltInfo.Table("mmb_wlt mw")
	dbMmbWltInfo = dbMmbWltInfo.Joins("JOIN mmb_info mi ON mi.mmb_reg_id = mw.mmb_reg_id")
	dbMmbWltInfo = dbMmbWltInfo.Where("wlt_addr = ? AND coin_tkn_cd = ? AND blkchn_dv_cd = ? AND mi.mmb_no = ?", pMmbWltDtlsInfoInq.WltAddr, pMmbWltDtlsInfoInq.CoinTknCd, pMmbWltDtlsInfoInq.BlkchnDvCd, pMmbWltDtlsInfoInq.MmbNo)
	row := dbMmbWltInfo.Row()
	if err := row.Err(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MmbWltDtlsInfoInqReqInfo-->dbMmbWltInfo.Row", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiamngcommon.ME000500001)
		return false, bcnmafiamngcommon.ME000500001, bcnmafiamngcommon.ME000500001Msg, bmlmafiamngwlt.MmbWltDtlsInfoInqReply{}
	}
	ret.MmbNo = pMmbWltDtlsInfoInq.MmbNo

	var (
		bizWltRegId string
		extrnChgdt  sql.NullTime
	)
	err := row.Scan(&ret.Nick, &ret.MmbStNm, &ret.Ntrydt, &ret.BlkchnDvNm, &ret.BlkchnDvCd, &ret.CoinTknCd, &ret.CoinTknDvNm, &ret.WltNm, &ret.WltStCd, &ret.WltAddr, &ret.HoldCoinTknQnt, &ret.ExtnWdrwTcnt, &ret.ExtnWdrwStCd, &extrnChgdt, &bizWltRegId)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MmbWltDtlsInfoInqReqInfo-->dbMmbWltInfo.Row.Scan", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiamngcommon.ME000500001)
		return false, bcnmafiamngcommon.ME000500001, bcnmafiamngcommon.ME000500001Msg, bmlmafiamngwlt.MmbWltDtlsInfoInqReply{}
	}

	// 외부 출금 처리 상태 변경일이 null인 경우 때문에 nullTime으로 분기처리함
	if extrnChgdt.Valid {
		ret.ExtnWdrwStChgdt = extrnChgdt.Time.Format("2006-01-02 15:04:05")
	}

	// 업무 지갑 조회
	var bizWlt dbmlmafiacommon.BizWlt
	dbBizWltInfo := db.Select("wlt_addr, hold_coin_qnt, hold_tkn_qnt").Table("biz_wlt").Where("biz_wlt_reg_id = ?", bizWltRegId).Take(&bizWlt)
	if err := dbBizWltInfo.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MmbWltDtlsInfoInqReqInfo-->dbBizWltInfo.Take", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiamngcommon.ME000500001)
		return false, bcnmafiamngcommon.ME000500001, bcnmafiamngcommon.ME000500001Msg, bmlmafiamngwlt.MmbWltDtlsInfoInqReply{}
	}
	ret.BizWltAddr = bizWlt.WltAddr

	// 코인토큰코드에 따른 분기처리
	switch pMmbWltDtlsInfoInq.CoinTknCd {
	case "BC00200001":
		// ETH
	case "BC00200002":
		// Klaytn
		ret.BizWltHoldCoinTknQnt = bizWlt.HoldCoinQnt.String()
	case "BC00200003":
		// Mafi
		ret.BizWltHoldCoinTknQnt = bizWlt.HoldTknQnt.String()
	}

	return true, "", "", ret
}

// MmbWltInfoSaveReqJob : 회원 지갑 정보 저장 작업
// @Summary : 회원 지갑 정보를 저장한다.
// @Description :
// @Param db *gorm.DB, pMmbWltInfoSave *bmlmafiamngwlt.MmbWltInfoSave
// @Return bool, string, string, string
func MmbWltInfoSaveReqJob(db *gorm.DB, pMmbWltInfoSave *bmlmafiamngwlt.MmbWltInfoSave) (bool, string, string) {

	// 회원정보 조회
	var mmbRegId string
	dbMmbInfo := db.Select("mmb_reg_id").Table("mmb_info").Where("mmb_no = ?", pMmbWltInfoSave.MmbNo).Take(&mmbRegId)
	if err := dbMmbInfo.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MmbWltInfoSaveReqJob-->dbMmbInfo.Take", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiamngcommon.ME000500001)
		return false, bcnmafiamngcommon.ME000500001, bcnmafiamngcommon.ME000500001Msg
	}

	// DB 시간 조회
	srvrTime, _ := utility.GetSrvrTime(db)

	// 출금처리상태변경일을 제대로 기록하기 위해서 기존 출금처리상태코드 값을 가져온다
	var extnWdrwProcStCd string
	dbMmbWltInfo := db.Select("extn_wdrw_proc_st_cd").Table("mmb_wlt").Where("mmb_reg_id = ? AND wlt_addr = ? AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", mmbRegId, pMmbWltInfoSave.WltAddr, pMmbWltInfoSave.BlkchnDvCd, pMmbWltInfoSave.CoinTknCd).Take(&extnWdrwProcStCd)
	if err := dbMmbWltInfo.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MmbWltInfoSaveReqJob-->dbMmbWltInfo.Take", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiamngcommon.ME000500001)
		return false, bcnmafiamngcommon.ME000500001, bcnmafiamngcommon.ME000500001Msg
	}

	// 저장할 지갑 정보
	mmbWlt := dbmlmafiawlt.MmbWlt{
		WltStCd: pMmbWltInfoSave.WltStCd,
		Moddt:   sql.NullTime{Time: srvrTime, Valid: true},
		Modifr:  sql.NullString{String: "", Valid: true},
	}

	// 기존 출금처리상태코드와 저장할 출금처리상태코드를 비교 후 다를 때 저장할 값 입력
	if strings.Compare(extnWdrwProcStCd, pMmbWltInfoSave.ExtnWdrwStCd) != 0 {
		mmbWlt.ExtnWdrwProcStCd = pMmbWltInfoSave.ExtnWdrwStCd
		mmbWlt.ExtnWdrwProcStChgday = sql.NullTime{Time: srvrTime, Valid: true}
	}

	// 회원 지갑 정보 저장
	dbMmbWltUpdates := db.Table("mmb_wlt")
	dbMmbWltUpdates = dbMmbWltUpdates.Where("mmb_reg_id = ? AND wlt_addr = ? AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", mmbRegId, pMmbWltInfoSave.WltAddr, pMmbWltInfoSave.BlkchnDvCd, pMmbWltInfoSave.CoinTknCd)
	dbMmbWltUpdates = dbMmbWltUpdates.Updates(mmbWlt)
	if err := dbMmbWltUpdates.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MmbWltInfoSaveReqJob-->dbMmbWltUpdates.Updates", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiamngcommon.ME000500002)
		return false, bcnmafiamngcommon.ME000500002, bcnmafiamngcommon.ME000500002Msg
	}

	return true, "", ""
}

// MmbWltTrscListInqReqInfo : 회원 지갑 거래 목록 조회 요청 정보
// @Summary : 회원 지갑 거래 목록을 조회한다.
// @Description :
// @Param db *gorm.DB, pMmbWltTrscListInq *bmlmafiamngwlt.MmbWltTrscListInq
// @Return bool, string, string, string, bmlmafiamngwlt.MmbWltTrscListInqReply
func MmbWltTrscListInqReqInfo(db *gorm.DB, pMmbWltTrscListInq *bmlmafiamngwlt.MmbWltTrscListInq) (bool, string, string, bmlmafiamngwlt.MmbWltTrscListInqReply) {
	var ret bmlmafiamngwlt.MmbWltTrscListInqReply

	dbWltTrscInfo := db.Distinct(`
		DATE_FORMAT(mwti.trmsdt, '%Y.%m.%d %T') as trmsdt,
		CASE mwti.coin_tkn_cd
			WHEN "BC00200001" THEN "ETH"
			WHEN "BC00200002" THEN "Klaytn"
			WHEN "BC00200003" THEN "Mafi"
			ELSE ""
		END as coin_tkn_dv_nm,
		CASE mwti.trms_dv_cd
			WHEN "WL00200001" THEN "Coin"
			WHEN "WL00200002" THEN "ERC20"
			ELSE ""
		END as trms_dv_nm,
		CASE mwti.trms_st_cd
			WHEN "WL00300001" THEN "전송중"
			WHEN "WL00300002" THEN "전송완료"
			WHEN "WL00300003" THEN "전송실패"
			WHEN "WL00300004" THEN "전송요청"
			WHEN "WL00300005" THEN "전송취소"
			ELSE ""
		END as trsc_st_nm,
		IFNULL((SELECT nick FROM mmb_info WHERE mmb_reg_id = mwti.wdrw_mmb_reg_id), "") as wdrw_nm,
		IFNULL((SELECT nick FROM mmb_info WHERE mmb_reg_id = mwti.rcv_mmb_reg_id), "") as rcv_nm,
		mwti.trms_coin as trms_coin_qnt,
		mwti.trms_coin_comm as trsc_comm_coin_qnt,
		mwti.trsn_id
	`)

	// 지갑 거래 검색 구분 코드
	switch pMmbWltTrscListInq.WltTrscSrchDvCd {
	case "WL00400001":
		// 출금자명으로 검색
		dbWltTrscInfo = dbWltTrscInfo.Joins("JOIN mmb_wlt mw ON mw.wlt_addr = mwti.wdrw_wlt_addr")
	case "WL00400002":
		dbWltTrscInfo = dbWltTrscInfo.Joins("JOIN mmb_wlt mw ON mw.wlt_addr = mwti.rcv_wlt_addr")
		// 입금자명으로 검색
	default:
		// 구분 코드가 없거나 유효하지 않은 코드일 때는 입금, 출금 모두로 검색
		dbWltTrscInfo = dbWltTrscInfo.Joins("JOIN mmb_wlt mw ON mw.wlt_addr = mwti.wdrw_wlt_addr or mw.wlt_addr = mwti.rcv_wlt_addr")
	}

	// 지갑 거래 검색 검색어
	if strings.Compare(pMmbWltTrscListInq.Srchw, "") != 0 {
		dbWltTrscInfo = dbWltTrscInfo.Joins("JOIN mmb_info mi ON mi.nick = ?", pMmbWltTrscListInq.Srchw)
	}

	dbWltTrscInfo = dbWltTrscInfo.Table("mmb_wlt_trsc_info mwti")

	// 내외부 구분 코드 확인
	if strings.Compare(pMmbWltTrscListInq.TrmsDvSrchInoutDvCd, "") != 0 {
		dbWltTrscInfo = dbWltTrscInfo.Where("inout_dv_cd = ?", pMmbWltTrscListInq.TrmsDvSrchInoutDvCd)
	}

	// 전송 구분 코드
	if strings.Compare(pMmbWltTrscListInq.TrmsDvSrchTrmsDvCd, "") != 0 {
		dbWltTrscInfo = dbWltTrscInfo.Where("trms_dv_cd = ?", pMmbWltTrscListInq.TrmsDvSrchTrmsDvCd)
	}

	// 전송 상태 코드
	if strings.Compare(pMmbWltTrscListInq.TrmsStCd, "") != 0 {
		dbWltTrscInfo = dbWltTrscInfo.Where("trms_st_cd = ?", pMmbWltTrscListInq.TrmsStCd)
	}

	// 전송 시작일과 종료일
	dbWltTrscInfo = dbWltTrscInfo.Where("trmsdt BETWEEN ? AND ?", pMmbWltTrscListInq.TrmsStrdt, pMmbWltTrscListInq.TrmsEnddt)
	dbWltTrscInfo = dbWltTrscInfo.Where("mw.mmb_reg_id = (SELECT mmb_reg_id FROM mmb_info WHERE mmb_no = ?) AND wlt_addr = ?", pMmbWltTrscListInq.MmbNo, pMmbWltTrscListInq.WltAddr)
	dbWltTrscInfo = dbWltTrscInfo.Scopes(utility.MblePaginate(int(pMmbWltTrscListInq.PageNo), int(pMmbWltTrscListInq.Pagerecnum), "trmsdt DESC"))
	rows, err := dbWltTrscInfo.Rows()
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MmbWltTrscListInqReqInfo-->dbWltTrscInfo.Rows", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiamngcommon.ME000500003)
		return false, bcnmafiamngcommon.ME000500003, bcnmafiamngcommon.ME000500003Msg, bmlmafiamngwlt.MmbWltTrscListInqReply{}
	}

	for rows.Next() {
		var trscInfo bmlmafiamngwlt.MmbWltTrsc
		err := rows.Scan(&trscInfo.Trmsdt, &trscInfo.CoinTknDvNm, &trscInfo.TrmsDvNm, &trscInfo.TrscStNm, &trscInfo.WdrwNm, &trscInfo.RcvNm, &trscInfo.TrscCoinQnt, &trscInfo.TrscCommCoinQnt, &trscInfo.TrsnId)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MmbWltTrscListInqReqInfo-->dbWltTrscInfo.Rows.Scan", err.Error())
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiamngcommon.ME000500003)
			return false, bcnmafiamngcommon.ME000500003, bcnmafiamngcommon.ME000500003Msg, bmlmafiamngwlt.MmbWltTrscListInqReply{}
		}

		// 링크 생성
		if strings.Compare(trscInfo.TrsnId, "") != 0 {
			trscInfo.TrsnLnkUrl = `https://scope.klaytn.com/tx/` + trscInfo.TrsnId
		}

		ret.MmbWltTrscList = append(ret.MmbWltTrscList, trscInfo)
	}

	// null반환 방지 코드
	if ret.MmbWltTrscList == nil {
		ret.MmbWltTrscList = make([]bmlmafiamngwlt.MmbWltTrsc, 0)
	}

	return true, "", "", ret
}

// MmbWltDptwdlListInqReqInfo : 회원 지갑 입출금 목록 조회 요청 정보
// @Summary : 회원 지갑 입출금 목록을 조회한다.
// @Description :
// @Param db *gorm.DB, pMmbWltDptwdlListInq *bmlmafiamngwlt.MmbWltDptwdlListInq
// @Return bool, string, string, string, bmlmafiamngwlt.MmbWltDptwdlListInqReply
func MmbWltDptwdlListInqReqInfo(db *gorm.DB, pMmbWltDptwdlListInq *bmlmafiamngwlt.MmbWltDptwdlListInq) (bool, string, string, bmlmafiamngwlt.MmbWltDptwdlListInqReply) {
	var ret bmlmafiamngwlt.MmbWltDptwdlListInqReply

	dbWltTrscInfo := db.Distinct(`
		DATE_FORMAT(mwti.trms_reqdt, '%Y.%m.%d %T') as trms_reqdt,
		DATE_FORMAT(mwti.trmsdt, '%Y.%m.%d %T') as trmsdt,
		mw.extn_wdrw_tcnt,
		CASE mw.extn_wdrw_proc_st_cd
			WHEN "WL00500001" THEN "안전출금대상"
			WHEN "WL00500002" THEN "바로출금가능"
			WHEN "WL00500003" THEN "출금정지"
			ELSE ""
		END as extn_wdrw_st_nm,
		CASE mw.blkchn_dv_cd
			WHEN "BC00100001" THEN "Klaytn"
			WHEN "BC00100002" THEN "Ethereum"
			ELSE ""
		END as blkchn_dv_nm,
		CASE mwti.trms_dv_cd
			WHEN "WL00200001" THEN "Coin"
			WHEN "WL00200002" THEN "ERC20"
			ELSE ""
		END as trms_dv_nm,
		CASE mwti.trms_st_cd
			WHEN "WL00300001" THEN "전송중"
			WHEN "WL00300002" THEN "전송완료"
			WHEN "WL00300003" THEN "전송실패"
			WHEN "WL00300004" THEN "전송요청"
			WHEN "WL00300005" THEN "전송취소"
			ELSE ""
		END as trsc_st_nm,
		IFNULL((SELECT nick FROM mmb_info WHERE mmb_reg_id = mwti.wdrw_mmb_reg_id), "") as wdrw_nm,
		IFNULL((SELECT nick FROM mmb_info WHERE mmb_reg_id = mwti.rcv_mmb_reg_id), "") as rcv_nm,
		mwti.trms_coin as trsc_coin_qnt,
		mwti.trms_coin_comm as trsc_comm_coin_qnt,
		mwti.trsn_id,
		IFNULL((SELECT mmb_no FROM mmb_info WHERE mmb_reg_id = mw.mmb_reg_id), "") as mmb_no,
		mwti.wlt_trsc_no,
		mw.wlt_addr
	`)
	dbWltTrscInfo = dbWltTrscInfo.Table("mmb_wlt_trsc_info mwti")
	dbWltTrscInfo = dbWltTrscInfo.Joins("JOIN mmb_wlt mw ON mw.wlt_addr = mwti.wdrw_wlt_addr or mw.wlt_addr = mwti.rcv_wlt_addr")

	// 지갑 주소 확인
	if strings.Compare(pMmbWltDptwdlListInq.WltAddr, "") != 0 {
		dbWltTrscInfo = dbWltTrscInfo.Where("mw.wlt_addr = ?", pMmbWltDptwdlListInq.WltAddr)
	}

	// 회원명 확인
	if strings.Compare(pMmbWltDptwdlListInq.MmbNm, "") != 0 {
		dbWltTrscInfo = dbWltTrscInfo.Where("mwti.mmb_reg_id = (SELECT mmb_reg_id FROM mmb_info WHERE nick = ?)", pMmbWltDptwdlListInq.MmbNm)
	}

	// 거래(전송) 상태 코드 확인
	if strings.Compare(pMmbWltDptwdlListInq.TrscStCd, "") != 0 {
		dbWltTrscInfo = dbWltTrscInfo.Where("mwti.trms_st_cd = ?", pMmbWltDptwdlListInq.TrscStCd)
	}

	// 블록체인 구분 코드 확인
	if strings.Compare(pMmbWltDptwdlListInq.BlkchnDvCd, "") != 0 {
		dbWltTrscInfo = dbWltTrscInfo.Where("mwti.blkchn_dv_cd = ?", pMmbWltDptwdlListInq.BlkchnDvCd)
	}

	// 입출금 일자 검색 구분 코드 확인
	switch pMmbWltDptwdlListInq.DptwdlDtSrchDvCd {
	case "WL00600001":
		// 전송 요청일
		dbWltTrscInfo = dbWltTrscInfo.Where("mwti.trms_reqdt BETWEEN ? AND ?", pMmbWltDptwdlListInq.DptwdlDtSrchStrdt, pMmbWltDptwdlListInq.DptwdlDtSrchEnddt)
	case "WL00600002":
		// 전송일
		dbWltTrscInfo = dbWltTrscInfo.Where("mwti.trmsdt BETWEEN ? AND ?", pMmbWltDptwdlListInq.DptwdlDtSrchStrdt, pMmbWltDptwdlListInq.DptwdlDtSrchEnddt)
	}

	// 외부 출금 횟수 확인
	if strings.Compare(pMmbWltDptwdlListInq.ExtnWdrwTcnt, "") != 0 {
		dbWltTrscInfo = dbWltTrscInfo.Where("mw.extn_wdrw_tcnt = ?", pMmbWltDptwdlListInq.ExtnWdrwTcnt)
	}

	// 외부 출금 상태 코드 확인
	if strings.Compare(pMmbWltDptwdlListInq.ExtnWdrwStCd, "") != 0 {
		dbWltTrscInfo = dbWltTrscInfo.Where("mw.extn_wdrw_proc_st_cd = ?", pMmbWltDptwdlListInq.ExtnWdrwStCd)
	}

	// 전송 구분 코드 확인
	if strings.Compare(pMmbWltDptwdlListInq.TrmsDvCd, "") != 0 {
		dbWltTrscInfo = dbWltTrscInfo.Where("mwti.trms_dv_cd = ?", pMmbWltDptwdlListInq.TrmsDvCd)
	}

	// 거래 코인 검색 시작 수량
	if strings.Compare(pMmbWltDptwdlListInq.TrscCoinSrchStrQnt, "") != 0 && strings.Compare(pMmbWltDptwdlListInq.TrscCoinSrchEndQnt, "") != 0 {
		// 시작 & 종료 수량이 둘 다 있는 경우
		dbWltTrscInfo = dbWltTrscInfo.Where("trms_coin BETWEEN ? AND ?", pMmbWltDptwdlListInq.TrscCoinSrchStrQnt, pMmbWltDptwdlListInq.TrscCoinSrchEndQnt)
	} else if strings.Compare(pMmbWltDptwdlListInq.TrscCoinSrchStrQnt, "") != 0 && strings.Compare(pMmbWltDptwdlListInq.TrscCoinSrchEndQnt, "") == 0 {
		// 시작 수량만 있는 경우
		dbWltTrscInfo = dbWltTrscInfo.Where("trms_coin >= ?", pMmbWltDptwdlListInq.TrscCoinSrchStrQnt)
	} else if strings.Compare(pMmbWltDptwdlListInq.TrscCoinSrchStrQnt, "") == 0 && strings.Compare(pMmbWltDptwdlListInq.TrscCoinSrchEndQnt, "") != 0 {
		// 종료 수량만 있는 경우
		dbWltTrscInfo = dbWltTrscInfo.Where("trms_coin <= ?", pMmbWltDptwdlListInq.TrscCoinSrchEndQnt)
	}

	// 트랜잭션 ID 확인
	if strings.Compare(pMmbWltDptwdlListInq.TrsnId, "") != 0 {
		dbWltTrscInfo = dbWltTrscInfo.Where("mwti.trsn_id = ?", pMmbWltDptwdlListInq.TrsnId)
	}

	dbWltTrscInfo = dbWltTrscInfo.Scan(&ret.MmbWltDptwdlList)
	if err := dbWltTrscInfo.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MmbWltDptwdlListInqReqInfo-->dbWltTrscInfo.Scan", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiamngcommon.ME000500004)
		return false, bcnmafiamngcommon.ME000500004, bcnmafiamngcommon.ME000500004Msg, bmlmafiamngwlt.MmbWltDptwdlListInqReply{}
	}

	// null반환 방지 코드
	if ret.MmbWltDptwdlList == nil {
		ret.MmbWltDptwdlList = make([]bmlmafiamngwlt.MmbWltDptwd, 0)
	}

	return true, "", "", ret
}

// MmbWltDptwdlDtlsInfoInqReqInfo : 회원 지갑 입출금 상세 정보 조회 요청 정보
// @Summary : 회원 지갑 입출금 상세 정보 목록을 조회한다.
// @Description :
// @Param db *gorm.DB, pMmbWltDptwdlDtlsInfoInq *bmlmafiamngwlt.MmbWltDptwdlDtlsInfoInq
// @Return bool, string, string, string, bmlmafiamngwlt.MmbWltDptwdlDtlsInfoInqReply
func MmbWltDptwdlDtlsInfoInqReqInfo(db *gorm.DB, pMmbWltDptwdlDtlsInfoInq *bmlmafiamngwlt.MmbWltDptwdlDtlsInfoInq) (bool, string, string, bmlmafiamngwlt.MmbWltDptwdlDtlsInfoInqReply) {
	var ret bmlmafiamngwlt.MmbWltDptwdlDtlsInfoInqReply

	dbWltTrscInfo := db.Select(`
		mw.extn_wdrw_tcnt,
		CASE mw.extn_wdrw_proc_st_cd
			WHEN "WL00500001" THEN "안전출금대상"
			WHEN "WL00500002" THEN "바로출금가능"
			WHEN "WL00500003" THEN "출금정지"
			ELSE ""
		END as extn_wdrw_st_nm,
		CASE mw.blkchn_dv_cd
			WHEN "BC00100001" THEN "Klaytn"
			WHEN "BC00100002" THEN "Ethereum"
			ELSE ""
		END as blkchn_dv_nm,
		CASE mwti.trms_dv_cd
			WHEN "WL00200001" THEN "Coin"
			WHEN "WL00200002" THEN "ERC20"
			ELSE ""
		END as trms_dv_nm,
		CASE mwti.trms_st_cd
			WHEN "WL00300001" THEN "전송중"
			WHEN "WL00300002" THEN "전송완료"
			WHEN "WL00300003" THEN "전송실패"
			WHEN "WL00300004" THEN "전송요청"
			WHEN "WL00300005" THEN "전송취소"
			ELSE ""
		END as trsc_st_nm,
		mwti.trms_coin as trsc_coin_qnt,
		mwti.trms_coin_comm as trsc_comm_coin_qnt,
		mw.hold_coin_qnt as hold_coin_tkn_qnt,
		mwti.wdrw_wlt_addr,
		IFNULL((SELECT wlt_nm FROM mmb_wlt WHERE mmb_reg_id = mwti.wdrw_mmb_reg_id AND blkchn_dv_cd = mwti.blkchn_dv_cd AND coin_tkn_cd = mwti.coin_tkn_cd), "") as wdrw_wlt_nm,
		IFNULL((SELECT nick FROM mmb_info WHERE mmb_reg_id = mwti.wdrw_mmb_reg_id), "") as wdrw_mmb_nm,
		mwti.rcv_wlt_addr,
		IFNULL((SELECT wlt_nm FROM mmb_wlt WHERE mmb_reg_id = mwti.rcv_mmb_reg_id AND blkchn_dv_cd = mwti.blkchn_dv_cd AND coin_tkn_cd = mwti.coin_tkn_cd), "") as rcv_wlt_nm,
		IFNULL((SELECT nick FROM mmb_info WHERE mmb_reg_id = mwti.rcv_mmb_reg_id), "") as rcv_mmb_nm,
		trsn_id
	`)

	dbWltTrscInfo = dbWltTrscInfo.Table("mmb_wlt_trsc_info mwti")
	dbWltTrscInfo = dbWltTrscInfo.Joins("JOIN mmb_wlt mw ON mw.mmb_reg_id = mwti.mmb_reg_id")
	dbWltTrscInfo = dbWltTrscInfo.Where("mwti.mmb_reg_id = (SELECT mmb_reg_id FROM mmb_info WHERE mmb_no = ?)", pMmbWltDptwdlDtlsInfoInq.MmbNo)
	dbWltTrscInfo = dbWltTrscInfo.Where("mwti.wlt_trsc_no = ? AND mw.wlt_addr = ? AND mwti.trsn_id = ?", pMmbWltDptwdlDtlsInfoInq.WltTrscNo, pMmbWltDptwdlDtlsInfoInq.WltAddr, pMmbWltDptwdlDtlsInfoInq.TrsnId)
	dbWltTrscInfo = dbWltTrscInfo.Where("mwti.wlt_reg_seq = mw.wlt_reg_seq")
	dbWltTrscInfo = dbWltTrscInfo.Find(&ret)
	if err := dbWltTrscInfo.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MmbWltDptwdlListInqReqInfo-->dbWltTrscInfo.Scan", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiamngcommon.ME000500005)
		return false, bcnmafiamngcommon.ME000500005, bcnmafiamngcommon.ME000500005Msg, bmlmafiamngwlt.MmbWltDptwdlDtlsInfoInqReply{}
	}

	return true, "", "", ret
}
