package bizmafiamngservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiamngcommon "bcapi/com/bizconst/mafiamng/mngcommon"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	dbmlmafiacommon "bcapi/database/dbmodels/mafia/common"
	dbmlmafiamem "bcapi/database/dbmodels/mafia/mem"
	dbmlmafianft "bcapi/database/dbmodels/mafia/nft"
	klaytnsdkbmlcommon "bcapi/lib/klaytnsdk/bizmodels/common"
	"bcapi/lib/utility/page"
	"context"
	"database/sql"
	"math/big"
	"net/http"
	"net/url"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	// bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafiamngnft "bcapi/com/bizmodels/mafiamng/mngnft"
	"bcapi/lib/klaytnsdk/klaytnsdkservice"
	"bcapi/lib/klaytnsdk/klaytnsdkutility"
	"bcapi/lib/utility"

	"github.com/ethereum/go-ethereum/common"
	"github.com/gochain/web3"
	"github.com/shopspring/decimal"
	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func init() {
	useConfig = utility.GetConfig()
}

// MafCrdListInqReqInfo : 마피아 카드 목록 조회 요청 정보
// @Summary : 마피아 카드 목록을 가져온다.
// @Description :
// @Param db *gorm.DB, pMafCrdListInq *bmlmafiamngnft.MafCrdListInq
// @Return bool, string, string, string, bmlmafiamngnft.MafCrdListInqReply
func MafCrdListInqReqInfo(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pMafCrdListInq *bmlmafiamngnft.MafCrdListInq) (bool, string, string, bmlmafiamngnft.MafCrdListInqReply) {
	var (
		ret bmlmafiamngnft.MafCrdListInqReply
	)

	// 회원이 보유중인 nft카드 정보를 모두 가져옴
	dbNftCrdInfo := db.Select(`
		nft_crd_no, 
		nft_crd_dv_cd,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = nft_crd_dv_cd) as nft_crd_dv_nm,
		nft_crd_grd_cd,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = nft_crd_grd_cd) as nft_crd_grd_nm,
		nft_crd_aflt_cd,
		IFNULL((SELECT com_cd_nm from com_cd_info WHERE com_cd = nft_crd_aflt_cd), "") as nft_crd_aflt_nm,
		nft_crd_nm,
		nft_crd_st_cd,
		(SELECT com_cd_nm from com_cd_info WHERE com_cd = nft_crd_st_cd) as nft_crd_st_nm,
		(SELECT nick FROM mmb_info WHERE mmb_reg_id = cur_ownr_mmb_reg_id) as ownr_nm,
		IFNULL((select com_cd_nm from com_cd_info where com_cd = nft_crd_hold_dv_cd), "") as nft_crd_hold_dv_nm,
		utlty_crd_mont_yn as utlty_mont_yn, 
		(select com_cd_nm from com_cd_info where com_cd = blkchn_dv_cd) as blkchn_nm
		`)
	dbNftCrdInfo = dbNftCrdInfo.Table("nft_crd")

	// 닉네임으로 회원 정보 쿼리
	var mmbRegId string
	if strings.Compare(pMafCrdListInq.OwnrNm, "") != 0 {
		dbMmbInfo := db.Select("mmb_reg_id")
		dbMmbInfo = dbMmbInfo.Table("mmb_info")
		dbMmbInfo = dbMmbInfo.Where("nick LIKE ?", "%"+pMafCrdListInq.OwnrNm+"%")
		dbMmbInfo = dbMmbInfo.Limit(1).Find(&mmbRegId)
		if err := dbMmbInfo.Error; err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbMgntMafCrdListInqReq-->dbMmbInfo.Find", err.Error())
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400001, err.Error())
			return false, bcnmafiamngcommon.ME000400001, bcnmafiamngcommon.ME000400001Msg, bmlmafiamngnft.MafCrdListInqReply{}
		}
	}

	// 소유자 확인
	if strings.Compare(mmbRegId, "") != 0 {
		dbNftCrdInfo = dbNftCrdInfo.Where("cur_ownr_mmb_reg_id", mmbRegId)
	}

	// 카드 이름 확인
	if strings.Compare(pMafCrdListInq.NftCrdNm, "") != 0 {
		dbNftCrdInfo = dbNftCrdInfo.Where("nft_crd_nm LIKE ?", "%"+pMafCrdListInq.NftCrdNm+"%")
	}

	// 카드 상태 코드 확인
	if strings.Compare(pMafCrdListInq.NftCrdStCd, "") != 0 {
		dbNftCrdInfo = dbNftCrdInfo.Where("nft_crd_st_cd", pMafCrdListInq.NftCrdStCd)
	}

	// 카드 구분 코드 확인
	if strings.Compare(pMafCrdListInq.NftCrdDvCd, "") != 0 {
		dbNftCrdInfo = dbNftCrdInfo.Where("nft_crd_dv_cd", pMafCrdListInq.NftCrdDvCd)
	}

	// 카드 등급 코드 확인
	if strings.Compare(pMafCrdListInq.NftCrdGrdCd, "") != 0 {
		dbNftCrdInfo = dbNftCrdInfo.Where("nft_crd_grd_cd", pMafCrdListInq.NftCrdGrdCd)
	}

	// 카드 계열 코드 확인
	if strings.Compare(pMafCrdListInq.NftCrdAfltCd, "") != 0 {
		dbNftCrdInfo = dbNftCrdInfo.Where("nft_crd_aflt_cd", pMafCrdListInq.NftCrdAfltCd)
	}

	// 카드 보유 구분 코드 확인
	if strings.Compare(pMafCrdListInq.NftCrdHoldDvCd, "") != 0 {
		dbNftCrdInfo = dbNftCrdInfo.Where("nft_crd_hold_dv_cd", pMafCrdListInq.NftCrdHoldDvCd)
	}

	// 유틸리티 장착 여부 확인
	if strings.Compare(pMafCrdListInq.UtltyMontYn, "") != 0 {
		dbNftCrdInfo = dbNftCrdInfo.Where("utlty_crd_mont_yn = ?", pMafCrdListInq.UtltyMontYn)
	}

	// 카드 검색일 구분 코드에 따른 분기처리
	switch pMafCrdListInq.NftCrdSrcdyDvCd {
	case "NF01100001":
		dbNftCrdInfo = dbNftCrdInfo.Where("regdt BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)", pMafCrdListInq.NftCrdSrchStrdt, pMafCrdListInq.NftCrdSrchEnddt).Order("regdt DESC")
	case "NF01100002":
		dbNftCrdInfo = dbNftCrdInfo.Where("moddt BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)", pMafCrdListInq.NftCrdSrchStrdt, pMafCrdListInq.NftCrdSrchEnddt).Order("moddt DESC")
	case "NF01100003":
		dbNftCrdInfo = dbNftCrdInfo.Where("utlty_crd_istdt BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)", pMafCrdListInq.NftCrdSrchStrdt, pMafCrdListInq.NftCrdSrchEnddt).Order("utlty_crd_istdt DESC")
	}

	err, sp := new(page.SimplyPageInfo).SimplyPagination(dbNftCrdInfo, pMafCrdListInq.PageNo, pMafCrdListInq.Pagerecnum, &ret.MafCrdList)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbMgntMafCrdListInqReq-->SimplyPagination")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400001, err.Error())
		return false, bcnmafiamngcommon.ME000400001, bcnmafiamngcommon.ME000400001Msg, bmlmafiamngnft.MafCrdListInqReply{}
	}

	ret.PageInfo = sp

	// null반환 방지 코드
	if ret.MafCrdList == nil {
		ret.MafCrdList = make([]bmlmafiamngnft.MafCrd, 0)
	}

	return true, "", "", ret
}

// MafCrdDtlsInfoInqReqJob : 마피아 카드 상세 정보 조회 요청 작업
// @Summary : 마피아 카드의 상세 정보를 조회한다.
// @Description :
// @Param db *gorm.DB, pMafCrdListInq *bmlmafiamngnft.MafCrdDtlsInfoInq
// @Return bool, string, string, string, bmlmafiamngnft.MafCrdDtlsInfoInqReply
func MafCrdDtlsInfoInqReqJob(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pMafCrdDtlsInfoInq *bmlmafiamngnft.MafCrdDtlsInfoInq) (bool, string, string, bmlmafiamngnft.MafCrdDtlsInfoInqReply) {
	var ret bmlmafiamngnft.MafCrdDtlsInfoInqReply

	// 카드 정보 조회
	var nftCrdInfo dbmlmafianft.NftCrd
	dbCrdInfo := db.Select(`
		nft_crd_no,
		nft_crd_dv_cd,
		nft_crd_grd_cd,
		nft_crd_aflt_cd,
		nft_crd_nm,
		nft_crd_st_cd,
		nft_crd_hold_dv_cd,
		nft_crd_destn,
		utlty_crd_mont_yn,
		DATE_FORMAT(utlty_crd_istdt, '%Y.%m.%d %T') as utlty_crd_istdt,
		DATE_FORMAT(utlty_crd_mont_reledt, '%Y.%m.%d %T') as utlty_crd_mont_reledt,
		blkchn_dv_cd,
		trsn_id,
		nft_tkn_id,
		cur_ownr_mmb_reg_id,
		smctrt_reg_id,
		biz_wlt_reg_id,
		nft_crd_reg_id
		`)
	dbCrdInfo = dbCrdInfo.Table("nft_crd")
	dbCrdInfo = dbCrdInfo.Where("nft_crd_no = ?", pMafCrdDtlsInfoInq.NftCrdNo)
	dbCrdInfo = dbCrdInfo.Limit(1).Find(&nftCrdInfo)
	if err := dbCrdInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdDtlsInfoInqReqJob-->dbMmbInfo.Find", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400001, err.Error())
		return false, bcnmafiamngcommon.ME000400001, bcnmafiamngcommon.ME000400001Msg, bmlmafiamngnft.MafCrdDtlsInfoInqReply{}
	}

	// 소유자명 조회
	dbMmbInfo := db.Select("nick").Table("mmb_info").Where("mmb_reg_id = ?", nftCrdInfo.CurOwnrMmbRegId)
	dbMmbInfo = dbMmbInfo.Limit(1).Find(&ret.OwnrNm)
	if err := dbMmbInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdDtlsInfoInqReqJob-->dbMmbInfo.Find", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400002, err.Error())
		return false, bcnmafiamngcommon.ME000400002, bcnmafiamngcommon.ME000400002Msg, bmlmafiamngnft.MafCrdDtlsInfoInqReply{}
	}

	// 스마트컨트랙트 주소 조회
	dbSmctrtInfo := db.Select("IFNULL(smctrt_addr, '')").Table("smctrt_info").Where("smctrt_reg_id = ?", nftCrdInfo.SmctrtRegId)
	dbSmctrtInfo = dbSmctrtInfo.Limit(1).Find(&ret.SmctrtAddr)
	if err := dbSmctrtInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdDtlsInfoInqReqJob-->dbSmctrtInfo.Find", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400003, err.Error())
		return false, bcnmafiamngcommon.ME000400003, bcnmafiamngcommon.ME000400003Msg, bmlmafiamngnft.MafCrdDtlsInfoInqReply{}
	}

	// 업무지갑주소 조회
	dbBizWltInfo := db.Select("wlt_addr").Table("biz_wlt").Where("biz_wlt_reg_id = ?", nftCrdInfo.BizWltRegId)
	dbBizWltInfo = dbBizWltInfo.Limit(1).Find(&ret.BizWltAddr)
	if err := dbBizWltInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdDtlsInfoInqReqJob-->dbBizWltInfo.Find", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400004, err.Error())
		return false, bcnmafiamngcommon.ME000400004, bcnmafiamngcommon.ME000400004Msg, bmlmafiamngnft.MafCrdDtlsInfoInqReply{}
	}

	// 카드 이미지 경로 조회
	dbNftCrdImgInfo := db.Select("img_logic_path").Table("nft_crd_img").Where("nft_crd_reg_id = ?", nftCrdInfo.NftCrdRegId)
	dbNftCrdImgInfo = dbNftCrdImgInfo.Limit(1).Find(&ret.NftCrdImgUrl)
	if err := dbNftCrdImgInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdDtlsInfoInqReqJob-->dbNftCrdImgInfo.Find", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400005, err.Error())
		return false, bcnmafiamngcommon.ME000400005, bcnmafiamngcommon.ME000400005Msg, bmlmafiamngnft.MafCrdDtlsInfoInqReply{}
	}

	ret.NftCrdNo = nftCrdInfo.NftCrdNo
	ret.NftCrdDvCd = nftCrdInfo.NftCrdDvCd
	ret.NftCrdGrdCd = nftCrdInfo.NftCrdGrdCd
	ret.NftCrdAfltCd = nftCrdInfo.NftCrdAfltCd
	ret.NftCrdNm = nftCrdInfo.NftCrdNm
	ret.NftCrdStCd = nftCrdInfo.NftCrdStCd
	ret.NftCrdHoldDvCd = nftCrdInfo.NftCrdHoldDvCd
	ret.NftCrdDestn = nftCrdInfo.NftCrdDestn
	ret.UtltyCrdMontYn = nftCrdInfo.UtltyCrdMontYn
	if nftCrdInfo.UtltyCrdIstdt.Valid {
		ret.UtltyCrdIstdt = nftCrdInfo.UtltyCrdIstdt.Time.String()
	}
	if nftCrdInfo.UtltyCrdMontReledt.Valid {
		ret.UtltyCrdMontReledt = nftCrdInfo.UtltyCrdMontReledt.Time.String()
	}
	ret.BlkchnDvCd = nftCrdInfo.BlkchnDvCd
	ret.TrsnId = nftCrdInfo.TrsnId
	ret.NftTknId = nftCrdInfo.NftTknId

	return true, "", "", ret
}

// MafCrdImgDelReqJob : 마피아 카드 이미지 삭제 요청 작업
// @Summary : 마피아 카드의 이미지 url정보를 삭제한다.
// @Description :
// @Param db *gorm.DB, pMafCrdImgDel *bmlmafiamngnft.MafCrdImgDel
// @Return bool, string, string, string
func MafCrdImgDelReqJob(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pMafCrdImgDel *bmlmafiamngnft.MafCrdImgDel) (bool, string, string) {

	// nft카드의 등록번호 조회
	var nftCrdRegId string
	dbNftCrdInfo := db.Select("nft_crd_reg_id").Table("nft_crd").Where("nft_crd_no = ?", pMafCrdImgDel.NftCrdNo)
	dbNftCrdInfo = dbNftCrdInfo.Limit(1).Find(&nftCrdRegId)
	if err := dbNftCrdInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdImgDelReqJob-->dbNftCrdInfo.Find", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400001)
		return false, bcnmafiamngcommon.ME000400001, bcnmafiamngcommon.ME000400001Msg
	}

	// DB 시간 조회
	srvrTime, _ := utility.GetSrvrTime(db)

	// nft카드의 이미지url 데이터 지움
	dbCrdImgInfo := db.Table("nft_crd_img").Where("nft_crd_reg_id = ? AND img_logic_path = ?", nftCrdRegId, pMafCrdImgDel.NftCrdImgUrl).Updates(map[string]interface{}{"img_logic_path": "", "moddt": srvrTime, "modifr": pAdmnInfo.AdmnNm})
	if err := dbCrdImgInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdImgDelReqJob-->dbCrdImgInfo.Update", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400006)
		return false, bcnmafiamngcommon.ME000400006, bcnmafiamngcommon.ME000400006Msg
	} else if dbCrdImgInfo.RowsAffected == 0 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdImgDelReqJob-->dbCrdImgInfo.Update result", "업데이트 타겟 데이터가 없습니다.")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400005)
		return false, bcnmafiamngcommon.ME000400005, bcnmafiamngcommon.ME000400005Msg
	}

	// 이미지 url 파싱
	u, err := url.Parse(pMafCrdImgDel.NftCrdImgUrl)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdImgDelReqJob-->url.Parse", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400001)
		return false, bcnmafiamngcommon.ME000400001, bcnmafiamngcommon.ME000400001Msg
	}

	bucketName := useConfig.AwsBucketInfoBucketName[1]
	startIdx := strings.Index(u.Path, bucketName) + 1
	if startIdx == -1 {
		// 이미지저장 경로가 환경구성 컨벤션에 맞지 않아서 찾을 수 없음
		// '/버킷이름/파일업로드코드/랜덤파일고유식별번호/파일이름.확장자'
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdImgDelReqJob-->wrong url convention")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400006)
		return false, bcnmafiamngcommon.ME000400006, bcnmafiamngcommon.ME000400006Msg
	}

	imgPath := u.Path[startIdx+len(bucketName):]

	// s3에서 이미지 지움
	ok := utility.AwsS3DeleteFile(bucketName, imgPath)
	if !ok {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdImgDelReqJob-->AwsS3DeleteFile", "이미지파일 삭제에 실패", "img url", pMafCrdImgDel.NftCrdImgUrl, "path", u.Path)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400006)
		return false, bcnmafiamngcommon.ME000400006, bcnmafiamngcommon.ME000400006Msg
	}

	return true, "", ""
}

