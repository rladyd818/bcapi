package bizmafiaservice

import (
	_ "bcapi/app"
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiapint "bcapi/com/bizconst/mafia/pint"
	bcnmafiamngcommon "bcapi/com/bizconst/mafiamng/mngcommon"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	dbmlmafiacommon "bcapi/database/dbmodels/mafia/common"
	dbmlmafiamem "bcapi/database/dbmodels/mafia/mem"
	dbmlmafiapint "bcapi/database/dbmodels/mafia/pint"
	klaytnmodel "bcapi/lib/klaytnsdk/bizmodels/common"
	"bcapi/lib/klaytnsdk/klaytnsdkservice"
	"bcapi/lib/klaytnsdk/klaytnsdkutility"
	"bcapi/lib/utility"
	"context"
	"database/sql"
	"fmt"
	"math/big"
	"net/http"
	"path/filepath"
	"strings"

	"gorm.io/gorm"

	"github.com/gin-gonic/gin"
	"github.com/gochain/gochain/v3/common"
	"github.com/gochain/gochain/v3/rpc"
	"github.com/gochain/web3"
	"github.com/shopspring/decimal"
)

func init() {
}

// // keyMake :
// // @Summary
// // @Description
// // @Accept  json
// // @Produce  json
// // @Success 200 {object} object "응답"
// // @Failure 400 {string} string "http status 400"
// // @Router
// func CreateAccount(c *gin.Context) {
// 	var createAccountForm klaytnmodel.CreateAccountForm
// 	if err := c.BindJSON(&createAccountForm); err != nil {
// 		c.AbortWithStatus(400)
// 		return
// 	}
// 	ret, ok := klaytnsdkservice.CreateAccount(createAccountForm.Nickname)
// 	if !ok {
// 		c.JSON(http.StatusOK, gin.H{
// 			"result":  ret,
// 			"account": "",
// 		})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"result":  "ok",
// 		"account": ret,
// 	})
// }

// func DeployContract(c *gin.Context) {
// 	var emptyTx interface{}
// 	var reqDeployData klaytnmodel.DeployContractForm
// 	if err := c.BindJSON(&reqDeployData); err != nil {
// 		c.AbortWithStatus(400)
// 		return
// 	}

// 	clients := c.MustGet("client").([]web3.Client)
// 	client := clients[0]

// 	tx, errMsg := klaytnsdkservice.DeployContract(reqDeployData, client)
// 	if errMsg != "" {
// 		c.JSON(http.StatusOK, gin.H{
// 			"result":      errMsg,
// 			"transaction": emptyTx,
// 		})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"result":      "ok",
// 		"transaction": tx,
// 	})
// }

// // BalanceOf Price컨트랙트의 balanceOf함수 호출(erc721)
// func BalanceOf(c *gin.Context) {
// 	var balanceOfForm klaytnmodel.BalanceOfForm
// 	if err := c.BindJSON(&balanceOfForm); err != nil {
// 		c.AbortWithStatus(400)
// 		return
// 	}

// 	clients := c.MustGet("client").([]web3.Client)
// 	client := clients[1]

// 	ret, _, errMsg := klaytnsdkservice.BalanceOf(balanceOfForm, "ERC721", client)
// 	if errMsg != "" {
// 		c.JSON(http.StatusOK, gin.H{
// 			"result": errMsg,
// 			"data":   ret,
// 		})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"result": "ok",
// 		"price":  ret,
// 	})
// }

// // OwnerOf Price컨트랙트의 ownerOf함수 호출(erc721)
// func OwnerOf(c *gin.Context) {
// 	var ownerOfForm klaytnmodel.OwnerOfForm
// 	if err := c.BindJSON(&ownerOfForm); err != nil {
// 		c.AbortWithStatus(400)
// 		return
// 	}

// 	clients := c.MustGet("client").([]web3.Client)
// 	client := clients[0]

// 	ret, errMsg := klaytnsdkservice.OwnerOf(ownerOfForm, client)
// 	if errMsg != "" {
// 		c.JSON(http.StatusOK, gin.H{
// 			"result": errMsg,
// 			"data":   ret,
// 		})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"result": "ok",
// 		"data":   ret,
// 	})
// }

