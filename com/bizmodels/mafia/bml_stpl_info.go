package mafia

import (
	"gorm.io/gorm"
	"time"
)

type StipulationInfo struct {
	stipulationRegistId         string    `json:"stip_reg_id" gorm:"primary_key; column:stpl_reg_id"`
	stipulationNo               int       `json:"stip_no" gorm:"column:stpl_no"`
	stipulationCode             string    `json:"stip_code" gorm:"column:stpl_cd"`
	stipulationVersion          string    `json:"stip_version" gorm:"column:stpl_var"`
	mandatoryYn                 string    `json:"mdtry_fg" gorm:"column:mdty_yn"`
	stipulationOfferCode        string    `json:"stip_offer_code" gorm:"column:stpl_offr_cd"`
	sortSequence                int       `json:"sort_seqen" gorm:"column:srt_seq"`
	stipulationStateCode        string    `json:"stip_state_code" gorm:"column:stpl_sl_cd"`
	stipulationContetnts        string    `json:"stip_contents" gorm:"column:stpl_ctt"`
	stipulationFileLogicalPath  string    `json:"stip_file_logic_path" gorm:"column:stpla_life_logic_path"`
	stipulationFilePhygicalPath string    `json:"stip_file_physl_path" gorm:"column:stpl_file_phyc_path"`
	registDate                  time.Time `json:"regdt" gorm:"column:regdt"`
	registUser                  string    `json:"regr" gorm:"column:regr"`
	modifiedDate                time.Time `json:"moddt" gorm:"column:moddt"`
	modifier                    string    `json:"modifr" gorm:"column:modifr"`
}

func CreateStipulationInfo(db *gorm.DB, info *StipulationInfo) (err error) {
	err = db.Create(info).Error
	if err != nil {
		return err
	}
	return nil
}

func GetStipulationInfos(db *gorm.DB, infos *[]StipulationInfo) (err error) {
	err = db.Find(infos).Error
	if err != nil {
		return err
	}
	return nil
}

func GetStipulationInfo(db *gorm.DB, info *StipulationInfo, id string) (err error) {
	err = db.Where("id = ?", id).First(info).Error
	if err != nil {
		return err
	}
	return nil
}

func UpdateStipulationInfo(db *gorm.DB, info StipulationInfo) (err error) {
	db.Save(info)
	return nil
}

func DeleteStipulationINfo(db *gorm.DB, info *StipulationInfo, id string) (err error) {
	db.Where("id = ?", id).Delete(info)
	return nil
}
