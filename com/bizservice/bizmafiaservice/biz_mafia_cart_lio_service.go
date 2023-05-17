package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiamem "bcapi/com/bizconst/mafia/mem"
	bcnmafiamngcommon "bcapi/com/bizconst/mafiamng/mngcommon"
	bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	"bcapi/lib/kafkasdk/kafkasdkservice"
	"bcapi/lib/kafkasdk/kafkautility"
	"bcapi/lib/utility"
	"database/sql"
	"encoding/json"
	"gorm.io/gorm"
	"net/url"
	"path"
	"strings"
)

// CartChatRoomOpen : 카르텔채팅방개설
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartChatRoomOpenReqInfo
// @Return *bmlmafiacart.CartChatRoomOpenInfoReply, bool, string, string
func CartChatRoomOpen(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartChatRoomOpenReqInfo) (bmlmafiacart.CartChatRoomOpenInfoReply, bool, string, string) {

	var (
		cartChat        dbmlmafiacart.CartChat
		cartChatImgInfo dbmlmafiacart.CartChatImg
		reply           bmlmafiacart.CartChatRoomOpenInfoReply

		errFlag bool // 오류 발생 시 카프카 토픽 삭제용 플래그
	)

	// 카르텔 개설자와 운영자만 채팅 방 개설 가능
	loginMmbAuth, _ := cartAdminAuthInfo(db, pRequest.CartNo, pMmbInfo)
	if !(loginMmbAuth.CartMmbDvCd == bcnmafiacart.CartMmbDvMaster || loginMmbAuth.CartMmbDvCd == bcnmafiacart.CartMmbDvAdmin) {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomOpen -> cartAdminAuthInfo", "loginMmbAuth.CartMmbDvCd: ", loginMmbAuth.CartMmbDvCd)
		return reply, false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
	}

	// 이미 개설된 채팅방이 존재하는 경우 종료
	var cartChatNums int64
	d1 := db.Table("cart_chat")
	d1 = d1.Where(`cart_reg_id = (SELECT cart_reg_id FROM cart WHERE cart_no = ?) AND cart_chat_room_st_cd ="CA02600002")`, pRequest.CartNo).Count(&cartChatNums)
	if cartChatNums > 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomOpen -> Count(&cartChatNums)", "chat room already exists..")
		return reply, false, bcnmafiacommon.E001203001, bcnmafiacommon.E001203001Msg
	}

	// 카르텔 채팅방 번호, 카르텔 채팅방 식별 ID 생성
	cartChatRoomNo := utility.MakeBizNumber(bcnmafiacart.PrefixNoChatRoom, bcnmafiacart.SuffixNoChatRoom)
	cartChatRoomRcgnId := bcnmafiacart.PrefixNoChatRoom + pRequest.CartNo + cartChatRoomNo

	// DB 시간 조회
	srvrTime, _ := utility.GetSrvrTime(db)

	// 카프카 토픽 생성
	kClient := kafkautility.KafkaInit()
	defer kClient.Close()
	if err := kClient.CreateTopic(cartChatRoomNo); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomOpen -> CreateTopic --> cartChatRoomNo :", cartChatRoomNo)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomOpen -> CreateTopic --> err :", err.Error())
		return reply, false, bcnmafiacommon.E001203001, bcnmafiacommon.E001203001Msg
	}
	defer func() {
		if errFlag {
			if err := kClient.DeleteTopic(cartChatRoomNo); err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomOpen -> defer DeleteTopic --> cartChatRoomNo :", cartChatRoomNo)
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomOpen -> defer DeleteTopic --> err :", err.Error())
			}
		}
	}()

	newChatRoomInfo := bmlmafiacart.RedisCartChatInfo{
		CartNo:           pRequest.CartNo,
		CartChatRoomNo:   cartChatRoomNo,
		PtcnMmbCnt:       0,
		RtimeStrmYn:      pRequest.RtimeStrmYn,
		RtimeStrmRecvUrl: "",
		CartLiveStrmTkn:  "",
		IssTm:            srvrTime,
	}

	// 레디스 채팅방 정보 저장
	rClient := utility.RedisInit()
	defer rClient.Close()
	if err := rClient.SetKey(cartChatRoomRcgnId, newChatRoomInfo, 0); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomOpen -> SetKey --> cartChatRoomRcgnId :", cartChatRoomRcgnId)
		errFlag = true
		return reply, false, bcnmafiacommon.E001203001, bcnmafiacommon.E001203001Msg
	}

	utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartChatRoomOpen -> RedisChatRoomInfo Created :", newChatRoomInfo)

	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			errFlag = true
			tx.Rollback()
		}
	}()

	var cartChatImgUrl string

	if pRequest.CartChatImgUrl != "" {
		_, fileName := path.Split(pRequest.CartChatImgUrl)
		pTgtUrl := path.Join(bcnmafiamem.FileUploadCartChatRoomImg, pRequest.CartNo, cartChatRoomNo, fileName)
		ok, _, errMsg := utility.AwsS3CopyDeleteFile(useConfig.AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pRequest.CartChatImgUrl, pTgtUrl)
		if !ok {
			errFlag = true
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSmctrtNewReg->AwsS3CopyDeleteFile")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, errMsg)
			return reply, false, bcnmafiacommon.E001203001, bcnmafiacommon.E001203001Msg
		}

		u, err := url.Parse(pRequest.CartChatImgUrl)
		if err != nil {
			errFlag = true
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartSmctrtNewReg->Parse")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, errMsg)
			return reply, false, bcnmafiacommon.E001203001, bcnmafiacommon.E001203001Msg
		}
		cartChatImgUrl = strings.Replace(pRequest.CartChatImgUrl, u.EscapedPath(), "/"+pTgtUrl, -1)
	}

	// 채팅방 정보 생성
	cartChat = dbmlmafiacart.CartChat{
		CartChatRoomRegId:    utility.MakeBizID(bcnmafiacart.PrefixRegIdCartChat, bcnmafiacart.SuffixRegIdCartChat),
		CartRegId:            loginMmbAuth.CartRegId,
		CartChatRoomNo:       cartChatRoomNo,
		CartChatRoomNm:       pRequest.CartChatRoomNm,
		CartChatRoomStCd:     bcnmafiacart.CartChatUsing,
		CartChatRoomDestn:    pRequest.CartChatRoomDestn,
		CartChatRoomRcgnId:   cartChatRoomRcgnId,
		ChatRoomPrgrMmbRegId: pMmbInfo.MmbRegId,
		StrmYn:               pRequest.RtimeStrmYn,
		SrtSeq:               0,
		Regdt:                srvrTime,
		Regr:                 pMmbInfo.MmbRegId,
	}

	if err := tx.Table(`cart_chat`).Create(&cartChat).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomOpen -> Create(&cartChat) --> cartChat :", &cartChat)
		errFlag = true
		tx.Rollback()
		return reply, false, bcnmafiacommon.E001203001, bcnmafiacommon.E001203001Msg
	}

	// 채팅방 이미지 정보 생성
	cartChatImgInfo = dbmlmafiacart.CartChatImg{
		CartChatRoomRegId: cartChat.CartChatRoomRegId,
		ImgResolCd:        bcnmafiacart.ImgSize1,
		ImgPhycPath:       "",
		ImgLogicPath:      cartChatImgUrl,
		Regdt:             srvrTime,
		Regr:              pMmbInfo.MmbRegId,
	}

	if err := tx.Table(`cart_chat_img`).Create(&cartChatImgInfo).Error; err != nil {
		errFlag = true
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomOpen -> Create(&cartChatImgInfo) ", "err: ", err)
		return reply, false, bcnmafiacommon.E001203001, bcnmafiacommon.E001203001Msg
	}

	// 트랜잭션 COMMIT or 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		errFlag = true
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomOpen->Commit Error", txErr.Error())
		return reply, false, bcnmafiacommon.E001203001, bcnmafiacommon.E001203001Msg
	}

	reply.CartChatRoomNo = cartChatRoomNo

	return reply, true, "", ""
}

