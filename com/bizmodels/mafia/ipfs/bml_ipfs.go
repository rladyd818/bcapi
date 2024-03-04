package ipfs

import "mime/multipart"

type rsltInfo struct {
	ResultDivCd string `json:"result_div_cd"` // 결과구분코드: "정상:ok, 오류:err"
	ResultMsg   string `json:"result_msg"`    // 결과메시지
	ResultCd    string `json:"result_cd"`     // 결과코드
}

// 계정 생성 요청 web -> api서버
type IPFSAccountCre struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}

// 계정 생성 회신 web -> api서버
type IPFSAccountCreRes struct {
	RsltInfo rsltInfo `json:"result_info"`
	WltAddr  string   `json:"wlt_addr"` //지갑주소
	Prvkey   string   `json:"prv_key"`  //개인키
}

// 계정 생성 회신 api -> ipfs서버
type IPFSAccountCreToIPFSRes struct {
	WltAddr string `json:"wallet_address"` //지갑주소
	Prvkey  string `json:"private_key"`    //개인키
}

// 계정 등록 요청 web -> api서버
type IPFSAccountReg struct {
	MmbNo   string `json:"member_number" binding:"required"`  //회원번호
	WltAddr string `json:"wallet_address" binding:"required"` //지갑주소
	Prvkey  string `json:"private_key" binding:"required"`    //개인키
}

// 계정 등록 회신 web -> api서버
type IPFSAccountRegRes struct {
	RsltInfo rsltInfo `json:"result_info"`
}

// 계정 등록 요청 api -> ipfs서버
type IPFSAccountRegToIPFS struct {
	WltAddr string `json:"wlt_addr" binding:"required"` //지갑주소
	Prvkey  string `json:"prv_key" binding:"required"`  //개인키
}

// 파일 업로드 요청 web -> api서버
type IPFSFileUpld struct {
	File     *multipart.FileHeader `json:"file"`      //파일
	JsonFile string                `json:"json_file"` //json파일
}

// 파일 업로드 회신 web -> api서버
type IPFSFileUpldRes struct {
	RsltInfo rsltInfo `json:"result_info"`
	CID      string   `json:"cid"`       //cid
	LinkName string   `json:"link_name"` //link이름
}

// 파일 업로드 회신 api -> ipfs서버
type IPFSFileUpldToIPFSRes struct {
	FileUrl     string `json:"file_url"`      //파일url
	JsonFileUrl string `json:"json_file_url"` //json파일url
}

// 파일 다운로드 요청 web -> api서버
type IPFSFileDnld struct {
	MmbNo       string `json:"member_number" binding:"required"`        //회원번호
	FileUrl     string `json:"file_url" binding:"required"`             //파일url
	FileName    string `json:"file_name" binding:"omitempty"`           //파일이름
	Decrypt     bool   `json:"decrypt" binding:"omitempty"`             //복호화여부
	OwnrWltAddr string `json:"owner_wallet_address" binding:"required"` //소유자지갑주소
	OwnrPrvkey  string `json:"owner_private_key" binding:"required"`    //소유자개인키
}

type IPFSFileDnldRes struct {
	RsltInfo rsltInfo `json:"result_info"`
}

// 파일 다운로드 요청 api -> ipfs서버
type IPFSFileDnldToIPFS struct {
	Url      string `json:"url"`       //파일url
	FileName string `json:"file_name"` //파일이름
	Decrypt  bool   `json:"decrypt"`   //복호화여부
	WltAddr  string `json:"wlt_addr"`  //지갑주소
	Prvkey   string `json:"prv_key"`   //개인키
}

type IPFSFileDnldToIPFSRes struct {
	RsltInfo rsltInfo `json:"result_info"`
}

// 계정 소유권 양도 요청 web -> api서버
type FileOwnsTnsf struct {
	MmbNo        string `json:"member_number" binding:"required"`          //회원번호
	FileUrl      string `json:"file_url" binding:"required"`               //파일url
	OwnrWltAddr  string `json:"owner_wallet_address" binding:"required"`   //소유자지갑주소
	OwnrPrvkey   string `json:"owner_private_key" binding:"required"`      //소유자개인키
	RecvrWltAddr string `json:"receiver_wallt_address" binding:"required"` //수령인지갑주소
}

// 계정 소유권 양도 회신 web -> api서버
type FileOwnsTnsfRes struct {
	RsltInfo rsltInfo `json:"result_info"`
}

// 계정 소유권 양도 요청 api -> ipfs서버
type FileOwnsTnsfToIPFS struct {
	Url        string `json:"url"`          //파일url
	WltAddr    string `json:"wlt_addr"`     //소유자지갑주소
	Prvkey     string `json:"prv_key"`      //소유자개인키
	RcvWltAddr string `json:"rcv_wlt_addr"` //수령인지갑주소
}

// 계정 소유권 양도 회신 api -> ipfs서버
type FileOwnsTnsfToIPFSRes struct {
	RsltInfo rsltInfo `json:"result_info"`
}

// 계정 소유권 양수 요청 web -> api서버
type FileOwnsUdtk struct {
	FileUrl      string `json:"file_url" binding:"required"`               //파일url
	RecvrWltAddr string `json:"receiver_wallt_address" binding:"required"` //수령인지갑주소
	RecvrPrvkey  string `json:"receiver_private_key" binding:"required"`   //수령인개인키
}

// 계정 소유권 양수 회신 web -> api서버
type FileOwnsUdtkRes struct {
	Result bool `json:"result"` //결과
}

// 계정 소유권 양수 요청 api -> ipfs서버
type FileOwnsUdtkToIPFS struct {
	FileUrl      string `json:"file_url"`               //파일url
	RecvrWltAddr string `json:"receiver_wallt_address"` //수령인지갑주소
	RecvrPrvkey  string `json:"receiver_private_key"`   //수령인개인키
}

// 계정 소유권 양수 회신 api -> ipfs서버
type FileOwnsUdtkToIPFSRes struct {
	Result bool `json:"result"` //결과
}

// 그룹 생성 요청1 web -> api서버
type GrpCreReq struct {
	GrpNm string `json:"group_name" binding:"required"` //그룹명
}

// 그룹 생성 요청1 회신 web -> api서버
type GrpCreReqRes struct {
	Result bool `json:"result"` //결과
}

// 그룹 생성 요청1 api -> ipfs서버
type GrpCreReqToIPFS struct {
	GrpNm string `json:"group_name"` //그룹명
}

// 그룹 생성 요청1 회신 api -> ipfs서버
type GrpCreReqToIPFSRes struct {
	Result bool `json:"result"` //결과
}

// 그룹 생성 요청2 web -> api서버
type LnkRnw struct {
	GrpNm string `json:"group_name" binding:"required"` //그룹명
}

// 그룹 생성 요청2 회신 web -> api서버
type LnkRnwRes struct {
	IpnsLink string `json:"ipns_link"` //ipns링크
}

// 그룹 생성 요청2 api -> ipfs서버
type LnkRnwToIPFS struct {
	GrpNm string `json:"group_name"` //그룹명
}

// 그룹 생성 요청2 회신 api -> ipfs서버
type LnkRnwToIPFSRes struct {
	IpnsLink string `json:"ipns_link"` //ipns링크
}
