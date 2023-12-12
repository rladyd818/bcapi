package vtg

import "time"

// 투표 시작 종료 시간
type VotStrEndDt struct {
	VotStrdt time.Time `json:"vote_startdt" binding:"required"` //투표시작일
	VotEnddt time.Time `json:"vote_enddate" binding:"required"` //투표종료일
}

// 선택지 등록 정보
type OptoRegInfo struct {
	CartVotRegId string //카르텔회원등급등록Id
	MaxRegSeq    int64  //최대등록순서
}

// 카르텔투표정보
type CartVotInfo struct {
	CartNm   string //카르텔명
	VotTitle string //카르텔투표제목
}

// 카르텔회원등급정보
type CartMmbGrdInfo struct {
	CartMmbGrdRegId string `json:"cartl_member_grade_reg_id"` //카르텔회원등급등록Id
	CartMmbGrdNo    string `json:"cartl_member_grade_number"` //카르텔회원등급번호
}

// 시스템이미지정보
type SysImgInfo struct {
	SysImgRegId      string `json:"system_img_reg_id"`      //시스템이미지등록id
	SysImgNo         string `json:"system_img_number"`      //시스템이미지번호
	SysFileLogicPath string `json:"system_file_logic_path"` //시스템파일논리경로
}

// 투표상태, 종료여부 정보
type VotStEndYnInfo struct {
	VotSt    string
	VotEndYn string
}

// 카르텔투표기본정보등록요청정보 : 투표참여가능권한등급요청목록
type VotPtcnPosbAuthGrdReqList struct {
	CartMmbGrdNo string `json:"cartl_member_grade_number" binding:"required"` //카르텔회원등급번호
}

// CartVotBaseInfoRegReqInfo : 카르텔투표기본정보등록요청정보
type CartVotBaseInfoRegReqInfo struct {
	MmbNo                     string                      `json:"member_number" binding:"required"`                                             //회원번호
	CartNo                    string                      `json:"cartl_number" binding:"required"`                                              //카르텔번호
	CartVotBrdNo              string                      `json:"cartl_vote_board_number" binding:"required"`                                   //카르텔투표게시판번호
	VotImgUrl                 string                      `json:"vote_img_url" binding:"required"`                                              //투표썸네일이미지url
	VotTitle                  string                      `json:"vote_title" binding:"required"`                                                //투표제목
	VotCtt                    string                      `json:"vote_contents" binding:"required"`                                             //투표내용
	VotStrdt                  string                      `json:"vote_startdt" binding:"required"`                                              //투표시작일
	VotEnddt                  string                      `json:"vote_enddate" binding:"required"`                                              //투표종료일
	VotPtcnPosbAuthGrdReqList []VotPtcnPosbAuthGrdReqList `json:"vote_participation_possible_authority_grade_request_list" binding:"omitempty"` //투표참여가능권한등급요청목록
	//NftHoldMmbVotPtcnAuthYn   string                      `json:"nft_holding_member_vote_participation_authority_fg" binding:"required"`        //nft보유멤버투표참여권한여부
	PlrtyChoYn      string `json:"plulity_choice_fg" binding:"required"`        //복수선택여부
	ComentWrtgYn    string `json:"comment_writing_fg" binding:"required"`       //댓글작성여부
	AnnymVotYn      string `json:"anoyms_vote_fg" binding:"required"`           //익명투표여부
	VotPrtprtMarkCd string `json:"vote_partprate_mark_code" binding:"required"` //투표참여율표기코드
}

// CartVotBaseInfoRegReply : 카르텔투표기본정보등록회신
type CartVotBaseInfoRegReply struct {
	CartVotNo string `json:"cartl_vote_number"` //카르텔투표번호
}

// CartVotBaseInfoReq : 카르텔투표기본정보요청
type CartVotBaseInfoReq struct {
	MmbNo        string `json:"member_number" binding:"required"`           //회원번호
	CartNo       string `json:"cartl_number" binding:"required"`            //카르텔번호
	CartVotBrdNo string `json:"cartl_vote_board_number" binding:"required"` //카르텔투표게시판번호
	CartVotNo    string `json:"cartl_vote_number" binding:"required"`       //카르텔투표번호
}

