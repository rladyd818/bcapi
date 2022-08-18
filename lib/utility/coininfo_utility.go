package utility

import (
	bcncommon "bcapi/com/bizconst/common"
	dbmlcommon "bcapi/database/dbmodels/common"
	"encoding/json"
	"io/ioutil"
	"math/big"
	"net/http"
	"strconv"
	"strings"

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

// GetPrice 코인 openAPI
func GetPrice(coinType string) (dbmlcommon.CoinInfoData, error) {
	var (
		coinRData               coinReciveData      //
		calcuStringClosingPrice string         = "" //
	)

	resp, err := http.Get("https://api.bithumb.com/public/ticker/" + coinType)
	if err != nil {
		PrintLog(bcncommon.SystemLogInfo, "GetPrice->Get", err)
		return dbmlcommon.CoinInfoData{}, err
	}
	respBody, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		PrintLog(bcncommon.SystemLogInfo, "GetPrice->Create", err)
		return dbmlcommon.CoinInfoData{}, err
	}

	coinTypeInfo := strings.Split(coinType, "_")
	coinName := coinTypeInfo[0]

	err = json.Unmarshal(respBody, &coinRData)
	if err != nil {
		PrintLog(bcncommon.SystemLogInfo, "GetPrice->Unmarshal", err)
		return dbmlcommon.CoinInfoData{}, err
	}

	// ETH 작은단위
	if coinName == "ETH" {
		if len(coinRData.coinRcInfo.closingPrice) > 0 {
			cacuClosingPrice, err := strconv.ParseFloat(coinRData.coinRcInfo.closingPrice, 32)
			if err != nil {
				PrintLog(bcncommon.SystemLogInfo, "GetPrice->ParseFloat", err)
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
		PrintLog(bcncommon.SystemLogInfo, "CoinReg->GetPrice(ETH_KRW)", err)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}
	klay, err := GetPrice("KLAY_KRW")
	if err != nil {
		PrintLog(bcncommon.SystemLogInfo, "CoinReg->GetPrice(KLAY_KRW)", err)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	//COIN 등록
	coinInfo := []dbmlcommon.CoinInfoData{}
	coinInfo = append(coinInfo, eth)
	coinInfo = append(coinInfo, klay)

	if err := tx.Create(&coinInfo).Error; err != nil {
		PrintLog(bcncommon.SystemLogInfo, "CoinReg->Create", err)
		tx.Rollback()
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		PrintLog(bcncommon.SystemLogInfo, "CoinReg->Commit", txErr)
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
