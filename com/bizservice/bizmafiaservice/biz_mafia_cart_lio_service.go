package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	"bcapi/lib/kafkasdk/kafkautility"
	"bcapi/lib/utility"
	"database/sql"
	"encoding/json"
	"gorm.io/gorm"
)

// CartChatRoomOpen : 카르텔채팅방개설
// @Summary :
// @Description :
//  1. 채팅방 개설 가능 여부 확인(카르텔 개설자)
//  2. 카르텔 채팅방 번호 생성
//  3. 카르텔 채팅방 식별 ID 생성  - redis key
//  4. 레디스 채팅방 정보 생성     - redis value
//  5. 카프카 토픽 생성 = 카르텔 채팅방 번호
//  6. 카르텔 채팅방 정보 생성 후 DB 저장
//
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartChatRoomOpenReqInfo
// @Return *bmlmafiacart.CartChatRoomOpenInfoReply, bool, string, string
func CartChatRoomOpen(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartChatRoomOpenReqInfo) (bmlmafiacart.CartChatRoomOpenInfoReply, bool, string, string) {

	var (
		cartChat        dbmlmafiacart.CartChat
		cartChatImgInfo dbmlmafiacart.CartChatImg
		reply           bmlmafiacart.CartChatRoomOpenInfoReply

		errFlag bool // 오류 발생 시 카프카 토픽 삭제용 플래그
	)

	// 카르텔 개설자만 채팅방 개설 가능
	loginMmbAuth, _ := cartAdminAuthInfo(db, pRequest.CartNo, pMmbInfo)
	if loginMmbAuth.CartMmbDvCd != bcnmafiacart.CartMmbDvMaster {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomOpen -> loginMmbAuth.CartMmbDvCd -->", loginMmbAuth.CartMmbDvCd)
		return reply, false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
	}

	// 카르텔 채팅방 번호, 카르텔 채팅방 식별 ID 생성
	cartChatRoomNo := utility.MakeBizNumber(bcnmafiacart.PrefixNoChatRoom, bcnmafiacart.SuffixNoChatRoom)
	cartChatRoomRcgnId := bcnmafiacart.PrefixNoChatRoom + pRequest.CartNo + cartChatRoomNo

	// DB 시간 조회
	srvrTime, _ := utility.GetSrvrTime(db)

	newChatRoomInfo := bmlmafiacart.RedisCartChatInfo{
		CartNo:           pRequest.CartNo,
		CartChatRoomNo:   cartChatRoomNo,
		PtcnMmbCnt:       0,
		RtimeStrmYn:      pRequest.RtimeStrmYn,
		RtimeStrmRecvUrl: "",
		IssTm:            srvrTime,
	}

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

	// 채팅방 정보 생성
	cartChat = dbmlmafiacart.CartChat{
		CartChatRoomRegId:  utility.MakeBizID(bcnmafiacart.PrefixRegIdCartChat, bcnmafiacart.SuffixRegIdCartChat),
		CartRegId:          loginMmbAuth.CartRegId,
		CartChatRoomNo:     cartChatRoomNo,
		CartChatRoomNm:     pRequest.CartChatRoomNm,
		CartChatRoomStCd:   bcnmafiacart.CartChatReg,
		CartChatRoomDestn:  pRequest.CartChatRoomDestn,
		RtimeStrmYn:        pRequest.RtimeStrmYn,
		SrtSeq:             0,
		CartChatRoomRcgnId: cartChatRoomRcgnId,
		Regdt:              srvrTime,
		Moddt:              sql.NullTime{},
		Modifr:             "",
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
		ImgLogicPath:      pRequest.CartChatImgUrl,
		Regdt:             srvrTime,
		Regr:              pMmbInfo.MmbRegId,
		Moddt:             sql.NullTime{},
		Modifr:            "",
	}

	if err := tx.Table(`cart_chat_img`).Create(&cartChatImgInfo).Error; err != nil {
		errFlag = true
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomOpen -> Create(&cartChatImgInfo) --> cartChatImgInfo :", &cartChatImgInfo)
		return reply, false, bcnmafiacommon.E001203001, bcnmafiacommon.E001203001Msg
	}

	// 트랜잭션 COMMIT or 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		errFlag = true
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "RcmdCartReg->Commit Error", txErr.Error())
		return reply, false, bcnmafiacommon.E001203001, bcnmafiacommon.E001203001Msg
	}

	reply.CartChatRoomNo = cartChatRoomNo

	return reply, true, "", ""
}

