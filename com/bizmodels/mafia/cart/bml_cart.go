package cart

import (
	bmlcommon "bcapi/com/bizmodels/common"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	"database/sql"
	"time"
)

// BsUnBs 보스, 언더보스 상태보기
type BsUnBs struct {
	BsUnBsSt string `gorm:"column:cart_mmb_grd_cd"`
	UnbsSt   string `gorm:"column:undbos_appott_st_cd"`
}

// 회원관리여부
type MmbMgnt struct {
	MmbMgntYn string `gorm:"column:mmb_mgnt_yn"`
}

// CartRegReq : 카르텔등록요청
type CartRegReq struct {
	MmbNo       string `json:"member_number" binding:"required"`       //회원번호
	CartNm      string `json:"cartl_name" binding:"required"`          //카르텔명
	CartDestn   string `json:"cartl_desctn" binding:"required"`        //카르텔설명
	NtryApvYn   string `json:"entry_approval_fg" binding:"required"`   //가입승인여부
	CncrnSphrCd string `json:"concern_sphere_code" binding:"required"` //관심분야코드
	CartImgUrl  string `json:"cartl_img_url" binding:"required"`       //카르텔이미지URL
}

// CartRegReply : 카르텔등록회신
type CartRegReply struct {
	CartNo string `json:"cartl_number"` //카르텔번호
}

// NewCartNoInfo : 신규 CART NO
type NewCartNoInfo struct {
	NewCartNo string `json:"max_cartl_number" gorm:"column:cart_no"` //카르텔번호
}

// CartlMainUnifySearchReq "CART-01-001	카르텔 메인 통합 검색"
type CartlMainUnifySearchReq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
	Srchw string `json:"srchtext" binding:"required"`      //검색어
}
type CartlMainUnifySearchReply struct {
	UsrSrchRslt  []UsrSrchRsltForCartlMainUnifySearch  `json:"user_search_result"`  //사용자검색결과
	CartSrchRslt []CartSrchRsltForCartlMainUnifySearch `json:"cartl_search_result"` //카르텔검색결과
}

//UsrSrchRslt 사용자검색결과
type UsrSrchRsltForCartlMainUnifySearch struct {
	MmbNo            string `json:"member_number"`           //회원번호
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url"` //프로필NFT카드이미지URL
	Nick             string `json:"nickname"`                //닉네임
}

//CartSrchRslt 카르텔검색결과
type CartSrchRsltForCartlMainUnifySearch struct {
	CartNo       string `json:"cartl_number"`           //카르텔번호
	CartNm       string `json:"cartl_name"`             //카르텔명
	CartImgUrl   string `json:"cartl_img_url"`          //카르텔이미지URL
	AllAtclCnt   int64  `json:"all_articles_count"`     //전체글수
	NpotCnt      int64  `json:"nwpost_count"`           //새글수
	CartNtryStCd string `json:"cartl_entry_state_code"` //카르텔가입상태코드
}

// AllMemberListSearchReq "CART-01-002	전체 회원 목록 검색"
type AllMemberListSearchReq struct {
	MmbNo      string `json:"member_number" binding:"required"` //회원번호
	Srchw      string `json:"srchtext" binding:"omitempty"`     //검색어
	PageNo     int64  `json:"page_number" binding:"required"`   //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`    //페이지당출력레코드수
}
type AllMemberListSearchReply struct {
	MmbList  []MmbForAllMemberListSearch    `json:"member_list"` //회원목록
	PageInfo PageInfoForAllMemberListSearch `json:"page_info"`   //페이지정보
}

// MmbForAllMemberListSearch 회원목록
type MmbForAllMemberListSearch struct {
	MmbNo            string `json:"member_number"`           //회원번호
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url"` //프로필NFT카드이미지URL
	Nick             string `json:"nickname"`                //닉네임
}

// PageInfoForAllMemberListSearch 페이지정보
type PageInfoForAllMemberListSearch struct {
	TotRecCnt  int64 `json:"tot_record_count"` //총레코드수
	TotPageCnt int64 `json:"tot_page_count"`   //총페이지수
	Page       int64 `json:"page"`             //페이지
	BefPage    int64 `json:"before_page"`      //전페이지
	NextPage   int64 `json:"next_page"`        //다음페이지
}

// AllCartlListInquiryReq "CART-01-003	전체 카르텔 목록 조회"
type AllCartlListInquiryReq struct {
	MmbNo      string `json:"member_number" binding:"required"` //회원번호
	Srchw      string `json:"srchtext" binding:"required"`      //검색어
	PageNo     int64  `json:"page_number" binding:"required"`   //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`    //페이지당출력레코드수
}
type AllCartlListInquiryReply struct {
	CartList []CartForAllCartlListInquiry   `json:"cartl_list"` //카르텔목록
	PageInfo PageInfoForAllCartlListInquiry `json:"page_info"`  //페이지정보
}

// CartForAllCartlListInquiry 카르텔목록
type CartForAllCartlListInquiry struct {
	CartNo       string `json:"cartl_number"`           //카르텔번호
	CartNm       string `json:"cartl_name"`             //카르텔명
	CartImgUrl   string `json:"cartl_img_url"`          //카르텔이미지URL
	AllAtclCnt   int64  `json:"all_articles_count"`     //전체글수
	NpotCnt      int64  `json:"nwpost_count"`           //새글수
	CartNtryStCd string `json:"cartl_entry_state_code"` //카르텔가입상태코드
}

// PageInfoForAllCartlListInquiry 페이지정보
type PageInfoForAllCartlListInquiry struct {
	TotRecCnt  int64 `json:"tot_record_count"` //총레코드수
	TotPageCnt int64 `json:"tot_page_count"`   //총페이지수
	Page       int64 `json:"page"`             //페이지
	BefPage    int64 `json:"before_page"`      //전페이지
	NextPage   int64 `json:"next_page"`        //다음페이지
}

// CartlUnifySearchReq "CART-02-001	카르텔 통합 검색"
type CartlUnifySearchReq struct {
	MmbNo  string `json:"member_number" binding:"required"` //회원번호
	CartNo string `json:"cartl_number" binding:"required"`  //카르텔번호
	Srchw  string `json:"srchtext" binding:"required"`      //검색어
}
type CartlUnifySearchReply struct {
	UsrSrchRslt      []UsrSrchRsltForCartlUnifySearch      `json:"user_search_result"`       //사용자검색결과
	CartPostSrchRslt []CartPostSrchRsltForCartlUnifySearch `json:"cartl_post_search_result"` //카르텔게시물검색결과
}

// UsrSrchRsltForCartlUnifySearch 사용자검색결과
type UsrSrchRsltForCartlUnifySearch struct {
	MmbNo            string `json:"member_number"`           //회원번호
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url"` //프로필NFT카드이미지URL
	Nick             string `json:"nickname"`                //닉네임
}

//CartPostSrchRsltForCartlUnifySearch 카르텔게시물검색결과
type CartPostSrchRsltForCartlUnifySearch struct {
	ProfNftCrdImgUrl string                        `json:"profle_nft_card_img_url"` //프로필NFT카드이미지URL
	Nick             string                        `json:"nickname"`                //닉네임
	BltnNo           string                        `json:"bulletin_number"`         //게시번호
	Ctt              string                        `json:"contents"`                //내용
	SymptyCnt        int64                         `json:"sympaty_count"`           //공감수
	ComentCnt        int64                         `json:"comment_count"`           //댓글수
	Regdt            string                        `json:"registdate"`              //등록일
	PostFileList     []PostFileForCartlUnifySearch `json:"post_file_list"`          //게시물파일목록
}

// PostFileForCartlUnifySearch 게시물파일목록
type PostFileForCartlUnifySearch struct {
	ApndFileDvCd string `json:"appendix_file_div_code"` //첨부파일구분코드
	FileUrl      string `json:"file_url"`               //파일URL
}

// CartPostNFileForCartlUnifySearch 카르텔 게시물과 첨부파일
type CartPostNFileForCartlUnifySearch struct {
	CartPostRegId    string //게시물 등록아이디
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url"` //프로필NFT카드이미지URL
	Nick             string `json:"nickname"`                //닉네임
	BltnNo           string `json:"bulletin_number"`         //게시번호
	Ctt              string `json:"contents"`                //내용
	//SymptyCnt        int64  `json:"sympaty_count"`           //공감수
	ComentCnt    int64  `json:"comment_count"`          //댓글수
	Regdt        string `json:"registdate"`             //등록일
	ApndFileDvCd string `json:"appendix_file_div_code"` //첨부파일구분코드
	FileUrl      string `json:"file_url"`               //파일URL
	BlockDate    string // 회원 차단일
	FileTotal    int    // 파일의 총 개수
	FileSeq      int    // 파일 순번
}

// CartlMemberSearchReq "CART-02-002	카르텔 회원 검색"
type CartlMemberSearchReq struct {
	MmbNo      string `json:"member_number" binding:"required"` //회원번호
	CartNo     string `json:"cartl_number" binding:"required"`  //카르텔번호
	Srchw      string `json:"srchtext" binding:"omitempty"`     //검색어
	PageNo     int64  `json:"page_number" binding:"required"`   //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`    //페이지당출력레코드수
}
type CartlMemberSearchReply struct {
	MmbList  []MmbForCartlMemberSearch    `json:"member_list"` //회원목록
	PageInfo PageInfoForCartlMemberSearch `json:"page_info"`   //페이지정보
}

// MmbForCartlMemberSearch 회원목록
type MmbForCartlMemberSearch struct {
	MmbNo            string `json:"member_number"`           //회원번호
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url"` //프로필NFT카드이미지URL
	Nick             string `json:"nickname"`                //닉네임
	CartMmbGrdNm     string `json:"cartl_member_grade_name"` //카르텔회원등급명
}

// PageInfoForCartlMemberSearch 페이지정보
type PageInfoForCartlMemberSearch struct {
	TotRecCnt  int64 `json:"tot_record_count"` //총레코드수
	TotPageCnt int64 `json:"tot_page_count"`   //총페이지수
	Page       int64 `json:"page"`             //페이지
	BefPage    int64 `json:"before_page"`      //전페이지
	NextPage   int64 `json:"next_page"`        //다음페이지
}

// CartlPostSearchReq "CART-02-003	카르텔 게시물 검색"
type CartlPostSearchReq struct {
	MmbNo      string `json:"member_number" binding:"required"` //회원번호
	CartNo     string `json:"cartl_number" binding:"required"`  //카르텔번호
	Srchw      string `json:"srchtext" binding:"omitempty"`     //검색어
	PageNo     int64  `json:"page_number" binding:"required"`   //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`    //페이지당출력레코드수
}
type CartlPostSearchReply struct {
	PostList []PostForCartlPostSearch   `json:"post_list"` //게시물목록
	PageInfo PageInfoForCartlPostSearch `json:"page_info"` //페이지정보
}

// PostForCartlPostSearch 게시물목록
type PostForCartlPostSearch struct {
	BltnNo           string                       `json:"bulletin_number"`         //게시번호
	MmbNo            string                       `json:"member_number"`           //회원번호
	ProfNftCrdImgUrl string                       `json:"profle_nft_card_img_url"` //프로필NFT카드이미지URL
	Nick             string                       `json:"nickname"`                //닉네임
	Ctt              string                       `json:"contents"`                //내용
	SymptyCnt        int64                        `json:"sympaty_count"`           //공감수
	ComentCnt        int64                        `json:"comment_count"`           //댓글수
	Regdt            string                       `json:"registdate"`              //등록일
	PostFileList     []PostFileForCartlPostSearch `json:"post_file_list"`          //게시물파일목록
}

