package bizmafiaservice

import (
	"bcapi/app"
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiamem "bcapi/com/bizconst/mafia/mem"
	bcnmafiamngcart "bcapi/com/bizconst/mafiamng/mngcart"
	bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	"bcapi/lib/awssdk"
	"bcapi/lib/kafkasdk/kafkasdkservice"
	"bcapi/lib/kafkasdk/kafkautility"
	"bcapi/lib/utility"
	"bcapi/lib/utility/page"
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/pkg/errors"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"net/http"
	"net/url"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// CartChatRoomOpen
// @Summary : 카르텔채팅방개설
// @Description :
//  1. 채팅방 구분 별 정책 검증
//  2. 채팅방 관련 데이터 생성
//     2-1. 카프카 토픽 생성
//     2-2. StrmYn == "Y" 인 경우 채널 및 스테이지 생성
//     2-3. 레디스 채팅방 정보 생성
//     2-4. DB 채팅방 정보 생성
//     2-5. DB 채팅방 사용자 정보
func CartChatRoomOpen(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartChatRoomOpenReq) (bool, string, string, bmlmafiacart.CartChatRoomOpenReply) {

	var reply bmlmafiacart.CartChatRoomOpenReply

	// 카르텔 가입상태 조회
	cartNEntyV110, enc := getCartNEntryWithCheckMemberV110(db, &pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return false, enc.Code(), enc.Msg(), reply
	}

	// 채팅방 구분코드 별 개설 가능여부 검증
	if ok, err := checkValidOpen(db, pMmbInfo, cartNEntyV110.CartRegId, cartNEntyV110.CartMmbDvCd, *pRequest); !ok {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomOpen->checkValidOpen", errors.Wrap(err, "채팅방 개설 실패"))
		return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg, reply
	}

	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	cartChatRoomNo := utility.MakeBizNumber(bcnmafiacart.PrefixNoChatRoom, bcnmafiacart.SuffixNoChatRoom)

	// 1. DB 채팅방 정보 생성
	srvrTime, _ := utility.GetSrvrTime(db)
	cartChat := dbmlmafiacart.CartChat{
		CartChatRoomRegId:    utility.MakeBizID(bcnmafiacart.PrefixRegIdCartChat, bcnmafiacart.SuffixRegIdCartChat),
		CartRegId:            cartNEntyV110.CartRegId,
		CartChatRoomNo:       cartChatRoomNo,                                                            // 채팅방번호 == 카프카 토픽
		CartChatRoomRcgnId:   bcnmafiacart.PrefixRcgnIdChatRoom + cartNEntyV110.CartNo + cartChatRoomNo, // 레디스 조회 key
		CartChatRoomStCd:     bcnmafiacart.CartChatUsing,
		CartChatRoomDvCd:     pRequest.CartChatRoomDvCd,
		CartChatRoomNm:       pRequest.CartChatRoomNm,
		CartChatRoomDestn:    pRequest.CartChatRoomDestn,
		ChatRoomPrgrMmbRegId: pMmbInfo.MmbRegId,
		StrmYn:               pRequest.StrmYn,
		Regdt:                srvrTime,
		Regr:                 pMmbInfo.MmbRegId,
	}

	if err := tx.Table("cart_chat").Create(&cartChat).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomOpen->Create(&cartChat)", errors.Wrap(err, "채팅방 개설 실패"))
		tx.Rollback()
		return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg, reply
	}

	// 2. DB 채팅방 이미지 정보 생성
	var cartChatImgUrl string
	if pRequest.CartChatImgUrl != "" {
		tgtSubDirPath := path.Join(bcnmafiamem.FileUploadCartChatRoomImg, pRequest.CartNo, cartChatRoomNo) // 실제 이미지가 저장될 경로(버킷명, 파일명 제외)
		ok, s3ImgUrl, err := UpldFileFromTmpUrl(app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], tgtSubDirPath, pRequest.CartChatImgUrl)
		if !ok {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogWarn, "CartChatRoomOpen->UpldFileFromTmpUrl", errors.Wrap(err, "채팅방 개설 실패->채팅방 이미지 S3 업로드"))
			return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg, reply
		}
		cartChatImgUrl = s3ImgUrl
	}

	cartChatImg := dbmlmafiacart.CartChatImg{
		CartChatRoomRegId: cartChat.CartChatRoomRegId,
		ImgResolCd:        bcnmafiacart.ImgSize1,
		ImgPhycPath:       "",
		ImgLogicPath:      cartChatImgUrl,
		Regdt:             srvrTime,
		Regr:              pMmbInfo.MmbRegId,
	}

	if err := tx.Table("cart_chat_img").Create(&cartChatImg).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomOpen->Create(&cartChatImg)", errors.Wrap(err, "채팅방 개설 실패"))
		return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg, reply
	}

	// 3. 카프카 토픽 생성
	kClient := kafkautility.KafkaInit()
	if err := kClient.CreateTopic(cartChatRoomNo); err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomOpen->CreateTopic", errors.Wrap(err, "채팅방 개설 실패->카프카 토픽 생성"))
		return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg, reply
	}
	defer func() {
		if tx.Error != nil {
			if err := kClient.DeleteTopic(cartChatRoomNo); err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomOpen->DeleteTopic", errors.Wrap(err, "채팅방 개설 실패->카프카 토픽 삭제"))
			}
		}
		kClient.Close()
	}()

	// 4. 레디스 채팅방 정보 생성
	redisCartChat := bmlmafiacart.RedisCartChat{
		CartNo:         pRequest.CartNo,
		CartChatRoomNo: cartChatRoomNo,
		StrmYn:         pRequest.StrmYn,     // 채팅방 설정 중 스트리밍 사용 여부
		StrmSt:         "N",                 // 현재 스트리밍 진행 여부
		StrmKy:         "",                  // 스트리밍 송출 Key
		StrmKyRcgnId:   "",                  // 스트리밍 송출 Key ARN
		StrmUrl:        "",                  // 스트리밍 송출 URL
		StrmRecvUrl:    "",                  // 스트리밍 수신 URL
		ChnlRcgnId:     "",                  // IVS 채널 ARN
		StageRcgnId:    "",                  // IVS 스테이지 ARN
		StagePtcnList:  map[string]string{}, // 스트리밍 참여 권한을 가진 회원 목록 {key: MmbNo, value: ParticipantId}
		IssTm:          srvrTime,
	}

	// 4-1. 스트리밍 사용 시 스트리밍 관련 데이터 세팅
	if pRequest.StrmYn == "Y" {

		ivsClient, err := awssdk.NewIvsClient()
		if err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomOpen->NewIvsClient", errors.Wrap(err, "채팅방 개설 실패->IVS 클라이언트 획득 실패"))
			return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg, reply
		}

		// IVS Channel 생성
		ivsChannelInfo, err := ivsClient.CreateChannel(bcnmafiacart.PrefixIvsChannel + cartChatRoomNo)
		if err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomOpen->CreateChannel", errors.Wrap(err, "채팅방 개설 실패->IVS 채널 생성"))
			return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg, reply
		}
		defer func() {
			if tx.Error != nil {
				if err := ivsClient.DeleteChannel(ivsChannelInfo.ChannelArn); err != nil {
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogWarn, "CartChatRoomOpen->DeleteChannel", errors.Wrap(err, "채팅방 개설 실패->IVS 채널 삭제"))
				}
			}
		}()

		// IVS Stage 생성
		ivsStageInfo, err := ivsClient.CreateStage(bcnmafiacart.PrefixIvsStage + cartChatRoomNo)
		if err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomOpen->CreateStage", errors.Wrap(err, "채팅방 개설 실패->IVS 스테이지 생성"))
			return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg, reply
		}
		defer func() {
			if tx.Error != nil {
				if err := ivsClient.DeleteStage(ivsStageInfo.StageArn); err != nil {
					utility.PrintLog(pMmbInfo, bcncommon.SystemLogWarn, "CartChatRoomOpen->DeleteStage", errors.Wrap(err, "채팅방 개설 실패->IVS 스테이지 삭제"))
				}
			}
		}()
		redisCartChat.StrmKy = ivsChannelInfo.StreamKey          // 스트리밍 송출 Key
		redisCartChat.StrmKyRcgnId = ivsChannelInfo.StreamKeyArn // 스트리밍 송출 Key ARN
		redisCartChat.StrmUrl = ivsChannelInfo.IngestEndpoint    // 스트리밍 송출 URL
		redisCartChat.StrmRecvUrl = ivsChannelInfo.PlaybackUrl   // 스트리밍 수신 URL
		redisCartChat.ChnlRcgnId = ivsChannelInfo.ChannelArn     // IVS 채널 ARN
		redisCartChat.StageRcgnId = ivsStageInfo.StageArn        // IVS 스테이지 ARN
		redisCartChat.StagePtcnList[pMmbInfo.MmbNo] = ""         // pMmbInfo.MmbNo가 스테이지 참여 권한이 있음을 의미
	}

	rClient := utility.RedisInit()
	if err := rClient.SetKey(cartChat.CartChatRoomRcgnId, redisCartChat, 0); err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomOpen->SetKey", errors.Wrap(err, "채팅방 개설 실패->레디스 채팅방 생성"))
		return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg, reply
	}
	defer func() {
		if tx.Error != nil {
			if err := rClient.DelKey(cartChat.CartChatRoomRcgnId); err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomOpen->DelKey", errors.Wrap(err, "채팅방 개설 실패->레디스 채팅방 삭제"))
			}
		}
		rClient.Close()
	}()

	// 트랜잭션 COMMIT or 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomOpen->Commit", errors.Wrap(txErr, "채팅방 개설 실패"))
		return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg, reply
	}

	reply.CartChatRoomNo = cartChatRoomNo

	return true, "", "", reply
}

// CartChatRoomInfoInq
// @Summary : 카르텔채팅방정보조회
// @Description :
func CartChatRoomInfoInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartChatRoomInfoInqReq) (bmlmafiacart.CartChatRoomInfoInqReply, bool, string, string) {

	var reply bmlmafiacart.CartChatRoomInfoInqReply

	_, enc := getCartNEntryWithCheckMemberV110(db, &pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}

	dbCartChatInfo := db.Select(`
		cc.cart_chat_room_nm AS CartChatRoomNm,
		cc.cart_chat_room_destn AS CartChatRoomDestn,
		cc.cart_chat_room_dv_cd AS CartChatRoomDvCd,
		cc.cart_chat_room_st_cd AS CartChatRoomStCd,
		cc.strm_yn AS StrmYn,
		mi.mmb_no AS ChatRoomPrgrMmbNo,
		mi.nick AS ChatRoomPrgrMmbNick,
		mpi.file_logic_path AS ProfNftCrdImgUrl,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = cc.cart_chat_room_st_cd) AS CartChatRoomStNm,
		(SELECT img_logic_path FROM cart_chat_img WHERE cart_chat_room_reg_id = cc.cart_chat_room_reg_id) AS CartChatImgUrl`)
	dbCartChatInfo = dbCartChatInfo.Table("cart_chat cc")
	dbCartChatInfo = dbCartChatInfo.Joins("JOIN mmb_info mi ON mi.mmb_reg_id = cc.chat_room_prgr_mmb_reg_id")
	dbCartChatInfo = dbCartChatInfo.Joins("JOIN mmb_prof_img mpi ON mi.mmb_reg_id = mpi.mmb_reg_id")
	dbCartChatInfo = dbCartChatInfo.Where("cc.cart_chat_room_no = ? AND cc.cart_chat_room_st_cd = ? AND mi.mmb_st_cd ='MB00500005'", pRequest.CartChatRoomNo, bcnmafiacart.CartChatUsing)
	if err := dbCartChatInfo.Find(&reply).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomInfoInq->Find(&reply)", err)
		return reply, false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
	}

	if dbCartChatInfo.RowsAffected == 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomInfoInq", "dbCartChatInfo.RowsAffected == 0")
		return reply, false, bcnmafiacommon.E001203005, bcnmafiacommon.E001203005Msg
	}

	rClient := utility.RedisInit()
	defer rClient.Close()

	// 현재 채팅방에 참여중인 회원 수 조회하여 반환
	ptcnMmbCnt, err := rClient.HLen(bcnmafiacart.PrefixChatMmbList + pRequest.CartNo + pRequest.CartChatRoomNo)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomListInq->GetKey", err)
		return reply, false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
	}

	reply.PtcnMmbCnt = ptcnMmbCnt

	return reply, true, "", ""
}

