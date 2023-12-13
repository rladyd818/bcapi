package mngcommon

import (
	"bcapi/lib/utility/page"
	"time"
)

// ScrnBascInfoReq : 화면기준정보요청
type ScrnBascInfoReq struct {
	AdmnNo     string `json:"admin_number" binding:"required"`    // 관리자번호
	AdmnScrnId string `json:"admin_screen_id" binding:"required"` // 관리자화면ID
}

// ScrnBascInfoReply : 화면기준정보회신
type ScrnBascInfoReply struct {
	ComCdGrpList []ComCdGrpInfoRet `json:"common_code_group_list"` // 공통코드그룹목록
}

// ComCdGrpInfo : 공통코드 그룹 정보
type ComCdGrpInfo struct {
	ComCdGrpId string `json:"common_code_group_id" gorm:"column:com_cd_grp_id"`   // 공통코드그룹id
	ComCdGrpNm string `json:"common_code_group_name" gorm:"column:com_cd_grp_nm"` // 공통코드그룹명
}

// ComCdGrpInfoRet : 공통코드 그룹 정보
type ComCdGrpInfoRet struct {
	ComCdGrpId string      `json:"common_code_group_id" gorm:"column:com_cd_grp_id"`   // 공통코드그룹id
	ComCdGrpNm string      `json:"common_code_group_name" gorm:"column:com_cd_grp_nm"` // 공통코드그룹명
	ComCdList  []ComCdInfo `json:"common_code_list"`                                   // 공통코드목록
}

// ComCdInfo : 공통코드 정보
type ComCdInfo struct {
	ComCd      string `json:"common_code"`       // 공통코드
	ComCdNm    string `json:"common_code_name"`  // 공통코드명
	RefnValue1 string `json:"reference_value_1"` // 참조값1
	RefnValue2 string `json:"reference_value_2"` // 참조값2
	RefnValue3 string `json:"reference_value_3"` // 참조값3
	RefnValue4 string `json:"reference_value_4"` // 참조값4
}

// MngTokenInfo : 토큰 정보
type MngTokenInfo struct {
	TokenType       string        // 토큰타입
	TokenAdmnNo     string        // 관리자번호
	TokenAdmnRegId  string        // 관리자등록ID
	TokenAdmnCntnIp string        // 관리자접속IP
	TokenAuthGrpCd  string        // 권한그룹코드
	TokenTimeStamp  string        // timestamp
	TokenTimeGap    time.Duration // time gap
}

// NewNoInfo : 신규 번호
type NewNoInfo struct {
	NewNo string `json:"new_number" gorm:"column:new_no"` // 신규번호
}

// AdmnMenuInfo : 관리자메뉴정보
type AdmnMenuInfo struct {
	MenuNm  string `json:"menu_name" gorm:"primary_key; column:menu_nm"` // 메뉴명
	LnkYn   string `json:"lnk_fg" gorm:"column:lnk_yn"`                  // 링크여부
	MenuLvl int64  `json:"menu_level" gorm:"column:menu_lvl"`            // 메뉴레벨
	MenuUrl string `json:"menu_url" gorm:"column:menu_url"`              // 메뉴URL
}

// AdmnMenuListInqReq : 관리자메뉴목록조회요청
type AdmnMenuListInqReq struct {
	AdmnNo string `json:"admin_number" binding:"required"` // 관리자번호
}

// AdmnMenuListInqReply : 관리자메뉴목록조회회신
type AdmnMenuListInqReply struct {
	AdmnMenuList []AdmnMenuInfo `json:"admin_menu_list"` // 관리자메뉴목록
}

// ApndFileRegUrlReqInfo : 첨부파일등록URL요청정보
type ApndFileRegUrlReqInfo struct {
	AdmnNo       string `json:"admin_number" binding:"required"`           // 회원번호
	FileUpldCd   string `json:"file_upload_code" binding:"required"`       // 파일업로드코드
	ApndFileDvCd string `json:"appendix_file_div_code" binding:"required"` // 첨부파일구분코드
	ApndFileNm   string `json:"appendix_file_name" binding:"required"`     // 첨부파일명
}

// ApndFileRegUrlReplyInfo : 첨부파일등록URL회신정보
type ApndFileRegUrlReplyInfo struct {
	FileUrl string `json:"file_url"` // 파일URL
}

// SmctrtListInq : 스마트컨트랙트목록조희요청
type SmctrtListInq struct {
	AdmnId     string `json:"admin_number" binding:"required"`        // 관리자ID
	BlkchnDvCd string `json:"blockchain_div_code" binding:"required"` // 블록체인구분코드
}

// SmctrtInfo : 스마트컨트랙트정보
type SmctrtInfo struct {
	SmctrtAddr string `json:"smartcontract_address"` // 스마트컨트랙트주소
	SmctrtNm   string `json:"smartcontract_name"`    // 스마트컨트랙트명
}

// SmctrtListInqReply : 스마트컨트랙트목록조회회신
type SmctrtListInqReply struct {
	SmctrtList []SmctrtInfo `json:"smartcontract_list"` // 스마트컨트랙트목록
}

// 카르텔목록조회 요청
type CartListInq struct {
	AdmnNo string `json:"admin_number" binding:"required"` // 관리자번호
}

type CartNftCtgrList struct {
	NftCtgrNo string `json:"nft_catgy_number"` // NFT카테고리번호
	NftCtgrNm string `json:"nft_catgy_name"`   // NFT카테고리명
}

type CartNftKindList struct {
	NftKindNo string `json:"nft_kind_number"` // NFT종류번호
	NftKindNm string `json:"nft_kind_name"`   // NFT종류명
}

type CartList struct {
	CartNo          string            `json:"cartl_number"`                  // 카르텔번호
	CartNm          string            `json:"cartl_name"`                    // 카르텔명
	CartNftCtgrList []CartNftCtgrList `json:"cartl_nft_catgy_list" gorm:"-"` // 카르텔NFT카테고리목록
	CartNftKindList []CartNftKindList `json:"cartl_nft_kind_list" gorm:"-"`  // 카르텔NFT종류목록
}

// 카르텔목록조회 회신
type CartListInqReply struct {
	CartList []CartList `json:"cartl_list"` // 카르텔목록
}

// 카르텔검색조회 요청
type CartSrchInq struct {
	AdmnNo     string `json:"admin_number" binding:"required"` // 관리자번호
	CartNm     string `json:"cartl_name" binding:"omitempty"`  // 카르텔명
	Nick       string `json:"nickname" binding:"omitempty"`    // 닉네임
	PageNo     int64  `json:"page_number" binding:"required"`  // 페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`   // 페이지당출력레코드수
}

// 카르텔 목록
type CartSrchList struct {
	CartNo string `json:"cartl_number"` // 카르텔번호
	CartNm string `json:"cartl_name"`   // 카르텔명
	Nick   string `json:"nickname"`     // 닉네임
}

// 카르텔검색조회 회신
type CartSrchInqReply struct {
	CartList []CartSrchList       `json:"cartl_list"` // 카르텔목록
	PageInfo *page.SimplyPageInfo `json:"page_info"`  // 페이지정보
}

// 법정화폐결제취소오류 회신
type LegtPmtCanErrReply struct {
	ErrMsg string `json:"error_message"` // 오류메시지
}
