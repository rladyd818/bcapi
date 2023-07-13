package bizmafiaservice

import (
	bcnmafiamem "bcapi/com/bizconst/mafia/mem"
	bcnmafiamngcommon "bcapi/com/bizconst/mafiamng/mngcommon"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	"bcapi/lib/utility/page"
	"fmt"
	"github.com/aws/aws-sdk-go-v2/service/sesv2"
	"net/url"
	"path"
	"strings"
	"time"

	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	dbmlmafiamem "bcapi/database/dbmodels/mafia/mem"
	"bcapi/lib/utility"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func init() {
}

// function name :
// @Summary :
// @Description :
// @Param db *gorm.DB,
// @Return bool, string, string
//func memfunctionname(db *gorm.DB) (bool, string, string) {
//
//	return true, "", ""
//}

// MpagMainInfoInq : 마이페이지 메인 정보 조회
// @Summary : 회원 본인의 정보 조회 페이지 및 개인설정 Mafia_100
// @Description : 프로필사진으로 등록한 NFT카드이미지, 닉네임, 상태메시지, 관심분, 버전정보 출력
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMpagMainReq *bmlmafiamem.MpagMainInfoReq
// @Return bool, string, string, bmlmafiamem.MpagMainInfoReply
func MpagMainInfoInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMpagMainReq *bmlmafiamem.MpagMainInfoReq) (bool, string, string, bmlmafiamem.MpagMainInfoReply) {

	var mpagMainInfoReply bmlmafiamem.MpagMainInfoReply

	// 회원 프로필이미지, 닉네임, 상태메시지 정보
	dbMainInfo := db.Select(`
						IFNULL(mpi.file_logic_path, '') as img_logic_path,
						mi.nick,
						IFNULL(mi.st_msg, '') as st_msg
					`)
	dbMainInfo = dbMainInfo.Table("mmb_info mi")
	dbMainInfo = dbMainInfo.Joins("LEFT OUTER JOIN mmb_prof_img mpi ON mpi.mmb_reg_id = mi.mmb_reg_id AND mi.mmb_st_cd IN ('MB00500005') AND mpi.img_resol_cd = 'CM00300001'")
	dbMainInfo = dbMainInfo.Where("mi.mmb_no = ?", pMpagMainReq.MmbNo)

	if err := dbMainInfo.Find(&mpagMainInfoReply.MyNormalInfo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MpagMainInfoInq-->basicInfo : MmbNo = ", pMpagMainReq.MmbNo, err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700022, err.Error())
		return false, bcnmafiacommon.E000700001, bcnmafiacommon.E000700001Msg, bmlmafiamem.MpagMainInfoReply{}
	}

	// 관심분야 목록 - 선택한 것만
	subQuery1 := db.Select("com_cd, com_cd_nm, refn_value_1, refn_value_2").Table("com_cd_info cci").Where("cci.com_cd_grp_id = 'CM004' AND cci.use_yn = 'Y'")
	dbMyCncrnSphr := db.Select(`CASE WHEN ISNULL(mcs.cncrn_sphr_cd) = 0 THEN mcs.cncrn_sphr_cd ELSE cc.com_cd END as cncrn_sphr_cd,
									  CASE WHEN ISNULL(mcs.cncrn_sphr_cd) = 0 THEN cc.refn_value_1 ELSE cc.refn_value_2 END AS img_url`)
	dbMyCncrnSphr = dbMyCncrnSphr.Table("(?) as cc", subQuery1)
	dbMyCncrnSphr = dbMyCncrnSphr.Joins("INNER JOIN mmb_cncrn_sphr mcs ON cc.com_cd = mcs.cncrn_sphr_cd and mcs.mmb_reg_id = ?", pMmbInfo.MmbRegId)
	dbMyCncrnSphr = dbMyCncrnSphr.Joins("INNER JOIN mmb_info mi ON mcs.mmb_reg_id = mi.mmb_reg_id AND mi.mmb_st_cd IN ('MB00500005')")
	dbMyCncrnSphr = dbMyCncrnSphr.Where("mi.mmb_no = ?", pMpagMainReq.MmbNo)
	if err := dbMyCncrnSphr.Scan(&mpagMainInfoReply.MyCncrnSphrList).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MpagMainInfoInq-->cncrnSphrList : MmbRegId = ", pMmbInfo.MmbRegId, err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700023, err.Error())
		return false, bcnmafiacommon.E000700001, bcnmafiacommon.E000700001Msg, bmlmafiamem.MpagMainInfoReply{}
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if mpagMainInfoReply.MyCncrnSphrList == nil {
		mpagMainInfoReply.MyCncrnSphrList = make([]bmlmafiamem.MyCncrnSphrList, 0)
	}

	return true, "", "", mpagMainInfoReply
}

// MpagMmbInfoInq : 마이페이지 회원 정보 조회
// @Summary : 회원프로필 수정페이지 Mafia_101
// @Description : 프로필NFT카드이미지, 닉네임, 상태메시지, 관심분야 수정
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbInfoInq *bmlmafiamem.MpagMmbInfoReq
// @Return bool, string, string, bmlmafiamem.MpagMmbInfoReply
func MpagMmbInfoInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbInfoInq *bmlmafiamem.MpagMmbInfoReq) (bool, string, string, bmlmafiamem.MpagMmbInfoReply) {

	var (
		mpagMmbInfoReply bmlmafiamem.MpagMmbInfoReply
		//enc              *utility.ErrNCode
	)

	// 회원 프로필이미지, 닉네임, 상태메시지, 공지알림, 스테이킹알림, 활동정보공개, 차단회원 수
	dbMmbInfo := db.Select(`
			IFNULL(mpi.file_logic_path, '') as img_logic_path,
			mi.nick,
			IFNULL(mi.st_msg, '') as st_msg,
			mi.sys_noti_notc_yn,
			mi.stk_notc_yn,
			mi.act_info_rlse_yn,
			(SELECT COUNT(mb.blk_mmb_reg_id) FROM mmb_blk mb INNER JOIN mmb_info mi2 ON mi2.mmb_reg_id = mb.blk_mmb_reg_id AND mi2.mmb_st_cd != 'MB00500007' WHERE mb.mmb_reg_id = ?) as blk_cnt,
			mi.gogl_otimp_reg_yn,
			mi.cphone_no,
			mi.cphone_sef_cert_yn
		`, pMmbInfo.MmbRegId)
	dbMmbInfo = dbMmbInfo.Table("mmb_info mi")
	dbMmbInfo = dbMmbInfo.Joins("LEFT OUTER JOIN mmb_prof_img mpi ON mpi.mmb_reg_id = mi.mmb_reg_id AND mi.mmb_st_cd IN ('MB00500005') AND mpi.img_resol_cd = 'CM00300001'")
	dbMmbInfo = dbMmbInfo.Where("mi.mmb_no = ?", pMmbInfoInq.MmbNo)

	if err := dbMmbInfo.Find(&mpagMmbInfoReply.BasicInfo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MpagMmbInfoInq-->basicInfo MmbNo : ", pMmbInfoInq.MmbNo, err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700022, err.Error())
		return false, bcnmafiacommon.E000700001, bcnmafiacommon.E000700001Msg, bmlmafiamem.MpagMmbInfoReply{}
	}

	// 관심분야 목록 - 선택한 것, 선택하지 않은 것 별개 이미지
	subQuery := db.Select("com_cd, com_cd_nm, refn_value_1, refn_value_2").Table("com_cd_info cci").Where("cci.com_cd_grp_id = 'CM004' AND cci.use_yn = 'Y'")
	dbCncrnSphr := db.Select(`cc.com_cd_nm,
								CASE WHEN ISNULL(mcs.cncrn_sphr_cd) = 0 THEN mcs.cncrn_sphr_cd ELSE cc.com_cd END AS cncrn_sphr_cd,
								CASE WHEN ISNULL(mcs.cncrn_sphr_cd) = 0 THEN cc.refn_value_1 ELSE cc.refn_value_2 END AS img_url`)
	dbCncrnSphr = dbCncrnSphr.Table("(?) as cc", subQuery)
	dbCncrnSphr = dbCncrnSphr.Joins("LEFT OUTER JOIN mmb_cncrn_sphr mcs ON mcs.cncrn_sphr_cd = cc.com_cd AND mcs.mmb_reg_id = ?", pMmbInfo.MmbRegId)
	dbCncrnSphr = dbCncrnSphr.Scan(&mpagMmbInfoReply.CncrnSphrList)
	if err := dbCncrnSphr.Scan(&mpagMmbInfoReply.CncrnSphrList).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MpagMmbInfoInq-->cncrnSphrList MmbRegid : ", pMmbInfo.MmbRegId, err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700023, err.Error())
		return false, bcnmafiacommon.E000700001, bcnmafiacommon.E000700001Msg, bmlmafiamem.MpagMmbInfoReply{}
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if mpagMmbInfoReply.CncrnSphrList == nil {
		mpagMmbInfoReply.CncrnSphrList = make([]bmlmafiamem.CncrnSphrList, 0)
	}

	//// 회원의 카르텔 개설 가능여부
	//mpagMmbInfoReply.BasicInfo.CartOpenPosbYn, enc = getCartOpenPosbYN(db, pMmbInfo)
	//if enc != nil {
	//	return false, enc.Code(), enc.Msg(), bmlmafiamem.MpagMmbInfoReply{}
	//}

	return true, "", "", mpagMmbInfoReply
}

// NftCrdListInq : NFT카드 목록 정보 조회
// @Summary : 해당 회원의 현재 보유중인 NFT 카드 목록 조회 Mafia_101-1
// @Description : 보유중인 카드의 이미지 목록
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pNftCrdListReq *bmlmafiamem.NftCrdListReq
// @Return bool, string, string, bmlmafiamem.NftCrdListReply
func NftCrdListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pNftCrdListReq *bmlmafiamem.NftCrdListReq) (bool, string, string, bmlmafiamem.NftCrdListReply) {

	var nftCrdListReply bmlmafiamem.NftCrdListReply

	dbNftCrdList := db.Scopes(utility.MblePaginate(int(pNftCrdListReq.PageNo), int(pNftCrdListReq.Pagerecnum), "nc.nft_crd_grd_cd ASC"))
	dbNftCrdList = dbNftCrdList.Select("nc.nft_crd_no, nci.img_logic_path").Table("nft_crd nc")
	dbNftCrdList = dbNftCrdList.Joins("INNER JOIN nft_crd_img nci ON nc.nft_crd_reg_id = nci.nft_crd_reg_id")
	dbNftCrdList = dbNftCrdList.Joins("INNER JOIN mmb_info mi ON nc.cur_ownr_mmb_reg_id = mi.mmb_reg_id AND mi.mmb_reg_id = ? AND mi.mmb_st_cd IN ('MB00500005')", pMmbInfo.MmbRegId)
	dbNftCrdList = dbNftCrdList.Where("nc.nft_crd_st_cd = 'NF00300004' AND nc.nft_crd_dv_cd IN('NF00100001', 'NF00100002', 'NF00100003', 'NF00100005')")
	if err := dbNftCrdList.Scan(&nftCrdListReply.NftCrdList).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftCrdListInq-->nftCrdList MmbRegId :", pMmbInfo.MmbRegId, err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700002, err.Error())
		return false, bcnmafiacommon.E000700002, bcnmafiacommon.E000700002Msg, bmlmafiamem.NftCrdListReply{}
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if nftCrdListReply.NftCrdList == nil {
		nftCrdListReply.NftCrdList = make([]bmlmafiamem.NftCrdList, 0)
	}

	return true, "", "", nftCrdListReply
}

// ProfInfoSave : 프로필정보저장
// @Summary : Mafia_101에서 세팅한 대로 프로필정보를 저장 Mafia_101의 저장
// @Description : 변경된 프로필 저장
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pProfInfoSaveReq *bmlmafiamem.ProfInfoSaveReq
// @Return bool, string, string
func ProfInfoSave(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pProfInfoSaveReq *bmlmafiamem.ProfInfoSaveReq) (bool, string, string) {

	var (
		profCrdId string
	)

	// 트랜잭션 Start
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 회원의 선택한 프로필 nft카드
	err := tx.Select("nft_crd_reg_id").Table("nft_crd").Where("nft_crd_no = ? AND cur_ownr_mmb_reg_id = ? AND nft_crd_dv_cd IN('NF00100001', 'NF00100002', 'NF00100003', 'NF00100005') AND nft_crd_st_cd = 'NF00300004'", pProfInfoSaveReq.NftCrdNo, pMmbInfo.MmbRegId).Find(&profCrdId).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "ProfInfoSave-->nftCrdId MmbRegId : ", pMmbInfo.MmbRegId, err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700003, err.Error())
		tx.Rollback()
		return false, bcnmafiacommon.E000700003, bcnmafiacommon.E000700003Msg
	}
	// 프로필nft카드 업데이트
	srvrTime, _ := utility.GetSrvrTime(db)
	if strings.Compare(profCrdId, "") != 0 {
		dbProfCrdUpdt := tx.Table("mmb_info").Where("mmb_no = ? AND mmb_st_cd IN ('MB00500005')", pProfInfoSaveReq.MmbNo)
		err = dbProfCrdUpdt.Update("prof_nft_crd_reg_id", profCrdId).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ProfInfoSave-->profCrdSave", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700003, err.Error())
			tx.Rollback()
			return false, bcnmafiacommon.E000700003, bcnmafiacommon.E000700003Msg
		}
	}

	// 상태메시지 변경
	dbProfUpdt := tx.Table("mmb_info").Where("mmb_no = ? AND mmb_st_cd IN ('MB00500005')", pProfInfoSaveReq.MmbNo)
	err = dbProfUpdt.Updates(map[string]interface{}{
		"st_msg": pProfInfoSaveReq.StMsg,
		"moddt":  srvrTime,
		"modifr": pMmbInfo.MmbRegId,
	}).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ProfInfoSave-->profBasicSave", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700003, err.Error())
		tx.Rollback()
		return false, bcnmafiacommon.E000700003, bcnmafiacommon.E000700003Msg
	}

	// 관심분야 초기화
	dbCncrnDel := tx.Where("mmb_reg_id = ?", pMmbInfo.MmbRegId)
	err = dbCncrnDel.Delete(dbmlmafiamem.MmbCncrnSphr{}).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ProfInfoSave-->CncrnDel-->Delete", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700003, err.Error())
		tx.Rollback()
		return false, bcnmafiacommon.E000700003, bcnmafiacommon.E000700003Msg
	}

	if len(pProfInfoSaveReq.PrCncrnSphrList) > 0 {

		// 관심분야 재설정
		var mmbCncrnSphr []dbmlmafiamem.MmbCncrnSphr
		mmbCncrnSphr = make([]dbmlmafiamem.MmbCncrnSphr, len(pProfInfoSaveReq.PrCncrnSphrList))
		for idx, value := range pProfInfoSaveReq.PrCncrnSphrList {
			mmbCncrnSphr[idx].MmbRegId = pMmbInfo.MmbRegId
			mmbCncrnSphr[idx].CncrnSphrCd = value.CncrnSphrCd
			mmbCncrnSphr[idx].Regdt = srvrTime
		}

		if err = tx.Create(&mmbCncrnSphr).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ProfInfoSave-->CncrnCre-->Create", err.Error())
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700003, err.Error())
			return false, bcnmafiacommon.E000700003, bcnmafiacommon.E000700003Msg
		}

	} else {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ProfInfoSave->CncrnCre-->none Cncrncre")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700024)
		return false, bcnmafiacommon.E000700024, bcnmafiacommon.E000700024Msg
	}

	// 트랜잭션 COMMIT or 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ProfInfoSave->Commit Error", txErr.Error())
		return false, bcnmafiacommon.E000700003, bcnmafiacommon.E000700003Msg
	}

	return true, "", ""
}

// ProfMafCrdSettpReqJob : 프로필 마피아 카드 설정 요청 작업
// @Summary : 회원의 프로필 마피아 카드 설정 정보를 변경한다
// @Description : 변경된 프로필 저장
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pProfMafCrdSettp *bmlmafiamem.ProfMafCrdSettp
// @Return bool, string, string
func ProfMafCrdSettpReqJob(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pProfMafCrdSettp *bmlmafiamem.ProfMafCrdSettp) (bool, string, string) {

	srvrTime, _ := utility.GetSrvrTime(db)

	// 들어온 설정여부 유효성 확인
	upperSettpYn := strings.ToUpper(pProfMafCrdSettp.SettpYn)
	if strings.Compare(upperSettpYn, "N") != 0 && strings.Compare(upperSettpYn, "Y") != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "ProfMafCrdSettpReqJob-->compare upperSettpYn", upperSettpYn)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700003)
		return false, bcnmafiacommon.E000700003, bcnmafiacommon.E000700003Msg
	}

	// 프로필 카드 등록 해제
	if strings.Compare(pProfMafCrdSettp.NftCrdNo, "") == 0 || strings.Compare(upperSettpYn, "N") == 0 {
		dbMmbInfoUpdates := db.Table("mmb_info").Where("mmb_reg_id = ?", pMmbInfo.MmbRegId).Updates(map[string]interface{}{
			"prof_nft_crd_reg_id": "",
			"moddt":               srvrTime,
		})

		if err := dbMmbInfoUpdates.Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "ProfMafCrdSettpReqJob-->dbMmbInfoUpdates.Updates", "mmb_reg_id", pMmbInfo.MmbRegId)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700003, err.Error())
			return false, bcnmafiacommon.E000700003, bcnmafiacommon.E000700003Msg
		}

		if dbMmbInfoUpdates.RowsAffected == 0 {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "ProfMafCrdSettpReqJob-->dbMmbInfoUpdates.Updates result", dbMmbInfoUpdates.RowsAffected)
		}
	} else {
		var crdRegId string
		dbCrdInfo := db.Select("nft_crd_reg_id").Table("nft_crd").Where("nft_crd_no = ? AND cur_ownr_mmb_reg_id = ? AND nft_crd_dv_cd != ?", pProfMafCrdSettp.NftCrdNo, pMmbInfo.MmbRegId, bcnmafiacommon.CardUt).Take(&crdRegId)
		if err := dbCrdInfo.Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "ProfMafCrdSettpReqJob-->dbCrdInfo.Take", "mmb_reg_id", pMmbInfo.MmbRegId)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700003, err.Error())
			return false, bcnmafiacommon.E000700003, bcnmafiacommon.E000700003Msg
		}

		dbUpdateMmbInfo := db.Table("mmb_info").Where("mmb_reg_id = ?", pMmbInfo.MmbRegId).UpdateColumns(map[string]interface{}{
			"prof_nft_crd_reg_id": crdRegId,
			"moddt":               srvrTime,
		})

		if err := dbUpdateMmbInfo.Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "ProfMafCrdSettpReqJob-->dbUpdateMmbInfo.Updates", "mmb_reg_id", pMmbInfo.MmbRegId)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700003, err.Error())
			return false, bcnmafiacommon.E000700003, bcnmafiacommon.E000700003Msg
		}

		if dbUpdateMmbInfo.RowsAffected == 0 {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "ProfMafCrdSettpReqJob-->dbUpdateMmbInfo.Updates result", dbUpdateMmbInfo.RowsAffected)
		}
	}

	return true, "", ""
}

