package bizmafiamngservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiamem "bcapi/com/bizconst/mafia/mem"
	bcnmafiamngcommon "bcapi/com/bizconst/mafiamng/mngcommon"
	bcnmafiamngmem "bcapi/com/bizconst/mafiamng/mngmem"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	bmlmafiamngsys "bcapi/com/bizmodels/mafiamng/mngsys"
	dbmlmafiacommon "bcapi/database/dbmodels/mafia/common"
	dbmlmafiamng "bcapi/database/dbmodels/mafia/mng"
	dbmlmafiawlt "bcapi/database/dbmodels/mafia/wlt"
	"bcapi/lib/utility"
	"bcapi/lib/utility/page"
	"database/sql"
	"fmt"
	"github.com/goccy/go-json"
	"github.com/pkg/errors"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"io"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
)

var (
	authCnfgrn bmlcommon.SysUseConfig
)

func init() {
}

// sendSmsForInitPwd 관리자비밀번호초기화SMS송신
// Param
// cphoneNo string 수신자 폰번호
// authKey string SMS 발송서버에서 발급받은 인증키
// newPwd string 초기화 된 비밀번호
func sendSmsForInitPwd(cPhoneNo string, authKey string, newPwd string) (bool, string, string) {
	var (
		smsReq     bmlmafiamngsys.SmsReq
		smsRes     bmlmafiamngsys.SmsRes
		smsErrMsgs bmlmafiamngsys.SmsErrMsgs
		data       url.Values
		request    *http.Request
		res        *http.Response
		dump, body []byte

		err error
	)

	// SMS 요청정보 구성
	smsReq = bmlmafiamngsys.SmsReq{
		From:    bcnmafiamngmem.SmsSendCPoNo,
		To:      bcnmafiamngmem.SmsSendCPhoCountry + cPhoneNo[1:],
		Message: bcnmafiamngmem.SmsSendMsg + newPwd,
	}

	// 요청데이터
	data = url.Values{}
	data.Set("from", smsReq.From)
	data.Set("to", smsReq.To)
	data.Set("message", smsReq.Message)

	// 요청생성
	request, err = http.NewRequest(http.MethodPost, useConfig.SmsSimpleInfo.Api, strings.NewReader(data.Encode()))
	if err != nil {
		return false, bcnmafiamngcommon.ME001800005, bcnmafiamngcommon.ME001800005Msg
	}

	fmt.Println("api : ", useConfig.SmsSimpleInfo.Api)

	client := &http.Client{}

	// 요청정보
	utility.SprintfLog(bcncommon.SystemLogDebug, "SendSocAplRevoke --> request.RequestURI:", request.URL)
	utility.SprintfLog(bcncommon.SystemLogDebug, "SendSocAplRevoke --> authCnfgrn.SmsSimpleInfo.Key.App", authCnfgrn.SmsSimpleInfo.Key.App)
	request.Header.Add("Authorization", authKey)
	request.Header.Add("Content-Type", bcnmafiamem.ContentType)

	// 연동 요청
	res, err = client.Do(request)
	if err != nil {
		return false, bcnmafiamngcommon.ME001800005, bcnmafiamngcommon.ME001800005Msg
	}

	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			return
		}
	}(res.Body)

	// 응답정보
	dump, err = httputil.DumpResponse(res, true)
	if err != nil {
		utility.SprintfLog(bcncommon.SystemLogError, "SendSocAplRevoke --> httputil.DumpResponse", err)
	}
	utility.SprintfLog(bcncommon.SystemLogDebug, "SendSocAplRevoke --> httputil.DumpResponse RESPONSE:", string(dump))

	// 연동 결과 코드 200이면 정상 처리.
	if res.StatusCode != 200 {
		// 연동 에러
		return false, bcnmafiamngcommon.ME001800005, bcnmafiamngcommon.ME001800005Msg
	}

	body, err = io.ReadAll(res.Body)

	// !!!!!!!!!! 응답의 메시지가 성공여부의 경우에 따라 데이터 타입이 다르게 들어오는 문제가 있어서 성공했을 경우는 구조체에 매핑이 되지 않아 결과메시지는 알 수 없음
	// {"success":true,"code":"0000","messages":{"success":true,"message":""}}
	// {"success":false,"code":"0001","messages":["Authorization Failed!"]}
	// {"success":false,"code":"0002","messages":["The from field is required.","The to field is required.","The message field is required."]}
	// {"success":false,"code":"0004","messages":["laravel-sms-kor::sms.unknown_error 0004"]}
	// 위 사유로 인해 언마샬은 성공일 때 실패하지만 smsRes.Success 는 값이 넣어지므로 smsRes.Success 만 체크하는 방향으로 정상처리 시킴
	err = json.Unmarshal(body, &smsRes)
	if err != nil { // Parse []byte to go struct pointer
		return false, bcnmafiamngcommon.ME001800005, bcnmafiamngcommon.ME001800005Msg
	}

	// SMS 성공여부 확인
	if !smsRes.Success {
		err = json.Unmarshal(body, &smsErrMsgs)
		if err != nil { // Parse []byte to go struct pointer
			return false, bcnmafiamngcommon.ME001800005, bcnmafiamngcommon.ME001800005Msg
		}
		// 실패 오류
		return false, bcnmafiamngcommon.ME001800005, bcnmafiamngcommon.ME001800005Msg
	}
	return true, "", ""
}

// AdmnListInq : W-MNG-SYS-01-001 관리자 목록 조회
// @Summary :
// @Description :
func AdmnListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngsys.AdmnListReq) (bool, string, string, bmlmafiamngsys.AdmnListReply) {
	var (
		resp bmlmafiamngsys.AdmnListReply
	)

	srvrTime, _ := utility.GetSrvrTime(db)

	// 관리자 목록 조회
	d1 := db.Select(`
		ai.admn_no as admn_no,
		ai.admn_nm as admn_nm,
		ai.lgn_id as lgn_id,
		(SELECT cci.com_cd_nm FROM com_cd_info cci WHERE cci.com_cd = ai.admn_st_cd and com_cd_grp_id = 'MG001' and cci.use_yn = "Y") AS admn_st_cd_nm,
		ai.eml as eml,
		ai.cphone_no as cphone_no,
		ai.nrst_condt as nrst_condt
	`)
	d1 = d1.Table(`admn_info ai`)

	if len(pRequest.AdmnNm) > 0 {
		d1.Where(`ai.admn_nm LIKE ?`, "%"+strings.TrimSpace(pRequest.AdmnNm)+"%")
	}

	if len(pRequest.LgnId) > 0 {
		d1.Where(`ai.lgn_id LIKE ?`, "%"+strings.TrimSpace(pRequest.LgnId)+"%")
	}

	if len(pRequest.Eml) > 0 {
		d1.Where(`ai.eml LIKE ?`, "%"+strings.TrimSpace(pRequest.Eml)+"%")
	}

	if len(pRequest.CphoneNo) > 0 {
		d1.Where(`ai.chone_no LIKE ?`, "%"+strings.TrimSpace(pRequest.CphoneNo)+"%")
	}

	if len(pRequest.AdmnStCd) > 0 {
		d1.Where(`ai.admn_st_cd = ?`, "%"+strings.TrimSpace(pRequest.AdmnStCd)+"%")
	}

	// 기간검색구분코드
	if len(pRequest.AdmnTrmSrchDvCd) > 0 {
		switch pRequest.AdmnTrmSrchDvCd {
		case "MG00500001":
			// 기간 검색
			if len(pRequest.Strdt) > 0 && len(pRequest.Enddt) > 0 {
				d1 = d1.Where(`ai.reqdt BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)`, pRequest.Strdt, pRequest.Enddt)
			} else if len(pRequest.Strdt) == 0 || len(pRequest.Enddt) == 0 {
				d1 = d1.Where(`ai.reqdt BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)`, "2022-01-01", srvrTime)
			}
		case "MG00500002":
			// 기간 검색
			if len(pRequest.Strdt) > 0 && len(pRequest.Enddt) > 0 {
				d1 = d1.Where(`ai.moddt BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)`, pRequest.Strdt, pRequest.Enddt)
			} else if len(pRequest.Strdt) == 0 || len(pRequest.Enddt) == 0 {
				d1 = d1.Where(`ai.moddt BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)`, "2022-01-01", srvrTime)
			}
		case "MG00500003":
			// 기간 검색
			if len(pRequest.Strdt) > 0 && len(pRequest.Enddt) > 0 {
				d1 = d1.Where(`ai.nrst_condt BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)`, pRequest.Strdt, pRequest.Enddt)
			} else if len(pRequest.Strdt) == 0 || len(pRequest.Enddt) == 0 {
				d1 = d1.Where(`ai.nrst_condt BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)`, "2022-01-01", srvrTime)
			}
		default:
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "AdmnListInq-->Scan")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001800001)
			return false, bcnmafiamngcommon.ME001800001, bcnmafiamngcommon.ME001800001Msg, resp
		}
	}

	err, sp := new(page.SimplyPageInfo).SimplyPagination(d1, pRequest.PageNo, pRequest.Pagerecnum, &resp.AdmnList)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "AdmnListInq-->AdmnList-->Scan", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001800001, err.Error())
		return false, bcnmafiamngcommon.ME001800001, bcnmafiamngcommon.ME001800001Msg, resp
	}

	resp.PageInfo = sp

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.AdmnList == nil {
		resp.AdmnList = make([]bmlmafiamngsys.AdmnList, 0)
	}

	return true, "", "", resp
}

