package mngnft

// 마피아카드목록조회 요청
type MafCrdListInq struct {
	// AdmnNo          string `json:"admin_number" binding:"required"`                 //관리자번호
	NftCrdNm        string `json:"nft_card_name" binding:"omitempty"`               //NFT카드명
	NftCrdStCd      string `json:"nft_card_state_code" binding:"omitempty"`         //NFT카드상태코드
	OwnrNm          string `json:"owner_name" binding:"omitempty"`                  //소유자명
	NftCrdSrcdyDvCd string `json:"nft_card_searchday_div_code" binding:"omitempty"` //NFT카드검색일구분코드
	NftCrdSrchStrdt string `json:"nft_card_search_startdt" binding:"omitempty"`     //NFT카드검색시작일
	NftCrdSrchEnddt string `json:"nft_card_search_enddate" binding:"omitempty"`     //NFT카드검색종료일
	NftCrdDvCd      string `json:"nft_card_div_code" binding:"omitempty"`           //NFT카드구분코드
	NftCrdGrdCd     string `json:"nft_card_grade_code" binding:"omitempty"`         //NFT카드등급코드
	NftCrdAfltCd    string `json:"nft_card_affiliate_code" binding:"omitempty"`     //NFT카드계열코드
	NftCrdHoldDvCd  string `json:"nft_card_holding_div_code" binding:"omitempty"`   //NFT카드보유구분코드
	UtltyMontYn     string `json:"utilty_mount_fg" binding:"omitempty"`             //유틸리티장착여부
	PageNo          int64  `json:"page_number" binding:"required"`                  //페이지번호
	Pagerecnum      int64  `json:"pagerecnum" binding:"required"`                   //페이지당출력레코드수
}

// 마피아카드
type MafCrd struct {
	NftCrdNo       string `json:"nft_card_number"`           //NFT카드번호
	NftCrdDvCd     string `json:"nft_card_div_code"`         //NFT카드구분코드
	NftCrdDvNm     string `json:"nft_card_div_name"`         //NFT카드구분명
	NftCrdGrdCd    string `json:"nft_card_grade_code"`       //NFT카드등급코드
	NftCrdGrdNm    string `json:"nft_card_grade_name"`       //NFT카드등급명
	NftCrdAfltCd   string `json:"nft_card_affiliate_code"`   //NFT카드계열코드
	NftCrdAfltNm   string `json:"nft_card_affiliate_name"`   //NFT카드계열명
	NftCrdNm       string `json:"nft_card_name"`             //NFT카드명
	NftCrdStNm     string `json:"nft_card_state_name"`       //NFT카드상태명
	OwnrNm         string `json:"owner_name"`                //소유자명
	NftCrdHoldDvNm string `json:"nft_card_holding_div_name"` //NFT카드보유구분명
	UtltyMontYn    string `json:"utilty_mount_fg"`           //유틸리티장착여부
	BlkchnNm       string `json:"blockchain_name"`           //블록체인명                //페이지당출력레코드수
}

// 마피아카드목록조회 응답
type MafCrdListInqReply struct {
	MafCrdList []MafCrd `json:"mafi_card_list"` //마피아카드목록
}

// 마피아카드상세정보조회 요청
type MafCrdDtlsInfoInq struct {
	AdmnNo   string `json:"admin_number" binding:"required"`    //관리자번호
	NftCrdNo string `json:"nft_card_number" binding:"required"` //NFT카드번호
}

// 마피아카드상세정보조회 응답
type MafCrdDtlsInfoInqReply struct {
	NftCrdNo           string `json:"nft_card_number"`              //NFT카드번호
	NftCrdDvCd         string `json:"nft_card_div_code"`            //NFT카드구분코드
	NftCrdGrdCd        string `json:"nft_card_grade_code"`          //NFT카드등급코드
	NftCrdAfltCd       string `json:"nft_card_affiliate_code"`      //NFT카드계열코드
	NftCrdNm           string `json:"nft_card_name"`                //NFT카드명
	NftCrdStCd         string `json:"nft_card_state_code"`          //NFT카드상태코드
	OwnrNm             string `json:"owner_name"`                   //소유자명
	NftCrdHoldDvCd     string `json:"nft_card_holding_div_code"`    //NFT카드보유구분코드
	NftCrdDestn        string `json:"nft_card_desctn"`              //NFT카드설명
	NftCrdImgUrl       string `json:"nft_card_img_url"`             //NFT카드이미지URL
	UtltyCrdMontYn     string `json:"utilty_card_mount_fg"`         //유틸리티카드장착여부
	UtltyCrdIstdt      string `json:"utilty_card_installationdate"` //유틸리티카드장착일
	UtltyCrdMontReledt string `json:"utilty_card_mount_relesdate"`  //유틸리티카드장착해제일
	BlkchnDvCd         string `json:"blockchain_div_code"`          //블록체인구분코드
	SmctrtAddr         string `json:"smartcontract_address"`        //스마트컨트랙트주소
	BizWltAddr         string `json:"biz_wallet_address"`           //업무지갑주소
	TrsnId             string `json:"transaction_id"`               //트랜잭션ID
	NftTknId           int64  `json:"nft_token_id"`                 //NFT토큰ID
}