// 카르텔투표기본정보회신 : 카르텔투표기본정보
type CartVotBaseInfo4CartVotBaseInfoReply struct {
	CartVotNo   string `json:"cartl_vote_number"`     //카르텔투표번호
	VotTitle    string `json:"vote_title"`            //투표제목
	VotCtt      string `json:"vote_contents"`         //투표내용
	VotStrdt    string `json:"vote_startdt"`          //투표시작일
	VotEnddt    string `json:"vote_enddate"`          //투표종료일
	CartVotStCd string `json:"cartl_vote_state_code"` //카르텔투표상태코드
	//NftHoldMmbVotPtcnAuthYn string `json:"nft_holding_member_vote_participation_authority_fg"` //nft보유멤버투표참여권한여부
	PlrtyChoYn      string `json:"plulity_choice_fg"`        //복수선택여부
	ComentWrtgYn    string `json:"comment_writing_fg"`       //댓글작성여부
	AnnymVotYn      string `json:"anoyms_vote_fg"`           //익명투표여부
	VotPrtprtMarkCd string `json:"vote_partprate_mark_code"` //투표참여율표기코드
}

// 카르텔투표기본정보회신 : 투표참여권한등급목록
type VotPtcnPosbAuthGrdList struct {
	VotPtcnPosbYn string `json:"vote_participation_possible_fg"` //투표참여가능여부
	CartMmbGrdNm  string `json:"cartl_member_grade_name"`        //카르텔회원등급명
	CartMmbGrdNo  string `json:"cartl_member_grade_number"`      //카르텔회원등급번호
}

// 투표썸네일이지url : 투표썸네일이미지분할목록
type VotThumnImgPatList struct {
	VotThumnImgIdx string `json:"vote_thumbnail_img_indexnumber"` //투표썸네일이미지순번
	VotThumnImgUrl string `json:"vote_thumbnail_img_url"`         //투표썸네일이미지url
}

// 카르텔투표기본정보회신 : 투표썸네일이미지url
type VotOrgImg struct {
	ImgResolCd   string `json:"img_resolu_code"`       //이미지해상도코드
	VotOrgImgUrl string `json:"vote_original_img_url"` //투표원본이미지url
}

// 카르텔투표기본정보회신 : 투표썸네일이미지url
type VotThumnImg struct {
	ImgResolCd         string               `json:"img_resolu_code"`                 //이미지해상도코드
	ImgPatCnt          int64                `json:"img_partial_count"`               //이미지분할수
	VotThumnImgPatList []VotThumnImgPatList `json:"vote_thumbnail_img_partial_list"` //투표썸네일이미지분할목록
}

// CartVotBaseInfoReply : 카르텔투표기본정보회신
type CartVotBaseInfoReply struct {
	CartVotBaseInfo        CartVotBaseInfo4CartVotBaseInfoReply `json:"cartl_vote_base_info"`                             //카르텔투표기본정보
	VotOrgImg              VotOrgImg                            `json:"vote_original_img"`                                //투표원본이미지
	VotThumnImg            VotThumnImg                          `json:"vote_thumbnail_img"`                               //투표썸네일이미지
	VotPtcnPosbAuthGrdList []VotPtcnPosbAuthGrdList             `json:"vote_participation_possible_authority_grade_list"` //투표참여가능권한등급목록\
}

// PrgrCartVotChgReqInfo : 진행카르텔투표수정요청정보
type PrgrCartVotChgReqInfo struct {
	MmbNo        string `json:"member_number" binding:"required"`           //회원번호
	CartNo       string `json:"cartl_number" binding:"required"`            //카르텔번호
	CartVotBrdNo string `json:"cartl_vote_board_number" binding:"required"` //카르텔투표게시판번호
	CartVotNo    string `json:"cartl_vote_number" binding:"required"`       //카르텔투표번호
	VotImgUrl    string `json:"vote_img_url" binding:"omitempty"`           //투표이미지url
	VotTitle     string `json:"vote_title" binding:"required"`              //투표제목
	VotCtt       string `json:"vote_contents" binding:"required"`           //투표내용
}

