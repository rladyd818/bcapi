package nftwebapi

import (
	bcncommon "bcapi/com/bizconst/common"
	"bcapi/com/bizservice/biznftservice"
	"bcapi/lib/utility"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func init() {

}

func PSUpLoad(c *gin.Context) {

	s := &biznftservice.S3Info{
		AwsS3Region:  "ap-northeast-2",
		AwsAccessKey: "AKIARIOFCQYLZG7OEQEF",
		AwsSecretKey: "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",
		BucketName:   "testgajae",
	}

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// COIN 등록
		resultFlag, errCd, errMsg, url, fileName := biznftservice.PSUpLoadFile(s, c)

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, fileName, ""),
				bcncommon.CommonResultD:   url,
			})
			return
		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
			})
			return
		}
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return

	}
}

func PSDownLoad(c *gin.Context) {

	s := &biznftservice.S3Info{
		AwsS3Region:  "ap-northeast-2",
		AwsAccessKey: "AKIARIOFCQYLZG7OEQEF",
		AwsSecretKey: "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",
		BucketName:   "testgajae",
	}

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// COIN 등록
		resultFlag, errCd, errMsg, url := biznftservice.PSDownLoadFile(s, c)

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   url,
			})
			return
		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
			})
			return
		}
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return

	}
}

func UpLoad(c *gin.Context) {

	s := &biznftservice.S3Info{
		AwsS3Region:  "ap-northeast-2",
		AwsAccessKey: "AKIARIOFCQYLZG7OEQEF",
		AwsSecretKey: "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",
		BucketName:   "testgajae",
	}

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// COIN 등록
		resultFlag, errCd, errMsg := biznftservice.AWSUpLoad(s, c)

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
			})
			return
		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
			})
			return
		}
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return

	}
}

func DownLoad(c *gin.Context) {

	s := &biznftservice.S3Info{
		AwsS3Region:  "ap-northeast-2",
		AwsAccessKey: "AKIARIOFCQYLZG7OEQEF",
		AwsSecretKey: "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",
		BucketName:   "testgajae",
	}

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// COIN 등록
		resultFlag, errCd, errMsg := biznftservice.AWSDownLoad(s)

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
			})
			return
		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
			})
			return
		}
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return

	}
}

// CoinPrice : 코인 가격 확인
func CoinPrice(c *gin.Context) {

	db := c.MustGet("db").(*gorm.DB) // db 연결

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// COIN 등록
		resultFlag, errCd, errMsg := biznftservice.CoinReg(db)

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
			})
			return
		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
			})
			return
		}
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return

	}
}