// PostFileForCartlPostSearch 게시물파일목록
type PostFileForCartlPostSearch struct {
	ApndFileDvCd string `json:"appendix_file_div_code"` //첨부파일구분코드
	FileUrl      string `json:"file_url"`               //파일URL
}

// PostNFileForCartlPostSearch 게시물과 파일
type PostNFileForCartlPostSearch struct {
	CartPostRegId    string
	BltnNo           string `json:"bulletin_number"`         //게시번호
	MmbNo            string `json:"member_number"`           //회원번호
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url"` //프로필NFT카드이미지URL
	Nick             string `json:"nickname"`                //닉네임
	Ctt              string `json:"contents"`                //내용
	//SymptyCnt        int64  `json:"sympaty_count"`           //공감수
	ComentCnt    int64  `json:"comment_count"`          //댓글수
	Regdt        string `json:"registdate"`             //등록일
	ApndFileDvCd string `json:"appendix_file_div_code"` //첨부파일구분코드
	FileUrl      string `json:"file_url"`               //파일URL
	FileTotal    int    // 파일의 총 개수
	FileSeq      int    // 파일 순번
}

// PageInfoForCartlPostSearch 페이지정보
type PageInfoForCartlPostSearch struct {
	TotRecCnt  int64 `json:"tot_record_count"` //총레코드수
	TotPageCnt int64 `json:"tot_page_count"`   //총페이지수
	Page       int64 `json:"page"`             //페이지
	BefPage    int64 `json:"before_page"`      //전페이지
	NextPage   int64 `json:"next_page"`        //다음페이지
}

// CartlMainInfoInquiryReq "CART-03-001	카르텔 메인 정보 조회"
type CartlMainInfoInquiryReq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}
type CartlMainInfoInquiryReply struct {
	RcmdCartList []RcmdCartForCartlMainInfoInquiry `json:"recom_cartl_list"`  //추천카르텔목록
	MmbCartList  []MmbCartForCartlMainInfoInquiry  `json:"member_cartl_list"` //회원카르텔목록
}

// RcmdCartForCartlMainInfoInquiry 추천카르텔목록
type RcmdCartForCartlMainInfoInquiry struct {
	CartNo     string `json:"cartl_number"`  //카르텔번호
	CartImgUrl string `json:"cartl_img_url"` //카르텔이미지URL
	CartNm     string `json:"cartl_name"`    //카르텔명
}

// MmbCartForCartlMainInfoInquiry 회원카르텔목록
type MmbCartForCartlMainInfoInquiry struct {
	CartNo       string `json:"cartl_number"`           //카르텔번호
	CartImgUrl   string `json:"cartl_img_url"`          //카르텔이미지URL
	CartNm       string `json:"cartl_name"`             //카르텔명
	CartNtryStCd string `json:"cartl_entry_state_code"` //카르텔가입상태코드
	CartNtryStNm string `json:"cartl_entry_state_name"` //카르텔가입상태명
}

// RecomCartlListInquiryReq "CART-03-002	추천 카르텔 목록 조회"
type RecomCartlListInquiryReq struct {
	MmbNo      string `json:"member_number" binding:"required"` //회원번호
	PageNo     int64  `json:"page_number" binding:"required"`   //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`    //페이지당출력레코드수
}
type RecomCartlListInquiryReply struct {
	RcmdCartList []RcmdCartForRecomCartlListInquiry `json:"recom_cartl_list"` //추천카르텔목록
	PageInfo     PageInfoForRecomCartlListInquiry   `json:"page_info"`        //페이지정보
}

// RcmdCartForRecomCartlListInquiry 추천카르텔목록
type RcmdCartForRecomCartlListInquiry struct {
	CartNo     string `json:"cartl_number"`       //카르텔번호
	CartImgUrl string `json:"cartl_img_url"`      //카르텔이미지URL
	CartNm     string `json:"cartl_name"`         //카르텔명
	AllAtclCnt int64  `json:"all_articles_count"` //전체글수
	NpotCnt    int64  `json:"nwpost_count"`       //새글수
	NtryApvYn  string `json:"entry_approval_fg"`  //가입승인여부
}

// PageInfoForRecomCartlListInquiry 페이지정보
type PageInfoForRecomCartlListInquiry struct {
	TotRecCnt  int64 `json:"tot_record_count"` //총레코드수
	TotPageCnt int64 `json:"tot_page_count"`   //총페이지수
	Page       int64 `json:"page"`             //페이지
	BefPage    int64 `json:"before_page"`      //전페이지
	NextPage   int64 `json:"next_page"`        //다음페이지
}

// CartlEntryRequestReq "CART-03-003	카르텔 가입 요청"
type CartlEntryRequestReq struct {
	MmbNo  string `json:"member_number" binding:"required"` //회원번호
	CartNo string `json:"cartl_number" binding:"required"`  //카르텔번호
}
type CartlEntryRequestReply struct {
	NtryApvYn string `json:"entry_approval_fg"` //가입승인여부
}

// CartlInfoInquiryReq "CART-04-001	카르텔 정보 조회"
type CartlInfoInquiryReq struct {
	MmbNo  string `json:"member_number" binding:"required"` //회원번호
	CartNo string `json:"cartl_number" binding:"required"`  //카르텔번호
}
type CartlInfoInquiryReply struct {
	CartInfoForCartlInfoInquiry
	NotiMttrList []NotiMttrForCartlInfoInquiry `json:"notice_mttrs_list"` //공지사항목록
	PostList     []PostForCartlInfoInquiry     `json:"post_list"`         //게시물목록
}

// CartInfoForCartlInfoInquiry 카르텔 정보
type CartInfoForCartlInfoInquiry struct {
	CartNm          string `json:"cartl_name"`                //카르텔명
	CartNtryStNm    string `json:"cartl_entry_state_name"`    //카르텔가입상태명
	CartLvlNm       string `json:"cartl_level_name"`          //카르텔레벨명
	CurMmbCnt       string `json:"current_member_count"`      //현재회원수
	CartCncrnSphrCd string `json:"cartl_concern_sphere_code"` //카르텔관심분야코드
}

// NotiMttrForCartlInfoInquiry 공지사항목록
type NotiMttrForCartlInfoInquiry struct {
	MmbImgUrl     string `json:"member_img_url"`          //회원이미지URL
	BltnNo        string `json:"bulletin_number"`         //게시번호
	PostTitle     string `json:"post_title"`              //게시물제목
	NewPostYn     string `json:"new_post_fg"`             //신규게시물여부
	NotiMttrRegdt string `json:"notice_mttrs_registdate"` //공지사항등록일
}

// PostForCartlInfoInquiry 게시물목록
type PostForCartlInfoInquiry struct {
	BltnNo       string                        `json:"bulletin_number"` //게시번호
	Ctt          string                        `json:"contents"`        //내용
	SymptyCnt    int64                         `json:"sympaty_count"`   //공감수
	ComentCnt    int64                         `json:"comment_count"`   //댓글수
	Regdt        string                        `json:"registdate"`      //등록일
	PostFileList []PostFileForCartlInfoInquiry `json:"post_file_list"`  //게시물파일목록
}

// PostFileForCartlInfoInquiry 게시물파일목록
type PostFileForCartlInfoInquiry struct {
	ApndFileDvCd string `json:"appendix_file_div_code"` //첨부파일구분코드
	FileUrl      string `json:"file_url"`               //파일URL
}

// PostNFilesForCartlInfoInquiry 게시물과 첨부파일 목록
type PostNFilesForCartlInfoInquiry struct {
	BltnNo       string `json:"bulletin_number"`        //게시번호
	Ctt          string `json:"contents"`               //내용
	Regdt        string `json:"registdate"`             //등록일
	ApndFileDvCd string `json:"appendix_file_div_code"` //첨부파일구분코드
	FileUrl      string `json:"file_url"`               //파일URL
	FileTotal    int    // 파일의 총 개수
	FileSeq      int    // 파일 순번
}

// PostListInquiryReq "CART-04-002	게시물 목록 조회"
type PostListInquiryReq struct {
	MmbNo      string `json:"member_number" binding:"required"` //회원번호
	CartNo     string `json:"cartl_number" binding:"required"`  //카르텔번호
	PageNo     int64  `json:"page_number" binding:"required"`   //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`    //페이지당출력레코드수
}
type PostListInquiryReply struct {
	PostList []PostForPostListInquiry   `json:"post_list"` //게시물목록
	PageInfo PageInfoForPostListInquiry `json:"page_info"` //페이지정보
}

// PostForPostListInquiry 게시물목록
type PostForPostListInquiry struct {
	BltnNo       string                       `json:"bulletin_number"` //게시번호
	Ctt          string                       `json:"contents"`        //내용
	SymptyCnt    int64                        `json:"sympaty_count"`   //공감수
	ComentCnt    int64                        `json:"comment_count"`   //댓글수
	Regdt        string                       `json:"registdate"`      //등록일
	PostFileList []PostFileForPostListInquiry `json:"post_file_list"`
}

// PostInfoForPostListInquiry 게시물 목록
type PostInfoForPostListInquiry struct {
	PostRegId string
	BltnNo    string `json:"bulletin_number"` //게시번호
	Ctt       string `json:"contents"`        //내용
	Regdt     string `json:"registdate"`      //등록일
}

// PostFileForPostListInquiry 게시물파일목록
type PostFileForPostListInquiry struct {
	ApndFileDvCd string `json:"appendix_file_div_code"` //첨부파일구분코드
	FileUrl      string `json:"file_url"`               //파일URL
}

// PageInfoForPostListInquiry 페이지정보
type PageInfoForPostListInquiry struct {
	TotRecCnt  int64 `json:"tot_record_count"` //총레코드수
	TotPageCnt int64 `json:"tot_page_count"`   //총페이지수
	Page       int64 `json:"page"`             //페이지
	BefPage    int64 `json:"before_page"`      //전페이지
	NextPage   int64 `json:"next_page"`        //다음페이지
}

// CartlMenuInquiryReq "CART-04-003	카르텔 메뉴 조회"
type CartlMenuInquiryReq struct {
	MmbNo  string `json:"member_number" binding:"required"` //회원번호
	CartNo string `json:"cartl_number" binding:"required"`  //카르텔번호
}
type CartlMenuInquiryReply struct {
	ProfNftCrdImgUrl string                   `json:"profle_nft_card_img_url"` //프로필NFT카드이미지URL
	Nick             string                   `json:"nickname"`                //닉네임
	CartMmbGrdNm     string                   `json:"cartl_member_grade_name"` //카르텔회원등급명
	BrdList          []BrdForCartlMenuInquiry `json:"board_list"`              //게시판목록
}

// ProfileForCartlMenuInquiry 프로필 정보
type ProfileForCartlMenuInquiry struct {
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url"` //프로필NFT카드이미지URL
	Nick             string `json:"nickname"`                //닉네임
	CartMmbGrdNm     string `json:"cartl_member_grade_name"` //카르텔회원등급명
}

// BrdForCartlMenuInquiry 게시판목록
type BrdForCartlMenuInquiry struct {
	BrdNo     string `json:"board_number"`      //게시판번호
	BrdNm     string `json:"board_name"`        //게시판명
	BrdBkmkYn string `json:"board_bookmark_fg"` //게시판즐겨찾기여부
}

// ProfileNBrdForCartlMenuInquiry 프로필 및 카르텔 게시판 목록
type ProfileNBrdForCartlMenuInquiry struct {
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url"` //프로필NFT카드이미지URL
	Nick             string `json:"nickname"`                //닉네임
	CartMmbGrdNm     string `json:"cartl_member_grade_name"` //카르텔회원등급명
	BrdNo            string `json:"board_number"`            //게시판번호
	BrdNm            string `json:"board_name"`              //게시판명
	BrdBkmkYn        string `json:"board_bookmark_fg"`       //게시판즐겨찾기여부
}