// AdmnDtlsInfoInq : W-MNG-SYS-01-001 관리자 상세 정보 조회
// @Summary :
// @Description :
func AdmnDtlsInfoInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngsys.AdmnDtlsInfoReq) (bool, string, string, bmlmafiamngsys.AdmnDtlsInfoReply) {
	var (
		resp bmlmafiamngsys.AdmnDtlsInfoReply
	)

	// 관리자 기본 정보 조회
	d1 := db.Select(`
		ai.admn_no as admn_no,
		ai.admn_nm as admn_nm,
		ai.lgn_id as lgn_id,
		(SELECT cci.com_cd_nm FROM com_cd_info cci WHERE cci.com_cd = ai.admn_st_cd and com_cd_grp_id = 'MG001' and cci.use_yn = "Y") AS admn_st_cd_nm,
		ai.eml as eml,
		ai.cphone_no as cphone_no,
		ai.nrst_condt as nrst_condt
	`)
	d1 = d1.Table(`admn_info ai`).Where(`ai.admn_no = ?`, pRequest.InqAdmnNo)
	err := d1.Find(&resp).Error
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "AdmnDtlsInfoInq-->BasiInfo-->Find", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001800002, err.Error())
		return false, bcnmafiamngcommon.ME001800002, bcnmafiamngcommon.ME001800002Msg, resp
	}

	return true, "", "", resp
}

// AdmnPwdInitSmsCertReq : 관리자 비밀번호 초기화 휴대폰 sms 인증 요청
// @Summary :
// @Description :
func AdmnPwdInitSmsCertReq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngsys.AdmnPwdInitReq) (bool, string, string) {

	newPwd := utility.MakeNumRandom(4)

	// 로그인한 관리자 폰번과 요청 폰번 비교
	if strings.Compare(pAdmnInfo.CphoneNo, pRequest.CphoneNo) != 0 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "AdmnPwdInitSmsCertReq-->cPhoneNo-->Compare")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001800004)
		return false, bcnmafiamngcommon.ME001800004, bcnmafiamngcommon.ME001800006Msg
	}

	// 관리자에게 신규 비밀번호 전송
	// 게이트웨이가 이중화되어 있어 매번 다른 IP로 나갈 수 있음. SMS 인증서버에서는 각 IP별 인증키를 1:1로 매핑되어 있는데, 이중화된 IP 중 어느것으로 나갈지 모르기 때문에 두개의 IP 모두를 시도함
	resultFlag, errCd, errMsg := sendSmsForInitPwd(pRequest.CphoneNo, useConfig.SmsSimpleInfo.Key.App, newPwd)
	if !resultFlag {
		resultFlag, errCd, errMsg = sendSmsForInitPwd(pRequest.CphoneNo, useConfig.SmsSimpleInfo.Key.Mng, newPwd)
		if !resultFlag {
			return false, errCd, errMsg
		}
	}

	// 관리자정보 업데이트
	srvrTime, _ := utility.GetSrvrTime(db)
	d2 := db.Table("admn_info").Where("admn_no = ?", pRequest.TgtAdmnNo)
	err := d2.Updates(map[string]interface{}{
		"lgn_pwd":    utility.MakeHash(newPwd),
		"admn_st_cd": "MG00100002",
		"moddt":      srvrTime,
		"modifr":     pAdmnInfo.AdmnRegId,
	}).Error
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "AdmnPwdInitSmsCertReq-->admnInfo-->Update", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001800006, err.Error())
		return false, bcnmafiamngcommon.ME001800006, bcnmafiamngcommon.ME001800006Msg
	}

	return true, "", ""
}

// AdmnNewReg : 관리자 신규 등록
// @Summary :
// @Description :
func AdmnNewReg(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngsys.AdmnNewRegReq) (bool, string, string) {
	var (
		dbAdmnLgnId string // db관리자로그인ID
	)
	srvrTime, _ := utility.GetSrvrTime(db)

	// 요청정보 확인
	if len(pRequest.NewAdmnNm) == 0 || len(pRequest.NewAdmnLgnId) == 0 || len(pRequest.AdmnStCd) == 0 || len(pRequest.Eml) == 0 || len(pRequest.CphoneNo) == 0 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "AdmnNewReg-->Request Check")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001800010)
		return false, bcnmafiamngcommon.ME001800010, bcnmafiamngcommon.ME001800010Msg
	}

	// 요청 로그인 ID 조회
	d1 := db.Select(`lgn_id`).Table(`admn_info`).Where(`admn_st_cd != 'MG00100005' AND lgn_id = ?`, pRequest.NewAdmnLgnId)
	if err := d1.Find(&dbAdmnLgnId).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "AdmnNewReg-->lgnId-->Find", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001800007, err.Error())
		return false, bcnmafiamngcommon.ME001800007, bcnmafiamngcommon.ME001800009Msg
	}

	// ID 존재여부에 따른 처리
	if d1.RowsAffected > 0 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "AdmnNewReg-->lgnId-->RowsAffected")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001800008)
		return false, bcnmafiamngcommon.ME001800008, bcnmafiamngcommon.ME001800008Msg
	}

	// 관리자 신규 등록
	AdminNewReg := dbmlmafiamng.AdmnInfo{
		AdmnRegId: utility.MakeBizID("AD", 18),
		AdmnNo:    utility.MakeBizNumber("A", 19),
		AdmnNm:    pRequest.NewAdmnNm,
		LgnId:     pRequest.NewAdmnLgnId,
		LgnPwd:    utility.MakeHash("000000"),
		AdmnStCd:  pRequest.AdmnStCd,
		Eml:       pRequest.Eml,
		CphoneNo:  pRequest.CphoneNo,
		NrstCondt: "",
		Regdt:     srvrTime,
		Regr:      pAdmnInfo.AdmnRegId,
		Moddt:     sql.NullTime{Time: srvrTime, Valid: true},
		Modifr:    sql.NullString{String: pAdmnInfo.AdmnRegId, Valid: true},
	}
	if err := db.Create(&AdminNewReg).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "AdmnNewReg-->Create", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001800009, err.Error())
		return false, bcnmafiamngcommon.ME001800009, bcnmafiamngcommon.ME001800009Msg
	}

	return true, "", ""
}

