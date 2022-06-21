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

// NoticemttrsInfoInquiry : 정보 조회
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsInfoInquiry(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafianotice.NoticemttrsInfoInquiryReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// NoticemttrsCommentListInquiry : 댓글 목록 조회
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsCommentListInquiry(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafianotice.NoticemttrsCommentListInquiryReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// NoticemttrsRegRequest : 등록 요청
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsRegRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafianotice.NoticemttrsRegRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// NoticemttrsChangeRequest : 수정 요청
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsChangeRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafianotice.NoticemttrsChangeRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// NoticemttrsDeleteRequest : 삭제 요청
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsDeleteRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafianotice.NoticemttrsDeleteRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// NoticemttrsCommentRegRequest : 댓글 등록 요청
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsCommentRegRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafianotice.NoticemttrsCommentRegRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// NoticemttrsCommentChangeRequest : 댓글 수정 요청
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsCommentChangeRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafianotice.NoticemttrsCommentChangeRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// NoticemttrsCommentDeleteRequest : 댓글 삭제 요청
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsCommentDeleteRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafianotice.NoticemttrsCommentDeleteRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// NoticemttrsVoteInfoRegRequest : 투표 정보 등록 요청
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsVoteInfoRegRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafianotice.NoticemttrsVoteInfoRegRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// NoticemttrsVoteInfoChangeRequest : 투표 정보 수정 요청
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsVoteInfoChangeRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafianotice.NoticemttrsVoteInfoChangeRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// NoticemttrsVoteItemInfoChangeRequest : 투표 항목 정보 수정 요청
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsVoteItemInfoChangeRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafianotice.NoticemttrsVoteItemInfoChangeRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// NoticemttrsVoteInfoDeleteRequest : 투표 정보 삭제 요청
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsVoteInfoDeleteRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafianotice.NoticemttrsVoteInfoDeleteRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// NoticemttrsVoteInfoInquiry : 투표 정보 조회
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsVoteInfoInquiry(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafianotice.NoticemttrsVoteInfoInquiryReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// NoticemttrsSympatyRegRequest : 공감 등록 요청
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsSympatyRegRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafianotice.NoticemttrsSympatyRegRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// NoticemttrsSympatyDeleteRequest : 공감 삭제 요청
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsSympatyDeleteRequest(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafianotice.NoticemttrsSympatyDeleteRequestReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// NoticemttrsSympatyListInquiry : 공감 목록 조회
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsSympatyListInquiry(db *gorm.DB, tokenInfo bmlmafiacommon.WebAppTokenInfo, reqSocCertInfo *bmlmafianotice.NoticemttrsSympatyListInquiryReq) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}