// CartChatRoomInfoInq : 카르텔채팅방정보조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartChatRoomInfoInqReq
// @Return *bmlmafiacart.CartChatRoomOpenInfoReply, bool, string, string
func CartChatRoomInfoInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartChatRoomInfoInqReq) (bmlmafiacart.CartChatRoomInfoReply, bool, string, string) {

	var (
		redisCartChatInfo bmlmafiacart.RedisCartChatInfo

		reply bmlmafiacart.CartChatRoomInfoReply
	)

	cartNEnty_v2, enc := getCartNEntry_v2(db, &pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}

	if cartNEnty_v2.CartNtryStCd != bcnmafiacart.CartNtryStJoined {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbGrdInfoInq --> cartNEnty_v2.CartNtryStCd:", cartNEnty_v2.CartNtryStCd)
		return reply, false, bcnmafiacommon.E001203002, bcnmafiacommon.E001203002Msg
	}

	// 채팅방 정보 조회
	d1 := db.Select(`
		cc.cart_chat_room_nm AS CartChatRoomNm,
		cc.cart_chat_room_destn AS CartChatRoomDestn,
		cc.cart_chat_room_st_cd AS CartChatRoomStCd,
		cc.rtime_strm_yn AS RtimeStrmYn,
		cci.img_logic_path AS CartChatImgUrl,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = cc.cart_chat_room_st_cd) AS CartChatRoomStNm`)
	d1 = d1.Table("cart_chat cc")
	d1 = d1.Joins("JOIN cart_chat_img cci ON cc.cart_chat_room_reg_id = cci.cart_chat_room_reg_id")
	d1 = d1.Where("cc.cart_chat_room_no = ? AND cart_reg_id = ?", pRequest.CartChatRoomNo, cartNEnty_v2.CartRegId)
	if err := d1.Take(&reply).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomInfoInq -> Take --> CartChatRoomNo :", pRequest.CartChatRoomNo)
		return reply, false, bcnmafiacommon.E001203002, bcnmafiacommon.E001203002Msg
	}

	cartChatRoomRcgnId := bcnmafiacart.PrefixNoChatRoom + pRequest.CartNo + pRequest.CartChatRoomNo

	// 참여인원 조회를 위해 레디스 접근
	rClient := utility.RedisInit()
	defer rClient.Close()
	if err := rClient.GetKey(cartChatRoomRcgnId, &redisCartChatInfo); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomInfoInq -> GetKey --> CartChatRoomRcgnId :", cartChatRoomRcgnId)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomInfoInq -> GetKey --> err :", err)
		return reply, false, bcnmafiacommon.E001203002, bcnmafiacommon.E001203002Msg
	}

	reply.PtcnMmbCnt = redisCartChatInfo.PtcnMmbCnt

	return reply, true, "", ""
}

