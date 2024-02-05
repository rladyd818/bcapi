package bizmafiamngservice

import (
	"bcapi/app"
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiamngcommon "bcapi/com/bizconst/mafiamng/mngcommon"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	bmlmafiamngnft "bcapi/com/bizmodels/mafiamng/mngnft"
	dbmlmafiaadp "bcapi/database/dbmodels/mafia/adp"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	dbmlmafiacommon "bcapi/database/dbmodels/mafia/common"
	dbmlmafianft "bcapi/database/dbmodels/mafia/nft"
	dbmlmafiawlt "bcapi/database/dbmodels/mafia/wlt"
	klaytnsdkbmlcommon "bcapi/lib/klaytnsdk/bizmodels/common"
	"bcapi/lib/klaytnsdk/klaytnsdkservice"
	"bcapi/lib/klaytnsdk/klaytnsdkutility"
	"bcapi/lib/polygonsdk/polygonsdkservice"
	"bcapi/lib/utility"
	"context"
	"crypto/sha512"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/gochain/web3"
	gim "github.com/ozankasikci/go-image-merge"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"image/png"
	"io"
	"io/ioutil"
	"math"
	"math/big"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

func init() {
}

// UninCrdMing : 유니온 카드 민팅
// @Summary :
// @Description :
func UninCrdMing(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pClient web3.Client) (rslt bool, errCd string, errMsg string) {

	var (
		uninCrdMingList []dbmlmafianft.UninCrdMingInfo // 유니온카드민팅정보
	)

	// 민팅 현황 테이블 조회
	d := db.Select("unin_crd_ming_reg_id, nft_crd_dv_cd, nft_crd_grd_cd, nft_crd_aflt_cd, iss_qnt, iss_cplt_qnt, nft_nm, nft_destn, cert_ky_pfx, iss_no_pfx, img_file_pfx, sale_nft_crd_reg_id")
	d = d.Table("unin_crd_ming_info")
	d = d.Where("nft_crd_dv_cd = 'NF00100005'")
	rows, err := d.Scan(&uninCrdMingList).Rows()
	defer func(rows *sql.Rows) {
		err := rows.Close()
		if err != nil {
			return
		}
	}(rows)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "UninCrdMing-->uninCrdMingList", err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 민팅 현황 테이블 loop
	for rows.Next() {
		var uninCrdMingInfo dbmlmafianft.UninCrdMingInfo // 유니온카드민팅정보

		err := db.ScanRows(rows, &uninCrdMingInfo)
		if err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "UninCrdMing-->UninCrdMingInfo", err.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		// 완료된 수량 이어서 민팅
		for i := uninCrdMingInfo.IssCpltQnt + 1; i <= uninCrdMingInfo.IssQnt; i++ {

			var (
				curSeq    string              // 카드발행번호
				newNftCrd dbmlmafianft.NftCrd //NFT카드 정보 조회용
				curImgUrl string              // 카드 이미지 url
			)

			curSeq = strconv.Itoa(i)                                           // 일련번호
			curSeqString := utility.LeftPad2Len(curSeq, "0", 4)                // 일련번호 문자로 변환
			curImgFileNm := uninCrdMingInfo.ImgFilePfx + curSeqString + ".png" // 이미지 파일명

			// NFT 민팅 요청 정보 생성
			mafCrdMing := bmlmafiamngnft.MafCrdMing{
				NftCrdDvCd:      uninCrdMingInfo.NftCrdDvCd,
				NftCrdGrdCd:     uninCrdMingInfo.NftCrdGrdCd,
				NftCrdNm:        uninCrdMingInfo.NftNm,
				NftCrdDestn:     uninCrdMingInfo.NftDestn,
				NftCrdImgUrl:    "",
				CertKy:          uninCrdMingInfo.CertKyPfx + curSeqString,
				SaleNftCrdRegId: uninCrdMingInfo.SaleNftCrdRegId,
				AdmnNo:          pAdmnInfo.AdmnNo,
				UtltyCrdMontYn:  "N",
				BlkchnDvCd:      "BC00100001",
				SmctrtAddr:      "0xe2d2f3c52b4db32525739d74f45ff74d47b55cef", //개발계 : 0x6a5256e09263cbf735fd66d5afbc72ad32f5e925   운영계 : 0xe2d2f3c52b4db32525739d74f45ff74d47b55cef
			}

			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "UninCrdMing-->mafCrdMing", mafCrdMing)

			//// 민팅 서비스 호출
			//var resultFlag bool = false
			//resultFlag = true
			resultFlag, errCd, errMsg, mafCrdMingReply := MafCrdMingReqJob(db, pAdmnInfo, &mafCrdMing, pClient)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "UninCrdMing-->resultFlag", resultFlag)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "UninCrdMing-->resultFlag", errCd)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "UninCrdMing-->resultFlag", errMsg)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "UninCrdMing-->mafCrdMingReply", mafCrdMingReply)

			// 민팅된 카드 조회
			err = db.Where("nft_crd_no = ?", mafCrdMingReply.NftCrdNo).First(&newNftCrd).Error
			if err != nil {
				return false, bcncommon.E000100001, bcncommon.E000100001Msg
			}

			// 민팅 성공하면 json 파일 생성하여 s3 이미지에 업로드
			if resultFlag {

				// 이미지 업로드
				fImage, err := os.Open(app.GetConfig().LocalUploadFilePath + "/unioncardimage/" + curImgFileNm) // 업로드 이미지 생성
				imageS3Client := utility.AwsS3Client()
				imageUploader := manager.NewUploader(imageS3Client)

				uploadOutput, err := imageUploader.Upload(context.TODO(), &s3.PutObjectInput{
					Bucket: aws.String(app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile]),
					Key:    aws.String("BC00100001/CM00700001" + "/" + newNftCrd.NftCrdNo + "/" + curImgFileNm),
					Body:   fImage,
				})
				if err != nil {
					return false, bcncommon.E000100001, bcncommon.E000100001Msg
				}

				curImgUrl = uploadOutput.Location

				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "ApndFileReg->uploadOutput", uploadOutput)

				// NFT meta data json 파일 생성
				// 참조템플릿 : https://github.com/ethereum/EIPs/blob/master/EIPS/eip-1155.md#erc-1155-metadata-uri-json-schema
				var nft1155JsonProperties []bmlmafiamngnft.Nft1155JsonProperty
				var nft1155JsonProperty bmlmafiamngnft.Nft1155JsonProperty
				nft1155JsonProperty.Property = ""
				nft1155JsonProperties = append(nft1155JsonProperties, nft1155JsonProperty)

				nft1155Json := bmlmafiamngnft.Nft1155Json{
					Name:        uninCrdMingInfo.NftNm,
					Description: uninCrdMingInfo.NftDestn,
					Image:       curImgUrl,
					Properties:  nft1155JsonProperties,
				}

				metadataJson, err := json.MarshalIndent(nft1155Json, "", " ")
				if err != nil {
					return false, bcncommon.E000100001, bcncommon.E000100001Msg
				}

				var nft1155JsonFileUrl string
				var nft1155JsonFileNm string
				nft1155JsonFileNm = strconv.Itoa(int(newNftCrd.NftTknId)) + ".json"
				nft1155JsonFileUrl = app.GetConfig().LocalUploadFilePath + "/unioncardjson/" + nft1155JsonFileNm

				err = os.WriteFile(nft1155JsonFileUrl, metadataJson, 0644)
				if err != nil {
					return false, bcncommon.E000100001, bcncommon.E000100001Msg
				}

				//time.Sleep(2 * time.Second)

				// NFT meta data json 파일 업로드
				// https: //mafiarunc.s3.ap-northeast-2.amazonaws.com/{token_id}.json	//유니온카드
				// https: //mafiarmaf.s3.ap-northeast-2.amazonaws.com/{token_id}.json	//마피아카드
				jsons3Client := utility.AwsS3Client()
				jsonUploader := manager.NewUploader(jsons3Client)

				jsonFile, err := os.Open(nft1155JsonFileUrl)

				uploadOutput, err = jsonUploader.Upload(context.TODO(), &s3.PutObjectInput{
					Bucket: aws.String(app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketNftUninCrdFile]),
					Key:    aws.String(nft1155JsonFileNm),
					Body:   jsonFile,
				})
				if err != nil {
					return false, bcncommon.E000100001, bcncommon.E000100001Msg
				}

				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "ApndFileReg->uploadOutput", uploadOutput)

				// 민팅 완료건수 업데이트
				err = db.Exec(`
				UPDATE cnft.unin_crd_ming_info SET
				iss_cplt_qnt = iss_cplt_qnt + 1
				WHERE unin_crd_ming_reg_id = ?`, uninCrdMingInfo.UninCrdMingRegId).Error
				if err != nil {
					return false, bcncommon.E000100001, bcncommon.E000100001Msg
				}

				//  업로드 이미지 url 업데이트
				err = db.Exec(`
				UPDATE cnft.nft_crd_img SET
				img_logic_path = ?
				WHERE nft_crd_reg_id = ?`, curImgUrl, newNftCrd.NftCrdRegId).Error
				if err != nil {
					return false, bcncommon.E000100001, bcncommon.E000100001Msg
				}

			} else {
				return false, bcncommon.E000100001, bcncommon.E000100001Msg
			}

		}

	}

	return true, "", ""
}

type JsonFileInfo struct {
	FileName  string             `json:"name"`
	FileDesc  string             `json:"description"`
	FeeRecipt string             `json:"fee_recipient"`
	SellerFee int64              `json:"seller_fee_basis_points"`
	ImageUrl  string             `json:"image"`
	ExtUrl    string             `json:"external_url"`
	FileAttr  []JsonFileAttrInfo `json:"attributes"`
}

type JsonFileAttrInfo struct {
	TraitType string `json:"trait_type"`
	AttrValue string `json:"value"`
}

// MafCrdMing : 마피아 카드 민팅
// @Summary :
// @Description :
func MafCrdMing(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pClient web3.Client) (rslt bool, errCd string, errMsg string) {

	var (
		mafCrdMingList []dbmlmafianft.MafCrdMingInfo // 마피아카드민팅정보
		jsonFileinfo   JsonFileInfo
	)

	// 민팅 현황 테이블 조회
	d := db.Select("maf_crd_ming_reg_id, nft_crd_dv_cd, nft_crd_grd_cd, nft_crd_aflt_cd, iss_qnt, iss_cplt_qnt, nft_nm, nft_destn, cert_ky_pfx, iss_no_pfx, img_file_pfx, sale_nft_crd_reg_id, blkchn_dv_cd, smctrt_addr, cart_nft_kind_reg_id, cart_nft_ctgr_reg_id, cart_nft_ctgr_refn_value, cart_reg_id")
	d = d.Table("maf_crd_ming_info")
	d = d.Where("nft_crd_dv_cd IN ('NF00100002','NF00100003')")
	rows, err := d.Scan(&mafCrdMingList).Rows()
	defer func(rows *sql.Rows) {
		err := rows.Close()
		if err != nil {
			return
		}
	}(rows)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMing-->MafCrdMingList", err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 민팅 현황 테이블 loop
	for rows.Next() {
		var mafCrdMingInfo dbmlmafianft.MafCrdMingInfo // 마피아카드민팅정보

		err := db.ScanRows(rows, &mafCrdMingInfo)
		if err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMing-->MafCrdMingInfo", err.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		// 완료된 수량 이어서 민팅
		for issQnt := mafCrdMingInfo.IssCpltQnt + 1; issQnt <= mafCrdMingInfo.IssQnt; issQnt++ {

			var newCart dbmlmafiacart.Cart       // 카르텔 정보
			var newCartNft dbmlmafiacart.CartNft // 카르텔NFT 정보
			var cartNftImgCreUrl string          // 카르텔NFT이미지생성 URL
			var cartNftImgHash string            // 카르텔NFT이미지조합식별값

			// 외주 이미지 적용 Start ====================================================================================================
			// issQnt 에 해당하는 이미지 조회
			var mafCrdMingCtgrList []dbmlmafianft.MafCrdMingCtgr // 카르텔NFT민팅카테고리목록

			dmcic := db.Select("cart_nft_kind_reg_id, cart_nft_ctgr_reg_id, reg_seq, img_path, json_path, cplt_yn, moddt, crd_nm, crd_destn")
			dmcic = dmcic.Table("cnft.maf_crd_ming_ctgr mcmc")
			dmcic = dmcic.Where("cplt_yn = 'N'")
			dmcic = dmcic.Where("cart_nft_kind_reg_id = ?", mafCrdMingInfo.CartNftKindRegId)
			dmcic = dmcic.Where("cart_nft_ctgr_reg_id = ?", mafCrdMingInfo.CartNftCtgrRegId)
			dmcic = dmcic.Order("cart_nft_kind_reg_id, cart_nft_ctgr_reg_id, reg_seq")
			if err := dmcic.Take(&mafCrdMingCtgrList).Error; err != nil {
				utility.PrintLog(nil, bcncommon.SystemLogError, "MafCrdMing-->mafCrdMingCtgrList err : mafCrdMingInfo.CartNftKindRegId", mafCrdMingInfo.CartNftKindRegId)
				utility.PrintLog(nil, bcncommon.SystemLogError, "MafCrdMing-->mafCrdMingCtgrList err : mafCrdMingInfo.CartNftCtgrRegId", mafCrdMingInfo.CartNftCtgrRegId)
				utility.PrintLog(nil, bcncommon.SystemLogError, "MafCrdMing-->mafCrdMingCtgrList err", mafCrdMingCtgrList)
				return false, bcncommon.E000100001, bcncommon.E000100001Msg
			}
			mafCrdMingCtgrRows, err := dmcic.Scan(&mafCrdMingCtgrList).Rows()
			defer func(mafCrdMingCtgrRows *sql.Rows) {
				err := mafCrdMingCtgrRows.Close()
				if err != nil {
					return
				}
			}(mafCrdMingCtgrRows)
			if err != nil {
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMing-->mafCrdMingCtgrRows", err.Error())
				return false, bcncommon.E000100001, bcncommon.E000100001Msg
			}

			for mafCrdMingCtgrRows.Next() {
				var mafCrdMingCtgrInfo dbmlmafianft.MafCrdMingCtgr // 카르텔NFT민팅카테고리정보

				err := db.ScanRows(mafCrdMingCtgrRows, &mafCrdMingCtgrInfo)
				if err != nil {
					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMing-->mafCrdMingCtgrInfo", err.Error())
					return false, bcncommon.E000100001, bcncommon.E000100001Msg
				}

				if len(mafCrdMingCtgrInfo.CartNftKindRegId) <= 0 || len(mafCrdMingCtgrInfo.CartNftKindRegId) <= 0 || len(mafCrdMingCtgrInfo.CartNftCtgrRegId) <= 0 {
					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMing-->mafCrdMingCtgr is empty : mafCrdMingInfo.CartNftKindRegId", mafCrdMingCtgrInfo.CartNftKindRegId)
					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMing-->mafCrdMingCtgr is empty : mafCrdMingInfo.CartNftCtgrRegId", mafCrdMingCtgrInfo.CartNftCtgrRegId)
					return false, bcncommon.E000100001, bcncommon.E000100001Msg
				}

				// 로컬 이미지 경로 설정
				mafCrdMingCtgrInfo.ImgPath = "./tempfile/mafiaimages/" + mafCrdMingCtgrInfo.CartNftCtgrRegId + "/" + mafCrdMingCtgrInfo.ImgPath
				mafCrdMingCtgrInfo.JsonPath = "./tempfile/mafiajsons/" + mafCrdMingCtgrInfo.CartNftCtgrRegId + "/" + mafCrdMingCtgrInfo.JsonPath

				curImgFile, fileErr := os.ReadFile(mafCrdMingCtgrInfo.ImgPath)
				if fileErr != nil {
					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMing-->ReadFile", fileErr.Error())
					return false, bcncommon.E000100001, bcncommon.E000100001Msg
				}

				fileHasher := sha512.New()
				fileHasher.Write(curImgFile)
				imgHash := hex.EncodeToString(fileHasher.Sum(nil))

				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafCrdMing-->curImgFile hash : ", imgHash)

				// 기 등록 Hash 체크
				var hashCnt int64 = 0
				db.Table("cart_nft").Where("cmbn_rcgn_value = ?", imgHash).Count(&hashCnt)

				// 기 등록된 조합식별값(hash) 체크
				//if hashCnt > 0 {
				//	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMing-->hashCnt", hashCnt)
				//	return false, bcncommon.E000100001, bcncommon.E000100001Msg
				//}

				cartNftImgCreUrl = mafCrdMingCtgrInfo.ImgPath
				cartNftImgHash = imgHash

				// 카드 설명 추출
				jsonFile, jsonFileErr := os.ReadFile(mafCrdMingCtgrInfo.JsonPath)
				if jsonFileErr != nil {
					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMing-->json ReadFile", jsonFileErr.Error())
					return false, bcncommon.E000100001, bcncommon.E000100001Msg
				}
				json.Unmarshal(jsonFile, &jsonFileinfo)
				mafCrdMingCtgrInfo.CrdDestn = jsonFileinfo.FileDesc

				// 외주 이미지 적용 End ====================================================================================================

				// 민팅 및 카르텔 NFT 정보 생성
				// var resultFlag bool = false
				// resultFlag = true
				cartNftMintReq := CartNftMintReq{
					BlkchnDvCd:           mafCrdMingInfo.BlkchnDvCd,           //블록체인구분코드
					SmctrtAddr:           mafCrdMingInfo.SmctrtAddr,           //스마트컨트랙트주소
					SaleNftCrdRegId:      mafCrdMingInfo.SaleNftCrdRegId,      //판매NFT카드등록ID
					CartRegId:            mafCrdMingInfo.CartRegId,            //카르텔등록ID
					CartNftKindRegId:     mafCrdMingInfo.CartNftKindRegId,     //카르텔NFT종류등록ID
					CartNftCtgrRegId:     mafCrdMingInfo.CartNftCtgrRegId,     //카르텔nft카테고리등록id
					CartNftCtgrRefnValue: mafCrdMingInfo.CartNftCtgrRefnValue, //카르텔nft카테고리참조값
					CartNftNm:            mafCrdMingCtgrInfo.CrdNm,            //카르텔NFT명 mafCrdMingInfo.NftNm -> 위 조회된 이미지의 카드명 사용
					CartNftDestn:         mafCrdMingCtgrInfo.CrdDestn,         //카르텔NFT설명 mafCrdMingInfo.NftDestn -> 위 조회된 이미지의 카드 설명 사용
					CmbnRcgnValue:        cartNftImgHash,                      //조합식별값 cartNftImgHash-> 위 조회된 이미지의 해시 생성
					LrgqRegSeq:           mafCrdMingCtgrInfo.RegSeq,
					DupCunt:              hashCnt,
				}

				resultFlag, errCd, errMsg, cartNftNo := CartNftCre(db, pAdmnInfo, cartNftMintReq, pClient)
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafCrdMing-->resultFlag", resultFlag)
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafCrdMing-->resultFlag", errCd)
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafCrdMing-->resultFlag", errMsg)
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafCrdMing-->mafCrdMingReply", cartNftNo)

				// 민팅 성공하면 json 파일 생성하여 s3 이미지에 업로드
				if resultFlag {

					// 민팅된 카르텔 NFT 정보 조회
					err = db.Where("cart_nft_no = ?", cartNftNo).First(&newCartNft).Error
					if err != nil {
						return false, bcncommon.E000100001, bcncommon.E000100001Msg
					}

					// 카르텔 정보 조회
					err = db.Where("cart_reg_id = ?", newCartNft.CartRegId).First(&newCart).Error
					if err != nil {
						return false, bcncommon.E000100001, bcncommon.E000100001Msg
					}

					// 카르텔 NFT 이미지 파일 명 및 URL 변수 생성
					// https: //mafiarmaf.s3.ap-northeast-2.amazonaws.com/{token_id}.json	//마피아카드
					var curImgFileNm string = ""     // 이미지 파일명
					var curImgJsonFileNm string = "" // 이미지 Json 파일명
					var curImgFileUrl string = ""    // 이미지 파일 URL

					curImgFileNm = strconv.Itoa(int(newCartNft.NftTknId)) + ".png"      // 이미지 파일명
					curImgJsonFileNm = strconv.Itoa(int(newCartNft.NftTknId)) + ".json" // NFT Json 파일명

					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafCrdMing-->curImgFileNm", curImgFileNm)
					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafCrdMing-->curImgJsonFileNm", curImgJsonFileNm)

					//로컬 카르텔 NFT 이미지 파일을 S3에 업로드 -> cartNftImgCreUrl
					fImage, err := os.Open(cartNftImgCreUrl) // 업로드 이미지 생성
					imageS3Client := utility.AwsS3Client()
					imageUploader := manager.NewUploader(imageS3Client)

					uploadOutput, err := imageUploader.Upload(context.TODO(), &s3.PutObjectInput{
						Bucket: aws.String(app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile]),
						Key:    aws.String("BC00100001/CM00700013/" + newCart.CartNo + "/CM00700001/" + newCartNft.CartNftNo + "/" + curImgFileNm),
						Body:   fImage,
					})
					if err != nil {
						return false, bcncommon.E000100001, bcncommon.E000100001Msg
					}

					curImgFileUrl = uploadOutput.Location

					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafCrdMing->uploadOutput", uploadOutput)
					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafCrdMing->curImgFileUrl", curImgFileUrl)

					jsonFile, jsonFileErr := os.ReadFile(mafCrdMingCtgrInfo.JsonPath)
					if jsonFileErr != nil {
						utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMing-->json ReadFile", jsonFileErr.Error())
						return false, bcncommon.E000100001, bcncommon.E000100001Msg
					}

					json.Unmarshal(jsonFile, &jsonFileinfo)

					jsonFileinfo.FileName = newCartNft.CartNftNm
					jsonFileinfo.ImageUrl = curImgFileUrl

					jsonFileTmp, _ := json.Marshal(jsonFileinfo)

					var uploadJsonURL string = "./tempfile/mafiajsons/" + mafCrdMingCtgrInfo.CartNftCtgrRegId + "/" + curImgJsonFileNm
					fileWriteErr := os.WriteFile(uploadJsonURL, jsonFileTmp, os.FileMode(0644)) // articles.json 파일에 JSON 문서 저장
					if fileWriteErr != nil {
						utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMing-->json ReadFile", jsonFileErr.Error())
						return false, bcncommon.E000100001, bcncommon.E000100001Msg
					}

					// 카르텔 NFT meta data json 파일 업로드
					jsons3Client := utility.AwsS3Client()
					jsonUploader := manager.NewUploader(jsons3Client)

					jsonUploadFile, err := os.Open(uploadJsonURL)

					uploadOutput, err = jsonUploader.Upload(context.TODO(), &s3.PutObjectInput{
						Bucket: aws.String(app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketNftCrdFile]),
						Key:    aws.String(curImgJsonFileNm),
						Body:   jsonUploadFile,
					})
					if err != nil {
						return false, bcncommon.E000100001, bcncommon.E000100001Msg
					}

					// DB 시간 조회
					srvrTime, _ := utility.GetSrvrTime(db)

					// 카르텔 NFT 이미지 정보 생성
					cartNftImg := dbmlmafiacart.CartNftImg{
						CartNftRegId:  newCartNft.CartNftRegId, //카르텔NFT등록ID
						ImgResolCd:    "CM00300001",            //이미지해상도코드
						FilePhycPath:  "",                      //파일물리경로
						FileLogicPath: curImgFileUrl,           //파일논리경로
						Regdt:         srvrTime,                //등록일
						Regr:          "",                      //등록자
					}
					if err := db.Create(&cartNftImg).Error; err != nil {
						utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMing-->cartNftImg create err", cartNftImg)
						utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
						return false, bcncommon.E000100001, bcncommon.E000100001Msg
					}

					// 민팅 완료여부 업데이트
					err = db.Exec(`
									UPDATE cnft.maf_crd_ming_ctgr SET
									cplt_yn = 'Y'
									WHERE cart_nft_kind_reg_id = ? AND cart_nft_ctgr_reg_id = ? AND reg_seq = ?`, mafCrdMingCtgrInfo.CartNftKindRegId, mafCrdMingCtgrInfo.CartNftCtgrRegId, mafCrdMingCtgrInfo.RegSeq).Error
					if err != nil {
						return false, bcncommon.E000100001, bcncommon.E000100001Msg
					}

					// 민팅 완료건수 업데이트
					err = db.Exec(`
									UPDATE cnft.maf_crd_ming_info SET
									iss_cplt_qnt = iss_cplt_qnt + 1
									WHERE maf_crd_ming_reg_id = ?`, mafCrdMingInfo.MafCrdMingRegId).Error
					if err != nil {
						return false, bcncommon.E000100001, bcncommon.E000100001Msg
					}

					//time.Sleep(time.Second * 10) // klay mint 지연 시간 발생 : 민팅 오류 발생으로 추가함

				} else {
					return false, bcncommon.E000100001, bcncommon.E000100001Msg
				}
			}
		}
	}

	return true, "", ""
}

