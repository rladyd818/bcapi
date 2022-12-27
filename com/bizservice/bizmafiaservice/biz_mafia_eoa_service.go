package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bmlmafiaeoa "bcapi/com/bizmodels/mafia/eoa"
	"bcapi/lib/utility"
	"gorm.io/gorm"
	"strings"
	"time"
)

func init() {
}

// @Summary : 유니온카드회원전송
// @Description :
// @Param db *gorm.DB, pUninCrdMmbTrmsReqInfo bmlmafiaeoa.UninCrdMmbTrmsReqInfo
// @Return bool, string, string
func UninCrdMmbTrms(db *gorm.DB, pUninCrdMmbTrmsReqInfo bmlmafiaeoa.UninCrdMmbTrmsReqInfo) (bool, string, string) {

	var (
		newCoopcoMmbCntnHr         bmlmafiaeoa.CoopcoMmbCntnHr                                                        // 제휴사회원접속정보
		newCoopcoMmbNftTrmsLog     bmlmafiaeoa.CoopcoMmbNftTrmsLog                                                    // 제휴사회원nft전송로그
		uninCrdMmbTrmsReqInfoMmbNo string                          = "EOA_UNINCRD_MEM" + pUninCrdMmbTrmsReqInfo.MmbNo // 제휴사유니온카드회원번호
		coopcoMmbNftTrmsHash       string                          = ""                                               // Redis 제휴사회원nft전송로그저장키
	)

	// Redis Client 생성
	rClient := utility.RedisInit()
	defer rClient.Close()

	// Redis 제휴사회원nft전송로그저장키 생성
	coopcoMmbNftTrmsHash = utility.MakeHash(uninCrdMmbTrmsReqInfoMmbNo + pUninCrdMmbTrmsReqInfo.NftCrdGrdCd)

	srvrTime, _ := utility.GetSrvrTime(db)

	curTime := time.Now()
	utility.PrintLog(bcncommon.SystemLogDebug, "UninCrdMmbTrms->curTime : ", curTime)

	// 인증 토큰 검증

	// Redis 회원 접속 로그 조회 : 회원번호 등록된 정보 조회, 접속시간을 가져와서 전송 시간 차이 계산하여 10분 이내에 전송된 요청이면 오류 발생, 저장된 정보가 없으면 정상 처리
	err := rClient.GetKey(uninCrdMmbTrmsReqInfoMmbNo, &newCoopcoMmbCntnHr)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "UninCrdMmbTrms->newCoopcoMmbCntnHr : ", newCoopcoMmbCntnHr)
		utility.PrintLog(bcncommon.SystemLogError, "UninCrdMmbTrms->newCoopcoMmbCntnHr-->err : ", err)
	}

	if len(newCoopcoMmbCntnHr.CntnHr) > 0 {
		coopcoMmbCntnHrCntnHrTime, err := time.Parse(bcncommon.TimeFormatMili, newCoopcoMmbCntnHr.CntnHr)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "UninCrdMmbTrms->coopcoMmbCntnHrCntnHrTime : ", coopcoMmbCntnHrCntnHrTime)
			utility.PrintLog(bcncommon.SystemLogError, "UninCrdMmbTrms->coopcoMmbCntnHrCntnHrTime-->err : ", err)
		}

		test := srvrTime.UTC().Add(time.Hour * 9)
		test1 := coopcoMmbCntnHrCntnHrTime.UTC()

		coopcoMmbCntnHrCntnHrTimeGap := test1.Sub(test) * -1
		utility.PrintLog(bcncommon.SystemLogDebug, "UninCrdMmbTrms->time.Since(coopcoMmbCntnHrCntnHrTime) : ", time.Since(coopcoMmbCntnHrCntnHrTime))
		utility.PrintLog(bcncommon.SystemLogDebug, "UninCrdMmbTrms->coopcoMmbCntnHrCntnHrTimeGap : ", coopcoMmbCntnHrCntnHrTimeGap)
	}

	// Redis nft 전송 로그 조회 : sha512(회원번호+nft카드등급코드) 등록된 정보 조회하여 중복된 요청인지 체크, 중복 시 오류 발생, 저장된 정보가 없으면 정상 처리
	err = rClient.GetKey(coopcoMmbNftTrmsHash, &newCoopcoMmbNftTrmsLog)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "UninCrdMmbTrms->newCoopcoMmbNftTrmsLog : ", newCoopcoMmbNftTrmsLog)
		utility.PrintLog(bcncommon.SystemLogError, "UninCrdMmbTrms->newCoopcoMmbNftTrmsLog-->err : ", err)
	}

	if len(newCoopcoMmbNftTrmsLog.TrmsLogHr) > 0 {
		coopcoMmbNftTrmsLogTime, err := time.Parse(bcncommon.TimeFormatMili, newCoopcoMmbNftTrmsLog.TrmsLogHr)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "UninCrdMmbTrms->coopcoMmbNftTrmsLogTime : ", coopcoMmbNftTrmsLogTime)
			utility.PrintLog(bcncommon.SystemLogError, "UninCrdMmbTrms->coopcoMmbNftTrmsLogTime-->err : ", err)
			return false, bcncommon.E000100001, bcncommon.E000100001Msg
		}
		coopcoMmbNftTrmsLogTimeGap := coopcoMmbNftTrmsLogTime.Sub(srvrTime)
		utility.PrintLog(bcncommon.SystemLogDebug, "UninCrdMmbTrms->coopcoMmbNftTrmsLogTimeGap : ", coopcoMmbNftTrmsLogTimeGap)
	}

	// 회원 정보 조회
	resultFlag, errCd, errMsg, mmbInfo := GetMmbInfo(db, "", pUninCrdMmbTrmsReqInfo.MmbNo)
	if !resultFlag {
		utility.PrintLog(bcncommon.SystemLogError, "UninCrdMmbTrms-->GetMmbInfo-->errCd", errCd)
		utility.PrintLog(bcncommon.SystemLogError, "UninCrdMmbTrms-->GetMmbInfo-->errMsg", errMsg)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// DB 회원 휴대폰 번호와 요청정보 휴대폰 번호 같은지 체크
	if strings.Compare(pUninCrdMmbTrmsReqInfo.CphoneNo, mmbInfo.CphoneNo) != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "UninCrdMmbTrms-->cphoneno check err")
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	//// 요청된 nft카드등급코드에 해당하는 미사용 유니온 카드 조회
	//
	//// nft카드에 소유자 설정, nft 거래 정보 생성
	//tx := db.Begin()
	//defer func() {
	//	if r := recover(); r != nil {
	//		utility.PrintLog(bcncommon.SystemLogError, "UninCrdMmbTrms-->Transaction rollback", pUninCrdMmbTrmsReqInfo)
	//		tx.Rollback()
	//	}
	//}()
	//
	//srvrTime, _ := utility.GetSrvrTime(db)
	//
	//// nft카드 정보 변경
	//dNftCrd := tx.Table("nft_crd").Where("nft_crd_reg_id = ?", "")
	//err = dNftCrd.Updates(map[string]interface{}{
	//	"cur_ownr_mmb_reg_id": mmbInfo.MmbRegId,    // 현재 보유 회원 등록 id
	//	"nft_crd_hold_dv_cd":  "NF00900003",        // NFT카드보유구분코드
	//	"moddt":               srvrTime,            // 수정일
	//	"modifr":              bcncommon.SystemUsr, // 수정자
	//}).Error
	//if err != nil {
	//	utility.PrintLog(bcncommon.SystemLogError, "UninCrdMmbTrms-->nft_crd update", err.Error())
	//	tx.Rollback()
	//	return false, "CM00000001", bcncommon.E000100001Msg
	//}
	//
	//// nft카드 거래 내역 생성
	//nftTrscRegId := utility.MakeBizID("N", 5)
	//crdTrscData := dbmlmafianft.NftCrdTrscInfo{
	//	NftTrscRegId:    nftTrscRegId,              //NFT거래등록ID
	//	NftCrdRegId:     "",                        //NFT카드등록ID
	//	InoutDvCd:       "CM00600001",              //내외부구분코드
	//	TrscDvCd:        "NF00800003",              //거래구분코드
	//	TnsfMmbRegId:    "",                        //양도회원등록ID
	//	TnsfWltAddr:     "",                        //양도지갑주소
	//	UdtkMmbRegId:    "",                        //양수회원등록ID
	//	UdtkWltAddr:     "",                        //양수지갑주소
	//	Trddy:           srvrTime,                  //거래일
	//	NftTrscStCd:     "NF00700008",              //NFT거래상태코드
	//	TrscBlkchnDvCd:  "",                        //거래블록체인구분코드
	//	TrscCoinTknCd:   "",                        //거래코인토큰코드
	//	TrscCoinQnt:     decimal.NewFromFloat(0.0), //거래코인수량
	//	TrscCommCoinQnt: decimal.NewFromFloat(0.0), //거래수수료코인수량
	//	TrscAmt:         0,                         //거래금액
	//	NftTknId:        0,                         //NFT토큰ID
	//	PchTrsnId:       "",                        //구매트랜잭션ID
	//}
	//
	//if err := tx.Create(&crdTrscData).Error; err != nil {
	//	utility.PrintLog(bcncommon.SystemLogError, "UninCrdMmbTrms-->crdTrscData", err.Error())
	//	tx.Rollback()
	//	return false, bcncommon.E000100001, bcncommon.E000100001Msg
	//}
	//
	//// NFT거래내역 거래완료일 설정
	//srvrTime, _ = utility.GetSrvrTime(db)
	//dMmbNtryCart := tx.Table("nft_crd_trsc_info").Where("nft_trsc_reg_id = ?", nftTrscRegId)
	//err = dMmbNtryCart.Updates(map[string]interface{}{
	//	"trsc_cpldt": srvrTime, // 거래완료일
	//}).Error
	//if err != nil {
	//	utility.PrintLog(bcncommon.SystemLogError, "UninCrdMmbTrms-->nft_crd_trsc_info update", err.Error())
	//	tx.Rollback()
	//	return false, "CM00000001", bcncommon.E000100001Msg
	//
	//}
	//// 트랜잭션 COMMIT or 오류시 Rollback
	//txErr := tx.Commit().Error
	//if txErr != nil {
	//	tx.Rollback()
	//	utility.PrintLog(bcncommon.SystemLogError, "UninCrdMmbTrms-->Transaction rollback", pUninCrdMmbTrmsReqInfo)
	//	utility.PrintLog(bcncommon.SystemLogError, "UninCrdMmbTrms->Commit Error", txErr.Error())
	//	return false, bcncommon.E000100001, bcncommon.E000100001Msg
	//}

	// Redis 회원 접속 로그 없을 시 생성 또는 업데이트
	srvrTime, _ = utility.GetSrvrTime(db)
	newCoopcoMmbCntnHr.CntnHr = srvrTime.Format("2006-01-02 15:04:05.000000000")
	err = rClient.SetKey(uninCrdMmbTrmsReqInfoMmbNo, &newCoopcoMmbCntnHr, 0) //time.Minute*1
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "UninCrdMmbTrms-->newCoopcoMmbCntnHr", newCoopcoMmbCntnHr)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// Redis nft 전송 로그 없을 시 생성
	srvrTime, _ = utility.GetSrvrTime(db)
	newCoopcoMmbNftTrmsLog.MmbNo = uninCrdMmbTrmsReqInfoMmbNo
	newCoopcoMmbNftTrmsLog.NftCrdGrdCd = pUninCrdMmbTrmsReqInfo.NftCrdGrdCd
	newCoopcoMmbNftTrmsLog.TrmsLogHr = srvrTime.Format("2006-01-02 15:04:05.000000000")

	err = rClient.SetKey(coopcoMmbNftTrmsHash, &newCoopcoMmbNftTrmsLog, 0) //time.Minute*1
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "UninCrdMmbTrms-->coopcoMmbNftTrmsHash", coopcoMmbNftTrmsHash)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	return true, "", ""
}