// CartChatRoomInfoChg : 카르텔채팅방정보수정
// @Summary :
// @Description : 특정 카르텔 채팅방의 정보를 반환
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartChatRoomInfoChgReq
// @Return bool, string, string
func CartChatRoomInfoChg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartChatRoomInfoChgReq) (bool, string, string) {

	var (
		cartChat    dbmlmafiacart.CartChat
		cartChatImg dbmlmafiacart.CartChatImg

		orgRtimeStrmYn string
	)

	// 카르텔 개설자와 운영자만 채팅방 정보 수정 가능
	loginMmbAuth, _ := cartAdminAuthInfo(db, pRequest.CartNo, pMmbInfo)
	if !(loginMmbAuth.CartMmbDvCd == bcnmafiacart.CartMmbDvMaster || loginMmbAuth.CartMmbDvCd == bcnmafiacart.CartMmbDvAdmin) {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomInfoChg -> loginMmbAuth.CartMmbDvCd -->", loginMmbAuth.CartMmbDvCd)
		return false, bcnmafiacommon.E001203003, bcnmafiacommon.E001203003Msg
	}

	d1 := db.Table(`cart_chat`).Where(`cart_chat_room_no = ? AND chat_room_prgr_mmb_reg_id = ? AND cart_chat_room_st_cd = 'CA02600002'`, pRequest.CartChatRoomNo, pMmbInfo.MmbRegId)
	if err := d1.Take(&cartChat).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomInfoChg -> Take --> CartChatRoomNo :", pRequest.CartChatRoomNo)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomInfoChg -> Take --> err :", err.Error())
		return false, bcnmafiacommon.E001203003, bcnmafiacommon.E001203003Msg
	}

	if cartChat.ChatRoomPrgrMmbRegId != pMmbInfo.MmbRegId {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomInfoChg ", "cartChat.ChatRoomPrgrMmbRegId != pMmbInfo.MmbRegId")
		return false, bcnmafiacommon.E001203011, bcnmafiacommon.E001203011Msg
	}

	orgRtimeStrmYn = cartChat.StrmYn

	// CartChat, CartChatImg 두 개의 업데이트를 트랜잭션 처리
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	srvrTime, _ := utility.GetSrvrTime(db)

	err := tx.Model(&cartChat).Where(`cart_chat_room_reg_id = ?`, cartChat.CartChatRoomRegId).UpdateColumns(dbmlmafiacart.CartChat{
		CartChatRoomNm:   pRequest.CartChatRoomNm,
		CartChatRoomStCd: bcnmafiacart.CartChatUsing,
		StrmYn:           pRequest.RtimeStrmYn,
		Moddt:            sql.NullTime{Time: srvrTime, Valid: true},
		Modifr:           sql.NullString{String: pMmbInfo.MmbRegId, Valid: true},
	}).Error

	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomInfoChg -> UpdateColumns", pRequest.CartChatRoomNo)
		tx.Rollback()
		return false, bcnmafiacommon.E001203003, bcnmafiacommon.E001203003Msg
	}

	err = tx.Model(&cartChatImg).Where(`cart_chat_room_reg_id = ?`, cartChat.CartChatRoomRegId).UpdateColumns(dbmlmafiacart.CartChatImg{
		ImgLogicPath: pRequest.CartChatImgUrl,
		Moddt:        sql.NullTime{Time: srvrTime, Valid: true},
		Modifr:       sql.NullString{String: pMmbInfo.MmbRegId, Valid: true},
	}).Error

	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomInfoChg -> UpdateColumns", pRequest.CartChatRoomNo)
		tx.Rollback()
		return false, bcnmafiacommon.E001203003, bcnmafiacommon.E001203003Msg
	}

	// 실시간 스트리밍 여부 변경 시 카프카 메시지 발행 및 레디스 채팅방 정보 수정
	if orgRtimeStrmYn != pRequest.RtimeStrmYn {

		var (
			byteMsg           []byte
			redisCartChatInfo bmlmafiacart.RedisCartChatInfo
		)

		// 이미 입장 중인 회원의 화면 전환을 위해 카프카 메시지 발행
		if orgRtimeStrmYn == bcnmafiacart.FlagN && pRequest.RtimeStrmYn == bcnmafiacart.FlagY { // N -> Y
			byteMsg = newByteMessage("s", bcnmafiacart.MsgLiveSettpChg, "y", "", "", []string{})
		} else if orgRtimeStrmYn == bcnmafiacart.FlagY && pRequest.RtimeStrmYn == bcnmafiacart.FlagN { // Y -> N
			byteMsg = newByteMessage("s", bcnmafiacart.MsgLiveSettpChg, "n", "", "", []string{})
		}

		if err := kafkasdkservice.ProduceOnce(pRequest.CartChatRoomNo, byteMsg); err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomInfoChg -> Produce Error", err)
			return false, bcnmafiacommon.E001203003, bcnmafiacommon.E001203003Msg
		}

		// 추후 입장할 회원의 화면 설정을 위해 레디스 채팅방 정보 수정
		rClient := utility.RedisInit()
		defer rClient.Close()
		if err := rClient.GetKey(cartChat.CartChatRoomRcgnId, &redisCartChatInfo); err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomInfoChg -> GetKey --> CartChatRoomRcgnId :", cartChat.CartChatRoomRcgnId)
			return false, bcnmafiacommon.E001203003, bcnmafiacommon.E001203003
		}

		redisCartChatInfo.RtimeStrmYn = pRequest.RtimeStrmYn // (N -> Y) or (Y -> N)

		if err := rClient.SetKey(cartChat.CartChatRoomRcgnId, &redisCartChatInfo, 0); err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomInfoChg -> GetKey --> CartChatRoomRcgnId :", cartChat.CartChatRoomRcgnId)
			return false, bcnmafiacommon.E001203003, bcnmafiacommon.E001203003
		}
	}

	// 트랜잭션 COMMIT or 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomInfoChg->Commit Error", txErr.Error())
		return false, bcnmafiacommon.E001203003, bcnmafiacommon.E001203003Msg
	}

	return true, "", ""
}