// MafCrdImgMing : 마피아 카드 이미지 생성 민팅
// @Summary :
// @Description :
func MafCrdImgMing(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pClient web3.Client) (rslt bool, errCd string, errMsg string) {

	var (
		mafCrdMingList []dbmlmafianft.MafCrdMingInfo // 마피아카드민팅정보
	)

	// 민팅 현황 테이블 조회
	d := db.Select("maf_crd_ming_reg_id, nft_crd_dv_cd, nft_crd_grd_cd, nft_crd_aflt_cd, iss_qnt, iss_cplt_qnt, nft_nm, nft_destn, cert_ky_pfx, iss_no_pfx, img_file_pfx, sale_nft_crd_reg_id, blkchn_dv_cd, smctrt_addr, cart_nft_kind_reg_id, cart_nft_ctgr_reg_id, cart_nft_ctgr_refn_value, cart_reg_id")
	d = d.Table("maf_crd_ming_info")
	d = d.Where("nft_crd_dv_cd IN ('NF00100002','NF00100003')")
	rows, err := d.Scan(&mafCrdMingList).Rows()
	defer func(rows *sql.Rows) {
		err := rows.Close()
		if err != nil {
			return
		}
	}(rows)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMing-->MafCrdMingList", err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 민팅 현황 테이블 loop
	for rows.Next() {
		var mafCrdMingInfo dbmlmafianft.MafCrdMingInfo // 마피아카드민팅정보

		err := db.ScanRows(rows, &mafCrdMingInfo)
		if err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMing-->MafCrdMingInfo", err.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		// 완료된 수량 이어서 민팅
		for issQnt := mafCrdMingInfo.IssCpltQnt + 1; issQnt <= mafCrdMingInfo.IssQnt; issQnt++ {

			var newCart dbmlmafiacart.Cart       // 카르텔 정보
			var newCartNft dbmlmafiacart.CartNft // 카르텔NFT 정보
			var cartNftImgCreUrl string          // 카르텔NFT이미지생성 URL
			var cartNftImgHash string            // 카르텔NFT이미지조합식별값

			var imgCreResultFlag bool = false   // 이미지 생성 결과
			var imgCreErrCd string = ""         // 이미지 생성 오류 코드
			var imgCreErrMsg string = ""        // 이미지 생성 오류 메시지
			var cartNftImgCreUrlTmp string = "" // 이미지 생성 경로
			var cartNftImgHashTmp string = ""   // 이미지 해시

			// 랜덤 이미지 생성 Start ====================================================================================================
			// 이미지 생성 호출, 100번 루프 중 성공하면 exit
			for i := 0; i < 100; i++ {

				imgCreResultFlag, imgCreErrCd, imgCreErrMsg, cartNftImgCreUrlTmp, cartNftImgHashTmp = CartNftImgCre(db, pAdmnInfo, mafCrdMingInfo, int(issQnt), mafCrdMingInfo.NftCrdGrdCd)
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafCrdMing-->CartNftImgCre->ImgCreResultFlag", imgCreResultFlag)
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafCrdMing-->CartNftImgCre->imgCreErrCd", imgCreErrCd)
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafCrdMing-->CartNftImgCre->imgCreErrMsg", imgCreErrMsg)
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafCrdMing-->CartNftImgCre->cartNftImgCreUrlTmp", cartNftImgCreUrlTmp)
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafCrdMing-->CartNftImgCre->cartNftImgHashTmp", cartNftImgHashTmp)

				if !imgCreResultFlag {
					continue
				}

				if imgCreResultFlag {
					cartNftImgCreUrl = cartNftImgCreUrlTmp
					cartNftImgHash = cartNftImgHashTmp

					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafCrdMing-->CartNftImgCre->cartNftImgCreUrl", cartNftImgCreUrl)
					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafCrdMing-->CartNftImgCre->cartNftImgHash", cartNftImgHash)

					break
				}
			}
			// 랜덤 이미지 생성 End ====================================================================================================

			// 민팅 및 카르텔 NFT 정보 생성
			// var resultFlag bool = false
			// resultFlag = true
			cartNftMintReq := CartNftMintReq{
				BlkchnDvCd:           mafCrdMingInfo.BlkchnDvCd,           //블록체인구분코드
				SmctrtAddr:           mafCrdMingInfo.SmctrtAddr,           //스마트컨트랙트주소
				SaleNftCrdRegId:      mafCrdMingInfo.SaleNftCrdRegId,      //판매NFT카드등록ID
				CartRegId:            mafCrdMingInfo.CartRegId,            //카르텔등록ID
				CartNftKindRegId:     mafCrdMingInfo.CartNftKindRegId,     //카르텔NFT종류등록ID
				CartNftCtgrRegId:     mafCrdMingInfo.CartNftCtgrRegId,     //카르텔nft카테고리등록id
				CartNftCtgrRefnValue: mafCrdMingInfo.CartNftCtgrRefnValue, //카르텔nft카테고리참조값
				CartNftNm:            mafCrdMingInfo.NftNm,                //카르텔NFT명 mafCrdMingInfo.NftNm -> 위 조회된 이미지의 카드명 사용
				CartNftDestn:         mafCrdMingInfo.NftDestn,             //카르텔NFT설명 mafCrdMingInfo.NftDestn -> 위 조회된 이미지의 카드 설명 사용
				CmbnRcgnValue:        cartNftImgHash,                      //조합식별값 cartNftImgHash-> 위 조회된 이미지의 해시 생성
			}

			resultFlag, errCd, errMsg, cartNftNo := CartNftCre(db, pAdmnInfo, cartNftMintReq, pClient)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafCrdMing-->resultFlag", resultFlag)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafCrdMing-->resultFlag", errCd)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafCrdMing-->resultFlag", errMsg)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafCrdMing-->mafCrdMingReply", cartNftNo)

			// 민팅 성공하면 json 파일 생성하여 s3 이미지에 업로드
			if resultFlag {

				// 민팅된 카르텔 NFT 정보 조회
				err = db.Where("cart_nft_no = ?", cartNftNo).First(&newCartNft).Error
				if err != nil {
					return false, bcncommon.E000100001, bcncommon.E000100001Msg
				}

				// 카르텔 정보 조회
				err = db.Where("cartl_reg_id = ?", newCartNft.CartRegId).First(&newCart).Error
				if err != nil {
					return false, bcncommon.E000100001, bcncommon.E000100001Msg
				}

				// 카르텔 NFT 이미지 파일 명 및 URL 변수 생성
				// https: //mafiarmaf.s3.ap-northeast-2.amazonaws.com/{token_id}.json	//마피아카드
				var curImgFileNm string = ""     // 이미지 파일명
				var curImgJsonFileNm string = "" // 이미지 Json 파일명
				var curImgFileUrl string = ""    // 이미지 파일 URL

				curImgFileNm = strconv.Itoa(int(newCartNft.NftTknId)) + ".png"      // 이미지 파일명
				curImgJsonFileNm = strconv.Itoa(int(newCartNft.NftTknId)) + ".json" // NFT Json 파일명

				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafCrdMing-->curImgFileNm", curImgFileNm)
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafCrdMing-->curImgJsonFileNm", curImgJsonFileNm)

				//로컬 카르텔 NFT 이미지 파일을 S3에 업로드 -> cartNftImgCreUrl
				fImage, err := os.Open(cartNftImgCreUrl) // 업로드 이미지 생성
				imageS3Client := utility.AwsS3Client()
				imageUploader := manager.NewUploader(imageS3Client)

				uploadOutput, err := imageUploader.Upload(context.TODO(), &s3.PutObjectInput{
					Bucket: aws.String(app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketNftCrdFile]),
					Key:    aws.String("BC00100001/" + newCart.CartNo + "/CM00700001/" + newCartNft.CartNftNo + "/" + curImgFileNm),
					Body:   fImage,
				})
				if err != nil {
					return false, bcncommon.E000100001, bcncommon.E000100001Msg
				}

				curImgFileUrl = uploadOutput.Location

				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafCrdMing->uploadOutput", uploadOutput)
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafCrdMing->curImgFileUrl", curImgFileUrl)

				// 카르텔 NFT meta data json 파일 생성 Start ====================================================================================================
				// 카르텔 NFT meta data json 파일 생성
				// 참조템플릿 : https://github.com/ethereum/EIPs/blob/master/EIPS/eip-1155.md#erc-1155-metadata-uri-json-schema
				var nft1155JsonFileUrl string
				nft1155JsonFileUrl = app.GetConfig().LocalUploadFilePath + "/cartnftjson/" + curImgJsonFileNm
				var nft1155JsonProperties []bmlmafiamngnft.Nft1155JsonProperty
				var nft1155JsonProperty bmlmafiamngnft.Nft1155JsonProperty
				nft1155JsonProperty.Property = ""
				nft1155JsonProperties = append(nft1155JsonProperties, nft1155JsonProperty)

				nft1155Json := bmlmafiamngnft.Nft1155Json{
					Name:        newCartNft.CartNftNm,
					Description: newCartNft.CartNftDestn,
					Image:       curImgFileUrl,
					Properties:  nft1155JsonProperties,
				}

				metadataJson, err := json.MarshalIndent(nft1155Json, "", " ")
				if err != nil {
					return false, bcncommon.E000100001, bcncommon.E000100001Msg
				}

				err = os.WriteFile(nft1155JsonFileUrl, metadataJson, 0644)
				if err != nil {
					return false, bcncommon.E000100001, bcncommon.E000100001Msg
				}

				// 카르텔 NFT meta data json 파일 업로드
				jsons3Client := utility.AwsS3Client()
				jsonUploader := manager.NewUploader(jsons3Client)

				jsonUploadFile, err := os.Open(nft1155JsonFileUrl)

				uploadOutput, err = jsonUploader.Upload(context.TODO(), &s3.PutObjectInput{
					Bucket: aws.String(app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketNftCrdFile]),
					Key:    aws.String(curImgJsonFileNm),
					Body:   jsonUploadFile,
				})
				if err != nil {
					return false, bcncommon.E000100001, bcncommon.E000100001Msg
				}
				// 카르텔 NFT meta data json 파일 생성 End ====================================================================================================

				// DB 시간 조회
				srvrTime, _ := utility.GetSrvrTime(db)

				// 카르텔 NFT 이미지 정보 생성
				cartNftImg := dbmlmafiacart.CartNftImg{
					CartNftRegId:  newCartNft.CartNftRegId, //카르텔NFT등록ID
					ImgResolCd:    "CM00300001",            //이미지해상도코드
					FilePhycPath:  "",                      //파일물리경로
					FileLogicPath: curImgFileUrl,           //파일논리경로
					Regdt:         srvrTime,                //등록일
					Regr:          "",                      //등록자
				}
				if err := db.Create(&cartNftImg).Error; err != nil {
					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMing-->cartNftImg create err", cartNftImg)
					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
					return false, bcncommon.E000100001, bcncommon.E000100001Msg
				}

				// 민팅 완료건수 업데이트
				err = db.Exec(`
				UPDATE cnft.maf_crd_ming_info SET
				iss_cplt_qnt = iss_cplt_qnt + 1
				WHERE maf_crd_ming_reg_id = ?`, mafCrdMingInfo.MafCrdMingRegId).Error
				if err != nil {
					return false, bcncommon.E000100001, bcncommon.E000100001Msg
				}

				//time.Sleep(time.Second * 10) // klay mint 지연 시간 발생 : 민팅 오류 발생으로 추가함

			} else {
				return false, bcncommon.E000100001, bcncommon.E000100001Msg
			}

		}

	}

	return true, "", ""
}

// 카르텔 NFT 민팅 요청
type CartNftMintReq struct {
	BlkchnDvCd           string `json:"blockchain_div_code"`                    //블록체인구분코드
	SmctrtAddr           string `json:"smartcontract_address"`                  //스마트컨트랙트주소
	SaleNftCrdRegId      string `json:"sl_nft_card_reg_id"`                     //판매NFT카드등록ID
	CartRegId            string `json:"cartl_reg_id"`                           //카르텔등록ID
	CartNftKindRegId     string `json:"cartl_nft_kind_reg_id"`                  //카르텔NFT종류등록ID
	CartNftCtgrRegId     string `json:"cartl_nft_catgy_reg_id"`                 //카르텔nft카테고리등록id
	CartNftCtgrRefnValue string `json:"reference_value"`                        //카르텔nft카테고리참조값
	CartNftNm            string `json:"cartl_nft_name"`                         //카르텔NFT명
	CartNftDestn         string `json:"cartl_nft_desctn"`                       //카르텔NFT설명
	CmbnRcgnValue        string `json:"combination_recognition_value"`          //조합식별값
	LrgqRegSeq           int64  `json:"lagq_reg_seq"`                           //대량등록SEQ
	DupCunt              int64  `json:"duplicate_count" gorm:"column:dup_cunt"` //중복개수
}

// CartNftCre : 카르텔 NFT 생성
// @Summary :
// @Description :
func CartNftCre(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pCartNftMintReq CartNftMintReq, pWeb3client web3.Client) (bool, string, string, string) {

	// redis에서 카드 트랜잭션 처리에 사용할 업무지갑번호를 찾음
	rClient := utility.RedisInit()
	defer rClient.Close()

	var idx int
	bizWltRedisKey := "BWTX" + pCartNftMintReq.BlkchnDvCd + "BC00700003"
	getKeyErr := rClient.GetKey(bizWltRedisKey, &idx)
	if getKeyErr != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftCre-->GetKey", "redisKey", bizWltRedisKey)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, getKeyErr.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, ""
	}

	// 플랫폼에서 사용하는 업무지갑을 모두 가져옴
	var bizWlts []dbmlmafiacommon.BizWlt
	dbBizWlts := db.Table("biz_wlt").Where("utlz_dv_cd = 'BC00700003'").Order("regdt").Scan(&bizWlts)
	if err := dbBizWlts.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftCre-->dbBizWlts.Scan")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, ""
	}

	if dbBizWlts.RowsAffected == 0 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftCre-->dbBizWlts.Scan result")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, dbBizWlts.RowsAffected)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, ""
	}

	// redis에서 찾은 지갑번호(idx)가 실제 운영중인 업무지갑 갯수보다 큰 경우
	if idx >= len(bizWlts) {
		idx = 0
	}
	bizWltRegID := bizWlts[idx].BizWltRegId
	bizWltAddr := "0x" + bizWlts[idx].WltAddr

	// 스마트컨트랙트 정보 가져옴
	var smctrtInfo dbmlmafianft.SmctrtInfo
	dbSmctrtInfo := db.Table("smctrt_info").Where("smctrt_addr = ? AND smctrt_st_cd = 'BC00400001' AND blkchn_dv_cd = ?", pCartNftMintReq.SmctrtAddr, pCartNftMintReq.BlkchnDvCd).Order("regdt DESC").Take(&smctrtInfo)
	if err := dbSmctrtInfo.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftCre-->dbSmctrtInfo.Take", "smartcontract_code", pCartNftMintReq.SmctrtAddr)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, ""
	}

	keyPath := filepath.Join(pCartNftMintReq.BlkchnDvCd, bizWltAddr, bizWltAddr+".json")
	password, errMsg := klaytnsdkutility.GetPassword(bizWlts[idx].WltPsw, bcnmafiacommon.Wk)
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftCre-->GetPassword")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, errMsg)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, ""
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
	refValueInt, parseIntErr := strconv.ParseInt(pCartNftMintReq.CartNftCtgrRefnValue, 10, 0)
	if parseIntErr != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftCre-->ParseInt", "grade", pCartNftMintReq.CartNftCtgrRefnValue)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, parseIntErr.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, ""
	}
	var grade uint8
	if 0 <= refValueInt && refValueInt <= math.MaxUint8 {
		grade = uint8(refValueInt)
	} else {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftCre-->type cast int64 to uint8 failed", "grade", pCartNftMintReq.CartNftCtgrRefnValue)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, parseIntErr.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, ""
	}

	txInfo, errMsg := klaytnsdkservice.ExecTx(execTxInfo, pWeb3client, common.HexToAddress(bizWltAddr), big.NewInt(1), grade)
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftCre-->ExecTx", "execTxInfo", execTxInfo, "to", bizWltAddr, "grade", grade)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, errMsg)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, ""
	}

	time.Sleep(time.Second * 10) // klay mint 지연 시간 발생 : 민팅 오류 발생으로 추가함

	var (
		txStatus = bcnmafiacommon.TxStatusP
		receipt  *klaytnsdkbmlcommon.ReceiptNew
		err      error
	)

	for i := 0; i < 3; i++ {
		time.Sleep(1 * time.Second)

		isChecked, _ := klaytnsdkservice.CheckTxHash(txInfo, pWeb3client)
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
	nftCrdRegId := utility.MakeBizID("CN", 4)
	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "CartNftCre-->nftCrdRegId=", nftCrdRegId)

	// 카르텔NFT번호 생성
	cartNftNo := utility.MakeBizNumber("CN", 18)
	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "CartNftCre-->cartNftNo=", cartNftNo)

	// 트랜잭션 Start
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 카르텔 NFT 생성
	cartNft := dbmlmafiacart.CartNft{
		CartNftRegId:     nftCrdRegId,                      //카르텔NFT등록ID
		CartRegId:        pCartNftMintReq.CartRegId,        //카르텔등록ID
		CartMingNftRegId: "",                               //카르텔민팅NFT등록ID
		CartNftKindRegId: pCartNftMintReq.CartNftKindRegId, //카르텔NFT종류등록ID
		SaleNftCrdRegId:  pCartNftMintReq.SaleNftCrdRegId,  //판매NFT카드등록ID
		CartNftNo:        cartNftNo,                        //카르텔NFT번호
		CartNftIssNo:     "",                               //카르텔NFT발행번호
		CartNftIssSeq:    0,                                //카르텔NFT발행SEQ
		CartNftNm:        pCartNftMintReq.CartNftNm,        //카르텔NFT명
		CartNftDestn:     pCartNftMintReq.CartNftDestn,     //카르텔NFT설명
		CartNftStCd:      "",                               //카르텔NFT상태코드
		BizWltRegId:      bizWltRegID,                      //업무지갑등록ID
		BlkchnDvCd:       pCartNftMintReq.BlkchnDvCd,       //블록체인구분코드
		SmctrtRegId:      smctrtInfo.SmctrtRegId,           //스마트컨트랙트등록ID
		TrsnId:           "",                               //트랜잭션ID
		NftTknId:         0,                                //NFT토큰ID
		CurOwnrMmbRegId:  "",                               //현재소유자회원등록ID
		CmbnRcgnValue:    pCartNftMintReq.CmbnRcgnValue,    //조합식별값
		Regdt:            srvrTime,                         //등록일
		Regr:             "",                               //등록자
		LrgqRegSeq:       pCartNftMintReq.LrgqRegSeq,       //대량등록SEQ
		DupCunt:          pCartNftMintReq.DupCunt,          //중복개수
	}

	switch txStatus {
	case bcnmafiacommon.TxStatusP:
		// pending일 때 처리
		cartNft.TrsnId = txInfo.Hash.String()[2:]
		cartNft.CartNftStCd = "NF00300008"

		hashString := txInfo.Hash.Hex()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogInfo, "CartNftCre-->pending job", hashString+" is pending")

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
						utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftCre-->ParseInt(tokenId)", "param.Value", param.Value)
						utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
						return false, bcncommon.E000100001, bcncommon.E000100001Msg, ""
					}

					cartNft.NftTknId = _tokenId
					break
				}
			}
			cartNft.TrsnId = txInfo.Hash.String()[2:]
			cartNft.CartNftStCd = "NF00300003"
		}
	case bcnmafiacommon.TxStatusF:
		// 실패일 때 처리
		cartNft.TrsnId = txInfo.Hash.String()[2:]
		cartNft.CartNftStCd = "NF00300010"
	}

	// 업무지갑 밸런스 가져옴
	balance, err := pWeb3client.GetBalance(context.TODO(), bizWltAddr, nil)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftCre-->GetBalance", "biz_wlt_addr", bizWltAddr)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, ""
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
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftCre-->>NewFromString", "balance", coinTknBalance)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, ""
	}

	// 업무 지갑에 보유코인수량 변경 반영
	dbBizWltUpdateTransfer := tx.Table("biz_wlt").Where("biz_wlt_reg_id = ? AND blkchn_dv_cd = ?", bizWlts[idx].BizWltRegId, bcnmafiacommon.ChainKlaytn).UpdateColumns(map[string]interface{}{
		"hold_coin_qnt": holdBalance,
		"moddt":         srvrTime,
		"modifr":        "",
	})

	if err := dbBizWltUpdateTransfer.Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftCre-->dbBizWltUpdateTransfer UpdateColumns", "biz_wlt_reg_id", bizWlts[idx].BizWltRegId, "hold_coin_qnt", holdBalance.String())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, ""
	}

	// 카르텔NFT 정보 생성
	if err := tx.Create(&cartNft).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftCre-->dbmlmafianft.NftCrd", cartNft)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
		tx.Rollback()
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, ""
	}

	// 카르텔 NFT 카테고리 맵핑 정보 생성
	cartNftCtgrMapp := dbmlmafiacart.CartNftCtgrMapp{
		CartNftRegId:     nftCrdRegId,                      //카르텔NFT등록ID
		CartNftCtgrRegId: pCartNftMintReq.CartNftCtgrRegId, //카르텔nft카테고리등록id
		Regdt:            srvrTime,                         //등록일
		Regr:             "",                               //등록자
	}
	if err := tx.Create(&cartNftCtgrMapp).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftCre-->cartNftCtgrMapp create err", cartNftCtgrMapp)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
		tx.Rollback()
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, ""
	}

	// 트랜잭션 COMMIT or 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftCre-->Commit Error")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, txErr.Error())
		return false, bcnmafiamngcommon.ME000400008, bcnmafiamngcommon.ME000400008Msg, ""
	}

	// 회신 정보 생성

	// 다음 업무지갑을 가져올 수 있도록 idx를 1만큼 증가
	idx++
	setKeyErr := rClient.SetKey(bizWltRedisKey, idx, 0)
	// 에러이지만 업무지갑 분배 실패를 서비스동작 실패로 볼 이유는 없으므로 로그만 생성
	if setKeyErr != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftCre-->SetKey", setKeyErr.Error())
	}

	return true, "", "", cartNftNo

}

// CartNftImgCre : 카르텔 NFT 이미지 생성
// @Summary :
// @Description :
func CartNftImgCre(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pMafCrdMingInfo dbmlmafianft.MafCrdMingInfo, pIssQnt int, pNftCrdGrdCd string) (bool, string, string, string, string) {

	var mafCrdItemCmbn dbmlmafianft.MafCrdItemCmbn     // 마피아카드아이템조합 정보
	var mafCrdItemList []dbmlmafianft.MafCrdItem       // 마피아카드아이템 정보
	var mafCrdItemImgList []dbmlmafianft.MafCrdItemImg // 마피아카드아이템이미지 정보

	// 마피아 카드 아이템 조합 정보 랜덤 조회
	dmcic := db.Select("mcic.maf_crd_item_cmbn_reg_id,mcic.maf_crd_item_cmbn_nm, mcic.maf_crd_item_cmbn_st_cd, mcic.maf_crd_item_cmbn_cd")
	dmcic = dmcic.Table("cnft.maf_crd_item_cmbn mcic")
	dmcic = dmcic.Where("mcic.maf_crd_item_cmbn_reg_id in (select maf_crd_item_cmbn_reg_id from maf_crd_item_cmbn_apcl_crd mcicac where mcicac.nft_crd_dv_cd = ?)", pMafCrdMingInfo.NftCrdDvCd)
	dmcic = dmcic.Order("RAND()").Limit(1)
	if err := dmcic.Take(&mafCrdItemCmbn).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftImgCre-->mafCrdItemCmbn-", mafCrdItemCmbn)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, "", ""
	}

	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafCrdMing-->mafCrdItemCmbn", mafCrdItemCmbn)

	// 마피아카드아이템 목록 조회
	dmci := db.Select("maf_crd_item_cmbn_reg_id, seq, maf_crd_item_ctgr_cd")
	dmci = dmci.Table("maf_crd_item")
	dmci = dmci.Where("maf_crd_item_cmbn_reg_id = ?", mafCrdItemCmbn.MafCrdItemCmbnRegId)
	dmci = dmci.Order("seq")
	if err := dmci.Scan(&mafCrdItemList).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftImgCre-->mafCrdItemList-", mafCrdItemList)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, "", ""
	}

	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafCrdMing-->mafCrdItemList", mafCrdItemList)

	for _, val := range mafCrdItemList {

		var mafCrdItemImg dbmlmafianft.MafCrdItemImg // 마피아카드아이템이미지 정보

		// 마피아카드아이템이미지 랜덤 조회 : 마피아카드아이템 랜덤 목록에 추가
		dmci := db.Select("maf_crd_item_ctgr_cd, maf_crd_item_cd, item_seq, img_nm")
		dmci = dmci.Table("maf_crd_item_img")
		dmci = dmci.Where("maf_crd_item_ctgr_cd = ?", val.MafCrdItemCtgrCd)
		dmci = dmci.Order("RAND()").Limit(1)
		if err := dmci.Take(&mafCrdItemImg).Error; err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftImgCre-->mafCrdItemList->val.MafCrdItemCtgrCd", val.MafCrdItemCtgrCd)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftImgCre-->mafCrdItemList->mafCrdItemImg", mafCrdItemImg)
			return false, bcncommon.E000100001, bcncommon.E000100001Msg, "", ""
		}

		mafCrdItemImgList = append(mafCrdItemImgList, mafCrdItemImg)

		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafCrdMing-->mafCrdItemImg", mafCrdItemImg)
	}

	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafCrdMing-->mafCrdItemImgList", mafCrdItemImgList)

	// 마피아카드아이템 랜덤 목록 이미지 병합 loop
	var iCnt int = 0
	var baseImage []*gim.Grid
	var mergeImages []*gim.Grid

	for _, itemImg := range mafCrdItemImgList {

		if iCnt == 0 {
			if len(itemImg.ImgNm) > 0 {
				baseImage = []*gim.Grid{
					{
						ImageFilePath: app.GetConfig().LocalUploadFilePath + "/mafiacarditemimage/" + itemImg.ImgNm,
					},
				}
			} else {
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftImgCre-->pMafCrdItemImgList->baseImage", baseImage)
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftImgCre-->pMafCrdItemImgList->mergeImages", mergeImages)
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftImgCre-->pMafCrdItemImgList->len(itemImg.ImgNm)", itemImg.ImgNm)
				return false, bcncommon.E000100001, bcncommon.E000100001Msg, "", ""
			}
		} else {
			curMergeImages := gim.Grid{
				ImageFilePath: app.GetConfig().LocalUploadFilePath + "/mafiacarditemimage/" + itemImg.ImgNm,
				OffsetX:       0,
				OffsetY:       0,
			}

			mergeImages = append(mergeImages, &curMergeImages)
		}

		iCnt++
	}

	baseImage[0].Grids = mergeImages

	rgba, err := gim.New(baseImage, 1, 1).Merge()
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftImgCre-->pMafCrdItemImgList->gim", err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, "", ""
	}

	// save the output to jpg or png
	var curImgFileNmCreTmp string = "" // 임시 생성 이미지 파일명
	curImgFileNmCreTmp = app.GetConfig().LocalUploadFilePath + "/cartnftimage/" + pNftCrdGrdCd + strconv.Itoa(pIssQnt) + ".png"
	file, err := os.Create(curImgFileNmCreTmp)

	err = png.Encode(file, rgba)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftImgCre-->pMafCrdItemImgList->gim->png.Encode", err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, "", ""
	}

	// 병합 이미지 Hash 생성
	curImgFile, fileErr := os.ReadFile(curImgFileNmCreTmp)
	if fileErr != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftImgCre-->ReadFile", fileErr.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, "", ""
	}

	fileHasher := sha512.New()
	fileHasher.Write(curImgFile)
	imgHash := hex.EncodeToString(fileHasher.Sum(nil))

	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "CartNftImgCre-->pMafCrdItemImgList->h.Sum(nil)", imgHash)

	// 기 등록 Hash 체크
	var hashCnt int64 = 0
	db.Table("cart_nft").Where("cmbn_rcgn_value = ?", imgHash).Count(&hashCnt)

	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "CartNftImgCre-->hashCnt", hashCnt)

	// 기 등록된 조합식별값(hash) 체크
	if hashCnt > 0 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftImgCre-->hashCnt", hashCnt)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, "", ""
	}

	return true, "", "", curImgFileNmCreTmp, imgHash
}