// CartlMenuBookmarkRegReleaseRequestReq "CART-04-004	카르텔 메뉴 즐겨찾기 등록/해제 요청"
type CartlMenuBookmarkRegReleaseRequestReq struct {
	MmbNo     string `json:"member_number" binding:"required"`     //회원번호
	CartNo    string `json:"cartl_number" binding:"required"`      //카르텔번호
	BrdNo     string `json:"board_number" binding:"required"`      //게시판번호
	BrdBkmkYn string `json:"board_bookmark_fg" binding:"required"` //게시판즐겨찾기여부
}
type CartlMenuBookmarkRegReleaseRequestReply struct {
	// 응답 데이터가 없음
}

// CartlInvitationMemberListInquiryReq "CART-05-001	 카르텔 초대 회원 목록 조회"
type CartlInvitationMemberListInquiryReq struct {
	MmbNo      string `json:"member_number" binding:"required"` //회원번호
	CartNo     string `json:"cartl_number" binding:"required"`  //카르텔번호
	PageNo     int64  `json:"page_number" binding:"required"`   //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`    //페이지당출력레코드수
}
type CartlInvitationMemberListInquiryReply struct {
	MmbList  []MmbForCartlInvitationMemberListInquiry    `json:"member_list"` //회원목록
	PageInfo PageInfoForCartlInvitationMemberListInquiry `json:"page_info"`   //페이지정보
}

// MmbForCartlInvitationMemberListInquiry 회원목록
type MmbForCartlInvitationMemberListInquiry struct {
	MmbNo            string `json:"member_number"`           //회원번호
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url"` //프로필NFT카드이미지URL
	Nick             string `json:"nickname"`                //닉네임
	IvtnPosbYn       string `json:"invitation_possible_fg"`  //초대가능여부
}

// PageInfoForCartlInvitationMemberListInquiry 페이지정보
type PageInfoForCartlInvitationMemberListInquiry struct {
	TotRecCnt  int64 `json:"tot_record_count"` //총레코드수
	TotPageCnt int64 `json:"tot_page_count"`   //총페이지수
	Page       int64 `json:"page"`             //페이지
	BefPage    int64 `json:"before_page"`      //전페이지
	NextPage   int64 `json:"next_page"`        //다음페이지
}

// CartlInvitationRequestReq "CART-05-002	 카르텔 초대 요청"
type CartlInvitationRequestReq struct {
	MmbNo     string `json:"member_number" binding:"required"`            //회원번호
	CartNo    string `json:"cartl_number" binding:"required"`             //카르텔번호
	IvtnMmbNo string `json:"invitation_member_number" binding:"required"` //초대회원번호
}
type CartlInvitationRequestReply struct {
	// nothing
}

// CartlBoardListInquiryReq "CART-10-001	게시판 목록 조회"
type CartlBoardListInquiryReq struct {
	MmbNo      string `json:"member_number" binding:"required"` //회원번호
	CartNo     string `json:"cartl_number" binding:"required"`  //카르텔번호
	PageNo     int64  `json:"page_number" binding:"required"`   //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`    //페이지당출력레코드수
}
type CartlBoardListInquiryReply struct {
	BrdList  []CartBrdForCartlBoardListInquiry `json:"board_list"` //게시판목록
	PageInfo PageInfoForCartlBoardListInquiry  `json:"page_info"`  //페이지정보
}

// CartBrdForCartlBoardListInquiry 게시판목록
type CartBrdForCartlBoardListInquiry struct {
	BrdNo    string `json:"board_number"`    //게시판번호
	BrdTypCd string `json:"board_type_code"` //게시판유형코드
	BrdTypNm string `json:"board_type_name"` //게시판유형명
	BrdNm    string `json:"board_name"`      //게시판명
}

// PageInfoForCartlBoardListInquiry 페이지정보
type PageInfoForCartlBoardListInquiry struct {
	TotRecCnt  int64 `json:"tot_record_count"` //총레코드수
	TotPageCnt int64 `json:"tot_page_count"`   //총페이지수
	Page       int64 `json:"page"`             //페이지
	BefPage    int64 `json:"before_page"`      //전페이지
	NextPage   int64 `json:"next_page"`        //다음페이지
}

// CartlBoardRegRequestReq "CART-10-002	게시판 등록 요청"
type CartlBoardRegRequestReq struct {
	MmbNo     string                           `json:"member_number" binding:"required"`    //회원번호
	CartNo    string                           `json:"cartl_number" binding:"required"`     //카르텔번호
	BrdNm     string                           `json:"board_name" binding:"required"`       //게시판명
	BrdRlseYn string                           `json:"board_release_fg" binding:"required"` //게시판공개여부
	AllWritYn string                           `json:"all_write_fg" binding:"required"`     //전체쓰기여부
	AllRdYn   string                           `json:"all_read_fg" binding:"required"`      //전체읽기여부
	BrdAuth   []BrdAuthForCartlBoardRegRequest `json:"board_authority" binding:"omitempty"` //게시판권한
}
type CartlBoardRegRequestReply struct {
	// nothing
}

// BrdAuthForCartlBoardRegRequest 게시판권한
type BrdAuthForCartlBoardRegRequest struct {
	CartMmbGrdCd string `json:"cartl_member_grade_code" binding:"required"` //카르텔회원등급코드
	RegYn        string `json:"reg_fg"`                                     //등록여부
	InqYn        string `json:"inquiry_fg"`                                 //조회여부
	ChgYn        string `json:"change_fg"`                                  //수정여부
	DelYn        string `json:"delete_fg"`                                  //삭제여부
	MvgYn        string `json:"moving_fg"`                                  //이동여부
	AdmnAuthYn   string `json:"admin_authority_fg" binding:"required"`      //관리자권한여부
}

func (brdAuthForCartlBoardRegRequest BrdAuthForCartlBoardRegRequest) InitBrdAuthForCartlBoardRegRequest() {
	brdAuthForCartlBoardRegRequest.CartMmbGrdCd = ""
	brdAuthForCartlBoardRegRequest.RegYn = ""
	brdAuthForCartlBoardRegRequest.InqYn = ""
	brdAuthForCartlBoardRegRequest.ChgYn = ""
	brdAuthForCartlBoardRegRequest.DelYn = ""
	brdAuthForCartlBoardRegRequest.MvgYn = ""
	brdAuthForCartlBoardRegRequest.AdmnAuthYn = ""
}

// CartlBoardChangeRequestReq "CART-10-003	게시판 수정 요청"
type CartlBoardChangeRequestReq struct {
	MmbNo     string                              `json:"member_number" binding:"required"`    //회원번호
	CartNo    string                              `json:"cartl_number" binding:"required"`     //카르텔번호
	BrdNo     string                              `json:"board_number" binding:"required"`     //게시판번호
	BrdNm     string                              `json:"board_name" binding:"required"`       //게시판명
	BrdRlseYn string                              `json:"board_release_fg" binding:"required"` //게시판공개여부
	AllWritYn string                              `json:"all_write_fg" binding:"required"`     //전체쓰기여부
	AllRdYn   string                              `json:"all_read_fg" binding:"required"`      //전체읽기여부
	BrdAuth   []BrdAuthForCartlBoardChangeRequest `json:"board_authority" binding:"omitempty"` //게시판권한
}
type CartlBoardChangeRequestReply struct {
	// nothing
}

// BrdAuthForCartlBoardChangeRequest 게시판권한
type BrdAuthForCartlBoardChangeRequest struct {
	CartMmbGrdCd string `json:"cartl_member_grade_code" binding:"required"` //카르텔회원등급코드
	RegYn        string `json:"reg_fg"`                                     //등록여부
	InqYn        string `json:"inquiry_fg"`                                 //조회여부
	ChgYn        string `json:"change_fg"`                                  //수정여부
	DelYn        string `json:"delete_fg"`                                  //삭제여부
	MvgYn        string `json:"moving_fg"`                                  //이동여부
	AdmnAuthYn   string `json:"admin_authority_fg" binding:"required"`      //관리자권한여부
}

// CartlBoardDeleteRequestReq "CART-10-004	게시판 삭제 요청"
type CartlBoardDeleteRequestReq struct {
	MmbNo  string `json:"member_number" binding:"required"` //회원번호
	CartNo string `json:"cartl_number" binding:"required"`  //카르텔번호
	BrdNo  string `json:"board_number" binding:"required"`  //게시판번호
}
type CartlBoardDeleteRequestReply struct {
	// nothing
}

// CartlBoardauthoritypolicyinquiryReq "CART-10-005	게시판 권한 정책 조회"
type CartlBoardauthoritypolicyinquiryReq struct {
	MmbNo  string `json:"member_number" binding:"required"` //회원번호
	CartNo string `json:"cartl_number" binding:"required"`  //카르텔번호
	BrdNo  string `json:"board_number" binding:"required"`  //게시판번호
}
type CartlBoardauthoritypolicyinquiryReply struct {
	BrdAuth []BrdAuthForCartlBoardauthoritypolicyinquiry `json:"board_authority"` //게시판권한
}

type BrdAuthForCartlBoardauthoritypolicyinquiry struct {
	CartMmbGrdCd string `json:"cartl_member_grade_code" binding:"required"` //카르텔회원등급코드
	RegYn        string `json:"reg_fg"`                                     //등록여부
	InqYn        string `json:"inquiry_fg"`                                 //조회여부
	ChgYn        string `json:"change_fg"`                                  //수정여부
	DelYn        string `json:"delete_fg"`                                  //삭제여부
	MvgYn        string `json:"moving_fg"`                                  //이동여부
	AdmnAuthYn   string `json:"admin_authority_fg" binding:"required"`      //관리자권한여부
}

// CommentListInquiryReq "CART-15-001	댓글 목록 조회"
type CommentListInquiryReq struct {
	MmbNo      string `json:"member_number" binding:"required"`   //회원번호
	CartNo     string `json:"cartl_number" binding:"required"`    //카르텔번호
	BrdNo      string `json:"board_number" binding:"required"`    //게시판번호
	BltnNo     string `json:"bulletin_number" binding:"required"` //게시번호
	PageNo     int64  `json:"page_number" binding:"required"`     //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`      //페이지당출력레코드수
}
type CommentListInquiryReply struct {
	ComentList []ComentForCommentListInquiry `json:"comment_list"` //댓글목록
	PageInfo   PageInfoForCommentListInquiry `json:"page_info"`    //페이지정보
}

// ComentForCommentListInquiry 댓글목록
type ComentForCommentListInquiry struct {
	ComentNo                  string `json:"comment_number"`                         //댓글번호
	ComentMmbNo               string `json:"comment_member_number"`                  //댓글회원번호
	ComentMmbProfNftCrdImgUrl string `json:"comment_member_profle_nft_card_img_url"` //댓글회원프로필NFT카드이미지URL
	ComentLvl                 int64  `json:"comment_level"`                          //댓글레벨
	Coment                    string `json:"comment"`                                //댓글
	Regdt                     string `json:"registdate"`                             //등록일
}

// PageInfoForCommentListInquiry 페이지정보
type PageInfoForCommentListInquiry struct {
	TotRecCnt  int64 `json:"tot_record_count"` //총레코드수
	TotPageCnt int64 `json:"tot_page_count"`   //총페이지수
	Page       int64 `json:"page"`             //페이지
	BefPage    int64 `json:"before_page"`      //전페이지
	NextPage   int64 `json:"next_page"`        //다음페이지
}

