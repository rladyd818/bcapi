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
	"strconv"
)

func init() {
}

// UninCrdMing : 유니온 카드 민팅
// @Summary :
// @Description :
// @Param db *gorm.DB, pCartRegReq *bmlmafiamngcommon.ScrnBascInfoReq
// @Return bmlmafiamngcommon.ScrnBascInfoReply, bool, string, string
func UninCrdMing(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pClient web3.Client) (bool, string, string) {

	var (
		uninCrdMingList []dbmlmafianft.UninCrdMingInfo // 유니온카드민팅정보
		pMafCrdMing     *bmlmafiamngnft.MafCrdMing
	)

	// 민팅 현황 테이블 조회
	d := db.Select("unin_crd_ming_reg_id, nft_crd_dv_cd, nft_crd_grd_cd, nft_crd_aflt_cd, iss_qnt, iss_cplt_qnt, nft_nm, nft_destn")
	d = d.Table("unin_crd_ming_info")
	rows, err := d.Scan(&uninCrdMingList).Rows()
	defer rows.Close()
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "UninCrdMing-->uninCrdMingList", err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 민팅 현황 테이블 loop
	for rows.Next() {
		var uninCrdMingInfo dbmlmafianft.UninCrdMingInfo // 유니온카드민팅정보

		err := db.ScanRows(rows, &uninCrdMingInfo)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "UninCrdMing-->UninCrdMingInfo", err.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		// 완료된 수량 이어서 민팅
		for i := 1; i <= uninCrdMingInfo.IssCpltQnt; i++ {
			var curSeq string
			curSeq = strconv.Itoa(i)
			curLen := 4 - len(curSeq)
			curSeqString := utility.LeftPad2Len(curSeq, "0", curLen)

			pMafCrdMing.NftCrdNm = uninCrdMingInfo.NftCrdDvCd
			pMafCrdMing.NftCrdNm = uninCrdMingInfo.NftCrdGrdCd
			pMafCrdMing.NftCrdNm = uninCrdMingInfo.NftNm
			pMafCrdMing.NftCrdDestn = uninCrdMingInfo.NftDestn
			pMafCrdMing.NftCrdImgUrl = uninCrdMingInfo.ImgFilePfx + curSeqString
			pMafCrdMing.CertKy = uninCrdMingInfo.CertKyPfx + curSeqString

			utility.PrintLog(bcncommon.SystemLogDebug, "UninCrdMing-->pMafCrdMing", pMafCrdMing)

			// 민팅 서비스 호출
			resultFlag, errCd, errMsg, ret := MafCrdMingReqJob(db, pMafCrdMing, pAdmnInfo, pClient)
			utility.PrintLog(bcncommon.SystemLogDebug, "UninCrdMing-->resultFlag", resultFlag)
			utility.PrintLog(bcncommon.SystemLogDebug, "UninCrdMing-->resultFlag", errCd)
			utility.PrintLog(bcncommon.SystemLogDebug, "UninCrdMing-->resultFlag", errMsg)
			utility.PrintLog(bcncommon.SystemLogDebug, "UninCrdMing-->ret", ret)

			// 민팅된 카드 조회

			// NFT meta data json 파일 생성

			// NFT meta data json 파일 업로드
			// https: //mafiarunc.s3.ap-northeast-2.amazonaws.com/{token_id}.json	//유니온카드
			// https: //mafiarmaf.s3.ap-northeast-2.amazonaws.com/{token_id}.json	//마피아카드

			// 민팅 완료건수 업데이트

		}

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