// AdmnInfoSave : 관리자 정보 저장
// @Summary :
// @Description :
func AdmnInfoSave(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngsys.AdmnSaveReqInfo) (bool, string, string) {

	var (
		dbAdmnLgnId string // db관리자로그인ID
		adminStCd   string // 관리자상태코드
	)

	// 요청정보 확인
	if len(pRequest.SaveAdmnNo) == 0 || len(pRequest.SaveAdmnNm) == 0 || len(pRequest.SaveAdmnLgnId) == 0 || len(pRequest.AdmnStCd) == 0 || len(pRequest.Eml) == 0 || len(pRequest.CphoneNo) == 0 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "AdmnInfoSave-->RequstCheck")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001800010)
		return false, bcnmafiamngcommon.ME001800010, bcnmafiamngcommon.ME001800010Msg
	}

	// 업데이트 대상 관리자 상태 조회
	err := db.Select(`admn_st_cd`).Table(`admn_info`).Where(`admn_no = ?`, pRequest.SaveAdmnNo).Find(&adminStCd).Error
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "AdmnNewReg-->adminStCd-->Find", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001800015, err.Error())
		return false, bcnmafiamngcommon.ME001800015, bcnmafiamngcommon.ME001800011Msg
	}

	if strings.Compare(adminStCd, "MG00100005") == 0 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "AdmnInfoDel-->adminStCd-->Check")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001800014)
		return false, bcnmafiamngcommon.ME001800014, bcnmafiamngcommon.ME001800014Msg
	}

	// 요청한 로그인 ID 조회
	d1 := db.Select(`lgn_id`).Table(`admn_info`).Where(`admn_st_cd != 'MG00100005' AND lgn_id = ?`, pRequest.SaveAdmnLgnId).Limit(1)
	if err := d1.Find(&dbAdmnLgnId).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "AdmnNewReg-->lgnId-->Find", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001800007, err.Error())
		return false, bcnmafiamngcommon.ME001800007, bcnmafiamngcommon.ME001800011Msg
	}

	// ID 존재여부에 따른 처리
	if d1.RowsAffected > 0 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "AdmnNewReg-->lgnId-->RowsAffected")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001800008)
		return false, bcnmafiamngcommon.ME001800008, bcnmafiamngcommon.ME001800008Msg
	}

	// 요청상태 업데이트
	srvrTime, _ := utility.GetSrvrTime(db)
	d2 := db.Table("admn_info").Where("admn_no = ?", pRequest.SaveAdmnNo)
	err = d2.Updates(map[string]interface{}{
		"admn_nm":    pRequest.SaveAdmnNm,
		"lgn_id":     pRequest.SaveAdmnLgnId,
		"admn_st_cd": pRequest.AdmnStCd,
		"eml":        pRequest.Eml,
		"cphone_no":  pRequest.CphoneNo,
		"moddt":      srvrTime,
		"modifr":     pAdmnInfo.AdmnRegId,
	}).Error
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "AdmnInfoSave-->admnInfo-->Update", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001800011, err.Error())
		return false, bcnmafiamngcommon.ME001800011, bcnmafiamngcommon.ME001800011Msg
	}

	return true, "", ""
}

// AdmnInfoDel : 관리자 정보 삭제 요청
// @Summary :
// @Description :
func AdmnInfoDel(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngsys.AdmnDelReqInfo) (bool, string, string) {
	var (
		adminStCd string // 관리자상태코드
	)

	// 요청정보 확인
	if len(pRequest.DelAdmnNo) > 0 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "AdmnInfoDel-->RequstCheck")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001800010)
		return false, bcnmafiamngcommon.ME001800010, bcnmafiamngcommon.ME001800010Msg
	}

	// 삭제대상 관리자 상태 조회
	err := db.Select(`admn_st_cd`).Table(`admn_info`).Where(`admn_no = ?`, pRequest.DelAdmnNo).Find(&adminStCd).Error
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "AdmnNewReg-->adminStCd-->Find", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001800015, err.Error())
		return false, bcnmafiamngcommon.ME001800015, bcnmafiamngcommon.ME001800012Msg
	}

	if strings.Compare(adminStCd, "MG00100005") == 0 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "AdmnInfoDel-->adminStCd-->Check")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001800013)
		return false, bcnmafiamngcommon.ME001800013, bcnmafiamngcommon.ME001800013Msg
	}

	// 요청상태 업데이트
	srvrTime, _ := utility.GetSrvrTime(db)
	d1 := db.Table("admn_info").Where("admn_no = ?", pRequest.DelAdmnNo)
	err = d1.Updates(map[string]interface{}{
		"admn_st_cd": "MG00100005",
		"moddt":      srvrTime,
		"modifr":     pAdmnInfo.AdmnRegId,
	}).Error
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "AdmnInfoDel-->Delete", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001800012, err.Error())
		return false, bcnmafiamngcommon.ME001800012, bcnmafiamngcommon.ME001800012Msg
	}

	return true, "", ""
}

// AdmnLgnPtclListInq : 관리자 로그인 내역 목록 조회
// @Summary :
// @Description :
func AdmnLgnPtclListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngsys.LgnPtclListReq) (bool, string, string, bmlmafiamngsys.LgnPtclListReply) {
	var (
		resp bmlmafiamngsys.LgnPtclListReply
		// adminStCd string // 관리자상태코드
	)

	// 관리자화면설계에서 보면 접근 메뉴명이 보이나 ...어떻게 접근해야할지 알수없음음
	// // 관리자 로그인 내역 조회
	// d2 := db.Select(`
	//	acl.cntn_hr as cntn_hr,
	//	(SELECT cci.com_cd_nm FROM com_cd_info cci WHERE cci.com_cd = acl.admn_log_cd and com_cd_grp_id = 'MG004' and cci.use_yn = "Y") AS admn_log_cd_nm
	// `)
	// d2 = d2.Table(`admn_cntn_log acl`).Where(`acl.admn_reg_id = (SELECT admn_reg_id FROM admn_info WHERE admn_no = ?)`, pRequest.InqAdmnNo)
	//
	// err, sp := new(page.SimplyPageInfo).SimplyPagination(d2, pRequest.PageNo, pRequest.Pagerecnum, &resp.LgnPtcl)
	// if err != nil {
	//	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "AdmnListInq-->AdmnList-->Scan", err.Error())
	//	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001800003, err.Error())
	//	return false, bcnmafiamngcommon.ME001800003, bcnmafiamngcommon.ME001800003Msg, resp
	// }
	//
	// resp.PageInfo = sp
	//
	// // 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	// if resp.LgnPtcl == nil {
	//	resp.LgnPtcl = make([]bmlmafiamngsys.LgnPtcl, 0)
	// }

	return true, "", "", resp
}