// GetTxByHash klaytn 노드에 eth_getTransactionByHash메서드 요청
func GetTxByHash(c *gin.Context) {
	var emptyTx interface{}
	var reqTxForm klaytnmodel.ReqTxForm
	if err := c.BindJSON(&reqTxForm); err != nil {
		c.AbortWithStatus(400)
		return
	}

	clients := c.MustGet("client").([]web3.Client)
	client := clients[1]

	blockHash := common.HexToHash(reqTxForm.Hash)
	tx, err := client.GetTransactionByHash(context.Background(), blockHash)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"result":      "eth_call error",
			"transaction": emptyTx,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"result":      "ok",
		"transaction": tx,
	})
}

// GetAccounts klaytn 노드에 eth_accounts메서드 요청
func GetAccounts(c *gin.Context) {
	var emptyRet []string

	// 기존 web3.Dial로 반환받은 client는 rpc에 직접적인 접근이 불가능하여 다음과같이 처리함
	rClient, err := rpc.Dial("https://api.baobab.klaytn.net:8651")
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"result": "cannot bind json",
			"data":   emptyRet,
		})
		return
	}

	var accounts []string
	callError := rClient.CallContext(context.Background(), &accounts, "eth_accounts")
	if callError != nil {
		c.JSON(http.StatusOK, gin.H{
			"result": "eth_call error",
			"data":   emptyRet,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"result": "ok",
		"data":   accounts,
	})
}

// GetBalance klaytn 노드에 eth_getBalance메서드 요청
func GetBalance(c *gin.Context) {
	var emptyRet string
	var reqGetBalance klaytnmodel.ReqGetBalance
	if err := c.BindJSON(&reqGetBalance); err != nil {
		c.AbortWithStatus(400)
		return
	}

	clients := c.MustGet("client").([]web3.Client)
	client := clients[1]

	balance, err := client.GetBalance(context.Background(), reqGetBalance.Account, nil)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"result": "eth_call error",
			"data":   emptyRet,
		})
		return
	}

	wei := new(big.Int)
	wei.SetString(balance.String(), 10)
	ret := klaytnsdkutility.ToDecimal(wei, 18).String()

	c.JSON(http.StatusOK, gin.H{
		"result": "ok",
		"data":   ret,
	})
}

