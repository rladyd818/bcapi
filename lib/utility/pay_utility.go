package utility

import (
	bcncommon "bcapi/com/bizconst/common"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io/ioutil"
	"net/http"
	"net/url"
	"path"
)

const (
	baseURL       = "https://api-dev-pg.reappay.net/api"
	paddingZero32 = "00000000000000000000000000000000"
)

// Secrets: aws의 secrets manager에 설정한 payment-system관련 key-value데이터쌍을 담을 구조체
type Secrets struct {
	ID  string `json:"id"`
	PW  string `json:"pw"`
	UID string `json:"uid"`
}

// CardInfo: 최초 결제카드 등록 시 빌링키를 발급받기 위해 사용하는 카드정보 구조체
type CardInfo struct {
	CardNumber string `json:"cardNo"`    // 카드번호
	ExpireYy   string `json:"expireYy"`  // 유효기간의 년
	ExpireMm   string `json:"expireMm"`  // 유효기간의 월
	Password   string `json:"passwd"`    // 카드 비밀번호 앞 2자리
	Birthday   string `json:"birthday"`  // yyMMdd 생년월일 또는 사업자번호 숫자만
	Timestamp  string `json:"timestamp"` // timestamp 13자리
}

// CommonRes: pg관련 api에 공통으로 사용하는 응답 json 구조체
type CommonRes struct {
	Code      *string `json:"code"`
	Status    int64   `json:"status"`
	Message   string  `json:"message"`
	Timestamp int64   `json:"timestamp"`
}

// LoginReq: 로그인 요청
type LoginReq struct {
	UserID   string `json:"userId"`   // 아이디
	Password string `json:"password"` // 패스워드
}

// LoginContent: 로그인 응답 중에 content속성
type LoginContent struct {
	AccessToken  string `json:"access_token"`  // 액세스토큰
	RefreshToken string `json:"refresh_token"` // 리프레쉬토큰
	TokenType    string `json:"token_type"`    // 토큰타입
	ExpiresIn    int64  `json:"expires_in"`    // 만료시간
	Scope        string `json:"scope"`         //
	JTI          string `json:"jti"`           //
}

// LoginRes: 로그인 응답
type LoginRes struct {
	CommonRes
	Content *LoginContent `json:"content"` // 잘못된 요청시 null이 반환되므로 포인터로 선언해야함
}

// BillKeyCommonContent: pg관련 api중에 빌링키 관련 api에서 공통으로 사용하는 응답 json의 content속성 구조체
type BillKeyCommonContent struct {
	ID               *string `json:"billkeytid"`              // PG거래번호
	TotalAmount      *string `json:"billkeytotAmt"`           // 결제금액
	VatAmount        *string `json:"billkeyvatAmt"`           // vat금액
	SupplyAmount     *string `json:"billkeysplAmt"`           // 공급가액
	ApprovalNumber   *string `json:"billkeyapprovalNumb"`     // 승인번호
	TradeDateTime    *string `json:"billkeytradeDateTime"`    // 거래일시(yyyyMMddHHmmss)
	RespCode         *string `json:"billkeyrespCode"`         // 응답코드
	RespMessage      *string `json:"billkeyrespMessage"`      // 응답메시지
	IssuerCardType   *string `json:"billkeyissuerCardType"`   // 발급사타입
	IssuerCardName   *string `json:"billkeyissuerCardName"`   // 발급사명
	PurchaseCardType *string `json:"billkeypurchaseCardType"` // 매입사타입
	PurchaseCardName *string `json:"billkeypurchaseCardName"` // 매입사명
	MaskedCardNumber *string `json:"billkeymaskedCardNumb"`   // 마스킹된 카드번호
	CardType         *string `json:"billkeycardType"`         // 카드구분
	BillingToken     *string `json:"billkeybillingToken"`     // 빌링키
	Transeq          *string `json:"billkeyTranseq"`          // Transeq
	Installment      *string `json:"billkeyinstallment"`      // 할부개월수
	OrderNo          *string `json:"billkeyOrderNo"`          // 주문번호
	Payload          *string `json:"billkeypayload"`          // payload
}

