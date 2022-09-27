package bizmafiamngservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiamngcommon "bcapi/com/bizconst/mafiamng/mngcommon"
	dbmlmafianft "bcapi/database/dbmodels/mafia/nft"
	"strings"

	// bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafiamngnft "bcapi/com/bizmodels/mafiamng/mngnft"
	"bcapi/lib/utility"

	"gorm.io/gorm"
)

func init() {
}

// MafCrdListInqReqInfo : 마피아 카드 목록 조회 요청 정보
// @Summary : 마피아 카드 목록을 가져온다.
// @Description :
// @Param db *gorm.DB, pMafCrdListInq *bmlmafiamngnft.MafCrdListInq
// @Return bool, string, string, string, bmlmafiamngnft.MafCrdListInqReply
func MafCrdListInqReqInfo(db *gorm.DB, pMafCrdListInq *bmlmafiamngnft.MafCrdListInq) (bool, string, string, bmlmafiamngnft.MafCrdListInqReply) {
	var ret bmlmafiamngnft.MafCrdListInqReply

	// 닉네임으로 회원 정보 쿼리
	var mmbRegId string
	dbMmbInfo := db.Select("mmb_reg_id").Table("mmb_info").Where("nick = ?", pMafCrdListInq.OwnrNm)
	dbMmbInfo = dbMmbInfo.Limit(1).Find(&mmbRegId)
	if err := dbMmbInfo.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MmbMgntMafCrdListInqReq-->dbMmbInfo.Find", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiamngcommon.MngE000300001, err.Error())
		return false, bcnmafiamngcommon.MngE000300001, bcnmafiamngcommon.MngE000300001Msg, bmlmafiamngnft.MafCrdListInqReply{}
	}

	// 회원이 보유중인 nft카드 정보를 모두 가져옴
	dbNftCrdInfo := db.Select(`
		nft_crd_no, 
		nft_crd_dv_cd,
		CASE nft_crd_dv_cd 
			WHEN 'NF00100001' THEN 'S카드'
			WHEN 'NF00100002' THEN 'A카드'
			WHEN 'NF00100003' THEN '일반 카드'
			WHEN 'NF00100004' THEN '유틸리티 카드'
			WHEN 'NF00100005' THEN '유니온 카드'
			WHEN 'NF00100006' THEN 'NFT 카드'
		END as nft_crd_dv_nm,
		nft_crd_grd_cd,
		CASE nft_crd_grd_cd
			WHEN 'NF00200001' THEN '등급없음'
			WHEN 'NF00200002' THEN 'S등급'
			WHEN 'NF00200011' THEN 'A등급'
			WHEN nft_crd_grd_cd IN('NF00200021', 'NF00200024') THEN '일반'
			WHEN nft_crd_grd_cd IN('NF00200031', 'NF00200033') THEN '유틸리티'
			WHEN nft_crd_grd_cd IN('NF00200041', 'NF00200044') THEN '유니온'
			ELSE ''
		END as nft_crd_grd_nm,
		nft_crd_aflt_cd,
		CASE nft_crd_aflt_cd
			WHEN 'CM00400001' THEN 'Music'
			WHEN 'CM00400002' THEN 'Art'
			WHEN 'CM00400003' THEN 'Fashion'
			WHEN 'CM00400004' THEN 'Influence'
			ELSE ''
		END as nft_crd_aflt_nm,
		nft_crd_nm,
		nft_crd_st_cd,
		CASE nft_crd_st_cd
			WHEN 'NF00300001' THEN '등록'
			WHEN 'NF00300002' THEN '발행완료'
			WHEN 'NF00300003' THEN '판매'
			WHEN 'NF00300004' THEN '보유중'
			WHEN 'NF00300005' THEN '스테이킹중'
			WHEN 'NF00300006' THEN '폐기'
			WHEN 'NF00300007' THEN '거래중지'
			WHEN 'NF00300008' THEN '발행중'
			ELSE ''
		END as nft_crd_st_nm,
		(SELECT nick FROM mmb_info WHERE mmb_reg_id = cur_ownr_mmb_reg_id) as ownr_nm,
		CASE nft_crd_hold_dv_cd
			WHEN 'NF00900001' THEN 'NFT카드구매'
			WHEN 'NF00900002' THEN '선물'
			WHEN 'NF00900003' THEN '언더보스임명'
			WHEN 'NF00900004' THEN '언더보스해임회수'
			ELSE ''
		END as nft_crd_hold_dv_nm,
		utlty_crd_mont_yn as utlty_mont_yn, 
		CASE blkchn_dv_cd
			WHEN 'BC00100001' THEN 'Klaytn'
			WHEN 'BC00100002' THEN 'Ethereum'
			ELSE ''
		END as blkchn_nm
		`)
	dbNftCrdInfo = dbNftCrdInfo.Table("nft_crd")

	// 소유자 확인
	if strings.Compare(mmbRegId, "") != 0 {
		dbNftCrdInfo = dbNftCrdInfo.Where("cur_owner_mmb_reg_id", mmbRegId)
	}

	// 카드 이름 확인
	if strings.Compare(pMafCrdListInq.NftCrdNm, "") != 0 {
		dbNftCrdInfo = dbNftCrdInfo.Where("nft_crd_nm = ?", pMafCrdListInq.NftCrdNm)
	}

	// 카드 상태 코드 확인
	if strings.Compare(pMafCrdListInq.NftCrdStCd, "") != 0 {
		dbNftCrdInfo = dbNftCrdInfo.Where("nft_crd_st_cd", pMafCrdListInq.NftCrdStCd)
	}

	// 카드 구분 코드 확인
	if strings.Compare(pMafCrdListInq.NftCrdDvCd, "") != 0 {
		dbNftCrdInfo = dbNftCrdInfo.Where("nft_crd_dv_cd", pMafCrdListInq.NftCrdDvCd)
	}

	// 카드 등급 코드 확인
	if strings.Compare(pMafCrdListInq.NftCrdGrdCd, "") != 0 {
		dbNftCrdInfo = dbNftCrdInfo.Where("nft_crd_grd_cd", pMafCrdListInq.NftCrdGrdCd)
	}

	// 카드 계열 코드 확인
	if strings.Compare(pMafCrdListInq.NftCrdAfltCd, "") != 0 {
		dbNftCrdInfo = dbNftCrdInfo.Where("nft_crd_aflt_cd", pMafCrdListInq.NftCrdAfltCd)
	}

	// 카드 보유 구분 코드 확인
	if strings.Compare(pMafCrdListInq.NftCrdHoldDvCd, "") != 0 {
		dbNftCrdInfo = dbNftCrdInfo.Where("nft_crd_hold_dv_cd", pMafCrdListInq.NftCrdHoldDvCd)
	}

	dbNftCrdInfo = dbNftCrdInfo.Where("utlty_crd_mont_yn = ?", pMafCrdListInq.UtltyMontYn)

	// 카드 검색일 구분 코드에 따른 분기처리
	switch pMafCrdListInq.NftCrdSrcdyDvCd {
	case "NF01100001":
		dbNftCrdInfo = dbNftCrdInfo.Where("regdt BETWEEN ? AND ?", pMafCrdListInq.NftCrdSrchStrdt, pMafCrdListInq.NftCrdSrchEnddt)
		dbNftCrdInfo = dbNftCrdInfo.Scopes(utility.MblePaginate(int(pMafCrdListInq.PageNo), int(pMafCrdListInq.Pagerecnum), "regdt DESC"))
	case "NF01100002":
		dbNftCrdInfo = dbNftCrdInfo.Where("moddt BETWEEN ? AND ?", pMafCrdListInq.NftCrdSrchStrdt, pMafCrdListInq.NftCrdSrchEnddt)
		dbNftCrdInfo = dbNftCrdInfo.Scopes(utility.MblePaginate(int(pMafCrdListInq.PageNo), int(pMafCrdListInq.Pagerecnum), "moddt DESC"))
	case "NF01100003":
		dbNftCrdInfo = dbNftCrdInfo.Where("utlty_crd_istdt BETWEEN ? AND ?", pMafCrdListInq.NftCrdSrchStrdt, pMafCrdListInq.NftCrdSrchEnddt)
		dbNftCrdInfo = dbNftCrdInfo.Scopes(utility.MblePaginate(int(pMafCrdListInq.PageNo), int(pMafCrdListInq.Pagerecnum), "utlty_crd_istdt DESC"))
	}

	dbNftCrdInfo = dbNftCrdInfo.Scan(&ret.MafCrdList)
	if err := dbNftCrdInfo.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MmbMgntMafCrdListInqReq-->dbNftCrdInfo.Scan", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiamngcommon.MngE000300001, err.Error())
		return false, bcnmafiamngcommon.MngE000300001, bcnmafiamngcommon.MngE000300001Msg, bmlmafiamngnft.MafCrdListInqReply{}
	}

	// null반환 방지 코드
	if ret.MafCrdList == nil {
		ret.MafCrdList = make([]bmlmafiamngnft.MafCrd, 0)
	}

	return true, "", "", ret
}