// AdmnAuthGrpListInq : 관리자 권한 그룹 목록 조회
// @Summary :
// @Description :
func AdmnAuthGrpListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngsys.AdmnAuthGrpListReq) (bool, string, string, bmlmafiamngsys.AdmnAuthGrpListReply) {
	var (
		resp bmlmafiamngsys.AdmnAuthGrpListReply
	)

	// 관리자 권한 그룹 목록 조회
	d1 := db.Select(`
		cc1.com_cd_nm
	`)
	d1 = d1.Table(`admn_auth_grp aag`)
	d1 = d1.Joins(`INNER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MG002' AND use_yn = 'Y') cc1 ON cc1.com_cd_nm = aag.auth_grp_cd`)
	d1 = d1.Where(`aag.auth_grp_reg_id NOT IN(SELECT aagm.auth_grp_reg_id FROM admn_auth_grp_mapp aagm WHERE aagm.admn_reg_id = (SELECT ai.admn_reg_id FROM admn_info ai WHERE adi.admn_no = ?`, pRequest.TgtAdmnNo)

	if len(pRequest.AuthGrpCd) > 0 {
		d1 = d1.Where(`aag.auth_grp_cd = ?`, pRequest.AuthGrpCd)
	}
	err := d1.Scan(&resp.AuthGrpList).Error
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "RcmdTgtCartListInq-->Scan", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000800001, err.Error())
		return false, bcnmafiamngcommon.ME000800001, bcnmafiamngcommon.ME000800001Msg, resp
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.AuthGrpList == nil {
		resp.AuthGrpList = make([]bmlmafiamngsys.AuthGrpList, 0)
	}

	return true, "", "", resp
}

// AdmnApclAuthListInq : 관리자 적용 권한 목록 조회
// @Summary :
// @Description :
func AdmnApclAuthListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngsys.AdmnApclAuthListReq) (bool, string, string, bmlmafiamngsys.AdmnApclAuthListReply) {
	var (
		resp bmlmafiamngsys.AdmnApclAuthListReply
	)

	// 관리자 적용 권한 목록 조회
	d1 := db.Select(`
		cc1.com_cd_nm
	`)
	d1 = d1.Table(`admn_auth_grp_mapp aagm`)
	d1 = d1.Joins(`INNER JOIN admn_auth_grp aag ON aag.auth_grp_reg_id = aagm.auth_grp_reg_id`)
	d1 = d1.Joins(`INNER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'MG002' AND use_yn = 'Y') cc1 ON cc1.com_cd_nm = aag.auth_grp_cd`)
	d1 = d1.Where(`aagm.admn_reg_id = (SELECT ai.admn_reg_id FROM admn_info ai WHERE ai.admn_no = ?`, pRequest.TgtAdmnNo)
	err := d1.Scan(&resp.AdmnApclAuthList).Error
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "RcmdCartListInq-->Scan", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000800002, err.Error())
		return false, bcnmafiamngcommon.ME000800002, bcnmafiamngcommon.ME000800002Msg, resp
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.AdmnApclAuthList == nil {
		resp.AdmnApclAuthList = make([]bmlmafiamngsys.AdmnApclAuthList, 0)
	}

	return true, "", "", resp
}

// AdmnAuthReg : 관리자 권한 등록
// @Summary :
// @Description :
func AdmnAuthReg(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngsys.AdmnAuthRegReqInfo) (bool, string, string) {
	var (
		admnAuthReg []dbmlmafiamng.AdmnAuthGrpMapp // 관리자권한등록
	)

	// 트랜잭션 Start
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 관리자 권한 등록
	admnAuthReg = make([]dbmlmafiamng.AdmnAuthGrpMapp, len(pRequest.RegAuthList))
	for idx, value := range pRequest.RegAuthList {

		var authGrpRegId string

		// 권한 그룹 ID 조회
		d1 := tx.Select(`auth_grp_reg_id`).Table(`admn_auth_grp`).Where(`auth_grp_cd = ?`, value.AuthGrpCd)
		err := d1.Find(&authGrpRegId).Error
		if err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "RcmdCartReg-->cartRegId-->Find", err.Error())
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000800003, err.Error())
			return false, bcnmafiamngcommon.ME000800003, bcnmafiamngcommon.ME000800004Msg
		}
		admnAuthReg[idx].AuthGrpRegId = authGrpRegId
	}

	if err := tx.Create(&admnAuthReg).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "RcmdCartReg-->RcmdCart-->Create", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000800004, err.Error())
		tx.Rollback()
		return false, bcnmafiamngcommon.ME000800004, bcnmafiamngcommon.ME000800004Msg
	}

	// 트랜잭션 COMMIT or 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "RcmdCartReg->Commit Error", txErr.Error())
		return false, bcnmafiamngcommon.ME000800004, bcnmafiamngcommon.ME000800004Msg
	}

	return true, "", ""
}

// AdmnAuthDel : 관리자 권한 삭제
// @Summary :
// @Description :
func AdmnAuthDel(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngsys.AdmnAuthDelReqInfo) (bool, string, string) {
	var admnAuthDel []dbmlmafiamng.AdmnAuthGrpMapp

	// 트랜잭션 Start
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 관리자 권한 삭제
	admnAuthDel = make([]dbmlmafiamng.AdmnAuthGrpMapp, len(pRequest.DelAuthList))
	for idx, value := range pRequest.DelAuthList {

		var authGrpDelId string

		// 권한 그룹 ID 조회
		d1 := tx.Select(`auth_grp_reg_id`).Table(`admn_auth_grp`).Where(`auth_grp_cd = ?`, value.AuthGrpCd)
		err := d1.Find(&authGrpDelId).Error
		if err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "RcmdCartDel-->cartRegId-->Find", err.Error())
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000800003, err.Error())
			return false, bcnmafiamngcommon.ME000800003, bcnmafiamngcommon.ME000800005Msg
		}
		admnAuthDel[idx].AuthGrpRegId = authGrpDelId
	}

	if err := tx.Delete(&admnAuthDel).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "RcmdCartDel-->RcmdCart-->Delete", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000800005, err.Error())
		tx.Rollback()
		return false, bcnmafiamngcommon.ME000800005, bcnmafiamngcommon.ME000800005Msg
	}

	// 트랜잭션 COMMIT or 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "RcmdCartDel->Commit Error", txErr.Error())
		return false, bcnmafiamngcommon.ME000800005, bcnmafiamngcommon.ME000800005Msg
	}

	return true, "", ""
}

// ExtnWdrwPlcyListInq : 외부 출금 정책 목록 조회
// @Summary :
// @Description :
func ExtnWdrwPlcyListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngsys.ExtnWdrwPlcyListReq) (bool, string, string, bmlmafiamngsys.ExtnWdrwPlcyListReply) {
	var (
		resp bmlmafiamngsys.ExtnWdrwPlcyListReply
	)

	// 외부 출금 정책 목록 조회
	d1 := db.Select(`
		ewp.extn_wdrw_plcy_no,
		ewp.blkchn_dv_cd,
		cc1.com_cd_nm AS blkchn_nm,
		ewp.coin_tkn_cd,
		cc2.com_cd_nm AS coin_tkn_nm,
		CONCAT(ewp.extn_wdrw_str_tcnt, '~', ewp.extn_wdrw_end_tcnt) AS extn_wdrw_tcnt,
		ewp.max_wdrw_posb_qnt,
		ewp.extn_wdrw_proc_st_cd,
		cc3.com_cd_nm AS extn_wdrw_proc_st_cd_nm
	`)
	d1 = d1.Table(`extn_wdrw_plcy ewp`)
	d1 = d1.Joins(`INNER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'BC001' AND use_yn = 'Y') cc1 ON cc1.com_cd = ewp.blkchn_dv_cd`)
	d1 = d1.Joins(`INNER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'BC002' AND use_yn = 'Y') cc2 ON cc2.com_cd = ewp.coin_tkn_cd`)
	d1 = d1.Joins(`INNER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'WL005' AND use_yn = 'Y') cc3 ON cc3.com_cd = ewp.extn_wdrw_proc_st_cd`)

	err, sp := new(page.SimplyPageInfo).SimplyPagination(d1, pRequest.PageNo, pRequest.Pagerecnum, &resp.ExtnWdrwPlcyList)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "ExtnWdrwPlcyListInq-->ExtnWdrwPlcyList-->Scan", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002100001, err.Error())
		return false, bcnmafiamngcommon.ME002100001, bcnmafiamngcommon.ME002100001Msg, resp
	}

	resp.PageInfo = sp

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.ExtnWdrwPlcyList == nil {
		resp.ExtnWdrwPlcyList = make([]bmlmafiamngsys.ExtnWdrwPlcyList, 0)
	}

	return true, "", "", resp
}