// BillKeyCommonRes: pg관련 api중에 빌링키 관련 api에서 공통으로 사용하는 응답 json 구조체
type BillKeycommonRes struct {
	CommonRes
	Content *BillKeyCommonContent `json:"content"`
}

// BillKeyRegistReq: 빌링키 등록 요청
type BillKeyRegistReq struct {
	CardNumber    string `json:"billkey_cardNumb"`   // 카드번호
	ExpiryDate    string `json:"billkey_expiryDate"` // 유효기간(월+년)
	Password      string `json:"billkey_password2"`  // 카드 비밀번호 앞 2자리
	UserInfo      string `json:"billkey_userInfo"`   // yyMMdd 생년월일 또는 사업자번호 숫자만
	EncryptedData string `json:"encryptData"`
	EncryptYn     string `json:"encryptYn"`
	Payload       string `json:"payload"`
}

// BillKeyQueryReq: 빌링키 등록확인 요청
type BillKeyQueryReq struct {
	BillingToken string `json:"billingToken"` // 빌링키
	Payload      string `json:"payload"`      // 가맹점데이터
}

// BillKeyPayReq: 빌링키 결제요청 요청
type BillKeyPayReq struct {
	BillingToken string `json:"billingToken"` // 빌링키
	BuyerTel     string `json:"buyerTel"`     // 구매자 전화번호
	CardCate     string `json:"cardCate"`     // 인증구분(02:주민번호,03:휴대폰번호,04:사업자번호)
	GoodsName    string `json:"goodsName"`    // 상품명
	Installment  string `json:"installment"`  // 할부
	InterestFree string `json:"interestFree"` //
	Payload      string `json:"payload"`      // 가맹점데이터
	ProductType  int64  `json:"productType"`  // 상품 타입
	TaxFlag      string `json:"taxFlag"`      // 과세여부(과세:00, 비과세:01)
	TestPay      string `json:"testPay"`      // 테스트 여부(Y:테스트, N:실거래)
	TotalAmount  string `json:"totAmt"`       // 결제금액
	VatAmount    string `json:"vatAmt"`       // VAT금액
}

// BillKeyCancelReq: 빌링키 등록취소 요청
type BillKeyCancelReq struct {
	BillingToken string `json:"billingToken"` // 빌링키
	Payload      string `json:"payload"`      // 가맹점데이터
}

// PayCommonContent: pg관련 api중에 카드 승인 관련 api에서 공통으로 사용하는 응답 json 구조체
type PayCommonContent struct {
	Code           *string `json:"payResponseCode"`           // pay 결과 코드
	Message        *string `json:"payResponseMsg"`            // pay 결과 메세지
	PayDate        *string `json:"payResponsePayDate"`        // pay 날짜
	PayTime        *string `json:"payResponsePayTime"`        // pay 시간
	Amount         *string `json:"payResponseAmt"`            // pay 금액
	PgSeq          *string `json:"payResponsePgSeq"`          // pay seq (PG사 seq key)
	OrderNumber    *string `json:"payResponseOrderNo"`        // 주문 번호
	PayType        *string `json:"payResponsePayType"`        // 지불 수단
	ApprovalYMDHMS *string `json:"payResponseApprovalYMDHMS"` // 승인 일시
	ApprovalNumber *string `json:"payResponseApprovalNo"`     // 승인 번호
	CardID         *string `json:"payResponseCardId"`         // 카드 ID
	CardName       *string `json:"payResponseCardNm"`         // 카드 명
	SellMm         *string `json:"payResponseSellMm"`         // 할부 개월
	ZeroFeeYn      *string `json:"payResponseZerofeeYn"`      // 무이자 여부
	CertYn         *string `json:"payResponseCertYn"`         // 인증 여부
	ContractYn     *string `json:"payResponseContractYn"`     // 직가맹 여부
	PartCancelFlag *string `json:"payResponsePartCancelFlag"` // 부분취소 여부
	RemainAmount   *string `json:"payResponseRemainAmt"`      // 남은 금액
	TestYn         *string `json:"payResponseTestYn"`         // 테스트 여부
	TranSeq        *string `json:"payResponseTranSeq"`        // 거래번호
	Installment    *string `json:"payResponseInstallment"`    // 할부
	ProductType    *string `json:"payResponseProductType"`    // 상품구분
	BizNumber      *string `json:"payResponseBizNo"`          // 사업자등록번호
}