// MafCrdMingReqJob : 마피아 카드 민팅 요청 작업
// @Summary : 마피아 카드를 민팅한다.
// @Description :
// @Param db *gorm.DB, pMafCrdMing *bmlmafiamngnft.MafCrdMing
// @Return bool, string, string, string, bmlmafiamngnft.MafCrdMingReply
func MafCrdMingReqJob(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pMafCrdMing *bmlmafiamngnft.MafCrdMing, client web3.Client) (bool, string, string, bmlmafiamngnft.MafCrdMingReply) {
	var (
		ret    bmlmafiamngnft.MafCrdMingReply
		imgURL = ""
	)

	// NFT카드번호가 있을 때는 이미 민팅되었는지 확인
	if strings.Compare(pMafCrdMing.NftCrdNo, "") != 0 {
		var nftCrdRegId string
		dbNftCrdInfo := db.Select("nft_crd_reg_id").Table("nft_crd").Where("nft_crd_st_cd = 'NF00300001' AND nft_crd_no = ?", pMafCrdMing.NftCrdNo).Take(&nftCrdRegId)
		if err := dbNftCrdInfo.Error; err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMingReqJob->duplicate check error")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400007, err.Error())
			return false, bcnmafiamngcommon.ME000400007, bcnmafiamngcommon.ME000400007Msg, bmlmafiamngnft.MafCrdMingReply{}
		}
	}

	// 유틸리티 카드 민팅 : Smart contract 언동 안하고 민팅
	if strings.Compare(pMafCrdMing.NftCrdDvCd, "NF00100004") == 0 {

		// DB 시간 조회
		srvrTime, _ := utility.GetSrvrTime(db)

		// 등록ID 생성
		nftCrdRegId := utility.MakeBizID("NC", 4)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "NF00100004->nftCrdRegId=", nftCrdRegId)

		// // 스마트컨트랙트 정보 가져옴
		// var smctrtInfo dbmlmafianft.SmctrtInfo
		// dbSmctrtInfo := db.Table("smctrt_info").Where("smctrt_Addr = ? AND smctrt_st_cd = 'BC00400001'", pMafCrdMing.SmctrtAddr).Order("regdt DESC").Take(&smctrtInfo)
		// if err := dbSmctrtInfo.Error; err != nil {
		// 	utility.PrintLog(nil,  bcncommon.SystemLogError, "NF00100004->NftCrdMing->dbSmctrtInfo.Take", "smartcontract_code", pMafCrdMing.SmctrtAddr)
		// 	utility.PrintLog(nil,  bcncommon.SystemLogError, bcnmafiamngcommon.ME000400001Msg, err.Error())
		// 	return false, bcnmafiamngcommon.ME000400001, bcnmafiamngcommon.ME000400001Msg, bmlmafiamngnft.MafCrdMingReply{}
		// }

		// 트랜잭션 Start
		tx := db.Begin()
		defer func() {
			if r := recover(); r != nil {
				tx.Rollback()
			}
		}()

		// NFT카드 생성
		cart := dbmlmafianft.NftCrd{
			NftCrdNo:       pMafCrdMing.NftCrdNo,       // NFT카드번호
			NftCrdDvCd:     pMafCrdMing.NftCrdDvCd,     // NFT카드구분코드
			NftCrdGrdCd:    pMafCrdMing.NftCrdGrdCd,    // NFT카드등급코드
			NftCrdAfltCd:   pMafCrdMing.NftCrdAfltCd,   // NFT카드계열코드
			NftCrdNm:       pMafCrdMing.NftCrdNm,       // NFT카드명
			NftCrdDestn:    pMafCrdMing.NftCrdDestn,    // NFT카드설명
			NftCrdStCd:     "NF00300009",               // NFT카드상태코드
			BlkchnDvCd:     pMafCrdMing.BlkchnDvCd,     // 블록체인구분코드
			SmctrtRegId:    "00000000000000000000",     // 스마트컨트랙트등록ID
			UtltyCrdMontYn: pMafCrdMing.UtltyCrdMontYn, // 유틸리티카드장착여부
			BizWltRegId:    "",                         // 업무지갑등록ID
			Regdt:          srvrTime,                   // 등록일
			Regr:           "",                         // 등록자
		}

		// 카드번호 입력여부 확인(카드정보 입력 후 바로 민팅)
		if strings.Compare(pMafCrdMing.NftCrdNo, "") == 0 {
			// NFT카드번호 생성
			cardNo := utility.MakeBizNumber("C", 19)

			cart.NftCrdRegId = nftCrdRegId // NFT카드등록ID
			cart.NftCrdNo = cardNo
			cart.Regdt = srvrTime
			cart.Regr = pAdmnInfo.AdmnNm
			cart.CertKy = pMafCrdMing.CertKy

			if err := tx.Create(&cart).Error; err != nil {
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "NF00100004->MafCrdMingReqJob->dbmlmafianft.NftCrd")
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
				tx.Rollback()
				return false, bcnmafiamngcommon.ME000400008, bcnmafiamngcommon.ME000400008Msg, bmlmafiamngnft.MafCrdMingReply{}
			}
		} else {
			cart.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
			cart.Modifr = sql.NullString{String: pAdmnInfo.AdmnNm, Valid: true} // 수정자

			// 인증키로 들어온 값이 있을 때만 덮어씌움
			if strings.Compare(pMafCrdMing.CertKy, "") != 0 {
				cart.CertKy = pMafCrdMing.CertKy
			}

			// 사전에 등록한 카드정보로 민팅
			dbNftCrdUpdates := tx.Table("nft_crd").Where("nft_crd_no = ?", pMafCrdMing.NftCrdNo).Updates(cart)
			if err := dbNftCrdUpdates.Error; err != nil {
				tx.Rollback()
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "NF00100004->MafCrdMingReqJob->dbmlmafianft.NftCrd")
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
				return false, bcnmafiamngcommon.ME000400008, bcnmafiamngcommon.ME000400008Msg, bmlmafiamngnft.MafCrdMingReply{}
			} else if dbNftCrdUpdates.RowsAffected == 0 {
				tx.Rollback()
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "NF00100004->MafCrdMingReqJob->dbmlmafianft.NftCrd")
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
				return false, bcnmafiamngcommon.ME000400008, bcnmafiamngcommon.ME000400008Msg, bmlmafiamngnft.MafCrdMingReply{}
			}

			// 사전에 등록되어있는 NFT카드 등록 ID를 가져옴
			dbNftCrdInfo := db.Select("nft_crd_reg_id").Table("nft_crd").Where("nft_crd_no = ?", pMafCrdMing.NftCrdNo).Scan(&nftCrdRegId)
			if err := dbNftCrdInfo.Error; err != nil {
				tx.Rollback()
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "NF00100004->MafCrdMingReqJob->dbmlmafianft.NftCrd")
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
				return false, bcnmafiamngcommon.ME000400008, bcnmafiamngcommon.ME000400008Msg, bmlmafiamngnft.MafCrdMingReply{}
			}
		}

		if len(pMafCrdMing.NftCrdImgUrl) > 0 {
			ext := path.Ext(pMafCrdMing.NftCrdImgUrl)
			pTgtUrl := path.Join("CM00700001", cart.NftCrdNo, cart.NftCrdNo+ext)
			rslt, _, errMsg := utility.AwsS3CopyDeleteFile(useConfig.AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pMafCrdMing.NftCrdImgUrl, pTgtUrl)
			if !rslt {
				tx.Rollback()
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "NF00100004->MafCrdMingReqJob->AwsS3CopyDeleteFile")
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, errMsg)
				return false, bcnmafiamngcommon.ME000400008, bcnmafiamngcommon.ME000400008Msg, bmlmafiamngnft.MafCrdMingReply{}
			}

			u, err := url.Parse(pMafCrdMing.NftCrdImgUrl)
			if err != nil {
				tx.Rollback()
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "NF00100004->MafCrdMingReqJob->Parse")
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, errMsg)
				return false, bcnmafiamngcommon.ME000400008, bcnmafiamngcommon.ME000400008Msg, bmlmafiamngnft.MafCrdMingReply{}
			}
			imgURL = strings.Replace(pMafCrdMing.NftCrdImgUrl, u.EscapedPath(), "/"+pTgtUrl, -1)
		}

		// NFT카드 이미지 정보 생성
		cartImg := dbmlmafianft.NftCrdImg{
			NftCrdRegId:  nftCrdRegId,      // NFT카드등록ID
			ImgResolCd:   "CM00300001",     // 이미지해상도코드
			ImgPhycPath:  "",               // 이미지물리경로
			ImgLogicPath: imgURL,           // 이미지논리경로
			Regdt:        srvrTime,         // 등록일
			Regr:         pAdmnInfo.AdmnNm, // 등록자
		}

		// upsert
		dbNftCrdImgInfo := tx.Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: cart.NftCrdNo}},
			DoUpdates: clause.Assignments(map[string]interface{}{
				"img_logic_path": imgURL,
				"moddt":          sql.NullTime{Time: srvrTime, Valid: true},
				"modifr":         sql.NullString{String: pAdmnInfo.AdmnNm, Valid: true},
			}),
		}).Create(&cartImg)

		if err := dbNftCrdImgInfo.Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "NF00100004->MafCrdMingReqJob->dbNftCrdImgInfo.Clauses")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
			return false, bcnmafiamngcommon.ME000400008, bcnmafiamngcommon.ME000400008Msg, bmlmafiamngnft.MafCrdMingReply{}
		}

		// 트랜잭션 COMMIT or 오류시 Rollback
		txErr := tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "NF00100004->MafCrdMingReqJob->Commit Error")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, txErr.Error())
			return false, bcnmafiamngcommon.ME000400008, bcnmafiamngcommon.ME000400008Msg, bmlmafiamngnft.MafCrdMingReply{}
		}

		// 회신 정보 생성
		ret.NftCrdNo = cart.NftCrdNo

	} else {
		// redis에서 카드 트랜잭션 처리에 사용할 업무지갑번호를 찾음
		rClient := utility.RedisInit()
		defer rClient.Close()

		var idx int
		bizWltRedisKey := "BWTX" + pMafCrdMing.BlkchnDvCd + "BC00700003"
		getKeyErr := rClient.GetKey(bizWltRedisKey, &idx)
		if getKeyErr != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMingReqJob->GetKey", "redisKey", bizWltRedisKey)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, getKeyErr.Error())
			return false, bcnmafiamngcommon.ME000400008, bcnmafiamngcommon.ME000400008Msg, bmlmafiamngnft.MafCrdMingReply{}
		}

		// 플랫폼에서 사용하는 업무지갑을 모두 가져옴
		var bizWlts []dbmlmafiacommon.BizWlt
		dbBizWlts := db.Table("biz_wlt").Where("utlz_dv_cd = 'BC00700003'").Order("regdt").Scan(&bizWlts)
		if err := dbBizWlts.Error; err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMingReqJob->dbBizWlts.Scan")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
			return false, bcnmafiamngcommon.ME000400008, bcnmafiamngcommon.ME000400008Msg, bmlmafiamngnft.MafCrdMingReply{}
		}

		if dbBizWlts.RowsAffected == 0 {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMingReqJob->dbBizWlts.Scan result")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, dbBizWlts.RowsAffected)
			return false, bcnmafiamngcommon.ME000400008, bcnmafiamngcommon.ME000400008Msg, bmlmafiamngnft.MafCrdMingReply{}
		}

		// redis에서 찾은 지갑번호(idx)가 실제 운영중인 업무지갑 갯수보다 큰 경우
		if idx >= len(bizWlts) {
			idx = 0
		}
		bizWltRegID := bizWlts[idx].BizWltRegId
		bizWltAddr := "0x" + bizWlts[idx].WltAddr

		// 스마트컨트랙트 정보 가져옴
		var smctrtInfo dbmlmafianft.SmctrtInfo
		dbSmctrtInfo := db.Table("smctrt_info").Where("smctrt_addr = ? AND smctrt_st_cd = 'BC00400001' AND blkchn_dv_cd = ?", pMafCrdMing.SmctrtAddr, pMafCrdMing.BlkchnDvCd).Order("regdt DESC").Take(&smctrtInfo)
		if err := dbSmctrtInfo.Error; err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMingReqJob->dbSmctrtInfo.Take", "smartcontract_code", pMafCrdMing.SmctrtAddr)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
			return false, bcnmafiamngcommon.ME000400008, bcnmafiamngcommon.ME000400008Msg, bmlmafiamngnft.MafCrdMingReply{}
		}

		// 카드 등급과 발행번호 prefix를 가져옴
		var (
			cardGrade uint8
			prefixID  string
		)
		row := db.Select("refn_value_1, IFNULL(refn_value_2, '') as refn_value_2").Table("com_cd_info").Where("com_cd = ?", pMafCrdMing.NftCrdGrdCd).Row()
		if err := row.Err(); err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMingReqJob->comCdInfo.Row")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
			return false, bcnmafiamngcommon.ME000400008, bcnmafiamngcommon.ME000400008Msg, bmlmafiamngnft.MafCrdMingReply{}
		}

		rowErr := row.Scan(&cardGrade, &prefixID)
		if rowErr != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMingReqJob->comCdInfo.Row.Scan")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, rowErr.Error())
			return false, bcnmafiamngcommon.ME000400008, bcnmafiamngcommon.ME000400008Msg, bmlmafiamngnft.MafCrdMingReply{}
		}

		keyPath := filepath.Join(pMafCrdMing.BlkchnDvCd, bizWltAddr, bizWltAddr+".json")
		password, errMsg := klaytnsdkutility.GetPassword(bizWlts[idx].WltPsw, bcnmafiacommon.Wk)
		if strings.Compare(errMsg, "") != 0 {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMingReqJob->GetPassword")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, errMsg)
			return false, bcnmafiamngcommon.ME000400008, bcnmafiamngcommon.ME000400008Msg, bmlmafiamngnft.MafCrdMingReply{}
		}

		execTxInfo := klaytnsdkbmlcommon.ExecTxInfo{
			Account:      bizWltAddr,
			To:           smctrtInfo.SmctrtAddr,
			FuncName:     "mint",
			Path:         keyPath,
			ContractType: smctrtInfo.SmctrtCd,
			Bucket:       bcnmafiacommon.MafiaBucketBwKeyFile,
			Password:     password,
		}

		// 업무지갑 계정으로 민팅
		txInfo, errMsg := klaytnsdkservice.ExecTx(execTxInfo, client, common.HexToAddress(bizWltAddr), big.NewInt(1), cardGrade)
		if strings.Compare(errMsg, "") != 0 {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMingReqJob->ExecTx", "execTxInfo", execTxInfo, "to", bizWltAddr, "grade", cardGrade)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, errMsg)
			return false, bcnmafiamngcommon.ME000400008, bcnmafiamngcommon.ME000400008Msg, bmlmafiamngnft.MafCrdMingReply{}
		}

		var (
			txStatus = bcnmafiacommon.TxStatusP
			receipt  *klaytnsdkbmlcommon.ReceiptNew
			err      error
		)

		for i := 0; i < 3; i++ {
			time.Sleep(1 * time.Second)

			isChecked, _ := klaytnsdkservice.CheckTxHash(txInfo, client)
			if isChecked {
				receipt, err = klaytnsdkservice.GetTransactionReceiptNew(txInfo.Hash)
				txStatus = klaytnsdkservice.CheckReceiptStatus(txInfo.Hash.String(), receipt, err)

				// 성공 혹은 실패일 때는 루프 탈출
				if strings.Compare(txStatus, bcnmafiacommon.TxStatusP) != 0 {
					break
				}
			}
		}

		// DB 시간 조회
		srvrTime, _ := utility.GetSrvrTime(db)

		// 등록ID 생성
		nftCrdRegId := utility.MakeBizID("NC", 4)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "nftCrdRegId=", nftCrdRegId)

		// 트랜잭션 Start
		tx := db.Begin()
		defer func() {
			if r := recover(); r != nil {
				tx.Rollback()
			}
		}()

		// NFT카드 생성
		cart := dbmlmafianft.NftCrd{
			NftCrdNo:        pMafCrdMing.NftCrdNo,        // NFT카드번호
			NftCrdDvCd:      pMafCrdMing.NftCrdDvCd,      // NFT카드구분코드
			NftCrdGrdCd:     pMafCrdMing.NftCrdGrdCd,     // NFT카드등급코드
			NftCrdAfltCd:    pMafCrdMing.NftCrdAfltCd,    // NFT카드계열코드
			NftCrdNm:        pMafCrdMing.NftCrdNm,        // NFT카드명
			NftCrdDestn:     pMafCrdMing.NftCrdDestn,     // NFT카드설명
			BlkchnDvCd:      pMafCrdMing.BlkchnDvCd,      // 블록체인구분코드
			SmctrtRegId:     smctrtInfo.SmctrtRegId,      // 스마트컨트랙트등록ID
			UtltyCrdMontYn:  pMafCrdMing.UtltyCrdMontYn,  // 유틸리티카드장착여부
			CertKy:          pMafCrdMing.CertKy,          // 인증키
			BizWltRegId:     bizWltRegID,                 // 업무지갑등록ID
			SaleNftCrdRegId: pMafCrdMing.SaleNftCrdRegId, // 판매NFT카드등록ID
			Regr:            "",                          // 등록자
		}

		switch txStatus {
		case bcnmafiacommon.TxStatusP:
			// pending일 때 처리
			cart.TrsnId = txInfo.Hash.String()[2:]
			cart.NftCrdStCd = "NF00300008"

			hashString := txInfo.Hash.Hex()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogInfo, "MafCrdMingReqJob-->pending job", hashString+" is pending")

			rClient := utility.RedisInit()
			defer rClient.Close()

			redisValue := klaytnsdkbmlcommon.ValuesForBatch{
				NftCrdRegId: nftCrdRegId,
				Function:    "mint",
			}
			if err := rClient.SetKey("K"+hashString, redisValue, 0); err != nil {
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMingReqJob-->SetKey", "transaction '"+hashString+"' setKey error")
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMingReqJob-->SetKey", err.Error())
			}
		case bcnmafiacommon.TxStatusS:
			// 성공일 때 처리

			// 유니온카드일 때
			if strings.Compare(pMafCrdMing.NftCrdDvCd, "NF00100005") == 0 {
				// NFT 카드 발행 SEQ 조회
				var issSeq int64
				dbNftCrdInfo := db.Select("IFNULL(MAX(nft_crd_iss_seq), 0) + 1").Table("nft_crd").Where("nft_crd_dv_cd = ? AND nft_crd_grd_cd = ?", pMafCrdMing.NftCrdDvCd, pMafCrdMing.NftCrdGrdCd).Take(&issSeq)
				if err := dbNftCrdInfo.Error; err != nil {
					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMingReqJob->ParseInt(tokenId)")
					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
					return false, bcnmafiamngcommon.ME000400008, bcnmafiamngcommon.ME000400008Msg, bmlmafiamngnft.MafCrdMingReply{}
				}

				cart.NftCrdIssSeq = issSeq
				cart.NftCrdIssNo = prefixID + strconv.FormatInt(issSeq, 10)
			}

			abiMap := klaytnsdkservice.GetAbiMap()
			ok, logs := klaytnsdkservice.GetEventLogs(*receipt, abiMap[smctrtInfo.SmctrtCd])

			if ok {
				var targetLog klaytnsdkbmlcommon.EventLogs
				for _, log := range logs {
					if strings.Compare(log.Name, "TransferSingle") == 0 {
						targetLog = log
						break
					}
				}

				for _, param := range targetLog.Params {
					if strings.Compare(param.Name, "id") == 0 {
						_tokenId, err := strconv.ParseInt(param.Value, 0, 64)
						if err != nil {
							utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMingReqJob->ParseInt(tokenId)", "param.Value", param.Value)
							utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
							return false, bcnmafiamngcommon.ME000400008, bcnmafiamngcommon.ME000400008Msg, bmlmafiamngnft.MafCrdMingReply{}
						}

						cart.NftTknId = _tokenId
						break
					}
				}
				cart.TrsnId = txInfo.Hash.String()[2:]
				cart.NftCrdStCd = "NF00300009"
			}
		case bcnmafiacommon.TxStatusF:
			// 실패일 때 처리
			cart.TrsnId = txInfo.Hash.String()[2:]
			cart.NftCrdStCd = "NF00300010"
		}

		// 업무지갑 밸런스 가져옴
		balance, err := client.GetBalance(context.TODO(), bizWltAddr, nil)
		if err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMingReqJob-->GetBalance", "biz_wlt_addr", bizWltAddr)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
			return false, bcnmafiamngcommon.ME000400008, bcnmafiamngcommon.ME000400008Msg, bmlmafiamngnft.MafCrdMingReply{}
		}

		var coinTknBalance string

		balanceStr := balance.String()
		if strings.Compare(balanceStr, "0") == 0 {
			coinTknBalance = "0.0"
		} else {
			base := balanceStr[:len(balanceStr)-18]
			back := balanceStr[len(base):]

			coinTknBalance = base + "." + back
		}

		// 체인상 실제 보유 밸런스
		holdBalance, err := decimal.NewFromString(coinTknBalance)
		if err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMingReqJob-->NewFromString", "balance", coinTknBalance)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
			return false, bcnmafiamngcommon.ME000400008, bcnmafiamngcommon.ME000400008Msg, bmlmafiamngnft.MafCrdMingReply{}
		}

		// 업무 지갑에 보유코인수량 변경 반영
		dbBizWltUpdateTransfer := tx.Table("biz_wlt").Where("biz_wlt_reg_id = ? AND blkchn_dv_cd = ?", bizWlts[idx].BizWltRegId, bcnmafiacommon.ChainKlaytn).UpdateColumns(map[string]interface{}{
			"hold_coin_qnt": holdBalance,
			"moddt":         srvrTime,
			"modifr":        pAdmnInfo.AdmnNm,
		})

		if err := dbBizWltUpdateTransfer.Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMingReqJob-->dbBizWltUpdateTransfer UpdateColumns", "biz_wlt_reg_id", bizWlts[idx].BizWltRegId, "hold_coin_qnt", holdBalance.String())
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
			return false, bcnmafiamngcommon.ME000400008, bcnmafiamngcommon.ME000400008Msg, bmlmafiamngnft.MafCrdMingReply{}
		}

		// 카드번호 입력여부 확인
		if strings.Compare(pMafCrdMing.NftCrdNo, "") == 0 {
			// NFT카드번호 생성
			cardNo := utility.MakeBizNumber("C", 19)

			cart.NftCrdRegId = nftCrdRegId // NFT카드등록ID
			cart.NftCrdNo = cardNo
			cart.Regdt = srvrTime
			cart.Regr = pAdmnInfo.AdmnNm

			if err := tx.Create(&cart).Error; err != nil {
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMingReqJob->dbmlmafianft.NftCrd")
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
				tx.Rollback()
				return false, bcnmafiamngcommon.ME000400008, bcnmafiamngcommon.ME000400008Msg, bmlmafiamngnft.MafCrdMingReply{}
			}
		} else {
			cart.Moddt = sql.NullTime{Time: srvrTime, Valid: true}              // 수정일
			cart.Modifr = sql.NullString{String: pAdmnInfo.AdmnNm, Valid: true} // 수정자

			// 사전에 등록한 카드정보로 민팅
			dbNftCrdUpdates := tx.Table("nft_crd").Where("nft_crd_no = ?", pMafCrdMing.NftCrdNo).Updates(cart)
			if err := dbNftCrdUpdates.Error; err != nil {
				tx.Rollback()
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMingReqJob->dbmlmafianft.NftCrd")
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
				return false, bcnmafiamngcommon.ME000400008, bcnmafiamngcommon.ME000400008Msg, bmlmafiamngnft.MafCrdMingReply{}
			} else if dbNftCrdUpdates.RowsAffected == 0 {
				tx.Rollback()
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMingReqJob->dbmlmafianft.NftCrd")
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
				return false, bcnmafiamngcommon.ME000400008, bcnmafiamngcommon.ME000400008Msg, bmlmafiamngnft.MafCrdMingReply{}
			}

			// 사전에 등록되어있는 NFT카드 등록 ID를 가져옴
			dbNftCrdInfo := db.Select("nft_crd_reg_id").Table("nft_crd").Where("nft_crd_no = ?", pMafCrdMing.NftCrdNo).Scan(&nftCrdRegId)
			if err := dbNftCrdInfo.Error; err != nil {
				tx.Rollback()
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMingReqJob->dbmlmafianft.NftCrd")
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
				return false, bcnmafiamngcommon.ME000400008, bcnmafiamngcommon.ME000400008Msg, bmlmafiamngnft.MafCrdMingReply{}
			}
		}

		if len(pMafCrdMing.NftCrdImgUrl) > 0 {
			ext := path.Ext(pMafCrdMing.NftCrdImgUrl)
			pTgtUrl := path.Join("CM00700001", cart.NftCrdNo, cart.NftCrdNo+ext)
			rslt, _, errMsg := utility.AwsS3CopyDeleteFile(useConfig.AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], pMafCrdMing.NftCrdImgUrl, pTgtUrl)
			if !rslt {
				tx.Rollback()
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMingReqJob->AwsS3CopyDeleteFile")
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, errMsg)
				return false, bcnmafiamngcommon.ME000400008, bcnmafiamngcommon.ME000400008Msg, bmlmafiamngnft.MafCrdMingReply{}
			}

			u, err := url.Parse(pMafCrdMing.NftCrdImgUrl)
			if err != nil {
				tx.Rollback()
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMingReqJob->Parse")
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, errMsg)
				return false, bcnmafiamngcommon.ME000400008, bcnmafiamngcommon.ME000400008Msg, bmlmafiamngnft.MafCrdMingReply{}
			}
			imgURL = strings.Replace(pMafCrdMing.NftCrdImgUrl, u.EscapedPath(), "/"+pTgtUrl, -1)
		}

		// NFT카드 이미지 정보 생성
		cartImg := dbmlmafianft.NftCrdImg{
			NftCrdRegId:  nftCrdRegId,      // NFT카드등록ID
			ImgResolCd:   "CM00300001",     // 이미지해상도코드
			ImgPhycPath:  "",               // 이미지물리경로
			ImgLogicPath: imgURL,           // 이미지논리경로
			Regdt:        srvrTime,         // 등록일
			Regr:         pAdmnInfo.AdmnNm, // 등록자
		}

		// upsert
		dbNftCrdImgInfo := tx.Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: nftCrdRegId}},
			DoUpdates: clause.Assignments(map[string]interface{}{
				"img_logic_path": imgURL,
				"moddt":          sql.NullTime{Time: srvrTime, Valid: true},
				"modifr":         sql.NullString{String: pAdmnInfo.AdmnNm, Valid: true},
			}),
		}).Create(&cartImg)

		if err := dbNftCrdImgInfo.Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMingReqJob->dbNftCrdImgInfo.Clauses")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
			return false, bcnmafiamngcommon.ME000400008, bcnmafiamngcommon.ME000400008Msg, bmlmafiamngnft.MafCrdMingReply{}
		}

		// 트랜잭션 COMMIT or 오류시 Rollback
		txErr := tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMingReqJob->Commit Error")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, txErr.Error())
			return false, bcnmafiamngcommon.ME000400008, bcnmafiamngcommon.ME000400008Msg, bmlmafiamngnft.MafCrdMingReply{}
		}

		// 회신 정보 생성
		ret.NftCrdNo = cart.NftCrdNo

		// 다음 업무지갑을 가져올 수 있도록 idx를 1만큼 증가
		idx += 1
		setKeyErr := rClient.SetKey(bizWltRedisKey, idx, 0)

		// 에러이지만 업무지갑 분배 실패를 서비스동작 실패로 볼 이유는 없으므로 로그만 생성
		if setKeyErr != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMingReqJob->SetKey", setKeyErr.Error())
		}

	}

	return true, "", "", ret
}

