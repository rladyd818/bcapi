package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	"bcapi/com/bizconst/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafiassc "bcapi/com/bizmodels/mafia/ssc"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	dbmlmafiassc "bcapi/database/dbmodels/mafia/ssc"
	"bcapi/lib/utility"
	"gorm.io/gorm"
	"path"
)

// SscrpPostApndFileDnld : "SSC-02-006	구독 게시글 첨부파일 다운로드"
// @Summary :
// @Description :
func SscrpPostApndFileDnld(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiassc.SscrpPostApndFileDnldReq) (bool, string, string, []byte) {

	var (
		myDbmlCart                 dbmlmafiacart.Cart
		myDbmlCartBrd              dbmlmafiacart.CartBrd
		myDbmlCartBrdAuthInfo      dbmlmafiacart.CartBrdAuthInfo
		myDbmlMmbNtryCartInfo      dbmlmafiacart.MmbNtryCartInfo
		myDbmlMmbNtryCartAdminInfo dbmlmafiacart.MmbNtryCartAdminInfo
		myDbmlCartMmbGrd           dbmlmafiacart.CartMmbGrd
		myDbmlSscrpPlan            dbmlmafiassc.SscrpPlan
		myDbmlMmbSscrpPlan         dbmlmafiassc.MmbSscrpPlan

		encNew *utility.ErrNCode
		err    error
	)

	// 회원여부 및 카르텔 가입여부를 확인하고 카르텔, 카르텔 가입정보, 카르텔 운영자정보, 권한 그룹을 조회한 후 구독 게시물 조회 권한을 확인
	getCartNBrdNEntryNonCheckAuth(db, pMmbInfo, encNew, pRequest.CartNo, pRequest.BrdNo,
		&myDbmlCart, &myDbmlMmbNtryCartInfo, &myDbmlCartBrd, &myDbmlMmbNtryCartAdminInfo, &myDbmlCartMmbGrd, &myDbmlCartBrdAuthInfo, &myDbmlSscrpPlan, &myDbmlMmbSscrpPlan)
	if encNew.ErrCode() != nil {
		return false, "", "", nil
	}

	//var s3PathSrc []string
	//s3PathSrc = append(s3PathSrc, pRequest.FileUpldCd)   // 파일업로드코드
	//s3PathSrc = append(s3PathSrc, pRequest.CartNo)       // 카르텔번호
	//s3PathSrc = append(s3PathSrc, pRequest.BltnNo)       // 게시번호
	//s3PathSrc = append(s3PathSrc, pRequest.ApndFileDvCd) // 첨부파일구분코드
	//s3PathSrc = append(s3PathSrc, pRequest.ImgResolCd)   // 이미지해상도코드
	//s3PathSrc = append(s3PathSrc, pRequest.ApndFileNm)   // 첨부파일명
	//s3ImgPath := strings.Join(s3PathSrc, "/")

	// s3ImgPath = "CM00700003/80174675597291550500/16308812906351488996/CA01000001/CM00300001/CM01200002/NzQ3MjI5XzY0ODAxM18zMTEzLnBuZw==.png"
	s3ImgPath := path.Join(pRequest.FileUpldCd, pRequest.CartNo, pRequest.BltnNo, pRequest.ApndFileDvCd, pRequest.ImgResolCd, pRequest.ApndFileNm)

	// TODO
	//  1. 임시 함수명으로 변경필요
	// 	2. 카르텔 검증관련 비즈니스로직 추가 필요
	byteImg, err := utility.ReadImageByteFromS3V2(useConfig.AwsBucketInfoBucketName[common.MafiaBucketSscrpFile], s3ImgPath)
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpPostApndFileDnld->ReadImageByteFromS3V2", err.Error())
	}

	return true, "", "", byteImg
}
