package utility

import (
	bcncommon "bcapi/com/bizconst/common"
	dbmlcommon "bcapi/database/dbmodels/common"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/goccy/go-json"
	"gorm.io/gorm"
)

// 당첨 번호 정보
type prizeReciveData struct {
	DrwtNo1 int `json:"drwtNo1"` // 첫번째 숫자
	DrwtNo2 int `json:"drwtNo2"` // 두번째 숫자
	DrwtNo3 int `json:"drwtNo3"` // 세번째 숫자
	DrwtNo4 int `json:"drwtNo4"` // 네번째 숫자
	DrwtNo5 int `json:"drwtNo5"` // 다섯번째 숫자
	DrwtNo6 int `json:"drwtNo6"` // 여섯번째 숫자
	BnusNo  int `json:"bnusNo"`  // 보너스 숫자
	DrwNo   int `json:"drwNo"`   // 회차
}

func getWeek(db *gorm.DB) int {
	t1, _ := time.Parse("20060102", "20021207")
	t2, _ := GetSrvrTime(db)
	dff := t2.Sub(t1).Hours() / 24
	return int(dff/7) + 1
}

// GetLottoPrize 로또 당첨 번호 open api
func GetLottoPrize(db *gorm.DB) (dbmlcommon.LotoWinNo, error) {
	var (
		prizeRData prizeReciveData //
	)

	round := getWeek(db)

	resp, err := http.Get("https://www.dhlottery.co.kr/common.do?method=getLottoNumber&drwNo=" + strconv.Itoa(round))
	if err != nil {
		PrintLog(nil, bcncommon.SystemLogInfo, "GetLottoPrize->Get", err)
		return dbmlcommon.LotoWinNo{}, err
	}
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		PrintLog(nil, bcncommon.SystemLogInfo, "GetLottoPrize->Create", err)
		return dbmlcommon.LotoWinNo{}, err
	}

	err = json.Unmarshal(respBody, &prizeRData)
	if err != nil {
		PrintLog(nil, bcncommon.SystemLogInfo, "GetLottoPrize->Unmarshal", err)
		return dbmlcommon.LotoWinNo{}, err
	}

	// 로또 당첨 정보 설정
	lotoWinInfo := dbmlcommon.LotoWinNo{
		SqnNo: prizeRData.DrwNo,
		No1:   prizeRData.DrwtNo1,
		No2:   prizeRData.DrwtNo2,
		No3:   prizeRData.DrwtNo3,
		No4:   prizeRData.DrwtNo4,
		No5:   prizeRData.DrwtNo5,
		No6:   prizeRData.DrwtNo6,
		No7:   prizeRData.BnusNo,
	}
	return lotoWinInfo, nil
}

// LottoWinNoReg : 로또 당첨 번호 등록
func LottoWinNoReg(db *gorm.DB) (bool, string, string) {

	// 트랜잭션 Start
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 회차별 로또 당첨 번호 조회
	lottoPrize, err := GetLottoPrize(db)
	if err != nil {
		tx.Rollback()
		PrintLog(nil, bcncommon.SystemLogInfo, "lottoPrize->GetLottoPrize(회차별)", err)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	//당첨번호 등록
	lottoWinReg := dbmlcommon.LotoWinNo{
		SqnNo: lottoPrize.SqnNo,
		No1:   lottoPrize.No1,
		No2:   lottoPrize.No2,
		No3:   lottoPrize.No3,
		No4:   lottoPrize.No4,
		No5:   lottoPrize.No5,
		No6:   lottoPrize.No6,
		No7:   lottoPrize.No7,
	}

	if err := tx.Create(&lottoWinReg).Error; err != nil {
		PrintLog(nil, bcncommon.SystemLogInfo, "lottoWinReg->Create", err)
		tx.Rollback()
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		PrintLog(nil, bcncommon.SystemLogInfo, "lottoWinReg->Commit", txErr)
		tx.Rollback()
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	return true, "", ""
}
