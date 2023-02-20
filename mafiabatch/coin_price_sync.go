package mafiabatch

import (
	bcncommon "bcapi/com/bizconst/common"
	"bcapi/lib/batch"
	"bcapi/lib/utility"
	"context"
	"encoding/json"
	"errors"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const coinPriceSyncUseExtTimer = true
const coinPriceSyncPeriod = 10 * time.Minute
const coinPriceSyncPeriodError = time.Minute
const coinTknCdUsdt = "tempUSDT"

const legtDvCdAll = ""
const legtDvCdKrw = "BC00800001"
const legtDvCdUsd = "BC00800002"

type legtPriceList map[string]float64

type coinPriceSyncCtx struct {
	bachExecCd string
	errCnt     int
}

type coinMrkpInfo struct {
	BlkchnDvCd string          `json:"blockchain_div_code" gorm:"primary_key; column:blkchn_dv_cd"` //블록체인구분코드
	CoinTknCd  string          `json:"coin_token_code" gorm:"primary_key; column:coin_tkn_cd"`      //코인토큰코드
	LegtDvCd   string          `json:"leglter_div_code" gorm:"primary_key; column:legt_dv_cd"`      //법정화폐구분코드
	CoinTknQnt decimal.Decimal `json:"coin_token_quantity" gorm:"column:coin_tkn_qnt"`              //코인토큰수량
	LegtPrice  decimal.Decimal `json:"leglter_price" gorm:"column:legt_price"`                      //화폐가격
	Moddt      time.Time       `json:"moddate" gorm:"column:moddt"`                                 //수정일
}

func setWork4CoinPriceSync(b *batch.Batch, workName, bachExecCd string, workArg interface{}) (w *batch.Work, err error) {
	_ = workArg

	w, err = b.NewTimerWork(100*time.Millisecond, coinPriceSyncTimerFunc, workName)
	if err != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "setWork4CoinPriceSync->NewPeriodicWork", err)
		return w, err
	}

	arg := coinPriceSyncCtx{bachExecCd, 0}
	w.SetArg(&arg)

	return w, err
}

func coinPriceSyncTimerFunc(w *batch.Work, ctx context.Context) (delay time.Duration, err error) {
	_ = ctx

	workCtx := w.GetArg().(*coinPriceSyncCtx)
	if workCtx == nil {
		return 100 * time.Millisecond, errors.New("WorkCtx is not ready")
	}

	var priceList map[string]legtPriceList
	status := "OK"

	priceList, err = getPriceListFromCoinGecko(legtDvCdAll)
	if err == nil {
		workCtx.errCnt = 0
	} else {
		priceList, err = getPriceListFromCoinMarketCap(legtDvCdAll)
		if err == nil {
			status = "Gecko(X)"
		} else {
			status = "Both(X)"
		}

		workCtx.errCnt++
		status += ": " + strconv.Itoa(workCtx.errCnt)
	}

	delay = coinPriceSyncPeriod
	db := w.MustGet("db").(*gorm.DB)

	now, errMsg := utility.GetSrvrTime(db)

	if err == nil && priceList != nil && strings.Compare(errMsg, "") == 0 {
		coinPriceList := make([]coinMrkpInfo, 0)

		for legtDvCd, priceInfo := range priceList {
			for coinTknCd, price := range priceInfo {
				info := coinMrkpInfo{
					BlkchnDvCd: tknBlkchnDvCd[coinTknCd],
					CoinTknCd:  coinTknCd,
					LegtDvCd:   legtDvCd,
					CoinTknQnt: decimal.NewFromFloat(1 / price),
					LegtPrice:  decimal.NewFromFloat(price),
					Moddt:      now,
				}
				coinPriceList = append(coinPriceList, info)
			}
		}

		dbCoinPrice := db.Table("coin_mrkp_info")
		dbCoinPrice = dbCoinPrice.Clauses(clause.OnConflict{UpdateAll: true})
		dbCoinPrice = dbCoinPrice.Create(coinPriceList)
		if dbCoinPrice.Error != nil {
			delay = coinPriceSyncPeriodError
		}

		if coinPriceSyncUseExtTimer && dbCoinPrice.Error == nil {
			delay = 0
			err = io.EOF
		}
	} else {
		delay = coinPriceSyncPeriodError
	}

	//if !coinPriceSyncUseExtTimer {
	//	_ = updateBachValue(db, workCtx.bachExecCd, status)
	//}

	return delay, err
}

