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
func BoardInfoInquiry(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafiaboard.ReqBoardInfoInquiry) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// BoardCommentListInquiry : 댓글 목록 조회
// @Summary :
// @Description :
// @Param
// @Return
func BoardCommentListInquiry(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafiaboard.ReqBoardCommentListInquiry) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// BoardTypeInfoInquiry : 유형 정보 조회
// @Summary :
// @Description :
// @Param
// @Return
func BoardTypeInfoInquiry(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafiaboard.ReqBoardTypeInfoInquiry) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// BoardRegRequest : 등록 요청
// @Summary :
// @Description :
// @Param
// @Return
func BoardRegRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafiaboard.ReqBoardRegRequest) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// BoardChangeRequest : 수정 요청
// @Summary :
// @Description :
// @Param
// @Return
func BoardChangeRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafiaboard.ReqBoardChangeRequest) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// BoardDeleteRequest : 삭제 요청
// @Summary :
// @Description :
// @Param
// @Return
func BoardDeleteRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafiaboard.ReqBoardDeleteRequest) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// BoardCommentRegRequest : 댓글 등록 요청
// @Summary :
// @Description :
// @Param
// @Return
func BoardCommentRegRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafiaboard.ReqBoardCommentRegRequest) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// BoardCommentChangeRequest : 댓글 수정 요청
// @Summary :
// @Description :
// @Param
// @Return
func BoardCommentChangeRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafiaboard.ReqBoardCommentChangeRequest) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// BoardCommentDeleteRequest : 댓글 삭제 요청
// @Summary :
// @Description :
// @Param
// @Return
func BoardCommentDeleteRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafiaboard.ReqBoardCommentDeleteRequest) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// BoardCommentDeclarationReasonListInquiry : 댓글 신고 사유 목록 조회
// @Summary :
// @Description :
// @Param
// @Return
func BoardCommentDeclarationReasonListInquiry(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafiaboard.ReqBoardCommentDeclarationReasonListInquiry) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// BoardCommentDeclarationRequest : 댓글 신고 요청
// @Summary :
// @Description :
// @Param
// @Return
func BoardCommentDeclarationRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafiaboard.ReqBoardCommentDeclarationRequest) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// BoardVoteInfoRegRequest : 투표 정보 등록 요청
// @Summary :
// @Description :
// @Param
// @Return
func BoardVoteInfoRegRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafiaboard.ReqBoardVoteInfoRegRequest) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// BoardVoteInfoChangeRequest : 투표 정보 수정 요청
// @Summary :
// @Description :
// @Param
// @Return
func BoardVoteInfoChangeRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafiaboard.ReqBoardVoteInfoChangeRequest) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// BoardVoteItemInfoChangeRequest : 투표 항목 정보 수정 요청
// @Summary :
// @Description :
// @Param
// @Return
func BoardVoteItemInfoChangeRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafiaboard.ReqBoardVoteItemInfoChangeRequest) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// BoardVoteInfoDeleteRequest : 투표 정보 삭제 요청
// @Summary :
// @Description :
// @Param
// @Return
func BoardVoteInfoDeleteRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafiaboard.ReqBoardVoteInfoDeleteRequest) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// BoardVoteInfoInquiry : 투표 정보 조회
// @Summary :
// @Description :
// @Param
// @Return
func BoardVoteInfoInquiry(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafiaboard.ReqBoardVoteInfoInquiry) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// BoardSympatyRegRequest : 공감 등록 요청
// @Summary :
// @Description :
// @Param
// @Return
func BoardSympatyRegRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafiaboard.ReqBoardSympatyRegRequest) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// BoardSympatyDeleteRequest : 공감 삭제 요청
// @Summary :
// @Description :
// @Param
// @Return
func BoardSympatyDeleteRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafiaboard.ReqBoardSympatyDeleteRequest) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// BoardSympatyListInquiry : 공감 목록 조회
// @Summary :
// @Description :
// @Param
// @Return
func BoardSympatyListInquiry(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafiaboard.ReqBoardSympatyListInquiry) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}