// MafCrdRegReqJob : 마피아 카드 등록 요청 작업
// @Summary : 마피아 카드를 등록한다.
// @Description :
// @Param db *gorm.DB, pMafCrdReg *bmlmafiamngnft.MafCrdReg
// @Return bool, string, string, string, bmlmafiamngnft.MafCrdRegReply
func MafCrdRegReqJob(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pMafCrdReg *bmlmafiamngnft.MafCrdReg, pAdminInfo bmlmafiamnglgn.AdmnInfo) (bool, string, string, bmlmafiamngnft.MafCrdRegReply) {
	var ret bmlmafiamngnft.MafCrdRegReply

	// DB 시간 조회
	srvrTime, _ := utility.GetSrvrTime(db)

	// 등록ID 생성
	nftCrdRegId := utility.MakeBizID("NC", 4)
	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafCrdRegReqJob->nftCrdRegId=", nftCrdRegId)

	var smctrtInfo dbmlmafianft.SmctrtInfo
	if strings.Compare(pMafCrdReg.NftCrdDvCd, "NF00100004") == 0 {
		smctrtInfo.SmctrtRegId = "00000000000000000000"
	} else {
		// 스마트컨트랙트 정보 가져옴
		dbSmctrtInfo := db.Table("smctrt_info").Where("smctrt_Addr = ? AND smctrt_st_cd = 'BC00400001'", pMafCrdReg.SmctrtAddr).Order("regdt DESC").Take(&smctrtInfo)
		if err := dbSmctrtInfo.Error; err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdRegReqJob->dbSmctrtInfo.Take", "smartcontract_code", pMafCrdReg.SmctrtAddr)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400010, err.Error())
			return false, bcnmafiamngcommon.ME000400010, bcnmafiamngcommon.ME000400010Msg, bmlmafiamngnft.MafCrdRegReply{}
		}
	}

	// NFT카드번호 생성
	cardNo := utility.MakeBizNumber("C", 19)

	// 트랜잭션 Start
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// NFT카드 생성
	cart := dbmlmafianft.NftCrd{
		NftCrdRegId:    nftCrdRegId,               // NFT카드등록ID
		NftCrdNo:       cardNo,                    // NFT카드번호
		NftCrdDvCd:     pMafCrdReg.NftCrdDvCd,     // NFT카드구분코드
		NftCrdGrdCd:    pMafCrdReg.NftCrdGrdCd,    // NFT카드등급코드
		NftCrdAfltCd:   pMafCrdReg.NftCrdAfltCd,   // NFT카드계열코드
		NftCrdNm:       pMafCrdReg.NftCrdNm,       // NFT카드명
		NftCrdDestn:    pMafCrdReg.NftCrdDestn,    // NFT카드설명
		NftCrdStCd:     "NF00300001",              // NFT카드상태코드
		BlkchnDvCd:     pMafCrdReg.BlkchnDvCd,     // 블록체인구분코드
		SmctrtRegId:    smctrtInfo.SmctrtRegId,    // 스마트컨트랙트등록ID
		UtltyCrdMontYn: pMafCrdReg.UtltyCrdMontYn, // 유틸리티카드장착여부
		BizWltRegId:    "",                        // 업무지갑등록ID
		CertKy:         pMafCrdReg.CertKy,         // 인증키
		Regdt:          srvrTime,                  // 등록일
		Regr:           pAdminInfo.AdmnNm,         // 등록자
	}

	if err := tx.Create(&cart).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMingReqJob->dbmlmafianft.NftCrd")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400010, err.Error())
		tx.Rollback()
		return false, bcnmafiamngcommon.ME000400010, bcnmafiamngcommon.ME000400010Msg, bmlmafiamngnft.MafCrdRegReply{}
	}

	// NFT카드 이미지 정보 생성
	cartImg := dbmlmafianft.NftCrdImg{
		NftCrdRegId:  nftCrdRegId,             // 카르텔등록ID
		ImgResolCd:   "CM00300001",            // 이미지해상도코드
		ImgPhycPath:  "",                      // 이미지물리경로
		ImgLogicPath: pMafCrdReg.NftCrdImgUrl, // 이미지논리경로
		Regdt:        srvrTime,                // 등록일
		Regr:         pAdminInfo.AdmnNm,       // 등록자
	}

	if err := tx.Create(&cartImg).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMingReqJob->dbmlmafianft.NftCrdImg")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400010, err.Error())
		tx.Rollback()
		return false, bcnmafiamngcommon.ME000400010, bcnmafiamngcommon.ME000400010Msg, bmlmafiamngnft.MafCrdRegReply{}
	}

	// 트랜잭션 COMMIT or 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMingReqJob->Commit Error")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400010, txErr.Error())
		return false, bcnmafiamngcommon.ME000400010, bcnmafiamngcommon.ME000400010Msg, bmlmafiamngnft.MafCrdRegReply{}
	}

	// 회신 정보 생성
	ret.NftCrdNo = cart.NftCrdNo

	return true, "", "", ret
}

// MafCrdSaleReqJob : 마피아 카드 판매 요청 작업
// @Summary : 마피아 카드를 판매상태로 변경한다.
// @Description :
// @Param db *gorm.DB, pMafCrdSale *bmlmafiamngnft.MafCrdSale
// @Return bool, string, string, string
func MafCrdSaleReqJob(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pMafCrdSale *bmlmafiamngnft.MafCrdSale, pAdminInfo bmlmafiamnglgn.AdmnInfo) (bool, string, string) {

	// DB 시간 조회
	srvrTime, _ := utility.GetSrvrTime(db)

	nftCrd := dbmlmafianft.NftCrd{
		NftCrdStCd: "NF00300003",
		Moddt:      sql.NullTime{Time: srvrTime, Valid: true},
		Modifr:     sql.NullString{String: pAdminInfo.AdmnNm, Valid: true},
	}

	dbNftCrdUpdates := db.Table("nft_crd").Where("nft_crd_no = ?", pMafCrdSale.NftCrdNo).Updates(nftCrd)
	if err := dbNftCrdUpdates.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdSaleReqJob->dbNftCrdUpdates.Updates", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400011)
		return false, bcnmafiamngcommon.ME000400011, bcnmafiamngcommon.ME000400011Msg
	} else if dbNftCrdUpdates.RowsAffected == 0 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdSaleReqJob->dbNftCrdUpdates.Updates result", dbNftCrdUpdates.RowsAffected)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400011)
		return false, bcnmafiamngcommon.ME000400011, bcnmafiamngcommon.ME000400011Msg
	}

	return true, "", ""
}

// MafCrdInfoSaveReqJob : 마피아 카드 정보 저장 요청 작업
// @Summary : 마피아 카드 정보를 저장한다.
// @Description :
// @Param db *gorm.DB, pMafCrdInfoSave *bmlmafiamngnft.MafCrdInfoSave
// @Return bool, string, string, string
func MafCrdInfoSaveReqJob(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pMafCrdInfoSave *bmlmafiamngnft.MafCrdInfoSave, pAdminInfo bmlmafiamnglgn.AdmnInfo, client web3.Client) (bool, string, string) {

	// 기존에 저장되어있던 카드 정보 조회
	var nftCrdInfo dbmlmafianft.NftCrd
	dbNftCrdInfo := db.Select("nft_crd_reg_id, nft_crd_dv_cd, nft_crd_grd_cd, blkchn_dv_cd, smctrt_reg_id, biz_wlt_reg_id, nft_tkn_id").Table("nft_crd").Where("nft_crd_no = ? AND nft_crd_dv_cd = ?", pMafCrdInfoSave.NftCrdNo, pMafCrdInfoSave.NftCrdDvCd).Find(&nftCrdInfo)
	if err := dbNftCrdInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdInfoSaveReqJob->dbNftCrdInfo.Find", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400001)
		return false, bcnmafiamngcommon.ME000400001, bcnmafiamngcommon.ME000400001Msg
	}

	// 카드구분코드 변동여부 확인
	// 카드구분코드에 변동이 생기면 스마트 컨트랙트 부분까지 영향이 가기 때문에 변경 불가
	if strings.Compare(nftCrdInfo.NftCrdDvCd, pMafCrdInfoSave.NftCrdDvCd) != 0 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdInfoSaveReqJob->nftCrdDvCd compare error", "before", nftCrdInfo.NftCrdDvCd, "request", pMafCrdInfoSave.NftCrdDvCd)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400013)
		return false, bcnmafiamngcommon.ME000400013, bcnmafiamngcommon.ME000400013Msg
	}

	// DB 시간 조회
	srvrTime, _ := utility.GetSrvrTime(db)

	nftCrd := dbmlmafianft.NftCrd{
		NftCrdNo: pMafCrdInfoSave.NftCrdNo,
		// NftCrdDvCd:   pMafCrdInfoSave.NftCrdDvCd, // 카드구분코드는 변경 불가
		NftCrdGrdCd:  pMafCrdInfoSave.NftCrdGrdCd,
		NftCrdAfltCd: pMafCrdInfoSave.NftCrdAfltCd,
		NftCrdNm:     pMafCrdInfoSave.NftCrdNm,
		NftCrdDestn:  pMafCrdInfoSave.NftCrdDestn,
		Moddt:        sql.NullTime{Time: srvrTime, Valid: true},
		Modifr:       sql.NullString{String: pAdminInfo.AdmnNm, Valid: true},
	}

	// 트랜잭션 시작
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 유틸리티 카드일 때
	if strings.Compare(pMafCrdInfoSave.NftCrdDvCd, "NF00100004") == 0 {

		var nowMontYn string
		dbNftCrdInfo := db.Select("utlty_crd_mont_yn").Table("nft_crd").Where("nft_crd_no = ?", pMafCrdInfoSave.NftCrdNo).Limit(1).Find(&nowMontYn)
		if err := dbNftCrdInfo.Error; err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdInfoSaveReqJob->dbNftCrdInfo.Find", err.Error())
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400001)
			return false, bcnmafiamngcommon.ME000400001, bcnmafiamngcommon.ME000400001Msg
		}

		montYn := strings.ToUpper(pMafCrdInfoSave.UtltyCrdMontYn)

		// 현재 카드의 장착상태와 요청으로 들어온 장착상태가 다를 때
		if strings.Compare(montYn, nowMontYn) != 0 {
			switch montYn {
			case "Y":
				nftCrd.UtltyCrdIstdt = sql.NullTime{Time: srvrTime, Valid: true}
			case "N":
				nftCrd.UtltyCrdMontReledt = sql.NullTime{Time: srvrTime, Valid: true}
			default:
			}

			nftCrd.UtltyCrdMontYn = montYn
		}
	} else {
		// 카드등급코드 변동여부 확인
		// 카드 등급코드 변동이 생기면 스마트컨트랙트에 등급변경 함수를 호출해야함
		if strings.Compare(nftCrdInfo.NftCrdGrdCd, pMafCrdInfoSave.NftCrdGrdCd) != 0 {
			// 스마트컨트랙트 정보 가져옴
			var smctrtInfo dbmlmafianft.SmctrtInfo
			dbSmctrtInfo := db.Table("smctrt_info").Where("smctrt_reg_id = ? AND smctrt_st_cd = 'BC00400001' AND blkchn_dv_cd = ?", nftCrdInfo.SmctrtRegId, nftCrdInfo.BlkchnDvCd).Order("regdt DESC").Take(&smctrtInfo)
			if err := dbSmctrtInfo.Error; err != nil {
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdInfoSaveReqJob->dbSmctrtInfo.Take", err.Error())
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400012)
				return false, bcnmafiamngcommon.ME000400012, bcnmafiamngcommon.ME000400012Msg
			}

			// 플랫폼에서 사용하는 업무지갑을 모두 가져옴
			var bizWlt dbmlmafiacommon.BizWlt
			dbBizWlt := db.Table("biz_wlt").Where("biz_wlt_reg_id = ?", nftCrdInfo.BizWltRegId).Order("regdt").Take(&bizWlt)
			if err := dbBizWlt.Error; err != nil {
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdInfoSaveReqJob->dbBizWlt.Take")
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400012, err.Error())
				return false, bcnmafiamngcommon.ME000400012, bcnmafiamngcommon.ME000400012Msg
			}

			bizWltAddr := "0x" + bizWlt.WltAddr

			// 업무지갑으로 트랜잭션을 만들기 위한 준비
			var cardGrade uint8
			switch pMafCrdInfoSave.NftCrdGrdCd {
			case "NF00200002":
				cardGrade = 1 // S등급 카드
			case "NF00200011":
				cardGrade = 2 // A등급 카드
			case "NF00200021":
				cardGrade = 3 // Music
			case "NF00200022":
				cardGrade = 4 // Art
			case "NF00200023":
				cardGrade = 5 // Fashion
			case "NF00200024":
				cardGrade = 6 // Influence
			case "NF00200031":
				cardGrade = 1 // 부스트 카드
			case "NF00200032":
				cardGrade = 2 // 업그레이드 카드
			case "NF00200033":
				cardGrade = 3 // 재조합 카드
			case "NF00200041":
				cardGrade = 1 // 콘실리에르 카드
			case "NF00200042":
				cardGrade = 2 // 회계사 카드
			case "NF00200043":
				cardGrade = 3 // 마담 카드
			case "NF00200044":
				cardGrade = 4 // 스파이 카드
			}

			keyPath := filepath.Join(nftCrdInfo.BlkchnDvCd, bizWltAddr, bizWltAddr+".json")
			password, errMsg := klaytnsdkutility.GetPassword(bizWlt.WltPsw, bcnmafiacommon.Wk)
			if strings.Compare(errMsg, "") != 0 {
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdInfoSaveReqJob->GetPassword")
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400012, errMsg)
				return false, bcnmafiamngcommon.ME000400012, bcnmafiamngcommon.ME000400012Msg
			}

			execTxInfo := klaytnsdkbmlcommon.ExecTxInfo{
				Account:      bizWltAddr,
				To:           smctrtInfo.SmctrtAddr,
				FuncName:     "lockGrade",
				Path:         keyPath,
				ContractType: smctrtInfo.SmctrtCd,
				Bucket:       bcnmafiacommon.MafiaBucketBwKeyFile,
				Password:     password,
			}

			// 컨트랙트에 변경될 카드 등급 반영
			txInfo, errMsg := klaytnsdkservice.ExecTx(execTxInfo, client, big.NewInt(nftCrdInfo.NftTknId), cardGrade)
			if strings.Compare(errMsg, "") != 0 {
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdInfoSaveReqJob->ExecTx", "execTxInfo", execTxInfo, "id", nftCrdInfo.NftTknId, "grade", cardGrade)
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400012, errMsg)
				return false, bcnmafiamngcommon.ME000400012, bcnmafiamngcommon.ME000400012Msg
			}
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogInfo, "MafCrdInfoSaveReqJob->txInfo", "transaction hash", txInfo.Hash.String())

			// // 트랜잭션 상태 확인
			// var (
			// 	txStatus string
			// 	receipt  *klaytnsdkbmlcommon.ReceiptNew
			// 	err      error
			// )

			// for i := 0; i < 3; i++ {
			// 	time.Sleep(1 * time.Second)

			// 	if klaytnsdkservice.CheckTxHash(txInfo, client) {
			// 		receipt, err = klaytnsdkservice.GetTransactionReceiptNew(txInfo.Hash)
			// 		txStatus = klaytnsdkservice.CheckReceiptStatus(txInfo.Hash.String(), receipt, err)

			// 		// 성공 혹은 실패일 때는 루프 탈출
			// 		if strings.Compare(txStatus, bcnmafiacommon.TxStatusP) != 0 {
			// 			break
			// 		}
			// 	}
			// }

			// switch txStatus {
			// case bcnmafiacommon.TxStatusP:
			// 	// pending일 때 처리
			// 	hashString := txInfo.Hash.Hex()
			// 	utility.PrintLog(nil,  bcncommon.SystemLogInfo, "MafCrdInfoSaveReqJob-->pending job", hashString+" is pending")

			// 	rClient := utility.RedisInit()
			// 	defer rClient.Close()

			// 	if err := rClient.SetKey("K"+hashString, nftCrdInfo.NftCrdRegId, 0); err != nil {
			// 		utility.PrintLog(nil,  bcncommon.SystemLogError, "MafCrdInfoSaveReqJob-->SetKey", "transaction '"+hashString+"' setKey error")
			// 		utility.PrintLog(nil,  bcncommon.SystemLogError, "MafCrdInfoSaveReqJob-->SetKey", err.Error())
			// 	}
			// case bcnmafiacommon.TxStatusS:
			// 	// 성공일 때 처리

			// case bcnmafiacommon.TxStatusF:
			// 	// 실패일 때 처리
			// 	utility.PrintLog(nil,  bcncommon.SystemLogError, "MafCrdInfoSaveReqJob->burn failed")
			// 	utility.PrintLog(nil,  bcncommon.SystemLogError, bcnmafiamngcommon.ME000400012, txStatus)
			// 	return false, bcnmafiamngcommon.ME000400012, bcnmafiamngcommon.ME000400012Msg
			// }

			// 업무지갑 밸런스 가져옴
			balance, err := client.GetBalance(context.TODO(), bizWltAddr, nil)
			if err != nil {
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdInfoSaveReqJob-->GetBalance", "biz_wlt_addr", bizWltAddr)
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400012, err.Error())
				return false, bcnmafiamngcommon.ME000400012, bcnmafiamngcommon.ME000400012Msg
			}

			var coinTknBalance string

			balanceStr := balance.String()
			if strings.Compare(balanceStr, "0") == 0 {
				coinTknBalance = "0.0"
			} else {
				base := balanceStr[:len(balanceStr)-18]
				back := balanceStr[len(base):]

				coinTknBalance = base + "." + back
			}

			// 체인상 실제 보유 밸런스
			holdBalance, err := decimal.NewFromString(coinTknBalance)
			if err != nil {
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdInfoSaveReqJob-->NewFromString", "balance", coinTknBalance)
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400012, err.Error())
				return false, bcnmafiamngcommon.ME000400012, bcnmafiamngcommon.ME000400012Msg
			}

			// 업무 지갑에 보유코인수량 변경 반영
			dbBizWltUpdateTransfer := tx.Table("biz_wlt").Where("biz_wlt_reg_id = ? AND blkchn_dv_cd = ?", bizWlt.BizWltRegId, bcnmafiacommon.ChainKlaytn).UpdateColumns(map[string]interface{}{
				"hold_coin_qnt": holdBalance,
				"moddt":         srvrTime,
				"modifr":        pAdminInfo.AdmnNm,
			})

			if err := dbBizWltUpdateTransfer.Error; err != nil {
				tx.Rollback()
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdInfoSaveReqJob-->dbBizWltUpdateTransfer UpdateColumns", "biz_wlt_reg_id", bizWlt.BizWltRegId, "hold_coin_qnt", holdBalance.String())
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400012, err.Error())
				return false, bcnmafiamngcommon.ME000400012, bcnmafiamngcommon.ME000400012Msg
			}
		}
	}

	// 카드이미지 정보 조회
	var nowLogicPath string
	dbNftCrdImgInfo := db.Select("img_logic_path").Table("nft_crd_img").Where("nft_crd_reg_id = ?", nftCrdInfo.NftCrdRegId).Take(&nowLogicPath)
	if err := dbNftCrdImgInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdInfoSaveReqJob->dbNftCrdImgInfo.Row.Scan", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400005)
		return false, bcnmafiamngcommon.ME000400005, bcnmafiamngcommon.ME000400005Msg
	}

	// 카드정보 업데이트
	dbNftCrdUpdates := tx.Table("nft_crd").Where("nft_crd_reg_id = ?", nftCrdInfo.NftCrdRegId).Updates(nftCrd)
	if err := dbNftCrdUpdates.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdInfoSaveReqJob->dbNftCrdImgUpdates.Updates", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400012)
		return false, bcnmafiamngcommon.ME000400012, bcnmafiamngcommon.ME000400012Msg
	}

	// 이미지정보에 변동사항이 있을 때만 업데이트
	if strings.Compare(pMafCrdInfoSave.NftCrdImgUrl, nowLogicPath) != 0 {
		// 카드이미지 정보 업데이트
		dbNftCrdImgUpdates := tx.Table("nft_crd_img").Where("nft_crd_reg_id = ?", nftCrdInfo.NftCrdRegId).Updates(map[string]interface{}{"img_logic_path": pMafCrdInfoSave.NftCrdImgUrl, "moddt": srvrTime, "modifr": pAdminInfo.AdmnNm})
		if err := dbNftCrdImgUpdates.Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdInfoSaveReqJob->dbNftCrdImgUpdates.Updates", err.Error())
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400012)
			return false, bcnmafiamngcommon.ME000400012, bcnmafiamngcommon.ME000400012Msg
		}
	}

	// 트랜잭션 COMMIT or 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMingReqJob->Commit Error")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400012, txErr.Error())
		return false, bcnmafiamngcommon.ME000400012, bcnmafiamngcommon.ME000400012Msg
	}

	return true, "", ""
}

