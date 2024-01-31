package mafiaapi

import (
	_ "bcapi/app"
	"bcapi/com/bizconst/mafia/cart"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	"bcapi/database"
	"bytes"
	"encoding/base64"
	"io"
	"net/http"
	"path"
	"path/filepath"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/ethereum/go-ethereum/ethclient"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	"bcapi/com/bizservice/bizcomservice"
	"bcapi/com/bizservice/bizmafiaservice"
	"bcapi/lib/utility"

	"context"

	"github.com/gochain/web3"
)

// ResetDb : gin context DB 재설정
// @Summary :
// @Description :
// @Param mmb_no body string  true "mafia member number"
// @Return bool, string, string
func ResetDb(c *gin.Context) {
	// sqlDB 생성
	var gormManager database.GormManager
	ok := gormManager.SetSql(bmlcommon.GetConfig().Rds.Master)
	if !ok {
		utility.PrintLog(nil, bcncommon.SystemLogError, "database.SetSql")
	}

	// gormDB 생성
	err := gormManager.Initialize(utility.GormLogLvl)
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "database.Initialize", err)
	}

	db := gormManager.GetDB()

	c.Set("db", db)
	c.Next()
}

// AppSessTknCreReq : 앱 세션 토큰 생성 요청
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func AppSessTknCreReq(c *gin.Context) {

	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		appSessTknReqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacommon.AppSessTknReqInfo)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&appSessTknReqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		resultFlag, errCd, errMsg, memNum := utility.GetMemScrtNoCre(db, 5)
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "AppSessTknCre-->memNum", memNum)

		// 앱세션토큰 생성
		resultFlag, errCd, errMsg, appSessTknReplyInfo := bizmafiaservice.AppSessTknCre(db, appSessTknReqInfo.D.(*bmlmafiacommon.AppSessTknReqInfo))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   appSessTknReplyInfo,
			})
			return
		} else {

			ResetDb(c)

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

// ComCdInqReq : 공통코드 조회 요청
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func ComCdInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		comCdInqReq := bmlcommon.WrapRequestD{D: new(bmlcommon.ComCdInqReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&comCdInqReq); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// 공통코드 조회
		resultFlag, errCd, errMsg, appSessTknReplyInfo := bizcomservice.GetComCdList(db, mmbInfo, comCdInqReq.D.(*bmlcommon.ComCdInqReq).ComCdGrpId)

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   appSessTknReplyInfo,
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

// MmbInfoInqReq : 회원정보조회요청
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func MmbInfoInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacommon.MmbInfoReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)
		// 회원정보조회
		resultFlag, errCd, errMsg, resp := bizmafiaservice.MmbInfoInq(db, mmbInfo, reqInfo.D.(*bmlmafiacommon.MmbInfoReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   resp,
			})
			return
		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
			})
			return
		}
	// API 버전 1.1.0 처리
	case bcncommon.V110:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacommon.MmbInfoReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)
		// 회원정보조회
		resultFlag, errCd, errMsg, resp := bizmafiaservice.MmbInfoInqV110(db, mmbInfo, reqInfo.D.(*bmlmafiacommon.MmbInfoReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   resp,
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

// MmbNtryCartListInqReq : 회원가입카르텔목록조회요청
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func MmbNtryCartListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacommon.MmbNtryCartListReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}
		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)
		// 회원가입카르텔목록조회
		resultFlag, errCd, errMsg, resp := bizmafiaservice.MmbNtryCartListInq(db, mmbInfo, reqInfo.D.(*bmlmafiacommon.MmbNtryCartListReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   resp,
			})
			return
		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
			})
			return
		}
	// API 버전 1.1.0 처리
	case bcncommon.V110:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacommon.MmbNtryCartListReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}
		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)
		// 회원가입카르텔목록조회
		resultFlag, errCd, errMsg, resp := bizmafiaservice.MmbNtryCartListInqV110(db, mmbInfo, reqInfo.D.(*bmlmafiacommon.MmbNtryCartListReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   resp,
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

// FrndAddReq : 친구추가요청
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func FrndAddReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacommon.FrndAddInfoReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)
		// 공통코드 조회
		resultFlag, errCd, errMsg := bizmafiaservice.FrndAdd(db, mmbInfo, reqInfo.D.(*bmlmafiacommon.FrndAddInfoReq))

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

// FrndDelReq : 친구삭제요청
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func FrndDelReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacommon.FrndDelInfoReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}
		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)
		// 공통코드 조회
		resultFlag, errCd, errMsg := bizmafiaservice.FrndDel(db, mmbInfo, reqInfo.D.(*bmlmafiacommon.FrndDelInfoReq))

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

