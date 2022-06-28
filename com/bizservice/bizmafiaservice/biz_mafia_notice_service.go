package bizmafiaservice

import (
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	bmlmafianotice "bcapi/com/bizmodels/mafia/notice"
	"bcapi/lib/utility"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func init() {
}

// NoticemttrsInfoInquiry : CART-19-001 정보 조회
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsInfoInquiry(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafianotice.NoticemttrsInfoInquiryReq) gin.H {
	var rslt gin.H
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// NoticemttrsCommentListInquiry : CART-19-002 댓글 목록 조회
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsCommentListInquiry(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafianotice.NoticemttrsCommentListInquiryReq) gin.H {
	var rslt gin.H
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// NoticemttrsRegRequest : CART-19-003 등록 요청
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsRegRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafianotice.NoticemttrsRegRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// NoticemttrsChangeRequest : CART-19-004 수정 요청
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsChangeRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafianotice.NoticemttrsChangeRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// NoticemttrsDeleteRequest : CART-19-005 삭제 요청
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsDeleteRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafianotice.NoticemttrsDeleteRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// NoticemttrsCommentRegRequest : CART-19-006 댓글 등록 요청
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsCommentRegRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafianotice.NoticemttrsCommentRegRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// NoticemttrsCommentChangeRequest : CART-19-007 댓글 수정 요청
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsCommentChangeRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafianotice.NoticemttrsCommentChangeRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// NoticemttrsCommentDeleteRequest : CART-19-008 댓글 삭제 요청
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsCommentDeleteRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafianotice.NoticemttrsCommentDeleteRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// NoticemttrsVoteInfoRegRequest : CART-19-009 투표 정보 등록 요청
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsVoteInfoRegRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafianotice.NoticemttrsVoteInfoRegRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// NoticemttrsVoteInfoChangeRequest : CART-19-010 투표 정보 수정 요청
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsVoteInfoChangeRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafianotice.NoticemttrsVoteInfoChangeRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// NoticemttrsVoteItemInfoChangeRequest : CART-19-011 투표 항목 정보 수정 요청
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsVoteItemInfoChangeRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafianotice.NoticemttrsVoteItemInfoChangeRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// NoticemttrsVoteInfoDeleteRequest : CART-19-012 투표 정보 삭제 요청
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsVoteInfoDeleteRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafianotice.NoticemttrsVoteInfoDeleteRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// NoticemttrsVoteInfoInquiry : CART-19-013 투표 정보 조회
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsVoteInfoInquiry(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafianotice.NoticemttrsVoteInfoInquiryReq) gin.H {
	var rslt gin.H
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// NoticemttrsSympatyRegRequest : CART-19-014 공감 등록 요청
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsSympatyRegRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafianotice.NoticemttrsSympatyRegRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// NoticemttrsSympatyDeleteRequest : CART-19-015 공감 삭제 요청
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsSympatyDeleteRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafianotice.NoticemttrsSympatyDeleteRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// NoticemttrsSympatyListInquiry : CART-19-016 공감 목록 조회
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsSympatyListInquiry(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafianotice.NoticemttrsSympatyListInquiryReq) gin.H {
	var rslt gin.H
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}
