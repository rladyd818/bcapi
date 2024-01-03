package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiamem "bcapi/com/bizconst/mafia/mem"
	bcnmafiamngmem "bcapi/com/bizconst/mafiamng/mngmem"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafiashtp "bcapi/com/bizmodels/mafia/shtp"
	bmlmafiassc "bcapi/com/bizmodels/mafia/ssc"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	dbmlmafiassc "bcapi/database/dbmodels/mafia/ssc"
	"bcapi/lib/utility"
	"database/sql"
	"encoding/json"
	"errors"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"strings"
	"time"
)

/*
숏플 동영상 등록 프로세스
숏플 게시물 생성(게시물 등록, 파일번호 생성, 람다로부터 생성된 첨부파일주소를 프론트에 반환) -> 프론트에서 첨부파일 영상 업로드 -> 람다에서 작업아이디 및 변환완료 또는 에러 등의 이벤트로 게시물의 상태 변경
게시물이 정상 게시중일 때 사용자에게 노출됨

람다로부터 생성된 첨부파일주소 : presigned url
프론트에서 업로드하는 버킷 : 비공개
미디어컨버터가 컨버팅한 파일이 저장되는 버킷 : 공개
*/

var videoTrnfStCd = map[bcnmafiacart.PostFileVideoTrnfSt]string{
	bcnmafiacart.PostFileVideoTrnfSubmitted:   bcnmafiacart.CartPostConvertingMedia,
	bcnmafiacart.PostFileVideoTrnfInput:       bcnmafiacart.CartPostConvertingMedia,
	bcnmafiacart.PostFileVideoTrnfProgressing: bcnmafiacart.CartPostConvertingMedia,
	bcnmafiacart.PostFileVideoTrnfUpdate:      bcnmafiacart.CartPostConvertingMedia,
	bcnmafiacart.PostFileVideoTrnfComplete:    bcnmafiacart.CartPosting,
	bcnmafiacart.PostFileVideoTrnfError:       bcnmafiacart.CartPostFailedConvertMedia,
	bcnmafiacart.PostFileVideoTrnfCanceled:    bcnmafiacart.CartPostDeleted,
	bcnmafiacart.PostFileVideoTrnfWarning:     bcnmafiacart.CartPostConvertingMedia,
	bcnmafiacart.PostFileVideoTrnfHop:         bcnmafiacart.CartPostConvertingMedia,
}

// ShtplBrdReg : SHTP-01-001 숏플 게시판 등록 요청
// @Summary :
// @Description :
func ShtplBrdReg(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiashtp.ShtplBrdRegReq) (
	reply bmlmafiashtp.ShtplBrdRegReply, yn bool, errCd string, errMsg string) {
	var (
		cartNEntyV110    bmlmafiacart.CartNEntyV110
		cart             dbmlmafiacart.Cart
		cartBrd          dbmlmafiacart.CartBrd
		cartBrdAuthInfos []dbmlmafiacart.CartBrdAuthInfo
		cartBaseBrd      dbmlmafiacart.CartBaseBrd

		tx       *gorm.DB
		crdValid *gorm.DB

		err, txErr error
		enc        *utility.ErrNCode
		brdCount   int64
	)

	if len(pRequest.BrdRlseYn) < 1 {
		pRequest.BrdRlseYn = bcnmafiacart.FlagN
	}
	pRequest.BrdRlseYn = strings.ToUpper(pRequest.BrdRlseYn)

	// 카르텔 관리자(보스, 언더보스) 여부 확인
	cartNEntyV110, enc = /*CART-10-002 게시판 등록 요청*/ getCartNEntryNAdmnInfo(db, pMmbInfo, pRequest.CartNo, bcnmafiacart.CartMngAuthTyBrdCre)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "ShtplBrdReg --> getCartNEntryNAdmnInfo()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "ShtplBrdReg --> cartNEntyV110", cartNEntyV110)

	// 카르텔 번호로 등록아이디 찾기
	cart.CartNo = pRequest.CartNo
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "ShtplBrdReg --> Find(&cart)", cart)
	err = db.Limit(1).Find(&cart, &cart).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdReg --> Find(&cart)", bcnmafiacommon.E001201030, bcnmafiacommon.E001201030Caus, bcnmafiacommon.E001201030Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "ShtplBrdReg --> Find(&cart)", cart)

	// 카르텔의 게시판 마지막 번호
	err = db.Select(`cb.srt_seq`).
		Table(`(select * from cart where cart_no = ?) c`, pRequest.CartNo).
		Joins(`inner join (select * from cart_brd where brd_st_cd = ?) cb on cb.cart_reg_id = c.cart_reg_id`, bcnmafiacart.CartBrdUsing).
		Order(`cb.srt_seq desc`).Limit(1).Find(&brdCount).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdReg --> Count(&brdCount)", bcnmafiacommon.E001201057, bcnmafiacommon.E001201057Caus, bcnmafiacommon.E001201057Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "ShtplBrdReg --> brdCount", brdCount)

	// 기본 게시판 설정 정보
	cartBaseBrd.BrdTypCd = bcnmafiacart.CartBrdTypeShortPle
	err = db.Find(&cartBaseBrd, cartBaseBrd).Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "BrdReg --> Find(&cartBaseBrd)", bcnmafiacommon.E001201057, bcnmafiacommon.E001201057Caus, bcnmafiacommon.E001201057Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "ShtplBrdReg --> Find(&cartBaseBrd)", cartBaseBrd)

	// 게시판 및 권한 등록
	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if enc != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", enc.TxSucess(), enc.Name(), enc.Error())
			if !enc.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			enc = enc.NewTxSuccess(pMmbInfo, "Commit", bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg, txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "tx.Error", bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 게시판 정보
	cartBrd.CartBrdRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdCarBrd, bcnmafiacart.SuffixRegIdCarBrd) // 카르텔게시판등록ID
	cartBrd.CartRegId = cart.CartRegId                                                                       // 카르텔등록ID
	cartBrd.BrdTypCd = cartBaseBrd.BrdTypCd                                                                  // 게시판유형코드
	cartBrd.BrdNm = pRequest.BrdNm                                                                           // 게시판명
	cartBrd.BrdNo = utility.MakeBizNumber(bcnmafiacart.PrefixString, bcnmafiacart.SuffixNumber)              // 게시판번호
	cartBrd.BrdStCd = bcnmafiacart.CartBrdUsing                                                              // 게시판상태코드
	cartBrd.ApndImgFileCnt = cartBaseBrd.ApndImgFileCnt                                                      // 첨부이미지파일수
	cartBrd.ApndVideoFileCnt = cartBaseBrd.ApndVideoFileCnt                                                  // 첨부동영상파일수
	cartBrd.SrtSeq = brdCount + 1                                                                            // 정렬순서 - 해당 카르텔 게시판의 수를 1만큼 증가시켜 등록함
	cartBrd.RlseYn = cartBaseBrd.RlseYn                                                                      // 공개여부
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "BrdReg --> Create(&cartBrd)", cartBrd)

	// 카르텔 보드 생성
	crdValid = tx.Create(&cartBrd)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "ShtplBrdReg --> Create(&cartBrd)", bcnmafiacommon.E001201057, bcnmafiacommon.E001201057Caus, bcnmafiacommon.E001201057Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "ShtplBrdReg --> Create(&cartBrd)", bcnmafiacommon.E001201058, bcnmafiacommon.E001201058Caus, bcnmafiacommon.E001201058Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 기본 게시판 권한 설정 정보
	crdValid = tx.Select(`? 						CartBrdRegId
							 , cmg.cart_mmb_grd_reg_id  CartMmbGrdRegId
							 , cbbasi.reg            	Reg
							 , cbbasi.inq            	Inq
							 , cbbasi.chg            	Chg
							 , cbbasi.del            	Del
							 , cbbasi.mvg            	Mvg
							 , cbbasi.admn_auth_yn   	AdmnAuthYn
							 , now()                 	Regdt
							 , ?                  	 	Regr`,
		// 게시판 등록 아이디
		cartBrd.CartBrdRegId,
		// 등록자
		pMmbInfo.MmbRegId).
		// 카르텔 : 운영중
		Table(`(select * from cart where cart_no = ? and cart_st_cd = ? and cart_reg_id = ?) c`, pRequest.CartNo, bcnmafiacart.CartUsing, cart.CartRegId).
		// 카르텔 회원 등급 : 사용중
		Joins(`inner join (select * from cart_mmb_grd where use_yn = ? and cart_reg_id = ?) cmg
                    on cmg.cart_reg_id = c.cart_reg_id`, bcnmafiacart.FlagY, cart.CartRegId).
		// 카르텔 기본 게시판 권한 설정 정보 : 숏플
		Joins(`left join (select * from cart_base_brd_auth_settp_info where brd_typ_cd = ?) cbbasi
					on cbbasi.cart_mmb_dv_cd = cmg.cart_mmb_dv_cd`, bcnmafiacart.CartBrdTypeShortPle)
	crdValid = crdValid.Find(&cartBrdAuthInfos)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "ShtplBrdReg --> Find(&cartBrdAuthInfos)", bcnmafiacommon.E001201182, bcnmafiacommon.E001201182Caus, bcnmafiacommon.E001201182Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "ShtplBrdReg --> Find(&cartBrdAuthInfos)", bcnmafiacommon.E001201183, bcnmafiacommon.E001201183Caus, bcnmafiacommon.E001201183Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "ShtplBrdReg --> Scan(&cartBrdAuthInfos)", cartBrdAuthInfos)

	// 게시판 권한 한번에 생성
	crdValid = tx.Create(&cartBrdAuthInfos)
	err = crdValid.Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "ShtplBrdReg --> Create(&cartBrdAuthInfos)", cartBrdAuthInfos)
		enc = enc.NewTxSuccess(pMmbInfo, "BrdReg --> Create(&cartBrdAuthInfos)", bcnmafiacommon.E001201057, bcnmafiacommon.E001201057Caus, bcnmafiacommon.E001201057Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected != int64(len(cartBrdAuthInfos)) {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "ShtplBrdReg --> Create(&cartBrdAuthInfos)", cartBrdAuthInfos)
		enc = enc.NewTxSuccess(pMmbInfo, "BrdReg --> Create(&cartBrdAuthInfos)", bcnmafiacommon.E001201058, bcnmafiacommon.E001201058Caus, bcnmafiacommon.E001201058Msg, errors.New("게시판의 권한 정책 등록 실패"))
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	return reply, true, "", ""
}