// TmpRsvCartVotChgReqInfo : 임시예약카르텔투표수정요청정보
type TmpRsvCartVotChgReqInfo struct {
	MmbNo                     string                      `json:"member_number" binding:"required"`                                             //회원번호
	CartNo                    string                      `json:"cartl_number" binding:"required"`                                              //카르텔번호
	CartVotBrdNo              string                      `json:"cartl_vote_board_number" binding:"required"`                                   //카르텔투표게시판번호
	CartVotNo                 string                      `json:"cartl_vote_number" binding:"required"`                                         //카르텔투표번호
	VotImgUrl                 string                      `json:"vote_img_url" binding:"omitempty"`                                             //투표이미지url
	VotTitle                  string                      `json:"vote_title" binding:"required"`                                                //투표제목
	VotCtt                    string                      `json:"vote_contents" binding:"required"`                                             //투표내용
	VotStrdt                  string                      `json:"vote_startdt" binding:"required"`                                              //투표시작일
	VotEnddt                  string                      `json:"vote_enddate" binding:"required"`                                              //투표종료일
	VotPtcnPosbAuthGrdReqList []VotPtcnPosbAuthGrdReqList `json:"vote_participation_possible_authority_grade_request_list" binding:"omitempty"` //투표참여가능권한등급요청목록
	//NftHoldMmbVotPtcnAuthYn string `json:"nft_holding_member_vote_participation_authority_fg" binding:"required"` //nft보유멤버투표참여권한여부
	PlrtyChoYn      string `json:"plulity_choice_fg" binding:"required"`        //복수선택여부
	ComentWrtgYn    string `json:"comment_writing_fg" binding:"required"`       //댓글작성여부
	AnnymVotYn      string `json:"anoyms_vote_fg" binding:"required"`           //익명투표여부
	VotPrtprtMarkCd string `json:"vote_partprate_mark_code" binding:"required"` //투표참여율표기코드
}

// 카르텔투표선택지등록요청정보 : 선택지소셜요청목록
type OptoSocReqList struct {
	SysImgNo string `json:"system_img_number" binding:"omitempty"` //시스템이미지번호
	LnkUrl   string `json:"lnk_url" binding:"omitempty"`           //링크URL
}

// CartVotOptoRegReqInfo : 카르텔투표선택지등록요청정보
type CartVotOptoRegReqInfo struct {
	MmbNo          string           `json:"member_number" binding:"required"`               //회원번호
	CartNo         string           `json:"cartl_number" binding:"required"`                //카르텔번호
	CartVotBrdNo   string           `json:"cartl_vote_board_number" binding:"required"`     //카르텔투표게시판번호
	CartVotNo      string           `json:"cartl_vote_number" binding:"required"`           //카르텔투표번호
	OptoImgUrl     string           `json:"optiop_img_url" binding:"omitempty"`             //선택지이미지url
	OptoTitle      string           `json:"optiop_title" binding:"omitempty"`               //선택지제목
	OptoInfoUseYn  string           `json:"optiop_info_use_fg" binding:"required"`          //선택지정보사용여부
	OptoCtt        string           `json:"optiop_contents" binding:"omitempty"`            //선택지내용
	OptoApndFileCd string           `json:"optiop_appendix_file_code" binding:"omitempty"`  //선택지첨부파일코드
	ApndUrl        string           `json:"appendix_url" binding:"omitempty"`               //첨부url
	OptoSocReqList []OptoSocReqList `json:"optiop_social_request_list" binding:"omitempty"` //선택지소셜목록
}

// CartVotOptoListReqInfo : 카르텔투표선택지목록요청
type CartVotOptoListReqInfo struct {
	MmbNo        string `json:"member_number" binding:"required"`           //회원번호
	CartNo       string `json:"cartl_number" binding:"required"`            //카르텔번호
	CartVotBrdNo string `json:"cartl_vote_board_number" binding:"required"` //카르텔투표게시판번호
	CartVotNo    string `json:"cartl_vote_number" binding:"required"`       //카르텔투표번호
}