// CartChatRoomListInqReq : 카르텔채팅방목록조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartChatRoomListInqReq
// @Return *bmlmafiacart.CartChatRoomListInqReply, bool, string, string
func CartChatRoomListInqReq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartChatRoomListInqReq) (bmlmafiacart.CartChatRoomListInqReply, bool, string, string) {

	var reply bmlmafiacart.CartChatRoomListInqReply

	cartNEnty_v2, enc := getCartNEntry_v2(db, &pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}

	if cartNEnty_v2.CartNtryStCd != bcnmafiacart.CartNtryStJoined {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbGrdInfoInq --> cartNEnty_v2.CartNtryStCd:", cartNEnty_v2.CartNtryStCd)
		return reply, false, bcnmafiacommon.E001203005, bcnmafiacommon.E001203005Msg
	}

	d1 := db.Select(`
		cc.cart_chat_room_no,
		cc.cart_chat_room_nm,
		cc.cart_chat_room_destn,
		cc.cart_chat_room_st_cd,
		cc.rtime_strm_yn,
		cci.img_logic_path,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = cc.cart_chat_room_st_cd) AS cart_chat_room_st_nm`)
	d1 = d1.Table(`cart_chat cc`)
	d1 = d1.Joins(`JOIN cart_chat_img cci ON cci.cart_chat_room_reg_id = cc.cart_chat_room_reg_id`)
	d1 = d1.Where(`cc.cart_reg_id = (SELECT cart_reg_id FROM cart WHERE cart_no = ?)`, pRequest.CartNo)
	if err := d1.Scan(&reply.CartChatRoomList).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomInfoChg -> Scan --> CartNo :", pRequest.CartNo)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomInfoChg -> Scan --> err :", err.Error)
		return reply, false, bcnmafiacommon.E001203004, bcnmafiacommon.E001203004Msg
	}

	rClient := utility.RedisInit()
	for _, cartChatRoom := range reply.CartChatRoomList {

		var (
			ptcnMmbCnt         int64
			cartChatRoomRcgnId string
		)

		d1 = db.Select(`cart_chat_room_rcgn_id`)
		d1 = d1.Table(`cart_chat`)
		d1 = d1.Where(`cart_chat_room_no = ? AND cart_chat_room_st_cd = "CA02600002"`, cartChatRoom.CartChatRoomNo)
		if err := d1.Take(&cartChatRoomRcgnId).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomInfoChg -> Take(&cartChatRoomRcgnId) --> CartNo :", pRequest.CartNo)
			continue
		}

		if err := rClient.GetKey(cartChatRoomRcgnId, &ptcnMmbCnt); err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomListInqReq -> GetKey --> CartChatRoomNo :", cartChatRoom.CartChatRoomNo)
			continue
		}
		cartChatRoom.PtcnMmbCnt = ptcnMmbCnt
	}
	rClient.Close()

	return reply, true, "", ""
}

