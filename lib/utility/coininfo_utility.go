package utility

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	dbmlcommon "bcapi/database/dbmodels/common"
	"encoding/json"
	"errors"
	"io/ioutil"
	"math/big"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/driver/mysql"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"

	"gorm.io/gorm"
)

// 코인 수신 정보
type coinReciveData struct {
	coinRcInfo coinReciveInfo `json:"data"`
	coinStatus string         `json:"status"`
}

// 코인 수신 상세 정보
type coinReciveInfo struct {
	openingPrice     string `json:"opening_price"`
	closingPrice     string `json:"closing_price"`
	minPrice         string `json:"min_price"`
	maxPrice         string `json:"max_price"`
	prevClosingPrice string `json:"prev_closing_price"`
	coinDate         string `json:"date"`
}

const coinPriceSyncPeriod = 24 * time.Hour                       //11 * time.Minute
const coinPriceExprPeriod = coinPriceSyncPeriod + 5*time.Minute  //20 * time.Minute
const coinPriceSelfLoadThr = coinPriceSyncPeriod + 3*time.Minute //15 * time.Minute // db에서 가격 정보 획득 실패 또는 만료된 경우, 직접 정보 취득을 위한 대기 시간
const coinPriceRetryPeriod = 15 * time.Second

type coinSyncCtxType struct {
	db         *gorm.DB
	mu4Info    sync.Mutex
	exprTm     time.Time
	selfLoadTm time.Time
}

var coinSyncCtx coinSyncCtxType

type coinTknMrkpInfo struct {
	coinTknQnt decimal.Decimal
	legtPrice  decimal.Decimal
}

var coinTknPriceList = make(map[string]map[string]coinTknMrkpInfo)

func init() {
	if strings.Compare(GetConfig().SystemRunMode, bcncommon.SystemRunModeMafiaWebAPI) != 0 && strings.Compare(GetConfig().SystemRunMode, bcncommon.SystemRunModeMafiaMngWebAPI) != 0 {
		return
	}

	db, err := initDb(GetConfig().DataBaseTarget)
	if err != nil {
		PrintLog_Legacy(bcncommon.SystemLogError, "init(coin_utility)->initDb", err)
		return
	}

	coinSyncCtx.db = db
	var nextSync time.Duration
	nextSync, err = syncCoinPriceInfoFromDb(&coinSyncCtx)
	if err != nil {
		coinSyncCtx.exprTm = time.Now()
		coinSyncCtx.selfLoadTm = coinSyncCtx.exprTm

		nextSync = time.Second // need fast sync here!
		PrintLog_Legacy(bcncommon.SystemLogError, "init(coin_utility)->syncPriceInfoFromDb", err)
	}

	go func() {
		timer := time.NewTimer(nextSync)

		for {
			select {
			case <-timer.C:
				nextSync, err = syncCoinPriceInfoFromDb(&coinSyncCtx)
				if err != nil {
					if coinSyncCtx.selfLoadTm.Before(time.Now()) {
						_ = getPriceDirect(&coinSyncCtx, "")
					}
				}

				timer = time.NewTimer(nextSync)
			}
		}
	}()
}

// due to cycle import issue, added db-init function below
func initDb(target string) (*gorm.DB, error) {
	dbConfig := target
	gormConfig := &gorm.Config{NamingStrategy: schema.NamingStrategy{SingularTable: true}}

	if strings.Compare(useConfig.SystemLogFlag, "Y") == 0 {
		gormConfig = &gorm.Config{Logger: logger.Default.LogMode(logger.Info)}
	}

	db, err := gorm.Open(mysql.Open(dbConfig), gormConfig)

	db.Set("gorm:table_options", "charset=utf8mb4")

	if err != nil {
		PrintLog_Legacy(bcncommon.SystemLogError, "initDb", err)
		panic(err)
	}

	return db, err
}