// TestAppSessTknCre : 테스트용 앱 세션 토큰 생성
// @Summary :
// @Description :
func TestAppSessTknCre(db *gorm.DB, pAppSessTknReqInfo *bmlmafiacommon.TestAppSessTknReqInfo) (bool, string, string, bmlmafiacommon.AppSessTknReplyInfo) {
	var (
		appSessTknReplyInfo bmlmafiacommon.AppSessTknReplyInfo
		appVerInfo          dbmlmafiacommon.AppVerInfo
		mmbDvic             dbmlmafiamem.MmbDvic
		mmbDvicCnt          int64 = 0
	)

	// 회원 디바이스 정보 존재 체크
	db.Table("mmb_dvic").Where("udid = ?", pAppSessTknReqInfo.Udid).Count(&mmbDvicCnt)

	// 회원 디바이스 정보 등록
	if mmbDvicCnt == 0 {
		newMmbDvic := dbmlmafiamem.MmbDvic{
			MmbRegId: pAppSessTknReqInfo.MmbRegId,
			Udid:     pAppSessTknReqInfo.Udid,
			MbleOsCd: pAppSessTknReqInfo.MbleOsCd,
			OsVer:    pAppSessTknReqInfo.OsVer,
			DvicStCd: "DV00200001",
			PushId:   pAppSessTknReqInfo.PushId,
		}

		if err := db.Create(&newMmbDvic).Error; err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogInfo, "AppSessTknCre-->newMmbMbleMchryInfo", err.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg, appSessTknReplyInfo
		}
	} else {
		// 회원 디바이스 정보 조회
		d1 := db.Where("udid = ?", pAppSessTknReqInfo.Udid)
		if err := d1.Find(&mmbDvic).Error; err != nil {
			utility.PrintLog(nil, bcncommon.SystemLogError, "AppSessTknCre-->mmbMbleMchryInfo", err.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg, appSessTknReplyInfo
		}
	}

	// 앱 버전 정보 조회
	d2 := db.Where("mble_os_cd = ?", pAppSessTknReqInfo.MbleOsCd)
	d2 = db.Where("app_ver = ?", pAppSessTknReqInfo.AppVer)
	if err := d2.Find(&appVerInfo).Error; err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "AppSessTknCre-->mmbMbleMchryInfo", err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, appSessTknReplyInfo
	}

	// 회원 정보 조회
	var mmbInfo bmlmafiamem.MmbInfo

	dMmbInfo := db.Select(`
					mi.mmb_reg_id,
					mi.mmb_st_cd,
					cc1.com_cd_nm as mmb_st_nm,
					mi.mmb_no,
					mi.nick,
					mi.st_msg,
					mi.korn_nm,
					mi.eng_nm,
					mi.birthdt,
					mi.gndr_cd,
					cc2.com_cd_nm as gndr_nm,
					mi.eml,
					mi.cphone_cnty_no,
					mi.cphone_no,
					mi.pin_no,
					mi.mmb_grd_cd,
					cc3.com_cd_nm as mmb_grd_nm,
					mi.prof_nft_crd_reg_id,
					mi.act_info_rlse_yn,
					mi.ntrydt,
					mi.wtddt,
					mi.inactdt,
					mi.gogl_otimp_ky,
					mi.chg_gogl_otimp_ky,
					mi.moddt,
					mi.modifr,
					mi.sys_noti_notc_yn,
					mi.stk_notc_yn
				`)
	dMmbInfo = dMmbInfo.Table(`(SELECT
					mmb_reg_id,
					mmb_st_cd,
					mmb_no,
					nick,
					st_msg,
					korn_nm,
					eng_nm,
					birthdt,
					gndr_cd,
					eml,
					cphone_cnty_no,
					cphone_no,
					pin_no,
					mmb_grd_cd,
					prof_nft_crd_reg_id,
					act_info_rlse_yn,
					ntrydt,
					wtddt,
					inactdt,
					gogl_otimp_ky,
					chg_gogl_otimp_ky,
					moddt,
					modifr,
					sys_noti_notc_yn,
					stk_notc_yn
	FROM mmb_info
	WHERE mmb_reg_id = ?) mi`, pAppSessTknReqInfo.MmbRegId)
	dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB005' AND use_yn = 'Y') cc1 ON cc1.com_cd = mi.mmb_st_cd")
	dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB006' AND use_yn = 'Y') cc2 ON cc2.com_cd = mi.gndr_cd")
	dMmbInfo = dMmbInfo.Joins("LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MB007' AND use_yn = 'Y') cc3 ON cc3.com_cd = mi.mmb_grd_cd")

	// 회원 정보 검색
	if err := dMmbInfo.Find(&mmbInfo).Error; err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogError, "TestAppSessTknCre-->mmbInfo", err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, appSessTknReplyInfo
	}

	// 토큰 생성
	// pTknType(토큰타입), --> Public(B) : 최초 접속,  Private(P) : 로그인, Security(S) : 보안 적용
	// pCntnDvCd(접속구분코드), -->
	// pLgnDvCd(로그인구분코드), -->
	// pMmbNo(회원번호), -->
	// pMmbRegID(회원등록ID), -->
	// pMmbCntnIP(회원접속IP), -->
	// pUDID(앱UDID) -->
	token, encToken, tokenExpireDateTimeString, resultVal, errCd, errMsg := utility.MakeToken(db, "p", pAppSessTknReqInfo.CntnDvCd, pAppSessTknReqInfo.MmbSocCertCd, mmbInfo.MmbNo, mmbInfo.MmbRegId, pAppSessTknReqInfo.CntnIp, pAppSessTknReqInfo.Udid, pAppSessTknReqInfo.MbleOsCd, "")
	utility.PrintLog(nil, bcncommon.SystemLogInfo, "IssTkn-->token", token)
	utility.PrintLog(nil, bcncommon.SystemLogInfo, "IssTkn-->tokenVal", encToken)
	utility.PrintLog(nil, bcncommon.SystemLogInfo, "IssTkn-->resultVal", resultVal)
	utility.PrintLog(nil, bcncommon.SystemLogInfo, "IssTkn-->errCd", errCd)
	utility.PrintLog(nil, bcncommon.SystemLogInfo, "IssTkn-->errMsg", errMsg)

	// 토큰 저장
	rClient := utility.RedisInit()
	defer rClient.Close()
	newRedisTokenInfo := bmlmafiacommon.RedisTokenInfo{
		TokenInfo:           token,
		RsaPrivateKey:       "",
		RsaPublicKey:        "",
		AppRsaPublicKey:     "",
		SessionAesKey:       "",
		CurCntnHr:           "",
		TokenExpireDateTime: tokenExpireDateTimeString,
	}
	err := rClient.SetKey(encToken, &newRedisTokenInfo, 0) // time.Minute*1
	if err != nil {
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, appSessTknReplyInfo
	}

	appSessTknReplyInfo.SessTkn = encToken
	appSessTknReplyInfo.UpdateCd = "AP00300001"
	appSessTknReplyInfo.LnkCd = ""
	appSessTknReplyInfo.LnkScrnCd = ""
	appSessTknReplyInfo.NotcCtt = ""
	appSessTknReplyInfo.LnkUrl = ""

	return true, "", "", appSessTknReplyInfo
}

