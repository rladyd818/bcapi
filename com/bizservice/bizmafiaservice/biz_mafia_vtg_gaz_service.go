package bizmafiaservice

import (
	_ "bcapi/app"
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiamem "bcapi/com/bizconst/mafia/mem"
	bmlcommon "bcapi/com/bizmodels/common"
	"database/sql"

	// bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"

	// dbmlmafiamem "bcapi/database/dbmodels/mafia/mem"
	// "database/sql"
	"fmt"
	"image"
	"path"
	"strconv"

	"github.com/disintegration/imaging"

	bmlmafiavtg "bcapi/com/bizmodels/mafia/vtg"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	"bcapi/lib/utility"

	"gorm.io/gorm"

	"strings"
	"time"
)

// // DeletePostTempFile 게시물을 등록/수정 후 임시파일을 삭제
// func DeleteVotTempFile(s3file *file.S3InfoForUpdateSingleDir, VotTemtImgUrl string) (err error) {
//
//	_, err = s3file.S3Info.DeleteObject(VotTemtImgUrl)
//
//	return
// }

// 투표게시판 권한 확인
func votBrdAuthCheck(db *gorm.DB, cartMmbDvCd, cartRegId, votBrdNo string) (string, error) {

	var (
		votBrdAuthCnt int64
		votBrdAuthYn  string
	)

	d1 := db.Table(`cart_vot_brd cvb`).
		Joins(`INNER JOIN cart_vot_brd_auth cvba ON cvba.cart_vot_brd_reg_id = cvb.cart_vot_brd_reg_id AND cvb.cart_vot_brd_no = ?`, votBrdNo).
		Where(`cvb.cart_reg_id = ? AND cvba.cart_mmb_dv_cd = ?`, cartRegId, cartMmbDvCd)
	err := d1.Count(&votBrdAuthCnt).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "votBrdAuthCheck-->Count", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, bcnmafiacommon.E002221094, err.Error())
		return "", nil
	}

	if votBrdAuthCnt > 0 {
		votBrdAuthYn = "Y"
	} else {
		votBrdAuthYn = "N"
	}

	return votBrdAuthYn, nil
}

// CartVotBaseInfoReg : 카르텔투표기본정보등록
// @Summary :
// @Description
func CartVotBaseInfoReg(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiavtg.CartVotBaseInfoRegReqInfo) (bool, string, string, bmlmafiavtg.CartVotBaseInfoRegReply) {
	var (
		resp bmlmafiavtg.CartVotBaseInfoRegReply

		cartMmbGrdInfo []bmlmafiavtg.CartMmbGrdInfo
		// encNew         *utility.ErrNCode
		cartVotBrdRegId string // 카르텔투표게시판등록ID
		// s3 *file.S3InfoForUpdateSingleDir

		cartVotThumnImgs []dbmlmafiacart.CartVotThumnImg
	)

	loc, _ := time.LoadLocation(bcnmafiacart.TmLocation)

	votStrdt, _ := time.ParseInLocation(bcncommon.TimeFormatHHMMSEC, pRequest.VotStrdt, loc)
	votEnddt, _ := time.ParseInLocation(bcncommon.TimeFormatHHMMSEC, pRequest.VotEnddt, loc)

	srvrTime, _ := utility.GetSrvrTime(db)

	// // 현재시간이 시작시간보다 이후면 등록, 임시저장 할 수 없음
	// if srvrTime.After(votStrdt) {
	//	return false, bcnmafiacommon.E002221071, bcnmafiacommon.E002221071Msg, resp
	// }

	// 종료시간이 시작시간보다 앞선 시간일 수 없음
	if votEnddt.Before(votStrdt) {
		return false, bcnmafiacommon.E002211095, bcnmafiacommon.E002221095Msg, resp
	}

	// 로그인한 회원의 권한체크
	res, err := cartAdminAuthInfo(db, pRequest.CartNo, *pMmbInfo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotBaseInfoReg-->cartAdminAuthInfo-->loginMmbAuth authMmbNo : ", pMmbInfo.MmbNo, err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221001, err.Error())
		return false, bcnmafiacommon.E002221001, bcnmafiacommon.E002221003Msg, resp
	}

	// 투표게시판권한 체크
	votBrdAuthYn, err := votBrdAuthCheck(db, res.CartMmbDvCd, res.CartRegId, pRequest.CartVotBrdNo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotBaseInfoReg-->votBrdAuthCheck", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221012, err.Error())
		return false, bcnmafiacommon.E002221012, bcnmafiacommon.E002221003Msg, resp
	}

	if strings.Compare(votBrdAuthYn, "Y") != 0 {
		return false, bcnmafiacommon.E002221012, bcnmafiacommon.E002221013Msg, resp
	}

	// 해당카르텔 전체회원등급등록ID 조회
	d1 := db.Select(`cart_mmb_grd_reg_id, cart_mmb_grd_no`).
		Table(`cart_mmb_grd`).
		Where(`cart_reg_id = ?`, res.CartRegId)
	err = d1.Scan(&cartMmbGrdInfo).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotBaseInfoReg-->cartMmbGrdInfo-->Scan", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221002, err.Error())
		return false, bcnmafiacommon.E002221002, bcnmafiacommon.E002221003Msg, resp
	}

	// 해당 카르텔 투표게시판 등록 ID조회
	d2 := db.Select(`cart_vot_brd_reg_id`).
		Table(`cart_vot_brd`).
		Where(`cart_reg_id = ? AND cart_vot_brd_no = ?`, res.CartRegId, pRequest.CartVotBrdNo)
	err = d2.Find(&cartVotBrdRegId).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotBaseInfoReg-->cartVotBrdRegId-->Count", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001700001, err.Error())
		return false, bcnmafiacommon.E002221004, bcnmafiacommon.E002221003Msg, resp
	}

	// 트랜잭션 Start
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 카르텔투표등록ID 생성
	cartVotRegId := utility.MakeBizID("CV", 4) // 카르텔투표등록ID,

	// 카르텔 투표 기본 정보 생성
	cartVotBaseInfo := dbmlmafiacart.CartVot{
		CartVotBrdRegId: cartVotBrdRegId,
		CartVotRegId:    cartVotRegId,
		CartVotNo:       utility.MakeBizNumber("CV", 18),
		VotTitle:        pRequest.VotTitle,
		VotCtt:          pRequest.VotCtt,
		VotStrdt:        sql.NullTime{Time: votStrdt, Valid: true},
		VotEnddt:        sql.NullTime{Time: votEnddt, Valid: true},
		CartVotStCd:     bcnmafiacart.CartVotStTmpSv,
		VotPtcnCnt:      0,
		PlrtyChoYn:      pRequest.PlrtyChoYn,
		ComentWrtgYn:    pRequest.ComentWrtgYn,
		AnnymVotYn:      pRequest.AnnymVotYn,
		VotPrtprtMarkCd: pRequest.VotPrtprtMarkCd,
		Regdt:           srvrTime,
		Regr:            pMmbInfo.MmbRegId,
	}

	if err := tx.Create(&cartVotBaseInfo).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotBaseInfoReg-->cartVotBaseInfo-->Create", err.Error())
		return false, bcnmafiacommon.E002221003, bcnmafiacommon.E002221003Msg, resp
	}

	// 투표 참여 권한 생성
	if len(pRequest.VotPtcnPosbAuthGrdReqList) > 0 {
		var cartVotAuthList []dbmlmafiacart.CartVotAuth
		cartVotAuthList = make([]dbmlmafiacart.CartVotAuth, len(pRequest.VotPtcnPosbAuthGrdReqList))
		for idx, v1 := range pRequest.VotPtcnPosbAuthGrdReqList {
			for _, v2 := range cartMmbGrdInfo {
				if v1.CartMmbGrdNo == v2.CartMmbGrdNo {
					cartVotAuthList[idx].CartVotRegId = cartVotRegId
					cartVotAuthList[idx].CartMmbGrdRegId = v2.CartMmbGrdRegId
					cartVotAuthList[idx].Regdt = srvrTime
					cartVotAuthList[idx].Regr = pMmbInfo.MmbRegId
					break
				}
			}
		}
		if err := tx.Create(&cartVotAuthList).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotBaseInfoReg-->cartVotAuth-->Create", err.Error())
			return false, bcnmafiacommon.E00221005, bcnmafiacommon.E002221003Msg, resp
		}
	}

	// // 게시물의 첨부파일 및 투표의 첨부파일로 사용될 s3
	// s3 = file.NewS3InfoForUpdateSingleDir(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])

	if len(pRequest.VotImgUrl) > 0 {

		UrlElement := GetSplitFileUrl(pRequest.VotImgUrl)

		img, _, err := utility.S3GetImgFile(pRequest.VotImgUrl, bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])
		if err != nil {
			tx.Rollback()
			fmt.Printf("이미지를 다운로드하는 중 오류가 발생했습니다: %v\n", err)
			return false, bcnmafiacommon.E002221006, bcnmafiacommon.E002221003Msg, resp
		}

		type ResizeList struct {
			width    int
			height   int
			sizePath string
		}

		type SliceInfo struct {
			sliceImg image.Image
			imgSize  string
			imgSeq   int
		}

		// 투표 썸네일일 경우 335, 600사이즈 필요함
		resizList := [4]ResizeList{
			{0, 0, bcnmafiacart.ImgSize1},       // 원본
			{335, 200, bcnmafiacart.ImgSize335}, // 모바일(목록)
			{375, 250, bcnmafiacart.ImgSize375}, // 모바일(상세)
			{600, 400, bcnmafiacart.ImgSize600}, // pc
		}

		// size를 돌면서 저장
		for _, s := range resizList {

			var (
				resizVotImg image.Image

				sliceImgs []image.Image

				sliceInfoList []SliceInfo
			)

			originVotImg := img

			// 규격이 있을때만 리사이징
			if s.width > 0 {
				resizVotImg = imaging.Resize(originVotImg, s.width, 0, imaging.Lanczos)

				// 리사이징 후 해당 이미지의 높이가 규격보다 높을때 슬라이스
				if resizVotImg.Bounds().Max.Y > s.height {
					sliceImgs = utility.SliceImg(resizVotImg, s.height)

					// 슬라이스된 배열 돌면서 슬라이스 정보 구성
					for i, slice := range sliceImgs {
						sliceInfo := SliceInfo{
							sliceImg: slice,
							imgSize:  s.sizePath,
							imgSeq:   i + 1,
						}
						sliceInfoList = append(sliceInfoList, sliceInfo)
					}
					// 리사이징은 했는데 해당 이미지의 높이가 규격보다 적을 경우 시퀀스 1로 그냥 저장
				} else {
					sliceInfo := SliceInfo{
						sliceImg: resizVotImg,
						imgSize:  s.sizePath,
						imgSeq:   1,
					}
					sliceInfoList = append(sliceInfoList, sliceInfo)
				}

				for _, sliceInfo := range sliceInfoList {

					pTgtUrl := path.Join(bcnmafiamem.FileUploadCartVotImg, pRequest.CartNo, cartVotBaseInfo.CartVotNo, sliceInfo.imgSize, UrlElement.FileName+"_"+strconv.Itoa(sliceInfo.imgSeq)+UrlElement.Ext)
					err = utility.S3SaveImg(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pTgtUrl, sliceInfo.sliceImg)
					if err != nil {
						tx.Rollback()
						utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotBaseInfoReg->S3SaveImg->VotThumnImg")
						utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221007)
						return false, bcnmafiacommon.E002221007, bcnmafiacommon.E002221003Msg, resp
					}

					// 대상 url 요소
					pTgtFullUrl := UrlElement.DomainUri + "/" + pTgtUrl
					tgtFullUrlElement := GetSplitFileUrl(pTgtFullUrl)

					// u, err := url.Parse(pRequest.VotImgUrl)
					// if err != nil {
					//	tx.Rollback()
					//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartReg->CartProfImgUrl->Parse")
					//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.ME001500018)
					//	return false, bcnmafiacommon.ME001500018, bcnmafiacommon.ME001500017Msg
					// }
					//
					// votThumnImgURL := strings.Replace(pRequest.VotImgUrl, u.EscapedPath(), "/"+pTgtUrl, -1)

					// 저장된 파일의 헤더 가져오기
					output, err := utility.S3GetObject(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pTgtUrl)
					if err != nil {
						tx.Rollback()
						return false, bcnmafiacommon.E002221008, bcnmafiacommon.E002221003Msg, resp
					}

					votThumnImgSliceSave := dbmlmafiacart.CartVotThumnImg{
						CartVotRegId:  cartVotRegId,
						ImgResolCd:    sliceInfo.imgSize,
						RegSeq:        int64(sliceInfo.imgSeq),
						FilePhycPath:  "",
						FileLogicPath: tgtFullUrlElement.FullUrl,
						FileNm:        tgtFullUrlElement.FilenameExt,
						FileSz:        *output.ContentLength,
						Regdt:         srvrTime,
						Regr:          pMmbInfo.MmbRegId,
					}
					cartVotThumnImgs = append(cartVotThumnImgs, votThumnImgSliceSave)
				}

			} else {

				pTgtUrl := path.Join(bcnmafiamem.FileUploadCartVotImg, pRequest.CartNo, cartVotBaseInfo.CartVotNo, s.sizePath, UrlElement.FilenameExt)
				err = utility.S3SaveImg(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pTgtUrl, originVotImg)
				if err != nil {
					tx.Rollback()
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotBaseInfoReg->S3SaveImg->VotOrgImg")
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221007)
					return false, bcnmafiacommon.E002221007, bcnmafiacommon.E002221003Msg, resp
				}

				// 대상 url 요소
				pTgtFullUrl := UrlElement.DomainUri + "/" + pTgtUrl
				tgtFullUrlElement := GetSplitFileUrl(pTgtFullUrl)

				// u, err := url.Parse(pRequest.VotImgUrl)
				// if err != nil {
				//	tx.Rollback()
				//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartReg->CartProfImgUrl->Parse")
				//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.ME001500018)
				//	return false, bcnmafiacommon.ME001500018, bcnmafiacommon.ME001500017Msg
				// }
				//
				// votThumnImgURL := strings.Replace(pRequest.VotImgUrl, u.EscapedPath(), "/"+pTgtUrl, -1)

				// 저장된 파일의 헤더 가져오기
				output, err := utility.S3GetObject(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pTgtUrl)
				if err != nil {
					tx.Rollback()
					return false, bcnmafiacommon.E002221008, bcnmafiacommon.E002221003Msg, resp
				}

				votThumnImgSave := dbmlmafiacart.CartVotThumnImg{
					CartVotRegId:  cartVotRegId,
					ImgResolCd:    s.sizePath,
					RegSeq:        1,
					FilePhycPath:  "",
					FileLogicPath: tgtFullUrlElement.FullUrl,
					FileNm:        tgtFullUrlElement.FilenameExt,
					FileSz:        *output.ContentLength,
					Regdt:         srvrTime,
					Regr:          pMmbInfo.MmbRegId,
				}
				cartVotThumnImgs = append(cartVotThumnImgs, votThumnImgSave)
			}

		}

		resp.CartVotNo = cartVotBaseInfo.CartVotNo

		if err := tx.Create(&cartVotThumnImgs).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotBaseInfoReg->cartVotImgs->Create", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221009, err.Error())
			tx.Rollback()
			return false, bcnmafiacommon.E002221009, bcnmafiacommon.E002221003Msg, resp
		}
	}

	// 투표 이미지의 임시파일 삭제
	rslt, _, _ := utility.DeleteObject(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pRequest.VotImgUrl)
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotBaseInfoReg->VotTempImgFile->AwsS3DeleteFile", rslt)

	// 트랜잭션 COMMIT or 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		utility.PrintLog(nil, bcncommon.SystemLogError, "CartVotBaseInfoReg->Commit Error")
		utility.PrintLog(nil, bcncommon.SystemLogError, bcnmafiacommon.E002221010, txErr.Error())
		return false, bcnmafiacommon.E002221010, bcnmafiacommon.E002221003Msg, resp
	}

	return true, "", "", resp
}

// CartVotBaseInfoInq : 카르텔투표기본정보조회
// @Summary :
// @Description :
func CartVotBaseInfoInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, pRequest *bmlmafiavtg.CartVotBaseInfoReq) (bool, string, string, bmlmafiavtg.CartVotBaseInfoReply) {
	var (
		resp bmlmafiavtg.CartVotBaseInfoReply
	)

	// 로그인한 회원의 권한체크
	res, err := cartAdminAuthInfo(db, pRequest.CartNo, pMmbInfo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotBaseInfoInq-->cartAdminAuthInfo-->loginMmbAuth authMmbNo : ", pMmbInfo.MmbNo, err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221001, err.Error())
		return false, bcnmafiacommon.E002221001, bcnmafiacommon.E002221014Msg, resp
	}

	// 투표게시판권한 체크
	votBrdAuthYn, err := votBrdAuthCheck(db, res.CartMmbDvCd, res.CartRegId, pRequest.CartVotBrdNo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotBaseInfoInq-->votBrdAuthCheck", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221012, err.Error())
		return false, bcnmafiacommon.E002221012, bcnmafiacommon.E002221014Msg, resp
	}

	if strings.Compare(votBrdAuthYn, "Y") != 0 {
		return false, bcnmafiacommon.E002221012, bcnmafiacommon.E002221013Msg, resp
	}

	// 카르텔 투표 기본 정보 조회
	d1 := db.Select(`
			cv.cart_vot_no AS cart_vot_no,
			cv.vot_title AS vot_title,
			cv.vot_ctt AS vot_ctt,
			DATE_FORMAT(cv.vot_strdt, '%Y-%m-%d %H:%i:%s') AS vot_strdt,
			DATE_FORMAT(cv.vot_enddt, '%Y-%m-%d %H:%i:%s') AS vot_enddt,
			cv.cart_vot_st_cd AS cart_vot_st_cd,
			cv.plrty_cho_yn AS plrty_cho_yn,
			cv.coment_wrtg_yn AS coment_wrtg_yn,
			cv.annym_vot_yn AS annym_vot_yn,
			cv.vot_prtprt_mark_cd AS vot_prtprt_mark_cd
		`).
		Table("(SELECT cart_vot_brd_reg_id FROM cart_vot_brd WHERE cart_vot_brd_no = ?) cvb", pRequest.CartVotBrdNo).
		Joins("INNER JOIN cart_vot cv ON cv.cart_vot_brd_reg_id = cvb.cart_vot_brd_reg_id AND cart_vot_no = ?", pRequest.CartVotNo)
	err = d1.Find(&resp.CartVotBaseInfo).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotBaseInfoInq-->CartVotBaseInfo-->Find", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221014, err.Error())
		return false, bcnmafiacommon.E002221014, bcnmafiacommon.E002221014Msg, resp
	}

	// 카르텔 투표 권한 목록조회
	d2 := db.Select(`
			cmg.cart_mmb_grd_no,
			cmg.cart_mmb_grd_nm,
    		CASE WHEN ISNULL(cv.cart_vot_reg_id) = 0 THEN 'Y' ELSE 'N' END AS vot_ptcn_posb_yn
		`).
		Table("(SELECT cart_vot_reg_id FROM cart_vot WHERE cart_vot_no = ?) AS cv", pRequest.CartVotNo).
		Joins("INNER JOIN cart_vot_auth cva ON cva.cart_vot_reg_id = cv.cart_vot_reg_id").
		Joins("RIGHT OUTER JOIN (SELECT cart_mmb_grd_reg_id, cart_mmb_grd_no, cart_mmb_grd_nm, cart_mmb_dv_cd FROM cart_mmb_grd WHERE cart_reg_id = ?) AS cmg ON cmg.cart_mmb_grd_reg_id = cva.cart_mmb_grd_reg_id", res.CartRegId).
		Where("cmg.cart_mmb_dv_cd != ?", bcnmafiacart.CartMmbDvMaster)
	err = d2.Scan(&resp.VotPtcnPosbAuthGrdList).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotBaseInfoInq-->VotPtcnPosbAuthGrdList-->Scan", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002210015, err.Error())
		return false, bcnmafiacommon.E002210015, bcnmafiacommon.E002221014Msg, resp
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.VotPtcnPosbAuthGrdList == nil {
		resp.VotPtcnPosbAuthGrdList = make([]bmlmafiavtg.VotPtcnPosbAuthGrdList, 0)
	}

	// 투표 원본 이미지 조회
	d3 := db.Select(`
			cvti.file_logic_path AS vot_org_img_url
				`).
		Table("cart_vot_thumn_img cvti").
		Where("cvti.cart_vot_reg_id = (SELECT cv.cart_vot_reg_id FROM cart_vot cv WHERE cv.cart_vot_no = ?) AND cvti.img_resol_cd = ?", pRequest.CartVotNo, bcnmafiacart.ImgSize1)
	err = d3.Find(&resp.VotOrgImg).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotBaseInfoInq-->VotOrgImg-->Find", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221016, err.Error())
		return false, bcnmafiacommon.E002221016, bcnmafiacommon.E002221014Msg, resp
	}
	resp.VotOrgImg.ImgResolCd = bcnmafiacart.ImgSize1

	// 앱용 이미지
	if pWebAppTokenInfo.TokenCntnDvCd == bcnmafiamem.CntnDvApp || pWebAppTokenInfo.TokenCntnDvCd == bcnmafiamem.CntnDvMblWeb {
		d4 := db.Select(`
			cvti.reg_seq AS vot_Thumn_img_idx,
			cvti.file_logic_path AS vot_thumn_img_url
				`).
			Table("cart_vot_thumn_img cvti").
			Where("cvti.cart_vot_reg_id = (SELECT cv.cart_vot_reg_id FROM cart_vot cv WHERE cv.cart_vot_no = ?) AND cvti.img_resol_cd = ?", pRequest.CartVotNo, bcnmafiacart.ImgSize375)
		err = d4.Find(&resp.VotThumnImg.VotThumnImgPatList).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotBaseInfoInq-->VotThumnImgPatList-->Find", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221017, err.Error())
			return false, bcnmafiacommon.E002221017, bcnmafiacommon.E002221014Msg, resp
		}
		resp.VotThumnImg.ImgResolCd = bcnmafiacart.ImgSize375
		resp.VotThumnImg.ImgPatCnt = d4.RowsAffected
	}

	// 웹용 이미지
	if pWebAppTokenInfo.TokenCntnDvCd == bcnmafiamem.CntnDvWeb {
		d5 := db.Select(`
			cvti.reg_seq AS vot_thumn_img_idx,
			cvti.file_logic_path AS vot_thumn_img_url
				`).
			Table("cart_vot_thumn_img cvti").
			Where("cvti.cart_vot_reg_id = (SELECT cv.cart_vot_reg_id FROM cart_vot cv WHERE cv.cart_vot_no = ?) AND cvti.img_resol_cd = ?", pRequest.CartVotNo, bcnmafiacart.ImgSize600)
		err = d5.Find(&resp.VotThumnImg.VotThumnImgPatList).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotBaseInfoInq-->VotThumnImgPatList-->Find", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221018, err.Error())
			return false, bcnmafiacommon.E002221018, bcnmafiacommon.E002221014Msg, resp
		}
		resp.VotThumnImg.ImgResolCd = bcnmafiacart.ImgSize600
		resp.VotThumnImg.ImgPatCnt = d5.RowsAffected
	}

	return true, "", "", resp
}