// CommentRegRequestReq "CART-15-002	댓글 등록 요청"
type CommentRegRequestReq struct {
	MmbNo        string `json:"member_number" binding:"required"`   //회원번호
	CartNo       string `json:"cartl_number" binding:"required"`    //카르텔번호
	BrdNo        string `json:"board_number" binding:"required"`    //게시판번호
	BltnNo       string `json:"bulletin_number" binding:"required"` //게시번호
	UprComentNo  string `json:"upper_comment_number"`               //가
	Coment       string `json:"comment" binding:"required"`         //댓글
	ComentImgUrl string `json:"comment_img_url" binding:"required"` //댓글이미지URL
}
type CommentRegRequestReply struct {
	ComentNo string `json:"comment_number"` //댓글번호
}

// CommentChangeRequestReq "CART-15-003	댓글 수정 요청"
type CommentChangeRequestReq struct {
	MmbNo        string `json:"member_number" binding:"required"`   //회원번호
	CartNo       string `json:"cartl_number" binding:"required"`    //카르텔번호
	BrdNo        string `json:"board_number" binding:"required"`    //게시판번호
	BltnNo       string `json:"bulletin_number" binding:"required"` //게시번호
	ComentNo     string `json:"comment_number" binding:"required"`  //댓글번호
	Coment       string `json:"comment" binding:"required"`         //댓글
	ComentImgUrl string `json:"comment_img_url" binding:"required"` //댓글이미지URL
}
type CommentChangeRequestReply struct {
	// nothing
}

// CommentDeleteRequestReq "CART-15-004	댓글 삭제 요청"
type CommentDeleteRequestReq struct {
	MmbNo    string `json:"member_number" binding:"required"`   //회원번호
	CartNo   string `json:"cartl_number" binding:"required"`    //카르텔번호
	BrdNo    string `json:"board_number" binding:"required"`    //게시판번호
	BltnNo   string `json:"bulletin_number" binding:"required"` //게시번호
	ComentNo string `json:"comment_number" binding:"required"`  //댓글번호
}
type CommentDeleteRequestReply struct {
	// nothing
}

type CommentInfoForCommentDeleteRequestReq struct {
	dbmlmafiacart.PostComent
	ReqrCartMmbGrdCd string `json:"cartl_member_grade_code" gorm:"column:cart_mmb_grd_cd"` //삭제 요청자의 카르텔회원등급코드 - 보스, 언더보스 확인용
}

// CommentDeclarationRequestReq "CART-15-005	댓글 신고 요청"
type CommentDeclarationRequestReq struct {
	MmbNo          string `json:"member_number" binding:"required"`                   //회원번호
	CartNo         string `json:"cartl_number" binding:"required"`                    //카르텔번호
	BrdNo          string `json:"board_number" binding:"required"`                    //게시판번호
	BltnNo         string `json:"bulletin_number" binding:"required"`                 //게시번호
	ComentNo       string `json:"comment_number" binding:"required"`                  //댓글번호
	ComentDclRsnCd string `json:"comment_declaration_reason_code" binding:"required"` //댓글신고사유코드
}
type CommentDeclarationRequestReply struct {
	// nothing
}

// SympatyRegChangeRequestReq "CART-16-001	공감 등록/수정 요청"
type SympatyRegChangeRequestReq struct {
	MmbNo        string `json:"member_number" binding:"required"`     //회원번호
	CartNo       string `json:"cartl_number" binding:"required"`      //카르텔번호
	BrdNo        string `json:"board_number" binding:"required"`      //게시판번호
	BltnNo       string `json:"bulletin_number" binding:"required"`   //게시번호
	SymptyIconCd string `json:"sympaty_icon_code" binding:"required"` //공감아이콘코드
}
type SympatyRegChangeRequestReply struct {
	// nothing
}

// SympatyListInquiryReq "CART-16-002	공감 목록 조회"
type SympatyListInquiryReq struct {
	MmbNo  string `json:"member_number" binding:"required"`   //회원번호
	CartNo string `json:"cartl_number" binding:"required"`    //카르텔번호
	BrdNo  string `json:"board_number" binding:"required"`    //게시판번호
	BltnNo string `json:"bulletin_number" binding:"required"` //게시번호
}
type SympatyListInquiryReply struct {
	SymptyList []SymptyForSympatyListInquiry `json:"sympaty_list"` //공감목록
}

// SymptyForSympatyListInquiry 공감목록
type SymptyForSympatyListInquiry struct {
	MmbNo               string `json:"member_number"`                  //회원번호
	MmbProfNftCrdImgUrl string `json:"member_profle_nft_card_img_url"` //회원프로필NFT카드이미지URL
	Nick                string `json:"nickname"`                       //닉네임
	SymptyIconCd        string `json:"sympaty_icon_code"`              //공감아이콘코드
}

// RegExclusiveUseBoardListInquiryReq "CART-17-001	등록용 게시판 목록 조회"
type RegExclusiveUseBoardListInquiryReq struct {
	MmbNo  string `json:"member_number" binding:"required"` //회원번호
	CartNo string `json:"cartl_number" binding:"required"`  //카르텔번호
}
type RegExclusiveUseBoardListInquiryReply struct {
	BrdList []BrdForRegExclusiveUseBoardListInquiry `json:"board_list"` //게시판목록
}

// BrdForRegExclusiveUseBoardListInquiry 게시판목록
type BrdForRegExclusiveUseBoardListInquiry struct {
	BrdNo string `json:"board_number"` //게시판번호
	BrdNm string `json:"board_name"`   //게시판명
}

// PostInfoInquiryReq "CART-17-002	게시물 정보 조회"
type PostInfoInquiryReq struct {
	MmbNo  string `json:"member_number" binding:"required"`   //회원번호
	CartNo string `json:"cartl_number" binding:"required"`    //카르텔번호
	BrdNo  string `json:"board_number" binding:"required"`    //게시판번호
	BltnNo string `json:"bulletin_number" binding:"required"` //게시번호
}
type PostInfoInquiryReply struct {
	BltnNo                  string                       `json:"bulletin_number"`                     //게시번호
	PostCtt                 string                       `json:"post_contents"`                       //게시물내용
	PostMmbNo               string                       `json:"post_member_number"`                  //게시물회원번호
	PostMmbProfNftCrdImgUrl string                       `json:"post_member_profle_nft_card_img_url"` //게시물회원프로필NFT카드이미지URL
	PostMmbNick             string                       `json:"post_member_nickname"`                //게시물회원닉네임
	PostRegdt               string                       `json:"post_registdate"`                     //게시물등록일
	FileApndYn              string                       `json:"file_appendix_fg"`                    //파일첨부여부
	VotYn                   string                       `json:"vote_fg"`                             //투표여부
	FileTotCnt              int64                        `json:"file_tot_count"`                      //파일총수
	ComentTotCnt            int64                        `json:"comment_tot_count"`                   //댓글총수
	ComentWrtgYn            string                       `json:"comment_writing_fg"`                  //댓글작성여부
	VotPtcnPpleCnt          int64                        `json:"vote_participation_people_count"`     //투표참여인원수
	PostFileList            []PostFileForPostInfoInquiry `json:"post_file_list"`                      //게시물파일목록
	VotInfo                 VotInfoForPostInfoInquiry    `json:"vote_info"`                           //투표정보
	VotList                 []VotItemForPostInfoInquiry  `json:"vote_list"`                           //투표목록
	SymptyList              []SymptyForPostInfoInquiry   `json:"sympaty_list"`                        //공감목록
	ComentList              []ComentForPostInfoInquiry   `json:"comment_list"`                        //댓글목록
}
type PostInfoForPostInfoInquiry struct {
	CartPostRegId           string
	BltnNo                  string `json:"bulletin_number"`                     //게시번호
	PostCtt                 string `json:"post_contents"`                       //게시물내용
	PostMmbNo               string `json:"post_member_number"`                  //게시물회원번호
	PostMmbProfNftCrdImgUrl string `json:"post_member_profle_nft_card_img_url"` //게시물회원프로필NFT카드이미지URL
	PostMmbNick             string `json:"post_member_nickname"`                //게시물회원닉네임
	PostRegdt               string `json:"post_registdate"`                     //게시물등록일
	FileApndYn              string `json:"file_appendix_fg"`                    //파일첨부여부
	VotYn                   string `json:"vote_fg"`                             //투표여부
	FileTotCnt              int64  `json:"file_tot_count"`                      //파일총수
	ComentTotCnt            int64  `json:"comment_tot_count"`                   //댓글총수
	ComentWrtgYn            string `json:"comment_writing_fg"`                  //댓글작성여부
	VotPtcnPpleCnt          int64  `json:"vote_participation_people_count"`     //투표참여인원수
}

// PostFileForPostInfoInquiry 게시물파일목록
type PostFileForPostInfoInquiry struct {
	PostApndFileDvCd string `json:"post_appendix_file_div_code"` //게시물첨부파일구분코드
	PostFileUrl      string `json:"post_file_url"`               //게시물파일URL
	PostFileNm       string `json:"post_file_name"`              //게시물파일명
}

// VotInfoForPostInfoInquiry 투표정보
type VotInfoForPostInfoInquiry struct {
	PostVotNo string `json:"post_vote_number" binding:"required"` //게시물투표번호
	VotTitle  string `json:"vote_title"`                          //투표제목
	VotStrDtm string `json:"vote_start_daytime"`                  //투표시작일시
	VotEndDtm string `json:"vote_end_daytime"`                    //투표종료일시
	VotTypCd  string `json:"vote_type_code"`                      //투표유형코드
}

// VotItemForPostInfoInquiry 투표목록
type VotItemForPostInfoInquiry struct {
	VotItemNo string `json:"vote_item_number"` //투표항목번호
	VotItemNm string `json:"vote_item_name"`   //투표항목명
	VotCnt    int64  `json:"vote_count"`       //투표수
	VotImgUrl string `json:"vote_img_url"`     //투표이미지URL
}

// VotNItemForPostInfoInquiry 투표정보 및 투표항목
type VotNItemForPostInfoInquiry struct {
	PostVotNo string `json:"post_vote_number" binding:"required"` //게시물투표번호
	VotTitle  string `json:"vote_title"`                          //투표제목
	VotStrDtm string `json:"vote_start_daytime"`                  //투표시작일시
	VotEndDtm string `json:"vote_end_daytime"`                    //투표종료일시
	VotTypCd  string `json:"vote_type_code"`                      //투표유형코드
	VotItemNo string `json:"vote_item_number"`                    //투표항목번호
	VotItemNm string `json:"vote_item_name"`                      //투표항목명
	VotCnt    int64  `json:"vote_count"`                          //투표수
	VotImgUrl string `json:"vote_img_url"`                        //투표이미지URL
}

// SymptyForPostInfoInquiry 공감목록
type SymptyForPostInfoInquiry struct {
	SymptyMmbNo               string `json:"sympaty_member_number"`                  //공감회원번호
	SymptyMmbProfNftCrdImgUrl string `json:"sympaty_member_profle_nft_card_img_url"` //공감회원프로필NFT카드이미지URL
	SymptyIconCd              string `json:"sympaty_icon_code"`                      //공감아이콘코드
}

// ComentForPostInfoInquiry 댓글목록
type ComentForPostInfoInquiry struct {
	ComentNo                  string `json:"comment_number"`                         //댓글번호
	ComentMmbNo               string `json:"comment_member_number"`                  //댓글회원번호
	ComentMmbProfNftCrdImgUrl string `json:"comment_member_profle_nft_card_img_url"` //댓글회원프로필NFT카드이미지URL
	ComentLvl                 int64  `json:"comment_level"`                          //댓글레벨
	Coment                    string `json:"comment"`                                //댓글
	ComentImgUrl              string `json:"comment_img_url"`                        //댓글이미지URL
}

