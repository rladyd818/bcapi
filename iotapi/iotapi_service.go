package iotapi

import (
	bcncommon "bcapi/com/bizconst/common"
	bmliot "bcapi/com/bizmodels/iot"
	"bcapi/com/bizservice/biziotservice"
	"bcapi/database"
	"bcapi/database/dbmodels/common"
	bmlhyperledgerproto "bcapi/lib/hyperledgersdk/proto/iot"
	"bcapi/lib/utility"
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
)

// 패키지 로드시 초기화
func init() {

}

// LogListInq : IoT 로그 목록 조회 요청
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param
// @Success 200 {object}
// @Failure 400 {string}
// @Router
func LogListInq(c *gin.Context) {

	// 요청 정보
	var tmpReq bmliot.SensorLogListSearch

	// json 요청정보 바인딩
	if err := c.BindJSON(&tmpReq); err != nil {
		// 회신
		c.AbortWithStatus(400)
		return
	}
	utility.PrintLog(bcncommon.SystemLogInfo, "HlfDiscoveryTxTest-->tmpReq", tmpReq)

	// 서비스 호출
	resultVal, resultFlag, errCd, errMsg := biziotservice.SenrListInq(tmpReq.StartID, tmpReq.EndID)
	utility.PrintLog(bcncommon.SystemLogInfo, "HlfDiscoveryTxTest-->resultVal", resultVal)

	//sort.Slice(resultVal, func(i, j int) bool {
	//	return resultVal[i].Axis < resultVal[j].Axis
	//})

	utility.PrintLog(bcncommon.SystemLogInfo, "HlfDiscoveryTxTest-->resultVal", resultVal)

	var queryResult []bmliot.QueryResult
	var sensorLogList []bmliot.SensorLogInfo

	err := json.Unmarshal([]byte(resultVal), &queryResult)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogInfo, "HlfDiscoveryTxTest-->err", err)
	}

	for _, queryResultArray := range queryResult {
		var sensorLogInfo bmliot.SensorLogInfo
		tmpR, _ := json.Marshal(queryResultArray.Record)
		err := json.Unmarshal([]byte(tmpR), &sensorLogInfo)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogInfo, "HlfDiscoveryTxTest-->err", err)
		}
		sensorLogList = append(sensorLogList, sensorLogInfo)
	}

	utility.PrintLog(bcncommon.SystemLogInfo, "HlfDiscoveryTxTest-->queryResult", queryResult)

	// 정상 처리 및 오류 정보 회신
	if resultFlag {
		// 정상 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
			bcncommon.CommonResultD:   sensorLogList,
		})
		return
	} else {
		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
		})
		return
	}
}

// LogInfoInq : IoT 로그 정보 조회 요청
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param
// @Success 200 {object}
// @Failure 400 {string}
// @Router
func LogInfoInq(c *gin.Context) {

	// 요청 정보
	var tmpReq bmliot.SensorLogInfoSearch

	// json 요청정보 바인딩
	if err := c.BindJSON(&tmpReq); err != nil {
		// 회신
		c.AbortWithStatus(400)
		return
	}
	utility.PrintLog(bcncommon.SystemLogInfo, "HlfDiscoveryTxTest-->tmpReq", tmpReq)

	// 서비스 호출
	resultVal, resultFlag, errCd, errMsg := biziotservice.SenrInfoInq(tmpReq.ID)
	utility.PrintLog(bcncommon.SystemLogInfo, "HlfDiscoveryTxTest-->resultVal", resultVal)

	var returnSensorLogInfo bmliot.SensorLogInfo

	err := json.Unmarshal([]byte(resultVal), &returnSensorLogInfo)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogInfo, "HlfDiscoveryTxTest-->err", err)
	}

	utility.PrintLog(bcncommon.SystemLogInfo, "HlfDiscoveryTxTest-->test", returnSensorLogInfo)

	// 정상 처리 및 오류 정보 회신
	if resultFlag {
		// 정상 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
			bcncommon.CommonResultD:   returnSensorLogInfo,
		})
		return
	} else {
		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
		})
		return
	}
}