// PrgrCartVotBaseInfoChg : 진행카르텔투표기본정보수정
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func PrgrCartVotBaseInfoChg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiavtg.PrgrCartVotChgReqInfo) (bool, string, string) {

	// 진행카르텔투표수정
	// 진행중인지 검증 필요 - 애당초 진행만할꺼니까 검증 필요없음
	// 제목, 투표이미지, 내용수정만
	// 요청 이미지 Url 길이체크
	// s3 기존 이미지 삭제 (원본, 슬라이스) - 해상도코드까지만 넣어도 삭제되는지 확인

	var (
		// s3 *file.S3InfoForUpdateSingleDir

		cartVotRegId string // 카르텔투표등록id
	)

	// 로그인한 회원의 권한체크
	res, err := cartAdminAuthInfo(db, pRequest.CartNo, pMmbInfo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PrgrCartVotBaseInfoChg-->cartAdminAuthInfo-->loginMmbAuth authMmbNo : ", pMmbInfo.MmbNo, err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221001, err.Error())
		return false, bcnmafiacommon.E002221001, bcnmafiacommon.E002221040Msg
	}

	votBrdAuthYn, err := votBrdAuthCheck(db, res.CartMmbDvCd, res.CartRegId, pRequest.CartVotBrdNo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PrgrCartVotBaseInfoChg-->votBrdAuthCheck", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221012, err.Error())
		return false, bcnmafiacommon.E002221012, bcnmafiacommon.E002221040Msg
	}

	if strings.Compare(votBrdAuthYn, "Y") != 0 {
		return false, bcnmafiacommon.E002221012, bcnmafiacommon.E002221013Msg
	}

	srvrTime, _ := utility.GetSrvrTime(db)

	// 카르텔 투표 등록 ID조회
	d1 := db.Select("cart_vot_reg_id").Table("cart_vot").Where("cart_vot_no = ?", pRequest.CartVotNo)
	if err = d1.Take(&cartVotRegId).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PrgrCartVotBaseInfoChg-->cartVotRegId-->Find", err.Error())
		return false, bcnmafiacommon.E002221041, bcnmafiacommon.E002221040Msg
	}

	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 카르텔 투표 기본 정보 수정
	d2 := tx.Table("cart_vot").Where("cart_vot_no = ?", pRequest.CartVotNo)
	err = d2.Updates(map[string]interface{}{
		"vot_title": pRequest.VotTitle,
		"vot_ctt":   pRequest.VotCtt,
		"moddt":     srvrTime,
		"modifr":    pMmbInfo.MmbRegId,
	}).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PrgrCartVotBaseInfoChg-->PrgrCartVotBaseInfo-->Update", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221042, err.Error())
		tx.Rollback()
		return false, bcnmafiacommon.E002221042, bcnmafiacommon.E002221040Msg
	}

	// 투표이미지 정보가 있을때만 수정
	if len(pRequest.VotImgUrl) > 0 {

		var (
			cartVotThumnImgs []dbmlmafiacart.CartVotThumnImg
		)

		// 투표 이미지 초기화
		votImgDel := tx.Where("cart_vot_reg_id = (SELECT cv.cart_vot_reg_id FROM cart_vot cv WHERE cv.cart_vot_no = ?)", pRequest.CartVotNo)
		err = votImgDel.Delete(dbmlmafiacart.CartVotThumnImg{}).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PrgrCartVotBaseInfoChg-->votImgDel-->Delete", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221043, err.Error())
			tx.Rollback()
			return false, bcnmafiacommon.E002221043, bcnmafiacommon.E002221040Msg
		}

		UrlElement := GetSplitFileUrl(pRequest.VotImgUrl)

		img, _, err := utility.S3GetImgFile(pRequest.VotImgUrl, bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])
		if err != nil {
			fmt.Printf("이미지를 다운로드하는 중 오류가 발생했습니다: %v\n", err)
			tx.Rollback()
			return false, bcnmafiacommon.E002221006, bcnmafiacommon.E002221040Msg
		}

		type ResizeList struct {
			width    int
			height   int
			sizePath string
		}

		type SliceInfo struct {
			sliceImg image.Image
			imgSize  string
			imgSeq   int
		}

		// 투표 썸네일일 경우 335, 600사이즈 필요함
		resizList := [4]ResizeList{
			{0, 0, bcnmafiacart.ImgSize1},       // 원본
			{335, 200, bcnmafiacart.ImgSize335}, // 모바일(목록)
			{375, 250, bcnmafiacart.ImgSize375}, // 모바일(상세)
			{600, 400, bcnmafiacart.ImgSize600}, // pc
		}

		// size를 돌면서 저장
		for _, s := range resizList {

			var (
				resizVotImg image.Image

				sliceImgs []image.Image

				sliceInfoList []SliceInfo
			)

			originVotImg := img

			// 삭제할 URL
			pDelUrl := path.Join(bcnmafiamem.FileUploadCartVotImg, pRequest.CartNo, pRequest.CartVotNo, s.sizePath)

			// 수정 전 이미지 삭제
			// 기존 s3에 저장되어있는 해상도에 따라 투표 이미지 전부 삭제
			// err = DeleteVotTempFile(s3, pDelUrl)
			// if err != nil {
			//	return false, bcnmafiacommon.E002221006, bcnmafiacommon.E002221003Msg
			// }

			// 규격이 있을때만 리사이징
			if s.width > 0 {
				resizVotImg = imaging.Resize(originVotImg, s.width, 0, imaging.Lanczos)

				// 리사이징 후 해당 이미지의 높이가 규격보다 높을때 슬라이스
				if resizVotImg.Bounds().Max.Y > s.height {
					sliceImgs = utility.SliceImg(resizVotImg, s.height)

					// 슬라이스된 배열 돌면서 슬라이스 정보 구성
					for i, slice := range sliceImgs {
						sliceInfo := SliceInfo{
							sliceImg: slice,
							imgSize:  s.sizePath,
							imgSeq:   i + 1,
						}
						sliceInfoList = append(sliceInfoList, sliceInfo)
					}
					// 리사이징은 했는데 해당 이미지의 높이가 규격보다 적을 경우 시퀀스 1로 그냥 저장
				} else {
					sliceInfo := SliceInfo{
						sliceImg: resizVotImg,
						imgSize:  s.sizePath,
						imgSeq:   1,
					}
					sliceInfoList = append(sliceInfoList, sliceInfo)
				}

				for _, sliceInfo := range sliceInfoList {

					pSaveUrl := path.Join(pDelUrl, UrlElement.FileName+"_"+strconv.Itoa(sliceInfo.imgSeq)+UrlElement.Ext)
					err = utility.S3SaveImg(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pSaveUrl, sliceInfo.sliceImg)
					if err != nil {
						tx.Rollback()
						utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PrgrCartVotBaseInfoChg->S3SaveImg->VotThumnImg")
						utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221007)
						return false, bcnmafiacommon.E002221007, bcnmafiacommon.E002221040Msg
					}

					// 대상 url 요소
					pTgtFullUrl := UrlElement.DomainUri + "/" + pSaveUrl
					tgtFullUrlElement := GetSplitFileUrl(pTgtFullUrl)

					// u, err := url.Parse(pRequest.VotImgUrl)
					// if err != nil {
					//	tx.Rollback()
					//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartReg->CartProfImgUrl->Parse")
					//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.ME001500018)
					//	return false, bcnmafiacommon.ME001500018, bcnmafiacommon.ME001500017Msg
					// }
					//
					// votThumnImgURL := strings.Replace(pRequest.VotImgUrl, u.EscapedPath(), "/"+pSaveUrl, -1)

					// 저장된 파일의 헤더 가져오기
					output, err := utility.S3GetObject(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pSaveUrl)
					if err != nil {
						tx.Rollback()
						return false, bcnmafiacommon.E002221008, bcnmafiacommon.E002221040Msg
					}

					votThumnImgSliceSave := dbmlmafiacart.CartVotThumnImg{
						CartVotRegId:  cartVotRegId,
						ImgResolCd:    sliceInfo.imgSize,
						RegSeq:        int64(sliceInfo.imgSeq),
						FilePhycPath:  "",
						FileLogicPath: tgtFullUrlElement.FullUrl,
						FileNm:        tgtFullUrlElement.FilenameExt,
						FileSz:        *output.ContentLength,
						Regdt:         srvrTime,
						Regr:          pMmbInfo.MmbRegId,
					}
					cartVotThumnImgs = append(cartVotThumnImgs, votThumnImgSliceSave)
				}
			} else {

				pSaveUrl := path.Join(pDelUrl, UrlElement.FilenameExt)

				err = utility.S3SaveImg(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pSaveUrl, originVotImg)
				if err != nil {
					tx.Rollback()
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PrgrCartVotBaseInfoChg->S3SaveImg->VotOrgImg")
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221007)
					return false, bcnmafiacommon.E002221007, bcnmafiacommon.E002221040Msg
				}

				// 대상 url 요소
				pTgtFullUrl := UrlElement.DomainUri + "/" + pSaveUrl
				tgtFullUrlElement := GetSplitFileUrl(pTgtFullUrl)

				// u, err := url.Parse(pRequest.VotImgUrl)
				// if err != nil {
				//	tx.Rollback()
				//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartReg->CartProfImgUrl->Parse")
				//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.ME001500018)
				//	return false, bcnmafiacommon.ME001500018, bcnmafiacommon.ME001500017Msg
				// }

				// votThumnImgURL := strings.Replace(pRequest.VotImgUrl, u.EscapedPath(), "/"+pSaveUrl, -1)

				// 저장된 파일의 헤더 가져오기
				output, err := utility.S3GetObject(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pSaveUrl)
				if err != nil {
					tx.Rollback()
					return false, bcnmafiacommon.E002221008, bcnmafiacommon.E002221040Msg
				}

				votThumnImgSave := dbmlmafiacart.CartVotThumnImg{
					CartVotRegId:  cartVotRegId,
					ImgResolCd:    s.sizePath,
					RegSeq:        1,
					FilePhycPath:  "",
					FileLogicPath: tgtFullUrlElement.FullUrl,
					FileNm:        tgtFullUrlElement.FilenameExt,
					FileSz:        *output.ContentLength,
					Regdt:         srvrTime,
					Regr:          pMmbInfo.MmbRegId,
				}
				cartVotThumnImgs = append(cartVotThumnImgs, votThumnImgSave)
			}
		}

		if err := tx.Create(&cartVotThumnImgs).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PrgrCartVotBaseInfoChg->cartVotThumnImgs->Create", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221044, err.Error())
			tx.Rollback()
			return false, bcnmafiacommon.E002221044, bcnmafiacommon.E002221040Msg
		}

		// 투표 이미지의 임시파일 삭제
		rslt, _, _ := utility.DeleteObject(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pRequest.VotImgUrl)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PrgrCartVotBaseInfoChg->VotTempImg->AwsS3DeleteFile", rslt)
	}

	tx = tx.Commit()
	if tx.Error != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221010, err.Error())
		return false, bcnmafiacommon.E002221010, bcnmafiacommon.E002221010Msg
	}
	return true, "", ""
}

// TmpRsvCartVotBaseInfoChg : 임시예약카르텔투표기본정보수정
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func TmpRsvCartVotBaseInfoChg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiavtg.TmpRsvCartVotChgReqInfo) (bool, string, string) {

	var (
		cartMmbGrdInfo []bmlmafiavtg.CartMmbGrdInfo // 카르텔회원등급정보

		// s3 *file.S3InfoForUpdateSingleDir

		cartVotInfo dbmlmafiacart.CartVot
	)

	srvrTime, _ := utility.GetSrvrTime(db)

	loc, _ := time.LoadLocation(bcnmafiacart.TmLocation)

	votStrdt, _ := time.ParseInLocation(bcncommon.TimeFormatHHMMSEC, pRequest.VotStrdt, loc)
	votEnddt, _ := time.ParseInLocation(bcncommon.TimeFormatHHMMSEC, pRequest.VotEnddt, loc)

	// // 현재시간이 시작시간보다 이후면 수정안됨
	// if srvrTime.After(votStrdt) {
	//	return false, bcnmafiacommon.E002221071, bcnmafiacommon.E002221071Msg
	// }

	// 종료시간이 시작시간보다 앞서면 수정 불가
	if votEnddt.Before(votStrdt) {
		return false, bcnmafiacommon.E002211095, bcnmafiacommon.E002221095Msg
	}

	// 로그인한 회원의 권한체크
	res, err := cartAdminAuthInfo(db, pRequest.CartNo, pMmbInfo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TmpRsvCartVotBaseInfoChg-->cartAdminAuthInfo-->loginMmbAuth authMmbNo : ", pMmbInfo.MmbNo, err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205002, err.Error())
		return false, bcnmafiacommon.E002221001, bcnmafiacommon.E002221040Msg
	}

	votBrdAuthYn, err := votBrdAuthCheck(db, res.CartMmbDvCd, res.CartRegId, pRequest.CartVotBrdNo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TmpRsvCartVotBaseInfoChg-->votBrdAuthCheck", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221012, err.Error())
		return false, bcnmafiacommon.E002221012, bcnmafiacommon.E002221040Msg
	}

	if strings.Compare(votBrdAuthYn, "Y") != 0 {
		return false, bcnmafiacommon.E002221012, bcnmafiacommon.E002221013Msg
	}

	// 요청대상 카르텔 투표 조회
	d1 := db.Where("cart_vot_no = ?", pRequest.CartVotNo)
	if err = d1.Find(&cartVotInfo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TmpRsvCartVotBaseInfoChg-->cartVotRegId-->Find", err.Error())
		return false, bcnmafiacommon.E002221041, bcnmafiacommon.E002221040Msg
	}

	// 예약된 투표일 경우
	if strings.Compare(cartVotInfo.CartVotStCd, bcnmafiacart.CartVotStRsv) == 0 {
		// 예약 투표의 투표시작시간보다 1시간전
		befOneHourVotStr := cartVotInfo.VotStrdt.Time.Add(-time.Hour)

		// 현재시간이 예약투표의 시작시간 1시간전보다 뒤면 수정불가
		if srvrTime.After(befOneHourVotStr) {
			return false, bcnmafiacommon.E002221104, bcnmafiacommon.E002221104Msg
		}
	}

	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 카르텔 투표 기본 정보 수정
	d2 := tx.Table("cart_vot").Where("cart_vot_no = ?", pRequest.CartVotNo)
	err = d2.Updates(map[string]interface{}{
		"vot_title":          pRequest.VotTitle,
		"vot_ctt":            pRequest.VotCtt,
		"vot_strdt":          votStrdt,
		"vot_enddt":          votEnddt,
		"plrty_cho_yn":       pRequest.PlrtyChoYn,
		"coment_wrtg_yn":     pRequest.ComentWrtgYn,
		"annym_vot_yn":       pRequest.AnnymVotYn,
		"vot_prtprt_mark_cd": pRequest.VotPrtprtMarkCd,
		"moddt":              srvrTime,
		"modifr":             pMmbInfo.MmbRegId,
	}).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TmpRsvCartVotBaseInfoChg-->CartVotBaseInfo-->Update", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221042, err.Error())
		tx.Rollback()
		return false, bcnmafiacommon.E002221042, bcnmafiacommon.E002221040Msg
	}

	// 투표 참여가능 등급 목록 초기화
	votPtcnPosbAuthGrdDel := tx.Where("cart_vot_reg_id = (SELECT cv.cart_vot_reg_id FROM cart_vot cv WHERE cv.cart_vot_no = ?)", pRequest.CartVotNo)
	err = votPtcnPosbAuthGrdDel.Delete(dbmlmafiacart.CartVotAuth{}).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TmpRsvCartVotBaseInfoChg-->votPtcnPosbAuthGrdDel-->Delete", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002211045, err.Error())
		tx.Rollback()
		return false, bcnmafiacommon.E002211045, bcnmafiacommon.E002221040Msg
	}

	// 해당카르텔 전체회원등급등록ID 조회
	d3 := db.Select(`cart_mmb_grd_reg_id, cart_mmb_grd_no`).
		Table(`cart_mmb_grd`).
		Where(`cart_reg_id = ?`, res.CartRegId)
	err = d3.Scan(&cartMmbGrdInfo).Error
	if err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TmpRsvCartVotBaseInfoChg-->cartMmbGrdInfo-->Scan", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221002, err.Error())
		return false, bcnmafiacommon.E002221002, bcnmafiacommon.E002221040Msg
	}

	// 투표 참여 권한 재설정
	if len(pRequest.VotPtcnPosbAuthGrdReqList) > 0 {
		var cartVotAuthList []dbmlmafiacart.CartVotAuth
		cartVotAuthList = make([]dbmlmafiacart.CartVotAuth, len(pRequest.VotPtcnPosbAuthGrdReqList))
		for idx, v1 := range pRequest.VotPtcnPosbAuthGrdReqList {
			for _, v2 := range cartMmbGrdInfo {
				if v1.CartMmbGrdNo == v2.CartMmbGrdNo {
					cartVotAuthList[idx].CartVotRegId = cartVotInfo.CartVotRegId
					cartVotAuthList[idx].CartMmbGrdRegId = v2.CartMmbGrdRegId
					cartVotAuthList[idx].Regdt = srvrTime
					cartVotAuthList[idx].Regr = pMmbInfo.MmbRegId
					break
				}
			}
		}
		if err := tx.Create(&cartVotAuthList).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TmpRsvCartVotBaseInfoChg-->cartVotAuthList-->Create", err.Error())
			return false, bcnmafiacommon.E00221005, bcnmafiacommon.E002221040Msg
		}
	}

	// 투표이미지 정보가 있을때만 수정
	if len(pRequest.VotImgUrl) > 0 {

		var (
			cartVotThumnImgs []dbmlmafiacart.CartVotThumnImg
		)

		// 투표 이미지 초기화
		votImgDel := tx.Where("cart_vot_reg_id = (SELECT cv.cart_vot_reg_id FROM cart_vot cv WHERE cv.cart_vot_no = ?)", pRequest.CartVotNo)
		err = votImgDel.Delete(dbmlmafiacart.CartVotThumnImg{}).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TmpRsvCartVotBaseInfoChg-->votImgDel-->Delete", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221043, err.Error())
			tx.Rollback()
			return false, bcnmafiacommon.E002221043, bcnmafiacommon.E002221040Msg
		}

		UrlElement := GetSplitFileUrl(pRequest.VotImgUrl)

		img, _, err := utility.S3GetImgFile(pRequest.VotImgUrl, bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])
		if err != nil {
			fmt.Printf("이미지를 다운로드하는 중 오류가 발생했습니다: %v\n", err)
			tx.Rollback()
			return false, bcnmafiacommon.E002221006, bcnmafiacommon.E002221040Msg
		}

		type ResizeList struct {
			width    int
			height   int
			sizePath string
		}

		type SliceInfo struct {
			sliceImg image.Image
			imgSize  string
			imgSeq   int
		}

		// 투표 썸네일일 경우 335,375,(웬용)사이즈 필요함
		resizList := [4]ResizeList{
			{0, 0, bcnmafiacart.ImgSize1},       // 원본
			{335, 200, bcnmafiacart.ImgSize335}, // 모바일(목록)
			{375, 250, bcnmafiacart.ImgSize375}, // 모바일(상세)
			{600, 400, bcnmafiacart.ImgSize600}, // pc
		}

		// size를 돌면서 저장
		for _, s := range resizList {

			var (
				resizVotImg image.Image

				sliceImgs []image.Image

				sliceInfoList []SliceInfo
			)

			originVotImg := img

			// 삭제할 URL
			pDelUrl := path.Join(bcnmafiamem.FileUploadCartVotImg, pRequest.CartNo, pRequest.CartVotNo, s.sizePath)

			// // 수정 전 이미지 삭제
			// // 기존 s3에 저장되어있는 해상도에 따라 투표 이미지 전부 삭제
			// err = DeleteVotTempFile(s3, pDelUrl)
			// if err != nil {
			//	return false, bcnmafiacommon.E002221046, bcnmafiacommon.E002221040Msg
			// }

			// 규격이 있을때만 리사이징
			if s.width > 0 {
				resizVotImg = imaging.Resize(originVotImg, s.width, 0, imaging.Lanczos)

				// 리사이징 후 해당 이미지의 높이가 규격보다 높을때 슬라이스
				if resizVotImg.Bounds().Max.Y > s.height {
					sliceImgs = utility.SliceImg(resizVotImg, s.height)

					// 슬라이스된 배열 돌면서 슬라이스 정보 구성
					for i, slice := range sliceImgs {
						sliceInfo := SliceInfo{
							sliceImg: slice,
							imgSize:  s.sizePath,
							imgSeq:   i + 1,
						}
						sliceInfoList = append(sliceInfoList, sliceInfo)
					}
					// 리사이징은 했는데 해당 이미지의 높이가 규격보다 적을 경우 시퀀스 1로 그냥 저장
				} else {
					sliceInfo := SliceInfo{
						sliceImg: resizVotImg,
						imgSize:  s.sizePath,
						imgSeq:   1,
					}
					sliceInfoList = append(sliceInfoList, sliceInfo)
				}

				for _, sliceInfo := range sliceInfoList {

					pSaveUrl := path.Join(pDelUrl, UrlElement.FileName+"_"+strconv.Itoa(sliceInfo.imgSeq)+UrlElement.Ext)
					err = utility.S3SaveImg(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pSaveUrl, sliceInfo.sliceImg)
					if err != nil {
						tx.Rollback()
						utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TmpRsvCartVotBaseInfoChg->S3SaveImg->VotThumnImg")
						utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221007)
						return false, bcnmafiacommon.E002221007, bcnmafiacommon.E002221040Msg
					}

					// 대상 url 요소
					pTgtFullUrl := UrlElement.DomainUri + "/" + pSaveUrl
					tgtFullUrlElement := GetSplitFileUrl(pTgtFullUrl)

					// u, err := url.Parse(pRequest.VotImgUrl)
					// if err != nil {
					//	tx.Rollback()
					//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartReg->CartProfImgUrl->Parse")
					//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.ME001500018)
					//	return false, bcnmafiacommon.ME001500018, bcnmafiacommon.ME001500017Msg
					// }
					//
					// votThumnImgURL := strings.Replace(pRequest.VotImgUrl, u.EscapedPath(), "/"+pSaveUrl, -1)

					// 저장된 파일의 헤더 가져오기
					output, err := utility.S3GetObject(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pSaveUrl)
					if err != nil {
						tx.Rollback()
						return false, bcnmafiacommon.E002221008, bcnmafiacommon.E002221040Msg
					}

					votThumnImgSliceSave := dbmlmafiacart.CartVotThumnImg{
						CartVotRegId:  cartVotInfo.CartVotRegId,
						ImgResolCd:    sliceInfo.imgSize,
						RegSeq:        int64(sliceInfo.imgSeq),
						FilePhycPath:  "",
						FileLogicPath: tgtFullUrlElement.FullUrl,
						FileNm:        tgtFullUrlElement.FilenameExt,
						FileSz:        *output.ContentLength,
						Regdt:         srvrTime,
						Regr:          pMmbInfo.MmbRegId,
					}
					cartVotThumnImgs = append(cartVotThumnImgs, votThumnImgSliceSave)
				}
			} else {

				pSaveUrl := path.Join(pDelUrl, UrlElement.FilenameExt)

				err = utility.S3SaveImg(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pSaveUrl, originVotImg)
				if err != nil {
					tx.Rollback()
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TmpRsvCartVotBaseInfoChg->S3SaveImg->VotOrgImg")
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221008)
					return false, bcnmafiacommon.E002221008, bcnmafiacommon.E002221040Msg
				}

				// 대상 url 요소
				pTgtFullUrl := UrlElement.DomainUri + "/" + pSaveUrl
				tgtFullUrlElement := GetSplitFileUrl(pTgtFullUrl)

				// u, err := url.Parse(pRequest.VotImgUrl)
				// if err != nil {
				//	tx.Rollback()
				//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartReg->CartProfImgUrl->Parse")
				//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.ME001500018)
				//	return false, bcnmafiacommon.ME001500018, bcnmafiacommon.ME001500017Msg
				// }

				// votThumnImgURL := strings.Replace(pRequest.VotImgUrl, u.EscapedPath(), "/"+pSaveUrl, -1)

				// 저장된 파일의 헤더 가져오기
				output, err := utility.S3GetObject(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pSaveUrl)
				if err != nil {
					tx.Rollback()
					return false, bcnmafiacommon.E002221008, bcnmafiacommon.E002221040Msg
				}

				votThumnImgSave := dbmlmafiacart.CartVotThumnImg{
					CartVotRegId:  cartVotInfo.CartVotRegId,
					ImgResolCd:    s.sizePath,
					RegSeq:        1,
					FilePhycPath:  "",
					FileLogicPath: tgtFullUrlElement.FullUrl,
					FileNm:        tgtFullUrlElement.FilenameExt,
					FileSz:        *output.ContentLength,
					Regdt:         srvrTime,
					Regr:          pMmbInfo.MmbRegId,
				}
				cartVotThumnImgs = append(cartVotThumnImgs, votThumnImgSave)
			}
		}

		if err := tx.Create(&cartVotThumnImgs).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TmpRsvCartVotBaseInfoChg->cartVotThumnImgs->Create", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221044, err.Error())
			tx.Rollback()
			return false, bcnmafiacommon.E002221044, bcnmafiacommon.E002221040Msg
		}

		// 투표 이미지의 임시파일 삭제
		rslt, _, _ := utility.DeleteObject(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pRequest.VotImgUrl)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TmpRsvCartVotBaseInfoChg->VotTempImg->AwsS3DeleteFile", rslt)
	}

	tx = tx.Commit()
	if tx.Error != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700003, err.Error())
		return false, bcnmafiacommon.E002221010, bcnmafiacommon.E002221010Msg
	}
	return true, "", ""
}

