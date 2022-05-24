package nftwebapi

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	"bcapi/com/bizservice/biznftservice"
	"bcapi/lib/utility"
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

var (
	s3Info *biznftservice.S3Info
)

func init() {
	config := utility.GetConfig()
	s3Info = &biznftservice.S3Info{
		AwsS3Region:  config.AwsInfoAwsRegion,
		AwsAccessKey: config.AwsInfoAwsAccessKey,
		AwsSecretKey: config.AwsInfoAwsSecretKey,
		BucketName:   config.AwsInfoBucketName[0],
	}
}

func PSUpLoad(c *gin.Context) {
	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		var psInfo bmlcommon.PSFileInfo

		if err := c.BindJSON(&psInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		// 필수데이터 누락시 abort
		if psInfo.FileName == "" || psInfo.UserName == "" {
			c.AbortWithStatus(400)
			return
		}

		_, fileName := filepath.Split(psInfo.FileName)
		key := psInfo.UserName + "/" + fileName

		// COIN 등록
		resultFlag, errCd, errMsg, url := biznftservice.PSUpLoadFile(s3Info, psInfo, key)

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
	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		var psInfo bmlcommon.PSFileInfo

		if err := c.BindJSON(&psInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		// 필수데이터 누락시 abort
		if psInfo.FileName == "" || psInfo.UserName == "" {
			c.AbortWithStatus(400)
			return
		}

		_, fileName := filepath.Split(psInfo.FileName)
		key := psInfo.UserName + "/" + fileName

		// COIN 등록
		resultFlag, errCd, errMsg, url := biznftservice.PSDownLoadFile(s3Info, psInfo, key)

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