// ShtplPostReg : SHTP-02-001 숏플 게시물 등록 요청
// @Summary :
// @Description : 이미지는 커버로 사용됨. 동영상은 url에 파일명만 받아서 프리사인드경로를 받을 때 사용함
func ShtplPostReg(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiashtp.ShtplPostRegReq) (
	reply bmlmafiashtp.ShtplPostRegReply, yn bool, errCd string, errMsg string) {
	var (
		cartPost  dbmlmafiacart.CartPost
		postFile  dbmlmafiacart.PostFile
		postFiles []dbmlmafiacart.PostFile

		commonReq   bmlmafiassc.PostRegistrationReq
		commonReply bmlmafiassc.PostRegistrationReply
		encNew      *utility.ErrNCode

		strmVideoFile  bmlmafiacart.StrmVideoFileList4ShtplPostRegReply
		strmVideoFiles []bmlmafiacart.StrmVideoFileList4ShtplPostRegReply

		pushMsgData      bmlmafiacommon.PushMsgAL00100002
		pushMsgTrmsInfos []bmlmafiacommon.MsgTrmsInfo
		pushMsgReqInfo   map[string]string
		resultFlag       bool

		presignedRequestInfo bmlmafiacart.PresignedRequestInfo

		err          error
		tx, crdValid *gorm.DB
		txErr        error

		s3Info *utility.S3Info
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 로그
	req, _ := json.Marshal(pRequest)
	encNew.CustomLogfs(bcncommon.SystemLogHookStreamJob, "ShtplPostReg --> ", "pRequest", string(req))

	// 이미지 및 동영상 첨부는 필수여야 함
	if len(pRequest.PostFileList) < 1 || len(pRequest.StrmVideoFileList) < 1 {
		encNew.SetTag("SscrpPostReg --> len(pRequest.PostFileList) < 1 || len(pRequest.StrmVideoFileList) < 1").
			SetErrCode(bcnmafiacommon.E002400014, bcnmafiacommon.E002400014Caus, bcnmafiacommon.E002400014Msg).
			Logfs("pRequest.PostFileList", pRequest.PostFileList, "pRequest.StrmVideoFileList", pRequest.StrmVideoFileList)
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 게시물의 첨부파일 및 투표의 첨부파일로 사용될 s3
	s3Info = utility.NewS3InfoByKey(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if encNew.ErrCode() != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", encNew.TxSucess(), encNew.Name(), encNew.Error())
			if !encNew.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug).SetTag("Commit").
				SetErrCode(bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg).
				Logs(txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		encNew.SetTag("tx.Error").
			SetErrCode(bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg).
			SetErr(err).Log()
		return reply, false, encNew.Code(), encNew.Msg()
	}

	_ = utility.RecastStruct(pRequest, &commonReq)
	commonReq.FileApndYn = bcnmafiacart.FlagY
	commonReq.BdyRlseYn = bcnmafiacart.FlagY
	commonReq.ComentRlseYn = bcnmafiacart.FlagY
	commonReq.VotYn = bcnmafiacart.FlagN
	commonReq.ComentWrtgYn = bcnmafiacart.FlagY

	commonReply = PostRegistration(tx, pMmbInfo, encNew, bcnmafiacart.CartBrdTypeShortPle, s3Info, commonReq)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}
	// 게시물 첨부파일의 임시파일 삭제
	defer func() {
		err = DeletePostTempFile(s3Info, commonReq.PostFileList)
		if err != nil {
			encNew.Logging("DeletePostTempFile()", err)
		}
	}()

	// 스트리밍 동영상 DB 모델 생성
	for _, v := range pRequest.StrmVideoFileList {
		postFile.InitPostFile()
		postFile.CartPostRegId = commonReply.DbmlCartPost.CartPostRegId
		postFile.RegSeq = v.StrmVideoFileIdx
		postFile.PostFileNo = utility.MakeBizNumber(bcnmafiacart.PrefixPostFile, bcnmafiacart.SuffixNo17)
		postFile.ApndFileDvCd = bcnmafiacart.PostApndFileVideo
		presignedRequestInfo, err = getPresignedUrlForCartVideoUpld(commonReply.DbmlCart.CartNo, commonReply.BrdNo, commonReply.BltnNo, postFile.PostFileNo, v.StrmVideoFileNm)
		if err != nil {
			encNew.SetTag("SscrpPostReg --> getPresignedUrlForCartVideoUpld()").
				SetErrCode(bcnmafiacommon.E002400002, bcnmafiacommon.E002400002Caus, bcnmafiacommon.E002400002Msg).
				SetErr(err).
				Logfs("CartNo", commonReply.DbmlCart.CartNo, "BltnNo", commonReply.BltnNo, "StrmVideoFileNm", v.StrmVideoFileNm, "PostFileNo", postFile.PostFileNo)
			return reply, false, encNew.Code(), encNew.Msg()
		}
		postFile.FileLogicPath = presignedRequestInfo.UpldUrl
		postFile.FileNm = v.StrmVideoFileNm
		// DB 시간 조회
		postFile.Regdt, _ = utility.GetSrvrTime(db)
		postFile.Regr = pMmbInfo.MmbRegId

		postFiles = append(postFiles, postFile)

		strmVideoFile.StrmVideoFileIdx = v.StrmVideoFileIdx
		strmVideoFile.StrmVideoFileUrl = postFile.FileLogicPath
		strmVideoFile.StrmVideoUpldHeadr = presignedRequestInfo.Header
		strmVideoFiles = append(strmVideoFiles, strmVideoFile)
	}

	// 스트리밍 동영상 DB 등록
	crdValid = tx.Create(&postFiles)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("SscrpPostReg --> Create(&postFiles)").
			SetErrCode(bcnmafiacommon.E002400003, bcnmafiacommon.E002400003Caus, bcnmafiacommon.E002400003Msg).
			SetErr(err).
			Logfs("postFiles", postFiles)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < int64(len(postFiles)) {
		encNew.SetTag("SscrpPostReg --> Create(&postFiles)").
			SetErrCode(bcnmafiacommon.E002400004, bcnmafiacommon.E002400004Caus, bcnmafiacommon.E002400004Msg).
			Logfs("postFiles", postFiles)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	// 게시물 상태 변환중으로 변경, 첨부파일 수에 동영상 수 적용
	cartPost.CartPostRegId = commonReply.DbmlCartPost.CartPostRegId
	cartPost.PostStCd = bcnmafiacart.CartPostConvertingMedia
	cartPost.FileTotCnt = sql.NullInt64{Int64: cartPost.FileTotCnt.Int64 + int64(len(postFiles)), Valid: true}
	crdValid = tx.Updates(&cartPost)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("SscrpPostReg --> Updates(&cartPost)").
			SetErrCode(bcnmafiacommon.E002400005, bcnmafiacommon.E002400005Caus, bcnmafiacommon.E002400005Msg).
			SetErr(err).
			Logfs("cartPost", cartPost)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("SscrpPostReg --> Updates(&cartPost)").
			SetErrCode(bcnmafiacommon.E002400006, bcnmafiacommon.E002400006Caus, bcnmafiacommon.E002400006Msg).
			Logfs("cartPost", cartPost)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	// 트랜잭션에 영향 없이 수행됨. 누락된 알림 무시
	pushMsgData.FrndNick = pMmbInfo.Nick
	pushMsgData.CartNm = commonReply.DbmlCart.CartNm
	pushMsgData.BrdNm = commonReply.DbmlCartBrd.BrdNm
	pushMsgData.BltnatclTitle = getPushTitle(commonReply.DbmlCartPost.Title.String, commonReply.DbmlCartPost.Ctt)
	pushMsgData.CartNo = commonReply.DbmlCart.CartNo
	pushMsgData.BrdNo = commonReply.BrdNo
	pushMsgData.BrdTypCd = commonReply.BrdTypCd
	pushMsgData.BltnNo = commonReply.BltnNo

	// 새글 등록자의 친구목록 조회
	err = db.Select(`receiver_mi.mmb_reg_id 	MmbRegId
							, sender_mi.mmb_reg_id 	SndgMmbRegId
     						, receiver_md.push_id   PushId
							`).
		Table(`(select * from mmb_info where mmb_reg_id = ?) sender_mi`, pMmbInfo.MmbRegId).
		// 나를 친구로 등록하고 알림 받기를 설정한 회원조회
		Joins(`inner join (select * from mmb_frnd where mmb_frnd_reg_id = ? and notc_yn = ?) receiver_mf
					on sender_mi.mmb_reg_id = receiver_mf.mmb_frnd_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.FlagY).
		Joins(`inner join (select * from mmb_info where mmb_st_cd = ?) receiver_mi
					on receiver_mi.mmb_reg_id = receiver_mf.mmb_reg_id`, bcnmafiamem.StepAllCompl).
		// 웹으로만 사용하는 사용자는 디바이스가 없기 때문에 대량 메시지 전송함수 내에서 알림내역을 저장하고 있으므로 여기서 디바이스 없는 사용자도 함께 조회되어야 함.
		Joins(`left join (select * from mmb_dvic where dvic_st_cd = ?) receiver_md
					on receiver_md.mmb_reg_id = receiver_mi.mmb_reg_id`, bcnmafiamem.DvicStUsing).
		Scan(&pushMsgTrmsInfos).Error
	if err != nil {
		encNew.SetTag("SscrpPostReg --> Scan(&pushMsgTrmsInfos)").
			SetErrCode(bcnmafiacommon.E001300003, "", bcnmafiacommon.E001300003Msg).
			SetTxCommitYn(true).
			SetErr(err).Log()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "ShtplPostReg -> Scan(&pushMsgTrmsInfos)", pushMsgTrmsInfos)

	resultFlag, errMsg, pushMsgReqInfo = utility.ConvertStructToMap(pushMsgData)
	if !resultFlag {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "ShtplPostReg --> ConvertStructToMap(pushMsgData)", errMsg)
	}

	// Push 대량 발송
	resultFlag, errCd, errMsg = utility.MsgMassTrms(db, bcnmafiacart.NotcTyCdFrnd, pushMsgTrmsInfos, pushMsgReqInfo)
	if !resultFlag {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "ShtplPostReg --> MsgMassTrms", errCd, errMsg)
	}

	reply.BrdNo = commonReply.BrdNo
	reply.BrdTypCd = commonReply.BrdTypCd
	reply.BltnNo = commonReply.BltnNo
	reply.StrmVideoFileList = strmVideoFiles

	return reply, true, "", ""
}

// ShtplPostRegV101 : SHTP-02-001 숏플 게시물 등록 요청
// @Summary :
// @Description : 이미지는 커버로 사용됨. 동영상은 url에 파일명만 받아서 프리사인드경로를 받을 때 사용함
func ShtplPostRegV101(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiashtp.ShtplPostRegReqV101) (
	reply bmlmafiashtp.ShtplPostRegReply, yn bool, errCd string, errMsg string) {
	var (
		cartPost  dbmlmafiacart.CartPost
		postFile  dbmlmafiacart.PostFile
		postFiles []dbmlmafiacart.PostFile

		commonReq   bmlmafiassc.PostRegistrationReq
		commonReply bmlmafiassc.PostRegistrationReply
		encNew      *utility.ErrNCode

		strmVideoFile  bmlmafiacart.StrmVideoFileList4ShtplPostRegReply
		strmVideoFiles []bmlmafiacart.StrmVideoFileList4ShtplPostRegReply

		pushMsgData      bmlmafiacommon.PushMsgAL00100002
		pushMsgTrmsInfos []bmlmafiacommon.MsgTrmsInfo
		pushMsgReqInfo   map[string]string
		resultFlag       bool

		presignedRequestInfo bmlmafiacart.PresignedRequestInfo
		strmVideoObjectTag   bmlmafiacart.StrmVideoObjectTag

		err          error
		tx, crdValid *gorm.DB
		txErr        error

		s3Info *utility.S3Info
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 로그
	req, _ := json.Marshal(pRequest)
	encNew.CustomLogfs(bcncommon.SystemLogHookStreamJob, "ShtplPostReg --> ", "pRequest", string(req))

	// 이미지 및 동영상 첨부는 필수여야 함
	if len(pRequest.PostFileList) < 1 || len(pRequest.StrmVideoFileList) < 1 {
		encNew.SetTag("SscrpPostReg --> len(pRequest.PostFileList) < 1 || len(pRequest.StrmVideoFileList) < 1").
			SetErrCode(bcnmafiacommon.E002400014, bcnmafiacommon.E002400014Caus, bcnmafiacommon.E002400014Msg).
			Logfs("pRequest.PostFileList", pRequest.PostFileList, "pRequest.StrmVideoFileList", pRequest.StrmVideoFileList)
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 게시물의 첨부파일 및 투표의 첨부파일로 사용될 s3
	s3Info = utility.NewS3InfoByKey(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if encNew.ErrCode() != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", encNew.TxSucess(), encNew.Name(), encNew.Error())
			if !encNew.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug).SetTag("Commit").
				SetErrCode(bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg).
				Logs(txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		encNew.SetTag("tx.Error").
			SetErrCode(bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg).
			SetErr(err).Log()
		return reply, false, encNew.Code(), encNew.Msg()
	}

	_ = utility.RecastStruct(pRequest, &commonReq)
	commonReq.FileApndYn = bcnmafiacart.FlagY
	commonReq.BdyRlseYn = bcnmafiacart.FlagY
	commonReq.ComentRlseYn = bcnmafiacart.FlagY
	commonReq.VotYn = bcnmafiacart.FlagN
	commonReq.ComentWrtgYn = bcnmafiacart.FlagY

	commonReply = PostRegistration(tx, pMmbInfo, encNew, bcnmafiacart.CartBrdTypeShortPle, s3Info, commonReq)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}
	// 게시물 첨부파일의 임시파일 삭제
	defer func() {
		err = DeletePostTempFile(s3Info, commonReq.PostFileList)
		if err != nil {
			encNew.Logging("DeletePostTempFile()", err)
		}
	}()

	// 스트리밍 동영상 DB 모델 생성
	for _, v := range pRequest.StrmVideoFileList {
		postFile.InitPostFile()
		postFile.CartPostRegId = commonReply.DbmlCartPost.CartPostRegId
		postFile.RegSeq = v.StrmVideoFileIdx
		postFile.PostFileNo = utility.MakeBizNumber(bcnmafiacart.PrefixPostFile, bcnmafiacart.SuffixNo17)
		postFile.ApndFileDvCd = bcnmafiacart.PostApndFileVideo

		{ // 미디어 컨버터로부터 업로드할 s3 저장소의 경로(Presigned URL) 받아오기
			// 스트리밍 비디오 객체 태그
			strmVideoObjectTag.Init()
			strmVideoObjectTag.CartNo = commonReply.DbmlCart.CartNo
			strmVideoObjectTag.BrdNo = commonReply.BrdNo
			strmVideoObjectTag.BrdTypCd = commonReply.BrdTypCd
			strmVideoObjectTag.BltnNo = commonReply.BltnNo
			strmVideoObjectTag.PostFileNo = postFile.PostFileNo
			strmVideoObjectTag.SetVideoWidth(v.CttMetaData.CttOrgResolWdth)
			strmVideoObjectTag.SetVideoHeight(v.CttMetaData.CttOrgResolHght)
			presignedRequestInfo, err = getPresignedUrlForCartVideoUpldV2(bcnmafiacart.CartBrdTypeShortPle, v.StrmVideoFileNm, strmVideoObjectTag)
			if err != nil {
				encNew.SetTag("SscrpPostReg --> getPresignedUrlForCartVideoUpld()").
					SetErrCode(bcnmafiacommon.E002400002, bcnmafiacommon.E002400002Caus, bcnmafiacommon.E002400002Msg).
					SetErr(err).
					Logfs("CartNo", commonReply.DbmlCart.CartNo, "BltnNo", commonReply.BltnNo, "StrmVideoFileNm", v.StrmVideoFileNm, "PostFileNo", postFile.PostFileNo)
				return reply, false, encNew.Code(), encNew.Msg()
			}
		}

		postFile.FileLogicPath = presignedRequestInfo.UpldUrl
		postFile.FileNm = v.StrmVideoFileNm
		// DB 시간 조회
		postFile.Regdt, _ = utility.GetSrvrTime(db)
		postFile.Regr = pMmbInfo.MmbRegId

		postFiles = append(postFiles, postFile)

		strmVideoFile.StrmVideoFileIdx = v.StrmVideoFileIdx
		strmVideoFile.StrmVideoFileUrl = postFile.FileLogicPath
		strmVideoFile.StrmVideoUpldHeadr = presignedRequestInfo.Header
		strmVideoFiles = append(strmVideoFiles, strmVideoFile)
	}

	// 스트리밍 동영상 DB 등록
	crdValid = tx.Create(&postFiles)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("SscrpPostReg --> Create(&postFiles)").
			SetErrCode(bcnmafiacommon.E002400003, bcnmafiacommon.E002400003Caus, bcnmafiacommon.E002400003Msg).
			SetErr(err).
			Logfs("postFiles", postFiles)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < int64(len(postFiles)) {
		encNew.SetTag("SscrpPostReg --> Create(&postFiles)").
			SetErrCode(bcnmafiacommon.E002400004, bcnmafiacommon.E002400004Caus, bcnmafiacommon.E002400004Msg).
			Logfs("postFiles", postFiles)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	// 게시물 상태 변환중으로 변경, 첨부파일 수에 동영상 수 적용
	cartPost.CartPostRegId = commonReply.DbmlCartPost.CartPostRegId
	cartPost.PostStCd = bcnmafiacart.CartPostConvertingMedia
	cartPost.FileTotCnt = sql.NullInt64{Int64: cartPost.FileTotCnt.Int64 + int64(len(postFiles)), Valid: true}
	crdValid = tx.Updates(&cartPost)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("SscrpPostReg --> Updates(&cartPost)").
			SetErrCode(bcnmafiacommon.E002400005, bcnmafiacommon.E002400005Caus, bcnmafiacommon.E002400005Msg).
			SetErr(err).
			Logfs("cartPost", cartPost)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("SscrpPostReg --> Updates(&cartPost)").
			SetErrCode(bcnmafiacommon.E002400006, bcnmafiacommon.E002400006Caus, bcnmafiacommon.E002400006Msg).
			Logfs("cartPost", cartPost)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	// 트랜잭션에 영향 없이 수행됨. 누락된 알림 무시
	pushMsgData.FrndNick = pMmbInfo.Nick
	pushMsgData.CartNm = commonReply.DbmlCart.CartNm
	pushMsgData.BrdNm = commonReply.DbmlCartBrd.BrdNm
	pushMsgData.BltnatclTitle = getPushTitle(commonReply.DbmlCartPost.Title.String, commonReply.DbmlCartPost.Ctt)
	pushMsgData.CartNo = commonReply.DbmlCart.CartNo
	pushMsgData.BrdNo = commonReply.BrdNo
	pushMsgData.BrdTypCd = commonReply.BrdTypCd
	pushMsgData.BltnNo = commonReply.BltnNo

	// 새글 등록자의 친구목록 조회
	err = db.Select(`receiver_mi.mmb_reg_id 	MmbRegId
							, sender_mi.mmb_reg_id 	SndgMmbRegId
     						, receiver_md.push_id   PushId
							`).
		Table(`(select * from mmb_info where mmb_reg_id = ?) sender_mi`, pMmbInfo.MmbRegId).
		// 나를 친구로 등록하고 알림 받기를 설정한 회원조회
		Joins(`inner join (select * from mmb_frnd where mmb_frnd_reg_id = ? and notc_yn = ?) receiver_mf
					on sender_mi.mmb_reg_id = receiver_mf.mmb_frnd_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.FlagY).
		Joins(`inner join (select * from mmb_info where mmb_st_cd = ?) receiver_mi
					on receiver_mi.mmb_reg_id = receiver_mf.mmb_reg_id`, bcnmafiamem.StepAllCompl).
		// 웹으로만 사용하는 사용자는 디바이스가 없기 때문에 대량 메시지 전송함수 내에서 알림내역을 저장하고 있으므로 여기서 디바이스 없는 사용자도 함께 조회되어야 함.
		Joins(`left join (select * from mmb_dvic where dvic_st_cd = ?) receiver_md
					on receiver_md.mmb_reg_id = receiver_mi.mmb_reg_id`, bcnmafiamem.DvicStUsing).
		Scan(&pushMsgTrmsInfos).Error
	if err != nil {
		encNew.SetTag("SscrpPostReg --> Scan(&pushMsgTrmsInfos)").
			SetErrCode(bcnmafiacommon.E001300003, "", bcnmafiacommon.E001300003Msg).
			SetTxCommitYn(true).
			SetErr(err).Log()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "ShtplPostReg -> Scan(&pushMsgTrmsInfos)", pushMsgTrmsInfos)

	resultFlag, errMsg, pushMsgReqInfo = utility.ConvertStructToMap(pushMsgData)
	if !resultFlag {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "ShtplPostReg --> ConvertStructToMap(pushMsgData)", errMsg)
	}

	// Push 대량 발송
	resultFlag, errCd, errMsg = utility.MsgMassTrms(db, bcnmafiacart.NotcTyCdFrnd, pushMsgTrmsInfos, pushMsgReqInfo)
	if !resultFlag {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "ShtplPostReg --> MsgMassTrms", errCd, errMsg)
	}

	reply.BrdNo = commonReply.BrdNo
	reply.BrdTypCd = commonReply.BrdTypCd
	reply.BltnNo = commonReply.BltnNo
	reply.StrmVideoFileList = strmVideoFiles

	return reply, true, "", ""
}

