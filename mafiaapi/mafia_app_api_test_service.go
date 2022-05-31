package mafiaapi

//
//var (
//	s3Info *bizmafiaservice.S3Info
//)
//
//func init() {
//	config := utility.GetConfig()
//	s3Info = &bizmafiaservice.S3Info{
//		AwsS3Region:  config.AwsInfoAwsRegion,
//		AwsAccessKey: config.AwsInfoAwsAccessKey,
//		AwsSecretKey: config.AwsInfoAwsSecretKey,
//		BucketName:   config.AwsInfoBucketName[0],
//	}
//}
//
//func PSUpLoad(c *gin.Context) {
//	// API 버전 1.0.0 처리
//	switch c.Request.Header.Get(bcncommon.HeaderV) {
//	case bcncommon.V100:
//
//		var psInfo bmlcommon.PSFileInfo
//
//		if err := c.BindJSON(&psInfo); err != nil {
//			// 회신
//			c.AbortWithStatus(400)
//			return
//		}
//
//		// 필수데이터 누락시 abort
//		if psInfo.FileName == "" || psInfo.UserName == "" {
//			c.AbortWithStatus(400)
//			return
//		}
//
//		_, fileName := filepath.Split(psInfo.FileName)
//		key := psInfo.UserName + "/" + fileName
//
//		// COIN 등록
//		resultFlag, errCd, errMsg, url := bizmafiaservice.PSUpLoadFile(s3Info, psInfo, key)
//
//		// 정상 처리 및 오류 정보 회신
//		if resultFlag {
//			// 정상 회신
//			c.JSON(http.StatusOK, gin.H{
//				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, fileName, ""),
//				bcncommon.CommonResultD:   url,
//			})
//			return
//		} else {
//			// 오류 회신
//			c.JSON(http.StatusOK, gin.H{
//				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
//			})
//			return
//		}
//	default:
//		// 오류 회신 : 400 오류
//		c.AbortWithStatus(400)
//		return
//
//	}
//}
//
//func PSDownLoad(c *gin.Context) {
//	// API 버전 1.0.0 처리
//	switch c.Request.Header.Get(bcncommon.HeaderV) {
//	case bcncommon.V100:
//
//		var psInfo bmlcommon.PSFileInfo
//
//		if err := c.BindJSON(&psInfo); err != nil {
//			// 회신
//			c.AbortWithStatus(400)
//			return
//		}
//
//		// 필수데이터 누락시 abort
//		if psInfo.FileName == "" || psInfo.UserName == "" {
//			c.AbortWithStatus(400)
//			return
//		}
//
//		_, fileName := filepath.Split(psInfo.FileName)
//		key := psInfo.UserName + "/" + fileName
//
//		// COIN 등록
//		resultFlag, errCd, errMsg, url := bizmafiaservice.PSDownLoadFile(s3Info, psInfo, key)
//
//		// 정상 처리 및 오류 정보 회신
//		if resultFlag {
//			// 정상 회신
//			c.JSON(http.StatusOK, gin.H{
//				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
//				bcncommon.CommonResultD:   url,
//			})
//			return
//		} else {
//			// 오류 회신
//			c.JSON(http.StatusOK, gin.H{
//				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
//			})
//			return
//		}
//	default:
//		// 오류 회신 : 400 오류
//		c.AbortWithStatus(400)
//		return
//
//	}
//}
//
//func UpLoad(c *gin.Context) {
//
//	// API 버전 1.0.0 처리
//	switch c.Request.Header.Get(bcncommon.HeaderV) {
//	case bcncommon.V100:
//
//		// COIN 등록
//		resultFlag, errCd, errMsg := bizmafiaservice.AWSUpLoad(s3Info, c)
//
//		// 정상 처리 및 오류 정보 회신
//		if resultFlag {
//			// 정상 회신
//			c.JSON(http.StatusOK, gin.H{
//				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
//			})
//			return
//		} else {
//			// 오류 회신
//			c.JSON(http.StatusOK, gin.H{
//				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
//			})
//			return
//		}
//	default:
//		// 오류 회신 : 400 오류
//		c.AbortWithStatus(400)
//		return
//
//	}
//}
//
//func DownLoad(c *gin.Context) {
//
//	// API 버전 1.0.0 처리
//	switch c.Request.Header.Get(bcncommon.HeaderV) {
//	case bcncommon.V100:
//
//		var psInfo bmlcommon.PSFileInfo
//
//		if err := c.BindJSON(&psInfo); err != nil {
//			// 회신
//			c.AbortWithStatus(400)
//			return
//		}
//
//		// 필수데이터 누락시 abort
//		if psInfo.FileName == "" || psInfo.UserName == "" {
//			c.AbortWithStatus(400)
//			return
//		}
//
//		_, fileName := filepath.Split(psInfo.FileName)
//		s3Path := path.Join(psInfo.UserName, fileName)
//
//		// COIN 등록
//		resultFlag, errCd, errMsg, fileData := bizmafiaservice.AWSDownLoad(s3Info, s3Path)
//
//		// 정상 처리 및 오류 정보 회신
//		if resultFlag {
//			// 정상 회신
//			c.Writer.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", psInfo.FileName))
//			c.Writer.Write(fileData)
//			c.JSON(http.StatusOK, gin.H{
//				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
//			})
//			return
//		} else {
//			// 오류 회신
//			c.JSON(http.StatusOK, gin.H{
//				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
//			})
//			return
//		}
//	default:
//		// 오류 회신 : 400 오류
//		c.AbortWithStatus(400)
//		return
//
//	}
//}
//
//// CoinPrice : 코인 가격 확인
//func CoinPrice(c *gin.Context) {
//
//	db := c.MustGet("db").(*gorm.DB) // db 연결
//
//	// API 버전 1.0.0 처리
//	switch c.Request.Header.Get(bcncommon.HeaderV) {
//	case bcncommon.V100:
//
//		// COIN 등록
//		resultFlag, errCd, errMsg := bizmafiaservice.CoinReg(db)
//
//		// 정상 처리 및 오류 정보 회신
//		if resultFlag {
//			// 정상 회신
//			c.JSON(http.StatusOK, gin.H{
//				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultSuccess, "", ""),
//			})
//			return
//		} else {
//			// 오류 회신
//			c.JSON(http.StatusOK, gin.H{
//				bcncommon.CommonResulInfo: utility.MakeResultDetailInfo(bcncommon.CommonResultError, errCd, errMsg),
//			})
//			return
//		}
//	default:
//		// 오류 회신 : 400 오류
//		c.AbortWithStatus(400)
//		return
//
//	}
//}