// CartChatPtcn : 카르텔채팅참여
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartChatPtcnReqInfo
// @Return *bmlmafiacart.CartChatPtcnReply, bool, string, string
func CartChatPtcn(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartChatPtcnReqInfo) (bmlmafiacart.CartChatPtcnReply, bool, string, string) {

	var (
		cartChat dbmlmafiacart.CartChat
		reply    bmlmafiacart.CartChatPtcnReply
	)

	cartNEnty_v2, enc := getCartNEntry_v2(db, &pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}

	if cartNEnty_v2.CartNtryStCd != bcnmafiacart.CartNtryStJoined {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartChatPtcn --> getCartNEntry_v2", "CartNtryStCd: ", cartNEnty_v2.CartNtryStCd)
		return reply, false, bcnmafiacommon.E001203006, bcnmafiacommon.E001203006Msg
	}

	d1 := db.Table(`cart_chat`).Where(`cart_chat_room_no = ?`, pRequest.CartChatRoomNo)
	if err := d1.Take(&cartChat).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomInfoChg -> Scan --> CartNo :", pRequest.CartNo)
		return reply, false, bcnmafiacommon.E001203007, bcnmafiacommon.E001203007Msg
	}

	srvrTime, _ := utility.GetSrvrTime(db)

	// 채팅참여토큰(Key)과 토큰정보(Value) 생성
	chatPtcnTkn := "CCRCT" + pRequest.CartNo + pMmbInfo.MmbRegId + pRequest.CartChatRoomNo
	redisChatPtcnTknInfo := bmlmafiacart.RedisChatPtcnTknInfo{
		MmbNo:              pMmbInfo.MmbNo,
		MmbNick:            pMmbInfo.Nick,
		MmbRegId:           pMmbInfo.MmbRegId,
		CartNo:             pRequest.CartNo,
		CartChatRoomNo:     pRequest.CartChatRoomNo,
		CartChatRoomRcgnId: cartChat.CartChatRoomRcgnId,
		IssTm:              srvrTime,
	}

	rClient := utility.RedisInit()
	defer rClient.Close()
	if err := rClient.SetKey(chatPtcnTkn, redisChatPtcnTknInfo, 0); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatPtcn -> SetKey --> chatPtcnTk :", chatPtcnTkn)
		return reply, false, bcnmafiacommon.E001203007, bcnmafiacommon.E001203007Msg
	}

	reply.ChatPtcnTkn = chatPtcnTkn
	reply.ChatCntnUrl = makeChatCntnUrl(pMmbInfo.MmbNo, pRequest.CartChatRoomNo)

	return reply, true, "", ""
}

