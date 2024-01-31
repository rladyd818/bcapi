package mafiamngapi

import (
	_ "bcapi/app"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	"bytes"
	"context"
	"encoding/base64"
	"io"
	"net/http"
	"path"
	"path/filepath"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	bcncommon "bcapi/com/bizconst/common"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiamngcommon "bcapi/com/bizmodels/mafiamng/mngcommon"
	"bcapi/com/bizservice/bizmafiamngservice"
	"bcapi/lib/utility"
)

// ScrnBascInfoInqReq : 화면 기준정보 조회 요청
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func ScrnBascInfoInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		scrnBascInfoReq := bmlcommon.WrapRequestD{D: new(bmlmafiamngcommon.ScrnBascInfoReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&scrnBascInfoReq); err != nil {
			c.AbortWithStatus(400)
			return
		}

		// 화면 기존 정보 조회
		scrnBascInfoReply, resultFlag, errCd, errMsg := bizmafiamngservice.ScrnBascInfoInq(db, admnInfo, scrnBascInfoReq.D.(*bmlmafiamngcommon.ScrnBascInfoReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   scrnBascInfoReply,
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

// // ImgUpldReq : 이미지 업로드요청
// // @Summary
// // @Description
// // @Accept  json
// // @Produce  json
// // @Param mmb_no body string  true "mafia member number"
// // @Success 200 {object} object "응답"
// // @Failure 400 {string} string "http status 400"
// func ImgUpldReq(c *gin.Context) {
//	// db := c.MustGet("db").(*gorm.DB)
//	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)
//
//	// API 버전 1.0.0 처리
//	switch c.Request.Header.Get(bcncommon.HeaderV) {
//	case bcncommon.V100:
//
//		// 요청정보
//		var apndFileRegUrlReqInfo bmlmafiamngcommon.ApndFileRegUrlReqInfo
//		var apndFileRegUrlReplyInfo bmlmafiamngcommon.ApndFileRegUrlReplyInfo
//		var bucketUrl string
//
//		apndFileRegUrlReqInfo.AdmnNo = c.PostForm("admin_number")
//		apndFileRegUrlReqInfo.FileUpldCd = c.PostForm("file_upload_code")
//		apndFileRegUrlReqInfo.ApndFileDvCd = c.PostForm("appendix_file_div_code")
//		upldFile, upldFileHeadr, err := c.Request.FormFile("appendix_file_name") // 업로드 파일
//		if err == nil {
//			PhyFileName := filepath.Base(upldFileHeadr.Filename)
//			FileExtension := filepath.Ext(upldFileHeadr.Filename)
//			apndFileRegUrlReqInfo.ApndFileNm = PhyFileName
//
//			// bucketUrl = bmlcommon.GetConfig().AwsInfoBucketName[bcnmafiacommon.MafiaBucketFile] + "/" + pApndFileRegUrlReqInfo.FileUpldCd + "/" + pApndFileRegUrlReqInfo.ApndFileDvCd
//			// bucketUrl = bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile] + "/" + apndFileRegUrlReqInfo.FileUpldCd + "/" + apndFileRegUrlReqInfo.ApndFileDvCd
//			bucketUrl = apndFileRegUrlReqInfo.FileUpldCd + "/" + apndFileRegUrlReqInfo.ApndFileDvCd
//
//			utility.PrintLog(admnInfo, bcncommon.SystemLogDebug, "ApndFileReg->upldFile", upldFile)
//			utility.PrintLog(admnInfo, bcncommon.SystemLogDebug, "ApndFileReg->upldFileHeadr", upldFileHeadr)
//			utility.PrintLog(admnInfo, bcncommon.SystemLogDebug, "ApndFileReg->PhyFileName", PhyFileName)
//			utility.PrintLog(admnInfo, bcncommon.SystemLogDebug, "ApndFileReg->FileExtension", FileExtension)
//			utility.PrintLog(admnInfo, bcncommon.SystemLogDebug, "ApndFileReg->upldFileHeadr.Filename", upldFileHeadr.Filename)
//			utility.PrintLog(admnInfo, bcncommon.SystemLogDebug, "ApndFileReg->bucketUrl", bucketUrl)
//
//			// AWS S3 Client 생성
//			s3Client := utility.AwsS3Client()
//
//			uploader := manager.NewUploader(s3Client)
//			uploadOutput, err := uploader.Upload(context.TODO(), &s3.PutObjectInput{
//				Bucket: aws.String(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile]),
//				Key:    aws.String(bucketUrl + "/" + upldFileHeadr.Filename),
//				Body:   upldFile,
//			})
//			if err != nil {
//				// 오류 회신
//				c.JSON(http.StatusOK, gin.H{
//					bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, "", ""),
//					bcncommon.CommonResultD:   apndFileRegUrlReplyInfo,
//				})
//				return
//			}
//
//			utility.PrintLog(admnInfo, bcncommon.SystemLogDebug, "ApndFileReg->uploadOutput", uploadOutput)
//
//			apndFileRegUrlReplyInfo.FileUrl = uploadOutput.Location
//
//			// 정상 회신
//			c.JSON(http.StatusOK, gin.H{
//				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
//				bcncommon.CommonResultD:   apndFileRegUrlReplyInfo,
//			})
//		} else {
//			// 오류 회신
//			c.JSON(http.StatusOK, gin.H{
//				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, "", ""),
//				bcncommon.CommonResultD:   apndFileRegUrlReplyInfo,
//			})
//			return
//		}
//	default:
//		// 오류 회신 : 400 오류
//		c.AbortWithStatus(400)
//		return
//	}
// }

// AdmnMenuListInqReq : 관리자 메뉴 목록 조회 요청
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func AdmnMenuListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		admnMenuListInqReq := bmlcommon.WrapRequestD{D: new(bmlmafiamngcommon.AdmnMenuListInqReq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&admnMenuListInqReq); err != nil {
			c.AbortWithStatus(400)
			return
		}

		admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		// 화면 기존 정보 조회
		scrnBascInfoReply, resultFlag, errCd, errMsg := bizmafiamngservice.AdmnMenuListInq(db, admnInfo, admnMenuListInqReq.D.(*bmlmafiamngcommon.AdmnMenuListInqReq))

		// 정상 처리 및 오류 정보 회신
		if resultFlag {
			// 정상 회신
			c.JSON(http.StatusOK, gin.H{
				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
				bcncommon.CommonResultD:   scrnBascInfoReply,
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

// SmctrtListInqReq : 스마트컨트랙트 목록 조회 요청
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func SmctrtListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngcommon.SmctrtListInq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		// 스마트컨트랙트 목록 조회
		resultFlag, errCd, errMsg, ret := bizmafiamngservice.SmctrtListInqReqInfo(db, admnInfo, reqInfo.D.(*bmlmafiamngcommon.SmctrtListInq))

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

// CartListInqReq : 카르텔 목록 조회 요청
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartListInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngcommon.CartListInq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		// 스마트컨트랙트 목록 조회
		resultFlag, errCd, errMsg, ret := bizmafiamngservice.CartListInqReqInfo(db, admnInfo, reqInfo.D.(*bmlmafiamngcommon.CartListInq))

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

// CartSrchInqReq : 카르텔 검색 조회 요청
// @Summary
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func CartSrchInqReq(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiamngcommon.CartSrchInq)}

		// json 요청정보 바인딩
		if err := c.BindJSON(&reqInfo); err != nil {
			c.AbortWithStatus(400)
			return
		}

		admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

		// 카르텔 검색 조회
		resultFlag, errCd, errMsg, ret := bizmafiamngservice.CartSrchInqReqInfo(db, admnInfo, reqInfo.D.(*bmlmafiamngcommon.CartSrchInq))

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

// ApndFileReg
// @Summary : 첨부 파일 등록
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func ApndFileReg(c *gin.Context) {
	// db := c.MustGet("db").(*gorm.DB)
	admnInfo := c.MustGet("admnInfo").(bmlmafiamnglgn.AdmnInfo)

	// API 버전 1.0.0 처리
	switch c.Request.Header.Get(bcncommon.HeaderV) {
	case bcncommon.V100:

		// 요청정보
		var apndFileRegUrlReqInfo bmlmafiamngcommon.ApndFileRegUrlReqInfo
		var apndFileRegUrlReplyInfo bmlmafiamngcommon.ApndFileRegUrlReplyInfo
		var bucketUrl string
		var bucketName string

		apndFileRegUrlReqInfo.FileUpldCd = c.PostForm("file_upload_code")
		apndFileRegUrlReqInfo.ApndFileDvCd = c.PostForm("appendix_file_div_code")
		apndFileRegUrlReqInfo.AdmnNo = c.PostForm("admin_number")
		upldFile, upldFileHeadr, err := c.Request.FormFile("appendix_file_name") // 업로드 파일
		if err == nil {
			// 중요!! 파일명을 인코딩하여 s3 파일저장시의 파일명과 DB 상의 url 모두 동일하게 적용 - 파일명 길이 제한 40자
			phyFileName := base64.URLEncoding.EncodeToString([]byte(filepath.Base(upldFileHeadr.Filename)))
			if len(phyFileName) > 40 {
				phyFileName = phyFileName[:40]
			}
			FileExtension := filepath.Ext(upldFileHeadr.Filename)
			upldFileHeadr.Filename = phyFileName + FileExtension
			// apndFileRegUrlReqInfo.ApndFileNm = phyFileName

			// 파일을 []byte 버퍼로 읽어 들임
			buffer, err := io.ReadAll(upldFile)
			if err != nil {
				return
			}
			defer upldFile.Close()
			// 컨텐츠 타입 확인
			fileType := http.DetectContentType(buffer)

			// bucketUrl = bmlcommon.GetConfig().AwsInfoBucketName[bcnmafiacommon.MafiaBucketFile] + "/" + pApndFileRegUrlReqInfo.FileUpldCd + "/" + pApndFileRegUrlReqInfo.ApndFileDvCd
			bucketUrl = path.Join(apndFileRegUrlReqInfo.FileUpldCd, apndFileRegUrlReqInfo.ApndFileDvCd, apndFileRegUrlReqInfo.AdmnNo, utility.MakeStrRandom(10), upldFileHeadr.Filename)

			switch apndFileRegUrlReqInfo.FileUpldCd {
			case "CM00700017": // 관리자용 ABI 파일
				bucketName = bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketAbiFile]
			case "CM00700018": // 관리자용 채굴 지갑 키파일
				bucketName = bmlcommon.GetConfig().AwsBlockBucketInfoBucketName[bcnmafiacommon.MafiaBucketMwKeyFile]
			case "CM00700019": // 관리자용 업무 지갑 키파일
				bucketName = bmlcommon.GetConfig().AwsBlockBucketInfoBucketName[bcnmafiacommon.MafiaBucketBwKeyFile]
			case "CM00700020": // 관리자용 회원 지갑 키파일
				bucketName = bmlcommon.GetConfig().AwsBlockBucketInfoBucketName[bcnmafiacommon.MafiaBucketMmKeyFile]
			default: // 임시 업로드 파일
				bucketName = bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile]
			}

			utility.PrintLog(admnInfo, bcncommon.SystemLogDebug, "ApndFileReg->upldFile", upldFile)
			utility.PrintLog(admnInfo, bcncommon.SystemLogDebug, "ApndFileReg->upldFileHeadr", upldFileHeadr)
			utility.PrintLog(admnInfo, bcncommon.SystemLogDebug, "ApndFileReg->PhyFileName", phyFileName)
			utility.PrintLog(admnInfo, bcncommon.SystemLogDebug, "ApndFileReg->FileExtension", FileExtension)
			utility.PrintLog(admnInfo, bcncommon.SystemLogDebug, "ApndFileReg->upldFileHeadr.Filename", upldFileHeadr.Filename)
			utility.PrintLog(admnInfo, bcncommon.SystemLogDebug, "ApndFileReg->bucketUrl", bucketUrl)

			// AWS S3 Client 생성
			s3Client := utility.AwsS3Client()

			contentLength := upldFileHeadr.Size
			uploader := manager.NewUploader(s3Client)
			uploadOutput, err := uploader.Upload(context.TODO(), &s3.PutObjectInput{
				Bucket:        aws.String(bucketName),
				Key:           aws.String(bucketUrl),
				Body:          bytes.NewReader(buffer),
				ContentLength: &contentLength,       // 파일 헤더에서의 사이즈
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

			utility.PrintLog(admnInfo, bcncommon.SystemLogDebug, "ApndFileReg->uploadOutput", uploadOutput)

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