// ShtplPostChg : SHTP-02-002 숏플 게시물 수정 요청
// @Summary :
// @Description : 동영상 수정은 불가능함. 이미지는 커버로 사용됨.
func ShtplPostChg(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiashtp.ShtplPostChgReq) (
	reply bmlmafiashtp.ShtplPostChgReply, yn bool, errCd string, errMsg string) {
	var (
		commonReq   bmlmafiassc.PostEditReq
		commonReply bmlmafiassc.PostEditReply
		encNew      *utility.ErrNCode

		err    error
		tx     *gorm.DB
		txErr  error
		s3Info *utility.S3Info
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 동영상 수정은 불가능하므로 첨부파일 코드 검사하여 동영상이 존재하면 오류 반환
	for _, v := range pRequest.PostFileList {
		if IsSame(v.PostApndFileDvCd, bcnmafiacart.PostApndFileVideo) {
			encNew.SetTag("ShtplPostChg --> IsSame(v.PostApndFileDvCd, bcnmafiacart.PostApndFileVideo)").
				SetErrCode(bcnmafiacommon.E002400001, bcnmafiacommon.E002400001Caus, bcnmafiacommon.E002400001Msg).
				Log()
			return reply, false, encNew.Code(), encNew.Msg()
		}
	}

	// 게시물의 첨부파일 및 투표의 첨부파일로 사용될 s3
	s3Info = utility.NewS3InfoByKey(bmlcommon.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if encNew.ErrCode() != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", encNew.TxSucess(), encNew.Name(), encNew.Error())
			if !encNew.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug).SetTag("Commit").
				SetErrCode(bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg).
				Logs(txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		encNew.SetTag("tx.Error").
			SetErrCode(bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg).
			SetErr(err).Log()
		return reply, false, encNew.Code(), encNew.Msg()
	}

	_ = utility.RecastStruct(pRequest, &commonReq)
	commonReply = PostEdit(tx, pMmbInfo, encNew, bcnmafiacart.CartBrdTypeShortPle, s3Info, commonReq)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 게시물 첨부파일의 임시파일 삭제
	defer func() {
		var postFileList []bmlmafiacart.PostFileForPostRegV120
		_ = utility.RecastStruct(commonReq.PostFileList, &postFileList)
		err = DeletePostTempFile(s3Info, postFileList)
		if err != nil {
			encNew.Logging("DeletePostTempFile()", err)
		}
	}()

	reply.BrdNo = commonReply.BrdNo
	reply.BrdTypCd = commonReply.BrdTypCd
	reply.BltnNo = commonReply.BltnNo

	return reply, true, "", ""
}

// ShtplPostDel : SHTP-02-003 숏플 게시물 삭제 요청
// @Summary :
// @Description : 동영상은 삭제하지 않기로 함
func ShtplPostDel(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiashtp.ShtplPostDelReq) (
	reply bmlmafiashtp.ShtplPostDelReply, yn bool, errCd string, errMsg string) {
	var (
		cartNBrdNEntyV110 bmlmafiacart.CartNBrdNEntyV110
		cartPost          dbmlmafiacart.CartPost
		postFile          dbmlmafiacart.PostFile
		postFiles         []dbmlmafiacart.PostFile

		mediaConvertClient utility.MediaConvertClient
		jobInfo            utility.JobInfo
		srvrTime           time.Time
		err, txErr         error
		enc, encNew        *utility.ErrNCode

		crdValid, tx *gorm.DB
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 로그
	req, _ := json.Marshal(pRequest)
	encNew.CustomLogfs(bcncommon.SystemLogHookStreamJob, "ShtplPostDel --> ", "pRequest", string(req))

	// -- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEntyV110, enc = /*CART-17-005	게시물  삭제  요청*/ getCartNBrdNEntryNAdmnInfo(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyDel)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostDel --> getCartNBrdNEntryAfterCheckPostAuthV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostDel --> cartNBrdNEntyV110", cartNBrdNEntyV110)

	// 게시물 조회
	cartPost.CartBrdRegId = cartNBrdNEntyV110.CartBrdRegId
	cartPost.BltnNo = pRequest.BltnNo
	err = db.Limit(1).Find(&cartPost, &cartPost).
		Joins(`left join (select * from mmb_ntry_cart_info where cart_reg_id = ? and mmb_reg_id = ?) mnci
					on mnci.cart_reg_id = c.cart_reg_id`, cartNBrdNEntyV110.CartRegId, pMmbInfo.MmbRegId).
		// 카르텔 회원의 그룹에 따른 게시판 권한
		Joins(`inner join (select * from cart_brd_auth_info where del = ?) cbai
					on cbai.cart_brd_reg_id = cp.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY).
		Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostDel --> Find(&cartPost)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostDel --> Find(&cartPost)", cartPost)
	// 게시물 상태에 따른 오류 처리 - 삭제된 게시물인 경우 삭제 불가능
	if IsSame(cartPost.PostStCd, bcnmafiacart.CartPostDeleted) {
		if enc = getErrorMsgForCartPostStV110(pMmbInfo, cartPost.CartPostRegId, cartPost.PostStCd); enc != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostDel --> getErrorMsgForCartPostStV110()", enc.Error())
			return reply, false, enc.Code(), enc.Msg()
		}
	}

	// 게시판 권한 확인
	_, enc = getCartNBrdNEntryNAdmnInfo(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.CartMngAuthTyBrdCre)
	if enc != nil {
		// 자신의 글인지 확인
		if !(strings.Compare(cartPost.Regr, pMmbInfo.MmbRegId) == 0) {
			enc = enc.NewTxSuccess(pMmbInfo, "PostDel --> Compare()", bcnmafiacommon.E001201089, bcnmafiacommon.E001201089Caus, bcnmafiacommon.E001201089Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		}
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if encNew.ErrCode() != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", encNew.TxSucess(), encNew.Name(), encNew.Error())
			if !encNew.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug).SetTag("Commit").
				SetErrCode(bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg).
				Logs(txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		encNew.SetTag("tx.Error").
			SetErrCode(bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg).
			SetErr(err)
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 게시물 스키마에 삭제코드 적용
	cartPost.PostStCd = bcnmafiacart.CartPostDeleted
	cartPost.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	cartPost.Modifr = sql.NullString{String: pMmbInfo.MmbRegId, Valid: true}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostDel --> Updates(&cartPost)", cartPost)
	crdValid = tx.Updates(&cartPost)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("PostDel --> Updates(&cartPost)").
			SetErrCode(bcnmafiacommon.E001201086, bcnmafiacommon.E001201086Caus, bcnmafiacommon.E001201086Msg).SetErr(err).
			Logfs("cartPost", cartPost)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("PostDel --> Updates(&cartPost)").
			SetErrCode(bcnmafiacommon.E001201087, bcnmafiacommon.E001201087Caus, bcnmafiacommon.E001201087Msg).
			Logfs("cartPost", cartPost)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	{ // 컨버팅된 동영상 파일 삭제
		// 미디어컨버터 생성
		mediaConvertClient = utility.NewMediaConvertClient()

		// 게시물 동영상 파일 목록 조회
		postFile.CartPostRegId = cartPost.CartPostRegId
		postFile.ApndFileDvCd = bcnmafiacart.PostApndFileVideo
		crdValid = tx.Find(&postFiles, postFile)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("PostDel --> Updates(&cartPost)").
				SetErrCode(bcnmafiacommon.E002400015, bcnmafiacommon.E002400015Caus, bcnmafiacommon.E002400015Msg).SetErr(err).
				Logfs("cartPost", cartPost)
			return reply, false, encNew.Code(), encNew.Msg()
		}
		if crdValid.RowsAffected < 1 {
			encNew.SetTag("PostDel --> Updates(&cartPost)").
				SetErrCode(bcnmafiacommon.E002400016, bcnmafiacommon.E002400016Caus, bcnmafiacommon.E002400016Msg).
				Logfs("cartPost", cartPost)
			return reply, false, encNew.Code(), encNew.Msg()
		}
		crdValid = nil

		// 미디어컨버터에 변환작업 중지 요청
		for _, v := range postFiles {
			if len(v.TrnfId) > 0 {
				// 변환중인 작업 아이디 가져오기로 작업확인
				jobInfo, err = mediaConvertClient.GetJob(v.TrnfId)
				if err != nil {
					encNew.Loggingf("mediaConvertClient.GetJob(v.TrnfId)", "v.TrnfId", v.TrnfId)
				} else {
					// 변환완료, 변환중지, 변환오류가 아닐 때 변환작업 중지 요청
					if !(IsSame(jobInfo.JobSt, bcnmafiacart.PostFileVideoTrnfComplete) ||
						IsSame(jobInfo.JobSt, bcnmafiacart.PostFileVideoTrnfCanceled) ||
						IsSame(jobInfo.JobSt, bcnmafiacart.PostFileVideoTrnfError)) {
						err = mediaConvertClient.CancelJob(v.TrnfId)
						if err != nil {
							encNew.CustomLogfs(bcncommon.SystemLogHookStreamJob, "ShtplPostDel --> mediaConvertClient.CancelJob(v.TrnfId)", "v.TrnfId", v.TrnfId)
						}
					}
				}
			}
		}
	}

	return reply, true, "", ""
}

// ShtplPostInfoInq : SHTP-02-004 숏플 게시물 정보 조회
// @Summary :
// @Description :
func ShtplPostInfoInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostInfoInqReq) (bmlmafiacart.PostInfoInqReplyV120, bool, string, string) {

	// 개설자, 운영자 확인 및 각종 처리에 필요한 정보 조회
	var (
		reply bmlmafiacart.PostInfoInqReplyV120

		myDbmlCart                 dbmlmafiacart.Cart
		myDbmlMmbNtryCartInfo      dbmlmafiacart.MmbNtryCartInfo
		myDbmlMmbNtryCartAdminInfo dbmlmafiacart.MmbNtryCartAdminInfo
		myDbmlCartMmbGrd           dbmlmafiacart.CartMmbGrd
		myDbmlSscrpPlan            dbmlmafiassc.SscrpPlan
		myDbmlMmbSscrpPlan         dbmlmafiassc.MmbSscrpPlan

		postComent dbmlmafiacart.PostComent

		srvrTime, votEndDtm time.Time
		enc                 *utility.ErrNCode
		err                 error
		preValid            *gorm.DB
		crdValid            *gorm.DB
		subQFrom            *gorm.DB
		subQParent          *gorm.DB
		subQChild           *gorm.DB
		votPtcnPpleCnt      int64 = 0 // 투표참여수

		post      bmlmafiacart.PostInfoForPostInfoInqV120
		postFiles []bmlmafiacart.PostFileForPostInfoInqV120
		sympties  []bmlmafiacart.SymptyForPostInfoInq
		coments   []bmlmafiacart.ComentForPostInfoInq
		votInfo   bmlmafiacart.VotInfoForPostInfoInq
		vots      []bmlmafiacart.VotItemForPostInfoInq

		encNew *utility.ErrNCode
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 카르텔과 카르텔가입정보 조회 - 카르텔 비가입이면 정보 없음
	getCartNEntryNonAuthCheck(db, pMmbInfo, encNew, pRequest.CartNo,
		&myDbmlCart, &myDbmlMmbNtryCartInfo, &myDbmlMmbNtryCartAdminInfo, &myDbmlCartMmbGrd, &myDbmlSscrpPlan, &myDbmlMmbSscrpPlan)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	crdValid = db.
		Select(`cp.cart_post_reg_id											CartPostRegId
						, cp.post_st_cd 											CartPostStCd
						, cb.brd_no 												BrdNo
						, cb.brd_typ_cd 											BrdTypCd
						, cp.bltn_no 												BltnNo
						, cp.title	 												PostTitle
						, if(isnull(nullif(mb.blk_mmb_reg_id, '')), cp.ctt, '')		PostCtt
						, mmb_info.mmb_no 											PostMmbNo
						, mmb_info.mmb_st_cd 										PostMmbStCd
						, mpi.file_logic_path 										PostMmbProfNftCrdImgUrl
						, mmb_info.nick 											PostMmbNick
						, cp.regdt													PostRegdt
						, cp.file_apnd_yn 											FileApndYn
						, cp.vot_yn 												VotYn
						, if(cp.vot_yn = ?, ?, ifnull(mpv.mmb_vot_st_cd, ?))		MmbVotStCd
						, if(cp.vot_yn = ?, ?, ifnull(ccimvsc.com_cd_nm, ?))		MmbVotStNm
						, if(date_format(pv.vot_enddt, '%Y-%m-%d %H:%i:%S') < date_format(now(), '%Y-%m-%d %H:%i:%S'), ?, pv.vot_st_cd)				VotStCd
						, if(date_format(pv.vot_enddt, '%Y-%m-%d %H:%i:%S') < date_format(now(), '%Y-%m-%d %H:%i:%S'), ?, ccivsc.com_cd_nm)			VotStNm
						, cp.file_tot_cnt 											FileTotCnt
						, cp.coment_tot_cnt 										ComentTotCnt
						, cp.coment_wrtg_yn 										ComentWrtgYn
						, cp.sscrp_post_inq_yn 										BdyRlseYn
						, cp.sscrp_coment_inq_yn 									ComentRlseYn
						, if(isnull(nullif(mb.blk_mmb_reg_id, '')), ?, ?) 			BlkMmbYn
						, ? MmbPostSscrpYn
						, '' SscrpPlanNo
						, '' SscrpPlanNm
						, 0 SscrpPlanLvl
						, '' SscrpPlanStCd
						, '' MmbSscrpStCd
						, ? MmbSscrpStrdt
						, ? MmbSscrpEnddt
						`,
			// 회원투표상태코드 : 투표전
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYet,
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYetNm,
			// 투표상태 : 종료
			bcnmafiacart.VotEnded, bcnmafiacart.VotEndedNm,
			// 차단회원
			bcnmafiacart.FlagN, bcnmafiacart.FlagY,
			// 회원게시물구독여부
			bcnmafiacart.FlagN,
			// 멤버구독시작일, 멤버구독종료일 : 카르텔 비가입자의 구독정보가 없으므로 nil
			nil, nil,
		).
		Table(`(select * from cart_post where bltn_no = ?) cp`, pRequest.BltnNo).
		// 게시판 상태 : 사용중, 숏플
		Joins(`inner join (select * from cart_brd where brd_no = ? and brd_st_cd = ? and brd_typ_cd = ?) cb
					on cb.cart_brd_reg_id = cp.cart_brd_reg_id`,
			pRequest.BrdNo, bcnmafiacart.CartBrdUsing, bcnmafiacart.CartBrdTypeShortPle).
		// 카르텔 상태 운영중
		Joins(`inner join (select * from cart where cart_no = ? and cart_st_cd = ?) c
					on c.cart_reg_id = cb.cart_reg_id`, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 게시물 투표 : vot_st_cd 로 판단하여야 하지만, 현재로써는 완료상태로 바꿔주는 트리거가 없어 완료상태가 안되기 때문에 종료일로 판단
		Joins(`left join (select * from post_vot) pv
					on pv.cart_post_reg_id = cp.cart_post_reg_id`).
		// 회원의 게시물 투표 : 투표함
		Joins(`left join (select * from mmb_post_vot where cart_reg_id = ? and mmb_reg_id = ? and mmb_vot_st_cd = ?) mpv
					on mpv.cart_reg_id = c.cart_reg_id
					and mpv.post_vot_reg_id = pv.post_vot_reg_id`, myDbmlCart.CartRegId, pMmbInfo.MmbRegId, bcnmafiacart.MmbVotStVoted).
		// 회원 투표 상태
		Joins(`left join com_cd_info ccimvsc
          			on mpv.mmb_vot_st_cd = ccimvsc.com_cd`).
		// 투표 상태
		Joins(`left join com_cd_info ccivsc
          			on pv.vot_st_cd = ccivsc.com_cd`).
		// 회원의 상태는 필터링 하지 않음
		Joins(`inner join mmb_info
					on mmb_info.mmb_reg_id = cp.mmb_reg_id`).
		// 차단회원
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mb
         			on mb.blk_mmb_reg_id = mmb_info.mmb_reg_id`, pMmbInfo.MmbRegId).
		// 게시자의 프로필 이미지
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mpi
                		on mpi.mmb_reg_id = mmb_info.mmb_reg_id`,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList])).
		Joins(`left join post_vot
					on pv.cart_post_reg_id = cp.cart_post_reg_id`)
	preValid = crdValid.Find(&post)
	err = preValid.Error
	if err != nil {
		encNew.SetTag("PostInquiry --> Find(&post)").
			SetErrCode(bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg).SetErr(err)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	preValid = nil

	// 게시물 상태에 따른 오류 처리
	enc = getErrorMsgForCartPostStV110(pMmbInfo, post.CartPostRegId, post.CartPostStCd)
	utility.EncConverter(enc, encNew)
	if encNew.ErrCode() != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "InqPostInfo --> getErrorMsgForCartPostStV110()", encNew.Msg())
		return reply, false, encNew.Code(), encNew.Msg()
	}
	// 차단회원의 게시물은 조회 불가
	if IsTrue(post.BlkMmbYn) {
		encNew.SetTag("PostInquiry --> IsTrue(post.BlkMmbYn)").
			SetErrCode(bcnmafiacommon.E001201112, bcnmafiacommon.E001201112Caus, bcnmafiacommon.E001201112Msg).Log()
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 게시물 첨부파일목록
	// ApndFileUrl : 구독게시물이 아닌 첨부파일인 경우에만 값이 있음.
	// 구독이미지는 조합에 의해 'SSC-02-006	구독 게시글 첨부파일 다운로드' API 를 통해 이미지를 조회함.
	// 이미지는 이미지 크기에 따라 분할 될 수 있음
	if IsTrue(post.FileApndYn) {
		postFiles = PostFilesInquiry(db, pMmbInfo, encNew,
			post.CartPostRegId,    // 게시물등록아이디
			bcnmafiacart.ImgSize1, // 이미지 해상도 코드
			IsTrue(post.BlkMmbYn), // 차단회원여부
			IsSame(post.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp), // 구독게시판 여부
			IsTrue(post.BdyRlseYn),                               // 게시물 내용 공개 여부 - 미구현
			IsTrue(post.AdminAuthYn),                             // 운영자 여부
			post.MmbPostSscrpYn,                                  // 구독 여부. 비어 있는 경우 카르텔 미가입자 또는 일반 게시물
		)
	}

	if len(postFiles) < 1 || postFiles == nil {
		postFiles = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
	}

	if IsTrue(post.VotYn) {
		var votsNItems []bmlmafiacart.VotNItemForPostInfoInq
		// 투표정보와 항목목록 조회
		err = db.Select(`pv.post_vot_no 							PostVotNo
						, pv.post_vot_reg_id 							PostVotRegId
						, pv.cart_post_reg_id 							CartPostRegId
						, pv.vot_title 									VotTitle
						, pv.vot_enddt 									VotEndDtm
						, pv.vot_typ_cd 								VotTypCd
						, pv.vot_st_cd 									VotStCd
						, post_vot_item.vot_item_no 					VotItemNo
						, post_vot_item.item_nm 						VotItemNm
						, post_vot_item.vot_cnt 						VotCnt
						, post_vot_item_file.file_logic_path 			VotImgUrl
						, if(mpv.post_vot_reg_id is not null, 'Y', 'N') VotCpltYn
						`).
			Table(`(select * from post_vot where cart_post_reg_id = ?) pv`, post.CartPostRegId).
			Joins(`inner join post_vot_item
					on post_vot_item.post_vot_reg_id = pv.post_vot_reg_id`).
			Joins(`left join post_vot_item_file
					on post_vot_item_file.vot_item_reg_id = post_vot_item.vot_item_reg_id`).
			Joins(`left join (select distinct post_vot_reg_id from mmb_post_vot where cart_reg_id = ? and mmb_reg_id = ?) mpv
					on pv.post_vot_reg_id = mpv.post_vot_reg_id`, myDbmlCart.CartRegId, pMmbInfo.MmbRegId).
			Order(`pv.moddt desc, pv.regdt desc, post_vot_item.srt_seq asc, post_vot_item_file.reg_seq asc`).
			Scan(&votsNItems).Error
		if err != nil {
			encNew.SetTag("PostInquiry --> Scan(&votsNItems)").
				SetErrCode(bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg).
				SetErr(err).
				Logs(votsNItems)
			return reply, false, encNew.Code(), encNew.Msg()
		}
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostInfoInq --> Scan(&votsNItems)", votsNItems)

		for i, v := range votsNItems {
			if i == 0 {
				votInfo.PostVotNo = v.PostVotNo
				votInfo.VotTitle = v.VotTitle
				votInfo.VotEndDtm = v.VotEndDtm
				votInfo.VotTypCd = v.VotTypCd
				votInfo.VotCpltYn = v.VotCpltYn
			}
			vots = append(vots, bmlmafiacart.VotItemForPostInfoInq{
				VotItemNo: v.VotItemNo,
				VotItemNm: v.VotItemNm,
				VotCnt:    v.VotCnt,
				VotImgUrl: v.VotImgUrl,
			})
			votPtcnPpleCnt = votPtcnPpleCnt + v.VotCnt
		}

		// DB 시간 조회
		srvrTime, _ = utility.GetSrvrTime(db)
		// 투표종료일시
		votEndDtm, err = time.Parse(time.RFC3339, votInfo.VotEndDtm)
		// 종료일시가 값이 없어도 오류
		if err != nil || len(votInfo.VotEndDtm) < 1 {
			encNew.SetTag("PostInquiry --> len(votInfo.VotEndDtm) < 1").
				SetErrCode(bcnmafiacommon.E001201145, bcnmafiacommon.E001201145Caus, bcnmafiacommon.E001201145Msg).
				SetErr(err).
				Logs(votInfo.VotEndDtm)
			return reply, false, encNew.Code(), encNew.Msg()
		}

		// 투표종료를 자동으로 정보 갱신하는 기능이 없기 때문에 누군가가 게시물을 볼 때 갱신하도록 함
		// 투표상태코드를 갱신 : 투표종료일이 지난 경우
		if srvrTime.After(votEndDtm) {
			// 투표상태코드가 종료가 아닌 경우 종료로 업데이트
			if strings.Compare(votsNItems[0].VotStCd, bcnmafiacart.VotEnded) != 0 {
				// 게시물투표 업데이트
				var postVot dbmlmafiacart.PostVot
				postVot.PostVotRegId = votsNItems[0].PostVotRegId
				postVot.CartPostRegId = votsNItems[0].CartPostRegId
				postVot.VotTitle = votsNItems[0].VotTitle
				postVot.VotTypCd = votsNItems[0].VotTypCd
				postVot.VotStCd = bcnmafiacart.VotEnded
				crdValid = db.Updates(&postVot)
				if err != nil {
					encNew.SetTag("PostInquiry --> Updates(&postVot)").
						SetErrCode(bcnmafiacommon.E001201146, bcnmafiacommon.E001201146Caus, bcnmafiacommon.E001201146Msg).
						SetErr(err).
						Logs(postVot)
					return reply, false, encNew.Code(), encNew.Msg()
				}
				if crdValid.RowsAffected < 1 {
					encNew.SetTag("PostInquiry --> Updates(&postVot) crdValid.RowsAffected < 1").
						SetErrCode(bcnmafiacommon.E001201147, bcnmafiacommon.E001201147Caus, bcnmafiacommon.E001201147Msg).
						Logs(postVot)
					return reply, false, encNew.Code(), encNew.Msg()
				}
				crdValid = nil
			}
		}
	}

	if len(vots) < 1 || vots == nil {
		vots = make([]bmlmafiacart.VotItemForPostInfoInq, 0)
	}

	post.VotPtcnPpleCnt = votPtcnPpleCnt // 투표참여인원수

	// 공감목록 조회
	err = db.Select(`mmb_info.mmb_no 				SymptyMmbNo
						, mpi.file_logic_path 				SymptyMmbProfNftCrdImgUrl
						, mmb_post_sympty.sympty_icon_cd 	SymptyIconCd
						`).
		Table(`(select * from mmb_post_sympty where cart_post_reg_id = ?) mmb_post_sympty`, post.CartPostRegId). // 게시물등록아이디
		Joins(`inner join mmb_info
					on mmb_info.mmb_reg_id = mmb_post_sympty.mmb_reg_id`).
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mpi
                		on mpi.mmb_reg_id = mmb_info.mmb_reg_id`,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostSympaty])).
		Order(`mmb_post_sympty.regdt desc`).
		Scan(&sympties).Error
	if err != nil {
		encNew.SetTag("PostInquiry --> Scan(&sympties)").
			SetErrCode(bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg).SetErr(err)
		return reply, false, encNew.Code(), encNew.Msg()
	}

	if len(sympties) < 1 || sympties == nil {
		sympties = make([]bmlmafiacart.SymptyForPostInfoInq, 0)
	}

	if post.ComentTotCnt > 0 {
		subQFrom = db.Select(`post_coment.coment_no      ComentNo
                     , post_coment.coment_reg_id
                     , post_coment.prts_coment_reg_id
                     , pc.coment_no               				UprComentNo
                     , mmb_info.mmb_no            				ComentMmbNo
                     , mmb_info.mmb_st_cd          				ComentMmbStCd
                     , mmb_info.nick              				ComentMmbNick
                     , post_coment.coment_lvl     				ComentLvl
                     , mpi.file_logic_path 				ComentMmbProfNftCrdImgUrl
                     , if(post_coment.del_yn = 'Y' or !isnull(nullif(mb.blk_mmb_reg_id, '')), '', post_coment.coment)         Coment
                     , if(post_coment.del_yn = 'Y' or !isnull(nullif(mb.blk_mmb_reg_id, '')), '', post_coment.coment_img_url) ComentImgUrl
					 , post_coment.del_yn 		  				ComentDelYn
					 , if(isnull(nullif(mb.blk_mmb_reg_id, '')), 'N', 'Y') BlkMmbYn
                     , post_coment.regdt          				Regdt
					 `).
			Model(&postComent).
			Joins(`left join post_coment pc
						on pc.coment_reg_id = post_coment.prts_coment_reg_id`).
			Joins(`inner join (select * from cart_post where bltn_no = ?) cp
 						on cp.cart_post_reg_id = post_coment.cart_post_reg_id`, pRequest.BltnNo).
			Joins(`inner join (select * from cart_brd where brd_no = ?) cb
    					on cb.cart_brd_reg_id = cp.cart_brd_reg_id`, pRequest.BrdNo).
			Joins(`inner join (select * from cart where cart_no = ?) c
						on c.cart_reg_id = cb.cart_reg_id`, pRequest.CartNo).
			Joins(`inner join mmb_info
						on mmb_info.mmb_reg_id = post_coment.mmb_reg_id`).
			Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mb
         				on mb.blk_mmb_reg_id = mmb_info.mmb_reg_id`, pMmbInfo.MmbRegId).
			Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mpi
                		on mpi.mmb_reg_id = mmb_info.mmb_reg_id`,
				string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostComent]))

		subQParent = db.Select(`a.ComentNo
               , a.coment_reg_id
               , a.prts_coment_reg_id
               , a.UprComentNo
               , a.ComentMmbNo
               , a.ComentMmbStCd
               , a.ComentMmbNick
               , a.ComentLvl
               , a.ComentMmbProfNftCrdImgUrl
               , a.Coment
               , a.ComentImgUrl
			   , a.ComentDelYn
               , a.BlkMmbYn
               , a.Regdt
               , ROW_NUMBER() OVER (PARTITION BY a.ComentLvl ORDER BY a.Regdt asc) AS ordstr`).
			Table(`(?) a`, subQFrom).
			Where(`a.ComentLvl = ?`, bcnmafiacart.TopCommentLevel)

		subQChild = db.Select(`p.ComentNo
               , p.coment_reg_id
               , p.prts_coment_reg_id
               , p.UprComentNo
               , p.ComentMmbNo
               , p.ComentMmbStCd
               , p.ComentMmbNick
               , p.ComentLvl
               , p.ComentMmbProfNftCrdImgUrl
               , p.Coment
               , p.ComentImgUrl
			   , p.ComentDelYn
               , p.BlkMmbYn
               , p.Regdt
               , c.ordstr`).
			Table(`cte c`).
			Joins(`inner join (?) p on c.coment_reg_id = p.prts_coment_reg_id`, subQFrom)

		err = db.Scopes(utility.MblePaginate(1, 10, `ordstr, ComentLvl, Regdt`)).
			Raw(`with recursive cte (ComentNo
					, coment_reg_id
					, prts_coment_reg_id
					, UprComentNo
					, ComentMmbNo
					, ComentMmbStCd
					, ComentMmbNick
					, ComentLvl
					, ComentMmbProfNftCrdImgUrl
					, Coment
					, ComentImgUrl
					, ComentDelYn
					, BlkMmbYn
					, Regdt
					, ordstr
				) as (
					(?) union all (?)
				) select * from cte order by ordstr, ComentLvl, Regdt`, subQParent, subQChild).
			Scan(&coments).Error
		if err != nil {
			encNew.SetTag("PostInquiry --> Scan(&coments)").
				SetErrCode(bcnmafiacommon.E001201065, bcnmafiacommon.E001201065Caus, bcnmafiacommon.E001201065Msg).SetErr(err)
			return reply, false, encNew.Code(), encNew.Msg()
		}
	}

	if len(coments) < 1 || coments == nil {
		coments = make([]bmlmafiacart.ComentForPostInfoInq, 0)
	}

	_ = utility.RecastStruct(post, &reply)
	reply.PostFileList = postFiles
	reply.SymptyList = sympties
	reply.ComentList = coments
	reply.VotInfo = votInfo
	reply.VotList = vots

	return reply, true, "", ""
}