// ExtnWdrwPlcyDtlsInfoInq : 외부 출금 정책 상세 정보 조회
// @Summary :
// @Description :
func ExtnWdrwPlcyDtlsInfoInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngsys.ExtnWdrwPlcyDtlsReq) (bool, string, string, bmlmafiamngsys.ExtnWdrwPlcyDtlsReply) {
	var (
		resp bmlmafiamngsys.ExtnWdrwPlcyDtlsReply
	)

	// 외부 출금 정책 상세 정보 조회
	d1 := db.Select(`
		ewp.extn_wdrw_plcy_no,
		ewp.blkchn_dv_cd,
		ewp.coin_tkn_cd,
		ewp.extn_wdrw_str_tcnt,
		ewp.extn_wdrw_end_tcnt,
		ewp.max_wdrw_posb_qnt,
		ewp.extn_wdrw_proc_st_cd
	`)
	d1 = d1.Table(`extn_wdrw_plcy ewp`)
	d1 = d1.Where(`ewp.extn_wdrw_plcy_no = ?`, pRequest.ExtnWdrwPlcyNo)
	err := d1.Find(&resp).Error
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "ExtnWdrwPlcyDtlsInfoInq-->ExtnWdrwPlcyDtlsInfo-->Find", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002100002, err.Error())
		return false, bcnmafiamngcommon.ME002100002, bcnmafiamngcommon.ME002100002Msg, resp
	}

	return true, "", "", resp
}

// ExtnWdrwPlcyReg : 외부 출금 정책 등록
// @Summary :
// @Description :
func ExtnWdrwPlcyReg(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngsys.ExtnWdrwPlcyRegReqInfo) (bool, string, string) {

	srvrTime, _ := utility.GetSrvrTime(db)

	// 요청정보 확인
	if len(pRequest.BlkchnDvCd) == 0 || len(pRequest.CoinTknCd) == 0 || pRequest.ExtnWdrwStrTcnt < 0 || pRequest.ExtnWdrwEndTcnt < 0 || len(pRequest.MaxWdrwPosbQnt) == 0 || len(pRequest.ExtnWdrwProcStCd) == 0 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "ExtnWdrwPlcyReg-->Request Check")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002100005)
		return false, bcnmafiamngcommon.ME002100005, bcnmafiamngcommon.ME002100005Msg
	}

	// 요청으로 들어온 최대 출금 가능 수량 파싱
	maxWdrwPosbQnt, err := decimal.NewFromString(pRequest.MaxWdrwPosbQnt)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "ExtnWdrwPlcyReg-->MaxWdrwPosbQnt-->Parse", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002100003, err.Error())
		return false, bcnmafiamngcommon.ME002100003, bcnmafiamngcommon.ME002100004Msg
	}

	ExtnWdrwPlcyReg := dbmlmafiawlt.ExtnWdrwPlcy{
		ExtnWdrwPlcyNo:   utility.MakeBizNumber("WP", 18),
		BlkchnDvCd:       pRequest.BlkchnDvCd,
		CoinTknCd:        pRequest.CoinTknCd,
		ExtnWdrwStrTcnt:  pRequest.ExtnWdrwStrTcnt,
		ExtnWdrwEndTcnt:  pRequest.ExtnWdrwEndTcnt,
		MaxWdrwPosbQnt:   maxWdrwPosbQnt,
		Regdt:            srvrTime,
		Regr:             pAdmnInfo.AdmnRegId,
		Moddt:            sql.NullTime{Time: srvrTime, Valid: true},
		Modifr:           sql.NullString{String: pAdmnInfo.AdmnRegId, Valid: true},
		ExtnWdrwProcStCd: pRequest.ExtnWdrwProcStCd,
	}
	if err := db.Create(&ExtnWdrwPlcyReg).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "ExtnWdrwPlcyReg-->Create", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002100004, err.Error())
		return false, bcnmafiamngcommon.ME002100004, bcnmafiamngcommon.ME002100004Msg
	}

	return true, "", ""
}

// ExtnWdrwPlcySave : 외부 출금 정책 저장
// @Summary :
// @Description :
func ExtnWdrwPlcySave(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngsys.ExtnWdrwPlcySaveReqInfo) (bool, string, string) {

	// 요청정보 확인
	if len(pRequest.BlkchnDvCd) == 0 || len(pRequest.CoinTknCd) == 0 || pRequest.ExtnWdrwStrTcnt < 0 || pRequest.ExtnWdrwEndTcnt < 0 || len(pRequest.MaxWdrwPosbQnt) == 0 || len(pRequest.ExtnWdrwProcStCd) == 0 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "ExtnWdrwPlcySave-->RequstCheck")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002100005)
		return false, bcnmafiamngcommon.ME002100005, bcnmafiamngcommon.ME002100005Msg
	}
	// 요처으로 들어온 최대 출금 가능 수량 파싱
	maxWdrwPosbQnt, err := decimal.NewFromString(pRequest.MaxWdrwPosbQnt)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "ExtnWdrwPlcySave-->MaxWdrwPosbQnt-->Parse", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002100003, err.Error())
		return false, bcnmafiamngcommon.ME002100003, bcnmafiamngcommon.ME002100006Msg
	}

	srvrTime, _ := utility.GetSrvrTime(db)
	d1 := db.Table("extn_wdrw_plcy").Where("extn_wdrw_plcy_no = ?", pRequest.ExtnWdrwPlcyNo)
	err = d1.Updates(map[string]interface{}{
		"extn_wdrw_str_tcnt":   pRequest.ExtnWdrwStrTcnt,
		"extn_wdrw_end_tcnt":   pRequest.ExtnWdrwEndTcnt,
		"max_wdrw_posb_qnt":    maxWdrwPosbQnt,
		"moddt":                srvrTime,
		"modifr":               pAdmnInfo.AdmnRegId,
		"extn_wdrw_proc_st_cd": pRequest.ExtnWdrwProcStCd,
	}).Error
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "ExtnWdrwPlcySave-->Update", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002100006, err.Error())
		return false, bcnmafiamngcommon.ME002100006, bcnmafiamngcommon.ME002100006Msg
	}
	return true, "", ""
}

// ExtnWdrwPlcyDel : 외부 출금 정책 삭제
// @Summary :
// @Description :
func ExtnWdrwPlcyDel(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngsys.ExtnWdrwPlcyDelReqInfo) (bool, string, string) {

	// 외부 출금 정책 삭제
	err := db.Where("extn_wdrw_plcy_no = ?", pRequest.ExtnWdrwPlcyNo).Delete(dbmlmafiawlt.ExtnWdrwPlcy{}).Error
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "ExtnWdrwPlcyDel-->Delete", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002100007, err.Error())
		return false, bcnmafiamngcommon.ME002100007, bcnmafiamngcommon.ME002100007Msg
	}

	return true, "", ""
}

