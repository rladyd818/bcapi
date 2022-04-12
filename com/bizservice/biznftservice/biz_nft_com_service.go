package biznftservice

import (
	bcncommon "bcapi/com/bizconst/common"
	dbmlnft "bcapi/database/dbmodels/nft"
	"bcapi/lib/utility"
	"encoding/json"
	"fmt"
	"gorm.io/gorm"
	"io/ioutil"
	"net/http"
	"strconv"
	"strings"
)

func init() {
}

type DataS struct {
	Data   Coin   `json:"data"`
	Status string `json:"status"`
}

//코인등록 요청정보
type Coin struct {
	OpeningPrice     string `json:"opening_price"`
	ClosingPrice     string `json:"closing_price"`
	MinPrice         string `json:"min_price"`
	MaxPrice         string `json:"max_price"`
	PrevClosingPrice string `json:"prev_closing_price"`
	Date             string `json:"date"`
}

// GetPrice 코인 openAPI
func GetPrice(coinType string) dbmlnft.Data {
	resp, err := http.Get("https://api.bithumb.com/public/ticker/" + coinType)
	if err != nil {
		panic(err)
	}
	respBody, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		panic(err)
	}

	coinTypeInfo := strings.Split(coinType, "_")
	coinName := coinTypeInfo[0]

	var COIN DataS
	_ = json.Unmarshal(respBody, &COIN)

	// ETH 작은단위
	if coinName == "ETH" || coinName == "BTC" {
		LowPrice := COIN.Data.ClosingPrice
		a, err := strconv.ParseFloat(LowPrice, 32)
		if err != nil {
			panic(err)
		}
		a = a * 0.001
		fmt.Println(a)
		LowPrice = strconv.FormatFloat(a, 'f', -1, 32)

		// 코인 정보 등록
		coinInfo := dbmlnft.Data{
			CoinName:         coinName,
			OpeningPrice:     COIN.Data.OpeningPrice,
			ClosingPrice:     LowPrice,
			MinPrice:         COIN.Data.MinPrice,
			MaxPrice:         COIN.Data.MaxPrice,
			PrevClosingPrice: COIN.Data.PrevClosingPrice,
			Date:             COIN.Data.Date,
		}
		return coinInfo

	} else {
		// 코인 정보 등록
		coinInfo := dbmlnft.Data{
			CoinName:         coinName,
			OpeningPrice:     COIN.Data.OpeningPrice,
			ClosingPrice:     COIN.Data.ClosingPrice,
			MinPrice:         COIN.Data.MinPrice,
			MaxPrice:         COIN.Data.MaxPrice,
			PrevClosingPrice: COIN.Data.PrevClosingPrice,
			Date:             COIN.Data.Date,
		}
		return coinInfo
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

	// 거래소 api
	//btc := GetPrice("BTC_KRW")
	eth := GetPrice("ETH_KRW")
	klay := GetPrice("KLAY_KRW")

	//COIN 등록
	coinInfo := []dbmlnft.Data{}
	coinInfo = append(coinInfo, eth)
	coinInfo = append(coinInfo, klay)
	//coinInfo = append(coinInfo, btc)

	if err := tx.Create(&coinInfo).Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogInfo, "", err.Error())
		tx.Rollback()
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 트랜잭션 COMMIT or 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	return true, "", ""
}
