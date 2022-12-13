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
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const coinPriceSyncUseExtTimer = true
const coinPriceSyncPeriod = 10 * time.Minute
const coinPriceSyncPeriodError = time.Minute

type coinPriceSyncCtx struct {
	bachExecCd string
	errCnt     int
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
	} else {
		priceList, err = getPriceFromCoinMarketCap(legtDvCdUsd)
		if err == nil {
			status = "Gecko(X)"
			//utility.PrintLog(bcncommon.SystemLogError, "coinPriceSyncPeriodicFunc", "Ethereum Price (from CoinMarketCap):", priceList[coinTknCdEth])
			//utility.PrintLog(bcncommon.SystemLogError, "coinPriceSyncPeriodicFunc", "Klaytn Price (from CoinMarketCap):", priceList[coinTknCdKlaytn])
		} else {
			status = "Both(X)"
		}

		workCtx.errCnt++
		status += ": " + strconv.Itoa(workCtx.errCnt)
	}

	delay = coinPriceSyncPeriod
	db := w.MustGet("db").(*gorm.DB)

	if err == nil && priceList != nil {
		for coinTknCd, value := range priceList {
			updStr := map[string]interface{}{
				"coin_tkn_qnt": decimal.NewFromFloat(1 / value),
				"legt_price":   decimal.NewFromFloat(value),
				"moddt":        gorm.Expr("now()"),
			}

			dbCoinMrkpInfo := db.Table("coin_mrkp_info")
			dbCoinMrkpInfo = dbCoinMrkpInfo.Where("coin_tkn_cd = ? AND legt_dv_cd = ?", coinTknCd, legtDvCdUsd)
			dbCoinMrkpInfo = dbCoinMrkpInfo.Updates(updStr)
			if dbCoinMrkpInfo.Error != nil {
				delay = coinPriceSyncPeriodError
				err = dbCoinMrkpInfo.Error
				break
			} else if dbCoinMrkpInfo.RowsAffected == 0 {
				delay = coinPriceSyncPeriodError
				err = errors.New("failed to update 'coin_mrkp_info' table")
				break
			}
		}

		if coinPriceSyncUseExtTimer && err == nil {
			delay = 0
			err = io.EOF
		}
	} else {
		delay = coinPriceSyncPeriodError
	}

	if !coinPriceSyncUseExtTimer {
		_ = updateBachValue(db, workCtx.bachExecCd, status)
	}

	return delay, err
}

func getPriceFromCoinGecko(legtDvCd string) (priceList map[string]float64, err error) {
	var currency string
	if strings.Compare(legtDvCd, "BC00800001") == 0 {
		currency = "krw"
	} else if strings.Compare(legtDvCd, "BC00800002") == 0 {
		currency = "usd"
	} else {
		return nil, errors.New("unsupported legtDvCd")
	}

	resp, hErr := http.Get("https://api.coingecko.com/api/v3/simple/price?ids=ethereum,klay-token&vs_currencies=" + currency)
	if hErr != nil {
		utility.PrintLog(bcncommon.SystemLogError, "GetPriceFromCoinGecko", hErr)
		return nil, hErr
	}

	defer func() {
		if resp.Body.Close() != nil {
			utility.PrintLog(bcncommon.SystemLogError, "GetPriceFromCoinGecko", "failed to close response")
		}
	}()

	var coinInfo map[string]map[string]float64

	dec := json.NewDecoder(resp.Body)
	err = dec.Decode(&coinInfo)
	if err != nil {
		return nil, err
	} else {
		for _, coin := range coinInfo {
			if coin[currency] == 0 {
				return nil, errors.New("failed to get price info from CoinGecko")
			}
		}
	}

	priceList = make(map[string]float64)
	priceList[coinTknCdEth] = coinInfo["ethereum"][currency]
	priceList[coinTknCdKlaytn] = coinInfo["klay-token"][currency]

	return priceList, nil
}

func getPriceFromCoinMarketCap(legtDvCd string) (priceList map[string]float64, err error) {
	idEth := "1027"
	idKlay := "4256"

	var convert string
	if strings.Compare(legtDvCd, "BC00800001") == 0 {
		convert = "KRW"
	} else if strings.Compare(legtDvCd, "BC00800002") == 0 {
		convert = "USD"
	} else {
		return nil, errors.New("unsupported legtDvCd")
	}

	req, hErr := http.NewRequest("GET", "https://pro-api.coinmarketcap.com/v2/cryptocurrency/quotes/latest?id=1027,4256&convert="+convert, nil)
	if hErr != nil {
		utility.PrintLog(bcncommon.SystemLogError, "GetPriceFromCoinMarketCap", hErr)
		return nil, hErr
	}

	req.Header.Set("Accepts", "application/json")
	req.Header.Add("X-CMC_PRO_API_KEY", "c5501a5f-5dae-48c7-8903-3dbcd69c62d9")

	client := &http.Client{}
	resp, cErr := client.Do(req)
	if cErr != nil {
		utility.PrintLog(bcncommon.SystemLogError, "GetPriceFromCoinMarketCap", cErr)
		return nil, cErr
	}

	defer func() {
		if resp.Body.Close() != nil {
			utility.PrintLog(bcncommon.SystemLogError, "GetPriceFromCoinMarketCap", "failed to close response")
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
	} else {
		for _, coin := range respBody.Data {
			if coin.Quote[convert].Price == 0 {
				return nil, errors.New("failed to get price info from CoinMarketCap")
			}
		}
	}

	priceList = make(map[string]float64)
	priceList[coinTknCdEth] = respBody.Data[idEth].Quote[convert].Price
	priceList[coinTknCdKlaytn] = respBody.Data[idKlay].Quote[convert].Price

	return priceList, nil
}