// BizWltCreReqInfo : 업무 지갑 생성 요청 정보
// @Summary :
// @Description :
func BizWltCreReqInfo(db *gorm.DB, pBizWltCre *bmlmafiacommon.BizWltCre) (bool, string, string) {

	var (
		localKeystorePath string
		wltNm             string
	)

	// 생성하고자 하는 업무지갑의 체인에 따른 분기
	switch pBizWltCre.BlkchnDvCd {
	case "BC00100001":
		localKeystorePath = bmlcommon.GetConfig().KeyFileEthKeyStore
		wltNm = "Klaytn"

	case "BC00100002":
		localKeystorePath = bmlcommon.GetConfig().KeyFileKlayKeyStore
		wltNm = "Eth"

	case "BC00100003":
		localKeystorePath = bmlcommon.GetConfig().KeyFilePolygonKeyStore
		wltNm = "Polygon"

	default:
		utility.PrintLog(nil, bcncommon.SystemLogError, "BizWltCreReqInfo", fmt.Sprintf("invalid BlkchnDvCd= %s\n", pBizWltCre.BlkchnDvCd))
		return false, bcnmafiacommon.E000900001, bcnmafiacommon.E000900001Msg
	}

	bizWltRegID := utility.MakeBizID("BW", 4)
	isOk, errMsg, account, hashed := klaytnsdkservice.CreateAccount(localKeystorePath, pBizWltCre.BlkchnDvCd, bizWltRegID)
	if !isOk {
		utility.PrintLog(nil, bcncommon.SystemLogError, "BizWltCreReqInfo-->CreateBizAccount")
		utility.PrintLog(nil, bcncommon.SystemLogError, bcnmafiacommon.E000900001, isOk, errMsg)
		return false, bcnmafiacommon.E000900001, bcnmafiacommon.E000900001Msg
	}
	address := account.Address.Hex()

	LocalkeyPath := account.URL.Path
	utility.PrintLog(nil, bcncommon.SystemLogDebug, "BizWltCreReqInfo->account.URL.Path", LocalkeyPath)

	// api 성공 실패여부와 관계없이 로컬에 생성된 키파일 삭제
	defer klaytnsdkutility.DeleteLocalKeyFile(LocalkeyPath)

	// Presigned업로드 URL가져옴
	keyPath := filepath.Join(pBizWltCre.BlkchnDvCd, address, address+".json")
	isOkURL, err, uploadURL := klaytnsdkutility.GetKeyUploadURL(keyPath, bcnmafiacommon.MafiaBucketBwKeyFile)
	if !isOkURL {
		utility.PrintLog(nil, bcncommon.SystemLogError, "BizWltCreReqInfo-->GetKeyUploadURL", "keyPath", keyPath, "bucket", bcnmafiacommon.MafiaBucketBwKeyFile)
		utility.PrintLog(nil, bcncommon.SystemLogError, bcnmafiacommon.E000900001, err.Error())
		return false, bcnmafiacommon.E000900001, bcnmafiacommon.E000900001Msg
	}

	// 키파일 업로드
	ok, errMsg := klaytnsdkutility.UploadKeyFile(LocalkeyPath, uploadURL)
	if !ok {
		utility.PrintLog(nil, bcncommon.SystemLogError, "BizWltCreReqInfo-->UploadKeyFile", errMsg)
		utility.PrintLog(nil, bcncommon.SystemLogError, bcnmafiacommon.E000900001, errMsg)
		return false, bcnmafiacommon.E000900001, bcnmafiacommon.E000900001Msg
	}

	srvrTime, errMsg := utility.GetSrvrTime(db)
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(nil, bcncommon.SystemLogError, "BizWltCreReqInfo-->GetSrvrTime")
		utility.PrintLog(nil, bcncommon.SystemLogError, bcnmafiacommon.E000900001, errMsg)
		klaytnsdkutility.DeleteRemoteKeyFile(LocalkeyPath, address, address, bcnmafiacommon.MafiaBucketBwKeyFile) // 버킷에 생성된 지갑키 삭제
		return false, bcnmafiacommon.E000900001, bcnmafiacommon.E000900001Msg
	}

	// 암호화된 비밀번호
	password := utility.Ase256cbcEnc(hashed, bcnmafiacommon.Wk)

	// biz_wlt 테이블에 생성될 데이터셋
	bizWltData := dbmlmafiacommon.BizWlt{
		BizWltRegId: bizWltRegID,
		BlkchnDvCd:  pBizWltCre.BlkchnDvCd,
		UtlzDvCd:    pBizWltCre.UtlzDvCd,
		WltNm:       wltNm,
		WltStCd:     "WL00100001",
		WltAddr:     address[2:],
		WltPsw:      password,
		HoldCoinQnt: decimal.Zero,
		HoldTknQnt:  decimal.Zero,
		Regdt:       srvrTime,
	}

	// 트랜잭션 Start
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 업무지갑 생성
	if err := tx.Create(&bizWltData).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(nil, bcncommon.SystemLogError, "BizWltCreReqInfo-->Create")
		utility.PrintLog(nil, bcncommon.SystemLogError, bcnmafiacommon.E000900001, err.Error())
		klaytnsdkutility.DeleteRemoteKeyFile(LocalkeyPath, address, address, bcnmafiacommon.MafiaBucketBwKeyFile) // 버킷에 생성된 지갑키 삭제
		return false, bcnmafiacommon.E000900001, bcnmafiacommon.E000900001Msg
	}

	// 토큰 사용을 포함하는 이용구분코드 목록으로 이에 해당할 시 토큰지갑 생성
	tknIclsUtlzDvCds := []string{"BC00700002", "BC00700004", "BC00700006", "BC00700007"}
	for _, utlzDvCd := range tknIclsUtlzDvCds {
		if pBizWltCre.UtlzDvCd == utlzDvCd {

			var coinTknCd string
			dbTknComCd := tx.Select("com_cd").Table("com_cd_info").Where("prts_com_cd = ? AND use_yn = 'Y'", pBizWltCre.BlkchnDvCd).Find(&coinTknCd)
			if err := dbTknComCd.Error; err != nil {
				tx.Rollback()
				utility.PrintLog(nil, bcncommon.SystemLogError, "BizWltCreReqInfo-->Take(&coinTknCd)")
				utility.PrintLog(nil, bcncommon.SystemLogError, bcnmafiacommon.E000900001, err.Error())
				return false, bcnmafiacommon.E000900001, bcnmafiacommon.E000900001Msg
			}

			if dbTknComCd.RowsAffected < 1 {
				tx.Rollback()
				utility.PrintLog(nil, bcncommon.SystemLogError, bcnmafiacommon.E000900015, err.Error())
				return false, bcnmafiacommon.E000900015, bcnmafiacommon.E000900015Msg
			}

			bizWltTknData := dbmlmafiacommon.BizWltTkn{
				BizWltRegId: bizWltRegID,
				CoinTknCd:   coinTknCd,
				UseYn:       "Y",
				HoldTknQnt:  decimal.Zero,
				Regdt:       srvrTime,
			}

			// 토큰지갑 생성
			if err := tx.Create(&bizWltTknData).Error; err != nil {
				tx.Rollback()
				utility.PrintLog(nil, bcncommon.SystemLogError, "BizWltCreReqInfo-->Create")
				utility.PrintLog(nil, bcncommon.SystemLogError, bcnmafiacommon.E000900001, err.Error())
				return false, bcnmafiacommon.E000900001, bcnmafiacommon.E000900001Msg
			}

			break
		}
	}

	// 트랜잭션 COMMIT or 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		utility.PrintLog(nil, bcncommon.SystemLogError, "MafCrdMingReqJob->Commit Error")
		utility.PrintLog(nil, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400010, txErr.Error())
		return false, bcnmafiacommon.E000900001, bcnmafiacommon.E000900001Msg
	}

	fmt.Println("biz_wlt_reg_id: " + bizWltRegID)
	fmt.Println("wlt_addr: " + address)
	fmt.Println("password: " + hashed)

	return true, "", ""
}