// MafCrdDtlsInfoInqReqJob : 마피아 카드 상세 정보 조회 요청 작업
// @Summary : 마피아 카드의 상세 정보를 조회한다.
// @Description :
// @Param db *gorm.DB, pMafCrdListInq *bmlmafiamngnft.MafCrdDtlsInfoInq
// @Return bool, string, string, string, bmlmafiamngnft.MafCrdDtlsInfoInqReply
func MafCrdDtlsInfoInqReqJob(db *gorm.DB, pMafCrdDtlsInfoInq *bmlmafiamngnft.MafCrdDtlsInfoInq) (bool, string, string, bmlmafiamngnft.MafCrdDtlsInfoInqReply) {
	var ret bmlmafiamngnft.MafCrdDtlsInfoInqReply

	// 카드 정보 조회
	var nftCrdInfo dbmlmafianft.NftCrd
	dbCrdInfo := db.Select(`
		nft_crd_no,
		nft_crd_dv_cd,
		nft_crd_grd_cd,
		nft_crd_aflt_cd,
		nft_crd_nm,
		nft_crd_st_cd,
		nft_crd_hold_dv_cd,
		nft_crd_destn,
		utlty_crd_mont_yn,
		utlty_crd_istdt,
		utlty_crd_mont_reledt,
		blkchn_dv_cd,
		trsn_id,
		nft_tkn_id,
		cur_ownr_mmb_reg_id,
		smctrt_reg_id,
		biz_wlt_reg_id,
		nft_crd_reg_id
		`)
	dbCrdInfo = dbCrdInfo.Table("nft_crd")
	dbCrdInfo = dbCrdInfo.Where("nft_crd_no = ?", pMafCrdDtlsInfoInq.NftCrdNo)
	dbCrdInfo = dbCrdInfo.Limit(1).Find(&nftCrdInfo)
	if err := dbCrdInfo.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MafCrdDtlsInfoInqReqJob-->dbMmbInfo.Find", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiamngcommon.MngE000300001, err.Error())
		return false, bcnmafiamngcommon.MngE000300001, bcnmafiamngcommon.MngE000300001Msg, bmlmafiamngnft.MafCrdDtlsInfoInqReply{}
	}

	// 소유자명 조회
	dbMmbInfo := db.Select("nick").Table("mmb_info").Where("mmb_reg_id = ?", nftCrdInfo.CurOwnrMmbRegId)
	dbMmbInfo = dbMmbInfo.Limit(1).Find(&ret.OwnrNm)
	if err := dbMmbInfo.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MafCrdDtlsInfoInqReqJob-->dbMmbInfo.Find", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiamngcommon.MngE000300001, err.Error())
		return false, bcnmafiamngcommon.MngE000300001, bcnmafiamngcommon.MngE000300001Msg, bmlmafiamngnft.MafCrdDtlsInfoInqReply{}
	}

	// 스마트컨트랙트 주소 조회
	dbSmctrtInfo := db.Select("IFNULL(smctrt_addr, '')").Table("smctrt_info").Where("smctrt_reg_id = ?", nftCrdInfo.SmctrtRegId)
	dbSmctrtInfo = dbSmctrtInfo.Limit(1).Find(&ret.SmctrtAddr)
	if err := dbSmctrtInfo.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MafCrdDtlsInfoInqReqJob-->dbSmctrtInfo.Find", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiamngcommon.MngE000300001, err.Error())
		return false, bcnmafiamngcommon.MngE000300001, bcnmafiamngcommon.MngE000300001Msg, bmlmafiamngnft.MafCrdDtlsInfoInqReply{}
	}

	// 업무지갑주소 조회
	dbBizWltInfo := db.Select("wlt_addr").Table("biz_wlt").Where("biz_wlt_reg_id = ?", nftCrdInfo.BizWltRegId)
	dbBizWltInfo = dbBizWltInfo.Limit(1).Find(&ret.BizWltAddr)
	if err := dbBizWltInfo.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MafCrdDtlsInfoInqReqJob-->dbBizWltInfo.Find", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiamngcommon.MngE000300001, err.Error())
		return false, bcnmafiamngcommon.MngE000300001, bcnmafiamngcommon.MngE000300001Msg, bmlmafiamngnft.MafCrdDtlsInfoInqReply{}
	}

	// 카드 이미지 경로 조회
	dbNftCrdImgInfo := db.Select("img_logic_path").Table("nft_crd_img").Where("nft_crd_reg_id = ?", nftCrdInfo.NftCrdRegId)
	dbNftCrdImgInfo = dbNftCrdImgInfo.Limit(1).Find(&ret.NftCrdImgUrl)
	if err := dbNftCrdImgInfo.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MafCrdDtlsInfoInqReqJob-->dbNftCrdImgInfo.Find", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiamngcommon.MngE000300001, err.Error())
		return false, bcnmafiamngcommon.MngE000300001, bcnmafiamngcommon.MngE000300001Msg, bmlmafiamngnft.MafCrdDtlsInfoInqReply{}
	}

	ret.NftCrdNo = nftCrdInfo.NftCrdNo
	ret.NftCrdDvCd = nftCrdInfo.NftCrdDvCd
	ret.NftCrdGrdCd = nftCrdInfo.NftCrdGrdCd
	ret.NftCrdAfltCd = nftCrdInfo.NftCrdAfltCd
	ret.NftCrdNm = nftCrdInfo.NftCrdNm
	ret.NftCrdStCd = nftCrdInfo.NftCrdStCd
	ret.NftCrdHoldDvCd = nftCrdInfo.NftCrdHoldDvCd
	ret.NftCrdDestn = nftCrdInfo.NftCrdDestn
	ret.UtltyCrdMontYn = nftCrdInfo.UtltyCrdMontYn
	if nftCrdInfo.UtltyCrdIstdt.Valid {
		ret.UtltyCrdIstdt = nftCrdInfo.UtltyCrdIstdt.Time.String()
	}
	if nftCrdInfo.UtltyCrdMontReledt.Valid {
		ret.UtltyCrdMontReledt = nftCrdInfo.UtltyCrdMontReledt.Time.String()
	}
	ret.BlkchnDvCd = nftCrdInfo.BlkchnDvCd
	ret.TrsnId = nftCrdInfo.TrsnId
	ret.NftTknId = nftCrdInfo.NftTknId

	return true, "", "", ret
}