// CartChatRoomInfoChg
// @Summary : 카르텔채팅방정보수정
// @Description :
func CartChatRoomInfoChg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartChatRoomInfoChgReq) (bool, string, string) {

	var (
		cartChat dbmlmafiacart.CartChat
	)

	_, enc := getCartNEntryWithCheckMemberV110(db, &pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return false, enc.Code(), enc.Msg()
	}

	dbCartChat := db.Table("cart_chat")
	dbCartChat = dbCartChat.Where("cart_chat_room_no = ? AND chat_room_prgr_mmb_reg_id = ? AND cart_chat_room_st_cd = ?", pRequest.CartChatRoomNo, pMmbInfo.MmbRegId, bcnmafiacart.CartChatUsing)
	if err := dbCartChat.Take(&cartChat).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomInfoChg->Take(&cartChat)", err)
		return false, bcnmafiacommon.E001203006, bcnmafiacommon.E001203006Msg
	}

	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	var actionCd = make([]string, 0)
	if cartChat.StrmYn == "Y" && pRequest.StrmYn == "N" { // 스트리밍 Y -> N
		if err := strmEnvrDel(tx, cartChat); err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomInfoChg->strmEnvrDel", err.Error())
			return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
		}
		actionCd = append(actionCd, bcnmafiacart.MsgActCd004)

	} else if cartChat.StrmYn == "N" && pRequest.StrmYn == "Y" { // 스트리밍 N -> Y
		if err := strmEnvrCre(tx, cartChat); err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomInfoChg->strmEnvrCre", err)
			return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
		}
		actionCd = append(actionCd, bcnmafiacart.MsgActCd005)
	}

	srvrTime, _ := utility.GetSrvrTime(db)

	var orgImgUrl string
	dbCartChatImg := db.Select("img_logic_path").Table("cart_chat_img").Where("cart_chat_room_reg_id = ?", cartChat.CartChatRoomRegId).Find(&orgImgUrl)
	if err := dbCartChatImg.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomInfoChg->strmEnvrCre", err)
		return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
	}

	var newCartChatImgUrl string

	if len(pRequest.CartChatImgUrl) == 0 || orgImgUrl == pRequest.CartChatImgUrl { // default 이미지로 설정하거나 이미지를 수정하지 않는 경우
		newCartChatImgUrl = pRequest.CartChatImgUrl

	} else { // 기존과 다른 이미지로 수정하는 경우
		newImgUrl := pRequest.CartChatImgUrl
		_, fileName := path.Split(newImgUrl)
		pTgtUrl := path.Join(bcnmafiamem.FileUploadCartChatRoomImg, pRequest.CartNo, pRequest.CartChatRoomNo, fileName)
		ok, _, errMsg := utility.AwsS3CopyDeleteFile(app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], newImgUrl, pTgtUrl)
		if !ok {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomInfoChg->AwsS3CopyDeleteFile")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001203000, errMsg)
			return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
		}

		u, err := url.Parse(newImgUrl)
		if err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomInfoChg->Parse")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, bcnmafiacommon.E001203000, errMsg)
			return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
		}

		newCartChatImgUrl = strings.Replace(newImgUrl, u.EscapedPath(), "/"+pTgtUrl, -1)
	}

	dbCartChatUpdate := tx.Table("cart_chat").Where("cart_chat_room_no = ?", pRequest.CartChatRoomNo).UpdateColumns(map[string]interface{}{
		"cart_chat_room_nm":    pRequest.CartChatRoomNm,
		"cart_chat_room_destn": pRequest.CartChatRoomDestn,
		"moddt":                sql.NullTime{Time: srvrTime, Valid: true},
		"modifr":               sql.NullString{String: pMmbInfo.MmbRegId, Valid: true},
	})

	if err := dbCartChatUpdate.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomInfoChg->UpdateColumns", err)
		return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
	}

	dbCartChatImgUpdate := tx.Table("cart_chat_img").Where("cart_chat_room_reg_id = ?", cartChat.CartChatRoomRegId).UpdateColumns(map[string]interface{}{
		"img_logic_path": newCartChatImgUrl,
		"moddt":          sql.NullTime{Time: srvrTime, Valid: true},
		"modifr":         sql.NullString{String: pMmbInfo.MmbRegId, Valid: true},
	})

	if err := dbCartChatImgUpdate.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomInfoChg->UpdateColumns", err)
		return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
	}

	cartChatRoomInfoChgMsg := bmlmafiacart.ChatMsg{
		Command:        "s",
		MsgType:        bcnmafiacart.MsgDvSettpChg,
		CartChatRoomNm: pRequest.CartChatRoomNm, // 변경된 채팅방명
		CartChatImgUrl: newCartChatImgUrl,       // 변경된 채팅방이미지 URL
		ActionCd:       actionCd,
	}

	if err := kafkasdkservice.ProduceOnce(cartChat.CartChatRoomNo, cartChatRoomInfoChgMsg); err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomInfoChg->ProduceOnce", err)
		return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
	}

	// 트랜잭션 COMMIT or 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomInfoChg->Commit Error", txErr.Error())
		return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
	}

	return true, "", ""
}

// CartChatRoomListInq
// @Summary : 카르텔채팅방목록조회
// @Description : 카르텔 내 생성된 채팅방의 목록을 조회함
func CartChatRoomListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartChatRoomListInqReq) (bmlmafiacart.CartChatRoomListInqReply, bool, string, string) {
	var reply bmlmafiacart.CartChatRoomListInqReply

	cartNEntyV110, enc := getCartNEntryWithCheckMemberV110(db, &pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return bmlmafiacart.CartChatRoomListInqReply{}, false, enc.Code(), enc.Msg()
	}

	dbCartChatInfo := db.Select(`
		cart_chat_room_no AS CartChatRoomNo,
		cart_chat_room_nm AS CartChatRoomNm,
		cart_chat_room_destn AS CartChatRoomDestn,
		cart_chat_room_dv_cd AS CartChatRoomDvCd,
		cart_chat_room_st_cd AS CartChatRoomStCd,
		strm_yn AS StrmYn,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = cc.cart_chat_room_st_cd) AS CartChatRoomStNm,
		(SELECT img_logic_path FROM cart_chat_img WHERE cart_chat_room_reg_id = cc.cart_chat_room_reg_id) AS CartChatImgUrl`)
	dbCartChatInfo = dbCartChatInfo.Table("cart_chat cc")
	dbCartChatInfo = dbCartChatInfo.Where("cc.cart_reg_id = ? AND cc.cart_chat_room_st_cd = ?", cartNEntyV110.CartRegId, bcnmafiacart.CartChatUsing)

	err, sp := new(page.SimplyPageInfo).SimplyPagination(dbCartChatInfo, pRequest.PageNo, pRequest.Pagerecnum, &reply.CartChatRoomList)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomListInq->SimplyPagination", err)
		return bmlmafiacart.CartChatRoomListInqReply{}, false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
	}

	rClient := utility.RedisInit()
	defer rClient.Close()

	for _, cartChatRoom := range reply.CartChatRoomList {
		// 현재 채팅방에 참여중인 회원 수 반환
		ptcnMmbCnt, err := rClient.HLen(bcnmafiacart.PrefixChatMmbList + pRequest.CartNo + cartChatRoom.CartChatRoomNo)
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartChatRoomListInq->GetKey", err)
			continue
		}
		cartChatRoom.PtcnMmbCnt = ptcnMmbCnt
	}

	reply.PageInfo = sp

	return reply, true, "", ""
}