func getPriceListFromCoinGecko(legtDvCd string) (priceList map[string]legtPriceList, err error) {
	// temp: coinGecko doesn't provide mafia token price info
	mafiPrice, errMafi := getMafiPriceInUsdt()
	if errMafi != nil {
		return nil, errMafi
	}

	// add coinGecko's coin/token API-id below!
	apiIds := map[string]string{
		coinTknCdEth:    "ethereum",
		coinTknCdKlaytn: "klay-token",
		coinTknCdReap:   "reapchain",
		coinTknCdUsdt:   "tether",
	}

	ids := ""
	for _, apiId := range apiIds {
		ids += apiId + ","
	}
	ids = ids[:len(ids)-1]

	var currencyStr string
	currencies := map[string]string{}
	if strings.Compare(legtDvCd, legtDvCdAll) == 0 {
		currencyStr = "usd,krw"
		currencies[legtDvCdKrw] = "krw"
		currencies[legtDvCdUsd] = "usd"
	} else if strings.Compare(legtDvCd, legtDvCdKrw) == 0 {
		currencyStr = "krw"
		currencies[legtDvCdKrw] = "krw"
	} else if strings.Compare(legtDvCd, legtDvCdUsd) == 0 {
		currencyStr = "usd"
		currencies[legtDvCdUsd] = "usd"
	} else {
		return nil, errors.New("unsupported legtDvCd")
	}

	resp, hErr := http.Get("https://api.coingecko.com/api/v3/simple/price?ids=" + ids + "&vs_currencies=" + currencyStr)
	if hErr != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "getPriceFromCoinGecko", hErr)
		return nil, hErr
	}

	defer func() {
		if resp.Body.Close() != nil {
			utility.PrintLog_Legacy(bcncommon.SystemLogError, "getPriceFromCoinGecko", "failed to close response")
		}
	}()

	var coinInfo map[string]map[string]float64
	dec := json.NewDecoder(resp.Body)
	err = dec.Decode(&coinInfo)
	if err != nil {
		return nil, err
	}

	priceList = map[string]legtPriceList{}
	for legtDvCd2, currency := range currencies {
		legtPrices := legtPriceList{}

		for coinTknCd, apiId := range apiIds {
			if _, exist := coinInfo[apiId]; !exist {
				return nil, errors.New("failed to get price info from CoinGecko")
			}

			if _, exist := coinInfo[apiId][currency]; !exist && coinInfo[apiId][currency] == 0 {
				return nil, errors.New("failed to get price info from CoinGecko")
			}

			if strings.Compare(coinTknCd, coinTknCdUsdt) == 0 {
				legtPrices[coinTknCdMafi] = mafiPrice * coinInfo[apiId][currency]
			} else {
				legtPrices[coinTknCd] = coinInfo[apiId][currency]
			}
		}

		priceList[legtDvCd2] = legtPrices
	}

	return priceList, nil
}