// ShtplPostInfoInqNonCheckSt : 숏플 등록/수정에서 호출하는 서비스(SHTP-02-004 숏플 게시물 정보 조회와 동일하지만, 상태체크를 무시함)
// @Summary : 게시물 상태 체크하지 않음
// @Description : 등록/수정시 조회하기 위한 서비스
func ShtplPostInfoInqNonCheckSt(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostInfoInqReq) (bmlmafiacart.PostInfoInqReply4PostRegV130, bool, string, string) {

	// 개설자, 운영자 확인 및 각종 처리에 필요한 정보 조회
	var (
		reply bmlmafiacart.PostInfoInqReply4PostRegV130

		myDbmlCart                 dbmlmafiacart.Cart
		myDbmlMmbNtryCartInfo      dbmlmafiacart.MmbNtryCartInfo
		myDbmlMmbNtryCartAdminInfo dbmlmafiacart.MmbNtryCartAdminInfo
		myDbmlCartMmbGrd           dbmlmafiacart.CartMmbGrd
		myDbmlSscrpPlan            dbmlmafiassc.SscrpPlan
		myDbmlMmbSscrpPlan         dbmlmafiassc.MmbSscrpPlan

		postComent dbmlmafiacart.PostComent

		srvrTime, votEndDtm time.Time
		//enc                 *utility.ErrNCode
		err            error
		preValid       *gorm.DB
		crdValid       *gorm.DB
		subQFrom       *gorm.DB
		subQParent     *gorm.DB
		subQChild      *gorm.DB
		votPtcnPpleCnt int64 = 0 // 투표참여수

		post      bmlmafiacart.PostInfoForPostInfoInqV120
		postFiles []bmlmafiacart.PostFileForPostInfoInqV120
		sympties  []bmlmafiacart.SymptyForPostInfoInq
		coments   []bmlmafiacart.ComentForPostInfoInq
		votInfo   bmlmafiacart.VotInfoForPostInfoInq
		vots      []bmlmafiacart.VotItemForPostInfoInq

		encNew *utility.ErrNCode
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 카르텔과 카르텔가입정보 조회 - 카르텔 비가입이면 정보 없음
	getCartNEntryNonAuthCheck(db, pMmbInfo, encNew, pRequest.CartNo,
		&myDbmlCart, &myDbmlMmbNtryCartInfo, &myDbmlMmbNtryCartAdminInfo, &myDbmlCartMmbGrd, &myDbmlSscrpPlan, &myDbmlMmbSscrpPlan)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	crdValid = db.
		Select(`cp.cart_post_reg_id											CartPostRegId
						, cp.post_st_cd 											CartPostStCd
						, cb.brd_no 												BrdNo
						, cb.brd_typ_cd 											BrdTypCd
						, cp.bltn_no 												BltnNo
						, cp.title	 												PostTitle
						, if(isnull(nullif(mb.blk_mmb_reg_id, '')), cp.ctt, '')		PostCtt
						, mmb_info.mmb_no 											PostMmbNo
						, mmb_info.mmb_st_cd 										PostMmbStCd
						, mpi.file_logic_path 										PostMmbProfNftCrdImgUrl
						, mmb_info.nick 											PostMmbNick
						, cp.regdt													PostRegdt
						, cp.file_apnd_yn 											FileApndYn
						, cp.vot_yn 												VotYn
						, if(cp.vot_yn = ?, ?, ifnull(mpv.mmb_vot_st_cd, ?))		MmbVotStCd
						, if(cp.vot_yn = ?, ?, ifnull(ccimvsc.com_cd_nm, ?))		MmbVotStNm
						, if(date_format(pv.vot_enddt, '%Y-%m-%d %H:%i:%S') < date_format(now(), '%Y-%m-%d %H:%i:%S'), ?, pv.vot_st_cd)				VotStCd
						, if(date_format(pv.vot_enddt, '%Y-%m-%d %H:%i:%S') < date_format(now(), '%Y-%m-%d %H:%i:%S'), ?, ccivsc.com_cd_nm)			VotStNm
						, cp.file_tot_cnt 											FileTotCnt
						, cp.coment_tot_cnt 										ComentTotCnt
						, cp.coment_wrtg_yn 										ComentWrtgYn
						, cp.sscrp_post_inq_yn 										BdyRlseYn
						, cp.sscrp_coment_inq_yn 									ComentRlseYn
						, if(isnull(nullif(mb.blk_mmb_reg_id, '')), ?, ?) 			BlkMmbYn
						, ? MmbPostSscrpYn
						, '' SscrpPlanNo
						, '' SscrpPlanNm
						, 0 SscrpPlanLvl
						, '' SscrpPlanStCd
						, '' MmbSscrpStCd
						, ? MmbSscrpStrdt
						, ? MmbSscrpEnddt
						`,
			// 회원투표상태코드 : 투표전
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYet,
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYetNm,
			// 투표상태 : 종료
			bcnmafiacart.VotEnded, bcnmafiacart.VotEndedNm,
			// 차단회원
			bcnmafiacart.FlagN, bcnmafiacart.FlagY,
			// 회원게시물구독여부
			bcnmafiacart.FlagN,
			// 멤버구독시작일, 멤버구독종료일 : 카르텔 비가입자의 구독정보가 없으므로 nil
			nil, nil,
		).
		Table(`(select * from cart_post where bltn_no = ?) cp`, pRequest.BltnNo).
		// 게시판 상태 : 사용중, 숏플
		Joins(`inner join (select * from cart_brd where brd_no = ? and brd_st_cd = ? and brd_typ_cd = ?) cb
					on cb.cart_brd_reg_id = cp.cart_brd_reg_id`,
			pRequest.BrdNo, bcnmafiacart.CartBrdUsing, bcnmafiacart.CartBrdTypeShortPle).
		// 카르텔 상태 운영중
		Joins(`inner join (select * from cart where cart_no = ? and cart_st_cd = ?) c
					on c.cart_reg_id = cb.cart_reg_id`, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 게시물 투표 : vot_st_cd 로 판단하여야 하지만, 현재로써는 완료상태로 바꿔주는 트리거가 없어 완료상태가 안되기 때문에 종료일로 판단
		Joins(`left join (select * from post_vot) pv
					on pv.cart_post_reg_id = cp.cart_post_reg_id`).
		// 회원의 게시물 투표 : 투표함
		Joins(`left join (select * from mmb_post_vot where cart_reg_id = ? and mmb_reg_id = ? and mmb_vot_st_cd = ?) mpv
					on mpv.cart_reg_id = c.cart_reg_id
					and mpv.post_vot_reg_id = pv.post_vot_reg_id`, myDbmlCart.CartRegId, pMmbInfo.MmbRegId, bcnmafiacart.MmbVotStVoted).
		// 회원 투표 상태
		Joins(`left join com_cd_info ccimvsc
          			on mpv.mmb_vot_st_cd = ccimvsc.com_cd`).
		// 투표 상태
		Joins(`left join com_cd_info ccivsc
          			on pv.vot_st_cd = ccivsc.com_cd`).
		// 회원의 상태는 필터링 하지 않음
		Joins(`inner join mmb_info
					on mmb_info.mmb_reg_id = cp.mmb_reg_id`).
		// 차단회원
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mb
         			on mb.blk_mmb_reg_id = mmb_info.mmb_reg_id`, pMmbInfo.MmbRegId).
		// 게시자의 프로필 이미지
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mpi
                		on mpi.mmb_reg_id = mmb_info.mmb_reg_id`,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList])).
		Joins(`left join post_vot
					on pv.cart_post_reg_id = cp.cart_post_reg_id`)
	preValid = crdValid.Find(&post)
	err = preValid.Error
	if err != nil {
		encNew.SetTag("PostInquiry --> Find(&post)").
			SetErrCode(bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg).SetErr(err)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	preValid = nil

	//// 게시물 상태에 따른 오류 처리
	//enc = getErrorMsgForCartPostStV110(pMmbInfo, post.CartPostRegId, post.CartPostStCd)
	//utility.EncConverter(enc, encNew)
	//if encNew.ErrCode() != nil {
	//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "InqPostInfo --> getErrorMsgForCartPostStV110()", encNew.Msg())
	//	return reply, false, encNew.Code(), encNew.Msg()
	//}
	// 차단회원의 게시물은 조회 불가
	if IsTrue(post.BlkMmbYn) {
		encNew.SetTag("PostInquiry --> IsTrue(post.BlkMmbYn)").
			SetErrCode(bcnmafiacommon.E001201112, bcnmafiacommon.E001201112Caus, bcnmafiacommon.E001201112Msg).Log()
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 게시물 첨부파일목록
	// ApndFileUrl : 구독게시물이 아닌 첨부파일인 경우에만 값이 있음.
	// 구독이미지는 조합에 의해 'SSC-02-006	구독 게시글 첨부파일 다운로드' API 를 통해 이미지를 조회함.
	// 이미지는 이미지 크기에 따라 분할 될 수 있음
	if IsTrue(post.FileApndYn) {
		postFiles = PostFilesInquiry(db, pMmbInfo, encNew,
			post.CartPostRegId,    // 게시물등록아이디
			bcnmafiacart.ImgSize1, // 이미지 해상도 코드
			IsTrue(post.BlkMmbYn), // 차단회원여부
			IsSame(post.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp), // 구독게시판 여부
			IsTrue(post.BdyRlseYn),                               // 게시물 내용 공개 여부 - 미구현
			IsTrue(post.AdminAuthYn),                             // 운영자 여부
			post.MmbPostSscrpYn,                                  // 구독 여부. 비어 있는 경우 카르텔 미가입자 또는 일반 게시물
		)
	}

	if len(postFiles) < 1 || postFiles == nil {
		postFiles = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
	}

	if IsTrue(post.VotYn) {
		var votsNItems []bmlmafiacart.VotNItemForPostInfoInq
		// 투표정보와 항목목록 조회
		err = db.Select(`pv.post_vot_no 							PostVotNo
						, pv.post_vot_reg_id 							PostVotRegId
						, pv.cart_post_reg_id 							CartPostRegId
						, pv.vot_title 									VotTitle
						, pv.vot_enddt 									VotEndDtm
						, pv.vot_typ_cd 								VotTypCd
						, pv.vot_st_cd 									VotStCd
						, post_vot_item.vot_item_no 					VotItemNo
						, post_vot_item.item_nm 						VotItemNm
						, post_vot_item.vot_cnt 						VotCnt
						, post_vot_item_file.file_logic_path 			VotImgUrl
						, if(mpv.post_vot_reg_id is not null, 'Y', 'N') VotCpltYn
						`).
			Table(`(select * from post_vot where cart_post_reg_id = ?) pv`, post.CartPostRegId).
			Joins(`inner join post_vot_item
					on post_vot_item.post_vot_reg_id = pv.post_vot_reg_id`).
			Joins(`left join post_vot_item_file
					on post_vot_item_file.vot_item_reg_id = post_vot_item.vot_item_reg_id`).
			Joins(`left join (select distinct post_vot_reg_id from mmb_post_vot where cart_reg_id = ? and mmb_reg_id = ?) mpv
					on pv.post_vot_reg_id = mpv.post_vot_reg_id`, myDbmlCart.CartRegId, pMmbInfo.MmbRegId).
			Order(`pv.moddt desc, pv.regdt desc, post_vot_item.srt_seq asc, post_vot_item_file.reg_seq asc`).
			Scan(&votsNItems).Error
		if err != nil {
			encNew.SetTag("PostInquiry --> Scan(&votsNItems)").
				SetErrCode(bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg).
				SetErr(err).
				Logs(votsNItems)
			return reply, false, encNew.Code(), encNew.Msg()
		}
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostInfoInq --> Scan(&votsNItems)", votsNItems)

		for i, v := range votsNItems {
			if i == 0 {
				votInfo.PostVotNo = v.PostVotNo
				votInfo.VotTitle = v.VotTitle
				votInfo.VotEndDtm = v.VotEndDtm
				votInfo.VotTypCd = v.VotTypCd
				votInfo.VotCpltYn = v.VotCpltYn
			}
			vots = append(vots, bmlmafiacart.VotItemForPostInfoInq{
				VotItemNo: v.VotItemNo,
				VotItemNm: v.VotItemNm,
				VotCnt:    v.VotCnt,
				VotImgUrl: v.VotImgUrl,
			})
			votPtcnPpleCnt = votPtcnPpleCnt + v.VotCnt
		}

		// DB 시간 조회
		srvrTime, _ = utility.GetSrvrTime(db)
		// 투표종료일시
		votEndDtm, err = time.Parse(time.RFC3339, votInfo.VotEndDtm)
		// 종료일시가 값이 없어도 오류
		if err != nil || len(votInfo.VotEndDtm) < 1 {
			encNew.SetTag("PostInquiry --> len(votInfo.VotEndDtm) < 1").
				SetErrCode(bcnmafiacommon.E001201145, bcnmafiacommon.E001201145Caus, bcnmafiacommon.E001201145Msg).
				SetErr(err).
				Logs(votInfo.VotEndDtm)
			return reply, false, encNew.Code(), encNew.Msg()
		}

		// 투표종료를 자동으로 정보 갱신하는 기능이 없기 때문에 누군가가 게시물을 볼 때 갱신하도록 함
		// 투표상태코드를 갱신 : 투표종료일이 지난 경우
		if srvrTime.After(votEndDtm) {
			// 투표상태코드가 종료가 아닌 경우 종료로 업데이트
			if strings.Compare(votsNItems[0].VotStCd, bcnmafiacart.VotEnded) != 0 {
				// 게시물투표 업데이트
				var postVot dbmlmafiacart.PostVot
				postVot.PostVotRegId = votsNItems[0].PostVotRegId
				postVot.CartPostRegId = votsNItems[0].CartPostRegId
				postVot.VotTitle = votsNItems[0].VotTitle
				postVot.VotTypCd = votsNItems[0].VotTypCd
				postVot.VotStCd = bcnmafiacart.VotEnded
				crdValid = db.Updates(&postVot)
				if err != nil {
					encNew.SetTag("PostInquiry --> Updates(&postVot)").
						SetErrCode(bcnmafiacommon.E001201146, bcnmafiacommon.E001201146Caus, bcnmafiacommon.E001201146Msg).
						SetErr(err).
						Logs(postVot)
					return reply, false, encNew.Code(), encNew.Msg()
				}
				if crdValid.RowsAffected < 1 {
					encNew.SetTag("PostInquiry --> Updates(&postVot) crdValid.RowsAffected < 1").
						SetErrCode(bcnmafiacommon.E001201147, bcnmafiacommon.E001201147Caus, bcnmafiacommon.E001201147Msg).
						Logs(postVot)
					return reply, false, encNew.Code(), encNew.Msg()
				}
				crdValid = nil
			}
		}
	}

	if len(vots) < 1 || vots == nil {
		vots = make([]bmlmafiacart.VotItemForPostInfoInq, 0)
	}

	post.VotPtcnPpleCnt = votPtcnPpleCnt // 투표참여인원수

	// 공감목록 조회
	err = db.Select(`mmb_info.mmb_no 				SymptyMmbNo
						, mpi.file_logic_path 				SymptyMmbProfNftCrdImgUrl
						, mmb_post_sympty.sympty_icon_cd 	SymptyIconCd
						`).
		Table(`(select * from mmb_post_sympty where cart_post_reg_id = ?) mmb_post_sympty`, post.CartPostRegId). // 게시물등록아이디
		Joins(`inner join mmb_info
					on mmb_info.mmb_reg_id = mmb_post_sympty.mmb_reg_id`).
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mpi
                		on mpi.mmb_reg_id = mmb_info.mmb_reg_id`,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostSympaty])).
		Order(`mmb_post_sympty.regdt desc`).
		Scan(&sympties).Error
	if err != nil {
		encNew.SetTag("PostInquiry --> Scan(&sympties)").
			SetErrCode(bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg).SetErr(err)
		return reply, false, encNew.Code(), encNew.Msg()
	}

	if len(sympties) < 1 || sympties == nil {
		sympties = make([]bmlmafiacart.SymptyForPostInfoInq, 0)
	}

	if post.ComentTotCnt > 0 {
		subQFrom = db.Select(`post_coment.coment_no      ComentNo
                     , post_coment.coment_reg_id
                     , post_coment.prts_coment_reg_id
                     , pc.coment_no               				UprComentNo
                     , mmb_info.mmb_no            				ComentMmbNo
                     , mmb_info.mmb_st_cd          				ComentMmbStCd
                     , mmb_info.nick              				ComentMmbNick
                     , post_coment.coment_lvl     				ComentLvl
                     , mpi.file_logic_path 				ComentMmbProfNftCrdImgUrl
                     , if(post_coment.del_yn = 'Y' or !isnull(nullif(mb.blk_mmb_reg_id, '')), '', post_coment.coment)         Coment
                     , if(post_coment.del_yn = 'Y' or !isnull(nullif(mb.blk_mmb_reg_id, '')), '', post_coment.coment_img_url) ComentImgUrl
					 , post_coment.del_yn 		  				ComentDelYn
					 , if(isnull(nullif(mb.blk_mmb_reg_id, '')), 'N', 'Y') BlkMmbYn
                     , post_coment.regdt          				Regdt
					 `).
			Model(&postComent).
			Joins(`left join post_coment pc
						on pc.coment_reg_id = post_coment.prts_coment_reg_id`).
			Joins(`inner join (select * from cart_post where bltn_no = ?) cp
 						on cp.cart_post_reg_id = post_coment.cart_post_reg_id`, pRequest.BltnNo).
			Joins(`inner join (select * from cart_brd where brd_no = ?) cb
    					on cb.cart_brd_reg_id = cp.cart_brd_reg_id`, pRequest.BrdNo).
			Joins(`inner join (select * from cart where cart_no = ?) c
						on c.cart_reg_id = cb.cart_reg_id`, pRequest.CartNo).
			Joins(`inner join mmb_info
						on mmb_info.mmb_reg_id = post_coment.mmb_reg_id`).
			Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mb
         				on mb.blk_mmb_reg_id = mmb_info.mmb_reg_id`, pMmbInfo.MmbRegId).
			Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mpi
                		on mpi.mmb_reg_id = mmb_info.mmb_reg_id`,
				string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostComent]))

		subQParent = db.Select(`a.ComentNo
               , a.coment_reg_id
               , a.prts_coment_reg_id
               , a.UprComentNo
               , a.ComentMmbNo
               , a.ComentMmbStCd
               , a.ComentMmbNick
               , a.ComentLvl
               , a.ComentMmbProfNftCrdImgUrl
               , a.Coment
               , a.ComentImgUrl
			   , a.ComentDelYn
               , a.BlkMmbYn
               , a.Regdt
               , ROW_NUMBER() OVER (PARTITION BY a.ComentLvl ORDER BY a.Regdt asc) AS ordstr`).
			Table(`(?) a`, subQFrom).
			Where(`a.ComentLvl = ?`, bcnmafiacart.TopCommentLevel)

		subQChild = db.Select(`p.ComentNo
               , p.coment_reg_id
               , p.prts_coment_reg_id
               , p.UprComentNo
               , p.ComentMmbNo
               , p.ComentMmbStCd
               , p.ComentMmbNick
               , p.ComentLvl
               , p.ComentMmbProfNftCrdImgUrl
               , p.Coment
               , p.ComentImgUrl
			   , p.ComentDelYn
               , p.BlkMmbYn
               , p.Regdt
               , c.ordstr`).
			Table(`cte c`).
			Joins(`inner join (?) p on c.coment_reg_id = p.prts_coment_reg_id`, subQFrom)

		err = db.Scopes(utility.MblePaginate(1, 10, `ordstr, ComentLvl, Regdt`)).
			Raw(`with recursive cte (ComentNo
					, coment_reg_id
					, prts_coment_reg_id
					, UprComentNo
					, ComentMmbNo
					, ComentMmbStCd
					, ComentMmbNick
					, ComentLvl
					, ComentMmbProfNftCrdImgUrl
					, Coment
					, ComentImgUrl
					, ComentDelYn
					, BlkMmbYn
					, Regdt
					, ordstr
				) as (
					(?) union all (?)
				) select * from cte order by ordstr, ComentLvl, Regdt`, subQParent, subQChild).
			Scan(&coments).Error
		if err != nil {
			encNew.SetTag("PostInquiry --> Scan(&coments)").
				SetErrCode(bcnmafiacommon.E001201065, bcnmafiacommon.E001201065Caus, bcnmafiacommon.E001201065Msg).SetErr(err)
			return reply, false, encNew.Code(), encNew.Msg()
		}
	}

	if len(coments) < 1 || coments == nil {
		coments = make([]bmlmafiacart.ComentForPostInfoInq, 0)
	}

	_ = utility.RecastStruct(post, &reply)
	reply.PostFileList = postFiles
	reply.SymptyList = sympties
	reply.ComentList = coments
	reply.VotInfo = votInfo
	reply.VotList = vots

	return reply, true, "", ""
}

// ShtplPostDclReq : SHTP-02-005 숏플 게시물 신고 요청
// @Summary :
// @Description :
func ShtplPostDclReq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostDclReq) (bmlmafiacart.PostDclReplyV110, bool, string, string) {

	var (
		reply    bmlmafiacart.PostDclReplyV110
		cartNBrd bmlmafiacart.CartNBrd

		mmbPostDcl dbmlmafiacart.MmbPostDcl
		cartPost   dbmlmafiacart.CartPost

		srvrTime time.Time
		enc      *utility.ErrNCode
		err      error

		crdValid *gorm.DB
	)

	cartNBrd, enc = /*CART-17-006	게시물  이동  요청*/ getCartNBrd(db, *pMmbInfo, pRequest.CartNo, pRequest.BrdNo)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostDcl --> getCartNBrdNEntryAfterCheckPostAuthV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostDcl --> cartNBrd", cartNBrd)

	// 게시물 조회
	cartPost.CartBrdRegId = cartNBrd.CartBrdRegId
	cartPost.BltnNo = pRequest.BltnNo
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostDcl --> Find(&cartPost)", cartPost)
	err = db.Limit(1).Find(&cartPost, &cartPost).
		Joins(`left join (select * from mmb_ntry_cart_info where cart_reg_id = ? and mmb_reg_id = ?) mnci
					on mnci.cart_reg_id = c.cart_reg_id`, cartNBrd.CartRegId, pMmbInfo.MmbRegId).
		// 카르텔 회원의 그룹에 따른 게시판 권한
		Joins(`inner join (select * from cart_brd_auth_info where del = ?) cbai
					on cbai.cart_brd_reg_id = cb.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY).
		Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostDcl --> Find(&cartPost)", bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostDcl --> Find(&cartPost)", cartPost)
	// 게시물 상태에 따른 오류 처리
	enc = getErrorMsgForCartPostStV110(pMmbInfo, cartPost.CartPostRegId, cartPost.PostStCd)
	if enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostDcl --> getErrorMsgForCartPostStV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	mmbPostDcl.CartPostRegId = cartPost.CartPostRegId
	mmbPostDcl.MmbRegId = pMmbInfo.MmbRegId
	// 게시물신고사유코드 검사
	b, e := ExistComCd(db, bcnmafiacart.CdGrpIdPostDclRsn, pRequest.PostDclRsnCd)
	if !b {
		enc = enc.NewTxSuccess(pMmbInfo, "PostComentReg --> pRequest.PostDclRsnCd", bcnmafiacommon.E001201996, bcnmafiacommon.E001201996Caus, bcnmafiacommon.E001201996Msg, e)
		return reply, false, enc.Code(), enc.Msg()
	}
	mmbPostDcl.PostDclRsnCd = pRequest.PostDclRsnCd
	mmbPostDcl.Rptdt = srvrTime
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostDcl --> upsert(&mmbPostDcl)", mmbPostDcl)
	// 댓글신고사유코드를 변경하여 신고할 경우를 대응하기 위한 upsert
	crdValid = db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "cart_post_reg_id"}, {Name: "mmb_reg_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"post_dcl_rsn_cd"}),
	}).Create(&mmbPostDcl)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostDcl --> upsert(&mmbPostDcl)", bcnmafiacommon.E001201053, bcnmafiacommon.E001201053Caus, bcnmafiacommon.E001201053Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostDcl --> upsert(&mmbPostDcl)", bcnmafiacommon.E001201054, bcnmafiacommon.E001201054Caus, bcnmafiacommon.E001201054Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	return reply, true, "", ""
}