// MafCrdMing : 마피아 카드 민팅 json 체크
// @Summary :
// @Description :
func MafCrdMingCheck() {
	for i := 2791; i <= 5179; i++ {
		var localJson string = "./tempfile/mafiajsons/CH20230130325971jYuv/" + strconv.Itoa(i) + ".json"
		curJsonFile, fileErr := os.ReadFile(localJson)
		if fileErr != nil {
			utility.PrintLog("", bcncommon.SystemLogError, "MafCrdMingCheck-->localJson:", localJson)
		}

		utility.PrintLog("", bcncommon.SystemLogDebug, "MafCrdMingCheck-->curJsonFile:", curJsonFile)
	}
}

// UninCrdImgChg : 유니온 카드 이미지 변경
// @Summary :
// @Description :
func UninCrdImgChg(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo) (rslt bool, errCd string, errMsg string) {

	var (
		uninCrdImgJobStatList []dbmlmafianft.UninCrdImgJobStat // 유니온카드이미지작업현황
	)

	// 유니온카드이미지작업현황 테이블 조회
	d := db.Select("nft_crd_grd_cd,job_tot_qnt,job_cur_qnt")
	d = d.Table("unin_crd_img_job_stat")
	d = d.Order("nft_crd_grd_cd")
	rows, err := d.Scan(&uninCrdImgJobStatList).Rows()
	defer func(rows *sql.Rows) {
		err := rows.Close()
		if err != nil {
			return
		}
	}(rows)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "UninCrdImgChg-->uninCrdImgJobStatList", err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 민팅 현황 테이블 loop
	for rows.Next() {

		var uninCrdImgJobStat dbmlmafianft.UninCrdImgJobStat // 유니온카드민팅정보

		err := db.ScanRows(rows, &uninCrdImgJobStat)
		if err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "UninCrdImgChg-->uninCrdImgJobStat", err.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		//유니온카드대상이미지 목록
		type uninCrdTgtImg struct {
			NftCrdRegId    string `json:"nft_card_reg_id" gorm:"column:nft_crd_reg_id"`      //NFT카드등록ID
			NftCrdNo       string `json:"nft_card_number" gorm:"column:nft_crd_no"`          //NFT카드번호
			NftCrdIssSeq   string `json:"nft_card_number" gorm:"column:nft_crd_iss_seq"`     //NFT카드발급SEQ
			ImgLogicPath   string `json:"img_logic_path" gorm:"column:img_logic_path"`       //이미지논리경로
			ImgAwsFilePath string `json:"img_aws_file_path" gorm:"column:img_aws_file_path"` //이미지논리경로
		}

		var uninCrdTgtImgList []uninCrdTgtImg

		//https://mafia-d-file.s3.ap-northeast-2.amazonaws.com/
		//https://mafia-r-file.s3.ap-northeast-2.amazonaws.com/

		// 유니온 카드 이미지 생성 대상 목록 조회
		dCrdTgtImg := db.Select("nc.nft_crd_reg_id , nc.nft_crd_no , nc.nft_crd_iss_seq, nci.img_logic_path, SUBSTRING_INDEX( nci.img_logic_path, 'https://mafia-r-file.s3.ap-northeast-2.amazonaws.com/', -1) as img_aws_file_path")
		dCrdTgtImg = dCrdTgtImg.Table("nft_crd nc")
		dCrdTgtImg = dCrdTgtImg.Joins("inner join nft_crd_img nci on nci.nft_crd_reg_id = nc.nft_crd_reg_id and nc.nft_crd_dv_cd = 'NF00100005' and nc.nft_crd_st_cd in ('NF00300003','NF00300004','NF00300005','NF00300011','NF00300012','NF00300009')")
		dCrdTgtImg = dCrdTgtImg.Where("length(nci.img_logic_path) > 0")
		dCrdTgtImg = dCrdTgtImg.Where("nc.nft_crd_grd_cd = ?", uninCrdImgJobStat.NftCrdGrdCd)
		dCrdTgtImg = dCrdTgtImg.Order("nc.nft_tkn_id")
		if err := dCrdTgtImg.Scan(&uninCrdTgtImgList).Error; err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "UninCrdImgChg-->uninCrdTgtImgList-", uninCrdTgtImgList)
			return false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		for _, itemCrdTgtImg := range uninCrdTgtImgList {

			var cartNftImgCreUrl string
			var cartNftImgHash string

			for i := 0; i < 99999; i++ {
				var uninCrdImgCtgrList []dbmlmafianft.UninCrdImgCtgr
				var uninCrdImgFileList []dbmlmafianft.UninCrdImgFile

				// 유니온 카드 이미지 카테고리 목록 조회
				dUninCrdImgCtgr := db.Select("nft_crd_grd_cd, ctgr_nm, lyr_no")
				dUninCrdImgCtgr = dUninCrdImgCtgr.Table("unin_crd_img_ctgr")
				dUninCrdImgCtgr = dUninCrdImgCtgr.Where("nft_crd_grd_cd = ?", uninCrdImgJobStat.NftCrdGrdCd)
				dUninCrdImgCtgr = dUninCrdImgCtgr.Order("lyr_no")
				if err := dUninCrdImgCtgr.Scan(&uninCrdImgCtgrList).Error; err != nil {
					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "UninCrdImgChg-->uninCrdImgCtgrList-", uninCrdImgCtgrList)
					return false, bcncommon.E000100001, bcncommon.E000100001Msg
				}

				for _, itemUninCrdImgCtgr := range uninCrdImgCtgrList {

					var uninCrdImgFile dbmlmafianft.UninCrdImgFile

					// 유니온 카드 이미지 파일 레이어 별 랜덤 정보 수집
					dNftcrd := db.Select("nft_crd_grd_cd, ctgr_nm, file_nm, file_path")
					dNftcrd = dNftcrd.Table("unin_crd_img_file")
					dNftcrd = dNftcrd.Where("nft_crd_grd_cd = ?", itemUninCrdImgCtgr.NftCrdGrdCd)
					dNftcrd = dNftcrd.Where("ctgr_nm = ?", itemUninCrdImgCtgr.CtgrNm)
					if err := dNftcrd.Order("RAND()").Limit(1).Take(&uninCrdImgFile).Error; err != nil {
						utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "UninCrdImgChg-->uninCrdImgFile", err.Error())
						return false, bcncommon.E000100001, bcncommon.E000100001Msg
					}

					uninCrdImgFileList = append(uninCrdImgFileList, uninCrdImgFile)
				}

				// 유니온 카드 이미지 레이어 병합
				imgCreResultFlag, imgCreErrCd, imgCreErrMsg, cartNftImgCreUrlTmp, cartNftImgHashTmp := uninCrdChgImgCre(pAdmnInfo, uninCrdImgJobStat.NftCrdGrdCd, itemCrdTgtImg.NftCrdNo, uninCrdImgFileList)
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafCrdMing-->UninCrdImgChg->ImgCreResultFlag", imgCreResultFlag)
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafCrdMing-->UninCrdImgChg->imgCreErrCd", imgCreErrCd)
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafCrdMing-->UninCrdImgChg->imgCreErrMsg", imgCreErrMsg)
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafCrdMing-->UninCrdImgChg->cartNftImgCreUrlTmp", cartNftImgCreUrlTmp)
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafCrdMing-->UninCrdImgChg->cartNftImgHashTmp", cartNftImgHashTmp)

				if !imgCreResultFlag {
					continue
				} else {
					// 병합 이미지 해시 중복 체크
					var hashCnt int64 = 0
					db.Table("unin_crd_job_nft_info").Where("img_hash = ?", cartNftImgHashTmp).Count(&hashCnt)

					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "UninCrdImgChg-->hashCnt", hashCnt)

					// 기 등록된 조합식별값(hash) 체크
					if hashCnt > 0 {
						continue
					} else {
						cartNftImgCreUrl = cartNftImgCreUrlTmp
						cartNftImgHash = cartNftImgHashTmp
						utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "UninCrdImgChg-->uninCrdChgImgCre->cartNftImgCreUrl", cartNftImgCreUrl)
						utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "UninCrdImgChg-->uninCrdChgImgCre->cartNftImgHash", cartNftImgHash)
						break
					}
				}
			}

			// DB 시간 조회
			srvrTime, _ := utility.GetSrvrTime(db)

			// 유니온카드작업NFT정보 조회
			var uninCrdJobNftInfo dbmlmafianft.UninCrdJobNftInfo // 유니온카드민팅정보
			dNftcrd := db.Select("nft_crd_reg_id, chg_bef_img_path, chg_af_img_path, img_hash, rflc_yn")
			dNftcrd = dNftcrd.Table("unin_crd_job_nft_info")
			dNftcrd = dNftcrd.Where("nft_crd_reg_id = ?", itemCrdTgtImg.NftCrdRegId)
			if err := dNftcrd.Take(&uninCrdJobNftInfo).Error; err != nil {
				// 유니온카드작업NFT정보 없으면 등록
				uninCrdJobNftInfoAdd := dbmlmafianft.UninCrdJobNftInfo{
					NftCrdRegId:   itemCrdTgtImg.NftCrdRegId,
					ChgBefImgPath: itemCrdTgtImg.ImgLogicPath,
					ChgAfImgPath:  cartNftImgCreUrl,
					ImgHash:       cartNftImgHash,
					RflcYn:        "N",
					Regdt:         srvrTime,
				}
				if err := db.Create(&uninCrdJobNftInfoAdd).Error; err != nil {
					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "UninCrdImgChg-->uninCrdJobNftInfoAdd create err", uninCrdJobNftInfoAdd)
					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
					return false, bcncommon.E000100001, bcncommon.E000100001Msg
				}
			}

			//var curImgUrl string = cartNftImgCreUrl

			// 이미지 교체
			fImage, err := os.Open(cartNftImgCreUrl) // 업로드 이미지 생성
			imageS3Client := utility.AwsS3Client()
			imageUploader := manager.NewUploader(imageS3Client)

			uploadOutput, err := imageUploader.Upload(context.TODO(), &s3.PutObjectInput{
				Bucket: aws.String(app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile]),
				Key:    aws.String(itemCrdTgtImg.ImgAwsFilePath),
				Body:   fImage,
			})
			if err != nil {
				return false, bcncommon.E000100001, bcncommon.E000100001Msg
			}

			curImgUrl := uploadOutput.Location
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "UninCrdImgChg-->curImgUrl", curImgUrl)

			if strings.Compare(curImgUrl, itemCrdTgtImg.ImgLogicPath) == 0 {
				// 유니온카드작업NFT정보 업데이트
				err = db.Exec(`
									UPDATE cnft.unin_crd_job_nft_info SET
									chg_af_img_path = ? ,
									img_hash = ? ,
				                  	rflc_yn = 'Y',
									moddt = NOW()
									WHERE nft_crd_reg_id = ?`, curImgUrl, cartNftImgHash, itemCrdTgtImg.NftCrdRegId).Error
				if err != nil {
					return false, bcncommon.E000100001, bcncommon.E000100001Msg
				}

				// 유니온카드이미지작업상태정보 업데이트
				err = db.Exec(`
									UPDATE cnft.unin_crd_img_job_stat SET
									job_cur_qnt = job_cur_qnt + 1,
									moddt = NOW()
									WHERE nft_crd_grd_cd = ?`, uninCrdImgJobStat.NftCrdGrdCd).Error
				if err != nil {
					return false, bcncommon.E000100001, bcncommon.E000100001Msg
				}
			} else {
				return false, bcncommon.E000100001, "aws image file url is not match"
			}
		}

	}

	return true, "", ""
}

// uninCrdChgImg : 유니온카드 변경 이미지 생성
// @Summary :
// @Description :
func uninCrdChgImgCre(pAdmnInfo bmlmafiamnglgn.AdmnInfo, pNftCrdGrdCd string, pNftCrdNo string, pImgList []dbmlmafianft.UninCrdImgFile) (bool, string, string, string, string) {

	// 마피아카드아이템 랜덤 목록 이미지 병합 loop
	var iCnt int = 0
	var baseImage []*gim.Grid
	var mergeImages []*gim.Grid

	for _, itemImg := range pImgList {

		if iCnt == 0 {
			if len(itemImg.FileNm) > 0 {
				baseImage = []*gim.Grid{
					{
						ImageFilePath: app.GetConfig().LocalTempFilePath + "/union/" + itemImg.FilePath,
					},
				}
			} else {
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "uninCrdChgImgCre-->pImgList->len(itemImg.FilePath)", itemImg.FilePath)
				return false, bcncommon.E000100001, bcncommon.E000100001Msg, "", ""
			}
		} else {
			curMergeImages := gim.Grid{
				ImageFilePath: app.GetConfig().LocalTempFilePath + "/union/" + itemImg.FilePath,
				OffsetX:       0,
				OffsetY:       0,
			}

			mergeImages = append(mergeImages, &curMergeImages)
		}

		iCnt++
	}

	baseImage[0].Grids = mergeImages

	rgba, err := gim.New(baseImage, 1, 1).Merge()
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "uninCrdChgImgCre-->pImgList->gim", err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, "", ""
	}

	// save the output to jpg or png
	var curImgFileNmCreTmp string = "" // 임시 생성 이미지 파일명
	curImgFileNmCreTmp = app.GetConfig().LocalUploadFilePath + "/unionimagechg/" + pNftCrdGrdCd + "/" + pNftCrdNo + ".png"
	file, err := os.Create(curImgFileNmCreTmp)

	err = png.Encode(file, rgba)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "uninCrdChgImgCre-->pImgList->gim->png.Encode", err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, "", ""
	}

	// 병합 이미지 Hash 생성
	curImgFile, fileErr := os.ReadFile(curImgFileNmCreTmp)
	if fileErr != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "uninCrdChgImgCre-->ReadFile", fileErr.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, "", ""
	}

	fileHasher := sha512.New()
	fileHasher.Write(curImgFile)
	imgHash := hex.EncodeToString(fileHasher.Sum(nil))

	return true, "", "", curImgFileNmCreTmp, imgHash
}

// UninCrdAirdp : 유니온카드 에어드롭
// @Summary :
// @Description :
func UninCrdAirdp(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo) (bool, string, string) {
	// mmbUninCrdHoldStatInfo : 회원유니온카드보유현황
	type mmbUninCrdHoldStatInfo struct {
		MmbRegId    string `json:"member_reg_id" gorm:"column:mmb_reg_id"`           //회원등록ID
		AirdpDvCd   string `json:"airdrp_div_code" gorm:"column:airdp_dv_cd"`        //에어드롭구분코드
		NftCrdGrdCd string `json:"nft_card_grade_code" gorm:"column:nft_crd_grd_cd"` //NFT카드등급코드
		NftCrdGrdNm string `json:"nft_card_grade_name" gorm:"column:nft_crd_grd_nm"` //NFT카드등급명
		BlkchnDvCd  string `json:"blockchain_div_code" gorm:"column:blkchn_dv_cd"`   //블록체인구분코드
		CoinTknCd   string `json:"coin_token_code" gorm:"column:coin_tkn_cd"`        //코인토큰코드
		HoldQnt     int    `json:"holding_quantity" gorm:"column:hold_qnt"`          //보유수량
		CoinQnt     int    `json:"coin_quantity" gorm:"column:coin_qnt"`             //코인수량
	}

	// mmbAirdp : 회원에어드롭
	type mmbAirdp struct {
		MmbRegId        string `json:"member_reg_id" gorm:"column:mmb_reg_id"`                    //회원등록ID
		WltRegSeq       int64  `json:"wallet_reg_seq" gorm:"column:wlt_reg_seq"`                  //지갑등록SEQ
		WltAddr         string `json:"wallet_address" gorm:"column:wlt_addr"`                     //지갑주소
		AirdpDvCd       string `json:"airdrp_div_code" gorm:"column:airdp_dv_cd"`                 //에어드롭구분코드
		BlkchnDvCd      string `json:"blockchain_div_code" gorm:"column:blkchn_dv_cd"`            //블록체인구분코드
		CoinTknCd       string `json:"coin_token_code" gorm:"column:coin_tkn_cd"`                 //코인토큰코드
		TotAirdpCoinQnt int    `json:"tot_airdrp_coin_quantity" gorm:"column:tot_airdp_coin_qnt"` //총에어드롭코인수량
	}

	var (
		mmbUninCrdHoldStatList []mmbUninCrdHoldStatInfo // 회원유니온카드보유현황목록
		mmbAirdpList           []mmbAirdp               // 회원에어드롭목록
	)

	// 에어드롭 대상 회원 정보와 회원 보유중인 유니온 카드 갯수, 유니온 카드 에어드롭 수량 정보 조회
	dHoldStat := db.Select("MI.mmb_reg_id, ucai.airdp_dv_cd, nc.nft_crd_grd_cd, cci.com_cd_nm as nft_crd_grd_nm, ucai.blkchn_dv_cd, ucai.coin_tkn_cd, count(*) as hold_qnt, ucai.coin_qnt")
	dHoldStat = dHoldStat.Table("nft_crd nc")
	dHoldStat = dHoldStat.Joins("inner join com_cd_info cci on nc.nft_crd_grd_cd = cci.com_cd")
	dHoldStat = dHoldStat.Joins("inner join mmb_info mi on mi.mmb_reg_id = nc.cur_ownr_mmb_reg_id")
	dHoldStat = dHoldStat.Joins("inner join unin_crd_airdp_info ucai on nc.nft_crd_grd_cd = ucai.nft_crd_grd_cd")
	dHoldStat = dHoldStat.Where("nc.nft_crd_st_cd in ('NF00300004', 'NF00300005', 'NF00300012')")
	//dHoldStat = dHoldStat.Where("mi.mmb_reg_id in ('M202212270221554fTsv','M2022122702562148Pf3')")
	dHoldStat = dHoldStat.Where("nc.nft_crd_dv_cd = 'NF00100005'")
	dHoldStat = dHoldStat.Group("MI.mmb_reg_id, ucai.airdp_dv_cd, nc.nft_crd_grd_cd")
	dHoldStat = dHoldStat.Order("MI.mmb_reg_id, ucai.airdp_dv_cd, nc.nft_crd_grd_cd")
	if err := dHoldStat.Scan(&mmbUninCrdHoldStatList).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "UninCrdAirdp-->mmbUninCrdHoldStatList-", mmbUninCrdHoldStatList)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 트랜잭션 생성
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	for _, mmbUninCrdHoldStatInfoTmp := range mmbUninCrdHoldStatList {

		// DB 시간 조회
		srvrTime, _ := utility.GetSrvrTime(db)

		// 회원 유니온 카드 에어드롭 정보 생성
		mmbUninCrdAirdp := dbmlmafiaadp.MmbUninCrdAirdp{
			AirdpDvCd:    mmbUninCrdHoldStatInfoTmp.AirdpDvCd,                                   //에어드롭구분코드
			NftCrdGrdCd:  mmbUninCrdHoldStatInfoTmp.NftCrdGrdCd,                                 //NFT카드등급코드
			BlkchnDvCd:   mmbUninCrdHoldStatInfoTmp.BlkchnDvCd,                                  //블록체인구분코드
			CoinTknCd:    mmbUninCrdHoldStatInfoTmp.CoinTknCd,                                   //코인토큰코드
			MmbRegId:     mmbUninCrdHoldStatInfoTmp.MmbRegId,                                    //회원등록ID
			HoldCnt:      mmbUninCrdHoldStatInfoTmp.HoldQnt,                                     //보유수
			CoinQnt:      mmbUninCrdHoldStatInfoTmp.CoinQnt,                                     //코인수량
			AirdpCoinQnt: mmbUninCrdHoldStatInfoTmp.CoinQnt * mmbUninCrdHoldStatInfoTmp.HoldQnt, //에어드롭코인수량
			Regdt:        srvrTime,
		}
		if err := tx.Create(&mmbUninCrdAirdp).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "UninCrdAirdp-->mmbUninCrdAirdp create err", mmbUninCrdAirdp)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg
		}
	}

	// 커밋
	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "UninCrdAirdp-->tx.Commit")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcncommon.E000100001Msg, err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 트랜잭션 생성
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	dMmbAirdp := db.Select("mw.mmb_reg_id, mw.wlt_reg_seq, mw.wlt_addr, muca.airdp_dv_cd, mw.blkchn_dv_cd, mw.coin_tkn_cd, sum(muca.airdp_coin_qnt) tot_airdp_coin_qnt")
	dMmbAirdp = dMmbAirdp.Table("mmb_wlt mw")
	dMmbAirdp = dMmbAirdp.Joins("inner join  mmb_info mi on mi.mmb_reg_id = mw.mmb_reg_id")
	dMmbAirdp = dMmbAirdp.Joins("inner join cnft.mmb_unin_crd_airdp muca on muca.mmb_reg_id = mw.mmb_reg_id and muca.blkchn_dv_cd = mw.blkchn_dv_cd and muca.coin_tkn_cd = mw.coin_tkn_cd")
	dMmbAirdp = dMmbAirdp.Group("mw.mmb_reg_id")
	dMmbAirdp = dMmbAirdp.Order("mw.mmb_reg_id")
	if err := dMmbAirdp.Scan(&mmbAirdpList).Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "UninCrdAirdp-->mmbAirdpList-", mmbAirdpList)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	for _, mmbAirdpTmp := range mmbAirdpList {

		// DB 시간 조회
		srvrTime, _ := utility.GetSrvrTime(db)

		// 회원 에어드롭 정보 생성
		mmbAirdp := dbmlmafiaadp.MmbAirdp{
			MmbRegId:  mmbAirdpTmp.MmbRegId,        //회원등록ID
			WltRegSeq: mmbAirdpTmp.WltRegSeq,       //지갑등록SEQ
			Paydt:     srvrTime,                    //지급일
			AirdpDvCd: mmbAirdpTmp.AirdpDvCd,       //에어드롭구분코드
			CoinQnt:   mmbAirdpTmp.TotAirdpCoinQnt, //코인수량
			Regdt:     srvrTime,                    //등록일
		}
		if err := tx.Create(&mmbAirdp).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "UninCrdAirdp-->mmbAirdp create err", mmbAirdp)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		// 구매자 회원 지갑 이력 생성
		err := tx.Exec(`
		INSERT INTO mmb_wlt_hist
		(
		mmb_reg_id,
		wlt_reg_seq,
		log_credt,
		wlt_hist_dv_cd,
		blkchn_dv_cd,
		coin_tkn_cd,
		wlt_nm,
		wlt_st_cd,
		prvkey_file_path,
		wlt_addr,
		wlt_psw,
		hold_coin_qnt,
		biz_wlt_reg_id,
		extn_wdrw_tcnt,
		extn_wdrw_proc_st_cd,
		extn_wdrw_proc_st_chgday,
		regdt,
		regr,
		moddt,
		modifr
		)
		SELECT mmb_reg_id,
		wlt_reg_seq,
		NOW(),
		'WL00800006',
		blkchn_dv_cd,
		coin_tkn_cd,
		wlt_nm,
		wlt_st_cd,
		prvkey_file_path,
		wlt_addr,
		wlt_psw,
		hold_coin_qnt,
		biz_wlt_reg_id,
		extn_wdrw_tcnt,
		extn_wdrw_proc_st_cd,
		extn_wdrw_proc_st_chgday,
		regdt,
		regr,
		moddt,
		modifr
		FROM mmb_wlt
		where mmb_reg_id = ?
		and wlt_reg_seq = ?
		`, mmbAirdpTmp.MmbRegId, mmbAirdpTmp.WltRegSeq).Error
		if err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "UninCrdAirdp-->mmbWltHist create err", mmbAirdpTmp.WltRegSeq)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcncommon.E000100001Msg, err.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		val, err := decimal.NewFromString(strconv.Itoa(mmbAirdpTmp.TotAirdpCoinQnt))
		if err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "UninCrdAirdp-->mmbWltHist create err", mmbAirdpTmp.WltRegSeq)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcncommon.E000100001Msg, err.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		// 회원 지갑 거래 정보 생성
		wltTrscInfo := dbmlmafiawlt.MmbWltTrscInfo{
			TrscRegId:     utility.MakeBizID("T", 5),
			BlkchnDvCd:    mmbAirdpTmp.BlkchnDvCd,
			CoinTknCd:     mmbAirdpTmp.CoinTknCd,
			WltTrscDvCd:   "WL00700004",
			TrmsDvCd:      "WL00200002",
			TrmsStCd:      bcnmafiacommon.TxStatusS,
			WdrwMmbRegId:  "",
			WdrwWltAddr:   "",
			RcvMmbRegId:   mmbAirdpTmp.MmbRegId,
			RcvWltAddr:    mmbAirdpTmp.WltAddr,
			SmctrtAddr:    "",
			TrmsCoin:      val,
			TrmsCoinComm:  decimal.Zero,
			TrsnId:        "",
			MmbRegId:      mmbAirdpTmp.MmbRegId,
			WltTrscNo:     utility.MakeBizNumber("W", 19),
			WltRegSeq:     mmbAirdpTmp.WltRegSeq,
			InoutDvCd:     "CM00600001",
			TrmsReqdt:     sql.NullTime{Time: srvrTime, Valid: true},
			Trmsdt:        sql.NullTime{Time: srvrTime, Valid: true},
			PlfrmTrmsComm: decimal.Zero,
		}
		if err := tx.Create(&wltTrscInfo).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "UninCrdAirdp-->wltTrscInfo create err", wltTrscInfo)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcncommon.E000100001Msg, err.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		// 회원 지갑 보유 수량 업데이트
		err = tx.Exec(`
		update mmb_wlt set
		hold_coin_qnt = hold_coin_qnt + ?,
		moddt = now(),
		modifr = ?
		where mmb_reg_id = ?
		and wlt_reg_seq = ?
		`, mmbAirdpTmp.TotAirdpCoinQnt, "SYS", mmbAirdpTmp.MmbRegId, mmbAirdpTmp.WltRegSeq).Error
		if err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "UninCrdAirdp-->mmb_wlt update err", mmbAirdpTmp.WltRegSeq)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcncommon.E000100001Msg, err.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

	}

	// 커밋
	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "UninCrdAirdp-->tx.Commit")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcncommon.E000100001Msg, err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}
	return true, "", ""
}