// MafCrdDelReqJob : 마피아 카드 삭제 요청 작업
// @Summary : 마피아 카드를 삭제한다.
// @Description :
// @Param db *gorm.DB, pMafCrdDel *bmlmafiamngnft.MafCrdDel
// @Return bool, string, string, string
func MafCrdDelReqJob(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pMafCrdDel *bmlmafiamngnft.MafCrdDel, pAdminInfo bmlmafiamnglgn.AdmnInfo, client web3.Client) (bool, string, string) {

	// 기존에 저장되어있던 카드 정보 조회
	var nftCrdInfo dbmlmafianft.NftCrd
	dbNftCrdInfo := db.Select("nft_crd_reg_id, nft_crd_dv_cd, smctrt_reg_id, biz_wlt_reg_id, blkchn_dv_cd, nft_tkn_id, cur_ownr_mmb_reg_id").Table("nft_crd").Where("nft_crd_no = ?", pMafCrdDel.NftCrdNo).Take(&nftCrdInfo)
	if err := dbNftCrdInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdDelReqJob->dbNftCrdInfo.Take", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400001)
		return false, bcnmafiamngcommon.ME000400001, bcnmafiamngcommon.ME000400001Msg
	}

	// DB 시간 조회
	srvrTime, _ := utility.GetSrvrTime(db)

	// 변경할 카드 정보
	nftCrd := dbmlmafianft.NftCrd{
		Moddt:  sql.NullTime{Time: srvrTime, Valid: true},
		Modifr: sql.NullString{String: pAdminInfo.AdmnNm, Valid: true},
	}

	// 카드 거래 정보
	crdTrscData := dbmlmafianft.NftCrdTrscInfo{
		NftTrscRegId:    utility.MakeBizID("N", 5),
		NftCrdRegId:     nftCrdInfo.NftCrdRegId,
		InoutDvCd:       "CM00600001",
		TnsfMmbRegId:    "",
		UdtkMmbRegId:    "",
		UdtkWltAddr:     "",
		Trddy:           srvrTime,
		TrscBlkchnDvCd:  nftCrdInfo.BlkchnDvCd,
		TrscCoinTknCd:   "",
		TrscCoinQnt:     decimal.Zero, // 코인혹은 토큰
		TrscCommCoinQnt: decimal.Zero, // 고정
		TrscAmt:         0,
		NftTknId:        nftCrdInfo.NftTknId,
		PchTrsnId:       "",
	}

	// 트랜잭션 시작
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	if strings.Compare(nftCrdInfo.NftCrdDvCd, "NF00100004") == 0 {
		// 카드상태 폐기로 변경
		nftCrd.NftCrdStCd = "NF00300006"
		crdTrscData.TrscCpldt = sql.NullTime{Time: srvrTime, Valid: true} // 거래완료일
	} else {
		// 스마트컨트랙트 정보 가져옴
		var smctrtInfo dbmlmafianft.SmctrtInfo
		dbSmctrtInfo := db.Table("smctrt_info").Where("smctrt_reg_id = ? AND smctrt_st_cd = 'BC00400001' AND blkchn_dv_cd = ?", nftCrdInfo.SmctrtRegId, nftCrdInfo.BlkchnDvCd).Order("regdt DESC").Take(&smctrtInfo)
		if err := dbSmctrtInfo.Error; err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdDelReqJob->dbSmctrtInfo.Take", err.Error())
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400014)
			return false, bcnmafiamngcommon.ME000400014, bcnmafiamngcommon.ME000400014Msg
		}

		// 플랫폼에서 사용하는 업무지갑을 모두 가져옴
		var bizWlt dbmlmafiacommon.BizWlt
		dbBizWlt := db.Table("biz_wlt").Where("biz_wlt_reg_id = ?", nftCrdInfo.BizWltRegId).Order("regdt").Take(&bizWlt)
		if err := dbBizWlt.Error; err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdDelReqJob->dbBizWlt.Take")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400014, err.Error())
			return false, bcnmafiamngcommon.ME000400014, bcnmafiamngcommon.ME000400014Msg
		}

		bizWltAddr := "0x" + bizWlt.WltAddr
		crdTrscData.TnsfWltAddr = bizWlt.WltAddr

		keyPath := filepath.Join(nftCrdInfo.BlkchnDvCd, bizWltAddr, bizWltAddr+".json")
		password, errMsg := klaytnsdkutility.GetPassword(bizWlt.WltPsw, bcnmafiacommon.Wk)
		if strings.Compare(errMsg, "") != 0 {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdDelReqJob->GetPassword")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400014, errMsg)
			return false, bcnmafiamngcommon.ME000400014, bcnmafiamngcommon.ME000400014Msg
		}

		execTxInfo := klaytnsdkbmlcommon.ExecTxInfo{
			Account:      bizWltAddr,
			To:           smctrtInfo.SmctrtAddr,
			FuncName:     "burn",
			Path:         keyPath,
			ContractType: smctrtInfo.SmctrtCd,
			Bucket:       bcnmafiacommon.MafiaBucketBwKeyFile,
			Password:     password,
		}

		// 업무지갑 계정으로 버닝
		txInfo, errMsg := klaytnsdkservice.ExecTx(execTxInfo, client, common.HexToAddress(bizWltAddr), big.NewInt(nftCrdInfo.NftTknId), big.NewInt(1))
		if strings.Compare(errMsg, "") != 0 {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdDelReqJob->ExecTx", "execTxInfo", execTxInfo, "from", bizWltAddr, "id", nftCrdInfo.NftTknId)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400014, errMsg)
			return false, bcnmafiamngcommon.ME000400014, bcnmafiamngcommon.ME000400014Msg
		}
		crdTrscData.PchTrsnId = txInfo.Hash.String()[2:]

		var (
			txStatus = bcnmafiacommon.TxStatusP
			receipt  *klaytnsdkbmlcommon.ReceiptNew
			err      error
		)

		for i := 0; i < 3; i++ {
			time.Sleep(1 * time.Second)

			isChecked, _ := klaytnsdkservice.CheckTxHash(txInfo, client)
			if isChecked {
				receipt, err = klaytnsdkservice.GetTransactionReceiptNew(txInfo.Hash)
				txStatus = klaytnsdkservice.CheckReceiptStatus(txInfo.Hash.String(), receipt, err)

				// 성공 혹은 실패일 때는 루프 탈출
				if strings.Compare(txStatus, bcnmafiacommon.TxStatusP) != 0 {
					break
				}
			}
		}

		switch txStatus {
		case bcnmafiacommon.TxStatusP:
			// pending일 때 처리
			nftCrd.NftCrdStCd = "NF00300013"       // 카드상태 폐기중으로 변경
			crdTrscData.NftTrscStCd = "NF00700010" // 거래상태 폐기중
			hashString := txInfo.Hash.Hex()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogInfo, "MafCrdDelReqJob-->pending job", hashString+" is pending")

			rClient := utility.RedisInit()
			defer rClient.Close()

			redisValue := klaytnsdkbmlcommon.ValuesForBatch{
				NftCrdRegId: nftCrdInfo.NftCrdRegId,
				Function:    "burn",
			}
			if err := rClient.SetKey("K"+hashString, redisValue, 0); err != nil {
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdDelReqJob-->SetKey", "transaction '"+hashString+"' setKey error")
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdDelReqJob-->SetKey", err.Error())
			}
		case bcnmafiacommon.TxStatusS:
			// 성공일 때 처리
			nftCrd.NftCrdStCd = "NF00300006"       // 카드상태 폐기로 변경
			crdTrscData.NftTrscStCd = "NF00700009" // 거래상태 폐기완료

			// 카드 거래 정보 테이블에 실제사용된 수수료 입력
			realTxFee := klaytnsdkutility.GetTxFee(int64(receipt.GasUsed), int64(receipt.EffectiveGasPrice))
			trscCommCoinQnt, err := decimal.NewFromString(realTxFee)
			if err != nil {
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdDelReqJob-->NewFromString", "gasUsed", receipt.GasUsed, "effectiveGasPrice", receipt.EffectiveGasPrice)
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400014, err.Error())
				return false, bcnmafiamngcommon.ME000400014, bcnmafiamngcommon.ME000400014Msg
			}

			crdTrscData.TrscCommCoinQnt = trscCommCoinQnt
			crdTrscData.TrscCpldt = sql.NullTime{Time: srvrTime, Valid: true} // 거래완료일

		case bcnmafiacommon.TxStatusF:
			// 실패일 때 처리
			nftCrd.NftCrdStCd = "NF00300014"       // 카드상태 폐기실패로 변경
			crdTrscData.NftTrscStCd = "NF00700011" // 거래상태 폐기실패
			// utility.PrintLog(nil,  bcncommon.SystemLogError, "MafCrdDelReqJob->burn failed")
			// utility.PrintLog(nil,  bcncommon.SystemLogError, bcnmafiamngcommon.ME000400014, txStatus)
			// return false, bcnmafiamngcommon.ME000400014, bcnmafiamngcommon.ME000400014Msg
		}

		// 업무지갑 밸런스 가져옴
		balance, err := client.GetBalance(context.TODO(), bizWltAddr, nil)
		if err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdDelReqJob-->GetBalance", "biz_wlt_addr", bizWltAddr)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400014, err.Error())
			return false, bcnmafiamngcommon.ME000400014, bcnmafiamngcommon.ME000400014Msg
		}

		var coinTknBalance string

		balanceStr := balance.String()
		if strings.Compare(balanceStr, "0") == 0 {
			coinTknBalance = "0.0"
		} else {
			base := balanceStr[:len(balanceStr)-18]
			back := balanceStr[len(base):]

			coinTknBalance = base + "." + back
		}

		// 체인상 실제 보유 밸런스
		holdBalance, err := decimal.NewFromString(coinTknBalance)
		if err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdDelReqJob-->NewFromString", "balance", coinTknBalance)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400014, err.Error())
			return false, bcnmafiamngcommon.ME000400014, bcnmafiamngcommon.ME000400014Msg
		}

		// 업무 지갑에 보유코인수량 변경 반영
		dbBizWltUpdateTransfer := tx.Table("biz_wlt").Where("biz_wlt_reg_id = ? AND blkchn_dv_cd = ?", bizWlt.BizWltRegId, bcnmafiacommon.ChainKlaytn).UpdateColumns(map[string]interface{}{
			"hold_coin_qnt": holdBalance,
			"moddt":         srvrTime,
			"modifr":        pAdminInfo.AdmnNm,
		})

		if err := dbBizWltUpdateTransfer.Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdDelReqJob-->dbBizWltUpdateTransfer UpdateColumns", "biz_wlt_reg_id", bizWlt.BizWltRegId, "hold_coin_qnt", holdBalance.String())
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400014, err.Error())
			return false, bcnmafiamngcommon.ME000400014, bcnmafiamngcommon.ME000400014Msg
		}
	}

	// NFT 카드 거래 정보 테이블에 거래남김
	if crdTrscErr := tx.Create(&crdTrscData).Error; crdTrscErr != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdDelReqJob-->Create")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400014, crdTrscErr.Error())
		return false, bcnmafiamngcommon.ME000400014, bcnmafiamngcommon.ME000400014Msg
	}

	// 카드상태 업데이트
	dbNftCrdUpdates := tx.Table("nft_crd").Where("nft_crd_reg_id = ?", nftCrdInfo.NftCrdRegId).Updates(nftCrd)
	if err := dbNftCrdUpdates.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdDelReqJob->dbNftCrdUpdates.Updates", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400014)
		return false, bcnmafiamngcommon.ME000400014, bcnmafiamngcommon.ME000400014Msg
	} else if dbNftCrdUpdates.RowsAffected == 0 {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdDelReqJob->dbNftCrdUpdates.Updates result", dbNftCrdUpdates.RowsAffected)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400014)
		return false, bcnmafiamngcommon.ME000400014, bcnmafiamngcommon.ME000400014Msg
	}

	// 트랜잭션 COMMIT or 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdDelReqJob->Commit Error")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400014, txErr.Error())
		return false, bcnmafiamngcommon.ME000400014, bcnmafiamngcommon.ME000400014Msg
	}

	return true, "", ""
}

// MafCrdTrscListInqReqInfo : 마피아 카드 거래 목록 조회 요청 정보
// @Summary : 마피아 카드 거래 목록을 가져온다.
// @Description :
// @Param db *gorm.DB, pMafCrdTrscListInq *bmlmafiamngnft.MafCrdTrscListInq
// @Return bool, string, string, string, bmlmafiamngnft.MafCrdTrscListInqReply
func MafCrdTrscListInqReqInfo(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pMafCrdTrscListInq *bmlmafiamngnft.MafCrdTrscListInq) (bool, string, string, bmlmafiamngnft.MafCrdTrscListInqReply) {
	var ret bmlmafiamngnft.MafCrdTrscListInqReply

	dbCrdTrscInfo := db.Select(`
		DATE_FORMAT(ncti.trddy, '%Y.%m.%d %T') as trddy,
		IFNULL((SELECT com_cd_nm FROM com_cd_info WHERE com_cd = ncti.nft_trsc_st_cd), "") as trsc_st_nm,
		(SELECT nick FROM mmb_info WHERE mmb_reg_id = ncti.tnsf_mmb_reg_id) as tnsf_mmb_nick,
		(SELECT nick FROM mmb_info WHERE mmb_reg_id = ncti.udtk_mmb_reg_id) as udtk_mmb_nick,
		ncti.trsc_coin_qnt,
		ncti.trsc_comm_coin_qnt,
		ncti.nft_tkn_id,
		ncti.pch_trsn_id as trsn_id
		`)
	dbCrdTrscInfo = dbCrdTrscInfo.Table("nft_crd_trsc_info ncti")
	dbCrdTrscInfo = dbCrdTrscInfo.Joins("JOIN nft_crd nc ON nc.nft_crd_reg_id = ncti.nft_crd_reg_id")
	dbCrdTrscInfo = dbCrdTrscInfo.Where("nc.nft_crd_no = ? AND ncti.trddy BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)", pMafCrdTrscListInq.NftCrdNo, pMafCrdTrscListInq.TrscTrmStrdt, pMafCrdTrscListInq.TrscTrmEnddt)
	dbCrdTrscInfo = dbCrdTrscInfo.Order("regdt DESC")
	err, sp := new(page.SimplyPageInfo).SimplyPagination(dbCrdTrscInfo, pMafCrdTrscListInq.PageNo, pMafCrdTrscListInq.Pagerecnum, &ret.MafCrdTrscList)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdTrscListInqReqInfo-->SimplyPagination")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400015, err.Error())
		return false, bcnmafiamngcommon.ME000400015, bcnmafiamngcommon.ME000400015Msg, bmlmafiamngnft.MafCrdTrscListInqReply{}
	}

	ret.PageInfo = sp

	// null반환 방지 코드
	if ret.MafCrdTrscList == nil {
		ret.MafCrdTrscList = make([]bmlmafiamngnft.MafCrdTrsc, 0)
	}

	return true, "", "", ret
}