// ShtplPostComentListInq : SHTP-03-001 숏플 댓글 목록 조회
// @Summary :
// @Description :
func ShtplPostComentListInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo,
	pRequest *bmlmafiashtp.ShtplPostComentListInqReq) (
	reply bmlmafiashtp.ShtplPostComentListInqReply, yn bool, errCd string, errMsg string) {
	var (
		encNew *utility.ErrNCode
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 게시물 조회
	reply.ComentList = PostCommentsInquiry(db, pMmbInfo, pRequest, encNew)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	return reply, true, "", ""
}

// ShtplVideoTrnfRsltProc : SHTP-04-001 숏플 동영상 변환 결과 처리
// @Summary :
// @Description : 두개의 람다로 동영상 변환이 수행되며, 2번 람다 처리 후의 결과가 이 API 로 전달됨
func ShtplVideoTrnfRsltProc(db *gorm.DB, pRequest *bmlmafiashtp.ShtplVideoTrnfRsltProcReq) (
	reply bmlmafiashtp.ShtplVideoTrnfRsltProcReply, yn bool, errCd string, errMsg string) {
	var (
		cartPost dbmlmafiacart.CartPost
		postFile dbmlmafiacart.PostFile

		shtplVideoTrnfRsltVo bmlmafiashtp.ShtplVideoTrnfRsltVo

		pMmbInfo bmlmafiamem.MmbInfo

		srvrTime     time.Time
		enc, encNew  *utility.ErrNCode
		crdValid, tx *gorm.DB
		err, txErr   error
	)

	encNew = utility.NewEnc(nil, bcncommon.SystemLogDebug)

	// 로그
	req, _ := json.Marshal(pRequest)
	encNew.CustomLogfs(bcncommon.SystemLogHookStreamJob, "ShtplVideoTrnfRsltProc --> ", "pRequest", string(req))

	// 게시물 조회
	crdValid = db.Select(`c.cart_st_cd			CartStCd
							, cb.brd_st_cd				BrdStCd
							, cci.com_cd_nm				PostStNm
							, cp.cart_post_reg_id 		CartPostRegId
							, cp.cart_brd_reg_id		CartBrdRegId
							, cp.prts_cart_post_reg_id	PrtsCartPostRegId
							, cp.post_lvl				PostLvl
							, cp.mmb_reg_id				MmbRegId
							, cp.bltn_no				BltnNo
							, cp.title					Title
							, cp.ctt					Ctt
							, cp.post_st_cd				PostStCd
							, cp.file_apnd_yn			FileApndYn
							, cp.vot_yn					VotYn
							, cp.file_tot_cnt			FileTotCnt
							, cp.coment_tot_cnt			ComentTotCnt
							, cp.coment_wrtg_yn			ComentWrtgYn
							, cp.sscrp_post_inq_yn		SscrpPostInqYn
							, cp.sscrp_coment_inq_yn	SscrpComentInqYn
							, cp.regdt					Regdt
							, cp.regr					Regr
							, cp.moddt					Moddt
							, cp.modifr					Modifr
							-- 첨부파일
							, pf.reg_seq				RegSeq
							, pf.post_file_no			PostFileNo
							, pf.apnd_file_dv_cd		ApndFileDvCd
							, pf.file_phyc_path			FilePhycPath
							, pf.file_logic_path		FileLogicPath
							, pf.file_nm				FileNm
							, pf.file_sz				FileSz
							, pf.trnf_id				TrnfId
							, pf.regdt					PfRegdt
							, pf.regr					PfRegr
							`).
		Table(`(select * from cart where cart_no = ?) c`, pRequest.CartNo).
		Joins(`inner join (select * from cart_brd where brd_no = ?) cb
				on cb.cart_reg_id = c.cart_reg_id`,
			pRequest.BrdNo).
		Joins(`inner join (select * from cart_post where bltn_no = ?) cp
				on cp.cart_brd_reg_id = cb.cart_brd_reg_id`,
			pRequest.BltnNo).
		Joins(`inner join (select * from post_file where post_file_no = ? and apnd_file_dv_cd = ?) pf
				on pf.cart_post_reg_id = cp.cart_post_reg_id`,
			pRequest.PostFileNo, bcnmafiacart.PostApndFileVideo).
		Joins(`inner join com_cd_info cci on cci.com_cd = cp.post_st_cd`)
	crdValid = crdValid.Find(&shtplVideoTrnfRsltVo)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("ShtplVideoTrnfRsltProc --> Find(&shtplVideoTrnfRsltVo)").
			SetErrCode(bcnmafiacommon.E002400007, bcnmafiacommon.E002400007Caus, bcnmafiacommon.E002400007Msg).SetErr(err)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("ShtplVideoTrnfRsltProc --> Find(&shtplVideoTrnfRsltVo)").
			SetErrCode(bcnmafiacommon.E002400008, bcnmafiacommon.E002400008Caus, bcnmafiacommon.E002400008Msg)
		encNew.CustomLogfs(bcncommon.SystemLogHookStreamJob, "ShtplVideoTrnfRsltProc --> Find(&shtplVideoTrnfRsltVo) before Updates(&cartPost)", "게시물의 상태코드 업데이트 전 해당 영상 파일 조회 실패 - 유효하지 않은 게시물 파일", string(req))
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	// 카르텔 상태에 따른 오류 확인
	enc = getErrorMsgForCartSt(pMmbInfo, shtplVideoTrnfRsltVo.CartStCd)
	utility.EncConverter(enc, encNew)
	if enc != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 게시판 상태에 따른 오류 확인
	enc = getErrorMsgForCartBrdSt(pMmbInfo, shtplVideoTrnfRsltVo.CartBrdRegId, shtplVideoTrnfRsltVo.BrdStCd)
	utility.EncConverter(enc, encNew)
	if enc != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 일반/공지/구독 게시물은 등록과 동시에 '게시중' 이기 때문에 상태 체크하지 않음
	//// 게시물 변환중 상태 확인
	//if !IsSame(shtplVideoTrnfRsltVo.PostStCd, bcnmafiacart.CartPostConvertingMedia) {
	//	encNew.SetTag("ShtplVideoTrnfRsltProc --> Find(&shtplVideoTrnfRsltVo)").
	//		// 게시물이 변환중 상태에서만 하단 처리가 가능함
	//		SetErrCode(bcnmafiacommon.E002400009, bcnmafiacommon.E002400009Caus+shtplVideoTrnfRsltVo.PostStNm, bcnmafiacommon.E002400009Msg)
	//	return reply, false, encNew.Code(), encNew.Msg()
	//}

	_ = utility.RecastStruct(shtplVideoTrnfRsltVo, &cartPost)
	_ = utility.RecastStruct(shtplVideoTrnfRsltVo, &postFile)
	postFile.Regdt = shtplVideoTrnfRsltVo.PfRegdt
	postFile.Regr = shtplVideoTrnfRsltVo.PfRegr

	encNew.Loggingf("변환 결과 업데이트 전 게시물의 상태 : ", "PostStCd", shtplVideoTrnfRsltVo.PostStCd, "postFile.FileLogicPath", postFile.FileLogicPath)
	encNew.Loggingf("변환 결과 업데이트 <할> 게시물의 상태 : ", "PostStCd", videoTrnfStCd[bcnmafiacart.PostFileVideoTrnfSt(pRequest.JobSt)], "pRequest.TrnfFilePath", pRequest.TrnfFilePath)

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if encNew.ErrCode() != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", encNew.TxSucess(), encNew.Name(), encNew.Error())
			if !encNew.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug).SetTag("Commit").
				SetErrCode(bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg).
				Logs(txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		encNew.SetTag("tx.Error").
			SetErrCode(bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg).
			SetErr(err)
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// // 레코드 락
	// crdValid = tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&cartPost, cartPost)
	// err = crdValid.Error
	// if err != nil {
	//	encNew.SetTag("ShtplVideoTrnfRsltProc --> Find(&shtplVideoTrnfRsltVo)").
	//		SetErrCode(bcnmafiacommon.E002400007, bcnmafiacommon.E002400007Caus, bcnmafiacommon.E002400007Msg).SetErr(err)
	//	return reply, false, encNew.Code(), encNew.Msg()
	// }
	// if crdValid.RowsAffected < 1 {
	//	encNew.SetTag("ShtplVideoTrnfRsltProc --> Find(&shtplVideoTrnfRsltVo)").
	//		SetErrCode(bcnmafiacommon.E002400008, bcnmafiacommon.E002400008Caus, bcnmafiacommon.E002400008Msg)
	//	return reply, false, encNew.Code(), encNew.Msg()
	// }
	// crdValid = nil

	// 게시물 상태 및 변환아이디 업데이트
	cartPost.PostStCd = videoTrnfStCd[bcnmafiacart.PostFileVideoTrnfSt(pRequest.JobSt)]
	cartPost.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	cartPost.Modifr = sql.NullString{String: "LAMBDA", Valid: true}
	crdValid = tx.Updates(&cartPost)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("ShtplVideoTrnfRsltProc --> Updates(&cartPost)").
			SetErrCode(bcnmafiacommon.E002400010, bcnmafiacommon.E002400010Caus, bcnmafiacommon.E002400010Msg).SetErr(err)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("ShtplVideoTrnfRsltProc --> Updates(&cartPost)").
			SetErrCode(bcnmafiacommon.E002400011, bcnmafiacommon.E002400011Caus, bcnmafiacommon.E002400011Msg)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	// // 레코드 락
	// crdValid = tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&postFile, postFile)
	// err = crdValid.Error
	// if err != nil {
	//	encNew.SetTag("ShtplVideoTrnfRsltProc --> Find(&shtplVideoTrnfRsltVo)").
	//		SetErrCode(bcnmafiacommon.E002400014, bcnmafiacommon.E002400014Caus, bcnmafiacommon.E002400014Msg).SetErr(err)
	//	return reply, false, encNew.Code(), encNew.Msg()
	// }
	// if crdValid.RowsAffected < 1 {
	//	encNew.SetTag("ShtplVideoTrnfRsltProc --> Find(&shtplVideoTrnfRsltVo)").
	//		SetErrCode(bcnmafiacommon.E002400015, bcnmafiacommon.E002400015Caus, bcnmafiacommon.E002400015Msg)
	//	return reply, false, encNew.Code(), encNew.Msg()
	// }
	// crdValid = nil

	postFile.FileLogicPath = pRequest.TrnfFilePath
	postFile.TrnfId = pRequest.JobId
	crdValid = tx.Updates(&postFile)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("ShtplVideoTrnfRsltProc --> Updates(&cartPost)").
			SetErrCode(bcnmafiacommon.E002400012, bcnmafiacommon.E002400012Caus, bcnmafiacommon.E002400012Msg).SetErr(err)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("ShtplVideoTrnfRsltProc --> Updates(&cartPost)").
			SetErrCode(bcnmafiacommon.E002400013, bcnmafiacommon.E002400013Caus, bcnmafiacommon.E002400013Msg)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	return reply, true, "", ""
}

// ShtplVideoTrnfLogGath : SHTP-04-002 숏플 동영상 변환 로그 수집
// @Summary : ProcErrMsg 값이 있을 때만 로깅
// @Description : 두개의 람다로 동영상 변환이 수행되며, 1번 람다 처리 후의 결과가 이 API 로 전달됨. 이 때 변환OD 를 업데이트 해줘야만 취소할 때 이 변환ID 로 취소시킬 수 있음
func ShtplVideoTrnfLogGath(db *gorm.DB, pRequest *bmlmafiashtp.ShtplVideoTrnfLogGathReq) (
	reply bmlmafiashtp.ShtplVideoTrnfLogGathReply, yn bool, errCd string, errMsg string) {
	var (
		shtplVideoTrnfRsltVo bmlmafiashtp.ShtplVideoTrnfRsltVo

		encNew   *utility.ErrNCode
		crdValid *gorm.DB
		err      error
	)

	encNew = utility.NewEnc(nil, bcncommon.SystemLogDebug)

	// 로그
	req, _ := json.Marshal(pRequest)
	encNew.CustomLogfs(bcncommon.SystemLogHookStreamJob, "ShtplVideoTrnfLogGath --> ", "pRequest", string(req))

	if len(pRequest.PostFileNo) > 0 {
		// 게시물 조회
		crdValid = db.Select(`c.cart_st_cd			CartStCd
							, cb.brd_st_cd				BrdStCd
							, ccibrdst.com_cd_nm		BrdStNm
							, cp.cart_post_reg_id 		CartPostRegId
							, cp.cart_brd_reg_id		CartBrdRegId
							, cp.prts_cart_post_reg_id	PrtsCartPostRegId
							, cp.post_lvl				PostLvl
							, cp.mmb_reg_id				MmbRegId
							, cp.bltn_no				BltnNo
							, cp.title					Title
							, cp.ctt					Ctt
							, cp.post_st_cd				PostStCd
							, ccipostst.com_cd_nm		PostStNm
							, cp.file_apnd_yn			FileApndYn
							, cp.vot_yn					VotYn
							, cp.file_tot_cnt			FileTotCnt
							, cp.coment_tot_cnt			ComentTotCnt
							, cp.coment_wrtg_yn			ComentWrtgYn
							, cp.sscrp_post_inq_yn		SscrpPostInqYn
							, cp.sscrp_coment_inq_yn	SscrpComentInqYn
							, cp.regdt					Regdt
							, cp.regr					Regr
							, cp.moddt					Moddt
							, cp.modifr					Modifr
							-- 첨부파일
							, pf.reg_seq				RegSeq
							, pf.post_file_no			PostFileNo
							, pf.apnd_file_dv_cd		ApndFileDvCd
							, ccifiledvst.com_cd_nm		ApndFileDvNm
							, pf.file_phyc_path			FilePhycPath
							, pf.file_logic_path		FileLogicPath
							, pf.file_nm				FileNm
							, pf.file_sz				FileSz
							, pf.trnf_id				TrnfId
							, pf.regdt					PfRegdt
							, pf.regr					PfRegr
							`).
			Table(`(select * from cart where cart_no like ? escape ?) c`, utility.GetLikeSearchSrchw(pRequest.CartNo, bcnmafiamngmem.EscStr), bcnmafiamngmem.EscStr).
			Joins(`inner join (select * from cart_brd where brd_no like ? escape ?) cb
				on cb.cart_reg_id = c.cart_reg_id`,
				utility.GetLikeSearchSrchw(pRequest.BrdNo, bcnmafiamngmem.EscStr), bcnmafiamngmem.EscStr).
			Joins(`inner join (select * from cart_post where bltn_no like ? escape ?) cp
				on cp.cart_brd_reg_id = cb.cart_brd_reg_id`,
				utility.GetLikeSearchSrchw(pRequest.BltnNo, bcnmafiamngmem.EscStr), bcnmafiamngmem.EscStr).
			Joins(`inner join (select * from post_file where post_file_no = ? and apnd_file_dv_cd = ?) pf
				on pf.cart_post_reg_id = cp.cart_post_reg_id`,
				pRequest.PostFileNo, bcnmafiacart.PostApndFileVideo).
			Joins(`inner join com_cd_info ccibrdst on ccibrdst.com_cd = cb.brd_st_cd`).
			Joins(`inner join com_cd_info ccipostst on ccipostst.com_cd = cp.post_st_cd`).
			Joins(`inner join com_cd_info ccifiledvst on ccifiledvst.com_cd = pf.apnd_file_dv_cd`)
		crdValid = crdValid.Find(&shtplVideoTrnfRsltVo)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("ShtplVideoTrnfLogGath --> Find(&shtplVideoTrnfRsltVo)").
				SetErrCode(bcnmafiacommon.E002400007, bcnmafiacommon.E002400007Caus, bcnmafiacommon.E002400007Msg).SetErr(err)
			return reply, false, encNew.Code(), encNew.Msg()
		}
		if crdValid.RowsAffected < 1 {
			encNew.SetTag("ShtplVideoTrnfLogGath --> Find(&shtplVideoTrnfRsltVo)").
				SetErrCode(bcnmafiacommon.E002400008, bcnmafiacommon.E002400008Caus, bcnmafiacommon.E002400008Msg)
			return reply, false, encNew.Code(), encNew.Msg()
		}
		crdValid = nil
	}

	return reply, true, "", ""
}

