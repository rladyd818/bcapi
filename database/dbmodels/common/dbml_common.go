package common

import (
	"database/sql"
	"time"
)

// ComCdGrp : 공통코드 그룹 정보
type ComCdGrp struct {
	ComCdGrpCd string       `json:"com_cd_grp_id" gorm:"primary_key; column:com_cd_grp_id"`
	ComCdGrpNm string       `json:"com_cd_grp_nm" gorm:"column:com_cd_grp_nm"`
	ComCdList  []*ComCdInfo `json:"com_cd_list" gorm:"ForeignKey:ComCdGrpCd"`
}

// TableName : ComCdGrp
func (ComCdGrp) TableName() string {
	return "com_cd_grp"
}

// ComCdInfo : 공통코드 정보
type ComCdInfo struct {
	ComCd      string `json:"-" gorm:"primary_key; column:com_cd"`
	ComCdGrpCd string `json:"-" gorm:"primary_key; column:com_cd_grp_id"`
	PrtsComCd  string `json:"-" gorm:"column:prts_com_cd"`
	ComCdNm    string `json:"-" gorm:"column:com_cd_nm"`
	UseYn      string `json:"-" gorm:"column:use_yn"`
	SrtSeq     int    `json:"-" gorm:"column:srt_seq"`
	RefnValue1 string `json:"-" gorm:"column:refn_value_1"`
	RefnValue2 string `json:"-" gorm:"column:refn_value_2"`
	RefnValue3 string `json:"-" gorm:"column:refn_value_3"`
	RefnValue4 string `json:"-" gorm:"column:refn_value_4"`
	RefnValue5 string `json:"-" gorm:"column:refn_value_5"`
}

// TableName : ComCdInfo
func (ComCdInfo) TableName() string {
	return "com_cd_info"
}

// Dummy : Dummy 정보
type Dummy struct {
	SrvrTime time.Time `json:"srvr_time" gorm:"column:srvr_time"` // 서버시간
}

// CoinInfoData : 코인 시세 정보 :
type CoinInfoData struct {
	CoinName         string `json:"coin_name" gorm:"column:coin_name"`
	OpeningPrice     string `json:"opening_price" gorm:"column:open_price"`
	ClosingPrice     string `json:"closing_price" gorm:"column:close_price"`
	MinPrice         string `json:"min_price" gorm:"column:min_price"`
	MaxPrice         string `json:"max_price" gorm:"column:max_price"`
	PrevClosingPrice string `json:"prev_closing_price" gorm:"column:ytd_close_price"`
	Date             string `json:"date" gorm:"column:date"`
}

// TableName : coin_info
func (CoinInfoData) TableName() string {
	return "coin_price"
}

// LotoWinNo : 로또 당첨 번호 :
type LotoWinNo struct {
	SqnNo int `json:"seq_number" gorm:"column:sqn_no"` //회차번호
	No1   int `json:"number_1" gorm:"column:no_1"`     //번호1
	No2   int `json:"number_2" gorm:"column:no_2"`     //번호2
	No3   int `json:"number_3" gorm:"column:no_3"`     //번호3
	No4   int `json:"number_4" gorm:"column:no_4"`     //번호4
	No5   int `json:"number_5" gorm:"column:no_5"`     //번호5
	No6   int `json:"number_6" gorm:"column:no_6"`     //번호6
	No7   int `json:"number_7" gorm:"column:no_7"`     //번호7
	Regdt int `json:"registdate" gorm:"column:regdt"`  //등록일
}

// TableName : loto_win_no
func (LotoWinNo) TableName() string {
	return "loto_win_no"
}

// SysImgInfo : 시스템이미지정보
type SysImgInfo struct {
	SysImgRegId string       `json:"system_img_reg_id" gorm:"primary_key; column:sys_img_reg_id"` //시스템이미지등록ID
	SysImgNo    string       `json:"system_img_number" gorm:"column:sys_img_no"`                  //시스템이미지번호
	SysImgCd    string       `json:"system_img_code" gorm:"column:sys_img_cd"`                    //시스템이미지코드
	SysImgNm    string       `json:"system_img_name" gorm:"column:sys_img_nm"`                    //시스템이미지명
	UseYn       string       `json:"use_fg" gorm:"column:use_yn"`                                 //사용여부
	Regdt       time.Time    `json:"registdate" gorm:"column:regdt"`                              // 등록일
	Regr        string       `json:"regusr" gorm:"column:regr"`                                   // 등록자
	Moddt       sql.NullTime `json:"moddate" gorm:"column:moddt"`                                 // 수정일
	Modifr      string       `json:"modusr" gorm:"column:modifr"`                                 // 수정자
}

// TableName : sys_img_info
func (SysImgInfo) TableName() string {
	return "sys_img_info"
}

// SysImgThumn : 시스템	이미지	썸네일
type SysImgThumn struct {
	SysImgRegId   string    `json:"system_img_reg_id" binding:"required"` //시스템이미지등록ID
	ImgResolCd    string    `json:"img_resolu_code" binding:"required"`   //이미지해상도코드
	RegSeq        int64     `json:"reg_seq" binding:"required"`           //등록SEQ
	FilePhycPath  string    `json:"file_physl_path" binding:"required"`   //파일물리경로
	FileLogicPath string    `json:"file_logic_path" binding:"required"`   //파일논리경로
	FileNm        string    `json:"file_name" binding:"required"`         //파일명
	FileSz        int64     `json:"file_size" binding:"required"`         //파일크기
	Regdt         time.Time `json:"registdate" binding:"required"`        //등록일
	Regr          string    `json:"regusr" binding:"required"`            //등록자
}

// TableName : sys_img_thumn
func (SysImgThumn) TableName() string {
	return "sys_img_thumn"
}

// HndwInfo : 수기정보
type HndwInfo struct {
	HndwInfoDvCd  string       `json:"handwt_info_div_code" gorm:"primary_key; column:hndw_info_dv_cd"` //수기정보구분코드
	RegSeq        int64        `json:"reg_seq" gorm:"primary_key; column:reg_seq"`                      //등록SEQ
	HndwInfoValue string       `json:"handwt_info_value" gorm:"column:hndw_info_value"`                 //수기정보값
	UseYn         string       `json:"use_fg" gorm:"column:use_yn"`                                     //사용여부
	SrtSeq        int64        `json:"sort_seqen" gorm:"column:srt_seq"`                                //정렬순서
	Regdt         time.Time    `json:"registdate" gorm:"column:regdt"`                                  // 등록일
	Regr          string       `json:"regusr" gorm:"column:regr"`                                       // 등록자
	Moddt         sql.NullTime `json:"moddate" gorm:"column:moddt"`                                     // 수정일
	Modifr        string       `json:"modusr" gorm:"column:modifr"`                                     // 수정자
}

// TableName : hndw_info
func (HndwInfo) TableName() string {
	return "hndw_info"
}