// CartChatRoomPtcn
// @Summary : 카르텔채팅방참여
// @Description :
func CartChatRoomPtcn(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartChatRoomPtcnReq) (bmlmafiacart.CartChatRoomPtcnReply, bool, string, string) {

	var (
		reply       bmlmafiacart.CartChatRoomPtcnReply
		cartChat    dbmlmafiacart.CartChat
		cartChatUsr dbmlmafiacart.CartChatUsr
	)

	cartNEntyV110, enc := getCartNEntryWithCheckMemberV110(db, &pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return reply, false, enc.Code(), enc.Msg()
	}

	// cart_chat 조회
	dbCartChat := db.Table("cart_chat").Where("cart_chat_room_no = ? AND cart_chat_room_st_cd = ?", pRequest.CartChatRoomNo, bcnmafiacart.CartChatUsing)
	if err := dbCartChat.Take(&cartChat).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomPtcn->Take(&cartChat)", err.Error())
		return bmlmafiacart.CartChatRoomPtcnReply{}, false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
	}

	// cart_chat_usr 조회
	dbCartChatUsr := db.Table("cart_chat_usr").Where("cart_chat_room_reg_id = ? AND mmb_reg_id = ?", cartChat.CartChatRoomRegId, pMmbInfo.MmbRegId)
	if err := dbCartChatUsr.Find(&cartChatUsr).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomPtcn->Take(&cartChatUsr)", err.Error())
		return bmlmafiacart.CartChatRoomPtcnReply{}, false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
	}

	srvrTime, _ := utility.GetSrvrTime(db)

	var chatRoomUsrDvCd = bcnmafiacart.ChatUsrGen
	if strings.Compare(pMmbInfo.MmbRegId, cartChat.ChatRoomPrgrMmbRegId) == 0 {
		chatRoomUsrDvCd = bcnmafiacart.ChatUsrPrgr
	}

	// 채팅방 입장 조건 확인
	switch cartChat.CartChatRoomDvCd {
	case bcnmafiacart.CartChatDvCdOpen: // 오픈채팅방

		// 강제 퇴장이 아니면 입장 가능
		if strings.Compare(cartChatUsr.ChatRoomPtcnStCd, bcnmafiacart.ChatRoomPtcnStCdCmplsExt) == 0 {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartChatRoomPtcn", fmt.Sprintf("participation request of blocked member number: %s, chatroom number: %s", pMmbInfo.MmbNo, pRequest.CartChatRoomNo))
			return bmlmafiacart.CartChatRoomPtcnReply{}, false, bcnmafiacommon.E001203022, bcnmafiacommon.E001203022Msg
		}

		// 최초 입장 시 사용자 정보 생성
		if dbCartChatUsr.RowsAffected == 0 {
			cartChatUsr = dbmlmafiacart.CartChatUsr{
				CartChatRoomRegId: cartChat.CartChatRoomRegId,
				MmbRegId:          pMmbInfo.MmbRegId,
				ChatRoomUsrDvCd:   chatRoomUsrDvCd,
				ChatPtcnTkn:       bcnmafiacart.PrefixChatPtcnTkn + pMmbInfo.MmbRegId + pRequest.CartChatRoomNo,
				ChatRoomPtcnStCd:  bcnmafiacart.ChatRoomPtcnStCdPtcn, // 참여중
				PtcnDtm:           sql.NullTime{Time: srvrTime, Valid: true},
			}

			if err := db.Model(&cartChatUsr).Create(&cartChatUsr).Error; err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "CartChatRoomPtcn->Create(&cartChatUsr)", err.Error())
				return bmlmafiacart.CartChatRoomPtcnReply{}, false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
			}

		}

	// case bcnmafiacart.CartChatDvCdPsnl:

	// case bcnmafiacart.CartChatDvCdGrp:

	default:
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomPtcn", "unsupported CartChatRoomDvCd: ", cartChat.CartChatRoomDvCd)
		return bmlmafiacart.CartChatRoomPtcnReply{}, false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
	}

	// 프로필이미지URL 조회
	var profNftCrdImgUrl string
	dbProfImgUrl := db.Select("IFNULL(file_logic_path, '')").Table("mmb_prof_img").Where("mmb_reg_id = ? AND img_resol_cd = ?", pMmbInfo.MmbRegId, bcnmafiamngcart.ImgSize1)
	if err := dbProfImgUrl.Find(&profNftCrdImgUrl).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomPtcn->Take(&profNftCrdImgUrl)", err.Error())
		return bmlmafiacart.CartChatRoomPtcnReply{}, false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
	}

	redisChatPtcnTkn := bmlmafiacart.RedisChatPtcnTkn{
		CartNo:           pRequest.CartNo,
		CartChatRoomNo:   pRequest.CartChatRoomNo,
		MmbNo:            pMmbInfo.MmbNo,
		MmbRegId:         pMmbInfo.MmbRegId,
		Nick:             pMmbInfo.Nick,
		ProfNftCrdImgUrl: profNftCrdImgUrl,
		ChatRoomUsrDvCd:  cartChatUsr.ChatRoomUsrDvCd,
		CartMmbDvCd:      cartNEntyV110.CartMmbDvCd,  // 카르텔회원구분코드
		CartMmbGrdNm:     cartNEntyV110.CartMmbGrdNm, // 카르텔회원등급명
		IssTm:            srvrTime,
	}

	rClient := utility.RedisInit()
	defer rClient.Close()

	if err := rClient.SetKey(cartChatUsr.ChatPtcnTkn, redisChatPtcnTkn, 0); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomPtcn->SetKey", err)
		return bmlmafiacart.CartChatRoomPtcnReply{}, false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
	}

	reply.ChatCntnUrl = app.GetConfig().MafiChatProtocol + "://" + app.GetConfig().MafiChatDomain + "/chat/" + pRequest.MmbNo + "/" + pRequest.CartChatRoomNo
	reply.ChatPtcnTkn = utility.Ase256cbcEnc(pMmbInfo.MmbRegId+pRequest.CartChatRoomNo, bcnmafiacommon.AesKey)
	reply.ChatRoomUsrDvCd = cartChatUsr.ChatRoomUsrDvCd
	reply.CartChatRoomDvCd = cartChat.CartChatRoomDvCd
	reply.StrmYn = cartChat.StrmYn

	return reply, true, "", ""
}

// StrmAuthChg
// @Summary : 스트리밍권한변경
// @Description : redisCartChat.StagePtcnList 에 존재하는 key를 회원번호로 갖는 회원은 스트리밍 권한이 있음을 의미함
func StrmAuthChg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.StrmAuthChgReq) (bool, string, string) {

	var (
		cartChat          dbmlmafiacart.CartChat
		cartChatRoomRegId string
	)

	_, enc := getCartNEntryWithCheckMemberV110(db, &pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return false, enc.Code(), enc.Msg()
	}

	resultFlag, errCd, errMsg, chgMmbInfo := GetMmbInfo(db, "", pRequest.ChgMmbNo)
	if !resultFlag {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StrmAuthChg->GetMmbInfo", errCd)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StrmAuthChg->GetMmbInfo", errMsg)
		return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
	}

	_, enc = getCartNEntryWithCheckMemberV110(db, &chgMmbInfo, pRequest.CartNo)
	if enc != nil {
		return false, enc.Code(), enc.Msg()
	}

	dbCartChat := db.Table("cart_chat")
	dbCartChat = dbCartChat.Where("cart_chat_room_no = ? AND chat_room_prgr_mmb_reg_id = ? AND cart_chat_room_st_cd = ?", pRequest.CartChatRoomNo, pMmbInfo.MmbRegId, bcnmafiacart.CartChatUsing)
	if err := dbCartChat.Take(&cartChat).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StrmAuthChg->Take(&cartChat)", err)
		return false, bcnmafiacommon.E001203012, bcnmafiacommon.E001203012Msg
	}

	// 스트리밍을 사용하지 않는 채팅방의 경우 종료
	if strings.Compare(cartChat.StrmYn, "N") == 0 {
		return false, bcnmafiacommon.E001203008, bcnmafiacommon.E001203008Msg
	}

	rClient := utility.RedisInit()
	defer rClient.Close()
	// 채팅방 진행 회원이 채팅방에 접속 중인지 확인
	if exist, err := rClient.HExists(bcnmafiacart.PrefixChatMmbList+pRequest.CartNo+pRequest.CartChatRoomNo, pMmbInfo.MmbNo); !exist || err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StrmAuthChg->HExists", err, pMmbInfo.MmbNo)
		return false, bcnmafiacommon.E001203018, bcnmafiacommon.E001203018Msg
	}

	// 권한 변경 대상 회원이 채팅방에 접속 중인지 확인
	if exist, err := rClient.HExists(bcnmafiacart.PrefixChatMmbList+pRequest.CartNo+pRequest.CartChatRoomNo, chgMmbInfo.MmbNo); !exist || err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StrmAuthChg->HExists", err, chgMmbInfo.MmbNo)
		return false, bcnmafiacommon.E001203018, bcnmafiacommon.E001203018Msg
	}

	dbCartChat = db.Select("cc.cart_chat_room_reg_id")
	dbCartChat = dbCartChat.Table("cart_chat cc")
	dbCartChat = dbCartChat.Where("cc.cart_chat_room_no = ? AND cc.cart_chat_room_st_cd = ? AND ccu.mmb_reg_id = ?", pRequest.CartChatRoomNo, bcnmafiacart.CartChatUsing, chgMmbInfo.MmbRegId)
	dbCartChat = dbCartChat.Joins("JOIN cart_chat_usr ccu ON ccu.cart_chat_room_reg_id = cc.cart_chat_room_reg_id")
	if err := dbCartChat.Take(&cartChatRoomRegId).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StrmAuthChg->Take(&cartChatRoomRegId)", err)
		return false, bcnmafiacommon.E001203009, bcnmafiacommon.E001203009Msg
	}

	if pRequest.StrmAuthYn == "N" {
		if err := stagePtcnAuthWthd(cartChat, pRequest.ChgMmbNo); err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StrmAuthChg->stagePtcnAuthWthd", err)
			return false, bcnmafiacommon.E001203009, bcnmafiacommon.E001203009Msg
		}

	} else if pRequest.StrmAuthYn == "Y" {
		if err := stagePtcnAuthGrn(cartChat, pRequest.ChgMmbNo); err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StrmAuthChg->stagePtcnAuthGrn", err)
			return false, bcnmafiacommon.E001203009, bcnmafiacommon.E001203009Msg
		}
	}

	chatMsg := bmlmafiacart.ChatMsg{
		Command:     "s",
		MsgType:     bcnmafiacart.MsgDvStrmAuthChg,
		RecvMmbNo:   chgMmbInfo.MmbNo,
		RecvMmbNick: chgMmbInfo.Nick,
	}

	if err := kafkasdkservice.ProduceOnce(cartChat.CartChatRoomNo, chatMsg); err != nil {
		return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
	}

	return true, "", ""
}