// MafCrdGftListInqReqInfo : 마피아 카드 선물 목록 조회 요청 정보
// @Summary : 마피아 카드 선물 목록을 가져온다.
// @Description :
// @Param db *gorm.DB, pMafCrdGftListInq *bmlmafiamngnft.MafCrdGftListInq
// @Return bool, string, string, string, bmlmafiamngnft.MafCrdTrscListInqReply
func MafCrdGftListInqReqInfo(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pMafCrdGftListInq *bmlmafiamngnft.MafCrdGftListInq) (bool, string, string, bmlmafiamngnft.MafCrdGftListInqReply) {
	var ret bmlmafiamngnft.MafCrdGftListInqReply

	dbGftTrscInfo := db.Select(`
		DATE_FORMAT(ncgti.gft_trddy, '%Y.%m.%d %T') as trddy,
		ncgti.gft_trsc_no as trsc_no,
		IFNULL((SELECT com_cd_nm FROM com_cd_info WHERE com_cd = ncgti.gft_trsc_st_cd), "") as trsc_st_nm,
		(SELECT nick FROM mmb_info WHERE mmb_reg_id = ncgti.tnsf_mmb_reg_id) as tnsf_nm,
		(SELECT nick FROM mmb_info WHERE mmb_reg_id = ncgti.udtk_mmb_reg_id) as udtk_nm
		`)
	dbGftTrscInfo = dbGftTrscInfo.Table("nft_crd_gft_trsc_info ncgti")
	dbGftTrscInfo = dbGftTrscInfo.Joins("JOIN nft_crd nc ON nc.nft_crd_reg_id = ncgti.nft_crd_reg_id")
	dbGftTrscInfo = dbGftTrscInfo.Where("nc.nft_crd_no = ? AND ncgti.gft_trddy BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)", pMafCrdGftListInq.NftCrdNo, pMafCrdGftListInq.GftTrscTrmStrdt, pMafCrdGftListInq.GftTrscTrmEnddt)
	err, sp := new(page.SimplyPageInfo).SimplyPagination(dbGftTrscInfo, pMafCrdGftListInq.PageNo, pMafCrdGftListInq.Pagerecnum, &ret.MafCrdGftList)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdGftListInqReqInfo-->SimplyPagination")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400016, err.Error())
		return false, bcnmafiamngcommon.ME000400016, bcnmafiamngcommon.ME000400016Msg, bmlmafiamngnft.MafCrdGftListInqReply{}
	}

	ret.PageInfo = sp

	// null반환 방지 코드
	if ret.MafCrdGftList == nil {
		ret.MafCrdGftList = make([]bmlmafiamngnft.MafCrdGft, 0)
	}

	return true, "", "", ret
}

// MafCrdStkListInqReqInfo : 마피아 카드 스테이킹 목록 조회 요청 정보
// @Summary : 마피아 카드 스테이킹 목록을 가져온다.
// @Description :
// @Param db *gorm.DB, pMafCrdStkListInq *bmlmafiamngnft.MafCrdStkListInq
// @Return bool, string, string, string, bmlmafiamngnft.MafCrdStkListInqReply
func MafCrdStkListInqReqInfo(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pMafCrdStkListInq *bmlmafiamngnft.MafCrdStkListInq) (bool, string, string, bmlmafiamngnft.MafCrdStkListInqReply) {
	var ret bmlmafiamngnft.MafCrdStkListInqReply

	dbStkHistInfo := db.Select(`
		DATE_FORMAT(mncsh.stk_regdt, '%Y.%m.%d %T') as stk_regdt,
		DATE_FORMAT(mncsh.stk_reledt, '%Y.%m.%d %T') as stk_reledt,
		IFNULL((SELECT com_cd_nm FROM com_cd_info WHERE com_cd = mncsh.nft_crd_stk_st_cd), "") as stk_st_nm
		(SELECT mmb_no FROM mmb_info WHERE mmb_reg_id = mncsh.mmb_reg_id) as mmb_no,
		(SELECT nick FROM mmb_info WHERE mmb_reg_id = mncsh.mmb_reg_id) as nick,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = (SELECT mmb_st_cd FROM mmb_info WHERE mmb_reg_id = mncsh.mmb_reg_id)) as mmb_st_nm
		`)
	dbStkHistInfo = dbStkHistInfo.Table("mmb_nft_crd_stk_hist mncsh")
	dbStkHistInfo = dbStkHistInfo.Joins("JOIN nft_crd nc ON nc.nft_crd_reg_id = mncsh.nft_crd_reg_id")
	dbStkHistInfo = dbStkHistInfo.Where("nc.nft_crd_no = ?", pMafCrdStkListInq.NftCrdNo)

	switch pMafCrdStkListInq.StkHistTrmSrchDvCd {
	case "NF01000001":
		dbStkHistInfo = dbStkHistInfo.Where("mncsh.stk_regdt BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)", pMafCrdStkListInq.StkHistSrchTrmStrdt, pMafCrdStkListInq.StkHistSrchTrmEnddt).Order("mncsh.stk_regdt DESC")
	case "NF01000002":
		dbStkHistInfo = dbStkHistInfo.Where("mncsh.stk_reledt BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)", pMafCrdStkListInq.StkHistSrchTrmStrdt, pMafCrdStkListInq.StkHistSrchTrmEnddt).Order("mncsh.stk_reledt DESC")
	default:
		// 스테이킹이력기간검색구분코드 에러
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdStkListInqReqInfo-->StkHistTrmSrchDvCd error", pMafCrdStkListInq.StkHistTrmSrchDvCd)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400018)
		return false, bcnmafiamngcommon.ME000400018, bcnmafiamngcommon.ME000400018Msg, bmlmafiamngnft.MafCrdStkListInqReply{}
	}
	err, sp := new(page.SimplyPageInfo).SimplyPagination(dbStkHistInfo, pMafCrdStkListInq.PageNo, pMafCrdStkListInq.Pagerecnum, &ret.StkList)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdStkListInqReqInfo-->SimplyPagination")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400017)
		return false, bcnmafiamngcommon.ME000400017, bcnmafiamngcommon.ME000400017Msg, bmlmafiamngnft.MafCrdStkListInqReply{}
	}

	ret.PageInfo = sp

	// null반환 방지 코드
	if ret.StkList == nil {
		ret.StkList = make([]bmlmafiamngnft.Stk, 0)
	}

	return true, "", "", ret
}

// MafCrdStkRwrdListInqReqInfo : 마피아 카드 스테이킹 보상 목록 조회 요청 정보
// @Summary : 마피아 카드 스테이킹 보상 목록을 가져온다.
// @Description :
// @Param db *gorm.DB, pMafCrdStkRwrdListInq *bmlmafiamngnft.MafCrdStkRwrdListInq
// @Return bool, string, string, string, bmlmafiamngnft.MafCrdStkRwrdListInqReply
func MafCrdStkRwrdListInqReqInfo(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pMafCrdStkRwrdListInq *bmlmafiamngnft.MafCrdStkRwrdListInq) (bool, string, string, bmlmafiamngnft.MafCrdStkRwrdListInqReply) {
	var ret bmlmafiamngnft.MafCrdStkRwrdListInqReply

	dbStkRwrdInfo := db.Select(`
		DATE_FORMAT(mncsr.paym_cpldt, '%Y.%m.%d %T') as stk_rwrddt,
		(SELECT mmb_no FROM mmb_info WHERE mmb_reg_id = mncsr.mmb_reg_id) as mmb_no,
		(SELECT nick FROM mmb_info WHERE mmb_reg_id = mncsr.mmb_reg_id) as nick,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = (SELECT mmb_st_cd FROM mmb_info WHERE mmb_reg_id = mncsr.mmb_reg_id)) as mmb_st_nm,
		mncsr.rwrd_coin_qnt as rwrd_qnt
		`)
	dbStkRwrdInfo = dbStkRwrdInfo.Table("mmb_nft_crd_stk_rwrd mncsr")
	dbStkRwrdInfo = dbStkRwrdInfo.Joins("JOIN nft_crd nc ON nc.nft_crd_reg_id = mncsr.nft_crd_reg_id")
	dbStkRwrdInfo = dbStkRwrdInfo.Where("nc.nft_crd_no = ? AND mncsr.paym_cpldt BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)", pMafCrdStkRwrdListInq.NftCrdNo, pMafCrdStkRwrdListInq.StkRwrdSrchStrdt, pMafCrdStkRwrdListInq.StkRwrdSrchEnddt)
	dbStkRwrdInfo = dbStkRwrdInfo.Order("mncsr.paym_cpldt DESC")
	err, sp := new(page.SimplyPageInfo).SimplyPagination(dbStkRwrdInfo, pMafCrdStkRwrdListInq.PageNo, pMafCrdStkRwrdListInq.Pagerecnum, &ret.StkRwrdList)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdStkRwrdListInqReqInfo-->SimplyPagination", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400019)
		return false, bcnmafiamngcommon.ME000400019, bcnmafiamngcommon.ME000400019Msg, bmlmafiamngnft.MafCrdStkRwrdListInqReply{}
	}

	ret.PageInfo = sp

	// null반환 방지 코드
	if ret.StkRwrdList == nil {
		ret.StkRwrdList = make([]bmlmafiamngnft.StkRwrd, 0)
	}

	return true, "", "", ret
}

// CartNftListInqReqJob : 카르텔 NFT 목록 조회 요청 작업
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pCartNftListInq *bmlmafiamngnft.CartNftListInq
// @Return bool, string, string, bmlmafiamngnft.CartNftListInqReply
func CartNftListInqReqJob(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pCartNftListInq *bmlmafiamngnft.CartNftListInq) (bool, string, string, bmlmafiamngnft.CartNftListInqReply) {
	var ret bmlmafiamngnft.CartNftListInqReply

	dbCartNftInfo := db.Select(`
		c.cart_nm,
		cn.blkchn_dv_cd,
		cc1.com_cd_nm as blkchn_dv_nm,
		cn.cart_nft_no,
		cn.cart_nft_nm,
		cnk.nft_kind_nm as cart_nft_kind_nm,
		cnc.nft_ctgr_nm as cart_nft_ctgr_nm,
		mi.nick as ownr_nm,
		cc2.com_cd_nm as cart_nft_st_nm
	`)
	dbCartNftInfo = dbCartNftInfo.Table("cart_nft cn")
	dbCartNftInfo = dbCartNftInfo.Joins("JOIN cart c ON c.cart_reg_id = cn.cart_reg_id")
	dbCartNftInfo = dbCartNftInfo.Joins("JOIN cart_nft_kind cnk ON cnk.cart_nft_kind_reg_id = cn.cart_nft_kind_reg_id")
	dbCartNftInfo = dbCartNftInfo.Joins("JOIN cart_nft_ctgr_mapp cncm ON cncm.cart_nft_reg_id = cn.cart_nft_reg_id")
	dbCartNftInfo = dbCartNftInfo.Joins("JOIN cart_nft_ctgr cnc ON cnc.cart_nft_ctgr_reg_id = cncm.cart_nft_ctgr_reg_id")
	dbCartNftInfo = dbCartNftInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'BC001' AND use_yn = 'Y') cc1 ON cc1.com_cd = cn.blkchn_dv_cd")
	dbCartNftInfo = dbCartNftInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'NF003' AND use_yn = 'Y') cc2 ON cc2.com_cd = cn.cart_nft_st_cd")
	dbCartNftInfo = dbCartNftInfo.Joins("LEFT OUTER JOIN mmb_info mi ON mi.mmb_reg_id = cn.cur_ownr_mmb_reg_id")

	// 카르텔 NFT 명 확인
	if strings.Compare(pCartNftListInq.CartNftNm, "") != 0 {
		dbCartNftInfo = dbCartNftInfo.Where("cn.cart_nft_nm LIKE ?", "%"+pCartNftListInq.CartNftNm+"%")
	}

	// 카르텔 NFT 상태 코드 확인
	if strings.Compare(pCartNftListInq.CartNftStCd, "") != 0 {
		dbCartNftInfo = dbCartNftInfo.Where("cn.cart_nft_st_cd = ?", pCartNftListInq.CartNftStCd)
	}

	// 카르텔 NFT 번호
	if strings.Compare(pCartNftListInq.CartNftNo, "") != 0 {
		dbCartNftInfo = dbCartNftInfo.Where("cn.cart_nft_no = ?", pCartNftListInq.CartNftNo)
	}

	// 카드 검색일 구분 코드에 따른 분기처리
	switch pCartNftListInq.CartNftSrcdyDvCd {
	case "NF01100001":
		dbCartNftInfo = dbCartNftInfo.Where("cn.regdt BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)", pCartNftListInq.CartNftSrchStrdt, pCartNftListInq.CartNftSrchEnddt).Order("cn.regdt DESC")
	case "NF01100002":
		dbCartNftInfo = dbCartNftInfo.Where("cn.moddt BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)", pCartNftListInq.CartNftSrchStrdt, pCartNftListInq.CartNftSrchEnddt).Order("cn.moddt DESC")
	}

	// 카르텔명 확인
	if strings.Compare(pCartNftListInq.CartNm, "") != 0 {
		dbCartNftInfo = dbCartNftInfo.Where("c.cart_nm = ?", pCartNftListInq.CartNm)
	}

	// NFT 종류 종류 확인
	if strings.Compare(pCartNftListInq.NftKindNo, "") != 0 {
		dbCartNftInfo = dbCartNftInfo.Where("cnk.nft_kind_no = ?", pCartNftListInq.NftKindNo)
	}

	// NFT 카테고리 번호 확인
	if strings.Compare(pCartNftListInq.NftCtgrNo, "") != 0 {
		dbCartNftInfo = dbCartNftInfo.Where("cncm.cart_nft_ctgr_reg_id = (SELECT cart_nft_ctgr_reg_id FROM cart_nft_ctgr WHERE nft_ctgr_no = ?)", pCartNftListInq.NftCtgrNo)
	}

	// 회원 번호 확인
	if strings.Compare(pCartNftListInq.MmbNo, "") != 0 {
		dbCartNftInfo = dbCartNftInfo.Where("mi.mmb_no LIKE ?", "%"+pCartNftListInq.MmbNo+"%")
	}

	// 이메일 확인
	if strings.Compare(pCartNftListInq.Eml, "") != 0 {
		dbCartNftInfo = dbCartNftInfo.Where("mi.eml LIKE ?", "%"+pCartNftListInq.Eml+"%")
	}

	// 휴대폰 번호 확인
	if strings.Compare(pCartNftListInq.CphoneNo, "") != 0 {
		dbCartNftInfo = dbCartNftInfo.Where("mi.cphone_no LIKE ?", "%"+pCartNftListInq.CphoneNo+"%")
	}

	// 닉네임 확인
	if strings.Compare(pCartNftListInq.Nick, "") != 0 {
		dbCartNftInfo = dbCartNftInfo.Where("mi.nick LIKE ?", "%"+pCartNftListInq.Nick+"%")
	}

	err, sp := new(page.SimplyPageInfo).SimplyPagination(dbCartNftInfo, pCartNftListInq.PageNo, pCartNftListInq.Pagerecnum, &ret.CartNftList)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftListInqReqJob-->SimplyPagination")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400001, err.Error())
		return false, bcnmafiamngcommon.ME000400001, bcnmafiamngcommon.ME000400001Msg, bmlmafiamngnft.CartNftListInqReply{}
	}

	ret.PageInfo = sp

	// null반환 방지 코드
	if ret.CartNftList == nil {
		ret.CartNftList = make([]bmlmafiamngnft.CartNftList, 0)
	}

	return true, "", "", ret
}

// CartNftDtlsInfoInqReqJob : 카르텔 NFT 상세 정보 조회 요청 작업
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pCartNftDtlsInfoInq *bmlmafiamngnft.CartNftDtlsInfoInq
// @Return bool, string, string, bmlmafiamngnft.CartNftDtlsInfoInqReply
func CartNftDtlsInfoInqReqJob(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pCartNftDtlsInfoInq *bmlmafiamngnft.CartNftDtlsInfoInq) (bool, string, string, bmlmafiamngnft.CartNftDtlsInfoInqReply) {
	var ret bmlmafiamngnft.CartNftDtlsInfoInqReply

	dbCartNftInfo := db.Select(`
		cn.cart_nft_no,
		c.cart_nm,
		cn.cart_nft_nm,
		mi.nick as ownr_nm,
		cn.cart_nft_destn,
		IFNULL(cni.file_logic_path, "") as cart_nft_img_url,
		cnk.nft_kind_no,
		cnc.nft_ctgr_no as nft_ctgr_no,
		cn.cart_nft_st_cd,
		cn.blkchn_dv_cd,
		cc1.com_cd_nm as blkchn_dv_nm,
		si.smctrt_addr,
		bw.wlt_addr as biz_wlt_addr,
		cn.trsn_id,
		cn.nft_tkn_id,
		DATE_FORMAT(cn.regdt, '%Y.%m.%d %T') as regdt,
		DATE_FORMAT(cn.moddt, '%Y.%m.%d %T') as moddt
	`)
	dbCartNftInfo = dbCartNftInfo.Table("cart_nft cn")
	dbCartNftInfo = dbCartNftInfo.Joins("JOIN cart c ON c.cart_reg_id = cn.cart_reg_id")
	dbCartNftInfo = dbCartNftInfo.Joins("JOIN cart_nft_img cni ON cni.cart_nft_reg_id = cn.cart_nft_reg_id")
	dbCartNftInfo = dbCartNftInfo.Joins("JOIN smctrt_info si ON si.smctrt_reg_id = cn.smctrt_reg_id")
	dbCartNftInfo = dbCartNftInfo.Joins("JOIN cart_nft_kind cnk ON cnk.cart_nft_kind_reg_id = cn.cart_nft_kind_reg_id")
	dbCartNftInfo = dbCartNftInfo.Joins("LEFT OUTER JOIN cart_nft_ctgr_mapp cncm ON cncm.cart_nft_reg_id = cn.cart_nft_reg_id")
	dbCartNftInfo = dbCartNftInfo.Joins("LEFT OUTER JOIN cart_nft_ctgr cnc ON cnc.cart_nft_ctgr_reg_id = cncm.cart_nft_ctgr_reg_id")
	dbCartNftInfo = dbCartNftInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'BC001' AND use_yn = 'Y') cc1 ON cc1.com_cd = cn.blkchn_dv_cd")
	dbCartNftInfo = dbCartNftInfo.Joins("LEFT OUTER JOIN mmb_info mi ON mi.mmb_reg_id = cn.cur_ownr_mmb_reg_id")
	dbCartNftInfo = dbCartNftInfo.Joins("LEFT OUTER JOIN biz_wlt bw ON bw.biz_wlt_reg_id = cn.biz_wlt_reg_id")
	dbCartNftInfo = dbCartNftInfo.Where("cn.cart_nft_no = ?", pCartNftDtlsInfoInq.CartNftNo)
	dbCartNftInfo = dbCartNftInfo.Take(&ret)
	if err := dbCartNftInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftDtlsInfoInqReqJob-->dbCartNftInfo.Take")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400001, err.Error())
		return false, bcnmafiamngcommon.ME000400001, bcnmafiamngcommon.ME000400001Msg, bmlmafiamngnft.CartNftDtlsInfoInqReply{}
	}

	// 카르텔에서 민팅한 NFT 종류 쿼리
	dbCartKindInfo := db.Select("cnk.nft_kind_nm, cnk.nft_kind_no")
	dbCartKindInfo = dbCartKindInfo.Table("cart c")
	dbCartKindInfo = dbCartKindInfo.Joins("JOIN cart_nft_kind cnk ON cnk.cart_reg_id = c.cart_reg_id")
	dbCartKindInfo = dbCartKindInfo.Joins("JOIN cart_nft cn ON cn.cart_reg_id = c.cart_reg_id")
	dbCartKindInfo = dbCartKindInfo.Where("cn.cart_nft_no = ?", pCartNftDtlsInfoInq.CartNftNo)
	dbCartKindInfo = dbCartKindInfo.Scan(&ret.CartNftKindList)
	if err := dbCartKindInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftDtlsInfoInqReqJob-->dbCartNftInfo.Take")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400001, err.Error())
		return false, bcnmafiamngcommon.ME000400001, bcnmafiamngcommon.ME000400001Msg, bmlmafiamngnft.CartNftDtlsInfoInqReply{}
	}

	// 카르텔에서 민팅한 NFT 카테고리 쿼리
	dbCartCtrgInfo := db.Select("cnc.nft_ctgr_nm, cnc.nft_ctgr_no")
	dbCartCtrgInfo = dbCartCtrgInfo.Table("cart c")
	dbCartCtrgInfo = dbCartCtrgInfo.Joins("JOIN cart_nft_ctgr cnc ON cnc.cart_reg_id = c.cart_reg_id")
	dbCartCtrgInfo = dbCartCtrgInfo.Joins("JOIN cart_nft cn ON cn.cart_reg_id = c.cart_reg_id")
	dbCartCtrgInfo = dbCartCtrgInfo.Where("cn.cart_nft_no = ?", pCartNftDtlsInfoInq.CartNftNo)
	dbCartCtrgInfo = dbCartCtrgInfo.Scan(&ret.CartNftCtgrList)
	if err := dbCartCtrgInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftDtlsInfoInqReqJob-->dbCartNftInfo.Take")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400001, err.Error())
		return false, bcnmafiamngcommon.ME000400001, bcnmafiamngcommon.ME000400001Msg, bmlmafiamngnft.CartNftDtlsInfoInqReply{}
	}

	// NFT 상태 코드 쿼리
	dbCartNftStInfo := db.Select("com_cd as cart_nft_st_cd, com_cd_nm as cart_nft_st_nm")
	dbCartNftStInfo = dbCartNftStInfo.Table("com_cd_info")
	dbCartNftStInfo = dbCartNftStInfo.Where("com_cd_grp_id = 'NF003'")
	dbCartNftStInfo = dbCartNftStInfo.Scan(&ret.CartNftStList)
	if err := dbCartCtrgInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftDtlsInfoInqReqJob-->dbCartNftInfo.Take")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400001, err.Error())
		return false, bcnmafiamngcommon.ME000400001, bcnmafiamngcommon.ME000400001Msg, bmlmafiamngnft.CartNftDtlsInfoInqReply{}
	}

	return true, "", "", ret
}

