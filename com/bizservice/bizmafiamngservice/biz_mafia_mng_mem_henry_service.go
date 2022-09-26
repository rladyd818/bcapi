package bizmafiamngservice

import (
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafiamngmem "bcapi/com/bizmodels/mafiamng/mngmem"
	bmlmafiaservice "bcapi/com/bizservice/bizmafiaservice"
	"gorm.io/gorm"
)

func init() {
}

// MmbMgntListInq : W-MNG-MEM-01-001	회원 관리 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiamngmem.MmbMgntListInqReq
// @Return bmlmafiamngmem.MmbMgntListInqReply, bool, string, string
func MmbMgntListInq(db *gorm.DB, pAdmnInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiamngmem.MmbMgntListInqReq) (bmlmafiamngmem.MmbMgntListInqReply, bool, string, string) {
	var (
		reply bmlmafiamngmem.MmbMgntListInqReply

		enc *bmlmafiaservice.ErrNCode
	)

	return reply, false, enc.Code(), enc.Msg()
}

// MmbMgntListExlDnld : W-MNG-MEM-01-002	회원 관리 목록 엑셀 다운로드
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiamngmem.MmbMgntListExlDnldReq
// @Return bmlmafiamngmem.MmbMgntListExlDnldReply, bool, string, string
func MmbMgntListExlDnld(db *gorm.DB, pAdmnInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiamngmem.MmbMgntListExlDnldReq) (bmlmafiamngmem.MmbMgntListExlDnldReply, bool, string, string) {
	var (
		reply bmlmafiamngmem.MmbMgntListExlDnldReply

		enc *bmlmafiaservice.ErrNCode
	)
	return reply, false, enc.Code(), enc.Msg()
}

// MmbMgntMmbDtlsInfoInq : W-MNG-MEM-01-003	회원 관리 회원 상세 정보 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiamngmem.MmbMgntListInqReq
// @Return bmlmafiamngmem.MmbMgntMmbDtlsInfoInqReply, bool, string, string
func MmbMgntMmbDtlsInfoInq(db *gorm.DB, pAdmnInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiamngmem.MmbMgntMmbDtlsInfoInqReq) (bmlmafiamngmem.MmbMgntMmbDtlsInfoInqReply, bool, string, string) {
	var (
		reply bmlmafiamngmem.MmbMgntMmbDtlsInfoInqReply

		enc *bmlmafiaservice.ErrNCode
	)
	return reply, false, enc.Code(), enc.Msg()
}

// MmbMgntMmbInfoSave : W-MNG-MEM-01-004	회원 관리 회원 정보 저장
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiamngmem.MmbMgntMmbInfoSaveReq
// @Return bmlmafiamngmem.MmbMgntMmbInfoSaveReply, bool, string, string
func MmbMgntMmbInfoSave(db *gorm.DB, pAdmnInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiamngmem.MmbMgntMmbInfoSaveReq) (bmlmafiamngmem.MmbMgntMmbInfoSaveReply, bool, string, string) {
	var (
		reply bmlmafiamngmem.MmbMgntMmbInfoSaveReply

		enc *bmlmafiaservice.ErrNCode
	)
	return reply, false, enc.Code(), enc.Msg()
}

// MmbMgntMafCrdListInq : W-MNG-MEM-02-001	회원 관리 마피아 카드 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiamngmem.MmbMgntMafCrdListInqReq
// @Return bmlmafiamngmem.MmbMgntMafCrdListInqReply, bool, string, string
func MmbMgntMafCrdListInq(db *gorm.DB, pAdmnInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiamngmem.MmbMgntMafCrdListInqReq) (bmlmafiamngmem.MmbMgntMafCrdListInqReply, bool, string, string) {
	var (
		reply bmlmafiamngmem.MmbMgntMafCrdListInqReply

		enc *bmlmafiaservice.ErrNCode
	)
	return reply, false, enc.Code(), enc.Msg()
}

// MmbMgntMafCrdTrscListInq : W-MNG-MEM-02-002	회원 관리 마피아 카드 거래 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiamngmem.MmbMgntMafCrdTrscListInqReq
// @Return bmlmafiamngmem.MmbMgntMafCrdTrscListInqReply, bool, string, string
func MmbMgntMafCrdTrscListInq(db *gorm.DB, pAdmnInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiamngmem.MmbMgntMafCrdTrscListInqReq) (bmlmafiamngmem.MmbMgntMafCrdTrscListInqReply, bool, string, string) {
	var (
		reply bmlmafiamngmem.MmbMgntMafCrdTrscListInqReply

		enc *bmlmafiaservice.ErrNCode
	)
	return reply, false, enc.Code(), enc.Msg()
}

// MmbMgntCrdGftTrscListInq : W-MNG-MEM-02-003	회원 관리 마피아 카드 선물 거래 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiamngmem.MmbMgntCrdGftTrscListInqReq
// @Return bmlmafiamngmem.MmbMgntCrdGftTrscListInqReply, bool, string, string
func MmbMgntCrdGftTrscListInq(db *gorm.DB, pAdmnInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiamngmem.MmbMgntCrdGftTrscListInqReq) (bmlmafiamngmem.MmbMgntCrdGftTrscListInqReply, bool, string, string) {
	var (
		reply bmlmafiamngmem.MmbMgntCrdGftTrscListInqReply

		enc *bmlmafiaservice.ErrNCode
	)
	return reply, false, enc.Code(), enc.Msg()
}

// MmbMgntCrdStkHistListInq : W-MNG-MEM-02-004	회원 관리 마피아 카드 스테이킹 이력 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiamngmem.MmbMgntCrdStkHistListInqReq
// @Return bmlmafiamngmem.MmbMgntCrdStkHistListInqReply, bool, string, string
func MmbMgntCrdStkHistListInq(db *gorm.DB, pAdmnInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiamngmem.MmbMgntCrdStkHistListInqReq) (bmlmafiamngmem.MmbMgntCrdStkHistListInqReply, bool, string, string) {
	var (
		reply bmlmafiamngmem.MmbMgntCrdStkHistListInqReply

		enc *bmlmafiaservice.ErrNCode
	)
	return reply, false, enc.Code(), enc.Msg()
}

// MmbMgntCrdStkRwrdListInq : W-MNG-MEM-02-005	회원 관리 마피아 카드 스테이킹 보상 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiamngmem.MmbMgntCrdStkRwrdListInqReq
// @Return bmlmafiamngmem.MmbMgntCrdStkRwrdListInqReply, bool, string, string
func MmbMgntCrdStkRwrdListInq(db *gorm.DB, pAdmnInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiamngmem.MmbMgntCrdStkRwrdListInqReq) (bmlmafiamngmem.MmbMgntCrdStkRwrdListInqReply, bool, string, string) {
	var (
		reply bmlmafiamngmem.MmbMgntCrdStkRwrdListInqReply

		enc *bmlmafiaservice.ErrNCode
	)
	return reply, false, enc.Code(), enc.Msg()
}