// 투표선택지이미지 : 선택지썸네일이미지분할목록
type OptoThumnImgPatList struct {
	OptoImgIdx      string `json:"optiop_img_indexnumber"`   //선택지이미지순번
	OptoThumnImgUrl string `json:"optiop_thumbnail_img_url"` //선택지썸네일이미지url
}

// 카르텔투표선택지목록 :선택지썸네일이미지
type OptoThumnImg struct {
	ImgResolCd          string                `json:"img_resolu_code"`         //이미지해상도코드
	ImgPatCnt           int64                 `json:"img_partial_count"`       //이미지분할수
	OptoThumnImgPatList []OptoThumnImgPatList `json:"optiop_img_partial_list"` //선택지썸네일이미지분할목록
}

// 카르텔투표선택지목록 :선택지원본이미지
type OptoOrgImg struct {
	ImgResolCd    string `json:"img_resolu_code"`                                 //이미지해상도코드
	OptoOrgImgUrl string `json:"optiop_original_img_url" gorm:"opto_org_img_url"` //선택지원본이미지url
}

// 카르텔투표선택지목록회신 : 카르텔투표선택지관리목록
type CartVotOptoMgntList struct {
	CartVotOptoNo string       `json:"cartl_vote_optiop_number" gorm:"column:cart_vot_opto_no"` //카르텔투표선택지번호
	OptoTitle     string       `json:"optiop_title" gorm:"column:opto_title"`                   //선택지제목
	SrtSeq        int64        `json:"sort_seqen" gorm:"column:srt_seq"`                        //정렬순서
	OptoOrgImg    OptoOrgImg   `json:"optiop_original_img" gorm:"-"`                            //선택지원본이미지
	OptoThumnImg  OptoThumnImg `json:"optiop_thumbnail_img" gorm:"-"`                           //선택지썸네일이미지
}

// CartVotOptoListReply : 카르텔투표선택지목록회신
type CartVotOptoListReply struct {
	CartVotOptoMgntList []CartVotOptoMgntList `json:"cartl_vote_optiop_mangement_list"` //카르텔투표선택지목록
}

// CartVotOptoInfoReq : 카르텔투표선택지정보요청
type CartVotOptoInfoReq struct {
	MmbNo         string `json:"member_number" binding:"required"`            //회원번호
	CartNo        string `json:"cartl_number" binding:"required"`             //카르텔번호
	CartVotNo     string `json:"cartl_vote_number" binding:"required"`        //카르텔투표번호
	CartVotOptoNo string `json:"cartl_vote_optiop_number" binding:"required"` //카르텔투표선택지번호
}

// 선택지파일이미지 : 선택지파일이미지분할목록
type OptoFileThumnImgPatList struct {
	OptoFileThumnImgIdx string `json:"optiop_file_img_indexnumber"`   //선택지파일썸네일이미지순일
	OptoFileThumnImgUrl string `json:"optiop_file_thumbnail_img_url"` //선택지파일썸네일이미지url
}

// 카르텔투표선택지정보회신 :선택지파일원본이미지
type OptoFileOrigImg struct {
	ImgResolCd    string `json:"img_resolu_code"`         //이미지해상도코드
	OptoOrgImgUrl string `json:"optiop_original_img_url"` //선택지원본이미지url
}

// 카르텔투표선택지정보회신 :선택지파일썸네일이미지
type OptoFileThumnImg struct {
	ImgResolCd              string                    `json:"img_resolu_code"`         //이미지해상도코드
	ImgPatCnt               int64                     `json:"img_partial_count"`       //이미지분할수
	OptoFileThumnImgPatList []OptoFileThumnImgPatList `json:"optiop_img_partial_list"` //선택지파일썸네일이미지분할목록
}

// 카르텔투표선택지정보회신 : 선택지소셜정보목록
type OptoSocInfoList struct {
	SrtSeq    int64  `json:"sort_seqen"`        //정렬순서
	SysImgUrl string `json:"system_img_url"`    //시스템이미지url
	SysImgNo  string `json:"system_img_number"` //시스템이미지번호
	SysImgNm  string `json:"system_img_name"`   //시스템이미지명
	LnkUrl    string `json:"lnk_url"`           //링크URL
}