// CartVotOptoReg : 카르텔투표선택지등록
// @Summary :
// @Description :
func CartVotOptoReg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiavtg.CartVotOptoRegReqInfo) (bool, string, string) {

	var (
		optoRegInfo bmlmafiavtg.OptoRegInfo

		cartVotOptoThumnImgs []dbmlmafiacart.CartVotOptoThumnImg
	)

	// 첨부파일은 하나만 들어올수있음

	srvrTime, _ := utility.GetSrvrTime(db)

	// 로그인한 회원의 권한체크
	res, err := cartAdminAuthInfo(db, pRequest.CartNo, pMmbInfo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotOptoReg-->cartAdminAuthInfo-->loginMmbAuth authMmbNo : ", pMmbInfo.MmbNo, err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221001, err.Error())
		return false, bcnmafiacommon.E002221001, bcnmafiacommon.E002221019Msg
	}

	votBrdAuthYn, err := votBrdAuthCheck(db, res.CartMmbDvCd, res.CartRegId, pRequest.CartVotBrdNo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotOptoReg-->votBrdAuthCheck", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221012, err.Error())
		return false, bcnmafiacommon.E002221012, bcnmafiacommon.E002221019Msg
	}

	if strings.Compare(votBrdAuthYn, "Y") != 0 {
		return false, bcnmafiacommon.E002221012, bcnmafiacommon.E002221013Msg
	}

	// 트랜잭션 Start
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 투표선택지등록ID, 최대등록순서 조회
	d1 := db.Select(`
			cv.cart_vot_reg_id AS cart_vot_reg_id,
			IFNULL(MAX(cvo.srt_seq), 0) AS max_reg_seq
		`).
		Table("(SELECT cart_vot_reg_id FROM cart_vot WHERE cart_vot_no = ?) AS cv", pRequest.CartVotNo).
		Joins("LEFT OUTER JOIN cart_vot_opto cvo ON cv.cart_vot_reg_id = cvo.cart_vot_reg_id")
	if err := d1.Find(&optoRegInfo).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotOptoReg-->optoRegInfo-->Find", err.Error())
		return false, bcnmafiacommon.E002221021, bcnmafiacommon.E002221019Msg
	}

	// 카르텔투표선택지등록ID 생성
	cartVotOptoRegId := utility.MakeBizID("CVO", 3) // 카르텔투표등록ID,

	// 카르텔 투표 선택지 기본 정보 생성
	cartVotOptoReg := dbmlmafiacart.CartVotOpto{
		CartVotOptoRegId: cartVotOptoRegId,
		CartVotRegId:     optoRegInfo.CartVotRegId,
		CartVotOptoNo:    utility.MakeBizNumber("CVO", 17),
		OptoTitle:        pRequest.OptoTitle,
		OptoCttUseYn:     pRequest.OptoInfoUseYn,
		VotCnt:           0,
		SrtSeq:           optoRegInfo.MaxRegSeq + 1,
		Regdt:            srvrTime,
		Regr:             pMmbInfo.MmbRegId,
	}

	// 선택지 이미지 url이 있을경우 등록
	if len(pRequest.OptoImgUrl) > 0 {
		UrlElement := GetSplitFileUrl(pRequest.OptoImgUrl)

		img, _, err := utility.S3GetImgFile(pRequest.OptoImgUrl, bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])
		if err != nil {
			tx.Rollback()
			fmt.Printf("이미지를 다운로드하는 중 오류가 발생했습니다: %v\n", err)
			return false, bcnmafiacommon.E002221006, bcnmafiacommon.E002221019Msg
		}

		type ResizeList struct {
			width    int
			height   int
			sizePath string
		}

		type SliceInfo struct {
			sliceImg image.Image
			imgSize  string
			imgSeq   int
		}

		// 투표 선택지 썸네일 경우 리사이즈 목록
		// 그래서
		resizList := [3]ResizeList{
			{0, 0, bcnmafiacart.ImgSize1},       // 원본
			{60, 60, bcnmafiacart.ImgSize60},    // 모바일
			{100, 100, bcnmafiacart.ImgSize100}, // 모바일
			// {, , }, //pc
		}

		// size를 돌면서 저장
		for _, s := range resizList {

			var (
				resizVotOptoImg image.Image

				sliceImgs []image.Image

				sliceInfoList []SliceInfo
			)

			originVotOptoImg := img

			// 규격이 있을때만 리사이징
			if s.width > 0 {
				resizVotOptoImg = imaging.Resize(originVotOptoImg, s.width, 0, imaging.Lanczos)

				// 리사이징 후 해당 이미지의 높이가 규격보다 높을때 슬라이스
				if resizVotOptoImg.Bounds().Max.Y > s.height {
					sliceImgs = utility.SliceImg(resizVotOptoImg, s.height)

					// 슬라이스된 배열 돌면서 슬라이스 정보 구성
					for i, slice := range sliceImgs {
						sliceInfo := SliceInfo{
							sliceImg: slice,
							imgSize:  s.sizePath,
							imgSeq:   i + 1,
						}
						sliceInfoList = append(sliceInfoList, sliceInfo)
					}
					// 리사이징은 했는데 해당 이미지의 높이가 규격보다 적을 경우 시퀀스 1로 그냥 저장
				} else {
					sliceInfo := SliceInfo{
						sliceImg: resizVotOptoImg,
						imgSize:  s.sizePath,
						imgSeq:   1,
					}
					sliceInfoList = append(sliceInfoList, sliceInfo)
				}

				for _, sliceInfo := range sliceInfoList {

					pTgtUrl := path.Join(bcnmafiamem.FileUploadCartVotImg, pRequest.CartNo, pRequest.CartVotNo, cartVotOptoReg.CartVotOptoNo, sliceInfo.imgSize, UrlElement.FileName+"_"+strconv.Itoa(sliceInfo.imgSeq)+UrlElement.Ext)
					err = utility.S3SaveImg(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pTgtUrl, sliceInfo.sliceImg)
					if err != nil {
						tx.Rollback()
						utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotOptoReg->S3SaveImg->VotOptoThumnImg")
						utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221007)
						return false, bcnmafiacommon.E002221007, bcnmafiacommon.E002221019Msg
					}

					// 대상 url 요소
					pTgtFullUrl := UrlElement.DomainUri + "/" + pTgtUrl
					tgtFullUrlElement := GetSplitFileUrl(pTgtFullUrl)

					// u, err := url.Parse(pRequest.OptoImgUrl)
					// if err != nil {
					//	tx.Rollback()
					//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartReg->CartProfImgUrl->Parse")
					//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.ME001500018)
					//	return false, bcnmafiacommon.ME001500018, bcnmafiacommon.ME001500017Msg
					// }
					//
					// votThumnImgURL := strings.Replace(pRequest.OptoImgUrl, u.EscapedPath(), "/"+pTgtUrl, -1)

					// 저장된 파일의 헤더 가져오기
					output, err := utility.S3GetObject(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pTgtUrl)
					if err != nil {
						tx.Rollback()
						return false, bcnmafiacommon.E002221008, bcnmafiacommon.E002221019Msg
					}

					votOptoThumnImgSliceSave := dbmlmafiacart.CartVotOptoThumnImg{
						CartVotOptoRegId: cartVotOptoRegId,
						ImgResolCd:       sliceInfo.imgSize,
						RegSeq:           int64(sliceInfo.imgSeq),
						FilePhycPath:     "",
						FileLogicPath:    tgtFullUrlElement.FullUrl,
						FileNm:           tgtFullUrlElement.FileName,
						FileSz:           *output.ContentLength,
						Regdt:            srvrTime,
						Regr:             pMmbInfo.MmbRegId,
					}
					cartVotOptoThumnImgs = append(cartVotOptoThumnImgs, votOptoThumnImgSliceSave)
				}

				// 원본의 경우
			} else {

				pTgtUrl := path.Join(bcnmafiamem.FileUploadCartVotImg, pRequest.CartNo, pRequest.CartVotNo, cartVotOptoReg.CartVotOptoNo, s.sizePath, UrlElement.FilenameExt)
				err = utility.S3SaveImg(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pTgtUrl, originVotOptoImg)
				if err != nil {
					tx.Rollback()
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotOptoReg->S3SaveImg->VotOptoOrgImg")
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221007)
					return false, bcnmafiacommon.E002221007, bcnmafiacommon.E002221019Msg
				}

				// 대상 url 요소
				pTgtFullUrl := UrlElement.DomainUri + "/" + pTgtUrl
				tgtFullUrlElement := GetSplitFileUrl(pTgtFullUrl)

				// u, err := url.Parse(pRequest.OptoImgUrl)
				// if err != nil {
				//	tx.Rollback()
				//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartReg->CartProfImgUrl->Parse")
				//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.ME001500018)
				//	return false, bcnmafiacommon.ME001500018, bcnmafiacommon.ME001500017Msg
				// }
				//
				// votOptoThmnImgURL := strings.Replace(pRequest.OptoImgUrl, u.EscapedPath(), "/"+pTgtUrl, -1)

				// 저장된 파일의 헤더 가져오기
				output, err := utility.S3GetObject(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pTgtUrl)
				if err != nil {
					tx.Rollback()
					return false, bcnmafiacommon.E002221008, bcnmafiacommon.E002221019Msg
				}

				votOptoThumnImgSave := dbmlmafiacart.CartVotOptoThumnImg{
					CartVotOptoRegId: cartVotOptoRegId,
					ImgResolCd:       bcnmafiacart.ImgSize1,
					RegSeq:           1,
					FilePhycPath:     "",
					FileLogicPath:    tgtFullUrlElement.FullUrl,
					FileNm:           tgtFullUrlElement.FilenameExt,
					FileSz:           *output.ContentLength,
					Regdt:            srvrTime,
					Regr:             pMmbInfo.MmbRegId,
				}
				cartVotOptoThumnImgs = append(cartVotOptoThumnImgs, votOptoThumnImgSave)
			}
		}

		if err := tx.Create(&cartVotOptoThumnImgs).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotOptoReg->cartVotOptoThumnImgs->Create", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221022, err.Error())
			tx.Rollback()
			return false, bcnmafiacommon.E002221022, bcnmafiacommon.E002221019Msg
		}
	}

	// 선택지내용 사용에 따른 추가 작업
	if pRequest.OptoInfoUseYn == "Y" {
		// 내용 추가
		cartVotOptoReg.OptoCtt = pRequest.OptoCtt

		// 선택지 첨부파일이 있을경우 등록
		if len(pRequest.OptoApndFileCd) > 0 && len(pRequest.ApndUrl) > 0 {

			// 카르텔 투표 선택지 파일 정보 생성
			cartVotOptoFileReg := dbmlmafiacart.CartVotOptoFile{
				CartVotOptoFileRegId: utility.MakeBizID("CVF", 3),
				CartVotOptoRegId:     cartVotOptoRegId,
				CartVotOptoFileNo:    utility.MakeBizNumber("CVF", 17),
				OptoApndFileCd:       pRequest.OptoApndFileCd,
				FilePhycPath:         "",
				Regdt:                srvrTime,
				Regr:                 pMmbInfo.MmbRegId,
			}

			switch pRequest.OptoApndFileCd {

			case bcnmafiacart.OptoApndFilePoto:

				var cartVotOptoFileImgs []dbmlmafiacart.CartVotOptoFileThumnImg

				UrlElement := GetSplitFileUrl(pRequest.ApndUrl)

				img, _, err := utility.S3GetImgFile(pRequest.ApndUrl, bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])
				if err != nil {
					tx.Rollback()
					fmt.Printf("이미지를 다운로드하는 중 오류가 발생했습니다: %v\n", err)
					return false, bcnmafiacommon.E002221006, bcnmafiacommon.E002221019Msg
				}

				type ResizeList struct {
					width    int
					height   int
					sizePath string
				}

				type SliceInfo struct {
					sliceImg image.Image
					imgSize  string
					imgSeq   int
				}

				// 투표 선택지일 첨부 파일인 경우 저장 원본 db와 썸네일 저장 db가 다름
				// 그래서
				resizList := [3]ResizeList{
					{0, 0, bcnmafiacart.ImgSize1},       // 원본
					{335, 200, bcnmafiacart.ImgSize335}, // 모바일
					{600, 0, bcnmafiacart.ImgSize600},   // pc
					// {, , }, //pc
				}

				// size를 돌면서 저장
				for _, s := range resizList {

					var (
						resizVotOptoFileImg image.Image

						sliceImgs []image.Image

						sliceInfoList []SliceInfo
					)

					originVotOptoFileImg := img

					// 규격이 있을때만 리사이징
					if s.width > 0 {
						resizVotOptoFileImg = imaging.Resize(originVotOptoFileImg, s.width, 0, imaging.Lanczos)

						// 리사이징 후 해당 이미지의 높이가 규격보다 높을때 슬라이스
						if resizVotOptoFileImg.Bounds().Max.Y > s.height {
							sliceImgs = utility.SliceImg(resizVotOptoFileImg, s.height)

							// 슬라이스된 배열 돌면서 슬라이스 정보 구성
							for i, slice := range sliceImgs {
								sliceInfo := SliceInfo{
									sliceImg: slice,
									imgSize:  s.sizePath,
									imgSeq:   i + 1,
								}
								sliceInfoList = append(sliceInfoList, sliceInfo)
							}
							// 리사이징은 했는데 해당 이미지의 높이가 규격보다 적을 경우 시퀀스 1로 그냥 저장
						} else {
							sliceInfo := SliceInfo{
								sliceImg: resizVotOptoFileImg,
								imgSize:  s.sizePath,
								imgSeq:   1,
							}
							sliceInfoList = append(sliceInfoList, sliceInfo)
						}

						for _, sliceInfo := range sliceInfoList {

							pTgtUrl := path.Join(bcnmafiamem.FileUploadCartVotImg, pRequest.CartNo, pRequest.CartVotNo, sliceInfo.imgSize, UrlElement.FileName+"_"+strconv.Itoa(sliceInfo.imgSeq)+UrlElement.Ext)
							err = utility.S3SaveImg(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pTgtUrl, sliceInfo.sliceImg)
							if err != nil {
								tx.Rollback()
								utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotOptoReg->S3SaveImg->VotOptoFileThumnImg")
								utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221007)
								return false, bcnmafiacommon.E002221007, bcnmafiacommon.E002221019Msg
							}

							// 대상 url 요소
							pTgtFullUrl := UrlElement.DomainUri + "/" + pTgtUrl
							tgtFullUrlElement := GetSplitFileUrl(pTgtFullUrl)

							// u, err := url.Parse(pRequest.OptoImgUrl)
							// if err != nil {
							//	tx.Rollback()
							//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartReg->CartProfImgUrl->Parse")
							//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.ME001500018)
							//	return false, bcnmafiacommon.ME001500018, bcnmafiacommon.ME001500017Msg
							// }
							//
							// votThumnImgURL := strings.Replace(pRequest.OptoImgUrl, u.EscapedPath(), "/"+pTgtUrl, -1)

							// 저장된 파일의 헤더 가져오기
							output, err := utility.S3GetObject(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pTgtUrl)
							if err != nil {
								tx.Rollback()
								return false, bcnmafiacommon.E002221008, bcnmafiacommon.E002221019Msg
							}

							votOptoFileImgSliceSave := dbmlmafiacart.CartVotOptoFileThumnImg{
								CartVotOptoFileRegId: cartVotOptoFileReg.CartVotOptoFileRegId,
								ImgResolCd:           sliceInfo.imgSize,
								RegSeq:               int64(sliceInfo.imgSeq),
								FilePhycPath:         "",
								FileLogicPath:        tgtFullUrlElement.FullUrl,
								FileNm:               tgtFullUrlElement.FileName,
								FileSz:               *output.ContentLength,
								Regdt:                srvrTime,
								Regr:                 pMmbInfo.MmbRegId,
							}
							cartVotOptoFileImgs = append(cartVotOptoFileImgs, votOptoFileImgSliceSave)
						}

						// 원본의 경우
					} else {

						pTgtUrl := path.Join(bcnmafiamem.FileUploadCartVotImg, pRequest.CartNo, pRequest.CartVotNo, s.sizePath, UrlElement.FilenameExt)
						err = utility.S3SaveImg(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pTgtUrl, originVotOptoFileImg)
						if err != nil {
							tx.Rollback()
							utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotOptoReg->S3SaveImg->VotOptoFileOrgImg")
							utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221007)
							return false, bcnmafiacommon.E002221007, bcnmafiacommon.E002221019Msg
						}

						// 대상 url 요소
						pTgtFullUrl := UrlElement.DomainUri + "/" + pTgtUrl
						tgtFullUrlElement := GetSplitFileUrl(pTgtFullUrl)

						// u, err := url.Parse(pRequest.OptoImgUrl)
						// if err != nil {
						//	tx.Rollback()
						//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartReg->CartProfImgUrl->Parse")
						//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.ME001500018)
						//	return false, bcnmafiacommon.ME001500018, bcnmafiacommon.ME001500017Msg
						// }
						//
						// votOptoFileImgURL := strings.Replace(pRequest.OptoImgUrl, u.EscapedPath(), "/"+pTgtUrl, -1)

						// 저장된 파일의 헤더 가져오기
						output, err := utility.S3GetObject(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pTgtUrl)
						if err != nil {
							tx.Rollback()
							return false, bcnmafiacommon.E002221008, bcnmafiacommon.E002221019Msg
						}

						// 원본이미지 정보 추가
						cartVotOptoFileReg.FileLogicPath = tgtFullUrlElement.FullUrl
						cartVotOptoFileReg.FileNm = tgtFullUrlElement.FilenameExt
						cartVotOptoFileReg.FileSz = *output.ContentLength

						// 선택지파일이미지썸네일 정보 생성
						votOptoFileImgSave := dbmlmafiacart.CartVotOptoFileThumnImg{
							CartVotOptoFileRegId: cartVotOptoFileReg.CartVotOptoFileRegId,
							ImgResolCd:           bcnmafiacart.ImgSize1,
							RegSeq:               1,
							FilePhycPath:         "",
							FileLogicPath:        tgtFullUrlElement.FullUrl,
							FileNm:               tgtFullUrlElement.FilenameExt,
							FileSz:               *output.ContentLength,
							Regdt:                srvrTime,
							Regr:                 pMmbInfo.MmbRegId,
						}
						cartVotOptoFileImgs = append(cartVotOptoFileImgs, votOptoFileImgSave)
					}
				}

				// 투표 선택지의 첨부파일 이미지 임시파일 삭제
				rslt, _, _ := utility.DeleteObject(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pRequest.ApndUrl)
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotOptoReg->VotOptoFileTempImg->AwsS3DeleteFile", rslt)

				if err := tx.Create(&cartVotOptoFileImgs).Error; err != nil {
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotOptoReg->cartVotOptoFileImgs->Create", err.Error())
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221023, err.Error())
					tx.Rollback()
					return false, bcnmafiacommon.E002221023, bcnmafiacommon.E002221019Msg
				}
			// 아직 비디오 파일이 온다고 정해지지 않음
			case bcnmafiacart.OptoApndFileVideo:

			case bcnmafiacart.OptoApndFileUrl:
				cartVotOptoFileReg.FileLogicPath = pRequest.ApndUrl

			}

			if err := tx.Create(&cartVotOptoFileReg).Error; err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotOptoReg-->cartVotOptoFileReg->Create", err.Error())
				tx.Rollback()
				return false, bcnmafiacommon.E002221024, bcnmafiacommon.E002221019Msg
			}
		}
		// 선택지 소셜 추가
		if len(pRequest.OptoSocReqList) > 0 {

			var (
				sysImgInfos []bmlmafiavtg.SysImgInfo // 시스템이미지썸네일

				cartVotOptoSocInfos []dbmlmafiacart.CartVotOptoSocInfo
			)
			// 시스템이미지 정보 조회
			d5 := db.Select(`
					sii.sys_img_reg_id,
					sii.sys_img_no,
					sit.file_logic_path
				`).
				Table("sys_img_info sii").
				Joins("INNER JOIN sys_img_thumn sit ON sii.sys_img_reg_id = sit.sys_img_reg_id")
			if err := d5.Scan(&sysImgInfos).Error; err != nil {
				tx.Rollback()
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotOptoReg-->sysImgInfos->Scan", err.Error())
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002211025, err.Error())
				return false, bcnmafiacommon.E002211025, bcnmafiacommon.E002221019Msg
			}

			// 시스템이미지정보와 소셜요청정보 비교하며 등록
			for i, OptoSocReq := range pRequest.OptoSocReqList {
				for _, SysImgInfo := range sysImgInfos {
					if OptoSocReq.SysImgNo == SysImgInfo.SysImgNo {

						creOptoSocInfoReg := dbmlmafiacart.CartVotOptoSocInfo{
							CartVotOptoRegId: cartVotOptoRegId,
							RegSeq:           int64(i + 1),
							SysImgRegId:      SysImgInfo.SysImgRegId,
							LnkUrl:           OptoSocReq.LnkUrl,
							Regdt:            srvrTime,
							Regr:             pMmbInfo.MmbRegId,
						}
						cartVotOptoSocInfos = append(cartVotOptoSocInfos, creOptoSocInfoReg)
						break
					}
				}
			}
			if err := tx.Create(&cartVotOptoSocInfos).Error; err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotOptoReg-->cartVotOptoSocInfos-->Create", err.Error())
				tx.Rollback()
				return false, bcnmafiacommon.E002221026, bcnmafiacommon.E002221019Msg
			}
		}
	}

	if err := tx.Create(&cartVotOptoReg).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotOptoReg-->cartVotOptoReg-->Create", err.Error())
		tx.Rollback()
		return false, bcnmafiacommon.E002221019, bcnmafiacommon.E002221019Msg
	}

	// 투표 선택지 이미지의 임시파일 삭제
	rslt, _, _ := utility.DeleteObject(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pRequest.OptoImgUrl)
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotOptoReg-->VotOptoTempImg-->AwsS3DeleteFile", rslt)

	tx = tx.Commit()
	if tx.Error != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221010, err.Error())
		return false, bcnmafiacommon.E002221010, bcnmafiacommon.E002221019Msg
	}

	return true, "", ""
}

