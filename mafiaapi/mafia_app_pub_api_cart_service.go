package mafiaapi

func init() {
}

//// pubCartMainUnfySrchReq : CART-01-001	오픈 카르텔  메인  통합  검색
//// @Summary :
//// @Description
//// @Accept  json
//// @Produce  json
//// @Param mmb_no body string true "회원번호"
//// @Success 200 {object} object "응답"
//// @Failure 400 {string} string "http status 400"
//func pubCartMainUnfySrchReq(c *gin.Context) {
//	db := c.MustGet("db").(*gorm.DB)
//	mmbInfo := c.MustGet("mmbInfo").(bmlmafiamem.MmbInfo)
//
//	// API 버전 1.0.0 처리
//	switch c.Request.Header.Get(bcncommon.HeaderV) {
//	case bcncommon.V120:
//
//		reqInfo := bmlcommon.WrapRequestD{D: new(bmlmafiacart.CartMainUnfySrchReq)}
//		if err := c.BindJSON(&reqInfo); err != nil {
//			if strings.ContainsAny(app.GetConfig().SystemLogMode, string(bcncommon.SystemLogDebug)) {
//				c.JSON(http.StatusOK, utility.MakeHResultInfo("", err.Error()))
//			} else {
//				c.AbortWithStatus(400)
//			}
//			return
//		}
//
//		reply, resultFlag, errCd, errMsg := bizmafiaservice.PubCartMainUnfySrchV120(db, &mmbInfo, reqInfo.D.(*bmlmafiacart.CartMainUnfySrchReq))
//
//		c.Set(bcnmafiacommon.CtxKyCartCommonResponse, &bmlmafiacart.CartCommonResponse{
//			CartNo:       "",
//			Reply:        reply,
//			ResultFlag:   resultFlag,
//			ErrorCode:    errCd,
//			ErrorMessage: errMsg,
//		})
//	default:
//		// 오류 회신 : 400 오류
//		c.AbortWithStatus(400)
//		return
//	}
//}