// ChatUsrAuthChg
// @Summary : 채팅사용자권한변경
// @Description :
func ChatUsrAuthChg(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.ChatUsrAuthChgReq) (bool, string, string) {

	var (
		cartChat      dbmlmafiacart.CartChat
		redisCartChat bmlmafiacart.RedisCartChat
	)

	_, enc := getCartNEntryWithCheckMemberV110(db, &pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return false, enc.Code(), enc.Msg()
	}

	resultFlag, errCd, errMsg, chgMmbInfo := GetMmbInfo(db, "", pRequest.ChgMmbNo)
	if !resultFlag {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ChatUsrAuthChg->GetMmbInfo", errCd, errMsg)
		return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
	}

	_, enc = getCartNEntryWithCheckMemberV110(db, &chgMmbInfo, pRequest.CartNo)
	if enc != nil {
		return false, enc.Code(), enc.Msg()
	}

	dbCartChat := db.Table("cart_chat")
	dbCartChat = dbCartChat.Where("cart_chat_room_no = ? AND chat_room_prgr_mmb_reg_id = ? AND cart_chat_room_st_cd = ?", pRequest.CartChatRoomNo, pMmbInfo.MmbRegId, bcnmafiacart.CartChatUsing)
	if err := dbCartChat.Take(&cartChat).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ChatUsrAuthChg->Take(&cartChat)", err)
		return false, bcnmafiacommon.E001203012, bcnmafiacommon.E001203012Msg
	}

	rClient := utility.RedisInit()
	defer rClient.Close()

	// 요청 회원의 접속여부 확인
	if exist, err := rClient.HExists(bcnmafiacart.PrefixChatMmbList+pRequest.CartNo+pRequest.CartChatRoomNo, pMmbInfo.MmbNo); !exist || err != nil {
		return false, bcnmafiacommon.E001203018, bcnmafiacommon.E001203018Msg
	}

	// 변경 회원의 접속여부 확인
	if exist, err := rClient.HExists(bcnmafiacart.PrefixChatMmbList+pRequest.CartNo+pRequest.CartChatRoomNo, chgMmbInfo.MmbNo); !exist || err != nil {
		return false, bcnmafiacommon.E001203018, bcnmafiacommon.E001203018Msg
	}

	if err := rClient.GetKey(cartChat.CartChatRoomRcgnId, &redisCartChat); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ChatUsrAuthChg->GetKey", err)
		return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
	}

	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 대상 회원을 채팅방 진행자로 변경하는 경우
	if pRequest.ChatRoomUsrDvCd == bcnmafiacart.ChatUsrPrgr {
		if cartChat.StrmYn == "Y" && redisCartChat.StrmKyRcgnId != "" {
			ivsClient, err := awssdk.NewIvsClient()
			if err != nil {
				tx.Rollback()
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ChatUsrAuthChg->NewIvsClient", errors.Wrap(err, "채팅방 개설 실패->IVS 클라이언트 획득 실패"))
				return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
			}

			if err := ivsClient.DeleteStreamKey(redisCartChat.StrmKyRcgnId); err != nil {
				tx.Rollback()
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ChatUsrAuthChg->DeleteStreamKey", err)
				return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
			}

			if err := ivsClient.DeleteStage(redisCartChat.StageRcgnId); err != nil {
				tx.Rollback()
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ChatUsrAuthChg->DeleteStage", err)
				return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
			}

			ivsStageInfo, err := ivsClient.CreateStage(bcnmafiacart.PrefixIvsStage + cartChat.CartChatRoomNo)
			if err != nil {
				tx.Rollback()
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomOpen -> CreateStage", err)
				return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
			}

			strmKy, err := ivsClient.CreateStreamKey(redisCartChat.ChnlRcgnId)
			if err != nil {
				tx.Rollback()
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ChatUsrAuthChg->CreateStreamKey", err)
				return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
			}

			redisCartChat.StagePtcnList = map[string]string{pRequest.ChgMmbNo: ""}
			redisCartChat.StrmKy = strmKy.Value
			redisCartChat.StrmKyRcgnId = strmKy.StreamKeyArn
			redisCartChat.StageRcgnId = ivsStageInfo.StageArn
		}

		srvrTime, _ := utility.GetSrvrTime(db)

		if err := tx.Model(&cartChat).UpdateColumns(map[string]interface{}{
			"chat_room_prgr_mmb_reg_id": chgMmbInfo.MmbRegId,
			"moddt":                     sql.NullTime{Time: srvrTime, Valid: true},
			"modifr":                    sql.NullString{String: chgMmbInfo.MmbRegId, Valid: true},
		}).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ChatUsrAuthChg->UpdateColumns", err)
			return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
		}

		if err := changeChatUsrDvCd(tx, cartChat.CartChatRoomRegId, pMmbInfo.MmbRegId, bcnmafiacart.ChatUsrGen); err != nil {
			tx.Rollback()
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ChatUsrAuthChg->changeChatUsrDvCd", "pMmbInfo.MmbRegId: ", err)
			return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
		}

		chatMsg := bmlmafiacart.ChatMsg{
			Command:     "s",
			MsgType:     bcnmafiacart.MsgDvChatUsrAuthChg,
			RecvMmbNo:   pMmbInfo.MmbNo,
			RecvMmbNick: pMmbInfo.Nick,
		}

		if err := kafkasdkservice.ProduceOnce(cartChat.CartChatRoomNo, chatMsg); err != nil {
			tx.Rollback()
			return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
		}
	}
	if err := changeChatUsrDvCd(tx, cartChat.CartChatRoomRegId, chgMmbInfo.MmbRegId, pRequest.ChatRoomUsrDvCd); err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ChatUsrAuthChg->changeChatUsrDvCd", "chgMmbInfo.MmbRegId: ", err)
		return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
	}

	// 트랜잭션 COMMIT or 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ChatUsrAuthChg->Commit Error", txErr.Error())
		return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
	}
	if err := rClient.SetKey(cartChat.CartChatRoomRcgnId, &redisCartChat, 0); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ChatUsrAuthChg->SetKey Error", txErr.Error())
		return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
	}

	chatMsg := bmlmafiacart.ChatMsg{
		Command:     "s",
		MsgType:     bcnmafiacart.MsgDvChatUsrAuthChg,
		RecvMmbNo:   chgMmbInfo.MmbNo,
		RecvMmbNick: chgMmbInfo.Nick,
	}

	if err := kafkasdkservice.ProduceOnce(cartChat.CartChatRoomNo, chatMsg); err != nil {
		return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
	}

	return true, "", ""
}

// CartChatRoomIvtn
// @Summary : 카르텔채팅방초대
// @Description :
func CartChatRoomIvtn(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartChatRoomIvtnReq) (bool, string, string) {

	var cartChatRoomRegId string

	dbCartChat := db.Select("cc.cart_chat_room_reg_id")
	dbCartChat = dbCartChat.Table("cart_chat cc")
	dbCartChat = dbCartChat.Where("cc.cart_chat_room_no = ? AND cc.cart_chat_room_st_cd = ? AND ccu.mmb_reg_id = ?", pRequest.CartChatRoomNo, bcnmafiacart.CartChatUsing, pMmbInfo.MmbRegId)
	dbCartChat = dbCartChat.Joins("JOIN cart_chat_usr ccu ON ccu.cart_chat_room_reg_id = cc.cart_chat_room_reg_id")
	if err := dbCartChat.Take(&cartChatRoomRegId).Error; err != nil {
		return false, bcnmafiacommon.E001203013, bcnmafiacommon.E001203013Msg
	}

	var cartChatUsrList []dbmlmafiacart.CartChatUsr

	// DB 채팅 사용자 정보 목록 추가 (초대 회원)
	for _, ivtnMmb := range pRequest.IvtnMmbList {

		resultFlag, errCd, errMsg, ivtnMmbInfo := GetMmbInfo(db, "", ivtnMmb.IvtnMmbNo)
		if !resultFlag {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomIvtn->GetMmbInfo", errCd, errMsg)
			return false, bcnmafiacommon.E001203016, bcnmafiacommon.E001203016Msg
		}

		_, enc := getCartNEntryWithCheckMemberV110(db, &ivtnMmbInfo, pRequest.CartNo)
		if enc != nil {
			return false, bcnmafiacommon.E001203016, bcnmafiacommon.E001203016Msg
		}

		srvrTime, _ := utility.GetSrvrTime(db)

		cartChatUsrList = append(cartChatUsrList, dbmlmafiacart.CartChatUsr{
			CartChatRoomRegId: cartChatRoomRegId,
			MmbRegId:          ivtnMmbInfo.MmbRegId,
			ChatRoomUsrDvCd:   bcnmafiacart.ChatUsrGen,
			PtcnReqDtm:        sql.NullTime{Time: srvrTime, Valid: true},
		})
	}

	if len(cartChatUsrList) > 0 {
		if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&cartChatUsrList).Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomIvtn->Create(&cartChatUsrList)", err)
			return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
		}
	}

	return true, "", ""
}

// CartChatRoomEnd
// @Summary : 카르텔채팅방종료
// @Description : 모든 채팅방 회원 접속 종료
func CartChatRoomEnd(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartChatRoomEndReq) (bool, string, string) {

	var (
		cartChat      dbmlmafiacart.CartChat
		redisCartChat bmlmafiacart.RedisCartChat
	)

	_, enc := getCartNEntryWithCheckMemberV110(db, &pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return false, enc.Code(), enc.Msg()
	}

	dbCartChat := db.Table("cart_chat")
	dbCartChat = dbCartChat.Where("cart_chat_room_no = ? AND chat_room_prgr_mmb_reg_id = ? AND cart_chat_room_st_cd = ?", pRequest.CartChatRoomNo, pMmbInfo.MmbRegId, bcnmafiacart.CartChatUsing)
	if err := dbCartChat.Take(&cartChat).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomEnd->Take(&cartChat)", err)
		return false, bcnmafiacommon.E001203014, bcnmafiacommon.E001203014Msg
	}

	rClient := utility.RedisInit()
	defer rClient.Close()
	if err := rClient.GetKey(cartChat.CartChatRoomRcgnId, &redisCartChat); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomEnd->Take(&cartChat)", err)

		return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
	}

	if cartChat.StrmYn == "Y" && redisCartChat.StrmKyRcgnId != "" && redisCartChat.StageRcgnId != "" {
		ivsClient, err := awssdk.NewIvsClient()
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomEnd->NewIvsClient", err.Error())
			return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
		}
		if err := ivsClient.DeleteStreamKey(redisCartChat.StrmKyRcgnId); err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomEnd->DeleteStreamKey", err, "redisCartChat.StrmKyRcgnId=", redisCartChat.StrmKyRcgnId)
			return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg

		}
		if err := ivsClient.DeleteStage(redisCartChat.StageRcgnId); err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomEnd->DeleteStage", err, "redisCartChat.StageRcgnId=", redisCartChat.StageRcgnId)
			return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
		}
	}

	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	srvrTime, _ := utility.GetSrvrTime(db)

	if err := tx.Table("cart_chat").Where("cart_chat_room_no = ?", cartChat.CartChatRoomNo).UpdateColumns(map[string]interface{}{
		"cart_chat_room_st_cd": bcnmafiacart.CartChatDeleted,
		"moddt":                sql.NullTime{Time: srvrTime, Valid: true},
		"modifr":               sql.NullString{String: pMmbInfo.MmbRegId, Valid: true},
	}).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomEnd->UpdateColumns", err)
		return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
	}

	if err := tx.Where("cart_chat_room_reg_id = ?", cartChat.CartChatRoomRegId).Delete(&dbmlmafiacart.CartChatUsr{}).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomEnd->Delete", err)
		return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
	}

	// 트랜잭션 COMMIT or 오류시 Rollback
	if txErr := tx.Commit().Error; txErr != nil {
		tx.Rollback()
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomEnd->Commit Error", txErr.Error())
		return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
	}

	// 레디스 채팅방 정보, 모든 레디스 참여 토큰 삭제
	redisChatTkns, err := rClient.Keys("CCR*" + pRequest.CartChatRoomNo + "*")
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomEnd->Keys", err)
		return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
	}

	if err := rClient.DelKeys(redisChatTkns); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomEnd->DelKeys", err)
		return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
	}

	// 카프카 메시지 발행
	msg := bmlmafiacart.ChatMsg{
		Command: "s",
		MsgType: bcnmafiacart.MsgDvRoomEnd,
		Ctt:     "채팅방이 종료되었습니다.",
	}

	if err := kafkasdkservice.ProduceOnce(cartChat.CartChatRoomNo, msg); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomEnd->ProduceOnce", err, "topic=", cartChat.CartChatRoomNo)
		return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
	}

	return true, "", ""
}

// CartChatRoomExit
// @Summary : 카르텔채팅방퇴장
// @Description : API를 통한 퇴장 시 DB 작업 수행
func CartChatRoomExit(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.CartChatRoomExitReq) (bool, string, string) {

	var (
		cartChat dbmlmafiacart.CartChat
	)

	_, enc := getCartNEntryWithCheckMemberV110(db, &pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return false, enc.Code(), enc.Msg()
	}

	dbCartChat := db.Table("cart_chat cc")
	dbCartChat = dbCartChat.Joins("JOIN cart_chat_usr ccu ON ccu.cart_chat_room_reg_id = cc.cart_chat_room_reg_id")
	dbCartChat = dbCartChat.Where("cc.cart_chat_room_no = ? AND cc.cart_chat_room_st_cd = ? AND ccu.mmb_reg_id = ?", pRequest.CartChatRoomNo, bcnmafiacart.CartChatUsing, pMmbInfo.MmbRegId)
	if err := dbCartChat.Scan(&cartChat).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomExit->Scan(&cartChat)", err)
		return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
	}

	if dbCartChat.RowsAffected != 1 {
		return false, bcnmafiacommon.E001203015, bcnmafiacommon.E001203015Msg
	}

	rClient := utility.RedisInit()
	defer rClient.Close()

	var redisCartChat bmlmafiacart.RedisCartChat
	if err := rClient.GetKey(cartChat.CartChatRoomRcgnId, &redisCartChat); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ChatUsrAuthChg->GetKey", err)
		return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
	}

	var cartChatUsr dbmlmafiacart.CartChatUsr
	dbCartChatUsr := db.Table("cart_chat_usr").Where("mmb_reg_id = ? AND cart_chat_room_reg_id = ?", pMmbInfo.MmbRegId, cartChat.CartChatRoomRegId)
	if err := dbCartChatUsr.Find(&cartChatUsr).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomExit->Find(&cartChatUsr)", err)
		return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
	}

	if dbCartChatUsr.RowsAffected != 1 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomExit", bcnmafiacommon.E001203018, bcnmafiacommon.E001203018Msg)
		return false, bcnmafiacommon.E001203018, bcnmafiacommon.E001203018Msg
	}

	if err := rClient.DelKey(cartChatUsr.ChatPtcnTkn); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomExit->DelKey", err)
		return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
	}

	// dbCartChatExit := db.Where("cart_chat_room_reg_id = ? AND mmb_reg_id = ?", cartChat.CartChatRoomRegId, pMmbInfo.MmbRegId).Delete(&dbmlmafiacart.CartChatUsr{})
	// if err := dbCartChatExit.Error; err != nil {
	// 	utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "CartChatRoomExit->Delete", err)
	// 	return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
	// }

	return true, "", ""
}