// CartChatRoomInfoInq : 카르텔채팅방정보조회
// @Summary :
// @Description :
//  1. 요청정보의 카르텔채팅방번호로 카르텔채팅방 정보 조회
//  2. 카르텔채팅이미지 url 조회
//  3. 1에서 조회한 정보중 식별 id로 레디스에서 채팅 참여인원 조회
//  4. 정보를 reply에 담아 반환
//
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartChatRoomInfoInqReq
// @Return *bmlmafiacart.CartChatRoomOpenInfoReply, bool, string, string
func CartChatRoomInfoInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartChatRoomInfoInqReq) (bmlmafiacart.CartChatRoomInfoReply, bool, string, string) {

	var (
		cartCart          dbmlmafiacart.CartChat
		redisCartChatInfo bmlmafiacart.RedisCartChatInfo

		cartChatRoomStNm string
		imgLogicPath     string

		reply bmlmafiacart.CartChatRoomInfoReply
	)

	cartNEnty_v2, enc := getCartNEntry_v2(db, &pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}

	if cartNEnty_v2.CartNtryStCd != bcnmafiacart.CartNtryStJoined {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbGrdInfoInq --> cartNEnty_v2.CartNtryStCd:", cartNEnty_v2.CartNtryStCd)
		return reply, false, bcnmafiacommon.E001203005, bcnmafiacommon.E001203005Msg
	}

	// 채팅방 정보 조회
	err := db.Table(`cart_chat`).Where(`cart_chat_room_no = ?`, pRequest.CartChatRoomNo).Take(&cartCart).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomInfoInq -> Take --> CartChatRoomNo :", pRequest.CartChatRoomNo)
		return reply, false, bcnmafiacommon.E001203002, bcnmafiacommon.E001203002Msg
	}

	dbChatRoomInfo := db.Select(`img_logic_path, (SELECT com_cd_nm FROM com_cd_info WHERE com_cd = ?) as cart_chat_room_st_nm`, cartCart.CartChatRoomStCd).Table(`cart_chat_img cci`)
	dbChatRoomInfo = dbChatRoomInfo.Where(`cci.cart_chat_room_reg_id = ?`, cartCart.CartChatRoomRegId)
	row := dbChatRoomInfo.Row()
	if err := row.Err(); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomInfoInq-->dbChatRoomInfo.Row")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001203002, err.Error())
		return reply, false, bcnmafiacommon.E001203002, bcnmafiacommon.E001203002Msg
	}

	if err := row.Scan(&imgLogicPath, &cartChatRoomStNm); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomInfoInq-->dbChatRoomInfo.Row.Scan")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001203002, err.Error())
		return reply, false, bcnmafiacommon.E001203002, bcnmafiacommon.E001203002Msg
	}

	// 참여인원 조회를 위해 레디스 접근
	rClient := utility.RedisInit()
	defer rClient.Close()
	if err := rClient.GetKey(cartCart.CartChatRoomRcgnId, &redisCartChatInfo); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomInfoInq -> GetKey --> CartChatRoomRcgnId :", cartCart.CartChatRoomRcgnId)
		return reply, false, bcnmafiacommon.E001203002, bcnmafiacommon.E001203002Msg
	}

	reply = bmlmafiacart.CartChatRoomInfoReply{
		CartChatRoomNm:    cartCart.CartChatRoomNm,
		CartChatRoomDestn: cartCart.CartChatRoomDestn,
		CartChatRoomStCd:  cartCart.CartChatRoomStCd,
		CartChatRoomStNm:  cartChatRoomStNm,
		RtimeStrmYn:       cartCart.RtimeStrmYn,
		CartChatImgUrl:    imgLogicPath,
		PtcnMmbCnt:        redisCartChatInfo.PtcnMmbCnt,
	}

	return reply, true, "", ""
}