// CoinMrkpInfoListInq : 코인시세정보목록조회
// @Summary :
// @Description :
func CoinMrkpInfoListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngsys.CoinMrkpListReqInfo) (bool, string, string, bmlmafiamngsys.CoinMrkpListReply) {

	var (
		resp bmlmafiamngsys.CoinMrkpListReply
	)

	// 외부 출금 정책 목록 조회
	d1 := db.Select(`
		cc1.com_cd_nm AS blkchn_nm,
		cc2.com_cd_nm AS coin_tkn_nm,
		cc3.com_cd_nm AS legt_nm,
		cmi.coin_tkn_qnt AS coin_tkn_qnt,
		cmi.legt_price AS legt_price,
		cmi.moddt AS moddt
	`)
	d1 = d1.Table(`coin_mrkp_info cmi`)
	d1 = d1.Joins(`INNER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'BC001' AND use_yn = 'Y') cc1 ON cc1.com_cd = cmi.blkchn_dv_cd`)
	d1 = d1.Joins(`INNER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'BC002' AND use_yn = 'Y') cc2 ON cc2.com_cd = cmi.coin_tkn_cd`)
	d1 = d1.Joins(`INNER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'BC008' AND use_yn = 'Y') cc3 ON cc3.com_cd = cmi.legt_dv_cd`)

	err, sp := new(page.SimplyPageInfo).SimplyPagination(d1, pRequest.PageNo, pRequest.Pagerecnum, &resp.CoinMrkpInfoList)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CoinMrkpInfoListInq-->CoinMrkpInfoList-->Scan", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME002100001, err.Error())
		return false, bcnmafiamngcommon.ME002100001, bcnmafiamngcommon.ME002100001Msg, resp
	}

	resp.PageInfo = sp

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.CoinMrkpInfoList == nil {
		resp.CoinMrkpInfoList = make([]bmlmafiamngsys.CoinMrkpInfoList, 0)
	}

	return true, "", "", resp
}

// AppVerListInq
// @Summary : 앱 버전 목록 조회
// @Description :
func AppVerListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngsys.AppVerListInqReq) (bool, string, string, bmlmafiamngsys.AppVerListInqReply) {

	var reply bmlmafiamngsys.AppVerListInqReply

	dbAppVerList := db.Select(`
		avi.mble_os_cd AS MbleOsCd,
		cci.com_cd_nm AS MbleOsNm,
		avi.app_ver AS AppVer,
		avi.app_ver_st_cd AS AppVerStCd,
		cci2.com_cd_nm AS AppVerStNm,
		avi.app_exec_cd AS AppExecCd,
		cci3.com_cd_nm AS AppExecNm,
		avi.update_cd AS UpdateCd,
		cci4.com_cd_nm AS UpdateNm,
		avi.lnk_cd AS LnkCd,
		cci5.com_cd_nm AS LnkNm,
		avi.lnk_scrn_cd AS LnkScrnCd,
		cci6.com_cd_nm AS LnkScrnNm,
		avi.lnk_url AS LnkUrl,
		DATE_FORMAT(avi.regdt, '%Y-%m-%d') AS Regdt,
		DATE_FORMAT(avi.moddt, '%Y-%m-%d') AS Moddt`)
	dbAppVerList = dbAppVerList.Table("app_ver_info avi")
	dbAppVerList = dbAppVerList.Joins("JOIN com_cd_info cci ON cci.com_cd = avi.mble_os_cd AND cci.use_yn = 'Y'")
	dbAppVerList = dbAppVerList.Joins("JOIN com_cd_info cci2 ON cci2.com_cd = avi.app_ver_st_cd AND cci2.use_yn = 'Y'")
	dbAppVerList = dbAppVerList.Joins("JOIN com_cd_info cci3 ON cci3.com_cd = avi.app_exec_cd AND cci3.use_yn = 'Y'")
	dbAppVerList = dbAppVerList.Joins("JOIN com_cd_info cci4 ON cci4.com_cd = avi.update_cd AND cci4.use_yn = 'Y'")
	dbAppVerList = dbAppVerList.Joins("LEFT OUTER JOIN com_cd_info cci5 ON cci5.com_cd = avi.lnk_cd AND cci5.use_yn = 'Y'")
	dbAppVerList = dbAppVerList.Joins("LEFT OUTER JOIN com_cd_info cci6 ON cci6.com_cd = avi.lnk_scrn_cd AND cci6.use_yn = 'Y'")

	if strings.Compare(pRequest.MbleOsCd, "") != 0 {
		dbAppVerList = dbAppVerList.Where("avi.mble_os_cd = ?", pRequest.MbleOsCd)
	}

	if strings.Compare(pRequest.AppVerSrchw, "") != 0 {
		dbAppVerList = dbAppVerList.Where("avi.app_ver LIKE ?", "%"+pRequest.MbleOsCd+"%")
	}

	if strings.Compare(pRequest.AppVerStCd, "") != 0 {
		dbAppVerList = dbAppVerList.Where("avi.mble_os_cd = ?", pRequest.AppVerStCd)
	}

	err, sp := new(page.SimplyPageInfo).SimplyPagination(dbAppVerList, pRequest.PageNo, pRequest.Pagerecnum, &reply.AppVerList)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "AppVerListInq->Scan", err.Error())
		return false, bcnmafiamngcommon.ME002700001, bcnmafiamngcommon.ME002700001Msg, reply
	}

	reply.PageInfo = sp

	if reply.AppVerList == nil {
		reply.AppVerList = make([]bmlmafiamngsys.AppVerInfo, 0)
	}

	return true, "", "", reply
}

// AppVerDtlsInfoInq
// @Summary : 앱 버전 상세 정보 조회
// @Description :
func AppVerDtlsInfoInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngsys.AppVerDtlsInfoInqReq) (bool, string, string, bmlmafiamngsys.AppVerDtlsInfoInqReply) {

	var reply bmlmafiamngsys.AppVerDtlsInfoInqReply

	dbAppVerDtls := db.Select(`
		avi.mble_os_cd AS MbleOsCd,
		cci.com_cd_nm AS MbleOsNm,
		avi.app_ver AS AppVer,
		avi.app_ver_st_cd AS AppVerStCd,
		cci2.com_cd_nm AS AppVerStNm,
		avi.app_exec_cd AS AppExecCd,
		cci3.com_cd_nm AS AppExecNm,
		avi.update_cd AS UpdateCd,
		cci4.com_cd_nm AS UpdateNm,
		avi.lnk_cd AS LnkCd,
		cci5.com_cd_nm AS LnkNm,
		avi.lnk_scrn_cd AS LnkScrnCd,
		cci6.com_cd_nm AS LnkScrnNm,
		avi.lnk_scrn_relay_info AS LnkScrnRelayInfo,
		avi.lnk_url AS LnkUrl,
		avi.notc_ctt AS NotcCtt`)
	dbAppVerDtls = dbAppVerDtls.Table("app_ver_info avi")
	dbAppVerDtls = dbAppVerDtls.Joins("JOIN com_cd_info cci ON cci.com_cd = avi.mble_os_cd AND cci.use_yn = 'Y'")
	dbAppVerDtls = dbAppVerDtls.Joins("JOIN com_cd_info cci2 ON cci2.com_cd = avi.app_ver_st_cd AND cci2.use_yn = 'Y'")
	dbAppVerDtls = dbAppVerDtls.Joins("JOIN com_cd_info cci3 ON cci3.com_cd = avi.app_exec_cd AND cci3.use_yn = 'Y'")
	dbAppVerDtls = dbAppVerDtls.Joins("JOIN com_cd_info cci4 ON cci4.com_cd = avi.update_cd AND cci4.use_yn = 'Y'")
	dbAppVerDtls = dbAppVerDtls.Joins("LEFT OUTER JOIN com_cd_info cci5 ON cci5.com_cd = avi.lnk_cd AND cci5.use_yn = 'Y'")
	dbAppVerDtls = dbAppVerDtls.Joins("LEFT OUTER JOIN com_cd_info cci6 ON cci6.com_cd = avi.lnk_scrn_cd AND cci6.use_yn = 'Y'")
	dbAppVerDtls = dbAppVerDtls.Where("avi.mble_os_cd = ? AND avi.app_ver = ?", pRequest.MbleOsCd, pRequest.AppVer)
	if err := dbAppVerDtls.Take(&reply).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "AppVerDtlsInfoInq->Take(&reply)", err.Error())
		return false, bcnmafiamngcommon.ME002700002, bcnmafiamngcommon.ME002700002Msg, reply
	}

	return true, "", "", reply
}