// FrndListInq : 친구목록조회
// @Summary : Mafia_102
// @Description : 해당회원의 친구목록 각 친구별 프로필이미지, 상태메시지 친구알림, 친구취소
// @Param db *gorm.DB,  pMmbInfo bmlmafiamem.MmbInfo, pFrndListReq *bmlmafiamem.FrndListReq
// @Return bool, string, string, bmlmafiamem.FrndListReply,
func FrndListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pFrndListReq *bmlmafiamem.FrndListReq) (bool, string, string, bmlmafiamem.FrndListReply) {

	var frndListReply bmlmafiamem.FrndListReply

	subQuery := db.Select("mmb_reg_id, mmb_no, nick, st_msg").Table("mmb_info").Where("mmb_st_cd = 'MB00500005'")
	dbFrndList := db.Scopes(utility.MblePaginate(int(pFrndListReq.PageNo), int(pFrndListReq.Pagerecnum), "mf.regdt ASC"))
	dbFrndList = dbFrndList.Select("mi.mmb_no, IFNULL(mpi.file_logic_path, '') as img_logic_path, mi.nick, IFNULL(mi.st_msg, '') as st_msg,  mf.notc_yn")
	dbFrndList = dbFrndList.Table("(?) as mi", subQuery)
	dbFrndList = dbFrndList.Joins("LEFT OUTER JOIN mmb_prof_img mpi ON mpi.mmb_reg_id = mi.mmb_reg_id AND mpi.img_resol_cd = 'CM00300001'")
	dbFrndList = dbFrndList.Joins("INNER JOIN mmb_frnd mf ON mf.mmb_frnd_reg_id = mi.mmb_reg_id AND mf.mmb_reg_id = ?", pMmbInfo.MmbRegId)
	dbFrndList = dbFrndList.Joins("INNER JOIN mmb_info mi2 ON mi2.mmb_reg_id = mf.mmb_reg_id AND mi2.mmb_no = ? AND mi2.mmb_st_cd = 'MB00500005' AND mi.nick LIKE ?", pFrndListReq.MmbNo, "%"+strings.TrimSpace(pFrndListReq.Srchw)+"%")
	if err := dbFrndList.Scan(&frndListReply.FrndList).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "FrndListInq-->FrndList", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700004, err.Error())
		return false, bcnmafiacommon.E000700004, bcnmafiacommon.E000700004Msg, bmlmafiamem.FrndListReply{}
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if frndListReply.FrndList == nil {
		frndListReply.FrndList = make([]bmlmafiamem.FrndList, 0)
	}

	return true, "", "", frndListReply
}

// NotiMttrNotcSettp : 공지사항알림설정/해제
// @Summary : Mafia_105 기본알림
// @Description : 마피아 공지사항알림 on/off
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pNotiMttrNotcReq *bmlmafiamem.NotiMttrNotcReq
// @Return bool, string, string
func NotiMttrNotcSettp(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pNotiMttrNotcReq *bmlmafiamem.NotiMttrNotcReq) (bool, string, string) {

	// 알림여부
	notiNotcYn := strings.ToUpper(strings.TrimSpace(pNotiMttrNotcReq.NotiNotcYn))

	// 요청으로 들어온 알림여부 값 체크
	if strings.Compare(notiNotcYn, "Y") != 0 && strings.Compare(notiNotcYn, "N") != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "notiNotcYn-->Compare notiNotcYn : ", pNotiMttrNotcReq.NotiNotcYn, "'notiNotcYn' is not Y or N")
		return false, bcnmafiacommon.E000700005, bcnmafiacommon.E000700005Msg
	}

	srvrTime, _ := utility.GetSrvrTime(db)
	dbNotiSett := db.Table("mmb_info").Where("mmb_no = ? AND mmb_st_cd IN ('MB00500005')", pNotiMttrNotcReq.MmbNo)
	err := dbNotiSett.Updates(map[string]interface{}{
		"sys_noti_notc_yn": notiNotcYn,
		"moddt":            srvrTime,
		"modifr":           pMmbInfo.MmbRegId,
	}).Error

	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NotiMttrNotcSettp-->Updates", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700006, err.Error())
		return false, bcnmafiacommon.E000700006, bcnmafiacommon.E000700006Msg
	}

	return true, "", ""
}

// StkPtclNotcSettp : 스테이킹내역알림설정/해제
// @Summary : Mafia_105 기본알림
// @Description : 회원본인의 스테이킹 내역 알림 on/off
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pStkPtclNotcReq *bmlmafiamem.StkPtclNotcReq
// @Return bool, string, string
func StkPtclNotcSettp(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pStkPtclNotcReq *bmlmafiamem.StkPtclNotcReq) (bool, string, string) {

	// 알림여부
	stkNotcYn := strings.ToUpper(strings.TrimSpace(pStkPtclNotcReq.StkNotcYn))

	// 요청으로 들어온 알림여부 값 체크
	if strings.Compare(stkNotcYn, "Y") != 0 && strings.Compare(stkNotcYn, "N") != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "stkNotcYn-->Compare, stkNotcYn : ", pStkPtclNotcReq.StkNotcYn, "'stkNotcYn' is not Y or N")
		return false, bcnmafiacommon.E000700005, bcnmafiacommon.E000700005Msg
	}

	srvrTime, _ := utility.GetSrvrTime(db)
	dbStkSett := db.Table("mmb_info").Where("mmb_no = ? AND mmb_st_cd IN ('MB00500005')", pStkPtclNotcReq.MmbNo)
	err := dbStkSett.Updates(map[string]interface{}{
		"stk_notc_yn": stkNotcYn,
		"moddt":       srvrTime,
		"modifr":      pMmbInfo.MmbRegId,
	}).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StkPtclNotcSettp-->Updates", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700006, err.Error())
		return false, bcnmafiacommon.E000700006, bcnmafiacommon.E000700006Msg
	}
	return true, "", ""
}

// NotiNotcCartListInq : 공지글알림카르텔목록조회
// @Summary : Mafia_105 카르텔 알림 - Mafia_107
// @Description : 해당회원이 가입한 카르텔목록
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pNotiNotcCartListReq *bmlmafiamem.NotiNotcCartListReq
// @Return bool, string, string, bmlmafiamem.NotiNotcCartListReply
func NotiNotcCartListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pNotiNotcCartListReq *bmlmafiamem.NotiNotcCartListReq) (bool, string, string, bmlmafiamem.NotiNotcCartListReply) {

	var notiNotcCartListReply bmlmafiamem.NotiNotcCartListReply

	//공지글알림카르텔목록
	dbNotiNotcCartList := db.Select(`
	c.cart_no, c.cart_nm, mnc.noti_notc_yn
	`)
	dbNotiNotcCartList = dbNotiNotcCartList.Table("cart c")
	dbNotiNotcCartList = dbNotiNotcCartList.Joins("INNER JOIN mmb_ntry_cart mnc ON c.cart_reg_id = mnc.cart_reg_id AND mnc.cart_ntry_st_cd = 'CA00300004'")
	dbNotiNotcCartList = dbNotiNotcCartList.Joins("INNER JOIN mmb_info mi ON mnc.mmb_reg_id = mi.mmb_reg_id AND mi.mmb_reg_id = ? AND mi.mmb_st_cd IN ('MB00500005')", pMmbInfo.MmbRegId)
	dbNotiNotcCartList = dbNotiNotcCartList.Where("mi.mmb_no = ? AND c.cart_st_cd = 'CA00100002' ORDER BY ntry_aprdt ASC", pNotiNotcCartListReq.MmbNo)
	dbNotiNotcCartList = dbNotiNotcCartList.Scan(&notiNotcCartListReply.NotiCartList)
	if err := dbNotiNotcCartList.Scan(&notiNotcCartListReply.NotiCartList).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NotiNotcCartListInq-->CartList MmbNo : ", pNotiNotcCartListReq.MmbNo, err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700007, err.Error())
		return false, bcnmafiacommon.E000700007, bcnmafiacommon.E000700007Msg, bmlmafiamem.NotiNotcCartListReply{}
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if notiNotcCartListReply.NotiCartList == nil {
		notiNotcCartListReply.NotiCartList = make([]bmlmafiamem.NotiCartList, 0)
	}

	return true, "", "", notiNotcCartListReply
}

// NotiAtclNotcSettp : 공지글알림설정/해제
// @Summary : Mafia_107
// @Description : 가입한 카르텔별 공지사항알림 on/off
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pNotiAtclNotcReq *bmlmafiamem.NotiAtclNotcReq
// @Return bool, string, string
func NotiAtclNotcSettp(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pNotiAtclNotcReq *bmlmafiamem.NotiAtclNotcReq) (bool, string, string) {

	// 알림여부
	notiNotcYn := strings.ToUpper(strings.TrimSpace(pNotiAtclNotcReq.NotiNotcYn))

	// 요청으로 들어온 알림여부 값 체크
	if strings.Compare(notiNotcYn, "Y") != 0 && strings.Compare(notiNotcYn, "N") != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "notiNotcYn-->Compare, notiNotcYn : ", pNotiAtclNotcReq.NotiNotcYn, "'notiNotcYn' is not Y or N")
		return false, bcnmafiacommon.E000700005, bcnmafiacommon.E000700005Msg
	}
	// 공지글알림설정
	srvrTime, _ := utility.GetSrvrTime(db)
	subquery := db.Select("cart_reg_id").Table("cart").Where("cart_no = ?", pNotiAtclNotcReq.CartNo)
	dbNotiAtclNotc := db.Table("mmb_ntry_cart")
	dbNotiAtclNotc = dbNotiAtclNotc.Where("mmb_reg_id = ? AND cart_reg_id = (?)", pMmbInfo.MmbRegId, subquery)
	err := dbNotiAtclNotc.Updates(map[string]interface{}{
		"noti_notc_yn": notiNotcYn,
		"moddt":        srvrTime,
		"modifr":       pMmbInfo.MmbRegId,
	}).Error

	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NotiAtclNotcSettp-->Updates", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700006, err.Error())
		return false, bcnmafiacommon.E000700006, bcnmafiacommon.E000700006Msg
	}

	return true, "", ""
}

// ComentNotcCartListInq : 댓글알림카르텔목록조회
// @Summary : Mafia_105 댓글알림
// @Description : 해당회원이 가입한 카르텔목록
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pComentNotcCartListReq *bmlmafiamem.ComentNotcCartListReq
// @Return bool, string, string, bmlmafiamem.ComentNotcCartListReply
func ComentNotcCartListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pComentNotcCartListReq *bmlmafiamem.ComentNotcCartListReq) (bool, string, string, bmlmafiamem.ComentNotcCartListReply) {

	var comentNotcCartListReply bmlmafiamem.ComentNotcCartListReply

	// 댓글알림카르텔목록
	dbCmtNotcCartList := db.Select(`
	c.cart_no, c.cart_nm, mnc.coment_notc_yn
	`)
	dbCmtNotcCartList = dbCmtNotcCartList.Table("cart c")
	dbCmtNotcCartList = dbCmtNotcCartList.Joins("INNER JOIN mmb_ntry_cart mnc ON c.cart_reg_id = mnc.cart_reg_id AND mnc.cart_ntry_st_cd = 'CA00300004'")
	dbCmtNotcCartList = dbCmtNotcCartList.Joins("INNER JOIN mmb_info mi ON mnc.mmb_reg_id = mi.mmb_reg_id AND mi.mmb_reg_id = ? AND mi.mmb_st_cd IN ('MB00500005')", pMmbInfo.MmbRegId)
	dbCmtNotcCartList = dbCmtNotcCartList.Where("mi.mmb_no = ? AND c.cart_st_cd = 'CA00100002' ORDER BY ntry_aprdt ASC", pComentNotcCartListReq.MmbNo)
	dbCmtNotcCartList = dbCmtNotcCartList.Scan(&comentNotcCartListReply.ComentCartList)
	if err := dbCmtNotcCartList.Scan(&comentNotcCartListReply.ComentCartList).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ComentNotcCartListInq-->CartList", dbCmtNotcCartList.Error.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700007, err.Error())
		return false, bcnmafiacommon.E000700007, bcnmafiacommon.E000700007Msg, bmlmafiamem.ComentNotcCartListReply{}
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if comentNotcCartListReply.ComentCartList == nil {
		comentNotcCartListReply.ComentCartList = make([]bmlmafiamem.ComentCartList, 0)
	}

	return true, "", "", comentNotcCartListReply
}

// ComentNotcSettp : 댓글알림설정/해제
// @Summary : Mafia_107(댓글알림)
// @Description : 가입한 카르텔별 댓글아림 on/off
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pComentNotcReq *bmlmafiamem.ComentNotcReq
// @Return bool, string, string
func ComentNotcSettp(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pComentNotcReq *bmlmafiamem.ComentNotcReq) (bool, string, string) {

	// 알림여부
	comentNotcYn := strings.ToUpper(strings.TrimSpace(pComentNotcReq.ComentNotcYn))

	// 요청으로 들어온 알림여부 값 체크
	if strings.Compare(comentNotcYn, "Y") != 0 && strings.Compare(comentNotcYn, "N") != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "comentNotcYn-->Compare, comentNotcYn : ", pComentNotcReq.ComentNotcYn, "'comentNotcYn' is not Y or N")
		return false, bcnmafiacommon.E000700005, bcnmafiacommon.E000700005Msg
	}

	// 댓글알림설정
	srvrTime, _ := utility.GetSrvrTime(db)
	subquery := db.Select("cart_reg_id").Table("cart").Where("cart_no = ?", pComentNotcReq.CartNo)
	dbComentNotc := db.Table("mmb_ntry_cart")
	dbComentNotc = dbComentNotc.Where("mmb_reg_id = ? AND cart_reg_id = (?)", pMmbInfo.MmbRegId, subquery)
	err := dbComentNotc.Updates(map[string]interface{}{
		"coment_notc_yn": comentNotcYn,
		"moddt":          srvrTime,
		"modifr":         pMmbInfo.MmbRegId,
	}).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ComentNotcSettp-->Updates", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700006, err.Error())
		return false, bcnmafiacommon.E000700006, bcnmafiacommon.E000700006Msg
	}

	return true, "", ""
}

// ActInfoRlseSettp : 활동정보공개설정/해제
// @Summary : Mafia_111 제한
// @Description : 타회원이 나를 조회했을때 가입한 카르텔 목록 보여주기 on/off
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pActInfoRlseReq *bmlmafiamem.ActInfoRlseReq
// @Return bool, string, string
func ActInfoRlseSettp(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pActInfoRlseReq *bmlmafiamem.ActInfoRlseReq) (bool, string, string) {

	// 알림여부
	actInfoNotcYn := strings.ToUpper(strings.TrimSpace(pActInfoRlseReq.ActInfoRlseYn))

	// 요청으로 들어온 알림여부 값 체크
	if strings.Compare(actInfoNotcYn, "Y") != 0 && strings.Compare(actInfoNotcYn, "N") != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "actInfoNotcYn-->Compare, actInfoNotcYn : ", pActInfoRlseReq.ActInfoRlseYn, "'actInfoNotcYn' is not Y or N")
		return false, bcnmafiacommon.E000700005, bcnmafiacommon.E000700005Msg
	}

	// 활동정보공개 설정
	srvrTime, _ := utility.GetSrvrTime(db)
	dbActInfoRlse := db.Table("mmb_info mi")
	dbActInfoRlse = dbActInfoRlse.Where("mi.mmb_no = ? AND mi.mmb_st_cd IN ('MB00500005')", pActInfoRlseReq.MmbNo)
	err := dbActInfoRlse.Updates(map[string]interface{}{
		"act_info_rlse_yn": actInfoNotcYn,
		"moddt":            srvrTime,
		"modifr":           pMmbInfo.MmbRegId,
	}).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ActInfoRlseSettp-->Updates", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700008, err.Error())
		return false, bcnmafiacommon.E000700008, bcnmafiacommon.E000700008Msg
	}

	return true, "", ""
}