// MmbBlkReq : 회원차단요청
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func MmbBlkReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacommon.MmbBlkInfoReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}
		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)
		// 공통코드 조회
		resultFlag, errCd, errMsg := bizmafiaservice.MmbBlk(db, mmbInfo, reqInfo.D.(*bmlmafiacommon.MmbBlkInfoReq))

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

// FrndNpotNotcSettpReq : 친구새글알림설정요청
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func FrndNpotNotcSettpReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacommon.FrndNpotNotcReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}
		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)
		// 공통코드 조회
		resultFlag, errCd, errMsg := bizmafiaservice.FrndNpotNotcSettp(db, mmbInfo, reqInfo.D.(*bmlmafiacommon.FrndNpotNotcReq))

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

// ApndFileRegUrlReq : 첨부 파일 등록 URL 요청
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func ApndFileRegUrlReq(c *gin.Context) {
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		apndFileRegUrlReqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacommon.ApndFileRegUrlReqInfo)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&apndFileRegUrlReqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// 첨부파일등록URL생성
		apndFileRegUrlReplyInfo, resultFlag, errCd, errMsg := bizmafiaservice.ApndFileRegUrl(mmbInfo, apndFileRegUrlReqInfo.D.(*bmlmafiacommon.ApndFileRegUrlReqInfo))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   apndFileRegUrlReplyInfo,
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

