package iotapi

import (
	"github.com/gin-gonic/gin"
)

// 패키지 로드시 초기화
func init() {

}

// INAPIApplyRoutes : applies router to the gin Engine
func INAPIApplyRoutes(r *gin.RouterGroup) {

	//hyperledger fabric package test
	rgHlfIot := r.Group("v1")
	{
		rgHlfIot.POST("/push", FCMTest)                  //
		rgHlfIot.POST("/getsensrlist", SenrListInq)      //IoT 센서 목록 조회 요청
		rgHlfIot.POST("/getsensrinfo", SenrInfoInq)      //IoT 센서 정보 조회 요청
		rgHlfIot.POST("/setsensrinfo", SenrInfoSaveReq)  //IoT 센서 정보 저장 요청
		rgHlfIot.POST("/setsensrinfochg", SenrInfChgReq) //IoT 센서 정보 수정 요청
		rgHlfIot.POST("/delsensrinfo", SenrInfDelReq)    //IoT 센서 정보 삭제 요청
	}
}
