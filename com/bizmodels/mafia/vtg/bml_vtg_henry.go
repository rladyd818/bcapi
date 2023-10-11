package vtg

// CartVotBrdListInqReq : VTG-01-001 카르텔 투표 게시판 목록 조회
type CartVotBrdListInqReq struct {
	MmbNo  string `json:"member_number" binding:"required"` //회원번호
	CartNo string `json:"cartl_number" binding:"required"`  //카르텔번호
}
type CartVotBrdListInqReply struct {
	MmbGrdCd       string         `json:"member_grade_code"`     //회원등급코드
	CartVotBrdList CartVotBrdList `json:"cartl_vote_board_list"` //카르텔투표게시판목록
}

// CartVotBrdList 카르텔투표게시판목록
type CartVotBrdList struct {
	BrdNo            string `json:"board_number"`              //게시판번호
	BrdNm            string `json:"board_name"`                //게시판명
	BrdSrtSeq        int64  `json:"board_sort_seqen"`          //게시판정렬순서
	AdminAuthSettpYn string `json:"admin_authority_settup_fg"` //운영자권한설정여부
	VotRlseSettpYn   string `json:"vote_release_settup_fg"`    //투표공개설정여부
}

// CartVotBrdRegReq : VTG-01-002 카르텔 투표 게시판 등록
type CartVotBrdRegReq struct {
	MmbNo            string `json:"member_number" binding:"required"`             //회원번호
	CartNo           string `json:"cartl_number" binding:"required"`              //카르텔번호
	CartVotBrdNm     string `json:"cartl_vote_board_name" binding:"required"`     //카르텔투표게시판명
	AdminAuthSettpYn string `json:"admin_authority_settup_fg" binding:"required"` //운영자권한설정여부
	VotRlseSettpYn   string `json:"vote_release_settup_fg" binding:"required"`    //투표공개설정여부
}
type CartVotBrdRegReply struct {
	BrdNo string `json:"board_number"` //게시판번호
}

// CartVotBrdChgReq : VTG-01-003 카르텔 투표 게시판 수정
type CartVotBrdChgReq struct {
	MmbNo            string `json:"member_number" binding:"required"`             //회원번호
	CartNo           string `json:"cartl_number" binding:"required"`              //카르텔번호
	CartVotBrdNo     string `json:"cartl_vote_board_number" binding:"required"`   //카르텔투표게시판번호
	CartVotBrdNm     string `json:"cartl_vote_board_name" binding:"required"`     //카르텔투표게시판명
	AdminAuthSettpYn string `json:"admin_authority_settup_fg" binding:"required"` //운영자권한설정여부
	VotRlseSettpYn   string `json:"vote_release_settup_fg" binding:"required"`    //투표공개설정여부
}
type CartVotBrdChgReply struct {
}

// CartVotBrdDelReq : VTG-01-004 카르텔 투표 게시판 삭제
type CartVotBrdDelReq struct {
	MmbNo        string `json:"member_number" binding:"required"`           //회원번호
	CartNo       string `json:"cartl_number" binding:"required"`            //카르텔번호
	CartVotBrdNo string `json:"cartl_vote_board_number" binding:"required"` //카르텔투표게시판번호
}
type CartVotBrdDelReply struct {
}

