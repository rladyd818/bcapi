package common

import (
	"time"

	"gorm.io/gorm"
)

// MmbNtryCartPostListInqReq COM-02-007	회원 가입 카르텔 게시물 목록 조회
type MmbNtryCartPostListInqReq struct {
	MmbNo      string `json:"member_number" binding:"required"` //회원번호
	CartNo     string `json:"cartl_number" binding:"required"`  //카르텔번호
	PageNo     int64  `json:"page_number" binding:"required"`   //페이지번호
	Pagerecnum int64  `json:"pagerecnum" binding:"required"`    //페이지당출력레코드수
}
type MmbNtryCartPostListInqReply struct {
	PostList []PostListForMmbNtryCartPostListInqReq `json:"post_list"` //게시물목록
}

// PostListForMmbNtryCartPostListInqReq 게시물목록
type PostListForMmbNtryCartPostListInqReq struct {
	BrdTypCd         string                                     `json:"board_type_code"`         //게시판유형코드
	BrdNo            string                                     `json:"board_number"`            //게시판번호
	BltnNo           string                                     `json:"bulletin_number"`         //게시번호
	MmbNo            string                                     `json:"member_number"`           //회원번호
	BlkMmbYn         string                                     `json:"blok_member_fg"`          //차단회원여부
	ProfNftCrdImgUrl string                                     `json:"profle_nft_card_img_url"` //프로필NFT카드이미지URL
	Nick             string                                     `json:"nickname"`                //닉네임
	Ctt              string                                     `json:"contents"`                //내용
	FileApndYn       string                                     `json:"file_appendix_fg"`        //파일첨부여부
	SymptyIconCd     string                                     `json:"sympaty_icon_code"`       //공감아이콘코드
	SymptyCnt        int64                                      `json:"sympaty_count"`           //공감수
	ComentCnt        int64                                      `json:"comment_count"`           //댓글수
	Regdt            string                                     `json:"registdate"`              //등록일
	PostFileList     []PostFileListForMmbNtryCartPostListInqReq `json:"post_file_list"`          //게시물파일목록
}

// PostFileListForMmbNtryCartPostListInqReq 게시물파일목록
type PostFileListForMmbNtryCartPostListInqReq struct {
	ApndFileDvCd string `json:"appendix_file_div_code"` //첨부파일구분코드
	FileUrl      string `json:"file_url"`               //파일URL
}

// PostForMmbNtryCartPostListInqReq 게시물
type PostForMmbNtryCartPostListInqReq struct {
	BrdTypCd         string `json:"board_type_code"`         //게시판유형코드
	BrdNo            string `json:"board_number"`            //게시판번호
	BltnNo           string `json:"bulletin_number"`         //게시번호
	MmbNo            string `json:"member_number"`           //회원번호
	BlkMmbYn         string `json:"blok_member_fg"`          //차단회원여부
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url"` //프로필NFT카드이미지URL
	Nick             string `json:"nickname"`                //닉네임
	Ctt              string `json:"contents"`                //내용
	FileApndYn       string `json:"file_appendix_fg"`        //파일첨부여부
	SymptyIconCd     string `json:"sympaty_icon_code"`       //공감아이콘코드
	SymptyCnt        int64  `json:"sympaty_count"`           //공감수
	ComentCnt        int64  `json:"comment_count"`           //댓글수
	Regdt            string `json:"registdate"`              //등록일
}

// PostNFilesForMmbNtryCartPostListInqReq 게시물목록
type PostNFilesForMmbNtryCartPostListInqReq struct {
	BrdTypCd         string `json:"board_type_code"`         //게시판유형코드
	BrdNo            string `json:"board_number"`            //게시판번호
	BltnNo           string `json:"bulletin_number"`         //게시번호
	MmbNo            string `json:"member_number"`           //회원번호
	BlkMmbYn         string `json:"blok_member_fg"`          //차단회원여부
	ProfNftCrdImgUrl string `json:"profle_nft_card_img_url"` //프로필NFT카드이미지URL
	Nick             string `json:"nickname"`                //닉네임
	Ctt              string `json:"contents"`                //내용
	FileApndYn       string `json:"file_appendix_fg"`        //파일첨부여부
	SymptyIconCd     string `json:"sympaty_icon_code"`       //공감아이콘코드
	SymptyCnt        int64  `json:"sympaty_count"`           //공감수
	ComentCnt        int64  `json:"comment_count"`           //댓글수
	Regdt            string `json:"registdate"`              //등록일
	ApndFileDvCd     string `json:"appendix_file_div_code"`  //첨부파일구분코드
	FileUrl          string `json:"file_url"`                //파일URL
	FileTotal        int    // 파일의 총 개수
	FileSeq          int    // 파일 순번
}

// PushBaseInfo push 발송을 위한 기본 데이터 구조
type PushBaseInfo struct {
	PushMmbInfo
	Db    *gorm.DB
	Data  interface{}
	Title string
	Ctt   string
}

// PushMmbInfo 전달할 대상의 회원번호, 회원등록번호, push id 중 하나만 있으면 push 가능
type PushMmbInfo struct {
	MmbNo    string
	MmbRegId string
	Nick     string
	// 아래 디바이스 관련 정보는 SendPush 에서 사용. 알림을 보내기 위한 파라미터에서는 채워서 보낼 필요 없고, 알림 보내기 직전 디바이스 조회할 때 채워짐.
	MbleOsCd string
	PushId   string
}

// ParamPushNewPost 새글 작성시 친구에게 보내는 알림을 위한 파라미터
type ParamPushNewPost struct {
	Sender    PushMmbInfo
	Db        *gorm.DB
	SrvrTime  time.Time
	CartNo    string
	BrdNo     string
	BltnNo    string
	CartNm    string
	BrdNm     string
	PostTitle string
}

// ParamPushNewComent 새 댓글 작성시 글 작성자에게 보내는 알림을 위한 파라미터
type ParamPushNewComent struct {
	PushMmbInfo
	Db       *gorm.DB
	CartNo   string
	BrdNo    string
	BltnNo   string
	ComentNo string
}

// ReceiverInfoForPushNewPost 새글 작성시 보낼 알림의 대상과 그의 친구
type ReceiverInfoForPushNewPost struct {
	ReceiverPushId   string // 보낼 대상의 push id
	ReceiverMbleOsCd string // 보낼 대상의 OS 구분 코드
	ReceiverMmbRegId string // 보낼 대상의 회원등록아이디
	SenderNick       string // 보내는 사람의 닉네임
}

// SendDataForPushNewNoticemttrs 새 공지글 작성시 보낼 카르텔 회원
type SendDataForPushNewNoticemttrs struct {
	ReceiverPushId   string    // 보낼 대상의 push id
	ReceiverMbleOsCd string    // 보낼 대상의 OS 구분 코드
	ReceiverMmbRegId string    // 보낼 대상의 회원등록아이디
	PostTitle        string    // 공지글의 제목
	PostRegdt        time.Time // 공지글의 작성일
}

// SendDataForPushNewComent 새 댓글 작성시 보낼 알림의 대상과 그의 친구
type SendDataForPushNewComent struct {
	ReceiverPushId   string // 보낼 대상의 push id
	ReceiverMbleOsCd string // 보낼 대상의 OS 구분 코드
	ReceiverMmbRegId string // 보낼 대상의 회원등록아이디
	SenderNick       string // 보내는 사람의 닉네임
	CartNm           string // 카르텔명
	BrdNm            string // 게시판명
	Title            string // 게시물 제목명
}
