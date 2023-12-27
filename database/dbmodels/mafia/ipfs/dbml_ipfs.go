package ipfs

// IPFS 회원 지갑
type IpfsMmbWlt struct {
	MmbRegId string `json:"member_reg_id" gorm:"primary_key; column:mmb_reg_id"` //회원등록ID
	WltAddr  string `json:"wallet_address" gorm:"column:wlt_addr"`               //지갑주소
	Prvkey   string `json:"private_key" gorm:"column:prvkey"`                    //개인키
}

func (IpfsMmbWlt) TableName() string {
	return "ipfs_mmb_wlt"
}
