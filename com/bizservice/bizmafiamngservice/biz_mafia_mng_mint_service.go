package bizmafiamngservice

import (
	bmlmafiamngcommon "bcapi/com/bizmodels/mafiamng/mngcommon"
	"gorm.io/gorm"
)

func init() {
}

// UninCrdMing : 유니온 카드 민팅
// @Summary :
// @Description :
// @Param db *gorm.DB, pCartRegReq *bmlmafiamngcommon.ScrnBascInfoReq
// @Return bmlmafiamngcommon.ScrnBascInfoReply, bool, string, string
func UninCrdMing(db *gorm.DB, pCartRegReq *bmlmafiamngcommon.ScrnBascInfoReq) (bmlmafiamngcommon.ScrnBascInfoReply, bool, string, string) {

	var (
		scrnBascInfoReply bmlmafiamngcommon.ScrnBascInfoReply // 회신정보
	)

	// 민팅 현황 테이블 조회

	// NFT meta data json 파일 생성

	// NFT meta data json 파일 업로드

	// 민팅 서비스 호출

	// 민팅 완료건수 업데이트

	return scrnBascInfoReply, true, "", ""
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