// DToDecimal wei to decimals
func DToDecimal(ivalue interface{}, decimals int) decimal.Decimal {
	value := new(big.Int)
	switch v := ivalue.(type) {
	case string:
		value.SetString(v, 10)
	case *big.Int:
		value = v
	}

	mul := decimal.NewFromFloat(float64(10)).Pow(decimal.NewFromFloat(float64(decimals)))
	num, _ := decimal.NewFromString(value.String())
	result := num.Div(mul)

	return result
}

func connectToEthereum() (*ethclient.Client, error) {
	// Replace this URL with the URL of the Ethereum network you want to connect to
	client, err := ethclient.Dial("https://mainnet.infura.io/v3/YOUR_INFURA_PROJECT_ID")
	if err != nil {
		return nil, err
	}
	return client, nil
}

func loadABI() (abi.ABI, error) {
	// Replace this with the address of the NFT contract you want to interact with
	contractAddress := common.HexToAddress("0x123456789...")
	client, err := connectToEthereum()
	if err != nil {
		return abi.ABI{}, err
	}

	// Load the contract's ABI
	bytecode, err := client.CodeAt(context.Background(), contractAddress, nil)
	if err != nil {
		return abi.ABI{}, err
	}

	contractAbi, err := abi.JSON(strings.NewReader(string(bytecode)))
	if err != nil {
		return abi.ABI{}, err
	}

	return contractAbi, nil
}

// PolygonNft : 폴리곤 NFT
// @Summary :
// @Description :
func PolygonNft(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo) (rslt bool, errCd string, errMsg string) {

	// Attribute : Json Attribute
	type Attribute struct {
		TraitType string `json:"trait_type"`
		AttValue  string `json:"value"`
	}

	// NftJsonInfo : Json
	type NftJsonInfo struct {
		NftName     string      `json:"name"`
		Description string      `json:"description"`
		ImageURL    string      `json:"image"`
		Attributes  []Attribute `json:"attributes"`
	}

	var (
		extnMingNftRegList []dbmlmafianft.ExtnMingNftReg
	)

	// 외부민팅NFT등록 조회
	dExtnMingNftReg := db.Select("cart_reg_id, cart_nft_kind_reg_id, cart_nft_ctgr_reg_id, biz_wlt_reg_id, smctrt_reg_id, tkn_id, trsn_id, url")
	dExtnMingNftReg = dExtnMingNftReg.Table("extn_ming_nft_reg")
	dExtnMingNftReg = dExtnMingNftReg.Order("tkn_id")
	if err := dExtnMingNftReg.Scan(&extnMingNftRegList).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonNft-->extnMingNftRegList", extnMingNftRegList)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 트랜잭션 Start
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	for _, extnMingNftRegInfo := range extnMingNftRegList {
		var nftJsonInfo NftJsonInfo
		err := json.Unmarshal(httpGet(extnMingNftRegInfo.Url), &nftJsonInfo)
		if err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonNft-->nftJsonInfo Unmarshal", err.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		// 카르텔 NFT DB 생성

		// 등록ID 생성
		nftCrdRegId := utility.MakeBizID("CN", 4)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "CartNftCre-->nftCrdRegId=", nftCrdRegId)

		// 카르텔NFT번호 생성
		cartNftNo := utility.MakeBizNumber("CN", 18)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "CartNftCre-->cartNftNo=", cartNftNo)

		// DB 시간 조회
		srvrTime, _ := utility.GetSrvrTime(db)

		// 카르텔 NFT 생성
		cartNft := dbmlmafiacart.CartNft{
			CartNftRegId:     nftCrdRegId,                         //카르텔NFT등록ID
			CartRegId:        extnMingNftRegInfo.CartRegId,        //카르텔등록ID
			CartMingNftRegId: "",                                  //카르텔민팅NFT등록ID
			CartNftKindRegId: extnMingNftRegInfo.CartNftKindRegId, //카르텔NFT종류등록ID
			SaleNftCrdRegId:  "",                                  //판매NFT카드등록ID
			CartNftNo:        cartNftNo,                           //카르텔NFT번호
			CartNftIssNo:     "",                                  //카르텔NFT발행번호
			CartNftIssSeq:    0,                                   //카르텔NFT발행SEQ
			CartNftNm:        nftJsonInfo.NftName,                 //카르텔NFT명
			CartNftDestn:     nftJsonInfo.Description,             //카르텔NFT설명
			CartNftStCd:      "NF00300012",                        //카르텔NFT상태코드
			BizWltRegId:      extnMingNftRegInfo.BizWltRegId,      //업무지갑등록ID
			BlkchnDvCd:       "BC00100003",                        //블록체인구분코드
			SmctrtRegId:      extnMingNftRegInfo.SmctrtRegId,      //스마트컨트랙트등록ID
			TrsnId:           extnMingNftRegInfo.TrsnId,           //트랜잭션ID
			NftTknId:         extnMingNftRegInfo.TknId,            //NFT토큰ID
			CurOwnrMmbRegId:  "",                                  //현재소유자회원등록ID
			CmbnRcgnValue:    "",                                  //조합식별값
			Regdt:            srvrTime,                            //등록일
			Regr:             "",                                  //등록자
			LrgqRegSeq:       0,                                   //대량등록SEQ
			DupCunt:          0,                                   //중복개수
		}
		if err := tx.Create(&cartNft).Error; err != nil {
			tx.Rollback()
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonNft-->cartNft create err", cartNft)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcncommon.E000100001Msg, err.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		// 카르텔 NFT Image DB 생성
		// 카르텔 NFT 이미지 정보 생성
		cartNftImg := dbmlmafiacart.CartNftImg{
			CartNftRegId:  nftCrdRegId,          //카르텔NFT등록ID
			ImgResolCd:    "CM00300001",         //이미지해상도코드
			FilePhycPath:  "",                   //파일물리경로
			FileLogicPath: nftJsonInfo.ImageURL, //파일논리경로
			Regdt:         srvrTime,             //등록일
			Regr:          "",                   //등록자
		}
		if err := db.Create(&cartNftImg).Error; err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMing-->cartNftImg create err", cartNftImg)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		// 카르텔 NFT 카테고리 맵핑 정보 생성
		cartNftCtgrMapp := dbmlmafiacart.CartNftCtgrMapp{
			CartNftRegId:     nftCrdRegId,                         //카르텔NFT등록ID
			CartNftCtgrRegId: extnMingNftRegInfo.CartNftCtgrRegId, //카르텔nft카테고리등록id
			Regdt:            srvrTime,                            //등록일
			Regr:             "",                                  //등록자
		}
		if err := tx.Create(&cartNftCtgrMapp).Error; err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMing-->cartNftCtgrMapp create err", cartNftCtgrMapp)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		//// 이미지 파일 생성
		//var filePath string = "./tempfile/ynft/" + strconv.Itoa(int(extnMingNftRegInfo.TknId)) + ".png"
		//if !httpFileGetSave(nftJsonInfo.ImageURL, filePath) {
		//	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonNft-->nftJsonInfo Unmarshal", err.Error())
		//	return false, bcncommon.E000100001, bcncommon.E000100001Msg
		//}
		//utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "PolygonNft-->filePath", filePath)
		//
		//// 이미지 파일 S3 업로드
	}

	// 커밋
	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMing-->tx.Commit")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcncommon.E000100001Msg, err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	return true, "", ""
}

// PolygonNftPrbtCre :  윤지성 NFT 확률 정보 생성
// @Summary :
// @Description :
func PolygonNftPrbtCre(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo) (rslt bool, errCd string, errMsg string) {

	var (
		cartMingNftPrbtRegList []dbmlmafianft.CartMingNftPrbtReg
	)

	// 카르텔민팅NFT확률등록 조회
	dCartMingNftPrbtReg := db.Select("cart_nft_item_reg_id, cre_cnt")
	dCartMingNftPrbtReg = dCartMingNftPrbtReg.Table("cart_ming_nft_prbt_reg")
	if err := dCartMingNftPrbtReg.Scan(&cartMingNftPrbtRegList).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonNftPrbtCre-->cartMingNftPrbtRegList", cartMingNftPrbtRegList)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	for _, cartMingNftPrbtRegInfo := range cartMingNftPrbtRegList {

		var cartNftItemInfo dbmlmafianft.CartNftItemInfo
		var cartNftItemImg dbmlmafianft.CartNftItemImg

		// 카르텔NFT아이템정보 조회
		dCartNftItemInfo := db.Select(`
			cart_nft_item_reg_id, cart_nft_item_no, cart_nft_item_nm, cart_nft_item_destn, cart_nft_item_st_cd, cart_nft_item_eng_nm, cart_nft_item_rcgn_value, srt_seq, regdt, regr, moddt, modifr
			`)
		dCartNftItemInfo = dCartNftItemInfo.Table("cart_nft_item_info")
		dCartNftItemInfo = dCartNftItemInfo.Where("cart_nft_item_reg_id = ?", cartMingNftPrbtRegInfo.CartNftItemRegId)
		if err := dCartNftItemInfo.Find(&cartNftItemInfo).Error; err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonNftPrbtCre-->cartNftItemInfo", err.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		// 카르텔NFT아이템이미지 조회
		dCartNftItemImg := db.Select(`
			cart_nft_item_reg_id, cart_nft_item_img_seq, img_nm, img_logic_path, img_phyc_path, regdt, regr, moddt, modifr
			`)
		dCartNftItemImg = dCartNftItemImg.Table("cart_nft_item_img")
		dCartNftItemImg = dCartNftItemImg.Where("cart_nft_item_reg_id = ?", cartMingNftPrbtRegInfo.CartNftItemRegId)
		if err := dCartNftItemImg.Find(&cartNftItemImg).Error; err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonNftPrbtCre-->cartNftItemImg", err.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		for i := 1; i <= int(cartMingNftPrbtRegInfo.CreCnt-1); i++ {
			srvrTime, _ := utility.GetSrvrTime(db)

			var cartNftMingCtgrItemCnntInfo dbmlmafianft.CartNftMingCtgrItemCnntInfo

			// 카테고리 맵핑 정보 조회
			dCartNftItemImg := db.Select(`
			cart_nft_ming_ctgr_reg_id, cart_nft_item_reg_id, regdt, regr
			`)
			dCartNftItemImg = dCartNftItemImg.Table("cart_nft_ming_ctgr_item_cnnt_info")
			dCartNftItemImg = dCartNftItemImg.Where("cart_nft_item_reg_id = ?", cartMingNftPrbtRegInfo.CartNftItemRegId)
			if err := dCartNftItemImg.First(&cartNftMingCtgrItemCnntInfo).Error; err != nil {
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonNftPrbtCre-->cartNftMingCtgrItemCnntInfo", err.Error())
				return false, bcncommon.E000100001, bcncommon.E000100001Msg
			}

			// 등록ID 생성
			cartNftItemRegId := utility.MakeBizID("KI", 4)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "PolygonNftPrbtCre-->cartNftItemRegId=", cartNftItemRegId)

			// 카르텔NFT아이템번호 생성
			cartNftItemNo := utility.MakeBizNumber("CI", 18)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "PolygonNftPrbtCre-->cartNftItemNo=", cartNftItemNo)

			// 카르텔NFT아이템정보 생성
			cartNftItemInfoTmp := dbmlmafianft.CartNftItemInfo{
				CartNftItemRegId:     cartNftItemRegId,                     //카르텔NFT아이템등록ID
				CartNftItemNo:        cartNftItemNo,                        //카르텔NFT아이템번호
				CartNftItemNm:        cartNftItemInfo.CartNftItemNm,        //카르텔NFT아이템명
				CartNftItemDestn:     cartNftItemInfo.CartNftItemDestn,     //카르텔NFT아이템설명
				CartNftItemStCd:      cartNftItemInfo.CartNftItemStCd,      //카르텔NFT아이템상태코드
				CartNftItemEngNm:     cartNftItemInfo.CartNftItemEngNm,     //카르텔NFT아이템영문명
				CartNftItemRcgnValue: cartNftItemInfo.CartNftItemRcgnValue, //카르텔NFT아이템식별값
				SrtSeq:               cartNftItemInfo.SrtSeq,               //정렬순서
				Regdt:                srvrTime,                             // 등록일
				Regr:                 "",                                   // 등록자
			}
			if err := db.Create(&cartNftItemInfoTmp).Error; err != nil {
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonNftPrbtCre-->cartNftItemInfoTmp", err.Error())
				return false, bcncommon.E000100001, bcncommon.E000100001Msg
			}

			// 카르텔NFT아이템이미지 생성
			cartNftItemImgTmp := dbmlmafianft.CartNftItemImg{
				CartNftItemRegId:  cartNftItemRegId,            //카르텔NFT아이템등록ID
				CartNftItemImgSeq: int64(i),                    //카르텔NFT아이템이미지SEQ
				ImgNm:             cartNftItemImg.ImgNm,        //이미지명
				ImgLogicPath:      cartNftItemImg.ImgLogicPath, //이미지논리경로
				ImgPhycPath:       cartNftItemImg.ImgPhycPath,  //이미지물리경로
				Regdt:             srvrTime,                    // 등록일
				Regr:              "",                          // 등록자
			}
			if err := db.Create(&cartNftItemImgTmp).Error; err != nil {
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonNftPrbtCre-->cartNftItemImgTmp", err.Error())
				return false, bcncommon.E000100001, bcncommon.E000100001Msg
			}

			// 카르텔NFT카테고리맵핑 정보 생성
			cartNftMingCtgrItemCnntInfoTmp := dbmlmafianft.CartNftMingCtgrItemCnntInfo{
				CartNftMingCtgrRegId: cartNftMingCtgrItemCnntInfo.CartNftMingCtgrRegId, //카르텔NFT아이템등록ID
				CartNftItemRegId:     cartNftItemRegId,                                 //카르텔NFT아이템번호
				Regdt:                srvrTime,                                         // 등록일
				Regr:                 "",                                               // 등록자
			}
			if err := db.Create(&cartNftMingCtgrItemCnntInfoTmp).Error; err != nil {
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonNftPrbtCre-->cartNftMingCtgrItemCnntInfoTmp", err.Error())
				return false, bcncommon.E000100001, bcncommon.E000100001Msg
			}
		}
	}

	return true, "", ""
}

// ttp URL 경로의 Json 파일을 가져와서 리턴
func httpGet(pUrl string) []byte {

	// Json 파싱
	response, err := http.Get(pUrl)
	if err != nil {
		return nil
	}
	defer response.Body.Close()

	body, err := ioutil.ReadAll(response.Body)
	if err != nil {
		return nil
	}
	return body
}

// http URL 경로의 파일을 가져와서 로컬에 저장
func httpFileGetSave(pUrl string, pFilePath string) bool {

	// Send an HTTP GET request to the URL
	fileResponse, fileResponseerr := http.Get(pUrl)
	if fileResponseerr != nil {
		return false
	}
	defer fileResponse.Body.Close()

	// Create a new file to save the image
	file, fileErr := os.Create(pFilePath)
	if fileErr != nil {
		return false
	}
	defer file.Close()

	// Copy the image data from the response body to the file
	_, err := io.Copy(file, fileResponse.Body)
	if err != nil {
		return false
	}

	return true
}