// StrmStr
// @Summary : 스트리밍시작
// @Description :
func StrmStr(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.StrmStrReq) (bool, string, string) {

	var cartChat dbmlmafiacart.CartChat

	_, enc := getCartNEntryWithCheckMemberV110(db, &pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return false, enc.Code(), enc.Msg()
	}

	dbCartChat := db.Table("cart_chat cc")
	dbCartChat = dbCartChat.Joins("JOIN cart_chat_usr ccu ON ccu.cart_chat_room_reg_id = cc.cart_chat_room_reg_id")
	dbCartChat = dbCartChat.Where("cc.cart_chat_room_no = ? AND cc.cart_chat_room_st_cd = ? AND ccu.mmb_reg_id = ?", pRequest.CartChatRoomNo, bcnmafiacart.CartChatUsing, pMmbInfo.MmbRegId)
	if err := dbCartChat.Scan(&cartChat).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StrmStr->Scan(&cartChat)", err)
		return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
	}

	if dbCartChat.RowsAffected != 1 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StrmStr", "dbCartChat.RowsAffected != 1")
		return false, bcnmafiacommon.E001203015, bcnmafiacommon.E001203015Msg
	}

	// 채팅 진행자가 아닌 경우 오류 반환
	if strings.Compare(cartChat.ChatRoomPrgrMmbRegId, pMmbInfo.MmbRegId) != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StrmStr", "cartChat.ChatRoomPrgrMmbRegId: ", cartChat.ChatRoomPrgrMmbRegId, ", pMmbInfo.MmbRegId: ", pMmbInfo.MmbRegId)
		return false, bcnmafiacommon.E001203019, bcnmafiacommon.E001203019Msg
	}

	// 스트리밍 기능을 사용하지 않는 채팅방인 경우 오류 반환
	if strings.Compare(cartChat.StrmYn, "Y") != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StrmStr", "CartChatNo: ", cartChat.CartChatRoomNo, ", StrmYn: ", cartChat.StrmYn)
		return false, bcnmafiacommon.E001203008, bcnmafiacommon.E001203008Msg
	}

	rClient := utility.RedisInit()
	defer rClient.Close()

	redisChatMmbListKey := bcnmafiacart.PrefixChatMmbList + pRequest.CartNo + pRequest.CartChatRoomNo
	ok, err := rClient.HExists(redisChatMmbListKey, pMmbInfo.MmbNo)
	if !ok {
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StrmStr->HExists", err)
			return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
		}
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StrmStr->HExists", "key: ", redisChatMmbListKey, ", field: ", pMmbInfo.MmbNo)
		return false, bcnmafiacommon.E001203018, bcnmafiacommon.E001203018Msg
	}

	// 스트리밍 시작 메시지 발행
	strmStrMsg := bmlmafiacart.ChatMsg{
		Command: "s",
		MsgType: bcnmafiacart.MsgDvStrmStr,
	}

	if err := kafkasdkservice.ProduceOnce(cartChat.CartChatRoomNo, strmStrMsg); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StrmStr->ProduceOnce", err)
		return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
	}

	return true, "", ""
}

// StrmEnd
// @Summary : 스트리밍종료
// @Description :
func StrmEnd(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.StrmEndReq) (bool, string, string) {
	var cartChat dbmlmafiacart.CartChat

	_, enc := getCartNEntryWithCheckMemberV110(db, &pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return false, enc.Code(), enc.Msg()
	}

	dbCartChat := db.Table("cart_chat cc")
	dbCartChat = dbCartChat.Joins("JOIN cart_chat_usr ccu ON ccu.cart_chat_room_reg_id = cc.cart_chat_room_reg_id")
	dbCartChat = dbCartChat.Where("cc.cart_chat_room_no = ? AND cc.cart_chat_room_st_cd = ? AND ccu.mmb_reg_id = ?", pRequest.CartChatRoomNo, bcnmafiacart.CartChatUsing, pMmbInfo.MmbRegId)
	if err := dbCartChat.Scan(&cartChat).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StrmEnd->Scan(&cartChat)", err)
		return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
	}

	if dbCartChat.RowsAffected != 1 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StrmEnd", "dbCartChat.RowsAffected != 1")
		return false, bcnmafiacommon.E001203015, bcnmafiacommon.E001203015Msg
	}

	// 채팅 진행자가 아닌 경우 오류 반환
	if strings.Compare(cartChat.ChatRoomPrgrMmbRegId, pMmbInfo.MmbRegId) != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StrmEnd", "cartChat.ChatRoomPrgrMmbRegId: ", cartChat.ChatRoomPrgrMmbRegId, ", pMmbInfo.MmbRegId: ", pMmbInfo.MmbRegId)
		return false, bcnmafiacommon.E001203019, bcnmafiacommon.E001203019Msg
	}

	// 스트리밍 기능을 사용하지 않는 채팅방인 경우 오류 반환
	if strings.Compare(cartChat.StrmYn, "Y") != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StrmEnd", "CartChatNo: ", cartChat.CartChatRoomNo, ", StrmYn: ", cartChat.StrmYn)
		return false, bcnmafiacommon.E001203008, bcnmafiacommon.E001203008Msg
	}

	rClient := utility.RedisInit()
	defer rClient.Close()

	// 채팅방 입장여부 확인
	redisChatMmbListKey := bcnmafiacart.PrefixChatMmbList + pRequest.CartNo + pRequest.CartChatRoomNo
	ok, err := rClient.HExists(redisChatMmbListKey, pMmbInfo.MmbNo)
	if !ok {
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StrmEnd->HExists", err)
			return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
		}
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StrmEnd->HExists", "key: ", redisChatMmbListKey, ", field: ", pMmbInfo.MmbNo)
		return false, bcnmafiacommon.E001203018, bcnmafiacommon.E001203018Msg
	}

	var redisCartChat bmlmafiacart.RedisCartChat
	if err := rClient.GetKey(cartChat.CartChatRoomRcgnId, &redisCartChat); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StrmEnd->GetKey", err)
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StrmEnd->GetKey", "key: ", cartChat.CartChatRoomRcgnId)
		return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
	}

	isOnAir, err := IsOnAirStream(redisCartChat.ChnlRcgnId)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StrmEnd->IsOnAirStream", err)
		return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
	}

	if isOnAir {
		strmKyArn, err := GetStreamKeyArn(redisCartChat.ChnlRcgnId)
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StrmEnd->GetStreamKeyArn", err)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StrmEnd->GetStreamKeyArn", "redisCartChat.ChnlRcgnId: ", redisCartChat.ChnlRcgnId)
		}

		newStrmKy, newStrmKyArn, err := DeleteAndCreateStreamKey(redisCartChat.ChnlRcgnId, strmKyArn)
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StrmEnd->DeleteAndCreateStreamKey", err)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StrmEnd->DeleteAndCreateStreamKey", "redisCartChat.ChnlRcgnId", redisCartChat.ChnlRcgnId, " strmKyArn: ", strmKyArn)
		}

		redisCartChat.StrmSt = "N"
		redisCartChat.StrmKy = newStrmKy
		redisCartChat.StrmKyRcgnId = newStrmKyArn

		if err := rClient.SetKey(cartChat.CartChatRoomRcgnId, &redisCartChat, 0); err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StrmEnd->SetKey", err)
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StrmEnd->SetKey", "key: ", cartChat.CartChatRoomRcgnId)
		}

		ivsClient, err := awssdk.NewIvsClient()
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StrmEnd->NewIvsClient", err.Error())
			return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
		} else {
			if err := ivsClient.StopStream(redisCartChat.ChnlRcgnId); err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StrmEnd->StopStream", err)
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StrmEnd->StopStream", "redisCartChat.ChnlRcgnId: ", redisCartChat.ChnlRcgnId)
			}
		}

		// 스트리밍 종료 메시지 발행
		strmEndMsg := bmlmafiacart.ChatMsg{
			Command: "s",
			MsgType: bcnmafiacart.MsgDvStrmEnd,
		}

		if err := kafkasdkservice.ProduceOnce(cartChat.CartChatRoomNo, strmEndMsg); err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "StrmEnd->ProduceOnce", err)
		}

	} else if !isOnAir {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "StrmEnd->IsOnAirStream", redisCartChat.ChnlRcgnId, "'s stream is OFF")
		return true, "", ""
	}

	return true, "", ""
}