// CartVotBrdListChgReq : VTG-01-005 카르텔 투표 게시판 목록 변경
type CartVotBrdListChgReq struct {
	MmbNo               string                              `json:"member_number" binding:"required"`                        //회원번호
	CartNo              string                              `json:"cartl_number" binding:"required"`                         //카르텔번호
	CartVotBrdList      CartVotBrdList4CartVotBrdListChgReq `json:"cartl_vote_board_list" binding:"omitempty"`               //카르텔투표게시판목록
	CartVotDelBrdNoList []string                            `json:"cartl_vote_delete_board_number_list" binding:"omitempty"` //카르텔투표삭제게시판번호목록
}
type CartVotBrdList4CartVotBrdListChgReq struct {
	BrdNo     string `json:"board_number" binding:"required"`     //게시판번호
	BrdSrtSeq int64  `json:"board_sort_seqen" binding:"required"` //게시판정렬순서
}
type CartVotBrdListChgReply struct {
	RqsrCartMmbGrdCd                      string                         `json:"requester_cartl_member_grade_code"` //요청자카르텔회원등급코드
	CartVotBrdList4CartVotBrdListChgReply `json:"cartl_vote_board_list"` //카르텔투표게시판목록
}
type CartVotBrdList4CartVotBrdListChgReply struct {
	BrdNo            string `json:"board_number"`              //게시판번호
	BrdNm            string `json:"board_name"`                //게시판명
	AdminAuthSettpYn string `json:"admin_authority_settup_fg"` //운영자권한설정여부
	VotRlseSettpYn   string `json:"vote_release_settup_fg"`    //투표공개설정여부
}

// CartVotBrdDtlsInqReq : VTG-01-006 카르텔 투표 게시판 상세 조회
type CartVotBrdDtlsInqReq struct {
	MmbNo        string `json:"member_number" binding:"required"`           //회원번호
	CartNo       string `json:"cartl_number" binding:"required"`            //카르텔번호
	CartVotBrdNo string `json:"cartl_vote_board_number" binding:"required"` //카르텔투표게시판번호
}
type CartVotBrdDtlsInqReply struct {
	RqsrCartMmbGrdCd string `json:"requester_cartl_member_grade_code"` //요청자카르텔회원등급코드
	CartVotBrdNm     string `json:"cartl_vote_board_name"`             //카르텔투표게시판명
	AdminAuthSettpYn string `json:"admin_authority_settup_fg"`         //운영자권한설정여부
	VotRlseSettpYn   string `json:"vote_release_settup_fg"`            //투표공개설정여부
}

// CartVotBaseInfoRegReq : VTG-02-001 카르텔 투표 기본 정보 등록
type CartVotBaseInfoRegReq struct {
	MmbNo                   string                                                                        `json:"member_number" binding:"required"`           //회원번호
	CartNo                  string                                                                        `json:"cartl_number" binding:"required"`            //카르텔번호
	CartVotBrdNo            string                                                                        `json:"cartl_vote_board_number" binding:"required"` //카르텔투표게시판번호
	VotThumnImgUrl          string                                                                        `json:"vote_thumbnail_img_url" binding:"required"`  //투표썸네일이미지url
	VotTitle                string                                                                        `json:"vote_title" binding:"required"`              //투표제목
	VotCtt                  string                                                                        `json:"vote_contents" binding:"required"`           //투표내용
	VotStrDtm               string                                                                        `json:"vote_start_daytime" binding:"required"`      //투표시작일시
	VotEndDtm               string                                                                        `json:"vote_end_daytime" binding:"required"`        //투표종료일시
	VotPtcnPosbAuthGrdList  `json:"vote_participation_possible_authority_grade_list" binding:"omitempty"` //투표참여가능권한등급목록
	NftHoldMmbVotPtcnAuthYn string                                                                        `json:"nft_holding_member_vote_participation_authority_fg" binding:"required"` //nft보유멤버투표참여권한여부
	PlrtyChoPosbSettpYn     string                                                                        `json:"plulity_choice_possible_settup_fg" binding:"required"`                  //복수선택가능설정여부
	ComentWrtgPosbSettpYn   string                                                                        `json:"comment_writing_possible_settup_fg" binding:"required"`                 //댓글작성가능설정여부
	AnnymVotPosbSettpYn     string                                                                        `json:"anoyms_vote_possible_settup_fg" binding:"required"`                     //익명투표가능설정여부
	VotPrtprtMarkCd         string                                                                        `json:"vote_partprate_mark_code" binding:"required"`                           //투표참여율표기코드
}
type VotPtcnPosbAuthGrdList struct {
	CartMmbDvCd  string `json:"cartl_member_div_code" binding:"required"`     //카르텔회원구분코드
	CartMmbGrdNo string `json:"cartl_member_grade_number" binding:"required"` //카르텔회원등급번호
}
type CartVotBaseInfoRegReply struct {
	CartVotNo string `json:"cartl_vote_number"` //카르텔투표번호
}