// CartNftInfoSaveReqJob : 카르텔 NFT 정보 저장 요청 작업
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pCartNftInfoSave *bmlmafiamngnft.CartNftInfoSave
// @Return bool, string, string
func CartNftInfoSaveReqJob(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pCartNftInfoSave *bmlmafiamngnft.CartNftInfoSave) (bool, string, string) {

	type cartNftSaveInfo struct {
		CartNftRegId     string // 카르텔NFT등록아이디
		CartNftNo        string // 카르텔NFT번호
		NftKindNo        string // NFT종류번호
		CartNftCtgrRegId string // 카르텔NFT카테고리등록아이디
		NftCtgrNo        string // NFT카테고리번호
		CartNftStCd      string // 카르텔NFT상태코드
		CartNftDestn     string // 카르텔NFT설명
	}

	// 기존 카르텔 NFT 정보 조회
	var nowCartNftInfo cartNftSaveInfo
	dbCartNftInfo := db.Select(`
		cn.cart_nft_reg_id,
		cn.cart_nft_no,
		cnk.nft_kind_no,
		(SELECT cart_nft_ctgr_reg_id FROM cart_nft_ctgr cnc WHERE cnc.cart_nft_ctgr_reg_id = cncm.cart_nft_ctgr_reg_id) as cart_nft_ctgr_reg_id,
		(SELECT nft_ctgr_no FROM cart_nft_ctgr cnc WHERE cnc.cart_nft_ctgr_reg_id = cncm.cart_nft_ctgr_reg_id) as nft_ctgr_no,
		cn.cart_nft_st_cd,
		cn.cart_nft_destn
	`)
	dbCartNftInfo = dbCartNftInfo.Table("cart_nft cn")
	dbCartNftInfo = dbCartNftInfo.Joins("JOIN cart_nft_img cni ON cni.cart_nft_reg_id = cn.cart_nft_reg_id")
	dbCartNftInfo = dbCartNftInfo.Joins("JOIN cart_nft_kind cnk ON cnk.cart_nft_kind_reg_id = cn.cart_nft_kind_reg_id")
	dbCartNftInfo = dbCartNftInfo.Joins("LEFT OUTER JOIN cart_nft_ctgr_mapp cncm ON cncm.cart_nft_reg_id = cn.cart_nft_reg_id")
	dbCartNftInfo = dbCartNftInfo.Where("cn.cart_nft_no = ?", pCartNftInfoSave.CartNftNo)
	dbCartNftInfo = dbCartNftInfo.Take(&nowCartNftInfo)
	if err := dbCartNftInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftInfoSaveReqJob-->dbCartNftInfo.Take")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400001, err.Error())
		return false, bcnmafiamngcommon.ME000400001, bcnmafiamngcommon.ME000400001Msg
	}

	// DB 시간 조회
	srvrTime, _ := utility.GetSrvrTime(db)

	cartNftInfo := dbmlmafiacart.CartNft{
		CartNftDestn: pCartNftInfoSave.CartNftDestn,
		Moddt:        sql.NullTime{Valid: true, Time: srvrTime},
	}

	// 카르텔 NFT 종류 변경일 때
	if strings.Compare(nowCartNftInfo.NftKindNo, pCartNftInfoSave.NftKindNo) != 0 {
		dbKindCheck := db.Select("cart_nft_kind_reg_id")
		dbKindCheck = dbKindCheck.Table("cart_nft_kind")
		dbKindCheck = dbKindCheck.Where("nft_kind_no = ?", pCartNftInfoSave.NftKindNo)
		dbKindCheck = dbKindCheck.Take(&cartNftInfo.CartNftKindRegId)
		if err := dbKindCheck.Error; err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftInfoSaveReqJob-->dbKindCheck.Take")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400001, err.Error())
			return false, bcnmafiamngcommon.ME000400001, bcnmafiamngcommon.ME000400001Msg
		}
	}

	// 카르텔 NFT 상태 변경일 때
	if strings.Compare(nowCartNftInfo.CartNftStCd, pCartNftInfoSave.CartNftStCd) != 0 {
		dbCartNftStCheck := db.Select("com_cd")
		dbCartNftStCheck = dbCartNftStCheck.Table("com_cd_info")
		dbCartNftStCheck = dbCartNftStCheck.Where("com_cd = ? AND com_cd_grp_id = 'NF003' AND use_yn = 'Y'", pCartNftInfoSave.CartNftStCd)
		dbCartNftStCheck = dbCartNftStCheck.Take(&cartNftInfo.CartNftStCd)
		if err := dbCartNftStCheck.Error; err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftInfoSaveReqJob-->dbKindCheck.Take")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400001, err.Error())
			return false, bcnmafiamngcommon.ME000400001, bcnmafiamngcommon.ME000400001Msg
		}
	}

	// 트랜잭션 시작
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 카르텔 NFT 카테고리 변경일 때
	if strings.Compare(nowCartNftInfo.NftCtgrNo, pCartNftInfoSave.NftCtgrNo) != 0 {
		cartNftCtgrMapp := dbmlmafiacart.CartNftCtgrMapp{
			CartNftRegId: nowCartNftInfo.CartNftRegId,
			Regdt:        srvrTime,
		}

		dbCtgrCheck := db.Select("cart_nft_ctgr_reg_id")
		dbCtgrCheck = dbCtgrCheck.Table("cart_nft_ctgr")
		dbCtgrCheck = dbCtgrCheck.Where("nft_ctgr_no = ?", pCartNftInfoSave.NftCtgrNo)
		dbCtgrCheck = dbCtgrCheck.Take(&cartNftCtgrMapp.CartNftCtgrRegId)
		if err := dbCtgrCheck.Error; err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftInfoSaveReqJob-->dbKindCheck.Take")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400001, err.Error())
			return false, bcnmafiamngcommon.ME000400001, bcnmafiamngcommon.ME000400001Msg
		}

		// 기존 카테고리 맵핑데이터 삭제
		dbCtgrDelete := tx.Table("cart_nft_ctgr_mapp").Where("cart_nft_reg_id = ? AND cart_nft_ctgr_reg_id = ?", nowCartNftInfo.CartNftRegId, nowCartNftInfo.CartNftCtgrRegId).Delete(&dbmlmafiacart.CartNftCtgrMapp{})
		if err := dbCtgrDelete.Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftInfoSaveReqJob-->dbCtgrDelete.Delete")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400001, err.Error())
			return false, bcnmafiamngcommon.ME000400001, bcnmafiamngcommon.ME000400001Msg
		}

		// 새로운 맵핑데이터 생성
		if err := tx.Create(&cartNftCtgrMapp).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftInfoSaveReqJob-->dbCtgrDelete.Delete")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400001, err.Error())
			return false, bcnmafiamngcommon.ME000400001, bcnmafiamngcommon.ME000400001Msg
		}
	}

	if err := tx.Table("cart_nft").Where("cart_nft_reg_id = ?", nowCartNftInfo.CartNftRegId).Updates(&cartNftInfo).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftInfoSaveReqJob-->tx.Updates")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400001, err.Error())
		return false, bcnmafiamngcommon.ME000400001, bcnmafiamngcommon.ME000400001Msg
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftInfoSaveReqJob-->tx.Commit")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400001, err.Error())
		return false, bcnmafiamngcommon.ME000400001, bcnmafiamngcommon.ME000400001Msg
	}

	return true, "", ""
}

// CartNftTrscListInqReqJob : 카르텔 NFT 거래 목록 조회 요청 작업
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pCartNftTrscListInq *bmlmafiamngnft.CartNftTrscListInq
// @Return bool, string, string, bmlmafiamngnft.CartNftTrscListInqReply
func CartNftTrscListInqReqJob(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pCartNftTrscListInq *bmlmafiamngnft.CartNftTrscListInq) (bool, string, string, bmlmafiamngnft.CartNftTrscListInqReply) {
	var ret bmlmafiamngnft.CartNftTrscListInqReply

	dbCartNftTrscInfo := db.Select(`
		DATE_FORMAT(cnti.trddy, '%Y-%m-%d %H:%i') as trddy,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = cnti.trsc_dv_cd) as trsc_dv_nm,
		cnti.nft_trsc_st_cd,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = cnti.nft_trsc_st_cd) as nft_trsc_st_nm,
		cnti.nft_trsc_no,
		(SELECT nick FROM mmb_info WHERE mmb_reg_id = cnti.tnsf_mmb_reg_id) as tnsf_mmb_nick,
		(SELECT nick FROM mmb_info WHERE mmb_reg_id = cnti.udtk_mmb_reg_id) as udtk_mmb_nick,
		cnti.trsc_coin_qnt,
		FORMAT(cnti.trsc_amt, 0) as legt_trsc_amt
	`)
	dbCartNftTrscInfo = dbCartNftTrscInfo.Table("cart_nft_trsc_info cnti")
	dbCartNftTrscInfo = dbCartNftTrscInfo.Joins("JOIN cart_nft cn ON cn.cart_nft_reg_id = cnti.cart_nft_reg_id")
	dbCartNftTrscInfo = dbCartNftTrscInfo.Where("cn.cart_nft_no = ? AND cnti.trddy BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)", pCartNftTrscListInq.CartNftNo, pCartNftTrscListInq.NftTrscTrmStrdt, pCartNftTrscListInq.NftTrscTrmEnddt)

	// 거래 구분 코드 확인
	if strings.Compare(pCartNftTrscListInq.TrscDvCd, "") != 0 {
		dbCartNftTrscInfo = dbCartNftTrscInfo.Where("cnti.trsc_dv_cd = ?", pCartNftTrscListInq.TrscDvCd)
	}

	// NFT 거래 상태 코드 확인
	if strings.Compare(pCartNftTrscListInq.NftTrscStCd, "") != 0 {
		dbCartNftTrscInfo = dbCartNftTrscInfo.Where("cnti.nft_trsc_st_cd = ?", pCartNftTrscListInq.NftTrscStCd)
	}

	// NFT 거래 번호 확인
	if strings.Compare(pCartNftTrscListInq.NftTrscNo, "") != 0 {
		dbCartNftTrscInfo = dbCartNftTrscInfo.Where("cnti.nft_trsc_no = ?", pCartNftTrscListInq.NftTrscNo)
	}

	// 회원명 확인
	if strings.Compare(pCartNftTrscListInq.MmbNm, "") != 0 {
		dbCartNftTrscInfo = dbCartNftTrscInfo.Joins("JOIN mmb_info mi ON mi.mmb_reg_id = cnti.tnsf_mmb_reg_id OR mi.mmb_reg_id = cnti.udtk_mmb_reg_id")
		dbCartNftTrscInfo = dbCartNftTrscInfo.Where("mi.mmb_reg_id LIKE ?", "%"+pCartNftTrscListInq.MmbNm+"%")
	}

	// 지갑 주소 확인
	if strings.Compare(pCartNftTrscListInq.WltAddr, "") != 0 {
		dbCartNftTrscInfo = dbCartNftTrscInfo.Joins("JOIN mmb_wlt mw ON mw.wlt_addr = cnti.tnsf_wlt_addr OR mw.wlt_addr = cnti.udtk_wlt_addr")
		dbCartNftTrscInfo = dbCartNftTrscInfo.Where("mw.wlt_addr LIKE ?", "%"+pCartNftTrscListInq.WltAddr+"%")
	}

	err, sp := new(page.SimplyPageInfo).SimplyPagination(dbCartNftTrscInfo, pCartNftTrscListInq.PageNo, pCartNftTrscListInq.Pagerecnum, &ret.CartNftTrscList)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftTrscListInqReqJob-->SimplyPagination")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME004001001, err.Error())
		return false, bcnmafiamngcommon.ME004001001, bcnmafiamngcommon.ME004001001Msg, bmlmafiamngnft.CartNftTrscListInqReply{}
	}

	ret.PageInfo = sp

	// null반환 방지 코드
	if ret.CartNftTrscList == nil {
		ret.CartNftTrscList = make([]bmlmafiamngnft.CartNftTrsc, 0)
	}

	return true, "", "", ret
}

// CartNftTrscDtlsInfoInqReqJob : 카르텔 NFT 거래 상세 정보 조회 요청 작업
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pCartNftTrscDtlsInfoInq *bmlmafiamngnft.CartNftTrscDtlsInfoInq
// @Return bool, string, string, bmlmafiamngnft.CartNftTrscDtlsInfoInqReply
func CartNftTrscDtlsInfoInqReqJob(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pCartNftTrscDtlsInfoInq *bmlmafiamngnft.CartNftTrscDtlsInfoInq) (bool, string, string, bmlmafiamngnft.CartNftTrscDtlsInfoInqReply) {
	var ret bmlmafiamngnft.CartNftTrscDtlsInfoInqReply

	dbCartNftTrscInfo := db.Select(`
		DATE_FORMAT(cnti.trddy, '%Y-%m-%d %H:%i') as trddy,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = cnti.trsc_dv_cd) as trsc_dv_nm,
		cnti.nft_trsc_no,
		(SELECT nick FROM mmb_info WHERE mmb_reg_id = cnti.tnsf_mmb_reg_id) as tnsf_mmb_nick,
		(SELECT nick FROM mmb_info WHERE mmb_reg_id = cnti.udtk_mmb_reg_id) as udtk_mmb_nick,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = cnti.nft_pmt_typ_cd) as nft_pmt_typ_nm,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = cnti.trsc_blkchn_dv_cd) as trsc_blkchn_dv_nm,
		cnti.trsc_coin_qnt,
		cnti.trsc_comm_coin_qnt,
		cnti.pch_trsn_id,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = mlpmi.pmt_metd_dv_cd) as legt_pmt_metd_dv_nm,
		mlpmi.pmt_metd_nm as legt_pmt_metd_nm,
		cnti.trsc_amt as legt_trsc_amt,
		cnti.legt_pmt_apv_no,
		cnti.pg_trsc_no,
		DATE_FORMAT(cnti.trsc_cpldt, '%Y-%m-%d %H:%i') as trsc_cpldt,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = cnti.nft_trsc_st_cd) as nft_trsc_st_nm,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = cnti.inout_dv_cd) as inout_dv_nm,
		cnti.tnsf_wlt_addr,
		cnti.udtk_wlt_addr,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = cnti.trsc_coin_tkn_cd) as trsc_coin_tkn_nm,
		cnti.plfrm_trms_comm,
		mlpmi.pmt_metd_reg_no,
		cnti.itlm_mms_cnt as legt_itlm_mms_cnt,
		cnti.legt_trsn_no,
		cnti.pg_ordr_no
	`)
	dbCartNftTrscInfo = dbCartNftTrscInfo.Table("cart_nft_trsc_info cnti")
	dbCartNftTrscInfo = dbCartNftTrscInfo.Joins("LEFT OUTER JOIN mmb_legt_pmt_metd_info mlpmi ON mlpmi.pmt_metd_reg_id = cnti.pmt_metd_reg_id")
	dbCartNftTrscInfo = dbCartNftTrscInfo.Where("cnti.nft_trsc_no = ? AND cnti.nft_trsc_st_cd = ?", pCartNftTrscDtlsInfoInq.NftTrscNo, pCartNftTrscDtlsInfoInq.NftTrscStCd)
	dbCartNftTrscInfo = dbCartNftTrscInfo.Take(&ret)
	if err := dbCartNftTrscInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftTrscDtlsInfoInqReqJob-->dbCartNftTrscInfo.Scan")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME004001001, err.Error())
		return false, bcnmafiamngcommon.ME004001001, bcnmafiamngcommon.ME004001001Msg, bmlmafiamngnft.CartNftTrscDtlsInfoInqReply{}
	}

	return true, "", "", ret
}

// CartNftGftListInqReqJob : 카르텔 NFT 선물 목록 조회 요청 작업
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pCartNftGftListInq *bmlmafiamngnft.CartNftGftListInq
// @Return bool, string, string, ret
func CartNftGftListInqReqJob(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pCartNftGftListInq *bmlmafiamngnft.CartNftGftListInq) (bool, string, string, bmlmafiamngnft.CartNftGftListInqReply) {
	var ret bmlmafiamngnft.CartNftGftListInqReply

	dbGftTrscInfo := db.Select(`
		DATE_FORMAT(cngti.gft_trddy, '%Y-%m-%d %H:%i') as trddy,
		cngti.cart_nft_gft_trsc_no as trsc_no,
		IFNULL((SELECT com_cd_nm FROM com_cd_info WHERE com_cd = cngti.gft_trsc_st_cd), "") as st_nm,
		(SELECT nick FROM mmb_info WHERE mmb_reg_id = cngti.tnsf_mmb_reg_id) as tnsf_nm,
		(SELECT nick FROM mmb_info WHERE mmb_reg_id = cngti.udtk_mmb_reg_id) as udtk_nm
	`)
	dbGftTrscInfo = dbGftTrscInfo.Table("cart_nft_gft_trsc_info cngti")
	dbGftTrscInfo = dbGftTrscInfo.Joins("JOIN cart_nft cn ON cn.cart_nft_reg_id = cngti.cart_nft_reg_id")
	dbGftTrscInfo = dbGftTrscInfo.Where("cn.cart_nft_no = ? AND cngti.gft_trddy BETWEEN DATE(?) AND DATE_ADD(DATE(?), INTERVAL 1 DAY)", pCartNftGftListInq.CartNftNo, pCartNftGftListInq.GftTrscTrmStrdt, pCartNftGftListInq.GftTrscTrmEnddt)
	dbGftTrscInfo = dbGftTrscInfo.Order("cngti.gft_trddy DESC")
	err, sp := new(page.SimplyPageInfo).SimplyPagination(dbGftTrscInfo, pCartNftGftListInq.PageNo, pCartNftGftListInq.Pagerecnum, &ret.CartNftGftList)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftGftListInqReqJob-->SimplyPagination")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400001, err.Error())
		return false, bcnmafiamngcommon.ME000400001, bcnmafiamngcommon.ME000400001Msg, bmlmafiamngnft.CartNftGftListInqReply{}
	}

	ret.PageInfo = sp

	// null반환 방지 코드
	if ret.CartNftGftList == nil {
		ret.CartNftGftList = make([]bmlmafiamngnft.CartNftGft, 0)
	}

	return true, "", "", ret
}

