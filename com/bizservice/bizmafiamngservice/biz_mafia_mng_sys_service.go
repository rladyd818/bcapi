package bizmafiamngservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiamngcommon "bcapi/com/bizconst/mafiamng/mngcommon"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	bmlmafiamngsys "bcapi/com/bizmodels/mafiamng/mngsys"
	"bcapi/lib/utility"
	"bcapi/lib/utility/page"
	"gorm.io/gorm"
	"strings"
)

func init() {
}

// AdmnListInq : W-MNG-SYS-01-001 관리자 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.BosListReq
// @Return bool, string, string, bmlmafiamngcart.BosListReply
func AdmnListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngsys.AdmnListReq) (bool, string, string, bmlmafiamngsys.AdmnListReply) {
	var (
		resp bmlmafiamngsys.AdmnListReply
	)

	srvrTime, _ := utility.GetSrvrTime(db)

	// 관리자 목록 조회
	d1 := db.Select(`
		ai.admn_no as admn_no,
		ai.admn_nm as admn_nm,
		ai.lgn_id as lgn_id,
		(SELECT cci.com_cd_nm FROM com_cd_info cci WHERE cci.com_cd = ai.admn_st_cd and com_cd_grp_id = 'MG001' and cci.use_yn = "Y") AS admn_st_cd_nm,
		ai.eml as eml,
		ai.cphone_no as cphone_no,
		ai.nrst_condt as nrst_condt
	`)
	d1 = d1.Table(`admn_info ai`)

	if len(pRequest.AdmnNm) > 0 {
		d1.Where(`ai.admn_nm LIKE ?`, "%"+strings.TrimSpace(pRequest.AdmnNm)+"%")
	}

	if len(pRequest.LgnId) > 0 {
		d1.Where(`ai.lgn_id LIKE ?`, "%"+strings.TrimSpace(pRequest.LgnId)+"%")
	}

	if len(pRequest.Eml) > 0 {
		d1.Where(`ai.eml LIKE ?`, "%"+strings.TrimSpace(pRequest.Eml)+"%")
	}

	if len(pRequest.CphoneNo) > 0 {
		d1.Where(`ai.chone_no LIKE ?`, "%"+strings.TrimSpace(pRequest.CphoneNo)+"%")
	}

	if len(pRequest.AdmnStCd) > 0 {
		d1.Where(`ai.admn_st_cd = ?`, "%"+strings.TrimSpace(pRequest.AdmnStCd)+"%")
	}

	// 기간검색구분코드
	if len(pRequest.AdmnTrmSrchDvCd) > 0 {
		switch pRequest.AdmnTrmSrchDvCd {
		case "MG00500001":
			// 기간 검색
			if len(pRequest.Strdt) > 0 && len(pRequest.Enddt) > 0 {
				d1 = d1.Where(`ai.reqdt BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)`, pRequest.Strdt, pRequest.Enddt)
			} else if len(pRequest.Strdt) == 0 || len(pRequest.Enddt) == 0 {
				d1 = d1.Where(`ai.reqdt BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)`, "2022-01-01", srvrTime)
			}
		case "MG00500002":
			// 기간 검색
			if len(pRequest.Strdt) > 0 && len(pRequest.Enddt) > 0 {
				d1 = d1.Where(`ai.moddt BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)`, pRequest.Strdt, pRequest.Enddt)
			} else if len(pRequest.Strdt) == 0 || len(pRequest.Enddt) == 0 {
				d1 = d1.Where(`ai.moddt BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)`, "2022-01-01", srvrTime)
			}
		case "MG00500003":
			// 기간 검색
			if len(pRequest.Strdt) > 0 && len(pRequest.Enddt) > 0 {
				d1 = d1.Where(`ai.nrst_condt BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)`, pRequest.Strdt, pRequest.Enddt)
			} else if len(pRequest.Strdt) == 0 || len(pRequest.Enddt) == 0 {
				d1 = d1.Where(`ai.nrst_condt BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)`, "2022-01-01", srvrTime)
			}
		default:
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "AdmnListInq-->Scan")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205020)
			return false, bcnmafiacommon.E001205020, bcnmafiacommon.E001205020Msg, resp
		}
	}

	err, sp := new(page.SimplyPageInfo).SimplyPagination(d1, pRequest.PageNo, pRequest.Pagerecnum, &resp.AdmnList)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "AdmnListInq-->AdmnList-->Scan", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000700001, err.Error())
		return false, bcnmafiamngcommon.ME000700001, bcnmafiamngcommon.ME000700001Msg, resp
	}

	resp.PageInfo = sp

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.AdmnList == nil {
		resp.AdmnList = make([]bmlmafiamngsys.AdmnList, 0)
	}

	return true, "", "", resp
}

// AdmnDtlsInfoInq : W-MNG-SYS-01-001 관리자 상세 정보 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngcart.BosListReq
// @Return bool, string, string, bmlmafiamngcart.BosListReply
func AdmnDtlsInfoInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngsys.AdmnListReq) (bool, string, string, bmlmafiamngsys.AdmnListReply) {
	var (
		resp bmlmafiamngsys.AdmnListReply
	)

	// 보스 목록 조회(보유 카드 갯수)
	d1 := db.Select(`
		mi.mmb_no as mmb_no,
		mi.nick as nick,
		cc1.com_cd_nm AS mmb_st_cd,
		mi.ntrydt as ntrydt,
		COUNT(CASE WHEN nc.nft_crd_dv_cd = 'NF00100001' THEN 0 ELSE null END) AS s_crd_cnt,
		COUNT(CASE WHEN nc.nft_crd_dv_cd = 'NF00100002' THEN 0 ELSE null END) AS a_crd_cnt
	`)
	d1 = d1.Table(`mmb_info mi`)
	d1 = d1.Joins(`LEFT OUTER JOIN nft_crd nc ON mi.mmb_reg_id = nc.cur_ownr_mmb_reg_id`)
	d1 = d1.Joins(`INNER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB005' AND use_yn = 'Y') cc1 ON cc1.com_cd = mi.mmb_st_cd`)
	//d1 = d1.Where(`mi.ntrydt BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY) AND mi.nick LIKE ?`, pRequest.NtryTrmStrdt, pRequest.NtryTrmEnddt, "%"+strings.TrimSpace(pRequest.Nick)+"%")
	d1 = d1.Order(`mi.ntrydt ASC`)
	d1 = d1.Group(`mi.mmb_no, mi.nick, cc1.com_cd_nm, mi.ntrydt`)

	err, sp := new(page.SimplyPageInfo).SimplyPagination(d1, pRequest.PageNo, pRequest.Pagerecnum, &resp.AdmnList)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "BosListInq-->bosList-->Scan", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000700001, err.Error())
		return false, bcnmafiamngcommon.ME000700001, bcnmafiamngcommon.ME000700001Msg, resp
	}

	resp.PageInfo = sp

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.AdmnList == nil {
		resp.AdmnList = make([]bmlmafiamngsys.AdmnList, 0)
	}

	return true, "", "", resp
}