// CartVotTmpSaveReq : VTG-02-002 카르텔 투표 임시 저장
type CartVotTmpSaveReq struct {
	MmbNo           string          `json:"member_number" binding:"required"`           //회원번호
	CartNo          string          `json:"cartl_number" binding:"required"`            //카르텔번호
	CartVotBrdNo    string          `json:"cartl_vote_board_number" binding:"required"` //카르텔투표게시판번호
	CartVotOptoList CartVotOptoList `json:"cartl_vote_optiop_list" binding:"omitempty"` //카르텔투표선택지목록
}
type CartVotOptoList struct {
	SrtSeq        int64    `json:"sort_seqen" binding:"required"`         //정렬순서
	ImgUrl        string   `json:"img_url" binding:"required"`            //이미지url
	Title         string   `json:"title" binding:"required"`              //제목
	OptoInfoUseYn string   `json:"optiop_info_use_fg" binding:"required"` //선택지정보사용여부
	OptoInfo      OptoInfo `json:"optiop_info" binding:"omitempty"`       //선택지정보
}
type OptoInfo struct {
	Ctt            string      `json:"contents" binding:"required"`                  //내용
	OptoApndFileCd string      `json:"optiop_appendix_file_code" binding:"required"` //선택지첨부파일코드
	ApndUrl        string      `json:"appendix_url" binding:"required"`              //첨부url
	OptoSocList    OptoSocList `json:"optiop_social_list" binding:"omitempty"`       //선택지소셜목록
}
type OptoSocList struct {
	SrtSeq   int64  `json:"sort_seqen" binding:"required"`           //정렬순서
	SocSysNo int64  `json:"social_system_number" binding:"required"` //소셜시스템번호
	SocUrl   string `json:"social_url" binding:"required"`           //소셜url
}
type CartVotTmpSaveReply struct {
	CartVotNo string `json:"cartl_vote_number"` //카르텔투표번호
}

// CartVotRegReq : VTG-02-003 카르텔 투표 등록
type CartVotRegReq struct {
	MmbNo           string          `json:"member_number" binding:"required"`           //회원번호
	CartNo          string          `json:"cartl_number" binding:"required"`            //카르텔번호
	CartVotBrdNo    string          `json:"cartl_vote_board_number" binding:"required"` //카르텔투표게시판번호
	CartVotNo       string          `json:"cartl_vote_number" binding:"required"`       //카르텔투표번호
	CartVotOptoList CartVotOptoList `json:"cartl_vote_optiop_list" binding:"omitempty"` //카르텔투표선택지목록
}
type CartVotRegReply struct {
	CartVotNo string `json:"cartl_vote_number"` //카르텔투표번호
}

