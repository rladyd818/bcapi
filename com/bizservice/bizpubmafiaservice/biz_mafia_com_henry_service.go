package bizpubmafiaservice

import (
	"gorm.io/gorm"
	"strings"

	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiamem "bcapi/com/bizconst/mafia/mem"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlpubmafiacommon "bcapi/com/bizmodels/pubmafia/common"
	"bcapi/lib/utility"
)

func init() {
}

// AppVerInq : COM-05-006 앱버전 정보조회 요청
// @Summary : MAF_116, 117
// @Description : 현재앱버전, 서버앱버전 비교 및 업데이트 확인
func AppVerInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlpubmafiacommon.AppVerInfoReq) (bool, string, string, bmlmafiacommon.AppVerInfoReply) {
	var (
		appVrInfo bmlmafiacommon.AppVerInfo
		SrvAppVer string
	)

	if strings.Compare(pRequest.CntnDvCd, bcnmafiamem.CntnDvApp) == 0 {

		// 앱의 최신 서버앱버전
		d1 := db.Select("avi.app_ver").
			Table("(SELECT app_ver, app_ver_st_cd FROM app_ver_info WHERE mble_os_cd = ? AND app_ver_st_cd = ?) AS avi", pRequest.MbleOsCd, bcnmafiamem.AppVerStUse).
			Order("avi.app_ver DESC LIMIT 1")
		if err := d1.Find(&SrvAppVer).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "AppVerInq-->Select", err.Error())
			return false, bcnmafiacommon.E000700020, bcnmafiacommon.E000700020Msg, bmlmafiacommon.AppVerInfoReply{}
		}

		// 업데이트 코드
		d2 := db.Select("cc.com_cd AS com_cd, cc.refn_value_1 AS refn_value").
			Table(`(SELECT com_cd, refn_value_1 FROM com_cd_info WHERE com_cd_grp_id = ? AND use_yn = 'Y') AS cc`, bcnmafiamem.AppUdtCdGrpId).
			Joins("INNER JOIN app_ver_info avi ON cc.com_cd = avi.update_cd").
			Where("avi.app_ver = ? AND avi.mble_os_cd = ?", pRequest.AppVer, pRequest.MbleOsCd)

		if err := d2.Find(&appVrInfo).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "UpdtCd-->Find", err.Error())
			return false, bcnmafiacommon.E000700021, bcnmafiacommon.E000700021Msg, bmlmafiacommon.AppVerInfoReply{}
		}

		// 서버앱버전과 현재앱버전이 같을 떄
		if strings.Compare(pRequest.AppVer, SrvAppVer) == 0 {
			res := bmlmafiacommon.AppVerInfoReply{
				UpdateCd:  appVrInfo.ComCd,
				UpdateMsg: appVrInfo.RefnValue,
			}
			return true, "", "", res
		} else if strings.Compare(pRequest.AppVer, SrvAppVer) > 0 {
			// 정상 사용 가능
			return true, "", "", bmlmafiacommon.AppVerInfoReply{}
		} else {
			// 서버앱버전이 현재앱버전보다 높을 떄
			res := bmlmafiacommon.AppVerInfoReply{
				UpdateCd:  appVrInfo.ComCd,
				UpdateMsg: appVrInfo.RefnValue,
				UpdateUrl: "",
			}
			return true, "", "", res
		}
	}

	return false, bcnmafiacommon.E000700075, bcnmafiacommon.E000700075Msg, bmlmafiacommon.AppVerInfoReply{}
}

// LgnMainPoupInfoInq : COM-05-009 로그인 메인 팝업 정보 조회
// @Summary :
// @Description : 로그인 메인 화면 공지 팝업용
func LgnMainPoupInfoInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo) (bmlmafiacommon.LgnMainPoupInfoReplyInfo, bool, string, string) {

	var lgnMainPoupInfoReplyInfo bmlmafiacommon.LgnMainPoupInfoReplyInfo

	dbNotiMttrInfo := db.Select("noti_no as poup_id, noti_title, noti_ctt").Table("noti_mttr").Where("noti_strdt <= now()").Where("noti_enddt >= now()").Where("main_bltn_yn = 'Y'")

	if err := dbNotiMttrInfo.Find(&lgnMainPoupInfoReplyInfo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "LgnMainPoupInfoInq-->noti_mttr", dbNotiMttrInfo.Error.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcncommon.E000100001, err.Error())
		return lgnMainPoupInfoReplyInfo, false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	return lgnMainPoupInfoReplyInfo, true, "", ""
}

// SysImgListInq : COM-05-012 시스템 이미지 목록 조회
// @Summary :
// @Description : 카르텔 투표의 소셜 아이콘 목록 조회 API
func SysImgListInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlpubmafiacommon.SysImgListInqReq) (reply bmlmafiacommon.SysImgListInqReply, yn bool, errCd string, errMsg string) {

	var (
		crdValid *gorm.DB
		encNew   *utility.ErrNCode
		err      error
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	crdValid = db.Select(`sii.sys_img_no      SysImgNo
							 , sii.sys_img_nm      SysImgNm
							 , sit.file_logic_path ThumnImgUrl
							 , sit.file_nm         FileNm
							 , sit.file_sz         FileSz
							 , sit.reg_seq         RegIdx`).
		Table(`(select * from sys_img_info where sys_img_cd = ?) sii`, pRequest.SysImgCd).
		Joins(`inner join (select * from sys_img_thumn where img_resol_cd = ?) sit
                    on sii.sys_img_reg_id = sit.sys_img_reg_id`, pRequest.ImgResolCd)
	crdValid = crdValid.Find(&reply.SysImgList)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("SscrpBrdChg --> Find(&cartBrdAdminGrdAuthInfo)").
			SetErrCode(bcnmafiacommon.E002210001, bcnmafiacommon.E002210001Caus, bcnmafiacommon.E002210001Msg).
			SetErr(err).
			Logfs("reply.SysImgList", reply.SysImgList)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	if len(reply.SysImgList) < 1 || reply.SysImgList == nil {
		reply.SysImgList = make([]bmlmafiacommon.SysImg, 0)
	}

	return reply, true, "", ""
}