// CartVotOptoListInq : 카르텔투표선택지목록조회
// @Summary :
// @Description :
func CartVotOptoListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, pRequest *bmlmafiavtg.CartVotOptoListReqInfo) (bool, string, string, bmlmafiavtg.CartVotOptoListReply) {
	var (
		resp bmlmafiavtg.CartVotOptoListReply
	)

	// 로그인한 회원의 권한체크
	res, err := cartAdminAuthInfo(db, pRequest.CartNo, pMmbInfo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotOptoListInq-->cartAdminAuthInfo-->loginMmbAuth authMmbNo : ", pMmbInfo.MmbNo, err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205002, err.Error())
		return false, bcnmafiacommon.E002221001, bcnmafiacommon.E002221027Msg, resp
	}

	votBrdAuthYn, err := votBrdAuthCheck(db, res.CartMmbDvCd, res.CartRegId, pRequest.CartVotBrdNo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotOptoListInq-->votBrdAuthCheck", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221012, err.Error())
		return false, bcnmafiacommon.E002221012, bcnmafiacommon.E002221027Msg, resp
	}

	if strings.Compare(votBrdAuthYn, "Y") != 0 {
		return false, bcnmafiacommon.E002221012, bcnmafiacommon.E002221013Msg, resp
	}

	// 카르텔 투표 선택지 목록 조회
	d1 := db.Select(`
			cvo.cart_vot_opto_no,
			cvo.opto_title,
			cvo.srt_seq
		`).
		Table("(SELECT cart_vot_brd_reg_id FROM cart_vot_brd WHERE cart_reg_id = (SELECT c.cart_reg_id FROM cart c WHERE c.cart_no = ?)) cvb", pRequest.CartNo).
		Joins("INNER JOIN cart_vot cv ON cv.cart_vot_brd_reg_id = cvb.cart_vot_brd_reg_id").
		Joins("INNER JOIN cart_vot_opto cvo ON cv.cart_vot_reg_id = cvo.cart_vot_reg_id").
		Where("cv.cart_vot_no = ?", pRequest.CartVotNo).Order("cvo.srt_seq ASC")
	err = d1.Find(&resp.CartVotOptoMgntList).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotOptoListInq-->CartVotOptoMgntList-->Find", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221028, err.Error())
		return false, bcnmafiacommon.E002221028, bcnmafiacommon.E002221027Msg, resp
	}

	var cartVotOptoMgntList []bmlmafiavtg.CartVotOptoMgntList

	// 선택지마다 이미지 조회
	for _, cartVotOpto := range resp.CartVotOptoMgntList {

		// 투표 선택지 원본 이미지 조회
		d2 := db.Select(`
			cvoti.file_logic_path AS opto_org_img_url
				`).
			Table("cart_vot_opto_thumn_img cvoti").
			Where("cvoti.cart_vot_opto_reg_id = (SELECT cart_vot_opto_reg_id FROM cart_vot_opto WHERE cart_vot_opto_no = ?) AND cvoti.img_resol_cd = ?", cartVotOpto.CartVotOptoNo, bcnmafiacart.ImgSize1)
		err = d2.Find(&cartVotOpto.OptoOrgImg).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotOptoListInq-->OptoOrgImg-->Find", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221029, err.Error())
			return false, bcnmafiacommon.E002221029, bcnmafiacommon.E002221027Msg, resp
		}
		cartVotOpto.OptoOrgImg.ImgResolCd = bcnmafiacart.ImgSize1

		// 앱용 이미지
		if pWebAppTokenInfo.TokenCntnDvCd == bcnmafiamem.CntnDvApp || pWebAppTokenInfo.TokenCntnDvCd == bcnmafiamem.CntnDvMblWeb {
			d3 := db.Select(`
			cvoti.reg_seq AS opto_img_idx,
			cvoti.file_logic_path AS opto_thumn_img_url
				`).
				Table("cart_vot_opto_thumn_img cvoti").
				Where("cvoti.cart_vot_opto_reg_id = (SELECT cart_vot_opto_reg_id FROM cart_vot_opto WHERE cart_vot_opto_no = ?) AND cvoti.img_resol_cd = ?", cartVotOpto.CartVotOptoNo, bcnmafiacart.ImgSize60)
			err = d3.Scan(&cartVotOpto.OptoThumnImg.OptoThumnImgPatList).Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotOptoListInq-->CntnDvApp(MblWeb)-->OptoThumnImgPatList->Scan", err.Error())
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221030, err.Error())
				return false, bcnmafiacommon.E002221030, bcnmafiacommon.E002221027Msg, resp
			}
			cartVotOpto.OptoThumnImg.ImgResolCd = bcnmafiacart.ImgSize60
			cartVotOpto.OptoThumnImg.ImgPatCnt = d2.RowsAffected

			// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
			if cartVotOpto.OptoThumnImg.OptoThumnImgPatList == nil {
				cartVotOpto.OptoThumnImg.OptoThumnImgPatList = make([]bmlmafiavtg.OptoThumnImgPatList, 0)
			}
		}

		// 웹용 이미지 --- 아직 이미지 사이즈 정해지지 않음
		if pWebAppTokenInfo.TokenCntnDvCd == bcnmafiamem.CntnDvWeb {
			d4 := db.Select(`
			cvoti.reg_seq AS opto_img_idx,
			cvoti.file_logic_path AS opto_thumn_img_url
				`).
				Table("cart_vot_opto_thumn_img cvoti").
				Where("cvoti.cart_vot_opto_reg_id = (SELECT cart_vot_opto_reg_id FROM cart_vot_opto WHERE cart_vot_opto_no = ?) AND cvoti.img_resol_cd = ?", cartVotOpto.CartVotOptoNo, bcnmafiacart.ImgSize100)
			err = d4.Scan(&cartVotOpto.OptoThumnImg.OptoThumnImgPatList).Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotOptoListInq-->CntnDvWeb-->OptoThumnImgPatList-->Scan", err.Error())
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221031, err.Error())
				return false, bcnmafiacommon.E002221031, bcnmafiacommon.E002221027Msg, resp
			}
			cartVotOpto.OptoThumnImg.ImgResolCd = bcnmafiacart.ImgSize100
			cartVotOpto.OptoThumnImg.ImgPatCnt = d4.RowsAffected

			// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
			if cartVotOpto.OptoThumnImg.OptoThumnImgPatList == nil {
				cartVotOpto.OptoThumnImg.OptoThumnImgPatList = make([]bmlmafiavtg.OptoThumnImgPatList, 0)
			}
		}

		cartVotOptoMgntList = append(cartVotOptoMgntList, cartVotOpto)
	}

	resp.CartVotOptoMgntList = cartVotOptoMgntList

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.CartVotOptoMgntList == nil {
		resp.CartVotOptoMgntList = make([]bmlmafiavtg.CartVotOptoMgntList, 0)
	}

	return true, "", "", resp
}

// CartVotOptoInfoInq : 카르텔투표선택지정보조회
// @Summary :
// @Description :
func CartVotOptoInfoInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, pRequest *bmlmafiavtg.CartVotOptoInfoReq) (bool, string, string, bmlmafiavtg.CartVotOptoInfoReply) {
	var (
		resp bmlmafiavtg.CartVotOptoInfoReply

		cartVotOptoInfo bmlmafiavtg.CartVotOptoInfo
	)

	// 카르텔 투표 선택지 정보 조회
	d1 := db.Select(`
			cvo.cart_vot_opto_no AS cart_vot_opto_no,
			cvo.opto_title AS opto_title,
			cvo.opto_ctt_use_yn AS opto_ctt_use_yn,
			cvo.opto_ctt AS opto_ctt,
			cvof.opto_apnd_file_cd AS opto_apnd_file_cd,
			cvof.file_logic_path AS opto_file_url
		`).
		Table("(SELECT cart_vot_reg_id FROM cart_vot WHERE cart_vot_no = ?) cv", pRequest.CartVotNo).
		Joins("INNER JOIN cart_vot_opto cvo ON cvo.cart_vot_reg_id = cv.cart_vot_reg_id").
		Joins("LEFT OUTER JOIN cart_vot_opto_file cvof ON cvof.cart_vot_opto_reg_id = cvo.cart_vot_opto_reg_id").
		Where("cvo.cart_vot_opto_no = ?", pRequest.CartVotOptoNo)
	err := d1.Find(&cartVotOptoInfo).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotOptoInfoInq-->cartVotOptoInfo-->Find", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221033, err.Error())
		return false, bcnmafiacommon.E002221033, bcnmafiacommon.E002221032Msg, resp
	}

	// 앱용 썸네일
	if pWebAppTokenInfo.TokenCntnDvCd == bcnmafiamem.CntnDvApp || pWebAppTokenInfo.TokenCntnDvCd == bcnmafiamem.CntnDvMblWeb {
		// 투표 선택지 썸네일 이미지 조회(수정화면이기에 원본 필요없음)
		d2 := db.Select(`
			cvoti.reg_seq AS opto_img_idx,
			cvoti.file_logic_path AS opto_thumn_img_url
				`).
			Table("cart_vot_opto_thumn_img cvoti").
			Where("cvoti.cart_vot_opto_reg_id = (SELECT cart_vot_opto_reg_id FROM cart_vot_opto WHERE cart_vot_opto_no = ?) AND cvoti.img_resol_cd = ?", pRequest.CartVotOptoNo, bcnmafiacart.ImgSize60)
		err = d2.Scan(&resp.OptoThumnImg.OptoThumnImgPatList).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotOptoInfoInq-->CntnDvApp(MblWeb)-->OptoThumnImgPatList-->Scan", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002211035, err.Error())
			return false, bcnmafiacommon.E002211035, bcnmafiacommon.E002221032Msg, resp
		}
		resp.OptoThumnImg.ImgResolCd = bcnmafiacart.ImgSize60
		resp.OptoThumnImg.ImgPatCnt = d2.RowsAffected
	}

	// 웹용 썸네일
	if pWebAppTokenInfo.TokenCntnDvCd == bcnmafiamem.CntnDvWeb {
		// 투표 선택지 썸네일 이미지 조회(수정화면이기에 원본 필요없음)
		d3 := db.Select(`
			cvoti.reg_seq AS opto_img_idx,
			cvoti.file_logic_path AS opto_thumn_img_url
				`).
			Table("cart_vot_opto_thumn_img cvoti").
			Where("cvoti.cart_vot_opto_reg_id = (SELECT cart_vot_opto_reg_id FROM cart_vot_opto WHERE cart_vot_opto_no = ?) AND cvoti.img_resol_cd = ?", pRequest.CartVotOptoNo, bcnmafiacart.ImgSize100)
		err = d3.Scan(&resp.OptoThumnImg.OptoThumnImgPatList).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotOptoInfoInq-->CntnDvWeb-->OptoThumnImgPatList-->Scan", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221034, err.Error())
			return false, bcnmafiacommon.E002221034, bcnmafiacommon.E002221032Msg, resp
		}
		resp.OptoThumnImg.ImgResolCd = bcnmafiacart.ImgSize100
		resp.OptoThumnImg.ImgPatCnt = d3.RowsAffected
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.OptoThumnImg.OptoThumnImgPatList == nil {
		resp.OptoThumnImg.OptoThumnImgPatList = make([]bmlmafiavtg.OptoThumnImgPatList, 0)
	}

	resp.CartVotOptoNo = cartVotOptoInfo.CartVotOptoNo
	resp.OptoTitle = cartVotOptoInfo.OptoTitle
	resp.OptoCttUseYn = cartVotOptoInfo.OptoCttUseYn
	resp.OptoCtt = cartVotOptoInfo.OptoCtt
	resp.OptoApndFileCd = cartVotOptoInfo.OptoApndFileCd
	resp.OptoFileUrl = cartVotOptoInfo.OptoFileUrl

	// 투표 선택지 파일이 이미지 일 경우 썸네일 추가 조회
	if cartVotOptoInfo.OptoApndFileCd == bcnmafiacart.OptoApndFilePoto {

		resp.OptoFileUrl = ""

		// 앱용 이미지
		if pWebAppTokenInfo.TokenCntnDvCd == bcnmafiamem.CntnDvApp || pWebAppTokenInfo.TokenCntnDvCd == bcnmafiamem.CntnDvMblWeb {
			d4 := db.Select(`
					cvofti.reg_seq AS opto_file_thumn_img_idx,
					cvofti.file_logic_path AS opto_file_thumn_img_url
					`).
				Table("(SELECT cart_vot_opto_reg_id FROM cart_vot_opto WHERE cart_vot_opto_no = ?) cvo", pRequest.CartVotOptoNo).
				Joins("INNER JOIN cart_vot_opto_file cvof ON cvo.cart_vot_opto_reg_id = cvof.cart_vot_opto_reg_id").
				Joins("INNER JOIN cart_vot_opto_file_thumn_img cvofti ON cvofti.cart_vot_opto_file_reg_id = cvof.cart_vot_opto_file_reg_id").
				Where("cvofti.img_resol_cd = ?", bcnmafiacart.ImgSize335)
			err = d4.Scan(&resp.OptoFileThumnImg.OptoFileThumnImgPatList).Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotOptoInfoInq-->CntnDvApp(MblWeb)-->OptoFileThumnImgPatList-->Scan", err.Error())
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221036, err.Error())
				return false, bcnmafiacommon.E002221036, bcnmafiacommon.E002221032Msg, resp
			}
			resp.OptoFileThumnImg.ImgResolCd = bcnmafiacart.ImgSize335
			resp.OptoFileThumnImg.ImgPatCnt = d4.RowsAffected
		}

		// 웹용 이미지 --- 아직 이미지 사이즈 정해지지 않음
		if pWebAppTokenInfo.TokenCntnDvCd == bcnmafiamem.CntnDvWeb {
			d5 := db.Select(`
					cvofti.reg_seq AS opto_file_thumn_img_idx,
					cvofti.file_logic_path AS opto_file_thumn_img_url
					`).
				Table("(SELECT cart_vot_opto_reg_id FROM cart_vot_opto WHERE cart_vot_opto_no = ?) cvo", pRequest.CartVotOptoNo).
				Joins("INNER JOIN cart_vot_opto_file cvof ON cvo.cart_vot_opto_reg_id = cvof.cart_vot_opto_reg_id").
				Joins("INNER JOIN cart_vot_opto_file_thumn_img cvofti ON cvofti.cart_vot_opto_file_reg_id = cvof.cart_vot_opto_file_reg_id").
				Where("cvofti.img_resol_cd = ?", bcnmafiacart.ImgSize600)
			err = d5.Scan(&resp.OptoFileThumnImg.OptoFileThumnImgPatList).Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotOptoInfoInq-->CntnDvWeb-->OptoFileThumnImgPatList-->Scan", err.Error())
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221037, err.Error())
				return false, bcnmafiacommon.E002221037, bcnmafiacommon.E002221032Msg, resp
			}
			resp.OptoFileThumnImg.ImgResolCd = bcnmafiacart.ImgSize600
			resp.OptoFileThumnImg.ImgPatCnt = d5.RowsAffected
		}
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.OptoFileThumnImg.OptoFileThumnImgPatList == nil {
		resp.OptoFileThumnImg.OptoFileThumnImgPatList = make([]bmlmafiavtg.OptoFileThumnImgPatList, 0)
	}

	// 선택지 소셜 목록 조회
	d6 := db.Select(`
			cvosi.reg_seq AS srt_seq,
			sit.file_logic_path AS sys_img_url,
			sii.sys_img_no AS sys_img_no,
			sii.sys_img_nm AS sys_img_nm,
			cvosi.lnk_url AS lnk_url
				`).
		Table("(SELECT cart_vot_opto_reg_id FROM cart_vot_opto WHERE cart_vot_opto_no = ?) cvo", pRequest.CartVotOptoNo).
		Joins("INNER JOIN cart_vot_opto_soc_info cvosi ON cvosi.cart_vot_opto_reg_id = cvo.cart_vot_opto_reg_id").
		Joins("INNER JOIN sys_img_info sii on sii.sys_img_reg_id = cvosi.sys_img_reg_id AND sii.use_yn = 'Y'").
		Joins("INNER JOIN sys_img_thumn sit on sii.sys_img_reg_id = sit.sys_img_reg_id").
		Where("sit.img_resol_cd = ?", bcnmafiacart.ImgSize60)
	// 소셜시스템이미지 해상도코드 정해지지않음
	err = d6.Scan(&resp.OptoSocInfoList).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotOptoInfoInq-->OptoSocInfoList-->Scan", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221038, err.Error())
		return false, bcnmafiacommon.E002221038, bcnmafiacommon.E002221032Msg, resp
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.OptoSocInfoList == nil {
		resp.OptoSocInfoList = make([]bmlmafiavtg.OptoSocInfoList, 0)
	}

	// // 해당 선택지의 상세사용여부가 N일때
	// if strings.Compare(cartVotOptoInfo.OptoCttUseYn, "N") == 0 {
	//	resp.CartVotOptoNo = cartVotOptoInfo.CartVotOptoNo
	//	resp.OptoTitle = cartVotOptoInfo.OptoTitle
	//	resp.OptoCtt = "N"
	// }

	return true, "", "", resp
}