// CartChatRoomInfoChg : 카르텔채팅방정보수정
// @Summary :
// @Description : 특정 카르텔 채팅방의 정보를 반환
// 1. 수정자가 개설자인지 확인
// 2. 채팅 방 번호로 채팅방 정보 조회
// 3. (채팅방명, 채팅방상태코드, 실시간스트리밍여부) 업데이트 / 채팅방 설명 변경 불가, 채팅방상태코드 default=사용중
// 4. (채팅방이미지URL) 업데이트
//
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartChatRoomInfoChgReq
// @Return bool, string, string
func CartChatRoomInfoChg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartChatRoomInfoChgReq) (bool, string, string) {

	var (
		cartChat    dbmlmafiacart.CartChat
		cartChatImg dbmlmafiacart.CartChatImg

		orgRtimeStrmYn string
	)

	// 카르텔 개설자만 채팅방 수정 가능
	loginMmbAuth, _ := cartAdminAuthInfo(db, pRequest.CartNo, pMmbInfo)
	if loginMmbAuth.CartMmbDvCd != bcnmafiacart.CartMmbDvMaster {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomInfoChg -> loginMmbAuth.CartMmbDvCd -->", loginMmbAuth.CartMmbDvCd)
		return false, bcnmafiacommon.E001203003, bcnmafiacommon.E001203003Msg
	}

	err := db.Table(`cart_chat`).Where(`cart_chat_room_no = ?`, pRequest.CartChatRoomNo).Take(&cartChat).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomInfoChg -> Take --> CartChatRoomNo :", pRequest.CartChatRoomNo)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomInfoChg -> Take --> err :", err.Error())
		return false, bcnmafiacommon.E001203003, bcnmafiacommon.E001203003Msg
	}

	orgRtimeStrmYn = cartChat.RtimeStrmYn

	// CartChat, CartChatImg 두 개의 업데이트를 트랜잭션 처리
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	srvrTime, _ := utility.GetSrvrTime(db)

	err = tx.Model(&cartChat).Where(`cart_chat_room_reg_id = ?`, cartChat.CartChatRoomRegId).UpdateColumns(dbmlmafiacart.CartChat{
		CartChatRoomNm:   pRequest.CartChatRoomNm,
		CartChatRoomStCd: bcnmafiacart.CartChatUsing,
		RtimeStrmYn:      pRequest.RtimeStrmYn,
		Moddt:            sql.NullTime{Time: srvrTime, Valid: true},
		Modifr:           pMmbInfo.MmbNo,
	}).Error

	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomInfoChg -> UpdateColumns", pRequest.CartChatRoomNo)
		tx.Rollback()
		return false, bcnmafiacommon.E001203003, bcnmafiacommon.E001203003Msg
	}

	err = tx.Model(&cartChatImg).Where(`cart_chat_room_reg_id = ?`, cartChat.CartChatRoomRegId).UpdateColumns(dbmlmafiacart.CartChatImg{
		ImgLogicPath: pRequest.CartChatImgUrl,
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

		kClient := kafkautility.KafkaInit()
		defer kClient.Close()
		if orgRtimeStrmYn == bcnmafiacart.FlagN && pRequest.RtimeStrmYn == bcnmafiacart.FlagY { // N -> Y
			byteMsg = newByteMessage("s", bcnmafiacart.MsgStrmStr, "", "", "", []string{})
		} else if orgRtimeStrmYn == bcnmafiacart.FlagY && pRequest.RtimeStrmYn == bcnmafiacart.FlagN { // Y -> N
			byteMsg = newByteMessage("s", bcnmafiacart.MsgStrmEnd, "", "", "", []string{})
		}

		if err := kClient.Produce(pRequest.CartChatRoomNo, byteMsg); err != nil {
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

	var (
		reply     bmlmafiacart.CartChatRoomListInqReply
		cartRegId string
	)

	cartNEnty_v2, enc := getCartNEntry_v2(db, &pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}

	if cartNEnty_v2.CartNtryStCd != bcnmafiacart.CartNtryStJoined {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbGrdInfoInq --> cartNEnty_v2.CartNtryStCd:", cartNEnty_v2.CartNtryStCd)
		return reply, false, bcnmafiacommon.E001203005, bcnmafiacommon.E001203005Msg
	}

	// 요청정보로 cartRegId 조회
	err := db.Select(`cart_reg_id`).Table(`cart`).Where(`cart_no = ?`, pRequest.CartNo).Take(&cartRegId).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomInfoChg -> Take --> CartChatRoomNo :", pRequest.CartNo)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomInfoChg -> Take --> err :", err.Error())
		return reply, false, bcnmafiacommon.E001203004, bcnmafiacommon.E001203004Msg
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
	d1 = d1.Where(`cc.cart_reg_id = ? and cc.cart_chat_room_st_cd IN ("CA02600001","CA02600002")`, cartRegId)
	if err := d1.Scan(&reply.CartChatRoomList).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomInfoChg -> Scan --> CartNo :", pRequest.CartNo)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomInfoChg -> Scan --> err :", err.Error)
		return reply, false, bcnmafiacommon.E001203004, bcnmafiacommon.E001203004Msg
	}

	for _, cartChatRoom := range reply.CartChatRoomList {

		var (
			ptcnMmbCnt         int64
			cartChatRoomRcgnId string
		)

		d := db.Select(`cart_chat_room_rcgn_id`).Table(`cart_chat`).Where(`cart_chat_room_no = ?`, cartChatRoom.CartChatRoomNo)
		if err := d.Take(&cartChatRoomRcgnId).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomInfoChg -> Take(&cartChatRoomRcgnId) --> CartNo :", pRequest.CartNo)
		}

		rClient := utility.RedisInit()
		if err := rClient.GetKey(cartChatRoomRcgnId, &ptcnMmbCnt); err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomListInqReq -> GetKey --> CartChatRoomNo :", cartChatRoom.CartChatRoomNm)
		}
		rClient.Close()
		cartChatRoom.PtcnMmbCnt = ptcnMmbCnt
	}

	if len(reply.CartChatRoomList) == 0 {
		reply.CartChatRoomList = make([]bmlmafiacart.CartChatRoomInfo, 0)
	}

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
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartMmbGrdInfoInq --> cartNEnty_v2.CartNtryStCd:", cartNEnty_v2.CartNtryStCd)
		return reply, false, bcnmafiacommon.E001203006, bcnmafiacommon.E001203006Msg
	}

	d1 := db.Table(`cart_chat`).Where(`cart_chat_room_no = ?`, pRequest.CartChatRoomNo)
	if err := d1.Take(&cartChat).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomInfoChg -> Scan --> CartNo :", pRequest.CartNo)
		return reply, false, bcnmafiacommon.E001203004, bcnmafiacommon.E001203004Msg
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
		return reply, false, bcnmafiacommon.E001203001, bcnmafiacommon.E001203001Msg
	}

	// 해당 채팅방의 참여회원수 1 증가
	if err := ptcnProc(pMmbInfo, cartChat.CartChatRoomRcgnId); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatPtcn -> ptcnProc --> cartChat.CartChatRoomRcgnId:", cartChat.CartChatRoomRcgnId)
		return reply, false, bcnmafiacommon.E001203001, bcnmafiacommon.E001203001Msg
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
		reply          bmlmafiacart.CartRtimeStrmStrReply
		ivsChannelInfo *utility.IvsChannelInfo
	)

	// 카르텔 개설자만 실시간스트리밍 가능
	loginMmbAuth, _ := cartAdminAuthInfo(db, pRequest.CartNo, pMmbInfo)
	if loginMmbAuth.CartMmbDvCd != bcnmafiacart.CartMmbDvMaster {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartRtimeStrmStr -> loginMmbAuth.CartMmbDvCd -->", loginMmbAuth.CartMmbDvCd)
		return reply, false, bcnmafiacommon.E001203003, bcnmafiacommon.E001203003Msg
	}

	var cartChat dbmlmafiacart.CartChat
	d1 := db.Table(`cart_chat`).Where(`cart_chat_room_no = ?`, pRequest.CartChatRoomNo)
	if err := d1.Take(&cartChat).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartRtimeStrmStr -> Take(&cartChat) --> pRequest.CartChatRoomNo : ", pRequest.CartChatRoomNo)
		return reply, false, bcnmafiacommon.E001203003, bcnmafiacommon.E001203003Msg
	}

	ivsClient := utility.IvsInit()
	channelName := bcnmafiacart.PrefixIvsChannelName + cartChat.CartChatRoomNo
	ivsChannelInfo, err := ivsClient.CreateIvsChannel(channelName)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartRtimeStrmStr -> CreateChannel --> pRequest.CartNo : ", pRequest.CartNo)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartRtimeStrmStr -> CreateChannel --> err : ", err)
		return reply, false, bcnmafiacommon.E001203003, bcnmafiacommon.E001203003Msg
	}

	var redisCartChatInfo bmlmafiacart.RedisCartChatInfo

	rClient := utility.RedisInit()
	defer rClient.Close()
	if err := rClient.GetKey(cartChat.CartChatRoomRcgnId, &redisCartChatInfo); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartRtimeStrmStr -> GetKey --> cartChat.CartChatRoomRcgnId : ", cartChat.CartChatRoomRcgnId)
		return reply, false, bcnmafiacommon.E001203003, bcnmafiacommon.E001203003Msg
	}

	redisCartChatInfo.RtimeStrmYn = "Y"
	redisCartChatInfo.RtimeStrmRecvUrl = ivsChannelInfo.PlaybackEndpoint

	if err := rClient.SetKey(cartChat.CartChatRoomRcgnId, &redisCartChatInfo, 0); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartRtimeStrmStr -> SetKey --> cartChat.CartChatRoomRcgnId : ", cartChat.CartChatRoomRcgnId)
		return reply, false, bcnmafiacommon.E001203003, bcnmafiacommon.E001203003Msg
	}

	// 송출을 위해 송출자에게 송출 URL과 스트림 Key 제공
	reply.CartLiveStrmUrl = "rtmps://" + ivsChannelInfo.StreamUrl + ":443/app/"
	reply.CartLiveStrmTkn = ivsChannelInfo.StreamKey

	// 수신을 위해 채팅방 참여 중인 회원에게 Playback 엔드포인트를 Broadcast
	kClient := kafkautility.KafkaInit()
	defer kClient.Close()
	byteMsg := newByteMessage("s", bcnmafiacart.MsgStrmStr, "", "", "", []string{ivsChannelInfo.PlaybackEndpoint})
	if err := kClient.Produce(cartChat.CartChatRoomNo, byteMsg); err != nil {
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

	// 카르텔 개설자만 실시간스트리밍 종료 가능
	loginMmbAuth, _ := cartAdminAuthInfo(db, pRequest.CartNo, pMmbInfo)
	if loginMmbAuth.CartMmbDvCd != bcnmafiacart.CartMmbDvMaster {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartRtimeStrmStr -> loginMmbAuth.CartMmbDvCd -->", loginMmbAuth.CartMmbDvCd)
		return false, bcnmafiacommon.E001203003, bcnmafiacommon.E001203003Msg
	}

	var cartChat dbmlmafiacart.CartChat
	d1 := db.Table(`cart_chat`).Where(`cart_chat_room_no = ?`, pRequest.CartChatRoomNo)
	if err := d1.Take(&cartChat).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartRtimeStrmEnd -> Take(&cartChat) --> pRequest.CartChatRoomNo : ", pRequest.CartChatRoomNo)
		return false, bcnmafiacommon.E001203003, bcnmafiacommon.E001203003Msg
	}

	var redisCartChatInfo bmlmafiacart.RedisCartChatInfo

	rClient := utility.RedisInit()
	defer rClient.Close()
	if err := rClient.GetKey(cartChat.CartChatRoomRcgnId, &redisCartChatInfo); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartRtimeStrmStr -> GetKey --> cartChat.CartChatRoomRcgnId : ", cartChat.CartChatRoomRcgnId)
		return false, bcnmafiacommon.E001203003, bcnmafiacommon.E001203003Msg
	}

	redisCartChatInfo.RtimeStrmYn = "N"

	if err := rClient.SetKey(cartChat.CartChatRoomRcgnId, &redisCartChatInfo, 0); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartRtimeStrmStr -> SetKey --> cartChat.CartChatRoomRcgnId : ", cartChat.CartChatRoomRcgnId)
		return false, bcnmafiacommon.E001203003, bcnmafiacommon.E001203003Msg
	}

	// 실시간 스트리밍 종료 시스템 메시지 broadcast
	kClient := kafkautility.KafkaInit()
	defer kClient.Close()
	byteMsg := newByteMessage("s", bcnmafiacart.MsgStrmEnd, "", "", "", []string{})
	if err := kClient.Produce(cartChat.CartChatRoomNo, byteMsg); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartRtimeStrmEnd -> kClient.Produce() --> err: ", err.Error())
		return false, bcnmafiacommon.E001203003, bcnmafiacommon.E001203003Msg
	}

	return true, "", ""

}