// PostRegRequestReq "CART-17-003	게시물 등록 요청"
type PostRegRequestReq struct {
	MmbNo        string                      `json:"member_number" binding:"required"`    //회원번호
	CartNo       string                      `json:"cartl_number" binding:"required"`     //카르텔번호
	BrdNo        string                      `json:"board_number" binding:"required"`     //게시판번호
	PostCtt      string                      `json:"post_contents" binding:"required"`    //게시물내용
	FileApndYn   string                      `json:"file_appendix_fg" binding:"required"` //파일첨부여부
	VotYn        string                      `json:"vote_fg" binding:"required"`          //투표여부
	PostFileList []PostFileForPostRegRequest `json:"post_file_list" binding:"omitempty"`  //게시물파일목록
	VotInfo      VotInfoForPostRegRequest    `json:"vote_info" binding:"omitempty"`       //투표정보
	VotList      []VotForPostRegRequest      `json:"vote_list" binding:"omitempty"`       //투표목록
}
type PostRegRequestReply struct {
	BltnNo string `json:"bulletin_number"` //게시번호
}

// PostFileForPostRegRequest 게시물파일목록
type PostFileForPostRegRequest struct {
	PostApndFileDvCd string `json:"post_appendix_file_div_code" binding:"required"` //게시물첨부파일구분코드
	PostFileUrl      string `json:"post_file_url" binding:"required"`               //게시물파일URL
}

// VotInfoForPostRegRequest 투표정보
type VotInfoForPostRegRequest struct {
	VotTitle string `json:"vote_title" binding:"required"`     //투표제목
	VotStrdt string `json:"vote_startdt" binding:"required"`   //투표시작일
	VotEnddt string `json:"vote_enddate" binding:"required"`   //투표종료일
	VotTypCd string `json:"vote_type_code" binding:"required"` //투표유형코드
}

// VotForPostRegRequest 투표목록
type VotForPostRegRequest struct {
	VotItemNm string `json:"vote_item_name" binding:"required"` //투표항목명
	VotImgUrl string `json:"vote_img_url" binding:"required"`   //투표이미지URL
}

// CartNBrdNEnty 게시판 및 회원의 카르텔가입정보
type CartNBrdNEnty struct {
	CartRegId         string         `json:"cartl_reg_id" gorm:"primary_key; column:cart_reg_id"`             //카르텔등록ID
	CartNo            string         `json:"cartl_number" gorm:"column:cart_no"`                              //카르텔번호
	CartNm            string         `json:"cartl_name" gorm:"column:cart_nm"`                                //카르텔명
	CartStCd          string         `json:"cartl_state_code" gorm:"column:cart_st_cd"`                       //카르텔상태코드
	CartCredt         time.Time      `json:"cartl_creatdate" gorm:"column:cart_credt"`                        //카르텔생성일
	CurMmbCnt         int64          `json:"current_member_count" gorm:"column:cur_mmb_cnt"`                  //현재회원수
	CartDestn         string         `json:"cartl_desctn" gorm:"column:cart_destn"`                           //카르텔설명
	CncrnSphrCd       string         `json:"concern_sphere_code" gorm:"column:cncrn_sphr_cd"`                 //관심분야코드
	CartLvlCd         string         `json:"cartl_level_code" gorm:"column:cart_lvl_cd"`                      //카르텔레벨코드
	NtryApvYn         string         `json:"entry_approval_fg" gorm:"column:ntry_apv_yn"`                     //가입승인여부
	CartBrdRegId      string         `json:"cartl_board_reg_id" gorm:"primary_key; column:cart_brd_reg_id"`   //카르텔게시판등록ID
	BrdTypCd          string         `json:"board_type_code" gorm:"column:brd_typ_cd"`                        //게시판유형코드
	BrdNo             string         `json:"board_number" gorm:"column:brd_no"`                               //게시판번호
	BrdNm             string         `json:"board_name" gorm:"column:brd_nm"`                                 //게시판명
	BrdStCd           string         `json:"board_state_code" gorm:"column:brd_st_cd"`                        //게시판상태코드
	ApndImgFileCnt    int64          `json:"appendix_img_file_count" gorm:"column:apnd_img_file_cnt"`         //첨부이미지파일수
	ApndVideoFileCnt  int64          `json:"appendix_video_file_count" gorm:"column:apnd_video_file_cnt"`     //첨부동영상파일수
	SrtSeq            int64          `json:"sort_seqen" gorm:"column:srt_seq"`                                //정렬순서
	RlseYn            string         `json:"release_fg" gorm:"column:rlse_yn"`                                //공개여부
	MmbRegId          string         `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`             //회원등록ID
	CartNtryStCd      string         `json:"cartl_entry_state_code" gorm:"column:cart_ntry_st_cd"`            //카르텔가입상태코드
	NtryReqdt         time.Time      `json:"entry_requestdate" gorm:"column:ntry_reqdt"`                      //가입요청일
	NtryAprdt         sql.NullTime   `json:"entry_aprvdate" gorm:"column:ntry_aprdt"`                         //가입승인일
	StopStrdt         sql.NullTime   `json:"stop_startdt" gorm:"column:stop_strdt"`                           //정지시작일
	StopEnddt         sql.NullTime   `json:"stop_enddate" gorm:"column:stop_enddt"`                           //정지종료일
	StopReledt        sql.NullTime   `json:"stop_relesdate" gorm:"column:stop_reledt"`                        //정지해제일
	Wtddt             sql.NullTime   `json:"withddt" gorm:"column:wtddt"`                                     //탈퇴일
	CartAcqsScor      int64          `json:"cartl_acquisition_score" gorm:"column:cart_acqs_scor"`            //카르텔취득점수
	NotiNotcYn        string         `json:"notice_note_fg" gorm:"column:noti_notc_yn"`                       //공지글알림여부
	ComentNotcYn      string         `json:"comment_note_fg" gorm:"column:coment_notc_yn"`                    //댓글알림여부
	CartMmbGrdCd      string         `json:"cartl_member_grade_code" gorm:"column:cart_mmb_grd_cd"`           //카르텔회원등급코드
	UndbosAppottStCd  sql.NullString `json:"undrbos_appoitm_state_code" gorm:"column:undbos_appott_st_cd"`    //언더보스임명상태코드
	UndbosAuthRegdt   sql.NullTime   `json:"undrbos_authority_registdate" gorm:"column:undbos_auth_regdt"`    //언더보스권한등록일
	UndbosAuthDtdissl sql.NullTime   `json:"undrbos_authority_datedismsal" gorm:"column:undbos_auth_dtdissl"` //언더보스권한해임일
	UndbosNftCrdRegId string         `json:"undrbos_nft_card_reg_id" gorm:"column:undbos_nft_crd_reg_id"`     //언더보스NFT카드등록ID
	VistTcnt          int64          `json:"visit_times_count" gorm:"column:vist_tcnt"`                       //방문횟수
}

// CartNBrdNEnty 게시판 및 회원의 카르텔가입정보
type CartNEnty struct {
	CartRegId         string         `json:"cartl_reg_id" gorm:"primary_key; column:cart_reg_id"`             //카르텔등록ID
	CartNo            string         `json:"cartl_number" gorm:"column:cart_no"`                              //카르텔번호
	CartNm            string         `json:"cartl_name" gorm:"column:cart_nm"`                                //카르텔명
	CartStCd          string         `json:"cartl_state_code" gorm:"column:cart_st_cd"`                       //카르텔상태코드
	CartCredt         time.Time      `json:"cartl_creatdate" gorm:"column:cart_credt"`                        //카르텔생성일
	CurMmbCnt         int64          `json:"current_member_count" gorm:"column:cur_mmb_cnt"`                  //현재회원수
	CartDestn         string         `json:"cartl_desctn" gorm:"column:cart_destn"`                           //카르텔설명
	CncrnSphrCd       string         `json:"concern_sphere_code" gorm:"column:cncrn_sphr_cd"`                 //관심분야코드
	CartLvlCd         string         `json:"cartl_level_code" gorm:"column:cart_lvl_cd"`                      //카르텔레벨코드
	NtryApvYn         string         `json:"entry_approval_fg" gorm:"column:ntry_apv_yn"`                     //가입승인여부
	MmbRegId          string         `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"`             //회원등록ID
	CartNtryStCd      string         `json:"cartl_entry_state_code" gorm:"column:cart_ntry_st_cd"`            //카르텔가입상태코드
	NtryReqdt         time.Time      `json:"entry_requestdate" gorm:"column:ntry_reqdt"`                      //가입요청일
	NtryAprdt         sql.NullTime   `json:"entry_aprvdate" gorm:"column:ntry_aprdt"`                         //가입승인일
	StopStrdt         sql.NullTime   `json:"stop_startdt" gorm:"column:stop_strdt"`                           //정지시작일
	StopEnddt         sql.NullTime   `json:"stop_enddate" gorm:"column:stop_enddt"`                           //정지종료일
	StopReledt        sql.NullTime   `json:"stop_relesdate" gorm:"column:stop_reledt"`                        //정지해제일
	Wtddt             sql.NullTime   `json:"withddt" gorm:"column:wtddt"`                                     //탈퇴일
	CartAcqsScor      int64          `json:"cartl_acquisition_score" gorm:"column:cart_acqs_scor"`            //카르텔취득점수
	NotiNotcYn        string         `json:"notice_note_fg" gorm:"column:noti_notc_yn"`                       //공지글알림여부
	ComentNotcYn      string         `json:"comment_note_fg" gorm:"column:coment_notc_yn"`                    //댓글알림여부
	CartMmbGrdCd      string         `json:"cartl_member_grade_code" gorm:"column:cart_mmb_grd_cd"`           //카르텔회원등급코드
	UndbosAppottStCd  sql.NullString `json:"undrbos_appoitm_state_code" gorm:"column:undbos_appott_st_cd"`    //언더보스임명상태코드
	UndbosAuthRegdt   sql.NullTime   `json:"undrbos_authority_registdate" gorm:"column:undbos_auth_regdt"`    //언더보스권한등록일
	UndbosAuthDtdissl sql.NullTime   `json:"undrbos_authority_datedismsal" gorm:"column:undbos_auth_dtdissl"` //언더보스권한해임일
	UndbosNftCrdRegId string         `json:"undrbos_nft_card_reg_id" gorm:"column:undbos_nft_crd_reg_id"`     //언더보스NFT카드등록ID
	VistTcnt          int64          `json:"visit_times_count" gorm:"column:vist_tcnt"`                       //방문횟수
}

// PostChangeRequestReq "CART-17-004	게시물 수정 요청"
type PostChangeRequestReq struct {
	MmbNo        string                            `json:"member_number" binding:"required"`    //회원번호
	CartNo       string                            `json:"cartl_number" binding:"required"`     //카르텔번호
	BrdNo        string                            `json:"board_number" binding:"required"`     //게시판번호
	BltnNo       string                            `json:"bulletin_number" binding:"required"`  //게시번호
	PostCtt      string                            `json:"post_contents" binding:"required"`    //게시물내용
	FileApndYn   string                            `json:"file_appendix_fg" binding:"required"` //파일첨부여부
	VotYn        string                            `json:"vote_fg" binding:"required"`          //투표여부
	PostFileList []PostFileForPostChangeRequestReq `json:"post_file_list" binding:"omitempty"`  //게시물파일목록
	VotInfo      VotInfoForPostChangeRequestReq    `json:"vote_info" binding:"omitempty"`       //투표정보
	VotList      []VotForPostChangeRequestReq      `json:"vote_list" binding:"required"`        //투표목록
}
type PostChangeRequestReply struct {
	BltnNo string `json:"bulletin_number"` //게시번호
}

