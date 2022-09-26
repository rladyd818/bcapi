package bizmafiamngservice

import (
	"time"

	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiamgnmem "bcapi/com/bizconst/mafiamng/mngmem"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	bmlmafiamngmem "bcapi/com/bizmodels/mafiamng/mngmem"
	bmlmafiaservice "bcapi/com/bizservice/bizmafiaservice"
	dbmlmafiamem "bcapi/database/dbmodels/mafia/mem"
	"bcapi/lib/utility"
	"gorm.io/gorm"
)

func init() {
}

// MmbMgntListInq : W-MNG-MEM-01-001	회원 관리 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntListInqReq
// @Return bmlmafiamngmem.MmbMgntListInqReply, bool, string, string
func MmbMgntListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntListInqReq) (bmlmafiamngmem.MmbMgntListInqReply, bool, string, string) {
	var (
		reply   bmlmafiamngmem.MmbMgntListInqReply
		mmbList []bmlmafiamngmem.MmbListForMmbMgntListInq

		mmbInfo dbmlmafiamem.MmbInfo

		crdValid *gorm.DB

		enc *bmlmafiaservice.ErrNCode
		err error
	)

	crdValid = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), `mmb_info.Ntrydt desc`)).
		Select(`mmb_info.mmb_no 									MmbNo,
					mmb_info.nick 										MmbNick,
					ccist.com_cd_nm 									MmbStNm,
					ccigrd.com_cd_nm 									MmbGrdNm,
					date_format(mmb_info.Ntrydt, '%Y-%m-%d %h:%i:%s') 	Ntrydt,
					date_format(mmb_info.Wtddt, '%Y-%m-%d %h:%i:%s') 	Wtddt,
					date_format(mmb_info.Inactdt, '%Y-%m-%d %h:%i:%s') 	Inactdt
					`).
		Model(&mmbInfo).
		Joins(`inner join com_cd_info ccist
                    on ccist.com_cd = mmb_info.mmb_st_cd`).
		Joins(`inner join com_cd_info ccigrd
                    on ccigrd.com_cd = mmb_info.mmb_grd_cd`).
		Where(`nick like ?
					  and mmb_st_cd like ?`, bmlmafiaservice.GetLikeSearchSrchw(pRequest.MmbNm), bmlmafiaservice.GetLikeSearchSrchw(pRequest.MmbStCd))
	// 시작일
	if len(pRequest.MmbNtryStrdt) > 0 {
		// 시작일만 있고 종료일이 없는 경우 종료일을 오늘날짜로 설정
		if len(pRequest.MmbNtryEnddt) < 1 {
			pRequest.MmbNtryEnddt = time.Now().Format(bcnmafiamgnmem.DateFormat)
			utility.PrintLog(bcncommon.SystemLogDebug, "MmbMgntListInq --> time.Now()", time.Now())
			utility.PrintLog(bcncommon.SystemLogDebug, "MmbMgntListInq --> pRequest.MmbNtryEnddt", pRequest.MmbNtryEnddt)
		}
		crdValid = crdValid.Where(`ntrydt between ? and ?`,
			pRequest.MmbNtryStrdt, pRequest.MmbNtryEnddt)
	}
	crdValid = crdValid.Scan(&mmbList)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewErrNCode("MmbMgntListInq --> Scan(&mmbList)", bcnmafiacommon.E001201029, bcnmafiacommon.E001201029Caus, bcnmafiacommon.E001201029Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.MmbList = mmbList

	return reply, true, "", ""
}

// MmbMgntListExlDnld : W-MNG-MEM-01-002	회원 관리 목록 엑셀 다운로드
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntListExlDnldReq
// @Return bmlmafiamngmem.MmbMgntListExlDnldReply, bool, string, string
func MmbMgntListExlDnld(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntListExlDnldReq) (bmlmafiamngmem.MmbMgntListExlDnldReply, bool, string, string) {
	var (
		reply bmlmafiamngmem.MmbMgntListExlDnldReply

		enc *bmlmafiaservice.ErrNCode
	)
	return reply, false, enc.Code(), enc.Msg()
}