// CartChatRoomEnd : 카르텔채팅방종료
// @Summary :
// @Description :
// @Param db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartChatRoomEndReqInfo
// @Return bool, string, string
func CartChatRoomEnd(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartChatRoomEndReqInfo) (bool, string, string) {

	// 카르텔 개설자만 채팅방 종료 가능
	loginMmbAuth, _ := cartAdminAuthInfo(db, pRequest.CartNo, pMmbInfo)
	if loginMmbAuth.CartMmbDvCd != bcnmafiacart.CartMmbDvMaster {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartRtimeStrmStr -> loginMmbAuth.CartMmbDvCd -->", loginMmbAuth.CartMmbDvCd)
		return false, bcnmafiacommon.E001203003, bcnmafiacommon.E001203003Msg
	}

	d1 := db.Table(`cart_chat`).Where(`cart_chat_room_no = ?`, pRequest.CartChatRoomNo)
	if err := d1.Updates(map[string]interface{}{"cart_chat_room_st_cd": bcnmafiacart.CartChatDeleted}).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomEnd -> Updates(`cart_chat_room_st_cd`) --> pRequest.CartChatRoomNo : ", pRequest.CartChatRoomNo)
		return false, bcnmafiacommon.E001203003, bcnmafiacommon.E001203003Msg
	}

	// 채팅방 종료 시스템 메시지 broadcast
	kClient := kafkautility.KafkaInit()
	defer kClient.Close()
	byteMsg := newByteMessage("s", bcnmafiacart.MsgAdmnEnd, "", "", "", []string{})
	if err := kClient.Produce(pRequest.CartChatRoomNo, byteMsg); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomEnd -> kClient.Produce() --> err: ", err.Error())
		return false, bcnmafiacommon.E001203003, bcnmafiacommon.E001203003Msg
	}
	return true, "", ""
}

func makeChatCntnUrl(mmbNo string, cartChatRoomNo string) string {
	return "wss://chat.mafinft.com/" + mmbNo + "/" + cartChatRoomNo
}

func ptcnProc(pMmbInfo bmlmafiamem.MmbInfo, cartChatRoomRcgnId string) error {
	var redisCartChatInfo bmlmafiacart.RedisCartChatInfo

	rClient := utility.RedisInit()
	defer rClient.Close()
	if err := rClient.GetKey(cartChatRoomRcgnId, &redisCartChatInfo); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ptcnProc -> GetKey --> cartChatRoomRcgnId :", cartChatRoomRcgnId)
		return err
	}

	redisCartChatInfo.PtcnMmbCnt += 1

	if err := rClient.SetKey(cartChatRoomRcgnId, &redisCartChatInfo, 0); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ptcnProc -> SetKey --> cartChatRoomRcgnId :", cartChatRoomRcgnId)
		return err
	}
	return nil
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