// MafCrdListReqInfo : 마피아카드목록요청정보
type MafCrdListReqInfo struct {
	AdmnNo          string `json:"admin_number" binding:"required"`                 //관리자번호
	NftCrdNm        string `json:"nft_card_name" binding:"omitempty"`               //NFT카드명
	NftCrdStCd      string `json:"nft_card_state_code" binding:"omitempty"`         //NFT카드상태코드
	OwnrNm          string `json:"owner_name" binding:"omitempty"`                  //소유자명
	NftCrdSrcdyDvCd string `json:"nft_card_searchday_div_code" binding:"omitempty"` //NFT카드검색일구분코드
	NftCrdSrchStrdt string `json:"nft_card_search_startdt" binding:"omitempty"`     //NFT카드검색시작일
	NftCrdSrchEnddt string `json:"nft_card_search_enddate" binding:"omitempty"`     //NFT카드검색종료일
	NftCrdDvCd      string `json:"nft_card_div_code" binding:"omitempty"`           //NFT카드구분코드
	NftCrdGrdCd     string `json:"nft_card_grade_code" binding:"omitempty"`         //NFT카드등급코드
	NftCrdAfltCd    string `json:"nft_card_affiliate_code" binding:"omitempty"`     //NFT카드계열코드
	NftCrdHoldDvCd  string `json:"nft_card_holding_div_code" binding:"omitempty"`   //NFT카드보유구분코드
	UtltyMontYn     string `json:"utilty_mount_fg" binding:"omitempty"`             //유틸리티장착여부
	PageNo          int64  `json:"page_number" binding:"required"`                  //페이지번호
	Pagerecnum      int64  `json:"pagerecnum" binding:"required"`                   //페이지당출력레코드수
}

// MafCrdListReplyInfo : 마피아카드목록회신정보
type MafCrdListReplyInfo struct {
	MafCrdList []MafCrdReplyInfo `json:"mafi_card_list"` //마피아카드목록
}

// MafCrdReplyInfo : 마피아카드회신정보
type MafCrdReplyInfo struct {
	NftCrdNo       string `json:"nft_card_number"`           //NFT카드번호
	NftCrdDvCd     string `json:"nft_card_div_code"`         //NFT카드구분코드
	NftCrdDvNm     string `json:"nft_card_div_name"`         //NFT카드구분명
	NftCrdGrdCd    string `json:"nft_card_grade_code"`       //NFT카드등급코드
	NftCrdGrdNm    string `json:"nft_card_grade_name"`       //NFT카드등급명
	NftCrdAfltCd   string `json:"nft_card_affiliate_code"`   //NFT카드계열코드
	NftCrdAfltNm   string `json:"nft_card_affiliate_name"`   //NFT카드계열명
	NftCrdNm       string `json:"nft_card_name"`             //NFT카드명
	NftCrdStNm     string `json:"nft_card_state_name"`       //NFT카드상태명
	OwnrNm         string `json:"owner_name"`                //소유자명
	NftCrdHoldDvNm string `json:"nft_card_holding_div_name"` //NFT카드보유구분명
	UtltyMontYn    string `json:"utilty_mount_fg"`           //유틸리티장착여부
	BlkchnNm       string `json:"blockchain_name"`           //블록체인명
}

// MafCrdDtlsReqInfo : 마피아카드상세요청정보
type MafCrdDtlsReqInfo struct {
	AdmnNo   string `json:"admin_number" binding:"required"`    //관리자번호
	NftCrdNo string `json:"nft_card_number" binding:"required"` //NFT카드번호
}

// MafCrdDtlsReplyInfo : 마피아카드상세회신정보
type MafCrdDtlsReplyInfo struct {
	NftCrdNo           string `json:"nft_card_number"`              //NFT카드번호
	NftCrdDvCd         string `json:"nft_card_div_code"`            //NFT카드구분코드
	NftCrdGrdCd        string `json:"nft_card_grade_code"`          //NFT카드등급코드
	NftCrdAfltCd       string `json:"nft_card_affiliate_code"`      //NFT카드계열코드
	NftCrdNm           string `json:"nft_card_name"`                //NFT카드명
	NftCrdStCd         string `json:"nft_card_state_code"`          //NFT카드상태코드
	OwnrNm             string `json:"owner_name"`                   //소유자명
	NftCrdHoldDvCd     string `json:"nft_card_holding_div_code"`    //NFT카드보유구분코드
	NftCrdDestn        string `json:"nft_card_desctn"`              //NFT카드설명
	NftCrdImgUrl       string `json:"nft_card_img_url"`             //NFT카드이미지URL
	UtltyCrdMontYn     string `json:"utilty_card_mount_fg"`         //유틸리티카드장착여부
	UtltyCrdIstdt      string `json:"utilty_card_installationdate"` //유틸리티카드장착일
	UtltyCrdMontReledt string `json:"utilty_card_mount_relesdate"`  //유틸리티카드장착해제일
	BlkchnDvCd         string `json:"blockchain_div_code"`          //블록체인구분코드
	SmctrtAddr         string `json:"smartcontract_address"`        //스마트컨트랙트주소
	BizWltAddr         string `json:"biz_wallet_address"`           //업무지갑주소
	TrsnId             string `json:"transaction_id"`               //트랜잭션ID
	NftTknId           string `json:"nft_token_id"`                 //NFT토큰ID
}