// BlkMmbListInq : 차단회원목록조회
// @Summary : Mafia_112
// @Description : 차단한 회원 목록 - 프로필이미지, 닉네임, 상태메시지, 차단해제버튼
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pBlkMmbListReq *bmlmafiamem.BlkMmbListReq
// @Return bool, string, string, bmlmafiamem.BlkMmbListReply
func BlkMmbListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pBlkMmbListReq *bmlmafiamem.BlkMmbListReq) (bool, string, string, bmlmafiamem.BlkMmbListReply) {

	var blkMmbListReply bmlmafiamem.BlkMmbListReply

	subQuery := db.Select("mmb_reg_id, mmb_no, nick, st_msg").Table("mmb_info").Where("mmb_st_cd = 'MB00500005'")
	dbNblkMmbList := db.Scopes(utility.MblePaginate(int(pBlkMmbListReq.PageNo), int(pBlkMmbListReq.Pagerecnum), "mb.blkfrddt ASC"))
	dbNblkMmbList = dbNblkMmbList.Select("mi.mmb_no, mi.nick, mi.st_msg, mpi.file_logic_path as img_logic_path")
	dbNblkMmbList = dbNblkMmbList.Table("(?) as mi", subQuery)
	dbNblkMmbList = dbNblkMmbList.Joins("LEFT OUTER JOIN mmb_prof_img mpi ON mpi.mmb_reg_id = mi.mmb_reg_id AND mpi.img_resol_cd = 'CM00300001'")
	dbNblkMmbList = dbNblkMmbList.Joins("INNER JOIN mmb_blk mb ON mb.blk_mmb_reg_id = mi.mmb_reg_id AND mb.mmb_reg_id = ?", pMmbInfo.MmbRegId)
	dbNblkMmbList = dbNblkMmbList.Joins("INNER JOIN mmb_info mi2 ON mi2.mmb_reg_id = mb.mmb_reg_id AND mi2.mmb_no = ? AND mi2.mmb_st_cd = 'MB00500005'", pBlkMmbListReq.MmbNo)
	if err := dbNblkMmbList.Scan(&blkMmbListReply.BlkMmbList).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "BlkMmbListInq-->blkMmbList MmbNo : ", pBlkMmbListReq.MmbNo, err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700009, err.Error())
		return false, bcnmafiacommon.E000700009, bcnmafiacommon.E000700009Msg, bmlmafiamem.BlkMmbListReply{}
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if blkMmbListReply.BlkMmbList == nil {
		blkMmbListReply.BlkMmbList = make([]bmlmafiamem.BlkMmbList, 0)
	}

	return true, "", "", blkMmbListReply
}

// BlkMmbSettp : 차단회원해제
// @Summary : Mafia_112 - 차단해제 버튼
// @Description : 차단했던 회원을 차단 해제 Delete
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pNotiNotcCartListReq *bmlmafiamem.BlkMmbSettpReq
// @Return bool, string, string
func BlkMmbSettp(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pNotiNotcCartListReq *bmlmafiamem.BlkMmbSettpReq) (bool, string, string) {

	subQuery := db.Select("mmb_reg_id").Table("mmb_info").Where("mmb_no = ? AND mmb_st_cd = 'MB00500005'", pNotiNotcCartListReq.BlkMmbNo)
	err := db.Where("mmb_reg_id = ? AND blk_mmb_reg_id = (?)", pMmbInfo.MmbRegId, subQuery).Delete(dbmlmafiamem.MmbBlk{}).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "BlkMmbSettp-->Delete", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700010, err.Error())
		return false, bcnmafiacommon.E000700010, bcnmafiacommon.E000700010Msg
	}
	return true, "", ""
}

// NotiMttrListInq : 공지사항목록조회
// @Summary : Mafia_113
// @Description : 마피아 공지사항 조회
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pNotiMttrListReq *bmlmafiamem.NotiMttrListReq
// @Return bool, string, string, bmlmafiamem.NotiMttrListReply
func NotiMttrListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pNotiMttrListReq *bmlmafiamem.NotiMttrListReq) (bool, string, string, bmlmafiamem.NotiMttrListReply) {

	var (
		notiMttrListReply bmlmafiamem.NotiMttrListReply
	)

	srvrTime, _ := utility.GetSrvrTime(db)
	//dbNotiMttrList := db.Scopes(utility.MblePaginate(int(pNotiMttrListReq.PageNo), int(pNotiMttrListReq.Pagerecnum), "nm.regdt DESC"))
	dbNotiMttrList := db.Select("nm.noti_no, nm.noti_title, DATE_FORMAT(nm.regdt, '%Y-%m-%d %h:%i:%s') as regdt, IF(DATEDIFF(?, nm.regdt) <= 3, 'Y', 'N') as 'newNoti'", srvrTime).Table("noti_mttr nm").Order(`nm.regdt DESC, nm.moddt DESC`)
	if err := dbNotiMttrList.Scan(&notiMttrListReply.NotiMttrList).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NotiMttrListInq-->notiMttrList", dbNotiMttrList.Error.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700011, err.Error())
		return false, bcnmafiacommon.E000700011, bcnmafiacommon.E000700011Msg, bmlmafiamem.NotiMttrListReply{}
	}

	err, sp := new(page.SimplyPageInfo).SimplyPagination(dbNotiMttrList, pNotiMttrListReq.PageNo, pNotiMttrListReq.Pagerecnum, &notiMttrListReply.NotiMttrList)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NotiMttrListInq-->notiMttrList-->Scan", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000700001, err.Error())
		return false, bcnmafiacommon.E000700011, bcnmafiacommon.E000700011Msg, bmlmafiamem.NotiMttrListReply{}
	}

	notiMttrListReply.PageInfo = sp

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if notiMttrListReply.NotiMttrList == nil {
		notiMttrListReply.NotiMttrList = make([]bmlmafiamem.NotiMttrList, 0)
	}

	return true, "", "", notiMttrListReply
}

// NotiMttrInfoInq : 공지사항정보조회
// @Summary : Mafia_114
// @Description : 마피아 각 공지사항 하위 정보
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pNotiMttrInfoReq *bmlmafiamem.NotiMttrInfoReq
// @Return bool, string, string, bmlmafiamem.NotiMttrInfoReply
func NotiMttrInfoInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pNotiMttrInfoReq *bmlmafiamem.NotiMttrInfoReq) (bool, string, string, bmlmafiamem.NotiMttrInfoReply) {

	var notiMttrInfoReply bmlmafiamem.NotiMttrInfoReply

	dbNotiMttrInfo := db.Select("nm.noti_ctt").Table("noti_mttr nm").Where("nm.noti_no = ?", pNotiMttrInfoReq.NotiNo)

	if err := dbNotiMttrInfo.Find(&notiMttrInfoReply.NotiCtt).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NotiMttrInfoInq-->notiMttrInfo", dbNotiMttrInfo.Error.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700012, err.Error())
		return false, bcnmafiacommon.E000700012, bcnmafiacommon.E000700012Msg, bmlmafiamem.NotiMttrInfoReply{}
	}

	return true, "", "", notiMttrInfoReply
}

// FaqCtgrListInq : FAQ카테고리목록조회
// @Summary : Mafia_115 - 자주 묻는 질문, 회원가입, 카르텔
// @Description : FAQ 최상단 카테고리 목록
// @Param db *gorm.DB,
// @Return bool, string, string, bmlmafiamem.CtgrListReply
func FaqCtgrListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCtgrListReq *bmlmafiamem.CtgrListReq) (bool, string, string, bmlmafiamem.CtgrListReply) {

	var ctgrListReply bmlmafiamem.CtgrListReply

	dbCtgrList := db.Select("fi.faq_no, fi.title").Table("faq_info fi").Where("fi.faq_dv_cd = 'CR00100001'").Order("fi.srt_seq asc")
	if err := dbCtgrList.Scan(&ctgrListReply.FaqCtgrList).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "FaqCtgrListInq-->faqCtgrList", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700013, err.Error())
		return false, bcnmafiacommon.E000700013, bcnmafiacommon.E000700013Msg, bmlmafiamem.CtgrListReply{}
	}
	return true, "", "", ctgrListReply
}

// FaqListInq : 카테고리별FAQ목록조회
// @Summary : Mafia_115 - 마피아 카르텔 가입, 회원가입, 2차 PIN 인증
// @Description : FAQ 최상단 카테고리의 하위 목록
// @Param db *gorm.DB, pFaqCtgrListReq *bmlmafiamem.FaqCtgrListReq
// @Return bool, string, string, bmlmafiamem.FaqCtgrListReply
func FaqListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pFaqCtgrListReq *bmlmafiamem.FaqCtgrListReq) (bool, string, string, bmlmafiamem.FaqCtgrListReply) {

	var faqCtgrListReply bmlmafiamem.FaqCtgrListReply

	if pFaqCtgrListReq.FaqNo >= 1 {
		dbFaqCtgrList := db.Select("fi.faq_no, fi.title").Table("faq_info fi")
		dbFaqCtgrList = dbFaqCtgrList.Where("fi.prts_faq_reg_id = (SELECT faq_reg_id FROM faq_info WHERE faq_no = ?) AND fi.faq_dv_cd = 'CR00100002'", pFaqCtgrListReq.FaqNo).Order("fi.srt_seq asc")
		if err := dbFaqCtgrList.Scan(&faqCtgrListReply.FaqList).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "FaqListInq-->faqList", dbFaqCtgrList.Error.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700014, err.Error())
			return false, bcnmafiacommon.E000700014, bcnmafiacommon.E000700014Msg, bmlmafiamem.FaqCtgrListReply{}
		}

		err, sp := new(page.SimplyPageInfo).SimplyPagination(dbFaqCtgrList, pFaqCtgrListReq.PageNo, pFaqCtgrListReq.Pagerecnum, &faqCtgrListReply.FaqList)
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NotiMttrListInq-->notiMttrList-->Scan", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000700001, err.Error())
			return false, bcnmafiacommon.E000700011, bcnmafiacommon.E000700011Msg, bmlmafiamem.FaqCtgrListReply{}
		}

		faqCtgrListReply.PageInfo = sp

	} else if pFaqCtgrListReq.FaqNo == -1 {
		dbFaqCtgrList := db.Select("fi.faq_no, fi.title").Table("faq_info fi")
		dbFaqCtgrList = dbFaqCtgrList.Where("faq_dv_cd = 'CR00100002'").Order("fi.faq_no asc")
		if err := dbFaqCtgrList.Scan(&faqCtgrListReply.FaqList).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "FaqListInq-->faqList", dbFaqCtgrList.Error.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700014, err.Error())
			return false, bcnmafiacommon.E000700014, bcnmafiacommon.E000700014Msg, bmlmafiamem.FaqCtgrListReply{}
		}

		err, sp := new(page.SimplyPageInfo).SimplyPagination(dbFaqCtgrList, pFaqCtgrListReq.PageNo, pFaqCtgrListReq.Pagerecnum, &faqCtgrListReply.FaqList)
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NotiMttrListInq-->notiMttrList-->Scan", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000700001, err.Error())
			return false, bcnmafiacommon.E000700011, bcnmafiacommon.E000700011Msg, bmlmafiamem.FaqCtgrListReply{}
		}

		faqCtgrListReply.PageInfo = sp
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if faqCtgrListReply.FaqList == nil {
		faqCtgrListReply.FaqList = make([]bmlmafiamem.FaqList, 0)
	}

	return true, "", "", faqCtgrListReply
}

// FaqInfoInq : FAQ정보조회
// @Summary : Mafia_115
// @Description : 각 FAQ별 하위 정보
// @Param db *gorm.DB, pFaqCtgrInfoIReq *bmlmafiamem.FaqCtgrInfoReq
// @Return bool, string, string, bmlmafiamem.FaqCtgrInfoReply
func FaqInfoInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pFaqCtgrInfoIReq *bmlmafiamem.FaqCtgrInfoReq) (bool, string, string, bmlmafiamem.FaqCtgrInfoReply) {

	var faqCtgrInfoReply bmlmafiamem.FaqCtgrInfoReply
	dbFaqCtgrInfo := db.Select("fi.ctt").Table("faq_info fi").Where("faq_no = ?", pFaqCtgrInfoIReq.FaqNo)

	if err := dbFaqCtgrInfo.Find(&faqCtgrInfoReply.FaqCtt).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "FaqInfoInq-->faqInfo", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700015, err.Error())
		return false, bcnmafiacommon.E000700015, bcnmafiacommon.E000700015Msg, bmlmafiamem.FaqCtgrInfoReply{}
	}

	return true, "", "", faqCtgrInfoReply
}

// MmbLgout : 회원로그아웃
// @Summary : MAF_111
// @Description : 계정 로그아웃
// @Param pMmbInfo bmlmafiamem.MmbInfo, pHttp bmlmafiamem.HttpReqNRes
// @Return bool, string, string
func MmbLgout(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pLgoutReqInfo *bmlmafiamem.LgoutReqInfo, pHttp bmlmafiamem.HttpReqNRes, pTokenKey string) (bool, string, string) {

	err := SocLgoutWithDelAppSessTkn(pTokenKey, pHttp)

	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbLgout-->lgout", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcncommon.E000100001, err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}
	// 회원상태체크
	// 소셜로그아웃
	return true, "", ""
}