// CartRtimeStrmStr : 카르텔실시간스트리밍시작
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartRtimeStrmStrReqInfo
// @Return *bmlmafiacart.CartRtimeStrmStrReply, bool, string, string
func CartRtimeStrmStr(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartRtimeStrmStrReqInfo) (bmlmafiacart.CartRtimeStrmStrReply, bool, string, string) {

	var (
		redisCartChatInfo bmlmafiacart.RedisCartChatInfo

		ivsChannelInfo utility.IvsChannelInfo

		reply bmlmafiacart.CartRtimeStrmStrReply
	)

	// 카르텔 개설자와 운영자만 실시간스트리밍 시작 가능
	loginMmbAuth, _ := cartAdminAuthInfo(db, pRequest.CartNo, pMmbInfo)
	if !(loginMmbAuth.CartMmbDvCd == bcnmafiacart.CartMmbDvMaster || loginMmbAuth.CartMmbDvCd == bcnmafiacart.CartMmbDvAdmin) {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartRtimeStrmStr -> loginMmbAuth.CartMmbDvCd -->", loginMmbAuth.CartMmbDvCd)
		return reply, false, bcnmafiacommon.E001203008, bcnmafiacommon.E001203008Msg
	}

	var cartChat dbmlmafiacart.CartChat
	d1 := db.Table(`cart_chat`).Where(`cart_chat_room_no = ? AND chat_room_prgr_mmb_reg_id = ? AND cart_chat_room_st_cd = 'CA02600002'`, pRequest.CartChatRoomNo, pMmbInfo.MmbRegId)
	if err := d1.Take(&cartChat).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartRtimeStrmStr -> Take(&cartChat) --> pRequest.CartChatRoomNo : ", pRequest.CartChatRoomNo)
		return reply, false, bcnmafiacommon.E001203010, bcnmafiacommon.E001203010Msg
	}

	if cartChat.ChatRoomPrgrMmbRegId != pMmbInfo.MmbRegId {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartRtimeStrmStr ", "cartChat.ChatRoomPrgrMmbRegId != pMmbInfo.MmbRegId")
		return reply, false, bcnmafiacommon.E001203011, bcnmafiacommon.E001203011Msg
	}

	if cartChat.StrmYn != "Y" {
		return reply, false, bcnmafiacommon.E001203009, bcnmafiacommon.E001203009Msg
	}

	rClient := utility.RedisInit()
	defer rClient.Close()
	if err := rClient.GetKey(cartChat.CartChatRoomRcgnId, &redisCartChatInfo); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartRtimeStrmStr -> GetKey --> cartChat.CartChatRoomRcgnId : ", cartChat.CartChatRoomRcgnId)
		return reply, false, bcnmafiacommon.E001203003, bcnmafiacommon.E001203003Msg
	}

	//ivsClient := utility.IvsInit()
	//channelName := bcnmafiacart.PrefixIvsChannelName + cartChat.CartChatRoomNo
	//
	//if redisCartChatInfo.CartLiveStrmTkn == "" { // Stream Key가 없는 경우 채널 생성 후 레디스에 Stream Key 저장
	//
	//	// 새로운 채널 생성
	//	ch, err := ivsClient.CreateIvsChannel(channelName, pRequest.CartNo)
	//	if err != nil {
	//		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartRtimeStrmStr -> CreateChannel --> pRequest.CartNo : ", pRequest.CartNo)
	//		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartRtimeStrmStr -> CreateChannel --> err : ", err)
	//		return reply, false, bcnmafiacommon.E001203003, bcnmafiacommon.E001203003Msg
	//	}
	//
	//	ivsChannelInfo = utility.IvsChannelInfo{
	//		IngestEndpoint:   ch.IngestEndpoint,
	//		StreamKey:        ch.StreamKey, // 생성된 채널의 Stream Key
	//		PlaybackEndpoint: ch.PlaybackEndpoint,
	//	}
	//
	//} else { // Stream Key가 있는 경우 Stream Key 재발급 후 저장
	//
	//	// 기존 채널의 arn 조회
	//	channelArn, err := ivsClient.GetIvsChannelArn(channelName)
	//	if err != nil {
	//		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartRtimeStrmStr -> GetIvsChannelArn", "channelName", channelName)
	//		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartRtimeStrmStr -> GetIvsChannelArn", "err: ", err)
	//		return reply, false, bcnmafiacommon.E001203003, bcnmafiacommon.E001203003Msg
	//	}
	//
	//	// 새로운 Stream Key 생성
	//	newStreamKey, err := ivsClient.NewStreamKey(channelArn)
	//	if err != nil {
	//		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartRtimeStrmStr -> NewStreamKey", "channelName: ", channelName)
	//		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartRtimeStrmStr -> NewStreamKey", "err: ", err)
	//		return reply, false, bcnmafiacommon.E001203003, bcnmafiacommon.E001203003Msg
	//	}
	//
	//	// 채널의 엔드포인트 조회
	//	ch, err := ivsClient.GetChannelInfo(channelArn)
	//	if err != nil {
	//		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartRtimeStrmStr -> NewStreamKey", "channelName", channelName)
	//		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartRtimeStrmStr -> NewStreamKey", "err: ", err)
	//		return reply, false, bcnmafiacommon.E001203003, bcnmafiacommon.E001203003Msg
	//	}
	//
	//	ivsChannelInfo = utility.IvsChannelInfo{
	//		IngestEndpoint:   ch.IngestEndpoint,
	//		StreamKey:        newStreamKey, // 새로 발급받은 Stream Key
	//		PlaybackEndpoint: ch.PlaybackEndpoint,
	//	}
	//}

	// redisCartChatInfo.RtimeStrmRecvUrl의 값이 존재하면 현재 라이브 스트리밍 중
	redisCartChatInfo.RtimeStrmRecvUrl = ivsChannelInfo.PlaybackEndpoint
	redisCartChatInfo.CartLiveStrmTkn = ivsChannelInfo.StreamKey

	if err := rClient.SetKey(cartChat.CartChatRoomRcgnId, &redisCartChatInfo, 0); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartRtimeStrmStr -> SetKey --> cartChat.CartChatRoomRcgnId : ", cartChat.CartChatRoomRcgnId)
		return reply, false, bcnmafiacommon.E001203003, bcnmafiacommon.E001203003Msg
	}

	// 송출을 위해 송출자에게 송출 URL과 스트림 Key 제공
	reply.CartLiveStrmUrl = "rtmps://" + ivsChannelInfo.IngestEndpoint + ":443/app/"
	reply.CartLiveStrmTkn = ivsChannelInfo.StreamKey

	// 수신을 위해 채팅방 참여 중인 회원에게 Playback 엔드포인트를 Broadcast
	kClient := kafkautility.KafkaInit()
	defer kClient.Close()
	byteMsg := newByteMessage("s", bcnmafiacart.MsgStrmStr, "", "", "", []string{ivsChannelInfo.PlaybackEndpoint})
	if err := kafkasdkservice.ProduceOnce(cartChat.CartChatRoomNo, byteMsg); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartRtimeStrmStr -> kClient.Produce() --> err: ", err.Error())
		return reply, false, bcnmafiacommon.E001203003, bcnmafiacommon.E001203003Msg
	}

	return reply, true, "", ""
}