// AppVerCre
// @Summary : 앱 버전 생성
// @Description :
func AppVerCre(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngsys.AppVerCreReq) (bool, string, string) {

	// 동일 앱 버전 확인
	var exists bool
	if err := db.Raw(`SELECT EXISTS (SELECT 1 FROM app_ver_info WHERE mble_os_cd = ? AND app_ver = ?)`, pRequest.MbleOsCd, pRequest.AppVer).Find(&exists).Error; err != nil {
		errCtx := errors.Errorf("err: %v, mble_os_cd: %s, app_ver: %s", err, pRequest.MbleOsCd, pRequest.AppVer)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "AppVerCre->Find(&exists)", errors.Wrap(errCtx, "동일 앱 버전 조회 실패"))
		return false, bcnmafiamngcommon.ME002700003, bcnmafiamngcommon.ME002700003Msg
	} else if exists {
		errCtx := errors.Errorf("mble_os_cd: %s, app_ver: %s", pRequest.MbleOsCd, pRequest.AppVer)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "AppVerCre->Find(&exists)", errors.Wrap(errCtx, "동일 앱 버전 존재"))
		return false, bcnmafiamngcommon.ME002700006, bcnmafiamngcommon.ME002700006Msg
	}

	// 요청정보를 바탕으로 AppVerInfo 생성
	newAppVerInfo := dbmlmafiacommon.AppVerInfo{}
	if err := utility.RecastStruct(pRequest, &newAppVerInfo); err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "AppVerCre->RecastStruct", err.Error())
		return false, bcnmafiamngcommon.ME002700003, bcnmafiamngcommon.ME002700003Msg
	}

	srvrTime, _ := utility.GetSrvrTime(db)
	newAppVerInfo.Regdt = srvrTime
	newAppVerInfo.Regr = pAdmnInfo.AdmnRegId

	if err := db.Create(&newAppVerInfo).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "AppVerCre->Create(&newAppVerInfo)", err.Error())
		return false, bcnmafiamngcommon.ME002700003, bcnmafiamngcommon.ME002700003Msg
	}

	return true, "", ""
}

// AppVerChg
// @Summary :
// @Description :
func AppVerChg(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngsys.AppVerChgReq) (bool, string, string) {

	orgAppVerInfo := dbmlmafiacommon.AppVerInfo{}
	if err := db.Where("mble_os_cd = ? AND app_ver = ?", pRequest.MbleOsCd, pRequest.AppVer).Take(&orgAppVerInfo).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "AppVerChg->Take(&orgAppVerInfo)", err.Error())
		return false, bcnmafiamngcommon.ME002700004, bcnmafiamngcommon.ME002700004Msg
	}

	modTime, _ := utility.GetSrvrTime(db)
	orgAppVerInfo.AppVerStCd = pRequest.AppVerStCd
	orgAppVerInfo.AppExecCd = pRequest.AppExecCd
	orgAppVerInfo.UpdateCd = pRequest.UpdateCd
	orgAppVerInfo.LnkCd = pRequest.LnkCd
	orgAppVerInfo.LnkScrnCd = pRequest.LnkScrnCd
	orgAppVerInfo.LnkScrnRelayInfo = pRequest.LnkScrnRelayInfo
	orgAppVerInfo.LnkUrl = pRequest.LnkUrl
	orgAppVerInfo.NotcCtt = pRequest.NotcCtt
	orgAppVerInfo.Moddt = sql.NullTime{Time: modTime, Valid: true}
	orgAppVerInfo.Modifr = sql.NullString{String: pAdmnInfo.AdmnRegId, Valid: true}

	if err := db.Updates(&orgAppVerInfo).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "AppVerChg->Updates(&orgAppVerInfo)", err.Error())
		return false, bcnmafiamngcommon.ME002700004, bcnmafiamngcommon.ME002700004Msg
	}

	return true, "", ""
}

// AppVerDel
// @Summary :
// @Description :
func AppVerDel(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngsys.AppVerDelReq) (bool, string, string) {

	appVerInfo := dbmlmafiacommon.AppVerInfo{}
	if err := db.Where("mble_os_cd = ? AND app_ver = ?", pRequest.MbleOsCd, pRequest.AppVer).Take(&appVerInfo).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "AppVerDel->Take(&appVerInfo)", err.Error())
		return false, bcnmafiamngcommon.ME002700005, bcnmafiamngcommon.ME002700005Msg
	}

	// '사용' 상태의 앱 버전 삭제 불가
	if strings.Compare(appVerInfo.AppVerStCd, "AP00200002") == 0 {
		errCtx := errors.Errorf("mble_os_cd: %s, app_ver: %s, app_ver_st_cd: %s", appVerInfo.MbleOsCd, appVerInfo.AppVer, appVerInfo.AppVerStCd)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "AppVerDel", errors.Wrap(errCtx, "사용상태의 앱 버전 삭제 불가"))
		return false, bcnmafiamngcommon.ME002700007, bcnmafiamngcommon.ME002700007Msg
	}

	if err := db.Where("mble_os_cd = ? AND app_ver = ?", pRequest.MbleOsCd, pRequest.AppVer).Delete(&dbmlmafiacommon.AppVerInfo{}).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "AppVerDel->Delete(&appVerInfo)", err.Error())
		return false, bcnmafiamngcommon.ME002700005, bcnmafiamngcommon.ME002700005Msg
	}

	return true, "", ""
}

// PgmListInq
// @Summary : 프로그램 목록 조회
// @Description :
func PgmListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngsys.PgmListInqReq) (bool, string, string, bmlmafiamngsys.PgmListInqReply) {
	var reply bmlmafiamngsys.PgmListInqReply

	dbPgmList := db.Select(`
		apu.pgm_dv_cd AS PgmDvCd,
		cci.com_cd_nm AS PgmDvNm,
		apu.pgm_id AS PgmId,
		apu.pgm_nm AS PgmNm,
		apu.pgm_call_url AS PgmCallUrl,
		DATE_FORMAT(apu.regdt, '%Y-%m-%d') AS Regdt,
		DATE_FORMAT(apu.moddt, '%Y-%m-%d') AS Moddt`)
	dbPgmList = dbPgmList.Table("admn_pgm_url apu")
	dbPgmList = dbPgmList.Joins("JOIN com_cd_info cci ON apu.pgm_dv_cd = cci.com_cd AND cci.use_yn = 'Y'")

	// 프로그램 구분 검색조건
	if strings.Compare(pRequest.PgmDvCd, "") != 0 {
		dbPgmList = dbPgmList.Where("apu.pgm_dv_cd = ?", pRequest.PgmDvCd)
	}

	// 프로그램 명 검색조건
	if strings.Compare(pRequest.PgmNm, "") != 0 {
		dbPgmList = dbPgmList.Where("apu.pgm_nm LIKE ?", "%"+pRequest.PgmNm+"%")
	}

	// 프로그램 호출 URL 검색조건
	if strings.Compare(pRequest.PgmCallUrl, "") != 0 {
		dbPgmList = dbPgmList.Where("apu.pgm_call_url LIKE ?", "%"+pRequest.PgmCallUrl+"%")
	}

	err, sp := new(page.SimplyPageInfo).SimplyPagination(dbPgmList, pRequest.PageNo, pRequest.Pagerecnum, &reply.PgmList)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PgmListInq->Scan", err.Error())
		return false, bcnmafiamngcommon.ME002800001, bcnmafiamngcommon.ME002800001Msg, reply
	}

	reply.PageInfo = sp

	if reply.PgmList == nil {
		reply.PgmList = make([]bmlmafiamngsys.PgmInfo, 0)
	}

	return true, "", "", reply
}