// MmbWtddt : 회원탈퇴
// @Summary : MAF_111-2
// @Description : MAF_111-2(체크전),(체크후)
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pHttp bmlmafiamem.HttpReqNRes
// @Return bool, string, string
func MmbWtddt(db *gorm.DB, c *gin.Context, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, pMmbInfo bmlmafiamem.MmbInfo, pWtddtReqInfo *bmlmafiamem.WtddtReqInfo, pHttp bmlmafiamem.HttpReqNRes, pTokenKey string) (bool, string, string) {

	var (
		wtddtMmbNtryCartInfos []bmlmafiamem.WtddtMmbNtryCartInfos // 탈퇴회원가입카르텔정보
		//undBosNftCrd          dbmlmafianft.NftCrd                     // 언더보스 NFT 카드 정보
		//bosMmbWlt             dbmlmafiawlt.MmbWlt                     // 언더보스 회원 지갑 정보
		//undbosMmbWlt          dbmlmafiawlt.MmbWlt                     // 언더보스 회원 지갑 정보
		//cartBosInfo           bmlmafiacart.CartBosInfo                // 카르텔 보스 정보
		cntNtryCart int64  = 0 // 가입한카르텔수
		mmbStCd     string     // 회원상태코드
	)

	//// 탈퇴하고자 하는 회원 정보 조회
	//resultFlag, errCd, errMsg, wtddtMmbInfo := GetMmbInfo(db, "", pWtddtReqInfo.MmbNo)
	//if !resultFlag {
	//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbWtddt-->WtddtMmbInfo-->GetMmbInfo-->errCd", errCd)
	//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbWtddt-->WtddtMmbInfo-->GetMmbInfo-->errMsg", errMsg)
	//	return false, bcncommon.E000100001, bcncommon.E000100001Msg
	//}

	// 마피아 가입 상태 조회
	srvrTime, _ := utility.GetSrvrTime(db)
	d2 := db.Select("mi.mmb_st_cd").Table("mmb_info mi").Where("mi.mmb_reg_id = ?", pMmbInfo.MmbRegId)
	if err := d2.Find(&mmbStCd).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbWtddt-->mmbStCd-->Find", err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 탈퇴회원의 가입한 카르텔 수(운영중인 카르텔)
	d1 := db.Select("c.cart_reg_id").Table("cart c")
	d1 = d1.Joins("INNER JOIN mmb_ntry_cart mnc ON c.cart_reg_id = mnc.cart_reg_id AND c.cart_st_cd = 'CA00100002'")
	d1 = d1.Where("mmb_reg_id = ? AND cart_ntry_st_cd IN ('CA00300004', 'CA00300005')", pMmbInfo.MmbRegId)
	d1 = d1.Count(&cntNtryCart)

	enc := SendSocAplRevoke(db, c, pWebAppTokenInfo, pMmbInfo.MmbNo, pMmbInfo.MmbRegId, pWtddtReqInfo.MmbSocCertCd, pWtddtReqInfo.SocCertCd)
	if enc != nil {
		return false, enc.Code(), enc.Msg()
	}

	// 트랜잭션 Start
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 회원가입이 완료된 경우에만 회원탈퇴
	if mmbStCd == "MB00500005" {

		// 가입한 카르텔이 있을 경우
		if cntNtryCart > 0 {

			// 회원 가입 카르텔 정보 조회
			dbSelCartMmbGrdCd := db.Select(`
				mnc.cart_reg_id,
				c.cart_no,
				mnc.cart_mmb_grd_cd,
				mnc.undbos_appott_st_cd,
				mnc.undbos_nft_crd_reg_id
			`)
			dbSelCartMmbGrdCd = dbSelCartMmbGrdCd.Table("cart c")
			dbSelCartMmbGrdCd = dbSelCartMmbGrdCd.Joins("INNER JOIN mmb_ntry_cart mnc ON c.cart_reg_id = mnc.cart_reg_id and c.cart_st_cd = 'CA00100002'")
			dbSelCartMmbGrdCd = dbSelCartMmbGrdCd.Where("mnc.mmb_reg_id = ? AND mnc.cart_ntry_st_cd IN ('CA00300004', 'CA00300005')", pMmbInfo.MmbRegId)

			if err := dbSelCartMmbGrdCd.Scan(&wtddtMmbNtryCartInfos).Error; err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbWtddt-->mmbNtryCart", err.Error())
				return false, bcncommon.E000100001, bcncommon.E000100001Msg
			}

			for _, wtddtMmbNtryCartInfo := range wtddtMmbNtryCartInfos {

				// 마피아 탈퇴자가 언더보스인 경우 카르텔탈퇴 선행
				if strings.Compare(wtddtMmbNtryCartInfo.CartMmbGrdCd, "CA00400002") == 0 && strings.Compare(wtddtMmbNtryCartInfo.UndbosAppottStCd, "CA00500001") == 0 {

					//	// 카르텔 설정 보스 회원 정보 조회
					//	dCartBosInfo := db.Select(`
					//		mi.mmb_reg_id
					//	`)
					//	dCartBosInfo = dCartBosInfo.Table("mmb_info mi")
					//	dCartBosInfo = dCartBosInfo.Joins("inner join mmb_ntry_cart mnc on mnc.mmb_reg_id = mi.mmb_reg_id and mi.mmb_st_cd = 'MB00500005' and mnc.cart_mmb_grd_cd = 'CA00400001'")
					//	dCartBosInfo = dCartBosInfo.Joins("inner join cart ct on ct.cart_reg_id = mnc.cart_reg_id and ct.cart_st_cd = 'CA00100002' and ct.cart_no = ?", wtddtMmbNtryCartInfo.CartNo)
					//	if err := dCartBosInfo.Find(&cartBosInfo).Error; err != nil {
					//		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbWtddt-->cartBosInfo", err.Error())
					//		return false, bcncommon.E000100001, bcncommon.E000100001Msg
					//	}
					//
					//	// 보스 회원 정보 조회
					//	resultFlag, errCd, errMsg, bosMmbInfo := GetMmbInfo(db, cartBosInfo.MmbRegId, "")
					//	if !resultFlag {
					//		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbWtddt-->bosMmbInfo-->GetMmbInfo-->errCd", errCd)
					//		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbWtddt-->bosMmbInfo-->GetMmbInfo-->errMsg", errMsg)
					//		return false, bcncommon.E000100001, bcncommon.E000100001Msg
					//	}
					//
					//	// 언더보스 nft카드 정보 조회
					//	dBosNftCrd := db.Select(`
					//	nc.nft_crd_reg_id,
					//	nc.nft_crd_no,
					//	nc.nft_crd_dv_cd,
					//	nc.nft_crd_grd_cd,
					//	nc.nft_crd_aflt_cd,
					//	nc.nft_crd_nm,
					//	nc.nft_crd_destn,
					//	nc.nft_crd_st_cd,
					//	nc.blkchn_dv_cd,
					//	nc.smctrt_reg_id,
					//	nc.trsn_id,
					//	nc.nft_tkn_id,
					//	nc.cur_ownr_mmb_reg_id,
					//	nc.nft_crd_hold_dv_cd,
					//	nc.utlty_crd_mont_yn,
					//	nc.utlty_crd_istdt,
					//	nc.utlty_crd_mont_reledt,
					//	nc.biz_wlt_reg_id,
					//	nc.regdt,
					//	nc.regr,
					//	nc.moddt,
					//	nc.modifr
					//`)
					//	dBosNftCrd = dBosNftCrd.Table("(select mmb_reg_id, mmb_no from mmb_info where mmb_reg_id = ? and mmb_st_cd = 'MB00500005') mi", pMmbInfo.MmbRegId)
					//	dBosNftCrd = dBosNftCrd.Joins("inner join nft_crd nc on nc.cur_ownr_mmb_reg_id = mi.mmb_reg_id and nc.nft_crd_dv_cd  = 'NF00100002' and nc.nft_crd_st_cd in ('NF00300004','NF00300005') and nc.nft_crd_reg_id = ?", wtddtMmbNtryCartInfo.UndbosNftCrdRegId)
					//
					//	if err := dBosNftCrd.Find(&undBosNftCrd).Error; err != nil {
					//		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbWtddt-->undBosNftCrd", err.Error())
					//		return false, bcncommon.E000100001, bcncommon.E000100001Msg
					//	}
					//
					//	// 보스 지갑 주소 조회
					//	dBosMmbWlt := db.Select(`
					//	mw.mmb_reg_id,
					//	mw.wlt_reg_seq,
					//	mw.blkchn_dv_cd,
					//	mw.coin_tkn_cd,
					//	mw.wlt_nm,
					//	mw.wlt_st_cd,
					//	mw.prvkey_file_path,
					//	mw.wlt_addr,
					//	mw.wlt_psw,
					//	mw.hold_coin_qnt,
					//	mw.regdt,
					//	mw.regr,
					//	mw.moddt,
					//	mw.modifr
					//`)
					//	dBosMmbWlt = dBosMmbWlt.Table("(select mmb_reg_id, mmb_no from mmb_info where mmb_reg_id = ? and mmb_st_cd = 'MB00500005') mi", bosMmbInfo.MmbRegId)
					//	dBosMmbWlt = dBosMmbWlt.Joins("inner join mmb_wlt mw on mw.mmb_reg_id = mi.mmb_reg_id and mw.blkchn_dv_cd  = ? and mw.wlt_st_cd  = 'WL00100001'", undBosNftCrd.BlkchnDvCd)
					//	if err := dBosMmbWlt.Find(&bosMmbWlt).Error; err != nil {
					//		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbWtddt-->bosMmbWlt", err.Error())
					//		return false, bcncommon.E000100001, bcncommon.E000100001Msg
					//	}
					//
					//	// 언더보스 지갑 주소 조회
					//	dUndbosMmbWlt := db.Select(`
					//		mw.mmb_reg_id,
					//		mw.wlt_reg_seq,
					//		mw.blkchn_dv_cd,
					//		mw.coin_tkn_cd,
					//		mw.wlt_nm,
					//		mw.wlt_st_cd,
					//		mw.prvkey_file_path,
					//		mw.wlt_addr,
					//		mw.wlt_psw,
					//		mw.hold_coin_qnt,
					//		mw.regdt,
					//		mw.regr,
					//		mw.moddt,
					//		mw.modifr
					//	`)
					//	dUndbosMmbWlt = dUndbosMmbWlt.Table("(select mmb_reg_id, mmb_no from mmb_info where mmb_reg_id = ? and mmb_st_cd = 'MB00500005') mi", pMmbInfo.MmbRegId)
					//	dUndbosMmbWlt = dUndbosMmbWlt.Joins("inner join mmb_wlt mw on mw.mmb_reg_id = mi.mmb_reg_id and mw.blkchn_dv_cd  = ? and mw.wlt_st_cd  = 'WL00100001'", undBosNftCrd.BlkchnDvCd)
					//	if err := dUndbosMmbWlt.Find(&undbosMmbWlt).Error; err != nil {
					//		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbWtddt-->undbosMmbWlt", err.Error())
					//		return false, bcncommon.E000100001, bcncommon.E000100001Msg
					//	}

					//// 언더보스 A카드가 임명으로 양도된 카드이면 보스에게 양도 처리
					//if strings.Compare(undBosNftCrd.NftCrdHoldDvCd, "NF00900003") == 0 {
					//	srvrTime, _ := utility.GetSrvrTime(db)
					//
					//	// nft카드 정보 변경
					//	dNftCrd := tx.Table("nft_crd").Where("nft_crd_reg_id = ?", undBosNftCrd.NftCrdRegId)
					//	err := dNftCrd.Updates(map[string]interface{}{
					//		"cur_ownr_mmb_reg_id": bosMmbInfo.MmbRegId, // 현재 보유 회원 등록 id
					//		"nft_crd_hold_dv_cd":  "NF00900004",        // NFT카드보유구분코드
					//		"moddt":               srvrTime,            // 수정일
					//		"modifr":              pMmbInfo.MmbRegId,   // 수정자
					//	}).Error
					//	if err != nil {
					//		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbWtddt-->nft_crd-->Updates", err.Error())
					//		tx.Rollback()
					//		return false, "CM00000001", bcncommon.E000100001Msg
					//	}
					//
					//	// nft카드 거래 내역 생성
					//	crdTrscData := dbmlmafianft.NftCrdTrscInfo{
					//		NftTrscRegId:    utility.MakeBizID("N", 5), //NFT거래등록ID
					//		NftCrdRegId:     undBosNftCrd.NftCrdRegId,  //NFT카드등록ID
					//		InoutDvCd:       "CM00600001",              //내외부구분코드
					//		TrscDvCd:        "NF00800004",              //거래구분코드
					//		TnsfMmbRegId:    pMmbInfo.MmbRegId,         //양도회원등록ID
					//		TnsfWltAddr:     undbosMmbWlt.WltAddr,      //양도지갑주소
					//		UdtkMmbRegId:    bosMmbInfo.MmbRegId,       //양수회원등록ID
					//		UdtkWltAddr:     bosMmbWlt.WltAddr,         //양수지갑주소
					//		Trddy:           srvrTime,                  //거래일
					//		TrscCpldt:       srvrTime,                  //거래완료일
					//		NftTrscStCd:     "NF00700008",              //NFT거래상태코드
					//		TrscBlkchnDvCd:  undBosNftCrd.BlkchnDvCd,   //거래블록체인구분코드
					//		TrscCoinTknCd:   "",                        //거래코인토큰코드
					//		TrscCoinQnt:     decimal.NewFromFloat(0.0), //거래코인수량
					//		TrscCommCoinQnt: decimal.NewFromFloat(0.0), //거래수수료코인수량
					//		TrscAmt:         0,                         //거래금액
					//		NftTknId:        undBosNftCrd.NftTknId,     //NFT토큰ID
					//		PchTrsnId:       "",                        //구매트랜잭션ID
					//	}
					//
					//	if err := tx.Create(&crdTrscData).Error; err != nil {
					//		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbWtddt-->crdTrscData", err.Error())
					//		tx.Rollback()
					//		return false, bcncommon.E000100001, bcncommon.E000100001Msg
					//	}
					//}

					//// 언더보스회원 탈퇴 후 등급 조회
					//resultFlag, errCd, errMsg, mmbGrdCd := GetMmbGrdCd(db, &wtddtMmbInfo)
					//if !resultFlag {
					//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "UndbosMmbWtddt-->GetMmbGrdCd->errCd", errCd)
					//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "UndbosMmbWtddt-->GetMmbGrdCd->errMsg", errMsg)
					//	tx.Rollback()
					//	return false, bcncommon.E000100001, bcncommon.E000100001Msg
					//}

					// 회원가입 카르텔 정보에 탈퇴 정보 업데이트
					srvrTime, _ := utility.GetSrvrTime(db)
					dMmbNtryCart := tx.Table("mmb_ntry_cart").Where("mmb_reg_id = ?", pMmbInfo.MmbRegId).Where("cart_reg_id = ?", wtddtMmbNtryCartInfo.CartRegId)
					err := dMmbNtryCart.Updates(map[string]interface{}{
						"cart_mmb_grd_cd":       "CA00400005",      // 카르텔회원등급코드
						"undbos_appott_st_cd":   "CA00500002",      // 언더보스임명상태코드
						"cart_ntry_st_cd":       "CA00300006",      // 카르텔가입상태코드
						"wtddt":                 srvrTime,          // 탈퇴일
						"undbos_auth_dtdissl":   srvrTime,          // 언더보스권한해제일
						"undbos_nft_crd_reg_id": "",                // 언더보스NFT카드등록ID
						"moddt":                 srvrTime,          // 수정일
						"modifr":                pMmbInfo.MmbRegId, // 수정자
					}).Error
					if err != nil {
						utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "UndbosMmbWtddt-->dMmbNtryCart-->Updates", err.Error())
						tx.Rollback()
						return false, "CM00000001", bcncommon.E000100001Msg
					}
					// 언더보스 탈퇴시 해당회원의 카르텔권한 업데이트
					dCartAuthInfo := tx.Table("cart_auth_info").Where("mmb_reg_id = ?", pMmbInfo.MmbRegId).Where("cart_reg_id = ?", wtddtMmbNtryCartInfo.CartRegId)
					err = dCartAuthInfo.Updates(map[string]interface{}{
						"all_auth_yn":      "N",               // 전체권한여부
						"undbos_mgnt_yn":   "N",               // 언더보스관리여부
						"mmb_mgnt_yn":      "N",               // 회원관리여부
						"noti_mttr_reg_yn": "N",               // 공지사항등록여부
						"brd_cre_yn":       "N",               // 게시판생성여부
						"moddt":            srvrTime,          // 수정일
						"modifr":           pMmbInfo.MmbRegId, // 수정자
					}).Error
					if err != nil {
						utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "UndbosMmbWtddt-->dCartAuthInfo-->Updates", err.Error())
						tx.Rollback()
						return false, "CM00000001", bcncommon.E000100001Msg
					}
					// 탈퇴한 카르텔 멤버 수 -1
					err = tx.Exec(`
						UPDATE cart c
						SET
						c.cur_mmb_cnt = cur_mmb_cnt - 1,
						c.moddt = ?,
						c.modifr = ?
						WHERE c.cart_no = ?
					`, srvrTime, pMmbInfo.MmbRegId, wtddtMmbNtryCartInfo.CartNo).Error

					if err != nil {
						utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartMmbCnt-->Update", err.Error())
						tx.Rollback()
						return false, "", ""
					}

					// 정책변경으로 인한 주석처리
					//// 마피아 탈퇴자가 카포, 갱스터, 시민인 경우 카르텔탈퇴 선행
					////} else if strings.Compare(wtddtMmbNtryCartInfo.CartMmbGrdCd, "CA00400003") == 0 || strings.Compare(wtddtMmbNtryCartInfo.CartMmbGrdCd, "CA00400004") == 0 || strings.Compare(wtddtMmbNtryCartInfo.CartMmbGrdCd, "CA00400005") == 0 {

					// 일반회원의 경우 탈퇴
				} else if strings.Compare(wtddtMmbNtryCartInfo.CartMmbGrdCd, "CA00400005") == 0 {

					//// 일반 회원 탈퇴 후 등급 조회
					//resultFlag, errCd, errMsg, mmbGrdCd := GetMmbGrdCd(db, &wtddtMmbInfo)
					//if !resultFlag {
					//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbWtddt-->GetMmbGrdCd->errCd", errCd)
					//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbWtddt-->GetMmbGrdCd->errMsg", errMsg)
					//	tx.Rollback()
					//	return false, bcncommon.E000100001, bcncommon.E000100001Msg
					//}

					// 회원가입 카르텔 정보에 탈퇴 정보 업데이트
					dMmbNtryCart := tx.Table("mmb_ntry_cart").Where("mmb_reg_id = ?", pMmbInfo.MmbRegId).Where("cart_reg_id = ?", wtddtMmbNtryCartInfo.CartRegId)
					err := dMmbNtryCart.Updates(map[string]interface{}{
						"cart_ntry_st_cd": "CA00300006",      // 카르텔가입상태코드
						"wtddt":           srvrTime,          // 탈퇴일
						"moddt":           srvrTime,          // 수정일
						"modifr":          pMmbInfo.MmbRegId, // 수정자
					}).Error
					if err != nil {
						utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbWtddt-->MmbNtryCart-->Updates", err.Error())
						tx.Rollback()
						return false, "CM00000001", bcncommon.E000100001Msg
					}
					// 탈퇴한 카르텔 멤버 수 -1
					err = tx.Exec(`
						UPDATE cart c
						SET
						c.cur_mmb_cnt = cur_mmb_cnt - 1,
						c.moddt = ?,
						c.modifr = ?
						WHERE c.cart_no = ?
				`, srvrTime, pMmbInfo.MmbRegId, wtddtMmbNtryCartInfo.CartNo).Error

					if err != nil {
						utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartMmbCnt-->Update", err.Error())
						tx.Rollback()
						return false, "", ""
					}

					// 보스인 경우 카르텔 폐쇄 메시지 발송
				} else if strings.Compare(wtddtMmbNtryCartInfo.CartMmbGrdCd, "CA00400001") == 0 {
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "MmbWtddt-->cartMmbGrdCd : ", wtddtMmbNtryCartInfo.CartMmbGrdCd)
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "MmbWtddt-->cartMmbGrdCd", bcncommon.E000100001+":"+bcnmafiacommon.E000700030Msg)
					tx.Rollback()
					return false, bcnmafiacommon.E000700030, bcnmafiacommon.E000700030Msg
				}
			}
			// 로그아웃 및 세션토큰 삭제
			err := SocLgoutWithDelAppSessTkn(pTokenKey, pHttp)
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SocLgoutWithDelAppSessTkn-->lgout", err.Error())
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcncommon.E000100001, err.Error())
				tx.Rollback()
				return false, bcncommon.E000100001, bcncommon.E000100001Msg
			}

			// 탈퇴한 회원상태 업데이트
			dbMmbInfo := db.Table("mmb_info").Where("mmb_reg_id = ?", pMmbInfo.MmbRegId)
			err = dbMmbInfo.Updates(map[string]interface{}{
				"mmb_st_cd": "MB00500007",      // 회원상태코드
				"korn_nm":   "*****",           // 한글 성명
				"eml":       "*****",           // 이메일
				"cphone_no": "*****",           // 휴대폰번호
				"wtddt":     srvrTime,          // 탈퇴일
				"moddt":     srvrTime,          // 수정일
				"modifr":    pMmbInfo.MmbRegId, // 수정자
			}).Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "UndbosMmbWtddt-->MmbInfo-->Updates", err.Error())
				tx.Rollback()
				return false, "CM00000001", bcncommon.E000100001Msg
			}

			// 카르텔 무가입자 탈퇴
		} else {

			// 탈퇴한 회원상태 업데이트
			srvrTime, _ = utility.GetSrvrTime(db)
			dbMmbInfo := db.Table("mmb_info").Where("mmb_reg_id = ?", pMmbInfo.MmbRegId)
			err := dbMmbInfo.Updates(map[string]interface{}{
				"mmb_st_cd": "MB00500007",      // 회원상태코드
				"korn_nm":   "*****",           // 한글 성명
				"eml":       "*****",           // 이메일
				"cphone_no": "*****",           // 휴대폰번호
				"wtddt":     srvrTime,          // 탈퇴일
				"moddt":     srvrTime,          // 수정일
				"modifr":    pMmbInfo.MmbRegId, // 수정자
			}).Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbWtddt-->MmbInfo-->Updates", err.Error())
				tx.Rollback()
				return false, "CM00000001", bcncommon.E000100001Msg
			}

			// 로그아웃 및 세션토큰 삭제
			err = SocLgoutWithDelAppSessTkn(pTokenKey, pHttp)
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbWtddt->SocLgoutWithDelAppSessTkn-->lgout", err.Error())
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcncommon.E000100001, err.Error())
				tx.Rollback()
				return false, bcncommon.E000100001, bcncommon.E000100001Msg
			}
		}

	} else {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "MmbWtddt-->mmbStCd : ", mmbStCd)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "MmbWtddt-->mmbStCd", bcncommon.E000100001+":"+bcnmafiacommon.E000700025Msg)
		return false, bcnmafiacommon.E000700025, bcnmafiacommon.E000700025Msg
	}
	// 트랜잭션 COMMIT or 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbWtddt->Commit Error", txErr.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}
	return true, "", ""
}

