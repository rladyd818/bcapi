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
const coinTknCdUsdt = "xxUSDTxx"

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
		utility.PrintLog(bcncommon.SystemLogError, "setWork4CoinPriceSync->NewPeriodicWork", err)
		return w, err
	}

	arg := coinPriceSyncCtx{bachExecCd, 0}
	w.SetArg(&arg)

	return w, err
}

func coinPriceSyncTimerFunc(w *batch.Work, ctx context.Context) (delay time.Duration, err error) {
	workCtx := w.GetArg().(*coinPriceSyncCtx)
	if workCtx == nil {
		return 100 * time.Millisecond, errors.New("WorkCtx is not ready")
	}

	_ = ctx

	var priceList map[string]float64
	var legtDvCdUsd = "BC00800002"
	status := "OK"

	priceList, err = getPriceFromCoinGecko(legtDvCdUsd)
	if err == nil {
		workCtx.errCnt = 0
		//utility.PrintLog(bcncommon.SystemLogError, "coinPriceSyncPeriodicFunc", "Ethereum Price (from Gecko):", priceList[coinTknCdEth])
		//utility.PrintLog(bcncommon.SystemLogError, "coinPriceSyncPeriodicFunc", "Klaytn Price (from Gecko):", priceList[coinTknCdKlaytn])
		//utility.PrintLog(bcncommon.SystemLogError, "coinPriceSyncPeriodicFunc", "Mafi Price (from Gecko):", priceList[coinTknCdMafi])
		//utility.PrintLog(bcncommon.SystemLogError, "coinPriceSyncPeriodicFunc", "ReapChain Price (from Gecko):", priceList[coinTknCdReap])
	} else {
		priceList, err = getPriceFromCoinMarketCap(legtDvCdUsd)
		if err == nil {
			status = "Gecko(X)"
			//utility.PrintLog(bcncommon.SystemLogError, "coinPriceSyncPeriodicFunc", "Ethereum Price (from CoinMarketCap):", priceList[coinTknCdEth])
			//utility.PrintLog(bcncommon.SystemLogError, "coinPriceSyncPeriodicFunc", "Klaytn Price (from CoinMarketCap):", priceList[coinTknCdKlaytn])
			//utility.PrintLog(bcncommon.SystemLogError, "coinPriceSyncPeriodicFunc", "Mafi Price (from CoinMarketCap):", priceList[coinTknCdMafi])
			//utility.PrintLog(bcncommon.SystemLogError, "coinPriceSyncPeriodicFunc", "ReapChain Price (from CoinMarketCap):", priceList[coinTknCdReap])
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
		coinPriceList := make([]coinMrkpInfo, len(priceList), len(priceList))
		idx := 0

		for coinTknCd, value := range priceList {
			coinPriceList[idx].BlkchnDvCd = tknBlkchnDvCd[coinTknCd]
			coinPriceList[idx].CoinTknCd = coinTknCd
			coinPriceList[idx].LegtDvCd = legtDvCdUsd
			coinPriceList[idx].CoinTknQnt = decimal.NewFromFloat(1 / value)
			coinPriceList[idx].LegtPrice = decimal.NewFromFloat(value)
			coinPriceList[idx].Moddt = now

			idx++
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

func getPriceFromCoinGecko(legtDvCd string) (priceList map[string]float64, err error) {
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

	var currency string
	if strings.Compare(legtDvCd, "BC00800001") == 0 {
		currency = "krw"
	} else if strings.Compare(legtDvCd, "BC00800002") == 0 {
		currency = "usd"
	} else {
		return nil, errors.New("unsupported legtDvCd")
	}

	resp, hErr := http.Get("https://api.coingecko.com/api/v3/simple/price?ids=" + ids + "&vs_currencies=" + currency)
	if hErr != nil {
		utility.PrintLog(bcncommon.SystemLogError, "getPriceFromCoinGecko", hErr)
		return nil, hErr
	}

	defer func() {
		if resp.Body.Close() != nil {
			utility.PrintLog(bcncommon.SystemLogError, "getPriceFromCoinGecko", "failed to close response")
		}
	}()

	var coinInfo map[string]map[string]float64

	dec := json.NewDecoder(resp.Body)
	err = dec.Decode(&coinInfo)
	if err != nil {
		return nil, err
	}

	usdtPrice := float64(0)
	priceList = make(map[string]float64)
	for coinTknCd, apiId := range apiIds {
		if _, exist := coinInfo[apiId]; !exist {
			return nil, errors.New("failed to get price info from CoinGecko")
		}

		if _, exist := coinInfo[apiId][currency]; !exist && coinInfo[apiId][currency] == 0 {
			return nil, errors.New("failed to get price info from CoinGecko")
		}

		if strings.Compare(coinTknCd, coinTknCdUsdt) == 0 {
			usdtPrice = coinInfo[apiId][currency]
		} else {
			priceList[coinTknCd] = coinInfo[apiId][currency]
		}
	}

	mafiPrice, errMafi := getMafiPriceInUsdt()
	if errMafi != nil {
		return nil, errMafi
	}

	priceList[coinTknCdMafi] = mafiPrice * usdtPrice
	return priceList, nil
}

func getPriceFromCoinMarketCap(legtDvCd string) (priceList map[string]float64, err error) {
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

	var convert string
	if strings.Compare(legtDvCd, "BC00800001") == 0 {
		convert = "KRW"
	} else if strings.Compare(legtDvCd, "BC00800002") == 0 {
		convert = "USD"
	} else {
		return nil, errors.New("unsupported legtDvCd")
	}

	//req, hErr := http.NewRequest("GET", "https://pro-api.coinmarketcap.com/v2/cryptocurrency/quotes/latest?slug=tether&convert="+convert, nil)
	req, hErr := http.NewRequest("GET", "https://pro-api.coinmarketcap.com/v2/cryptocurrency/quotes/latest?id="+ids+"&convert="+convert, nil)
	if hErr != nil {
		utility.PrintLog(bcncommon.SystemLogError, "getPriceFromCoinMarketCap", hErr)
		return nil, hErr
	}

	req.Header.Set("Accepts", "application/json")
	req.Header.Add("X-CMC_PRO_API_KEY", "c5501a5f-5dae-48c7-8903-3dbcd69c62d9")

	client := &http.Client{}
	resp, cErr := client.Do(req)
	if cErr != nil {
		utility.PrintLog(bcncommon.SystemLogError, "getPriceFromCoinMarketCap", cErr)
		return nil, cErr
	}

	defer func() {
		if resp.Body.Close() != nil {
			utility.PrintLog(bcncommon.SystemLogError, "getPriceFromCoinMarketCap", "failed to close response")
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

	usdtPrice := float64(0)
	priceList = make(map[string]float64)
	for coinTknCd, apiId := range apiIds {
		if _, exist := respBody.Data[apiId]; !exist {
			return nil, errors.New("failed to get price info from CoinMarketCap")
		}

		if _, exist := respBody.Data[apiId].Quote[convert]; !exist && respBody.Data[apiId].Quote[convert].Price == 0 {
			return nil, errors.New("failed to get price info from CoinMarketCap")
		}

		if strings.Compare(coinTknCd, coinTknCdUsdt) == 0 {
			usdtPrice = respBody.Data[apiId].Quote[convert].Price
		} else {
			priceList[coinTknCd] = respBody.Data[apiId].Quote[convert].Price
		}
	}

	mafiPrice, errMafi := getMafiPriceInUsdt()
	if errMafi != nil {
		return nil, errMafi
	}

	priceList[coinTknCdMafi] = mafiPrice * usdtPrice
	return priceList, nil
}

func getMafiPriceInUsdt() (price float64, err error) {
	resp, hErr := http.Get("https://api.mexc.com/api/v3/avgPrice?symbol=MAFUSDT")
	if hErr != nil {
		utility.PrintLog(bcncommon.SystemLogError, "getMafiPriceInUsdt", hErr)
		return 0, hErr
	}

	defer func() {
		if resp.Body.Close() != nil {
			utility.PrintLog(bcncommon.SystemLogError, "getMafiPriceInUsdt", "failed to close response")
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