// PolygonMinttMing : 폴리곤 민팅
// @Summary :
// @Description :
func PolygonMinttMing(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pClient web3.Client) (rslt bool, errCd string, errMsg string) {

	// RandCartNftItemImgInfo : 랜덤카르텔NFT아이템정보
	type RandCartNftItemImgInfo struct {
		CartNftItemNo        string `json:"cartl_nft_item_number" gorm:"column:cart_nft_item_no"`                    //카르텔NFT아이템번호
		CartNftItemNm        string `json:"cartl_nft_item_name" gorm:"column:cart_nft_item_nm"`                      //카르텔NFT아이템명
		CartNftItemDestn     string `json:"cartl_nft_item_desctn" gorm:"column:cart_nft_item_destn"`                 //카르텔NFT아이템설명
		CartNftItemStCd      string `json:"cartl_nft_item_state_code" gorm:"column:cart_nft_item_st_cd"`             //카르텔NFT아이템상태코드
		CartNftItemEngNm     string `json:"cartl_nft_item_eng_name" gorm:"column:cart_nft_item_eng_nm"`              //카르텔NFT아이템영문명
		CartNftItemRcgnValue string `json:"cartl_nft_item_recognition_value" gorm:"column:cart_nft_item_rcgn_value"` //카르텔NFT아이템식별값
		ImgNm                string `json:"img_name" gorm:"column:img_nm"`                                           //이미지명
		ImgLogicPath         string `json:"img_logic_path" gorm:"column:img_logic_path"`                             //이미지논리경로
		ImgPhycPath          string `json:"img_physl_path" gorm:"column:img_phyc_path"`                              //이미지물리경로
	}

	var (
		cartNftMingInfoList []dbmlmafianft.CartNftMingInfo     // 카르텔NFT민팅정보
		cartNftItemCmbnInfo dbmlmafianft.CartNftItemCmbnInfo   // 카르텔NFT아이템조합정보
		cartNftMingCtgrList []dbmlmafianft.CartNftMingCtgrInfo // 카르텔NFT민팅카테고리정보
	)

	// 민팅 현황 테이블 조회
	d := db.Select("cart_nft_ming_reg_id, cart_reg_id, cart_nft_kind_reg_id, cart_nft_ctgr_reg_id, smctrt_reg_id, cart_nft_ming_no, cart_nft_ming_nm, cart_nft_ming_destn, blkchn_dv_cd, cart_nft_ming_st_cd, nft_ming_dv_cd, nft_file_cre_dv_cd, nft_file_stog_dv_cd, nft_file_wdth_len, nft_file_vrtn_len, tot_ming_cunt, ming_cplt_cunt, regdt, regr, moddt, modifr")
	d = d.Table("cart_nft_ming_info")
	d = d.Where("cart_nft_ming_st_cd = 'NF02400002'")
	rows, err := d.Scan(&cartNftMingInfoList).Rows()
	defer func(rows *sql.Rows) {
		err := rows.Close()
		if err != nil {
			return
		}
	}(rows)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonMinttMing-->cartNftMingInfoList", err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 민팅 현황 테이블 loop
	for rows.Next() {
		var cartNftMingInfo dbmlmafianft.CartNftMingInfo // 마피아카드민팅정보

		err := db.ScanRows(rows, &cartNftMingInfo)
		if err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonMinttMing-->cartNftMingInfo", err.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		// 완료된 수량 이어서 민팅
		for issQnt := cartNftMingInfo.MingCpltCunt + 1; issQnt <= cartNftMingInfo.TotMingCunt; issQnt++ {

			//var newCart dbmlmafiacart.Cart       // 카르텔 정보
			//var newCartNft dbmlmafiacart.CartNft // 카르텔NFT 정보
			//var cartNftImgCreUrl string          // 카르텔NFT이미지생성 URL
			//var cartNftImgHash string            // 카르텔NFT이미지조합식별값
			var randCartNftItemImgInfoList []RandCartNftItemImgInfo     // 카르텔NFT아이템이미지목록
			var randCartNftItemImgInfoJsonList []RandCartNftItemImgInfo // 카르텔NFT아이템이미지목록
			var randCartNftItemImgInfoTmp RandCartNftItemImgInfo        // 카르텔NFT아이템이미지정보

			// 아이템 조합 정보 랜덤 조회  ====================================================================================================
			dmcnici := db.Select(`
			cnici.cart_nft_item_cmbn_reg_id, 
			cnici.cart_nft_item_cmbn_nm, 
			cnici.cart_nft_item_cmbn_st_cd, 
			cnici.cart_nft_item_cmbn_no, 
			cnici.cart_nft_item_cmbn_dv_cd,
			cnici.regdt, 
			cnici.regr,
			cnici.moddt,
			cnici.modifr
			`)
			dmcnici = dmcnici.Table("cart_nft_ming_info cnmi")
			dmcnici = dmcnici.Joins("inner join cart_ming_nft_item_cmbn_settp cmnics on cmnics.cart_nft_ming_reg_id = cnmi.cart_nft_ming_reg_id")
			dmcnici = dmcnici.Joins("inner join cart_nft_item_cmbn_info cnici on cnici.cart_nft_item_cmbn_reg_id = cmnics.cart_nft_item_cmbn_reg_id")
			dmcnici = dmcnici.Where("cnmi.cart_nft_ming_reg_id = ?", cartNftMingInfo.CartNftMingRegId)
			dmcnici = dmcnici.Order("RAND()").Limit(1)
			if err := dmcnici.Find(&cartNftItemCmbnInfo).Error; err != nil {
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonMinttMing-->cartNftItemCmbnInfo", cartNftItemCmbnInfo)
				return false, bcncommon.E000100001, bcncommon.E000100001Msg
			}

			// 카테고리 목록 조회  ====================================================================================================
			dmcnmci := db.Select(`
			cnmci.cart_nft_ming_ctgr_reg_id, 
			cnmci.ming_ctgr_no, 
			cnmci.ming_ctgr_nm, 
			cnmci.ming_ctgr_st_cd, 
			cnmci.ming_ctgr_eng_nm, 
			cnmci.ming_ctgr_rcgn_value, 
			cnmci.srt_seq		
			`)
			dmcnmci = dmcnmci.Table("cart_nft_ming_info cnmi")
			dmcnmci = dmcnmci.Joins("inner join cart_ming_nft_item_cmbn_settp cmnics on cnmi.cart_nft_ming_reg_id = cmnics.cart_nft_ming_reg_id")
			dmcnmci = dmcnmci.Joins("inner join cart_nft_item_cmbn_info cnici on cmnics.cart_nft_item_cmbn_reg_id = cnici.cart_nft_item_cmbn_reg_id")
			dmcnmci = dmcnmci.Joins("inner join cart_nft_ming_cmbn_cnnt_info cnmcci on cnici.cart_nft_item_cmbn_reg_id = cnmcci.cart_nft_item_cmbn_reg_id")
			dmcnmci = dmcnmci.Joins("inner join cart_nft_ming_ctgr_info cnmci on cnmcci.cart_nft_ming_ctgr_reg_id = cnmci.cart_nft_ming_ctgr_reg_id")
			dmcnmci = dmcnmci.Where("cnici.cart_nft_item_cmbn_reg_id = ?", cartNftItemCmbnInfo.CartNftItemCmbnRegId)
			dmcnmci = dmcnmci.Order("cnmci.srt_seq")
			ctgrRows, err := dmcnmci.Scan(&cartNftMingCtgrList).Rows()
			defer func(ctgrRows *sql.Rows) {
				err := ctgrRows.Close()
				if err != nil {
					return
				}
			}(ctgrRows)
			if err != nil {
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonMinttMing-->cartNftMingCtgrList", err.Error())
				return false, bcncommon.E000100001, bcncommon.E000100001Msg
			}

			// 카테고리 목록 loop
			for ctgrRows.Next() {

				var cartNftMingCtgrInfo dbmlmafianft.CartNftMingCtgrInfo // 카르텔NFT민팅카테고리정보

				err := db.ScanRows(ctgrRows, &cartNftMingCtgrInfo)
				if err != nil {
					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonMinttMing-->cartNftMingInfo", err.Error())
					return false, bcncommon.E000100001, bcncommon.E000100001Msg
				}

				// 아이템 이미지 정보 조회  ====================================================================================================
				dmcnii := db.Select(`
				cnii.cart_nft_item_no,
				cnii.cart_nft_item_nm,
				cnii.cart_nft_item_destn,
				cnii.cart_nft_item_st_cd,
				cnii.cart_nft_item_eng_nm,
				cnii.cart_nft_item_rcgn_value,
				cniimg.img_nm,
				cniimg.img_logic_path,
				cniimg.img_phyc_path
				`)
				dmcnii = dmcnii.Table("cart_nft_ming_info cnmi")
				dmcnii = dmcnii.Joins("inner join cart_ming_nft_item_cmbn_settp cmnics on cnmi.cart_nft_ming_reg_id = cmnics.cart_nft_ming_reg_id")
				dmcnii = dmcnii.Joins("inner join cart_nft_item_cmbn_info cnici on cmnics.cart_nft_item_cmbn_reg_id = cnici.cart_nft_item_cmbn_reg_id")
				dmcnii = dmcnii.Joins("inner join cart_nft_ming_cmbn_cnnt_info cnmcci on cnici.cart_nft_item_cmbn_reg_id = cnmcci.cart_nft_item_cmbn_reg_id")
				dmcnii = dmcnii.Joins("inner join cart_nft_ming_ctgr_info cnmci on cnmcci.cart_nft_ming_ctgr_reg_id = cnmci.cart_nft_ming_ctgr_reg_id")
				dmcnii = dmcnii.Joins("inner join cart_nft_ming_ctgr_item_cnnt_info cnmcici on cnmci.cart_nft_ming_ctgr_reg_id = cnmcici.cart_nft_ming_ctgr_reg_id")
				dmcnii = dmcnii.Joins("inner join cart_nft_item_info cnii on cnmcici.cart_nft_item_reg_id = cnii.cart_nft_item_reg_id")
				dmcnii = dmcnii.Joins("inner join cart_nft_item_img cniimg on cnii.cart_nft_item_reg_id = cniimg.cart_nft_item_reg_id")
				dmcnii = dmcnii.Where("cnmci.cart_nft_ming_ctgr_reg_id = ?", cartNftMingCtgrInfo.CartNftMingCtgrRegId)
				dmcnii = dmcnii.Order("RAND()").Limit(1)
				if err := dmcnii.Find(&randCartNftItemImgInfoTmp).Error; err != nil {
					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonMinttMing-->randCartNftItemImgInfoTmp", randCartNftItemImgInfoTmp)
					return false, bcncommon.E000100001, bcncommon.E000100001Msg
				}

				if strings.Compare("NONE", randCartNftItemImgInfoTmp.ImgNm) == 0 {
					//randCartNftItemImgInfoTmp.CartNftItemEngNm = cartNftMingCtgrInfo.MingCtgrEngNm + " " + randCartNftItemImgInfoTmp.CartNftItemEngNm
				} else {
					randCartNftItemImgInfoList = append(randCartNftItemImgInfoList, randCartNftItemImgInfoTmp)
				}

				randCartNftItemImgInfoTmp.CartNftItemDestn = randCartNftItemImgInfoTmp.CartNftItemEngNm
				randCartNftItemImgInfoTmp.CartNftItemEngNm = cartNftMingCtgrInfo.MingCtgrEngNm

				randCartNftItemImgInfoJsonList = append(randCartNftItemImgInfoJsonList, randCartNftItemImgInfoTmp)

			}

			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "PolygonMinttMing-->randCartNftItemImgInfoList", randCartNftItemImgInfoList)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "PolygonMinttMing-->randCartNftItemImgInfoJsonList", randCartNftItemImgInfoJsonList)

			// 아이템 이미지 병합  ====================================================================================================
			var iCnt int = 0
			var baseImage []*gim.Grid
			var mergeImages []*gim.Grid

			for _, itemImg := range randCartNftItemImgInfoList {

				var imageFilePath string = app.GetConfig().LocalTempFilePath + "/" + cartNftMingInfo.CartNftMingRegId + "/" + itemImg.ImgPhycPath

				if iCnt == 0 {
					if len(itemImg.ImgNm) > 0 {
						baseImage = []*gim.Grid{
							{
								ImageFilePath: imageFilePath,
							},
						}
					} else {
						utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftImgCre-->pMafCrdItemImgList->baseImage", baseImage)
						utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftImgCre-->pMafCrdItemImgList->mergeImages", mergeImages)
						utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftImgCre-->pMafCrdItemImgList->len(itemImg.ImgNm)", itemImg.ImgNm)
						return false, bcncommon.E000100001, bcncommon.E000100001Msg
					}
				} else {
					curMergeImages := gim.Grid{
						ImageFilePath: imageFilePath,
						OffsetX:       0,
						OffsetY:       0,
					}

					mergeImages = append(mergeImages, &curMergeImages)
				}

				iCnt++
			}

			baseImage[0].Grids = mergeImages

			rgba, err := gim.New(baseImage, 1, 1).Merge()
			if err != nil {
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonMinttMing-->randCartNftItemImgInfoList->gim", err.Error())
				return false, bcncommon.E000100001, bcncommon.E000100001Msg
			}

			// save the output to jpg or png
			var curImgFileNmUrl string = ""     // 이미지 경로 임시
			var curImgFileNm string = ""        // 이미지 파일 임시
			var curImgFileNmFullUrl string = "" // 이미지 경로 전체 임시
			curImgFileNmUrl = app.GetConfig().LocalTempFilePath + "/cartnft/"
			curImgFileNm = strconv.Itoa(int(issQnt)) + ".png"
			curImgFileNmFullUrl = curImgFileNmUrl + curImgFileNm
			file, err := os.Create(curImgFileNmFullUrl)
			if err != nil {
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonMinttMing-->curImgFileNmFullUrlTmp os.Create", err.Error())
				return false, bcncommon.E000100001, bcncommon.E000100001Msg
			}

			err = png.Encode(file, rgba)
			if err != nil {
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonMinttMing-->randCartNftItemImgInfoList->gim->png.Encode", err.Error())
				return false, bcncommon.E000100001, bcncommon.E000100001Msg
			}

			// 병합 이미지 Hash 생성
			curImgFile, fileErr := os.ReadFile(curImgFileNmFullUrl)
			if fileErr != nil {
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonMinttMing-->ReadFile", fileErr.Error())
				return false, bcncommon.E000100001, bcncommon.E000100001Msg
			}

			fileHasher := sha512.New()
			fileHasher.Write(curImgFile)
			imgHash := hex.EncodeToString(fileHasher.Sum(nil))

			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "PolygonMinttMing-->pMafCrdItemImgList->h.Sum(nil)", imgHash)

			// 기 등록 Hash 체크  ====================================================================================================
			var hashCnt int64 = 0
			db.Table("cart_nft").Where("cmbn_rcgn_value = ?", imgHash).Count(&hashCnt)

			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "PolygonMinttMing-->hashCnt", hashCnt)

			// 기 등록된 조합식별값(hash) 체크
			if hashCnt > 0 {
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonMinttMing-->hashCnt", hashCnt)
				return false, bcncommon.E000100001, bcncommon.E000100001Msg
			}

			// smart contract 정보 조회  ====================================================================================================
			var smctrtInfo dbmlmafiacart.CartSmctrtInfo

			dSmctrtInfo := db.Select(`
						cart_reg_id, smctrt_reg_id, smctrt_no, blkchn_dv_cd, cart_smctrt_cd, smctrt_nm, smctrt_st_cd, trsn_id, smctrt_addr, abi_file_path, regdt, regr, moddt, modifr
			`)
			dSmctrtInfo = dSmctrtInfo.Table("cart_smctrt_info")
			dSmctrtInfo = dSmctrtInfo.Where("cart_reg_id = ?", cartNftMingInfo.CartRegId)
			dSmctrtInfo = dSmctrtInfo.Where("smctrt_reg_id = ?", cartNftMingInfo.SmctrtRegId)
			dSmctrtInfo = dSmctrtInfo.Where("blkchn_dv_cd = ?", cartNftMingInfo.BlkchnDvCd)
			dSmctrtInfo = dSmctrtInfo.Where("smctrt_st_cd = 'BC00400001'")
			err = dSmctrtInfo.Find(&smctrtInfo).Error
			if err != nil {
				utility.PrintLog("", bcncommon.SystemLogError, "PolygonMinttMing-->smctrtInfo", err.Error())
				return false, bcncommon.E000100001, bcncommon.E000100001Msg
			}

			// 카르텔 NFT 민팅  ====================================================================================================
			cartNftMintReq := PolyCartNftMintReq{
				CartMingNftRegId: cartNftMingInfo.CartNftMingRegId, // 카르텔NFT민팅등록ID
				BlkchnDvCd:       cartNftMingInfo.BlkchnDvCd,       //블록체인구분코드
				SmctrtAddr:       smctrtInfo.SmctrtAddr,            //스마트컨트랙트주소
				CartRegId:        cartNftMingInfo.CartRegId,        //카르텔등록ID
				CartNftKindRegId: cartNftMingInfo.CartNftKindRegId, //카르텔NFT종류등록ID
				CartNftCtgrRegId: cartNftMingInfo.CartNftCtgrRegId, //카르텔nft카테고리등록id
				CartNftNm:        cartNftMingInfo.CartNftMingNm,    //카르텔NFT명 mafCrdMingInfo.NftNm -> 위 조회된 이미지의 카드명 사용
				CartNftDestn:     cartNftMingInfo.CartNftMingDestn, //카르텔NFT설명 mafCrdMingInfo.NftDestn -> 위 조회된 이미지의 카드 설명 사용
				CmbnRcgnValue:    imgHash,                          //조합식별값 cartNftImgHash-> 위 조회된 이미지의 해시 생성
				DupCunt:          hashCnt,
				TknId:            issQnt,
			}

			resultFlag, errCd, errMsg, cartNftNo := PolyCartNftCre(db, pAdmnInfo, cartNftMintReq, pClient)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "PolygonMinttMing-->resultFlag", resultFlag)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "PolygonMinttMing-->resultFlag", errCd)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "PolygonMinttMing-->resultFlag", errMsg)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "PolygonMinttMing-->mafCrdMingReply", cartNftNo)

			//var resultFlag bool = false

			// 민팅 성공
			if resultFlag {

				// 카르텔 NFT 정보 조회  ====================================================================================================
				var cartNftTmp dbmlmafiacart.CartNft
				err = db.Where("cart_nft_no = ?", cartNftNo).First(&cartNftTmp).Error
				if err != nil {
					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonMinttMing-->cartNftTmp", cartNftTmp)
					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonMinttMing-->cartNftTmp", err.Error())
					return false, bcncommon.E000100001, bcncommon.E000100001Msg
				}

				// 카르텔 정보 조회  ====================================================================================================
				var cartTmp dbmlmafiacart.Cart
				err = db.Where("cart_reg_id = ?", cartNftTmp.CartRegId).First(&cartTmp).Error
				if err != nil {
					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonMinttMing-->cartTmp", cartTmp)
					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonMinttMing-->cartTmp", err.Error())
					return false, bcncommon.E000100001, bcncommon.E000100001Msg
				}

				// 카르텔 NFT 파일 업로드 URL 설정  ====================================================================================================
				var cartNftFileUpUrl string = cartNftTmp.BlkchnDvCd + "/CM00700013/" + cartTmp.CartNo + "/BC01000002/"

				// 카르텔 NFT 이미지 업로드  ====================================================================================================
				fImage, err := os.Open(curImgFileNmFullUrl) // 업로드 이미지 생성
				imageS3Client := utility.AwsS3Client()
				imageUploader := manager.NewUploader(imageS3Client)
				uploadImgFileNm := strconv.Itoa(int(cartNftTmp.NftTknId)) + ".png"

				uploadOutput, err := imageUploader.Upload(context.TODO(), &s3.PutObjectInput{
					Bucket: aws.String(app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile]),
					Key:    aws.String(cartNftFileUpUrl + uploadImgFileNm),
					Body:   fImage,
				})
				if err != nil {
					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonMinttMing-->cartNftImg create err cartNftImg", cartNftFileUpUrl+curImgFileNm)
					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonMinttMing-->imageUploader", err.Error())
					return false, bcncommon.E000100001, bcncommon.E000100001Msg
				}

				curImgUrl := uploadOutput.Location

				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "PolygonMinttMing->uploadOutput", uploadOutput)
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "PolygonMinttMing->curImgUrl", curImgUrl)

				// 카르텔 NFT 이미지 정보 생성  ====================================================================================================
				// DB 시간 조회
				srvrTime, _ := utility.GetSrvrTime(db)

				// 카르텔 NFT 이미지 정보 생성
				cartNftImg := dbmlmafiacart.CartNftImg{
					CartNftRegId:  cartNftTmp.CartNftRegId, //카르텔NFT등록ID
					ImgResolCd:    "CM00300001",            //이미지해상도코드
					FilePhycPath:  "",                      //파일물리경로
					FileLogicPath: curImgUrl,               //파일논리경로
					Regdt:         srvrTime,                //등록일
					Regr:          "",                      //등록자
				}
				if err := db.Create(&cartNftImg).Error; err != nil {
					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonMinttMing-->cartNftImg create err cartNftImg", cartNftImg)
					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
					return false, bcncommon.E000100001, bcncommon.E000100001Msg
				}

				// 카르텔 NFT Json 파일 생성  ====================================================================================================
				// 참조템플릿 : https://github.com/ethereum/EIPs/blob/master/EIPS/eip-1155.md#erc-1155-metadata-uri-json-schema
				// Attribute : Json Attribute
				type Attribute struct {
					TraitType string `json:"trait_type"`
					AttValue  string `json:"value"`
				}

				// NftJsonInfo : Json
				type NftJsonInfo struct {
					NftName     string      `json:"name"`
					Description string      `json:"description"`
					ImageURL    string      `json:"image"`
					Attributes  []Attribute `json:"attributes"`
				}

				var attributes []Attribute

				// Json propertys 정보 생성
				for _, jsonItemImg := range randCartNftItemImgInfoJsonList {
					var jsonAttributeTmp Attribute
					jsonAttributeTmp.TraitType = jsonItemImg.CartNftItemEngNm
					jsonAttributeTmp.AttValue = jsonItemImg.CartNftItemDestn
					attributes = append(attributes, jsonAttributeTmp)
				}

				nftJsonName := strings.Replace(cartNftMingInfo.CartNftMingNm, "$CHG_STRING1$", strconv.Itoa(int(cartNftTmp.NftTknId)), -1) // nft명

				nftJson := NftJsonInfo{
					NftName:     nftJsonName,
					Description: cartNftMingInfo.CartNftMingDestn,
					ImageURL:    curImgUrl,
					Attributes:  attributes,
				}

				metadataJson, err := json.MarshalIndent(nftJson, "", " ")
				if err != nil {
					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "PolygonMinttMing->json.MarshalIndent nft1155Json", err.Error())
					return false, bcncommon.E000100001, bcncommon.E000100001Msg
				}

				var nftJsonFileUrl string
				var nftJsonFileNm string
				nftJsonFileNm = strconv.Itoa(int(cartNftTmp.NftTknId)) + ".json"
				nftJsonFileUrl = curImgFileNmUrl + nftJsonFileNm

				err = os.WriteFile(nftJsonFileUrl, metadataJson, 0644)
				if err != nil {
					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "PolygonMinttMing->JsonFile WriteFile", err.Error())
					return false, bcncommon.E000100001, bcncommon.E000100001Msg
				}

				// 카르텔 NFT Json 업로드  ====================================================================================================
				jsons3Client := utility.AwsS3Client()
				jsonUploader := manager.NewUploader(jsons3Client)

				jsonFile, err := os.Open(nftJsonFileUrl)

				uploadOutput, err = jsonUploader.Upload(context.TODO(), &s3.PutObjectInput{
					Bucket: aws.String(app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile]),
					Key:    aws.String(cartNftFileUpUrl + nftJsonFileNm),
					Body:   jsonFile,
				})
				if err != nil {
					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "PolygonMinttMing->jsonUploader.Upload", err.Error())
					return false, bcncommon.E000100001, bcncommon.E000100001Msg
				}

				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "PolygonMinttMing->uploadOutput", uploadOutput)

				// 카르텔 NFT 민팅 정보 업데이트  ====================================================================================================
				err = db.Exec(`
					UPDATE cart_nft_ming_info SET
					ming_cplt_cunt = ming_cplt_cunt + 1
					WHERE cart_nft_ming_reg_id = ?`, cartNftMingInfo.CartNftMingRegId).Error
				if err != nil {
					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "PolygonMinttMing->cart_nft_ming_info update")
					return false, bcncommon.E000100001, bcncommon.E000100001Msg
				}
			} else {
				return false, bcncommon.E000100001, bcncommon.E000100001Msg
			}
		}
	}

	return true, "", ""
}

// 카르텔 NFT 민팅 요청
type PolyCartNftMintReq struct {
	CartMingNftRegId string `json:"cartl_mintg_nft_reg_id"`                 // 카르텔민팅NFT등록ID
	BlkchnDvCd       string `json:"blockchain_div_code"`                    //블록체인구분코드
	SmctrtAddr       string `json:"smartcontract_address"`                  //스마트컨트랙트주소
	CartRegId        string `json:"cartl_reg_id"`                           //카르텔등록ID
	CartNftKindRegId string `json:"cartl_nft_kind_reg_id"`                  //카르텔NFT종류등록ID
	CartNftCtgrRegId string `json:"cartl_nft_catgy_reg_id"`                 //카르텔nft카테고리등록id
	CartNftNm        string `json:"cartl_nft_name"`                         //카르텔NFT명
	CartNftDestn     string `json:"cartl_nft_desctn"`                       //카르텔NFT설명
	CmbnRcgnValue    string `json:"combination_recognition_value"`          //조합식별값
	DupCunt          int64  `json:"duplicate_count" gorm:"column:dup_cunt"` //중복개수
	TknId            int64  `json:"duplicate_count" gorm:"column:dup_cunt"` //토큰 id
}

// PolyCartNftCre : 카르텔 NFT 생성
// @Summary :
// @Description :
func PolyCartNftCre(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pCartNftMintReq PolyCartNftMintReq, pWeb3client web3.Client) (bool, string, string, string) {

	// redis에서 카드 트랜잭션 처리에 사용할 업무지갑번호를 찾음
	rClient := utility.RedisInit()
	defer rClient.Close()

	var idx int
	bizWltRedisKey := "BWTX" + pCartNftMintReq.BlkchnDvCd + "BC00700003"
	getKeyErr := rClient.GetKey(bizWltRedisKey, &idx)
	if getKeyErr != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolyCartNftCre-->GetKey", "redisKey", bizWltRedisKey)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, getKeyErr.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, ""
	}

	// 플랫폼에서 사용하는 업무지갑을 모두 가져옴
	var bizWlts []dbmlmafiacommon.BizWlt
	dbBizWlts := db.Table("biz_wlt").Where("utlz_dv_cd = 'BC00700003'").Where("blkchn_dv_cd = 'BC00100003'").Order("regdt").Scan(&bizWlts)
	if err := dbBizWlts.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolyCartNftCre-->dbBizWlts.Scan")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, ""
	}

	if dbBizWlts.RowsAffected == 0 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolyCartNftCre-->dbBizWlts.Scan result")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, dbBizWlts.RowsAffected)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, ""
	}

	// redis에서 찾은 지갑번호(idx)가 실제 운영중인 업무지갑 갯수보다 큰 경우
	if idx >= len(bizWlts) {
		idx = 0
	}
	bizWltRegID := bizWlts[idx].BizWltRegId
	bizWltAddr := "0x" + bizWlts[idx].WltAddr

	// 스마트컨트랙트 정보 가져옴
	var smctrtInfo dbmlmafiacart.CartSmctrtInfo

	dSmctrtInfo := db.Select(`
						cart_reg_id, smctrt_reg_id, smctrt_no, blkchn_dv_cd, cart_smctrt_cd, smctrt_nm, smctrt_st_cd, trsn_id, smctrt_addr, abi_file_path, regdt, regr, moddt, modifr
			`)
	dSmctrtInfo = dSmctrtInfo.Table("cart_smctrt_info")
	dSmctrtInfo = dSmctrtInfo.Where("blkchn_dv_cd = ?", pCartNftMintReq.BlkchnDvCd)
	dSmctrtInfo = dSmctrtInfo.Where("smctrt_addr = ?", pCartNftMintReq.SmctrtAddr)
	dSmctrtInfo = dSmctrtInfo.Where("smctrt_st_cd = 'BC00400001'")
	err := dSmctrtInfo.Find(&smctrtInfo).Error
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolyCartNftCre-->CartSmctrtInfo", "smartcontract_code", pCartNftMintReq.SmctrtAddr)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, ""
	}

	keyPath := filepath.Join(pCartNftMintReq.BlkchnDvCd, bizWltAddr, bizWltAddr+".json")
	password, errMsg := klaytnsdkutility.GetPassword(bizWlts[idx].WltPsw, bcnmafiacommon.Wk)
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftCre-->GetPassword")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, errMsg)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, ""
	}

	execTxInfo := klaytnsdkbmlcommon.ExecTxInfo{
		Account:      bizWltAddr,
		To:           smctrtInfo.SmctrtAddr,
		FuncName:     "mint",
		Path:         keyPath,
		ContractType: smctrtInfo.SmctrtNo,
		Bucket:       bcnmafiacommon.MafiaBucketBwKeyFile,
		Password:     password,
	}

	// 업무지갑 계정으로 민팅
	//refValueInt, parseIntErr := strconv.ParseInt("0", 10, 0)
	//if parseIntErr != nil {
	//	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolyCartNftCre-->ParseInt", "grade", "0")
	//	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, parseIntErr.Error())
	//	return false, bcncommon.E000100001, bcncommon.E000100001Msg, ""
	//}
	//var grade uint8
	//if 0 <= refValueInt && refValueInt <= math.MaxUint8 {
	//	grade = uint8(refValueInt)
	//} else {
	//	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolyCartNftCre-->type cast int64 to uint8 failed", "grade", "0")
	//	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, parseIntErr.Error())
	//	return false, bcncommon.E000100001, bcncommon.E000100001Msg, ""
	//}

	//// 윤지성 ticket
	//txInfo, errMsg := klaytnsdkservice.ExecTx(execTxInfo, pWeb3client, common.HexToAddress(bizWltAddr), big.NewInt(pCartNftMintReq.TknId))
	//if strings.Compare(errMsg, "") != 0 {
	//	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolyCartNftCre-->ExecTx", "execTxInfo", execTxInfo, "to", bizWltAddr)
	//	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, errMsg)
	//	return false, bcncommon.E000100001, bcncommon.E000100001Msg, ""
	//}

	// 윤지성 nft
	txInfo, errMsg := klaytnsdkservice.ExecTx(execTxInfo, pWeb3client, common.HexToAddress(bizWltAddr))
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolyCartNftCre-->ExecTx", "execTxInfo", execTxInfo, "to", bizWltAddr)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, errMsg)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, ""
	}

	var (
		txStatus = bcnmafiacommon.TxStatusP
		receipt  *klaytnsdkbmlcommon.ReceiptNew
	)

	for i := 0; i < 10000; i++ {
		isChecked, _ := klaytnsdkservice.CheckTxHash(txInfo, pWeb3client)
		if isChecked {
			receipt, err = polygonsdkservice.GetTransactionReceiptNew(txInfo.Hash)
			txStatus = klaytnsdkservice.CheckReceiptStatus(txInfo.Hash.String(), receipt, err)

			// 성공 혹은 실패일 때는 루프 탈출
			if strings.Compare(txStatus, bcnmafiacommon.TxStatusP) != 0 {
				break
			}
		}
		time.Sleep(time.Second * 10)
	}

	// DB 시간 조회
	srvrTime, _ := utility.GetSrvrTime(db)

	// 등록ID 생성
	nftCrdRegId := utility.MakeBizID("CN", 4)
	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "PolyCartNftCre-->nftCrdRegId=", nftCrdRegId)

	// 카르텔NFT번호 생성
	cartNftNo := utility.MakeBizNumber("CN", 18)
	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "PolyCartNftCre-->cartNftNo=", cartNftNo)

	// 카르텔 NFT 생성
	cartNft := dbmlmafiacart.CartNft{
		CartNftRegId:     nftCrdRegId,                      //카르텔NFT등록ID
		CartRegId:        pCartNftMintReq.CartRegId,        //카르텔등록ID
		CartMingNftRegId: pCartNftMintReq.CartMingNftRegId, //카르텔민팅NFT등록ID
		CartNftKindRegId: pCartNftMintReq.CartNftKindRegId, //카르텔NFT종류등록ID
		SaleNftCrdRegId:  "",                               //판매NFT카드등록ID
		CartNftNo:        cartNftNo,                        //카르텔NFT번호
		CartNftIssNo:     "",                               //카르텔NFT발행번호
		CartNftIssSeq:    0,                                //카르텔NFT발행SEQ
		CartNftNm:        pCartNftMintReq.CartNftNm,        //카르텔NFT명
		CartNftDestn:     pCartNftMintReq.CartNftDestn,     //카르텔NFT설명
		CartNftStCd:      "",                               //카르텔NFT상태코드
		BizWltRegId:      bizWltRegID,                      //업무지갑등록ID
		BlkchnDvCd:       pCartNftMintReq.BlkchnDvCd,       //블록체인구분코드
		SmctrtRegId:      smctrtInfo.SmctrtRegId,           //스마트컨트랙트등록ID
		TrsnId:           "",                               //트랜잭션ID
		NftTknId:         0,                                //NFT토큰ID
		CurOwnrMmbRegId:  "",                               //현재소유자회원등록ID
		CmbnRcgnValue:    pCartNftMintReq.CmbnRcgnValue,    //조합식별값
		Regdt:            srvrTime,                         //등록일
		Regr:             "",                               //등록자
		LrgqRegSeq:       0,                                //대량등록SEQ
		DupCunt:          pCartNftMintReq.DupCunt,          //중복개수
	}

	// 카르텔NFT 정보 생성
	if err := db.Create(&cartNft).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolyCartNftCre-->dbmlmafianft.NftCrd", cartNft)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, ""
	}

	// 카르텔 NFT 카테고리 맵핑 정보 생성
	cartNftCtgrMapp := dbmlmafiacart.CartNftCtgrMapp{
		CartNftRegId:     nftCrdRegId,                      //카르텔NFT등록ID
		CartNftCtgrRegId: pCartNftMintReq.CartNftCtgrRegId, //카르텔nft카테고리등록id
		Regdt:            srvrTime,                         //등록일
		Regr:             "",                               //등록자
	}
	if err := db.Create(&cartNftCtgrMapp).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolyCartNftCre-->cartNftCtgrMapp create err", cartNftCtgrMapp)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, ""
	}

	switch txStatus {
	case bcnmafiacommon.TxStatusP:
		// pending일 때 처리
		cartNft.TrsnId = txInfo.Hash.String()[2:]
		cartNft.CartNftStCd = "NF00300008"

		hashString := txInfo.Hash.Hex()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogInfo, "PolyCartNftCre-->pending job", hashString+" is pending")

		rClient := utility.RedisInit()
		defer rClient.Close()

		redisValue := klaytnsdkbmlcommon.ValuesForBatch{
			NftCrdRegId: nftCrdRegId,
			Function:    "mint",
		}
		if err := rClient.SetKey("K"+hashString, redisValue, 0); err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolyCartNftCre-->MafCrdMingReqJob-->SetKey", "transaction '"+hashString+"' setKey error")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolyCartNftCre-->MafCrdMingReqJob-->SetKey", err.Error())
		}
	case bcnmafiacommon.TxStatusS:
		// 성공일 때 처리
		abiMap := klaytnsdkservice.GetAbiMap()
		ok, logs := polygonsdkservice.GetNftEventLogs(*receipt, abiMap[smctrtInfo.SmctrtNo])

		if ok {
			var targetLog klaytnsdkbmlcommon.EventLogs
			for _, log := range logs {
				// TransferSingle : 1155  Transfer : 721
				if strings.Compare(log.Name, "TransferSingle") == 0 || strings.Compare(log.Name, "Transfer") == 0 {
					targetLog = log
					break
				}
			}

			for _, param := range targetLog.Params {
				// id : 1155  tokenId : 721
				if strings.Compare(param.Name, "id") == 0 || strings.Compare(param.Name, "tokenId") == 0 {
					_tokenId, err := strconv.ParseInt(param.Value, 0, 64)
					if err != nil {
						utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolyCartNftCre-->ParseInt(tokenId)", "param.Value", param.Value)
						utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
						return false, bcncommon.E000100001, bcncommon.E000100001Msg, ""
					}

					cartNft.NftTknId = _tokenId
					break
				}
			}
			cartNft.TrsnId = txInfo.Hash.String()[2:]
			cartNft.CartNftStCd = "NF00300003"
		}
	case bcnmafiacommon.TxStatusF:
		// 실패일 때 처리
		cartNft.TrsnId = txInfo.Hash.String()[2:]
		cartNft.CartNftStCd = "NF00300010"
	}

	cartNftName := strings.Replace(pCartNftMintReq.CartNftNm, "$CHG_STRING1$", strconv.Itoa(int(cartNft.NftTknId)), -1) // nft명

	// 카르텔 NFT 정보 수정
	err = db.Exec(`
					UPDATE cart_nft SET
					cart_nft_nm = ?,
					nft_tkn_id = ?,
					trsn_id = ?,
					cart_nft_st_cd = ?
					WHERE cart_nft_reg_id = ?`, cartNftName, cartNft.NftTknId, cartNft.TrsnId, cartNft.CartNftStCd, nftCrdRegId).Error
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolyCartNftCre-->cart_nft update", "cartNft", cartNft)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, ""
	}

	// 업무지갑 밸런스 가져옴
	var coinTknBalance string

	balance, err := pWeb3client.GetBalance(context.TODO(), bizWltAddr, nil)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolyCartNftCre-->GetBalance", "biz_wlt_addr", bizWltAddr)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
	}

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
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolyCartNftCre-->NewFromString", "balance", coinTknBalance)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
	}

	// 업무 지갑에 보유코인수량 변경 반영
	dbBizWltUpdateTransfer := db.Table("biz_wlt").Where("biz_wlt_reg_id = ? AND blkchn_dv_cd = ?", bizWlts[idx].BizWltRegId, bcnmafiacommon.ChainKlaytn).UpdateColumns(map[string]interface{}{
		"hold_coin_qnt": holdBalance,
		"moddt":         srvrTime,
		"modifr":        "",
	})

	if err := dbBizWltUpdateTransfer.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolyCartNftCre-->dbBizWltUpdateTransfer UpdateColumns", "biz_wlt_reg_id", bizWlts[idx].BizWltRegId, "hold_coin_qnt", holdBalance.String())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
	}

	// 다음 업무지갑을 가져올 수 있도록 idx를 1만큼 증가
	idx++
	setKeyErr := rClient.SetKey(bizWltRedisKey, idx, 0)
	// 에러이지만 업무지갑 분배 실패를 서비스동작 실패로 볼 이유는 없으므로 로그만 생성
	if setKeyErr != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolyCartNftCre-->SetKey", setKeyErr.Error())
	}

	return true, "", "", cartNftNo

}