// PostFileForPostChangeRequestReq //게시물파일목록
type PostFileForPostChangeRequestReq struct {
	PostApndFileDvCd string `json:"post_appendix_file_div_code" binding:"required"` //게시물첨부파일구분코드
	PostFileUrl      string `json:"post_file_url" binding:"required"`               //게시물파일URL
}

// VotInfoForPostChangeRequestReq 투표정보
type VotInfoForPostChangeRequestReq struct {
	PostVotNo string `json:"post_vote_number" binding:"required"` //게시물투표번호
	VotTitle  string `json:"vote_title" binding:"required"`       //투표제목
	VotStrdt  string `json:"vote_startdt" binding:"required"`     //투표시작일
	VotEnddt  string `json:"vote_enddate" binding:"required"`     //투표종료일
	VotTypCd  string `json:"vote_type_code" binding:"required"`   //투표유형코드
}

// VotForPostChangeRequestReq 투표
type VotForPostChangeRequestReq struct {
	VotItemNm string `json:"vote_item_name" binding:"required"` //투표항목명
	VotImgUrl string `json:"vote_img_url" binding:"required"`   //투표이미지URL
}

// PostDeleteRequestReq "CART-17-005	게시물 삭제 요청"
type PostDeleteRequestReq struct {
	MmbNo  string `json:"member_number" binding:"required"`   //회원번호
	CartNo string `json:"cartl_number" binding:"required"`    //카르텔번호
	BrdNo  string `json:"board_number" binding:"required"`    //게시판번호
	BltnNo string `json:"bulletin_number" binding:"required"` //게시번호
}
type PostDeleteRequestReply struct {
	// nothing
}

// PostMovingRequestReq "CART-17-006	게시물 이동 요청"
type PostMovingRequestReq struct {
	MmbNo    string `json:"member_number" binding:"required"`       //회원번호
	CartNo   string `json:"cartl_number" binding:"required"`        //카르텔번호
	BrdNo    string `json:"board_number" binding:"required"`        //게시판번호
	BltnNo   string `json:"bulletin_number" binding:"required"`     //게시번호
	MvgBrdNo string `json:"moving_board_number" binding:"required"` //이동게시판번호
}
type PostMovingRequestReply struct {
	MvgBrdNo string `json:"moving_board_number"` //이동게시판번호
	BltnNo   string `json:"bulletin_number"`     //게시번호
}

// NoticemttrsListInquiryReq "CART-19-001	공지사항 목록 조회"
type NoticemttrsListInquiryReq struct {
	MmbNo      string `json:"member_number" binding:"required"` //회원번호
	CartNo     string `json:"cartl_number" binding:"required"`  //카르텔번호
	BrdNo      string `json:"board_number" binding:"required"`  //게시판번호
	PageNo     int64  `json:"page_number" binding:"required"`   //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`    //페이지당출력레코드수
}
type NoticemttrsListInquiryReply struct {
	PostList []PostForNoticemttrsListInquiry   `json:"post_list"` //게시물목록
	PageInfo PageInfoForNoticemttrsListInquiry `json:"page_info"` //페이지정보
}

// PostForNoticemttrsListInquiry 게시물목록
type PostForNoticemttrsListInquiry struct {
	BltnNo       string                              `json:"bulletin_number"` //게시번호
	PostTitle    string                              `json:"post_title"`      //게시물제목
	PostCtt      string                              `json:"post_contents"`   //게시물내용
	SymptyCnt    int64                               `json:"sympaty_count"`   //공감수
	ComentCnt    int64                               `json:"comment_count"`   //댓글수
	Regdt        string                              `json:"registdate"`      //등록일
	PostFileList []PostFileForNoticemttrsListInquiry `json:"post_file_list"`  //게시물파일목록
}

// PostFileForNoticemttrsListInquiry 게시물파일목록
type PostFileForNoticemttrsListInquiry struct {
	ApndFileDvCd string `json:"appendix_file_div_code"` //첨부파일구분코드
	FileUrl      string `json:"file_url"`               //파일URL
}

// PostNFileForNoticemttrsListInquiry 게시물과 파일
type PostNFileForNoticemttrsListInquiry struct {
	CartPostRegId string
	BltnNo        string `json:"bulletin_number"`        //게시번호
	PostTitle     string `json:"post_title"`             //게시물제목
	PostCtt       string `json:"post_contents"`          //게시물내용
	SymptyCnt     int64  `json:"sympaty_count"`          //공감수
	ComentCnt     int64  `json:"comment_count"`          //댓글수
	Regdt         string `json:"registdate"`             //등록일
	ApndFileDvCd  string `json:"appendix_file_div_code"` //첨부파일구분코드
	FileUrl       string `json:"file_url"`               //파일URL
	FileTotal     int    // 파일의 총 개수
	FileSeq       int    // 파일 순번
}

// PageInfoForNoticemttrsListInquiry 페이지정보
type PageInfoForNoticemttrsListInquiry struct {
	TotRecCnt  int64 `json:"tot_record_count"` //총레코드수
	TotPageCnt int64 `json:"tot_page_count"`   //총페이지수
	Page       int64 `json:"page"`             //페이지
	BefPage    int64 `json:"before_page"`      //전페이지
	NextPage   int64 `json:"next_page"`        //다음페이지
}

// NoticemttrsInfoInquiryReq "CART-19-001	 공지사항 정보 조회"
type NoticemttrsInfoInquiryReq struct {
	MmbNo  string `json:"member_number" binding:"required"`   //회원번호
	CartNo string `json:"cartl_number" binding:"required"`    //카르텔번호
	BrdNo  string `json:"board_number" binding:"required"`    //게시판번호
	BltnNo string `json:"bulletin_number" binding:"required"` //게시번호
}
type NoticemttrsInfoInquiryReply struct {
	BltnNo                  string                              `json:"bulletin_number"`                     //게시번호
	PostTitle               string                              `json:"post_title"`                          //게시물제목
	PostCtt                 string                              `json:"post_contents"`                       //게시물내용
	PostMmbNo               string                              `json:"post_member_number"`                  //게시물회원번호
	PostMmbProfNftCrdImgUrl string                              `json:"post_member_profle_nft_card_img_url"` //게시물회원프로필NFT카드이미지URL
	PostMmbNick             string                              `json:"post_member_nickname"`                //게시물회원닉네임
	PostRegdt               string                              `json:"post_registdate"`                     //게시물등록일
	FileApndYn              string                              `json:"file_appendix_fg"`                    //파일첨부여부
	VotYn                   string                              `json:"vote_fg"`                             //투표여부
	FileTotCnt              int64                               `json:"file_tot_count"`                      //파일총수
	ComentTotCnt            int64                               `json:"comment_tot_count"`                   //댓글총수
	ComentWrtgYn            string                              `json:"comment_writing_fg"`                  //댓글작성여부
	VotPtcnPpleCnt          int64                               `json:"vote_participation_people_count"`     //투표참여인원수
	PostFileList            []PostFileForNoticemttrsInfoInquiry `json:"post_file_list"`                      //게시물파일목록
	VotInfo                 VotInfoForNoticemttrsInfoInquiry    `json:"vote_info"`                           //투표정보
	VotList                 []VotForNoticemttrsInfoInquiry      `json:"vote_list"`                           //투표목록
	SymptyList              []SymptyForNoticemttrsInfoInquiry   `json:"sympaty_list"`                        //공감목록
	ComentList              []ComentForNoticemttrsInfoInquiry   `json:"comment_list"`                        //댓글목록
}
type NoticemttrsInfoForNoticemttrsInfoInquiryReply struct {
	CartPostRegId           string
	BltnNo                  string `json:"bulletin_number"`                     //게시번호
	PostTitle               string `json:"post_title"`                          //게시물제목
	PostCtt                 string `json:"post_contents"`                       //게시물내용
	PostMmbNo               string `json:"post_member_number"`                  //게시물회원번호
	PostMmbProfNftCrdImgUrl string `json:"post_member_profle_nft_card_img_url"` //게시물회원프로필NFT카드이미지URL
	PostMmbNick             string `json:"post_member_nickname"`                //게시물회원닉네임
	PostRegdt               string `json:"post_registdate"`                     //게시물등록일
	FileApndYn              string `json:"file_appendix_fg"`                    //파일첨부여부
	VotYn                   string `json:"vote_fg"`                             //투표여부
	FileTotCnt              int64  `json:"file_tot_count"`                      //파일총수
	ComentTotCnt            int64  `json:"comment_tot_count"`                   //댓글총수
	ComentWrtgYn            string `json:"comment_writing_fg"`                  //댓글작성여부
	VotPtcnPpleCnt          int64  `json:"vote_participation_people_count"`     //투표참여인원수
}

// PostFileForNoticemttrsInfoInquiry 게시물파일목록
type PostFileForNoticemttrsInfoInquiry struct {
	PostApndFileDvCd string `json:"post_appendix_file_div_code"` //게시물첨부파일구분코드
	PostFileUrl      string `json:"post_file_url"`               //게시물파일URL
	PostFileNm       string `json:"post_file_name"`              //게시물파일명
}

// VotInfoForNoticemttrsInfoInquiry 투표정보
type VotInfoForNoticemttrsInfoInquiry struct {
	PostVotNo string `json:"post_vote_number" binding:"required"` //게시물투표번호
	VotTitle  string `json:"vote_title"`                          //투표제목
	VotStrDtm string `json:"vote_start_daytime"`                  //투표시작일시
	VotEndDtm string `json:"vote_end_daytime"`                    //투표종료일시
	VotTypCd  string `json:"vote_type_code"`                      //투표유형코드
}

// VotForNoticemttrsInfoInquiry 투표목록
type VotForNoticemttrsInfoInquiry struct {
	VotItemNo string `json:"vote_item_number"` //투표항목번호
	VotItemNm string `json:"vote_item_name"`   //투표항목명
	VotCnt    int64  `json:"vote_count"`       //투표수
	VotImgUrl string `json:"vote_img_url"`     //투표이미지URL
}

type VotNItemForNoticemttrsInfoInquiry struct {
	PostVotNo string `json:"post_vote_number" binding:"required"` //게시물투표번호
	VotTitle  string `json:"vote_title"`                          //투표제목
	VotStrDtm string `json:"vote_start_daytime"`                  //투표시작일시
	VotEndDtm string `json:"vote_end_daytime"`                    //투표종료일시
	VotTypCd  string `json:"vote_type_code"`                      //투표유형코드
	VotItemNo string `json:"vote_item_number"`                    //투표항목번호
	VotItemNm string `json:"vote_item_name"`                      //투표항목명
	VotCnt    int64  `json:"vote_count"`                          //투표수
	VotImgUrl string `json:"vote_img_url"`                        //투표이미지URL
}

// SymptyForNoticemttrsInfoInquiry 공감목록
type SymptyForNoticemttrsInfoInquiry struct {
	SymptyMmbNo               string `json:"sympaty_member_number"`                  //공감회원번호
	SymptyMmbProfNftCrdImgUrl string `json:"sympaty_member_profle_nft_card_img_url"` //공감회원프로필NFT카드이미지URL
	SymptyIconCd              string `json:"sympaty_icon_code"`                      //공감아이콘코드
}

// ComentForNoticemttrsInfoInquiry 댓글목록
type ComentForNoticemttrsInfoInquiry struct {
	ComentNo                  string `json:"comment_number"`                         //댓글번호
	ComentMmbNo               string `json:"comment_member_number"`                  //댓글회원번호
	ComentMmbProfNftCrdImgUrl string `json:"comment_member_profle_nft_card_img_url"` //댓글회원프로필NFT카드이미지URL
	ComentLvl                 int64  `json:"comment_level"`                          //댓글레벨
	Coment                    string `json:"comment"`                                //댓글
	ComentImgUrl              string `json:"comment_img_url"`                        //댓글이미지URL
}

