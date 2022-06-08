package mafia

import (
	"google.golang.org/genproto/googleapis/type/datetime"
	"gorm.io/gorm"
)

// 회원약관동의
type MemberStipulationArgument struct {
	mmb_reg_id  string
	stpl_reg_id string
	agrm_yn     string
	agrm_dtm    datetime.DateTime
	dagm_grm    datetime.DateTime
}

func CreateMemberStipulationArgument(db *gorm.DB, MemberStipulationArgument *MemberStipulationArgument) {

}