func NumDecPlaces(v decimal.Decimal) int {
	i := strings.IndexByte(v.String(), '.')
	if i > -1 {
		return len(v.String()) - i - 1
	}
	return 0
}

func NumDecPlacesInt64(v decimal.Decimal) int64 {
	i := strings.IndexByte(v.String(), '.')
	if i > -1 {
		return int64(len(v.String()) - i - 1)
	}
	return 0
}

//	MafiaNftPrbtCre :  마피아 NFT 확률 정보 생성
//
// @Summary :
// @Description :
func MafiaNftPrbtCre(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo) (rslt bool, errCd string, errMsg string) {

	var (
		cartNftMingInfoList []dbmlmafianft.CartNftMingInfo // 카르텔민팅NFT아이템조합설정 목록
	)

	// 카르텔NFT민팅정보 조회
	dCartMingNftPrbtReg := db.Select("cart_nft_ming_reg_id, cart_reg_id, cart_nft_kind_reg_id, cart_nft_ctgr_reg_id, smctrt_reg_id, cart_nft_ming_no, cart_nft_ming_nm, cart_nft_ming_destn, blkchn_dv_cd, cart_nft_ming_st_cd, nft_ming_dv_cd, nft_file_cre_dv_cd, nft_file_stog_dv_cd, nft_file_wdth_len, nft_file_vrtn_len, tot_ming_cunt, ming_cplt_cunt, cart_nft_ming_jsn_nm, cart_nft_ming_jsn_destn, regdt, regr, moddt, modifr")
	dCartMingNftPrbtReg = dCartMingNftPrbtReg.Table("cart_nft_ming_info")
	if err := dCartMingNftPrbtReg.Scan(&cartNftMingInfoList).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafiaNftPrbtCre-->cartNftMingInfoList", cartNftMingInfoList)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	for _, cartNftMingInfo := range cartNftMingInfoList {

		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafiaNftPrbtCre-->cartNftMingInfo", cartNftMingInfo)

		var (
			cartMingNftItemCmbnSettpList    []dbmlmafianft.CartMingNftItemCmbnSettp    // 카르텔민팅NFT아이템조합설정 목록
			cartNftMingCtgrInfoList         []dbmlmafianft.CartNftMingCtgrInfo         // 카르텔NFT민팅카테고리정보 목록
			cartNftMingCtgrItemCnntInfoList []dbmlmafianft.CartNftMingCtgrItemCnntInfo // 카르텔NFT아이템정보 목록
		)

		// 카르텔민팅NFT아이템조합설정 조회
		dCartNftItemInfo := db.Select("cnmi.cart_nft_ming_reg_id, cmnics.cart_nft_item_cmbn_reg_id, cmnics.prbt")
		dCartNftItemInfo = dCartNftItemInfo.Table("cart_nft_ming_info cnmi")
		dCartNftItemInfo = dCartNftItemInfo.Joins("inner join cart_ming_nft_item_cmbn_settp cmnics on cnmi.cart_nft_ming_reg_id = cmnics.cart_nft_ming_reg_id")
		dCartNftItemInfo = dCartNftItemInfo.Joins("inner join cart_nft_item_cmbn_info cnici on cmnics.cart_nft_item_cmbn_reg_id = cnici.cart_nft_item_cmbn_reg_id")
		dCartNftItemInfo = dCartNftItemInfo.Where("cnmi.cart_nft_ming_reg_id = ?", cartNftMingInfo.CartNftMingRegId)
		if err := dCartNftItemInfo.Find(&cartMingNftItemCmbnSettpList).Error; err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafiaNftPrbtCre-->cartMingNftItemCmbnSettpList", err.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		for _, cartMingNftItemCmbnSettp := range cartMingNftItemCmbnSettpList {

			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafiaNftPrbtCre-->CartMingNftItemCmbnSettp", cartMingNftItemCmbnSettp.CartNftMingRegId)

			//var prbt int // 카르텔민팅NFT아이템조합설정 확률
			//prbt, err := strconv.Atoi(CartMingNftItemCmbnSettp.Prbt.String())
			//if err != nil {
			//	prbt = 0
			//}
			//dpow := decimal.NewFromInt(NumDecPlacesInt64(CartMingNftItemCmbnSettp.Prbt))
			//utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafiaNftPrbtCre-->dpow", CartMingNftItemCmbnSettp.Prbt)
			//utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafiaNftPrbtCre-->CartMingNftItemCmbnSettp.Prbt", CartMingNftItemCmbnSettp.Prbt)
			//utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafiaNftPrbtCre-->dpow", dpow)
			//utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafiaNftPrbtCre-->CartMingNftItemCmbnSettp.Prbt.Mul(dpow)", CartMingNftItemCmbnSettp.Prbt.Mul(dpow))

			newPrbtPlaces := decimal.NewFromInt(int64(math.Pow10(NumDecPlaces(cartMingNftItemCmbnSettp.Prbt))))
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafiaNftPrbtCre-->newPrbtPlaces", newPrbtPlaces)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafiaNftPrbtCre-->CartMingNftItemCmbnSettp.Prbt.Mul(newPrbtPlaces)", cartMingNftItemCmbnSettp.Prbt.Mul(newPrbtPlaces))
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafiaNftPrbtCre-->CartMingNftItemCmbnSettp.Prbt.Mul(newPrbtPlaces)", cartMingNftItemCmbnSettp.Prbt.Mul(newPrbtPlaces))

			test := cartMingNftItemCmbnSettp.Prbt.Mul(newPrbtPlaces).String()

			var calPrbt int = 0
			var convertErr error

			calPrbt, convertErr = strconv.Atoi(test)
			if convertErr != nil {
				calPrbt = 0
			}

			//  카르텔민팅NFT아이템조합설정 정보 삭제
			err := db.Exec(`DELETE FROM cart_ming_nft_item_cmbn_settp_prbt WHERE cart_nft_ming_reg_id = ? AND cart_nft_item_cmbn_reg_id = ?`, cartMingNftItemCmbnSettp.CartNftMingRegId, cartMingNftItemCmbnSettp.CartNftItemCmbnRegId).Error
			if err != nil {
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafiaNftPrbtCre-->cart_ming_nft_item_cmbn_settp_prbt DELETE", err.Error())
				return false, bcncommon.E000100001, bcncommon.E000100001Msg
			}

			// 카르텔민팅NFT아이템조합설정 확률 생성
			for i := 1; i <= calPrbt; i++ {

				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafiaNftPrbtCre-->i", i)

				srvrTime, _ := utility.GetSrvrTime(db)

				// 카르텔민팅NFT아이템조합설정확률 생성
				cartMingNftItemCmbnSettpPrbt := dbmlmafianft.CartMingNftItemCmbnSettpPrbt{
					CartNftMingRegId:     cartMingNftItemCmbnSettp.CartNftMingRegId,     //카르텔NFT민팅등록ID
					CartNftItemCmbnRegId: cartMingNftItemCmbnSettp.CartNftItemCmbnRegId, //카르텔NFT아이템조합등록ID
					RegSeq:               int64(i),                                      //등록SEQ
					Regdt:                srvrTime,                                      // 등록일
					Regr:                 "",                                            // 등록자
				}
				if err := db.Create(&cartMingNftItemCmbnSettpPrbt).Error; err != nil {
					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafiaNftPrbtCre-->cartMingNftItemCmbnSettpPrbt", err.Error())
					return false, bcncommon.E000100001, bcncommon.E000100001Msg
				}
			}
		}

		// 카르텔NFT민팅카테고리정보 조회
		dCartNftMingCtgrInfo := db.Select("cnmci.cart_nft_ming_ctgr_reg_id, cnmci.cart_nft_ming_reg_id, cnmci.ming_ctgr_no, cnmci.ming_ctgr_nm, cnmci.ming_ctgr_no, cnmci.ming_ctgr_st_cd, cnmci.ming_ctgr_eng_nm, cnmci.ming_ctgr_rcgn_value ")
		dCartNftMingCtgrInfo = dCartNftMingCtgrInfo.Table("cart_nft_ming_ctgr_info cnmci")
		dCartNftMingCtgrInfo = dCartNftMingCtgrInfo.Where("cnmci.cart_nft_ming_reg_id = ?", cartNftMingInfo.CartNftMingRegId)
		if err := dCartNftMingCtgrInfo.Find(&cartNftMingCtgrInfoList).Error; err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafiaNftPrbtCre-->cartNftMingCtgrInfoList", err.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		for _, cartNftMingCtgrInfo := range cartNftMingCtgrInfoList {

			//  카르텔NFT민팅카테고리아이템연결확률 정보 삭제
			err := db.Exec(`DELETE FROM cart_nft_ming_ctgr_item_cnnt_prbt WHERE cart_nft_ming_ctgr_reg_id = ?`, cartNftMingCtgrInfo.CartNftMingCtgrRegId).Error
			if err != nil {
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafiaNftPrbtCre-->cart_nft_ming_ctgr_item_cnnt_info DELETE", err.Error())
				return false, bcncommon.E000100001, bcncommon.E000100001Msg
			}

			// 카르텔NFT민팅카테고리아이템연결확률 조회
			dCartNftItemCmbnSettpInfo := db.Select("cnmcici.cart_nft_ming_ctgr_reg_id , cnmcici.cart_nft_item_reg_id , cnmcici.prbt ")
			dCartNftItemCmbnSettpInfo = dCartNftItemCmbnSettpInfo.Table("cart_nft_ming_ctgr_info cnmci")
			dCartNftItemCmbnSettpInfo = dCartNftItemCmbnSettpInfo.Joins("inner join cart_nft_ming_ctgr_item_cnnt_info cnmcici on cnmci.cart_nft_ming_ctgr_reg_id = cnmcici.cart_nft_ming_ctgr_reg_id")
			dCartNftItemCmbnSettpInfo = dCartNftItemCmbnSettpInfo.Where("cnmci.cart_nft_ming_reg_id = ? AND cnmci.cart_nft_ming_ctgr_reg_id = ?", cartNftMingInfo.CartNftMingRegId, cartNftMingCtgrInfo.CartNftMingCtgrRegId)
			if err := dCartNftItemCmbnSettpInfo.Find(&cartNftMingCtgrItemCnntInfoList).Error; err != nil {
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafiaNftPrbtCre-->cartNftMingCtgrItemCnntInfoList", err.Error())
				return false, bcncommon.E000100001, bcncommon.E000100001Msg
			}

			for _, cartNftMingCtgrItemCnntInfo := range cartNftMingCtgrItemCnntInfoList {

				newPrbtPlaces := decimal.NewFromInt(int64(math.Pow10(NumDecPlaces(cartNftMingCtgrItemCnntInfo.Prbt))))
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafiaNftPrbtCre-->newPrbtPlaces", newPrbtPlaces)
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafiaNftPrbtCre-->CartMingNftItemCmbnSettp.Prbt.Mul(newPrbtPlaces)", cartNftMingCtgrItemCnntInfo.Prbt.Mul(newPrbtPlaces))
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafiaNftPrbtCre-->CartMingNftItemCmbnSettp.Prbt.Mul(newPrbtPlaces)", cartNftMingCtgrItemCnntInfo.Prbt.Mul(newPrbtPlaces))

				test := cartNftMingCtgrItemCnntInfo.Prbt.Mul(newPrbtPlaces).String()

				var calPrbt int = 0
				var convertErr error

				calPrbt, convertErr = strconv.Atoi(test)
				if convertErr != nil {
					calPrbt = 0
				}

				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafiaNftPrbtCre-->calPrbt", calPrbt)
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafiaNftPrbtCre-->cartNftMingCtgrItemCnntInfo.CartNftMingCtgrRegId", cartNftMingCtgrItemCnntInfo.CartNftMingCtgrRegId)
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafiaNftPrbtCre-->cartNftMingCtgrItemCnntInfo.CartNftItemRegId", cartNftMingCtgrItemCnntInfo.CartNftItemRegId)

				// 카르텔NFT민팅카테고리아이템연결확률 확률 생성
				for i := 1; i <= calPrbt; i++ {

					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafiaNftPrbtCre-->i", i)

					srvrTime, _ := utility.GetSrvrTime(db)

					// 카르텔NFT민팅카테고리아이템연결확률 생성
					cartNftMingCtgrItemCnntPrbt := dbmlmafianft.CartNftMingCtgrItemCnntPrbt{
						CartNftMingCtgrRegId: cartNftMingCtgrItemCnntInfo.CartNftMingCtgrRegId, //카르텔NFT민팅카테고리등록ID
						CartNftItemRegId:     cartNftMingCtgrItemCnntInfo.CartNftItemRegId,     //카르텔NFT아이템등록ID
						RegSeq:               int64(i),                                         //등록SEQ
						Regdt:                srvrTime,                                         // 등록일
						Regr:                 "",                                               // 등록자
					}
					if err := db.Create(&cartNftMingCtgrItemCnntPrbt).Error; err != nil {
						utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafiaNftPrbtCre-->cartNftMingCtgrItemCnntPrbt", err.Error())
						return false, bcncommon.E000100001, bcncommon.E000100001Msg
					}
				}
			}
		}
	}

	return true, "", ""
}

// 이미지 생성 요청 정보
type ImgCreReqInfo struct {
	CartNftMingInfo      dbmlmafianft.CartNftMingInfo // 카르텔 민팅 정보
	IssQnt               int                          // 민팅 번호
	CartNftMingRegId     string                       // 카르텔 NFT 민팅 등록 ID
	CartNftItemCmbnRegId string                       // 카르텔 NFT 아이템 조합 등록 ID
}

// tmpImgCreCartNftItemImgInfo : 임시 이미지 생성 카르텔NFT아이템이미지정보
type tmpImgCreCartNftItemImgInfo struct {
	MingCtgrEngNm    string `json:"mintg_catgy_eng_name" gorm:"column:ming_ctgr_eng_nm"`                   //민팅카테고리영문명
	CartNftItemRegId string `json:"cartl_nft_item_reg_id" gorm:"primary_key; column:cart_nft_item_reg_id"` //카르텔NFT아이템등록ID
	ImgResolCd       string `json:"img_resolu_code" gorm:"column:img_resol_cd"`                            //이미지해상도코드
	ImgNm            string `json:"img_name" gorm:"column:img_nm"`                                         //이미지명
	ImgLogicPath     string `json:"img_logic_path" gorm:"column:img_logic_path"`                           //이미지논리경로
	ImgPhycPath      string `json:"img_physl_path" gorm:"column:img_phyc_path"`                            //이미지물리경로
	CartNftItemEngNm string `json:"cartl_nft_item_eng_name" gorm:"column:cart_nft_item_eng_nm"`            //카르텔NFT아이템영문명
}

