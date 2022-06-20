package bizmafiaservice

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"bcapi/lib/utility"
)

func init() {
}

// NoticemttrsInfoInquiry : 정보 조회
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsInfoInquiry(db *gorm.DB) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// NoticemttrsCommentListInquiry : 댓글 목록 조회
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsCommentListInquiry(db *gorm.DB) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// NoticemttrsRegRequest : 등록 요청
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsRegRequest(db *gorm.DB) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// NoticemttrsChangeRequest : 수정 요청
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsChangeRequest(db *gorm.DB) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// NoticemttrsDeleteRequest : 삭제 요청
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsDeleteRequest(db *gorm.DB) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// NoticemttrsCommentRegRequest : 댓글 등록 요청
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsCommentRegRequest(db *gorm.DB) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// NoticemttrsCommentChangeRequest : 댓글 수정 요청
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsCommentChangeRequest(db *gorm.DB) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// NoticemttrsCommentDeleteRequest : 댓글 삭제 요청
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsCommentDeleteRequest(db *gorm.DB) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// NoticemttrsVoteInfoRegRequest : 투표 정보 등록 요청
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsVoteInfoRegRequest(db *gorm.DB) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// NoticemttrsVoteInfoChangeRequest : 투표 정보 수정 요청
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsVoteInfoChangeRequest(db *gorm.DB) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// NoticemttrsVoteItemInfoChangeRequest : 투표 항목 정보 수정 요청
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsVoteItemInfoChangeRequest(db *gorm.DB) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// NoticemttrsVoteInfoDeleteRequest : 투표 정보 삭제 요청
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsVoteInfoDeleteRequest(db *gorm.DB) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// NoticemttrsVoteInfoInquiry : 투표 정보 조회
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsVoteInfoInquiry(db *gorm.DB) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// NoticemttrsSympatyRegRequest : 공감 등록 요청
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsSympatyRegRequest(db *gorm.DB) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// NoticemttrsSympatyDeleteRequest : 공감 삭제 요청
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsSympatyDeleteRequest(db *gorm.DB) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}

// NoticemttrsSympatyListInquiry : 공감 목록 조회
// @Summary :
// @Description :
// @Param
// @Return
func NoticemttrsSympatyListInquiry(db *gorm.DB) gin.H {
	var rslt gin.H
	return utility.ApndH(utility.DfltRspns("", ""), rslt)
}