func getPriceListFromCoinMarketCap(legtDvCd string) (priceList map[string]legtPriceList, err error) {
	// temp: coinMarketCap doesn't provide mafia token price info
	mafiPrice, errMafi := getMafiPriceInUsdt()
	if errMafi != nil {
		return nil, errMafi
	}

	currencies := map[string]string{}
	if strings.Compare(legtDvCd, legtDvCdAll) == 0 {
		currencies[legtDvCdKrw] = "KRW"
		currencies[legtDvCdUsd] = "USD"
	} else if strings.Compare(legtDvCd, legtDvCdKrw) == 0 {
		currencies[legtDvCdKrw] = "KRW"
	} else if strings.Compare(legtDvCd, legtDvCdUsd) == 0 {
		currencies[legtDvCdUsd] = "USD"
	} else {
		return nil, errors.New("unsupported legtDvCd")
	}

	var legtPrices legtPriceList
	priceList = map[string]legtPriceList{}
	for legtDvCd2, currency := range currencies {
		legtPrices, err = getPriceFromCoinMarketCap(currency)
		if err != nil {
			return nil, err
		}

		if _, exist := legtPrices[coinTknCdUsdt]; exist {
			legtPrices[coinTknCdMafi] = mafiPrice * legtPrices[coinTknCdUsdt]
			delete(legtPrices, coinTknCdUsdt)
		}

		priceList[legtDvCd2] = legtPrices
	}

	return priceList, nil
}

func getPriceFromCoinMarketCap(convert string) (legtPrices legtPriceList, err error) {
	// add coinMarketCap's coin/token API-id below!
	apiIds := map[string]string{
		coinTknCdEth:    "1027",
		coinTknCdKlaytn: "4256",
		coinTknCdReap:   "7677",
		coinTknCdUsdt:   "825",
	}

	ids := ""
	for _, apiId := range apiIds {
		ids += apiId + ","
	}
	ids = ids[:len(ids)-1]

	// to find out id... "slug" string value can be found at coinMarketCap
	//req, hErr := http.NewRequest("GET", "https://pro-api.coinmarketcap.com/v2/cryptocurrency/quotes/latest?slug=tether&convert="+convert, nil)
	req, hErr := http.NewRequest("GET", "https://pro-api.coinmarketcap.com/v2/cryptocurrency/quotes/latest?id="+ids+"&convert="+convert, nil)
	if hErr != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "getPriceFromCoinMarketCap", hErr)
		return nil, hErr
	}

	req.Header.Set("Accepts", "application/json")
	req.Header.Add("X-CMC_PRO_API_KEY", "c5501a5f-5dae-48c7-8903-3dbcd69c62d9")

	client := &http.Client{}
	resp, cErr := client.Do(req)
	if cErr != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "getPriceFromCoinMarketCap", cErr)
		return nil, cErr
	}

	defer func() {
		if resp.Body.Close() != nil {
			utility.PrintLog_Legacy(bcncommon.SystemLogError, "getPriceFromCoinMarketCap", "failed to close response")
		}
	}()

	var respBody struct {
		Data map[string]struct {
			Id    int    `json:"id"`
			Slug  string `json:"slug"`
			Quote map[string]struct {
				Price float64 `json:"price"`
			} `json:"quote"`
		} `json:"data"`
	}

	dec := json.NewDecoder(resp.Body)
	err = dec.Decode(&respBody)
	if err != nil {
		return nil, err
	}

	legtPrices = legtPriceList{}
	for coinTknCd, apiId := range apiIds {
		if _, exist := respBody.Data[apiId]; !exist {
			return nil, errors.New("failed to get price info from CoinMarketCap")
		}

		if _, exist := respBody.Data[apiId].Quote[convert]; !exist && respBody.Data[apiId].Quote[convert].Price == 0 {
			return nil, errors.New("failed to get price info from CoinMarketCap")
		}

		legtPrices[coinTknCd] = respBody.Data[apiId].Quote[convert].Price
	}

	return legtPrices, nil
}

func getMafiPriceInUsdt() (price float64, err error) {
	resp, hErr := http.Get("https://api.mexc.com/api/v3/avgPrice?symbol=MAFUSDT")
	if hErr != nil {
		utility.PrintLog_Legacy(bcncommon.SystemLogError, "getMafiPriceInUsdt", hErr)
		return 0, hErr
	}

	defer func() {
		if resp.Body.Close() != nil {
			utility.PrintLog_Legacy(bcncommon.SystemLogError, "getMafiPriceInUsdt", "failed to close response")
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