// PrgrCartVotOptoChg : 진행카르텔투표선택지수정
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func PrgrCartVotOptoChg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiavtg.PrgrCartVotOptoChgReqInfo) (bool, string, string) {

	var (
		// s3 *file.S3InfoForUpdateSingleDir

		cartVotOptoRegId string // 카르텔투표선택지등록ID

		cartVotOptoThumnImgs []dbmlmafiacart.CartVotOptoThumnImg
	)

	// // 로그인한 회원의 권한체크
	// res, err := cartAdminAuthInfo(db, pRequest.CartNo, pMmbInfo)
	// if err != nil {
	//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartMmbGrdSave-->cartAdminAuthInfo-->loginMmbAuth authMmbNo : ", pMmbInfo.MmbNo, err.Error())
	//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205002, err.Error())
	//	return false, bcnmafiacommon.E001205025, bcnmafiacommon.E001205025Msg
	// }
	//
	// votBrdAuthYn, err := votBrdAuthCheck(db, res.CartMmbDvCd, pRequest.CartNo, pRequest.CartVotBrdNo)
	//
	// if strings.Compare(votBrdAuthYn, "Y") != 0 {
	//	//utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpPlanSscrpMmbListInq-->TotSscrpMmbCnt-->Count", err.Error())
	//	//utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001700001, err.Error())
	//	return false, bcnmafiacommon.E001700001, bcnmafiacommon.E001700002Msg
	// }

	srvrTime, _ := utility.GetSrvrTime(db)

	// 카르텔 투표 선택지 등록 ID조회
	d1 := db.Select("cart_vot_opto_reg_id").Table("cart_vot_opto").Where("cart_vot_opto_no = ?", pRequest.CartVotOptoNo)
	if err := d1.Take(&cartVotOptoRegId).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PrgrCartVotOptoChg-->cartVotOptoRegId->Find", err.Error())
		return false, bcnmafiacommon.E002221047, bcnmafiacommon.E002221039Msg
	}

	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 투표 선택지 이미지 정보가 있을때만 수정
	if len(pRequest.OptoImgUrl) > 0 {

		// 투표 선택지 이미지 초기화
		votOptoImgDel := tx.Where("cart_vot_opto_reg_id = (SELECT cvo.cart_vot_opto_reg_id FROM cart_vot_opto cvo WHERE cvo.cart_vot_opto_no = ?)", pRequest.CartVotOptoNo)
		err := votOptoImgDel.Delete(dbmlmafiacart.CartVotOptoThumnImg{}).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PrgrCartVotOptoChg-->votOptoImgDel-->Delete", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221048, err.Error())
			tx.Rollback()
			return false, bcnmafiacommon.E002221048, bcnmafiacommon.E002221039Msg
		}

		UrlElement := GetSplitFileUrl(pRequest.OptoImgUrl)

		img, _, err := utility.S3GetImgFile(pRequest.OptoImgUrl, bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])
		if err != nil {
			tx.Rollback()
			fmt.Printf("이미지를 다운로드하는 중 오류가 발생했습니다: %v\n", err)
			return false, bcnmafiacommon.E002221006, bcnmafiacommon.E002221039Msg
		}

		type ResizeList struct {
			width    int
			height   int
			sizePath string
		}

		type SliceInfo struct {
			sliceImg image.Image
			imgSize  string
			imgSeq   int
		}

		// 투표 선택지일 경우 ???? 저장 원본 db와 썸네일 저장 db가 다름
		// 그래서
		resizList := [3]ResizeList{
			{0, 0, bcnmafiacart.ImgSize1},       // 원본
			{60, 60, bcnmafiacart.ImgSize60},    // 모바일
			{100, 100, bcnmafiacart.ImgSize100}, // pc
		}

		// size를 돌면서 저장
		for _, s := range resizList {

			var (
				resizVotOptoImg image.Image

				sliceImgs []image.Image

				sliceInfoList []SliceInfo
			)

			originVotOptoImg := img

			// 삭제할 URL
			pDelUrl := path.Join(bcnmafiamem.FileUploadCartVotImg, pRequest.CartNo, pRequest.CartVotNo, pRequest.CartVotOptoNo, s.sizePath)

			// // 수정 전 이미지 삭제
			// // 기존 s3에 저장되어있는 해상도에 따라 투표 선택지 이미지 전부 삭제
			// 현재안됌
			// err = DeleteVotTempFile(s3, pDelUrl)
			// if err != nil {
			//	return false, bcnmafiacommon.E002221049, bcnmafiacommon.E002221039Msg
			// }

			// 규격이 있을때만 리사이징
			if s.width > 0 {
				resizVotOptoImg = imaging.Resize(originVotOptoImg, s.width, 0, imaging.Lanczos)

				// 리사이징 후 해당 이미지의 높이가 규격보다 높을때 슬라이스
				if resizVotOptoImg.Bounds().Max.Y > s.height {
					sliceImgs = utility.SliceImg(resizVotOptoImg, s.height)

					// 슬라이스된 배열 돌면서 슬라이스 정보 구성
					for i, slice := range sliceImgs {
						sliceInfo := SliceInfo{
							sliceImg: slice,
							imgSize:  s.sizePath,
							imgSeq:   i + 1,
						}
						sliceInfoList = append(sliceInfoList, sliceInfo)
					}
					// 리사이징은 했는데 해당 이미지의 높이가 규격보다 적을 경우 시퀀스 1로 그냥 저장
				} else {
					sliceInfo := SliceInfo{
						sliceImg: resizVotOptoImg,
						imgSize:  s.sizePath,
						imgSeq:   1,
					}
					sliceInfoList = append(sliceInfoList, sliceInfo)
				}

				for _, sliceInfo := range sliceInfoList {

					pTgtUrl := path.Join(pDelUrl, UrlElement.FileName+"_"+strconv.Itoa(sliceInfo.imgSeq)+UrlElement.Ext)
					err = utility.S3SaveImg(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pTgtUrl, sliceInfo.sliceImg)
					if err != nil {
						tx.Rollback()
						utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PrgrCartVotOptoChg->S3SaveImg->VotOptoThumnImg")
						utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221007)
						return false, bcnmafiacommon.E002221007, bcnmafiacommon.E002221039Msg
					}

					// 대상 url 요소
					pTgtFullUrl := UrlElement.DomainUri + "/" + pTgtUrl
					tgtFullUrlElement := GetSplitFileUrl(pTgtFullUrl)

					// u, err := url.Parse(pRequest.OptoImgUrl)
					// if err != nil {
					//	tx.Rollback()
					//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartReg->CartProfImgUrl->Parse")
					//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.ME001500018)
					//	return false, bcnmafiacommon.ME001500018, bcnmafiacommon.ME001500017Msg
					// }
					//
					// votThumnImgURL := strings.Replace(pRequest.OptoImgUrl, u.EscapedPath(), "/"+pTgtUrl, -1)

					// 저장된 파일의 헤더 가져오기
					output, err := utility.S3GetObject(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pTgtUrl)
					if err != nil {
						tx.Rollback()
						return false, bcnmafiacommon.E002221008, bcnmafiacommon.E002221039Msg
					}

					votOptoThumnImgSliceSave := dbmlmafiacart.CartVotOptoThumnImg{
						CartVotOptoRegId: cartVotOptoRegId,
						ImgResolCd:       sliceInfo.imgSize,
						RegSeq:           int64(sliceInfo.imgSeq),
						FilePhycPath:     "",
						FileLogicPath:    tgtFullUrlElement.FullUrl,
						FileNm:           tgtFullUrlElement.FilenameExt,
						FileSz:           *output.ContentLength,
						Regdt:            srvrTime,
						Regr:             pMmbInfo.MmbRegId,
					}
					cartVotOptoThumnImgs = append(cartVotOptoThumnImgs, votOptoThumnImgSliceSave)
				}

				// 원본의 경우
			} else {

				pSaveUrl := path.Join(pDelUrl, UrlElement.FilenameExt)

				err = utility.S3SaveImg(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pSaveUrl, originVotOptoImg)
				if err != nil {
					tx.Rollback()
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PrgrCartVotOptoChg->S3SaveImg->VotOptoOrgImg")
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221007)
					return false, bcnmafiacommon.E002221007, bcnmafiacommon.E002221039Msg
				}

				// 대상 url 요소
				pTgtFullUrl := UrlElement.DomainUri + "/" + pSaveUrl
				tgtFullUrlElement := GetSplitFileUrl(pTgtFullUrl)

				// u, err := url.Parse(pRequest.OptoImgUrl)
				// if err != nil {
				//	tx.Rollback()
				//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartReg->CartProfImgUrl->Parse")
				//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.ME001500018)
				//	return false, bcnmafiacommon.ME001500018, bcnmafiacommon.ME001500017Msg
				// }
				//
				// votOptoThmnImgURL := strings.Replace(pRequest.OptoImgUrl, u.EscapedPath(), "/"+pSaveUrl, -1)

				// 저장된 파일의 헤더 가져오기
				output, err := utility.S3GetObject(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pSaveUrl)
				if err != nil {
					tx.Rollback()
					return false, bcnmafiacommon.E002221008, bcnmafiacommon.E002221039Msg
				}

				votOptoThumnImgSave := dbmlmafiacart.CartVotOptoThumnImg{
					CartVotOptoRegId: cartVotOptoRegId,
					ImgResolCd:       bcnmafiacart.ImgSize1,
					RegSeq:           1,
					FilePhycPath:     "",
					FileLogicPath:    tgtFullUrlElement.FullUrl,
					FileNm:           tgtFullUrlElement.FilenameExt,
					FileSz:           *output.ContentLength,
					Regdt:            srvrTime,
					Regr:             pMmbInfo.MmbRegId,
				}
				cartVotOptoThumnImgs = append(cartVotOptoThumnImgs, votOptoThumnImgSave)
			}
		}

		if err := tx.Create(&cartVotOptoThumnImgs).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PrgrCartVotOptoChg->cartVotOptoThumnImgs->Create", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221050, err.Error())
			tx.Rollback()
			return false, bcnmafiacommon.E002221050, bcnmafiacommon.E002221039Msg
		}

		// 투표 선택지 이미지의 임시파일 삭제
		rslt, _, _ := utility.DeleteObject(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pRequest.OptoImgUrl)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PrgrCartVotOptoChg->VotOptoTempImg->AwsS3DeleteFile", rslt)
	}

	// 선택지내용 사용에 따른 추가 작업 N 인 경우 사용여부만 업데이트
	if pRequest.OptoInfoUseYn == "N" {
		// 진행중인 카르텔 투표 선택지 정보 수정
		d2 := tx.Table("cart_vot_opto").Where("cart_vot_opto_no = ?", pRequest.CartVotOptoNo)
		err := d2.Updates(map[string]interface{}{
			"opto_ctt_use_yn": pRequest.OptoInfoUseYn,
			"moddt":           srvrTime,
			"modifr":          pMmbInfo.MmbRegId,
		}).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PrgrCartVotOptoChg-->VotOptoBaseInfo-->Update", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221103, err.Error())
			tx.Rollback()
			return false, bcnmafiacommon.E002221103, bcnmafiacommon.E002221039Msg
		}
	}

	// 선택지내용 사용에 따른 추가 작업 Y 인 경우 상세내용 전체 업데이트
	if pRequest.OptoInfoUseYn == "Y" {

		// 진행중인 카르텔 투표 선택지 정보 수정
		d2 := tx.Table("cart_vot_opto").Where("cart_vot_opto_no = ?", pRequest.CartVotOptoNo)
		err := d2.Updates(map[string]interface{}{
			"opto_ctt_use_yn": pRequest.OptoInfoUseYn,
			"opto_ctt":        pRequest.OptoCtt,
			"moddt":           srvrTime,
			"modifr":          pMmbInfo.MmbRegId,
		}).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PrgrCartVotOptoChg-->VotOptoBaseInfo-->Update", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221051, err.Error())
			tx.Rollback()
			return false, bcnmafiacommon.E002221051, bcnmafiacommon.E002221039Msg
		}

		// 선택지 첨부파일이 있을경우 수정
		if len(pRequest.OptoApndFileCd) > 0 && len(pRequest.ApndUrl) > 0 {

			// 투표 선택지 파일 초기화
			votOptoFileDel := tx.Where("cart_vot_opto_reg_id = (SELECT cvo.cart_vot_opto_reg_id FROM cart_vot_opto cvo WHERE cvo.cart_vot_opto_no = ?)", pRequest.CartVotOptoNo)
			err := votOptoFileDel.Delete(dbmlmafiacart.CartVotOptoFile{}).Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PrgrCartVotOptoChg-->votOptoFileDel-->Delete", err.Error())
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221053, err.Error())
				tx.Rollback()
				return false, bcnmafiacommon.E002221053, bcnmafiacommon.E002221039Msg
			}

			// 투표 선택지 파일 썸네일 초기화
			votOptoFileThumnDel := tx.Where("cart_vot_opto_file_reg_id = (SELECT cvof.cart_vot_opto_file_reg_id FROM cart_vot_opto_file cvof WHERE cvof.cart_vot_opto_reg_id = ?)", cartVotOptoRegId)
			err = votOptoFileThumnDel.Delete(dbmlmafiacart.CartVotOptoFileThumnImg{}).Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PrgrCartVotOptoChg-->votOptoFileThumnDel-->Delete", err.Error())
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221054, err.Error())
				tx.Rollback()
				return false, bcnmafiacommon.E002221054, bcnmafiacommon.E002221039Msg
			}

			var cartVotOptoFileNo string

			// 수정 전 카르텔 투표 선택지 파일 등록 번호 조회
			d3 := db.Select("cart_vot_opto_file_no").Table("cart_vot_opto_file").Where("cart_vot_opto_reg_id = ?", cartVotOptoRegId)
			if err := d3.Find(&cartVotOptoFileNo).Error; err != nil {
				tx.Rollback()
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PrgrCartVotOptoChg-->cartVotOptoFileNo-->Take", err.Error())
				return false, bcnmafiacommon.E002221052, bcnmafiacommon.E002221039Msg
			}

			// 카르텔 투표 선택지 파일 정보 생성
			cartVotOptoFileReg := dbmlmafiacart.CartVotOptoFile{
				CartVotOptoFileRegId: utility.MakeBizID("CVF", 3),
				CartVotOptoRegId:     cartVotOptoRegId,
				CartVotOptoFileNo:    utility.MakeBizNumber("CVF", 17),
				OptoApndFileCd:       pRequest.OptoApndFileCd,
				FilePhycPath:         "",
				Regdt:                srvrTime,
				Regr:                 pMmbInfo.MmbRegId,
			}

			switch pRequest.OptoApndFileCd {

			case bcnmafiacart.OptoApndFilePoto:

				var cartVotOptoFileImgs []dbmlmafiacart.CartVotOptoFileThumnImg

				UrlElement := GetSplitFileUrl(pRequest.ApndUrl)

				img, _, err := utility.S3GetImgFile(pRequest.ApndUrl, bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])
				if err != nil {
					tx.Rollback()
					fmt.Printf("이미지를 다운로드하는 중 오류가 발생했습니다: %v\n", err)
					return false, bcnmafiacommon.E002221008, bcnmafiacommon.E002221039Msg
				}

				type ResizeList struct {
					width    int
					height   int
					sizePath string
				}

				type SliceInfo struct {
					sliceImg image.Image
					imgSize  string
					imgSeq   int
				}

				// 투표 선택지일 첨부파일의 경우 ???? 저장 원본 db와 썸네일 저장 db가 다름
				// 그래서
				resizList := [3]ResizeList{
					{0, 0, bcnmafiacart.ImgSize1},       // 원본
					{335, 200, bcnmafiacart.ImgSize335}, // 모바일
					{600, 0, bcnmafiacart.ImgSize600},   // pc
					// {, , }, //pc
				}

				// size를 돌면서 저장
				for _, s := range resizList {

					var (
						resizVotOptoFileImg image.Image

						sliceImgs []image.Image

						sliceInfoList []SliceInfo
					)

					originVotOptoFileImg := img

					// 삭제할 URL
					pDelUrl := path.Join(bcnmafiamem.FileUploadCartVotImg, pRequest.CartNo, pRequest.CartVotNo, pRequest.CartVotOptoNo, cartVotOptoFileNo, pRequest.OptoApndFileCd, s.sizePath)

					// // 수정 전 이미지 삭제
					// // 기존 s3에 저장되어있는 해상도에 따라 투표 이미지 전부 삭제
					// err = DeleteVotTempFile(s3, pDelUrl)
					// if err != nil {
					//	return false, bcnmafiacommon.E002211055, bcnmafiacommon.E002221039Msg
					// }

					// 규격이 있을때만 리사이징
					if s.width > 0 {
						resizVotOptoFileImg = imaging.Resize(originVotOptoFileImg, s.width, 0, imaging.Lanczos)

						// 리사이징 후 해당 이미지의 높이가 규격보다 높을때 슬라이스
						if resizVotOptoFileImg.Bounds().Max.Y > s.height {
							sliceImgs = utility.SliceImg(resizVotOptoFileImg, s.height)

							// 슬라이스된 배열 돌면서 슬라이스 정보 구성
							for i, slice := range sliceImgs {
								sliceInfo := SliceInfo{
									sliceImg: slice,
									imgSize:  s.sizePath,
									imgSeq:   i + 1,
								}
								sliceInfoList = append(sliceInfoList, sliceInfo)
							}
							// 리사이징은 했는데 해당 이미지의 높이가 규격보다 적을 경우 시퀀스 1로 그냥 저장
						} else {
							sliceInfo := SliceInfo{
								sliceImg: resizVotOptoFileImg,
								imgSize:  s.sizePath,
								imgSeq:   1,
							}
							sliceInfoList = append(sliceInfoList, sliceInfo)
						}

						for _, sliceInfo := range sliceInfoList {

							pSaveUrl := path.Join(pDelUrl, UrlElement.FileName+"_"+strconv.Itoa(sliceInfo.imgSeq)+UrlElement.Ext)
							err = utility.S3SaveImg(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pSaveUrl, sliceInfo.sliceImg)
							if err != nil {
								tx.Rollback()
								utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PrgrCartVotOptoChg->S3SaveImg->VotOptoFileThumnImg")
								utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221007)
								return false, bcnmafiacommon.E002221007, bcnmafiacommon.E002221039Msg
							}

							// 대상 url 요소
							pTgtFullUrl := UrlElement.DomainUri + "/" + pSaveUrl
							tgtFullUrlElement := GetSplitFileUrl(pTgtFullUrl)

							// u, err := url.Parse(pRequest.OptoImgUrl)
							// if err != nil {
							//	tx.Rollback()
							//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartReg->CartProfImgUrl->Parse")
							//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.ME001500018)
							//	return false, bcnmafiacommon.ME001500018, bcnmafiacommon.ME001500017Msg
							// }
							//
							// votThumnImgURL := strings.Replace(pRequest.OptoImgUrl, u.EscapedPath(), "/"+pTgtUrl, -1)

							// 저장된 파일의 헤더 가져오기
							output, err := utility.S3GetObject(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pSaveUrl)
							if err != nil {
								tx.Rollback()
								return false, bcnmafiacommon.E002221008, bcnmafiacommon.E002221039Msg
							}

							votOptoFileImgSliceSave := dbmlmafiacart.CartVotOptoFileThumnImg{
								CartVotOptoFileRegId: cartVotOptoFileReg.CartVotOptoFileRegId,
								ImgResolCd:           sliceInfo.imgSize,
								RegSeq:               int64(sliceInfo.imgSeq),
								FilePhycPath:         "",
								FileLogicPath:        tgtFullUrlElement.FullUrl,
								FileNm:               tgtFullUrlElement.FilenameExt,
								FileSz:               *output.ContentLength,
								Regdt:                srvrTime,
								Regr:                 pMmbInfo.MmbRegId,
							}
							cartVotOptoFileImgs = append(cartVotOptoFileImgs, votOptoFileImgSliceSave)
						}

						// 원본의 경우
					} else {

						pSaveUrl := path.Join(pDelUrl, UrlElement.FilenameExt)

						err = utility.S3SaveImg(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pSaveUrl, originVotOptoFileImg)
						if err != nil {
							tx.Rollback()
							utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PrgrCartVotOptoChg->S3SaveImg->VotOptoFileOrgImg")
							utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221007)
							return false, bcnmafiacommon.E002221007, bcnmafiacommon.E002221039Msg
						}

						// 대상 url 요소
						pTgtFullUrl := UrlElement.DomainUri + "/" + pSaveUrl
						tgtFullUrlElement := GetSplitFileUrl(pTgtFullUrl)

						// u, err := url.Parse(pRequest.OptoImgUrl)
						// if err != nil {
						//	tx.Rollback()
						//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartReg->CartProfImgUrl->Parse")
						//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.ME001500018)
						//	return false, bcnmafiacommon.ME001500018, bcnmafiacommon.ME001500017Msg
						// }
						//
						// votOptoFileImgURL := strings.Replace(pRequest.OptoImgUrl, u.EscapedPath(), "/"+pSaveUrl, -1)

						// 저장된 파일의 헤더 가져오기
						output, err := utility.S3GetObject(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pSaveUrl)
						if err != nil {
							tx.Rollback()
							return false, bcnmafiacommon.E002221008, bcnmafiacommon.E002221039Msg
						}

						// 원본이미지 정보 추가
						cartVotOptoFileReg.FileLogicPath = tgtFullUrlElement.DomainUriNDir
						cartVotOptoFileReg.FileNm = tgtFullUrlElement.FilenameExt
						cartVotOptoFileReg.FileSz = *output.ContentLength

						// 선택지파일이미지썸네일 정보 생성
						votOptoFileImgSave := dbmlmafiacart.CartVotOptoFileThumnImg{
							CartVotOptoFileRegId: cartVotOptoFileReg.CartVotOptoFileRegId,
							ImgResolCd:           bcnmafiacart.ImgSize1,
							RegSeq:               1,
							FilePhycPath:         "",
							FileLogicPath:        tgtFullUrlElement.FullUrl,
							FileNm:               tgtFullUrlElement.FilenameExt,
							FileSz:               *output.ContentLength,
							Regdt:                srvrTime,
							Regr:                 pMmbInfo.MmbRegId,
						}
						cartVotOptoFileImgs = append(cartVotOptoFileImgs, votOptoFileImgSave)
					}
				}

				if err := tx.Create(&cartVotOptoFileImgs).Error; err != nil {
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PrgrCartVotOptoChg->cartVotOptoFileImgs->Create", err.Error())
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221056, err.Error())
					tx.Rollback()
					return false, bcnmafiacommon.E002221056, bcnmafiacommon.E002221039Msg
				}
			// 아직 비디오 파일이 온다고 정해지지 않음
			case bcnmafiacart.OptoApndFileVideo:

			case bcnmafiacart.OptoApndFileUrl:

				// 투표 선택지 파일 초기화
				votOptoFileDel := tx.Where("cart_vot_opto_reg_id = (SELECT cvo.cart_vot_opto_reg_id FROM cart_vot_opto cvo WHERE cvo.cart_vot_opto_no = ?)", pRequest.CartVotOptoNo)
				err := votOptoFileDel.Delete(dbmlmafiacart.CartVotOptoFile{}).Error
				if err != nil {
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PrgrCartVotOptoChg-->votOptoFileDel-->Delete", err.Error())
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221053, err.Error())
					tx.Rollback()
					return false, bcnmafiacommon.E002221053, bcnmafiacommon.E002221039Msg
				}

				// 투표 선택지 파일 썸네일 초기화
				votOptoFileThumnDel := tx.Where("cart_vot_opto_file_reg_id = (SELECT cvof.cart_vot_opto_file_reg_id FROM cart_vot_opto_file cvof WHERE cvof.cart_vot_opto_reg_id = ?)", cartVotOptoRegId)
				err = votOptoFileThumnDel.Delete(dbmlmafiacart.CartVotOptoFileThumnImg{}).Error
				if err != nil {
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PrgrCartVotOptoChg-->votOptoFileThumnDel-->Delete", err.Error())
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221054, err.Error())
					tx.Rollback()
					return false, bcnmafiacommon.E002221054, bcnmafiacommon.E002221039Msg
				}

				cartVotOptoFileReg.FileLogicPath = pRequest.ApndUrl
			}

			if err := tx.Create(&cartVotOptoFileReg).Error; err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PrgrCartVotOptoChg-->cartVotOptoFileReg->Create", err.Error())
				tx.Rollback()
				return false, bcnmafiacommon.E002221057, bcnmafiacommon.E002221039Msg
			}
		}

		// 선택지 소셜 추가
		if len(pRequest.OptoSocReqList) > 0 {

			var (
				sysImgInfos []bmlmafiavtg.SysImgInfo // 시스템이미지썸네일

				cartVotOptoSocInfos []dbmlmafiacart.CartVotOptoSocInfo
			)

			// 기존 선택지 소셜 정보 초기화
			votOptoSocDel := tx.Where("cart_vot_opto_reg_id = (SELECT cvo.cart_vot_opto_reg_id FROM cart_vot_opto cvo WHERE cvo.cart_vot_opto_no = ?)", pRequest.CartVotOptoNo)
			err := votOptoSocDel.Delete(dbmlmafiacart.CartVotOptoSocInfo{}).Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PrgrCartVotOptoChg-->votOptoSocDel-->Delete", err.Error())
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221058, err.Error())
				tx.Rollback()
				return false, bcnmafiacommon.E002221058, bcnmafiacommon.E002221039Msg
			}

			// 시스템이미지 정보 조회
			d6 := db.Select(`
					sii.sys_img_reg_id,
					sii.sys_img_no,
					sit.file_logic_path
				`).
				Table("sys_img_info sii").
				Joins("INNER JOIN sys_img_thumn sit ON sii.sys_img_reg_id = sit.sys_img_reg_id")
			if err := d6.Scan(&sysImgInfos).Error; err != nil {
				tx.Rollback()
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PrgrCartVotOptoChg-->sysImgInfos-->Scan", err.Error())
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002211025, err.Error())
				return false, bcnmafiacommon.E002211025, bcnmafiacommon.E002221039Msg
			}

			// 시스템이미지정보와 소셜요청정보 비교하며 등록
			for i, OptoSocReq := range pRequest.OptoSocReqList {
				for _, SysImgInfo := range sysImgInfos {
					if OptoSocReq.SysImgNo == SysImgInfo.SysImgNo {

						creOptoSocInfoReg := dbmlmafiacart.CartVotOptoSocInfo{
							CartVotOptoRegId: cartVotOptoRegId,
							RegSeq:           int64(i + 1),
							SysImgRegId:      SysImgInfo.SysImgRegId,
							LnkUrl:           OptoSocReq.LnkUrl,
							Regdt:            srvrTime,
							Regr:             pMmbInfo.MmbRegId,
						}
						cartVotOptoSocInfos = append(cartVotOptoSocInfos, creOptoSocInfoReg)
						break
					}
				}
			}
			if err := tx.Create(&cartVotOptoSocInfos).Error; err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PrgrCartVotOptoChg-->cartVotOptoSocInfos-->Create", err.Error())
				tx.Rollback()
				return false, bcnmafiacommon.E002221059, bcnmafiacommon.E002221039Msg
			}
		}
	}

	tx = tx.Commit()
	if tx.Error != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700003)
		return false, bcnmafiacommon.E002221010, bcnmafiacommon.E002221010Msg
	}
	return true, "", ""
}