// NoticemttrsRegRequestReq "CART-19-002	 공지사항 등록 요청"
type NoticemttrsRegRequestReq struct {
	MmbNo        string                             `json:"member_number" binding:"required"`      //회원번호
	CartNo       string                             `json:"cartl_number" binding:"required"`       //카르텔번호
	BrdNo        string                             `json:"board_number" binding:"required"`       //게시판번호
	PostTitle    string                             `json:"post_title" binding:"required"`         //게시물제목
	PostCtt      string                             `json:"post_contents" binding:"required"`      //게시물내용
	FileApndYn   string                             `json:"file_appendix_fg" binding:"required"`   //파일첨부여부
	VotYn        string                             `json:"vote_fg" binding:"required"`            //투표여부
	ComentWrtgYn string                             `json:"comment_writing_fg" binding:"required"` //댓글작성여부
	PostFileList []PostFileForNoticemttrsRegRequest `json:"post_file_list" binding:"omitempty"`    //게시물파일목록
	VotInfo      VotInfoForNoticemttrsRegRequest    `json:"vote_info" binding:"omitempty"`         //투표정보
	VotList      []VotForNoticemttrsRegRequest      `json:"vote_list" binding:"omitempty"`         //투표목록
}
type NoticemttrsRegRequestReply struct {
	BltnNo string `json:"bulletin_number"` //게시번호
}

// PostFileForNoticemttrsRegRequest 게시물파일목록
type PostFileForNoticemttrsRegRequest struct {
	PostApndFileDvCd string `json:"post_appendix_file_div_code" binding:"required"` //게시물첨부파일구분코드
	PostFileUrl      string `json:"post_file_url" binding:"required"`               //게시물파일URL
}

// VotInfoForNoticemttrsRegRequest 투표정보
type VotInfoForNoticemttrsRegRequest struct {
	VotTitle string `json:"vote_title" binding:"required"`     //투표제목
	VotStrdt string `json:"vote_startdt" binding:"required"`   //투표시작일
	VotEnddt string `json:"vote_enddate" binding:"required"`   //투표종료일
	VotTypCd string `json:"vote_type_code" binding:"required"` //투표유형코드
}

// VotForNoticemttrsRegRequest 투표목록
type VotForNoticemttrsRegRequest struct {
	VotItemNm string `json:"vote_item_name" binding:"required"` //투표항목명
	VotImgUrl string `json:"vote_img_url" binding:"required"`   //투표이미지URL
}

// NoticemttrsChangeRequestReq "CART-19-003	 공지사항 수정 요청"
type NoticemttrsChangeRequestReq struct {
	MmbNo        string                                `json:"member_number" binding:"required"`      //회원번호
	CartNo       string                                `json:"cartl_number" binding:"required"`       //카르텔번호
	BrdNo        string                                `json:"board_number" binding:"required"`       //게시판번호
	BltnNo       string                                `json:"bulletin_number" binding:"required"`    //게시번호
	PostTitle    string                                `json:"post_title" binding:"required"`         //게시물제목
	PostCtt      string                                `json:"post_contents" binding:"required"`      //게시물내용
	FileApndYn   string                                `json:"file_appendix_fg" binding:"required"`   //파일첨부여부
	VotYn        string                                `json:"vote_fg" binding:"required"`            //투표여부
	ComentWrtgYn string                                `json:"comment_writing_fg" binding:"required"` //댓글작성여부
	PostFileList []PostFileForNoticemttrsChangeRequest `json:"post_file_list" binding:"required"`     //게시물파일목록
	VotInfo      VotInfoForNoticemttrsChangeRequest    `json:"vote_info" binding:"required"`          //투표정보
	VotList      []VotForNoticemttrsChangeRequest      `json:"vote_list" binding:"required"`          //투표목록
}
type NoticemttrsChangeRequestReply struct {
	BltnNo string `json:"bulletin_number"` //게시번호
}

// PostFileForNoticemttrsChangeRequest 게시물파일목록
type PostFileForNoticemttrsChangeRequest struct {
	PostApndFileDvCd string `json:"post_appendix_file_div_code" binding:"required"` //게시물첨부파일구분코드
	PostFileUrl      string `json:"post_file_url" binding:"required"`               //게시물파일URL
}

// VotInfoForNoticemttrsChangeRequest 투표정보
type VotInfoForNoticemttrsChangeRequest struct {
	PostVotNo string `json:"post_vote_number" binding:"required"` //게시물투표번호
	VotTitle  string `json:"vote_title" binding:"required"`       //투표제목
	VotStrdt  string `json:"vote_startdt" binding:"required"`     //투표시작일
	VotEnddt  string `json:"vote_enddate" binding:"required"`     //투표종료일
	VotTypCd  string `json:"vote_type_code" binding:"required"`   //투표유형코드
}

// VotForNoticemttrsChangeRequest 투표목록
type VotForNoticemttrsChangeRequest struct {
	VotItemNm string `json:"vote_item_name" binding:"required"` //투표항목명
	VotImgUrl string `json:"vote_img_url" binding:"required"`   //투표이미지URL
}

// NoticemttrsDeleteRequestReq "CART-19-004	 공지사항 삭제 요청"
type NoticemttrsDeleteRequestReq struct {
	MmbNo  string `json:"member_number" binding:"required"`   //회원번호
	CartNo string `json:"cartl_number" binding:"required"`    //카르텔번호
	BrdNo  string `json:"board_number" binding:"required"`    //게시판번호
	BltnNo string `json:"bulletin_number" binding:"required"` //게시번호
}
type NoticemttrsDeleteRequestReply struct {
	// nothing
}

// OnelincheerListInquiryReq "CART-20-001	한줄응원 목록 조회"
type OnelincheerListInquiryReq struct {
	MmbNo      string `json:"member_number" binding:"required"` //회원번호
	CartNo     string `json:"cartl_number" binding:"required"`  //카르텔번호
	PageNo     int64  `json:"page_number" binding:"required"`   //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`    //페이지당출력레코드수
}
type OnelincheerListInquiryReply struct {
	PostList []PostForOnelincheerListInquiry   `json:"post_list"` //게시물목록
	PageInfo PageInfoForOnelincheerListInquiry `json:"page_info"` //페이지정보
}

// PostForOnelincheerListInquiry 게시물목록
type PostForOnelincheerListInquiry struct {
	BltnNo    string `json:"bulletin_number"` //게시번호
	PostCtt   string `json:"post_contents"`   //게시물내용
	SymptyCnt int64  `json:"sympaty_count"`   //공감수
	ComentCnt int64  `json:"comment_count"`   //댓글수
	Regdt     string `json:"registdate"`      //등록일
}

// PageInfoForOnelincheerListInquiry 페이지정보
type PageInfoForOnelincheerListInquiry struct {
	TotRecCnt  int64 `json:"tot_record_count"` //총레코드수
	TotPageCnt int64 `json:"tot_page_count"`   //총페이지수
	Page       int64 `json:"page"`             //페이지
	BefPage    int64 `json:"before_page"`      //전페이지
	NextPage   int64 `json:"next_page"`        //다음페이지
}

// OnelincheerInfoInquiryReq "CART-20-002	한줄응원 정보 조회"
type OnelincheerInfoInquiryReq struct {
	MmbNo  string `json:"member_number" binding:"required"`   //회원번호
	CartNo string `json:"cartl_number" binding:"required"`    //카르텔번호
	BrdNo  string `json:"board_number" binding:"required"`    //게시판번호
	BltnNo string `json:"bulletin_number" binding:"required"` //게시번호
}
type OnelincheerInfoInquiryReply struct {
	BltnNo                  string                            `json:"bulletin_number"`                     //게시번호
	PostCtt                 string                            `json:"post_contents"`                       //게시물내용
	PostMmbNo               string                            `json:"post_member_number"`                  //게시물회원번호
	PostMmbProfNftCrdImgUrl string                            `json:"post_member_profle_nft_card_img_url"` //게시물회원프로필NFT카드이미지URL
	PostMmbNick             string                            `json:"post_member_nickname"`                //게시물회원닉네임
	PostRegdt               string                            `json:"post_registdate"`                     //게시물등록일
	ComentTotCnt            int64                             `json:"comment_tot_count"`                   //댓글총수
	ComentList              []ComentForOnelincheerInfoInquiry `json:"comment_list"`                        //댓글목록
}

// ComentForOnelincheerInfoInquiry 댓글목록
type ComentForOnelincheerInfoInquiry struct {
	ComentNo                  string `json:"comment_number"`                         //댓글번호
	ComentMmbNo               string `json:"comment_member_number"`                  //댓글회원번호
	ComentMmbProfNftCrdImgUrl string `json:"comment_member_profle_nft_card_img_url"` //댓글회원프로필NFT카드이미지URL
	ComentLvl                 int64  `json:"comment_level"`                          //댓글레벨
	Coment                    string `json:"comment"`                                //댓글
	ComentImgUrl              string `json:"comment_img_url"`                        //댓글이미지URL
}

type OnelincheerNComentForOnelincheerInfoInquiry struct {
	BltnNo                    string `json:"bulletin_number"`                        //게시번호
	PostCtt                   string `json:"post_contents"`                          //게시물내용
	PostMmbNo                 string `json:"post_member_number"`                     //게시물회원번호
	PostMmbProfNftCrdImgUrl   string `json:"post_member_profle_nft_card_img_url"`    //게시물회원프로필NFT카드이미지URL
	PostMmbNick               string `json:"post_member_nickname"`                   //게시물회원닉네임
	PostRegdt                 string `json:"post_registdate"`                        //게시물등록일
	ComentTotCnt              int64  `json:"comment_tot_count"`                      //댓글총수
	ComentNo                  string `json:"comment_number"`                         //댓글번호
	ComentMmbNo               string `json:"comment_member_number"`                  //댓글회원번호
	ComentMmbProfNftCrdImgUrl string `json:"comment_member_profle_nft_card_img_url"` //댓글회원프로필NFT카드이미지URL
	ComentLvl                 int64  `json:"comment_level"`                          //댓글레벨
	Coment                    string `json:"comment"`                                //댓글
	ComentImgUrl              string `json:"comment_img_url"`                        //댓글이미지URL
	CommentSeq                int
}

// OnelincheerRegRequestReq "CART-20-003	한줄응원 등록 요청"
type OnelincheerRegRequestReq struct {
	MmbNo   string `json:"member_number" binding:"required"` //회원번호
	CartNo  string `json:"cartl_number" binding:"required"`  //카르텔번호
	BrdNo   string `json:"board_number" binding:"required"`  //게시판번호
	PostCtt string `json:"post_contents" binding:"required"` //게시물내용
}
type OnelincheerRegRequestReply struct {
	BltnNo string `json:"bulletin_number"` //게시번호
}

// OnelincheerChangeRequestReq "CART-20-004	한줄응원 수정 요청"
type OnelincheerChangeRequestReq struct {
	MmbNo   string `json:"member_number" binding:"required"`   //회원번호
	CartNo  string `json:"cartl_number" binding:"required"`    //카르텔번호
	BrdNo   string `json:"board_number" binding:"required"`    //게시판번호
	BltnNo  string `json:"bulletin_number" binding:"required"` //게시번호
	PostCtt string `json:"post_contents" binding:"required"`   //게시물내용
}
type OnelincheerChangeRequestReply struct {
	BltnNo string `json:"bulletin_number"` //게시번호
}

// OnelincheerDeleteRequestReq "CART-20-005	한줄응원 삭제 요청"
type OnelincheerDeleteRequestReq struct {
	MmbNo  string `json:"member_number" binding:"required"`   //회원번호
	CartNo string `json:"cartl_number" binding:"required"`    //카르텔번호
	BrdNo  string `json:"board_number" binding:"required"`    //게시판번호
	BltnNo string `json:"bulletin_number" binding:"required"` //게시번호
}
type OnelincheerDeleteRequestReply struct {
	// nothing
}

