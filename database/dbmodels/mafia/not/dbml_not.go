package not

import (
	"database/sql"
	"time"
)

// NotiMttr : 공지사항
type NotiMttr struct {
	NotiMttrRegId string         `json:"notice_mttrs_reg_id" gorm:"primary_key; column:noti_mttr_reg_id"` //공지사항등록ID
	NotiNo        string         `json:"notice_number" gorm:"column:noti_no"`                             //공지번호
	NotiTitle     string         `json:"notice_title" gorm:"column:noti_title"`                           //공지제목
	NotiCtt       string         `json:"notice_contents" gorm:"column:noti_ctt"`                          //공지내용
	Regdt         time.Time      `json:"registdate" gorm:"column:regdt"`                                  //등록일
	Regr          string         `json:"regusr" gorm:"column:regr"`                                       //등록자
	Moddt         sql.NullTime   `json:"moddate" gorm:"column:moddt"`                                     //수정일
	Modifr        sql.NullString `json:"modusr" gorm:"column:modifr"`                                     //수정자
}

// TableName : noti_mttr
func (NotiMttr) TableName() string {
	return "noti_mttr"
}

func (nm *NotiMttr) InitNotiMttr() {
	nm.NotiMttrRegId = ""
	nm.NotiNo = ""
	nm.NotiTitle = ""
	nm.NotiCtt = ""
	nm.Regdt = time.Time{}
	nm.Regr = ""
	nm.Moddt = sql.NullTime{}
	nm.Modifr = sql.NullString{}
}