// KlaytnCartNftNewCre : 클레이튼 뉴 카르텔 NFT 생성
// @Summary :
// @Description :
func KlaytnNewCartNftCre(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pClient web3.Client) (rslt bool, errCd string, errMsg string) {

	var (
		cartNftMingInfoList []dbmlmafianft.CartNftMingInfo // 카르텔NFT민팅정보 목록
	)

	// 카르텔 NFT 민팅 정보 조회
	d := db.Select(`cart_nft_ming_reg_id, 
					cart_reg_id, 
					cart_nft_kind_reg_id, 
					cart_nft_ctgr_reg_id, 
					smctrt_reg_id, 
					cart_nft_ming_no, 
					cart_nft_ming_nm, 
					cart_nft_ming_destn, 
					blkchn_dv_cd, 
					cart_nft_ming_st_cd, 
					nft_ming_dv_cd, 
					nft_file_cre_dv_cd, 
					nft_file_stog_dv_cd, 
					nft_file_wdth_len, 
					nft_file_vrtn_len, 
					tot_ming_cunt, 
					ming_cplt_cunt, 
					cart_nft_ming_jsn_nm, 
					cart_nft_ming_jsn_destn, regdt, regr, moddt, modifr`)
	d = d.Table("cart_nft_ming_info")
	d = d.Where("cart_nft_ming_st_cd = 'NF02400002'")
	d = d.Where("cart_nft_ming_reg_id = 'KM20231212110701Lh01'")
	rows, err := d.Scan(&cartNftMingInfoList).Rows()
	defer func(rows *sql.Rows) {
		err := rows.Close()
		if err != nil {
			return
		}
	}(rows)
	if err != nil {

	}
	if err := d.Scan(&cartNftMingInfoList).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "KlaytnNewCartNftCre-->cartNftMingInfoList", err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "===============>KlaytnNewCartNftCre-->cartNftMingInfoList", cartNftMingInfoList)

	// 카르텔NFT민팅정보 loop
	for _, cartNftMingInfo := range cartNftMingInfoList {

		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "===============>KlaytnNewCartNftCre-->cartNftMingInfo", cartNftMingInfo)

		// 완료된 수량 이어서 민팅
		for issQnt := cartNftMingInfo.MingCpltCunt + 1; issQnt <= cartNftMingInfo.TotMingCunt; issQnt++ {

			mingTokenId := issQnt - 1

			var (
				tmpCartMingNftItemCmbnSettpPrbt dbmlmafianft.CartMingNftItemCmbnSettpPrbt // 카르텔민팅NFT아이템조합설정확률 임시 저장
				curImgFileNmCre                 string                                    = ""
				cartNftImgHash                  string                                    = ""
				tmpImgCreCartNftItemImgInfolist []tmpImgCreCartNftItemImgInfo
			)

			// 카르텔민팅NFT아이템조합설정확률 랜덤 조회
			dmcnici := db.Select("cnici.cart_nft_item_cmbn_reg_id")
			dmcnici = dmcnici.Table("cart_nft_ming_info cnmi")
			dmcnici = dmcnici.Joins("inner join cart_ming_nft_item_cmbn_settp cmnics on cnmi.cart_nft_ming_reg_id = cmnics.cart_nft_ming_reg_id and cnmi.cart_nft_ming_st_cd  = 'NF02400002'")
			dmcnici = dmcnici.Joins("inner join cart_nft_item_cmbn_info cnici on cmnics.cart_nft_ming_reg_id = cmnics.cart_nft_ming_reg_id and cmnics.cart_nft_item_cmbn_reg_id = cnici.cart_nft_item_cmbn_reg_id and cnici.cart_nft_item_cmbn_st_cd = 'NF02800002'")
			dmcnici = dmcnici.Joins("inner join cart_ming_nft_item_cmbn_settp_prbt cmnicsp on cnmi.cart_nft_ming_reg_id  = cmnicsp.cart_nft_ming_reg_id")
			dmcnici = dmcnici.Where("cnmi.cart_nft_ming_reg_id = ?", cartNftMingInfo.CartNftMingRegId)
			dmcnici = dmcnici.Order("RAND()").Limit(1)
			if err := dmcnici.Take(&tmpCartMingNftItemCmbnSettpPrbt).Error; err != nil {
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "KlaytnNewCartNftCre-->tmpCartMingNftItemCmbnSettpPrbt", tmpCartMingNftItemCmbnSettpPrbt)
				return false, bcncommon.E000100001, bcncommon.E000100001Msg
			}

			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "===============>KlaytnNewCartNftCre-->tmpCartMingNftItemCmbnSettpPrbt", tmpCartMingNftItemCmbnSettpPrbt)

			imgCreReqInfo := ImgCreReqInfo{
				CartNftMingInfo:      cartNftMingInfo,                                      // 카르텔 민팅 정보
				IssQnt:               int(mingTokenId),                                     // 민팅 번호
				CartNftMingRegId:     cartNftMingInfo.CartNftMingRegId,                     // 카르텔 NFT 민팅 등록 ID
				CartNftItemCmbnRegId: tmpCartMingNftItemCmbnSettpPrbt.CartNftItemCmbnRegId, // 카르텔 NFT 아이템 조합 등록 ID
			}

			// 랜덤 이미지 조합
			for i := 0; i < 100; i++ {

				resultFlag, errCd, errMsg, curImgFileNmCreTmp, cartNftImgHashTmp, curImgCreCartNftItemImgInfoList := KlaytnNewCartNftImgCre(db, pAdmnInfo, imgCreReqInfo) // 이미지 랜덤 조합 생성

				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "===============>KlaytnNewCartNftCre-->resultFlag", resultFlag)
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "===============>KlaytnNewCartNftCre-->errCd", errCd)
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "===============>KlaytnNewCartNftCre-->errMsg", errMsg)
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "===============>KlaytnNewCartNftCre-->curImgFileNmCreTmp", curImgFileNmCreTmp)
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "===============>KlaytnNewCartNftCre-->cartNftImgHashTmp", cartNftImgHashTmp)

				if !resultFlag {
					continue
				} else {
					curImgFileNmCre = curImgFileNmCreTmp
					cartNftImgHash = cartNftImgHashTmp
					tmpImgCreCartNftItemImgInfolist = curImgCreCartNftItemImgInfoList
					break
				}
			}

			// 민팅 시작
			// smart contract 정보 조회  ====================================================================================================
			var smctrtInfo dbmlmafiacart.CartSmctrtInfo

			dSmctrtInfo := db.Select(`
						cart_reg_id, smctrt_reg_id, smctrt_no, blkchn_dv_cd, cart_smctrt_cd, smctrt_nm, smctrt_st_cd, trsn_id, smctrt_addr, abi_file_path, regdt, regr, moddt, modifr
			`)
			dSmctrtInfo = dSmctrtInfo.Table("cart_smctrt_info")
			dSmctrtInfo = dSmctrtInfo.Where("cart_reg_id = ?", cartNftMingInfo.CartRegId)
			dSmctrtInfo = dSmctrtInfo.Where("smctrt_reg_id = ?", cartNftMingInfo.SmctrtRegId)
			dSmctrtInfo = dSmctrtInfo.Where("blkchn_dv_cd = ?", cartNftMingInfo.BlkchnDvCd)
			dSmctrtInfo = dSmctrtInfo.Where("smctrt_st_cd = 'BC00400001'")
			err = dSmctrtInfo.Find(&smctrtInfo).Error
			if err != nil {
				utility.PrintLog("", bcncommon.SystemLogError, "KlaytnNewCartNftCre-->smctrtInfo", err.Error())
				return false, bcncommon.E000100001, bcncommon.E000100001Msg
			}

			// 카르텔 NFT 민팅  ====================================================================================================
			cartNftMintReq := PolyCartNftMintReq{
				CartMingNftRegId: cartNftMingInfo.CartNftMingRegId, // 카르텔NFT민팅등록ID
				BlkchnDvCd:       cartNftMingInfo.BlkchnDvCd,       //블록체인구분코드
				SmctrtAddr:       smctrtInfo.SmctrtAddr,            //스마트컨트랙트주소
				CartRegId:        cartNftMingInfo.CartRegId,        //카르텔등록ID
				CartNftKindRegId: cartNftMingInfo.CartNftKindRegId, //카르텔NFT종류등록ID
				CartNftCtgrRegId: cartNftMingInfo.CartNftCtgrRegId, //카르텔nft카테고리등록id
				CartNftNm:        cartNftMingInfo.CartNftMingNm,    //카르텔NFT명 mafCrdMingInfo.NftNm -> 위 조회된 이미지의 카드명 사용
				CartNftDestn:     cartNftMingInfo.CartNftMingDestn, //카르텔NFT설명 mafCrdMingInfo.NftDestn -> 위 조회된 이미지의 카드 설명 사용
				CmbnRcgnValue:    cartNftImgHash,                   //조합식별값 cartNftImgHash-> 위 조회된 이미지의 해시 생성
				DupCunt:          0,
				TknId:            mingTokenId,
			}

			resultFlag, errCd, errMsg, cartNftNo := KlayCartNftCre(db, pAdmnInfo, cartNftMintReq, pClient)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "KlaytnNewCartNftCre-->resultFlag", resultFlag)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "KlaytnNewCartNftCre-->resultFlag", errCd)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "KlaytnNewCartNftCre-->resultFlag", errMsg)
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "KlaytnNewCartNftCre-->mafCrdMingReply", cartNftNo)

			//var resultFlag bool = false

			// 민팅 성공
			if resultFlag {

				// 카르텔 NFT 정보 조회  ====================================================================================================
				var cartNftTmp dbmlmafiacart.CartNft
				err = db.Where("cart_nft_no = ?", cartNftNo).First(&cartNftTmp).Error
				if err != nil {
					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "KlaytnNewCartNftCre-->cartNftTmp", cartNftTmp)
					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "KlaytnNewCartNftCre-->cartNftTmp", err.Error())
					return false, bcncommon.E000100001, bcncommon.E000100001Msg
				}

				// 카르텔 정보 조회  ====================================================================================================
				var cartTmp dbmlmafiacart.Cart
				err = db.Where("cart_reg_id = ?", cartNftTmp.CartRegId).First(&cartTmp).Error
				if err != nil {
					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "KlaytnNewCartNftCre-->cartTmp", cartTmp)
					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "KlaytnNewCartNftCre-->cartTmp", err.Error())
					return false, bcncommon.E000100001, bcncommon.E000100001Msg
				}

				// 카르텔 NFT 파일 업로드 URL 설정  ====================================================================================================
				var cartNftFileUpUrl string = cartNftTmp.BlkchnDvCd + "/CM00700013/" + cartTmp.CartNo + "/BC01000002/"

				// 카르텔 NFT 이미지 업로드  ====================================================================================================
				fImage, err := os.Open(curImgFileNmCre) // 업로드 이미지 생성
				imageS3Client := utility.AwsS3Client()
				imageUploader := manager.NewUploader(imageS3Client)
				uploadImgFileNm := strconv.Itoa(int(cartNftTmp.NftTknId)) + ".png"

				uploadOutput, err := imageUploader.Upload(context.TODO(), &s3.PutObjectInput{
					Bucket: aws.String(app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile]),
					Key:    aws.String(cartNftFileUpUrl + uploadImgFileNm),
					Body:   fImage,
				})
				if err != nil {
					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "KlaytnNewCartNftCre-->cartNftImg create err cartNftImg", cartNftFileUpUrl+uploadImgFileNm)
					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "KlaytnNewCartNftCre-->imageUploader", err.Error())
					return false, bcncommon.E000100001, bcncommon.E000100001Msg
				}

				curImgUrl := uploadOutput.Location

				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "KlaytnNewCartNftCre->uploadOutput", uploadOutput)
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "KlaytnNewCartNftCre->curImgUrl", curImgUrl)

				// 카르텔 NFT 이미지 정보 생성  ====================================================================================================
				// DB 시간 조회
				srvrTime, _ := utility.GetSrvrTime(db)

				// 카르텔 NFT 이미지 정보 생성
				cartNftImg := dbmlmafiacart.CartNftImg{
					CartNftRegId:  cartNftTmp.CartNftRegId, //카르텔NFT등록ID
					ImgResolCd:    "CM00300001",            //이미지해상도코드
					FilePhycPath:  "",                      //파일물리경로
					FileLogicPath: curImgUrl,               //파일논리경로
					Regdt:         srvrTime,                //등록일
					Regr:          "",                      //등록자
				}
				if err := db.Create(&cartNftImg).Error; err != nil {
					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "KlaytnNewCartNftCre-->cartNftImg create err cartNftImg", cartNftImg)
					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
					return false, bcncommon.E000100001, bcncommon.E000100001Msg
				}

				// 카르텔 NFT Json 파일 생성  ====================================================================================================
				// 참조템플릿 : https://github.com/ethereum/EIPs/blob/master/EIPS/eip-1155.md#erc-1155-metadata-uri-json-schema
				// Attribute : Json Attribute
				type Attribute struct {
					TraitType string `json:"trait_type"`
					AttValue  string `json:"value"`
				}

				// NftJsonInfo : Json
				type NftJsonInfo struct {
					NftName              string      `json:"name"`
					Description          string      `json:"description"`
					FeeRecipient         string      `json:"fee_recipient"`
					SellerFeeBasisPoints int         `json:"seller_fee_basis_points"`
					ImageURL             string      `json:"image"`
					ExternalURL          string      `json:"external_url"`
					Attributes           []Attribute `json:"attributes"`
				}

				var attributes []Attribute

				// Json propertys 정보 생성
				for _, jsonItemImg := range tmpImgCreCartNftItemImgInfolist {
					var jsonAttributeTmp Attribute
					jsonAttributeTmp.TraitType = jsonItemImg.MingCtgrEngNm
					jsonAttributeTmp.AttValue = jsonItemImg.CartNftItemEngNm
					attributes = append(attributes, jsonAttributeTmp)
				}

				nftJsonName := strings.Replace(cartNftMingInfo.CartNftMingNm, "$CHG_STRING1$", strconv.Itoa(int(cartNftTmp.NftTknId)), -1) // nft명

				nftJson := NftJsonInfo{
					NftName:     nftJsonName,
					Description: cartNftMingInfo.CartNftMingDestn,
					ImageURL:    curImgUrl,
					Attributes:  attributes,
				}

				metadataJson, err := json.MarshalIndent(nftJson, "", " ")
				if err != nil {
					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "PolygonMinttMing->json.MarshalIndent nft1155Json", err.Error())
					return false, bcncommon.E000100001, bcncommon.E000100001Msg
				}

				var nftJsonFileUrl string
				var nftJsonFileNm string
				var curImgFileNmUrl string = "" // 이미지 경로 임시
				curImgFileNmUrl = app.GetConfig().LocalTempFilePath + "/cartnft/"

				nftJsonFileNm = strconv.Itoa(int(cartNftTmp.NftTknId)) + ".json"
				nftJsonFileUrl = curImgFileNmUrl + nftJsonFileNm

				err = os.WriteFile(nftJsonFileUrl, metadataJson, 0644)
				if err != nil {
					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "PolygonMinttMing->JsonFile WriteFile", err.Error())
					return false, bcncommon.E000100001, bcncommon.E000100001Msg
				}

				// 카르텔 NFT Json 업로드  ====================================================================================================
				jsons3Client := utility.AwsS3Client()
				jsonUploader := manager.NewUploader(jsons3Client)

				jsonFile, err := os.Open(nftJsonFileUrl)

				uploadOutput, err = jsonUploader.Upload(context.TODO(), &s3.PutObjectInput{
					Bucket: aws.String(app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile]),
					Key:    aws.String(cartNftFileUpUrl + nftJsonFileNm),
					Body:   jsonFile,
				})
				if err != nil {
					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "PolygonMinttMing->jsonUploader.Upload", err.Error())
					return false, bcncommon.E000100001, bcncommon.E000100001Msg
				}

				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "PolygonMinttMing->uploadOutput", uploadOutput)

				// 카르텔 NFT 민팅 정보 업데이트  ====================================================================================================
				err = db.Exec(`
					UPDATE cart_nft_ming_info SET
					ming_cplt_cunt = ming_cplt_cunt + 1
					WHERE cart_nft_ming_reg_id = ?`, cartNftMingInfo.CartNftMingRegId).Error
				if err != nil {
					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "PolygonMinttMing->cart_nft_ming_info update")
					return false, bcncommon.E000100001, bcncommon.E000100001Msg
				}
			} else {
				return false, bcncommon.E000100001, bcncommon.E000100001Msg
			}
		}
	}

	return true, "", ""

}

// KlaytnNewCartNftImgCre : 클레이튼 신규 카르텔 NFT 이미지 생성
// @Summary :
// @Description :
func KlaytnNewCartNftImgCre(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pImgCreReqInfo ImgCreReqInfo) (bool, string, string, string, string, []tmpImgCreCartNftItemImgInfo) {

	var (
		tmpCartNftMingCtgrInfoList []dbmlmafianft.CartNftMingCtgrInfo // 카르텔NFT민팅카테고리정보 임시 저장
		tmpCartNftItemImgInfoList  []tmpImgCreCartNftItemImgInfo      // 카르텔NFT아이템이미지정보 목록 임시 저장
	)

	// 카르텔민팅NFT아이템조합설정확률 + 카르텔NFT아이템조합정보 + 카르텔NFT민팅조합연결정보 + 카르텔NFT민팅카테고리정보 조인된 목록 조회
	dmtest := db.Select(`
	cnmci.cart_nft_ming_ctgr_reg_id, 
	cnmci.cart_nft_ming_reg_id, 
	cnmci.ming_ctgr_no, 
	cnmci.ming_ctgr_nm, 
	cnmci.ming_ctgr_st_cd, 
	cnmci.ming_ctgr_eng_nm,
	cnmci.ming_ctgr_rcgn_value, 
	cnmci.srt_seq
	`)
	dmtest = dmtest.Table("cart_nft_ming_info cnmi")
	dmtest = dmtest.Joins("inner join cart_ming_nft_item_cmbn_settp cmnics on cnmi.cart_nft_ming_reg_id = cmnics.cart_nft_ming_reg_id and cnmi.cart_nft_ming_st_cd  = 'NF02400002'")
	dmtest = dmtest.Joins("inner join cart_nft_item_cmbn_info cnici on cmnics.cart_nft_ming_reg_id = cmnics.cart_nft_ming_reg_id and cmnics.cart_nft_item_cmbn_reg_id = cnici.cart_nft_item_cmbn_reg_id and cnici.cart_nft_item_cmbn_st_cd = 'NF02800002'")
	dmtest = dmtest.Joins("inner join cart_nft_ming_cmbn_cnnt_info cnmcci on cnici.cart_nft_item_cmbn_reg_id = cnmcci.cart_nft_item_cmbn_reg_id")
	dmtest = dmtest.Joins("inner join cart_nft_ming_ctgr_info cnmci on cnmcci.cart_nft_ming_ctgr_reg_id = cnmci.cart_nft_ming_ctgr_reg_id and cnmci.ming_ctgr_st_cd  = 'NF03000002'")
	dmtest = dmtest.Where("cnmi.cart_nft_ming_reg_id = ? and cnici.cart_nft_item_cmbn_reg_id = ?", pImgCreReqInfo.CartNftMingRegId, pImgCreReqInfo.CartNftItemCmbnRegId)
	dmtest = dmtest.Order("cnmci.srt_seq")
	if err := dmtest.Scan(&tmpCartNftMingCtgrInfoList).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "KlaytnNewCartNftImgCre-->tmpCartNftMingCtgrInfoList", err.Error())
		return false, "", "", "", "", nil
	}

	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "===============>KlaytnNewCartNftImgCre-->tmpCartNftMingCtgrInfoList", tmpCartNftMingCtgrInfoList)

	for _, cartNftMingCtgrInfo := range tmpCartNftMingCtgrInfoList {

		var (
			tmpCartNftItemImgInfo tmpImgCreCartNftItemImgInfo // 카르텔NFT아이템이미지정보 목록 임시 저장
		)

		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "===============>KlaytnNewCartNftImgCre-->cartNftMingCtgrInfo", cartNftMingCtgrInfo)

		// 카르텔민팅NFT아이템조합설정확률 + 카르텔NFT아이템조합정보 + 카르텔NFT민팅조합연결정보 + 카르텔NFT민팅카테고리정보 + 카르텔NFT민팅카테고리아이템연결정보 + 카르텔NFT아이템정보 + 카르텔NFT아이템이미지정보 조회
		dmcniii := db.Select(`
			cnmci.ming_ctgr_eng_nm,
			cniii.cart_nft_item_reg_id, 
			cniii.img_resol_cd, 
			cniii.img_nm, 
			cniii.img_logic_path, 
			cniii.img_phyc_path,
			cnii.cart_nft_item_eng_nm
			`)
		dmcniii = dmcniii.Table("cart_nft_ming_info cnmi")
		dmcniii = dmcniii.Joins("inner join cart_ming_nft_item_cmbn_settp cmnics on cnmi.cart_nft_ming_reg_id = cmnics.cart_nft_ming_reg_id and cnmi.cart_nft_ming_st_cd  = 'NF02400002'")
		dmcniii = dmcniii.Joins("inner join cart_nft_item_cmbn_info cnici on cmnics.cart_nft_ming_reg_id = cmnics.cart_nft_ming_reg_id and cmnics.cart_nft_item_cmbn_reg_id = cnici.cart_nft_item_cmbn_reg_id and cnici.cart_nft_item_cmbn_st_cd = 'NF02800002'")
		dmcniii = dmcniii.Joins("inner join cart_nft_ming_cmbn_cnnt_info cnmcci on cnici.cart_nft_item_cmbn_reg_id = cnmcci.cart_nft_item_cmbn_reg_id")
		dmcniii = dmcniii.Joins("inner join cart_nft_ming_ctgr_info cnmci on cnmcci.cart_nft_ming_ctgr_reg_id = cnmci.cart_nft_ming_ctgr_reg_id and cnmci.ming_ctgr_st_cd  = 'NF03000002'")
		dmcniii = dmcniii.Joins("inner join cart_nft_ming_ctgr_item_cnnt_info cnmcici on cnmci.cart_nft_ming_ctgr_reg_id = cnmcici.cart_nft_ming_ctgr_reg_id")
		dmcniii = dmcniii.Joins("inner join cart_nft_item_info cnii on cnmcici.cart_nft_item_reg_id = cnii.cart_nft_item_reg_id")
		dmcniii = dmcniii.Joins("inner join cart_nft_item_img_info cniii on cnii.cart_nft_item_reg_id = cniii.cart_nft_item_reg_id and cniii.img_resol_cd = 'CM00300001'")
		dmcniii = dmcniii.Where("cnmi.cart_nft_ming_reg_id = ?", pImgCreReqInfo.CartNftMingRegId)
		dmcniii = dmcniii.Where("cnici.cart_nft_item_cmbn_reg_id = ?", pImgCreReqInfo.CartNftItemCmbnRegId)
		dmcniii = dmcniii.Where("cnmci.cart_nft_ming_ctgr_reg_id = ?", cartNftMingCtgrInfo.CartNftMingCtgrRegId)
		dmcniii = dmcniii.Order("RAND()").Limit(1)
		if err := dmcniii.Take(&tmpCartNftItemImgInfo).Error; err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "KlaytnNewCartNftImgCre-->tmpCartNftItemImgInfo", tmpCartNftItemImgInfo)
			return false, "", "", "", "", nil
		}

		tmpCartNftItemImgInfoList = append(tmpCartNftItemImgInfoList, tmpCartNftItemImgInfo)

		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "===============>KlaytnNewCartNftImgCre-->tmpCartNftItemImgInfoList", tmpCartNftItemImgInfoList)
	}

	// 마피아카드아이템 랜덤 목록 이미지 병합 loop
	var iCnt int = 0
	var baseImage []*gim.Grid
	var mergeImages []*gim.Grid

	for _, itemImg := range tmpCartNftItemImgInfoList {

		if iCnt == 0 {
			if len(itemImg.ImgNm) > 0 {
				baseImage = []*gim.Grid{
					{
						ImageFilePath: app.GetConfig().LocalUploadFilePath + "/mafiacarditemimage/" + itemImg.ImgLogicPath,
					},
				}
			} else {
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftImgCre-->pMafCrdItemImgList->baseImage", baseImage)
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftImgCre-->pMafCrdItemImgList->mergeImages", mergeImages)
				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftImgCre-->pMafCrdItemImgList->len(itemImg.ImgNm)", itemImg.ImgLogicPath)
				return false, bcncommon.E000100001, bcncommon.E000100001Msg, "", "", nil
			}
		} else {
			curMergeImages := gim.Grid{
				ImageFilePath: app.GetConfig().LocalUploadFilePath + "/mafiacarditemimage/" + itemImg.ImgLogicPath,
				OffsetX:       0,
				OffsetY:       0,
			}

			mergeImages = append(mergeImages, &curMergeImages)
		}

		iCnt++
	}

	baseImage[0].Grids = mergeImages

	rgba, err := gim.New(baseImage, 1, 1).Merge()
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftImgCre-->pMafCrdItemImgList->gim", err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, "", "", nil
	}

	// save the output to jpg or png
	var curImgFileNmCreTmp string = "" // 임시 생성 이미지 파일명
	curImgFileNmCreTmp = app.GetConfig().LocalUploadFilePath + "/cartnftimage/" + "" + strconv.Itoa(pImgCreReqInfo.IssQnt) + ".png"
	file, err := os.Create(curImgFileNmCreTmp)

	err = png.Encode(file, rgba)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftImgCre-->pMafCrdItemImgList->gim->png.Encode", err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, "", "", nil
	}

	// 병합 이미지 Hash 생성
	curImgFile, fileErr := os.ReadFile(curImgFileNmCreTmp)
	if fileErr != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftImgCre-->ReadFile", fileErr.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, "", "", nil
	}

	fileHasher := sha512.New()
	fileHasher.Write(curImgFile)
	imgHash := hex.EncodeToString(fileHasher.Sum(nil))

	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "CartNftImgCre-->pMafCrdItemImgList->h.Sum(nil)", imgHash)

	// 기 등록 Hash 체크
	var hashCnt int64 = 0
	db.Table("cart_nft").Where("cmbn_rcgn_value = ?", imgHash).Count(&hashCnt)

	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "CartNftImgCre-->hashCnt", hashCnt)

	// 기 등록된 조합식별값(hash) 체크
	if hashCnt > 0 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "CartNftImgCre-->hashCnt", hashCnt)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, "", "", nil
	}

	return true, "", "", curImgFileNmCreTmp, imgHash, tmpCartNftItemImgInfoList
}