// GetPrice 코인 openAPI
func GetPrice(coinType string) (dbmlcommon.CoinInfoData, error) {
	var (
		coinRData               coinReciveData      //
		calcuStringClosingPrice string         = "" //
	)

	resp, err := http.Get("https://api.bithumb.com/public/ticker/" + coinType)
	if err != nil {
		PrintLog_Legacy(bcncommon.SystemLogInfo, "GetPrice->Get", err)
		return dbmlcommon.CoinInfoData{}, err
	}
	respBody, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		PrintLog_Legacy(bcncommon.SystemLogInfo, "GetPrice->Create", err)
		return dbmlcommon.CoinInfoData{}, err
	}

	coinTypeInfo := strings.Split(coinType, "_")
	coinName := coinTypeInfo[0]

	err = json.Unmarshal(respBody, &coinRData)
	if err != nil {
		PrintLog_Legacy(bcncommon.SystemLogInfo, "GetPrice->Unmarshal", err)
		return dbmlcommon.CoinInfoData{}, err
	}

	// ETH 작은단위
	if coinName == "ETH" {
		if len(coinRData.coinRcInfo.closingPrice) > 0 {
			cacuClosingPrice, err := strconv.ParseFloat(coinRData.coinRcInfo.closingPrice, 32)
			if err != nil {
				PrintLog_Legacy(bcncommon.SystemLogInfo, "GetPrice->ParseFloat", err)
				return dbmlcommon.CoinInfoData{}, err
			}
			cacuClosingPrice = cacuClosingPrice * 0.001
			calcuStringClosingPrice = strconv.FormatFloat(cacuClosingPrice, 'f', -1, 32)
		}

		// 코인 등록 정보 설정
		coinInfo := dbmlcommon.CoinInfoData{
			CoinName:         coinName,
			OpeningPrice:     coinRData.coinRcInfo.openingPrice,
			ClosingPrice:     calcuStringClosingPrice,
			MinPrice:         coinRData.coinRcInfo.minPrice,
			MaxPrice:         coinRData.coinRcInfo.maxPrice,
			PrevClosingPrice: coinRData.coinRcInfo.prevClosingPrice,
			Date:             coinRData.coinRcInfo.coinDate,
		}
		return coinInfo, nil

	} else {
		// 코인 등록 정보 설정
		coinInfo := dbmlcommon.CoinInfoData{
			CoinName:         coinName,
			OpeningPrice:     coinRData.coinRcInfo.openingPrice,
			ClosingPrice:     coinRData.coinRcInfo.closingPrice,
			MinPrice:         coinRData.coinRcInfo.minPrice,
			MaxPrice:         coinRData.coinRcInfo.maxPrice,
			PrevClosingPrice: coinRData.coinRcInfo.prevClosingPrice,
			Date:             coinRData.coinRcInfo.coinDate,
		}
		return coinInfo, nil
	}

}

