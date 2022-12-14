package bizmafiamngservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	bmlmafiamngnft "bcapi/com/bizmodels/mafiamng/mngnft"
	dbmlmafianft "bcapi/database/dbmodels/mafia/nft"
	"bcapi/lib/utility"
	"context"
	"database/sql"
	"encoding/json"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/gochain/web3"
	gim "github.com/ozankasikci/go-image-merge"
	"gorm.io/gorm"
	"image/png"
	"io/ioutil"
	"net/http"
	"os"
	"strconv"
)

func init() {
}

// UninCrdMing : 유니온 카드 민팅
// @Summary :
// @Description :
// @Param db *gorm.DB, pCartRegReq *bmlmafiamngcommon.ScrnBascInfoReq
// @Return bmlmafiamngcommon.ScrnBascInfoReply, bool, string, string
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
		utility.PrintLog(bcncommon.SystemLogError, "UninCrdMing-->uninCrdMingList", err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 민팅 현황 테이블 loop
	for rows.Next() {
		var uninCrdMingInfo dbmlmafianft.UninCrdMingInfo // 유니온카드민팅정보

		err := db.ScanRows(rows, &uninCrdMingInfo)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "UninCrdMing-->UninCrdMingInfo", err.Error())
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
				NftCrdImgUrl:    "TEST",
				CertKy:          uninCrdMingInfo.CertKyPfx + curSeqString,
				SaleNftCrdRegId: uninCrdMingInfo.SaleNftCrdRegId,
				AdmnNo:          pAdmnInfo.AdmnNo,
				UtltyCrdMontYn:  "N",
				BlkchnDvCd:      "BC00100001",
				SmctrtAddr:      "0xe2d2f3c52b4db32525739d74f45ff74d47b55cef", //개발계 : 0x6a5256e09263cbf735fd66d5afbc72ad32f5e925   운영계 : 0xe2d2f3c52b4db32525739d74f45ff74d47b55cef
			}

			utility.PrintLog(bcncommon.SystemLogDebug, "UninCrdMing-->mafCrdMing", mafCrdMing)

			//// 민팅 서비스 호출
			//var resultFlag bool = false
			//resultFlag = true
			resultFlag, errCd, errMsg, mafCrdMingReply := MafCrdMingReqJob(db, &mafCrdMing, pAdmnInfo, pClient)
			utility.PrintLog(bcncommon.SystemLogDebug, "UninCrdMing-->resultFlag", resultFlag)
			utility.PrintLog(bcncommon.SystemLogDebug, "UninCrdMing-->resultFlag", errCd)
			utility.PrintLog(bcncommon.SystemLogDebug, "UninCrdMing-->resultFlag", errMsg)
			utility.PrintLog(bcncommon.SystemLogDebug, "UninCrdMing-->mafCrdMingReply", mafCrdMingReply)

			// 민팅된 카드 조회
			err = db.Where("nft_crd_no = ?", mafCrdMingReply.NftCrdNo).First(&newNftCrd).Error
			if err != nil {
				return false, bcncommon.E000100001, bcncommon.E000100001Msg
			}

			// 민팅 성공하면 json 파일 생성하여 s3 이미지에 업로드
			if resultFlag {

				// 이미지 업로드
				fImage, err := os.Open(useConfig.LocalUploadFilePath + "/unioncardimage/" + curImgFileNm) // 업로드 이미지 생성
				imageS3Client := utility.AwsS3Client()
				imageUploader := manager.NewUploader(imageS3Client)

				uploadOutput, err := imageUploader.Upload(context.TODO(), &s3.PutObjectInput{
					Bucket: aws.String(useConfig.AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile]),
					Key:    aws.String("BC00100001/CM00700001" + "/" + newNftCrd.NftCrdNo + "/" + curImgFileNm),
					Body:   fImage,
				})
				if err != nil {
					return false, bcncommon.E000100001, bcncommon.E000100001Msg
				}

				curImgUrl = uploadOutput.Location

				utility.PrintLog(bcncommon.SystemLogDebug, "ApndFileReg->uploadOutput", uploadOutput)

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
				nft1155JsonFileUrl = useConfig.LocalUploadFilePath + "/unioncardjson/" + nft1155JsonFileNm

				err = ioutil.WriteFile(nft1155JsonFileUrl, metadataJson, 0644)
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
					Bucket: aws.String(useConfig.AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketNftUninCrdFile]),
					Key:    aws.String(nft1155JsonFileNm),
					Body:   jsonFile,
				})
				if err != nil {
					return false, bcncommon.E000100001, bcncommon.E000100001Msg
				}

				utility.PrintLog(bcncommon.SystemLogDebug, "ApndFileReg->uploadOutput", uploadOutput)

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