// TmpRsvCartVotOptoChg : 임시예약카르텔투표선택지수정
// @Summary :
// @Description
// @Accept  json
// @Produce  json
// @Param mmb_no body string  true "mafia member number"
// @Success 200 {object} object "응답"
// @Failure 400 {string} string "http status 400"
func TmpRsvCartVotOptoChg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiavtg.TmpRsvCartVotOptoChgReqInfo) (bool, string, string) {

	var (
		// s3 *file.S3InfoForUpdateSingleDir

		cartVotInfo dbmlmafiacart.CartVot

		cartVotOptoRegId string // 카르텔투표선택지등록ID

		cartVotOptoThumnImgs []dbmlmafiacart.CartVotOptoThumnImg
	)

	// // 로그인한 회원의 권한체크
	// res, err := cartAdminAuthInfo(db, pRequest.CartNo, pMmbInfo)
	// if err != nil {
	//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartMmbGrdSave-->cartAdminAuthInfo-->loginMmbAuth authMmbNo : ", pMmbInfo.MmbNo, err.Error())
	//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001205002, err.Error())
	//	return false, bcnmafiacommon.E001205025, bcnmafiacommon.E001205025Msg
	// }
	//
	// votBrdAuthYn, err := votBrdAuthCheck(db, res.CartMmbDvCd, pRequest.CartNo, pRequest.CartVotBrdNo)
	//
	// if strings.Compare(votBrdAuthYn, "Y") != 0 {
	//	//utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpPlanSscrpMmbListInq-->TotSscrpMmbCnt-->Count", err.Error())
	//	//utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001700001, err.Error())
	//	return false, bcnmafiacommon.E001700001, bcnmafiacommon.E001700002Msg
	// }

	srvrTime, _ := utility.GetSrvrTime(db)

	// 요청대상 카르텔 투표 조회
	d7 := db.Where("cart_vot_no = ?", pRequest.CartVotNo)
	if err := d7.Find(&cartVotInfo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TmpRsvCartVotBaseInfoChg-->cartVotRegId-->Find", err.Error())
		return false, bcnmafiacommon.E002221041, bcnmafiacommon.E002221040Msg
	}

	// 보팅시작시간의 한시간 전
	befOneHourVotStr := cartVotInfo.VotStrdt.Time.Add(-time.Hour)

	// 예약 카르텔 선택지 수정의 경우
	if strings.Compare(cartVotInfo.CartVotStCd, bcnmafiacart.CartVotStRsv) == 0 {
		// 현재시간이 투표시작 1시간 전보다 뒤일경우 수정 불가
		if srvrTime.After(befOneHourVotStr) {
			return false, bcnmafiacommon.E002221061, bcnmafiacommon.E002221061Msg
		}
	}

	// 카르텔 투표 선택지 등록 ID조회
	d1 := db.Select("cart_vot_opto_reg_id").Table("cart_vot_opto").Where("cart_vot_opto_no = ?", pRequest.CartVotOptoNo)
	if err := d1.Take(&cartVotOptoRegId).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TmpRsvCartVotOptoChg-->cartVotOptoRegId-->Find", err.Error())
		return false, bcnmafiacommon.E002221047, bcnmafiacommon.E002221039Msg
	}

	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 투표 선택지 이미지 정보가 있을때만 수정
	if len(pRequest.OptoImgUrl) > 0 {

		// 투표 선택지 이미지 초기화
		votOptoImgDel := tx.Where("cart_vot_opto_reg_id = (SELECT cvo.cart_vot_opto_reg_id FROM cart_vot_opto cvo WHERE cvo.cart_vot_opto_no = ?)", pRequest.CartVotOptoNo)
		err := votOptoImgDel.Delete(dbmlmafiacart.CartVotOptoThumnImg{}).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TmpRsvCartVotOptoChg-->votOptoImgDel-->Delete", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221048, err.Error())
			tx.Rollback()
			return false, bcnmafiacommon.E002221048, bcnmafiacommon.E002221039Msg
		}

		UrlElement := GetSplitFileUrl(pRequest.OptoImgUrl)

		img, _, err := utility.S3GetImgFile(pRequest.OptoImgUrl, bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])
		if err != nil {
			fmt.Printf("이미지를 다운로드하는 중 오류가 발생했습니다: %v\n", err)
			tx.Rollback()
			return false, bcnmafiacommon.E002221006, bcnmafiacommon.E002221039Msg
		}

		type ResizeList struct {
			width    int
			height   int
			sizePath string
		}

		type SliceInfo struct {
			sliceImg image.Image
			imgSize  string
			imgSeq   int
		}

		// 투표 선택지일 경우 ???? 저장 원본 db와 썸네일 저장 db가 다름
		// 그래서
		resizList := [3]ResizeList{
			{0, 0, bcnmafiacart.ImgSize1},       // 원본
			{60, 60, bcnmafiacart.ImgSize60},    // 모바일
			{100, 100, bcnmafiacart.ImgSize100}, // pc
			// {, , }, //pc
		}

		// size를 돌면서 저장
		for _, s := range resizList {

			var (
				resizVotOptoImg image.Image

				sliceImgs []image.Image

				sliceInfoList []SliceInfo
			)

			originVotOptoImg := img

			// 삭제할 URL
			pDelUrl := path.Join(bcnmafiamem.FileUploadCartVotImg, pRequest.CartNo, pRequest.CartVotNo, pRequest.CartVotOptoNo, s.sizePath)

			// // 수정 전 이미지 삭제
			// // 기존 s3에 저장되어있는 해상도에 따라 투표 선택지 이미지 전부 삭제
			// err = DeleteVotTempFile(s3, pDelUrl)
			// if err != nil {
			//	return false, bcnmafiacommon.E002221049, bcnmafiacommon.E002221039Msg
			// }

			// 규격이 있을때만 리사이징
			if s.width > 0 {
				resizVotOptoImg = imaging.Resize(originVotOptoImg, s.width, 0, imaging.Lanczos)

				// 리사이징 후 해당 이미지의 높이가 규격보다 높을때 슬라이스
				if resizVotOptoImg.Bounds().Max.Y > s.height {
					sliceImgs = utility.SliceImg(resizVotOptoImg, s.height)

					// 슬라이스된 배열 돌면서 슬라이스 정보 구성
					for i, slice := range sliceImgs {
						sliceInfo := SliceInfo{
							sliceImg: slice,
							imgSize:  s.sizePath,
							imgSeq:   i + 1,
						}
						sliceInfoList = append(sliceInfoList, sliceInfo)
					}
					// 리사이징은 했는데 해당 이미지의 높이가 규격보다 적을 경우 시퀀스 1로 그냥 저장
				} else {
					sliceInfo := SliceInfo{
						sliceImg: resizVotOptoImg,
						imgSize:  s.sizePath,
						imgSeq:   1,
					}
					sliceInfoList = append(sliceInfoList, sliceInfo)
				}

				for _, sliceInfo := range sliceInfoList {

					pSaveUrl := path.Join(pDelUrl, UrlElement.FileName+"_"+strconv.Itoa(sliceInfo.imgSeq)+UrlElement.Ext)
					err = utility.S3SaveImg(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pSaveUrl, sliceInfo.sliceImg)
					if err != nil {
						tx.Rollback()
						utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TmpRsvCartVotOptoChg->S3SaveImg->VotOptoThumnImg")
						utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221007)
						return false, bcnmafiacommon.E002221007, bcnmafiacommon.E002221039Msg
					}

					// 대상 url 요소
					pTgtFullUrl := UrlElement.DomainUri + "/" + pSaveUrl
					tgtFullUrlElement := GetSplitFileUrl(pTgtFullUrl)

					// u, err := url.Parse(pRequest.OptoImgUrl)
					// if err != nil {
					//	tx.Rollback()
					//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartReg->CartProfImgUrl->Parse")
					//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.ME001500018)
					//	return false, bcnmafiacommon.ME001500018, bcnmafiacommon.ME001500017Msg
					// }
					//
					// votThumnImgURL := strings.Replace(pRequest.OptoImgUrl, u.EscapedPath(), "/"+pTgtUrl, -1)

					// 저장된 파일의 헤더 가져오기
					output, err := utility.S3GetObject(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pSaveUrl)
					if err != nil {
						tx.Rollback()
						return false, bcnmafiacommon.E002221008, bcnmafiacommon.E002221039Msg
					}

					votOptoThumnImgSliceSave := dbmlmafiacart.CartVotOptoThumnImg{
						CartVotOptoRegId: cartVotOptoRegId,
						ImgResolCd:       sliceInfo.imgSize,
						RegSeq:           int64(sliceInfo.imgSeq),
						FilePhycPath:     "",
						FileLogicPath:    tgtFullUrlElement.FullUrl,
						FileNm:           tgtFullUrlElement.FilenameExt,
						FileSz:           *output.ContentLength,
						Regdt:            srvrTime,
						Regr:             pMmbInfo.MmbRegId,
					}
					cartVotOptoThumnImgs = append(cartVotOptoThumnImgs, votOptoThumnImgSliceSave)
				}

				// 원본의 경우
			} else {

				pSaveUrl := path.Join(pDelUrl, UrlElement.FilenameExt)

				err = utility.S3SaveImg(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pSaveUrl, originVotOptoImg)
				if err != nil {
					tx.Rollback()
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TmpRsvCartVotOptoChg->S3SaveImg->VotOptoOrgImg")
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221007)
					return false, bcnmafiacommon.E002221007, bcnmafiacommon.E002221039Msg
				}

				// 대상 url 요소
				pTgtFullUrl := UrlElement.DomainUri + "/" + pSaveUrl
				tgtFullUrlElement := GetSplitFileUrl(pTgtFullUrl)

				// u, err := url.Parse(pRequest.OptoImgUrl)
				// if err != nil {
				//	tx.Rollback()
				//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartReg->CartProfImgUrl->Parse")
				//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.ME001500018)
				//	return false, bcnmafiacommon.ME001500018, bcnmafiacommon.ME001500017Msg
				// }
				//
				// votOptoThmnImgURL := strings.Replace(pRequest.OptoImgUrl, u.EscapedPath(), "/"+pSaveUrl, -1)

				// 저장된 파일의 헤더 가져오기
				output, err := utility.S3GetObject(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pSaveUrl)
				if err != nil {
					tx.Rollback()
					return false, bcnmafiacommon.E002221008, bcnmafiacommon.E002221039Msg
				}

				votOptoThumnImgSave := dbmlmafiacart.CartVotOptoThumnImg{
					CartVotOptoRegId: cartVotOptoRegId,
					ImgResolCd:       bcnmafiacart.ImgSize1,
					RegSeq:           1,
					FilePhycPath:     "",
					FileLogicPath:    tgtFullUrlElement.FullUrl,
					FileNm:           tgtFullUrlElement.FilenameExt,
					FileSz:           *output.ContentLength,
					Regdt:            srvrTime,
					Regr:             pMmbInfo.MmbRegId,
				}
				cartVotOptoThumnImgs = append(cartVotOptoThumnImgs, votOptoThumnImgSave)
			}
		}

		if err := tx.Create(&cartVotOptoThumnImgs).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TmpRsvCartVotOptoChg->cartVotOptoThumnImgs->Create", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221050, err.Error())
			tx.Rollback()
			return false, bcnmafiacommon.E002221050, bcnmafiacommon.E002221039Msg
		}

		// 투표 선택지 이미지의 임시파일 삭제
		rslt, _, _ := utility.DeleteObject(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pRequest.OptoImgUrl)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TmpRsvCartVotOptoChg->VotOptoTempImg->AwsS3DeleteFile", rslt)
	}

	// // 임시저장, 예약 카르텔 투표 선택지 정보 수정
	// d2 := tx.Table("cart_vot_opto").Where("cart_vot_opto_no = ?", pRequest.CartVotOptoNo)
	// err = d2.Updates(map[string]interface{}{
	//	"opto_title": pRequest.OptoTitle,
	//	"moddt":      srvrTime,
	//	"modifr":     pMmbInfo.MmbRegId,
	// }).Error
	// if err != nil {
	//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TmpRsvCartVotOptoChg-->VotOptoBaseInfo-->Update", err.Error())
	//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221063, err.Error())
	//	tx.Rollback()
	//	return false, bcnmafiacommon.E002221063, bcnmafiacommon.E002221039Msg
	// }

	// 선택지내용 사용에 따른 추가 작업 N 인 경우 사용여부만 업데이트
	if pRequest.OptoInfoUseYn == "N" {
		// 진행중인 카르텔 투표 선택지 정보 수정
		d2 := tx.Table("cart_vot_opto").Where("cart_vot_opto_no = ?", pRequest.CartVotOptoNo)
		err := d2.Updates(map[string]interface{}{
			"opto_title":      pRequest.OptoTitle,
			"opto_ctt_use_yn": pRequest.OptoInfoUseYn,
			"moddt":           srvrTime,
			"modifr":          pMmbInfo.MmbRegId,
		}).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "PrgrCartVotOptoChg-->VotOptoBaseInfo-->Update", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221103, err.Error())
			tx.Rollback()
			return false, bcnmafiacommon.E002221103, bcnmafiacommon.E002221039Msg
		}
	}

	// 선택지내용 사용에 따른 추가 작업 Y 인 경우 상세내용 전부 업데이트
	if pRequest.OptoInfoUseYn == "Y" {

		// 임시, 예약 카르텔 투표 선택지 정보 수정
		d2 := tx.Table("cart_vot_opto").Where("cart_vot_opto_no = ?", pRequest.CartVotOptoNo)
		err := d2.Updates(map[string]interface{}{
			"opto_title":      pRequest.OptoTitle,
			"opto_ctt_use_yn": pRequest.OptoInfoUseYn,
			"opto_ctt":        pRequest.OptoCtt,
			"moddt":           srvrTime,
			"modifr":          pMmbInfo.MmbRegId,
		}).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TmpRsvCartVotOptoChg-->VotOptoBaseInfoUseY-->Update", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221051, err.Error())
			tx.Rollback()
			return false, bcnmafiacommon.E002221051, bcnmafiacommon.E002221039Msg
		}

		// 선택지 첨부파일이 있을경우
		if len(pRequest.OptoApndFileCd) > 0 && len(pRequest.ApndUrl) > 0 {

			var cartVotOptoFileNo string

			// 수정 전 카르텔 투표 선택지 파일 등록 번호 조회
			d3 := db.Select("cart_vot_opto_file_no").Table("cart_vot_opto_file").Where("cart_vot_opto_reg_id = ?", cartVotOptoRegId)
			if err := d3.Find(&cartVotOptoFileNo).Error; err != nil {
				tx.Rollback()
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TmpRsvCartVotOptoChg-->cartVotOptoFileNo-->Find", err.Error())
				return false, bcnmafiacommon.E002221052, bcnmafiacommon.E002221039Msg
			}

			// 카르텔 투표 선택지 파일 정보 생성
			cartVotOptoFileReg := dbmlmafiacart.CartVotOptoFile{
				CartVotOptoFileRegId: utility.MakeBizID("CVF", 3),
				CartVotOptoRegId:     cartVotOptoRegId,
				CartVotOptoFileNo:    utility.MakeBizNumber("CVF", 17),
				OptoApndFileCd:       pRequest.OptoApndFileCd,
				FilePhycPath:         "",
				Regdt:                srvrTime,
				Regr:                 pMmbInfo.MmbRegId,
			}

			switch pRequest.OptoApndFileCd {

			case bcnmafiacart.OptoApndFilePoto:

				// 투표 선택지 파일 초기화
				votOptoFileDel := tx.Where("cart_vot_opto_reg_id = (SELECT cvo.cart_vot_opto_reg_id FROM cart_vot_opto cvo WHERE cvo.cart_vot_opto_no = ?)", pRequest.CartVotOptoNo)
				err := votOptoFileDel.Delete(dbmlmafiacart.CartVotOptoFile{}).Error
				if err != nil {
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TmpRsvCartVotOptoChg-->votOptoFileDel-->Delete", err.Error())
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221053, err.Error())
					tx.Rollback()
					return false, bcnmafiacommon.E002221053, bcnmafiacommon.E002221039Msg
				}

				// 투표 선택지 파일 썸네일 초기화
				votOptoFileThumnDel := tx.Where("cart_vot_opto_file_reg_id = (SELECT cvof.cart_vot_opto_file_reg_id FROM cart_vot_opto_file cvof WHERE cvof.cart_vot_opto_reg_id = ?)", cartVotOptoRegId)
				err = votOptoFileThumnDel.Delete(dbmlmafiacart.CartVotOptoFileThumnImg{}).Error
				if err != nil {
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TmpRsvCartVotOptoChg-->votOptoFileThumnDel-->Delete", err.Error())
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221054, err.Error())
					tx.Rollback()
					return false, bcnmafiacommon.E002221054, bcnmafiacommon.E002221039Msg
				}

				var cartVotOptoFileImgs []dbmlmafiacart.CartVotOptoFileThumnImg

				UrlElement := GetSplitFileUrl(pRequest.ApndUrl)

				img, _, err := utility.S3GetImgFile(pRequest.ApndUrl, bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])
				if err != nil {
					fmt.Printf("이미지를 다운로드하는 중 오류가 발생했습니다: %v\n", err)
					tx.Rollback()
					return false, bcnmafiacommon.E002221006, bcnmafiacommon.E002221039Msg
				}

				type ResizeList struct {
					width    int
					height   int
					sizePath string
				}

				type SliceInfo struct {
					sliceImg image.Image
					imgSize  string
					imgSeq   int
				}

				// 투표 선택지 첨부파일의 경우 리사이즈 규격 목록
				resizList := [3]ResizeList{
					{0, 0, bcnmafiacart.ImgSize1},       // 원본
					{335, 200, bcnmafiacart.ImgSize335}, // 모바일
					{600, 0, bcnmafiacart.ImgSize600},   // pc
					// {, , }, //pc
				}

				// size를 돌면서 저장
				for _, s := range resizList {

					var (
						resizVotOptoFileImg image.Image

						sliceImgs []image.Image

						sliceInfoList []SliceInfo
					)

					originVotOptoFileImg := img

					// 삭제할 URL
					pDelUrl := path.Join(bcnmafiamem.FileUploadCartVotImg, pRequest.CartNo, pRequest.CartVotNo, pRequest.CartVotOptoNo, cartVotOptoFileNo, pRequest.OptoApndFileCd, s.sizePath)

					// // 수정 전 이미지 삭제
					// // 기존 s3에 저장되어있는 해상도에 따라 투표 이미지 전부 삭제
					// 현재 안됨
					// err = DeleteVotTempFile(s3, pDelUrl)
					// if err != nil {
					//	return false, bcnmafiacommon.E002211055, bcnmafiacommon.E002221039Msg
					// }

					// 규격이 있을때만 리사이징
					if s.width > 0 {
						resizVotOptoFileImg = imaging.Resize(originVotOptoFileImg, s.width, 0, imaging.Lanczos)

						// 리사이징 후 해당 이미지의 높이가 규격보다 높을때 슬라이스
						if resizVotOptoFileImg.Bounds().Max.Y > s.height {
							sliceImgs = utility.SliceImg(resizVotOptoFileImg, s.height)

							// 슬라이스된 배열 돌면서 슬라이스 정보 구성
							for i, slice := range sliceImgs {
								sliceInfo := SliceInfo{
									sliceImg: slice,
									imgSize:  s.sizePath,
									imgSeq:   i + 1,
								}
								sliceInfoList = append(sliceInfoList, sliceInfo)
							}
							// 리사이징은 했는데 해당 이미지의 높이가 규격보다 적을 경우 시퀀스 1로 그냥 저장
						} else {
							sliceInfo := SliceInfo{
								sliceImg: resizVotOptoFileImg,
								imgSize:  s.sizePath,
								imgSeq:   1,
							}
							sliceInfoList = append(sliceInfoList, sliceInfo)
						}

						for _, sliceInfo := range sliceInfoList {

							pSaveUrl := path.Join(pDelUrl, UrlElement.FileName+"_"+strconv.Itoa(sliceInfo.imgSeq)+UrlElement.Ext)
							err = utility.S3SaveImg(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pSaveUrl, sliceInfo.sliceImg)
							if err != nil {
								tx.Rollback()
								utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TmpRsvCartVotOptoChg->S3SaveImg->VotOptoFileThumnImg")
								utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221007)
								return false, bcnmafiacommon.E002221007, bcnmafiacommon.E002221039Msg
							}

							// 대상 url 요소
							pTgtFullUrl := UrlElement.DomainUri + "/" + pSaveUrl
							tgtFullUrlElement := GetSplitFileUrl(pTgtFullUrl)
							// u, err := url.Parse(pRequest.OptoImgUrl)
							// if err != nil {
							//	tx.Rollback()
							//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartReg->CartProfImgUrl->Parse")
							//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.ME001500018)
							//	return false, bcnmafiacommon.ME001500018, bcnmafiacommon.ME001500017Msg
							// }
							//
							// votThumnImgURL := strings.Replace(pRequest.OptoImgUrl, u.EscapedPath(), "/"+pTgtUrl, -1)

							// 저장된 파일의 헤더 가져오기
							output, err := utility.S3GetObject(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pSaveUrl)
							if err != nil {
								tx.Rollback()
								return false, bcnmafiacommon.E002221008, bcnmafiacommon.E002221039Msg
							}

							votOptoFileImgSliceSave := dbmlmafiacart.CartVotOptoFileThumnImg{
								CartVotOptoFileRegId: cartVotOptoFileReg.CartVotOptoFileRegId,
								ImgResolCd:           sliceInfo.imgSize,
								RegSeq:               int64(sliceInfo.imgSeq),
								FilePhycPath:         "",
								FileLogicPath:        tgtFullUrlElement.FullUrl,
								FileNm:               tgtFullUrlElement.FilenameExt,
								FileSz:               *output.ContentLength,
								Regdt:                srvrTime,
								Regr:                 pMmbInfo.MmbRegId,
							}
							cartVotOptoFileImgs = append(cartVotOptoFileImgs, votOptoFileImgSliceSave)
						}

						// 원본의 경우
					} else {

						pSaveUrl := path.Join(pDelUrl, UrlElement.FilenameExt)

						err = utility.S3SaveImg(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pSaveUrl, originVotOptoFileImg)
						if err != nil {
							tx.Rollback()
							utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TmpRsvCartVotOptoChg->S3SaveImg->VotOptoFileOrgImg")
							utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221007)
							return false, bcnmafiacommon.E002221007, bcnmafiacommon.E002221039Msg
						}

						// 대상 url 요소
						pTgtFullUrl := UrlElement.DomainUri + "/" + pSaveUrl
						tgtFullUrlElement := GetSplitFileUrl(pTgtFullUrl)

						// u, err := url.Parse(pRequest.OptoImgUrl)
						// if err != nil {
						//	tx.Rollback()
						//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartReg->CartProfImgUrl->Parse")
						//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.ME001500018)
						//	return false, bcnmafiacommon.ME001500018, bcnmafiacommon.ME001500017Msg
						// }
						//
						// votOptoFileImgURL := strings.Replace(pRequest.OptoImgUrl, u.EscapedPath(), "/"+pSaveUrl, -1)

						// 저장된 파일의 헤더 가져오기
						output, err := utility.S3GetObject(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pSaveUrl)
						if err != nil {
							tx.Rollback()
							return false, bcnmafiacommon.E002221008, bcnmafiacommon.E002221039Msg
						}

						// 원본이미지 정보 추가
						cartVotOptoFileReg.FileLogicPath = tgtFullUrlElement.DomainUriNDir
						cartVotOptoFileReg.FileNm = tgtFullUrlElement.FilenameExt
						cartVotOptoFileReg.FileSz = *output.ContentLength

						// 선택지파일이미지썸네일 정보 생성
						votOptoFileImgSave := dbmlmafiacart.CartVotOptoFileThumnImg{
							CartVotOptoFileRegId: cartVotOptoFileReg.CartVotOptoFileRegId,
							ImgResolCd:           bcnmafiacart.ImgSize1,
							RegSeq:               1,
							FilePhycPath:         "",
							FileLogicPath:        tgtFullUrlElement.FullUrl,
							FileNm:               tgtFullUrlElement.FilenameExt,
							FileSz:               *output.ContentLength,
							Regdt:                srvrTime,
							Regr:                 pMmbInfo.MmbRegId,
						}
						cartVotOptoFileImgs = append(cartVotOptoFileImgs, votOptoFileImgSave)
					}
				}

				if err := tx.Create(&cartVotOptoFileImgs).Error; err != nil {
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TmpRsvCartVotOptoChg->cartVotOptoFileImgs->Create", err.Error())
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221056, err.Error())
					tx.Rollback()
					return false, bcnmafiacommon.E002221056, bcnmafiacommon.E002221039Msg
				}
			// 아직 비디오 파일이 온다고 정해지지 않음
			case bcnmafiacart.OptoApndFileVideo:

			case bcnmafiacart.OptoApndFileUrl:

				// 투표 선택지 파일 초기화
				votOptoFileDel := tx.Where("cart_vot_opto_reg_id = (SELECT cvo.cart_vot_opto_reg_id FROM cart_vot_opto cvo WHERE cvo.cart_vot_opto_no = ?)", pRequest.CartVotOptoNo)
				err := votOptoFileDel.Delete(dbmlmafiacart.CartVotOptoFile{}).Error
				if err != nil {
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TmpRsvCartVotOptoChg-->votOptoFileDel-->Delete", err.Error())
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221053, err.Error())
					tx.Rollback()
					return false, bcnmafiacommon.E002221053, bcnmafiacommon.E002221039Msg
				}

				// 투표 선택지 파일 썸네일 초기화
				votOptoFileThumnDel := tx.Where("cart_vot_opto_file_reg_id = (SELECT cvof.cart_vot_opto_file_reg_id FROM cart_vot_opto_file cvof WHERE cvof.cart_vot_opto_reg_id = ?)", cartVotOptoRegId)
				err = votOptoFileThumnDel.Delete(dbmlmafiacart.CartVotOptoFileThumnImg{}).Error
				if err != nil {
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TmpRsvCartVotOptoChg-->votOptoFileThumnDel-->Delete", err.Error())
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221054, err.Error())
					tx.Rollback()
					return false, bcnmafiacommon.E002221054, bcnmafiacommon.E002221039Msg
				}

				cartVotOptoFileReg.FileLogicPath = pRequest.ApndUrl

			}

			if err := tx.Create(&cartVotOptoFileReg).Error; err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TmpRsvCartVotOptoChg-->cartVotOptoFileReg->Create", err.Error())
				tx.Rollback()
				return false, bcnmafiacommon.E002221057, bcnmafiacommon.E002221039Msg
			}

		}

		// 선택지 소셜 추가
		if len(pRequest.OptoSocReqList) > 0 {

			var (
				sysImgInfos []bmlmafiavtg.SysImgInfo // 시스템이미지썸네일

				// socMaxSeq int64 //기존 소셜 최고 등록 순번

				cartVotOptoSocInfos []dbmlmafiacart.CartVotOptoSocInfo
			)

			// // 해당 선택지의 소셜 최고 등록 순번 조회
			// d8 := db.Select("IFNULL(MAX(reg_seq), 1)").Table("cart_vot_opto_soc_info").Where("cart_vot_opto_reg_id = ?", cartVotOptoRegId)
			// if err := d8.Find(&socMaxSeq).Error; err != nil {
			//	//utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TmpRsvCartVotOptoChg-->sysImgInfos-->Scan", err.Error())
			//	//utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002211025, err.Error())
			//	return false, bcnmafiacommon.E002211025, bcnmafiacommon.E002221039Msg
			// }

			// 기존 선택지 소셜 정보 초기화
			votOptoSocDel := tx.Where("cart_vot_opto_reg_id = (SELECT cvo.cart_vot_opto_reg_id FROM cart_vot_opto cvo WHERE cvo.cart_vot_opto_no = ?)", pRequest.CartVotOptoNo)
			err := votOptoSocDel.Delete(dbmlmafiacart.CartVotOptoSocInfo{}).Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TmpRsvCartVotOptoChg-->votOptoSocDel-->Delete", err.Error())
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221058, err.Error())
				tx.Rollback()
				return false, bcnmafiacommon.E002221058, bcnmafiacommon.E002221039Msg
			}

			// 시스템이미지 정보 조회
			d6 := db.Select(`
					sii.sys_img_reg_id,
					sii.sys_img_no,
					sit.file_logic_path
				`).
				Table("sys_img_info sii").
				Joins("INNER JOIN sys_img_thumn sit ON sii.sys_img_reg_id = sit.sys_img_reg_id")
			if err := d6.Scan(&sysImgInfos).Error; err != nil {
				tx.Rollback()
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TmpRsvCartVotOptoChg-->sysImgInfos-->Scan", err.Error())
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002211025, err.Error())
				return false, bcnmafiacommon.E002211025, bcnmafiacommon.E002221039Msg
			}

			// 시스템이미지정보와 소셜요청정보 비교하며 등록
			for i, OptoSocReq := range pRequest.OptoSocReqList {
				for _, SysImgInfo := range sysImgInfos {
					if OptoSocReq.SysImgNo == SysImgInfo.SysImgNo {

						creOptoSocInfoReg := dbmlmafiacart.CartVotOptoSocInfo{
							CartVotOptoRegId: cartVotOptoRegId,
							RegSeq:           int64(i + 1),
							SysImgRegId:      SysImgInfo.SysImgRegId,
							LnkUrl:           OptoSocReq.LnkUrl,
							Regdt:            srvrTime,
							Regr:             pMmbInfo.MmbRegId,
						}
						cartVotOptoSocInfos = append(cartVotOptoSocInfos, creOptoSocInfoReg)
						break
					}
				}
			}
			if err := tx.Create(&cartVotOptoSocInfos).Error; err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TmpRsvCartVotOptoChg-->cartVotOptoSocInfos-->Create", err.Error())
				tx.Rollback()
				return false, bcnmafiacommon.E002221059, bcnmafiacommon.E002221039Msg
			}
		}
	}

	tx = tx.Commit()
	if tx.Error != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700003)
		return false, bcnmafiacommon.E002221010, bcnmafiacommon.E002221039Msg
	}
	return true, "", ""
}

