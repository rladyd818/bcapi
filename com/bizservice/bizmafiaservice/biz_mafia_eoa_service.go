package bizmafiaservice

import (
	bmlmafiaeoa "bcapi/com/bizmodels/mafia/eoa"
	"gorm.io/gorm"
)

func init() {
}

// @Summary : 유니온카드회원전송
// @Description :
// @Param db *gorm.DB, pUninCrdMmbTrmsReqInfo bmlmafiaeoa.UninCrdMmbTrmsReqInfo
// @Return bool, string, string
func UninCrdMmbTrms(db *gorm.DB, pUninCrdMmbTrmsReqInfo bmlmafiaeoa.UninCrdMmbTrmsReqInfo) (bool, string, string) {

	// 인증 토큰 검증

	// Redis 회원 접속 로그 조회 : 회원번호 등록된 정보 조회, 접속시간을 가져와서 전송 시간 차이 계산하여 10분 이내에 전송된 요청이면 오류 발생

	// Redis nft 전송 로그 조회 : sha512(회원번호+nft카드등급코드) 등록된 정보 조회하여 중복된 요청인지 체크, 중복 시 오류 발생

	// 요청된 nft카드등급코드에 해당하는 미사용 유니온 카드 조회

	// nft 거래 정보 생성

	// nft카드에 소유자 설정

	// Redis 회원 접속 로그 없을 시 생성 또는 업데이트

	// Redis nft 전송 로그 없을 시 생성

	return true, "", ""
}
