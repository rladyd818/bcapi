package bizmafiamngservice

import (
	bcncommon "bcapi/com/bizconst/common"
	// bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiamngcommon "bcapi/com/bizconst/mafiamng/mngcommon"
	// bmlmafiamngcommon "bcapi/com/bizmodels/mafiamng/mngcommon"
	// dbmlmafiacommon "bcapi/database/dbmodels/mafia/common"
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
		err := rows.Scan(&wltInfo.BlkchnDvNm, &wltInfo.WltNm, &wltInfo.HoldCoinTknQnt, &wltInfo.WltStNm, &wltInfo.WltAddr, &wltInfo.WltRegdt, &wltInfo.ExtnWdrwTcnt, &wltInfo.ExtnWdrwStNm, &mmbRegId)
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