// MmbMgntMmbDtlsInfoInq : W-MNG-MEM-01-003	회원 관리 회원 상세 정보 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntListInqReq
// @Return bmlmafiamngmem.MmbMgntMmbDtlsInfoInqReply, bool, string, string
func MmbMgntMmbDtlsInfoInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntMmbDtlsInfoInqReq) (bmlmafiamngmem.MmbMgntMmbDtlsInfoInqReply, bool, string, string) {
	var (
		reply bmlmafiamngmem.MmbMgntMmbDtlsInfoInqReply

		enc *bmlmafiaservice.ErrNCode
	)
	return reply, false, enc.Code(), enc.Msg()
}

// MmbMgntMmbInfoSave : W-MNG-MEM-01-004	회원 관리 회원 정보 저장
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntMmbInfoSaveReq
// @Return bmlmafiamngmem.MmbMgntMmbInfoSaveReply, bool, string, string
func MmbMgntMmbInfoSave(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntMmbInfoSaveReq) (bmlmafiamngmem.MmbMgntMmbInfoSaveReply, bool, string, string) {
	var (
		reply bmlmafiamngmem.MmbMgntMmbInfoSaveReply

		enc *bmlmafiaservice.ErrNCode
	)
	return reply, false, enc.Code(), enc.Msg()
}

// MmbMgntMafCrdListInq : W-MNG-MEM-02-001	회원 관리 마피아 카드 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntMafCrdListInqReq
// @Return bmlmafiamngmem.MmbMgntMafCrdListInqReply, bool, string, string
func MmbMgntMafCrdListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntMafCrdListInqReq) (bmlmafiamngmem.MmbMgntMafCrdListInqReply, bool, string, string) {
	var (
		reply bmlmafiamngmem.MmbMgntMafCrdListInqReply

		enc *bmlmafiaservice.ErrNCode
	)
	return reply, false, enc.Code(), enc.Msg()
}

// MmbMgntMafCrdTrscListInq : W-MNG-MEM-02-002	회원 관리 마피아 카드 거래 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntMafCrdTrscListInqReq
// @Return bmlmafiamngmem.MmbMgntMafCrdTrscListInqReply, bool, string, string
func MmbMgntMafCrdTrscListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntMafCrdTrscListInqReq) (bmlmafiamngmem.MmbMgntMafCrdTrscListInqReply, bool, string, string) {
	var (
		reply bmlmafiamngmem.MmbMgntMafCrdTrscListInqReply

		enc *bmlmafiaservice.ErrNCode
	)
	return reply, false, enc.Code(), enc.Msg()
}

// MmbMgntCrdGftTrscListInq : W-MNG-MEM-02-003	회원 관리 마피아 카드 선물 거래 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCrdGftTrscListInqReq
// @Return bmlmafiamngmem.MmbMgntCrdGftTrscListInqReply, bool, string, string
func MmbMgntCrdGftTrscListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCrdGftTrscListInqReq) (bmlmafiamngmem.MmbMgntCrdGftTrscListInqReply, bool, string, string) {
	var (
		reply bmlmafiamngmem.MmbMgntCrdGftTrscListInqReply

		enc *bmlmafiaservice.ErrNCode
	)
	return reply, false, enc.Code(), enc.Msg()
}

// MmbMgntCrdStkHistListInq : W-MNG-MEM-02-004	회원 관리 마피아 카드 스테이킹 이력 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCrdStkHistListInqReq
// @Return bmlmafiamngmem.MmbMgntCrdStkHistListInqReply, bool, string, string
func MmbMgntCrdStkHistListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCrdStkHistListInqReq) (bmlmafiamngmem.MmbMgntCrdStkHistListInqReply, bool, string, string) {
	var (
		reply bmlmafiamngmem.MmbMgntCrdStkHistListInqReply

		enc *bmlmafiaservice.ErrNCode
	)
	return reply, false, enc.Code(), enc.Msg()
}

// MmbMgntCrdStkRwrdListInq : W-MNG-MEM-02-005	회원 관리 마피아 카드 스테이킹 보상 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCrdStkRwrdListInqReq
// @Return bmlmafiamngmem.MmbMgntCrdStkRwrdListInqReply, bool, string, string
func MmbMgntCrdStkRwrdListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCrdStkRwrdListInqReq) (bmlmafiamngmem.MmbMgntCrdStkRwrdListInqReply, bool, string, string) {
	var (
		reply bmlmafiamngmem.MmbMgntCrdStkRwrdListInqReply

		enc *bmlmafiaservice.ErrNCode
	)
	return reply, false, enc.Code(), enc.Msg()
}
