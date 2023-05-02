package bizmafiamngservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiamngcommon "bcapi/com/bizconst/mafiamng/mngcommon"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	bmlmafiamngstk "bcapi/com/bizmodels/mafiamng/mngstk"
	dbmlmafiastk "bcapi/database/dbmodels/mafia/stk"
	"bcapi/lib/utility"
	"bcapi/lib/utility/page"
	"database/sql"
	"strings"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

func init() {

}

// UninCrdAutoStk : 유니온 카드 자동 스테이킹
// @Summary :
// @Description :
// @Param db *gorm.DB
// @Return reply result bool, resultCode string, resultMsg string
func UninCrdAutoStk(db *gorm.DB) (bool, string, string) {

	// MmbNftInfo : 회원 NFT 정보
	type MmbNftInfo struct {
		MmbRegId    string `json:"member_reg_id" gorm:"column:mmb_reg_id"`         //회원등록ID
		NftCrdRegId string `json:"nft_card_reg_id" gorm:"column:nft_crd_reg_id"`   //NFT카드등록ID
		BlkchnDvCd  string `json:"blockchain_div_code" gorm:"column:blkchn_dv_cd"` //블록체인구분코드

	}

	var (
		mmbNftList []MmbNftInfo // 회원 NFT 정보

	)

	// 유니온카드 보유 회원 중 스테이킹이 안된 회원 목록 조회
	// 민팅 현황 테이블 조회
	d := db.Select(`
	nc.cur_ownr_mmb_reg_id as mmb_reg_id
	,nc.nft_crd_reg_id
	,nc.blkchn_dv_cd
	`)
	d = d.Table("nft_crd nc")
	d = d.Where(`
				nc.nft_crd_dv_cd = 'NF00100005'
				and nc.nft_crd_st_cd = 'NF00300004'
				and length(nc.cur_ownr_mmb_reg_id) > 0
				and concat(nc.cur_ownr_mmb_reg_id, nc.nft_crd_reg_id) not in (
				select concat(mncsh.mmb_reg_id, mncsh.nft_crd_reg_id) as isnft  
				from mmb_nft_crd_stk_hist mncsh
				where mncsh.nft_crd_stk_st_cd = 'NF00400001'
				)
				and nc.nft_crd_reg_id not in (
						select nft_crd_reg_id
						from mmb_info mi inner join nft_crd nc on mi.mmb_reg_id = nc.cur_ownr_mmb_reg_id
						where mi.mmb_reg_id in ('M202211300716278hhm0','M202211300719318GNj3','M20221130075624gg9W8','M20221209065918LWPWl','M20221130083632KgT6R', 'M20221216044202S9xOm')
						)
	`)
	d = d.Order("nc.cur_ownr_mmb_reg_id")
	rows, err := d.Scan(&mmbNftList).Rows()
	defer func(rows *sql.Rows) {
		err := rows.Close()
		if err != nil {
			return
		}
	}(rows)
	if err != nil {
		utility.PrintLog("", bcncommon.SystemLogError, "UninCrdAutoStk-->mmbNftList", err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 회원 NFT loop
	for rows.Next() {

		tx := db.Begin()
		defer func() {
			if r := recover(); r != nil {
				tx.Rollback()
				utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdMmbTrms-->Transaction rollback", UninCrdAutoStk)
			}
		}()

		var mmbNftInfo MmbNftInfo // 회원 NFT 정보

		err := db.ScanRows(rows, &mmbNftInfo)
		if err != nil {
			utility.PrintLog("", bcncommon.SystemLogError, "UninCrdAutoStk-->mmbNftInfo", err.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		var rwrdDataCnt int64
		dbCheckRwrdHoldStat := db.Select("COUNT(*)")
		dbCheckRwrdHoldStat = dbCheckRwrdHoldStat.Table("mmb_stk_rwrd_hold_stat")
		dbCheckRwrdHoldStat = dbCheckRwrdHoldStat.Where("mmb_reg_id = ? AND coin_tkn_cd = ? AND blkchn_dv_cd = ?", mmbNftInfo.MmbRegId, bcnmafiacommon.CoinTknKlayMafi, mmbNftInfo.BlkchnDvCd)
		dbCheckRwrdHoldStat = dbCheckRwrdHoldStat.Limit(1).Find(&rwrdDataCnt)
		if err := dbCheckRwrdHoldStat.Error; err != nil {
			tx.Rollback()
			utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdAutoStk-->mmb_stk_rwrd_hold_stat count", err.Error())
			return false, bcnmafiacommon.E001000001, bcnmafiacommon.E001000001Msg
		}

		srvrTime, errMsg := utility.GetSrvrTime(db)
		if strings.Compare(errMsg, "") != 0 {
			tx.Rollback()
			utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdAutoStk-->mmb_stk_rwrd_hold_stat GetSrvrTime err", errMsg)
			return false, bcnmafiacommon.E001000001, bcnmafiacommon.E001000001Msg
		}

		// 회원스테이킹보상보유현황 데이터가 없으면 생성
		if rwrdDataCnt == 0 {
			rwrdHoldStatInfo := dbmlmafiastk.MmbStkRwrdHoldStat{
				MmbRegId:    mmbNftInfo.MmbRegId,
				BlkchnDvCd:  mmbNftInfo.BlkchnDvCd,
				CoinTknCd:   bcnmafiacommon.CoinTknKlayMafi,
				TotRwrdQnt:  decimal.Zero,
				TotWitdrQnt: decimal.Zero,
				Regdt:       srvrTime,
			}

			if err := tx.Create(&rwrdHoldStatInfo).Error; err != nil {
				tx.Rollback()
				utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdAutoStk-->rwrdHoldStatInfo Create", err.Error())
				return false, bcnmafiacommon.E001000001, bcnmafiacommon.E001000001Msg
			}
		}

		var regSeq int64
		dbSeqInfo := db.Raw("SELECT fn_get_mmb_nft_crd_stk_hist_seq()").Scan(&regSeq)
		if err := dbSeqInfo.Error; err != nil {
			tx.Rollback()
			utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdAutoStk-->fn_get_mmb_nft_crd_stk_hist_seq", err.Error())
			return false, bcnmafiacommon.E001000001, bcnmafiacommon.E001000001Msg
		}

		stkHist := dbmlmafiastk.MmbNftCrdStkHist{
			MmbRegId:      mmbNftInfo.MmbRegId,
			NftCrdRegId:   mmbNftInfo.NftCrdRegId,
			RegSeq:        regSeq,
			NftCrdStkStCd: "NF00400001",
			StkRegdt:      srvrTime,
			Regdt:         srvrTime,
		}

		dbStkHistInfo := tx.Omit("stk_reledt, moddt").Create(&stkHist)
		if err := dbStkHistInfo.Error; err != nil {
			tx.Rollback()
			utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdAutoStk-->MmbNftCrdStkHist create", err.Error())
			return false, bcnmafiacommon.E001000001, bcnmafiacommon.E001000001Msg
		}

		// 트랜잭션 COMMIT or 오류시 Rollback
		txErr := tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			utility.PrintLog(nil, bcncommon.SystemLogError, "UninCrdAutoStk->Commit Error", txErr.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg
		}
	}

	return true, "", ""
}

// UninCrdStkRwrdWitdrListInqReqInfo : 유니온 카드 스테이킹 보상 인출 목록 조회 요청 정보
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmInfo bmlmafiamnglgn.AdmnInfo, pUninCrdStkRwrdWitdrListInq *bmlmafiamngstk.UninCrdStkRwrdWitdrListInq
// @Return bool, string, string, bmlmafiamngstk.UninCrdStkRwrdWitdrListInqReply
func UninCrdStkRwrdWitdrListInqReqInfo(db *gorm.DB, pAdmInfo bmlmafiamnglgn.AdmnInfo, pUninCrdStkRwrdWitdrListInq *bmlmafiamngstk.UninCrdStkRwrdWitdrListInq) (bool, string, string, bmlmafiamngstk.UninCrdStkRwrdWitdrListInqReply) {
	var ret bmlmafiamngstk.UninCrdStkRwrdWitdrListInqReply

	dbStkInfo := db.Select(`
		mi.nick,
		mi.mmb_no,
		mi.eml,
		mi.cphone_no,
		msrhs.blkchn_dv_cd,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = msrhs.blkchn_dv_cd) as blkchn_dv_nm,
		msrhs.coin_tkn_cd,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = msrhs.coin_tkn_cd) as coin_tkn_nm,
		msrhs.tot_rwrd_qnt,
		msrhs.tot_witdr_qnt,
		msrhs.tot_rwrd_qnt - msrhs.tot_witdr_qnt as witdr_posb_qnt
	`)
	dbStkInfo = dbStkInfo.Table("mmb_stk_rwrd_hold_stat msrhs")
	dbStkInfo = dbStkInfo.Joins("LEFT OUTER JOIN mmb_info mi ON mi.mmb_reg_id = msrhs.mmb_reg_id")

	// 닉네임 확인
	if strings.Compare(pUninCrdStkRwrdWitdrListInq.Nick, "") != 0 {
		dbStkInfo = dbStkInfo.Where("mi.nick LIKE ?", "%"+pUninCrdStkRwrdWitdrListInq.Nick+"%")
	}

	// 회원번호 확인
	if strings.Compare(pUninCrdStkRwrdWitdrListInq.MmbNo, "") != 0 {
		dbStkInfo = dbStkInfo.Where("mi.mmb_no LIKE ?", "%"+pUninCrdStkRwrdWitdrListInq.MmbNo+"%")
	}

	// 이메일 확인
	if strings.Compare(pUninCrdStkRwrdWitdrListInq.Eml, "") != 0 {
		dbStkInfo = dbStkInfo.Where("mi.eml LIKE ?", "%"+pUninCrdStkRwrdWitdrListInq.Eml+"%")
	}

	// 휴대폰번호 확인
	if strings.Compare(pUninCrdStkRwrdWitdrListInq.CphoneNo, "") != 0 {
		dbStkInfo = dbStkInfo.Where("mi.cphone_no LIKE ?", "%"+pUninCrdStkRwrdWitdrListInq.CphoneNo+"%")
	}

	// 인출검색 시작 수량
	if strings.Compare(pUninCrdStkRwrdWitdrListInq.WitdrSrchStrQnt, "") != 0 && strings.Compare(pUninCrdStkRwrdWitdrListInq.WitdrSrchEndQnt, "") != 0 {
		// 시작 & 종료 수량이 둘 다 있는 경우
		dbStkInfo = dbStkInfo.Where("tot_witdr_qnt BETWEEN ? AND ?", pUninCrdStkRwrdWitdrListInq.WitdrSrchStrQnt, pUninCrdStkRwrdWitdrListInq.WitdrSrchEndQnt)
	} else if strings.Compare(pUninCrdStkRwrdWitdrListInq.WitdrSrchStrQnt, "") != 0 && strings.Compare(pUninCrdStkRwrdWitdrListInq.WitdrSrchEndQnt, "") == 0 {
		// 시작 수량만 있는 경우
		dbStkInfo = dbStkInfo.Where("tot_witdr_qnt >= ?", pUninCrdStkRwrdWitdrListInq.WitdrSrchStrQnt)
	} else if strings.Compare(pUninCrdStkRwrdWitdrListInq.WitdrSrchStrQnt, "") == 0 && strings.Compare(pUninCrdStkRwrdWitdrListInq.WitdrSrchEndQnt, "") != 0 {
		// 종료 수량만 있는 경우
		dbStkInfo = dbStkInfo.Where("tot_witdr_qnt <= ?", pUninCrdStkRwrdWitdrListInq.WitdrSrchEndQnt)
	}

	// 인출가능검색 시작 수량
	if strings.Compare(pUninCrdStkRwrdWitdrListInq.WitdrPosbSrchStrQnt, "") != 0 && strings.Compare(pUninCrdStkRwrdWitdrListInq.WitdrPosbSrchEndQnt, "") != 0 {
		// 시작 & 종료 수량이 둘 다 있는 경우
		dbStkInfo = dbStkInfo.Where("tot_rwrd_qnt - tot_witdr_qnt BETWEEN ? AND ?", pUninCrdStkRwrdWitdrListInq.WitdrPosbSrchStrQnt, pUninCrdStkRwrdWitdrListInq.WitdrPosbSrchEndQnt)
	} else if strings.Compare(pUninCrdStkRwrdWitdrListInq.WitdrPosbSrchStrQnt, "") != 0 && strings.Compare(pUninCrdStkRwrdWitdrListInq.WitdrPosbSrchEndQnt, "") == 0 {
		// 시작 수량만 있는 경우
		dbStkInfo = dbStkInfo.Where("tot_rwrd_qnt - tot_witdr_qnt >= ?", pUninCrdStkRwrdWitdrListInq.WitdrPosbSrchStrQnt)
	} else if strings.Compare(pUninCrdStkRwrdWitdrListInq.WitdrPosbSrchStrQnt, "") == 0 && strings.Compare(pUninCrdStkRwrdWitdrListInq.WitdrPosbSrchEndQnt, "") != 0 {
		// 종료 수량만 있는 경우
		dbStkInfo = dbStkInfo.Where("tot_rwrd_qnt - tot_witdr_qnt <= ?", pUninCrdStkRwrdWitdrListInq.WitdrPosbSrchEndQnt)
	}

	// 보상검색 시작 수량
	if strings.Compare(pUninCrdStkRwrdWitdrListInq.RwrdSrchStrQnt, "") != 0 && strings.Compare(pUninCrdStkRwrdWitdrListInq.RwrdSrchEndQnt, "") != 0 {
		// 시작 & 종료 수량이 둘 다 있는 경우
		dbStkInfo = dbStkInfo.Where("tot_rwrd_qnt BETWEEN ? AND ?", pUninCrdStkRwrdWitdrListInq.RwrdSrchStrQnt, pUninCrdStkRwrdWitdrListInq.RwrdSrchEndQnt)
	} else if strings.Compare(pUninCrdStkRwrdWitdrListInq.RwrdSrchStrQnt, "") != 0 && strings.Compare(pUninCrdStkRwrdWitdrListInq.RwrdSrchEndQnt, "") == 0 {
		// 시작 수량만 있는 경우
		dbStkInfo = dbStkInfo.Where("tot_rwrd_qnt >= ?", pUninCrdStkRwrdWitdrListInq.RwrdSrchStrQnt)
	} else if strings.Compare(pUninCrdStkRwrdWitdrListInq.RwrdSrchStrQnt, "") == 0 && strings.Compare(pUninCrdStkRwrdWitdrListInq.RwrdSrchEndQnt, "") != 0 {
		// 종료 수량만 있는 경우
		dbStkInfo = dbStkInfo.Where("tot_rwrd_qnt <= ?", pUninCrdStkRwrdWitdrListInq.RwrdSrchEndQnt)
	}

	dbStkInfo = dbStkInfo.Order("regdt DESC")
	err, sp := new(page.SimplyPageInfo).SimplyPagination(dbStkInfo, pUninCrdStkRwrdWitdrListInq.PageNo, pUninCrdStkRwrdWitdrListInq.Pagerecnum, &ret.StkRwrdWitdrList)
	if err != nil {
		utility.PrintLog(pAdmInfo, bcncommon.SystemLogError, "UninCrdStkRwrdWitdrListInqReqInfo-->SimplyPagination")
		utility.PrintLog(pAdmInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500001, err.Error())
		return false, bcnmafiamngcommon.ME000500001, bcnmafiamngcommon.ME000500001Msg, bmlmafiamngstk.UninCrdStkRwrdWitdrListInqReply{}
	}

	ret.PageInfo = sp

	// null반환 방지 코드
	if ret.StkRwrdWitdrList == nil {
		ret.StkRwrdWitdrList = make([]bmlmafiamngstk.StkRwrdWitdr, 0)
	}

	return true, "", "", ret
}

// StkRwrdHistListInqReqInfo : 스테이킹 보상 이력 목록 조회 요청 정보
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmInfo bmlmafiamnglgn.AdmnInfo, pStkRwrdHistListInq *bmlmafiamngstk.StkRwrdHistListInq
// @Return bool, string, string, bmlmafiamngstk.StkRwrdHistListInqReply
func StkRwrdHistListInqReqInfo(db *gorm.DB, pAdmInfo bmlmafiamnglgn.AdmnInfo, pStkRwrdHistListInq *bmlmafiamngstk.StkRwrdHistListInq) (bool, string, string, bmlmafiamngstk.StkRwrdHistListInqReply) {
	var ret bmlmafiamngstk.StkRwrdHistListInqReply

	// 총보상수량
	dbTotRwrdQnt := db.Select("msrhs.tot_rwrd_qnt")
	dbTotRwrdQnt = dbTotRwrdQnt.Table("mmb_stk_rwrd_hold_stat msrhs")
	dbTotRwrdQnt = dbTotRwrdQnt.Joins("JOIN mmb_info mi ON mi.mmb_reg_id = msrhs.mmb_reg_id")
	dbTotRwrdQnt = dbTotRwrdQnt.Where("mi.mmb_no = ? AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", pStkRwrdHistListInq.MmbNo, pStkRwrdHistListInq.BlkchnDvCd, pStkRwrdHistListInq.CoinTknCd)
	dbTotRwrdQnt = dbTotRwrdQnt.Take(&ret.TotRwrdQnt)
	if err := dbTotRwrdQnt.Error; err != nil {
		utility.PrintLog(pAdmInfo, bcncommon.SystemLogError, "StkRwrdHistListInqReqInfo-->dbTotRwrdQnt.Take")
		utility.PrintLog(pAdmInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500001, err.Error())
		return false, bcnmafiamngcommon.ME000500001, bcnmafiamngcommon.ME000500001Msg, bmlmafiamngstk.StkRwrdHistListInqReply{}
	}

	// 스테이킹 보상 이력 목록
	dbStkHistInfo := db.Select(`
		nc.nft_crd_no,
		DATE_FORMAT(mncsr.paym_cpldt, '%Y-%m-%d %H:%i') as paym_cpldt,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = mncsr.rwrd_blkchn_dv_cd) as blkchn_dv_nm,
		mncsr.rwrd_coin_qnt as paym_coin_tkn_qnt
	`)
	dbStkHistInfo = dbStkHistInfo.Table("mmb_nft_crd_stk_rwrd mncsr")
	dbStkHistInfo = dbStkHistInfo.Joins("JOIN mmb_info mi ON mi.mmb_reg_id = mncsr.mmb_reg_id")
	dbStkHistInfo = dbStkHistInfo.Joins("JOIN nft_crd nc ON nc.nft_crd_reg_id = mncsr.nft_crd_reg_id")
	dbStkHistInfo = dbStkHistInfo.Where("mi.mmb_no = ? AND mncsr.rwrd_blkchn_dv_cd = ? AND mncsr.rwrd_coin_tkn_cd = ? AND nc.nft_crd_dv_cd = 'NF00100005'", pStkRwrdHistListInq.MmbNo, pStkRwrdHistListInq.BlkchnDvCd, pStkRwrdHistListInq.CoinTknCd)
	dbStkHistInfo = dbStkHistInfo.Order("mncsr.regdt DESC")
	err, sp := new(page.SimplyPageInfo).SimplyPagination(dbStkHistInfo, pStkRwrdHistListInq.PageNo, pStkRwrdHistListInq.Pagerecnum, &ret.StkRwrdHistList)
	if err != nil {
		utility.PrintLog(pAdmInfo, bcncommon.SystemLogError, "StkRwrdHistListInqReqInfo-->SimplyPagination")
		utility.PrintLog(pAdmInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500001, err.Error())
		return false, bcnmafiamngcommon.ME000500001, bcnmafiamngcommon.ME000500001Msg, bmlmafiamngstk.StkRwrdHistListInqReply{}
	}

	ret.PageInfo = sp

	// null반환 방지 코드
	if ret.StkRwrdHistList == nil {
		ret.StkRwrdHistList = make([]bmlmafiamngstk.StkRwrdHist, 0)
	}

	return true, "", "", ret
}

// StkWitdrHistListInqReqInfo : 스테이킹 인출 이력 목록 조회 요청 정보
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmInfo bmlmafiamnglgn.AdmnInfo, pStkWitdrHistListInq *bmlmafiamngstk.StkWitdrHistListInq
// @Return bool, string, string, bmlmafiamngstk.StkWitdrHistListInqReply
func StkWitdrHistListInqReqInfo(db *gorm.DB, pAdmInfo bmlmafiamnglgn.AdmnInfo, pStkWitdrHistListInq *bmlmafiamngstk.StkWitdrHistListInq) (bool, string, string, bmlmafiamngstk.StkWitdrHistListInqReply) {
	var ret bmlmafiamngstk.StkWitdrHistListInqReply

	// 총 인출 수량
	dbTotWitdrQnt := db.Select("msrhs.tot_witdr_qnt")
	dbTotWitdrQnt = dbTotWitdrQnt.Table("mmb_stk_rwrd_hold_stat msrhs")
	dbTotWitdrQnt = dbTotWitdrQnt.Joins("JOIN mmb_info mi ON mi.mmb_reg_id = msrhs.mmb_reg_id")
	dbTotWitdrQnt = dbTotWitdrQnt.Where("mi.mmb_no = ? AND blkchn_dv_cd = ? AND coin_tkn_cd = ?", pStkWitdrHistListInq.MmbNo, pStkWitdrHistListInq.BlkchnDvCd, pStkWitdrHistListInq.CoinTknCd)
	dbTotWitdrQnt = dbTotWitdrQnt.Take(&ret.TotWitdrQnt)
	if err := dbTotWitdrQnt.Error; err != nil {
		utility.PrintLog(pAdmInfo, bcncommon.SystemLogError, "StkWitdrHistListInqReqInfo-->dbTotWitdrQnt.Take")
		utility.PrintLog(pAdmInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500001, err.Error())
		return false, bcnmafiamngcommon.ME000500001, bcnmafiamngcommon.ME000500001Msg, bmlmafiamngstk.StkWitdrHistListInqReply{}
	}

	// 스테이킹 인출 이력 목록
	dbStkWdrwInfo := db.Select(`
		DATE_FORMAT(witdr_reqdt, '%Y-%m-%d %H:%i') as witdr_reqdt,
		DATE_FORMAT(witdr_cpldt, '%Y-%m-%d %H:%i') as witdr_cpldt,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = stk_rwrd_witdr_st_cd) as witdr_st_nm,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = blkchn_dv_cd) as blkchn_dv_nm,
		witdr_coin_tkn_qnt as paym_coin_tkn_qnt
	`)
	dbStkWdrwInfo = dbStkWdrwInfo.Table("mmb_stk_rwrd_witdr msrw")
	dbStkWdrwInfo = dbStkWdrwInfo.Joins("JOIN mmb_info mi ON mi.mmb_reg_id = msrw.mmb_reg_id")
	dbStkWdrwInfo = dbStkWdrwInfo.Where("mi.mmb_no = ? AND msrw.blkchn_dv_cd = ? AND msrw.coin_tkn_cd = ?", pStkWitdrHistListInq.MmbNo, pStkWitdrHistListInq.BlkchnDvCd, pStkWitdrHistListInq.CoinTknCd)
	dbStkWdrwInfo = dbStkWdrwInfo.Order("witdr_reqdt DESC")
	err, sp := new(page.SimplyPageInfo).SimplyPagination(dbStkWdrwInfo, pStkWitdrHistListInq.PageNo, pStkWitdrHistListInq.Pagerecnum, &ret.StkWitdrHistList)
	if err != nil {
		utility.PrintLog(pAdmInfo, bcncommon.SystemLogError, "StkWitdrHistListInqReqInfo-->SimplyPagination")
		utility.PrintLog(pAdmInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500001, err.Error())
		return false, bcnmafiamngcommon.ME000500001, bcnmafiamngcommon.ME000500001Msg, bmlmafiamngstk.StkWitdrHistListInqReply{}
	}

	ret.PageInfo = sp

	// null반환 방지 코드
	if ret.StkWitdrHistList == nil {
		ret.StkWitdrHistList = make([]bmlmafiamngstk.StkWitdrHist, 0)
	}

	return true, "", "", ret
}
