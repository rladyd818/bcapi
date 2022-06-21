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

// BoardInfoInquiry : 정보 조회
// @Summary :
// @Description :
// @Param
// @Return
func BoardInfoInquiry(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafiaboard.BoardInfoInquiryReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// BoardCommentListInquiry : 댓글 목록 조회
// @Summary :
// @Description :
// @Param
// @Return
func BoardCommentListInquiry(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafiaboard.BoardCommentListInquiryReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// BoardTypeInfoInquiry : 유형 정보 조회
// @Summary :
// @Description :
// @Param
// @Return
func BoardTypeInfoInquiry(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafiaboard.BoardTypeInfoInquiryReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// BoardRegRequest : 등록 요청
// @Summary :
// @Description :
// @Param
// @Return
func BoardRegRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafiaboard.BoardRegRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// BoardChangeRequest : 수정 요청
// @Summary :
// @Description :
// @Param
// @Return
func BoardChangeRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafiaboard.BoardChangeRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// BoardDeleteRequest : 삭제 요청
// @Summary :
// @Description :
// @Param
// @Return
func BoardDeleteRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafiaboard.BoardDeleteRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// BoardCommentRegRequest : 댓글 등록 요청
// @Summary :
// @Description :
// @Param
// @Return
func BoardCommentRegRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafiaboard.BoardCommentRegRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// BoardCommentChangeRequest : 댓글 수정 요청
// @Summary :
// @Description :
// @Param
// @Return
func BoardCommentChangeRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafiaboard.BoardCommentChangeRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// BoardCommentDeleteRequest : 댓글 삭제 요청
// @Summary :
// @Description :
// @Param
// @Return
func BoardCommentDeleteRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafiaboard.BoardCommentDeleteRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// BoardCommentDeclarationReasonListInquiry : 댓글 신고 사유 목록 조회
// @Summary :
// @Description :
// @Param
// @Return
func BoardCommentDeclarationReasonListInquiry(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafiaboard.BoardCommentDeclarationReasonListInquiryReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// BoardCommentDeclarationRequest : 댓글 신고 요청
// @Summary :
// @Description :
// @Param
// @Return
func BoardCommentDeclarationRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafiaboard.BoardCommentDeclarationRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// BoardVoteInfoRegRequest : 투표 정보 등록 요청
// @Summary :
// @Description :
// @Param
// @Return
func BoardVoteInfoRegRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafiaboard.BoardVoteInfoRegRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// BoardVoteInfoChangeRequest : 투표 정보 수정 요청
// @Summary :
// @Description :
// @Param
// @Return
func BoardVoteInfoChangeRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafiaboard.BoardVoteInfoChangeRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// BoardVoteItemInfoChangeRequest : 투표 항목 정보 수정 요청
// @Summary :
// @Description :
// @Param
// @Return
func BoardVoteItemInfoChangeRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafiaboard.BoardVoteItemInfoChangeRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// BoardVoteInfoDeleteRequest : 투표 정보 삭제 요청
// @Summary :
// @Description :
// @Param
// @Return
func BoardVoteInfoDeleteRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafiaboard.BoardVoteInfoDeleteRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// BoardVoteInfoInquiry : 투표 정보 조회
// @Summary :
// @Description :
// @Param
// @Return
func BoardVoteInfoInquiry(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafiaboard.BoardVoteInfoInquiryReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// BoardSympatyRegRequest : 공감 등록 요청
// @Summary :
// @Description :
// @Param
// @Return
func BoardSympatyRegRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafiaboard.BoardSympatyRegRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// BoardSympatyDeleteRequest : 공감 삭제 요청
// @Summary :
// @Description :
// @Param
// @Return
func BoardSympatyDeleteRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafiaboard.BoardSympatyDeleteRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// BoardSympatyListInquiry : 공감 목록 조회
// @Summary :
// @Description :
// @Param
// @Return
func BoardSympatyListInquiry(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafiaboard.BoardSympatyListInquiryReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}