// CartRtimeStrmEnd : 카르텔실시간스트리밍종료
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartRtimeStrmEndReqInfo
// @Return bool, string, string
func CartRtimeStrmEnd(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartRtimeStrmEndReqInfo) (bool, string, string) {

	// 카르텔 개설자와 운영자만 실시간스트리밍 종료 가능
	loginMmbAuth, _ := cartAdminAuthInfo(db, pRequest.CartNo, pMmbInfo)
	if !(loginMmbAuth.CartMmbDvCd == bcnmafiacart.CartMmbDvMaster || loginMmbAuth.CartMmbDvCd == bcnmafiacart.CartMmbDvAdmin) {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartRtimeStrmStr -> loginMmbAuth.CartMmbDvCd -->", loginMmbAuth.CartMmbDvCd)
		return false, bcnmafiacommon.E001203003, bcnmafiacommon.E001203003Msg
	}

	var cartChat dbmlmafiacart.CartChat
	d1 := db.Table(`cart_chat`).Where(`cart_chat_room_no = ? AND chat_room_prgr_mmb_reg_id = ? AND cart_chat_room_st_cd = 'CA02600002'`, pRequest.CartChatRoomNo, pMmbInfo.MmbRegId)
	if err := d1.Take(&cartChat).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartRtimeStrmEnd -> Take(&cartChat) --> pRequest.CartChatRoomNo : ", pRequest.CartChatRoomNo)
		return false, bcnmafiacommon.E001203003, bcnmafiacommon.E001203003Msg
	}

	if cartChat.ChatRoomPrgrMmbRegId != pMmbInfo.MmbRegId {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartRtimeStrmEnd ", "cartChat.ChatRoomPrgrMmbRegId != pMmbInfo.MmbRegId")
		return false, bcnmafiacommon.E001203011, bcnmafiacommon.E001203011Msg
	}

	var redisCartChatInfo bmlmafiacart.RedisCartChatInfo

	rClient := utility.RedisInit()
	defer rClient.Close()
	if err := rClient.GetKey(cartChat.CartChatRoomRcgnId, &redisCartChatInfo); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartRtimeStrmStr -> GetKey --> cartChat.CartChatRoomRcgnId : ", cartChat.CartChatRoomRcgnId)
		return false, bcnmafiacommon.E001203003, bcnmafiacommon.E001203003Msg
	}

	// 레디스의 실시간 스트리밍수신 URL 초기화
	redisCartChatInfo.RtimeStrmRecvUrl = ""

	if err := rClient.SetKey(cartChat.CartChatRoomRcgnId, &redisCartChatInfo, 0); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartRtimeStrmStr -> SetKey --> cartChat.CartChatRoomRcgnId : ", cartChat.CartChatRoomRcgnId)
		return false, bcnmafiacommon.E001203003, bcnmafiacommon.E001203003Msg
	}

	// 실시간 스트리밍 종료 시스템 메시지 broadcast
	kClient := kafkautility.KafkaInit()
	defer kClient.Close()
	byteMsg := newByteMessage("s", bcnmafiacart.MsgStrmEnd, "", "", "", []string{})
	if err := kafkasdkservice.ProduceOnce(cartChat.CartChatRoomNo, byteMsg); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartRtimeStrmEnd -> kClient.Produce() --> err: ", err.Error())
		return false, bcnmafiacommon.E001203003, bcnmafiacommon.E001203003Msg
	}

	//ivsClient := utility.IvsInit()
	//channelName := bcnmafiacart.PrefixIvsChannelName + cartChat.CartChatRoomNo
	//
	//channelArn, err := ivsClient.GetIvsChannelArn(channelName)
	//if err != nil {
	//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartRtimeStrmEnd -> GetIvsChannelArn", "channelName", channelName)
	//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartRtimeStrmEnd -> GetIvsChannelArn", "err: ", err)
	//	return false, bcnmafiacommon.E001203003, bcnmafiacommon.E001203003Msg
	//}
	//
	//if err := ivsClient.StopStream(channelArn); err != nil {
	//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartRtimeStrmEnd -> StopStream", "channelName", channelName)
	//	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartRtimeStrmEnd -> StopStream", "err: ", err)
	//	return false, bcnmafiacommon.E001203003, bcnmafiacommon.E001203003Msg
	//}

	return true, "", ""

}