// PayCancelReq: 카드 결제 취소 요청
type PayCancelReq struct {
	CancelAmount string `json:"cancelAmt"`  // 취소금액
	CancelType   string `json:"cancelType"` // 취소종류 (기본값 : 0) 0 전체취소 1 부분취소
	RequestID    string `json:"requestId"`  // 고객사 회원id
	TranSeq      string `json:"tranSeq"`    // 거래 번호
}

// PayCancelRes: 카드 결제 취소 응답
type PayCancelRes struct {
	CommonRes
	Content *PayCommonContent `json:"content"`
}

// ConvertArrayToBuff : 배열(슬라이스)을 buffer로 변환해주는 함수
// @Summary :
// @Description :
// @Param target []interface{}
// @Return *bytes.Buffer
func ConvertArrayToBuff(target []interface{}) *bytes.Buffer {
	pbytes, _ := json.Marshal(target)
	buff := bytes.NewBuffer(pbytes)

	return buff
}

// ConvertStructToBuff : 구조체를 buffer로 변환해주는 함수
// @Summary :
// @Description :
// @Param target []interface{}
// @Return *bytes.Buffer
func ConvertStructToBuff(target interface{}) *bytes.Buffer {
	pbytes, _ := json.Marshal(target)
	buff := bytes.NewBuffer(pbytes)

	return buff
}

// DoClient : *http.Requset를 넣으면 요청을 실행한 후 응답과 응답body를 읽은 []byte를 반환함
// @Summary :
// @Description :
// @Param req *http.Request
// @Return []byte, *http.Response
func DoClient(req *http.Request) ([]byte, *http.Response) {
	client := &http.Client{}
	res, err := client.Do(req)
	if err != nil {
		panic(err)
	}

	bytes, _ := ioutil.ReadAll(res.Body)

	return bytes, res
}

// Login: 인증 -> 로그인
func Login(secrets Secrets) (error, LoginRes) {

	reqBody := ConvertStructToBuff(LoginReq{UserID: secrets.ID, Password: secrets.PW})
	u, err := url.Parse(baseURL)
	if err != nil {
		PrintLog(nil, bcncommon.SystemLogError, "Login-->Parse", "baseURL: ", baseURL)
		PrintLog(nil, bcncommon.SystemLogError, "PG login url.Parse failed", err.Error())
		return err, LoginRes{}
	}
	u.Path = path.Join(u.Path, "v1", "auth", "login")

	req, err := http.NewRequest(http.MethodPost, u.String(), reqBody)
	if err != nil {
		PrintLog(nil, bcncommon.SystemLogError, "Login-->NewRequest", "URL: ", u.String())
		PrintLog(nil, bcncommon.SystemLogError, "NewRequest failed", err.Error())
		return err, LoginRes{}
	}
	req.Header.Add("Content-Type", "application/json")
	resData, res := DoClient(req)
	defer res.Body.Close()

	var loginRes LoginRes
	if err := json.Unmarshal(resData, &loginRes); err != nil {
		PrintLog(nil, bcncommon.SystemLogError, "Login-->Unmarshal")
		PrintLog(nil, bcncommon.SystemLogError, "response json data unmarshal failed", err.Error())
		return err, LoginRes{}
	}

	return nil, loginRes
}