// CartVotOptoDel : 카르텔투표선택지삭제
// @Summary :
// @Description :
func CartVotOptoDel(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiavtg.CartVotOptoDelReqInfo) (bool, string, string) {
	var (
		// s3 *file.S3InfoForUpdateSingleDir
		newCartVotOptoList []string
		CartVotOptoList    []string
	)

	// srvrTime, _ := utility.GetSrvrTime(db)
	//
	// votBrdAuthYn, err := votBrdAdminAuthCheck(db, pMmbInfo, pRequest.CartNo, pRequest.CartVotBrdNo)
	//
	// if strings.Compare(votBrdAuthYn, "Y") != 0 {
	//	//utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpPlanSscrpMmbListInq-->TotSscrpMmbCnt-->Count", err.Error())
	//	//utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001700001, err.Error())
	//	return false, bcnmafiacommon.E001700001, bcnmafiacommon.E001700002Msg, resp
	// }

	// 트랜잭션 Start
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 투표 선택지 썸네일 삭제
	votOptoThumnDel := tx.Where("cart_vot_opto_reg_id = (SELECT cvo.cart_vot_opto_reg_id FROM cart_vot_opto cvo WHERE cvo.cart_vot_opto_no = ?)", pRequest.CartVotOptoNo)
	err := votOptoThumnDel.Delete(dbmlmafiacart.CartVotOptoThumnImg{}).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotOptoDel-->votOptoThumnDel-->Delete", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002211065, err.Error())
		tx.Rollback()
		return false, bcnmafiacommon.E002211065, bcnmafiacommon.E002221064Msg
	}

	// 투표 선택지 파일 삭제
	votOptoFileDel := tx.Where("cart_vot_opto_reg_id = (SELECT cvo.cart_vot_opto_reg_id FROM cart_vot_opto cvo WHERE cvo.cart_vot_opto_no = ?)", pRequest.CartVotOptoNo)
	err = votOptoFileDel.Delete(dbmlmafiacart.CartVotOptoFile{}).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotOptoDel-->votOptoFileDel-->Delete", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221066, err.Error())
		tx.Rollback()
		return false, bcnmafiacommon.E002221066, bcnmafiacommon.E002221064Msg
	}

	// 투표 선택지 파일 썸네일 삭제
	votOptoFileThumnDel := tx.Where("cart_vot_opto_file_reg_id = (SELECT cvof.cart_vot_opto_file_reg_id  FROM cart_vot_opto_file cvof WHERE cvof.cart_vot_opto_reg_id = (SELECT cart_vot_opto_reg_id FROM cart_vot_opto WHERE cart_vot_opto_no = ?))", pRequest.CartVotOptoNo)
	err = votOptoFileThumnDel.Delete(dbmlmafiacart.CartVotOptoFileThumnImg{}).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotOptoDel-->votOptoFileThumnDel-->Delete", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221067, err.Error())
		tx.Rollback()
		return false, bcnmafiacommon.E002221067, bcnmafiacommon.E002221064Msg
	}
	// 투포 선택지 소셜 정보 삭제
	votOptoSocDel := tx.Where("cart_vot_opto_reg_id = (SELECT cvo.cart_vot_opto_reg_id FROM cart_vot_opto cvo WHERE cvo.cart_vot_opto_no = ?)", pRequest.CartVotOptoNo)
	err = votOptoSocDel.Delete(dbmlmafiacart.CartVotOptoSocInfo{}).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotOptoDel-->votOptoSocDel-->Delete", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221068, err.Error())
		tx.Rollback()
		return false, bcnmafiacommon.E002221068, bcnmafiacommon.E002221064Msg
	}

	// 해당 투표 선택지 관련 s3 전체 삭제 (환경구성에따른 선택지번호 하위 단 전체 삭제)
	// 삭제할 URL -- 삭제안됨 일일히 ext까지 삭제해야 삭제가 됨
	pDelUrl := path.Join(bcnmafiamem.FileUploadCartVotImg, pRequest.CartNo, pRequest.CartVotNo, pRequest.CartVotOptoNo)

	rslt, _, _ := utility.DeleteObject(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pDelUrl)
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotOptoDel->DBCartProfImgUrl->AwsS3DeleteFile", rslt)

	// 삭제후 정렬
	// 삭제하기전 선택지 목록 번호 조회
	d1 := db.Select("cart_vot_opto_no").Table("cart_vot_opto").Where("cart_vot_reg_id = (SELECT cv.cart_vot_reg_id FROM cart_vot cv WHERE cv.cart_vot_no = ?)", pRequest.CartVotNo).Order("srt_seq ASC")
	if err := d1.Scan(&CartVotOptoList).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotOptoDel-->newCartVotOptoList-->Scan", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221101, err.Error())
		return false, bcnmafiacommon.E002221101, bcnmafiacommon.E002221064Msg
	}

	// 삭제된 선택지 번호를 제외한 선택지 번호 정렬
	for _, CartVotOpto := range CartVotOptoList {
		if CartVotOpto != pRequest.CartVotOptoNo {
			newCartVotOptoList = append(newCartVotOptoList, CartVotOpto)
		}
	}

	// 남은 선택지 번호를 다시 순서대로 정렬해서 업데이트
	for i, newCartVotOpto := range newCartVotOptoList {
		err = tx.Table("cart_vot_opto").Where("cart_vot_opto_no = ?", newCartVotOpto).Update("srt_seq", 1+i).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotOptoDel-->VotOptoSeq-->Update", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221102, err.Error())
			tx.Rollback()
			return false, bcnmafiacommon.E002221102, bcnmafiacommon.E002221064Msg
		}
	}

	// 투표 선택지 삭제
	votOptoDel := tx.Where("cart_vot_opto_no = ?", pRequest.CartVotOptoNo)
	err = votOptoDel.Delete(dbmlmafiacart.CartVotOpto{}).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotOptoDel-->votOptoDel-->Delete", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221064, err.Error())
		tx.Rollback()
		return false, bcnmafiacommon.E002221064, bcnmafiacommon.E002221064Msg
	}

	tx = tx.Commit()
	if tx.Error != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700003)
		return false, bcnmafiacommon.E000700003, bcnmafiacommon.E000700003Msg
	}

	return true, "", ""
}

// CartVotTmpSaveReg : 카르텔투표임시저장등록
// @Summary :
// @Description :
func CartVotTmpSaveReg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiavtg.CartVotTmpSaveRegReqInfo) (bool, string, string) {
	var (
		cartVotInfo dbmlmafiacart.CartVot

		votOptoNoList []string

		cartVotStCd string // 투표상태코드
		optoCnt     int64  // 선택지갯수
	)

	srvrTime, _ := utility.GetSrvrTime(db)

	// 선택지 갯수 확인
	d3 := db.Select(`
			COUNT(cvo.cart_vot_opto_reg_id) 		
		`).
		Table(`(SELECT cart_vot_reg_id FROM cart_vot WHERE cart_vot_no = ?) AS cv`, pRequest.CartVotNo).
		Joins(`INNER JOIN cart_vot_opto cvo ON cvo.cart_vot_reg_id = cv.cart_vot_reg_id`)
	if err := d3.Find(&optoCnt).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TmpRsvCartVotBaseInfoChg-->cartVotRegId-->Count", err.Error())
		return false, bcnmafiacommon.E002211105, bcnmafiacommon.E002221040Msg
	}

	// 요청대상 카르텔 투표 조회
	d1 := db.Where("cart_vot_no = ?", pRequest.CartVotNo)
	if err := d1.Find(&cartVotInfo).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "TmpRsvCartVotBaseInfoChg-->cartVotRegId-->Find", err.Error())
		return false, bcnmafiacommon.E002211105, bcnmafiacommon.E002221040Msg
	}

	// 요청정보 담아줌
	cartVotStCd = pRequest.CartVotStCd

	// 등록의 경우 투표시작시간에 따라 예약이나 진행으로 변경
	if strings.Compare(cartVotStCd, bcnmafiacart.CartVotStIng) == 0 {

		// 등록의 경우 선택지 갯수가 2개 미만이면 등록 불가
		if optoCnt < 2 {
			return false, bcnmafiacommon.E002221106, bcnmafiacommon.E002221106Msg
		}

		// 투표종료시간이 현재시간보다 전이면 등록 불가
		if cartVotInfo.VotEnddt.Time.Before(srvrTime) {
			return false, bcnmafiacommon.E002211105, bcnmafiacommon.E002221105Msg
		}

		// 투표시작시간이 현재시간보다 뒤면 요청 투표상태코드 예약으로 변경
		if cartVotInfo.VotStrdt.Time.After(srvrTime) {
			cartVotStCd = bcnmafiacart.CartVotStRsv
		}
	}

	// 해당투표의 선택지 목록 조회(순번저장)
	d2 := db.Select("cart_vot_opto_no").Table("cart_vot_opto").Where("cart_vot_reg_id = (SELECT cv.cart_vot_reg_id FROM cart_vot cv WHERE cart_vot_no = ?)", pRequest.CartVotNo)
	err := d2.Scan(&votOptoNoList).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotTmpSaveReg-->votOptoNoList-->Scan", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221091, err.Error())
		return false, bcnmafiacommon.E002221091, bcnmafiacommon.E002221072Msg
	}

	// 트랜잭션 Start
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	for _, reqOptoSeq := range pRequest.CartVotOptoSeqList {
		for _, OptoNo := range votOptoNoList {
			if strings.Compare(reqOptoSeq.CartVotOptoNo, OptoNo) == 0 {
				err = tx.Table("cart_vot_opto").Where("cart_vot_opto_no = ?", reqOptoSeq.CartVotOptoNo).Update("srt_seq", reqOptoSeq.SrtSeq).Error
				if err != nil {
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotTmpSaveReg-->VotOptoSeqChg-->Update", err.Error())
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221092, err.Error())
					tx.Rollback()
					return false, bcnmafiacommon.E002221092, bcnmafiacommon.E002221069Msg
				}
			}
		}
	}

	// 투표 상태 업데이트
	err = tx.Table("cart_vot").Where(`cart_vot_no = ?`, pRequest.CartVotNo).Update("cart_vot_st_cd", cartVotStCd).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotTmpSaveReg-->cartVotStCd-->Update", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221069, err.Error())
		tx.Rollback()
		return false, bcnmafiacommon.E002221069, bcnmafiacommon.E002221069Msg
	}

	tx = tx.Commit()
	if tx.Error != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700003)
		return false, bcnmafiacommon.E000700003, bcnmafiacommon.E000700003Msg
	}

	return true, "", ""
}

// CartVotMgntPrgrListInq : 카르텔투표관리진행목록조회
// @Summary :
// @Description :
func CartVotMgntPrgrListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, pRequest *bmlmafiavtg.CartVotMgntPrgrListReq) (bool, string, string, bmlmafiavtg.CartVotMgntPrgrListReply) {
	var (
		resp bmlmafiavtg.CartVotMgntPrgrListReply
	)

	srvrTime, _ := utility.GetSrvrTime(db)

	// 로그인한 회원의 권한체크
	res, err := cartAdminAuthInfo(db, pRequest.CartNo, pMmbInfo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotMgntPrgrListInq-->cartAdminAuthInfo-->loginMmbAuth authMmbNo : ", pMmbInfo.MmbNo, err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221001, err.Error())
		return false, bcnmafiacommon.E002221001, bcnmafiacommon.E002221072Msg, resp
	}

	// 투표게시판권한 체크
	votBrdAuthYn, err := votBrdAuthCheck(db, res.CartMmbDvCd, res.CartRegId, pRequest.CartVotBrdNo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotMgntPrgrListInq-->votBrdAuthCheck", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700041, err.Error())
		return false, bcnmafiacommon.E002221012, bcnmafiacommon.E002221072Msg, resp
	}

	if strings.Compare(votBrdAuthYn, "Y") != 0 {
		return false, bcnmafiacommon.E002221012, bcnmafiacommon.E002221013Msg, resp
	}

	// 카르텔 투표 관리 진행 목록 조회
	d1 := db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), "cv.vot_strdt ASC")).
		Select(`
			cv.cart_vot_no AS cart_vot_no,
			cv.cart_vot_st_cd AS cart_vot_st_cd,
			cc1.com_cd_nm AS cart_vot_st_cd_nm,
			cv.vot_title AS vot_title,
			DATE_FORMAT(cv.vot_strdt, '%Y-%m-%d %H:%i:%s') AS vot_strdt,
			DATE_FORMAT(cv.vot_enddt, '%Y-%m-%d %H:%i:%s') AS vot_enddt,
			cv.vot_ptcn_cnt AS vot_ptcn_cnt
		`).
		Table("(SELECT cart_vot_brd_reg_id FROM cart_vot_brd WHERE cart_vot_brd_no = ? AND cart_reg_id = (SELECT c.cart_reg_id FROM cart c WHERE c.cart_no = ?)) cvb", pRequest.CartVotBrdNo, pRequest.CartNo).
		Joins("INNER JOIN cart_vot cv ON cv.cart_vot_brd_reg_id = cvb.cart_vot_brd_reg_id").
		Joins(`INNER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'CA037' AND use_yn = 'Y') cc1 ON cc1.com_cd = cv.cart_vot_st_cd`).
		Where("? BETWEEN cv.vot_strdt AND cv.vot_enddt AND cv.cart_vot_st_cd = ?", srvrTime, bcnmafiacart.CartVotStIng)
	err = d1.Scan(&resp.CartVotList).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotMgntPrgrListInq-->CartVotList-->Scan", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221072, err.Error())
		return false, bcnmafiacommon.E002221072, bcnmafiacommon.E002221072Msg, resp
	}

	var cartVotMgntPrgrList []bmlmafiavtg.CartVotList

	// 투표 마다 이미지 조회
	for _, cartVot := range resp.CartVotList {
		// 투표  원본 이미지 조회
		d2 := db.Select(`
			cvti.file_logic_path AS vot_org_img_url
				`).
			Table("cart_vot_thumn_img cvti").
			Where("cvti.cart_vot_reg_id = (SELECT cv.cart_vot_reg_id FROM cart_vot cv WHERE cv.cart_vot_no = ?) AND cvti.img_resol_cd = ?", cartVot.CartVotNo, bcnmafiacart.ImgSize1)
		err = d2.Find(&cartVot.VotOrgImg).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotMgntPrgrListInq-->VotOrgImg-->Find", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221073, err.Error())
			return false, bcnmafiacommon.E002221073, bcnmafiacommon.E002221072Msg, resp
		}
		cartVot.VotOrgImg.ImgResolCd = bcnmafiacart.ImgSize1
		cartVot.ChgPosbYn = "Y"

		// 앱용 이미지
		if pWebAppTokenInfo.TokenCntnDvCd == bcnmafiamem.CntnDvApp || pWebAppTokenInfo.TokenCntnDvCd == bcnmafiamem.CntnDvMblWeb {
			d3 := db.Select(`
			cvti.reg_seq AS vot_thumn_img_idx,
			cvti.file_logic_path AS vot_thumn_img_url
				`).
				Table("cart_vot_thumn_img cvti").
				Where("cvti.cart_vot_reg_id = (SELECT cv.cart_vot_reg_id FROM cart_vot cv WHERE cv.cart_vot_no = ?) AND cvti.img_resol_cd = ?", cartVot.CartVotNo, bcnmafiacart.ImgSize335)
			err = d3.Scan(&cartVot.VotThumnImg.VotThumnImgPatList).Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotMgntPrgrListInq-->CntnApp(MblWeb)-->Scan", err.Error())
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221074, err.Error())
				return false, bcnmafiacommon.E002221074, bcnmafiacommon.E002221072Msg, resp
			}
			cartVot.VotThumnImg.ImgResolCd = bcnmafiacart.ImgSize375
			cartVot.VotThumnImg.ImgPatCnt = d2.RowsAffected

			// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
			if cartVot.VotThumnImg.VotThumnImgPatList == nil {
				cartVot.VotThumnImg.VotThumnImgPatList = make([]bmlmafiavtg.VotThumnImgPatList, 0)
			}
		}

		// 웹용 이미지 --- 아직 이미지 사이즈 정해지지 않음
		if pWebAppTokenInfo.TokenCntnDvCd == bcnmafiamem.CntnDvWeb {
			d4 := db.Select(`
			cvti.reg_seq AS vot_thumn_img_idx,
			cvti.file_logic_path AS vot_thumn_img_url
				`).
				Table("cart_vot_thumn_img cvti").
				Where("cvti.cart_vot_reg_id = (SELECT cv.cart_vot_reg_id FROM cart_vot cv WHERE cv.cart_vot_no = ?) AND cvti.img_resol_cd = ?", cartVot.CartVotNo, bcnmafiacart.ImgSize600)
			err = d4.Scan(&cartVot.VotThumnImg.VotThumnImgPatList).Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotMgntPrgrListInq-->CntnWeb-->Scan", err.Error())
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002211075, err.Error())
				return false, bcnmafiacommon.E002211075, bcnmafiacommon.E002221072Msg, resp
			}
			cartVot.VotThumnImg.ImgResolCd = ""
			cartVot.VotThumnImg.ImgPatCnt = d4.RowsAffected

			// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
			if cartVot.VotThumnImg.VotThumnImgPatList == nil {
				cartVot.VotThumnImg.VotThumnImgPatList = make([]bmlmafiavtg.VotThumnImgPatList, 0)
			}
		}
		cartVotMgntPrgrList = append(cartVotMgntPrgrList, cartVot)
	}
	resp.CartVotList = cartVotMgntPrgrList

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.CartVotList == nil {
		resp.CartVotList = make([]bmlmafiavtg.CartVotList, 0)
	}

	return true, "", "", resp
}

// CartVotMgntRsvListInq : 카르텔투표관리예약목록조회
// @Summary :
// @Description :
func CartVotMgntRsvListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, pRequest *bmlmafiavtg.CartVotMgntRsvListReq) (bool, string, string, bmlmafiavtg.CartVotMgntRsvListReply) {
	var (
		resp bmlmafiavtg.CartVotMgntRsvListReply
	)

	srvrTime, _ := utility.GetSrvrTime(db)

	// 로그인한 회원의 권한체크
	res, err := cartAdminAuthInfo(db, pRequest.CartNo, pMmbInfo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotMgntRsvListInq-->cartAdminAuthInfo-->loginMmbAuth authMmbNo : ", pMmbInfo.MmbNo, err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221001, err.Error())
		return false, bcnmafiacommon.E002221001, bcnmafiacommon.E002221076Msg, resp
	}

	// 투표게시판권한 체크
	votBrdAuthYn, err := votBrdAuthCheck(db, res.CartMmbDvCd, res.CartRegId, pRequest.CartVotBrdNo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotMgntRsvListInq-->votBrdAuthCheck", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700041, err.Error())
		return false, bcnmafiacommon.E002221012, bcnmafiacommon.E002221076Msg, resp
	}

	if strings.Compare(votBrdAuthYn, "Y") != 0 {
		return false, bcnmafiacommon.E002221012, bcnmafiacommon.E002221013Msg, resp
	}

	// 예약 카르텔 투표 목록 조회
	d1 := db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), "cv.vot_strdt ASC")).
		Raw(`
			SELECT
			cv.cart_vot_no AS cart_vot_no,
			cv.cart_vot_st_cd AS cart_vot_st_cd,
			cc1.com_cd_nm AS cart_vot_st_cd_nm,
			cv.vot_title AS vot_title,
			DATE_FORMAT(cv.vot_strdt, '%Y-%m-%d %H:%i:%s') AS vot_strdt,
			DATE_FORMAT(cv.vot_enddt, '%Y-%m-%d %H:%i:%s') AS vot_enddt,
			cv.vot_ptcn_cnt AS vot_ptcn_cnt,
			CASE WHEN DATE_SUB(cv.vot_strdt, INTERVAL 1 HOUR) <= ? THEN 'N' ELSE 'Y' END AS chg_posb_yn
			FROM	
			(SELECT cart_vot_brd_reg_id FROM cart_vot_brd WHERE cart_vot_brd_no = ? AND cart_reg_id = (SELECT c.cart_reg_id FROM cart c WHERE c.cart_no = ?)) cvb
			INNER JOIN cart_vot cv ON cv.cart_vot_brd_reg_id = cvb.cart_vot_brd_reg_id
			INNER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'CA037' AND use_yn = 'Y') cc1 ON cc1.com_cd = cv.cart_vot_st_cd
			WHERE cv.cart_vot_st_cd = ?
			`, srvrTime, pRequest.CartVotBrdNo, pRequest.CartNo, bcnmafiacart.CartVotStRsv)

	err = d1.Scan(&resp.CartVotList).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotMgntRsvListInq-->CartVotList-->Scan", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221076, err.Error())
		return false, bcnmafiacommon.E002221076, bcnmafiacommon.E002221076Msg, resp
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.CartVotList == nil {
		resp.CartVotList = make([]bmlmafiavtg.CartVotList, 0)
	}

	var cartVotMgntRsvList []bmlmafiavtg.CartVotList

	// 투표 마다 이미지 조회
	for _, cartVot := range resp.CartVotList {
		// 투표  원본 이미지 조회
		d2 := db.Select(`
			cvti.file_logic_path AS vot_org_img_url
				`).
			Table("cart_vot_thumn_img cvti").
			Joins("INNER JOIN cart_vot cv ON cv.cart_vot_reg_id = cvti.cart_vot_reg_id").
			Where("cvti.cart_vot_reg_id = (SELECT cv.cart_vot_reg_id FROM cart_vot cv WHERE cv.cart_vot_no = ?) AND cvti.img_resol_cd = ?", cartVot.CartVotNo, bcnmafiacart.ImgSize1)
		err = d2.Find(&cartVot.VotOrgImg).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotMgntRsvListInq-->VotOrgImg-->Find", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221077, err.Error())
			return false, bcnmafiacommon.E002221077, bcnmafiacommon.E002221076Msg, resp
		}
		cartVot.VotOrgImg.ImgResolCd = bcnmafiacart.ImgSize1

		// 앱용 이미지
		if pWebAppTokenInfo.TokenCntnDvCd == bcnmafiamem.CntnDvApp || pWebAppTokenInfo.TokenCntnDvCd == bcnmafiamem.CntnDvMblWeb {
			d3 := db.Select(`
			cvti.reg_seq AS vot_thumn_img_idx,
			cvti.file_logic_path AS vot_thumn_img_url
				`).
				Table("cart_vot_thumn_img cvti").
				Joins("INNER JOIN cart_vot cv ON cv.cart_vot_reg_id = cvti.cart_vot_reg_id").
				Where("cvti.cart_vot_reg_id = (SELECT cv.cart_vot_reg_id FROM cart_vot cv WHERE cv.cart_vot_no = ?) AND cvti.img_resol_cd = ?", cartVot.CartVotNo, bcnmafiacart.ImgSize335)
			err = d3.Scan(&cartVot.VotThumnImg.VotThumnImgPatList).Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotMgntRsvListInq-->CntnApp(MblWeb)-->Scan", err.Error())
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221078, err.Error())
				return false, bcnmafiacommon.E002221078, bcnmafiacommon.E002221076Msg, resp
			}
			cartVot.VotThumnImg.ImgResolCd = bcnmafiacart.ImgSize375

			// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
			if cartVot.VotThumnImg.VotThumnImgPatList == nil {
				cartVot.VotThumnImg.VotThumnImgPatList = make([]bmlmafiavtg.VotThumnImgPatList, 0)
			}
		}

		// 웹용 이미지 --- 아직 이미지 사이즈 정해지지 않음
		if pWebAppTokenInfo.TokenCntnDvCd == bcnmafiamem.CntnDvWeb {
			d4 := db.Select(`
			cvti.reg_seq AS vot_thumn_img_idx,
			cvti.file_logic_path AS vot_thumn_img_url
				`).
				Table("cart_vot_thumn_img cvti").
				Joins("INNER JOIN cart_vot cv ON cv.cart_vot_reg_id = cvti.cart_vot_reg_id").
				Where("cvti.cart_vot_reg_id = (SELECT cv.cart_vot_reg_id FROM cart_vot cv WHERE cv.cart_vot_no = ?) AND cvti.img_resol_cd = ?", cartVot.CartVotNo, bcnmafiacart.ImgSize600)
			err = d4.Scan(&cartVot.VotThumnImg.VotThumnImgPatList).Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotMgntRsvListInq-->CntnWeb-->Scan", err.Error())
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221079, err.Error())
				return false, bcnmafiacommon.E002221079, bcnmafiacommon.E002221076Msg, resp
			}
			cartVot.VotThumnImg.ImgResolCd = ""
			cartVot.VotThumnImg.ImgPatCnt = d4.RowsAffected

			// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
			if cartVot.VotThumnImg.VotThumnImgPatList == nil {
				cartVot.VotThumnImg.VotThumnImgPatList = make([]bmlmafiavtg.VotThumnImgPatList, 0)
			}
		}
		cartVotMgntRsvList = append(cartVotMgntRsvList, cartVot)
	}
	resp.CartVotList = cartVotMgntRsvList

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.CartVotList == nil {
		resp.CartVotList = make([]bmlmafiavtg.CartVotList, 0)
	}

	return true, "", "", resp
}