// MafCrdImgDelReqJob : 마피아 카드 이미지 삭제 요청 작업
// @Summary : 마피아 카드의 이미지 url정보를 삭제한다.
// @Description :
// @Param db *gorm.DB, pMafCrdListInq *bmlmafiamngnft.MafCrdDtlsInfoInq
// @Return bool, string, string, string, bmlmafiamngnft.MafCrdDtlsInfoInqReply
func MafCrdImgDelReqJob(db *gorm.DB, pMafCrdImgDel *bmlmafiamngnft.MafCrdImgDel) (bool, string, string) {

	// nft카드의 등록번호 조회
	var nftCrdRegId string
	dbNftCrdInfo := db.Select("nft_crd_reg_id").Table("nft_crd").Where("nft_crd_no = ?", pMafCrdImgDel.NftCrdNo)
	dbNftCrdInfo = dbNftCrdInfo.Limit(1).Find(&nftCrdRegId)
	if err := dbNftCrdInfo.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MafCrdImgDelReqJob-->dbNftCrdInfo.Find", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiamngcommon.MngE000300001, err.Error())
		return false, bcnmafiamngcommon.MngE000300001, bcnmafiamngcommon.MngE000300001Msg
	}

	// nft카드의 이미지url 데이터 지움
	dbCrdImgInfo := db.Table("nft_crd_img").Where("nft_crd_reg_id = ? AND img_logic_path = ?", nftCrdRegId, pMafCrdImgDel.NftCrdImgUrl).Update("img_logic_path", "")
	if err := dbCrdImgInfo.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MafCrdImgDelReqJob-->dbCrdImgInfo.Update", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiamngcommon.MngE000300001, err.Error())
		return false, bcnmafiamngcommon.MngE000300001, bcnmafiamngcommon.MngE000300001Msg
	} else if dbCrdImgInfo.RowsAffected == 0 {
		utility.PrintLog(bcncommon.SystemLogError, "MafCrdImgDelReqJob-->dbCrdImgInfo.Update result", "업데이트 타겟 데이터가 없습니다.")
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiamngcommon.MngE000300001)
		return false, bcnmafiamngcommon.MngE000300001, bcnmafiamngcommon.MngE000300001Msg
	}

	return true, "", ""
}