// CartVotOptoInfoReply : 카르텔투표선택지정보회신
type CartVotOptoInfoReply struct {
	CartVotOptoNo    string            `json:"cartl_vote_optiop_number"`            //카르텔투표선택지번호
	OptoThumnImg     OptoThumnImg      `json:"optiop_thumbnail_img" gorm:"-"`       //선택지썸네일이미지
	OptoTitle        string            `json:"optiop_title"`                        //선택지제목
	OptoCttUseYn     string            `json:"optiop_contents_use_fg"`              //선택지내용사용여부
	OptoCtt          string            `json:"optiop_contents"`                     //선택지내용
	OptoApndFileCd   string            `json:"optiop_appendix_file_code"`           //선택지첨부파일코드
	OptoFileUrl      string            `json:"optiop_file_url"`                     //선택지파일url
	OptoFileThumnImg OptoFileThumnImg  `json:"optiop_file_thumbnail_img" gorm:"-"'` //선택지파일썸네일이미지
	OptoSocInfoList  []OptoSocInfoList `json:"optiop_social_info_list" gorm:"-"`    //선택지소셜정보목록
}

// CartVotOptoInfoReply : 카르텔투표선택지정보
type CartVotOptoInfo struct {
	CartVotOptoNo  string `json:"cartl_vote_optiop_number"`  //카르텔투표선택지번호
	OptoTitle      string `json:"optiop_title"`              //선택지제목
	OptoCttUseYn   string `json:"optiop_contents_use_fg"`    //선택지내용사용여부
	OptoCtt        string `json:"optiop_contents"`           //선택지내용
	OptoApndFileCd string `json:"optiop_appendix_file_code"` //선택지첨부파일코드
	OptoFileUrl    string `json:"optiop_file_url"`           //선택지파일url
}

// PrgrCartVotOptoChgReqInfo : 진행카르텔투표선택지수정요청정보
type PrgrCartVotOptoChgReqInfo struct {
	MmbNo          string           `json:"member_number" binding:"required"`               //회원번호
	CartNo         string           `json:"cartl_number" binding:"required"`                //카르텔번호
	CartVotNo      string           `json:"cartl_vote_number" binding:"required"`           //카르텔투표번호
	CartVotOptoNo  string           `json:"cartl_vote_optiop_number" binding:"required"`    //카르텔투표선택지번호
	OptoImgUrl     string           `json:"optiop_img_url" binding:"omitempty"`             //선택지이미지url
	OptoInfoUseYn  string           `json:"optiop_info_use_fg" binding:"required"`          //선택지정보사용여부
	OptoCtt        string           `json:"optiop_contents" binding:"omitempty"`            //선택지내용
	OptoApndFileCd string           `json:"optiop_appendix_file_code" binding:"omitempty"`  //선택지첨부파일코드
	ApndUrl        string           `json:"appendix_url" binding:"omitempty"`               //첨부url
	OptoSocReqList []OptoSocReqList `json:"optiop_social_request_list" binding:"omitempty"` //선택지소셜요청목록
}

// TmpRsvCartVotOptoChgReqInfo : 임시예약카르텔투표선택지수정요청정보
type TmpRsvCartVotOptoChgReqInfo struct {
	MmbNo          string           `json:"member_number" binding:"required"`               //회원번호
	CartNo         string           `json:"cartl_number" binding:"required"`                //카르텔번호
	CartVotNo      string           `json:"cartl_vote_number" binding:"required"`           //카르텔투표번호
	CartVotOptoNo  string           `json:"cartl_vote_optiop_number" binding:"required"`    //카르텔투표선택지번호
	OptoImgUrl     string           `json:"optiop_img_url" binding:"omitempty"`             //선택지이미지url
	OptoTitle      string           `json:"optiop_title" binding:"required"`                //선택지제목
	OptoInfoUseYn  string           `json:"optiop_info_use_fg" binding:"required"`          //선택지정보사용여부
	OptoCtt        string           `json:"optiop_contents" binding:"omitempty"`            //선택지내용
	OptoApndFileCd string           `json:"optiop_appendix_file_code" binding:"omitempty"`  //선택지첨부파일코드
	ApndUrl        string           `json:"appendix_url" binding:"omitempty"`               //첨부url
	OptoSocReqList []OptoSocReqList `json:"optiop_social_request_list" binding:"omitempty"` //선택지소셜요청목록
}