// CartVotBrdPrgrListInqReq : VTG-03-001 카르텔 투표 게시판 진행 목록 조회
type CartVotBrdPrgrListInqReq struct {
	MmbNo  string `json:"member_number" binding:"required"` //회원번호
	CartNo string `json:"cartl_number" binding:"required"`  //카르텔번호
	BrdNo  string `json:"board_number" binding:"required"`  //게시판번호
}
type CartVotBrdPrgrListInqReply struct {
	CartVotBrdMgntPosbYn string      `json:"cartl_vote_board_mangement_possible_fg"` //카르텔투표게시판관리가능여부
	CartVotList          CartVotList `json:"cartl_vote_list"`                        //카르텔투표목록
}
type CartVotList struct {
	CartVotStCd        string          `json:"cartl_vote_state_code"`                      //카르텔투표상태코드
	VotOrgImgUrl       string          `json:"vote_original_img_url"`                      //투표원본이미지url
	VotThumnImgList    VotThumnImgList `json:"vote_thumbnail_img_list"`                    //투표썸네일이미지목록
	VotTitle           string          `json:"vote_title"`                                 //투표제목
	VotCtt             string          `json:"vote_contents"`                              //투표내용
	VotStrDtm          string          `json:"vote_start_daytime"`                         //투표시작일시
	VotEndDtm          string          `json:"vote_end_daytime"`                           //투표종료일시
	VotPtcnCnt         int64           `json:"vote_participation_count"`                   //투표참여수
	RqsrVotPtcnStNm    string          `json:"requester_vote_participation_state_name"`    //요청자투표참여상태명
	RqsrVotPtcnUablRsn string          `json:"requester_vote_participation_unable_reason"` //요청자투표참여불가사유
}
type VotThumnImgList struct {
	ImgResolCd string `json:"img_resolu_code"` //이미지해상도코드
	ImgUrl     string `json:"img_url"`         //이미지url
	FileNm     string `json:"file_name"`       //파일명
	SrtSeq     int64  `json:"sort_seqen"`      //정렬순서
}

// CartVotBrdEndListInqReq : VTG-03-002 카르텔 투표 게시판 종료 목록 조회
type CartVotBrdEndListInqReq struct {
	MmbNo  string `json:"member_number" binding:"required"` //회원번호
	CartNo string `json:"cartl_number" binding:"required"`  //카르텔번호
	BrdNo  string `json:"board_number" binding:"required"`  //게시판번호
}
type CartVotBrdEndListInqReply struct {
	CartVotBrdMgntPosbYn string      `json:"cartl_vote_board_mangement_possible_fg"` //카르텔투표게시판관리가능여부
	CartVotList          CartVotList `json:"cartl_vote_list"`                        //카르텔투표목록
}