// strmEnvrCre
// @Summary : 스트리밍환경생성
// @Description : 스트리밍을 지원하는 채팅방으로 변경
func strmEnvrCre(db *gorm.DB, cartChat dbmlmafiacart.CartChat) error {

	var (
		redisCartChat  bmlmafiacart.RedisCartChat
		ivsChannelInfo awssdk.IvsChannelInfo
		ivsStageInfo   awssdk.IvsStageInfo
		err            error
	)

	rClient := utility.RedisInit()
	defer rClient.Close()

	if err := rClient.GetKey(cartChat.CartChatRoomRcgnId, &redisCartChat); err != nil {
		return errors.Wrap(err, "strmEnvrCre->GetKey")
	}

	ivsClient, err := awssdk.NewIvsClient()
	if err != nil {
		return errors.Wrap(err, "strmEnvrCre->NewIvsClient")
	}

	if redisCartChat.ChnlRcgnId == "" { // 스트리밍 최초 사용 -> 신규 IVS 채널
		ivsChannelInfo, err = ivsClient.CreateChannel(bcnmafiacart.PrefixIvsChannel + cartChat.CartChatRoomNo)
		if err != nil {
			return errors.Wrap(err, "strmEnvrCre->CreateChannel")
		}

	} else if redisCartChat.ChnlRcgnId != "" { // 스트리밍 재사용 -> 기존 IVS 채널
		ivsChannelInfo, err = ivsClient.GetChannel(redisCartChat.ChnlRcgnId)
		if err != nil {
			return errors.Wrap(err, "strmEnvrCre->GetChannel")
		}

		streamKey, err := ivsClient.CreateStreamKey(redisCartChat.ChnlRcgnId)
		if err != nil {
			return errors.Wrap(err, "strmEnvrCre->CreateStreamKey")
		}

		ivsChannelInfo.StreamKey = streamKey.Value
		ivsChannelInfo.StreamKeyArn = streamKey.StreamKeyArn
	}

	// IVS Stage 생성
	ivsStageInfo, err = ivsClient.CreateStage(bcnmafiacart.PrefixIvsStage + cartChat.CartChatRoomNo)
	if err != nil {
		return errors.Wrap(err, "strmEnvrCre->CreateStage")
	}

	var mmbNo string
	if err := db.Select("mmb_no").Table("mmb_info").Where("mmb_reg_id = ?", cartChat.ChatRoomPrgrMmbRegId).Take(&mmbNo).Error; err != nil {
		return errors.Wrap(err, "strmEnvrCre->Take(&mmbNo)")
	}

	redisCartChat.StrmYn = "Y"                                 // 스트리밍 사용
	redisCartChat.StrmKy = ivsChannelInfo.StreamKey            // 스트리밍 송출 Key
	redisCartChat.StrmKyRcgnId = ivsChannelInfo.StreamKeyArn   // 스트리밍 송출 Key ARN
	redisCartChat.StrmUrl = ivsChannelInfo.IngestEndpoint      // 스트리밍 송출 URL
	redisCartChat.StrmRecvUrl = ivsChannelInfo.PlaybackUrl     // 스트리밍 수신 URL
	redisCartChat.ChnlRcgnId = ivsChannelInfo.ChannelArn       // IVS 채널 ARN
	redisCartChat.StageRcgnId = ivsStageInfo.StageArn          // IVS 스테이지 ARN
	redisCartChat.StagePtcnList = map[string]string{mmbNo: ""} // mmbNo가 스테이지 참여 권한이 있음을 의미

	if err := rClient.SetKey(cartChat.CartChatRoomRcgnId, redisCartChat, 0); err != nil {
		return err
	}

	srvrTime, _ := utility.GetSrvrTime(db)

	dbCartChat := db.Model(&cartChat).UpdateColumns(map[string]interface{}{
		"strm_yn": "Y",
		"moddt":   sql.NullTime{Time: srvrTime, Valid: true},
		"modifr":  sql.NullString{String: cartChat.ChatRoomPrgrMmbRegId, Valid: true},
	})
	if err := dbCartChat.Error; err != nil {
		return err
	}
	return nil
}

// strmEnvrDel
// @Summary : 스트리밍환경삭제
// @Description : 스트리밍을 지원하지 않는 채팅방으로 변경
func strmEnvrDel(db *gorm.DB, cartChat dbmlmafiacart.CartChat) error {

	var redisCartChat bmlmafiacart.RedisCartChat

	rClient := utility.RedisInit()
	defer rClient.Close()

	if err := rClient.GetKey(cartChat.CartChatRoomRcgnId, &redisCartChat); err != nil {
		return errors.Wrap(err, "strmEnvrDel->GetKey")
	}

	ivsClient, err := awssdk.NewIvsClient()
	if err != nil {
		return errors.Wrap(err, "strmEnvrDel->NewIvsClient")
	}

	if err := ivsClient.DeleteStage(redisCartChat.StageRcgnId); err != nil {
		return errors.Wrap(err, "strmEnvrDel->DeleteStage")
	}

	if err := ivsClient.DeleteStreamKey(redisCartChat.StrmKyRcgnId); err != nil {
		return errors.Wrap(err, "strmEnvrDel->DeleteStreamKey")
	}

	redisCartChat.StrmYn = "N"                        // 스트리밍 미사용
	redisCartChat.StrmKy = ""                         // 스트리밍 송출 Key
	redisCartChat.StrmKyRcgnId = ""                   // 스트리밍 송출 Key ARN
	redisCartChat.StrmUrl = ""                        // 스트리밍 송출 URL
	redisCartChat.StrmRecvUrl = ""                    // 스트리밍 수신 URL
	redisCartChat.StageRcgnId = ""                    // IVS 스테이지 ARN
	redisCartChat.StagePtcnList = map[string]string{} // 스테이지 참여 목록 초기화

	if err := rClient.SetKey(cartChat.CartChatRoomRcgnId, redisCartChat, 0); err != nil {
		return errors.Wrap(err, "strmEnvrDel->SetKey")
	}

	srvrTime, _ := utility.GetSrvrTime(db)

	dbCartChat := db.Model(&cartChat).UpdateColumns(map[string]interface{}{
		"strm_yn": "N",
		"moddt":   sql.NullTime{Time: srvrTime, Valid: true},
		"modifr":  sql.NullString{String: cartChat.ChatRoomPrgrMmbRegId, Valid: true},
	})
	if err := dbCartChat.Error; err != nil {
		return errors.Wrap(err, "strmEnvrDel->UpdateColumns")
	}

	return nil
}

// stagePtcnAuthGrn
// @Summary : 스테이지 참여 권한 부여
// @Description : 특정 회원을 스트리밍 가능하게 변경
func stagePtcnAuthGrn(cartChat dbmlmafiacart.CartChat, mmbNo string) error {

	var redisCartChat bmlmafiacart.RedisCartChat

	rClient := utility.RedisInit()
	defer rClient.Close()

	if err := rClient.GetKey(cartChat.CartChatRoomRcgnId, &redisCartChat); err != nil {
		return err
	}

	_, strmAuthYn := redisCartChat.StagePtcnList[mmbNo]
	if !strmAuthYn {
		redisCartChat.StagePtcnList[mmbNo] = ""

		if err := rClient.SetKey(cartChat.CartChatRoomRcgnId, redisCartChat, 0); err != nil {
			return err
		}
	} else {
		return errors.New("이미 스트리밍에 참여 중인 회원입니다.")
	}

	return nil
}

// stagePtcnAuthWthd
// @Summary : 스테이지 참여 권한 회수
// @Description : 특정 회원을 스트리밍 불가능하게 변경
func stagePtcnAuthWthd(cartChat dbmlmafiacart.CartChat, mmbNo string) error {

	var redisCartChat bmlmafiacart.RedisCartChat

	rClient := utility.RedisInit()
	defer rClient.Close()

	if err := rClient.GetKey(cartChat.CartChatRoomRcgnId, &redisCartChat); err != nil {
		return err
	}

	participantId, strmAuthYn := redisCartChat.StagePtcnList[mmbNo]

	if strmAuthYn {
		delete(redisCartChat.StagePtcnList, mmbNo)

		if len(participantId) != 0 {
			ivsClient, err := awssdk.NewIvsClient()
			if err != nil {
				return errors.Wrap(err, "stagePtcnAuthWthd->NewIvsClient")
			}
			if err := ivsClient.DisconnectParticipant(redisCartChat.StageRcgnId, participantId, ""); err != nil {
				return err
			}
		}

		if err := rClient.SetKey(cartChat.CartChatRoomRcgnId, redisCartChat, 0); err != nil {
			return err
		}
	} else {
		return errors.New("스트리밍 참여 권한이 없는 회원입니다.")
	}
	return nil
}

// checkValidOpen
// @Summary : 채팅방 개설 전 검증
// @Description :
func checkValidOpen(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pCartRegId string, pCartMmbDvCd string, pRequest bmlmafiacart.CartChatRoomOpenReq) (bool, error) {

	switch pRequest.CartChatRoomDvCd {
	case bcnmafiacart.CartChatDvCdOpen:

		// 1. 카르텔 개설자 또는 카르텔 운영자만 개설 가능
		if !(pCartMmbDvCd == bcnmafiacart.CartMmbDvMaster || pCartMmbDvCd == bcnmafiacart.CartMmbDvAdmin) {
			return false, errors.Errorf("채팅방 개설 권한 없음, MmbRegId=%s, CartRegId=%s, CartMmbDvCd=%s", pMmbInfo.MmbRegId, pCartRegId, pCartMmbDvCd)
		}

		// 2. 이미 개설된 채팅방이 존재하는 경우 개설 불가
		var openedCartChatList []string
		dbCartChatRegIds := db.Select("cart_chat_room_reg_id")
		dbCartChatRegIds = dbCartChatRegIds.Table("cart_chat")
		dbCartChatRegIds = dbCartChatRegIds.Where("cart_reg_id = ? AND cart_chat_room_st_cd = ? AND cart_chat_room_dv_cd = ?", pCartRegId, bcnmafiacart.CartChatUsing, bcnmafiacart.CartChatDvCdOpen)
		if err := dbCartChatRegIds.Scan(&openedCartChatList).Error; err != nil {
			return false, errors.Wrap(err, "dbCartChatRegIds.Scan error")
		}

		if dbCartChatRegIds.RowsAffected != 0 {
			return false, errors.Errorf("이미 개설된 채팅방 존재, CartRegId=%s, CartChatList=%v", pCartRegId, openedCartChatList)
		}

		return true, nil

	case bcnmafiacart.CartChatDvCdPsnl:
		return false, errors.Errorf("unsupported CartChatDvCd: %s", pRequest.CartChatRoomDvCd)

	case bcnmafiacart.CartChatDvCdGrp:
		return false, errors.Errorf("unsupported CartChatDvCd: %s", pRequest.CartChatRoomDvCd)

	default:
		return false, errors.Errorf("invalid CartChatDvCd: %s", pRequest.CartChatRoomDvCd)
	}
}

// checkValidPtcn
// @Summary : 채팅방 입장 전 검증
// @Description :
func checkValidPtcn(db *gorm.DB, cartChat dbmlmafiacart.CartChat, pMmbInfo bmlmafiamem.MmbInfo, cartNo string) (bool, dbmlmafiacart.CartChatUsr) {

	var cartChatUsr dbmlmafiacart.CartChatUsr

	// 채팅방 참여 조건
	switch cartChat.CartChatRoomDvCd {
	case bcnmafiacart.CartChatDvCdOpen:
		dbCartChatUsr := db.Table("cart_chat_usr").Where("cart_chat_room_reg_id = ? AND mmb_reg_id = ?", cartChat.CartChatRoomRegId, pMmbInfo.MmbRegId).Find(&cartChatUsr)
		if err := dbCartChatUsr.Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "checkValidPtcn->Find(&cartChatUsr)", err)
			return false, dbmlmafiacart.CartChatUsr{}
		}

		if dbCartChatUsr.RowsAffected == 0 {
			cartChatUsr = dbmlmafiacart.CartChatUsr{
				CartChatRoomRegId: cartChat.CartChatRoomRegId,
				MmbRegId:          pMmbInfo.MmbRegId,
				ChatRoomUsrDvCd:   bcnmafiacart.ChatUsrGen,
			}

			if err := db.Model(&dbmlmafiacart.CartChatUsr{}).Create(&cartChatUsr).Error; err != nil {
				utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "checkValidPtcn->Create(&cartChatUsr)", err)
				return false, dbmlmafiacart.CartChatUsr{}
			}
		}

		return true, cartChatUsr

	case bcnmafiacart.CartChatDvCdPsnl:
		dbCartChatUsr := db.Table("cart_chat_usr").Where("cart_chat_room_reg_id = ? AND mmb_reg_id = ?", cartChat.CartChatRoomRegId, pMmbInfo.MmbRegId).Find(&cartChatUsr)
		if err := dbCartChatUsr.Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "checkValidPtcn->Find(&cartChatUsr)", err)
			return false, dbmlmafiacart.CartChatUsr{}
		}

		if dbCartChatUsr.RowsAffected == 0 {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "checkValidPtcn->dbCartChatUsr.RowsAffected == 0")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "checkValidPtcn", bcnmafiacommon.E001203007, bcnmafiacommon.E001203007Msg)
			return false, dbmlmafiacart.CartChatUsr{}
		}

		return true, cartChatUsr

	case bcnmafiacart.CartChatDvCdGrp:
		dbCartChatUsr := db.Table("cart_chat_usr").Where("cart_chat_room_reg_id = ? AND mmb_reg_id = ?", cartChat.CartChatRoomRegId, pMmbInfo.MmbRegId).Find(&cartChatUsr)
		if err := dbCartChatUsr.Error; err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "checkValidPtcn->Find(&cartChatUsr)", err)
			return false, dbmlmafiacart.CartChatUsr{}
		}

		if dbCartChatUsr.RowsAffected == 0 {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "checkValidPtcn->dbCartChatUsr.RowsAffected == 0")
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "checkValidPtcn", bcnmafiacommon.E001203007, bcnmafiacommon.E001203007Msg)
			return false, dbmlmafiacart.CartChatUsr{}
		}
		return true, cartChatUsr

	default:
		return false, dbmlmafiacart.CartChatUsr{}
	}
}