// CartVotOptoDelReqInfo : 카르텔투표선택지삭제요청정보
type CartVotOptoDelReqInfo struct {
	MmbNo         string `json:"member_number" binding:"required"`            //회원번호
	CartNo        string `json:"cartl_number" binding:"required"`             //카르텔번호
	CartVotNo     string `json:"cartl_vote_number" binding:"required"`        //카르텔투표번호
	CartVotOptoNo string `json:"cartl_vote_optiop_number" binding:"required"` //카르텔투표선택지번호
}

// 카르텔투표임시저장등록요청정보 : 카르텔투표선택지순서목록
type CartVotOptoSeqList struct {
	CartVotOptoNo string `json:"cartl_vote_optiop_number" binding:"required"` //카르텔투표선택지번호
	SrtSeq        int64  `json:"sort_seqen" binding:"required"`               //정렬순서
}

// CartVotTmpSaveRegReqInfo : 카르텔투표임시저장등록요청정보
type CartVotTmpSaveRegReqInfo struct {
	MmbNo              string               `json:"member_number" binding:"required"`                 //회원번호
	CartNo             string               `json:"cartl_number" binding:"required"`                  //카르텔번호
	CartVotNo          string               `json:"cartl_vote_number" binding:"required"`             //카르텔투표번호
	CartVotStCd        string               `json:"cartl_vote_state_code" binding:"required"`         //카르텔투표상태코드
	CartVotOptoSeqList []CartVotOptoSeqList `json:"cartl_vote_optiop_seqen_list" binding:"omitempty"` //카르텔투표선택지순서목록
}

// 진행, 종료 임시저장, 예약 : 회카르텔투표목록
type CartVotList struct {
	CartVotNo     string      `json:"cartl_vote_number"`           //카르텔투표번호
	CartVotStCd   string      `json:"cartl_vote_state_code"`       //카르텔투표상태코드
	CartVotStCdNm string      `json:"cartl_vote_state_code_name"`  //카르텔투표상태코드명
	VotOrgImg     VotOrgImg   `json:"vote_original_img" gorm:"-"`  //투표원본이미지
	VotThumnImg   VotThumnImg `json:"vote_thumbnail_img" gorm:"-"` //투표썸네일이미지
	VotTitle      string      `json:"vote_title"`                  //투표제목
	VotStrdt      string      `json:"vote_startdt"`                //투표시작일
	VotEnddt      string      `json:"vote_enddate"`                //투표종료일
	VotPtcnCnt    int64       `json:"vote_participation_count"`    //투표참여수
	ChgPosbYn     string      `json:"change_possible_fg"`          //수정가능여부
}

// CartVotMgntPrgrListReq : 카르텔투표관리진행목록요청
type CartVotMgntPrgrListReq struct {
	MmbNo        string `json:"member_number" binding:"required"`           //회원번호
	CartNo       string `json:"cartl_number" binding:"required"`            //카르텔번호
	CartVotBrdNo string `json:"cartl_vote_board_number" binding:"required"` //카르텔투표게시판번호
	PageNo       int64  `json:"page_number" binding:"required"`             //페이지번호
	Pagerecnum   int64  `json:"pagerecnum" binding:"required"`              //페이지당출력레코드수
}

// CartVotMgntPrgrListReply : 카르텔투표관리진행목록회신
type CartVotMgntPrgrListReply struct {
	CartVotList []CartVotList `json:"cartl_vote_list"` //카르텔투표목록
}

// CartVotMgntRsvListReq : 카르텔투표관리예약목록요청
type CartVotMgntRsvListReq struct {
	MmbNo        string `json:"member_number" binding:"required"`           //회원번호
	CartNo       string `json:"cartl_number" binding:"required"`            //카르텔번호
	CartVotBrdNo string `json:"cartl_vote_board_number" binding:"required"` //카르텔투표게시판번호
	PageNo       int64  `json:"page_number" binding:"required"`             //페이지번호
	Pagerecnum   int64  `json:"pagerecnum" binding:"required"`              //페이지당출력레코드수
}