// CartChatRoomEnd : 카르텔채팅방종료
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartChatRoomEndReqInfo
// @Return bool, string, string
func CartChatRoomEnd(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartChatRoomEndReqInfo) (bool, string, string) {

	// 카르텔 개설자와 운영자만 채팅방 종료 가능
	loginMmbAuth, _ := cartAdminAuthInfo(db, pRequest.CartNo, pMmbInfo)
	if !(loginMmbAuth.CartMmbDvCd == bcnmafiacart.CartMmbDvMaster || loginMmbAuth.CartMmbDvCd == bcnmafiacart.CartMmbDvAdmin) {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartRtimeStrmStr -> loginMmbAuth.CartMmbDvCd -->", loginMmbAuth.CartMmbDvCd)
		return false, bcnmafiacommon.E001203003, bcnmafiacommon.E001203003Msg
	}

	d1 := db.Table(`cart_chat`).Where(`cart_chat_room_no = ? AND chat_room_prgr_mmb_reg_id = ? AND cart_chat_room_st_cd = "CA02600002")`, pMmbInfo.MmbRegId, pRequest.CartChatRoomNo)
	if res := d1.Updates(map[string]interface{}{"cart_chat_room_st_cd": bcnmafiacart.CartChatDeleted}).RowsAffected; res < 1 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomEnd -> Updates(`cart_chat_room_st_cd`) --> pRequest.CartChatRoomNo : ", pRequest.CartChatRoomNo)
		return false, bcnmafiacommon.E001203003, bcnmafiacommon.E001203003Msg
	}

	// 채팅방 종료 시스템 메시지 broadcast
	kClient := kafkautility.KafkaInit()
	defer kClient.Close()
	byteMsg := newByteMessage("s", bcnmafiacart.MsgAdmnEnd, "", "", "", []string{})
	if err := kafkasdkservice.ProduceOnce(pRequest.CartChatRoomNo, byteMsg); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomEnd -> kClient.Produce() --> err: ", err.Error())
		return false, bcnmafiacommon.E001203003, bcnmafiacommon.E001203003Msg
	}
	return true, "", ""
}

func makeChatCntnUrl(mmbNo string, cartChatRoomNo string) string {
	return "wss://chat.mafinft.com/chat/" + mmbNo + "/" + cartChatRoomNo
}

func newMessage(cmm, mt, msg, nick, tk string, urls []string) bmlmafiacart.Message {
	return bmlmafiacart.Message{
		Command:     cmm,
		MessageType: mt,
		Message:     msg,
		Nickname:    nick,
		Jwt:         tk,
		Urls:        urls,
	}
}

func newByteMessage(cmm, mt, msg, nick, tk string, urls []string) []byte {
	m := bmlmafiacart.Message{
		Command:     cmm,
		MessageType: mt,
		Message:     msg,
		Nickname:    nick,
		Jwt:         tk,
		Urls:        urls,
	}

	bMsg, _ := json.Marshal(m)
	return bMsg
}