// CartVotInfoInqReq : VTG-03-003 카르텔 투표 정보 조회
type CartVotInfoInqReq struct {
	MmbNo     string `json:"member_number" binding:"required"`     //회원번호
	CartNo    string `json:"cartl_number" binding:"required"`      //카르텔번호
	BrdNo     string `json:"board_number" binding:"required"`      //게시판번호
	CartVotNo string `json:"cartl_vote_number" binding:"required"` //카르텔투표번호
}
type CartVotInfoInqReply struct {
	CartVotStCd             string                                     `json:"cartl_vote_state_code"`                                                 //카르텔투표상태코드
	VotOrgImgUrl            string                                     `json:"vote_original_img_url"`                                                 //투표원본이미지url
	VotThumnImgList         VotThumnImgList                            `json:"vote_thumbnail_img_list"`                                               //투표썸네일이미지목록
	VotTitle                string                                     `json:"vote_title"`                                                            //투표제목
	VotCtt                  string                                     `json:"vote_contents"`                                                         //투표내용
	VotStrDtm               string                                     `json:"vote_start_daytime"`                                                    //투표시작일시
	VotEndDtm               string                                     `json:"vote_end_daytime"`                                                      //투표종료일시
	VotPtcnPosbAuthGrdList  VotPtcnPosbAuthGrdList4CartVotInfoInqReply `json:"vote_participation_possible_authority_grade_list" binding:"omitempty"`  //투표참여가능권한등급목록
	NftHoldMmbVotPtcnAuthYn string                                     `json:"nft_holding_member_vote_participation_authority_fg" binding:"required"` //nft보유멤버투표참여권한여부
	PlrtyChoPosbSettpYn     string                                     `json:"plulity_choice_possible_settup_fg" binding:"required"`                  //복수선택가능설정여부
	ComentWrtgPosbSettpYn   string                                     `json:"comment_writing_possible_settup_fg" binding:"required"`                 //댓글작성가능설정여부
	AnnymVotPosbSettpYn     string                                     `json:"anoyms_vote_possible_settup_fg" binding:"required"`                     //익명투표가능설정여부
	VotPrtprtMarkCd         string                                     `json:"vote_partprate_mark_code" binding:"required"`                           //투표참여율표기코드
	VotPtcnCnt              int64                                      `json:"vote_participation_count" binding:"required"`                           //투표참여수
	RqsrAuthGrdNo           string                                     `json:"requester_authority_grade_number"`                                      //요청자권한등급번호
	RqsrAuthGrdCd           string                                     `json:"requester_authority_grade_code"`                                        //요청자권한등급코드
	RqsrVotPtcnGrdUablYn    string                                     `json:"requester_vote_participation_grade_unable_fg"`                          //요청자투표참여등급불가여부
	RqsrVotPtcnCpltYn       string                                     `json:"requester_vote_participation_compl_fg"`                                 //요청자투표참여완료여부
	RqsrNftHoldYn           string                                     `json:"requester_nft_holding_fg"`                                              //요청자nft보유여부
	CartVotOptoList         CartVotOptoList4CartVotInfoInqReply        `json:"cartl_vote_optiop_list"`                                                //카르텔투표선택지목록
	ComentList              ComentList                                 `json:"comment_list"`                                                          //댓글목록
}
type VotPtcnPosbAuthGrdList4CartVotInfoInqReply struct {
	CartMmbDvCd  string `json:"cartl_member_div_code" binding:"required"`     //카르텔회원구분코드
	CartMmbGrdNo string `json:"cartl_member_grade_number" binding:"required"` //카르텔회원등급번호
	CartMmbGrdNm string `json:"cartl_member_grade_name" binding:"required"`   //카르텔회원등급명
}
type CartVotOptoList4CartVotInfoInqReply struct {
	SrtSeq        int64        `json:"sort_seqen"`         //정렬순서
	OrgImgUrl     string       `json:"original_img_url"`   //원본이미지url
	ThumnImgList  ThumnImgList `json:"thumbnail_img_list"` //썸네일이미지목록
	Title         string       `json:"title"`              //제목
	OptoPrtprt    string       `json:"optiop_partprate"`   //선택지참여율
	OptoInfoUseYn string       `json:"optiop_info_use_fg"` //선택지정보사용여부
}
type ThumnImgList struct {
	ImgResolCd string `json:"img_resolu_code"` //이미지해상도코드
	ImgUrl     string `json:"img_url"`         //이미지url
	FileNm     string `json:"file_name"`       //파일명
	SrtSeq     int64  `json:"sort_seqen"`      //정렬순서
}
type ComentList struct {
	ComentNo                  string `json:"comment_number"`                         //댓글번호
	UprComentNo               string `json:"upper_comment_number"`                   //상위댓글번호
	ComentMmbNo               string `json:"comment_member_number"`                  //댓글회원번호
	ComentMmbStCd             string `json:"comment_member_state_code"`              //댓글회원상태코드
	ComentMmbProfNftCrdImgUrl string `json:"comment_member_profle_nft_card_img_url"` //댓글회원프로필NFT카드이미지URL
	ComentMmbNick             string `json:"comment_member_nickname"`                //댓글회원닉네임
	ComentLvl                 string `json:"comment_level"`                          //댓글레벨
	Coment                    string `json:"comment"`                                //댓글
	ComentImgUrl              string `json:"comment_img_url"`                        //댓글이미지URL
	ComentDelYn               string `json:"comment_delete_fg"`                      //댓글삭제여부
	BlkMmbYn                  string `json:"blok_member_fg"`                         //차단회원여부
	Regdt                     string `json:"registdate"`                             //등록일
}

