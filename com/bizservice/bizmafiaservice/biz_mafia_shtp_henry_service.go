package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiamem "bcapi/com/bizconst/mafia/mem"
	bmlcommon "bcapi/com/bizmodels/common"
	bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafiashtp "bcapi/com/bizmodels/mafia/shtp"
	bmlmafiassc "bcapi/com/bizmodels/mafia/ssc"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	"bcapi/lib/utility"
	"database/sql"
	"errors"
	"gorm.io/gorm"
	"strings"
	"time"
)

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

		strmVideoFile  bmlmafiashtp.StrmVideoFileList4ShtplPostRegReply
		strmVideoFiles []bmlmafiashtp.StrmVideoFileList4ShtplPostRegReply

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
		presignedRequestInfo, err = getPresignedUrlForCartVideoUpld(commonReply.DbmlCart.CartNo, commonReply.BltnNo, v.StrmVideoFileNm, postFile.PostFileNo)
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
	cartPost.PostStCd = bcnmafiacart.CartPostTempSave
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
		srvrTime          time.Time
		err               error
		enc               *utility.ErrNCode

		crdValid *gorm.DB
	)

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
	// 게시물 상태에 따른 오류 처리
	if enc = getErrorMsgForCartPostStV110(pMmbInfo, cartPost.CartPostRegId, cartPost.PostStCd); enc != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostDel --> getErrorMsgForCartPostStV110()", enc.Error())
		return reply, false, enc.Code(), enc.Msg()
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

	// 게시물 스키마에 삭제코드 적용
	cartPost.PostStCd = bcnmafiacart.CartPostDeleted
	cartPost.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	cartPost.Modifr = sql.NullString{String: pMmbInfo.MmbRegId, Valid: true}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostDel --> Updates(&cartPost)", cartPost)
	crdValid = db.Updates(&cartPost)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pMmbInfo, "PostDel --> Updates(&cartPost)", bcnmafiacommon.E001201086, bcnmafiacommon.E001201086Caus, bcnmafiacommon.E001201086Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pMmbInfo, "PostDel --> Updates(&cartPost)", bcnmafiacommon.E001201087, bcnmafiacommon.E001201087Caus, bcnmafiacommon.E001201087Msg, errors.New("게시물 삭제시 상태코드 업데이트 실패"))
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
		//cartNBrdNEntyV110 bmlmafiacart.CartNBrdNEntyV110
		//enc               *utility.ErrNCode
		encNew *utility.ErrNCode
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	//// -- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	//cartNBrdNEntyV110, enc = /*CART-15-001	댓글  목록  조회*/ getCartNBrdNEntryAfterCheckPostAuthV110(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyInq)
	//if enc != nil {
	//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentListInq --> getCartNBrdNEntryAfterCheckPostAuthV110()", enc.Error())
	//	return reply, false, enc.Code(), enc.Msg()
	//}
	//utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostComentListInq --> cartNBrdNEntyV110", cartNBrdNEntyV110)

	// 게시물 조회
	reply.ComentList = PostCommentsInquiry(db, pMmbInfo, pRequest, encNew)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	return reply, true, "", ""
}