// CartVotMgntEndListInq : 카르텔투표관리종료목록조회
// @Summary :
// @Description :
func CartVotMgntEndListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, pRequest *bmlmafiavtg.CartVotMgntEndListReq) (bool, string, string, bmlmafiavtg.CartVotMgntEndListReply) {
	var (
		resp bmlmafiavtg.CartVotMgntEndListReply
	)

	// 로그인한 회원의 권한체크
	res, err := cartAdminAuthInfo(db, pRequest.CartNo, pMmbInfo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotMgntEndListInq-->cartAdminAuthInfo-->loginMmbAuth authMmbNo : ", pMmbInfo.MmbNo, err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221001, err.Error())
		return false, bcnmafiacommon.E002221001, bcnmafiacommon.E002221080Msg, resp
	}

	// 투표게시판권한 체크
	votBrdAuthYn, err := votBrdAuthCheck(db, res.CartMmbDvCd, res.CartRegId, pRequest.CartVotBrdNo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotMgntEndListInq-->votBrdAuthYn", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700041, err.Error())
		return false, bcnmafiacommon.E002221012, bcnmafiacommon.E002221080Msg, resp
	}

	if strings.Compare(votBrdAuthYn, "Y") != 0 {
		return false, bcnmafiacommon.E002221012, bcnmafiacommon.E002221013Msg, resp
	}

	// 종료 카르텔 투표 목록 조회
	d1 := db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), "cv.vot_enddt DESC")).
		Select(`
			cv.cart_vot_no AS cart_vot_no,
			cv.cart_vot_st_cd AS cart_vot_st_cd,
			cc1.com_cd_nm AS cart_vot_st_cd_nm,
			cv.vot_title AS vot_title,
			DATE_FORMAT(cv.vot_strdt, '%Y-%m-%d %H:%i:%s') AS vot_strdt,
			DATE_FORMAT(cv.vot_enddt, '%Y-%m-%d %H:%i:%s') AS vot_enddt,
			cv.vot_ptcn_cnt AS vot_ptcn_cnt
		`).
		Table("(SELECT cart_vot_brd_reg_id FROM cart_vot_brd WHERE cart_vot_brd_no = ? AND cart_reg_id = (SELECT c.cart_reg_id FROM cart c WHERE c.cart_no = ?)) cvb", pRequest.CartVotBrdNo, pRequest.CartNo).
		Joins("INNER JOIN cart_vot cv ON cv.cart_vot_brd_reg_id = cvb.cart_vot_brd_reg_id").
		Joins(`INNER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'CA037' AND use_yn = 'Y') cc1 ON cc1.com_cd = cv.cart_vot_st_cd`).
		Where("cv.cart_vot_st_cd IN(?, ?)", bcnmafiacart.CartVotStHidden, bcnmafiacart.CartVotStEnd)
	err = d1.Scan(&resp.CartVotList).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotMgntEndListInq-->CartVotList-->Find", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221080, err.Error())
		return false, bcnmafiacommon.E002221080, bcnmafiacommon.E002221080Msg, resp
	}

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.CartVotList == nil {
		resp.CartVotList = make([]bmlmafiavtg.CartVotList, 0)
	}

	var cartVotMgntEndList []bmlmafiavtg.CartVotList

	// 투표 마다 이미지 조회
	for _, cartVot := range resp.CartVotList {
		// 투표  원본 이미지 조회
		d2 := db.Select(`
			cvti.file_logic_path AS vot_org_img_url
				`).
			Table("cart_vot_thumn_img cvti").
			Joins("INNER JOIN cart_vot cv ON cv.cart_vot_reg_id = cvti.cart_vot_reg_id").
			Where("cvti.cart_vot_reg_id = (SELECT cv.cart_vot_reg_id FROM cart_vot cv WHERE cv.cart_vot_no = ?) AND cvti.img_resol_cd = ?", cartVot.CartVotNo, bcnmafiacart.ImgSize1)
		err = d2.Find(&cartVot.VotOrgImg).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotMgntEndListInq-->VotOrgImg-->Find", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221081, err.Error())
			return false, bcnmafiacommon.E002221081, bcnmafiacommon.E002221080Msg, resp
		}
		cartVot.VotOrgImg.ImgResolCd = bcnmafiacart.ImgSize1
		cartVot.ChgPosbYn = "N"

		// 앱용 이미지
		if pWebAppTokenInfo.TokenCntnDvCd == bcnmafiamem.CntnDvApp || pWebAppTokenInfo.TokenCntnDvCd == bcnmafiamem.CntnDvMblWeb {
			d3 := db.Select(`
			cvti.reg_seq AS vot_thumn_img_idx,
			cvti.file_logic_path AS vot_thumn_img_url
				`).
				Table("cart_vot_thumn_img cvti").
				Joins("INNER JOIN cart_vot cv ON cv.cart_vot_reg_id = cvti.cart_vot_reg_id").
				Where("cvti.cart_vot_reg_id = (SELECT cv.cart_vot_reg_id FROM cart_vot cv WHERE cv.cart_vot_no = ?) AND cvti.img_resol_cd = ?", cartVot.CartVotNo, bcnmafiacart.ImgSize335)
			err = d3.Scan(&cartVot.VotThumnImg.VotThumnImgPatList).Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotMgntEndListInq-->CntnApp(MblWeb)-->Scan", err.Error())
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221082, err.Error())
				return false, bcnmafiacommon.E002221082, bcnmafiacommon.E002221080Msg, resp
			}
			cartVot.VotThumnImg.ImgResolCd = bcnmafiacart.ImgSize375
			cartVot.VotThumnImg.ImgPatCnt = d2.RowsAffected

			// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
			if cartVot.VotThumnImg.VotThumnImgPatList == nil {
				cartVot.VotThumnImg.VotThumnImgPatList = make([]bmlmafiavtg.VotThumnImgPatList, 0)
			}
		}

		// 웹용 이미지 --- 아직 이미지 사이즈 정해지지 않음
		if pWebAppTokenInfo.TokenCntnDvCd == bcnmafiamem.CntnDvWeb {
			d4 := db.Select(`
			cvti.reg_seq AS vot_thumn_img_idx,
			cvti.file_logic_path AS vot_thumn_img_url
				`).
				Table("cart_vot_thumn_img cvti").
				Joins("INNER JOIN cart_vot cv ON cv.cart_vot_reg_id = cvti.cart_vot_reg_id").
				Where("cvti.cart_vot_reg_id = (SELECT cv.cart_vot_reg_id FROM cart_vot cv WHERE cv.cart_vot_no = ?) AND cvti.img_resol_cd = ?", cartVot.CartVotNo, bcnmafiacart.ImgSize600)
			err = d4.Scan(&cartVot.VotThumnImg.VotThumnImgPatList).Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotMgntEndListInq-->CntnWeb-->Scan", err.Error())
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221083, err.Error())
				return false, bcnmafiacommon.E002221083, bcnmafiacommon.E002221080Msg, resp
			}
			cartVot.VotThumnImg.ImgResolCd = ""
			cartVot.VotThumnImg.ImgPatCnt = d4.RowsAffected

			// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
			if cartVot.VotThumnImg.VotThumnImgPatList == nil {
				cartVot.VotThumnImg.VotThumnImgPatList = make([]bmlmafiavtg.VotThumnImgPatList, 0)
			}
		}
		cartVotMgntEndList = append(cartVotMgntEndList, cartVot)
	}
	resp.CartVotList = cartVotMgntEndList

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.CartVotList == nil {
		resp.CartVotList = make([]bmlmafiavtg.CartVotList, 0)
	}

	return true, "", "", resp
}

// CartVotMgntTmpListInq : 카르텔투표관리임시목록조회
// @Summary :
// @Description :
func CartVotMgntTmpListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, pRequest *bmlmafiavtg.CartVotMgntTmpListReq) (bool, string, string, bmlmafiavtg.CartVotMgntTmpListReply) {
	var (
		resp bmlmafiavtg.CartVotMgntTmpListReply
	)

	// 로그인한 회원의 권한체크
	res, err := cartAdminAuthInfo(db, pRequest.CartNo, pMmbInfo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotMgntTmpListInq-->cartAdminAuthInfo-->loginMmbAuth authMmbNo : ", pMmbInfo.MmbNo, err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221001, err.Error())
		return false, bcnmafiacommon.E002221001, bcnmafiacommon.E002221084Msg, resp
	}

	// 투표게시판권한 체크
	votBrdAuthYn, err := votBrdAuthCheck(db, res.CartMmbDvCd, res.CartRegId, pRequest.CartVotBrdNo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotMgntTmpListInq-->votBrdAuthYn", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E000700041, err.Error())
		return false, bcnmafiacommon.E002221012, bcnmafiacommon.E002221084Msg, resp
	}

	if strings.Compare(votBrdAuthYn, "Y") != 0 {
		return false, bcnmafiacommon.E002221012, bcnmafiacommon.E002221013Msg, resp
	}

	// 임시예약 카르텔 투표 목록 조회
	d1 := db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), "cv.vot_strdt ASC")).
		Select(`
			cv.cart_vot_no AS cart_vot_no,
			cv.cart_vot_st_cd AS cart_vot_st_cd,
			cc1.com_cd_nm AS cart_vot_st_cd_nm,
			cv.vot_title AS vot_title,
			DATE_FORMAT(cv.vot_strdt, '%Y-%m-%d %H:%i:%s') AS vot_strdt,
			DATE_FORMAT(cv.vot_enddt, '%Y-%m-%d %H:%i:%s') AS vot_enddt,
			cv.vot_ptcn_cnt AS vot_ptcn_cnt
		`).
		Table("(SELECT cart_vot_brd_reg_id FROM cart_vot_brd WHERE cart_vot_brd_no = ? AND cart_reg_id = (SELECT c.cart_reg_id FROM cart c WHERE c.cart_no = ?)) cvb", pRequest.CartVotBrdNo, pRequest.CartNo).
		Joins("INNER JOIN cart_vot cv ON cv.cart_vot_brd_reg_id = cvb.cart_vot_brd_reg_id").
		Joins(`INNER JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'CA037' AND use_yn = 'Y') cc1 ON cc1.com_cd = cv.cart_vot_st_cd`).
		Where("cv.cart_vot_st_cd = ?", bcnmafiacart.CartVotStTmpSv)
	err = d1.Scan(&resp.CartVotList).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotMgntTmpListInq-->CartVotList-->Find", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221084, err.Error())
		return false, bcnmafiacommon.E002221084, bcnmafiacommon.E002221084Msg, resp
	}

	var cartVotMgntTmpList []bmlmafiavtg.CartVotList

	// 투표 마다 이미지 조회
	for _, cartVot := range resp.CartVotList {
		// 투표  원본 이미지 조회
		d2 := db.Select(`
			cvti.file_logic_path AS vot_org_img_url
				`).
			Table("cart_vot_thumn_img cvti").
			Where("cvti.cart_vot_reg_id = (SELECT cv.cart_vot_reg_id FROM cart_vot cv WHERE cv.cart_vot_no = ?) AND cvti.img_resol_cd = ?", cartVot.CartVotNo, bcnmafiacart.ImgSize1)
		err = d2.Find(&cartVot.VotOrgImg).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotMgntTmpListInq-->VotOrgImg-->Find", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002211085, err.Error())
			return false, bcnmafiacommon.E002211085, bcnmafiacommon.E002221084Msg, resp
		}
		cartVot.VotOrgImg.ImgResolCd = bcnmafiacart.ImgSize1
		cartVot.ChgPosbYn = "Y"

		// 앱용 이미지
		if pWebAppTokenInfo.TokenCntnDvCd == bcnmafiamem.CntnDvApp || pWebAppTokenInfo.TokenCntnDvCd == bcnmafiamem.CntnDvMblWeb {
			d3 := db.Select(`
			cvti.reg_seq AS vot_thumn_img_idx,
			cvti.file_logic_path AS vot_thumn_img_url
				`).
				Table("cart_vot_thumn_img cvti").
				Where("cvti.cart_vot_reg_id = (SELECT cv.cart_vot_reg_id FROM cart_vot cv WHERE cv.cart_vot_no = ?) AND cvti.img_resol_cd = ?", cartVot.CartVotNo, bcnmafiacart.ImgSize335)
			err = d3.Scan(&cartVot.VotThumnImg.VotThumnImgPatList).Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotMgntTmpListInq-->CntnApp(MblWeb)-->Scan", err.Error())
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221086, err.Error())
				return false, bcnmafiacommon.E002221086, bcnmafiacommon.E002221084Msg, resp
			}
			cartVot.VotThumnImg.ImgResolCd = bcnmafiacart.ImgSize375
			cartVot.VotThumnImg.ImgPatCnt = d2.RowsAffected

			// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
			if cartVot.VotThumnImg.VotThumnImgPatList == nil {
				cartVot.VotThumnImg.VotThumnImgPatList = make([]bmlmafiavtg.VotThumnImgPatList, 0)
			}
		}

		// 웹용 이미지 --- 아직 이미지 사이즈 정해지지 않음
		if pWebAppTokenInfo.TokenCntnDvCd == bcnmafiamem.CntnDvWeb {
			d4 := db.Select(`
			cvti.reg_seq AS vot_thumn_img_idx,
			cvti.file_logic_path AS vot_thumn_img_url
				`).
				Table("cart_vot_thumn_img cvti").
				Where("cvti.cart_vot_reg_id = (SELECT cv.cart_vot_reg_id FROM cart_vot cv WHERE cv.cart_vot_no = ?) AND cvti.img_resol_cd = ?", cartVot.CartVotNo, bcnmafiacart.ImgSize600)
			err = d4.Scan(&cartVot.VotThumnImg.VotThumnImgPatList).Error
			if err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotMgntTmpListInq-->CntnWeb-->Scan", err.Error())
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221087, err.Error())
				return false, bcnmafiacommon.E002221087, bcnmafiacommon.E002221084Msg, resp
			}
			cartVot.VotThumnImg.ImgResolCd = ""
			cartVot.VotThumnImg.ImgPatCnt = d4.RowsAffected

			// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
			if cartVot.VotThumnImg.VotThumnImgPatList == nil {
				cartVot.VotThumnImg.VotThumnImgPatList = make([]bmlmafiavtg.VotThumnImgPatList, 0)
			}
		}
		cartVotMgntTmpList = append(cartVotMgntTmpList, cartVot)
	}
	resp.CartVotList = cartVotMgntTmpList

	// 데이터가 없을 때 null이 반환되는 것을 방지하기 위한 코드
	if resp.CartVotList == nil {
		resp.CartVotList = make([]bmlmafiavtg.CartVotList, 0)
	}

	return true, "", "", resp
}

// CartVotEnd : 카르텔투표종료
// @Summary :
// @Description :
func CartVotEnd(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiavtg.CartVotEndReqInfo) (bool, string, string) {

	var (
		pushMsgData      bmlmafiacommon.PushMsgAL00100017
		pushMsgTrmsInfos []bmlmafiacommon.MsgTrmsInfo

		cartVotInfo bmlmafiavtg.CartVotInfo
	)

	srvrTime, _ := utility.GetSrvrTime(db)

	// votBrdAuthYn, err := votBrdAuthCheck(db, pMmbInfo, pRequest.CartNo, pRequest.CartVotBrdNo)
	//
	// if strings.Compare(votBrdAuthYn, "Y") != 0 {
	//	//utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpPlanSscrpMmbListInq-->TotSscrpMmbCnt-->Count", err.Error())
	//	//utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001700001, err.Error())
	//	return false, bcnmafiacommon.E001700001, bcnmafiacommon.E001700002Msg, resp
	// }

	// 트랜잭션 Start
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 카르텔 투표 종료 업데이트
	d1 := tx.Table("cart_vot").Where("cart_vot_no = ?", pRequest.CartVotNo)
	err := d1.Updates(map[string]interface{}{
		"cart_vot_st_cd": bcnmafiacart.CartVotStEnd,
		"moddt":          srvrTime,
		"modifr":         pMmbInfo.MmbRegId,
	}).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotEnd-->cartVotEnddt->Update", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221088, err.Error())
		tx.Rollback()
		return false, bcnmafiacommon.E002221088, bcnmafiacommon.E002221088Msg
	}

	tx = tx.Commit()
	if tx.Error != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221010)
		return false, bcnmafiacommon.E002221010, bcnmafiacommon.E002221088Msg
	}

	// 카르텔명, 투표제목 조회
	d2 := db.Select(`
			c.cart_nm,
			cv.vot_title
		`).
		Table("(SELECT cart_reg_id, cart_nm FROM cart WHERE cart_no = ?) c", pRequest.CartNo).
		Joins("INNER JOIN cart_vot_brd cvb ON cvb.cart_reg_id = c.cart_reg_id").
		Joins("INNER JOIN cart_vot cv ON cv.cart_vot_brd_reg_id = cvb.cart_vot_brd_reg_id").
		Where("cv.cart_vot_no = ?", pRequest.CartVotNo)
	err = d2.Find(&cartVotInfo).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotMgntTmpListInq-->VotOrgImg-->Find", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002211085, err.Error())
		return false, bcnmafiacommon.E002211085, bcnmafiacommon.E002221088Msg
	}

	// 투표 참여자 조회
	d3 := db.Select(`
			receiver_mi.mmb_reg_id 	MmbRegId,
			? 	SndgMmbRegId,
			receiver_md.push_id   PushId
		`, pMmbInfo.MmbRegId).
		Table(`(SELECT cart_vot_reg_id FROM cart_vot WHERE cart_vot_no = ?) cv`, pRequest.CartVotNo).
		Joins("INNER JOIN mmb_cart_vot_ptcn_info mcvpi ON mcvpi.cart_vot_reg_id = cv.cart_vot_reg_id").
		Joins("INNER JOIN (SELECT * FROM mmb_info WHERE mmb_st_cd = ?) receiver_mi ON receiver_mi.mmb_reg_id = mcvpi.mmb_reg_id", bcnmafiamem.StepAllCompl).
		Joins("LEFT OUTER JOIN (SELECT * FROM mmb_dvic WHERE dvic_st_cd = ?) receiver_md ON receiver_md.mmb_reg_id = receiver_mi.mmb_reg_id", bcnmafiamem.DvicStUsing)
	err = d3.Scan(&pushMsgTrmsInfos).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotEnd-->pushMsgTrmsInfos-->Scan", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002211085, err.Error())
		return false, bcnmafiacommon.E002211085, bcnmafiacommon.E002221088Msg
	}

	// 알림 : 트랜잭션에 영향 없이 수행됨. 누락된 알림 무시
	pushMsgData.CartNm = cartVotInfo.CartNm
	pushMsgData.CartNo = pRequest.CartNo
	pushMsgData.VotTitle = cartVotInfo.VotTitle
	pushMsgData.VotBrdNo = pRequest.CartVotBrdNo
	pushMsgData.VotNo = pRequest.CartVotNo

	resultFlag, errMsg, pushMsgReqInfo := utility.ConvertStructToMap(pushMsgData)
	if !resultFlag {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartVotEnd --> ConvertStructToMap(pushMsgData)", errMsg)
	}

	// Push 발송
	resultFlag, errCd, errMsg := utility.MsgMassTrms(db, bcnmafiacart.NotcTyCdCartVotEnd, pushMsgTrmsInfos, pushMsgReqInfo)
	if !resultFlag {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartVotEnd --> MsgMassTrms", errCd, errMsg)
	}

	return true, "", ""
}

// CartVotDel : 카르텔투표삭제
// @Summary :
// @Description :
func CartVotDel(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiavtg.CartVotDelReqInfo) (bool, string, string) {

	var cartVotStCd string // 투표상태코드

	srvrTime, _ := utility.GetSrvrTime(db)

	// 트랜잭션 Start
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 해당 투표의 종료 여부 및 상태 확인
	d2 := db.Select(`
			cart_vot_st_cd
				`).
		Table("cart_vot").
		Where("cart_vot_no = ?", pRequest.CartVotNo)
	err := d2.Find(&cartVotStCd).Error
	if err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotDel-->cartVotStCd-->Find", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221100, err.Error())
		return false, bcnmafiacommon.E002221100, bcnmafiacommon.E002221099Msg
	}

	// 임시저장, 예약이 아니면 삭제 불가
	if !(strings.Compare(cartVotStCd, bcnmafiacart.CartVotStTmpSv) == 0 || strings.Compare(cartVotStCd, bcnmafiacart.CartVotStRsv) == 0) {
		return false, bcnmafiacommon.E002221107, bcnmafiacommon.E002221107Msg
	}

	// 카르텔 투표 삭제
	d1 := tx.Table("cart_vot").Where("cart_vot_no = ?", pRequest.CartVotNo)
	err = d1.Updates(map[string]interface{}{
		"cart_vot_st_cd": bcnmafiacart.CartVotStDelete,
		"moddt":          srvrTime,
		"modifr":         pMmbInfo.MmbRegId,
	}).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotDel-->votStCd-->Update", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221089, err.Error())
		tx.Rollback()
		return false, bcnmafiacommon.E002221089, bcnmafiacommon.E002221089Msg
	}

	tx = tx.Commit()
	if tx.Error != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221010)
		return false, bcnmafiacommon.E002221010, bcnmafiacommon.E002221089Msg
	}

	return true, "", ""
}

// CartVotXpsHidSettp : 카르텔투표노출숨김설정
// @Summary :
// @Description :
func CartVotXpsHidSettp(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiavtg.CartVotXpsHidSettpReqInfo) (bool, string, string) {

	var cartVotStCd string

	srvrTime, _ := utility.GetSrvrTime(db)

	// 트랜잭션 Start
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 해당 투표의 종료 여부 및 상태 확인
	d1 := db.Select(`
			cart_vot_st_cd
				`).
		Table("cart_vot").
		Where("cart_vot_no = ?", pRequest.CartVotNo)
	err := d1.Find(&cartVotStCd).Error
	if err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotXpsHidSettp-->cartVotStCd-->Find", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221100, err.Error())
		return false, bcnmafiacommon.E002221100, bcnmafiacommon.E002221099Msg
	}

	// 요청이 숨김일때
	if strings.Compare(pRequest.CartVotStCd, bcnmafiacart.CartVotStHidden) == 0 {

		// 종료상태가 아닌 투표는 숨김 처리 불가능
		if !(strings.Compare(cartVotStCd, bcnmafiacart.CartVotStEnd) == 0) {
			tx.Rollback()
			return false, bcnmafiacommon.E002221096, bcnmafiacommon.E002221096Msg
		}

		// 카르텔 투표 노출 숨김 설정
		d2 := tx.Table("cart_vot").Where("cart_vot_no = ?", pRequest.CartVotNo)
		err = d2.Updates(map[string]interface{}{
			"cart_vot_st_cd": pRequest.CartVotStCd,
			"moddt":          srvrTime,
			"modifr":         pMmbInfo.MmbRegId,
		}).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotXpsHidSettp-->votStCd-->Update", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221098, err.Error())
			tx.Rollback()
			return false, bcnmafiacommon.E002221098, bcnmafiacommon.E002221098Msg
		}
	}

	// 요청이 노출 일때
	if strings.Compare(pRequest.CartVotStCd, bcnmafiacart.CartVotStEnd) == 0 {

		// 숨김상태가 아니면 노출 불가능
		if strings.Compare(cartVotStCd, bcnmafiacart.CartVotStHidden) != 0 {
			return false, bcnmafiacommon.E002221097, bcnmafiacommon.E002221097Msg
		}

		// 카르텔 투표 노출 설정
		d2 := tx.Table("cart_vot").Where("cart_vot_no = ?", pRequest.CartVotNo)
		err = d2.Updates(map[string]interface{}{
			"cart_vot_st_cd": pRequest.CartVotStCd,
			"moddt":          srvrTime,
			"modifr":         pMmbInfo.MmbRegId,
		}).Error
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotXpsHidSettp-->votStCd-->Update", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221090, err.Error())
			tx.Rollback()
			return false, bcnmafiacommon.E002221090, bcnmafiacommon.E002221090Msg
		}
	}

	tx = tx.Commit()
	if tx.Error != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221010)
		return false, bcnmafiacommon.E002221010, bcnmafiacommon.E002221090Msg
	}

	return true, "", ""
}

// CartVotOptoIdxChg : 카르텔투표선택지순번수정
// @Summary :
// @Description :
func CartVotOptoIdxChg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiavtg.CartVotOptoIdxChgReqInfo) (bool, string, string) {

	var votOptoNoList []string

	// 해당투표의 선택지 목록 조회
	d1 := db.Select("cart_vot_opto_no").Table("cart_vot_opto").Where("cart_vot_reg_id = (SELECT cv.cart_vot_reg_id FROM cart_vot cv WHERE cart_vot_no = ?)", pRequest.CartVotNo)
	err := d1.Scan(&votOptoNoList).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotOptoIdxChg-->votOptoNoList-->Scan", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221091, err.Error())
		return false, bcnmafiacommon.E002221091, bcnmafiacommon.E002221072Msg
	}

	// 트랜잭션 Start
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	for _, reqOptoSeq := range pRequest.CartVotOptoSeqList {
		for _, OptoNo := range votOptoNoList {
			if strings.Compare(reqOptoSeq.CartVotOptoNo, OptoNo) == 0 {
				err = tx.Table("cart_vot_opto").Where("cart_vot_opto_no = ?", reqOptoSeq.CartVotOptoNo).Update("srt_seq", reqOptoSeq.SrtSeq).Error
				if err != nil {
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartVotOptoIdxChg-->VotOptoSeq-->Update", err.Error())
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221092, err.Error())
					tx.Rollback()
					return false, bcnmafiacommon.E002221092, bcnmafiacommon.E002221093Msg
				}
			}
		}
	}

	tx = tx.Commit()
	if tx.Error != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E002221093)
		return false, bcnmafiacommon.E002221093, bcnmafiacommon.E002221093Msg
	}

	return true, "", ""
}
