package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	dbmlmafianft "bcapi/database/dbmodels/mafia/nft"
	"bcapi/lib/utility"
	"gorm.io/gorm"
	"strings"
)

func init() {
}

// CartCaovInfoProc : 카르텔이월정보처리
// @Summary :
// @Description :
// @Param db *gorm.DB, pSaleNftCrdRegId string
// @Return bool, string, string
func CartCaovInfoProc(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pSaleNftCrd dbmlmafianft.SaleNftCrd) (bool, string, string) {
	var (
		caovSaleNftCrd dbmlmafianft.SaleNftCrd
	)

	// 판매NFT카드이월여부확인 -> 전이월실행여부(N), 분할판매여부(Y)
	if strings.Compare(pSaleNftCrd.BefCaovExecYn, "N") == 0 && strings.Compare(pSaleNftCrd.PatSaleYn, "Y") == 0 && len(pSaleNftCrd.CaovSaleNftCrdRegId) > 0 {

		// 이월판매NFT카드등록ID 로 전 판매 NFT 카드 정보 조회
		dSaleNftCrd := db.Select("sale_nft_crd_reg_id, nft_sale_no, nft_crd_dv_cd, nft_crd_grd_cd, sale_nm, sale_strdt, sale_enddt, pat_sale_yn, dc_sale_yn, sale_qnt, sale_cplt_qnt, caov_qnt, bef_caov_qnt, bef_caov_cplt_qnt, bef_caov_exec_yn, caov_sale_nft_crd_reg_id, tot_sale_qnt, nft_nm, nft_destn, sale_st_cd, sale_blkchn_dv_cd, sale_coin_tkn_cd, sale_coin_tkn_qnt, sale_legt_dv_cd, sale_legt_price, sale_img_url, regdt, regr, moddt, modifr")
		dSaleNftCrd = dSaleNftCrd.Table("sale_nft_crd")
		dSaleNftCrd = dSaleNftCrd.Where("sale_nft_crd_reg_id = ?", pSaleNftCrd.CaovSaleNftCrdRegId)
		if err := dSaleNftCrd.Take(&caovSaleNftCrd).Error; err != nil {
			utility.PrintLog(pMmbInfo.SessionToken, pMmbInfo.MmbNo, bcncommon.SystemLogError, "CartCaovInfoProc-->pSaleNftCrd", pSaleNftCrd)
			utility.PrintLog(pMmbInfo.SessionToken, pMmbInfo.MmbNo, bcncommon.SystemLogError, "CartCaovInfoProc-->caovSaleNftCrd", caovSaleNftCrd)
			return false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		// 판매NFT카드등록ID->전이월수량 != 이월판매NFT카드등록ID->이월수량이 같지 않으면 판매NFT카드등록ID->전이월수량, 총판매수량 업데이트
		if pSaleNftCrd.BefCaovQnt != caovSaleNftCrd.CaovQnt {
			// 이월판매NFT카드등록ID->이월수량 이 0 보다 크면 이월판매NFT카드등록ID->이월수량을 판매NFT카드등록ID->전이월수량에 업데이트, 판매NFT카드등록ID->총판매수량 업데이트 (판매수량+전이월수량), 전이월실행여부 'Y' 업데이트
			if caovSaleNftCrd.CaovQnt > 0 {
				srvrTime, _ := utility.GetSrvrTime(db)
				dNftCrd := db.Table("sale_nft_crd").Where("sale_nft_crd_reg_id = ?", pSaleNftCrd.SaleNftCrdRegId).Where("sale_st_cd = 'NF01500004'") // 판매중
				err := dNftCrd.Updates(map[string]interface{}{
					"bef_caov_qnt":     caovSaleNftCrd.CaovQnt,                       // 전이월수량
					"tot_sale_qnt":     pSaleNftCrd.SaleQnt + caovSaleNftCrd.CaovQnt, // 총판매수량
					"bef_caov_exec_yn": "Y",                                          // 전이월실행여부
					"moddt":            srvrTime,                                     // 수정일
					"modifr":           bcncommon.SystemUsr,                          // 수정자
				}).Error
				if err != nil {
					//db.Rollback()
					utility.PrintLog(pMmbInfo.SessionToken, pMmbInfo.MmbNo, bcncommon.SystemLogError, "CartCaovInfoProc-->sale_nft_crd update", err.Error())
					return false, bcncommon.E000100001, bcncommon.E000100001Msg
				}
			}
		} else {
			return true, "", ""
		}
	} else {
		return true, "", ""
	}

	return true, "", ""
}