// MmbNotcListInq : 회원알림목록조회
// @Summary : MAF_118
// @Description : 회원이 받은 알림 목록
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbNotcListReq *bmlmafiamem.MmbNotcListReq
// @Return bool, string, string, bmlmafiamem.MmbNotcListReply
func MmbNotcListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pMmbNotcListReq *bmlmafiamem.MmbNotcListReq) (bool, string, string, bmlmafiamem.MmbNotcListReply) {

	var mmbNotcListReply bmlmafiamem.MmbNotcListReply

	//d1 := db.Scopes(utility.MblePaginate(int(pMmbNotcListReq.PageNo), int(pMmbNotcListReq.Pagerecnum), "mn.sndgdt DESC"))
	d1 := db.Select(`
			mn.notc_typ_cd,
			mn.cc1.com_cd_nm AS notc_typ_nm,
			mn.notc_title,
			mn.notc_ctt,
			mn.relay_info,
			mn.sndgdt,
			mi.mmb_no AS snd_mmb_no,
			mi.nick AS snd_mmb_nick,
			IFNULL(mpi.file_logic_path, '') AS snd_mmb_prof_nft_card_img_url
		`)
	d1 = d1.Table(`mmb_notc mn`)
	d1 = d1.Joins(`LEFT OUTER JOIN mmb_info mi on mi.mmb_reg_id = mn.sndg_mmb_reg_id`)
	d1 = d1.Joins("LEFT OUTER JOIN mmb_prof_img mpi ON mpi.mmb_reg_id = mi.mmb_reg_id AND mpi.img_resol_cd = 'CM00300001'")
	d1 = d1.Joins(`LEFT OUTER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'AL001' AND use_yn = 'Y') cc1 on cc1.com_cd = mn.notc_typ_cd`)
	d1 = d1.Where(`mn.mmb_reg_id = ?`, pMmbInfo.MmbRegId).Order(`mn.sndgdt DESC`)
	if err := d1.Scan(&mmbNotcListReply.MmbNotcList).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbNotcListInq-->Scan", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700026, err.Error())
		return false, bcnmafiacommon.E000700026, bcnmafiacommon.E000700026Msg, bmlmafiamem.MmbNotcListReply{}
	}

	err, sp := new(page.SimplyPageInfo).SimplyPagination(d1, pMmbNotcListReq.PageNo, pMmbNotcListReq.Pagerecnum, &mmbNotcListReply.MmbNotcList)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NotiMttrListInq-->notiMttrList-->Scan", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000700001, err.Error())
		return false, bcnmafiacommon.E000700011, bcnmafiacommon.E000700011Msg, mmbNotcListReply
	}

	mmbNotcListReply.PageInfo = sp

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if mmbNotcListReply.MmbNotcList == nil {
		mmbNotcListReply.MmbNotcList = make([]bmlmafiamem.MmbNotcList, 0)
	}

	// 회원알림목록 조회 시 신규 알림 여부를 위해서 항상 알림 읽기 여부를 'Y'로 강제 설정
	dtw := db.Table("mmb_notc").Where("rd_yn = 'N'").Where("mmb_reg_id = ?", pMmbInfo.MmbRegId)
	err = dtw.Updates(map[string]interface{}{
		"rd_yn": "Y",
	}).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbNotcListInq-->update mmb_notc", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700026, err.Error())
		return false, bcnmafiacommon.E000700026, bcnmafiacommon.E000700026Msg, bmlmafiamem.MmbNotcListReply{}
	}

	return true, "", "", mmbNotcListReply
}

// NotiNotcCartListInqV110 : 공지글알림카르텔목록조회V110
// @Summary : Mafia_105 카르텔 알림 - Mafia_107
// @Description : 해당회원이 가입한 카르텔목록
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pNotiNotcCartListReq *bmlmafiamem.NotiNotcCartListReq
// @Return bool, string, string, bmlmafiamem.NotiNotcCartListReply
func NotiNotcCartListInqV110(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pNotiNotcCartListReq *bmlmafiamem.NotiNotcCartListReq) (bool, string, string, bmlmafiamem.NotiNotcCartListReply) {

	var notiNotcCartListReply bmlmafiamem.NotiNotcCartListReply

	//공지글알림카르텔목록
	dbNotiNotcCartList := db.Select(`
	c.cart_no, c.cart_nm, mnci.noti_notc_yn
	`)
	dbNotiNotcCartList = dbNotiNotcCartList.Table("cart c")
	dbNotiNotcCartList = dbNotiNotcCartList.Joins("INNER JOIN mmb_ntry_cart_info mnci ON c.cart_reg_id = mnci.cart_reg_id AND mnci.cart_ntry_st_cd = 'CA00300004'")
	dbNotiNotcCartList = dbNotiNotcCartList.Joins("INNER JOIN mmb_info mi ON mnci.mmb_reg_id = mi.mmb_reg_id AND mi.mmb_reg_id = ? AND mi.mmb_st_cd IN ('MB00500005')", pMmbInfo.MmbRegId)
	dbNotiNotcCartList = dbNotiNotcCartList.Where("mi.mmb_no = ? AND c.cart_st_cd = 'CA00100002' ORDER BY ntry_aprdt ASC", pNotiNotcCartListReq.MmbNo)
	dbNotiNotcCartList = dbNotiNotcCartList.Scan(&notiNotcCartListReply.NotiCartList)
	if err := dbNotiNotcCartList.Scan(&notiNotcCartListReply.NotiCartList).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NotiNotcCartListInq-->CartList MmbNo : ", pNotiNotcCartListReq.MmbNo, err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700007, err.Error())
		return false, bcnmafiacommon.E000700007, bcnmafiacommon.E000700007Msg, bmlmafiamem.NotiNotcCartListReply{}
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if notiNotcCartListReply.NotiCartList == nil {
		notiNotcCartListReply.NotiCartList = make([]bmlmafiamem.NotiCartList, 0)
	}

	return true, "", "", notiNotcCartListReply
}

// NotiAtclNotcSettpV110 : 공지글알림설정/해제V110
// @Summary : Mafia_107
// @Description : 가입한 카르텔별 공지사항알림 on/off
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pNotiAtclNotcReq *bmlmafiamem.NotiAtclNotcReq
// @Return bool, string, string
func NotiAtclNotcSettpV110(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pNotiAtclNotcReq *bmlmafiamem.NotiAtclNotcReq) (bool, string, string) {

	// 알림여부
	notiNotcYn := strings.ToUpper(strings.TrimSpace(pNotiAtclNotcReq.NotiNotcYn))

	// 요청으로 들어온 알림여부 값 체크
	if strings.Compare(notiNotcYn, "Y") != 0 && strings.Compare(notiNotcYn, "N") != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "notiNotcYn-->Compare, notiNotcYn : ", pNotiAtclNotcReq.NotiNotcYn, "'notiNotcYn' is not Y or N")
		return false, bcnmafiacommon.E000700005, bcnmafiacommon.E000700005Msg
	}
	// 공지글알림설정
	srvrTime, _ := utility.GetSrvrTime(db)
	subquery := db.Select("cart_reg_id").Table("cart").Where("cart_no = ?", pNotiAtclNotcReq.CartNo)
	dbNotiAtclNotc := db.Table("mmb_ntry_cart_info")
	dbNotiAtclNotc = dbNotiAtclNotc.Where("mmb_reg_id = ? AND cart_reg_id = (?)", pMmbInfo.MmbRegId, subquery)
	err := dbNotiAtclNotc.Updates(map[string]interface{}{
		"noti_notc_yn": notiNotcYn,
		"moddt":        srvrTime,
		"modifr":       pMmbInfo.MmbRegId,
	}).Error

	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NotiAtclNotcSettp-->Updates", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700006, err.Error())
		return false, bcnmafiacommon.E000700006, bcnmafiacommon.E000700006Msg
	}

	return true, "", ""
}

// ComentNotcCartListInqV110 : 댓글알림카르텔목록조회V110
// @Summary : Mafia_105 댓글알림
// @Description : 해당회원이 가입한 카르텔목록
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pComentNotcCartListReq *bmlmafiamem.ComentNotcCartListReq
// @Return bool, string, string, bmlmafiamem.ComentNotcCartListReply
func ComentNotcCartListInqV110(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pComentNotcCartListReq *bmlmafiamem.ComentNotcCartListReq) (bool, string, string, bmlmafiamem.ComentNotcCartListReply) {

	var comentNotcCartListReply bmlmafiamem.ComentNotcCartListReply

	// 댓글알림카르텔목록
	dbCmtNotcCartList := db.Select(`
	c.cart_no, c.cart_nm, mnci.coment_notc_yn
	`)
	dbCmtNotcCartList = dbCmtNotcCartList.Table("cart c")
	dbCmtNotcCartList = dbCmtNotcCartList.Joins("INNER JOIN mmb_ntry_cart_info mnci ON c.cart_reg_id = mnci.cart_reg_id AND mnci.cart_ntry_st_cd = 'CA00300004'")
	dbCmtNotcCartList = dbCmtNotcCartList.Joins("INNER JOIN mmb_info mi ON mnci.mmb_reg_id = mi.mmb_reg_id AND mi.mmb_reg_id = ? AND mi.mmb_st_cd IN ('MB00500005')", pMmbInfo.MmbRegId)
	dbCmtNotcCartList = dbCmtNotcCartList.Where("mi.mmb_no = ? AND c.cart_st_cd = 'CA00100002' ORDER BY ntry_aprdt ASC", pComentNotcCartListReq.MmbNo)
	dbCmtNotcCartList = dbCmtNotcCartList.Scan(&comentNotcCartListReply.ComentCartList)
	if err := dbCmtNotcCartList.Scan(&comentNotcCartListReply.ComentCartList).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ComentNotcCartListInq-->CartList", dbCmtNotcCartList.Error.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700007, err.Error())
		return false, bcnmafiacommon.E000700007, bcnmafiacommon.E000700007Msg, bmlmafiamem.ComentNotcCartListReply{}
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if comentNotcCartListReply.ComentCartList == nil {
		comentNotcCartListReply.ComentCartList = make([]bmlmafiamem.ComentCartList, 0)
	}

	return true, "", "", comentNotcCartListReply
}

// ComentNotcSettpV110 : 댓글알림설정/해제V110
// @Summary : Mafia_107(댓글알림)
// @Description : 가입한 카르텔별 댓글아림 on/off
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pComentNotcReq *bmlmafiamem.ComentNotcReq
// @Return bool, string, string
func ComentNotcSettpV110(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pComentNotcReq *bmlmafiamem.ComentNotcReq) (bool, string, string) {

	// 알림여부
	comentNotcYn := strings.ToUpper(strings.TrimSpace(pComentNotcReq.ComentNotcYn))

	// 요청으로 들어온 알림여부 값 체크
	if strings.Compare(comentNotcYn, "Y") != 0 && strings.Compare(comentNotcYn, "N") != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "comentNotcYn-->Compare, comentNotcYn : ", pComentNotcReq.ComentNotcYn, "'comentNotcYn' is not Y or N")
		return false, bcnmafiacommon.E000700005, bcnmafiacommon.E000700005Msg
	}

	// 댓글알림설정
	srvrTime, _ := utility.GetSrvrTime(db)
	subquery := db.Select("cart_reg_id").Table("cart").Where("cart_no = ?", pComentNotcReq.CartNo)
	dbComentNotc := db.Table("mmb_ntry_cart_info")
	dbComentNotc = dbComentNotc.Where("mmb_reg_id = ? AND cart_reg_id = (?)", pMmbInfo.MmbRegId, subquery)
	err := dbComentNotc.Updates(map[string]interface{}{
		"coment_notc_yn": comentNotcYn,
		"moddt":          srvrTime,
		"modifr":         pMmbInfo.MmbRegId,
	}).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ComentNotcSettp-->Updates", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700006, err.Error())
		return false, bcnmafiacommon.E000700006, bcnmafiacommon.E000700006Msg
	}

	return true, "", ""
}