func BillKeyApiRequest(token string, apiName string, reqInfo interface{}) (error, BillKeycommonRes) {
	reqBody := ConvertStructToBuff(reqInfo)
	u, err := url.Parse(baseURL)
	if err != nil {
		PrintLog(nil, bcncommon.SystemLogError, "BillKeyApiRequest-->Parse", "baseURL: ", baseURL)
		PrintLog(nil, bcncommon.SystemLogError, "PG BillKeyApiRequest url.Parse failed", err.Error())
		return err, BillKeycommonRes{}
	}
	u.Path = path.Join(u.Path, "v1", "pay", apiName)
	// reqURL := path.Join(baseURL, "v1", "pay", apiName)

	req, err := http.NewRequest(http.MethodPost, u.String(), reqBody)
	if err != nil {
		PrintLog(nil, bcncommon.SystemLogError, "BillKeyApiRequest-->NewRequest", "URL: ", u.String())
		PrintLog(nil, bcncommon.SystemLogError, "NewRequest failed", err.Error())
		return err, BillKeycommonRes{}
	}
	req.Header.Add("Authorization", "bearer "+token)
	req.Header.Add("Content-Type", "application/json")
	resData, res := DoClient(req)
	defer res.Body.Close()

	var billKeycommonRes BillKeycommonRes
	if err := json.Unmarshal(resData, &billKeycommonRes); err != nil {
		PrintLog(nil, bcncommon.SystemLogError, "BillKeyApiRequest-->Unmarshal")
		PrintLog(nil, bcncommon.SystemLogError, "response json data unmarshal failed", err.Error())
		return err, BillKeycommonRes{}
	}

	return nil, billKeycommonRes
}

// // BillKeyRegist: 빌링키 거래 -> 빌링키 등록
// func BillKeyRegist(token string, billKeyRegistInfo BillKeyRegistReq) (error, BillKeycommonRes) {
// 	reqBody := ConvertStructToBuff(billKeyRegistInfo)
// 	reqURL := path.Join(baseURL, "v1", "pay", "billkeyregist")

// 	req, err := http.NewRequest(http.MethodPost, reqURL, reqBody)
// 	if err != nil {
// 		fmt.Println(err)
// 		return err, BillKeycommonRes{}
// 	}
// 	req.Header.Add("Authorization", "bearer "+token)
// 	resData, res := DoClient(req)
// 	defer res.Body.Close()

// 	var billKeyRegistRes BillKeycommonRes
// 	if err := json.Unmarshal(resData, &billKeyRegistRes); err != nil {
// 		fmt.Println(err)
// 		return err, BillKeycommonRes{}
// 	}

// 	return nil, billKeyRegistRes
// }

// // BillKeyQuery: 빌링키 거래 -> 빌링키 등록확인
// func BillKeyQuery(token string, billKeyQueryInfo BillKeyQueryReq) (error, BillKeycommonRes) {
// 	reqBody := ConvertStructToBuff(billKeyQueryInfo)
// 	reqURL := path.Join(baseURL, "v1", "pay", "billkeyquery")

// 	req, err := http.NewRequest(http.MethodPost, reqURL, reqBody)
// 	if err != nil {
// 		fmt.Println(err)
// 		return err, BillKeycommonRes{}
// 	}
// 	req.Header.Add("Authorization", "bearer "+token)
// 	resData, res := DoClient(req)
// 	defer res.Body.Close()

// 	var billKeyQueryRes BillKeycommonRes
// 	if err := json.Unmarshal(resData, &billKeyQueryRes); err != nil {
// 		fmt.Println(err)
// 		return err, BillKeycommonRes{}
// 	}

// 	return nil, billKeyQueryRes
// }

// // BillKeyPay: 빌링키 거래 -> 빌링키 결제요청
// func BillKeyPay(token string, billKeyPayInfo BillKeyPayReq) (error, BillKeycommonRes) {
// 	reqBody := ConvertStructToBuff(billKeyPayInfo)
// 	reqURL := path.Join(baseURL, "v1", "pay", "billkeypay")

// 	req, err := http.NewRequest(http.MethodPost, reqURL, reqBody)
// 	if err != nil {
// 		fmt.Println(err)
// 		return err, BillKeycommonRes{}
// 	}
// 	req.Header.Add("Authorization", "bearer "+token)
// 	resData, res := DoClient(req)
// 	defer res.Body.Close()

// 	var billKeyPayRes BillKeycommonRes
// 	if err := json.Unmarshal(resData, &billKeyPayRes); err != nil {
// 		fmt.Println(err)
// 		return err, BillKeycommonRes{}
// 	}