// CoinReg : COIN 등록
func CoinReg(db *gorm.DB) (bool, string, string) {

	// 트랜잭션 Start
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 거래소 api 호출하여 코인 정보 조회
	eth, err := GetPrice("ETH_KRW")
	if err != nil {
		PrintLog_Legacy(bcncommon.SystemLogInfo, "CoinReg->GetPrice(ETH_KRW)", err)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}
	klay, err := GetPrice("KLAY_KRW")
	if err != nil {
		PrintLog_Legacy(bcncommon.SystemLogInfo, "CoinReg->GetPrice(KLAY_KRW)", err)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	//COIN 등록
	coinInfo := []dbmlcommon.CoinInfoData{}
	coinInfo = append(coinInfo, eth)
	coinInfo = append(coinInfo, klay)

	if err := tx.Create(&coinInfo).Error; err != nil {
		PrintLog_Legacy(bcncommon.SystemLogInfo, "CoinReg->Create", err)
		tx.Rollback()
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		PrintLog_Legacy(bcncommon.SystemLogInfo, "CoinReg->Commit", txErr)
		tx.Rollback()
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	return true, "", ""
}

// function name : FloatStrToBigInt
// @Summary : "0.00001"과 같이 string타입으로 전달된 float형 데이터를 코인 exponent로 계산하여 반환한다.
// @Description :
// @Param floatStr string
// @Return *big.Int
func FloatStrToBigInt(floatStr string) *big.Int {
	var finalStr string

	numberArray := strings.Split(floatStr, ".")
	if len(numberArray) == 1 {
		//
		finalStr = numberArray[0] + "000000000000000000"
	}
	if len(numberArray) == 2 {
		decLen := len(numberArray[1]) // 소수점 이하 자리
		numLen := len(numberArray[0]) // 정수 자리

		// 소수점이하가 18자리 보다 많으면 에러
		if decLen > 18 {
			decLen = 18
		}

		prefix := numberArray[0] + numberArray[1][:decLen]
		finalStr = prefix
		loopNum := numLen + 18 // loop횟수
		for i := len(prefix); i < loopNum; i++ {
			finalStr += "0"
		}
	}
	ret := new(big.Int)
	ret.SetString(finalStr, 10)

	return ret
}

// function name : syncPriceInfoFromDb
// @Summary : 코인 가격을 db에서 가져오는 함수
// @Description :
// @Param floatStr : db *gorm.DB, blkchnDvCd, coinTknCd, legtDvCd string
// @Return : coinTknQnt, legtPrice decimal.Decimal, err error
func syncCoinPriceInfoFromDb(ctx *coinSyncCtxType) (nextSync time.Duration, err error) {
	var priceInfo []struct {
		BlkchnDvCd string          `gorm:"column:blkchn_dv_cd"`
		CoinTknCd  string          `gorm:"column:coin_tkn_cd"`
		LegtDvCd   string          `gorm:"column:legt_dv_cd"`
		CoinTknQnt decimal.Decimal `gorm:"column:coin_tkn_qnt"`
		LegtPrice  decimal.Decimal `gorm:"column:legt_price"`
		Moddt      time.Time       `gorm:"column:moddt"`
		Curdt      time.Time       `gorm:"column:curdt"`
	}

	dbPrice := ctx.db.Table("coin_mrkp_info")
	dbPrice = dbPrice.Select("blkchn_dv_cd, coin_tkn_cd, legt_dv_cd, coin_tkn_qnt, legt_price, moddt, now() AS curdt")
	dbPrice = dbPrice.Limit(100).Find(&priceInfo)
	if dbPrice.Error == nil && len(priceInfo) > 0 {
		// assume that moddt for all rows are the same
		elapsed := priceInfo[0].Curdt.Sub(priceInfo[0].Moddt)

		if elapsed >= coinPriceSyncPeriod {
			errMsg := "coinPrice info from db is expired"
			PrintLog_Legacy(bcncommon.SystemLogError, "syncCoinPriceInfoFromDb", errMsg)
			return coinPriceRetryPeriod, errors.New(errMsg)
		}

		coinSyncCtx.mu4Info.Lock()
		defer coinSyncCtx.mu4Info.Unlock()

		// erase all
		coinTknPriceList = make(map[string]map[string]coinTknMrkpInfo)

		// set coinPrice info
		for _, info := range priceInfo {
			if _, exist := coinTknPriceList[info.LegtDvCd]; !exist {
				coinTknPriceList[info.LegtDvCd] = make(map[string]coinTknMrkpInfo)
			}

			coinTknPriceList[info.LegtDvCd][info.CoinTknCd] = coinTknMrkpInfo{info.CoinTknQnt, info.LegtPrice}
		}

		now := time.Now()
		ctx.exprTm = now.Add(coinPriceExprPeriod - elapsed)
		ctx.selfLoadTm = now.Add(coinPriceSelfLoadThr - elapsed)

		return coinPriceSyncPeriod - elapsed + coinPriceRetryPeriod, nil
	} else {
		PrintLog_Legacy(bcncommon.SystemLogError, "syncCoinPriceInfoFromDb", "failed to read coinPrice info from db. err:", dbPrice.Error)
		return 10 * time.Second, dbPrice.Error // moddtInLocal is not set... so default time
	}
}

func getPriceDirect(ctx *coinSyncCtxType, legtDvCd string) (err error) {
	// temporal code for mafi
	mafiPriceInUsdt, errMafi := getMafiPriceInUsdt()
	if errMafi != nil {
		return errMafi
	}

	// add coinGecko's coin/token API-id below!
	apiIds := map[string]string{
		bcnmafiacommon.CoinTknEth:     "ethereum",
		bcnmafiacommon.CoinTknKlay:    "klay-token",
		bcnmafiacommon.CoinTknEthReap: "reapchain",
		"tempUSDT":                    "tether",
	}

	ids := ""
	for _, apiId := range apiIds {
		ids += apiId + ","
	}
	ids = ids[:len(ids)-1]

	var currencyStr string
	currencies := map[string]string{}
	if strings.Compare(legtDvCd, "") == 0 {
		currencyStr = "usd,krw"
		currencies[bcnmafiacommon.LegtKrw] = "krw"
		currencies[bcnmafiacommon.LegtUsd] = "usd"
	} else if strings.Compare(legtDvCd, bcnmafiacommon.LegtKrw) == 0 {
		currencyStr = "krw"
		currencies[bcnmafiacommon.LegtKrw] = "krw"
	} else if strings.Compare(legtDvCd, bcnmafiacommon.LegtUsd) == 0 {
		currencyStr = "usd"
		currencies[bcnmafiacommon.LegtUsd] = "usd"
	} else {
		return errors.New("unsupported legtDvCd")
	}

	resp, hErr := http.Get("https://api.coingecko.com/api/v3/simple/price?ids=" + ids + "&vs_currencies=" + currencyStr)
	if hErr != nil {
		return hErr
	}

	defer func() {
		if resp.Body.Close() != nil {
			PrintLog_Legacy(bcncommon.SystemLogError, "getPriceDirect", "failed to close response")
		}
	}()

	var coinInfo map[string]map[string]float64

	dec := json.NewDecoder(resp.Body)
	err = dec.Decode(&coinInfo)
	if err != nil {
		return err
	}

	priceList := make(map[string]map[string]coinTknMrkpInfo)
	for legtDvCd2, currency := range currencies {
		priceList[legtDvCd2] = make(map[string]coinTknMrkpInfo)

		for coinTknCd, apiId := range apiIds {
			if _, exist := coinInfo[apiId]; !exist {
				return errors.New("failed to get price info from CoinGecko")
			}

			if _, exist := coinInfo[apiId][currency]; !exist && coinInfo[apiId][currency] == 0 {
				return errors.New("failed to get price info from CoinGecko")
			}

			if strings.Compare(coinTknCd, "tempUSDT") == 0 {
				mafiPrice := coinInfo[apiId][currency] * mafiPriceInUsdt
				priceList[legtDvCd2][bcnmafiacommon.CoinTknKlayMafi] = coinTknMrkpInfo{decimal.NewFromFloat(1 / mafiPrice), decimal.NewFromFloat(mafiPrice)}
			} else {
				priceList[legtDvCd2][coinTknCd] = coinTknMrkpInfo{decimal.NewFromFloat(1 / coinInfo[apiId][currency]), decimal.NewFromFloat(coinInfo[apiId][currency])}
			}
		}
	}

	ctx.mu4Info.Lock()
	defer ctx.mu4Info.Unlock()

	coinTknPriceList = priceList

	now := time.Now()
	ctx.exprTm = now.Add(coinPriceExprPeriod)
	ctx.selfLoadTm = now.Add(coinPriceSelfLoadThr)

	//PrintLog_Legacy(bcncommon.SystemLogError, "getPriceDirect", "synced priceInfo directly.", coinPriceKlayUsd.coinTknQnt, coinPriceKlayUsd.legtPrice)

	return nil
}

func GetCoinLegtPriceRatio(coinTknCd, legtDvCd string) (coinTknQnt, legtPrice decimal.Decimal, err error) {
	coinSyncCtx.mu4Info.Lock()
	defer coinSyncCtx.mu4Info.Unlock()

	if _, exist := coinTknPriceList[legtDvCd]; !exist {
		return decimal.Zero, decimal.Zero, errors.New("unsupported legtDvCd")
	}

	if _, exist := coinTknPriceList[legtDvCd][coinTknCd]; !exist {
		return decimal.Zero, decimal.Zero, errors.New("unsupported coinTknCd")
	}

	// check whether it is expired and return
	if time.Now().After(coinSyncCtx.exprTm) {
		return decimal.Zero, decimal.Zero, errors.New("price info is expired")
	}

	return coinTknPriceList[legtDvCd][coinTknCd].coinTknQnt, coinTknPriceList[legtDvCd][coinTknCd].legtPrice, nil
}

func getMafiPriceInUsdt() (price float64, err error) {
	resp, hErr := http.Get("https://api.mexc.com/api/v3/avgPrice?symbol=MAFUSDT")
	if hErr != nil {
		PrintLog_Legacy(bcncommon.SystemLogError, "getMafiPriceInUsdt", hErr)
		return 0, hErr
	}

	defer func() {
		if resp.Body.Close() != nil {
			PrintLog_Legacy(bcncommon.SystemLogError, "getMafiPriceInUsdt", "failed to close response")
		}
	}()

	var respBody struct {
		Mins  int    `json:"mins"`
		Price string `json:"price"`
	}

	dec := json.NewDecoder(resp.Body)
	err = dec.Decode(&respBody)
	if err != nil {
		return 0, err
	}

	price, err = strconv.ParseFloat(respBody.Price, 64)
	if price == 0 {
		err = errors.New("failed to parse price info")
	}

	return price, err
}