// MmbWtddtV110 : 회원탈퇴V110
// @Summary : MAF_111-2
// @Description : MAF_111-2(체크전),(체크후)
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pHttp bmlmafiamem.HttpReqNRes
// @Return bool, string, string
func MmbWtddtV110(db *gorm.DB, c *gin.Context, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, pMmbInfo bmlmafiamem.MmbInfo, pWtddtReqInfo *bmlmafiamem.WtddtReqInfo, pHttp bmlmafiamem.HttpReqNRes, pTokenKey string) (bool, string, string) {

	var (
		wtddtMmbNtryCartInfosV110 []bmlmafiamem.WtddtMmbNtryCartInfosV110     // 탈퇴회원가입카르텔정보
		cntNtryCart               int64                                   = 0 // 가입한카르텔수
		mmbStCd                   string                                      // 회원상태코드
	)

	// 마피아 가입 상태 조회
	srvrTime, _ := utility.GetSrvrTime(db)
	d2 := db.Select("mi.mmb_st_cd").Table("mmb_info mi").Where("mi.mmb_reg_id = ?", pMmbInfo.MmbRegId)
	if err := d2.Find(&mmbStCd).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbWtddt-->mmbStCd-->Find", err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 탈퇴회원의 가입한 카르텔 수(운영중인 카르텔)
	d1 := db.Select("c.cart_reg_id").Table("cart c")
	d1 = d1.Joins("INNER JOIN mmb_ntry_cart_info mnci ON c.cart_reg_id = mnci.cart_reg_id AND c.cart_st_cd = 'CA00100002'")
	d1 = d1.Where("mmb_reg_id = ? AND cart_ntry_st_cd IN ('CA00300004', 'CA00300005')", pMmbInfo.MmbRegId)
	d1 = d1.Count(&cntNtryCart)

	enc := SendSocAplRevoke(db, c, pWebAppTokenInfo, pMmbInfo.MmbNo, pMmbInfo.MmbRegId, pWtddtReqInfo.MmbSocCertCd, pWtddtReqInfo.SocCertCd)
	if enc != nil {
		return false, enc.Code(), enc.Msg()
	}

	// 트랜잭션 Start
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 회원가입이 완료된 경우에만 회원탈퇴
	if mmbStCd == "MB00500005" {

		// 가입한 카르텔이 있을 경우
		if cntNtryCart > 0 {

			// 회원 가입 카르텔 정보 조회
			dbSelCartMmbGrdCd := db.Select(`
				mnci.cart_reg_id,
				c.cart_no,
				cmg.cart_mmb_dv_cd,
				mncai.admin_appott_st_cd
			`)
			dbSelCartMmbGrdCd = dbSelCartMmbGrdCd.Table("cart c")
			dbSelCartMmbGrdCd = dbSelCartMmbGrdCd.Joins("INNER JOIN mmb_ntry_cart_info mnci ON c.cart_reg_id = mnci.cart_reg_id and c.cart_st_cd = 'CA00100002'")
			dbSelCartMmbGrdCd = dbSelCartMmbGrdCd.Joins("INNER JOIN mmb_ntry_cart_admin_info mncai ON mnci.cart_reg_id = mncai.cart_reg_id AND mnci.mmb_reg_id = mncai.mmb_reg_id")
			dbSelCartMmbGrdCd = dbSelCartMmbGrdCd.Joins("INNER JOIN cart_mmb_grd cmg ON cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id")
			dbSelCartMmbGrdCd = dbSelCartMmbGrdCd.Where("mnci.mmb_reg_id = ? AND mnci.cart_ntry_st_cd IN ('CA00300004', 'CA00300005')", pMmbInfo.MmbRegId)

			if err := dbSelCartMmbGrdCd.Scan(&wtddtMmbNtryCartInfosV110).Error; err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbWtddt-->mmbNtryCart", err.Error())
				return false, bcncommon.E000100001, bcncommon.E000100001Msg
			}

			for _, wtddtMmbNtryCartInfo := range wtddtMmbNtryCartInfosV110 {

				// 마피아 탈퇴자가 운영자인 경우 카르텔탈퇴 선행
				if strings.Compare(wtddtMmbNtryCartInfo.CartMmbDvCd, "CA02500002") == 0 && strings.Compare(wtddtMmbNtryCartInfo.AdminAppottStCd, "CA00500001") == 0 {

					// 회원가입 카르텔 정보에 탈퇴 정보 업데이트
					dMmbNtryCart := tx.Table("mmb_ntry_cart_info").Where("mmb_reg_id = ?", pMmbInfo.MmbRegId).Where("cart_reg_id = ?", wtddtMmbNtryCartInfo.CartRegId)
					err := dMmbNtryCart.Updates(map[string]interface{}{
						"cart_mmb_grd_reg_id": "",                // 카르텔회원등급등록ID
						"cart_ntry_st_cd":     "CA00300006",      // 카르텔가입상태코드
						"wtddt":               srvrTime,          // 탈퇴일
						"cart_acqs_scor":      0,                 // 카르텔취득점수
						"vist_tcnt":           0,                 // 방문횟수
						"moddt":               srvrTime,          // 수정일
						"modifr":              pMmbInfo.MmbRegId, // 수정자
					}).Error
					if err != nil {
						utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "AdmnMmbWtddt-->dMmbNtryCart-->Updates", err.Error())
						tx.Rollback()
						return false, "CM00000001", bcncommon.E000100001Msg
					}

					// 운영자 탈퇴시 해당회원의 카르텔권한 업데이트
					dCartAuthInfo := tx.Table("mmb_ntry_cart_admin_info").Where("mmb_reg_id = ?", pMmbInfo.MmbRegId).Where("cart_reg_id = ?", wtddtMmbNtryCartInfo.CartRegId)
					err = dCartAuthInfo.Updates(map[string]interface{}{
						"admin_appott_st_cd":    "CA00500002",      // 운영자임명상태코드
						"admin_auth_dtdissl":    srvrTime,          // 운영자권한해임일
						"cart_all_auth_yn":      "N",               // 카르텔전체권한여부
						"cart_admin_mgnt_yn":    "N",               // 카르텔운영자관리여부
						"cart_mmb_mgnt_yn":      "N",               // 카르텔회원관리여부
						"cart_noti_mttr_reg_yn": "N",               // 카르텔공지사항등록여부
						"cart_brd_cre_yn":       "N",               // 카르텔게시판생성여부
						"cart_mmb_grd_mgnt_yn":  "N",               // 카르텔회원등급관리여부
						"moddt":                 srvrTime,          // 수정일
						"modifr":                pMmbInfo.MmbRegId, // 수정자
					}).Error
					if err != nil {
						utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "AdmnMmbWtddt-->dCartAuthInfo-->Updates", err.Error())
						tx.Rollback()
						return false, "CM00000001", bcncommon.E000100001Msg
					}
					// 탈퇴한 카르텔 멤버 수 -1
					err = tx.Exec(`
						UPDATE cart c
						SET
						c.cur_mmb_cnt = cur_mmb_cnt - 1,
						c.moddt = ?,
						c.modifr = ?
						WHERE c.cart_no = ?
					`, srvrTime, pMmbInfo.MmbRegId, wtddtMmbNtryCartInfo.CartNo).Error

					if err != nil {
						utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartMmbCnt-->Update", err.Error())
						tx.Rollback()
						return false, "", ""
					}

					// 일반회원의 경우 탈퇴
				} else if strings.Compare(wtddtMmbNtryCartInfo.CartMmbDvCd, "CA02500003") == 0 {

					// 회원가입 카르텔 정보에 탈퇴 정보 업데이트
					dMmbNtryCart := tx.Table("mmb_ntry_cart_info").Where("mmb_reg_id = ?", pMmbInfo.MmbRegId).Where("cart_reg_id = ?", wtddtMmbNtryCartInfo.CartRegId)
					err := dMmbNtryCart.Updates(map[string]interface{}{
						"cart_mmb_grd_reg_id": "",                // 카르텔회원등급등록ID
						"cart_ntry_st_cd":     "CA00300006",      // 카르텔가입상태코드
						"wtddt":               srvrTime,          // 탈퇴일
						"moddt":               srvrTime,          // 수정일
						"modifr":              pMmbInfo.MmbRegId, // 수정자
					}).Error
					if err != nil {
						utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbWtddt-->MmbNtryCart-->Updates", err.Error())
						tx.Rollback()
						return false, "CM00000001", bcncommon.E000100001Msg
					}
					// 탈퇴한 카르텔 멤버 수 -1
					err = tx.Exec(`
						UPDATE cart c
						SET
						c.cur_mmb_cnt = cur_mmb_cnt - 1,
						c.moddt = ?,
						c.modifr = ?
						WHERE c.cart_no = ?
				`, srvrTime, pMmbInfo.MmbRegId, wtddtMmbNtryCartInfo.CartNo).Error

					if err != nil {
						utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartMmbCnt-->Update", err.Error())
						tx.Rollback()
						return false, "", ""
					}

					// 보스인 경우 카르텔 폐쇄 메시지 발송
				} else if strings.Compare(wtddtMmbNtryCartInfo.CartMmbDvCd, "CA02500001") == 0 {
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "MmbWtddt-->cartMmbGrdCd : ", wtddtMmbNtryCartInfo.CartMmbDvCd)
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "MmbWtddt-->cartMmbGrdCd", bcncommon.E000100001+":"+bcnmafiacommon.E000700030Msg)
					tx.Rollback()
					return false, bcnmafiacommon.E000700030, bcnmafiacommon.E000700030Msg
				}
			}

			// 탈퇴한 회원상태 업데이트
			dbMmbInfo := tx.Table("mmb_info").Where("mmb_reg_id = ?", pMmbInfo.MmbRegId)
			err := dbMmbInfo.Updates(map[string]interface{}{
				"mmb_st_cd": "MB00500007",      // 회원상태코드
				"korn_nm":   "*****",           // 한글 성명
				"eml":       "*****",           // 이메일
				"cphone_no": "*****",           // 휴대폰번호
				"wtddt":     srvrTime,          // 탈퇴일
				"moddt":     srvrTime,          // 수정일
				"modifr":    pMmbInfo.MmbRegId, // 수정자
			}).Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "UndbosMmbWtddt-->MmbInfo-->Updates", err.Error())
				tx.Rollback()
				return false, "CM00000001", bcncommon.E000100001Msg
			}

			// 지갑 상태 변경
			err = tx.Exec(`
						UPDATE mmb_wlt mw
						SET
						mw.wlt_st_cd = ?,
						mw.moddt = ?,
						mw.modifr = ?
						WHERE mw.mmb_reg_id = ?
					`, bcnmafiacommon.WltStatusNotUse, srvrTime, pMmbInfo.MmbRegId, pMmbInfo.MmbRegId).Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "mmbWlt-->Update", err.Error())
				tx.Rollback()
				return false, "", ""
			}

			// 로그아웃 및 세션토큰 삭제
			err = SocLgoutWithDelAppSessTkn(pTokenKey, pHttp)
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SocLgoutWithDelAppSessTkn-->lgout", err.Error())
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcncommon.E000100001, err.Error())
				tx.Rollback()
				return false, bcncommon.E000100001, bcncommon.E000100001Msg
			}

			// 카르텔 무가입자 탈퇴
		} else {

			// 탈퇴한 회원상태 업데이트
			srvrTime, _ = utility.GetSrvrTime(db)
			dbMmbInfo := db.Table("mmb_info").Where("mmb_reg_id = ?", pMmbInfo.MmbRegId)
			err := dbMmbInfo.Updates(map[string]interface{}{
				"mmb_st_cd": "MB00500007",      // 회원상태코드
				"korn_nm":   "*****",           // 한글 성명
				"eml":       "*****",           // 이메일
				"cphone_no": "*****",           // 휴대폰번호
				"wtddt":     srvrTime,          // 탈퇴일
				"moddt":     srvrTime,          // 수정일
				"modifr":    pMmbInfo.MmbRegId, // 수정자
			}).Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbWtddt-->MmbInfo-->Updates", err.Error())
				tx.Rollback()
				return false, "CM00000001", bcncommon.E000100001Msg
			}

			// 지갑 상태 변경
			err = tx.Exec(`
						UPDATE mmb_wlt mw
						SET
						mw.wlt_st_cd = ?,
						mw.moddt = ?,
						mw.modifr = ?
						WHERE mw.mmb_reg_id = ?
					`, bcnmafiacommon.WltStatusNotUse, srvrTime, pMmbInfo.MmbRegId, pMmbInfo.MmbRegId).Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "mmbWlt-->Update", err.Error())
				tx.Rollback()
				return false, "", ""
			}

			// 로그아웃 및 세션토큰 삭제
			err = SocLgoutWithDelAppSessTkn(pTokenKey, pHttp)
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbWtddt->SocLgoutWithDelAppSessTkn-->lgout", err.Error())
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcncommon.E000100001, err.Error())
				tx.Rollback()
				return false, bcncommon.E000100001, bcncommon.E000100001Msg
			}
		}

	} else {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "MmbWtddt-->mmbStCd : ", mmbStCd)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "MmbWtddt-->mmbStCd", bcncommon.E000100001+":"+bcnmafiacommon.E000700025Msg)
		return false, bcnmafiacommon.E000700025, bcnmafiacommon.E000700025Msg
	}
	// 트랜잭션 COMMIT or 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "MmbWtddt->Commit Error", txErr.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}
	return true, "", ""
}

// ProfInfoSaveV110 : 프로필정보저장V110
// @Summary : Mafia_101에서 세팅한 대로 프로필정보를 저장 Mafia_101의 저장
// @Description : 변경된 프로필 저장
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pProfInfoSaveReq *bmlmafiamem.ProfInfoSaveReq
// @Return bool, string, string
func ProfInfoSaveV110(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pProfInfoSaveReq *bmlmafiamem.ProfInfoSaveReqV110) (bool, string, string) {

	srvrTime, _ := utility.GetSrvrTime(db)

	// 트랜잭션 Start
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 업로드한 이미지로 프로필이미지 등록
	if len(pProfInfoSaveReq.ImgUrl) > 0 {
		// 업로드한 프로필이미지 S3 Copy and Delete

		// upload file
		profImgURL, err := utility.NewS3InfoByKey(useConfig.AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile]).
			MoveObjectName(pProfInfoSaveReq.ImgUrl, pMmbInfo.MmbNo, "CM00700014", pMmbInfo.MmbNo)
		if err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ProfInfoSave->ImgUrl->AwsS3CopyDeleteFile", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700003)
			return false, bcnmafiacommon.E000700003, bcnmafiacommon.E000700003Msg
		}

		dbProfImgUpdt := tx.Table("mmb_prof_img").Where("mmb_reg_id = ?", pMmbInfo.MmbRegId)
		err = dbProfImgUpdt.Updates(map[string]interface{}{
			"file_logic_path": profImgURL,
			"moddt":           srvrTime,          // 수정일
			"modifr":          pMmbInfo.MmbRegId, // 수정자
		}).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ProfInfoSave-->profImgURL-->Updates", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001000019, err.Error())
			tx.Rollback()
			return false, bcnmafiacommon.E001000011, bcnmafiacommon.E001000011Msg
		}
	}

	// 상태메시지 변경
	dbProfUpdt := tx.Table("mmb_info").Where("mmb_no = ? AND mmb_st_cd IN ('MB00500005')", pProfInfoSaveReq.MmbNo)
	err := dbProfUpdt.Updates(map[string]interface{}{
		"st_msg": pProfInfoSaveReq.StMsg,
		"moddt":  srvrTime,
		"modifr": pMmbInfo.MmbRegId,
	}).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ProfInfoSave-->profBasicSave", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700003, err.Error())
		tx.Rollback()
		return false, bcnmafiacommon.E000700003, bcnmafiacommon.E000700003Msg
	}

	// 관심분야 초기화
	dbCncrnDel := tx.Where("mmb_reg_id = ?", pMmbInfo.MmbRegId)
	err = dbCncrnDel.Delete(dbmlmafiamem.MmbCncrnSphr{}).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ProfInfoSave-->CncrnDel-->Delete", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700003, err.Error())
		tx.Rollback()
		return false, bcnmafiacommon.E000700003, bcnmafiacommon.E000700003Msg
	}

	if len(pProfInfoSaveReq.PrCncrnSphrList) > 0 {

		// 관심분야 재설정
		var mmbCncrnSphr []dbmlmafiamem.MmbCncrnSphr
		mmbCncrnSphr = make([]dbmlmafiamem.MmbCncrnSphr, len(pProfInfoSaveReq.PrCncrnSphrList))
		for idx, value := range pProfInfoSaveReq.PrCncrnSphrList {
			mmbCncrnSphr[idx].MmbRegId = pMmbInfo.MmbRegId
			mmbCncrnSphr[idx].CncrnSphrCd = value.CncrnSphrCd
			mmbCncrnSphr[idx].Regdt = srvrTime
		}

		if err = tx.Create(&mmbCncrnSphr).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ProfInfoSave-->CncrnCre-->Create", err.Error())
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700003, err.Error())
			return false, bcnmafiacommon.E000700003, bcnmafiacommon.E000700003Msg
		}

	} else {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ProfInfoSave->CncrnCre-->none Cncrncre")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700024)
		return false, bcnmafiacommon.E000700024, bcnmafiacommon.E000700024Msg
	}

	// 트랜잭션 COMMIT or 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ProfInfoSave->Commit Error", txErr.Error())
		return false, bcnmafiacommon.E000700003, bcnmafiacommon.E000700003Msg
	}

	return true, "", ""
}

// ProfInfoSaveV120 : 프로필정보저장V120
// @Summary : Mafia_101에서 세팅한 대로 프로필정보를 저장 Mafia_101의 저장
// @Description : 변경된 프로필 저장
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pProfInfoSaveReq *bmlmafiamem.ProfInfoSaveReq
// @Return bool, string, string
func ProfInfoSaveV120(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pProfInfoSaveReq *bmlmafiamem.ProfInfoSaveReqV120) (bool, string, string) {

	var (
		profImgDBinfo bmlmafiamem.ProfImgDBinfo
		profImgDvCd   string // 프로플이미지구분코드
	)

	srvrTime, _ := utility.GetSrvrTime(db)

	// 프로필 이미지 DB 정보 조회
	d1 := db.Select(`
				mpi.file_logic_path as mmb_prof_img_url
		`).Table(`mmb_prof_img mpi`).Where(`mmb_reg_id = ?`, pMmbInfo.MmbRegId)
	err := d1.Find(&profImgDBinfo).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ProfInfoSaveV3-->profImgDBinfo-->Find", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700062, err.Error())
		return false, bcnmafiacommon.E000700062, bcnmafiacommon.E000700003Msg
	}

	if len(profImgDBinfo.MmbProfImgUrl) > 0 {
		profImgDvCd = strings.Split(profImgDBinfo.MmbProfImgUrl, "/")[3]
	}

	// 트랜잭션 Start
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 시분초 string
	nowTime := time.Now().Format("20060102150405")

	// 업로드한 이미지로 프로필이미지 등록
	if len(pProfInfoSaveReq.ImgUrl) > 0 {

		// 업로드한 프로필이미지 S3 Copy and Delete
		// 이미지 파일일때
		if strings.Compare(pProfInfoSaveReq.ProfImgUpldDvCd, "CM01000001") == 0 {
			ext := path.Ext(pProfInfoSaveReq.ImgUrl)
			pTgtUrl := path.Join(bcnmafiamem.FileUploadMmbProfImg, pMmbInfo.MmbNo, pMmbInfo.MmbNo+nowTime+ext)
			rslt, _, errMsg := utility.AwsS3CopyDeleteFile(useConfig.AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pProfInfoSaveReq.ImgUrl, pTgtUrl)
			if !rslt {
				tx.Rollback()
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ProfInfoSave->ImgUrl->AwsS3CopyDeleteFile")
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700032, errMsg)
				return false, bcnmafiacommon.E000700032, bcnmafiacommon.E000700003Msg
			}

			u, err := url.Parse(pProfInfoSaveReq.ImgUrl)
			if err != nil {
				tx.Rollback()
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ProfInfoSave->ImgUrl->Parse")
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700060, errMsg)
				return false, bcnmafiacommon.E000700060, bcnmafiacommon.E000700003Msg
			}

			profImgURL := strings.Replace(pProfInfoSaveReq.ImgUrl, u.EscapedPath(), "/"+pTgtUrl, -1)

			dbProfImgUpdt := tx.Table("mmb_prof_img").Where("mmb_reg_id = ?", pMmbInfo.MmbRegId)
			err = dbProfImgUpdt.Updates(map[string]interface{}{
				"file_logic_path": profImgURL,
				"moddt":           srvrTime,          // 수정일
				"modifr":          pMmbInfo.MmbRegId, // 수정자
			}).Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ProfInfoSave-->ImgFile-->Updates", err.Error())
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700033, err.Error())
				tx.Rollback()
				return false, bcnmafiacommon.E000700033, bcnmafiacommon.E000700003Msg
			}
			// NFT카드 이미지 일때
		} else if strings.Compare(pProfInfoSaveReq.ProfImgUpldDvCd, "CM01000002") == 0 {
			dbProfImgUpdt := tx.Table("mmb_prof_img").Where("mmb_reg_id = ?", pMmbInfo.MmbRegId)
			err := dbProfImgUpdt.Updates(map[string]interface{}{
				"file_logic_path": pProfInfoSaveReq.ImgUrl,
				"moddt":           srvrTime,          // 수정일
				"modifr":          pMmbInfo.MmbRegId, // 수정자
			}).Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ProfInfoSave-->NFTCrdImg-->Updates", err.Error())
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700034, err.Error())
				tx.Rollback()
				return false, bcnmafiacommon.E000700034, bcnmafiacommon.E000700003Msg
			}
		} else {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ProfInfoSave->ProfImgUpldDvCd-->Error")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700035)
			return false, bcnmafiacommon.E000700035, bcnmafiacommon.E000700003Msg
		}
		if strings.Compare(profImgDvCd, "CM00700014") == 0 {
			rslt, _, _ := utility.DeleteObject(useConfig.AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], profImgDBinfo.MmbProfImgUrl)
			if !rslt {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ProfInfoSave->ImgUrl->AwsS3DeleteFile")
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700061)
				return true, bcnmafiacommon.E000700061, bcnmafiacommon.E000700003Msg
			}
		}
	}

	// 상태메시지 변경
	dbProfUpdt := tx.Table("mmb_info").Where("mmb_no = ? AND mmb_st_cd IN ('MB00500005')", pProfInfoSaveReq.MmbNo)
	err = dbProfUpdt.Updates(map[string]interface{}{
		"st_msg": pProfInfoSaveReq.StMsg,
		"moddt":  srvrTime,
		"modifr": pMmbInfo.MmbRegId,
	}).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ProfInfoSave-->profBasicSave", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700003, err.Error())
		tx.Rollback()
		return false, bcnmafiacommon.E000700003, bcnmafiacommon.E000700003Msg
	}

	// 관심분야 초기화
	dbCncrnDel := tx.Where("mmb_reg_id = ?", pMmbInfo.MmbRegId)
	err = dbCncrnDel.Delete(dbmlmafiamem.MmbCncrnSphr{}).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ProfInfoSave-->CncrnDel-->Delete", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700003, err.Error())
		tx.Rollback()
		return false, bcnmafiacommon.E000700003, bcnmafiacommon.E000700003Msg
	}

	if len(pProfInfoSaveReq.PrCncrnSphrList) > 0 {

		// 관심분야 재설정
		var mmbCncrnSphr []dbmlmafiamem.MmbCncrnSphr
		mmbCncrnSphr = make([]dbmlmafiamem.MmbCncrnSphr, len(pProfInfoSaveReq.PrCncrnSphrList))
		for idx, value := range pProfInfoSaveReq.PrCncrnSphrList {
			mmbCncrnSphr[idx].MmbRegId = pMmbInfo.MmbRegId
			mmbCncrnSphr[idx].CncrnSphrCd = value.CncrnSphrCd
			mmbCncrnSphr[idx].Regdt = srvrTime
		}

		if err = tx.Create(&mmbCncrnSphr).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ProfInfoSave-->CncrnCre-->Create", err.Error())
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700003, err.Error())
			return false, bcnmafiacommon.E000700003, bcnmafiacommon.E000700003Msg
		}

	} else {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ProfInfoSave->CncrnCre-->none Cncrncre")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700024)
		return false, bcnmafiacommon.E000700024, bcnmafiacommon.E000700024Msg
	}

	// 트랜잭션 COMMIT or 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ProfInfoSave->Commit Error", txErr.Error())
		return false, bcnmafiacommon.E000700003, bcnmafiacommon.E000700003Msg
	}

	return true, "", ""
}