// changeChatUsrDvCd
// @Summary : 채팅 사용자 구분코드 변경
// @Description :
func changeChatUsrDvCd(db *gorm.DB, cartChatRoomRegId string, mmbRegId string, chatRoomUsrDvCd string) error {

	var cartChatUsr dbmlmafiacart.CartChatUsr
	dbCartChatUsr := db.Table("cart_chat_usr").Where("cart_chat_room_reg_id = ? AND mmb_reg_id =?", cartChatRoomRegId, mmbRegId)
	if err := dbCartChatUsr.Take(&cartChatUsr).Error; err != nil {
		return err
	}

	if err := db.Model(&cartChatUsr).Update("chat_room_usr_dv_cd", chatRoomUsrDvCd).Error; err != nil {
		return err
	}

	if cartChatUsr.PtcnDtm.Valid {

		rClient := utility.RedisInit()
		defer rClient.Close()
		var redisChatPtcnTkn bmlmafiacart.RedisChatPtcnTkn
		if err := rClient.GetKey(cartChatUsr.ChatPtcnTkn, &redisChatPtcnTkn); err != nil {
			return err
		}

		redisChatPtcnTkn.ChatRoomUsrDvCd = chatRoomUsrDvCd

		if err := rClient.SetKey(cartChatUsr.ChatPtcnTkn, &redisChatPtcnTkn, 0); err != nil {
			return err
		}
	}
	return nil
}

func IsOnAirStream(channelArn string) (bool, error) {
	ivsClient, err := awssdk.NewIvsClient()
	if err != nil {
		return false, errors.Wrap(err, "IsOnAirStream->NewIvsClient")
	}
	isOnAir, _, err := ivsClient.GetStream(channelArn)
	if !isOnAir {
		if err != nil {
			return false, err // IVS API Call error
		}
		return false, nil // stream off
	}
	return true, nil // stream on
}

func GetStreamKeyArn(channelArn string) (string, error) {
	ivsClient, err := awssdk.NewIvsClient()
	if err != nil {
		return "", errors.Wrap(err, "GetStreamKeyArn->NewIvsClient")
	}
	streamKeyList, err := ivsClient.ListStreamKeys(channelArn)
	if err != nil {
		return "", err
	}

	if len(streamKeyList) != 1 {
		return "", fmt.Errorf("channel[%s] StreamKey cnt: %d", channelArn, len(streamKeyList))
	}

	return streamKeyList[0].StreamKeyArn, nil

}

func DeleteAndCreateStreamKey(channelArn string, orgStreamKeyArn string) (string, string, error) {
	ivsClient, err := awssdk.NewIvsClient()
	if err != nil {
		return "", "", errors.Wrap(err, "IsOnAirStream->NewIvsClient")
	}
	if err := ivsClient.DeleteStreamKey(orgStreamKeyArn); err != nil {
		return "", "", err
	}

	strmKy, err := ivsClient.CreateStreamKey(channelArn)
	if err != nil {
		return "", "", err
	}
	return strmKy.Value, strmKy.StreamKeyArn, nil
}

// ChatPtcnMmbCmplsExt
// @Summary : 채팅참여회원강제퇴장
// @Description :
func ChatPtcnMmbCmplsExt(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.ChatPtcnMmbCmplsExtReq) (bool, string, string) {

	// 카르텔 가입 확인
	_, enc := getCartNEntryWithCheckMemberV110(db, &pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return false, enc.Code(), enc.Msg()
	}

	var cartChat dbmlmafiacart.CartChat
	dbCartChat := db.Table("cart_chat")
	dbCartChat = dbCartChat.Where("cart_chat_room_no = ? AND cart_chat_room_st_cd = ?", pRequest.CartChatRoomNo, bcnmafiacart.CartChatUsing)
	if err := dbCartChat.Take(&cartChat).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ChatPtcnMmbCmplsExt->Take(&cartChat)", err.Error())
		return false, bcnmafiacommon.E001203006, bcnmafiacommon.E001203006Msg
	}

	// 대상 회원정보 조회
	resultFlag, _, _, extMmbInfo := GetMmbInfo(db, "", pRequest.ExtMmbNo)
	if !resultFlag {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ChatPtcnMmbCmplsExt->GetMmbInfo", "mmbNo=", pRequest.ExtMmbNo)
		return false, bcnmafiacommon.E001203024, bcnmafiacommon.E001203024Msg
	}

	// 본인 강제 퇴장 불가
	if strings.Compare(pMmbInfo.MmbNo, extMmbInfo.MmbNo) == 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "ChatPtcnMmbCmplsExt", "you can't let yourself go")
		return false, bcnmafiacommon.E001203024, bcnmafiacommon.E001203024Msg
	}

	// 채팅방 진행자만 강제 퇴장 가능
	if strings.Compare(pMmbInfo.MmbRegId, cartChat.ChatRoomPrgrMmbRegId) != 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogInfo, "ChatPtcnMmbCmplsExt", fmt.Sprintf("mmb_reg_id: %s, chat_room_prgr_mmb_reg_id: %s", pMmbInfo.MmbRegId, cartChat.ChatRoomPrgrMmbRegId))
		return false, bcnmafiacommon.E001203024, bcnmafiacommon.E001203024Msg
	}

	dbCartChatUsrUpdate := db.Table("cart_chat_usr ccu")
	dbCartChatUsrUpdate = dbCartChatUsrUpdate.Where("ccu.cart_chat_room_reg_id = ? AND ccu.mmb_reg_id = ?", cartChat.CartChatRoomRegId, extMmbInfo.MmbRegId)
	if err := dbCartChatUsrUpdate.UpdateColumn("chat_room_ptcn_st_cd", bcnmafiacart.ChatRoomPtcnStCdCmplsExt).Error; err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ChatPtcnMmbCmplsExt->UpdateColumn", err.Error())
		return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
	}

	if dbCartChatUsrUpdate.RowsAffected == 0 {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ChatPtcnMmbCmplsExt->UpdateColumn")
		return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
	}

	rClient := utility.RedisInit()
	defer rClient.Close()

	var redisCartChat bmlmafiacart.RedisCartChat
	if err := rClient.GetKey(cartChat.CartChatRoomRcgnId, &redisCartChat); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ChatPtcnMmbCmplsExt->GetKey", err.Error(), cartChat.CartChatRoomRcgnId)
		return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
	}

	// 스트리밍 참여 중인 경우 권한 회수
	participantId, exist := redisCartChat.StagePtcnList[extMmbInfo.MmbNo]
	if exist {
		ivsClient, err := awssdk.NewIvsClient()
		if err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ChatPtcnMmbCmplsExt->NewIvsClient", err.Error())
			return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
		}
		if err := ivsClient.DisconnectParticipant(redisCartChat.StageRcgnId, participantId, "malicious user"); err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ChatPtcnMmbCmplsExt->DisconnectParticipant", err.Error())
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ChatPtcnMmbCmplsExt->DisconnectParticipant", fmt.Sprintf("ivs stage arn: %s, participantId: %s", redisCartChat.StageRcgnId, participantId))
		}
		delete(redisCartChat.StagePtcnList, extMmbInfo.MmbNo)
	}

	cmplsExtMsg := bmlmafiacart.ChatMsg{
		Command:     "s",
		MsgType:     bcnmafiacart.MsgDvCmplsExt,
		RecvMmbNo:   extMmbInfo.MmbNo,
		RecvMmbNick: extMmbInfo.Nick,
		// Ctt           :,
	}

	if err := kafkasdkservice.ProduceOnce(pRequest.CartChatRoomNo, cmplsExtMsg); err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ChatPtcnMmbCmplsExt->ProduceOnce", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "ChatPtcnMmbCmplsExt->ProduceOnce", fmt.Sprintf("failed to produce cmplsExtMsg, chat room: %s, target member: %s", pRequest.CartChatRoomNo, pRequest.ExtMmbNo))
		return false, bcnmafiacommon.E001203000, bcnmafiacommon.E001203000Msg
	}

	return true, "", ""
}

// ChatPtcnMmbListInq
// @Summary : 채팅참여회원목록조회
// @Description :
func ChatPtcnMmbListInq(db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.ChatPtcnMmbListInqReq) (bool, string, string, bmlmafiacart.ChatPtcnMmbListInqReply) {

	var reply bmlmafiacart.ChatPtcnMmbListInqReply

	// 카르텔 가입 확인
	_, enc := getCartNEntryWithCheckMemberV110(db, &pMmbInfo, pRequest.CartNo)
	if enc != nil {
		return false, enc.Code(), enc.Msg(), reply
	}

	rClient := utility.RedisInit()
	defer rClient.Close()

	chatMmbListRedisKey := bcnmafiacart.PrefixChatMmbList + pRequest.CartNo + pRequest.CartChatRoomNo
	strPtcnMmbList, err := rClient.HGetAll(chatMmbListRedisKey)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "checkValidPtcn->HGetAll", err.Error())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "checkValidPtcn->HGetAll", fmt.Sprintf("failed to get ptcn mmb list: CartChatRoomNo: %s", pRequest.CartChatRoomNo))
		return false, bcnmafiacommon.E001203023, bcnmafiacommon.E001203023Msg, reply
	}

	var ptcnMmbList = make([]bmlmafiacart.PtcnMmbInfo, 0)
	// 레디스에 저장된 참여회원목록을 응답에 추가
	for _, strPtcnMmbInfo := range strPtcnMmbList {

		var ptcnMmb bmlmafiacart.PtcnMmbInfo
		if err := json.Unmarshal([]byte(strPtcnMmbInfo), &ptcnMmb); err != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "checkValidPtcn->Unmarshal", err.Error())
			return false, bcnmafiacommon.E001203023, bcnmafiacommon.E001203023Msg, reply
		}

		if len(pRequest.Srchw) == 0 ||
			(len(pRequest.Srchw) != 0 && strings.Contains(ptcnMmb.Nick, pRequest.Srchw)) {
			ptcnMmbList = append(ptcnMmbList, ptcnMmb)
		}
	}

	// 카르텔회원구분코드 순 정렬 (개설자->운영자->멤버)
	sort.Slice(ptcnMmbList, func(i, j int) bool {
		return ptcnMmbList[i].CartMmbDvCd < ptcnMmbList[j].CartMmbDvCd
	})

	reply.PtcnMmbList = ptcnMmbList

	return true, "", "", reply
}

