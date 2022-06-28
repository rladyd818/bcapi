package bizmafiaservice

import (
	bmlmafiaboard "bcapi/com/bizmodels/mafia/board"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"bcapi/lib/utility"
)

func init() {
}

// BoardInfoInquiry : CART-20-001 정보 조회
// @Summary :
// @Description :
// @Param
// @Return
func BoardInfoInquiry(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafiaboard.BoardInfoInquiryReq) gin.H {
	var rslt gin.H
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// BoardCommentListInquiry : CART-20-002 댓글 목록 조회
// @Summary :
// @Description :
// @Param
// @Return
func BoardCommentListInquiry(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafiaboard.BoardCommentListInquiryReq) gin.H {
	var rslt gin.H
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// BoardTypeInfoInquiry : CART-20-003 유형 정보 조회
// @Summary :
// @Description :
// @Param
// @Return
func BoardTypeInfoInquiry(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafiaboard.BoardTypeInfoInquiryReq) gin.H {
	var rslt gin.H
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// BoardRegRequest : CART-20-004 등록 요청
// @Summary :
// @Description :
// @Param
// @Return
func BoardRegRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafiaboard.BoardRegRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// BoardChangeRequest : CART-20-005 수정 요청
// @Summary :
// @Description :
// @Param
// @Return
func BoardChangeRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafiaboard.BoardChangeRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// BoardDeleteRequest : CART-20-006 삭제 요청
// @Summary :
// @Description :
// @Param
// @Return
func BoardDeleteRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafiaboard.BoardDeleteRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// BoardCommentRegRequest : CART-20-007 댓글 등록 요청
// @Summary :
// @Description :
// @Param
// @Return
func BoardCommentRegRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafiaboard.BoardCommentRegRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// BoardCommentChangeRequest : CART-20-008 댓글 수정 요청
// @Summary :
// @Description :
// @Param
// @Return
func BoardCommentChangeRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafiaboard.BoardCommentChangeRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// BoardCommentDeleteRequest : CART-20-009 댓글 삭제 요청
// @Summary :
// @Description :
// @Param
// @Return
func BoardCommentDeleteRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafiaboard.BoardCommentDeleteRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// BoardCommentDeclarationReasonListInquiry : CART-20-010 댓글 신고 사유 목록 조회
// @Summary :
// @Description :
// @Param
// @Return
func BoardCommentDeclarationReasonListInquiry(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafiaboard.BoardCommentDeclarationReasonListInquiryReq) gin.H {
	var rslt gin.H
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// BoardCommentDeclarationRequest : CART-20-011 댓글 신고 요청
// @Summary :
// @Description :
// @Param
// @Return
func BoardCommentDeclarationRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafiaboard.BoardCommentDeclarationRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// BoardVoteInfoRegRequest : CART-20-012 투표 정보 등록 요청
// @Summary :
// @Description :
// @Param
// @Return
func BoardVoteInfoRegRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafiaboard.BoardVoteInfoRegRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// BoardVoteInfoChangeRequest : CART-20-013 투표 정보 수정 요청
// @Summary :
// @Description :
// @Param
// @Return
func BoardVoteInfoChangeRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafiaboard.BoardVoteInfoChangeRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// BoardVoteItemInfoChangeRequest : CART-20-014 투표 항목 정보 수정 요청
// @Summary :
// @Description :
// @Param
// @Return
func BoardVoteItemInfoChangeRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafiaboard.BoardVoteItemInfoChangeRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// BoardVoteInfoDeleteRequest : CART-20-015 투표 정보 삭제 요청
// @Summary :
// @Description :
// @Param
// @Return
func BoardVoteInfoDeleteRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafiaboard.BoardVoteInfoDeleteRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// BoardVoteInfoInquiry : CART-20-016 투표 정보 조회
// @Summary :
// @Description :
// @Param
// @Return
func BoardVoteInfoInquiry(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafiaboard.BoardVoteInfoInquiryReq) gin.H {
	var rslt gin.H
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// BoardSympatyRegRequest : CART-20-017 공감 등록 요청
// @Summary :
// @Description :
// @Param
// @Return
func BoardSympatyRegRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafiaboard.BoardSympatyRegRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// BoardSympatyDeleteRequest : CART-20-018 공감 삭제 요청
// @Summary :
// @Description :
// @Param
// @Return
func BoardSympatyDeleteRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafiaboard.BoardSympatyDeleteRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}

// BoardSympatyListInquiry : CART-20-019 공감 목록 조회
// @Summary :
// @Description :
// @Param
// @Return
func BoardSympatyListInquiry(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, pSocCertInfo *bmlmafiaboard.BoardSympatyListInquiryReq) gin.H {
	var rslt gin.H
	return utility.ApndD(utility.MakeHResultInfo("", ""), rslt)
}