// ApndFileReg : COM-05-004	첨부 파일 등록 (multipart/form-data)
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func ApndFileReg(c *gin.Context) {
	// db := c.MustGet("db").(*gorm.DB)
	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		var apndFileRegUrlReqInfo bmlmafiacommon.ApndFileRegUrlReqInfo
		var apndFileRegUrlReplyInfo bmlmafiacommon.ApndFileRegUrlReplyInfo
		var bucketUrl string

		apndFileRegUrlReqInfo.FileUpldCd = c.PostForm("file_upload_code")
		apndFileRegUrlReqInfo.ApndFileDvCd = c.PostForm("appendix_file_div_code")
		apndFileRegUrlReqInfo.MmbNo = c.PostForm("member_number")
		apndFileRegUrlReqInfo.RandChrNum = utility.RandomString(2, 10)
		upldFile, upldFileHeadr, err := c.Request.FormFile("appendix_file_name") // 업로드 파일
		if err == nil {
			// 중요!! 파일명을 인코딩하여 s3 파일저장시의 파일명과 DB 상의 url 모두 동일하게 적용 - 파일명 길이 제한 40자
			phyFileName := base64.URLEncoding.EncodeToString([]byte(filepath.Base(upldFileHeadr.Filename)))
			if len(phyFileName) > 40 {
				phyFileName = phyFileName[:40]
			}
			fileExtension := filepath.Ext(upldFileHeadr.Filename)
			upldFileHeadr.Filename = phyFileName + fileExtension

			// 파일을 []byte 버퍼로 읽어 들임
			buffer, err := io.ReadAll(upldFile)
			if err != nil {
				return
			}
			defer upldFile.Close()

			if strings.Compare(apndFileRegUrlReqInfo.ApndFileDvCd, cart.PostApndFileImg) == 0 {
				// 이미지 파일의 매직넘버 검사로 유효성확인
				isJPEG := utility.IsJPEG(buffer)
				isPNG := utility.IsPNG(buffer)
				isGIF := utility.IsGIF(buffer)
				isWebP := utility.IsWebP(buffer)

				if !(isJPEG || isPNG || isGIF || isWebP) {
					// 오류 회신
					c.JSON(http.StatusOK, gin.H{
						bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, bcncommon.E000100051, bcncommon.E000100051Msg),
						bcncommon.CommonResultD:   apndFileRegUrlReplyInfo,
					})
					return
				}
			}

			// 컨텐츠 타입 확인
			fileType := http.DetectContentType(buffer)

			// 환경구성에서 정의한 '임시업로드파일' 경로로 설정함
			bucketUrl = path.Join(apndFileRegUrlReqInfo.FileUpldCd, apndFileRegUrlReqInfo.ApndFileDvCd, apndFileRegUrlReqInfo.MmbNo, apndFileRegUrlReqInfo.RandChrNum, upldFileHeadr.Filename)

			utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "ApndFileReg->upldFile", upldFile)
			// utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "ApndFileReg->upldFileHeadr", upldFileHeadr)
			utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "ApndFileReg->PhyFileName", phyFileName)
			utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "ApndFileReg->FileExtension", fileExtension)
			utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "ApndFileReg->upldFileHeadr.Filename", upldFileHeadr.Filename)
			utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "ApndFileReg->bucketUrl", bucketUrl)

			// AWS S3 Client 생성
			s3Client := utility.AwsS3Client()
			uploader := manager.NewUploader(s3Client)
			contentLehgth := upldFileHeadr.Size
			uploadOutput, err := uploader.Upload(context.TODO(), &s3.PutObjectInput{
				Bucket:        aws.String(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile]),
				Key:           aws.String(bucketUrl),
				Body:          bytes.NewReader(buffer),
				ContentLength: &contentLehgth,       // 파일 헤더에서의 사이즈
				ContentType:   aws.String(fileType), // 파일버퍼에서 읽어온 컨텐츠 타입
			})
			if err != nil {
				// 오류 회신
				c.JSON(http.StatusOK, gin.H{
					bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, "", ""),
					bcncommon.CommonResultD:   apndFileRegUrlReplyInfo,
				})
				return
			}

			utility.PrintLog(mmbInfo, bcncommon.SystemLogDebug, "ApndFileReg->uploadOutput", uploadOutput)

			// 반환하는 경로는 이미 escape 되어 올라간 경로를 반환하게됨. 그러므로 unescape 해서 반환해줘야 함.
			bucketUrl, err = utility.PathUnescape(uploadOutput.Location)
			if err != nil {
				// 오류 회신
				c.JSON(http.StatusOK, gin.H{
					bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, "", ""),
					bcncommon.CommonResultD:   apndFileRegUrlReplyInfo,
				})
			}
			apndFileRegUrlReplyInfo.FileUrl = bucketUrl

			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   apndFileRegUrlReplyInfo,
			})
		} else {
			// 오류 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, "", ""),
				bcncommon.CommonResultD:   apndFileRegUrlReplyInfo,
			})
			return
		}
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// function name : TrsnTrmsCommInqReq
// @Summary : 트랜잭션 전송 수수료 조회
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func TrsnTrmsCommInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacommon.TrsnTrmsCommInq)}

		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		client := c.MustGet("client").(web3.Client)
		ethsdk := c.MustGet("ethsdk").(*ethclient.Client)

		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		resultFlag, errCd, errMsg, ret := bizmafiaservice.TrsnTrmsCommInqReqInfo(db, reqInfo.D.(*bmlmafiacommon.TrsnTrmsCommInq), mmbInfo, client, ethsdk)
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
			})
			return
		}
	default:
		// 오류 회신 : 400 오류
		c.AbortWithStatus(400)
		return
	}
}

