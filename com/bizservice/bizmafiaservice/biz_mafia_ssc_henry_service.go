package bizmafiaservice

import (
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafiassc "bcapi/com/bizmodels/mafia/ssc"
	"gorm.io/gorm"
)

func init() {
}

// SscrpBrdReg : SSC-01-001 구독 게시판 등록 요청
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo
// @Return reply, bool, string, string
func SscrpBrdReg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiassc.SscrpBrdRegReq) (
	reply bmlmafiassc.SscrpBrdRegReply, yn bool, errCd string, errMsg string) {

	return reply, true, "", ""
}

// SscrpBrdChg : SSC-01-002 구독 게시판 수정 요청
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo
// @Return reply, bool, string, string
func SscrpBrdChg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiassc.SscrpBrdChgReq) (
	reply bmlmafiassc.SscrpBrdChgReply, yn bool, errCd string, errMsg string) {

	return reply, true, "", ""
}

// SscrpBrdDel : SSC-01-003 구독 게시판 삭제 요청
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo
// @Return reply, bool, string, string
func SscrpBrdDel(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiassc.SscrpBrdDelReq) (
	reply bmlmafiassc.SscrpBrdDelReply, yn bool, errCd string, errMsg string) {

	return reply, true, "", ""
}

// SscrpPostInfoInq : "SSC-02-001	구독 게시물 정보 조회"
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo
// @Return reply, bool, string, string
func SscrpPostInfoInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiassc.SscrpPostInfoInqReq) (
	reply bmlmafiassc.SscrpPostInfoInqReply, yn bool, errCd string, errMsg string) {

	return reply, true, "", ""
}

// SscrpPostReg : "SSC-02-002	구독 게시물 등록 요청"
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo
// @Return reply, bool, string, string
func SscrpPostReg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiassc.SscrpPostRegReq) (
	reply bmlmafiassc.SscrpPostRegReply, yn bool, errCd string, errMsg string) {

	return reply, true, "", ""
}

// SscrpPostChg : "SSC-02-003	구독 게시물 수정 요청"
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo
// @Return reply, bool, string, string
func SscrpPostChg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiassc.SscrpPostChgReq) (
	reply bmlmafiassc.SscrpPostChgReply, yn bool, errCd string, errMsg string) {

	return reply, true, "", ""
}

// SscrpPostDel : "SSC-02-004	구독 게시물 삭제 요청"
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo
// @Return reply, bool, string, string
func SscrpPostDel(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiassc.SscrpPostDelReq) (
	reply bmlmafiassc.SscrpPostDelReply, yn bool, errCd string, errMsg string) {

	return reply, true, "", ""
}

// SscrpPostMvg : "SSC-02-005	구독 게시물 이동 요청"
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo
// @Return reply, bool, string, string
func SscrpPostMvg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiassc.SscrpPostMvgReq) (
	reply bmlmafiassc.SscrpPostMvgReply, yn bool, errCd string, errMsg string) {

	return reply, true, "", ""
}

// SscrpPostCpy : "SSC-02-006	구독 게시물 복사 요청"
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo
// @Return reply, bool, string, string
func SscrpPostCpy(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiassc.SscrpPostCpyReq) (
	reply bmlmafiassc.SscrpPostCpyReply, yn bool, errCd string, errMsg string) {

	return reply, true, "", ""
}

// SscrpBltnatclMvgSscrpBrdListInq : SSC-02-007 구독 게시글 이동 구독 게시판 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo
// @Return reply, bool, string, string
func SscrpBltnatclMvgSscrpBrdListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiassc.SscrpBltnatclMvgSscrpBrdListInqReq) (
	reply bmlmafiassc.SscrpBltnatclMvgSscrpBrdListInqReply, yn bool, errCd string, errMsg string) {

	return reply, true, "", ""
}

// SscrpPostCpySscrpBrdListInq : SSC-02-008 구독 게시물 복사 구독 게시판 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo
// @Return reply, bool, string, string
func SscrpPostCpySscrpBrdListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiassc.SscrpPostCpySscrpBrdListInqReq) (
	reply bmlmafiassc.SscrpPostCpySscrpBrdListInqReply, yn bool, errCd string, errMsg string) {

	return reply, true, "", ""
}

// SscrpPostComentListInq : "SSC-03-001	구독 게시물 댓글 목록 조회"
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo
// @Return reply, bool, string, string
func SscrpPostComentListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiassc.SscrpPostComentListInqReq) (
	reply bmlmafiassc.SscrpPostComentListInqReply, yn bool, errCd string, errMsg string) {

	return reply, true, "", ""
}

// SscrpPostComentInfoInq : "SSC-03-002	구독 게시물 댓글 정보 조회"
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo
// @Return reply, bool, string, string
func SscrpPostComentInfoInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiassc.SscrpPostComentInfoInqReq) (
	reply bmlmafiassc.SscrpPostComentInfoInqReply, yn bool, errCd string, errMsg string) {

	return reply, true, "", ""
}
