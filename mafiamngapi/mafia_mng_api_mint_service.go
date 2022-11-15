package mafiamngapi

import (
	"github.com/gin-gonic/gin"
	"github.com/gochain/web3"
	"gorm.io/gorm"
	"net/http"

	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	bmlmafiamngnft "bcapi/com/bizmodels/mafiamng/mngnft"
	"bcapi/com/bizservice/bizmafiamngservice"
	"bcapi/lib/utility"
)

var ()

func init() {
}

//UninCrdMingReq : 유니온 카드 민팅 요청
//@Summary
//@Description
//@Accept  json
//@Produce  json
//@Param db *gorm.DB,
//@Success 200 {object}
//@Failure 400 {string}
func UninCrdMingReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		mafCrdMing := bmlcommon.WrapRequestD{D: new(bmlmafiamngnft.MafCrdMing)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&mafCrdMing); err != nil {
			c.AbortWithStatus(400)
			return
		}

		client := c.MustGet("client").(web3.Client)

		adminInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		// 화면 기존 정보 조회
		resultFlag, errCd, errMsg, ret := bizmafiamngservice.MafCrdMingReqJob(db, mafCrdMing.D.(*bmlmafiamngnft.MafCrdMing), adminInfo, client)

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   ret,
			})
			return
		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
				bcncommon.CommonResultD:   "",
			})
			return
		}
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}
