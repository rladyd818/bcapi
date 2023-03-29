package bizmafiamngservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	dbmlmafiastk "bcapi/database/dbmodels/mafia/stk"
	"bcapi/lib/utility"
	"database/sql"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"strings"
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