// ShtplVideoTrnfIdUpdate : SHTP-04-003 숏플 동영상 변환 ID 업데이트
// @Summary : ProcErrMsg 값이 있을 때만 로깅
// @Description : 두개의 람다로 동영상 변환이 수행되며, 1번 람다 처리 후의 결과가 이 API 로 전달됨. 이 때 변환OD 를 업데이트 해줘야만 취소할 때 이 변환ID 로 취소시킬 수 있음
func ShtplVideoTrnfIdUpdate(db *gorm.DB, pRequest *bmlmafiashtp.ShtplVideoTrnfIdUpdateReq) (
	reply bmlmafiashtp.ShtplVideoTrnfLogGathReply, yn bool, errCd string, errMsg string) {
	var (
		postFile dbmlmafiacart.PostFile

		shtplVideoTrnfRsltVo bmlmafiashtp.ShtplVideoTrnfRsltVo

		pMmbInfo bmlmafiamem.MmbInfo

		enc, encNew  *utility.ErrNCode
		crdValid, tx *gorm.DB
		err, txErr   error
	)

	encNew = utility.NewEnc(nil, bcncommon.SystemLogDebug)

	// 로그
	req, _ := json.Marshal(pRequest)
	encNew.CustomLogfs(bcncommon.SystemLogHookStreamJob, "ShtplVideoTrnfIdUpdate --> ", "pRequest", string(req))

	// 게시물 조회
	crdValid = db.Select(`c.cart_st_cd			CartStCd
							, cb.brd_st_cd				BrdStCd
							, cci.com_cd_nm				PostStNm
							, cp.cart_post_reg_id 		CartPostRegId
							, cp.cart_brd_reg_id		CartBrdRegId
							, cp.prts_cart_post_reg_id	PrtsCartPostRegId
							, cp.post_lvl				PostLvl
							, cp.mmb_reg_id				MmbRegId
							, cp.bltn_no				BltnNo
							, cp.title					Title
							, cp.ctt					Ctt
							, cp.post_st_cd				PostStCd
							, cp.file_apnd_yn			FileApndYn
							, cp.vot_yn					VotYn
							, cp.file_tot_cnt			FileTotCnt
							, cp.coment_tot_cnt			ComentTotCnt
							, cp.coment_wrtg_yn			ComentWrtgYn
							, cp.sscrp_post_inq_yn		SscrpPostInqYn
							, cp.sscrp_coment_inq_yn	SscrpComentInqYn
							, cp.regdt					Regdt
							, cp.regr					Regr
							, cp.moddt					Moddt
							, cp.modifr					Modifr
							-- 첨부파일
							, pf.reg_seq				RegSeq
							, pf.post_file_no			PostFileNo
							, pf.apnd_file_dv_cd		ApndFileDvCd
							, pf.file_phyc_path			FilePhycPath
							, pf.file_logic_path		FileLogicPath
							, pf.file_nm				FileNm
							, pf.file_sz				FileSz
							, pf.trnf_id				TrnfId
							, pf.regdt					PfRegdt
							, pf.regr					PfRegr
							`).
		Table(`(select * from cart where cart_no = ?) c`, pRequest.CartNo).
		Joins(`inner join (select * from cart_brd where brd_no = ?) cb
				on cb.cart_reg_id = c.cart_reg_id`,
			pRequest.BrdNo).
		Joins(`inner join (select * from cart_post where bltn_no = ?) cp
				on cp.cart_brd_reg_id = cb.cart_brd_reg_id`,
			pRequest.BltnNo).
		Joins(`inner join (select * from post_file where post_file_no = ? and apnd_file_dv_cd = ?) pf
				on pf.cart_post_reg_id = cp.cart_post_reg_id`,
			pRequest.PostFileNo, bcnmafiacart.PostApndFileVideo).
		Joins(`inner join com_cd_info cci on cci.com_cd = cp.post_st_cd`)
	crdValid = crdValid.Find(&shtplVideoTrnfRsltVo)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("ShtplVideoTrnfIdUpdate --> Find(&shtplVideoTrnfRsltVo)").
			SetErrCode(bcnmafiacommon.E002400007, bcnmafiacommon.E002400007Caus, bcnmafiacommon.E002400007Msg).SetErr(err)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("ShtplVideoTrnfIdUpdate --> Find(&shtplVideoTrnfRsltVo)").
			SetErrCode(bcnmafiacommon.E002400008, bcnmafiacommon.E002400008Caus, bcnmafiacommon.E002400008Msg)
		encNew.CustomLogfs(bcncommon.SystemLogHookStreamJob, "ShtplVideoTrnfIdUpdate --> Find(&shtplVideoTrnfRsltVo) before Updates(&cartPost)", "영상 파일의 작업아이디 업데이트 전 해당 영상 파일 조회 실패 - 유효하지 않은 게시물 파일", string(req))
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	// 카르텔 상태에 따른 오류 확인
	enc = getErrorMsgForCartSt(pMmbInfo, shtplVideoTrnfRsltVo.CartStCd)
	utility.EncConverter(enc, encNew)
	if enc != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 게시판 상태에 따른 오류 확인
	enc = getErrorMsgForCartBrdSt(pMmbInfo, shtplVideoTrnfRsltVo.CartBrdRegId, shtplVideoTrnfRsltVo.BrdStCd)
	utility.EncConverter(enc, encNew)
	if enc != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	//// 게시물 변환중 상태 확인
	//if IsSame(shtplVideoTrnfRsltVo.PostStCd, bcnmafiacart.CartPostConvertingMedia) {
	//		encNew.SetTag("ShtplVideoTrnfIdUpdate --> Find(&shtplVideoTrnfRsltVo)").
	//			// 게시물이 변환중 상태에서만 하단 처리가 가능함
	//			SetErrCode(bcnmafiacommon.E002400009, bcnmafiacommon.E002400009Caus+shtplVideoTrnfRsltVo.PostStNm, bcnmafiacommon.E002400009Msg)
	//		return reply, false, encNew.Code(), encNew.Msg()
	//	}

	_ = utility.RecastStruct(shtplVideoTrnfRsltVo, &postFile)
	postFile.Regdt = shtplVideoTrnfRsltVo.PfRegdt
	postFile.Regr = shtplVideoTrnfRsltVo.PfRegr

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if encNew.ErrCode() != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", encNew.TxSucess(), encNew.Name(), encNew.Error())
			if !encNew.TxSucess() {
				tx.Rollback()
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug).SetTag("Commit").
				SetErrCode(bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg).
				Logs(txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		encNew.SetTag("tx.Error").
			SetErrCode(bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg).
			SetErr(err)
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// // 레코드 락
	// crdValid = tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&postFile, postFile)
	// err = crdValid.Error
	// if err != nil {
	//	encNew.SetTag("ShtplVideoTrnfRsltProc --> Find(&shtplVideoTrnfRsltVo)").
	//		SetErrCode(bcnmafiacommon.E002400014, bcnmafiacommon.E002400014Caus, bcnmafiacommon.E002400014Msg).SetErr(err)
	//	return reply, false, encNew.Code(), encNew.Msg()
	// }
	// if crdValid.RowsAffected < 1 {
	//	encNew.SetTag("ShtplVideoTrnfRsltProc --> Find(&shtplVideoTrnfRsltVo)").
	//		SetErrCode(bcnmafiacommon.E002400015, bcnmafiacommon.E002400015Caus, bcnmafiacommon.E002400015Msg)
	//	return reply, false, encNew.Code(), encNew.Msg()
	// }
	// crdValid = nil

	// 변환OD 를 업데이트 해줘야만 취소할 때 이 변환ID 로 취소시킬 수 있음
	postFile.TrnfId = pRequest.JobId
	crdValid = tx.Updates(&postFile)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("ShtplVideoTrnfIdUpdate --> Updates(&cartPost)").
			SetErrCode(bcnmafiacommon.E002400012, bcnmafiacommon.E002400012Caus, bcnmafiacommon.E002400012Msg).SetErr(err)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("ShtplVideoTrnfIdUpdate --> Updates(&cartPost)").
			SetErrCode(bcnmafiacommon.E002400013, bcnmafiacommon.E002400013Caus, bcnmafiacommon.E002400013Msg)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	return reply, true, "", ""
}