// ApvWatgMmbListReq : 승인대기회원목록요청
type ApvWatgMmbListReq struct {
	MmbNo      string `json:"member_number" binding:"required"` //회원번호
	CartNo     string `json:"cartl_number" binding:"required"`  //카르텔번호
	Srchw      string `json:"srchtext" binding:"omitempty"`     //검색어
	PageNo     int64  `json:"page_number" binding:"required"`   //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`    //페이지당출력레코드수
}

// 승인대기회원목록회신 : 승인대기카르텔회원목록
type ApvWatgCartMmbList struct {
	MmbNo            string `json:"member_number" gorm:"column:mmb_no"`                   //회원번호
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url" gorm:"column:img_logic_path"` //프로필NFT카드이미지URL
	Nick             string `json:"nickname" gorm:"column:nick"`                          //닉네임
	CartMmbGrdNm     string `json:"cartl_member_grade_name" gorm:"column:com_cd_nm"`      //카르텔회원등급명
}

// ApvWatgMmbListReply : 승인대기회원목록회신
type ApvWatgMmbListReply struct {
	ApvWatgCartMmbList []ApvWatgCartMmbList   `json:"approval_waiting_cartl_member_list"` //승인대기카르텔회원목록
	PageInfo           bmlcommon.PageDtlsInfo `json:"page_info"`                          //페이지정보
}

// CartMmbListReq : 카르텔회원목록요청
type CartMmbListReq struct {
	MmbNo      string `json:"member_number" binding:"required"` //회원번호
	CartNo     string `json:"cartl_number" binding:"required"`  //카르텔번호
	Srchw      string `json:"srchtext" binding:"omitempty"`     //검색어
	PageNo     int64  `json:"page_number" binding:"required"`   //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`    //페이지당출력레코드수
}

// 카르텔회원목록회신 - 카르텔활동회원목록
type CartActMmbList struct {
	MmbNo            string `json:"member_number" gorm:"column:mmb_no"`                    //회원번호
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url" gorm:"column:img_logic_path"`  //프로필NFT카드이미지URL
	Nick             string `json:"nickname" gorm:"column:nick"`                           //닉네임
	CartMmbGrdCd     string `json:"cartl_member_grade_code" gorm:"column:cart_mmb_grd_cd"` //카르텔회원등급코드
	CartMmbGrdNm     string `json:"cartl_member_grade_name" gorm:"column:com_cd_nm"`       //카르텔회원등급명
}

// CartMmbListReply : 카르텔회원목록회신
type CartMmbListReply struct {
	TotMmbCnt      int64                  `json:"tot_member_count"`  //총회원수
	CartActMmbList []CartActMmbList       `json:"cartl_member_list"` //카르텔활동회원목록
	PageInfo       bmlcommon.PageDtlsInfo `json:"page_info"`         //페이지정보
}

// MmbApvInfoReq : 카르텔회원승인정보요청
type MmbApvInfoReq struct {
	MmbNo    string `json:"member_number" binding:"required"`          //회원번호
	CartNo   string `json:"cartl_number" binding:"required"`           //카르텔번호
	ApvMmbNo string `json:"approval_member_number" binding:"required"` //승인회원번호
}

// MmbApvDelInfoReq : 카르텔회원승인삭제정보요청
type MmbApvDelInfoReq struct {
	MmbNo    string `json:"member_number" binding:"required"`          //회원번호
	CartNo   string `json:"cartl_number" binding:"required"`           //카르텔번호
	ApvMmbNo string `json:"approval_member_number" binding:"required"` //승인회원번호
}

// MmbStopInfoReq : 카르텔회원정지정보요청
type MmbStopInfoReq struct {
	MmbNo         string `json:"member_number" binding:"required"`        //회원번호
	CartNo        string `json:"cartl_number" binding:"required"`         //카르텔번호
	StopMmbNo     string `json:"stop_member_number" binding:"required"`   //정지회원번호
	CartStopTrmCd string `json:"cartl_stop_term_code" binding:"required"` //카르텔정지기간코드
}

// MmbCmplsWtddtInfoReq : 회원강제탈퇴정보요청
type MmbCmplsWtddtInfoReq struct {
	MmbNo      string `json:"member_number" binding:"required"`         //회원번호
	CartNo     string `json:"cartl_number" binding:"required"`          //카르텔번호
	WtddtMmbNo string `json:"withddt_member_number" binding:"required"` //탈퇴회원번호
}

// CartStopMmbListReq : 카르텔정지회원목록요청
type CartStopMmbListReq struct {
	MmbNo      string `json:"member_number" binding:"required"` //회원번호
	CartNo     string `json:"cartl_number" binding:"required"`  //카르텔번호
	Srchw      string `json:"srchtext" binding:"omitempty"`     //검색어
	PageNo     int64  `json:"page_number" binding:"required"`   //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`    //페이지당출력레코드수
}

// 카르텔정지회원목록회신 - 카르텔정지회원목록
type CartStopMmbList struct {
	MmbNo            string `json:"member_number" gorm:"column:mmb_no"`                   //회원번호
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url" gorm:"column:img_logic_path"` //프로필NFT카드이미지URL
	Nick             string `json:"nickname" gorm:"column:nick"`                          //닉네임
	CartMmbGrdNm     string `json:"cartl_member_grade_name" gorm:"column:com_cd_nm"`      //카르텔회원등급명
	StopEnddtCnt     int64  `json:"stop_enddate_count" gorm:"column:d_day"`               //정지종료일수
}

// CartStopMmbListReply : 카르텔정지회원목록회신
type CartStopMmbListReply struct {
	CartStopMmbList []CartStopMmbList      `json:"cartl_stop_member_list"` //카르텔회원목록
	PageInfo        bmlcommon.PageDtlsInfo `json:"page_info"`              //페이지정보
}

// CartMmbStopRlsReq : 카르텔회원정지해제요청
type CartMmbStopRlsReq struct {
	MmbNo    string `json:"member_number" binding:"required"`         //회원번호
	CartNo   string `json:"cartl_number" binding:"required"`          //카르텔번호
	RlsMmbNo string `json:"release_member_number" binding:"required"` //해제회원번호
}

// CartWtddtInfoReq : 카르텔탈퇴정보요청
type CartWtddtInfoReq struct {
	MmbNo  string `json:"member_number" binding:"required"` //회원번호
	CartNo string `json:"cartl_number" binding:"required"`  //카르텔번호
}

// CartClseInfoReq : 카르텔폐쇄정보요청
type CartClseInfoReq struct {
	MmbNo  string `json:"member_number" binding:"required"` //회원번호
	CartNo string `json:"cartl_number" binding:"required"`  //카르텔번호
}

// CartChgInfoReq : 카르텔수정정보요청
type CartChgInfoReq struct {
	MmbNo       string `json:"member_number" binding:"required"`       //회원번호
	CartNo      string `json:"cartl_number" binding:"required"`        //카르텔번호
	CartNm      string `json:"cartl_name" binding:"required"`          //카르텔명
	CartDestn   string `json:"cartl_desctn" binding:"required"`        //카르텔설명
	NtryApvYn   string `json:"entry_approval_fg" binding:"required"`   //가입승인여부
	CncrnSphrCd string `json:"concern_sphere_code" binding:"required"` //관심분야코드
	CartImgUrl  string `json:"cartl_img_url" binding:"required"`       //카르텔이미지URL
}

// CartNtryApvInfoReq : 카르텔가입승인정보요청
type CartNtryApvInfoReq struct {
	MmbNo     string `json:"member_number" binding:"required"`     //회원번호
	CartNo    string `json:"cartl_number" binding:"required"`      //카르텔번호
	NtryApvYn string `json:"entry_approval_fg" binding:"required"` //가입승인여부
}

// CartNtryApvInfoReply : 카르텔가입승인정보회신
type CartNtryApvInfoReply struct {
	NtryApvChgYn      string `json:"entry_approval_chg_fg"`                   //가입승인변경여부
	NtryApvChgCnfmMsg string `json:"entry_approval_chg_confirmation_message"` //가입승인변경확인메시지
}

// CartSettpInfoReq : 카르텔설정정보요청
type CartSettpInfoReq struct {
	MmbNo  string `json:"member_number" binding:"required"` //회원번호
	CartNo string `json:"cartl_number" binding:"required"`  //카르텔번호
}

// CartSettpInfoReply : 카르텔설정정보회신
type CartSettpInfoReply struct {
	CartImgUrl      string `json:"cartl_img_url" gorm:"column:img_logic_path"`            //카르텔이미지URL
	CartNm          string `json:"cartl_name" gorm:"column:cart_nm"`                      //카르텔명
	CartLvlNm       string `json:"cartl_level_name" gorm:"column:com_cd_nm"`              //카르텔레벨명
	CurMmbCnt       int64  `json:"current_member_count" gorm:"column:cur_mmb_cnt"`        //현재회원수
	CartCncrnSphrCd string `json:"cartl_concern_sphere_code" gorm:"column:cncrn_sphr_cd"` //카르텔관심분야코드
	CartDestn       string `json:"cartl_desctn" gorm:"column:cart_destn"`                 //카르텔설명
	NotiNotcYn      string `json:"notice_note_fg" gorm:"column:noti_notc_yn"`             //공지글알림여부
	ComentNotcYn    string `json:"comment_note_fg" gorm:"column:coment_notc_yn"`          //댓글알림여부
	CartMmbGrdCd    string `json:"cartl_member_grade_code" gorm:"column:cart_mmb_grd_cd"` //카르텔회원등급코드
	UndbosMgntYn    string `json:"undrbos_mangement_fg" gorm:"column:undbos_mgnt_yn"`     //언더보스관리여부
	BrdCreYn        string `json:"board_creation_fg" gorm:"column:brd_cre_yn"`            //게시판생성여부
	MmbMgntYn       string `json:"member_mangement_fg" gorm:"column:mmb_mgnt_yn"`         //회원관리여부
}

// CartAllMmbSrchInfoReq : 카르텔전체회원검색정보요청
type CartAllMmbSrchInfoReq struct {
	MmbNo      string `json:"member_number" binding:"required"` //회원번호
	CartNo     string `json:"cartl_number" binding:"required"`  //카르텔번호
	Srchw      string `json:"srchtext" binding:"omitempty"`     //검색어
	PageNo     int64  `json:"page_number" binding:"required"`   //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`    //페이지당출력레코드수
}

// 카르텔전체회원검색회신 - 카르텔회원목록
type CartMmbList struct {
	MmbNo            string `json:"member_number" gorm:"column:mmb_no"`                   //회원번호
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url" gorm:"column:img_logic_path"` //프로필NFT카드이미지URL
	Nick             string `json:"nickname" gorm:"column:nick"`                          //닉네임
	CartMmbGrdNm     string `json:"cartl_member_grade_name" gorm:"column:com_cd_nm"`      //카르텔회원등급명
}

// CartAllMmbSrchReply : 카르텔전체회원검색회신
type CartAllMmbSrchReply struct {
	CartMmbList      []CartMmbList          `json:"cartl_member_list"`       //카르텔회원목록
	MmbNo            string                 `json:"member_number"`           //회원번호
	ProfNftCrdImgUrl string                 `json:"profle_nft_card_img_url"` //프로필NFT카드이미지URL
	Nick             string                 `json:"nickname"`                //닉네임
	CartMmbGrdNm     string                 `json:"cartl_member_grade_name"` //카르텔회원등급명
	PageInfo         bmlcommon.PageDtlsInfo `json:"page_info"`               //페이지정보
}
