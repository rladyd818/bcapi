package bizmafiamngservice

import (
	bcncommon "bcapi/com/bizconst/common"
	"database/sql"

	// bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiamngcommon "bcapi/com/bizconst/mafiamng/mngcommon"
	// bmlmafiamngcommon "bcapi/com/bizmodels/mafiamng/mngcommon"
	dbmlmafiacommon "bcapi/database/dbmodels/mafia/common"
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
		dbNftCrdInfo = dbNftCrdInfo.Where("hold_coin_qnt BETWEEN 0 AND ?", pMmbWltListInq.HoldCoinSrchStrQnt)
	} else if strings.Compare(pMmbWltListInq.HoldCoinSrchStrQnt, "") == 0 && strings.Compare(pMmbWltListInq.HoldCoinSrchEndQnt, "") != 0 {
		// 종료 수량만 있는 경우
		dbNftCrdInfo = dbNftCrdInfo.Where("hold_coin_qnt BETWEEN 0 AND ?", pMmbWltListInq.HoldCoinSrchEndQnt)
	}

	dbNftCrdInfo = dbNftCrdInfo.Where("regdt BETWEEN ? AND ?", pMmbWltListInq.WltRegdtSrchStrdt, pMmbWltListInq.WltRegdtSrchEnddt)
	dbNftCrdInfo = dbNftCrdInfo.Scopes(utility.MblePaginate(int(pMmbWltListInq.PageNo), int(pMmbWltListInq.Pagerecnum), "regdt DESC"))
	rows, err := dbNftCrdInfo.Rows()
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MmbMgntMafCrdListInqReq-->dbNftCrdInfo.Rows", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiamngcommon.MngE000400001)
		return false, bcnmafiamngcommon.MngE000400001, bcnmafiamngcommon.MngE000400001Msg, bmlmafiamngwlt.MmbWltListInqReply{}
	}

	for rows.Next() {
		var (
			wltInfo  bmlmafiamngwlt.MmbWlt
			mmbRegId string
		)
		err := rows.Scan(&wltInfo.BlkchnDvNm, &wltInfo.CoinTknCd, &wltInfo.WltNm, &wltInfo.HoldCoinTknQnt, &wltInfo.WltStNm, &wltInfo.WltAddr, &wltInfo.WltRegdt, &wltInfo.ExtnWdrwTcnt, &wltInfo.ExtnWdrwStNm, &mmbRegId)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MmbMgntMafCrdListInqReq-->dbNftCrdInfo.Scan", err.Error())
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiamngcommon.MngE000400001)
			return false, bcnmafiamngcommon.MngE000400001, bcnmafiamngcommon.MngE000400001Msg, bmlmafiamngwlt.MmbWltListInqReply{}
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
			utility.PrintLog(bcncommon.SystemLogError, bcnmafiamngcommon.MngE000400001)
			return false, bcnmafiamngcommon.MngE000400001, bcnmafiamngcommon.MngE000400001Msg, bmlmafiamngwlt.MmbWltListInqReply{}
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
		(SELECT nick FROM mmb_info WHERE mmb_no = ?) as nick,
		CASE (SELECT mmb_st_cd FROM mmb_info WHERE mmb_no = ?)
			WHEN "MB00500005" THEN "가입완료"
			WHEN "MB00500006" THEN "정지"
			WHEN "MB00500007" THEN "탈퇴"
			WHEN "MB00500008" THEN "휴면"
			ELSE ""
		END as mmb_st_nm,
		DATE_FORMAT((SELECT ntrydt FROM mmb_info WHERE mmb_no = ?), '%Y.%m.%d %T') as ntrydt,
		CASE blkchn_dv_cd
			WHEN "BC00100001" THEN "Klaytn"
			WHEN "BC00100002" THEN "Ethereum"
			ELSE ""
		END as blkchn_dv_nm,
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
	`, pMmbWltDtlsInfoInq.MmbNo, pMmbWltDtlsInfoInq.MmbNo, pMmbWltDtlsInfoInq.MmbNo)
	dbMmbWltInfo = dbMmbWltInfo.Table("mmb_wlt")
	dbMmbWltInfo = dbMmbWltInfo.Where("wlt_addr = ? AND coin_tkn_cd = ?", pMmbWltDtlsInfoInq.WltAddr, pMmbWltDtlsInfoInq.CoinTknCd)
	row := dbMmbWltInfo.Row()
	if err := row.Err(); err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MmbWltDtlsInfoInqReqInfo-->dbMmbWltInfo.Row", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiamngcommon.MngE000400001)
		return false, bcnmafiamngcommon.MngE000400001, bcnmafiamngcommon.MngE000400001Msg, bmlmafiamngwlt.MmbWltDtlsInfoInqReply{}
	}
	ret.MmbNo = pMmbWltDtlsInfoInq.MmbNo

	var (
		bizWltRegId string
		extrnChgdt  sql.NullTime
	)
	err := row.Scan(&ret.Nick, &ret.MmbStNm, &ret.Ntrydt, &ret.BlkchnDvNm, &ret.CoinTknDvNm, &ret.WltNm, &ret.WltStCd, &ret.WltAddr, &ret.HoldCoinTknQnt, &ret.ExtnWdrwTcnt, &ret.ExtnWdrwStCd, &extrnChgdt, &bizWltRegId)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MmbWltDtlsInfoInqReqInfo-->dbMmbWltInfo.Row.Scan", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiamngcommon.MngE000400001)
		return false, bcnmafiamngcommon.MngE000400001, bcnmafiamngcommon.MngE000400001Msg, bmlmafiamngwlt.MmbWltDtlsInfoInqReply{}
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
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiamngcommon.MngE000400001)
		return false, bcnmafiamngcommon.MngE000400001, bcnmafiamngcommon.MngE000400001Msg, bmlmafiamngwlt.MmbWltDtlsInfoInqReply{}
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