// LogInfoSaveReq : IoT 로그 정보 저장 요청
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param
// @Success 200 {object}
// @Failure 400 {string}
// @Router
func LogInfoSaveReq(c *gin.Context) {

	// 요청 정보
	var tmpReq bmlhyperledgerproto.SensorLogInfo

	// json 요청정보 바인딩
	if err := c.BindJSON(&tmpReq); err != nil {
		// 회신
		c.AbortWithStatus(400)
		return
	}
	utility.PrintLog(bcncommon.SystemLogInfo, "HlfDiscoveryTxTest-->tmpReq", tmpReq)

	// 서비스 호출
	resultVal, resultFlag, errCd, errMsg := biziotservice.SenrInfoSave(tmpReq)

	// 정상 처리 및 오류 정보 회신
	if resultFlag {
		// 정상 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, errCd, errMsg),
		})
		return
	} else {
		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, resultVal.ResultCD, resultVal.ResultMsg),
		})
		return
	}
}

// SenrInfChgReq : IoT 센서 정보 수정 요청
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param
// @Success 200 {object}
// @Failure 400 {string}
// @Router
func SenrInfChgReq(c *gin.Context) {

	// 요청 정보
	var tmpReq bmlhyperledgerproto.SensorLogInfo

	// json 요청정보 바인딩
	if err := c.BindJSON(&tmpReq); err != nil {
		// 회신
		c.AbortWithStatus(400)
		return
	}
	utility.PrintLog(bcncommon.SystemLogInfo, "HlfDiscoveryTxTest-->tmpReq", tmpReq)

	// 서비스 호출
	resultVal, resultFlag, errCd, errMsg := biziotservice.SenrInfoChg(tmpReq)

	// 정상 처리 및 오류 정보 회신
	if resultFlag {
		// 정상 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
			bcncommon.CommonResultD:   resultVal,
		})
		return
	} else {
		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
		})
		return
	}
}

// SenrInfDelReq : IoT 센서 정보 삭제 요청
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param
// @Success 200 {object}
// @Failure 400 {string}
// @Router
func SenrInfDelReq(c *gin.Context) {

	// 요청 정보
	var tmpReq bmliot.SensorLogInfo

	// json 요청정보 바인딩
	if err := c.BindJSON(&tmpReq); err != nil {
		// 회신
		c.AbortWithStatus(400)
		return
	}
	utility.PrintLog(bcncommon.SystemLogInfo, "HlfDiscoveryTxTest-->tmpReq", tmpReq)

	// 서비스 호출
	resultVal, resultFlag, errCd, errMsg := biziotservice.SenrInfoDel(tmpReq.ID)

	// 정상 처리 및 오류 정보 회신
	if resultFlag {
		// 정상 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
			bcncommon.CommonResultD:   resultVal,
		})
		return
	} else {
		// 오류 회신
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
		})
		return
	}
}

// SenrInfChgReq : Gorm 쿼리 로그 테스트
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param
// @Success 200 {object}
// @Failure 400 {string}
// @Router
func DbLogTest(c *gin.Context) {

	var testReq common.TestReq

	if err := c.BindJSON(&testReq); err != nil {
		// 회신
		c.AbortWithStatus(400)
		return
	}

	target := "root:1122qqee@tcp(172.23.102.163:3306)/test?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := database.Initialize(target)
	if err != nil {
		panic(err)
	}

	test := &common.Test{}
	result := db.Select("id", "test_data").Find(&test, "id = ?", testReq.ID)

	if result.Error != nil {
		panic(result.Error)
	}

	c.JSON(http.StatusOK, gin.H{
		"ret": test,
	})
}

type Users struct {
	ID int `gorm:"primaryKey"`
	Name string
	Email string
	Phone string
}

func PaginationTest(c *gin.Context) {
	target := "root:1122qqee@tcp(172.23.102.163:3306)/test?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := database.Initialize(target)
	if err != nil {
		panic(err)
	}

	var pageInfo utility.Pagination
	// 테이블의 전체 데이터 갯수 계산
	db.Table("users").Count(&pageInfo.TotalRows)

	if pagingError := pageInfo.ReadyForPaging(c); pagingError != nil {
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, "1", pagingError.Error()),
		})
		return
	}

	var users []Users
	db.Scopes(utility.Paginate(&pageInfo)).Find(&users)

	if retError := pageInfo.ReadyForReturn(); retError != nil {
		c.JSON(http.StatusOK, gin.H{
			bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, "2", retError.Error()),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
		bcncommon.CommonResultD: users,
		"pageInfo": pageInfo,
	})
}