// PintChagProc : 포인트 충전 처리
// @Summary :
// @Description :
func PintChagProc(db *gorm.DB, pRequest *bmlmafiacommon.PintChagProcReq) (bool, string, string, bmlmafiacommon.PintChagProcReply) {

	var reply bmlmafiacommon.PintChagProcReply

	ok, errCd, errMsg, pMmbInfo := GetMmbInfo(db, "", pRequest.MmbNo)
	if !ok {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintChagProc->GetMmbInfo", errCd, errMsg)
		return false, bcnmafiacommon.E001900001, bcnmafiacommon.E001900001Msg, reply
	}

	var pint dbmlmafiapint.Pint
	dbPint := db.Select("p.pint_reg_id").Table("pint p").Where("p.pint_st_cd = ? AND p.pint_dv_cd = ?", bcnmafiapint.PintStUse, bcnmafiapint.PintDvCdPy)
	if err := dbPint.Take(&pint).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintChagProc->Take", err.Error())
		return false, bcnmafiacommon.E001900001, bcnmafiacommon.E001900001Msg, reply
	}

	var pintChagInfo dbmlmafiapint.PintChagInfo
	dbPintChagInfo := db.Table("pint_chag_info pci")
	dbPintChagInfo = dbPintChagInfo.Where("pci.pint_reg_id = ? AND pci.pint_chag_no = ? AND use_yn = 'Y'", pint.PintRegId, pRequest.PintChagNo)
	if err := dbPintChagInfo.Take(&pintChagInfo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintLegtPch->Take(&pintChagInfo)", err.Error())
		return false, bcnmafiacommon.E001900003, bcnmafiacommon.E001900003Msg, reply
	}

	ok, errCd, errMsg, mmbHoldPint := GetMmbHoldPint(db, pMmbInfo.MmbRegId, pint.PintRegId)
	if !ok {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintLegtPch->GetMmbHoldPint", errCd, errMsg)
		return false, bcnmafiacommon.E001900003, bcnmafiacommon.E001900003Msg, reply
	}

	srvrTime, _ := utility.GetSrvrTime(db)

	// '결제중' 상태의 충전결제정보 생성
	pintChagPmtInfo := dbmlmafiapint.PintChagPmtInfo{
		PintChagPmtRegId: utility.MakeBizID(bcnmafiapint.PrefixRegIdPintChagPmt, bcnmafiapint.SuffixRegId4),
		ChagPmtNo:        utility.MakeBizNumber(bcnmafiapint.PrefixNoPintChagPmt, bcnmafiapint.SuffixNo18),
		MmbRegId:         pMmbInfo.MmbRegId,
		PintChagRegId:    pintChagInfo.PintChagRegId,    // 충전정보의 등록 ID
		ChagPint:         pintChagInfo.ChagPint,         // 충전정보의 충전 포인트
		PmtAmt:           pintChagInfo.ChagPmtAmt,       // 충전정보의 충전 결제금액
		MbleOsCd:         pintChagInfo.MbleOsCd,         // 충전정보의 모바일 OS 코드
		ItlmMmsCnt:       0,                             // 할부 개월수
		PmtTypCd:         bcnmafiacart.PmtTypCreditCard, // 신용카드
		PmtReqdt:         srvrTime,                      // 결제요청일
		PmtStCd:          bcnmafiacart.PmtStPaying,      // 결제중 -> 결제완료 or 결제실패 업데이트
	}

	if err := db.Table("pint_chag_pmt_info").Create(&pintChagPmtInfo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintLegtPch->Create(PintChagPmtInfo)", err.Error())
		return false, bcnmafiacommon.E001900003, bcnmafiacommon.E001900003Msg, reply
	}

	// --------- 신용카드 결제 시작 ---------
	//
	// // PG 액세스 토큰 획득
	// payAcsTkn, err := GetPGAcsTkn(pMmbInfo)
	// if err != nil {
	// 	utility.PrintLog(pMmbInfo, bcncommon.SystemLogHookMSTeams, "PintLegtPch->GetPGAcsTkn", err.Error())
	// 	return false, bcnmafiacommon.E001900001, bcnmafiacommon.E001900001Msg
	// }
	//
	// var cardCate string
	// switch mmbLegtPmtMetdInfo.PmtMetdDvCd {
	// case bcnmafiacommon.PmtMetdDvPsnl: // 개인
	// 	cardCate = "0"
	// case bcnmafiacommon.PmtMetdDvCrpn: // 법인
	// 	cardCate = "1"
	// }
	//
	// withVatPrice := decimal.NewFromInt(pintChagInfo.ChagPmtAmt)
	// vat := withVatPrice.Div(decimal.NewFromInt(11)).Floor() // VAT 소수점 버림
	//
	// // 빌키결제 요청정보 생성
	// payInfo := utility.BillKeyPayReq{
	// 	BillingToken: mmbLegtPmtMetdInfo.PmtTkn,        // 빌키
	// 	BuyerTel:     pMmbInfo.CphoneNo,                // 휴대폰번호
	// 	CardCate:     cardCate,                         // 개인 법인 구분
	// 	GoodsName:    pintChagInfo.PintChagNm,          // 상품명 	 ex) 100 불렛
	// 	Payload:      pintChagPmtInfo.PintChagPmtRegId, // 가맹점데이터 ex) PC20230102010203aBc1
	// 	Installment:  "0",                              // 할부개월수
	// 	ProductType:  1,                                // 1: 디지털컨텐츠
	// 	TestPay:      bmlcommon.GetConfig().PgTestYn,   // Y인 경우 추후 결제 취소됨
	// 	TaxFlag:      "00",                             // '00': 과세
	// 	TotalAmount:  withVatPrice.String(),            // 결제금액
	// 	VatAmount:    vat.String(),                     // VAT 금액
	// }
	//
	// err, payRes := utility.BillKeyApiRequest(payAcsTkn, "billkeypay", payInfo)
	// if err != nil {
	// 	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintLegtPch-->BillKeyApiRequest", err.Error())
	// 	return false, bcnmafiacommon.E001900001, bcnmafiacommon.E001900001Msg
	// }
	//
	// /*
	// 	pseudo code
	// 	if 결제실패 {
	// 		pint_chag_pmt_info 			-> 상태코드[결제실패] 업데이트
	// 		if update fail {
	// 			팀즈 알림
	// 		}
	// 	}
	// 	else 결제성공 {
	// 		pint_chag_pmt_info 			-> PG응답 업데이트
	// 		transaction {
	// 			1. pint_acml 			-> 적립 데이터 생성
	// 			2. pint_chag_pmt_info 	-> 상태코드[결제완료], 결제완료일 업데이트
	// 			3. pint 				-> 충전 포인트, 적립 포인트 업데이트 (string Exec)
	// 			4. mmb_hold_pint 		-> 보유 포인트 업데이트 (string Exec)
	// 		}
	// 		if commit failed {
	// 			상태코드[결제실패], 결제취소일 업데이트
	// 			망취소
	// 			if 망취소 실패 {
	// 				팀즈 알림
	// 			}
	// 		}
	// 	}
	// */
	// scssYn := utility.ResValidator(&payRes).ResValid()
	// if !scssYn {
	// 	pintChagPmtInfo.PmtStCd = bcnmafiacart.PmtStPmtFlr // 결제실패
	// 	if err := db.Model(&pintChagPmtInfo).Updates(&pintChagPmtInfo).Error; err != nil {
	// 		utility.PrintLog(pMmbInfo, bcncommon.SystemLogHookMSTeams, "PintLegtPch->Updates", fmt.Sprintf("payment failed AND also failed to update PmtStCd to 'failure': %#v", pintChagPmtInfo))
	// 		utility.PrintLog(pMmbInfo, bcncommon.SystemLogHookMSTeams, "PintLegtPch->Updates", err.Error())
	// 	}
	//
	// 	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintLegtPch", fmt.Sprintf("payment failed, PintChagPmtRegId: %v", pintChagPmtInfo.PintChagPmtRegId))
	// 	return false, bcnmafiacommon.E001900009, bcnmafiacommon.E001900009Msg
	// }
	//
	// // 결제성공 로그 transeq, ID로 승인 취소 가능
	// utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "PintLegtPch->payInfo", fmt.Sprintf("payment success->PintChagPmtRegId: %v, approvalNumber: %v, transeq: %v, ID: %v", pintChagPmtInfo.PintChagPmtRegId, *payRes.Content.ApprovalNumber, *payRes.Content.Transeq, *payRes.Content.ID))

	// 결제성공 시 상태코드를 제외한 PG정보를 먼저 업데이트함
	pmtCplDt, _ := utility.GetSrvrTime(db)
	pintChagPmtInfo.PmtCpldt = sql.NullTime{Time: pmtCplDt, Valid: true} // 결제완료일
	pintChagPmtInfo.PmtStCd = bcnmafiacart.PmtStCompletePayment
	// pintChagPmtInfo.LegtPmtApvNo = sql.NullString{String: *payRes.Content.ApprovalNumber, Valid: true} // 법정화폐결제승인번호
	// pintChagPmtInfo.PgOrdrNo = sql.NullString{String: *payRes.Content.OrderNo, Valid: true}            // PG주문번호
	// pintChagPmtInfo.PgTrscNo = sql.NullString{String: *payRes.Content.ID, Valid: true}                 // PG트랜잭션번호
	// pintChagPmtInfo.LegtTrsnNo = sql.NullString{String: *payRes.Content.Transeq, Valid: true}          // 법정화폐거래번호
	if err := db.Updates(&pintChagPmtInfo).Error; err != nil {
		// utility.PrintLog(pMmbInfo, bcncommon.SystemLogHookMSTeams, "PintLegtPch->Updates(&pintChagPmtInfo)", fmt.Sprintf("payment success->PintChagPmtRegId: %v, approvalNumber: %v, transeq: %v, ID: %v", pintChagPmtInfo.PintChagPmtRegId, *payRes.Content.ApprovalNumber, *payRes.Content.Transeq, *payRes.Content.ID))
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PintLegtPch->Updates(&pintChagPmtInfo)", err.Error())
		return false, bcnmafiacommon.E001900008, bcnmafiacommon.E001900008Msg, reply
	}

	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()
	if ok, err := PintAcmlProcWithTx(tx, pMmbInfo, mmbHoldPint.HoldPint, pintChagPmtInfo.ChagPint, bcnmafiapint.PintAcmlCdChag, pintChagPmtInfo.PintChagPmtRegId); !ok {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogHookMSTeams, "PintLegtPch->PintAcmlProcWithTx", err.Error())
		return false, bcnmafiacommon.E001900008, bcnmafiacommon.E001900008Msg, reply
	}

	// 트랜잭션 COMMIT or 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogHookMSTeams, "PintLegtPch->Commit Error", txErr.Error())
		return false, bcnmafiacommon.E001900008, bcnmafiacommon.E001900008Msg, reply
	}

	reply.ChagBefPint = mmbHoldPint.HoldPint
	reply.ChagAfPint = mmbHoldPint.HoldPint + pintChagInfo.ChagPint

	return true, "", "", reply
}