// PgmDtlsInfoInq
// @Summary : 프로그램 상세 정보 조회
// @Description :
func PgmDtlsInfoInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngsys.PgmDtlsInfoInqReq) (bool, string, string, bmlmafiamngsys.PgmDtlsInfoInqReply) {
	var reply bmlmafiamngsys.PgmDtlsInfoInqReply

	dbPgmInfo := db.Select(`
		apu.pgm_dv_cd AS PgmDvCd,
		cci.com_cd_nm AS PgmDvNm,
		apu.pgm_id AS PgmId,
		apu.pgm_nm AS PgmNm,
		apu.pgm_call_url AS PgmCallUrl,
		DATE_FORMAT(apu.regdt, '%Y-%m-%d %T') AS Regdt,
		DATE_FORMAT(apu.moddt, '%Y-%m-%d %T') AS Moddt`)
	dbPgmInfo = dbPgmInfo.Table("admn_pgm_url apu")
	dbPgmInfo = dbPgmInfo.Joins("JOIN com_cd_info cci ON apu.pgm_dv_cd = cci.com_cd AND cci.use_yn = 'Y'")
	dbPgmInfo = dbPgmInfo.Where("apu.pgm_id = ?", pRequest.PgmId)
	if err := dbPgmInfo.Take(&reply).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PgmDtlsInfoInq->Take(&reply)", err.Error())
		return false, bcnmafiamngcommon.ME002800002, bcnmafiamngcommon.ME002800002Msg, reply
	}

	return true, "", "", reply
}

// PgmCre
// @Summary : 프로그램 생성
// @Description :
func PgmCre(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngsys.PgmCreReq) (bool, string, string) {

	// 동일 앱 버전 확인
	var exists bool
	if err := db.Raw(`SELECT EXISTS (SELECT 1 FROM admn_pgm_url WHERE pgm_id = ? AND pgm_call_url = ?)`, pRequest.PgmId, pRequest.PgmCallUrl).Find(&exists).Error; err != nil {
		errCtx := errors.Errorf("err: %v, pgm_id: %s, pgm_call_url: %s", err, pRequest.PgmId, pRequest.PgmCallUrl)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PgmCre->Find(&exists)", errors.Wrap(errCtx, "동일 프로그램 존재 여부 조회 실패"))
		return false, bcnmafiamngcommon.ME002800003, bcnmafiamngcommon.ME002800003Msg
	} else if exists {
		errCtx := errors.Errorf("pgm_id: %s, pgm_call_url: %s", pRequest.PgmId, pRequest.PgmCallUrl)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PgmCre", errors.Wrap(errCtx, "동일 프로그램 존재"))
		return false, bcnmafiamngcommon.ME002800004, bcnmafiamngcommon.ME002800004Msg
	}

	// 요청정보를 바탕으로 AdmnPgmUrl 생성
	newAdmnPgmUrl := dbmlmafiamng.AdmnPgmUrl{}
	if err := utility.RecastStruct(pRequest, &newAdmnPgmUrl); err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PgmCre->RecastStruct", err.Error())
		return false, bcnmafiamngcommon.ME002800003, bcnmafiamngcommon.ME002800003Msg
	}

	srvrTime, _ := utility.GetSrvrTime(db)
	newAdmnPgmUrl.PgmRegId = utility.MakeBizID("MP", 4)
	newAdmnPgmUrl.Regdt = srvrTime
	newAdmnPgmUrl.Regr = pAdmnInfo.AdmnRegId

	if err := db.Create(&newAdmnPgmUrl).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PgmCre->Create(&newAdmnPgmUrl)", err.Error())
		return false, bcnmafiamngcommon.ME002800003, bcnmafiamngcommon.ME002800003Msg
	}

	return true, "", ""
}

// PgmChg
// @Summary : 프로그램 수정
// @Description :
func PgmChg(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngsys.PgmChgReq) (bool, string, string) {

	orgAdmnPgmUrl := dbmlmafiamng.AdmnPgmUrl{}

	dbOrgAdmnPgmUrl := db.Where("pgm_id = ? AND pgm_call_url = ?", pRequest.PgmId, pRequest.PgmCallUrl)
	if err := dbOrgAdmnPgmUrl.Take(&orgAdmnPgmUrl).Error; err != nil {
		errCtx := errors.Errorf("err: %v, pgm_id: %s, pgm_call_url: %s", err, pRequest.PgmId, pRequest.PgmCallUrl)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PgmChg->Take(&orgAdmnPgmUrl)", errors.Wrap(errCtx, "프로그램 조회 실패"))
		return false, bcnmafiamngcommon.ME002800005, bcnmafiamngcommon.ME002800005Msg
	}

	modTime, _ := utility.GetSrvrTime(db)
	orgAdmnPgmUrl.PgmDvCd = pRequest.PgmDvCd
	orgAdmnPgmUrl.PgmNm = pRequest.PgmNm
	orgAdmnPgmUrl.PgmCallUrl = pRequest.PgmCallUrl
	orgAdmnPgmUrl.Moddt = sql.NullTime{Time: modTime, Valid: true}
	orgAdmnPgmUrl.Modifr = sql.NullString{String: pAdmnInfo.AdmnRegId, Valid: true}

	if err := db.Updates(&orgAdmnPgmUrl).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PgmChg->Updates(&orgAdmnPgmUrl)", err.Error())
		return false, bcnmafiamngcommon.ME002800005, bcnmafiamngcommon.ME002800005Msg
	}

	return true, "", ""
}

// PgmDel
// @Summary : 프로그램 삭제
// @Description :
func PgmDel(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngsys.PgmDelReq) (bool, string, string) {

	dbPgmDel := db.Where("pgm_id = ? AND pgm_call_url = ?", pRequest.PgmId, pRequest.PgmCallUrl).Delete(&dbmlmafiamng.AdmnPgmUrl{})
	if err := dbPgmDel.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PgmDel->Delete(&admnPgmUrl)", err.Error())
		return false, bcnmafiamngcommon.ME002800006, bcnmafiamngcommon.ME002800006Msg
	}

	if dbPgmDel.RowsAffected == 0 {
		errCtx := errors.Errorf("pgm_id: %s, pgm_call_url: %s", pRequest.PgmId, pRequest.PgmCallUrl)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PgmDel", errors.Wrap(errCtx, "프로그램 삭제 실패 - 존재하지 않는 프로그램"))
		return false, bcnmafiamngcommon.ME002800007, bcnmafiamngcommon.ME002800007Msg
	}

	return true, "", ""
}