func UpldFileFromTmpUrl(pS3BucketName string, pS3SubDirPath string, pTmpImgUrl string) (bool, string, error) {
	var ret string

	_, fileName := path.Split(pTmpImgUrl)
	pTgtUrl := path.Join(pS3SubDirPath, fileName)
	ok, _, errMsg := utility.AwsS3CopyDeleteFile(pS3BucketName, pTmpImgUrl, pTgtUrl)
	if !ok {
		err := errors.Errorf("errMsg=%s, S3BucketName=%s, TempImgUrl=%s, TargetImgUrl=%s", errMsg, pS3BucketName, pTmpImgUrl, pTgtUrl)
		return false, "", errors.Wrap(err, "AwsS3CopyDeleteFile 실패")
	}

	u, err := url.Parse(pTmpImgUrl)
	if err != nil {
		return false, "", err
	}
	ret = strings.Replace(pTmpImgUrl, u.EscapedPath(), "/"+pTgtUrl, -1)

	return true, ret, nil
}

// getPresignedUrlForCartVideoUpld (미사용)
// @Summary : 카르텔 게시물 비디오 업로드 전용 Presigned Request 정보를 반환
// @Description :
func getPresignedUrlForCartVideoUpld(pCartNo string, pBrdNo string, pBltnNo string, pPostFileNo string, pFileNm string) (bmlmafiacart.PresignedRequestInfo, error) {
	var reply bmlmafiacart.PresignedRequestInfo

	base64FileNm := base64.URLEncoding.EncodeToString([]byte(filepath.Base(pFileNm))) + time.Now().Format("20060102150405") // 파일명 base64 인코딩+타임스탬프

	// 변환파일경로 = (스트리밍서비스도메인/카르텔번호/게시번호/동영상파일.m3u8)
	trnfFilePath := fmt.Sprintf("%s/%s/%s/%s.m3u8", app.GetConfig().ShtplPostStreamingSetting.StreamingDomainName, pCartNo, pBltnNo, base64FileNm)

	putObjectInput := &s3.PutObjectInput{
		// 원본 파일 경로 = (s3://mafiastream/카르텔번호/게시번호/동영상파일)
		Bucket:      aws.String(app.GetConfig().ShtplPostStreamingSetting.InputBucket),
		Key:         aws.String(path.Join(pCartNo, pBltnNo, base64FileNm)),
		ContentType: aws.String("video/*"),
		Tagging: aws.String(utility.StructToQueryParams(bmlmafiacart.StrmVideoObjectTag{
			CartNo:       pCartNo,
			BrdNo:        pBrdNo,
			BltnNo:       pBltnNo,
			PostFileNo:   pPostFileNo,
			TrnfFilePath: trnfFilePath,
		})),
	}

	putObjectOutput, err := utility.AwsS3PresignClient().PresignPutObject(context.TODO(), putObjectInput)
	if err != nil {
		return bmlmafiacart.PresignedRequestInfo{}, errors.Wrap(err, "S3 PresignedUrl 발급 오류")
	}

	// 사용하지 않는 Host 헤더 제거 후 응답
	putObjectOutput.SignedHeader.Del("Host")
	reply.UpldUrl = putObjectOutput.URL
	// TODO AWS SDK 버전변경시 헤더 정보 변경이 없는지 확인 필요.
	reply.Header = putObjectOutput.SignedHeader

	return reply, nil
}

// getPresignedUrlForCartVideoUpldV2
// @Summary : 게시판 유형 별 동영상 업로드를 위한 Presigned URL을 생성하여 응답함
// @Description :
func getPresignedUrlForCartVideoUpldV2(pBrdTypCd string, pFileNm string, strmVideoObjectTag bmlmafiacart.StrmVideoObjectTag) (bmlmafiacart.PresignedRequestInfo, error) {
	var (
		reply bmlmafiacart.PresignedRequestInfo

		trnfFilePath  string
		bucketForUpld string
		keyForUpld    string
	)

	base64FileNm := base64.URLEncoding.EncodeToString([]byte(filepath.Base(pFileNm))) + time.Now().Format("20060102150405") // 파일명 base64 인코딩+타임스탬프

	switch pBrdTypCd {
	case bcnmafiacart.CartBrdTypeShortPle:
		trnfFilePath = fmt.Sprintf("%s/%s/%s/%s/%s.m3u8", app.GetConfig().ShtplPostStreamingSetting.StreamingDomainName, strmVideoObjectTag.CartNo, strmVideoObjectTag.BrdNo, strmVideoObjectTag.BltnNo, base64FileNm)
		bucketForUpld = app.GetConfig().ShtplPostStreamingSetting.InputBucket
		keyForUpld = path.Join(strmVideoObjectTag.CartNo, strmVideoObjectTag.BrdNo, strmVideoObjectTag.BltnNo, base64FileNm)

	case bcnmafiacart.CartBrdTypeNormal, bcnmafiacart.CartBrdTypeNoticemttrs, bcnmafiacart.CartBrdTypeStory:
		trnfFilePath = fmt.Sprintf("%s/%s/%s/%s/%s.m3u8", app.GetConfig().GenPostStreamingSetting.StreamingDomainName, strmVideoObjectTag.CartNo, strmVideoObjectTag.BrdNo, strmVideoObjectTag.BltnNo, base64FileNm)
		bucketForUpld = app.GetConfig().GenPostStreamingSetting.InputBucket
		keyForUpld = path.Join(strmVideoObjectTag.CartNo, strmVideoObjectTag.BrdNo, strmVideoObjectTag.BltnNo, base64FileNm)

	case bcnmafiacart.CartBrdTypeSscrp:
		trnfFilePath = fmt.Sprintf("%s/%s/%s.m3u8", app.GetConfig().SubPostStreamingSetting.StreamingDomainName, utility.RandomString(2, 20), base64FileNm)
		bucketForUpld = app.GetConfig().SubPostStreamingSetting.InputBucket
		keyForUpld = path.Join(strmVideoObjectTag.CartNo, strmVideoObjectTag.BrdNo, strmVideoObjectTag.BltnNo, base64FileNm)

	default:
		return bmlmafiacart.PresignedRequestInfo{}, errors.Errorf("스트리밍 지원하지 않는 게시판 유형: %v", pBrdTypCd)
	}

	// 변환파일경로 = (스트리밍서비스도메인/카르텔번호/게시번호/동영상파일.m3u8)
	strmVideoObjectTag.TrnfFilePath = trnfFilePath

	putObjectInput := &s3.PutObjectInput{
		// 원본 파일 경로 = (s3://mafiastream/카르텔번호/게시번호/동영상파일)
		Bucket:      aws.String(bucketForUpld),
		Key:         aws.String(keyForUpld),
		ContentType: aws.String("video/*"),
		Tagging:     aws.String(utility.StructToQueryParams(strmVideoObjectTag)),
	}

	putObjectOutput, err := utility.AwsS3PresignClient().PresignPutObject(context.TODO(), putObjectInput)
	if err != nil {
		return bmlmafiacart.PresignedRequestInfo{}, errors.Wrap(err, "S3 PresignedUrl 발급 오류")
	}

	// 사용하지 않는 Host 헤더 제거 후 응답
	putObjectOutput.SignedHeader.Del("Host")
	reply.UpldUrl = putObjectOutput.URL
	reply.Header = putObjectOutput.SignedHeader

	return reply, nil
}

// GetPresignedCookieForSubPost
// @Summary : 구독게시물의 첨부파일 중 동영상 스트리밍 조회에 필요한 서명된 쿠키를 반환함
// @Description : 컨트롤러에서 사용 예시, 서비스에서 호출 시 컨트롤러까지 []*http.Cookie 타입으로 반환 필요
//
//	cookies, err := bizmafiaservice.GetPresignedCookieForSubPost("https://devstrmsub.mafinft.com/abcdeabcde1234512345/fimename.m3u8", time.Hour)
//	if err != nil {
//		...
//			error handling
//		...
//	}
//
//	for _, cookie := range cookies {
//		// c - gin.Context
//		c.SetCookie(cookie.Name, cookie.Value, cookie.MaxAge, cookie.Path, cookie.Domain, false, cookie.HttpOnly)
//	}
func GetPresignedCookieForSubPost(sscrpStrmFileUrl string, duration time.Duration) ([]*http.Cookie, error) {
	var (
		strmVideoDomain = app.GetConfig().SubPostStreamingSetting.StreamingDomainName // ex) https://devstrmsub.mafinft.com
		strmVideoPath   string                                                        // ex) d75bxhj512adp09bfgh5 -> "랜덤문자열20자", 환경구성참고

		allowedResources string // ex) https://devstrmsub.mafinft.com/d75bxhj512adp09bfgh5/*
	)

	// cookie 서명 키 획득
	signingKey, err := getCloudFrontSigningKey()
	if err != nil {
		return nil, err
	}

	u, err := url.Parse(sscrpStrmFileUrl)

	// dev, prd 방어 및 도메인을 통한 변환완료 검증
	if strings.Compare(u.Scheme+"://"+u.Host, strmVideoDomain) != 0 {
		return nil, fmt.Errorf("invalid url for presigning cookie, host of param: %s, expected: %s", u.Scheme+"://"+u.Host, strmVideoDomain)
	}

	lastIndex := strings.LastIndex(u.Path, "/")
	if lastIndex == -1 || lastIndex == len(u.Path) {
		return nil, fmt.Errorf("invalid video path, lastIndex of '/': %d, path: %s", lastIndex, u.Path)
	}
	strmVideoPath = u.Path[:lastIndex] + "/"

	cfs, err := awssdk.NewCloudFrontCookieSigner(signingKey, ".mafinft.com", strmVideoPath)
	if err != nil {
		return nil, errors.Wrap(err, "NewCloudFrontCookieSigner error")
	}

	allowedResources = strmVideoDomain + strmVideoPath + "/*"              // 하위 모든 파일에 대해 접근 허용(.m3u8, .ts)
	signedCookies, err := cfs.GetSignedCookies(allowedResources, duration) // allowedResources 에 대한 접근권한을 가진 쿠키 생성
	if err != nil {
		return nil, fmt.Errorf("GetSignedCookies error: %s, url: %s", err.Error(), sscrpStrmFileUrl)
	}

	return signedCookies, nil
}

// getCloudFrontSigningKey 구독 게시물 스트리밍 파일 수신용
func getCloudFrontSigningKey() (awssdk.SigningKey, error) {
	var (
		keyId        = app.GetConfig().SubPostStreamingSetting.KyId
		base64prvtKy = app.GetConfig().SubPostStreamingSetting.PrvtKy
	)

	decodedPk, err := base64.RawStdEncoding.DecodeString(base64prvtKy)
	if err != nil {
		return awssdk.SigningKey{}, errors.Wrap(err, "failed to decode pk for cloudfront")
	}

	return awssdk.SigningKey{
		KeyId:      keyId,
		PrivateKey: string(decodedPk),
	}, nil
}