// 	return nil, billKeyPayRes
// }

// // BillKeyCancel: 빌링키 거래 -> 빌링키 등록취소
// func BillKeyCancel(token string, billKeyCancelInfo BillKeyCancelReq) (error, BillKeycommonRes) {
// 	reqBody := ConvertStructToBuff(billKeyCancelInfo)
// 	reqURL := path.Join(baseURL, "v1", "pay", "billkeycancel")

// 	req, err := http.NewRequest(http.MethodPost, reqURL, reqBody)
// 	if err != nil {
// 		fmt.Println(err)
// 		return err, BillKeycommonRes{}
// 	}
// 	req.Header.Add("Authorization", "bearer "+token)
// 	resData, res := DoClient(req)
// 	defer res.Body.Close()

// 	var billKeyCancelRes BillKeycommonRes
// 	if err := json.Unmarshal(resData, &billKeyCancelRes); err != nil {
// 		fmt.Println(err)
// 		return err, BillKeycommonRes{}
// 	}

// 	return nil, billKeyCancelRes
// }

// PayCancel: 카드 승인 -> 결제 취소
func PayCancel(token string, payCancelInfo PayCancelReq) (error, PayCancelRes) {
	reqBody := ConvertStructToBuff(payCancelInfo)
	u, err := url.Parse(baseURL)
	if err != nil {
		PrintLog(nil, bcncommon.SystemLogError, "PayCancel-->Parse", "baseURL: ", baseURL)
		PrintLog(nil, bcncommon.SystemLogError, "PG PayCancel url.Parse failed", err.Error())
		return err, PayCancelRes{}
	}
	u.Path = path.Join(u.Path, "v1", "pay", "cancel")

	req, err := http.NewRequest(http.MethodPost, u.String(), reqBody)
	if err != nil {
		PrintLog(nil, bcncommon.SystemLogError, "PayCancel-->NewRequest", "URL: ", u.String())
		PrintLog(nil, bcncommon.SystemLogError, "NewRequest failed", err.Error())
		return err, PayCancelRes{}
	}
	req.Header.Add("Authorization", "bearer "+token)
	req.Header.Add("Content-Type", "application/json")
	resData, res := DoClient(req)
	defer res.Body.Close()

	var payCancelRes PayCancelRes
	if err := json.Unmarshal(resData, &payCancelRes); err != nil {
		PrintLog(nil, bcncommon.SystemLogError, "PayCancel-->Unmarshal")
		PrintLog(nil, bcncommon.SystemLogError, "response json data unmarshal failed", err.Error())
		return err, PayCancelRes{}
	}

	return nil, payCancelRes
}

// EncrypteCardInfo: 카드정보 암호화 (AES256/CBC/PKCS5PADDING)
func EncrypteCardInfo(id string, api string, jti string, data CardInfo) (error, string) {
	// 32byte 로그인정보의 userId(예: testid) + api (예: billkeyregist) = "testidbillkeyregist"
	apiKey := id + api
	paddingCnt := len(paddingZero32) - len(id+api)

	// 32 byte보다 부족한 자리는 "0"으로 채움
	secretKey := apiKey + paddingZero32[0:paddingCnt]
	// 로그인 응답으로 받은 jti를 16byte만큼 잘라서 iv로 사용
	iv := jti[0:16]

	// data.Timestamp = strconv.FormatInt(time.Now().UnixMilli(), 10)

	encodedData, err := json.Marshal(&data)
	if err != nil {
		PrintLog(nil, bcncommon.SystemLogError, "EncrypteCardInfo-->Marshal")
		PrintLog(nil, bcncommon.SystemLogError, "CardInfo struct data marshal failed", err.Error())
		return err, ""
	}

	// fmt.Println(string(encodedData))

	encryptedData := AESCBCPKCS5Encrypt(string(encodedData), []byte(secretKey), iv)
	encryptedString := base64.StdEncoding.EncodeToString(encryptedData)
	// fmt.Println(encryptedString)

	return err, encryptedString
}