// NftCrdListInqV110 : NFT카드 목록 정보 조회V110
// @Summary : 해당 회원의 현재 보유중인 NFT 카드 목록 조회 Mafia_101-1
// @Description : 보유중인 카드의 이미지 목록
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pNftCrdListReq *bmlmafiamem.NftCrdListReq
// @Return bool, string, string, bmlmafiamem.NftCrdListReply
func NftCrdListInqV110(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pNftCrdListReq *bmlmafiamem.NftCrdListReqV110) (bool, string, string, bmlmafiamem.NftCrdListReplyV110) {

	var resp bmlmafiamem.NftCrdListReplyV110

	//dbNftCrdList := db.Scopes(utility.MblePaginate(int(pNftCrdListReq.PageNo), int(pNftCrdListReq.Pagerecnum), "nc.nft_crd_grd_cd ASC"))
	// 마피아 카드 정보
	mafCrdInfoTx := db.Select(`
		nft_crd.nft_crd_no,
		nft_crd_img.img_logic_path,
		nft_crd.nft_crd_dv_cd
		`)
	mafCrdInfoTx = mafCrdInfoTx.Table("nft_crd")
	mafCrdInfoTx = mafCrdInfoTx.Joins("JOIN nft_crd_img ON nft_crd.nft_crd_reg_id = nft_crd_img.nft_crd_reg_id")
	mafCrdInfoTx = mafCrdInfoTx.Joins("JOIN mmb_info ON mmb_info.mmb_reg_id = nft_crd.cur_ownr_mmb_reg_id")
	mafCrdInfoTx = mafCrdInfoTx.Where("mmb_reg_id = ?", pMmbInfo.MmbRegId)
	mafCrdInfoTx = mafCrdInfoTx.Find(&resp.HoldMafCrdList)
	if err := mafCrdInfoTx.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftMainInfoInqReqInfo-->Select", "mmb_reg_id", pMmbInfo.MmbRegId)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800001, err.Error())
		return false, bcnmafiacommon.E000800001, bcnmafiacommon.E000800001Msg, resp
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.HoldMafCrdList == nil {
		resp.HoldMafCrdList = make([]bmlmafiamem.HoldMafCrdList, 0)
	}

	// 보유 카르텔 NFT 목록
	dbCartNftInfo := db.Select(`
		cn.cart_nft_no,
		IFNULL(cni.file_logic_path, "") as cart_nft_img_url,
		IFNULL(cnkif.file_phyc_path, "") as cart_nft_kind_img_url,
		IFNULL((SELECT file_phyc_path FROM cart_nft_ctgr_img_file cncif WHERE cncif.cart_nft_ctgr_reg_id = cncm.cart_nft_ctgr_reg_id), "") as cart_nft_ctgr_img_url
	`)
	dbCartNftInfo = dbCartNftInfo.Table("cart_nft cn")
	dbCartNftInfo = dbCartNftInfo.Joins("JOIN cart_nft_img cni ON cni.cart_nft_reg_id = cn.cart_nft_reg_id")
	dbCartNftInfo = dbCartNftInfo.Joins("JOIN cart_nft_kind cnk ON cnk.cart_nft_kind_reg_id = cn.cart_nft_kind_reg_id")
	dbCartNftInfo = dbCartNftInfo.Joins("LEFT OUTER JOIN cart_nft_kind_img_file cnkif ON cnkif.cart_nft_kind_reg_id = cnk.cart_nft_kind_reg_id")
	dbCartNftInfo = dbCartNftInfo.Joins("LEFT OUTER JOIN cart_nft_ctgr_mapp cncm ON cncm.cart_nft_reg_id = cn.cart_nft_reg_id")
	dbCartNftInfo = dbCartNftInfo.Where("cn.cur_ownr_mmb_reg_id = ?", pMmbInfo.MmbRegId)
	dbCartNftInfo = dbCartNftInfo.Scan(&resp.HoldCartNftList)
	if err := dbCartNftInfo.Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "NftMainInfoInqReqInfo-->dbCartNftInfo.Scan", "mmb_reg_id", pMmbInfo.MmbRegId)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000800001, err.Error())
		return false, bcnmafiacommon.E000800001, bcnmafiacommon.E000800001Msg, resp
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.HoldCartNftList == nil {
		resp.HoldCartNftList = make([]bmlmafiamem.HoldCartNftList, 0)
	}

	return true, "", "", resp
}

// CartOpenReq : 카르텔 개설 요청
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiamem.CartOpenReqInfo
// @Return bool, string, string
func CartOpenReq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiamem.CartOpenReqInfo) (bool, string, string) {

	var (
		cartOpenSocInfo []dbmlmafiacart.CartOpenSocInfo //카르텔개설소셜정보

		//cartOpenReqCnt  int64
		comparCartNm    string // 카르텔명
		comparReqCartNm string // 개설요청카르텔명
	)

	//// 개설요청 갯수 확인
	//d1 := db.Select(`COUNT(cart_open_req_reg_id)`).Table(`cart_open_req`).Where(`mmb_reg_id = ? AND cart_open_req_st_cd IN ('CA02700003', 'CA02700004', 'CA02700006')`, pMmbInfo.MmbRegId)
	//err := d1.Find(&cartOpenReqCnt).Error
	//if err != nil {
	//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartOpenReq-->cartOpenReqCnt-->Find", err.Error())
	//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700036, err.Error())
	//	return false, bcnmafiacommon.E000700036, bcnmafiacommon.E000700037Msg
	//}
	//
	//if cartOpenReqCnt > 0 {
	//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartOpenReqCan-->cartOpenReqCnt-->more than 0")
	//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700045)
	//	return false, bcnmafiacommon.E000700045, bcnmafiacommon.E000700045Msg
	//}

	// 현재 운영중인 카르텔명과 겹치는지 확인
	d2 := db.Select(`cart_nm`).Table(`cart`).Where(`cart_nm = ? AND cart_st_cd IN ('CA00100002', 'CA00100003')`, pRequest.CartNm)
	err := d2.Find(&comparCartNm).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartOpenReq-->cartNmInq-->Find", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700047, err.Error())
		return false, bcnmafiacommon.E000700047, bcnmafiacommon.E000700037Msg
	}

	if d2.RowsAffected != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartOpenReq-->RowsAffected")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700046)
		return false, bcnmafiacommon.E000700046, bcnmafiacommon.E000700046Msg
	}

	// 현재 신청한 카르텔명과 겹치는지 확인
	d3 := db.Select(`cart_nm`).Table(`cart_open_req`).Where(`cart_nm = ? AND cart_open_req_st_cd IN ('CA02700003', 'CA02700004', 'CA02700006')`, pRequest.CartNm)
	err = d3.Find(&comparReqCartNm).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartOpenReq-->cartNmInq-->Find", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700048, err.Error())
		return false, bcnmafiacommon.E000700048, bcnmafiacommon.E000700037Msg
	}

	if d3.RowsAffected != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartOpenReq-->RowsAffected")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700049)
		return false, bcnmafiacommon.E000700049, bcnmafiacommon.E000700046Msg
	}

	srvrTime, _ := utility.GetSrvrTime(db)

	cartOpenReqRegId := utility.MakeBizID("COR", 3)

	// 트랜잭션 시작
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	CartOpenNewReq := dbmlmafiacart.CartOpenReq{
		CartOpenReqRegId:       cartOpenReqRegId,
		CartOpenReqNo:          utility.MakeBizNumber("CR", 18),
		CartNm:                 pRequest.CartNm,
		CartOpenReqStCd:        "CA02700003",
		CartOpenReqdt:          srvrTime,
		CartDestn:              pRequest.CartDestn,
		CncrnSphrCd:            pRequest.CncrnSphrCd,
		NtryApvYn:              pRequest.NtryApvYn,
		OpenReqReply:           "",
		MmbRegId:               pMmbInfo.MmbRegId,
		CartProfImgFilePath:    pRequest.CartProfImgUrl,
		CartCvrImgFilePath:     pRequest.CartCvrImgUrl,
		CartMbleCvrImgFilePath: pRequest.CartMbleCvrImgUrl,
		Regdt:                  srvrTime,
		Regr:                   pMmbInfo.MmbRegId,
	}
	if err := tx.Create(&CartOpenNewReq).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartOpenReq-->CartOpenNewReq--?Create", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700037, err.Error())
		return false, bcnmafiacommon.E000700037, bcnmafiacommon.E000700037Msg
	}

	// 회원 소셜 URL 등록
	cartOpenSocInfo = make([]dbmlmafiacart.CartOpenSocInfo, len(pRequest.MmbSocUrlList))
	for idx, value := range pRequest.MmbSocUrlList {
		cartOpenSocInfo[idx].CartOpenReqRegId = cartOpenReqRegId
		cartOpenSocInfo[idx].SocUrl = value.MmbSocUrl
		cartOpenSocInfo[idx].Regdt = srvrTime
		cartOpenSocInfo[idx].Regr = pMmbInfo.MmbRegId
		cartOpenSocInfo[idx].RegSeq = int64(idx) + 1
	}

	if err = tx.Create(&cartOpenSocInfo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartOpenReq-->cartOpenSocInfo-->Create", err.Error())
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700056, err.Error())
		return false, bcnmafiacommon.E000700056, bcnmafiacommon.E000700037Msg
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartOpenReq-->Commit")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700057, err.Error())
		return false, bcnmafiacommon.E000700057, bcnmafiacommon.E000700037Msg
	}

	return true, "", ""
}

// CartOpenReqCan : 카르텔개설요청취소
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiamem.CartOpenCanReqInfo
// @Return bool, string, string
func CartOpenReqCan(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiamem.CartOpenCanReqInfo) (bool, string, string) {

	var (
		cartOpenReqStCd string // 카르텔개설요청상태코드
	)

	// 개설요청상태 확인
	err := db.Select(`cart_open_req_st_cd`).Table(`cart_open_req`).Where(`cart_open_req_no = ?`, pRequest.CartOpenReqNo).Find(&cartOpenReqStCd).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartOpenReqCan-->cartOpenReqStCd-->Find", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700039, err.Error())
		return false, bcnmafiacommon.E000700039, bcnmafiacommon.E000700038Msg
	}

	// 검토중 상태면 취소불가
	if cartOpenReqStCd == "CA02700004" {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartOpenReqCan-->cartOpenReqStCd--> ", cartOpenReqStCd)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700040)
		return false, bcnmafiacommon.E000700040, bcnmafiacommon.E000700040Msg
	}

	// 개설요청중일때만 취소가능
	if cartOpenReqStCd == "CA02700003" {

		// 카르텔 개설 요청 취소 업데이트
		srvrTime, _ := utility.GetSrvrTime(db)
		d2 := db.Table("cart_open_req").Where("cart_open_req_no = ?", pRequest.CartOpenReqNo)
		err = d2.Updates(map[string]interface{}{
			"cart_open_req_st_cd": "CA02700002",
			"moddt":               srvrTime,
			"modifr":              pMmbInfo.MmbRegId,
		}).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartOpenReqCan-->Update", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700038, err.Error())
			return false, bcnmafiacommon.E000700038, bcnmafiacommon.E000700038Msg
		}
	} else {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartOpenReqCan-->cartOpenReqStCd--> ", cartOpenReqStCd)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700043)
		return false, bcnmafiacommon.E000700043, bcnmafiacommon.E000700043Msg
	}

	return true, "", ""
}

// CartOpenReqChg : 카르텔 개설 요청 수정
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiamem.CartOpenChgReqInfo
// @Return bool, string, string
func CartOpenReqChg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiamem.CartOpenChgReqInfo) (bool, string, string) {

	var (
		cartOpenReqStCd string // 카르텔개설요청상태코드

		cartOpenSocInfo   []dbmlmafiacart.CartOpenSocInfo //카르텔개설소셜정보
		cartOpenReqDBInfo bmlmafiamem.CartOpenReqDBInfo   // 카르텔개설요청DB정보
	)

	// 개설요청상태 확인
	err := db.Select(`cart_open_req_st_cd`).Table(`cart_open_req`).Where(`cart_open_req_no = ?`, pRequest.CartOpenReqNo).Find(&cartOpenReqStCd).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartOpenReqChg-->cartOpenReqStCd-->Find", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700039, err.Error())
		return false, bcnmafiacommon.E000700039, bcnmafiacommon.E000700041Msg
	}

	// 검토중 상태면 수정불가
	if cartOpenReqStCd == "CA02700004" {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartOpenReqChg-->cartOpenReqStCd--> ", cartOpenReqStCd)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700040)
		return false, bcnmafiacommon.E000700040, bcnmafiacommon.E000700040Msg
	}

	// 카르텔개설요청DB정보 조회
	d1 := db.Select(`
			cart_open_req_reg_id,
			cart_nm,
			cncrn_sphr_cd,
			ntry_apv_yn,
			cart_destn,
			cart_prof_img_file_path,
			cart_cvr_img_file_path,
			cart_mble_cvr_img_file_path,
			moddt,
			modifr
		`).Table(`cart_open_req`).Where(`cart_open_req_no = ?`, pRequest.CartOpenReqNo)
	err = d1.Find(&cartOpenReqDBInfo).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartOpenReqChg-->cartOpenReqDBInfo-->Find", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700059, err.Error())
		return false, bcnmafiacommon.E000700059, bcnmafiacommon.E000700041Msg
	}

	// 신규 카르텔 이미지가 있을 때
	if len(pRequest.CartProfImgUrl) > 0 {
		cartOpenReqDBInfo.CartProfImgFilePath = pRequest.CartProfImgUrl
	}

	// 신규 카르텔 커버 이미지가 있을 때
	if len(pRequest.CartCvrImgUrl) > 0 {
		cartOpenReqDBInfo.CartCvrImgFilePath = pRequest.CartCvrImgUrl
	}

	// 신규 카르텔 모바일 커버 이미지가 있을 때
	if len(pRequest.CartMbleCvrImgUrl) > 0 {
		cartOpenReqDBInfo.CartMbleCvrImgFilePath = pRequest.CartMbleCvrImgUrl
	}

	// 트랜잭션 시작
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 개설요청중일때만 수정가능
	if cartOpenReqStCd == "CA02700003" {

		srvrTime, _ := utility.GetSrvrTime(db)
		d2 := tx.Table("cart_open_req").Where("cart_open_req_no = ?", pRequest.CartOpenReqNo)
		err = d2.Updates(map[string]interface{}{
			"cart_nm":                     cartOpenReqDBInfo.CartNm,
			"cncrn_sphr_cd":               cartOpenReqDBInfo.CncrnSphrCd,
			"ntry_apv_yn":                 cartOpenReqDBInfo.NtryApvYn,
			"cart_destn":                  cartOpenReqDBInfo.CartDestn,
			"cart_prof_img_file_path":     cartOpenReqDBInfo.CartProfImgFilePath,
			"cart_cvr_img_file_path":      cartOpenReqDBInfo.CartCvrImgFilePath,
			"cart_mble_cvr_img_file_path": cartOpenReqDBInfo.CartMbleCvrImgFilePath,
			"moddt":                       srvrTime,
			"modifr":                      pMmbInfo.MmbRegId,
		}).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartOpenReqChg-->Update", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700041, err.Error())
			return false, bcnmafiacommon.E000700041, bcnmafiacommon.E000700041Msg
		}
	} else {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartOpenReqChg-->cartOpenReqStCd--> ", cartOpenReqStCd)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700044)
		return false, bcnmafiacommon.E000700044, bcnmafiacommon.E000700044Msg
	}

	// 회원 소셜 등록 정보 초기화
	d1 = tx.Where("cart_open_req_reg_id = (SELECT cor.cart_open_req_reg_id FROM cart_open_req cor WHERE cor.cart_open_req_no = ?)", pRequest.CartOpenReqNo)
	err = d1.Delete(dbmlmafiacart.CartOpenSocInfo{}).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartOpenReqChg-->cartOpenSocInfo-->Delete", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700058, err.Error())
		tx.Rollback()
		return false, bcnmafiacommon.E000700058, bcnmafiacommon.E000700041Msg
	}

	if len(pRequest.MmbSocUrlList) > 0 {

		srvrTime, _ := utility.GetSrvrTime(db)

		// 회원 소셜 등록 정보 재설정
		cartOpenSocInfo = make([]dbmlmafiacart.CartOpenSocInfo, len(pRequest.MmbSocUrlList))
		for idx, value := range pRequest.MmbSocUrlList {
			cartOpenSocInfo[idx].CartOpenReqRegId = cartOpenReqDBInfo.CartOpenReqRegId
			cartOpenSocInfo[idx].SocUrl = value.MmbSocUrl
			cartOpenSocInfo[idx].Regr = pMmbInfo.MmbRegId
			cartOpenSocInfo[idx].Regdt = srvrTime
			cartOpenSocInfo[idx].RegSeq = int64(idx) + 1
		}

		if err = tx.Create(&cartOpenSocInfo).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartOpenReqChg-->cartOpenSocInfo-->Create", err.Error())
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700056, err.Error())
			return false, bcnmafiacommon.E000700056, bcnmafiacommon.E000700041Msg
		}

	} else {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartOpenReqChg->CncrnCre-->none Cncrncre")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700024)
		return false, bcnmafiacommon.E000700024, bcnmafiacommon.E000700024Msg
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartOpenReqChg-->Commit")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700057, err.Error())
		return false, bcnmafiacommon.E000700057, bcnmafiacommon.E000700041Msg
	}

	return true, "", ""
}