// CartVotOptoDtlsInfoInqReq : VTG-03-004 카르텔 투표 선택지 상세 정보 조회
type CartVotOptoDtlsInfoInqReq struct {
	MmbNo                string `json:"member_number" binding:"required"`                              //회원번호
	CartNo               string `json:"cartl_number" binding:"required"`                               //카르텔번호
	BrdNo                string `json:"board_number" binding:"required"`                               //게시판번호
	CartVotNo            string `json:"cartl_vote_number" binding:"required"`                          //카르텔투표번호
	CartVotOptoIdx       int64  `json:"cartl_vote_optiop_indexnumber" binding:"required"`              //카르텔투표선택지순번
	OptoPtcnMmbListSrtCd string `json:"optiop_participation_member_list_sort_code" binding:"required"` //선택지참여회원목록정렬코드
}
type CartVotOptoDtlsInfoInqReply struct {
	Ctt              string                                  `json:"contents"`                          //내용
	OptoApndFileCd   string                                  `json:"optiop_appendix_file_code"`         //선택지첨부파일코드
	ApndThumnImgList ApndThumnImgList                        `json:"appendix_thumbnail_img_list"`       //첨부썸네일이미지목록
	OptoSocList      OptoSocList4CartVotOptoDtlsInfoInqReply `json:"optiop_social_list"`                //선택지소셜목록
	VotPrtprtMarkCd  string                                  `json:"vote_partprate_mark_code"`          //투표참여율표기코드
	OptoPrtprt       string                                  `json:"optiop_partprate"`                  //선택지참여율
	OptoPtcnMmbCnt   string                                  `json:"optiop_participation_member_count"` //선택지참여회원수
	OptoPtcnMmbList  OptoPtcnMmbList                         `json:"optiop_participation_member_list"`  //선택지참여회원목록
}
type ApndThumnImgList struct {
	ImgResolCd string `json:"img_resolu_code"` //이미지해상도코드
	ImgUrl     string `json:"img_url"`         //이미지url
	FileNm     string `json:"file_name"`       //파일명
	RegSeq     int64  `json:"reg_seqen"`       //등록순서
}
type OptoSocList4CartVotOptoDtlsInfoInqReply struct {
	SrtSeq   int64  `json:"sort_seqen"`           //정렬순서
	SocSysNo string `json:"social_system_number"` //소셜시스템번호
	SocSysNm string `json:"social_system_name"`   //소셜시스템명

	SocSysOrgImgUrl    string           `json:"social_system_original_img_url"`   //소셜시스템원본이미지url
	SocSysThumnImgList ApndThumnImgList `json:"social_system_thumbnail_img_list"` //소셜시스템썸네일이미지목록

	SocUrl string `json:"social_url"` //소셜url
}
type OptoPtcnMmbList struct {
	MmbNo               string `json:"member_number"`                  //회원번호
	MmbProfNftCrdImgUrl string `json:"member_profle_nft_card_img_url"` //회원프로필NFT카드이미지URL
	MmbGrd              string `json:"member_grade"`                   //회원등급
	VotDtm              string `json:"vote_daytime"`                   //투표일시
}

// MmbCartVotOptoChoRegReq : VTG-03-005 회원 카르텔 투표 선택지 선택 등록
type MmbCartVotOptoChoRegReq struct {
	MmbNo               string   `json:"member_number" binding:"required"`                          //회원번호
	CartNo              string   `json:"cartl_number" binding:"required"`                           //카르텔번호
	BrdNo               string   `json:"board_number" binding:"required"`                           //게시판번호
	CartVotNo           string   `json:"cartl_vote_number" binding:"required"`                      //카르텔투표번호
	MmbVotOptoChoNoList []string `json:"member_vote_optiop_choice_number_list" binding:"omitempty"` //회원투표선택지선택번호목록
}
type MmbCartVotOptoChoRegReply struct {
	VotPrtprtMarkCd string          `json:"vote_partprate_mark_code"` //투표참여율표기코드
	CartVotOptoList CartVotOptoList `json:"cartl_vote_optiop_list"`   //카르텔투표선택지목록
}
type CartVotOptoList4MmbCartVotOptoChoRegReply struct {
	SrtSeq       int64  `json:"sort_seqen"`            //정렬순서
	ThumnUrl     string `json:"thumbnail_url"`         //썸네일url
	Title        string `json:"title"`                 //제목
	OptoPrtprt   string `json:"optiop_partprate"`      //선택지참여율
	DtlsCttUseYn string `json:"detil_contents_use_fg"` //상세내용사용여부
}