// MafCrdMing : 마피아 카드 민팅
// @Summary :
// @Description :
// @Param db *gorm.DB, pCartRegReq *bmlmafiamngcommon.ScrnBascInfoReq
// @Return bmlmafiamngcommon.ScrnBascInfoReply, bool, string, string
func MafCrdMing(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pClient web3.Client) (rslt bool, errCd string, errMsg string) {

	var (
		mafCrdMingList []dbmlmafianft.MafCrdMingInfo // 마피아카드민팅정보
	)

	//// Request 객체 생성
	//req, err := http.NewRequest("GET", "http://csharp.tips/feed/rss", nil)
	//if err != nil {
	//	panic(err)
	//}
	//
	////필요시 헤더 추가 가능
	//req.Header.Add("User-Agent", "Crawler")
	//
	//// Client객체에서 Request 실행
	//client := &http.Client{}
	//resp, err := client.Do(req)
	//if err != nil {
	//	panic(err)
	//} else {
	//	return
	//}
	//defer resp.Body.Close()

	// 민팅 현황 테이블 조회
	d := db.Select("maf_crd_ming_reg_id, nft_crd_dv_cd, nft_crd_grd_cd, nft_crd_aflt_cd, iss_qnt, iss_cplt_qnt, nft_nm, nft_destn, cert_ky_pfx, iss_no_pfx, img_file_pfx, sale_nft_crd_reg_id")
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
		utility.PrintLog(bcncommon.SystemLogError, "MafCrdMing-->MafCrdMingList", err.Error())
		return false, bcncommon.E000100001, bcncommon.E000100001Msg
	}

	// 민팅 현황 테이블 loop
	for rows.Next() {
		var mafCrdMingInfo dbmlmafianft.MafCrdMingInfo // 마피아카드민팅정보

		err := db.ScanRows(rows, &mafCrdMingInfo)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "MafCrdMing-->MafCrdMingInfo", err.Error())
			return false, bcncommon.E000100001, bcncommon.E000100001Msg
		}

		// 완료된 수량 이어서 민팅
		for i := mafCrdMingInfo.IssCpltQnt + 1; i <= mafCrdMingInfo.IssQnt; i++ {

			var mafCrdItemCmbn dbmlmafianft.MafCrdItemCmbn     // 마피아카드아이템조합 정보
			var mafCrdItemList []dbmlmafianft.MafCrdItem       // 마피아카드아이템 정보
			var mafCrdItemImgList []dbmlmafianft.MafCrdItemImg // 마피아카드아이템이미지 정보
			//var gridList []*gim.Grid                           // 랜덤 이미지 병합용 목록

			// 마피아 카드 아이템 조합 정보 랜덤 조회
			dmcic := db.Select("mcic.maf_crd_item_cmbn_reg_id,mcic.maf_crd_item_cmbn_nm, mcic.maf_crd_item_cmbn_st_cd, mcic.maf_crd_item_cmbn_cd")
			dmcic = dmcic.Table("cnft.maf_crd_item_cmbn mcic")
			dmcic = dmcic.Where("mcic.maf_crd_item_cmbn_reg_id in (select maf_crd_item_cmbn_reg_id from maf_crd_item_cmbn_apcl_crd mcicac where mcicac.nft_crd_dv_cd = ?)", mafCrdMingInfo.NftCrdDvCd)
			dmcic = dmcic.Order("RAND()").Limit(1).Take(&mafCrdItemCmbn)

			utility.PrintLog(bcncommon.SystemLogDebug, "MafCrdMing-->mafCrdItemCmbn", mafCrdItemCmbn)

			// 마피아카드아이템 목록 조회
			dmci := db.Select("maf_crd_item_cmbn_reg_id, seq, maf_crd_item_ctgr_cd")
			dmci = dmci.Table("maf_crd_item")
			dmci = dmci.Where("maf_crd_item_cmbn_reg_id = ?", mafCrdItemCmbn.MafCrdItemCmbnRegId)
			dmci = dmci.Order("seq").Scan(&mafCrdItemList)

			utility.PrintLog(bcncommon.SystemLogDebug, "MafCrdMing-->mafCrdItemList", mafCrdItemList)

			for _, val := range mafCrdItemList {

				var mafCrdItemImg dbmlmafianft.MafCrdItemImg // 마피아카드아이템이미지 정보

				// 마피아카드아이템이미지 랜덤 조회 : 마피아카드아이템 랜덤 목록에 추가
				dmci := db.Select("maf_crd_item_ctgr_cd, maf_crd_item_cd, item_seq, img_nm")
				dmci = dmci.Table("maf_crd_item_img")
				dmci = dmci.Where("maf_crd_item_ctgr_cd = ?", val.MafCrdItemCtgrCd)
				dmci = dmci.Order("RAND()").Limit(1).Take(&mafCrdItemImg)

				mafCrdItemImgList = append(mafCrdItemImgList, mafCrdItemImg)

				utility.PrintLog(bcncommon.SystemLogDebug, "MafCrdMing-->mafCrdItemImg", mafCrdItemImg)
			}

			utility.PrintLog(bcncommon.SystemLogDebug, "MafCrdMing-->mafCrdItemImgList", mafCrdItemImgList)

			//// 마피아카드아이템 랜덤 목록 이미지 병합 loop
			//var iCnt int = 0
			//for _, val := range mafCrdItemImgList {
			//	iCnt++
			//	if len(val.ImgNm) > 0 {
			//		//curFile := useConfig.LocalUploadFilePath + "/mafiacarditemimage/" + val.ImgNm
			//		curFile := useConfig.LocalUploadFilePath + "/mafiacarditemimage/" + strconv.Itoa(iCnt) + ".png"
			//
			//		// 랜덤 이미지 병합용 목록 생성
			//		// accepts *Grid instances, grid unit count x, grid unit count y
			//		// returns an *image.RGBA object
			//		grid := gim.Grid{
			//			ImageFilePath: curFile,
			//		}
			//
			//		gridList = append(gridList, &grid)
			//	}
			//}
			//
			//// 랜덤 이미지 병합 파일 생성
			//rgba, err := gim.New(gridList, 2, 1).Merge()
			//if err != nil {
			//	utility.PrintLog(bcncommon.SystemLogError, "MafCrdMing-->mafCrdItemImgList->gim", err.Error())
			//	return false, bcncommon.E000100001, bcncommon.E000100001Msg
			//}
			//
			//// save the output to jpg or png
			//file, err := os.Create("file/path.jpg|png")
			//
			//err = jpeg.Encode(file, rgba, &jpeg.Options{Quality: 100})
			//if err != nil {
			//	utility.PrintLog(bcncommon.SystemLogError, "MafCrdMing-->mafCrdItemImgList->gim->jpeg.Encode", err.Error())
			//	return false, bcncommon.E000100001, bcncommon.E000100001Msg
			//}
			//
			//err = png.Encode(file, rgba)
			//if err != nil {
			//	utility.PrintLog(bcncommon.SystemLogError, "MafCrdMing-->mafCrdItemImgList->gim->png.Encode", err.Error())
			//	return false, bcncommon.E000100001, bcncommon.E000100001Msg
			//}

			baseImage := []*gim.Grid{
				{
					ImageFilePath: useConfig.LocalUploadFilePath + "/mafiacarditemimage/3.png",
				},
			}

			mergeImages := []*gim.Grid{
				{
					ImageFilePath: useConfig.LocalUploadFilePath + "/mafiacarditemimage/1.png",
					OffsetX:       0,
					OffsetY:       0,
				},
				{
					ImageFilePath: useConfig.LocalUploadFilePath + "/mafiacarditemimage/2.png",
					OffsetX:       0,
					OffsetY:       0,
				},
				{
					ImageFilePath: useConfig.LocalUploadFilePath + "/mafiacarditemimage/7.png",
					OffsetX:       0,
					OffsetY:       0,
				},
				{
					ImageFilePath: useConfig.LocalUploadFilePath + "/mafiacarditemimage/11.png",
					OffsetX:       0,
					OffsetY:       0,
				},
			}

			baseImage[0].Grids = mergeImages

			rgba, err := gim.New(baseImage, 1, 1).Merge()
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "MafCrdMing-->mafCrdItemImgList->gim", err.Error())
				return false, bcncommon.E000100001, bcncommon.E000100001Msg
			}

			// save the output to jpg or png
			file, err := os.Create(useConfig.LocalUploadFilePath + "/mafiacarditemimage/test.png")

			err = png.Encode(file, rgba)
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "MafCrdMing-->mafCrdItemImgList->gim->png.Encode", err.Error())
				return false, bcncommon.E000100001, bcncommon.E000100001Msg
			}

			// 병합 이미지 Hash 생성

			// 기 등록 Hash 체크

			///////////////////////////////////////////  이미지 민팅 및 업로드 ///////////////////////////////////////////
			//var (
			//	curSeq    string              // 카드발행번호
			//	newNftCrd dbmlmafianft.NftCrd //NFT카드 정보 조회용
			//	curImgUrl string              // 카드 이미지 url
			//)
			//
			//curSeq = strconv.Itoa(i)                                          // 일련번호
			//curSeqString := utility.LeftPad2Len(curSeq, "0", 4)               // 일련번호 문자로 변환
			//curImgFileNm := mafCrdMingInfo.ImgFilePfx + curSeqString + ".png" // 이미지 파일명
			//
			//// NFT 민팅 요청 정보 생성
			//mafCrdMing := bmlmafiamngnft.MafCrdMing{
			//	NftCrdDvCd:      mafCrdMingInfo.NftCrdDvCd,
			//	NftCrdGrdCd:     mafCrdMingInfo.NftCrdGrdCd,
			//	NftCrdNm:        mafCrdMingInfo.NftNm,
			//	NftCrdDestn:     mafCrdMingInfo.NftDestn,
			//	NftCrdImgUrl:    "",
			//	CertKy:          mafCrdMingInfo.CertKyPfx + curSeqString,
			//	SaleNftCrdRegId: mafCrdMingInfo.SaleNftCrdRegId,
			//	AdmnNo:          pAdmnInfo.AdmnNo,
			//	UtltyCrdMontYn:  "N",
			//	BlkchnDvCd:      "BC00100001",
			//	SmctrtAddr:      "0xBd048158C1D7469F82F91253BD02A50CDcB7BD99", //개발계 : 0x6a5256e09263cbf735fd66d5afbc72ad32f5e925   운영계 : 0xBd048158C1D7469F82F91253BD02A50CDcB7BD99
			//}
			//
			//utility.PrintLog(bcncommon.SystemLogDebug, "MafCrdMing-->mafCrdMing", mafCrdMing)
			//
			////// 민팅 서비스 호출
			////var resultFlag bool = false
			////resultFlag = true
			//resultFlag, errCd, errMsg, mafCrdMingReply := MafCrdMingReqJob(db, &mafCrdMing, pAdmnInfo, pClient)
			//utility.PrintLog(bcncommon.SystemLogDebug, "MafCrdMing-->resultFlag", resultFlag)
			//utility.PrintLog(bcncommon.SystemLogDebug, "MafCrdMing-->resultFlag", errCd)
			//utility.PrintLog(bcncommon.SystemLogDebug, "MafCrdMing-->resultFlag", errMsg)
			//utility.PrintLog(bcncommon.SystemLogDebug, "MafCrdMing-->mafCrdMingReply", mafCrdMingReply)
			//
			//// 민팅된 카드 조회
			//err = db.Where("nft_crd_no = ?", mafCrdMingReply.NftCrdNo).First(&newNftCrd).Error
			//if err != nil {
			//	return false, bcncommon.E000100001, bcncommon.E000100001Msg
			//}
			//
			//// 민팅 성공하면 json 파일 생성하여 s3 이미지에 업로드
			//if resultFlag {
			//
			//} else {
			//	return false, bcncommon.E000100001, bcncommon.E000100001Msg
			//}

		}

	}

	// NFT meta data json 파일 생성

	// NFT meta data json 파일 업로드

	// 민팅 서비스 호출

	// 민팅 완료건수 업데이트

	return true, "", ""
}

//rslt, errCd, errMsg = utility.AwsS3CopyFile("mafia-d-file", "CM00700001/C0001478121353590218/personalinfo.htm", "testmove/11111.html")
//rslt, errCd, errMsg = utility.AwsS3CopyDeleteFile("mafia-d-file", "https://mafia-d-file.s3.ap-northeast-2.amazonaws.com/CM00700001/C0001478121353590218/personalinfo.htm", "testmove/11111.html")
//utility.PrintLog(bcncommon.SystemLogDebug, "MafCrdMing-->CopyDeleteFile-->rslt", rslt)
//utility.PrintLog(bcncommon.SystemLogDebug, "MafCrdMing-->CopyDeleteFile-->errCd", errCd)
//utility.PrintLog(bcncommon.SystemLogDebug, "MafCrdMing-->CopyDeleteFile-->errMsg", errMsg)

// 이미지 업로드
//var (
//	tgtImgFldr string = "" // 이미지 업로드 대상 url
//)
//tgtImgFldr = useConfig.AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile] + "/" + mafCrdMingReply.NftCrdNo
//utility.PrintLog(bcncommon.SystemLogDebug, "UninCrdMing-->tgtImgFldr", tgtImgFldr)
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