// KlayCartNftCre : 클레이튼 카르텔 NFT 생성
// @Summary :
// @Description :
func KlayCartNftCre(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pCartNftMintReq PolyCartNftMintReq, pWeb3client web3.Client) (bool, string, string, string) {

	// redis에서 카드 트랜잭션 처리에 사용할 업무지갑번호를 찾음
	rClient := utility.RedisInit()
	defer rClient.Close()

	var idx int
	bizWltRedisKey := "BWTX" + pCartNftMintReq.BlkchnDvCd + "BC00700003"
	getKeyErr := rClient.GetKey(bizWltRedisKey, &idx)
	if getKeyErr != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "KlayCartNftCre-->GetKey", "redisKey", bizWltRedisKey)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, getKeyErr.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, ""
	}

	// 플랫폼에서 사용하는 업무지갑을 모두 가져옴
	var bizWlts []dbmlmafiacommon.BizWlt
	dbBizWlts := db.Table("biz_wlt").Where("utlz_dv_cd = 'BC00700003'").Where("blkchn_dv_cd = ?", pCartNftMintReq.BlkchnDvCd).Order("regdt").Scan(&bizWlts)
	if err := dbBizWlts.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "KlayCartNftCre-->dbBizWlts.Scan")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, ""
	}

	if dbBizWlts.RowsAffected == 0 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "KlayCartNftCre-->dbBizWlts.Scan result")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, dbBizWlts.RowsAffected)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, ""
	}

	// redis에서 찾은 지갑번호(idx)가 실제 운영중인 업무지갑 갯수보다 큰 경우
	if idx >= len(bizWlts) {
		idx = 0
	}
	bizWltRegID := bizWlts[idx].BizWltRegId
	bizWltAddr := "0x" + bizWlts[idx].WltAddr

	// 스마트컨트랙트 정보 가져옴
	var smctrtInfo dbmlmafiacart.CartSmctrtInfo

	dSmctrtInfo := db.Select(`
						cart_reg_id, smctrt_reg_id, smctrt_no, blkchn_dv_cd, cart_smctrt_cd, smctrt_nm, smctrt_st_cd, trsn_id, smctrt_addr, abi_file_path, regdt, regr, moddt, modifr
			`)
	dSmctrtInfo = dSmctrtInfo.Table("cart_smctrt_info")
	dSmctrtInfo = dSmctrtInfo.Where("blkchn_dv_cd = ?", pCartNftMintReq.BlkchnDvCd)
	dSmctrtInfo = dSmctrtInfo.Where("smctrt_addr = ?", pCartNftMintReq.SmctrtAddr)
	dSmctrtInfo = dSmctrtInfo.Where("smctrt_st_cd = 'BC00400001'")
	err := dSmctrtInfo.Find(&smctrtInfo).Error
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "KlayCartNftCre-->CartSmctrtInfo", "smartcontract_code", pCartNftMintReq.SmctrtAddr)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, ""
	}

	keyPath := filepath.Join(pCartNftMintReq.BlkchnDvCd, bizWltAddr, bizWltAddr+".json")
	password, errMsg := klaytnsdkutility.GetPassword(bizWlts[idx].WltPsw, bcnmafiacommon.Wk)
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "KlayCartNftCre-->GetPassword")
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, errMsg)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, ""
	}

	execTxInfo := klaytnsdkbmlcommon.ExecTxInfo{
		Account:      bizWltAddr,
		To:           smctrtInfo.SmctrtAddr,
		FuncName:     "mint",
		Path:         keyPath,
		ContractType: smctrtInfo.SmctrtNo,
		Bucket:       bcnmafiacommon.MafiaBucketBwKeyFile,
		Password:     password,
	}

	txInfo, errMsg := klaytnsdkservice.ExecTx(execTxInfo, pWeb3client, common.HexToAddress(bizWltAddr))
	if strings.Compare(errMsg, "") != 0 {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "KlayCartNftCre-->ExecTx", "execTxInfo", execTxInfo, "to", bizWltAddr)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, errMsg)
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, ""
	}

	var (
		txStatus = bcnmafiacommon.TxStatusP
		receipt  *klaytnsdkbmlcommon.ReceiptNew
	)

	for i := 0; i < 10000; i++ {
		isChecked, _ := klaytnsdkservice.CheckTxHash(txInfo, pWeb3client)
		if isChecked {
			receipt, err = polygonsdkservice.GetTransactionReceiptNew(txInfo.Hash)
			txStatus = klaytnsdkservice.CheckReceiptStatus(txInfo.Hash.String(), receipt, err)

			// 성공 혹은 실패일 때는 루프 탈출
			if strings.Compare(txStatus, bcnmafiacommon.TxStatusP) != 0 {
				break
			}
		}
		time.Sleep(time.Second * 10)
	}

	// DB 시간 조회
	srvrTime, _ := utility.GetSrvrTime(db)

	// 등록ID 생성
	nftCrdRegId := utility.MakeBizID("CN", 4)
	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "KlayCartNftCre-->nftCrdRegId=", nftCrdRegId)

	// 카르텔NFT번호 생성
	cartNftNo := utility.MakeBizNumber("CN", 18)
	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "KlayCartNftCre-->cartNftNo=", cartNftNo)

	// 카르텔 NFT 생성
	cartNft := dbmlmafiacart.CartNft{
		CartNftRegId:     nftCrdRegId,                      //카르텔NFT등록ID
		CartRegId:        pCartNftMintReq.CartRegId,        //카르텔등록ID
		CartMingNftRegId: pCartNftMintReq.CartMingNftRegId, //카르텔민팅NFT등록ID
		CartNftKindRegId: pCartNftMintReq.CartNftKindRegId, //카르텔NFT종류등록ID
		SaleNftCrdRegId:  "",                               //판매NFT카드등록ID
		CartNftNo:        cartNftNo,                        //카르텔NFT번호
		CartNftIssNo:     "",                               //카르텔NFT발행번호
		CartNftIssSeq:    0,                                //카르텔NFT발행SEQ
		CartNftNm:        pCartNftMintReq.CartNftNm,        //카르텔NFT명
		CartNftDestn:     pCartNftMintReq.CartNftDestn,     //카르텔NFT설명
		CartNftStCd:      "",                               //카르텔NFT상태코드
		BizWltRegId:      bizWltRegID,                      //업무지갑등록ID
		BlkchnDvCd:       pCartNftMintReq.BlkchnDvCd,       //블록체인구분코드
		SmctrtRegId:      smctrtInfo.SmctrtRegId,           //스마트컨트랙트등록ID
		TrsnId:           "",                               //트랜잭션ID
		NftTknId:         0,                                //NFT토큰ID
		CurOwnrMmbRegId:  "",                               //현재소유자회원등록ID
		CmbnRcgnValue:    pCartNftMintReq.CmbnRcgnValue,    //조합식별값
		Regdt:            srvrTime,                         //등록일
		Regr:             "",                               //등록자
		LrgqRegSeq:       0,                                //대량등록SEQ
		DupCunt:          pCartNftMintReq.DupCunt,          //중복개수
	}

	// 카르텔NFT 정보 생성
	if err := db.Create(&cartNft).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "KlayCartNftCre-->dbmlmafianft.NftCrd", cartNft)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, ""
	}

	// 카르텔 NFT 카테고리 맵핑 정보 생성
	cartNftCtgrMapp := dbmlmafiacart.CartNftCtgrMapp{
		CartNftRegId:     nftCrdRegId,                      //카르텔NFT등록ID
		CartNftCtgrRegId: pCartNftMintReq.CartNftCtgrRegId, //카르텔nft카테고리등록id
		Regdt:            srvrTime,                         //등록일
		Regr:             "",                               //등록자
	}
	if err := db.Create(&cartNftCtgrMapp).Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "KlayCartNftCre-->cartNftCtgrMapp create err", cartNftCtgrMapp)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, ""
	}

	switch txStatus {
	case bcnmafiacommon.TxStatusP:
		// pending일 때 처리
		cartNft.TrsnId = txInfo.Hash.String()[2:]
		cartNft.CartNftStCd = "NF00300008"

		hashString := txInfo.Hash.Hex()
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogInfo, "KlayCartNftCre-->pending job", hashString+" is pending")

		rClient := utility.RedisInit()
		defer rClient.Close()

		redisValue := klaytnsdkbmlcommon.ValuesForBatch{
			NftCrdRegId: nftCrdRegId,
			Function:    "mint",
		}
		if err := rClient.SetKey("K"+hashString, redisValue, 0); err != nil {
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "KlayCartNftCre-->MafCrdMingReqJob-->SetKey", "transaction '"+hashString+"' setKey error")
			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "KlayCartNftCre-->MafCrdMingReqJob-->SetKey", err.Error())
		}
	case bcnmafiacommon.TxStatusS:
		// 성공일 때 처리
		abiMap := klaytnsdkservice.GetAbiMap()
		ok, logs := polygonsdkservice.GetNftEventLogs(*receipt, abiMap[smctrtInfo.SmctrtNo])

		if ok {
			var targetLog klaytnsdkbmlcommon.EventLogs
			for _, log := range logs {
				// TransferSingle : 1155  Transfer : 721
				if strings.Compare(log.Name, "TransferSingle") == 0 || strings.Compare(log.Name, "Transfer") == 0 {
					targetLog = log
					break
				}
			}

			for _, param := range targetLog.Params {
				// id : 1155  tokenId : 721
				if strings.Compare(param.Name, "id") == 0 || strings.Compare(param.Name, "tokenId") == 0 {
					_tokenId, err := strconv.ParseInt(param.Value, 0, 64)
					if err != nil {
						utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "KlayCartNftCre-->ParseInt(tokenId)", "param.Value", param.Value)
						utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
						return false, bcncommon.E000100001, bcncommon.E000100001Msg, ""
					}

					cartNft.NftTknId = _tokenId
					break
				}
			}
			cartNft.TrsnId = txInfo.Hash.String()[2:]
			cartNft.CartNftStCd = "NF00300003"
		}
	case bcnmafiacommon.TxStatusF:
		// 실패일 때 처리
		cartNft.TrsnId = txInfo.Hash.String()[2:]
		cartNft.CartNftStCd = "NF00300010"
	}

	cartNftName := strings.Replace(pCartNftMintReq.CartNftNm, "$CHG_STRING1$", strconv.Itoa(int(cartNft.NftTknId)), -1) // nft명

	// 카르텔 NFT 정보 수정
	err = db.Exec(`
					UPDATE cart_nft SET
					cart_nft_nm = ?,
					nft_tkn_id = ?,
					trsn_id = ?,
					cart_nft_st_cd = ?
					WHERE cart_nft_reg_id = ?`, cartNftName, cartNft.NftTknId, cartNft.TrsnId, cartNft.CartNftStCd, nftCrdRegId).Error
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "KlayCartNftCre-->cart_nft update", "cartNft", cartNft)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg, ""
	}

	// 업무지갑 밸런스 가져옴
	var coinTknBalance string

	balance, err := pWeb3client.GetBalance(context.TODO(), bizWltAddr, nil)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "KlayCartNftCre-->GetBalance", "biz_wlt_addr", bizWltAddr)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
	}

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
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "KlayCartNftCre-->NewFromString", "balance", coinTknBalance)
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
	}

	// 업무 지갑에 보유코인수량 변경 반영
	dbBizWltUpdateTransfer := db.Table("biz_wlt").Where("biz_wlt_reg_id = ? AND blkchn_dv_cd = ?", bizWlts[idx].BizWltRegId, bcnmafiacommon.ChainKlaytn).UpdateColumns(map[string]interface{}{
		"hold_coin_qnt": holdBalance,
		"moddt":         srvrTime,
		"modifr":        "",
	})

	if err := dbBizWltUpdateTransfer.Error; err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "KlayCartNftCre-->dbBizWltUpdateTransfer UpdateColumns", "biz_wlt_reg_id", bizWlts[idx].BizWltRegId, "hold_coin_qnt", holdBalance.String())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
	}

	// 다음 업무지갑을 가져올 수 있도록 idx를 1만큼 증가
	idx++
	setKeyErr := rClient.SetKey(bizWltRedisKey, idx, 0)
	// 에러이지만 업무지갑 분배 실패를 서비스동작 실패로 볼 이유는 없으므로 로그만 생성
	if setKeyErr != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "KlayCartNftCre-->SetKey", setKeyErr.Error())
	}

	return true, "", "", cartNftNo

}

//
//func PolygonMinttMing(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pClient web3.Client) (rslt bool, errCd string, errMsg string) {
//
//	var (
//		cartNftMingInfoList []dbmlmafianft.CartNftMingInfo // 카르텔NFT민팅정보
//		jsonFileinfo        JsonFileInfo
//	)
//
//	// 민팅 현황 테이블 조회
//	d := db.Select("cart_nft_ming_reg_id, cart_reg_id, cart_nft_ming_no, cart_nft_ming_nm, blkchn_dv_cd, cart_nft_ming_st_cd, nft_ming_dv_cd, nft_file_cre_dv_cd, nft_file_stog_dv_cd, nft_file_wdth_len, nft_file_vrtn_len, tot_ming_cunt, ming_cplt_cunt")
//	d = d.Table("cart_nft_ming_info")
//	rows, err := d.Scan(&cartNftMingInfoList).Rows()
//	defer func(rows *sql.Rows) {
//		err := rows.Close()
//		if err != nil {
//			return
//		}
//	}(rows)
//	if err != nil {
//		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonMinttMing-->cartNftMingInfoList", err.Error())
//		return false, bcncommon.E000100001, bcncommon.E000100001Msg
//	}
//
//	// 민팅 현황 테이블 loop
//	for rows.Next() {
//		var cartNftMingInfo dbmlmafianft.CartNftMingInfo // 마피아카드민팅정보
//
//		err := db.ScanRows(rows, &cartNftMingInfo)
//		if err != nil {
//			utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "PolygonMinttMing-->cartNftMingInfo", err.Error())
//			return false, bcncommon.E000100001, bcncommon.E000100001Msg
//		}
//
//		// 완료된 수량 이어서 민팅
//		for issQnt := cartNftMingInfo.MingCpltCunt + 1; issQnt <= cartNftMingInfo.TotMingCunt; issQnt++ {
//
//			var newCart dbmlmafiacart.Cart       // 카르텔 정보
//			var newCartNft dbmlmafiacart.CartNft // 카르텔NFT 정보
//			var cartNftImgCreUrl string          // 카르텔NFT이미지생성 URL
//			var cartNftImgHash string            // 카르텔NFT이미지조합식별값
//
//			// 외주 이미지 적용 Start ====================================================================================================
//			// issQnt 에 해당하는 이미지 조회
//			var mafCrdMingCtgrList []dbmlmafianft.MafCrdMingCtgr // 카르텔NFT민팅카테고리목록
//
//			dmcic := db.Select("cart_nft_kind_reg_id, cart_nft_ctgr_reg_id, reg_seq, img_path, json_path, cplt_yn, moddt, crd_nm, crd_destn")
//			dmcic = dmcic.Table("cnft.maf_crd_ming_ctgr mcmc")
//			dmcic = dmcic.Where("cplt_yn = 'N'")
//			dmcic = dmcic.Where("cart_nft_kind_reg_id = ?", mafCrdMingInfo.CartNftKindRegId)
//			dmcic = dmcic.Where("cart_nft_ctgr_reg_id = ?", mafCrdMingInfo.CartNftCtgrRegId)
//			dmcic = dmcic.Order("cart_nft_kind_reg_id, cart_nft_ctgr_reg_id, reg_seq")
//			if err := dmcic.Take(&mafCrdMingCtgrList).Error; err != nil {
//				utility.PrintLog(nil, bcncommon.SystemLogError, "MafCrdMing-->mafCrdMingCtgrList err : mafCrdMingInfo.CartNftKindRegId", mafCrdMingInfo.CartNftKindRegId)
//				utility.PrintLog(nil, bcncommon.SystemLogError, "MafCrdMing-->mafCrdMingCtgrList err : mafCrdMingInfo.CartNftCtgrRegId", mafCrdMingInfo.CartNftCtgrRegId)
//				utility.PrintLog(nil, bcncommon.SystemLogError, "MafCrdMing-->mafCrdMingCtgrList err", mafCrdMingCtgrList)
//				return false, bcncommon.E000100001, bcncommon.E000100001Msg
//			}
//			mafCrdMingCtgrRows, err := dmcic.Scan(&mafCrdMingCtgrList).Rows()
//			defer func(mafCrdMingCtgrRows *sql.Rows) {
//				err := mafCrdMingCtgrRows.Close()
//				if err != nil {
//					return
//				}
//			}(mafCrdMingCtgrRows)
//			if err != nil {
//				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMing-->mafCrdMingCtgrRows", err.Error())
//				return false, bcncommon.E000100001, bcncommon.E000100001Msg
//			}
//
//			for mafCrdMingCtgrRows.Next() {
//				var mafCrdMingCtgrInfo dbmlmafianft.MafCrdMingCtgr // 카르텔NFT민팅카테고리정보
//
//				err := db.ScanRows(mafCrdMingCtgrRows, &mafCrdMingCtgrInfo)
//				if err != nil {
//					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMing-->mafCrdMingCtgrInfo", err.Error())
//					return false, bcncommon.E000100001, bcncommon.E000100001Msg
//				}
//
//				if len(mafCrdMingCtgrInfo.CartNftKindRegId) <= 0 || len(mafCrdMingCtgrInfo.CartNftKindRegId) <= 0 || len(mafCrdMingCtgrInfo.CartNftCtgrRegId) <= 0 {
//					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMing-->mafCrdMingCtgr is empty : mafCrdMingInfo.CartNftKindRegId", mafCrdMingCtgrInfo.CartNftKindRegId)
//					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMing-->mafCrdMingCtgr is empty : mafCrdMingInfo.CartNftCtgrRegId", mafCrdMingCtgrInfo.CartNftCtgrRegId)
//					return false, bcncommon.E000100001, bcncommon.E000100001Msg
//				}
//
//				// 로컬 이미지 경로 설정
//				mafCrdMingCtgrInfo.ImgPath = "./tempfile/mafiaimages/" + mafCrdMingCtgrInfo.CartNftCtgrRegId + "/" + mafCrdMingCtgrInfo.ImgPath
//				mafCrdMingCtgrInfo.JsonPath = "./tempfile/mafiajsons/" + mafCrdMingCtgrInfo.CartNftCtgrRegId + "/" + mafCrdMingCtgrInfo.JsonPath
//
//				curImgFile, fileErr := os.ReadFile(mafCrdMingCtgrInfo.ImgPath)
//				if fileErr != nil {
//					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMing-->ReadFile", fileErr.Error())
//					return false, bcncommon.E000100001, bcncommon.E000100001Msg
//				}
//
//				fileHasher := sha512.New()
//				fileHasher.Write(curImgFile)
//				imgHash := hex.EncodeToString(fileHasher.Sum(nil))
//
//				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafCrdMing-->curImgFile hash : ", imgHash)
//
//				// 기 등록 Hash 체크
//				var hashCnt int64 = 0
//				db.Table("cart_nft").Where("cmbn_rcgn_value = ?", imgHash).Count(&hashCnt)
//
//				// 기 등록된 조합식별값(hash) 체크
//				//if hashCnt > 0 {
//				//	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMing-->hashCnt", hashCnt)
//				//	return false, bcncommon.E000100001, bcncommon.E000100001Msg
//				//}
//
//				cartNftImgCreUrl = mafCrdMingCtgrInfo.ImgPath
//				cartNftImgHash = imgHash
//
//				// 카드 설명 추출
//				jsonFile, jsonFileErr := os.ReadFile(mafCrdMingCtgrInfo.JsonPath)
//				if jsonFileErr != nil {
//					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMing-->json ReadFile", jsonFileErr.Error())
//					return false, bcncommon.E000100001, bcncommon.E000100001Msg
//				}
//				json.Unmarshal(jsonFile, &jsonFileinfo)
//				mafCrdMingCtgrInfo.CrdDestn = jsonFileinfo.FileDesc
//
//				// 외주 이미지 적용 End ====================================================================================================
//
//				// 민팅 및 카르텔 NFT 정보 생성
//				// var resultFlag bool = false
//				// resultFlag = true
//				cartNftMintReq := CartNftMintReq{
//					BlkchnDvCd:           mafCrdMingInfo.BlkchnDvCd,           //블록체인구분코드
//					SmctrtAddr:           mafCrdMingInfo.SmctrtAddr,           //스마트컨트랙트주소
//					SaleNftCrdRegId:      mafCrdMingInfo.SaleNftCrdRegId,      //판매NFT카드등록ID
//					CartRegId:            mafCrdMingInfo.CartRegId,            //카르텔등록ID
//					CartNftKindRegId:     mafCrdMingInfo.CartNftKindRegId,     //카르텔NFT종류등록ID
//					CartNftCtgrRegId:     mafCrdMingInfo.CartNftCtgrRegId,     //카르텔nft카테고리등록id
//					CartNftCtgrRefnValue: mafCrdMingInfo.CartNftCtgrRefnValue, //카르텔nft카테고리참조값
//					CartNftNm:            mafCrdMingCtgrInfo.CrdNm,            //카르텔NFT명 mafCrdMingInfo.NftNm -> 위 조회된 이미지의 카드명 사용
//					CartNftDestn:         mafCrdMingCtgrInfo.CrdDestn,         //카르텔NFT설명 mafCrdMingInfo.NftDestn -> 위 조회된 이미지의 카드 설명 사용
//					CmbnRcgnValue:        cartNftImgHash,                      //조합식별값 cartNftImgHash-> 위 조회된 이미지의 해시 생성
//					LrgqRegSeq:           mafCrdMingCtgrInfo.RegSeq,
//					DupCunt:              hashCnt,
//				}
//
//				resultFlag, errCd, errMsg, cartNftNo := CartNftCre(db, pAdmnInfo, cartNftMintReq, pClient)
//				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafCrdMing-->resultFlag", resultFlag)
//				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafCrdMing-->resultFlag", errCd)
//				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafCrdMing-->resultFlag", errMsg)
//				utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafCrdMing-->mafCrdMingReply", cartNftNo)
//
//				// 민팅 성공하면 json 파일 생성하여 s3 이미지에 업로드
//				if resultFlag {
//
//					// 민팅된 카르텔 NFT 정보 조회
//					err = db.Where("cart_nft_no = ?", cartNftNo).First(&newCartNft).Error
//					if err != nil {
//						return false, bcncommon.E000100001, bcncommon.E000100001Msg
//					}
//
//					// 카르텔 정보 조회
//					err = db.Where("cart_reg_id = ?", newCartNft.CartRegId).First(&newCart).Error
//					if err != nil {
//						return false, bcncommon.E000100001, bcncommon.E000100001Msg
//					}
//
//					// 카르텔 NFT 이미지 파일 명 및 URL 변수 생성
//					// https: //mafiarmaf.s3.ap-northeast-2.amazonaws.com/{token_id}.json	//마피아카드
//					var curImgFileNm string = ""     // 이미지 파일명
//					var curImgJsonFileNm string = "" // 이미지 Json 파일명
//					var curImgFileUrl string = ""    // 이미지 파일 URL
//
//					curImgFileNm = strconv.Itoa(int(newCartNft.NftTknId)) + ".png"      // 이미지 파일명
//					curImgJsonFileNm = strconv.Itoa(int(newCartNft.NftTknId)) + ".json" // NFT Json 파일명
//
//					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafCrdMing-->curImgFileNm", curImgFileNm)
//					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafCrdMing-->curImgJsonFileNm", curImgJsonFileNm)
//
//					//로컬 카르텔 NFT 이미지 파일을 S3에 업로드 -> cartNftImgCreUrl
//					fImage, err := os.Open(cartNftImgCreUrl) // 업로드 이미지 생성
//					imageS3Client := utility.AwsS3Client()
//					imageUploader := manager.NewUploader(imageS3Client)
//
//					uploadOutput, err := imageUploader.Upload(context.TODO(), &s3.PutObjectInput{
//						Bucket: aws.String(app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile]),
//						Key:    aws.String("BC00100001/CM00700013/" + newCart.CartNo + "/CM00700001/" + newCartNft.CartNftNo + "/" + curImgFileNm),
//						Body:   fImage,
//					})
//					if err != nil {
//						return false, bcncommon.E000100001, bcncommon.E000100001Msg
//					}
//
//					curImgFileUrl = uploadOutput.Location
//
//					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafCrdMing->uploadOutput", uploadOutput)
//					utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MafCrdMing->curImgFileUrl", curImgFileUrl)
//
//					jsonFile, jsonFileErr := os.ReadFile(mafCrdMingCtgrInfo.JsonPath)
//					if jsonFileErr != nil {
//						utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMing-->json ReadFile", jsonFileErr.Error())
//						return false, bcncommon.E000100001, bcncommon.E000100001Msg
//					}
//
//					json.Unmarshal(jsonFile, &jsonFileinfo)
//
//					jsonFileinfo.FileName = newCartNft.CartNftNm
//					jsonFileinfo.ImageUrl = curImgFileUrl
//
//					jsonFileTmp, _ := json.Marshal(jsonFileinfo)
//
//					var uploadJsonURL string = "./tempfile/mafiajsons/" + mafCrdMingCtgrInfo.CartNftCtgrRegId + "/" + curImgJsonFileNm
//					fileWriteErr := os.WriteFile(uploadJsonURL, jsonFileTmp, os.FileMode(0644)) // articles.json 파일에 JSON 문서 저장
//					if fileWriteErr != nil {
//						utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMing-->json ReadFile", jsonFileErr.Error())
//						return false, bcncommon.E000100001, bcncommon.E000100001Msg
//					}
//
//					// 카르텔 NFT meta data json 파일 업로드
//					jsons3Client := utility.AwsS3Client()
//					jsonUploader := manager.NewUploader(jsons3Client)
//
//					jsonUploadFile, err := os.Open(uploadJsonURL)
//
//					uploadOutput, err = jsonUploader.Upload(context.TODO(), &s3.PutObjectInput{
//						Bucket: aws.String(app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketNftCrdFile]),
//						Key:    aws.String(curImgJsonFileNm),
//						Body:   jsonUploadFile,
//					})
//					if err != nil {
//						return false, bcncommon.E000100001, bcncommon.E000100001Msg
//					}
//
//					// DB 시간 조회
//					srvrTime, _ := utility.GetSrvrTime(db)
//
//					// 카르텔 NFT 이미지 정보 생성
//					cartNftImg := dbmlmafiacart.CartNftImg{
//						CartNftRegId:  newCartNft.CartNftRegId, //카르텔NFT등록ID
//						ImgResolCd:    "CM00300001",            //이미지해상도코드
//						FilePhycPath:  "",                      //파일물리경로
//						FileLogicPath: curImgFileUrl,           //파일논리경로
//						Regdt:         srvrTime,                //등록일
//						Regr:          "",                      //등록자
//					}
//					if err := db.Create(&cartNftImg).Error; err != nil {
//						utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MafCrdMing-->cartNftImg create err", cartNftImg)
//						utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000400008, err.Error())
//						return false, bcncommon.E000100001, bcncommon.E000100001Msg
//					}
//
//					// 민팅 완료여부 업데이트
//					err = db.Exec(`
//									UPDATE cnft.maf_crd_ming_ctgr SET
//									cplt_yn = 'Y'
//									WHERE cart_nft_kind_reg_id = ? AND cart_nft_ctgr_reg_id = ? AND reg_seq = ?`, mafCrdMingCtgrInfo.CartNftKindRegId, mafCrdMingCtgrInfo.CartNftCtgrRegId, mafCrdMingCtgrInfo.RegSeq).Error
//					if err != nil {
//						return false, bcncommon.E000100001, bcncommon.E000100001Msg
//					}
//
//					// 민팅 완료건수 업데이트
//					err = db.Exec(`
//									UPDATE cnft.maf_crd_ming_info SET
//									iss_cplt_qnt = iss_cplt_qnt + 1
//									WHERE maf_crd_ming_reg_id = ?`, mafCrdMingInfo.MafCrdMingRegId).Error
//					if err != nil {
//						return false, bcncommon.E000100001, bcncommon.E000100001Msg
//					}
//
//					//time.Sleep(time.Second * 10) // klay mint 지연 시간 발생 : 민팅 오류 발생으로 추가함
//
//				} else {
//					return false, bcncommon.E000100001, bcncommon.E000100001Msg
//				}
//			}
//		}
//	}
//
//	return true, "", ""
//}

//rslt, errCd, errMsg = utility.AwsS3CopyFile("mafia-d-file", "CM00700001/C0001478121353590218/personalinfo.htm", "testmove/11111.html")
//rslt, errCd, errMsg = utility.AwsS3CopyDeleteFile("mafia-d-file", "https://mafia-d-file.s3.ap-northeast-2.amazonaws.com/CM00700001/C0001478121353590218/personalinfo.htm", "testmove/11111.html")
//utility.PrintLog(nil,  bcncommon.SystemLogDebug, "MafCrdMing-->CopyDeleteFile-->rslt", rslt)
//utility.PrintLog(nil,  bcncommon.SystemLogDebug, "MafCrdMing-->CopyDeleteFile-->errCd", errCd)
//utility.PrintLog(nil,  bcncommon.SystemLogDebug, "MafCrdMing-->CopyDeleteFile-->errMsg", errMsg)

// 이미지 업로드
//var (
//	tgtImgFldr string = "" // 이미지 업로드 대상 url
//)
//tgtImgFldr = app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile] + "/" + mafCrdMingReply.NftCrdNo
//utility.PrintLog(nil,  bcncommon.SystemLogDebug, "UninCrdMing-->tgtImgFldr", tgtImgFldr)
//// Copy an object to another name.
//
//// CopyObject is "Pull an object from the source bucket + path".
//// The semantics of CopySource varies depending on whether you're using Amazon S3 on Outposts,
//// or through access points.
//// See https://docs.aws.amazon.com/AmazonS3/latest/API/API_CopyObject.html#API_CopyObject_RequestSyntax
//fmt.Println("Copy an object from another bucket to our bucket.")
//_, err = client.CopyObject(context.TODO(), &s3.CopyObjectInput{
//Bucket:     aws.String(name),
//CopySource: aws.String(name + "/path/myfile.jpg"),
//Key:        aws.String("other/file.jpg"),
//})
//
//if err != nil {
//panic("Couldn't copy the object to a new key")
//}