// CartVotMgntRsvListReply : 카르텔투표관리예약목록회신
type CartVotMgntRsvListReply struct {
	CartVotList []CartVotList `json:"cartl_vote_list"` //카르텔투표목록
}

// CartVotMgntEndListReq : 카르텔투표관리종료목록요청
type CartVotMgntEndListReq struct {
	MmbNo        string `json:"member_number" binding:"required"`           //회원번호
	CartNo       string `json:"cartl_number" binding:"required"`            //카르텔번호
	CartVotBrdNo string `json:"cartl_vote_board_number" binding:"required"` //카르텔투표게시판번호
	PageNo       int64  `json:"page_number" binding:"required"`             //페이지번호
	Pagerecnum   int64  `json:"pagerecnum" binding:"required"`              //페이지당출력레코드수
}

// CartVotMgntEndListReply : 카르텔투표관리종료목록회신
type CartVotMgntEndListReply struct {
	CartVotList []CartVotList `json:"cartl_vote_list"` //카르텔투표목록
}

// CartVotMgntTmpListReq : 카르텔투표관리임시목록요청
type CartVotMgntTmpListReq struct {
	MmbNo        string `json:"member_number" binding:"required"`           //회원번호
	CartNo       string `json:"cartl_number" binding:"required"`            //카르텔번호
	CartVotBrdNo string `json:"cartl_vote_board_number" binding:"required"` //카르텔투표게시판번호
	PageNo       int64  `json:"page_number" binding:"required"`             //페이지번호
	Pagerecnum   int64  `json:"pagerecnum" binding:"required"`              //페이지당출력레코드수
}

// CartVotMgntTmpListReply : 카르텔투표관리임시목록회신
type CartVotMgntTmpListReply struct {
	CartVotList []CartVotList `json:"cartl_vote_list"` //카르텔투표목록
}

// CartVotEndReqInfo : 카르텔투표종료요청정보
type CartVotEndReqInfo struct {
	MmbNo        string `json:"member_number" binding:"required"`           //회원번호
	CartNo       string `json:"cartl_number" binding:"required"`            //카르텔번호
	CartVotBrdNo string `json:"cartl_vote_board_number" binding:"required"` //카르텔투표게시판번호
	CartVotNo    string `json:"cartl_vote_number"`                          //카르텔투표번호
}

// CartVotDelReqInfo : 카르텔투표삭제요청정보
type CartVotDelReqInfo struct {
	MmbNo        string `json:"member_number" binding:"required"`           //회원번호
	CartNo       string `json:"cartl_number" binding:"required"`            //카르텔번호
	CartVotBrdNo string `json:"cartl_vote_board_number" binding:"required"` //카르텔투표게시판번호
	CartVotNo    string `json:"cartl_vote_number"`                          //카르텔투표번호
}

// CartVotXpsHidSettpReqInfo : 카르텔투표노출숨김설정요청정보
type CartVotXpsHidSettpReqInfo struct {
	MmbNo        string `json:"member_number" binding:"required"`           //회원번호
	CartNo       string `json:"cartl_number" binding:"required"`            //카르텔번호
	CartVotBrdNo string `json:"cartl_vote_board_number" binding:"required"` //카르텔투표게시판번호
	CartVotNo    string `json:"cartl_vote_number"`                          //카르텔투표번호
	CartVotStCd  string `json:"cartl_vote_state_code"`                      //카르텔투표상태코드
}

// CartVotOptoIdxChgReqInfo : 카르텔투표선택지순번수정요청정보
type CartVotOptoIdxChgReqInfo struct {
	MmbNo              string               `json:"member_number" binding:"required"`                 //회원번호
	CartNo             string               `json:"cartl_number" binding:"required"`                  //카르텔번호
	CartVotBrdNo       string               `json:"cartl_vote_board_number" binding:"required"`       //카르텔투표게시판번호
	CartVotNo          string               `json:"cartl_vote_number" binding:"required"`             //카르텔투표번호
	CartVotOptoSeqList []CartVotOptoSeqList `json:"cartl_vote_optiop_seqen_list" binding:"omitempty"` //카르텔투표선택지순서목록
}