// AppVerInfoInqReq : 앱버전정보조회요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func AppVerInfoInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacommon.AppVerInfoReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}
		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)
		webAppTokenInfo := c.MustGet("tokenInfo").(bmlmafiacommon.WebAppTokenInfo)

		// 공통코드 조회
		resultFlag, errCd, errMsg, resp := bizmafiaservice.AppVerInq(db, mmbInfo, webAppTokenInfo, reqInfo.D.(*bmlmafiacommon.AppVerInfoReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   resp,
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

// MmbNrstNotcInqReq : 회원최근알림조회요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func MmbNrstNotcInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacommon.MmbNrstNotcReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}
		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 회원 최근 알림 정보 조회
		resultFlag, errCd, errMsg, resp := bizmafiaservice.MmbNrstNotcInq(db, mmbInfo, reqInfo.D.(*bmlmafiacommon.MmbNrstNotcReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   resp,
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

// LgnMainPoupInfoInqReq : 로그인 메인 팝업 정보 조회 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func LgnMainPoupInfoInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacommon.LgnMainPoupInfoReqInfo)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}
		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 공지사항정보조회
		lgnMainPoupInfoReplyInfo, resultFlag, errCd, errMsg := bizmafiaservice.LgnMainPoupInfoInq(db, mmbInfo, reqInfo.D.(*bmlmafiacommon.LgnMainPoupInfoReqInfo))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   lgnMainPoupInfoReplyInfo,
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

// SefCertReqNoIssuReq : 본인 인증 요청 번호 발급 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func SefCertReqNoIssuReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlcommon.SefCertReqNoIssuReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}
		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 본인인증 요청번호 발급 요청
		resultFlag, errCd, errMsg, resp := bizcomservice.SefCertReqNoIssu(db, mmbInfo, reqInfo.D.(*bmlcommon.SefCertReqNoIssuReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   resp,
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

// SefCertInfoRegReq : 본인 인증 정보 등록 요청
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func SefCertInfoRegReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요쳥정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlcommon.SefCertInfoRegReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			// 회신
			c.AbortWithStatus(400)
			return
		}
		mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)

		// 본인인증 정보 등록 요청
		resultFlag, errCd, errMsg := bizcomservice.SefCertInfoReg(db, mmbInfo, reqInfo.D.(*bmlcommon.SefCertInfoRegReq))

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

// // EsIdxing : COM-06-001 엘라스틱 서치 인덱싱
// // @Summary :
// // @Description
// // @Accept  json
// // @Produce  json
// // @Param mmb_no body string true "회원번호"
// // @Success 200 {object} object "응답"
// // @Failure 400 {string} string "http status 400"
// func EsIdxing(c *gin.Context) {
//	db := c.MustGet("db").(*gorm.DB)
//	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)
//
//	// API 버전 1.0.0 처리
//	switch c.Request.Header.Get(bcncommon.HeaderV) {
//	case bcncommon.V100:
//		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacommon.SysImgListInqReq)}
//		if err := c.BindJSON(&reqInfo); err != nil {
//			if strings.ContainsAny(bmlcommon.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
//				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
//			} else {
//				c.AbortWithStatus(400)
//			}
//			return
//		}
//
//		resultFlag, errCd, errMsg := bizmafiaservice.EsIdxing(db, &mmbInfo, reqInfo.D.(*bmlmafiacommon.SysImgListInqReq))
//
//		// 정상 처리 및 오류 정보 회신
//		if resultFlag {
//			// 정상 회신
//			c.JSON(http.StatusOK, gin.H{
//				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
//				//bcncommon.CommonResultD:   reply,
//			})
//			return
//		} else {
//			// 오류 회신
//			c.JSON(http.StatusOK, gin.H{
//				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
//			})
//			return
//		}
//		return
//	default:
//		// 오류 회신 : 400 오류
//		c.AbortWithStatus(400)
//		return
//	}
// }
