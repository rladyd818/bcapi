package bizmafiamngservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlmafiamngcommon "bcapi/com/bizmodels/mafiamng/mngcommon"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	bmlmafiamngnft "bcapi/com/bizmodels/mafiamng/mngnft"
	dbmlmafianft "bcapi/database/dbmodels/mafia/nft"
	"bcapi/lib/utility"
	"github.com/gochain/web3"
	"gorm.io/gorm"
)

func init() {
}

// UninCrdMing : 유니온 카드 민팅
// @Summary :
// @Description :
// @Param db *gorm.DB, pCartRegReq *bmlmafiamngcommon.ScrnBascInfoReq
// @Return bmlmafiamngcommon.ScrnBascInfoReply, bool, string, string
func UninCrdMing(db *gorm.DB, pMafCrdMing *bmlmafiamngnft.MafCrdMing, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pClient web3.Client) (bool, string, string) {

	var (
		lrgqNftMingList []dbmlmafianft.LrgqNftMingInfo // 대량NFT민팅목록
	)

	// 민팅 현황 테이블 조회
	d := db.Select("regdt, reg_sqnc, seq, nft_crd_dv_cd, nft_crd_grd_cd, nft_crd_aflt_cd, iss_qnt, iss_cplt_qnt, nft_nm, nft_destn, img_url")
	d = d.Table("lrgq_nft_ming_info")
	d = d.Where("nft_crd_dv_cd = ?", pMafCrdMing.NftCrdDvCd)
	rows, err := d.Scan(&lrgqNftMingList).Rows()
	defer rows.Close()
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "UninCrdMing-->lrgq_nft_ming_info", err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 민팅 현황 테이블 loop
	for rows.Next() {
		var lrgqNftMingInfo dbmlmafianft.LrgqNftMingInfo // 대량NFT민팅정보

		err := db.ScanRows(rows, &lrgqNftMingInfo)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "ScrnBascInfoInq-->comCdGrpInfo", err.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		pMafCrdMing.NftCrdNm = lrgqNftMingInfo.NftNm
		pMafCrdMing.NftCrdDestn = lrgqNftMingInfo.NftDestn
		pMafCrdMing.NftCrdImgUrl = lrgqNftMingInfo.ImgUrl

		// 민팅 서비스 호출
		resultFlag, errCd, errMsg, ret := MafCrdMingReqJob(db, pMafCrdMing, pAdmnInfo, pClient)
		utility.PrintLog(bcncommon.SystemLogDebug, "UninCrdMing-->resultFlag", resultFlag)
		utility.PrintLog(bcncommon.SystemLogDebug, "UninCrdMing-->resultFlag", errCd)
		utility.PrintLog(bcncommon.SystemLogDebug, "UninCrdMing-->resultFlag", errMsg)
		utility.PrintLog(bcncommon.SystemLogDebug, "UninCrdMing-->ret", ret)

		// 민팅된 카드 조회

		// NFT meta data json 파일 생성

		// NFT meta data json 파일 업로드
		//https: //mafiarunc.s3.ap-northeast-2.amazonaws.com/{token_id}.json	//유니온카드
		//https: //mafiarmaf.s3.ap-northeast-2.amazonaws.com/{token_id}.json	//마피아카드

		// 민팅 완료건수 업데이트

	}

	return true, "", ""
}

// MafCrdMing : 마피아 카드 민팅
// @Summary :
// @Description :
// @Param db *gorm.DB, pCartRegReq *bmlmafiamngcommon.ScrnBascInfoReq
// @Return bmlmafiamngcommon.ScrnBascInfoReply, bool, string, string
func MafCrdMing(db *gorm.DB, pCartRegReq *bmlmafiamngcommon.ScrnBascInfoReq) (bmlmafiamngcommon.ScrnBascInfoReply, bool, string, string) {

	var (
		scrnBascInfoReply bmlmafiamngcommon.ScrnBascInfoReply // 회신정보
	)

	// 민팅 현황 테이블 조회

	// 마피아 카드 조합 정책 랜덤 선택

	// 마피아 카드 아이템 별 카테고리 랜덤 선택

	// 랜덤 이미지 코드 해시 생성

	// 마피아 카드 중복 민팅 체크

	// 랜덤 이미지 생성

	// NFT meta data json 파일 생성

	// NFT meta data json 파일 업로드

	// 민팅 서비스 호출

	// 민팅 완료건수 업데이트

	return scrnBascInfoReply, true, "", ""
}
