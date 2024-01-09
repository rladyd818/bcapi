package shtp

import (
	bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	"time"
)

// ShtplBrdRegReq SHTP-01-001 숏플 게시판 등록 요청
type ShtplBrdRegReq struct {
	MmbNo     string `json:"member_number" binding:"required"`     // 회원번호
	CartNo    string `json:"cartl_number" binding:"required"`      // 카르텔번호
	BrdNm     string `json:"board_name" binding:"required"`        // 게시판명
	BrdRlseYn string `json:"board_release_fg" binding:"omitempty"` // 게시판공개여부
}
type ShtplBrdRegReply struct {
	CartMmbGrdChgInfo bmlmafiacart.CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` // 카르텔회원등급변경정보
}

// ShtplPostRegReq SHTP-02-001 숏플 게시물 등록 요청
type ShtplPostRegReq struct {
	MmbNo             string                                                `json:"member_number" binding:"required"`          // 회원번호
	CartNo            string                                                `json:"cartl_number" binding:"required"`           // 카르텔번호
	BrdNo             string                                                `json:"board_number" binding:"required"`           // 게시판번호
	PostCtt           string                                                `json:"post_contents" binding:"required"`          // 게시물내용
	PostFileList      []bmlmafiacart.PostFileList4ShtplBltnAtclListInqReply `json:"post_file_list" binding:"omitempty"`        // 게시물파일목록
	StrmVideoFileList []StrmVideoFileList4ShtplPostRegReq                   `json:"stremg_video_file_list" binding:"required"` // 스트리밍동영상파일목록
}
type ShtplPostRegReqV101 struct {
	MmbNo             string                                                `json:"member_number" binding:"required"`          // 회원번호
	CartNo            string                                                `json:"cartl_number" binding:"required"`           // 카르텔번호
	BrdNo             string                                                `json:"board_number" binding:"required"`           // 게시판번호
	PostCtt           string                                                `json:"post_contents" binding:"required"`          // 게시물내용
	PostFileList      []bmlmafiacart.PostFileList4ShtplBltnAtclListInqReply `json:"post_file_list" binding:"omitempty"`        // 게시물파일목록
	StrmVideoFileList []StrmVideoFileList4ShtplPostRegReqV101               `json:"stremg_video_file_list" binding:"required"` // 스트리밍동영상파일목록
}
type ShtplPostRegReply struct {
	BrdNo             string                                             `json:"board_number"`                // 게시판번호
	BrdTypCd          string                                             `json:"board_type_code"`             // 게시판유형코드
	BltnNo            string                                             `json:"bulletin_number"`             // 게시번호
	StrmVideoFileList []bmlmafiacart.StrmVideoFileList4ShtplPostRegReply `json:"stremg_video_file_list"`      // 스트리밍동영상파일목록
	CartMmbGrdChgInfo bmlmafiacart.CartMmbGrdInfoInqReply                `json:"cartl_member_grade_chg_info"` // 카르텔회원등급변경정보
}
type StrmVideoFileList4ShtplPostRegReq struct {
	StrmVideoFileIdx int64  `json:"stremg_video_file_indexnumber" binding:"required"` // 스트리밍동영상파일순번
	StrmVideoFileNm  string `json:"stremg_video_file_name" binding:"required"`        // 스트리밍동영상파일명
}
type StrmVideoFileList4ShtplPostRegReqV101 struct {
	StrmVideoFileIdx int64                    `json:"stremg_video_file_indexnumber" binding:"required"` // 스트리밍동영상파일순번
	StrmVideoFileNm  string                   `json:"stremg_video_file_name" binding:"required"`        // 스트리밍동영상파일명
	CttMetaData      bmlmafiacart.CttMetaData `json:"contents_meta_data" binding:"required"`            // 콘텐츠메타데이터
}

// ShtplPostChgReq SHTP-02-002 숏플 게시물 수정 요청
type ShtplPostChgReq struct {
	MmbNo        string                                                `json:"member_number" binding:"required"`   // 회원번호
	CartNo       string                                                `json:"cartl_number" binding:"required"`    // 카르텔번호
	BrdNo        string                                                `json:"board_number" binding:"required"`    // 게시판번호
	BltnNo       string                                                `json:"bulletin_number" binding:"required"` // 게시번호
	PostCtt      string                                                `json:"post_contents" binding:"required"`   // 게시물내용
	PostFileList []bmlmafiacart.PostFileList4ShtplBltnAtclListInqReply `json:"post_file_list" binding:"omitempty"` // 게시물파일목록
}
type ShtplPostChgReply = ShtplPostRegReply

// ShtplPostDelReq SHTP-02-003 숏플 게시물 삭제 요청
type ShtplPostDelReq struct {
	MmbNo  string `json:"member_number" binding:"required"`   // 회원번호
	CartNo string `json:"cartl_number" binding:"required"`    // 카르텔번호
	BrdNo  string `json:"board_number" binding:"required"`    // 게시판번호
	BltnNo string `json:"bulletin_number" binding:"required"` // 게시번호
}
type ShtplPostDelReply struct {
	CartMmbGrdChgInfo bmlmafiacart.CartMmbGrdInfoInqReply `json:"cartl_member_grade_chg_info"` // 카르텔회원등급변경정보
}

// ShtplPostComentListInqReq SHTP-03-001 숏플 댓글 목록 조회
type ShtplPostComentListInqReq = bmlmafiacart.PostComentListInqReq
type ShtplPostComentListInqReply struct {
	ComentList        []bmlmafiacart.ComentForPostComentListInq `json:"comment_list"`                // 댓글목록
	CartMmbGrdChgInfo bmlmafiacart.CartMmbGrdInfoInqReply       `json:"cartl_member_grade_chg_info"` // 카르텔회원등급변경정보
}

// ShtplVideoTrnfRsltProcReq SHTP-04-001 숏플 동영상 변환 결과 처리
type ShtplVideoTrnfRsltProcReq struct {
	BaseInfo         // 기본정보
	ErrInfo          // 오류정보
	JobInfo  JobInfo `json:"job_info"` // 작업정보
}

type BaseInfo struct {
	CartNo       string `json:"cartl_number" binding:"omitempty"`        // 카르텔번호
	BrdNo        string `json:"board_number" binding:"omitempty"`        // 게시판번호
	BrdTypCd     string `json:"board_type_code" binding:"omitempty"`     // 게시판유형코드
	BltnNo       string `json:"bulletin_number" binding:"omitempty"`     // 게시번호
	PostFileNo   string `json:"post_file_number" binding:"omitempty"`    // 게시물파일번호
	TrnfFilePath string `json:"transform_file_path" binding:"omitempty"` // 변환파일경로
}

type ErrInfo struct {
	ErrCd   string `json:"error_code" binding:"omitempty"`    // 오류코드
	ErrCaus string `json:"error_cause" binding:"omitempty"`   // 오류원인
	ErrMsg  string `json:"error_message" binding:"omitempty"` // 오류메시지
}

type JobInfo struct {
	Id       string     `json:"id" binding:"omitempty"`            // 작업ID
	St       string     `json:"state" binding:"omitempty"`         // 작업상태
	ErrCd    string     `json:"error_code" binding:"omitempty"`    // 오류코드
	ErrMsg   string     `json:"error_message" binding:"omitempty"` // 오류메시지
	WarnList []WarnInfo `json:"warning_list" binding:"omitempty"`  // 경고목록
}

type WarnInfo struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type ShtplVideoTrnfRsltProcReply struct {
}

// 미디어컨버터 작업 처리로그
type ProcLog struct {
	LogLvl string `json:"log_level" binding:"omitempty"`     // 로그레벨
	LogMsg string `json:"log_message" binding:"omitempty"`   // 로그메시지
	GudMsg string `json:"guide_message" binding:"omitempty"` // 안내메시지
}

// ShtplVideoTrnfLogGathReq SHTP-04-002 숏플 동영상 변환 로그 수집
type ShtplVideoTrnfLogGathReq struct {
	CartNo       string    `json:"cartl_number" binding:"omitempty"`        // 카르텔번호
	BrdNo        string    `json:"board_number" binding:"omitempty"`        // 게시판번호
	BltnNo       string    `json:"bulletin_number" binding:"omitempty"`     // 게시번호
	PostFileNo   string    `json:"post_file_number" binding:"omitempty"`    // 게시물파일번호
	TrnfFilePath string    `json:"transform_file_path" binding:"omitempty"` // 변환파일경로
	JobSt        string    `json:"job_state" binding:"omitempty"`           // 작업상태
	JobId        string    `json:"job_id" binding:"omitempty"`              // 작업id
	ProcLogs     []ProcLog `json:"process_log" binding:"omitempty"`         // 처리로그
}
type ShtplVideoTrnfLogGathReply struct {
}

// ShtplVideoTrnfIdUpdateReq SHTP-04-003 숏플 동영상 변환 ID 업데이트
type ShtplVideoTrnfIdUpdateReq = ShtplVideoTrnfRsltProcReq
type ShtplVideoTrnfIdUpdateReply struct {
}

type ShtplVideoTrnfRsltVo struct {
	CartStCd string `json:"cartl_state_code" gorm:"column:cart_st_cd"` // 카르텔상태코드
	BrdStCd  string `json:"board_state_code" gorm:"column:brd_st_cd"`  // 게시판상태코드
	BrdStNm  string `json:"brd_state_nm"`                              // 게시판상태명

	dbmlmafiacart.CartPost

	PostStNm string `json:"post_state_nm"` // 게시물상태명

	// post_file
	// CartPostRegId string `json:"cartl_post_reg_id" gorm:"primary_key; column:cart_post_reg_id"` // 카르텔게시물등록ID
	RegSeq        int64     `json:"reg_seq" gorm:"primary_key; column:reg_seq"`           // 등록SEQ
	PostFileNo    string    `json:"post_file_number" gorm:"column:post_file_no"`          // 게시물파일번호
	ApndFileDvCd  string    `json:"appendix_file_div_code" gorm:"column:apnd_file_dv_cd"` // 첨부파일구분코드
	ApndFileDvNm  string    `json:"appendix_file_div_nm"`                                 // 첨부파일구분명
	FilePhycPath  string    `json:"file_physl_path" gorm:"column:file_phyc_path"`         // 파일물리경로
	FileLogicPath string    `json:"file_logic_path" gorm:"column:file_logic_path"`        // 파일논리경로
	FileNm        string    `json:"file_name" gorm:"column:file_nm"`                      // 파일명
	FileSz        int64     `json:"file_size" gorm:"column:file_sz"`                      // 파일크기
	TrnfId        string    `json:"transform_id" gorm:"column:trnf_id"`                   // 변환ID
	PfRegdt       time.Time `json:"registdate" gorm:"column:regdt"`                       // 등록일
	PfRegr        string    `json:"regusr" gorm:"column:regr"`                            // 등록자
}