// CartOpenReqCnfmListInq : 카르텔 개설 요청 확인 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiamem.CartOpenCnfmListReq
// @Return bool, string, string, bmlmafiamem.CartOpenCnfmListReply
func CartOpenReqCnfmListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiamem.CartOpenCnfmListReq) (bool, string, string, bmlmafiamem.CartOpenCnfmListReply) {

	var (
		resp bmlmafiamem.CartOpenCnfmListReply
		//cartOpenReqCnt int64
	)

	//d2 := db.Select(`
	//	COUNT(cor.cart_open_req_no)
	//	`)
	//d2 = d2.Table(`cart_open_req cor`)
	//d2 = d2.Where(`cor.cart_open_req_st_cd IN ('CA02700003', 'CA02700004') AND cor.mmb_reg_id = ?`, pMmbInfo.MmbRegId)
	//err := d2.Find(&cartOpenReqCnt).Error
	//if err != nil {
	//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartOpenReqCnfmListInq-->Scan", err.Error())
	//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700042, err.Error())
	//	return false, bcnmafiacommon.E000700042, bcnmafiacommon.E000700042Msg, resp
	//}

	// 카르텔 개설 요청 확인 목록 조회(요청, 검토 상태가 있을 시)
	//if cartOpenReqCnt > 0 {

	// 카르텔 개설 요청 확인 목록 조회

	//dbNftCrdList := db.Scopes(utility.MblePaginate(int(pNftCrdListReq.PageNo), int(pNftCrdListReq.Pagerecnum), "nc.nft_crd_grd_cd ASC"))
	d1 := db.Select(`
		cor.cart_open_req_no,
		c.cart_no,
		cor.cart_nm,
		cor.cart_open_reqdt,
		cor.open_req_reply,
		cor.cart_open_req_st_cd,
		cc1.com_cd_nm AS cart_open_req_st_cd_nm
		`)
	d1 = d1.Table("cart_open_req cor")
	d1 = d1.Joins("INNER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'CA027' AND use_yn = 'Y') cc1 ON cc1.com_cd = cor.cart_open_req_st_cd")
	d1 = d1.Joins(`LEFT OUTER JOIN cart c ON c.cart_open_req_reg_id = cor.cart_open_req_reg_id`)
	d1 = d1.Where("cor.mmb_reg_id = ? AND cor.cart_open_req_st_cd NOT IN ('CA02700002')", pMmbInfo.MmbRegId).Order(`cart_open_reqdt DESC`)
	err := d1.Scan(&resp.CartOpenReqList).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartOpenReqCnfmListInq-->Scan", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700042, err.Error())
		return false, bcnmafiacommon.E000700042, bcnmafiacommon.E000700042Msg, resp
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.CartOpenReqList == nil {
		resp.CartOpenReqList = make([]bmlmafiamem.CartOpenReqList, 0)
	}

	//	// 카르텔 개설 요청 확인 목록 조회(요청, 검토 상태가 없을 시)
	//} else if cartOpenReqCnt == 0 {
	//
	//	d1 := db.Select(`
	//	cor.cart_open_req_no,
	//	c.cart_no,
	//	cor.cart_nm,
	//	cor.cart_open_reqdt,
	//	cor.open_req_reply,
	//	cor.cart_open_req_st_cd,
	//	cc1.com_cd_nm AS cart_open_req_st_cd_nm
	//	`)
	//	d1 = d1.Table("cart_open_req cor")
	//	d1 = d1.Joins("INNER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'CA027' AND use_yn = 'Y') cc1 ON cc1.com_cd = cor.cart_open_req_st_cd")
	//	d1 = d1.Joins(`LEFT OUTER JOIN cart c ON c.cart_open_req_reg_id = cor.cart_open_req_reg_id`)
	//	d1 = d1.Where("cor.mmb_reg_id = ? AND cor.cart_open_req_st_cd IN ('CA02700005', 'CA02700006')", pMmbInfo.MmbRegId).Limit(1)
	//	err = d1.Scan(&resp.CartOpenReqList).Error
	//	if err != nil {
	//		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartOpenReqCnfmListInq-->Scan", err.Error())
	//		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700042, err.Error())
	//		return false, bcnmafiacommon.E000700042, bcnmafiacommon.E000700042Msg, resp
	//	}
	//
	//	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	//	if resp.CartOpenReqList == nil {
	//		resp.CartOpenReqList = make([]bmlmafiamem.CartOpenReqList, 0)
	//	}
	//}

	return true, "", "", resp
}

// CartOpenReqCnfmDtlsInq : 카르텔 개설 요청 확인 상세 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiamem.CartOpenCnfmListReq
// @Return bool, string, string, bmlmafiamem.CartOpenCnfmListReply
func CartOpenReqCnfmDtlsInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiamem.CartOpenCnfmDtlsReqInfo) (bool, string, string, bmlmafiamem.CartOpenCnfmDtlsReply) {

	var (
		resp bmlmafiamem.CartOpenCnfmDtlsReply
	)

	d1 := db.Select(`
		cor.cart_nm AS cart_nm,
		cor.cart_prof_img_file_path AS cart_prof_img_url,
		cor.cart_cvr_img_file_path AS cart_cvr_img_url,
		cor.cart_mble_cvr_img_file_path AS cart_mble_cvr_img_url,
		cor.cart_destn AS cart_destn,
		cor.ntry_apv_yn AS ntry_apv_yn,
		cor.cncrn_sphr_cd AS cncrn_sphr_cd,
		cor.cart_open_reqdt AS cart_open_reqdt,
		cor.cart_open_req_st_cd AS cart_open_req_st_cd,
		cc1.com_cd_nm AS cart_open_req_st_cd_nm,
		cor.open_req_reply AS open_req_reply,
		c.cart_no AS cart_no
		`)
	d1 = d1.Table("cart_open_req cor")
	d1 = d1.Joins("INNER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'CA027' AND use_yn = 'Y') cc1 ON cc1.com_cd = cor.cart_open_req_st_cd")
	d1 = d1.Joins(`LEFT OUTER JOIN cart c ON c.cart_open_req_reg_id = cor.cart_open_req_reg_id`)
	d1 = d1.Where("cor.cart_open_req_no = ?", pRequest.CartOpenReqNo)
	err := d1.Find(&resp.CartOpenCnfmDtlsRes).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartOpenReqCnfmDtlsInq-->Find", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700054, err.Error())
		return false, bcnmafiacommon.E000700054, bcnmafiacommon.E000700054Msg, resp
	}

	d2 := db.Select(`
			cosi.soc_url AS mmb_soc_url
		`)
	d2 = d2.Table("cart_open_soc_info cosi")
	d2 = d2.Joins("INNER JOIN cart_open_req cor ON cor.cart_open_req_reg_id = cosi.cart_open_req_reg_id")
	d2 = d2.Where("cor.cart_open_req_no = ?", pRequest.CartOpenReqNo)
	err = d2.Scan(&resp.MmbSocUrlList).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartOpenReqCnfmDtlsInq-->MmbSocUrlList-->Scan", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700055, err.Error())
		return false, bcnmafiacommon.E000700055, bcnmafiacommon.E000700054Msg, resp
	}

	return true, "", "", resp
}

// UIColrSettp : UI색상 설정/변경
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiamem.CartOpenChgReqInfo
// @Return bool, string, string
func UIColrSettp(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiamem.UIColrSettpReqInfo) (bool, string, string) {

	var (
		mmbStCd string //회원상태코드
	)
	// 회원상태코드조회
	d1 := db.Select("mi.mmb_st_cd").Table("mmb_info mi").Where("mi.mmb_reg_id = ?", pMmbInfo.MmbRegId)
	if err := d1.Find(&mmbStCd).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "UIColrSettp-->mmbStCd-->Find", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700050Msg)
		return false, bcnmafiacommon.E000700050Msg, bcnmafiacommon.E000700051Msg
	}

	// 회원가입완료가 아니면 변경불가
	if mmbStCd != "MB00500005" {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "UIColrSettp-->mmbStCd--> ", mmbStCd)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700052)
		return false, bcnmafiacommon.E000700052, bcnmafiacommon.E000700052Msg
	}

	// UI구분코드가 카르텔메인UI일때만 수정가능
	if pRequest.UiDvCd == "CA03000001" {

		srvrTime, _ := utility.GetSrvrTime(db)
		d2 := db.Table("mmb_ui_settp").Where("mmb_reg_id = ? AND ui_dv_cd = ?", pMmbInfo.MmbRegId, pRequest.UiDvCd)
		err := d2.Updates(map[string]interface{}{
			"ui_settp_cd": pRequest.UiSettpCd,
			"moddt":       srvrTime,
			"modifr":      pMmbInfo.MmbRegId,
		}).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "UIColrSettp-->Update", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700051, err.Error())
			return false, bcnmafiacommon.E000700051, bcnmafiacommon.E000700051Msg
		}
	} else {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "UIColrSettp-->UiDvCd--> ", pRequest.UiDvCd)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700053)
		return false, bcnmafiacommon.E000700053, bcnmafiacommon.E000700051Msg
	}

	return true, "", ""
}

// SscrpUnfyPtclInq : 구독통합내역조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiamem.CartOpenChgReqInfo
// @Return bool, string, string
func SscrpUnfyPtclInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiamem.SscrpUnfyPtclReqInfo) (bool, string, string, bmlmafiamem.SscrpUnfyPtclReply) {

	var (
		resp bmlmafiamem.SscrpUnfyPtclReply //회신정보
	)

	srvrTime, _ := utility.GetSrvrTime(db)

	// 구독 중 인 구독플랜
	if strings.Compare(pRequest.SscrpStCd, bcnmafiamem.ActiveSscrp) == 0 {

		d1 := db.Select(`
				spi.img_logic_path,
				c.cart_no,
				c.cart_nm,
				sscrp_pmt_info.sscrp_plan_nm,
				sscrp_pmt_info.sscrp_enddt
				`).Table("sscrp_plan sp").
			Joins("LEFT OUTER JOIN sscrp_plan_img spi ON sp.sscrp_plan_reg_id = spi.sscrp_plan_reg_id").
			Joins("INNER JOIN sscrp_pmt_info sscrp_pmt_info ON sscrp_pmt_info.sscrp_pmt_reg_id = sp.sscrp_pmt_reg_id").
			Joins("INNER JOIN cart c ON c.cart_reg_id = sp.cart_reg_id").
			Where("sscrp_pmt_info.mmb_reg_id = ? AND sscrp_pmt_info.sscrp_enddt > ?", pMmbInfo.MmbRegId, srvrTime)
		if err := d1.Find(&resp.SscrpUnfyPtclList).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "UIColrSettp-->mmbStCd-->Find", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700050Msg)
			return false, bcnmafiacommon.E000700050Msg, bcnmafiacommon.E000700051Msg, resp
		}
		// 구독이 종료된 구독플랜
	} else if strings.Compare(pRequest.SscrpStCd, bcnmafiamem.ExpireSscrp) == 0 {

		d1 := db.Select(`
				spi.img_logic_path,
				c.cart_no,
				c.cart_nm,
				sscrp_pmt_info.sscrp_plan_nm,
				sscrp_pmt_info.sscrp_enddt
				`).Table("sscrp_plan sp").
			Joins("LEFT OUTER JOIN sscrp_plan_img spi ON sp.sscrp_plan_reg_id = spi.sscrp_plan_reg_id").
			Joins("INNER JOIN sscrp_pmt_info sscrp_pmt_info ON sscrp_pmt_info.sscrp_pmt_reg_id = sp.sscrp_pmt_reg_id").
			Joins("INNER JOIN cart c ON c.cart_reg_id = sp.cart_reg_id").
			Where("sscrp_pmt_info.mmb_reg_id = ? AND sscrp_pmt_info.sscrp_enddt <= ?", pMmbInfo.MmbRegId, srvrTime)
		if err := d1.Find(&resp.SscrpUnfyPtclList).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "UIColrSettp-->mmbStCd-->Find", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700050Msg)
			return false, bcnmafiacommon.E000700050Msg, bcnmafiacommon.E000700051Msg, resp
		}
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.SscrpUnfyPtclList == nil {
		resp.SscrpUnfyPtclList = make([]bmlmafiamem.SscrpUnfyPtclList, 0)
	}

	return true, "", "", resp
}

// SendEmail : 이메일 전송
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiamem.CartOpenChgReqInfo
// @Return bool, string, string
func SendEmail(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiamem.SendEmailReqInfo) (bool, string, string, bmlmafiamem.SendEmailReply) {

	var (
		resp bmlmafiamem.SendEmailReply
	)

	result, err := utility.SendingEmail(pRequest.Sender, pRequest.Recipients, pRequest.Subject, pRequest.Text, pRequest.Html)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "UIColrSettp-->UiDvCd--> ")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700053)
		return false, bcnmafiacommon.E000700053, "이메일 발송실패", resp
	}

	resp.ReplyInfo = result

	return true, "", "", resp
}

// SendBEmail : 이메일 전송
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiamem.CartOpenChgReqInfo
// @Return bool, string, string
func SendBulkEmail(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiamem.SendEmailReqInfo11) (bool, string, string) {
	var (
		sendEmailInfo []bmlmafiamem.SendEmailInfo
	)

	d1 := db.Select(`
		mi.nick AS nick, 
		mi.eml AS eml
		`)
	d1 = d1.Table("mmb_info mi")
	d1 = d1.Where("mi.korn_nm = '나재철'")
	err := d1.Scan(&sendEmailInfo).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "UIColrSettp-->UiDvCd--> ")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700053)
		return false, bcnmafiacommon.E000700053, "이메일 발송실패"
	}

	resp, err := utility.SendBulkEmail(sendEmailInfo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "UIColrSettp-->UiDvCd--> ")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700053)
		return false, bcnmafiacommon.E000700053, "이메일 발송실패"
	}

	fmt.Println(resp)
	return true, "", ""
}

// CreateEmailTemplate : 이메일템플릿생성
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiamem.CartOpenChgReqInfo
// @Return bool, string, string
func CreateEmailTemplate(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiamem.CreEmlTempReqInfo) (bool, string, string) {

	resp, err := utility.CreateEmailTemplate(pRequest.TempNm, pRequest.Subject, pRequest.Text, pRequest.Html)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "UIColrSettp-->UiDvCd--> ")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700053)
		return false, bcnmafiacommon.E000700053, "이메일 발송실패"
	}
	fmt.Print("머냐고 : ", resp.ResultMetadata)

	return true, "", ""
}

// DeleteEmailTemplate : 이메일템플릿삭제
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiamem.CartOpenChgReqInfo
// @Return bool, string, string
func DeleteEmailTemplate(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiamem.DelEmlTempReqInfo) (bool, string, string) {

	_, err := utility.DeleteEmailTemplate(pRequest.TempNm)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "UIColrSettp-->UiDvCd--> ")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700053)
		return false, bcnmafiacommon.E000700053, "이메일 템플릿 삭제 실패"
	}

	return true, "", ""
}

// EmailTemplateList : 이메일템플릿목록조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiamem.CartOpenChgReqInfo
// @Return bool, string, string
func EmailTemplateList(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiamem.EmlTempListReqInfo) (bool, string, string, *sesv2.ListEmailTemplatesOutput) {

	var resp *sesv2.ListEmailTemplatesOutput

	resp, err := utility.EmailTemplateList(pRequest.NextToken, pRequest.PageSize)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "UIColrSettp-->UiDvCd--> ")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700053)
		return false, bcnmafiacommon.E000700053, "이메일템플릿 목록 조회 실패", resp
	}

	return true, "", "", resp
}

// EmailTemplateCheck : 이메일템플릿확인
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiamem.CartOpenChgReqInfo
// @Return bool, string, string
func EmailTemplateCheck(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiamem.EmlTempCheckReqInfo) (bool, string, string, *sesv2.GetEmailTemplateOutput) {

	var resp *sesv2.GetEmailTemplateOutput

	resp, err := utility.CheckEmailTemplate(pRequest.EmlTempNm)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "UIColrSettp-->UiDvCd--> ")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700053)
		return false, bcnmafiacommon.E000700053, "이메일템플릿 목록 조회 실패", resp
	}

	return true, "", "", resp
}