// CartSalePrdListInqReqJob : 카르텔 판매 상품 목록 조회 요청 작업
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pCartSalePrdListInq *bmlmafiamngnft.CartSalePrdListInq
// @Return bool, string, string, bmlmafiamngnft.CartSalePrdListInqReply
func CartSalePrdListInqReqJob(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pCartSalePrdListInq *bmlmafiamngnft.CartSalePrdListInq) (bool, string, string, bmlmafiamngnft.CartSalePrdListInqReply) {
	var ret bmlmafiamngnft.CartSalePrdListInqReply

	dbSaleNftInfo := db.Select(`
		snc.nft_sale_no,
		c.cart_nm,
		snc.sale_nm,
		DATE_FORMAT(snc.sale_strdt, '%Y-%m-%d %H:%i') as sale_strdt,
		DATE_FORMAT(snc.sale_enddt, '%Y-%m-%d %H:%i') as sale_enddt,
		snc.mmb_sale_rsv_yn as sale_rsv_yn,
		snc.sale_qnt,
		snc.sale_cplt_qnt,
		snc.caov_qnt,
		snc.bef_caov_qnt,
		snc.bef_caov_cplt_qnt,
		snc.tot_sale_qnt
	`)
	dbSaleNftInfo = dbSaleNftInfo.Table("sale_nft_crd snc")
	dbSaleNftInfo = dbSaleNftInfo.Joins("JOIN cart c ON c.cart_reg_id = snc.cart_reg_id")
	dbSaleNftInfo = dbSaleNftInfo.Where("c.cart_nm LIKE ?", "%"+pCartSalePrdListInq.CartNm+"%")
	dbSaleNftInfo = dbSaleNftInfo.Order("snc.regdt DESC")
	err, sp := new(page.SimplyPageInfo).SimplyPagination(dbSaleNftInfo, pCartSalePrdListInq.PageNo, pCartSalePrdListInq.Pagerecnum, &ret.CartSalePrdList)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartSalePrdListInqReqJob-->SimplyPagination")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001600006, err.Error())
		return false, bcnmafiamngcommon.ME001600006, bcnmafiamngcommon.ME001600006Msg, bmlmafiamngnft.CartSalePrdListInqReply{}
	}

	ret.PageInfo = sp

	// null반환 방지 코드
	if ret.CartSalePrdList == nil {
		ret.CartSalePrdList = make([]bmlmafiamngnft.CartSalePrd, 0)
	}

	return true, "", "", ret
}

// SaleRsvMmbListInqReq : 판매 예약 회원 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngnft.SaleRsvMmbListInq
// @Return bool, string, string, bmlmafiamngnft.SaleRsvMmbListInqReply
func SaleRsvMmbListInqReq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngnft.SaleRsvMmbListInq) (bool, string, string, bmlmafiamngnft.SaleRsvMmbListInqReply) {

	var reply bmlmafiamngnft.SaleRsvMmbListInqReply

	dbMmb := db.Select(`
		mi.mmb_no AS MmbNo,
		mi.nick AS MmbNm,
		mi.cphone_no AS CphoneNo,
		mi.eml AS Eml`)
	dbMmb = dbMmb.Table("mmb_info mi")
	dbMmb = dbMmb.Where("mi.mmb_st_cd = 'MB00500005'")

	if strings.Compare(pRequest.MmbNo, "") != 0 {
		dbMmb = dbMmb.Where("mi.mmb_no LIKE ?", "%"+pRequest.MmbNo+"%")
	}

	if strings.Compare(pRequest.Nick, "") != 0 {
		dbMmb = dbMmb.Where("mi.nick LIKE ?", "%"+pRequest.Nick+"%")
	}

	if strings.Compare(pRequest.CphoneNo, "") != 0 {
		dbMmb = dbMmb.Where("mi.cphone_no LIKE ?", "%"+pRequest.CphoneNo+"%")
	}

	if strings.Compare(pRequest.Eml, "") != 0 {
		dbMmb = dbMmb.Where("mi.eml LIKE ?", "%"+pRequest.Eml+"%")
	}

	err, sp := new(page.SimplyPageInfo).SimplyPagination(dbMmb, pRequest.PageNo, pRequest.Pagerecnum, &reply.SaleRsvMmbList)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleRsvMmbListInqReq-->SimplyPagination", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001600001, err.Error())
		return false, bcnmafiamngcommon.ME001600001, bcnmafiamngcommon.ME001600001Msg, reply
	}

	reply.PageInfo = sp

	return true, "", "", reply
}

// SaleRsvMmbListRegReq : 판매 예약 회원 목록 등록
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngnft.SaleRsvMmbListReg
// @Return bool, string, string
func SaleRsvMmbListRegReq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngnft.SaleRsvMmbListReg) (bool, string, string) {

	// 판매 NFT 카드 등록 아이디 조회
	var saleNftCrdRegId string
	dbSaleNftCrdInfo := db.Select("sale_nft_crd_reg_id").Table("sale_nft_crd").Where("nft_sale_no = ?", pRequest.NftSaleNo)
	if err := dbSaleNftCrdInfo.Take(&saleNftCrdRegId).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleRsvMmbListRegReq-->Take", err.Error())
		return false, bcnmafiamngcommon.ME001600002, bcnmafiamngcommon.ME001600002Msg
	}

	// 요청정보에서 등록하고자하는 회원번호만 슬라이스로 저장하여 쿼리 IN 절에 사용
	var mmbNoList []string
	for _, saleRsvMmb := range pRequest.SaleRsvMmbList {
		mmbNoList = append(mmbNoList, saleRsvMmb.MmbNo)
	}

	var mmbRegIdList []string
	if err := db.Select("mmb_reg_id").Table("mmb_info").Where("mmb_st_cd = 'MB00500005' AND mmb_no IN ?", mmbNoList).Find(&mmbRegIdList).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001600003, err.Error())
		return false, bcnmafiamngcommon.ME001600003, bcnmafiamngcommon.ME001600003Msg
	}

	srvrTime, _ := utility.GetSrvrTime(db)

	// 판매 예약 회원으로 등록하고자 하는 회원목록 생성 후 Upsert
	var newSaleRsvMmbList []dbmlmafianft.SaleRsvMmb
	for _, mmbRegId := range mmbRegIdList {
		newSaleRsvMmbList = append(newSaleRsvMmbList, dbmlmafianft.SaleRsvMmb{
			MmbRegId:        mmbRegId,
			SaleNftCrdRegId: saleNftCrdRegId,
			Regdt:           srvrTime,
		})
	}

	if err := db.Save(&newSaleRsvMmbList).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleRsvMmbListRegReq-->Save(&newSaleRsvMmbList)", err.Error())
		return false, bcnmafiamngcommon.ME001600003, bcnmafiamngcommon.ME001600003Msg
	}

	return true, "", ""
}

// SaleRsvRegMmbListInq : 판매 예약 등록 회원 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngnft.SaleRsvMmbListInq
// @Return bool, string, string, bmlmafiamngnft.SaleRsvMmbListInqReply
func SaleRsvRegMmbListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngnft.SaleRsvRegMmbListInq) (bool, string, string, bmlmafiamngnft.SaleRsvMmbListInqReply) {
	var reply bmlmafiamngnft.SaleRsvMmbListInqReply

	dbSaleRsvRegMmb := db.Select(`
		mi.mmb_no AS MmbNo,
		mi.nick AS MmbNm,
		mi.cphone_no AS CphoneNo,
		mi.eml AS Eml`)
	dbSaleRsvRegMmb = dbSaleRsvRegMmb.Table("mmb_info mi")
	dbSaleRsvRegMmb = dbSaleRsvRegMmb.Joins("JOIN sale_rsv_mmb srm ON srm.mmb_reg_id = mi.mmb_reg_id")
	dbSaleRsvRegMmb = dbSaleRsvRegMmb.Where("mi.mmb_st_cd = 'MB00500005'")
	dbSaleRsvRegMmb = dbSaleRsvRegMmb.Where("srm.sale_nft_crd_reg_id = (SELECT sale_nft_crd_reg_id FROM sale_nft_crd WHERE nft_sale_no = ?)", pRequest.NftSaleNo)

	if strings.Compare(pRequest.MmbNo, "") != 0 {
		dbSaleRsvRegMmb = dbSaleRsvRegMmb.Where("mi.mmb_no LIKE ?", "%"+pRequest.MmbNo+"%")
	}

	if strings.Compare(pRequest.Nick, "") != 0 {
		dbSaleRsvRegMmb = dbSaleRsvRegMmb.Where("mi.nick LIKE ?", "%"+pRequest.Nick+"%")
	}

	if strings.Compare(pRequest.CphoneNo, "") != 0 {
		dbSaleRsvRegMmb = dbSaleRsvRegMmb.Where("mi.cphone_no LIKE ?", "%"+pRequest.CphoneNo+"%")
	}

	if strings.Compare(pRequest.Eml, "") != 0 {
		dbSaleRsvRegMmb = dbSaleRsvRegMmb.Where("mi.eml LIKE ?", "%"+pRequest.Eml+"%")
	}

	err, sp := new(page.SimplyPageInfo).SimplyPagination(dbSaleRsvRegMmb, pRequest.PageNo, pRequest.Pagerecnum, &reply.SaleRsvMmbList)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleRsvRegMmbListInq-->SimplyPagination", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001600004, err.Error())
		return false, bcnmafiamngcommon.ME001600004, bcnmafiamngcommon.ME001600004Msg, reply
	}

	reply.PageInfo = sp

	return true, "", "", reply
}

// SaleRsvRegMmbListDel : 판매 예약 등록 회원 목록 삭제
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngnft.SaleRsvRegMmbListDel
// @Return bool, string, string
func SaleRsvRegMmbListDel(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngnft.SaleRsvRegMmbListDel) (bool, string, string) {

	var mmbNoList []string
	for _, saleRsvMmb := range pRequest.SaleRsvRegMmbList {
		mmbNoList = append(mmbNoList, saleRsvMmb.MmbNo)
	}

	dbSaleRsvMmbDel := db.Where("sale_nft_crd_reg_id = (SELECT sale_nft_crd_reg_id FROM sale_nft_crd WHERE nft_sale_no = ?)", pRequest.NftSaleNo)
	dbSaleRsvMmbDel = dbSaleRsvMmbDel.Where("mmb_reg_id IN (SELECT mmb_reg_id FROM mmb_info WHERE mmb_no IN ?)", mmbNoList)
	if err := dbSaleRsvMmbDel.Delete(&dbmlmafianft.SaleRsvMmb{}).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001600005, err.Error())
		return false, bcnmafiamngcommon.ME001600005, bcnmafiamngcommon.ME001600005Msg
	}

	return true, "", ""
}

// SaleRsvMmbExlRegReqJob : 판매 예약 회원 엑셀 등록 요청 작업
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pSaleRsvMmbExlReg *bmlmafiamngnft.SaleRsvMmbExlReg
// @Return bool, string, string
func SaleRsvMmbExlRegReqJob(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pSaleRsvMmbExlReg *bmlmafiamngnft.SaleRsvMmbExlReg) (bool, string, string) {
	u, err := url.Parse(pSaleRsvMmbExlReg.ExlFileUrlPath)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleRsvMmbExlRegReqJob-->url.Parse")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001600007, err.Error())
		return false, bcnmafiamngcommon.ME001600007, bcnmafiamngcommon.ME001600007Msg
	}

	ok, downURL := utility.AwsS3PresingnDownLoadFile(useConfig.AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile], u.Path[1:])
	if !ok {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleRsvMmbExlRegReqJob-->utility.AwsS3PresingnDownLoadFile")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001600007)
		return false, bcnmafiamngcommon.ME001600007, bcnmafiamngcommon.ME001600007Msg
	}

	resp, err := http.Get(downURL)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleRsvMmbExlRegReqJob-->http.Get")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001600007, err.Error())
		return false, bcnmafiamngcommon.ME001600007, bcnmafiamngcommon.ME001600007Msg
	}
	defer resp.Body.Close()

	f, err := excelize.OpenReader(resp.Body)
	defer func() {
		if err := f.Close(); err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleRsvMmbExlRegReqJob-->defer func")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001600011, err.Error())
		}
	}()

	rows, err := f.Rows("data")
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleRsvMmbExlRegReqJob-->f.Rows")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001600007, err.Error())
		return false, bcnmafiamngcommon.ME001600007, bcnmafiamngcommon.ME001600007Msg
	}
	defer func() {
		if err := rows.Close(); err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleRsvMmbExlRegReqJob-->defer func")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001600011, err.Error())
		}
	}()

	var saleNftCrdRegId string
	dbSaleNftInfo := db.Select("sale_nft_crd_reg_id")
	dbSaleNftInfo = dbSaleNftInfo.Table("sale_nft_crd")
	dbSaleNftInfo = dbSaleNftInfo.Where("nft_sale_no = ?", pSaleRsvMmbExlReg.NftSaleNo)
	dbSaleNftInfo = dbSaleNftInfo.Take(&saleNftCrdRegId)
	if err := dbSaleNftInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleRsvMmbExlRegReqJob-->dbSaleNftInfo.Take")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001600008, err.Error())
		return false, bcnmafiamngcommon.ME001600008, bcnmafiamngcommon.ME001600008Msg
	}

	srvrTime, _ := utility.GetSrvrTime(db)

	var saleRsvs []dbmlmafianft.SaleRsvMmbFileUpld
	for i := 0; rows.Next(); i++ {
		row, err := rows.Columns()
		if err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleRsvMmbExlRegReqJob-->rows.Columns")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001600009, err.Error())
			return false, bcnmafiamngcommon.ME001600009, bcnmafiamngcommon.ME001600009Msg
		}

		// 행 데이터 없을 때, 첫 행일 때 skip
		if len(row) == 0 || i == 0 {
			continue
		}

		for _, wltAddr := range row {
			// coloumn(회원번호) 데이터 없을 때 skip
			if len(wltAddr) == 0 {
				continue
			}

			if strings.HasPrefix(wltAddr, "0x") {
				wltAddr = wltAddr[2:]
			}

			var mmbInfo dbmlmafiamem.MmbInfo
			dbMmbInfo := db.Select("mi.mmb_reg_id, mi.mmb_st_cd")
			dbMmbInfo = dbMmbInfo.Table("mmb_info mi")
			dbMmbInfo = dbMmbInfo.Joins("JOIN mmb_wlt mw ON mw.mmb_reg_id = mi.mmb_reg_id")
			dbMmbInfo = dbMmbInfo.Where("mw.wlt_addr = ?", wltAddr)
			dbMmbInfo = dbMmbInfo.Limit(1).Find(&mmbInfo)
			if err := dbMmbInfo.Error; err != nil {
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleRsvMmbExlRegReqJob-->dbMmbInfo.Find")
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001600007, err.Error())
				return false, bcnmafiamngcommon.ME001600007, bcnmafiamngcommon.ME001600007Msg
			}

			// 미가입 회원
			if dbMmbInfo.RowsAffected == 0 {
				saleRsvs = append(saleRsvs, dbmlmafianft.SaleRsvMmbFileUpld{
					AdmnRegId:             pAdmnInfo.AdmnRegId,
					RegSeq:                int64(i),
					SaleNftCrdRegId:       saleNftCrdRegId,
					MmbRegId:              mmbInfo.MmbRegId,
					SaleRsvMmbFileRegStCd: "NF02200002",
					Regdt:                 srvrTime,
				})
				continue
			}

			var saleRsvMmbInfo dbmlmafianft.SaleRsvMmbFileUpld
			dbSaleRsvMmbInfo := db.Table("sale_rsv_mmb")
			dbSaleRsvMmbInfo = dbSaleRsvMmbInfo.Where("mmb_reg_id = ? AND sale_nft_crd_reg_id = ?", mmbInfo.MmbRegId, saleNftCrdRegId)
			dbSaleRsvMmbInfo = dbSaleRsvMmbInfo.Limit(1).Find(&saleRsvMmbInfo)
			if err := dbSaleRsvMmbInfo.Error; err != nil {
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleRsvMmbExlRegReqJob-->dbSaleRsvMmbInfo.Find")
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001600007, err.Error())
				return false, bcnmafiamngcommon.ME001600007, bcnmafiamngcommon.ME001600007Msg
			}

			var mmbFileRegStCd string
			if dbSaleRsvMmbInfo.RowsAffected == 0 {
				// 판매 예약 등록된 데이터가 없을 때
				switch mmbInfo.MmbStCd {
				case "MB00500005":
					mmbFileRegStCd = "" // 등록 가능

				case "MB00500006":
					mmbFileRegStCd = "NF02200004" // 정지

				case "MB00500007":
					mmbFileRegStCd = "NF02200003" // 탈퇴

				case "MB00500008":
					mmbFileRegStCd = "NF02200005" // 휴면

				default:
					mmbFileRegStCd = "NF02200002" // 회원가입 진행중인 회원
				}
			} else {
				// 중복
				mmbFileRegStCd = "NF02200001"
			}

			saleRsvs = append(saleRsvs, dbmlmafianft.SaleRsvMmbFileUpld{
				AdmnRegId:             pAdmnInfo.AdmnRegId,
				RegSeq:                int64(i),
				SaleNftCrdRegId:       saleNftCrdRegId,
				MmbRegId:              mmbInfo.MmbRegId,
				SaleRsvMmbFileRegStCd: mmbFileRegStCd,
				Regdt:                 srvrTime,
			})
		}
	}

	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			db.Rollback()
		}
	}()

	// 기존 업로드 등록 되어있던 데이터 모두 삭제
	if err := tx.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(&dbmlmafianft.SaleRsvMmbFileUpld{}).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleRsvMmbExlRegReqJob-->db.Delete")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001600014)
		return false, bcnmafiamngcommon.ME001600014, bcnmafiamngcommon.ME001600014Msg
	}

	// 새로운 업로드 데이터 생성
	if err := tx.Create(saleRsvs).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleRsvMmbExlRegReqJob-->db.Create")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001600010, err.Error())
		return false, bcnmafiamngcommon.ME001600010, bcnmafiamngcommon.ME001600010Msg
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleRsvMmbExlRegReqJob-->db.Create")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001600011, err.Error())
		return false, bcnmafiamngcommon.ME001600011, bcnmafiamngcommon.ME001600011Msg
	}

	return true, "", ""
}