// CartVotComentRegReq : VTG-03-006 카르텔 투표 댓글 등록
type CartVotComentRegReq struct {
	MmbNo        string `json:"member_number" binding:"required"`         //회원번호
	CartNo       string `json:"cartl_number" binding:"required"`          //카르텔번호
	BrdNo        string `json:"board_number" binding:"required"`          //게시판번호
	CartVotNo    string `json:"cartl_vote_number" binding:"required"`     //카르텔투표번호
	UprComentNo  string `json:"upper_comment_number" binding:"omitempty"` //상위댓글번호
	Coment       string `json:"comment" binding:"required"`               //댓글
	ComentImgUrl string `json:"comment_img_url" binding:"omitempty"`      //댓글이미지URL
}
type CartVotComentRegReply struct {
	ComentNo string `json:"comment_number"` //댓글번호
}

// CartVotComentChgReq : VTG-03-007 카르텔 투표 댓글 수정
type CartVotComentChgReq struct {
	MmbNo        string `json:"member_number" binding:"required"`     //회원번호
	CartNo       string `json:"cartl_number" binding:"required"`      //카르텔번호
	BrdNo        string `json:"board_number" binding:"required"`      //게시판번호
	CartVotNo    string `json:"cartl_vote_number" binding:"required"` //카르텔투표번호
	ComentNo     string `json:"comment_number" binding:"required"`    //댓글번호
	Coment       string `json:"comment" binding:"required"`           //댓글
	ComentImgUrl string `json:"comment_img_url" binding:"required"`   //댓글이미지URL
}
type CartVotComentChgReply struct {
}

// CartVotComentDelReq : VTG-03-008 카르텔 투표 댓글 삭제
type CartVotComentDelReq struct {
	MmbNo     string `json:"member_number" binding:"required"`     //회원번호
	CartNo    string `json:"cartl_number" binding:"required"`      //카르텔번호
	BrdNo     string `json:"board_number" binding:"required"`      //게시판번호
	CartVotNo string `json:"cartl_vote_number" binding:"required"` //카르텔투표번호
	ComentNo  string `json:"comment_number" binding:"required"`    //댓글번호
}
type CartVotComentDelReply struct {
}

// CartVotComentDclReq : VTG-03-009 카르텔 투표 댓글 신고
type CartVotComentDclReq struct {
	MmbNo          string `json:"member_number" binding:"required"`                   //회원번호
	CartNo         string `json:"cartl_number" binding:"required"`                    //카르텔번호
	BrdNo          string `json:"board_number" binding:"required"`                    //게시판번호
	CartVotNo      string `json:"cartl_vote_number" binding:"required"`               //카르텔투표번호
	ComentNo       string `json:"comment_number" binding:"required"`                  //댓글번호
	ComentDclRsnCd string `json:"comment_declaration_reason_code" binding:"required"` //댓글신고사유코드
}
type CartVotComentDclReply struct {
}

// CartVotMmbListSrtMenuInqReq : VTG-03-010 카르텔 투표 회원 목록 정렬 메뉴 조회
type CartVotMmbListSrtMenuInqReq struct {
	MmbNo string `json:"member_number" binding:"required"` //회원번호
}
type CartVotMmbListSrtMenuInqReply struct {
	SrtMenuList SrtMenuList `json:"sort_menu_list"` //정렬메뉴목록
}
type SrtMenuList struct {
	SrtCd  string `json:"sort_code"`        //정렬코드
	SrtIdx int64  `json:"sort_indexnumber"` //정렬순번
	MenuNm string `json:"menu_name"`        //메뉴명
}