// SaleRsvUpldMmbListInqReqJob : 판매 예약 업로드 회원 목록 조회 요청 작업
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pSaleRsvUpldMmbListInq *bmlmafiamngnft.SaleRsvUpldMmbListInq
// @Return bool, string, string, bmlmafiamngnft.SaleRsvUpldMmbListInqReply
func SaleRsvUpldMmbListInqReqJob(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pSaleRsvUpldMmbListInq *bmlmafiamngnft.SaleRsvUpldMmbListInq) (bool, string, string, bmlmafiamngnft.SaleRsvUpldMmbListInqReply) {
	var ret bmlmafiamngnft.SaleRsvUpldMmbListInqReply

	var saleNftCrdRegId string
	dbSaleNftInfo := db.Select("sale_nft_crd_reg_id")
	dbSaleNftInfo = dbSaleNftInfo.Table("sale_nft_crd")
	dbSaleNftInfo = dbSaleNftInfo.Where("nft_sale_no = ?", pSaleRsvUpldMmbListInq.NftSaleNo)
	dbSaleNftInfo = dbSaleNftInfo.Take(&saleNftCrdRegId)
	if err := dbSaleNftInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleRsvUpldMmbListInqReqJob-->dbSaleNftInfo.Take")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001600008, err.Error())
		return false, bcnmafiamngcommon.ME001600008, bcnmafiamngcommon.ME001600008Msg, bmlmafiamngnft.SaleRsvUpldMmbListInqReply{}
	}

	dbSaleRsvUpFileInfo := db.Select(`
		mi.mmb_no,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = srmfu.sale_rsv_mmb_file_reg_st_cd) as reg_st_nm,
		mi.nick as mmb_nm,
		mi.cphone_no,
		mi.eml,
		srmfu.reg_seq
	`)
	dbSaleRsvUpFileInfo = dbSaleRsvUpFileInfo.Table("sale_rsv_mmb_file_upld srmfu")
	dbSaleRsvUpFileInfo = dbSaleRsvUpFileInfo.Joins("LEFT OUTER JOIN mmb_info mi ON srmfu.mmb_reg_id = mi.mmb_reg_id")
	dbSaleRsvUpFileInfo = dbSaleRsvUpFileInfo.Where("srmfu.sale_nft_crd_reg_id = ?", saleNftCrdRegId)

	if strings.Compare(pSaleRsvUpldMmbListInq.MmbNo, "") != 0 {
		dbSaleRsvUpFileInfo = dbSaleRsvUpFileInfo.Where("mi.mmb_no LIKE ?", "%"+pSaleRsvUpldMmbListInq.MmbNo+"%")
	}

	if strings.Compare(pSaleRsvUpldMmbListInq.Nick, "") != 0 {
		dbSaleRsvUpFileInfo = dbSaleRsvUpFileInfo.Where("mi.nick LIKE ?", "%"+pSaleRsvUpldMmbListInq.Nick+"%")
	}

	if strings.Compare(pSaleRsvUpldMmbListInq.CphoneNo, "") != 0 {
		dbSaleRsvUpFileInfo = dbSaleRsvUpFileInfo.Where("mi.cphone_no LIKE ?", "%"+pSaleRsvUpldMmbListInq.CphoneNo+"%")
	}

	if strings.Compare(pSaleRsvUpldMmbListInq.Eml, "") != 0 {
		dbSaleRsvUpFileInfo = dbSaleRsvUpFileInfo.Where("mi.eml LIKE ?", "%"+pSaleRsvUpldMmbListInq.Eml+"%")
	}

	dbSaleRsvUpFileInfo = dbSaleRsvUpFileInfo.Order("srmfu.regdt DESC")
	err, sp := new(page.SimplyPageInfo).SimplyPagination(dbSaleRsvUpFileInfo, pSaleRsvUpldMmbListInq.PageNo, pSaleRsvUpldMmbListInq.Pagerecnum, &ret.SaleRsvMmbList)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleRsvUpldMmbListInqReqJob-->SimplyPagination")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001600012, err.Error())
		return false, bcnmafiamngcommon.ME001600012, bcnmafiamngcommon.ME001600012Msg, bmlmafiamngnft.SaleRsvUpldMmbListInqReply{}
	}

	ret.PageInfo = sp

	// null반환 방지 코드
	if ret.SaleRsvMmbList == nil {
		ret.SaleRsvMmbList = make([]bmlmafiamngnft.SaleRsvMmb, 0)
	}

	return true, "", "", ret
}

// SaleRsvUpldRegMmbListDelReqJob : 판매 예약 업로드 등록 회원 목록 삭제 요청 작업
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pSaleRsvUpldRegMmbListDel *bmlmafiamngnft.SaleRsvUpldRegMmbListDel
// @Return bool, string, string
func SaleRsvUpldRegMmbListDelReqJob(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pSaleRsvUpldRegMmbListDel *bmlmafiamngnft.SaleRsvUpldRegMmbListDel) (bool, string, string) {

	if pSaleRsvUpldRegMmbListDel.SaleRsvUpldRegMmbList == nil || len(pSaleRsvUpldRegMmbListDel.SaleRsvUpldRegMmbList) == 0 {
		return true, "", ""
	}

	var saleNftCrdRegId string
	dbSaleNftInfo := db.Select("sale_nft_crd_reg_id")
	dbSaleNftInfo = dbSaleNftInfo.Table("sale_nft_crd")
	dbSaleNftInfo = dbSaleNftInfo.Where("nft_sale_no = ?", pSaleRsvUpldRegMmbListDel.NftSaleNo)
	dbSaleNftInfo = dbSaleNftInfo.Take(&saleNftCrdRegId)
	if err := dbSaleNftInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleRsvUpldRegMmbListDelReqJob-->dbSaleNftInfo.Take")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001600008, err.Error())
		return false, bcnmafiamngcommon.ME001600008, bcnmafiamngcommon.ME001600008Msg
	}

	var mmbNos []string
	var regSeqs []int64
	for _, saleRsvMmbInfo := range pSaleRsvUpldRegMmbListDel.SaleRsvUpldRegMmbList {
		if strings.Compare(saleRsvMmbInfo.MmbNo, "") != 0 {
			mmbNos = append(mmbNos, saleRsvMmbInfo.MmbNo)
			continue
		}

		regSeqs = append(regSeqs, saleRsvMmbInfo.RegSeq)
	}

	var mmbRegIds []string
	dbMmbInfo := db.Select("mmb_reg_id")
	dbMmbInfo = dbMmbInfo.Table("mmb_info")
	dbMmbInfo = dbMmbInfo.Where("mmb_no IN ?", mmbNos)
	dbMmbInfo = dbMmbInfo.Find(&mmbRegIds)
	if err := dbMmbInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleRsvUpldRegMmbListDelReqJob-->dbSaleNftInfo.Take")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001600013, err.Error())
		return false, bcnmafiamngcommon.ME001600013, bcnmafiamngcommon.ME001600013Msg
	}

	// 미가입 회원 삭제
	if len(regSeqs) > 0 {
		dbRsvMmbFileUpDelete := db.Where("sale_nft_crd_reg_id = ?", saleNftCrdRegId)
		dbRsvMmbFileUpDelete = dbRsvMmbFileUpDelete.Where("reg_seq IN ?", regSeqs)
		if err := dbRsvMmbFileUpDelete.Delete(dbmlmafianft.SaleRsvMmbFileUpld{}).Error; err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleRsvUpldRegMmbListDelReqJob-->dbSaleNftInfo.Take")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001600013, err.Error())
			return false, bcnmafiamngcommon.ME001600013, bcnmafiamngcommon.ME001600013Msg
		}
	}

	// 미가입이 아닌 회원 삭제
	if len(mmbRegIds) > 0 {
		if err := db.Where("sale_nft_crd_reg_id = ? AND mmb_reg_id IN ?", saleNftCrdRegId, mmbRegIds).Delete(dbmlmafianft.SaleRsvMmbFileUpld{}).Error; err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleRsvUpldRegMmbListDelReqJob-->dbSaleNftInfo.Take")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001600013, err.Error())
			return false, bcnmafiamngcommon.ME001600013, bcnmafiamngcommon.ME001600013Msg
		}
	}

	return true, "", ""
}

// SaleRsvUpldMmbListRegReqJob : 판매 예약 업로드 회원 목록 등록 요청 작업
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pSaleRsvUpldMmbListReg *bmlmafiamngnft.SaleRsvUpldMmbListReg
// @Return bool, string, string
func SaleRsvUpldMmbListRegReqJob(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pSaleRsvUpldMmbListReg *bmlmafiamngnft.SaleRsvUpldMmbListReg) (bool, string, string) {

	var saleNftCrdRegId string
	dbSaleNftInfo := db.Select("sale_nft_crd_reg_id")
	dbSaleNftInfo = dbSaleNftInfo.Table("sale_nft_crd")
	dbSaleNftInfo = dbSaleNftInfo.Where("nft_sale_no = ?", pSaleRsvUpldMmbListReg.NftSaleNo)
	dbSaleNftInfo = dbSaleNftInfo.Take(&saleNftCrdRegId)
	if err := dbSaleNftInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleRsvUpldMmbListRegReqJob-->dbSaleNftInfo.Take")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001600008, err.Error())
		return false, bcnmafiamngcommon.ME001600008, bcnmafiamngcommon.ME001600008Msg
	}

	var saleRsvMmbs []dbmlmafianft.SaleRsvMmb
	dbSaleRsvUpFileInfo := db.Select("sale_nft_crd_reg_id, mmb_reg_id, now() as regdt")
	dbSaleRsvUpFileInfo = dbSaleRsvUpFileInfo.Table("sale_rsv_mmb_file_upld")
	dbSaleRsvUpFileInfo = dbSaleRsvUpFileInfo.Where("sale_nft_crd_reg_id = ? AND LENGTH(sale_rsv_mmb_file_reg_st_cd) = 0", saleNftCrdRegId)
	dbSaleRsvUpFileInfo = dbSaleRsvUpFileInfo.Scan(&saleRsvMmbs)
	if err := dbSaleRsvUpFileInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleRsvUpldMmbListRegReqJob-->dbSaleRsvUpFileInfo.Scan")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001600012, err.Error())
		return false, bcnmafiamngcommon.ME001600012, bcnmafiamngcommon.ME001600012Msg
	}

	// 판매 예약 회원 테이블로 옮길 수 있는 데이터가 없을 때
	if dbSaleRsvUpFileInfo.RowsAffected == 0 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleRsvUpldMmbListRegReqJob-->dbSaleRsvUpFileInfo.Scan result")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001600015)
		return false, bcnmafiamngcommon.ME001600015, bcnmafiamngcommon.ME001600015Msg
	}

	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	if err := tx.Save(saleRsvMmbs).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleRsvUpldMmbListRegReqJob-->db.Create")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001600003, err.Error())
		return false, bcnmafiamngcommon.ME001600003, bcnmafiamngcommon.ME001600003Msg
	}

	// 기존 업로드 등록 되어있던 데이터 모두 삭제
	if err := tx.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(&dbmlmafianft.SaleRsvMmbFileUpld{}).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleRsvUpldMmbListRegReqJob-->db.Delete")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001600014)
		return false, bcnmafiamngcommon.ME001600014, bcnmafiamngcommon.ME001600014Msg
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "SaleRsvUpldMmbListRegReqJob-->db.Create")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001600011, err.Error())
		return false, bcnmafiamngcommon.ME001600011, bcnmafiamngcommon.ME001600011Msg
	}

	return true, "", ""
}

// CartSmctrtListInq
// @Summary : 카르텔 스마트컨트랙트 목록 조회
// @Description : 검색조건에 부합하는 카르텔 스마트컨트랙트 목록에 대해 최근에 변경 및 생성된 순으로 반환함.
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngnft.CartSmctrtListInqReq
// @Return bool, string, string, bmlmafiamngnft.CartSmctrtListInqReply
func CartSmctrtListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngnft.CartSmctrtListInqReq) (bool, string, string, bmlmafiamngnft.CartSmctrtListInqReply) {

	var reply bmlmafiamngnft.CartSmctrtListInqReply

	d1 := db.Select(`
		c.cart_nm AS CartNm,
		c.cart_no AS CartNo,
		csi.smctrt_no AS SmctrtNo,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = smctrt_st_cd) AS SmctrtStNm,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = blkchn_dv_cd) AS BlkchnDvNm,
		(SELECT com_cd_nm FROM com_cd_info WHERE com_cd = cart_smctrt_cd) AS CartSmctrtNm,
		csi.smctrt_nm AS SmctrtNm,
		csi.smctrt_addr AS SmctrtAddr`)
	d1 = d1.Table("cart_smctrt_info csi")
	d1 = d1.Joins("JOIN cart c ON c.cart_reg_id = csi.cart_reg_id")
	d1 = d1.Where("csi.cart_smctrt_cd = ? AND csi.blkchn_dv_cd = ? AND csi.smctrt_st_cd = ?", pRequest.CartSmctrtCd, pRequest.BlkchnDvCd, pRequest.SmctrtStCd)
	d1 = d1.Where("c.cart_nm LIKE ?", utility.GetLikeSearchSrchw(pRequest.CartNm, ""))
	d1 = d1.Where("csi.smctrt_nm LIKE ?", utility.GetLikeSearchSrchw(pRequest.SmctrtNm, ""))
	d1 = d1.Where("csi.smctrt_addr LIKE ?", utility.GetLikeSearchSrchw(pRequest.SmctrtAddr, ""))
	d1 = d1.Order("csi.moddt DESC").Order("csi.regdt DESC")

	err, sp := new(page.SimplyPageInfo).SimplyPagination(d1, pRequest.PageNo, pRequest.Pagerecnum, &reply.CartSmctrtList)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartSmctrtListInq-->SimplyPagination", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001400001, err.Error())
		return false, bcnmafiamngcommon.ME001400001, bcnmafiamngcommon.ME001400001Msg, reply
	}

	reply.PageInfo = sp

	return true, "", "", reply
}

// CartSmctrtDtlsInfoInq
// @Summary : 카르텔 스마트컨트랙트 상세 정보 조회
// @Description : 카르텔 스마트컨트랙트의 상세 정보를 반환함
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngnft.CartSmctrtDtlsInfoInq
// @Return bool, string, string, bmlmafiamngnft.CartSmctrtDtlsInfoInqReply
func CartSmctrtDtlsInfoInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngnft.CartSmctrtDtlsInfoInq) (bool, string, string, bmlmafiamngnft.CartSmctrtDtlsInfoInqReply) {

	var reply bmlmafiamngnft.CartSmctrtDtlsInfoInqReply

	d1 := db.Table("cart_smctrt_info csi")
	d1 = d1.Where("csi.smctrt_no = ? AND  csi.cart_reg_id = (SELECT cart_reg_id FROM cart WHERE cart_no = ?)", pRequest.SmctrtNo, pRequest.CartNo)
	if err := d1.Take(&reply).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartSmctrtDtlsInfoInq-->Take", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000300001, err.Error())
		return false, bcnmafiamngcommon.ME001400002, bcnmafiamngcommon.ME001400002Msg, reply
	}

	reply.CartNo = pRequest.CartNo

	return true, "", "", reply
}

// CartSmctrtNewReg
// @Summary : 카르텔 스마트컨트랙트 신규 등록
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngnft.CartSmctrtNewReg
// @Return bool, string, string
func CartSmctrtNewReg(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngnft.CartSmctrtNewReg) (bool, string, string) {

	var (
		cartRegId   string
		abiFilePath string
		smctrtRegId string
	)

	d1 := db.Select("smctrt_reg_id").Table("cart_smctrt_info csi")
	d1 = d1.Where("csi.smctrt_addr = ? AND  csi.cart_reg_id = (SELECT cart_reg_id FROM cart WHERE cart_no = ?)", pRequest.SmctrtAddr, pRequest.CartNo)
	if err := d1.Find(&smctrtRegId).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartSmctrtNewReg-->Find", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001400004, err.Error())
		return false, bcnmafiamngcommon.ME001400004, bcnmafiamngcommon.ME001400004Msg
	}

	// cart_reg_id, smctrt_addr 가 일치하는 스마트컨트랙트는 1개 뿐이므로 조회 되면 안됨
	if smctrtRegId != "" {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartSmctrtNewReg-->Find", pRequest.SmctrtAddr, "in", pRequest.CartNo, "already exists")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME001400004)
		return false, bcnmafiamngcommon.ME001400004, bcnmafiamngcommon.ME001400004Msg
	}

	d1 = db.Select("cart_reg_id").Table("cart").Where("cart_no = ? ", pRequest.CartNo)
	if err := d1.Take(&cartRegId).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000300001, err.Error())
		return false, bcnmafiamngcommon.ME001400004, bcnmafiamngcommon.ME001400004Msg
	}

	// TrsnId가 0x로 시작하면 0x 제거
	if strings.HasPrefix(pRequest.TrsnId, "0x") {
		pRequest.TrsnId = pRequest.TrsnId[2:]
	}

	// SmctrtAddr 0x로 시작하지 않으면 0x 추가
	if !strings.HasPrefix(pRequest.SmctrtAddr, "0x") {
		pRequest.SmctrtAddr = "0x" + pRequest.SmctrtAddr
	}

	if pRequest.AbiFilePath != "" {
		_, fileName := path.Split(pRequest.AbiFilePath)
		pTgtUrl := path.Join(pRequest.BlkchnDvCd, pRequest.CartNo, pRequest.SmctrtAddr, fileName)
		ok, _, errMsg := utility.AwsS3CopyDeleteFile(useConfig.AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketAbiFile], pRequest.AbiFilePath, pTgtUrl)
		if !ok {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartSmctrtNewReg->AwsS3CopyDeleteFile")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, errMsg)
			return false, bcnmafiamngcommon.ME001400003, bcnmafiamngcommon.ME001400003Msg
		}

		u, err := url.Parse(pRequest.AbiFilePath)
		if err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartSmctrtNewReg->Parse")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, errMsg)
			return false, bcnmafiamngcommon.ME001400003, bcnmafiamngcommon.ME001400003Msg
		}
		abiFilePath = strings.Replace(pRequest.AbiFilePath, u.EscapedPath(), "/"+pTgtUrl, -1)
	}

	srvrTime, _ := utility.GetSrvrTime(db)

	cartSmctrtInfo := dbmlmafiacart.CartSmctrtInfo{
		CartRegId:    cartRegId,
		SmctrtRegId:  utility.MakeBizID("SR", 4),
		SmctrtNo:     utility.MakeBizNumber("SR", 18),
		SmctrtAddr:   pRequest.SmctrtAddr,
		TrsnId:       pRequest.TrsnId,
		BlkchnDvCd:   pRequest.BlkchnDvCd,
		CartSmctrtCd: pRequest.CartSmctrtCd,
		SmctrtNm:     pRequest.SmctrtNm,
		SmctrtStCd:   pRequest.SmctrtStCd,
		AbiFilePath:  abiFilePath,
		Regdt:        srvrTime,
		Regr:         pAdmnInfo.AdmnNo,
	}

	if err := db.Table("cart_smctrt_info").Create(&cartSmctrtInfo).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000300001, err.Error())
		return false, bcnmafiamngcommon.ME001400004, bcnmafiamngcommon.ME001400004Msg
	}

	return true, "", ""
}

// CartSmctrtSave
// @Summary : 카르텔 스마트컨트랙트 저장
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngnft.CartSmctrtSave
// @Return bool, string, string
func CartSmctrtSave(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngnft.CartSmctrtSave) (bool, string, string) {

	srvrTime, _ := utility.GetSrvrTime(db)

	d1 := db.Table("cart_smctrt_info csi")
	d1 = d1.Where("csi.smctrt_no = ? AND  csi.cart_reg_id = (SELECT cart_reg_id FROM cart WHERE cart_no = ?)", pRequest.SmctrtNo, pRequest.CartNo)
	d1 = d1.UpdateColumns(map[string]interface{}{
		"blkchn_dv_cd":   pRequest.BlkchnDvCd,
		"smctrt_st_cd":   pRequest.SmctrtStCd,
		"cart_smctrt_cd": pRequest.CartSmctrtCd,
		"smctrt_nm":      pRequest.SmctrtNm,
		"smctrt_addr":    pRequest.SmctrtAddr,
		"abi_file_path":  pRequest.AbiFilePath,
		"trsn_id":        pRequest.TrsnId,
		"moddt":          srvrTime,
		"modifr":         pAdmnInfo.AdmnNo,
	})
	if err := d1.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartSmctrtSave-->UpdateColumns", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000300001, err.Error())
		return false, bcnmafiamngcommon.ME001400005, bcnmafiamngcommon.ME001400005Msg
	}

	return true, "", ""
}

// CartSmctrtDel
// @Summary : 카르텔 스마트컨트랙트 삭제
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngnft.CartSmctrtDel
// @Return bool, string, string
func CartSmctrtDel(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngnft.CartSmctrtDel) (bool, string, string) {

	srvrTime, _ := utility.GetSrvrTime(db)

	d1 := db.Table("cart_smctrt_info csi")
	d1 = d1.Where("csi.smctrt_no = ? AND  csi.cart_reg_id = (SELECT cart_reg_id FROM cart WHERE cart_no = ?)", pRequest.SmctrtNo, pRequest.CartNo)
	d1 = d1.UpdateColumns(map[string]interface{}{
		"smctrt_st_cd": "BC00400003",
		"moddt":        srvrTime,
		"modifr":       pAdmnInfo.AdmnNo,
	})
	if err := d1.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartSmctrtDel-->UpdateColumns", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000300001, err.Error())
		return false, bcnmafiamngcommon.ME001400006, bcnmafiamngcommon.ME001400006Msg
	}

	return true, "", ""
}
