package bizmafiaservice

import (
	"bcapi/app"
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiamem "bcapi/com/bizconst/mafia/mem"
	bcnmafiamngcart "bcapi/com/bizconst/mafiamng/mngcart"
	bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafiassc "bcapi/com/bizmodels/mafia/ssc"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	dbmlmafiamem "bcapi/database/dbmodels/mafia/mem"
	dbmlmafiassc "bcapi/database/dbmodels/mafia/ssc"
	"bcapi/lib/awssdk"
	"bcapi/lib/utility"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/disintegration/imaging"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"image"
	"io"
	"net/http"
	"net/url"
	"path"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"time"
)

/*
구독게시물의 첨부파일 동영상 등록 프로세스
구독 게시물 생성(게시물 등록, 파일번호 생성, 람다로부터 생성된 첨부파일주소를 프론트에 반환) -> 프론트에서 첨부파일 영상 업로드 -> 람다에서 작업아이디 및 변환완료 또는 에러 등의 이벤트로 게시물의 상태 변경
게시물이 정상 게시중일 때 사용자에게 노출됨

람다로부터 생성된 첨부파일주소 : signed url
프론트에서 업로드하는 버킷 : 비공개
미디어컨버터가 컨버팅한 파일이 저장되는 버킷 : 비공개
*/

func init() {
}

type ImgResolution struct {
	Width  int
	Height int
}

var (
	// MapResolWidthNHeight 해상도별 픽셀
	MapResolWidthNHeight = map[bcnmafiacart.ImgResol]ImgResolution{
		bcnmafiacart.ImgResolSize1:    {Width: 0, Height: 0},
		bcnmafiacart.ImgResolSize60:   {Width: 60, Height: 60},
		bcnmafiacart.ImgResolSize100:  {Width: 100, Height: 100},
		bcnmafiacart.ImgResolSize335:  {Width: 335, Height: 200},
		bcnmafiacart.ImgResolSize375:  {Width: 375, Height: 250},
		bcnmafiacart.ImgResolSize600:  {Width: 600, Height: 400},
		bcnmafiacart.ImgResolSize1920: {Width: 1920, Height: 300},
	}

	// PostFileImgResolCds 게시물 첨부파일 이미지의 생성해야할 이미지 목록 - 해상도가 동일할 수 있으므로 중복을 피하기 위해 map 으로 구성함. 값은 슬라이스 여부
	PostFileImgResolCds = map[bcnmafiacart.ImgResol]string{
		// 모바일 웹, 앱 (함께 사용됨)
		bcnmafiacart.ImgResol(ImgSizeMapV120[bcnmafiamem.CntnDvWeb][bcnmafiacart.PathtailSubscrppostreg][bcnmafiacart.ImgTypeApndAtPostListFile]):       bcnmafiacart.FlagY,
		bcnmafiacart.ImgResol(ImgSizeMapV120[bcnmafiamem.CntnDvWeb][bcnmafiacart.PathtailSubscrppostreg][bcnmafiacart.ImgTypeApndAtPostDetailFile]):     bcnmafiacart.FlagY,
		bcnmafiacart.ImgResol(ImgSizeMapV120[bcnmafiamem.CntnDvWeb][bcnmafiacart.PathtailSubscrppostreg][bcnmafiacart.ImgTypeApndAtPostEditThumnbFile]): bcnmafiacart.FlagN,
		// 웹
		bcnmafiacart.ImgResol(ImgSizeMapV120[bcnmafiamem.CntnDvApp][bcnmafiacart.PathtailSubscrppostreg][bcnmafiacart.ImgTypeApndAtPostListFile]):       bcnmafiacart.FlagY,
		bcnmafiacart.ImgResol(ImgSizeMapV120[bcnmafiamem.CntnDvApp][bcnmafiacart.PathtailSubscrppostreg][bcnmafiacart.ImgTypeApndAtPostDetailFile]):     bcnmafiacart.FlagY,
		bcnmafiacart.ImgResol(ImgSizeMapV120[bcnmafiamem.CntnDvApp][bcnmafiacart.PathtailSubscrppostreg][bcnmafiacart.ImgTypeApndAtPostEditThumnbFile]): bcnmafiacart.FlagN,
	}
)

// IsValidYNWithEmpty 문자열이 boolean 포맷(Y, N, "") 인지 검사
func IsValidYNWithEmpty(a string) bool {
	return strings.Compare(a, bcnmafiacart.FlagY) == 0 || strings.Compare(a, bcnmafiacart.FlagN) == 0 || strings.Compare(a, bcnmafiamem.Nothing) == 0
}

func IsExists(a string) bool {
	return len(a) > 0
}

func IsTrueString(a string) bool {
	return strings.Compare(a, bcnmafiacart.FlagY) == 0
}

func IsFalseString(a string) bool {
	return strings.Compare(a, bcnmafiacart.FlagN) == 0
}

func IsSame(a, b interface{}) bool {
	return reflect.DeepEqual(a, b)
}

func IsSameString(a, b string) bool {
	return strings.Compare(a, b) == 0
}

func IsEmptyString(a string) bool {
	return len(a) < 1
}

// getImgPath4Post 게시물 첨부파일 이미지가 저장될 경로 가져오기
func getImgPath4Post(dir string, pImgResolCd bcnmafiacart.ImgResol, pImgDv bcnmafiacart.ImgDv) (outputPath string) {
	if IsSameString(string(pImgDv), string(bcnmafiacart.ImgCommon)) {
		outputPath = path.Join(dir, string(pImgResolCd))
	} else {
		outputPath = path.Join(dir, string(pImgResolCd), string(pImgDv))
	}
	return
}

func getFullUrl(uri string, dir string, pImgResolCd bcnmafiacart.ImgResol, pImgDv bcnmafiacart.ImgDv, filename, ext string) (fullUrl string) {
	return uri + path.Join(getImgPath4Post(dir, pImgResolCd, pImgDv), filename+ext)
}

func concatTwoSlice[T any](first []T, second []T) []T {
	n := len(first)
	return append(first[:n:n], second...)
}

type PostImageInfoSet struct {
	BrdTypes         bcnmafiacart.BrdTypes            // 게시판 타입. 이로 인해 구독 게시물인지를 확인
	FileSeq          int64                            // 파일 순번
	FileDvCd         string                           // 파일 구분 코드
	TargetBucketName string                           // 요청의 파일 bucket
	TargetFullUrl    string                           // 요청의 파일 url
	DestFullUrl      string                           // 파일을 저장할 목적지 url
	DestUri          string                           // 파일을 저장할 목적지 domain uri
	DestBaseDir      string                           // 파일을 저장할 목적지 기본 directory path - 파일업로드코드	카르텔번호	게시번호	첨부파일구분코드
	DestDir          string                           // 파일을 저장할 목적지 원본 directory path - 파일업로드코드	카르텔번호	게시번호	첨부파일구분코드	이미지해상도코드	유료구분코드
	DestBucketName   string                           // 파일을 저장할 목적지 bucket
	ResolCds         map[bcnmafiacart.ImgResol]string // key: 이미지 해상도코드, value: 빈 스트링. 이 코드값이 키가 되어 데이터베이스에 저장됨. 파일이 분할되거나 블러처리될 경우 동일 해상도코드로 저장되기 때문에 중복을 피하기 위해 map을 사용함.
}

func (p *PostImageInfoSet) InitPostImageInfoSet() {
	p.BrdTypes = ""
	p.FileSeq = int64(0)
	p.FileDvCd = ""
	p.TargetFullUrl = ""
	p.DestFullUrl = ""
	p.DestUri = ""
	p.DestDir = ""
	p.ResolCds = map[bcnmafiacart.ImgResol]string{}
}

type DividedFile struct {
	PieceFileUri  string
	PieceFilePath string // 경로만 저장됨. 조회시에는 파일명과 조합하여 조회됨.
	Seq           int64
	FileName      string
	FileSize      int64
}

func (d *DividedFile) InitDividedFile() {
	d.PieceFileUri = ""
	d.PieceFilePath = ""
	d.Seq = int64(0)
	d.FileName = ""
	d.FileSize = int64(0)
}

// ImageURLInfo 입력 이미지 파일의 URL과 분할된 이미지 파일들의 URL을 저장하는 구조체입니다.
type ImageURLInfo struct {
	InputURL     string // 입력 이미지 파일의 URL
	FileSeq      int64
	FileName     string
	FileSize     int64
	ImgResolCd   bcnmafiacart.ImgResol // 이미지해상도코드
	DividedFiles []DividedFile         // 분할된 이미지 파일들의 URL 목록. 분할되지 않은 경우 슬라이스의 길이는 1
}

func SliceImage(i, baseResolHeight, width, height int, resizedImg *image.NRGBA) *image.NRGBA {
	// 세로 범위 계산
	startY := i * baseResolHeight
	endY := startY + baseResolHeight
	if endY > height {
		endY = height
	}

	// 이미지 잘라내기
	return imaging.Crop(resizedImg, image.Rect(0, startY, width, endY))
}

type UrlElement struct {
	FullUrl       string
	BucketName    string   // 버킷명
	Region        string   // 리전
	DomainUri     string   // https://버킷+리전+domain
	DomainUriNDir string   // https://버킷+리전+domain/path
	Dir           string   // = fullurl - uri - filenameext
	PathNFile     string   // = fullurl - uri
	Paths         []string // split path "/"
	FileName      string   // 파일명
	Ext           string   // 확장자
	FilenameExt   string   // 파일명 + 확장자
}

// GetSplitFileUrl url 을 분해
// 파일 url 형식에 맞지 않으면 잘못된 데이터를 반환할 수 있음에 유의. 예를 들어 마지막 파일명이 없다거나, 확장자가 없는 경우 등
// 예시)
// Full URL: https://mafia-d-file.s3.ap-northeast-2.amazonaws.com/CM00700015/CA01000001/M2624894316526298664/LnfgDsc2WD/RUZITmNKUVVjQUlfYWNYLmpwZw==.jpg
// Bucket Name: mafia-d-file
// Region: ap-northeast-2
// Domain URI: https://mafia-d-file.s3.ap-northeast-2.amazonaws.com
// Domain URI with Path: https://mafia-d-file.s3.ap-northeast-2.amazonaws.com/CM00700015/CA01000001/M2624894316526298664/LnfgDsc2WD
// Directory: /CM00700015/CA01000001/M2624894316526298664/LnfgDsc2WD
// Path without File: /CM00700015/CA01000001/M2624894316526298664/LnfgDsc2WD/RUZITmNKUVVjQUlfYWNYLmpwZw==.jpg
// Paths: [CM00700015 CA01000001 M2624894316526298664 LnfgDsc2WD]
// File Name: RUZITmNKUVVjQUlfYWNYLmpwZw==
// Extension: .jpg
// File Name with Extension: RUZITmNKUVVjQUlfYWNYLmpwZw==.jpg
func GetSplitFileUrl(fullUrl string) (re UrlElement) {

	re.FullUrl = fullUrl

	// 주어진 URL을 파싱합니다.
	u, err := url.Parse(fullUrl)
	if err != nil {
		return
	}

	// DomainUri 생성
	re.DomainUri = u.Scheme + "://" + u.Host
	// Path 생성
	re.PathNFile = u.Path

	// URL 경로를 "/"로 분할하여 Paths에 저장합니다.
	pathParts := strings.Split(u.Path, "/")
	re.Paths = pathParts[1:]

	// 파일명과 확장자 추출
	fileName := path.Base(re.PathNFile)
	re.FilenameExt = fileName

	// Dir 생성 (fullurl - uri - filenameext)
	dir := strings.TrimSuffix(re.PathNFile, fileName)
	re.Dir = strings.TrimSuffix(dir, "/")

	re.DomainUriNDir = re.DomainUri + re.Dir

	fileNameParts := strings.Split(fileName, bcnmafiacart.DotSeparator)
	if len(fileNameParts) > 1 {
		fileNameParts = fileNameParts[:len(fileNameParts)-1]
	}
	re.FileName = strings.Join(fileNameParts, bcnmafiacart.DotSeparator)
	re.Ext = filepath.Ext(fullUrl)

	// 호스트에서 버킷명과 리전 추출
	hostParts := strings.Split(u.Host, bcnmafiacart.DotSeparator)
	if len(hostParts) > 3 {
		re.BucketName = hostParts[0]
		re.Region = hostParts[2]
	}

	return re
}

// URL에서 파일명을 추출하는 함수
func ExtractFilenameFromURL(urlString string) (string, error) {
	// 주어진 URL을 파싱하여 URL 구조체 생성
	parsedURL, err := url.Parse(urlString)
	if err != nil {
		return "", err
	}

	// URL 경로에서 파일명 추출
	filename := filepath.Base(parsedURL.Path)
	return filename, nil
}

// GetFileNameNExtFromUrl URL 의 파일명 가져오기
func GetFileNameNExtFromUrl(fullUrl string) (filename, ext, filenameNExt string, err error) {
	var u *url.URL
	u, err = url.Parse(fullUrl)
	if err != nil {
		return
	}

	// 파일명 추출
	filename = filepath.Base(u.Path)
	ext = filepath.Ext(filename)
	filename = filename[:strings.LastIndex(filename, ext)]
	// filename = strings.TrimSuffix(filename, ext)
	filenameNExt = filepath.Join(filename, ext)

	return
}

// GetLimitFileNameNExtFromUrl URL 의 파일명을 제한된 크기에 맞춰 가져오기
// 확장자를 제외한 파일명만 filenameLimit의 크기로 말줄임.
// 예를 들어 50자의 파일명을 얻고자 할 때 확장자가 html 이라면 파일명은 46이어야 함.
func GetLimitFileNameNExtFromUrl(fullUrl string, filenameLimit int, seperator string) (filename string, err error) {
	var u *url.URL
	u, err = url.Parse(fullUrl)
	if err != nil {
		return
	}

	// 파일명 추출
	filename = filepath.Base(u.Path)
	// 파일명 길이 조정
	filename = filename[:strings.LastIndex(filename, filepath.Ext(filename))]
	// 파일명 길이 제한
	filename = utility.InsertCharAfterMax(filename, filenameLimit, seperator)
	// filename = strings.TrimSuffix(filename, ext)

	return
}

// CalculateImageByteSize 이미지 바이트 크기 계산 함수
func CalculateImageByteSize(img image.Image) int64 {
	bounds := img.Bounds()
	width := bounds.Max.X
	height := bounds.Max.Y
	bpp := 4 // RGBA 이미지의 경우 바이트 당 4바이트 사용

	return int64(width * height * bpp)
}

// IsImageURL 주어진 URL이 이미지 파일인지 확인합니다.
//
// Parameters:
//   - url: 확인할 URL
//
// Returns:
//   - bool: 주어진 URL이 이미지 파일인 경우 true, 그렇지 않은 경우 false
//   - error: 에러 발생 시에는 해당 에러를 반환
func IsImageURL(url string) (bool, error) {
	resp, err := http.Head(url)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return false, nil
	}

	contentType := resp.Header.Get("Content-Type")
	if strings.HasPrefix(contentType, "image/") {
		return true, nil
	}

	return false, nil
}

// IsThisBoard 올바른 게시판 기능 API 사용인지 확인. pBrdTypCd == pMyBrdType 인지 확인하고 오류 메시지 반환
func IsThisBoard(pBrdTypCd bcnmafiacart.BrdTypes, pMyBrdTypeCd string, encNew *utility.ErrNCode) {
	var (
		reqBrdTypCd  = pBrdTypCd    // 요청의 게시판 종류
		inqBrdTypeCd = pMyBrdTypeCd // 조회한 게시판 종류
	)
	// 일반, 스토리, 마피아TV는 같은 것으로 간주
	if IsSameString(string(pMyBrdTypeCd), string(bcnmafiacart.CartBrdTypesStory)) ||
		IsSameString(string(pMyBrdTypeCd), string(bcnmafiacart.CartBrdTypesVideo)) {
		// 공통모듈로 호출하기 때문에 일반으로 요청하게 될텐데 일반이 맞다면 조회한 게시판의 종류와 동일하게 맞춰줌
		if IsSameString(string(pBrdTypCd), string(bcnmafiacart.CartBrdTypesNormal)) {
			reqBrdTypCd = bcnmafiacart.BrdTypes(inqBrdTypeCd)
		}
	}
	// 호출된 API의 게시판 종류(pBrdTypCd)가 요청의 게시물이 속한 게시판 종류와 다를 때 오류 처리
	if !IsSameString(string(reqBrdTypCd), inqBrdTypeCd) {
		encNew.SetTag("SscrpPostMvg --> Compare(string(pBrdTypCd), pMyBrdType)")
		switch bcnmafiacart.BrdTypes(pMyBrdTypeCd) {
		case bcnmafiacart.CartBrdTypesNoticemttrs:
			// 게시판 종류 확인
			encNew.SetErrCode(bcnmafiacommon.E001201163, bcnmafiacommon.E001201163Caus, bcnmafiacommon.E001201163Msg).
				Logs(reqBrdTypCd, inqBrdTypeCd)
		case bcnmafiacart.CartBrdTypesNormal,
			// 일반, 스토리, 마피아TV는 같은 것으로 간주
			bcnmafiacart.CartBrdTypesStory, bcnmafiacart.CartBrdTypesVideo:
			// 게시판 종류 확인
			encNew.SetErrCode(bcnmafiacommon.E001201162, bcnmafiacommon.E001201162Caus, bcnmafiacommon.E001201162Msg).
				Logs(reqBrdTypCd, inqBrdTypeCd)
		case bcnmafiacart.CartBrdTypesSscrp:
			// 구독 게시판 확인
			encNew.SetErrCode(bcnmafiacommon.E001701107, bcnmafiacommon.E001701107Caus, bcnmafiacommon.E001701107Msg).
				Logs(reqBrdTypCd, inqBrdTypeCd)
		case bcnmafiacart.CartBrdTypesShortPle:
			// 구독 게시판 확인
			encNew.SetErrCode(bcnmafiacommon.E001701121, bcnmafiacommon.E001701121Caus, bcnmafiacommon.E001701121Msg).
				Logs(reqBrdTypCd, inqBrdTypeCd)
		default:
			// 기타 한줄응원은 올바르지 않은 요청임.
			encNew.SetErrCode(bcnmafiacommon.E001201998, bcnmafiacommon.E001201998Caus, bcnmafiacommon.E001201998Msg).
				Logs(reqBrdTypCd, inqBrdTypeCd)
		}
	}
	return
}

// getPostNPlans 게시물을 조회 후 게시물의 구독플랜 목록 가져오기
func getPostNPlans(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, encNew *utility.ErrNCode, pCartRegId, pBltnNo string,
	cartPost *dbmlmafiacart.CartPost, postSscrpPlans *[]dbmlmafiassc.PostSscrpPlan, sscrpPlanInfos *[]dbmlmafiassc.SscrpPlan) {
	var (
		postSscrpPlan dbmlmafiassc.PostSscrpPlan
		postPlans     []dbmlmafiassc.PostSscrpPlan
		sscrpPlan     dbmlmafiassc.SscrpPlan
		sscrpPlans    []dbmlmafiassc.SscrpPlan

		postSscrpPlanInfos []bmlmafiassc.PostSscrpPlans

		err     error
		crdVaid *gorm.DB
		enc     *utility.ErrNCode
	)

	crdVaid = db.Select(`*
							 , cp.cart_post_reg_id   CartPostRegId
							 , psp.sscrp_plan_reg_id SscrpPlanRegId
							 , psp.regdt             PostPlanRegdt
							 , psp.regr              PostPlanRegr
							 , sp.regdt              PlanRegdt
							 , sp.regr               PlanRegr
							 , sp.moddt              PlanModdt
							 , sp.modifr             PlanModifr`).
		Table(`(select * from cart_post where bltn_no = ?) cp`, pBltnNo).
		Joins(`left join post_sscrp_plan psp
							on psp.cart_post_reg_id = cp.cart_post_reg_id`).
		Joins(`left join (select * from sscrp_plan where cart_reg_id = ?) sp
							on psp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id`, pCartRegId)
	crdVaid = crdVaid.Find(&postSscrpPlanInfos)
	err = crdVaid.Error
	if err != nil {
		encNew.SetTag("getPostNPlans --> Find(&postSscrpPlanInfos)").
			SetErrCode(bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg).
			SetErr(err)
		return
	}

	// 조회 결과 없음
	if len(postSscrpPlanInfos) < 1 {
		encNew.SetTag("getPostNPlans --> Find(&postSscrpPlanInfos)").
			SetErrCode(bcnmafiacommon.E001201016, bcnmafiacommon.E001201016Caus, bcnmafiacommon.E001201016Msg).Log()
		return
	}

	for i, v := range postSscrpPlanInfos {
		if i == 0 {
			_ = utility.RecastStruct(v, &cartPost)

			// 게시물 상태에 따른 오류 처리
			enc = getErrorMsgForCartPostStV110(pMmbInfo, cartPost.CartPostRegId, cartPost.PostStCd)
			utility.EncConverter(enc, encNew)
			if encNew.ErrCode() != nil {
				return
			}
		}

		// 게시물구독플랜
		postSscrpPlan.SscrpPlanRegId = v.SscrpPlanRegId
		postSscrpPlan.CartPostRegId = v.CartPostRegId
		postSscrpPlan.Regdt = v.PostPlanRegdt
		postSscrpPlan.Regr = v.PostPlanRegr
		postPlans = append(postPlans, postSscrpPlan)

		// 구독플랜상세
		sscrpPlan.SscrpPlanRegId = v.SscrpPlanRegId
		sscrpPlan.SscrpPlanNo = v.SscrpPlanNo
		sscrpPlan.SscrpPlanNm = v.SscrpPlanNm
		sscrpPlan.SscrpPlanDestn = v.SscrpPlanDestn
		sscrpPlan.SscrpPlanLvl = v.SscrpPlanLvl
		sscrpPlan.SscrpPlanStCd = v.SscrpPlanStCd
		sscrpPlan.SscrpMmsCnt = v.SscrpMmsCnt
		sscrpPlan.SscrpAmt = v.SscrpAmt
		sscrpPlan.Regdt = v.PlanRegdt
		sscrpPlan.Regr = v.PlanRegr
		sscrpPlan.Moddt = v.PlanModdt
		sscrpPlan.Modifr = v.PlanModifr
		sscrpPlans = append(sscrpPlans, sscrpPlan)
	}
	// 게시물구독플랜 목록
	if postSscrpPlans == nil {
		postSscrpPlans = new([]dbmlmafiassc.PostSscrpPlan)
	}
	*postSscrpPlans = postPlans
	// 구독플랜상세 목록
	if sscrpPlanInfos == nil {
		sscrpPlanInfos = new([]dbmlmafiassc.SscrpPlan)
	}
	*sscrpPlanInfos = sscrpPlans
}

// checkPostPlanJoinedWithMySscrpPlan
// @Summary 나의 플랜으로 게시글의 구독 여부 확인 - 볼수 없는 경우도 함께 반환. 구독 플랜이 없는 것도 고려함
// @Description 게시물, 댓글, 이미지의 잠김여부는 각 서비스에서 처리
func checkPostPlanJoinedWithMySscrpPlan(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, encNew *utility.ErrNCode, cartPost *dbmlmafiacart.CartPost,
	postSscrpPlans *[]dbmlmafiassc.PostSscrpPlan, postSscrpPlanInfos *[]dbmlmafiassc.SscrpPlan,
	pCartRegId, pBltnNo, pMyPlanRegId string, pBrdRlseYn, pNtryCartYn bool) (joined bool) {

	// 비공개게시판
	if !pBrdRlseYn {
		// 카르텔 미가입자
		if !pNtryCartYn {
			// 조회불가
			encNew = encNew.SetTag("checkPostPlanJoinedWithMySscrpPlan --> !pBrdRlseYn !pNtryCartYn").
				SetErrCode(bcnmafiacommon.E001201119, bcnmafiacommon.E001201119Caus, bcnmafiacommon.E001201119Msg).
				Logs("pBrdRlseYn", pBrdRlseYn, "pNtryCartYn", pNtryCartYn)
			return
		}
	}

	// 게시물구독플랜 조회
	getPostNPlans(db, pMmbInfo, encNew, pCartRegId, pBltnNo, cartPost, postSscrpPlans, postSscrpPlanInfos)
	if encNew.ErrCode() != nil {
		return
	}

	// 내 플랜이 게시물의 구독플랜과 일치하는지 확인
	if len(pMyPlanRegId) > 0 && len(*postSscrpPlans) > 0 {
		for _, v := range *postSscrpPlans {
			if strings.Compare(pMyPlanRegId, v.SscrpPlanRegId) == 0 {
				joined = true
				continue
			}
		}
	}

	// 게시물, 댓글, 이미지의 잠김여부는 각 서비스에서 처리

	return
}

// getCartNEntryNonAuthCheck
// @Summary 카르텔 상태만을 제외한 아무런 체크 없이 각종 정보들을 조회
// @Description
func getCartNEntryNonAuthCheck(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, encNew *utility.ErrNCode, pCartNo string,
	pCart *dbmlmafiacart.Cart, pMmbNtryCartInfo *dbmlmafiacart.MmbNtryCartInfo,
	pMmbNtryCartAdminInfo *dbmlmafiacart.MmbNtryCartAdminInfo, pCartMmbGrd *dbmlmafiacart.CartMmbGrd,
	pSscrpPlan *dbmlmafiassc.SscrpPlan, pMmbSscrpPlan *dbmlmafiassc.MmbSscrpPlan) {

	var (
		enc            *utility.ErrNCode
		cartNEntryV110 bmlmafiacart.CartNEntyV110
	)

	cartNEntryV110, enc = getCartNEntryV110(db, pMmbInfo, pCartNo)
	utility.EncConverter(enc, encNew)
	if encNew.ErrCode() != nil {
		return
	}

	_ = utility.RecastStruct(cartNEntryV110, &pCart)
	_ = utility.RecastStruct(cartNEntryV110, &pMmbNtryCartInfo)
	_ = utility.RecastStruct(cartNEntryV110, &pMmbNtryCartAdminInfo)
	_ = utility.RecastStruct(cartNEntryV110, &pCartMmbGrd)
	_ = utility.RecastStruct(cartNEntryV110, &pSscrpPlan)
	_ = utility.RecastStruct(cartNEntryV110, &pMmbSscrpPlan)

}

// getCartNEntryNAdmnInfoNGrd4Admin
// @Summary : 카르텔 및 카르텔 가입정보를 조회하고, 카르텔 운영자의 pCartMngAuthTy 권한을 확인하고 그에 따른 오류를 반환
// @Description : 구독 게시판 생성, 수정, 삭제 등 게시판의 관리 권한을 확인하는 절차에 사용. 각 테이블들의 생성자/생성일 및 수정자/수정일 정보는 조회하지 않았음에 유의
func getCartNEntryNAdmnInfoNGrd4Admin(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, encNew *utility.ErrNCode, pCartNo string, pCartMngAuthTy string,
	pCart *dbmlmafiacart.Cart, pMmbNtryCartInfo *dbmlmafiacart.MmbNtryCartInfo,
	pMmbNtryCartAdminInfo *dbmlmafiacart.MmbNtryCartAdminInfo, pCartMmbGrd *dbmlmafiacart.CartMmbGrd,
	pSscrpPlan *dbmlmafiassc.SscrpPlan, pMmbSscrpPlan *dbmlmafiassc.MmbSscrpPlan) {

	var (
		enc            *utility.ErrNCode
		cartNEntryV110 bmlmafiacart.CartNEntyV110
	)

	cartNEntryV110, enc = getCartNEntryNAdmnInfo(db, pMmbInfo, pCartNo, pCartMngAuthTy)
	utility.EncConverter(enc, encNew)
	if encNew.ErrCode() != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNEntryNAdmnInfoNGrd4Admin --> getCartNEntryNAdmnInfo()", enc.Error())
		enc.SetStack("getCartNEntryNAdmnInfoNGrd4Admin --> getCartNEntryNAdmnInfo()")
		return
	}

	_ = utility.RecastStruct(cartNEntryV110, &pCart)
	_ = utility.RecastStruct(cartNEntryV110, &pMmbNtryCartInfo)
	_ = utility.RecastStruct(cartNEntryV110, &pMmbNtryCartAdminInfo)
	_ = utility.RecastStruct(cartNEntryV110, &pCartMmbGrd)
	_ = utility.RecastStruct(cartNEntryV110, &pSscrpPlan)
	_ = utility.RecastStruct(cartNEntryV110, &pMmbSscrpPlan)

	return
}

// getCartNBrdNEntryNAdmnInfoNGrd4Admin
// @Summary : 카르텔 및 카르텔 가입정보와 게시판을 조회하고, 카르텔 운영자의 pCartMngAuthTy 권한을 확인하고 그에 따른 오류를 반환
// @Description : getCartNEntryNAdmnInfoNGrd4Admin() 에서 게시판 조회가 추가된 것과 같음. 각 테이블들의 생성자/생성일 및 수정자/수정일 정보는 조회하지 않았음에 유의
func getCartNBrdNEntryNAdmnInfoNGrd4Admin(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, encNew *utility.ErrNCode, pCartNo string, pCartBrdNo string, pCartMngAuthTy string,
	pCart *dbmlmafiacart.Cart, pMmbNtryCartInfo *dbmlmafiacart.MmbNtryCartInfo, pCartBrd *dbmlmafiacart.CartBrd,
	pMmbNtryCartAdminInfo *dbmlmafiacart.MmbNtryCartAdminInfo, pCartMmbGrd *dbmlmafiacart.CartMmbGrd, pCartBrdAuthInfo *dbmlmafiacart.CartBrdAuthInfo,
	pSscrpPlan *dbmlmafiassc.SscrpPlan, pMmbSscrpPlan *dbmlmafiassc.MmbSscrpPlan) {

	var (
		enc               *utility.ErrNCode
		cartNBrdNEntyV110 bmlmafiacart.CartNBrdNEntyV110
	)

	cartNBrdNEntyV110, enc = getCartNBrdNEntryNAdmnInfo(db, pMmbInfo, pCartNo, pCartBrdNo, pCartMngAuthTy)
	utility.EncConverter(enc, encNew)
	if encNew.ErrCode() != nil {
		enc.SetStack("getCartNBrdNEntryNAdmnInfoNGrd4Admin --> getCartNBrdNEntryNAdmnInfo()")
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrdNEntryNAdmnInfoNGrd4Admin --> getCartNBrdNEntryNAdmnInfo()", encNew.ErrCode().Error())
		return
	}

	// 구독게시판 여부 확인
	if strings.Compare(cartNBrdNEntyV110.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp) != 0 {
		encNew = encNew.SetTag("SscrpBrdChg --> Compare(cartNBrdNEntyV110.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp)").
			SetErrCode(bcnmafiacommon.E001701013, bcnmafiacommon.E001701013Caus, bcnmafiacommon.E001701013Msg).
			Logs("myDbmlCartBrd.BrdTypCd : " + cartNBrdNEntyV110.BrdTypCd)
		return
	}

	_ = utility.RecastStruct(cartNBrdNEntyV110, &pCart)
	_ = utility.RecastStruct(cartNBrdNEntyV110, &pMmbNtryCartInfo)
	_ = utility.RecastStruct(cartNBrdNEntyV110, &pCartBrd)
	_ = utility.RecastStruct(cartNBrdNEntyV110, &pMmbNtryCartAdminInfo)
	_ = utility.RecastStruct(cartNBrdNEntyV110, &pCartMmbGrd)
	_ = utility.RecastStruct(cartNBrdNEntyV110, &pCartBrdAuthInfo)
	_ = utility.RecastStruct(cartNBrdNEntyV110, &pSscrpPlan)
	_ = utility.RecastStruct(cartNBrdNEntyV110, &pMmbSscrpPlan)

	return
}

// getCartNBrdNEntryNonCheckAuth
// @Summary : 카르텔 및 카르텔 가입정보와 게시판을 조회
// @Description :
func getCartNBrdNEntryNonCheckAuth(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, encNew *utility.ErrNCode, pCartNo string, pCartBrdNo string,
	pCart *dbmlmafiacart.Cart, pMmbNtryCartInfo *dbmlmafiacart.MmbNtryCartInfo, pCartBrd *dbmlmafiacart.CartBrd,
	pMmbNtryCartAdminInfo *dbmlmafiacart.MmbNtryCartAdminInfo, pCartMmbGrd *dbmlmafiacart.CartMmbGrd, pCartBrdAuthInfo *dbmlmafiacart.CartBrdAuthInfo,
	pSscrpPlan *dbmlmafiassc.SscrpPlan, pMmbSscrpPlan *dbmlmafiassc.MmbSscrpPlan) {

	var (
		enc               *utility.ErrNCode
		cartNBrdNEntyV110 bmlmafiacart.CartNBrdNEntyV110
	)

	// -- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEntyV110, enc = getCartNBrdNEntryV110(db, pMmbInfo, pCartNo, pCartBrdNo)
	utility.EncConverter(enc, encNew)
	if encNew.ErrCode() != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrdNEntryNonCheckAuth --> getCartNBrdNEntryV110()", enc.Error())
		enc.SetStack("getCartNBrdNEntryNonCheckAuth --> getCartNBrdNEntryV110()")
		return
	}
	// utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrdNEntryNonCheckAuth --> cartNBrdNEntyV110", cartNBrdNEntyV110)

	_ = utility.RecastStruct(cartNBrdNEntyV110, &pCart)
	_ = utility.RecastStruct(cartNBrdNEntyV110, &pMmbNtryCartInfo)
	_ = utility.RecastStruct(cartNBrdNEntyV110, &pCartBrd)
	_ = utility.RecastStruct(cartNBrdNEntyV110, &pMmbNtryCartAdminInfo)
	_ = utility.RecastStruct(cartNBrdNEntyV110, &pCartMmbGrd)
	_ = utility.RecastStruct(cartNBrdNEntyV110, &pCartBrdAuthInfo)
	_ = utility.RecastStruct(cartNBrdNEntyV110, &pSscrpPlan)
	_ = utility.RecastStruct(cartNBrdNEntyV110, &pMmbSscrpPlan)

	return
}

// getCartNBrdNEntryCheckPostAuth
// @Summary : 카르텔 및 카르텔 가입정보와 게시판을 조회하고, 카르텔 등급에 따른 해당 게시판의 게시물에 대한 CRUD 권한 정보를 조회
// @Description : 회원의 게시물 권한 + 타인의 게시물 이동, 삭제 권한을 함께 체크.
// 등록 - 회원의 게시판 권한(cart_brd_auth_info.reg) 확인
// 수정 - 회원의 게시판 권한(cart_brd_auth_info.chg) 확인 + 자신의 글인지 확인. 타인의 글 수정 불가
// 삭제 - 회원의 게시판 권한(cart_brd_auth_info.del) 확인 + 자신의 글인지 확인. 타인의 글인 경우 회원의 게시판 관리자 권한(cart_brd_auth_info.admn_auth_yn) 확인
// 이동 - 회원의 게시판 권한(cart_brd_auth_info.mvg) 확인 + 회원의 게시판 관리자 권한(cart_brd_auth_info.admn_auth_yn) 확인
// 조회 - 회원의 게시판 권한(cart_brd_auth_info.inq) 확인
func getCartNBrdNEntryCheckPostAuth(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, encNew *utility.ErrNCode, pCartNo string, pCartBrdNo string, pAction string,
	pCart *dbmlmafiacart.Cart, pMmbNtryCartInfo *dbmlmafiacart.MmbNtryCartInfo, pCartBrd *dbmlmafiacart.CartBrd,
	pMmbNtryCartAdminInfo *dbmlmafiacart.MmbNtryCartAdminInfo, pCartMmbGrd *dbmlmafiacart.CartMmbGrd, pCartBrdAuthInfo *dbmlmafiacart.CartBrdAuthInfo,
	pSscrpPlan *dbmlmafiassc.SscrpPlan, pMmbSscrpPlan *dbmlmafiassc.MmbSscrpPlan) {

	var (
		enc               *utility.ErrNCode
		cartNBrdNEntyV110 bmlmafiacart.CartNBrdNEntyV110
	)

	// -- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEntyV110, enc = getCartNBrdNEntryAfterCheckPostAuthV110(db, pMmbInfo, pCartNo, pCartBrdNo, pAction)
	utility.EncConverter(enc, encNew)
	if encNew.ErrCode() != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrdNEntryCheckPostAuth --> getCartNBrdNEntryAfterCheckPostAuthV110()", enc.Error())
		enc.SetStack("getCartNBrdNEntryNonCheckAuth --> getCartNBrdNEntryV110()")
		return
	}
	// utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrdNEntryCheckPostAuth --> cartNBrdNEntyV110", cartNBrdNEntyV110)

	_ = utility.RecastStruct(cartNBrdNEntyV110, &pCart)
	_ = utility.RecastStruct(cartNBrdNEntyV110, &pMmbNtryCartInfo)
	_ = utility.RecastStruct(cartNBrdNEntyV110, &pCartBrd)
	_ = utility.RecastStruct(cartNBrdNEntyV110, &pMmbNtryCartAdminInfo)
	_ = utility.RecastStruct(cartNBrdNEntyV110, &pCartMmbGrd)
	_ = utility.RecastStruct(cartNBrdNEntyV110, &pCartBrdAuthInfo)
	_ = utility.RecastStruct(cartNBrdNEntyV110, &pSscrpPlan)
	_ = utility.RecastStruct(cartNBrdNEntyV110, &pMmbSscrpPlan)

	checkPostAuth(pAction, pMmbInfo, pCartBrdAuthInfo, enc)

	return
}

// getCartNBrdNEntryForOpenPost
// @Summary : 댓글/공감을 위한 개방된 게시물용 카르텔, 게시판, 가입정보 조회
// @Description : 가입정보는 개방된 게시물이 아닌 경우(즉, 숏플, 마피아티비)에 조회됨
func getCartNBrdNEntryForOpenPost(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, encNew *utility.ErrNCode, pCartNo string, pCartBrdNo string, pAction string,
	pCart *dbmlmafiacart.Cart, pMmbNtryCartInfo *dbmlmafiacart.MmbNtryCartInfo, pCartBrd *dbmlmafiacart.CartBrd,
	pMmbNtryCartAdminInfo *dbmlmafiacart.MmbNtryCartAdminInfo, pCartMmbGrd *dbmlmafiacart.CartMmbGrd, pCartBrdAuthInfo *dbmlmafiacart.CartBrdAuthInfo,
	pSscrpPlan *dbmlmafiassc.SscrpPlan, pMmbSscrpPlan *dbmlmafiassc.MmbSscrpPlan) {

	var (
		enc               *utility.ErrNCode
		cartNBrdNEntyV110 bmlmafiacart.CartNBrdNEntyV110
	)

	// -- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEntyV110, enc = getCartNBrdOrEntryForOpenPostComment(db, pMmbInfo, pCartNo, pCartBrdNo, pAction)
	utility.EncConverter(enc, encNew)
	if encNew.ErrCode() != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrdNEntryCheckPostAuth --> getCartNBrdNEntryAfterCheckPostAuthV110()", enc.Error())
		enc.SetStack("getCartNBrdNEntryNonCheckAuth --> getCartNBrdNEntryV110()")
		return
	}
	// utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrdNEntryCheckPostAuth --> cartNBrdNEntyV110", cartNBrdNEntyV110)

	_ = utility.RecastStruct(cartNBrdNEntyV110, &pCart)
	_ = utility.RecastStruct(cartNBrdNEntyV110, &pMmbNtryCartInfo)
	_ = utility.RecastStruct(cartNBrdNEntyV110, &pCartBrd)
	_ = utility.RecastStruct(cartNBrdNEntyV110, &pMmbNtryCartAdminInfo)
	_ = utility.RecastStruct(cartNBrdNEntyV110, &pCartMmbGrd)
	_ = utility.RecastStruct(cartNBrdNEntyV110, &pCartBrdAuthInfo)
	_ = utility.RecastStruct(cartNBrdNEntyV110, &pSscrpPlan)
	_ = utility.RecastStruct(cartNBrdNEntyV110, &pMmbSscrpPlan)

	checkPostAuth(pAction, pMmbInfo, pCartBrdAuthInfo, enc)

	return
}

func checkPostAuth(pAction string, pMmbInfo *bmlmafiamem.MmbInfo, pCartBrdAuthInfo *dbmlmafiacart.CartBrdAuthInfo, enc *utility.ErrNCode) {
	// 게시판 권한 확인 - 카르텔 회원등급이 관리자인 경우 관리자 권한으로 체크하고, 나머지는 게시판 권한으로 체크
	switch pAction {
	case bcnmafiacart.AuthTyAdm:
		// 값이 nil 인 경우 관리자가 아님. 관리자는 N 또는 Y의 값을 항상 가짐
		if len(pCartBrdAuthInfo.AdmnAuthYn) < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110", bcnmafiacommon.E001201064, bcnmafiacommon.E001201064Caus, bcnmafiacommon.E001201064Msg, nil)
			return
		}
		if IsFalseString(pCartBrdAuthInfo.AdmnAuthYn) {
			enc = enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110", bcnmafiacommon.E001201019, bcnmafiacommon.E001201019Caus, bcnmafiacommon.E001201019Msg, nil)
			return
		}
	case bcnmafiacart.AuthTyReg:
		if len(pCartBrdAuthInfo.Reg) < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110", bcnmafiacommon.E001201064, bcnmafiacommon.E001201064Caus, bcnmafiacommon.E001201064Msg, nil)
			return
		}
		if IsFalseString(pCartBrdAuthInfo.Reg) {
			enc = enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110", bcnmafiacommon.E001201020, bcnmafiacommon.E001201020Caus, bcnmafiacommon.E001201020Msg, nil)
			return
		}
	case bcnmafiacart.AuthTyInq:
		if len(pCartBrdAuthInfo.Inq) < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110", bcnmafiacommon.E001201064, bcnmafiacommon.E001201064Caus, bcnmafiacommon.E001201064Msg, nil)
			return
		}
		if IsFalseString(pCartBrdAuthInfo.Inq) {
			enc = enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110", bcnmafiacommon.E001201021, bcnmafiacommon.E001201021Caus, bcnmafiacommon.E001201021Msg, nil)
			return
		}
	case bcnmafiacart.AuthTyChg:
		if len(pCartBrdAuthInfo.Chg) < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110", bcnmafiacommon.E001201064, bcnmafiacommon.E001201064Caus, bcnmafiacommon.E001201064Msg, nil)
			return
		}
		if IsFalseString(pCartBrdAuthInfo.Chg) {
			enc = enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110", bcnmafiacommon.E001201022, bcnmafiacommon.E001201022Caus, bcnmafiacommon.E001201022Msg, nil)
			return
		}
	case bcnmafiacart.AuthTyDel:
		// 관리자 권한이 우선시 되므로 관리 권한이 있다면 등급권한 무시됨. 그러므로 관리자 권한이 있다면 에러 없이 반환되며, 관리자 권한이 없다면 등급 권한을 체크함.
		if IsTrueString(pCartBrdAuthInfo.AdmnAuthYn) {
			if len(pCartBrdAuthInfo.Del) < 1 {
				enc = enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110", bcnmafiacommon.E001201064, bcnmafiacommon.E001201064Caus, bcnmafiacommon.E001201064Msg, nil)
				return
			}
			if IsFalseString(pCartBrdAuthInfo.Del) {
				enc = enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110", bcnmafiacommon.E001201023, bcnmafiacommon.E001201023Caus, bcnmafiacommon.E001201023Msg, nil)
				return
			}
		}
	case bcnmafiacart.AuthTyMvg:
		if len(pCartBrdAuthInfo.Mvg) < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110", bcnmafiacommon.E001201064, bcnmafiacommon.E001201064Caus, bcnmafiacommon.E001201064Msg, nil)
			return
		}
		if IsFalseString(pCartBrdAuthInfo.Mvg) {
			enc = enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110", bcnmafiacommon.E001201024, bcnmafiacommon.E001201024Caus, bcnmafiacommon.E001201024Msg, nil)
			return
		}
	}
}

// SscrpBrdReg : SSC-01-001 구독 게시판 등록 요청
// @Summary :
// @Description :
func SscrpBrdReg(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiassc.SscrpBrdRegReq) (
	reply bmlmafiassc.SscrpBrdRegReply, yn bool, errCd string, errMsg string) {

	// 개설자, 운영자 확인 및 각종 처리에 필요한 정보 조회
	var (
		myDbmlCart                 dbmlmafiacart.Cart
		myDbmlMmbNtryCartInfo      dbmlmafiacart.MmbNtryCartInfo
		myDbmlMmbNtryCartAdminInfo dbmlmafiacart.MmbNtryCartAdminInfo
		myDbmlCartMmbGrd           dbmlmafiacart.CartMmbGrd
		myDbmlSscrpPlan            dbmlmafiassc.SscrpPlan
		myDbmlMmbSscrpPlan         dbmlmafiassc.MmbSscrpPlan

		cartBrd     dbmlmafiacart.CartBrd
		cartBaseBrd dbmlmafiacart.CartBaseBrd
		cartMmbGrd  dbmlmafiacart.CartMmbGrd
		cartMmbGrds []dbmlmafiacart.CartMmbGrd

		cartBrdAuthInfos []dbmlmafiacart.CartBrdAuthInfo

		cartSscrpPlan          dbmlmafiassc.SscrpPlan
		cartSscrpPlans         []dbmlmafiassc.SscrpPlan
		cartSscrpPlanBascInfos []dbmlmafiassc.SscrpPlanBascInfo

		tx                  *gorm.DB
		srvrTime            time.Time
		err, txErr          error
		encNew              *utility.ErrNCode
		crdValid            *gorm.DB
		brdCount            int64
		countCartSscrpPlans int64
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	pRequest.BrdRlseYn = strings.ToUpper(pRequest.BrdRlseYn)
	pRequest.AdminSscrpBrdMgntAuthYn = strings.ToUpper(pRequest.AdminSscrpBrdMgntAuthYn)

	// 회원여부 및 카르텔 가입여부를 확인하고 카르텔, 카르텔 가입정보, 카르텔 운영자정보, 권한 그룹을 조회한 후 구독 게시판 생성 권한을 확인
	getCartNEntryNAdmnInfoNGrd4Admin(db, pMmbInfo, encNew, pRequest.CartNo, bcnmafiacart.CartMngAuthTySscrpBrdCre,
		&myDbmlCart, &myDbmlMmbNtryCartInfo, &myDbmlMmbNtryCartAdminInfo, &myDbmlCartMmbGrd, &myDbmlSscrpPlan, &myDbmlMmbSscrpPlan)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 기본게시판 설정 기본값 가져오기
	cartBaseBrd.BrdTypCd = bcnmafiacart.CartBrdTypeSscrp
	encNew.SetTag("SscrpBrdReg --> Find(&cartBaseBrd)").
		Logs(cartBaseBrd)
	crdValid = db.Find(&cartBaseBrd)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("SscrpBrdReg --> Find(&cartBaseBrd)").
			SetErrCode(bcnmafiacommon.E001701001, bcnmafiacommon.E001701001Caus, bcnmafiacommon.E001701001Msg).
			SetErr(err)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("SscrpBrdReg --> Find(&cartBaseBrd)").
			SetErrCode(bcnmafiacommon.E001701002, bcnmafiacommon.E001701002Caus, bcnmafiacommon.E001701002Msg).
			Log()
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil
	// encNew.Logging("SscrpBrdReg --> Find(&cartBaseBrd)", cartBaseBrd)

	// 기본값 설정
	_ = utility.RecastStruct(cartBaseBrd, &cartBrd)

	// 카르텔의 게시판 마지막 번호
	err = db.Select(`cb.srt_seq`).
		// 카르텔 : 카르텔 번호, 카르텔 사용중
		Table(`(select * from cart where cart_no = ? and cart_st_cd = ?) c`, pRequest.CartNo, bcnmafiamngcart.CartUsing).
		// 카르텔 게시판 : 게시판 사용중
		Joins(`inner join (select * from cart_brd where brd_st_cd = ?) cb on cb.cart_reg_id = c.cart_reg_id`, bcnmafiamngcart.CartBrdUsing).
		// 정렬순서가 가장 큰 것만 조회
		Order(`cb.srt_seq desc`).Limit(1).Find(&brdCount).Error
	if err != nil {
		encNew.SetTag("SscrpBrdReg --> Find(&brdCount)").
			SetErrCode(bcnmafiacommon.E001701003, bcnmafiacommon.E001701003Caus, bcnmafiacommon.E001701003Msg).
			SetErr(err)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	encNew.Logging("SscrpBrdReg --> brdCount", brdCount)

	// 카르텔회원그룹 조회
	cartMmbGrd.CartRegId = myDbmlCart.CartRegId
	crdValid = db.Find(&cartMmbGrds, cartMmbGrd)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("SscrpBrdReg --> Find(&cartMmbGrds, cartMmbGrd)").
			SetErrCode(bcnmafiacommon.E001201135, bcnmafiacommon.E001201135Caus, bcnmafiacommon.E001201135Msg).
			SetErr(err)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("SscrpBrdReg --> Find(&cartMmbGrds, cartMmbGrd)").
			SetErrCode(bcnmafiacommon.E001201136, bcnmafiacommon.E001201136Caus, bcnmafiacommon.E001201136Msg).
			Logs(myDbmlCart.CartNm + " 카르텔의 맴버 등급 설정 오류 - 맴버등급 조회 안됨")
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil
	encNew.Logging("SscrpBrdReg --> Find(&cartMmbGrds, cartMmbGrd)", cartMmbGrds)

	// 카르텔 구독 플랜 목록 조회
	cartSscrpPlan.CartRegId = myDbmlCart.CartRegId
	crdValid = db.Find(&cartSscrpPlans, cartSscrpPlan)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("SscrpBrdReg --> Find(&cartSscrpPlans, cartSscrpPlan)").
			SetErrCode(bcnmafiacommon.E001701005, bcnmafiacommon.E001701005Caus, bcnmafiacommon.E001701005Msg).
			SetErr(err)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	countCartSscrpPlans = crdValid.RowsAffected
	crdValid = nil
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SscrpBrdReg --> Find(&cartSscrpPlans, cartSscrpPlan)", cartSscrpPlans)

	// 카르텔 구독 플랜이 없다면 카르텔구독플랜기본정보 모두를 조회
	if countCartSscrpPlans < 1 {
		err = db.Find(&cartSscrpPlanBascInfos).Error
		if err != nil {
			encNew.SetTag("SscrpBrdReg --> Find(&cartSscrpPlanBascInfos)").
				SetErrCode(bcnmafiacommon.E001701006, bcnmafiacommon.E001701006Caus, bcnmafiacommon.E001701006Msg).
				SetErr(err)
			return reply, false, encNew.Code(), encNew.Msg()
		}
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SscrpBrdReg --> Find(&cartSscrpPlanBascInfos)", cartSscrpPlanBascInfos)
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 게시판 생성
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

	// 게시판 정보
	cartBrd.CartBrdRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdCarBrd, bcnmafiacart.SuffixRegIdCarBrd) // 카르텔게시판등록ID
	cartBrd.CartRegId = myDbmlCart.CartRegId                                                                 // 카르텔등록ID
	cartBrd.BrdTypCd = bcnmafiacart.CartBrdTypeSscrp                                                         // 게시판유형코드
	cartBrd.BrdNm = pRequest.BrdNm                                                                           // 게시판명
	cartBrd.BrdNo = utility.MakeBizNumber(bcnmafiacart.PrefixString, bcnmafiacart.SuffixNumber)              // 게시판번호
	cartBrd.BrdStCd = bcnmafiacart.CartBrdUsing                                                              // 게시판상태코드
	cartBrd.ApndImgFileCnt = cartBaseBrd.ApndImgFileCnt                                                      // 첨부이미지파일수
	cartBrd.ApndVideoFileCnt = cartBaseBrd.ApndVideoFileCnt                                                  // 첨부동영상파일수
	cartBrd.SrtSeq = brdCount + 1                                                                            // 정렬순서 - 해당 카르텔 게시판의 수를 1만큼 증가시켜 등록함
	cartBrd.RlseYn = pRequest.BrdRlseYn                                                                      // 공개여부
	cartBrd.AutoRegYn = bcnmafiacart.FlagN                                                                   // 자동등록여부
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SscrpBrdReg --> Create(&cartBrd)", cartBrd)

	// 카르텔 보드 생성
	crdValid = tx.Create(&cartBrd)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("SscrpBrdReg --> Create(&cartBrd)").
			SetErrCode(bcnmafiacommon.E001701007, bcnmafiacommon.E001701007Caus, bcnmafiacommon.E001701007Msg).
			SetErr(err)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("SscrpBrdReg --> Create(&cartBrd)").
			SetErrCode(bcnmafiacommon.E001701008, bcnmafiacommon.E001701008Caus, bcnmafiacommon.E001701008Msg)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	// 카르텔 등급별 권한 기본값 가져오기
	// 기본 게시판 권한 설정 정보
	crdValid = db.Select(`? CartBrdRegId
								, cmg.cart_mmb_grd_reg_id CartMmbGrdRegId
								, if(? = ?, if(cmg.cart_mmb_dv_cd = ?, ?, cbbasi.reg), cbbasi.reg) Reg
								, if(? = ?, if(cmg.cart_mmb_dv_cd = ?, ?, cbbasi.inq), cbbasi.inq) Inq
								, if(? = ?, if(cmg.cart_mmb_dv_cd = ?, ?, cbbasi.chg), cbbasi.chg) Chg
								, if(? = ?, if(cmg.cart_mmb_dv_cd = ?, ?, cbbasi.del), cbbasi.del) Del
								, if(? = ?, if(cmg.cart_mmb_dv_cd = ?, ?, cbbasi.mvg), cbbasi.mvg) Mvg
								, if(? = ?, if(cmg.cart_mmb_dv_cd = ?, ?, cbbasi.admn_auth_yn), cbbasi.admn_auth_yn) AdmnAuthYn
								, now() Regdt
								, ? Regr`,
		cartBrd.CartBrdRegId,
		// 요청정보에 운영자권한위임설정 했으면, 그리고 운영자등급이면 모두 Y
		pRequest.AdminSscrpBrdMgntAuthYn, bcnmafiacart.FlagY, bcnmafiacart.CartMmbDvAdmin, bcnmafiacart.FlagY,
		pRequest.AdminSscrpBrdMgntAuthYn, bcnmafiacart.FlagY, bcnmafiacart.CartMmbDvAdmin, bcnmafiacart.FlagY,
		pRequest.AdminSscrpBrdMgntAuthYn, bcnmafiacart.FlagY, bcnmafiacart.CartMmbDvAdmin, bcnmafiacart.FlagY,
		pRequest.AdminSscrpBrdMgntAuthYn, bcnmafiacart.FlagY, bcnmafiacart.CartMmbDvAdmin, bcnmafiacart.FlagY,
		pRequest.AdminSscrpBrdMgntAuthYn, bcnmafiacart.FlagY, bcnmafiacart.CartMmbDvAdmin, bcnmafiacart.FlagY,
		pRequest.AdminSscrpBrdMgntAuthYn, bcnmafiacart.FlagY, bcnmafiacart.CartMmbDvAdmin, bcnmafiacart.FlagY,
		pMmbInfo.MmbRegId,
	).
		Table(`(select * from cart where cart_no = ?) c`, pRequest.CartNo).
		Joins(`inner join (select * from cart_mmb_grd where use_yn = ?) cmg
                    on cmg.cart_reg_id = c.cart_reg_id`, bcnmafiacart.FlagY).
		Joins(`inner join cart_base_brd_auth_settp_info cbbasi
					on cbbasi.cart_mmb_dv_cd = cmg.cart_mmb_dv_cd
					and cbbasi.brd_typ_cd = ?`, bcnmafiacart.CartBrdTypeSscrp).
		Find(&cartBrdAuthInfos)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("SscrpBrdReg --> Scan(&cartBaseBrdAuths)").
			SetErrCode(bcnmafiacommon.E001701004, bcnmafiacommon.E001701004Caus, bcnmafiacommon.E001701004Msg).
			Logs(cartBrdAuthInfos).
			SetErr(err)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("SscrpBrdReg --> Create(&cartBrd)").
			SetErrCode(bcnmafiacommon.E001701008, bcnmafiacommon.E001701008Caus, bcnmafiacommon.E001701008Msg)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	// 카르텔 등급별 게시판 권한 생성
	crdValid = tx.Create(&cartBrdAuthInfos)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("SscrpBrdReg --> Create(&cartBrdAuthInfos)").
			SetErrCode(bcnmafiacommon.E001701009, bcnmafiacommon.E001701009Caus, bcnmafiacommon.E001701009Msg).
			SetErr(err).
			Logs(cartBrdAuthInfos)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected != int64(len(cartBrdAuthInfos)) {
		encNew.SetTag("SscrpBrdReg --> Create(&cartBrdAuthInfos)").
			SetErrCode(bcnmafiacommon.E001701010, bcnmafiacommon.E001701010Caus, bcnmafiacommon.E001701010Msg).
			Logs(cartBrdAuthInfos)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	// 카르텔 플랜이 없으면 카르텔 플랜 생성
	if countCartSscrpPlans < 1 {
		for _, w := range cartSscrpPlanBascInfos {
			_ = utility.RecastStruct(w, &cartSscrpPlan)

			cartSscrpPlan.SscrpPlanRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdSscrpPlan, bcnmafiacart.SuffixRegId4)
			cartSscrpPlan.CartRegId = myDbmlCart.CartRegId
			cartSscrpPlan.SscrpPlanNo = utility.MakeBizNumber(bcnmafiacart.PrefixString, bcnmafiacart.SuffixNo18)
			cartSscrpPlan.Regdt = srvrTime
			cartSscrpPlan.Regr = pMmbInfo.MmbRegId

			cartSscrpPlans = append(cartSscrpPlans, cartSscrpPlan)
		}

		// 카르텔 플랜 목록 생성
		crdValid = tx.Create(&cartSscrpPlans)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("SscrpBrdReg --> Create(&cartSscrpPlans)").
				SetErrCode(bcnmafiacommon.E001701011, bcnmafiacommon.E001701011Caus, bcnmafiacommon.E001701011Msg).
				SetErr(err).
				Logs(cartSscrpPlans)
			return reply, false, encNew.Code(), encNew.Msg()
		}
		if crdValid.RowsAffected != int64(len(cartSscrpPlans)) {
			encNew.SetTag("SscrpBrdReg --> Create(&cartSscrpPlans)").
				SetErrCode(bcnmafiacommon.E001701012, bcnmafiacommon.E001701012Caus, bcnmafiacommon.E001701012Msg).
				Logs(cartSscrpPlans)
			return reply, false, encNew.Code(), encNew.Msg()
		}
		crdValid = nil
	}

	// 응답데이터
	reply.BrdNo = cartBrd.BrdNo

	return reply, true, "", ""
}

// SscrpBrdChg : SSC-01-002 구독 게시판 수정 요청
// @Summary :
// @Description :
func SscrpBrdChg(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiassc.SscrpBrdChgReq) (
	reply bmlmafiassc.SscrpBrdChgReply, yn bool, errCd string, errMsg string) {

	var (
		myDbmlCart                 dbmlmafiacart.Cart
		myDbmlCartBrd              dbmlmafiacart.CartBrd
		myDbmlCartBrdAuthInfo      dbmlmafiacart.CartBrdAuthInfo
		myDbmlMmbNtryCartInfo      dbmlmafiacart.MmbNtryCartInfo
		myDbmlMmbNtryCartAdminInfo dbmlmafiacart.MmbNtryCartAdminInfo
		myDbmlCartMmbGrd           dbmlmafiacart.CartMmbGrd
		myDbmlSscrpPlan            dbmlmafiassc.SscrpPlan
		myDbmlMmbSscrpPlan         dbmlmafiassc.MmbSscrpPlan

		cartBrdAdminGrdAuthInfo dbmlmafiacart.CartBrdAuthInfo

		cartBrdDoUpdate     bool // 게시판 정보와 게시판 권한 두가지를 업데이트 해야하는데, 게시판 정보에 대해 업데이트 해야하는지를 확인
		cartBrdAuthDoUpdate bool // 게시판 정보와 게시판 권한 두가지를 업데이트 해야하는데, 게시판 정보에 대해 업데이트 해야하는지를 확인

		tx         *gorm.DB
		srvrTime   time.Time
		err, txErr error
		encNew     *utility.ErrNCode
		crdValid   *gorm.DB
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	pRequest.BrdRlseYn = strings.ToUpper(pRequest.BrdRlseYn)
	pRequest.AdminSscrpBrdMgntAuthYn = strings.ToUpper(pRequest.AdminSscrpBrdMgntAuthYn)

	// 회원여부 및 카르텔 가입여부를 확인하고 카르텔, 카르텔 가입정보, 카르텔 운영자정보, 권한 그룹을 조회
	getCartNBrdNEntryNAdmnInfoNGrd4Admin(db, pMmbInfo, encNew, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.CartMngAuthTySscrpBrdCre,
		&myDbmlCart, &myDbmlMmbNtryCartInfo, &myDbmlCartBrd, &myDbmlMmbNtryCartAdminInfo, &myDbmlCartMmbGrd, &myDbmlCartBrdAuthInfo, &myDbmlSscrpPlan, &myDbmlMmbSscrpPlan)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 게시판 정보의 변경사항이 있는지 여부 확인
	if !(strings.Compare(pRequest.BrdNm, myDbmlCartBrd.BrdNm) == 0 && strings.Compare(pRequest.BrdRlseYn, myDbmlCartBrd.RlseYn) == 0) {
		cartBrdDoUpdate = true
	}

	// 구독 게시판의 운영자 관리 권한 설정여부를 확인
	// 운영자의 게시판 권한 정보를 조회하여 모든 권한이 요청정보와 동일한지 확인
	crdValid = db.Select(`cbai.cart_brd_reg_id
							, cbai.cart_mmb_grd_reg_id
							, cbai.reg
							, cbai.inq
							, cbai.chg
							, cbai.del
							, cbai.mvg
							, cbai.admn_auth_yn
							, cbai.regdt
							, cbai.regr
							, cbai.moddt
							, cbai.modifr`).
		Table(`(select * from cart where cart_reg_id = ?) c`, myDbmlCart.CartRegId).
		Joins(`inner join (select * from cart_brd where cart_reg_id = ? and cart_brd_reg_id = ?) cb
									on cb.cart_reg_id = c.cart_reg_id`, myDbmlCart.CartRegId, myDbmlCartBrd.CartBrdRegId).
		// 카르텔 운영자 등급
		Joins(`inner join (select * from cart_mmb_grd where cart_reg_id = ? and cart_mmb_dv_cd = ? and use_yn = ?) cmg
									on cmg.cart_reg_id = c.cart_reg_id`,
			myDbmlCart.CartRegId, bcnmafiacart.CartMmbDvAdmin, bcnmafiacart.FlagY).
		// 구독 게시판의 운영자 등급의 권한 정보
		Joins(`inner join (select * from cart_brd_auth_info) cbai
									on cbai.cart_brd_reg_id = cb.cart_brd_reg_id
										and cbai.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id`).
		Find(&cartBrdAdminGrdAuthInfo)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("SscrpBrdChg --> Find(&cartBrdAdminGrdAuthInfo)").
			SetErrCode(bcnmafiacommon.E001701015, bcnmafiacommon.E001701015Caus, bcnmafiacommon.E001701015Msg).
			SetErr(err).
			Logs(cartBrdAdminGrdAuthInfo)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("SscrpBrdChg --> Find(&cartBrdAdminGrdAuthInfo)").
			SetErrCode(bcnmafiacommon.E001701016, bcnmafiacommon.E001701016Caus, bcnmafiacommon.E001701016Msg).
			Logs(cartBrdAdminGrdAuthInfo)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil
	encNew.Logging("SscrpBrdChg --> Find(&cartBrdAdminGrdAuthInfo)", cartBrdAdminGrdAuthInfo)

	// 운영자 관리 권한 설정여부가 구독게시판운영자권한의 관리권한과 같으면 이미 설정된 상태이므로 변경사항이 없는 것임
	if !(strings.Compare(pRequest.AdminSscrpBrdMgntAuthYn, cartBrdAdminGrdAuthInfo.AdmnAuthYn) == 0) {
		cartBrdAuthDoUpdate = true
	}

	// 게시판 및 권한 모두 업데이트 하지 않아도 된다면 업데이트할 값이 없는 것이므로 오류
	if !cartBrdDoUpdate && !cartBrdAuthDoUpdate {
		encNew.SetTag("SscrpBrdChg --> Compare(pRequest.AdminSscrpBrdMgntAuthYn, cartBrdAdminGrdAuthInfo.AdmnAuthYn)").
			SetErrCode(bcnmafiacommon.E001701017, bcnmafiacommon.E001701017Caus, bcnmafiacommon.E001701017Msg).
			Logs(cartBrdAdminGrdAuthInfo)
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 게시판 수정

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

	// 게시판 업데이트 여부에 따라 실행
	if cartBrdDoUpdate {
		// 게시판 정보
		myDbmlCartBrd.BrdNm = pRequest.BrdNm
		// 공개설정
		myDbmlCartBrd.RlseYn = pRequest.BrdRlseYn

		// 카르텔 보드 생성
		crdValid = tx.Model(&myDbmlCartBrd).Updates(myDbmlCartBrd)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("SscrpBrdChg --> Updates(&myDbmlCartBrd)").
				SetErrCode(bcnmafiacommon.E001701018, bcnmafiacommon.E001701018Caus, bcnmafiacommon.E001701018Msg).
				SetErr(err).
				Logs(myDbmlCartBrd)
			return reply, false, encNew.Code(), encNew.Msg()
		}
		if crdValid.RowsAffected < 1 {
			encNew.SetTag("SscrpBrdChg --> Updates(&myDbmlCartBrd)").
				SetErrCode(bcnmafiacommon.E001701019, bcnmafiacommon.E001701019Caus, bcnmafiacommon.E001701019Msg).
				Logs(myDbmlCartBrd)
			return reply, false, encNew.Code(), encNew.Msg()
		}
		crdValid = nil
	}

	if cartBrdAuthDoUpdate {
		// 운영자 권한 설정
		cartBrdAdminGrdAuthInfo.Reg = pRequest.AdminSscrpBrdMgntAuthYn            // 등록
		cartBrdAdminGrdAuthInfo.Inq = bcnmafiacart.FlagY                          // 조회
		cartBrdAdminGrdAuthInfo.Chg = pRequest.AdminSscrpBrdMgntAuthYn            // 수정
		cartBrdAdminGrdAuthInfo.Del = pRequest.AdminSscrpBrdMgntAuthYn            // 삭제
		cartBrdAdminGrdAuthInfo.Mvg = pRequest.AdminSscrpBrdMgntAuthYn            // 이동
		cartBrdAdminGrdAuthInfo.AdmnAuthYn = pRequest.AdminSscrpBrdMgntAuthYn     // 관리자권한여부
		cartBrdAdminGrdAuthInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true} // 관리자권한여부
		cartBrdAdminGrdAuthInfo.Modifr = pMmbInfo.MmbRegId                        // 관리자권한여부
		crdValid = tx.Updates(&cartBrdAdminGrdAuthInfo)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("SscrpBrdChg --> Updates(&cartBrdAdminGrdAuthInfo)").
				SetErrCode(bcnmafiacommon.E001701020, bcnmafiacommon.E001701020Caus, bcnmafiacommon.E001701020Msg).
				SetErr(err).
				Logs(cartBrdAdminGrdAuthInfo)
			return reply, false, encNew.Code(), encNew.Msg()
		}
		if crdValid.RowsAffected < 1 {
			encNew.SetTag("SscrpBrdChg --> Updates(&cartBrdAdminGrdAuthInfo)").
				SetErrCode(bcnmafiacommon.E001701021, bcnmafiacommon.E001701021Caus, bcnmafiacommon.E001701021Msg).
				Logs(cartBrdAdminGrdAuthInfo)
			return reply, false, encNew.Code(), encNew.Msg()
		}
		crdValid = nil
	}

	reply.BrdNo = myDbmlCartBrd.BrdNo

	return reply, true, "", ""
}

// SscrpBrdDel : SSC-01-003 구독 게시판 삭제 요청
// @Summary :
// @Description :
func SscrpBrdDel(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiassc.SscrpBrdDelReq) (
	reply bmlmafiassc.SscrpBrdDelReply, yn bool, errCd string, errMsg string) {

	var (
		myDbmlCart                 dbmlmafiacart.Cart
		myDbmlCartBrd              dbmlmafiacart.CartBrd
		myDbmlCartBrdAuthInfo      dbmlmafiacart.CartBrdAuthInfo
		myDbmlMmbNtryCartInfo      dbmlmafiacart.MmbNtryCartInfo
		myDbmlMmbNtryCartAdminInfo dbmlmafiacart.MmbNtryCartAdminInfo
		myDbmlCartMmbGrd           dbmlmafiacart.CartMmbGrd
		myDbmlSscrpPlan            dbmlmafiassc.SscrpPlan
		myDbmlMmbSscrpPlan         dbmlmafiassc.MmbSscrpPlan

		err      error
		encNew   *utility.ErrNCode
		crdValid *gorm.DB
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 회원여부 및 카르텔 가입여부를 확인하고 카르텔, 카르텔 가입정보, 카르텔 운영자정보, 권한 그룹을 조회
	getCartNBrdNEntryNAdmnInfoNGrd4Admin(db, pMmbInfo, encNew, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.CartMngAuthTySscrpBrdCre,
		&myDbmlCart, &myDbmlMmbNtryCartInfo, &myDbmlCartBrd, &myDbmlMmbNtryCartAdminInfo, &myDbmlCartMmbGrd, &myDbmlCartBrdAuthInfo, &myDbmlSscrpPlan, &myDbmlMmbSscrpPlan)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 동일값이어서 업데이트가 안 될 오류를 미리 체크
	if strings.Compare(myDbmlCartBrd.BrdStCd, bcnmafiacart.CartBrdDeleted) == 0 {
		encNew.SetTag("SscrpBrdDel --> Updates(myDbmlCartBrd)").
			SetErrCode(bcnmafiacommon.E001201997, bcnmafiacommon.E001201997Caus, bcnmafiacommon.E001201997Msg).
			SetErr(err).
			Logs(myDbmlCartBrd)
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 구독 게시판만 삭제 가능
	if strings.Compare(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp) != 0 {
		encNew.SetTag("SscrpBrdDel --> Updates(myDbmlCartBrd)").
			SetErrCode(bcnmafiacommon.E001201116, bcnmafiacommon.E001201116Caus, bcnmafiacommon.E001201116Msg).
			Logs(myDbmlCartBrd)
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 게시판 상태코드 삭제로 변경
	myDbmlCartBrd.BrdStCd = bcnmafiacart.CartBrdDeleted

	// 카르텔 보드 변경
	crdValid = db.Model(&myDbmlCartBrd).Updates(myDbmlCartBrd)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("SscrpBrdDel --> Updates(myDbmlCartBrd)").
			SetErrCode(bcnmafiacommon.E001701018, bcnmafiacommon.E001701018Caus, bcnmafiacommon.E001701018Msg).
			SetErr(err).
			Logs(myDbmlCartBrd)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("SscrpBrdDel --> Updates(myDbmlCartBrd)").
			SetErrCode(bcnmafiacommon.E001701019, bcnmafiacommon.E001701019Caus, bcnmafiacommon.E001701019Msg).
			Logs(myDbmlCartBrd)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	return reply, true, "", ""
}

// PostFilesInquiry 통합 첨부파일 조회
func PostFilesInquiry(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, encNew *utility.ErrNCode,
	pCartPostRegId string, // 게시물등록아이디
	imgSizeMap bcnmafiacart.ImgApply, // 이미지 해상도 코드
	blkMmbYN bool, // 차단회원여부
	brdDvCd string, // 게시판종류코드
	sscrpPostInqYN bool, // 게시물 내용 공개 여부
	admnAuthYN bool, // 운영자 여부
	mmbPostSscrpYn string, // 구독 여부. 비어 있는 경우 카르텔 미가입자 또는 일반 게시물
) (rPostFiles []bmlmafiacart.PostFileForPostInfoInqV120) {
	var (
		dbmlPostFileThumn dbmlmafiacart.PostFileThumn

		postFileInfos     []bmlmafiacart.PostApndFilesForPostDetailInfoInq
		postFileThumns    []bmlmafiacart.PostApndFilePatListForPostInfoInq
		postFileTmpThumns []bmlmafiacart.PostApndFilePatListForPostInfoInq

		sscrpBrdYN            bool // 구독게시판 여부
		postApndFileOrgUrlYN  bool
		postApndFileImgPyDvCd string
		crdValid              *gorm.DB
		err                   error

		targetCookieData string // 쿠키요청하기의 인자를 생성할 데이터(클라우드 프론트 경로)
	)

	// 차단회원의 글이면 첨부파일 조회 불가
	if IsSameString(strconv.FormatBool(blkMmbYN), bcnmafiacart.FlagY) {
		return
	}

	if IsSameString(brdDvCd, bcnmafiacart.CartBrdTypeSscrp) {
		sscrpBrdYN = true
	}

	// 비공개 게시물이어도 첨부파일이 있어야 한다고 하여 수정
	// // 구독 게시물이고 비공개 비구독이면 종료
	// if sscrpBrdYN && (IsFalseString(mmbPostSscrpYn) || len(mmbPostSscrpYn) < 1) && !sscrpPostInqYN {
	//	rPostFiles = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
	//	return
	// }

	// 게시물 파일
	crdValid = db.Select(`pf.apnd_file_dv_cd				PostApndFileDvCd
							, if(pf.apnd_file_dv_cd = ?, ?, '')	PostApndFileImgResolCd
							, pf.post_file_st_cd				TrnfStCd
							, pf.err_cd							TrnfErrCd
							, pf.err_msg						TrnfErrMsg
							, pf.reg_seq            			PostApndFileIdx
							, pf.file_logic_path    			PostApndFileOrgUrl
							, pft.file_logic_path 				PostApndFileThumnUrl`,
		// 이미지인 경우
		bcnmafiacart.PostApndFileImg, imgSizeMap).
		Table(`(select * from post_file where cart_post_reg_id = ?) pf`, pCartPostRegId).
		Joins(`left join (select * from post_file_thumn where cart_post_reg_id = ? and img_resol_cd = ?) pft
					on pft.cart_post_reg_id = pf.cart_post_reg_id
						 and pf.reg_seq = pft.reg_seq`, pCartPostRegId,
			// 카르텔	게시물 수정시 정보조회의 첨부파일 썸네일 이미지 : ImgSize100
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeApndAtPostEditThumnbFile]))
	err = crdValid.Find(&postFileInfos).Error
	if err != nil {
		encNew.SetTag("PostFilesInquiry --> Find(&postFiles)").
			SetErrCode(bcnmafiacommon.E001201165, bcnmafiacommon.E001201165Caus, bcnmafiacommon.E001201165Msg).SetErr(err).Log()
		return
	}
	crdValid = nil

	// S3 클라이언트 생성
	s3Client, err := awssdk.NewS3Client()
	if err != nil {
		encNew.SetTag("PostFilesInquiry --> awssdk.NewS3Client()").
			SetErrCode(bcnmafiacommon.E001201192, bcnmafiacommon.E001201192Caus, bcnmafiacommon.E001201192Msg).
			SetErr(err).Log()
		return
	}

	var rPostFile bmlmafiacart.PostFileForPostInfoInqV120
	for _, v := range postFileInfos {
		rPostFile.InitPostFileForPostInfoInqV120()
		rPostFile.PostApndFileDvCd = v.PostApndFileDvCd
		rPostFile.PostApndFileImgResolCd = v.PostApndFileImgResolCd
		rPostFile.PostApndFileImgPyDvCd = v.PostApndFileImgPyDvCd
		rPostFile.PostApndFileTrnfInfo.TrnfStCd = v.TrnfStCd
		rPostFile.PostApndFileTrnfInfo.TrnfErrCd = v.TrnfErrCd
		rPostFile.PostApndFileTrnfInfo.TrnfErrMsg = v.TrnfErrMsg
		rPostFile.PostApndFileIdx = v.PostApndFileIdx
		rPostFile.PostApndFilePatCnt = v.PostApndFilePatCnt
		rPostFile.PostApndFileOrgUrl = v.PostApndFileOrgUrl

		// 영상인 경우 메타데이터 조회
		if IsSameString(v.PostApndFileDvCd, bcnmafiacart.PostApndFileVideo) &&
			len(v.PostApndFileOrgUrl) > 0 &&
			// 영상변환이 정상적으로 완료된 경우에만 메타데이터 존재함
			IsSameString(v.TrnfStCd, string(bcnmafiacart.PostFileStConvertSuccess)) {
			/*
				메타데이터는 클라이언트에서 업로드한 s3 파일의 태그에 저장되어 있음
				s3 업로드는 클라이언트에서 직접 서버를 거치지 않고 업로드하기 때문에 경로를 별도로 저장해 놓지 않았기에 람다에서의 저장 규칙에 따라 경로를 파싱하여 사용

				참조 : config - streaming_settings

				경로예시)
				작업생성전 : https://mafiastream-d.s3.ap-northeast-2.amazonaws.com/1906842581557046f63a/191224c37d0000000000/35854088105589595295/c3RvY2stZm9vdGFnZS1icmVhdGh0YWtpbmctYWVyaWFsLXZpZXctZHJhbWF0aWMtbW91bnRhaW5zLWJsdWUtb2NlYW4tb24tbmFwYWxpLWNvYXN0LWthdWFpLWlzbGFuZC1oYXdhaWktdXNhLndlYm0%3D20240126160631?X-Amz-Algorithm=AWS4-HMAC-SHA256&X-Amz-Credential=AKIARIOFCQYL3QDGP6N7%2F20240126%2Fap-northeast-2%2Fs3%2Faws4_request&X-Amz-Date=20240126T070631Z&X-Amz-Expires=900&X-Amz-SignedHeaders=host%3Bx-amz-tagging&x-id=PutObject&X-Amz-Signature=d3c991aa355862ab20a8b14910fd6f585db4cf965df2ba3c4c0eaeb308f48358
				변환작업완료 : https://mafiastream-gen-d.s3.ap-northeast-2.amazonaws.com/1089013291337835ee7e/4789640485587356e91e/88223072240705032466/6rCA66GcMTI4MHg3MjAubXA020240205140447?X-Amz-Algorithm=AWS4-HMAC-SHA256&X-Amz-Credential=ASIARIOFCQYL363YZDFV%2F20240205%2Fap-northeast-2%2Fs3%2Faws4_request&X-Amz-Date=20240205T050447Z&X-Amz-Expires=900&X-Amz-Security-Token=IQoJb3JpZ2luX2VjENT%2F%2F%2F%2F%2F%2F%2F%2F%2F%2FwEaDmFwLW5vcnRoZWFzdC0yIkYwRAIgJN2R%2FrzdaxlsOaq1XyrJyXL20kxc86%2FR%2F8FgX6Ggq%2BcCID%2Fw0HrJySipz0F21PI9lcvAbbCE5KKAD4H8SN566gddKtQFCJ3%2F%2F%2F%2F%2F%2F%2F%2F%2F%2FwEQAhoMMDg2ODQ5NTIxMTc1IgwIJoHgTjumX4yvJVMqqAVPGYmTlC2amzLnBpuX4c%2BXJaWk%2BE3KNaXwmz0fHH4jcK8zQ3io7yCUEfaMtCcOQGdPE1eycQNaqBF00WP1UU0k0NcWrdw0dOqpx9ru%2FQKc8hVoxF7giz%2BROOc%2FXxqVwWRkU1X5oJZfZrbOtGNV8oKJXpd%2F8u0hqfH8WVQyV1Wa0hTIjtn1t%2BF5XV5bNYjNXNf2rZOKRgFXzfVyKU%2Bar6bD0wVqXPOPHVDYlx6rafoUek960eVp2qZfh7%2BWn%2FAEeB2O7Wvd6tKk2yhDn8p90bCR0XaT%2FVbc%2BHit8kkLIiy4lhFZJUaIgdwKcm7z%2FXUYL3heaS8mqiRy2KKR8Wx3O7jyrUj2h1lMByr6vdwnDRII3P8lT2
			*/
			decodedString, err := url.QueryUnescape(v.PostApndFileOrgUrl)
			if err != nil {
				encNew.SetTag("PostFilesInquiry --> QueryUnescape(v.PostApndFileOrgUrl)").
					SetErrCode(bcnmafiacommon.E001201196, bcnmafiacommon.E001201196Caus, bcnmafiacommon.E001201196Msg).
					SetErr(err).Log()
				return
			}

			var objectKey string
			// url, query param 분리
			urlNQueryStrings := strings.Split(decodedString, bcnmafiacart.QueryStringDelimiter)
			// path 추출
			pathSegments := strings.Split(urlNQueryStrings[0], bcnmafiacart.UrlSegmentSeparator)
			// path 로 조합
			objectKey = path.Join(pathSegments[3:]...)

			// 버킷명을 config 에서 가져오기 - 스트리밍 영상 변환이 완료된 파일의 태그를 조회할 것이기에 아웃품버킷으로 설정
			var bucketName string
			switch brdDvCd {
			case bcnmafiacart.CartBrdTypeShortPle:
				bucketName = app.GetConfig().ShtplPostStreamingSetting.OutputBucket
			case bcnmafiacart.CartBrdTypeSscrp:
				bucketName = app.GetConfig().SubPostStreamingSetting.OutputBucket
			default:
				bucketName = app.GetConfig().GenPostStreamingSetting.OutputBucket
			}

			// 태그 가져오기
			tagsMap, err := s3Client.GetObjectTags(bucketName, objectKey)
			if err != nil {
				encNew.Loggingf("PostFilesInquiry --> awssdk.NewS3Client()", bcnmafiacommon.E001201193, bcnmafiacommon.E001201193Caus, bcnmafiacommon.E001201193Msg, err)
				return
			}

			{ // 구독게시물의 경우 파일상태코드가 변환완료 상태일 때, 조회한 url에서 파일명부분을 제외한 도메인+경로를 인자로하여 쿠키를 얻어냄
				// 구독게시물 여부 확인
				if sscrpBrdYN {
					// 덮어씌워져도 무관 - 왜냐면 같은 디렉토리에 첨부파일이 있기 때문. 디렉토리에 인가를 받을 것이기에...
					targetCookieData = v.PostApndFileOrgUrl
				}
			}

			// 영상이 정상 업로드 되었을 때만 값이 있으므로
			if tagsMap != nil {
				// "VideoWidth" 키가 맵에 있는지 확인하고 값이 nil이 아닌지 확인
				if videoWidthPtr, ok := tagsMap["VideoWdth"]; ok && videoWidthPtr != nil {
					// 역참조하여 실제 string 값을 가져오고, 이를 int64로 변환
					rPostFile.CttMetaData.CttOrgResolWdth, err = strconv.ParseInt(*videoWidthPtr, 10, 64)
					if err != nil {
						encNew.Loggingf("PostFilesInquiry --> awssdk.NewS3Client()", bcnmafiacommon.E001201195, bcnmafiacommon.E001201195Caus, bcnmafiacommon.E001201195Msg, err)
						return
					}
				} else {
					// "VideoWidth" 키가 맵에 없거나 값이 nil인 경우의 처리
					encNew.Loggingf("PostFilesInquiry --> tagsMap[\"VideoWidth\"]", bcnmafiacommon.E001201194, bcnmafiacommon.E001201194Caus, bcnmafiacommon.E001201194Msg)
				}
				// "VideoWidth" 키가 맵에 있는지 확인하고 값이 nil이 아닌지 확인
				if videoWidthPtr, ok := tagsMap["VideoHght"]; ok && videoWidthPtr != nil {
					// 역참조하여 실제 string 값을 가져오고, 이를 int64로 변환
					rPostFile.CttMetaData.CttOrgResolHght, err = strconv.ParseInt(*videoWidthPtr, 10, 64)
					if err != nil {
						encNew.Loggingf("PostFilesInquiry --> awssdk.NewS3Client()", bcnmafiacommon.E001201195, bcnmafiacommon.E001201195Caus, bcnmafiacommon.E001201195Msg, err)
						return
					}
				} else {
					// "VideoWidth" 키가 맵에 없거나 값이 nil인 경우의 처리
					encNew.Loggingf("PostFilesInquiry --> tagsMap[\"VideoHeight\"]", bcnmafiacommon.E001201194, bcnmafiacommon.E001201194Caus, bcnmafiacommon.E001201194Msg)
				}
				rPostFile.CttMetaData.CttOrgRllgDrct = 0
				rPostFile.CttMetaData.CttLenSec = ""
			}
		}
		rPostFile.CttMetaData.CttType = v.PostApndFileDvCd

		rPostFiles = append(rPostFiles, rPostFile)
	}

	{ // 쿠키생성
		if len(targetCookieData) > 0 {
			// 스트리밍경로에서 도메인+경로(게시번호까지)를 추출
			targetDivs := strings.Split(targetCookieData, bcnmafiacart.QueryStringDelimiter)
			targets := strings.Split(targetDivs[0], bcnmafiacart.UrlSegmentSeparator)
			// 쿠키요청할 데이터 생성
			parts := targets[:len(targets)-2]
			pathForCookie := path.Join(parts...)
			// 버킷검증
			domains := strings.Split(parts[2], bcnmafiacart.DotSeparator)
			// 버킷이 구독
			if IsSameString(domains[0], app.GetConfig().GenPostStreamingSetting.StreamingDomainName) {
				// 쿠키요청
				encNew.Loggingf("pathForCookie", pathForCookie)
				// 컨텍스트에 쿠키를 넣을 때는 규칙이 있어야 함. 게시물 번호가 유일할 것으로 보이므로 게시물번호를 키로 쿠키를 넣어주면 될 듯 함
			}
		}
	}

	{ // 유료구분코드 제공 기준 - 구독여부가 존재하는 경우
		if len(mmbPostSscrpYn) > 0 {
			// 구독중이라면
			if IsSameString(mmbPostSscrpYn, bcnmafiacart.FlagY) {
				// 구독
				postApndFileImgPyDvCd = string(bcnmafiacart.ImgSscrpY)
			} else {
				// 일반
				postApndFileImgPyDvCd = string(bcnmafiacart.ImgSscrpN)
			}
		} else {
			// 구독게시물인 경우 구독여부가 없으면 일반으로 설정
			if sscrpBrdYN {
				// 일반
				postApndFileImgPyDvCd = string(bcnmafiacart.ImgSscrpN)
			}
		}
		// 운영자는 구독게시판의 경우 구독여부와 관계 없이 구독
		if admnAuthYN && sscrpBrdYN {
			// 구독
			postApndFileImgPyDvCd = string(bcnmafiacart.ImgSscrpY)
		}
	}

	// 유료구분코드를 구독으로 제공하는 경우 그리고 구독게시판이 아닌 경우에만 원본 제공
	if !sscrpBrdYN {
		postApndFileOrgUrlYN = true
	} else {
		if IsSameString(postApndFileImgPyDvCd, string(bcnmafiacart.ImgSscrpY)) {
			postApndFileOrgUrlYN = true
		} else {
			postApndFileOrgUrlYN = false
		}
	}

	// 썸네일
	for i, v := range rPostFiles {
		// 이미지인 경우만 썸네일 처리
		if IsSameString(v.PostApndFileDvCd, bcnmafiacart.PostApndFileImg) {
			crdValid = db.Select(`img_thumn_seq	ApndFilePatIdx
							, file_logic_path       ApndFileUrl
							, file_nm               ApndFileNm`).
				Model(&dbmlPostFileThumn).
				Where(`cart_post_reg_id = ?`, pCartPostRegId).
				Where(`reg_seq = ?`, v.PostApndFileIdx).
				Where(`img_resol_cd = ?`, imgSizeMap)
			err = crdValid.Find(&postFileThumns).Error
			if err != nil {
				encNew.SetTag("PostFilesInquiry --> Find(&postFileThumns)").
					SetErrCode(bcnmafiacommon.E001701116, bcnmafiacommon.E001701116Caus, bcnmafiacommon.E001701116Msg).SetErr(err).Log()
				return
			}
			crdValid = nil

			postFileTmpThumns = make([]bmlmafiacart.PostApndFilePatListForPostInfoInq, len(postFileThumns))
			copy(postFileTmpThumns, postFileThumns)

			rPostFiles[i].PostApndFileImgPyDvCd = postApndFileImgPyDvCd
			rPostFiles[i].PostApndFilePatCnt = int64(len(postFileTmpThumns))
			if !postApndFileOrgUrlYN {
				rPostFiles[i].PostApndFileOrgUrl = ""
			}
			if len(postFileTmpThumns) < 1 {
				rPostFiles[i].PostApndFilePatList = make([]bmlmafiacart.PostApndFilePatListForPostInfoInq, 0)
			} else {
				rPostFiles[i].PostApndFilePatList = postFileTmpThumns
			}
		} else {
			rPostFiles[i].PostApndFilePatList = make([]bmlmafiacart.PostApndFilePatListForPostInfoInq, 0)
		}
	}

	if len(rPostFiles) == 0 {
		rPostFiles = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
	}

	return
}

// PostFilesInquiryForOpenCartPost 조회 권한 제한이 없는 통합 첨부파일 조회
func PostFilesInquiryForOpenCartPost(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, encNew *utility.ErrNCode,
	pCartPostRegId string, // 게시물등록아이디
	imgSizeMap bcnmafiacart.ImgApply, // 이미지 해상도 코드
	blkMmbYN bool, // 차단회원여부
) (rPostFiles []bmlmafiacart.PostFileForPostInfoInqV120) {
	var (
		dbmlPostFileThumn dbmlmafiacart.PostFileThumn

		postFileInfos     []bmlmafiacart.PostApndFilesForPostDetailInfoInq
		postFileThumns    []bmlmafiacart.PostApndFilePatListForPostInfoInq
		postFileTmpThumns []bmlmafiacart.PostApndFilePatListForPostInfoInq

		crdValid *gorm.DB
		err      error
	)

	// 차단회원의 글이면 첨부파일 조회 불가
	if IsSameString(strconv.FormatBool(blkMmbYN), bcnmafiacart.FlagY) {
		return
	}

	// 비공개 게시물이어도 첨부파일이 있어야 한다고 하여 수정
	// // 구독 게시물이고 비공개 비구독이면 종료
	// if sscrpBrdYN && (IsFalseString(mmbPostSscrpYn) || len(mmbPostSscrpYn) < 1) && !sscrpPostInqYN {
	//	rPostFiles = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
	//	return
	// }

	// 게시물 파일
	crdValid = db.Select(`pf.apnd_file_dv_cd				PostApndFileDvCd
							, if(pf.apnd_file_dv_cd = ?, ?, "")	PostApndFileImgResolCd
							, pf.post_file_st_cd				TrnfStCd
							, pf.err_cd							TrnfErrCd
							, pf.err_msg						TrnfErrMsg
							, pf.reg_seq            			PostApndFileIdx
							, pf.file_logic_path    			PostApndFileOrgUrl
							, pft.file_logic_path 				PostApndFileThumnUrl`,
		// 이미지인 경우
		bcnmafiacart.PostApndFileImg, imgSizeMap).
		Table(`(select * from post_file where cart_post_reg_id = ?) pf`, pCartPostRegId).
		Joins(`left join (select * from post_file_thumn where cart_post_reg_id = ? and img_resol_cd = ?) pft
					on pft.cart_post_reg_id = pf.cart_post_reg_id
						 and pf.reg_seq = pft.reg_seq`, pCartPostRegId,
			// 카르텔	게시물 수정시 정보조회의 첨부파일 썸네일 이미지 : ImgSize100
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeApndAtPostEditThumnbFile]))
	err = crdValid.Find(&postFileInfos).Error
	if err != nil {
		encNew.SetTag("PostFilesInquiry --> Find(&postFiles)").
			SetErrCode(bcnmafiacommon.E001201165, bcnmafiacommon.E001201165Caus, bcnmafiacommon.E001201165Msg).SetErr(err).Log()
		return
	}
	crdValid = nil

	_ = utility.RecastStruct(postFileInfos, &rPostFiles)

	// 썸네일
	for i, v := range rPostFiles {
		// 이미지인 경우만 썸네일 처리
		if IsSameString(v.PostApndFileDvCd, bcnmafiacart.PostApndFileImg) {
			crdValid = db.Select(`img_thumn_seq	ApndFilePatIdx
							, file_logic_path       ApndFileUrl
							, file_nm               ApndFileNm`).
				Model(&dbmlPostFileThumn).
				Where(`cart_post_reg_id = ?`, pCartPostRegId).
				Where(`reg_seq = ?`, v.PostApndFileIdx).
				Where(`img_resol_cd = ?`, imgSizeMap)
			err = crdValid.Find(&postFileThumns).Error
			if err != nil {
				encNew.SetTag("PostFilesInquiry --> Find(&postFileThumns)").
					SetErrCode(bcnmafiacommon.E001701116, bcnmafiacommon.E001701116Caus, bcnmafiacommon.E001701116Msg).SetErr(err).Log()
				return
			}
			crdValid = nil

			postFileTmpThumns = make([]bmlmafiacart.PostApndFilePatListForPostInfoInq, len(postFileThumns))
			copy(postFileTmpThumns, postFileThumns)

			rPostFiles[i].PostApndFileImgPyDvCd = ""
			rPostFiles[i].PostApndFilePatCnt = int64(len(postFileTmpThumns))
		}
		if len(postFileTmpThumns) < 1 {
			rPostFiles[i].PostApndFilePatList = make([]bmlmafiacart.PostApndFilePatListForPostInfoInq, 0)
		} else {
			rPostFiles[i].PostApndFilePatList = postFileTmpThumns
		}
	}

	if len(rPostFiles) == 0 {
		rPostFiles = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
	}

	return
}

// PostInquiry 게시물 조회 통합
// Description : encNew가 nil 이면 오류 발생함에 유의. 함수파라미터의 게시판번호로 해당 게시판의 유형에 맞춰 처리됨.
// pBrdTypCd : 호출하는 API가 어떤 게시판 종류인지의 코드
func PostInquiry(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, encNew *utility.ErrNCode, pBrdTypCd string, pRequest bmlmafiacart.PostInfoInqReq, imgSizeMap bcnmafiacart.ImgApply) (
	post bmlmafiacart.PostInfoForPostInfoInqV120,
	postFiles []bmlmafiacart.PostFileForPostInfoInqV120,
	sympties []bmlmafiacart.SymptyForPostInfoInq,
	coments []bmlmafiacart.ComentForPostInfoInq,
	postSscrpPlans []bmlmafiassc.PostSscrpPlanList4SscrpPostInfoInqReply,
	votInfo bmlmafiacart.VotInfoForPostInfoInq,
	vots []bmlmafiacart.VotItemForPostInfoInq) {
	var (
		myDbmlCart                 dbmlmafiacart.Cart
		myDbmlCartBrd              dbmlmafiacart.CartBrd
		myDbmlCartBrdAuthInfo      dbmlmafiacart.CartBrdAuthInfo
		myDbmlMmbNtryCartInfo      dbmlmafiacart.MmbNtryCartInfo
		myDbmlMmbNtryCartAdminInfo dbmlmafiacart.MmbNtryCartAdminInfo
		myDbmlCartMmbGrd           dbmlmafiacart.CartMmbGrd
		myDbmlSscrpPlan            dbmlmafiassc.SscrpPlan
		myDbmlMmbSscrpPlan         dbmlmafiassc.MmbSscrpPlan

		postComent dbmlmafiacart.PostComent

		mmbSscrpPlan dbmlmafiassc.MmbSscrpPlan

		srvrTime, votEndDtm time.Time
		enc                 *utility.ErrNCode
		err                 error
		preValid            *gorm.DB
		crdValid, sscrpQ    *gorm.DB
		mspQ, mmspQ, pspQ   *gorm.DB
		subQFrom            *gorm.DB
		subQParent          *gorm.DB
		subQChild           *gorm.DB
		votPtcnPpleCnt      int64 = 0 // 투표참여수
	)

	// 회원여부 및 카르텔 가입여부를 확인하고 카르텔, 카르텔 가입정보, 카르텔 운영자정보, 권한 그룹을 조회한 후 구독 게시물 조회 권한을 확인
	getCartNBrdNEntryNonCheckAuth(db, pMmbInfo, encNew, pRequest.CartNo, pRequest.BrdNo,
		&myDbmlCart, &myDbmlMmbNtryCartInfo, &myDbmlCartBrd, &myDbmlMmbNtryCartAdminInfo, &myDbmlCartMmbGrd, &myDbmlCartBrdAuthInfo, &myDbmlSscrpPlan, &myDbmlMmbSscrpPlan)
	if encNew.ErrCode() != nil {
		return
	}

	// 호출된 API의 게시판 종류(pBrdTypCd)가 요청의 게시판 종류와 다를 때 오류 처리
	IsThisBoard(bcnmafiacart.BrdTypes(pBrdTypCd), myDbmlCartBrd.BrdTypCd, encNew)
	if encNew.ErrCode() != nil {
		return
	}

	// 비공개 게시판인 경우
	if IsFalseString(myDbmlCartBrd.RlseYn) {
		// 카르텔 맴버가 아니라면
		if !isJoinedCart(myDbmlMmbNtryCartInfo.CartNtryStCd) {
			// 비공개 게시판은 맴버만 볼 수 있으므로 오류
			encNew.SetTag("PostInquiry --> !isJoinedCart(myDbmlMmbNtryCartInfo.CartNtryStCd)").
				SetErrCode(bcnmafiacommon.E001201119, bcnmafiacommon.E001201119Caus, bcnmafiacommon.E001201119Msg).
				SetErr(err).
				Logs(myDbmlMmbNtryCartInfo, myDbmlCartBrd)
			return
		} else {
			// TODO 구독여부 체크는 InqPostInfo() 함수에서 함

			// 게시물에 대한 회원의 권한 체크
			checkPostAuth(bcnmafiacart.AuthTyInq, pMmbInfo, &myDbmlCartBrdAuthInfo, enc)
			utility.EncConverter(enc, encNew)
			if encNew.ErrCode() != nil {
				return
			}
		}
	}

	crdValid = db.
		Select(`cp.cart_post_reg_id											CartPostRegId
						, cp.post_st_cd 											CartPostStCd
						, cb.brd_no 												BrdNo
						, cb.brd_typ_cd 											BrdTypCd
						, cp.bltn_no 												BltnNo
						, prtscp.bltn_no 											PrtsPostNo
						, cp.post_lvl 												PostLvl
						, cp.post_rps_ctgr_cd 										CtgrCd
						, cp.srt_seq 												SrtSeq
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
						, mymps.sympty_icon_cd	 									SymptyIconCd
						, mps.sympaty_count	 										SymptyCnt
						, cp.regdt 												Regdt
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
		// 이제 '변환중' 상태도 조회되어야 하므로 상태체크하지 않음
		Table(`(select * from cart_post where bltn_no = ?) cp`, pRequest.BltnNo).
		// 게시판 상태 : 사용중, 공개/비공개 확인
		// TODO 공개 비공개 여부에서 오류가 있을 수 있음. 확인 필요.
		Joins(`inner join (select * from cart_brd where brd_no = ? and brd_st_cd = ? and rlse_yn like ?) cb
					on cb.cart_brd_reg_id = cp.cart_brd_reg_id`,
			pRequest.BrdNo, bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(myDbmlCartBrd.RlseYn, "")).
		// 부모게시물
		Joins(`left join cart_post prtscp
					on prtscp.cart_post_reg_id = cp.prts_cart_post_reg_id`).
		// 카르텔 상태 운영중
		Joins(`inner join (select * from cart where cart_no = ? and cart_st_cd = ?) c
					on c.cart_reg_id = cb.cart_reg_id`, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 공감수
		Joins(`left join (select count(*) sympaty_count, cp.cart_post_reg_id
								from mmb_post_sympty mps
									inner join (select * from cart_post where bltn_no = ?) cp
										on cp.cart_post_reg_id = mps.cart_post_reg_id) mps
					on mps.cart_post_reg_id = cp.cart_post_reg_id`, pRequest.BltnNo).
		// 나의공감
		Joins(`left join (select * from mmb_post_sympty where mmb_reg_id = ?) mymps
					on mymps.cart_post_reg_id = cp.cart_post_reg_id`, pMmbInfo.MmbRegId).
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
		// 프로필이미지
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mpi
                		on mpi.mmb_reg_id = mmb_info.mmb_reg_id`,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList])).
		// 게시물투표
		Joins(`left join post_vot
					on pv.cart_post_reg_id = cp.cart_post_reg_id`)
	preValid = crdValid.Find(&post)
	err = preValid.Error
	if err != nil {
		encNew.SetTag("PostInquiry --> Find(&post)").
			SetErrCode(bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg).SetErr(err)
		return
	}
	// 게시물이 조회가 안되었다면 플랜 또는 권한이 없음
	if preValid.RowsAffected < 1 {
		// 게시물의 게시판, 카르텔이 올바른지 확인하기 위해 게시물/게시판/카르텔 번호를 조회
		type cartNBrdBPostNo struct {
			CartNo, BrdNo, BltnNo string
		}
		var cartNBrdBPost cartNBrdBPostNo
		crdValid = db.Select(`c.cart_no	CartNo
									, cb.brd_no BrdNo
									, cp.bltn_no BltnNo`).
			Table(`(select * from cart_post where bltn_no = ?) cp`, pRequest.BltnNo).
			Joins(`inner join cart_brd cb
						on cb.cart_brd_reg_id = cp.cart_brd_reg_id`).
			Joins(`inner join cart c
						on c.cart_reg_id = cb.cart_reg_id`)
		crdValid = crdValid.Find(&cartNBrdBPost)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("PostInquiry --> Find(&cartNBrdBPost)").
				SetErrCode(bcnmafiacommon.E001201188, bcnmafiacommon.E001201188Caus, bcnmafiacommon.E001201188Msg).
				SetErr(err).
				Logs("cartNBrdBPost", cartNBrdBPost)
			return
		}
		if crdValid.RowsAffected < 1 {
			encNew.SetTag("PostInquiry --> Find(&cartNBrdBPost)").
				SetErrCode(bcnmafiacommon.E001201189, bcnmafiacommon.E001201189Caus, bcnmafiacommon.E001201189Msg).
				Logs("cartNBrdBPost", cartNBrdBPost)
			return
		}
		crdValid = nil
		if !IsSameString(pRequest.CartNo, cartNBrdBPost.CartNo) {
			encNew.SetTag("PostInquiry --> Find(&cartNBrdBPost)").
				SetErrCode(bcnmafiacommon.E001201190, bcnmafiacommon.E001201190Caus, bcnmafiacommon.E001201190Msg).
				Logs("cartNBrdBPost", cartNBrdBPost)
			return
		}
		if !IsSameString(pRequest.CartNo, cartNBrdBPost.CartNo) {
			encNew.SetTag("PostInquiry --> Find(&cartNBrdBPost)").
				SetErrCode(bcnmafiacommon.E001201191, bcnmafiacommon.E001201191Caus, bcnmafiacommon.E001201191Msg).
				Logs("cartNBrdBPost", cartNBrdBPost)
			return
		}

		// 구독게시판인지 여부 확인 후 구독플랜 구매유도
		if IsSameString(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp) &&
			IsFalseString(myDbmlCartBrd.RlseYn) {
			encNew.SetTag("PostInquiry --> Find(&post) IsSame(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp) && IsFalseString(myDbmlCartBrd.RlseYn)").
				SetErrCode(bcnmafiacommon.E001701109, bcnmafiacommon.E001701109Caus, bcnmafiacommon.E001701109Msg).Log()
			return
		} else {
			// 구독게시판이 아니라면 권한 문제임
			encNew.SetTag("PostInquiry --> Find(&post) else").
				SetErrCode(bcnmafiacommon.E001201021, bcnmafiacommon.E001201021Caus, bcnmafiacommon.E001201021Msg).Log()
			return
		}
	}
	preValid = nil
	// 권한 체크 - 맴버인 경우
	if len(myDbmlMmbNtryCartInfo.MmbRegId) > 0 {
		// 요청자의 카르텔 가입상태 참여중
		crdValid = crdValid.Joins(`inner join (select * from mmb_ntry_cart_info where mmb_reg_id = ? and cart_ntry_st_cd = ?) mnci
					on mnci.cart_reg_id = c.cart_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.CartNtryStJoined).
			// 요청자의 게시판 읽기 권한
			Joins(`inner join (select * from cart_brd_auth_info where inq = ?) cbai
					on cbai.cart_brd_reg_id = cb.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY)
		// 구독 게시판인 경우 구독 확인
		if IsSameString(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp) {

			// 회원구독플랜목록
			mmspQ = db.Where(`mmb_reg_id = ?`, pMmbInfo.MmbRegId).
				// 구독상태 : 구독중
				Where(`mmb_sscrp_st_cd = ?`, bcnmafiacart.SscrpStSubscribing).
				// 구독 시작 및 종료일 이내
				Where(`date_format(strdt, ?) < date_format(now(), ?)
					and
					date_format(enddt, ?) > date_format(now(), ?)`,
					bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat).
				Model(&mmbSscrpPlan)

			// 회원구독플랜정보목록
			mspQ = db.Select(`sp.cart_reg_id
					   , sp.sscrp_plan_reg_id
					   , msp.mmb_reg_id
					   , sp.sscrp_plan_no
					   , sp.sscrp_plan_nm
					   , sp.sscrp_plan_lvl
					   , sp.sscrp_plan_st_cd
					   , msp.mmb_sscrp_st_cd
					   , msp.strdt
					   , msp.enddt`).
				Table(`(?) msp`, mmspQ).
				// 구독 플랜
				Joins(`inner join (select * from sscrp_plan where sscrp_plan_st_cd = ?) sp
                          on msp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id`,
					// 판매중
					bcnmafiacart.SscrpPlanStSale)

			// 게시물플랜
			pspQ = db.Select(`sp.cart_reg_id
                          , sp.sscrp_plan_reg_id
                          , psp.cart_post_reg_id
                          , sp.sscrp_plan_no
                          , sp.sscrp_plan_nm
                          , sp.sscrp_plan_lvl
                          , sp.sscrp_plan_st_cd`).
				Table(`post_sscrp_plan psp`).
				Joins(`inner join (select * from sscrp_plan where sscrp_plan_st_cd = ?) sp
                                         on psp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id`,
					// 판매중
					bcnmafiacart.SscrpPlanStSale)

			// 게시물의 하위플랜을 포함하는 멤버플랜
			sscrpQ = db.Select(`msp.cart_reg_id
						, msp.sscrp_plan_reg_id
						, psp.cart_post_reg_id
						, msp.mmb_reg_id
						, msp.sscrp_plan_no
						, msp.sscrp_plan_nm
						, msp.sscrp_plan_lvl
						, msp.sscrp_plan_st_cd
						, msp.mmb_sscrp_st_cd
						, msp.strdt
						, msp.enddt
						`).
				Table(`(?) msp`, mspQ).
				// 플랜 레벨 하위 포함
				Joins(`inner join (?) psp
                    on psp.cart_reg_id = msp.cart_reg_id
                        and msp.sscrp_plan_lvl <= psp.sscrp_plan_lvl`, pspQ)
			// 게시물 구독 플랜 : 게시물 번호
			crdValid = crdValid.
				Select(`cp.cart_post_reg_id									CartPostRegId
						, cp.post_st_cd 											CartPostStCd
						, cb.brd_no 												BrdNo
						, cb.brd_typ_cd 											BrdTypCd
						, cp.bltn_no 												BltnNo
						, prtscp.bltn_no 											PrtsPostNo
						, cp.post_lvl 												PostLvl
						, cp.post_rps_ctgr_cd 										CtgrCd
						, cp.srt_seq 												SrtSeq
						, cp.title	 												PostTitle
						, mb.blk_mmb_reg_id
						, if(isnull(nullif(mb.blk_mmb_reg_id, '')), ?, ?)                         	   BlkMmbYn
					 , mb.blkfrddt                                                          				BlockDate
						-- 게시자가 요청자의 차단회원인지 확인
						, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
							-- 차단회원의 게시물이 아니면
							,
								-- 구독게시판 여부 확인
								if(cb.brd_typ_cd != ?
									-- 구독게시판이 아니면 컨첸츠 조회
									, cp.ctt
									-- 구독게시판이면
									,
										-- 구독게시글 내용 공개여부 확인
										if(cp.sscrp_post_inq_yn = ?
											-- 내용 공개이면 구독중이던 아니던 내용 공개
											, cp.ctt
											-- 내용 공개 아니면
											,
												-- 요청자가 운영자, 개설자 인지 여부 확인
												if(cbai.admn_auth_yn = ?
													-- 운영, 개설자면 컨텐츠 조회
													, cp.ctt
													-- 운영, 개설자가 아니면 
													,
														-- 플랜 구독자여부 확인
														if(isnull(pp.sscrp_plan_reg_id)
															-- 플랜구독자가 아니면 구독멘트
															, ?
															-- 플랜구독자면 컨텐츠 조회
															, cp.ctt
														)
												)
										)
								)
							-- 차단회원이면 차단된 게시물 안내
							,?
						)                                                                                   PostCtt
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
						, cbai.admn_auth_yn																	AdminAuthYn
						, if(cb.brd_typ_cd != ?, '', if(cbai.admn_auth_yn = ?, ?, if(isnull(pp.sscrp_plan_reg_id), ?, ?))) MmbPostSscrpYn
						, pp.sscrp_plan_no                           SscrpPlanNo
						, pp.sscrp_plan_nm                           SscrpPlanNm
						, pp.sscrp_plan_lvl                          SscrpPlanLvl
						, pp.sscrp_plan_st_cd                        SscrpPlanStCd
						, pp.mmb_sscrp_st_cd                         MmbSscrpStCd
						, pp.strdt                                   MmbSscrpStrdt
						, pp.enddt                                   MmbSscrpEnddt
						`,
					bcnmafiacart.FlagN, bcnmafiacart.FlagY,
					// 구독게시판
					bcnmafiacart.CartBrdTypeSscrp,
					// 구독게시글 내용 공개
					bcnmafiacart.FlagY,
					// 요청자가 운영자, 개설자 인지 여부
					bcnmafiacart.FlagY,
					// 플랜구독자가 아니면 구독멘트
					bcnmafiacart.SscrpPostNeedJoinPlan,
					// 차단된 게시물 안내
					bcnmafiacart.BlkPost,
					// 회원투표상태코드 : 투표전
					bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYet,
					bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYetNm,
					// 투표상태 : 종료
					bcnmafiacart.VotEnded, bcnmafiacart.VotEndedNm,
					// 차단회원
					bcnmafiacart.FlagN, bcnmafiacart.FlagY,
					// 구독게시판이 아니면 항상 빈값
					bcnmafiacart.CartBrdTypeSscrp,
					// 게시판이 관리권한이 있다면 개설자 또는 운영자임.
					bcnmafiacart.FlagY, bcnmafiacart.FlagY, bcnmafiacart.FlagN, bcnmafiacart.FlagY,
				).Joins(`inner join (select * from post_sscrp_plan where cart_post_reg_id = (select cart_post_reg_id from cart_post where bltn_no = ?)) psp
					 			on psp.cart_post_reg_id = cp.cart_post_reg_id`, pRequest.BltnNo).
				// 게시물에 대한 나의 구독
				Joins(`left join (?) pp
					on pp.cart_reg_id = c.cart_reg_id
						and pp.cart_post_reg_id = cp.cart_post_reg_id`, sscrpQ)
		}
		crdValid = crdValid.Find(&post)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("PostInquiry --> Find(&post)").
				SetErrCode(bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg).SetErr(err)
			return
		}
		// 게시물이 조회가 안되었다면 플랜 또는 권한이 없음
		if crdValid.RowsAffected < 1 {
			// 구독게시판인지 여부 확인 후 구독플랜 구매유도
			if IsSameString(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp) &&
				IsFalseString(myDbmlCartBrd.RlseYn) {
				encNew.SetTag("PostInquiry --> Find(&post) IsSame(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp) && IsFalseString(myDbmlCartBrd.RlseYn)").
					SetErrCode(bcnmafiacommon.E001701109, bcnmafiacommon.E001701109Caus, bcnmafiacommon.E001701109Msg).Log()
				return
			} else {
				// 구독게시판이 아니라면 권한 문제임
				encNew.SetTag("PostInquiry --> Find(&post) else").
					SetErrCode(bcnmafiacommon.E001201021, bcnmafiacommon.E001201021Caus, bcnmafiacommon.E001201021Msg).Log()
				return
			}
		}
		crdValid = nil
	}

	// // 게시물 상태에 따른 오류 처리
	// enc = getErrorMsgForCartPostStV110(pMmbInfo, post.CartPostRegId, post.CartPostStCd)
	// utility.EncConverter(enc, encNew)
	// if encNew.ErrCode() != nil {
	//	return
	// }
	// 차단회원의 게시물은 조회 불가
	if IsTrueString(post.BlkMmbYn) {
		encNew.SetTag("PostInquiry --> IsTrueString(post.BlkMmbYn)").
			SetErrCode(bcnmafiacommon.E001201112, bcnmafiacommon.E001201112Caus, bcnmafiacommon.E001201112Msg).Log()
		return
	}

	// 게시물 첨부파일목록
	// ApndFileUrl : 구독게시물이 아닌 첨부파일인 경우에만 값이 있음.
	// 구독이미지는 조합에 의해 'SSC-02-006	구독 게시글 첨부파일 다운로드' API 를 통해 이미지를 조회함.
	// 이미지는 이미지 크기에 따라 분할 될 수 있음
	if IsTrueString(post.FileApndYn) {
		postFiles = PostFilesInquiry(db, pMmbInfo, encNew,
			post.CartPostRegId,             // 게시물등록아이디
			imgSizeMap,                     // 이미지 해상도 코드
			IsTrueString(post.BlkMmbYn),    // 차단회원여부
			post.BrdTypCd,                  // 게시판구분코드
			IsTrueString(post.BdyRlseYn),   // 게시물 내용 공개 여부 - 미구현
			IsTrueString(post.AdminAuthYn), // 운영자 여부
			post.MmbPostSscrpYn,            // 구독 여부. 비어 있는 경우 카르텔 미가입자 또는 일반 게시물
		)
	}

	if len(postFiles) < 1 || postFiles == nil {
		postFiles = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
	}

	if IsTrueString(post.VotYn) {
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
			return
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
			return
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
					return
				}
				if crdValid.RowsAffected < 1 {
					encNew.SetTag("PostInquiry --> Updates(&postVot) crdValid.RowsAffected < 1").
						SetErrCode(bcnmafiacommon.E001201147, bcnmafiacommon.E001201147Caus, bcnmafiacommon.E001201147Msg).
						Logs(postVot)
					return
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
		return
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
			return
		}
	}

	if len(coments) < 1 || coments == nil {
		coments = make([]bmlmafiacart.ComentForPostInfoInq, 0)
	}

	// 구독 게시물의 플랜 조회
	if strings.Compare(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp) == 0 {
		crdValid = db.Select(`sp.sscrp_plan_no SscrpPlanNo`).
			Table(`(select * from cart_post where cart_post_reg_id = ? and post_st_cd = ?) cp`, post.CartPostRegId, bcnmafiacart.CartPosting).
			Joins(`inner join (select * from post_sscrp_plan where cart_post_reg_id = ?) psp
						on cp.cart_post_reg_id = psp.cart_post_reg_id`, post.CartPostRegId).
			Joins(`inner join (select * from sscrp_plan where cart_reg_id = ?) sp
						on sp.sscrp_plan_reg_id = psp.sscrp_plan_reg_id`, myDbmlCart.CartRegId).
			Find(&postSscrpPlans)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("PostInquiry --> Find(&postSscrpPlans)").
				SetErrCode(bcnmafiacommon.E001701101, bcnmafiacommon.E001701101Caus, bcnmafiacommon.E001701101Msg).SetErr(err)
			return
		}
		if crdValid.RowsAffected < 1 {
			encNew.SetTag("PostInquiry --> Find(&postSscrpPlans) crdValid.RowsAffected < 1").
				SetErrCode(bcnmafiacommon.E001701102, bcnmafiacommon.E001701102Caus, bcnmafiacommon.E001701102Msg).Logs("post.CartPostStCd", post.CartPostStCd)
			return
		}
		crdValid = nil

		if len(postSscrpPlans) < 1 || postSscrpPlans == nil {
			postSscrpPlans = make([]bmlmafiassc.PostSscrpPlanList4SscrpPostInfoInqReply, 0)
		}
	}

	return
}

// PostInquiry4Pub 공개 게시물 조회 통합
// Description : encNew가 nil 이면 오류 발생함에 유의. 함수파라미터의 게시판번호로 해당 게시판의 유형에 맞춰 처리됨.
// pBrdTypCd : 호출하는 API가 어떤 게시판 종류인지의 코드
func PostInquiry4Pub(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, encNew *utility.ErrNCode, pBrdTypCd string, pRequest bmlmafiacart.PostInfoInqReq, imgSizeMap bcnmafiacart.ImgApply) (
	post bmlmafiacart.PostInfoForPostInfoInqV120,
	postFiles []bmlmafiacart.PostFileForPostInfoInqV120,
	sympties []bmlmafiacart.SymptyForPostInfoInq,
	coments []bmlmafiacart.ComentForPostInfoInq,
	postSscrpPlans []bmlmafiassc.PostSscrpPlanList4SscrpPostInfoInqReply,
	votInfo bmlmafiacart.VotInfoForPostInfoInq,
	vots []bmlmafiacart.VotItemForPostInfoInq) {
	var (
		myDbmlCart    dbmlmafiacart.Cart
		myDbmlCartBrd dbmlmafiacart.CartBrd
		//myDbmlCartBrdAuthInfo      dbmlmafiacart.CartBrdAuthInfo
		//myDbmlMmbNtryCartInfo      dbmlmafiacart.MmbNtryCartInfo
		//myDbmlMmbNtryCartAdminInfo dbmlmafiacart.MmbNtryCartAdminInfo
		//myDbmlCartMmbGrd           dbmlmafiacart.CartMmbGrd
		//myDbmlSscrpPlan            dbmlmafiassc.SscrpPlan
		//myDbmlMmbSscrpPlan         dbmlmafiassc.MmbSscrpPlan

		//postComent dbmlmafiacart.PostComent

		//mmbSscrpPlan dbmlmafiassc.MmbSscrpPlan

		srvrTime, votEndDtm time.Time
		enc                 *utility.ErrNCode
		err                 error
		preValid            *gorm.DB
		crdValid            *gorm.DB
		votPtcnPpleCnt      int64 = 0 // 투표참여수
	)

	// 회원여부 및 카르텔 가입여부를 확인하고 카르텔, 카르텔 가입정보, 카르텔 운영자정보, 권한 그룹을 조회한 후 구독 게시물 조회 권한을 확인
	myDbmlCart, myDbmlCartBrd, enc = getCartNBrd4Pub(db, *pMmbInfo, pRequest.CartNo, pRequest.BrdNo)
	if enc != nil {
		return
	}

	// 호출된 API의 게시판 종류(pBrdTypCd)가 요청의 게시판 종류와 다를 때 오류 처리
	IsThisBoard(bcnmafiacart.BrdTypes(pBrdTypCd), myDbmlCartBrd.BrdTypCd, encNew)
	if encNew.ErrCode() != nil {
		return
	}

	// 비공개 게시판인 경우
	if IsFalseString(myDbmlCartBrd.RlseYn) {
		encNew.SetTag("PostInquiry --> !isJoinedCart(myDbmlMmbNtryCartInfo.CartNtryStCd)").
			SetErrCode(bcnmafiacommon.E001201119, bcnmafiacommon.E001201119Caus, bcnmafiacommon.E001201119Msg).
			SetErr(err).
			Logs(myDbmlCartBrd)
		return
	}

	crdValid = db.
		Select(`cp.cart_post_reg_id											CartPostRegId
						, cp.post_st_cd 											CartPostStCd
						, cb.brd_no 												BrdNo
						, cb.brd_typ_cd 											BrdTypCd
						, cp.bltn_no 												BltnNo
						, prtscp.bltn_no 											PrtsPostNo
						, cp.post_lvl 												PostLvl
						, cp.post_rps_ctgr_cd 										CtgrCd
						, cp.srt_seq 												SrtSeq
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
						, mymps.sympty_icon_cd	 									SymptyIconCd
						, mps.sympaty_count	 										SymptyCnt
						, cp.regdt 												Regdt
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
		// 이제 '변환중' 상태도 조회되어야 하므로 상태체크하지 않음
		Table(`(select * from cart_post where bltn_no = ?) cp`, pRequest.BltnNo).
		// 게시판 상태 : 사용중, 공개/비공개 확인
		// TODO 공개 비공개 여부에서 오류가 있을 수 있음. 확인 필요.
		Joins(`inner join (select * from cart_brd where brd_no = ? and brd_st_cd = ? and rlse_yn like ?) cb
					on cb.cart_brd_reg_id = cp.cart_brd_reg_id`,
			pRequest.BrdNo, bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(myDbmlCartBrd.RlseYn, "")).
		// 부모게시물
		Joins(`left join cart_post prtscp
					on prtscp.cart_post_reg_id = cp.prts_cart_post_reg_id`).
		// 카르텔 상태 운영중
		Joins(`inner join (select * from cart where cart_no = ? and cart_st_cd = ?) c
					on c.cart_reg_id = cb.cart_reg_id`, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 공감수
		Joins(`left join (select count(*) sympaty_count, cp.cart_post_reg_id
								from mmb_post_sympty mps
									inner join (select * from cart_post where bltn_no = ?) cp
										on cp.cart_post_reg_id = mps.cart_post_reg_id) mps
					on mps.cart_post_reg_id = cp.cart_post_reg_id`, pRequest.BltnNo).
		// 나의공감
		Joins(`left join (select * from mmb_post_sympty where mmb_reg_id = ?) mymps
					on mymps.cart_post_reg_id = cp.cart_post_reg_id`, pMmbInfo.MmbRegId).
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
		// 프로필이미지
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mpi
                		on mpi.mmb_reg_id = mmb_info.mmb_reg_id`,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList])).
		// 게시물투표
		Joins(`left join post_vot
					on pv.cart_post_reg_id = cp.cart_post_reg_id`)
	preValid = crdValid.Find(&post)
	err = preValid.Error
	if err != nil {
		encNew.SetTag("PostInquiry --> Find(&post)").
			SetErrCode(bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg).SetErr(err)
		return
	}
	// 게시물이 조회가 안되었다면 플랜 또는 권한이 없음
	if preValid.RowsAffected < 1 {
		// 게시물의 게시판, 카르텔이 올바른지 확인하기 위해 게시물/게시판/카르텔 번호를 조회
		type cartNBrdBPostNo struct {
			CartNo, BrdNo, BltnNo string
		}
		var cartNBrdBPost cartNBrdBPostNo
		crdValid = db.Select(`c.cart_no	CartNo
									, cb.brd_no BrdNo
									, cp.bltn_no BltnNo`).
			Table(`(select * from cart_post where bltn_no = ?) cp`, pRequest.BltnNo).
			Joins(`inner join cart_brd cb
						on cb.cart_brd_reg_id = cp.cart_brd_reg_id`).
			Joins(`inner join cart c
						on c.cart_reg_id = cb.cart_reg_id`)
		crdValid = crdValid.Find(&cartNBrdBPost)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("PostInquiry --> Find(&cartNBrdBPost)").
				SetErrCode(bcnmafiacommon.E001201188, bcnmafiacommon.E001201188Caus, bcnmafiacommon.E001201188Msg).
				SetErr(err).
				Logs("cartNBrdBPost", cartNBrdBPost)
			return
		}
		if crdValid.RowsAffected < 1 {
			encNew.SetTag("PostInquiry --> Find(&cartNBrdBPost)").
				SetErrCode(bcnmafiacommon.E001201189, bcnmafiacommon.E001201189Caus, bcnmafiacommon.E001201189Msg).
				Logs("cartNBrdBPost", cartNBrdBPost)
			return
		}
		crdValid = nil
		if !IsSameString(pRequest.CartNo, cartNBrdBPost.CartNo) {
			encNew.SetTag("PostInquiry --> Find(&cartNBrdBPost)").
				SetErrCode(bcnmafiacommon.E001201190, bcnmafiacommon.E001201190Caus, bcnmafiacommon.E001201190Msg).
				Logs("cartNBrdBPost", cartNBrdBPost)
			return
		}
		if !IsSameString(pRequest.CartNo, cartNBrdBPost.CartNo) {
			encNew.SetTag("PostInquiry --> Find(&cartNBrdBPost)").
				SetErrCode(bcnmafiacommon.E001201191, bcnmafiacommon.E001201191Caus, bcnmafiacommon.E001201191Msg).
				Logs("cartNBrdBPost", cartNBrdBPost)
			return
		}

		// 구독게시판인지 여부 확인 후 구독플랜 구매유도
		if IsSameString(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp) &&
			IsFalseString(myDbmlCartBrd.RlseYn) {
			encNew.SetTag("PostInquiry --> Find(&post) IsSame(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp) && IsFalseString(myDbmlCartBrd.RlseYn)").
				SetErrCode(bcnmafiacommon.E001701109, bcnmafiacommon.E001701109Caus, bcnmafiacommon.E001701109Msg).Log()
			return
		} else {
			// 구독게시판이 아니라면 권한 문제임
			encNew.SetTag("PostInquiry --> Find(&post) else").
				SetErrCode(bcnmafiacommon.E001201021, bcnmafiacommon.E001201021Caus, bcnmafiacommon.E001201021Msg).Log()
			return
		}
	}
	preValid = nil

	// // 게시물 상태에 따른 오류 처리
	// enc = getErrorMsgForCartPostStV110(pMmbInfo, post.CartPostRegId, post.CartPostStCd)
	// utility.EncConverter(enc, encNew)
	// if encNew.ErrCode() != nil {
	//	return
	// }

	// 게시물 첨부파일목록
	// ApndFileUrl : 구독게시물이 아닌 첨부파일인 경우에만 값이 있음.
	// 구독이미지는 조합에 의해 'SSC-02-006	구독 게시글 첨부파일 다운로드' API 를 통해 이미지를 조회함.
	// 이미지는 이미지 크기에 따라 분할 될 수 있음
	if IsTrueString(post.FileApndYn) {
		postFiles = PostFilesInquiryForOpenCartPost(db, pMmbInfo, encNew,
			post.CartPostRegId,          // 게시물등록아이디
			imgSizeMap,                  // 이미지 해상도 코드
			IsTrueString(post.BlkMmbYn), // 차단회원여부
		)
	}

	if len(postFiles) < 1 || postFiles == nil {
		postFiles = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
	}

	if IsTrueString(post.VotYn) {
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
			return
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
			return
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
					return
				}
				if crdValid.RowsAffected < 1 {
					encNew.SetTag("PostInquiry --> Updates(&postVot) crdValid.RowsAffected < 1").
						SetErrCode(bcnmafiacommon.E001201147, bcnmafiacommon.E001201147Caus, bcnmafiacommon.E001201147Msg).
						Logs(postVot)
					return
				}
				crdValid = nil
			}
		}
	}

	if len(vots) < 1 || vots == nil {
		vots = make([]bmlmafiacart.VotItemForPostInfoInq, 0)
	}

	post.VotPtcnPpleCnt = votPtcnPpleCnt // 투표참여인원수

	//// 공감목록 조회
	//err = db.Select(`mmb_info.mmb_no 				SymptyMmbNo
	//					, mpi.file_logic_path 				SymptyMmbProfNftCrdImgUrl
	//					, mmb_post_sympty.sympty_icon_cd 	SymptyIconCd
	//					`).
	//	Table(`(select * from mmb_post_sympty where cart_post_reg_id = ?) mmb_post_sympty`, post.CartPostRegId). // 게시물등록아이디
	//	Joins(`inner join mmb_info
	//				on mmb_info.mmb_reg_id = mmb_post_sympty.mmb_reg_id`).
	//	Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mpi
	//            		on mpi.mmb_reg_id = mmb_info.mmb_reg_id`,
	//		string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostSympaty])).
	//	Order(`mmb_post_sympty.regdt desc`).
	//	Scan(&sympties).Error
	//if err != nil {
	//	encNew.SetTag("PostInquiry --> Scan(&sympties)").
	//		SetErrCode(bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg).SetErr(err)
	//	return
	//}

	if len(sympties) < 1 || sympties == nil {
		sympties = make([]bmlmafiacart.SymptyForPostInfoInq, 0)
	}

	//if post.ComentTotCnt > 0 {
	//	subQFrom = db.Select(`post_coment.coment_no      ComentNo
	//                 , post_coment.coment_reg_id
	//                 , post_coment.prts_coment_reg_id
	//                 , pc.coment_no               				UprComentNo
	//                 , mmb_info.mmb_no            				ComentMmbNo
	//                 , mmb_info.mmb_st_cd          				ComentMmbStCd
	//                 , mmb_info.nick              				ComentMmbNick
	//                 , post_coment.coment_lvl     				ComentLvl
	//                 , mpi.file_logic_path 				ComentMmbProfNftCrdImgUrl
	//                 , if(post_coment.del_yn = 'Y' or !isnull(nullif(mb.blk_mmb_reg_id, '')), '', post_coment.coment)         Coment
	//                 , if(post_coment.del_yn = 'Y' or !isnull(nullif(mb.blk_mmb_reg_id, '')), '', post_coment.coment_img_url) ComentImgUrl
	//				 , post_coment.del_yn 		  				ComentDelYn
	//				 , if(isnull(nullif(mb.blk_mmb_reg_id, '')), 'N', 'Y') BlkMmbYn
	//                 , post_coment.regdt          				Regdt
	//				 `).
	//		Model(&postComent).
	//		Joins(`left join post_coment pc
	//					on pc.coment_reg_id = post_coment.prts_coment_reg_id`).
	//		Joins(`inner join (select * from cart_post where bltn_no = ?) cp
	//					on cp.cart_post_reg_id = post_coment.cart_post_reg_id`, pRequest.BltnNo).
	//		Joins(`inner join (select * from cart_brd where brd_no = ?) cb
	//					on cb.cart_brd_reg_id = cp.cart_brd_reg_id`, pRequest.BrdNo).
	//		Joins(`inner join (select * from cart where cart_no = ?) c
	//					on c.cart_reg_id = cb.cart_reg_id`, pRequest.CartNo).
	//		Joins(`inner join mmb_info
	//					on mmb_info.mmb_reg_id = post_coment.mmb_reg_id`).
	//		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mb
	//     				on mb.blk_mmb_reg_id = mmb_info.mmb_reg_id`, pMmbInfo.MmbRegId).
	//		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mpi
	//            		on mpi.mmb_reg_id = mmb_info.mmb_reg_id`,
	//			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostComent]))
	//
	//	subQParent = db.Select(`a.ComentNo
	//           , a.coment_reg_id
	//           , a.prts_coment_reg_id
	//           , a.UprComentNo
	//           , a.ComentMmbNo
	//           , a.ComentMmbStCd
	//           , a.ComentMmbNick
	//           , a.ComentLvl
	//           , a.ComentMmbProfNftCrdImgUrl
	//           , a.Coment
	//           , a.ComentImgUrl
	//		   , a.ComentDelYn
	//           , a.BlkMmbYn
	//           , a.Regdt
	//           , ROW_NUMBER() OVER (PARTITION BY a.ComentLvl ORDER BY a.Regdt asc) AS ordstr`).
	//		Table(`(?) a`, subQFrom).
	//		Where(`a.ComentLvl = ?`, bcnmafiacart.TopCommentLevel)
	//
	//	subQChild = db.Select(`p.ComentNo
	//           , p.coment_reg_id
	//           , p.prts_coment_reg_id
	//           , p.UprComentNo
	//           , p.ComentMmbNo
	//           , p.ComentMmbStCd
	//           , p.ComentMmbNick
	//           , p.ComentLvl
	//           , p.ComentMmbProfNftCrdImgUrl
	//           , p.Coment
	//           , p.ComentImgUrl
	//		   , p.ComentDelYn
	//           , p.BlkMmbYn
	//           , p.Regdt
	//           , c.ordstr`).
	//		Table(`cte c`).
	//		Joins(`inner join (?) p on c.coment_reg_id = p.prts_coment_reg_id`, subQFrom)
	//
	//	err = db.Scopes(utility.MblePaginate(1, 10, `ordstr, ComentLvl, Regdt`)).
	//		Raw(`with recursive cte (ComentNo
	//				, coment_reg_id
	//				, prts_coment_reg_id
	//				, UprComentNo
	//				, ComentMmbNo
	//				, ComentMmbStCd
	//				, ComentMmbNick
	//				, ComentLvl
	//				, ComentMmbProfNftCrdImgUrl
	//				, Coment
	//				, ComentImgUrl
	//				, ComentDelYn
	//				, BlkMmbYn
	//				, Regdt
	//				, ordstr
	//			) as (
	//				(?) union all (?)
	//			) select * from cte order by ordstr, ComentLvl, Regdt`, subQParent, subQChild).
	//		Scan(&coments).Error
	//	if err != nil {
	//		encNew.SetTag("PostInquiry --> Scan(&coments)").
	//			SetErrCode(bcnmafiacommon.E001201065, bcnmafiacommon.E001201065Caus, bcnmafiacommon.E001201065Msg).SetErr(err)
	//		return
	//	}
	//}

	if len(coments) < 1 || coments == nil {
		coments = make([]bmlmafiacart.ComentForPostInfoInq, 0)
	}

	// 구독 게시물의 플랜 조회
	if strings.Compare(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp) == 0 {
		crdValid = db.Select(`sp.sscrp_plan_no SscrpPlanNo`).
			Table(`(select * from cart_post where cart_post_reg_id = ? and post_st_cd = ?) cp`, post.CartPostRegId, bcnmafiacart.CartPosting).
			Joins(`inner join (select * from post_sscrp_plan where cart_post_reg_id = ?) psp
						on cp.cart_post_reg_id = psp.cart_post_reg_id`, post.CartPostRegId).
			Joins(`inner join (select * from sscrp_plan where cart_reg_id = ?) sp
						on sp.sscrp_plan_reg_id = psp.sscrp_plan_reg_id`, myDbmlCart.CartRegId).
			Find(&postSscrpPlans)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("PostInquiry --> Find(&postSscrpPlans)").
				SetErrCode(bcnmafiacommon.E001701101, bcnmafiacommon.E001701101Caus, bcnmafiacommon.E001701101Msg).SetErr(err)
			return
		}
		if crdValid.RowsAffected < 1 {
			encNew.SetTag("PostInquiry --> Find(&postSscrpPlans) crdValid.RowsAffected < 1").
				SetErrCode(bcnmafiacommon.E001701102, bcnmafiacommon.E001701102Caus, bcnmafiacommon.E001701102Msg).Logs("post.CartPostStCd", post.CartPostStCd)
			return
		}
		crdValid = nil

		if len(postSscrpPlans) < 1 || postSscrpPlans == nil {
			postSscrpPlans = make([]bmlmafiassc.PostSscrpPlanList4SscrpPostInfoInqReply, 0)
		}
	}

	return
}

// SscrpPostInfoInq : "SSC-02-001	구독 게시물 정보 조회"
// @Summary :
// @Description :
func SscrpPostInfoInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiassc.SscrpPostInfoInqReq) (
	reply bmlmafiassc.SscrpPostInfoInqReply, yn bool, errCd string, errMsg string) {

	var (
		post           bmlmafiacart.PostInfoForPostInfoInqV120
		postFiles      []bmlmafiacart.PostFileForPostInfoInqV120
		sympties       []bmlmafiacart.SymptyForPostInfoInq
		coments        []bmlmafiacart.ComentForPostInfoInq
		postSscrpPlans []bmlmafiassc.PostSscrpPlanList4SscrpPostInfoInqReply
		votInfo        bmlmafiacart.VotInfoForPostInfoInq
		vots           []bmlmafiacart.VotItemForPostInfoInq

		req bmlmafiacart.PostInfoInqReq

		encNew *utility.ErrNCode
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	_ = utility.RecastStruct(pRequest, &req)

	// 비회원 - 게시판 공개여부에 의해 조회 가능여부 판단 - 조회 가능하다면 본문/댓글 공개여부에 따라 내용 처리
	// 회원 - 운영자 - 원본보기 가능
	// 회원 - 일반 - 구독자 원본 가능
	// 회원 - 일반 - 비구독자는 비회원과 동일
	post, postFiles, sympties, coments, postSscrpPlans, votInfo, vots = PostInquiry(db, pMmbInfo, encNew, bcnmafiacart.CartBrdTypeSscrp, req, ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeApndAtPostDetailFile])
	// encNew.Logging("InqPostInfo()", postFiles, sympties, coments, postSscrpPlans, votInfo, vots)
	encNew.Logging("InqPostInfo()", votInfo, vots)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// postInfo.BrdNo = post.BrdNo                                     //게시판번호
	// postInfo.BrdTypCd = post.BrdTypCd                               //게시판유형코드
	// postInfo.BltnNo = post.BltnNo                                   //게시번호
	// postInfo.PostCtt = post.PostCtt                                 //게시물내용
	// postInfo.PostMmbNo = post.PostMmbNo                             //게시물회원번호
	// postInfo.PostMmbStCd = post.PostMmbStCd                         //게시물회원상태코드
	// postInfo.PostMmbProfNftCrdImgUrl = post.PostMmbProfNftCrdImgUrl //게시물회원프로필NFT카드이미지URL
	// postInfo.PostMmbNick = post.PostMmbNick                         //게시물회원닉네임
	// postInfo.PostRegdt = post.PostRegdt                             //게시물등록일
	// postInfo.FileApndYn = post.FileApndYn                           //파일첨부여부
	// postInfo.PostListVotInfo = bmlmafiacart.PostListVotInfo{
	//	VotYn:      post.VotYn,      //투표여부
	//	MmbVotStCd: post.MmbVotStCd, // 회원투표상태코드
	//	MmbVotStNm: post.MmbVotStNm, // 회원투표상태명
	//	VotStCd:    post.VotStCd,    // 투표상태코드
	//	VotStNm:    post.VotStNm,    // 투표상태명
	// }
	// postInfo.FileTotCnt = post.FileTotCnt     //파일총수
	// postInfo.ComentTotCnt = post.ComentTotCnt //댓글총수
	// postInfo.ComentWrtgYn = post.ComentWrtgYn //댓글작성여부

	_ = utility.RecastStruct(post, &reply)
	reply.PostFileList = postFiles
	reply.SymptyList = sympties
	reply.ComentList = coments
	reply.PostSscrpPlanList = postSscrpPlans

	return reply, true, "", ""
}

// MakeThumbnailPostFileImgParam
type MakeThumbnailPostFileImgParam struct {
	DestBucketName       string                // 목적지 버킷명
	DestDomainUriNPath   string                // 목적지의 파일명을 제외한 도메인 및 경로
	DestDomainUriNDBPath string                // 목적지의 파일명을 제외한 도메인 및 경로 - 구독/일반
	DestDir              string                // 목적지의 디렉토리
	DestPathNFile        string                // 목적지의 경로+파일
	DestFullUrl          string                // 목적지의 전체 경로
	Resolution           bcnmafiacart.ImgResol // 이미지의 해상도
	TargetUrlElement     UrlElement
}

// MakeResizeThumbnailPostFileImg 게시물 첨부파일 이미지의 썸네일 생성. 리사이즈만 함.
func (pParam MakeThumbnailPostFileImgParam) MakeResizeThumbnailPostFileImg(postFileThumn *dbmlmafiacart.PostFileThumn) (imgConvertReply utility.ImgConvertReply, err error) {
	var (
		imgConvertRequest utility.ImgConvertRequest
	)

	imgConvertRequest.TargetBckNm = pParam.TargetUrlElement.BucketName
	imgConvertRequest.TargetUrl = pParam.TargetUrlElement.FullUrl
	imgConvertRequest.TargetPathNFile = pParam.TargetUrlElement.PathNFile
	imgConvertRequest.DestBckNm = pParam.DestBucketName
	imgConvertRequest.DestPathNFile = pParam.DestPathNFile
	imgConvertRequest.ImgResolWidth = MapResolWidthNHeight[pParam.Resolution].Width
	imgConvertRequest.ImgResolHeight = MapResolWidthNHeight[pParam.Resolution].Height
	imgConvertRequest.BlurSigma = bcnmafiacart.BlurSigmaSscrpPostFileImage
	imgConvertRequest.SliceHeight = imgConvertRequest.ImgResolHeight
	imgConvertReply, err = utility.ImgResize(imgConvertRequest)
	if err != nil {
		return
	}

	postFileThumn.FileSz = imgConvertReply.ImgSize
	postFileThumn.ImgResolCd = string(pParam.Resolution)
	postFileThumn.FileLogicPath = pParam.DestDomainUriNPath + "/" + pParam.TargetUrlElement.FilenameExt

	return
}

// MakeSliceResizedThumbnailPostFileImg 게시물 첨부파일 이미지 > 리사이즈 > 슬라이스
func (pParam MakeThumbnailPostFileImgParam) MakeSliceResizedThumbnailPostFileImg(imgConvertReply utility.ImgConvertReply, postFileBaseThumn *dbmlmafiacart.PostFileThumn, postFileThumns *[]dbmlmafiacart.PostFileThumn) (
	imgConvertReplys []utility.ImgConvertReply, err error) {

	var (
		postFileThumn dbmlmafiacart.PostFileThumn
		output        *s3.GetObjectOutput
		imgConvert    utility.ImgConvertReply
		imgs          []image.Image
	)

	// 슬라이스 - 이미지 세로가 일치하거나 작아서 슬라이스가 필요 없는 경우도 이미지 1장을 반환함
	imgs = utility.SliceImg(imgConvertReply.Img, MapResolWidthNHeight[pParam.Resolution].Height)

	for i, v := range imgs {
		postFileThumn.InitPostFileThumn()
		utility.RecastStruct(postFileBaseThumn, &postFileThumn)

		// 슬라이스 파일명은 슬라이스 파일명 규칙에 의해 "_"+ImgThumnSeq 로 변경됨.
		postFileThumn.ImgThumnSeq = int64(i) + 1
		// 파일명 = 파일이름_썸네일시퀀스.확장자
		postFileThumn.FileNm = pParam.TargetUrlElement.FileName + "_" + strconv.FormatInt(postFileThumn.ImgThumnSeq, 10) + pParam.TargetUrlElement.Ext
		postFileThumn.ImgResolCd = string(pParam.Resolution)
		// 파일의 전체경로
		postFileThumn.FileLogicPath = pParam.DestDomainUriNDBPath + "/" + postFileThumn.FileNm

		// 이미지를 경로에 파일로 저장 - 파일명이 시퀀스가 붙어 변경되었으므로 변경된 경로로 파일을 저장
		err = utility.S3SaveImageObject(pParam.DestBucketName, path.Join(pParam.DestDir, postFileThumn.FileNm), v, imgConvertReply.ContentType)
		if err != nil {
			return
		}

		// 저장된 파일의 헤더 가져오기
		output, err = utility.S3GetObject(pParam.DestBucketName, path.Join(pParam.DestDir, postFileThumn.FileNm))
		if err != nil {
			return
		}

		postFileThumn.FileSz = *output.ContentLength

		imgConvert.Img = v
		imgConvert.ContentType = output.ContentType
		imgConvert.ImgSize = postFileThumn.FileSz
		imgConvert.ImgSeq = imgConvertReply.ImgSeq
		imgConvertReplys = append(imgConvertReplys, imgConvert)

		*postFileThumns = append(*postFileThumns, postFileThumn)
	}

	return
}

// MakeBlurResizedThumbnailPostFileImg 게시물 첨부파일 이미지 > 리사이즈 > 플러
func (pParam MakeThumbnailPostFileImgParam) MakeBlurResizedThumbnailPostFileImg(imgConvertReply utility.ImgConvertReply, postFileBaseThumn *dbmlmafiacart.PostFileThumn, postFileThumn *dbmlmafiacart.PostFileThumn) (
	bluredImgConvertReply utility.ImgConvertReply, err error) {

	var (
		output *s3.GetObjectOutput
	)

	bluredImgConvertReply.Img = utility.BlurImage(imgConvertReply.Img, bcnmafiacart.BlurSigmaSscrpPostFileImage)

	err = utility.S3SaveImageObject(pParam.DestBucketName, path.Join(pParam.DestDir, pParam.TargetUrlElement.FilenameExt), bluredImgConvertReply.Img, imgConvertReply.ContentType)
	if err != nil {
		return
	}

	// 저장된 파일의 헤더 가져오기
	output, err = utility.S3GetObject(pParam.DestBucketName, path.Join(pParam.DestDir, postFileThumn.FileNm))
	if err != nil {
		return
	}

	postFileThumn.InitPostFileThumn()
	utility.RecastStruct(postFileBaseThumn, &postFileThumn)
	postFileThumn.FileSz = *output.ContentLength
	postFileThumn.ImgResolCd = string(pParam.Resolution)
	postFileThumn.FileLogicPath = pParam.DestDomainUriNPath + "/" + postFileThumn.FileNm
	postFileThumn.ImgThumnSeq = 1

	bluredImgConvertReply.ImgSeq = imgConvertReply.ImgSeq
	bluredImgConvertReply.ImgSize = *output.ContentLength
	bluredImgConvertReply.ContentType = output.ContentType

	return
}

// MakeSliceBluredResizedThumbnailPostFileImg 게시물 첨부파일 이미지 > 리사이즈 > 플러 > 슬라이스
func (pParam MakeThumbnailPostFileImgParam) MakeSliceBluredResizedThumbnailPostFileImg(imgConvertReply utility.ImgConvertReply, postFileBaseThumn *dbmlmafiacart.PostFileThumn, postFileThumns []dbmlmafiacart.PostFileThumn) (
	imgConvertReplys []utility.ImgConvertReply, err error) {

	var (
		postFileThumn dbmlmafiacart.PostFileThumn
		output        *s3.GetObjectOutput
		imgs          []image.Image
	)

	imgs = utility.SliceImg(imgConvertReply.Img, MapResolWidthNHeight[pParam.Resolution].Height)

	for i, v := range imgs {
		postFileThumn.InitPostFileThumn()
		utility.RecastStruct(postFileBaseThumn, &postFileThumn)

		err = utility.S3SaveImageObject(pParam.DestBucketName, path.Join(pParam.DestDomainUriNPath, pParam.TargetUrlElement.FilenameExt), v, imgConvertReply.ContentType)
		if err != nil {
			return
		}

		// 저장된 파일의 헤더 가져오기
		output, err = utility.S3GetObject(pParam.DestBucketName, path.Join(pParam.DestDomainUriNPath, pParam.TargetUrlElement.FilenameExt))

		postFileThumn.FileSz = *output.ContentLength
		postFileThumn.ImgResolCd = string(pParam.Resolution)
		postFileThumn.FileLogicPath = pParam.DestDomainUriNPath
		postFileThumn.ImgThumnSeq = int64(i) + 1

		postFileThumns = append(postFileThumns, postFileThumn)
	}

	return
}

// DeletePostTempFile 게시물을 등록/수정 후 임시파일을 삭제
func DeletePostTempFile(s3Info *utility.S3Info, postFiles []bmlmafiacart.PostFileForPostRegV120) (err error) {
	var (
		postFileUrls []string
	)

	for _, v := range postFiles {
		postFileUrls = append(postFileUrls, v.PostFileUrl)
	}

	_, err = s3Info.DeleteObjects(postFileUrls)
	return
}

// PostRegistration 게시물 등록 통합
// Description : encNew가 nil 이면 오류 발생함에 유의. 함수파라미터에 게시판 유형에 따라 처리됨.
//
//	pBrdTypCd는 호출한 API 가 어떤 종류의 게시판인지임.
func PostRegistration(tx *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, encNew *utility.ErrNCode, pBrdTypCd string, s3Info *utility.S3Info,
	pRequest bmlmafiassc.PostRegistrationReq) (reply bmlmafiassc.PostRegistrationReply) {

	// 개설자, 운영자 확인 및 각종 처리에 필요한 정보 조회
	var (
		myDbmlCart                 dbmlmafiacart.Cart
		myDbmlCartBrd              dbmlmafiacart.CartBrd
		myDbmlCartBrdAuthInfo      dbmlmafiacart.CartBrdAuthInfo
		myDbmlMmbNtryCartInfo      dbmlmafiacart.MmbNtryCartInfo
		myDbmlMmbNtryCartAdminInfo dbmlmafiacart.MmbNtryCartAdminInfo
		myDbmlCartMmbGrd           dbmlmafiacart.CartMmbGrd
		myDbmlSscrpPlan            dbmlmafiassc.SscrpPlan
		myDbmlMmbSscrpPlan         dbmlmafiassc.MmbSscrpPlan

		cartPost           dbmlmafiacart.CartPost
		ntryCart           dbmlmafiacart.MmbNtryCartInfo
		sscrpPlan          dbmlmafiassc.SscrpPlan
		postSscrpPlans     []dbmlmafiassc.SscrpPlan
		dbmlPostSscrpPlan  dbmlmafiassc.PostSscrpPlan
		dbmlPostSscrpPlans []dbmlmafiassc.PostSscrpPlan

		// 게시물 처리 완료 후 가장 최후에 aws 에서 삭제할 파일 경로 목록
		deleteAWSTmpFiles []UrlElement

		existsPlan, existsVot, existsFile bool

		srvrTime time.Time
		err      error
		crdValid *gorm.DB
	)

	pRequest.FileApndYn = strings.ToUpper(pRequest.FileApndYn)
	pRequest.BdyRlseYn = strings.ToUpper(pRequest.BdyRlseYn)
	pRequest.ComentRlseYn = strings.ToUpper(pRequest.ComentRlseYn)
	pRequest.VotYn = strings.ToUpper(pRequest.VotYn)
	pRequest.ComentWrtgYn = strings.ToUpper(pRequest.ComentWrtgYn)

	// 요청정보 검사
	if !IsValidYNWithEmpty(pRequest.FileApndYn) ||
		!IsValidYNWithEmpty(pRequest.BdyRlseYn) ||
		!IsValidYNWithEmpty(pRequest.ComentRlseYn) ||
		!IsValidYNWithEmpty(pRequest.VotYn) ||
		!IsValidYNWithEmpty(pRequest.ComentWrtgYn) {
		encNew.SetTag("SscrpPostReg --> pRequest.FileApndYn").
			SetErrCode(bcnmafiacommon.E000499996, bcnmafiacommon.E000499996Caus, bcnmafiacommon.E000499996Msg).
			Logs("pRequest.FileApndYn", pRequest.FileApndYn).
			Logs("pRequest.BdyRlseYn", pRequest.BdyRlseYn).
			Logs("pRequest.ComentRlseYn", pRequest.ComentRlseYn).
			Logs("pRequest.ComentRlseYn", pRequest.VotYn).
			Logs("pRequest.ComentRlseYn", pRequest.ComentWrtgYn)
		return
	}

	// 회원여부 및 카르텔 가입여부를 확인하고 카르텔, 카르텔 가입정보, 카르텔 운영자정보, 권한 그룹을 조회한 후 구독 게시물 조회 권한을 확인
	getCartNBrdNEntryCheckPostAuth(tx, pMmbInfo, encNew, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyReg,
		&myDbmlCart, &myDbmlMmbNtryCartInfo, &myDbmlCartBrd, &myDbmlMmbNtryCartAdminInfo, &myDbmlCartMmbGrd, &myDbmlCartBrdAuthInfo, &myDbmlSscrpPlan, &myDbmlMmbSscrpPlan)
	if encNew.ErrCode() != nil {
		return
	}

	// 호출된 API의 게시판 종류(pBrdTypCd)가 요청의 게시판 종류와 다를 때 오류 처리
	IsThisBoard(bcnmafiacart.BrdTypes(pBrdTypCd), myDbmlCartBrd.BrdTypCd, encNew)
	if encNew.ErrCode() != nil {
		return
	}

	// 비회원이고 공개되지 않은 게시판이라면 오류메시지 반환
	if !isJoinedCart(myDbmlMmbNtryCartInfo.CartNtryStCd) && IsFalseString(myDbmlCartBrd.RlseYn) {
		encNew.SetTag("PostRegistration --> !isJoinedCart(myDbmlMmbNtryCartInfo.CartNtryStCd) && IsFalseString(myDbmlCartBrd.RlseYn)").
			SetErrCode(bcnmafiacommon.E001201119, bcnmafiacommon.E001201119Caus, bcnmafiacommon.E001201119Msg).
			SetErr(err).
			Logs(myDbmlMmbNtryCartInfo, myDbmlCartBrd)
		return
	}

	// 첨부파일 유무
	existsFile = IsTrueString(pRequest.FileApndYn)
	// 플랜 유무
	existsPlan = IsSameString(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp)
	// 투표 유무
	existsVot = IsTrueString(pRequest.VotYn) && !IsSameString(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp)

	// 첨부파일 누락
	if existsFile {
		if len(pRequest.PostFileList) < 1 {
			encNew.SetTag("PostRegistration --> len(pRequest.PostFileList) < 1").
				SetErrCode(bcnmafiacommon.E000499997, bcnmafiacommon.E000499997Caus, bcnmafiacommon.E000499997Msg).
				Logs("pRequest.FileApndYn", pRequest.FileApndYn).
				Logs("pRequest.PostFileList", pRequest.PostFileList)
			return
		}
	}

	// 투표 누락
	if existsVot {
		if len(pRequest.VotInfo.VotEnddt) < 1 || len(pRequest.VotInfo.VotTypCd) < 1 || len(pRequest.VotList) < 1 {
			encNew.SetTag("PostRegistration --> len(pRequest.VotInfo.VotEnddt) < 1 || len(pRequest.VotInfo.VotTypCd) < 1 || len(pRequest.VotList) < 1").
				SetErrCode(bcnmafiacommon.E000499997, bcnmafiacommon.E000499997Caus, bcnmafiacommon.E000499997Msg).
				Logs("pRequest.FileApndYn", pRequest.FileApndYn).
				Logs("pRequest.PostFileList", pRequest.PostFileList)
			return
		}
	}

	// 플랜 누락
	if existsPlan {

		// 플랜이 있는 경우 게시물의 플랜목록이 없다면 오류
		if len(pRequest.PostSscrpPlanList) < 1 {
			encNew.SetTag("PostRegistration --> len(pRequest.PostSscrpPlanList) < 1").
				SetErrCode(bcnmafiacommon.E000499997, bcnmafiacommon.E000499997Caus, bcnmafiacommon.E000499997Msg).
				Logs("pRequest.PostSscrpPlanList", pRequest.PostSscrpPlanList)
			return
		}

		// 플랜 조회
		for _, v := range pRequest.PostSscrpPlanList {
			sscrpPlan.SscrpPlanNo = v.SscrpPlanNo
			postSscrpPlans = append(postSscrpPlans, sscrpPlan)
		}
		// 요청에 해당하는 카르텔 플랜조회
		crdValid = tx.Find(&postSscrpPlans, postSscrpPlans)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("PostRegistration --> Find(&postSscrpPlans, postSscrpPlans)").
				SetErrCode(bcnmafiacommon.E001701101, bcnmafiacommon.E001701101Caus, bcnmafiacommon.E001701101Msg).
				SetErr(err).
				Logs("sscrpPlan", sscrpPlan).
				Logs("postSscrpPlans", postSscrpPlans)
			return
		}
		if crdValid.RowsAffected < 1 {
			encNew.SetTag("PostRegistration --> Find(&postSscrpPlans, postSscrpPlans) crdValid.RowsAffected < 1").
				SetErrCode(bcnmafiacommon.E001701102, bcnmafiacommon.E001701102Caus, bcnmafiacommon.E001701102Msg).
				SetErr(err).
				Logs("sscrpPlan", sscrpPlan).
				Logs("postSscrpPlans", postSscrpPlans)
			return
		}
		crdValid = nil
		// encNew.Logging("PostRegistration --> Find(&postSscrpPlans, postSscrpPlans)", pRequest.PostSscrpPlanList, postSscrpPlans)
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(tx)

	// -- 게시물 등록
	cartPost.CartPostRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdPost, bcnmafiacart.SuffixRegIdPost)
	cartPost.CartBrdRegId = myDbmlCartBrd.CartBrdRegId
	cartPost.PrtsCartPostRegId = ""
	cartPost.PostLvl = 0
	cartPost.MmbRegId = pMmbInfo.MmbRegId
	cartPost.BltnNo = utility.MakeBizNumber(bcnmafiacart.PrefixString, bcnmafiacart.SuffixNumber)
	// 공지사항인 경우만 제목이 있음
	if strings.Compare(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeNoticemttrs) == 0 {
		cartPost.Title = sql.NullString{String: pRequest.PostTitle, Valid: true}
	} else {
		cartPost.Title = sql.NullString{}
	}
	cartPost.Ctt = pRequest.PostCtt
	cartPost.PostStCd = bcnmafiacart.CartPosting
	cartPost.FileApndYn = pRequest.FileApndYn
	// 구독 게시물은 투표가 없음
	if strings.Compare(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp) != 0 {
		cartPost.VotYn = pRequest.VotYn
	}
	cartPost.FileTotCnt = sql.NullInt64{Int64: int64(len(pRequest.PostFileList)), Valid: true}
	cartPost.ComentTotCnt = 0
	cartPost.Regdt = srvrTime
	cartPost.Regr = pMmbInfo.MmbRegId
	cartPost.ComentWrtgYn = bcnmafiacart.FlagY // UI상 댓글작성여부를 받는 순단이 없으므로 기본적으로 Y로 할당. 단 공지사항은 댓글작성여부를 받으므로 공지사항 등록 API에서 댓글여부를 저장해야 함.
	cartPost.SscrpPostInqYn = pRequest.BdyRlseYn
	cartPost.SscrpComentInqYn = pRequest.ComentRlseYn
	crdValid = tx.Create(&cartPost)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("PostRegistration --> Create(&cartPost)").
			SetErrCode(bcnmafiacommon.E001201082, bcnmafiacommon.E001201082Caus, bcnmafiacommon.E001201082Msg).
			SetErr(err).
			Logs(cartPost)
		return
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("PostRegistration --> Create(&cartPost) crdValid.RowsAffected < 1").
			SetErrCode(bcnmafiacommon.E001201083, bcnmafiacommon.E001201083Caus, bcnmafiacommon.E001201083Msg).
			Logs(cartPost)
		return
	}
	crdValid = nil

	// -- 첨부파일 처리
	if existsFile {
		// postFile 테이블에는 이미지를 포함한 첨부파일의 원본이 저장됨
		// PostFileThumn 테이블에는 이미지의 썸네일만 저장됨
		var (
			postFile          dbmlmafiacart.PostFile
			postFiles         []dbmlmafiacart.PostFile
			postFileThumn     dbmlmafiacart.PostFileThumn
			postFileBaseThumn dbmlmafiacart.PostFileThumn
			postFileThumns    []dbmlmafiacart.PostFileThumn

			reqPostFile bmlmafiacart.PostFileForPostChgV120
			param       postFileProcessParam

			// filename    string
			// ext         string
			filenameExt  string
			destUriNPath string // 데이터베이스를 위한 최종 저장될 경로 - 원본
			destFullUrl  string // 데이터베이스를 위한 최종 저장될 경로 - 원본
			existComCd   bool
		)

		// 요청 파일목록 기준으로 파일 및 데이터베이스 처리
		for _, v := range pRequest.PostFileList {
			reqPostFile.Init()
			reqPostFile.PostApndFileDvCd = v.PostApndFileDvCd
			reqPostFile.PostApndFileIdx = v.PostApndFileIdx
			reqPostFile.PostFileUrl = v.PostFileUrl

			// 첨부파일구분코드 검사
			existComCd, err = ExistComCd(tx, bcnmafiacart.CdGrpIdPostApndFileDv, v.PostApndFileDvCd)
			if !existComCd {
				encNew.SetTag("PostRegistration --> !existComCd").
					SetErrCode(bcnmafiacommon.E001201996, bcnmafiacommon.E001201996Caus+err.Error(), bcnmafiacommon.E001201996Msg).
					SetErr(err)
				return
			}

			param.Init()
			param.S3Info = s3Info
			param.SrvrTime = srvrTime
			param.CartNo = myDbmlCart.CartNo
			param.BrdNo = myDbmlCartBrd.BrdNo
			param.BrdTypCd = myDbmlCartBrd.BrdTypCd
			param.BltnNo = cartPost.BltnNo
			param.CartPostRegId = cartPost.CartPostRegId
			param.MmbRegId = pMmbInfo.MmbRegId
			param.ReqPostFile = reqPostFile
			param.TargetUrlElement = GetSplitFileUrl(v.PostFileUrl)

			// 썸네일 디비모델 공통
			postFileBaseThumn.InitPostFileThumn()
			postFileBaseThumn.CartPostRegId = param.CartPostRegId
			postFileBaseThumn.RegSeq = param.ReqPostFile.PostApndFileIdx
			// 이미지를 슬라이스 하지 않기 때문에 항상 0임
			postFileBaseThumn.ApndFileDvCd = param.ReqPostFile.PostApndFileDvCd
			postFileBaseThumn.FileNm = param.TargetUrlElement.FilenameExt
			postFileBaseThumn.Regdt = param.SrvrTime
			postFileBaseThumn.Regr = param.MmbRegId

			// 구독게시물 여부에 따른 분기
			// 데이터베이스에 저장할 데이터도 함께 생성해 냄
			if existsPlan {
				// 구독게시물의 버킷
				param.DestBucketName = app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketSscrpFile]
				param.DestDomainUri = utility.MakeBucketDomainUri(param.DestBucketName, app.GetConfig().AwsBucketInfoAwsRegion)

				// 원본 파일처리 - 파일을 가공
				destUriNPath, destFullUrl, filenameExt = param.CopyOriginalSscrpPostFile(encNew)
				if encNew.ErrCode() != nil {
					return
				}

				// 썸네일 처리
				if IsSameString(v.PostApndFileDvCd, bcnmafiacart.PostApndFileImg) {
					// 구독썸네일
					param.CreateThumbnailsSscrpPostFile(encNew, &postFileThumns)
					if encNew.ErrCode() != nil {
						return
					}
				}
			} else {
				// 일반게시물의 버킷
				param.DestBucketName = app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile]
				param.DestDomainUri = utility.MakeBucketDomainUri(param.DestBucketName, app.GetConfig().AwsBucketInfoAwsRegion)

				// 비구독 일반 게시물의 첨부파일 처리
				// 원본 파일처리
				destUriNPath, destFullUrl, filenameExt = param.CopyOriginalPostFile(encNew)
				if encNew.ErrCode() != nil {
					return
				}

				// 썸네일 처리
				if IsSameString(v.PostApndFileDvCd, bcnmafiacart.PostApndFileImg) {
					param.CreateThumbnailsPostFile(encNew, &postFileThumns)
					if encNew.ErrCode() != nil {
						return
					}
				}
			}

			encNew.Loggingf("PostRegistration", "destUriNPath", destUriNPath, "destFullUrl", destFullUrl, "filenameExt", filenameExt)

			// 이미지 썸네일에도 원본 저장
			if IsSameString(v.PostApndFileDvCd, bcnmafiacart.PostApndFileImg) {
				postFileThumn = postFileBaseThumn
				// 파일을 제외한 경로가 저장됨. 그래서 파일명과 조합하여 사용해야 함
				// 구독게시물의 경우는 이미지유료구분코드가 뒤에 더 추가되어야 함. 그래서 파일명과 분리된 것임
				postFileThumn.FileLogicPath = destFullUrl
				// 데이터베이스에 logic 경로가 full 경로라고 하여 프론트에서 조합해서 다운로드 요청하였을 때 파일명우 두번 들어가지 않도록 파일명을 제거함
				// postFileThumn.FileLogicPath = destUriNPath
				postFileThumn.FileNm = filenameExt
				postFileThumn.ImgThumnSeq = 1
				postFileThumn.ImgResolCd = string(bcnmafiacart.ImgResolSize1)
				postFileThumns = append(postFileThumns, postFileThumn)
			}

			// 임시디렉토리의 대상 파일을 삭제는 게시물 등록 가장 마지막에 실행
			// pParam.S3Info.DeleteObject(pParam.TargetUrlElement.PathNFile)

			// 게시물 첨부파일 정보
			postFile.InitPostFile()
			postFile.CartPostRegId = cartPost.CartPostRegId
			postFile.RegSeq = v.PostApndFileIdx
			postFile.ApndFileDvCd = v.PostApndFileDvCd
			// 기존 게시물의 호환성 문제로 전체경로를 그대로 저장
			// 구독의 경우는 이미지유료구분코드가 원본인 구독 으로 이미 경로에 포함되어 있음
			postFile.FileLogicPath = destFullUrl
			// 동영상 스트리밍 변환을 위해 상태값 초기화
			if IsSameString(v.PostApndFileDvCd, bcnmafiacart.PostApndFileVideo) {
				postFile.PostFileStCd = string(bcnmafiacart.PostFileStReq)
			}
			postFile.FileNm = filenameExt
			postFile.Regdt = srvrTime
			postFile.Regr = pMmbInfo.MmbRegId
			postFiles = append(postFiles, postFile)

			// 임시디렉토리의 파일 삭제
			// 대상 파일을 삭제 - 삭제 오류는 별도의 처리 하지 않음
			deleteAWSTmpFiles = append(deleteAWSTmpFiles, param.TargetUrlElement)
		}

		// 게시물 첨부파일 등록
		crdValid = tx.Create(&postFiles)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("PostRegistration --> Create(&postFile)").
				SetErrCode(bcnmafiacommon.E001201082, bcnmafiacommon.E001201082Caus, bcnmafiacommon.E001201082Msg).
				SetErr(err).
				Logs(postFile)
			return
		}
		if crdValid.RowsAffected < int64(len(postFiles)) {
			encNew.SetTag("PostRegistration --> Create(&postFile) crdValid.RowsAffected < int64(len(postFiles))").
				SetErrCode(bcnmafiacommon.E001201083, bcnmafiacommon.E001201083Caus, bcnmafiacommon.E001201083Msg).
				Logs(postFile).
				Logs("게시물 등록시 첨부파일 등록 실패")
			return
		}
		crdValid = nil

		// 썸네일 데이터 처리
		if len(postFileThumns) > 0 {
			// 썸네일 테이블에 저장
			crdValid = tx.Create(&postFileThumns)
			err = crdValid.Error
			if err != nil {
				encNew.SetTag("PostRegistration --> Create(&postFileThumns)").
					SetErrCode(bcnmafiacommon.E001701111, bcnmafiacommon.E001701111Caus, bcnmafiacommon.E001701111Msg).
					SetErr(err).
					Logs(postFile)
				return
			}
			if crdValid.RowsAffected < int64(len(postFileThumns)) {
				encNew.SetTag("PostRegistration --> Create(&postFileThumns) crdValid.RowsAffected < int64(len(postFileThumns))").
					SetErrCode(bcnmafiacommon.E001701112, bcnmafiacommon.E001701112Caus, bcnmafiacommon.E001701112Msg).
					Logs(postFile).
					Logs("게시물 등록시 첨부파일 등록 실패")
				return
			}
			crdValid = nil
		}
	}

	// -- 투표여부에 따른 투표정보 등록
	if existsVot {
		var (
			endDt, kstNow   time.Time
			postVot         dbmlmafiacart.PostVot
			postVotItem     dbmlmafiacart.PostVotItem
			postVotItemFile dbmlmafiacart.PostVotItemFile
		)

		// 투표종료시간
		endDt, err = convVotDtToKST(pRequest.VotInfo.VotEnddt)
		if err != nil {
			encNew.SetTag("PostRegistration --> convVotDtToKST(pRequest.VotInfo.VotEnddt)").
				SetErrCode(bcnmafiacommon.E001201096, bcnmafiacommon.E001201096Caus, bcnmafiacommon.E001201096Msg).
				SetErr(err)
			return
		}
		kstNow, err = utility.GetUTCNowToKSTNow()
		if err != nil {
			encNew.SetTag("PostRegistration --> GetUTCNowToKSTNow()").
				SetErrCode(bcnmafiacommon.E001201134, bcnmafiacommon.E001201134Caus, bcnmafiacommon.E001201134Msg).
				SetErr(err)
			return
		}
		// 투표종료시간이 현재시간보다 이후가 아닌 경우 오류
		if kstNow.After(endDt) {
			encNew.SetTag("PostRegistration --> kstNow.After(endDt)").
				SetErrCode(bcnmafiacommon.E001201133, bcnmafiacommon.E001201133Caus, bcnmafiacommon.E001201133Msg).Log()
			return
		}

		// 투표정보
		postVot.PostVotRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdVot, bcnmafiacart.SuffixRegIdVot)
		postVot.CartPostRegId = cartPost.CartPostRegId
		postVot.PostVotNo = utility.MakeBizNumber(bcnmafiacart.PrefixString, bcnmafiacart.SuffixNumber)
		postVot.VotTitle = pRequest.VotInfo.VotTitle
		postVot.VotEnddt = endDt
		// 투표유형코드 검사
		b, e := ExistComCd(tx, bcnmafiacart.CdGrpIdVotTyp, pRequest.VotInfo.VotTypCd)
		if !b || e != nil {
			encNew.SetTag("PostRegistration --> ExistComCd(tx, bcnmafiacart.CdGrpIdVotTyp, pRequest.VotInfo.VotTypCd)").
				SetErrCode(bcnmafiacommon.E001201996, bcnmafiacommon.E001201996Caus, bcnmafiacommon.E001201996Msg).
				SetErr(e)
			return
		}
		postVot.VotTypCd = pRequest.VotInfo.VotTypCd
		postVot.VotStCd = bcnmafiacart.VotInProgress
		postVot.Regdt = srvrTime
		postVot.Regr = pMmbInfo.MmbRegId
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrReg --> Create(&postVot)", postVot)
		// 투표정보 등록
		crdValid = tx.Create(&postVot)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("PostRegistration --> Create(&postVot)").
				SetErrCode(bcnmafiacommon.E001201096, bcnmafiacommon.E001201096Caus, bcnmafiacommon.E001201096Msg).
				SetErr(err)
			return
		}
		if crdValid.RowsAffected < 1 {
			encNew.SetTag("PostRegistration --> Create(&postVot) crdValid.RowsAffected < 1").
				SetErrCode(bcnmafiacommon.E001201097, bcnmafiacommon.E001201097Caus, bcnmafiacommon.E001201097Msg).
				Logs(postVot)
			return
		}
		crdValid = nil

		// -- 투표항목
		for i, v := range pRequest.VotList {
			// 투표정보 검사
			if len(v.VotItemNm) < 1 {
				encNew.SetTag("PostRegistration --> len(v.VotItemNm) < 1").
					SetErrCode(bcnmafiacommon.E001201995, bcnmafiacommon.E001201995Caus, bcnmafiacommon.E001201995Msg).
					Logs(v.VotItemNm)
				return
			}
			// 투표항목 정보
			postVotItem.InitPostVotItem()
			postVotItem.VotItemRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdVotItem, bcnmafiacart.SuffixRegIdVotItem)
			postVotItem.PostVotRegId = postVot.PostVotRegId
			postVotItem.VotItemNo = utility.MakeBizNumber(bcnmafiacart.PrefixString, bcnmafiacart.SuffixNumber)
			postVotItem.ItemNm = v.VotItemNm
			postVotItem.SrtSeq = int64(i)
			postVotItem.Regdt = srvrTime
			// 투표항목 등록
			crdValid = tx.Create(&postVotItem)
			err = crdValid.Error
			if err != nil {
				encNew.SetTag("PostRegistration --> Create(&postVotItem)").
					SetErrCode(bcnmafiacommon.E001201096, bcnmafiacommon.E001201096Caus, bcnmafiacommon.E001201096Msg).
					SetErr(err).
					Logs(postVotItem)
				return
			}
			if crdValid.RowsAffected < 1 {
				encNew.SetTag("PostRegistration --> Create(&postVotItem) crdValid.RowsAffected < 1").
					SetErrCode(bcnmafiacommon.E001201097, bcnmafiacommon.E001201097Caus, bcnmafiacommon.E001201097Msg).
					Logs(postVotItem)
				return
			}
			crdValid = nil

			if len(v.VotImgUrl) > 0 {
				// 투표항목의 첨부파일
				postVotItemFile.InitPostVotItemFile()
				postVotItemFile.VotItemRegId = postVotItem.VotItemRegId
				postVotItemFile.RegSeq = int64(i)

				// upload file
				postVotItemFile.FileLogicPath, err = s3Info.MoveObjectName(v.VotImgUrl, "", bcnmafiamem.FileUploadVotImg, myDbmlCart.CartNo, cartPost.BltnNo, strconv.FormatInt(postVotItemFile.RegSeq, 10))
				if err != nil {
					encNew.SetTag("PostRegistration --> s3Info.MoveObjectName()").
						SetErrCode(bcnmafiacommon.E001201082, bcnmafiacommon.E001201082Caus, bcnmafiacommon.E001201082Msg).
						SetErr(err).
						Logs(v.VotImgUrl, "", bcnmafiamem.FileUploadVotImg, myDbmlCart.CartNo, cartPost.BltnNo, strconv.FormatInt(postVotItemFile.RegSeq, 10))
					return
				}

				// url 로부터 파일명 가져오기 - 파일명 길이 제한은 필요 없으므로 가공 없이 가져옴
				postVotItemFile.FileNm, err = ExtractFilenameFromURL(postVotItemFile.FileLogicPath)
				postVotItemFile.Regdt = srvrTime
				postVotItemFile.Regr = pMmbInfo.MmbRegId
				// 투표항목의 첨부파일 등록
				crdValid = tx.Create(&postVotItemFile)
				err = crdValid.Error
				if err != nil {
					encNew.SetTag("PostRegistration --> Create(&postVotItemFile)").
						SetErrCode(bcnmafiacommon.E001201096, bcnmafiacommon.E001201096Caus, bcnmafiacommon.E001201096Msg).
						SetErr(err).
						Logs(postVotItemFile)
					return
				}
				if crdValid.RowsAffected < 1 {
					encNew.SetTag("PostRegistration --> Create(&postVotItemFile)").
						SetErrCode(bcnmafiacommon.E001201097, bcnmafiacommon.E001201097Caus, bcnmafiacommon.E001201097Msg).
						Logs(postVotItemFile)
					return
				}
				crdValid = nil

				// 삭제할 투표 임시 첨부파일
				deleteAWSTmpFiles = append(deleteAWSTmpFiles, GetSplitFileUrl(v.VotImgUrl))
			}
		}
	}

	var (
		scoreInt int64 // 카르텔 점수
		enc      *utility.ErrNCode
	)
	scoreInt, enc = GetScorAndAddHistoryV110(tx, bcnmafiacart.PostRegScor, pMmbInfo, myDbmlCart.CartRegId, srvrTime)
	utility.EncConverter(enc, encNew)
	if encNew.ErrCode() != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SscrpPostReg --> GetScorAndAddHistoryV110", encNew.TxSucess(), encNew.Name(), encNew.Error())
		// return reply, false, enc.Code(), enc.Msg()
	}

	ntryCart.CartRegId = myDbmlMmbNtryCartInfo.CartRegId
	ntryCart.MmbRegId = pMmbInfo.MmbRegId
	// 점수
	ntryCart.CartAcqsScor = myDbmlMmbNtryCartInfo.CartAcqsScor + scoreInt
	ntryCart.Moddt = &sql.NullTime{Time: srvrTime, Valid: true}
	ntryCart.Modifr = &sql.NullString{String: pMmbInfo.MmbRegId, Valid: true}
	crdValid = tx.Updates(&ntryCart)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("PostRegistration --> Updates(&ntryCart)").
			SetErrCode(bcnmafiacommon.E001201998, bcnmafiacommon.E001201998Caus, bcnmafiacommon.E001201998Msg).
			SetErr(err).
			Logs(ntryCart)
		return
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("PostRegistration --> Updates(&ntryCart) crdValid.RowsAffected < 1").
			SetErrCode(bcnmafiacommon.E001201999, bcnmafiacommon.E001201999Caus, bcnmafiacommon.E001201999Msg).
			Logs(ntryCart)
		return
	}
	crdValid = nil

	if existsPlan {
		// 플랜 게시물 연결
		for _, w := range postSscrpPlans {
			dbmlPostSscrpPlan.SscrpPlanRegId = w.SscrpPlanRegId
			dbmlPostSscrpPlan.CartPostRegId = cartPost.CartPostRegId
			dbmlPostSscrpPlan.Regdt = srvrTime
			dbmlPostSscrpPlan.Regr = pMmbInfo.MmbRegId
			dbmlPostSscrpPlans = append(dbmlPostSscrpPlans, dbmlPostSscrpPlan)
		}
		crdValid = tx.Create(&dbmlPostSscrpPlans)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("PostRegistration --> Create(&dbmlPostSscrpPlans)").
				SetErrCode(bcnmafiacommon.E001701103, bcnmafiacommon.E001701103Caus, bcnmafiacommon.E001701103Msg).
				SetErr(err).
				Logs(dbmlPostSscrpPlans)
			return
		}
		if crdValid.RowsAffected != int64(len(dbmlPostSscrpPlans)) {
			encNew.SetTag("PostRegistration --> Create(&dbmlPostSscrpPlans) crdValid.RowsAffected != int64(len(dbmlPostSscrpPlans))").
				SetErrCode(bcnmafiacommon.E001701104, bcnmafiacommon.E001701104Caus, bcnmafiacommon.E001701104Msg).
				Logs(dbmlPostSscrpPlans)
			return
		}
		crdValid = nil
	}

	// 임시파일의 버킷으로 설정
	s3Info = utility.NewS3InfoByKey(app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])
	var out *s3.DeleteObjectOutput
	// 임시파일 삭제
	for _, tpf := range deleteAWSTmpFiles {
		out, err = s3Info.DeleteObject(tpf.PathNFile)
		if err != nil {
			utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug).Loggingf("SscrpPostReg --> s3.S3Info.DeleteObject(tpf.PathNFile)", "out", out, "err", err)
		}
	}

	reply.BrdNo = myDbmlCartBrd.BrdNo
	reply.BrdTypCd = myDbmlCartBrd.BrdTypCd
	reply.BltnNo = cartPost.BltnNo

	reply.DbmlCart = &myDbmlCart
	reply.DbmlCartBrd = &myDbmlCartBrd
	reply.DbmlCartPost = &cartPost
	reply.DbmlMmbNtryCartInfo = &myDbmlMmbNtryCartInfo
	reply.DbmlCartBrd = &myDbmlCartBrd
	reply.DbmlMmbNtryCartAdminInfo = &myDbmlMmbNtryCartAdminInfo
	reply.DbmlCartMmbGrd = &myDbmlCartMmbGrd
	reply.DbmlCartBrdAuthInfo = &myDbmlCartBrdAuthInfo
	reply.DbmlSscrpPlan = &myDbmlSscrpPlan
	reply.DbmlMmbSscrpPlan = &myDbmlMmbSscrpPlan

	return
}

// PostRegistrationForStreaming 게시물 등록 통합
// Description : encNew가 nil 이면 오류 발생함에 유의. 함수파라미터에 게시판 유형에 따라 처리됨.
//
//	pBrdTypCd는 호출한 API 가 어떤 종류의 게시판인지임.
func PostRegistrationForStreaming(tx *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, encNew *utility.ErrNCode, pBrdTypCd string, s3Info *utility.S3Info,
	pRequest bmlmafiassc.PostRegistrationReqV130) (reply bmlmafiassc.PostRegistrationForStreamingReply) {

	// 개설자, 운영자 확인 및 각종 처리에 필요한 정보 조회
	var (
		myDbmlCart                 dbmlmafiacart.Cart
		myDbmlCartBrd              dbmlmafiacart.CartBrd
		myDbmlCartBrdAuthInfo      dbmlmafiacart.CartBrdAuthInfo
		myDbmlMmbNtryCartInfo      dbmlmafiacart.MmbNtryCartInfo
		myDbmlMmbNtryCartAdminInfo dbmlmafiacart.MmbNtryCartAdminInfo
		myDbmlCartMmbGrd           dbmlmafiacart.CartMmbGrd
		myDbmlSscrpPlan            dbmlmafiassc.SscrpPlan
		myDbmlMmbSscrpPlan         dbmlmafiassc.MmbSscrpPlan

		cartPost           dbmlmafiacart.CartPost
		cartPosts          []dbmlmafiacart.CartPost
		ntryCart           dbmlmafiacart.MmbNtryCartInfo
		sscrpPlan          dbmlmafiassc.SscrpPlan
		postSscrpPlans     []dbmlmafiassc.SscrpPlan
		dbmlPostSscrpPlan  dbmlmafiassc.PostSscrpPlan
		dbmlPostSscrpPlans []dbmlmafiassc.PostSscrpPlan

		strmVideoFileList []bmlmafiacart.StrmVideoFileList4ShtplPostRegReply // 반환할 스트리밍 파일 목록

		// 게시물 처리 완료 후 가장 최후에 aws 에서 삭제할 파일 경로 목록
		deleteAWSTmpFiles []UrlElement

		existsPlan, existsVot, existsFile bool
		postStCdForReg                    string
		prtsPostRegID, ctgrCd             string
		postLvl, postSeq                  int64

		srvrTime time.Time
		err      error
		crdValid *gorm.DB
	)

	pRequest.FileApndYn = strings.ToUpper(pRequest.FileApndYn)
	pRequest.BdyRlseYn = strings.ToUpper(pRequest.BdyRlseYn)
	pRequest.ComentRlseYn = strings.ToUpper(pRequest.ComentRlseYn)
	pRequest.VotYn = strings.ToUpper(pRequest.VotYn)
	pRequest.ComentWrtgYn = strings.ToUpper(pRequest.ComentWrtgYn)

	// 요청정보 검사
	if !IsValidYNWithEmpty(pRequest.FileApndYn) ||
		!IsValidYNWithEmpty(pRequest.BdyRlseYn) ||
		!IsValidYNWithEmpty(pRequest.ComentRlseYn) ||
		!IsValidYNWithEmpty(pRequest.VotYn) ||
		!IsValidYNWithEmpty(pRequest.ComentWrtgYn) {
		encNew.SetTag("SscrpPostReg --> pRequest.FileApndYn").
			SetErrCode(bcnmafiacommon.E000499996, bcnmafiacommon.E000499996Caus, bcnmafiacommon.E000499996Msg).
			Logs("pRequest.FileApndYn", pRequest.FileApndYn).
			Logs("pRequest.BdyRlseYn", pRequest.BdyRlseYn).
			Logs("pRequest.ComentRlseYn", pRequest.ComentRlseYn).
			Logs("pRequest.ComentRlseYn", pRequest.VotYn).
			Logs("pRequest.ComentRlseYn", pRequest.ComentWrtgYn)
		return
	}

	// 회원여부 및 카르텔 가입여부를 확인하고 카르텔, 카르텔 가입정보, 카르텔 운영자정보, 권한 그룹을 조회한 후 구독 게시물 조회 권한을 확인
	getCartNBrdNEntryCheckPostAuth(tx, pMmbInfo, encNew, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyReg,
		&myDbmlCart, &myDbmlMmbNtryCartInfo, &myDbmlCartBrd, &myDbmlMmbNtryCartAdminInfo, &myDbmlCartMmbGrd, &myDbmlCartBrdAuthInfo, &myDbmlSscrpPlan, &myDbmlMmbSscrpPlan)
	if encNew.ErrCode() != nil {
		return
	}

	// 호출된 API의 게시판 종류(pBrdTypCd)가 요청의 게시판 종류와 다를 때 오류 처리
	IsThisBoard(bcnmafiacart.BrdTypes(pBrdTypCd), myDbmlCartBrd.BrdTypCd, encNew)
	if encNew.ErrCode() != nil {
		return
	}

	// 비회원이고 공개되지 않은 게시판이라면 오류메시지 반환
	if !isJoinedCart(myDbmlMmbNtryCartInfo.CartNtryStCd) && IsFalseString(myDbmlCartBrd.RlseYn) {
		encNew.SetTag("PostRegistration --> !isJoinedCart(myDbmlMmbNtryCartInfo.CartNtryStCd) && IsFalseString(myDbmlCartBrd.RlseYn)").
			SetErrCode(bcnmafiacommon.E001201119, bcnmafiacommon.E001201119Caus, bcnmafiacommon.E001201119Msg).
			SetErr(err).
			Logs(myDbmlMmbNtryCartInfo, myDbmlCartBrd)
		return
	}

	// 첨부파일 유무
	existsFile = IsTrueString(pRequest.FileApndYn)
	// 플랜 유무
	existsPlan = IsSameString(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp)
	// 투표 유무
	existsVot = IsTrueString(pRequest.VotYn) && !IsSameString(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp)
	// 게시물 등록시 기본적인 상태는 게시중
	postStCdForReg = bcnmafiacart.CartPosting

	// 첨부파일 누락
	if existsFile {
		if len(pRequest.PostFileList) < 1 {
			encNew.SetTag("PostRegistration --> len(pRequest.PostFileList) < 1").
				SetErrCode(bcnmafiacommon.E000499997, bcnmafiacommon.E000499997Caus, bcnmafiacommon.E000499997Msg).
				Logs("pRequest.FileApndYn", pRequest.FileApndYn).
				Logs("pRequest.PostFileList", pRequest.PostFileList)
			return
			// 동영상이 변환중이더라도 '게시중'인 상태로 두어서 조회할 수 있게 해야 함.
			// } else {
			//	// 요청정보에 동영상이 하나라도 존재한다면 동영상 처리 필요
			//	for _, f := range pRequest.PostFileList {
			//		if IsSameString(f.PostApndFileDvCd, bcnmafiacart.PostApndFileVideo) {
			//			// 게시물 첨부파일에 동영상이 있다면 상태는 변환중으로 변경
			//			postStCdForReg = bcnmafiacart.CartPostConvertingMedia
			//			continue
			//		}
			//	}
		}
	}

	// 투표 누락
	if existsVot {
		if len(pRequest.VotInfo.VotEnddt) < 1 || len(pRequest.VotInfo.VotTypCd) < 1 || len(pRequest.VotList) < 1 {
			encNew.SetTag("PostRegistration --> len(pRequest.VotInfo.VotEnddt) < 1 || len(pRequest.VotInfo.VotTypCd) < 1 || len(pRequest.VotList) < 1").
				SetErrCode(bcnmafiacommon.E000499997, bcnmafiacommon.E000499997Caus, bcnmafiacommon.E000499997Msg).
				Logs("pRequest.FileApndYn", pRequest.FileApndYn).
				Logs("pRequest.PostFileList", pRequest.PostFileList)
			return
		}
	}

	// 플랜 누락
	if existsPlan {

		// 플랜이 있는 경우 게시물의 플랜목록이 없다면 오류
		if len(pRequest.PostSscrpPlanList) < 1 {
			encNew.SetTag("PostRegistration --> len(pRequest.PostSscrpPlanList) < 1").
				SetErrCode(bcnmafiacommon.E000499997, bcnmafiacommon.E000499997Caus, bcnmafiacommon.E000499997Msg).
				Logs("pRequest.PostSscrpPlanList", pRequest.PostSscrpPlanList)
			return
		}

		// 플랜 조회
		for _, v := range pRequest.PostSscrpPlanList {
			sscrpPlan.SscrpPlanNo = v.SscrpPlanNo
			postSscrpPlans = append(postSscrpPlans, sscrpPlan)
		}
		// 요청에 해당하는 카르텔 플랜조회
		crdValid = tx.Find(&postSscrpPlans, postSscrpPlans)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("PostRegistration --> Find(&postSscrpPlans, postSscrpPlans)").
				SetErrCode(bcnmafiacommon.E001701101, bcnmafiacommon.E001701101Caus, bcnmafiacommon.E001701101Msg).
				SetErr(err).
				Logs("sscrpPlan", sscrpPlan).
				Logs("postSscrpPlans", postSscrpPlans)
			return
		}
		if crdValid.RowsAffected < 1 {
			encNew.SetTag("PostRegistration --> Find(&postSscrpPlans, postSscrpPlans) crdValid.RowsAffected < 1").
				SetErrCode(bcnmafiacommon.E001701102, bcnmafiacommon.E001701102Caus, bcnmafiacommon.E001701102Msg).
				SetErr(err).
				Logs("sscrpPlan", sscrpPlan).
				Logs("postSscrpPlans", postSscrpPlans)
			return
		}
		crdValid = nil
		// encNew.Logging("PostRegistration --> Find(&postSscrpPlans, postSscrpPlans)", pRequest.PostSscrpPlanList, postSscrpPlans)
	}

	// 동영상 관련 등록할 정보들 초기화
	prtsPostRegID = ""
	postLvl = 0
	ctgrCd = ""
	postSeq = 0

	// 동영상 게시물의 요청정보 검증
	if len(pRequest.PrtsPostNo) > 0 || len(pRequest.CtgrCd) > 0 || pRequest.PostLvl > 0 {

		// 부모 게시물이 있을 때
		if len(pRequest.PrtsPostNo) > 0 {
			// 시리즈가 아니면 오류
			if !IsSameString(pRequest.CtgrCd, bcnmafiacart.PostCatgyMTVSers) {
				if len(pRequest.PrtsPostNo) < 1 {
					encNew.SetTag("PostRegistration --> len(pRequest.PrtsPostNo) > 0").
						SetErrCode(bcnmafiacommon.E002500006, bcnmafiacommon.E002500006Caus, bcnmafiacommon.E002500006Msg).Log()
					return
				}
			}

			// 게시물 레벨이 없다면 오류
			if pRequest.PostLvl < 1 {
				if len(pRequest.PrtsPostNo) < 1 {
					encNew.SetTag("PostRegistration --> len(pRequest.PrtsPostNo) > 0").
						SetErrCode(bcnmafiacommon.E002500007, bcnmafiacommon.E002500007Caus, bcnmafiacommon.E002500007Msg).Log()
					return
				}
			}
		}

		// 게시물 레벨은 게시물 대표 카테고리 코드가 시리즈인 경우만 값이 있으므로 검사
		if pRequest.PostLvl > 1 {
			// 부모게시물이 없다면 오류
			if len(pRequest.PrtsPostNo) < 1 {
				encNew.SetTag("PostRegistration --> pRequest.PostLvl > 1").
					SetErrCode(bcnmafiacommon.E002500004, bcnmafiacommon.E002500004Caus, bcnmafiacommon.E002500004Msg).Log()
				return
			}
		} else {
			// 게시물 레벨이 0 또는 1인 경우는 상위 게시물이 존재할 수 없음
			if len(pRequest.PrtsPostNo) > 0 {
				encNew.SetTag("PostRegistration --> pRequest.PostLvl < 2").
					SetErrCode(bcnmafiacommon.E002500005, bcnmafiacommon.E002500005Caus, bcnmafiacommon.E002500005Msg).Log()
				return
			}
		}

		// 시리즈인 경우에만 검증
		if IsSameString(pRequest.CtgrCd, bcnmafiacart.PostCatgyMTVSers) {

			// 부모 게시물의 등록아이디 구하기
			if len(pRequest.PrtsPostNo) > 0 {
				cartPost.BltnNo = pRequest.PrtsPostNo
				crdValid = tx.Find(&cartPost, cartPost)
				err = crdValid.Error
				if err != nil {
					encNew.SetTag("PostRegistration --> Find pRequest.PrtsPostNo").
						SetErrCode(bcnmafiacommon.E002500001, bcnmafiacommon.E002500001Caus, bcnmafiacommon.E002500001Msg).
						SetErr(err).
						Logs("cartPost", cartPost)
					return
				}
				if crdValid.RowsAffected < 1 {
					encNew.SetTag("PostRegistration --> Find pRequest.PrtsPostNo").
						SetErrCode(bcnmafiacommon.E002500002, bcnmafiacommon.E002500002Caus, bcnmafiacommon.E002500002Msg).
						Logs("cartPost", cartPost)
					return
				}
				// 부모게시물등록아이디
				prtsPostRegID = cartPost.CartPostRegId
				cartPost.InitCartPost()
				crdValid = nil

				// 삭제된 게시물에 하위 게시물 추가 시도
				if IsSameString(cartPost.PostStCd, bcnmafiacart.CartPostDeleted) {
					encNew.SetTag("PostRegistration --> Find pRequest.PrtsPostNo").
						SetErrCode(bcnmafiacommon.E002500008, bcnmafiacommon.E002500008Caus, bcnmafiacommon.E002500008Msg).
						Logs("cartPost", cartPost)
					return
				}

				// 부모게시물 하위의 게시물 수 구하기
				crdValid = tx.Model(cartPost).
					Where(`prts_cart_post_reg_id = ?`, prtsPostRegID).
					Where(`post_st_cd != ?`, bcnmafiacart.CartPostDeleted).
					Find(&cartPosts)
				err = crdValid.Error
				if err != nil {
					encNew.SetTag("PostRegistration --> Find pRequest.PrtsPostNo").
						SetErrCode(bcnmafiacommon.E002500003, bcnmafiacommon.E002500003Caus, bcnmafiacommon.E002500003Msg).
						SetErr(err).
						Logs("cartPost", cartPost)
					return
				}
				// 하위 게시물 수 + 1 = 추가할 하위 게시물의 정렬번호
				postSeq = crdValid.RowsAffected + 1
				cartPost.InitCartPost()
				crdValid = nil
			}
			postLvl = pRequest.PostLvl
			ctgrCd = pRequest.CtgrCd
		} else if IsSameString(pRequest.CtgrCd, bcnmafiacart.PostCatgyMTVShrt) {
			prtsPostRegID = ""
			postLvl = 0
			ctgrCd = pRequest.CtgrCd
			postSeq = 0
		} else {
			prtsPostRegID = ""
			postLvl = 0
			ctgrCd = ""
			postSeq = 0
		}
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(tx)

	// -- 게시물 등록
	cartPost.CartPostRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdPost, bcnmafiacart.SuffixRegIdPost)
	cartPost.CartBrdRegId = myDbmlCartBrd.CartBrdRegId
	cartPost.PrtsCartPostRegId = ""
	cartPost.PostLvl = 0
	cartPost.MmbRegId = pMmbInfo.MmbRegId
	cartPost.PrtsCartPostRegId = prtsPostRegID
	cartPost.PostLvl = postLvl
	cartPost.PostRpsCtgrCd = ctgrCd
	cartPost.SrtSeq = postSeq
	cartPost.BltnNo = utility.MakeBizNumber(bcnmafiacart.PrefixString, bcnmafiacart.SuffixNumber)
	cartPost.Title = sql.NullString{String: pRequest.PostTitle, Valid: true}
	cartPost.Ctt = pRequest.PostCtt
	cartPost.PostStCd = postStCdForReg
	cartPost.FileApndYn = pRequest.FileApndYn
	// 구독 게시물은 투표가 없음
	if strings.Compare(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp) != 0 {
		cartPost.VotYn = pRequest.VotYn
	}
	cartPost.FileTotCnt = sql.NullInt64{Int64: int64(len(pRequest.PostFileList)), Valid: true}
	cartPost.ComentTotCnt = 0
	cartPost.Regdt = srvrTime
	cartPost.Regr = pMmbInfo.MmbRegId
	cartPost.ComentWrtgYn = bcnmafiacart.FlagY // UI상 댓글작성여부를 받는 순단이 없으므로 기본적으로 Y로 할당. 단 공지사항은 댓글작성여부를 받으므로 공지사항 등록 API에서 댓글여부를 저장해야 함.
	cartPost.SscrpPostInqYn = pRequest.BdyRlseYn
	cartPost.SscrpComentInqYn = pRequest.ComentRlseYn
	crdValid = tx.Create(&cartPost)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("PostRegistration --> Create(&cartPost)").
			SetErrCode(bcnmafiacommon.E001201082, bcnmafiacommon.E001201082Caus, bcnmafiacommon.E001201082Msg).
			SetErr(err).
			Logs(cartPost)
		return
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("PostRegistration --> Create(&cartPost) crdValid.RowsAffected < 1").
			SetErrCode(bcnmafiacommon.E001201083, bcnmafiacommon.E001201083Caus, bcnmafiacommon.E001201083Msg).
			Logs(cartPost)
		return
	}
	crdValid = nil

	// -- 첨부파일 처리
	if existsFile {
		// postFile 테이블에는 이미지를 포함한 첨부파일의 원본이 저장됨
		// PostFileThumn 테이블에는 이미지의 썸네일만 저장됨
		var (
			postFile          dbmlmafiacart.PostFile
			postFiles         []dbmlmafiacart.PostFile
			postFileThumn     dbmlmafiacart.PostFileThumn
			postFileBaseThumn dbmlmafiacart.PostFileThumn
			postFileThumns    []dbmlmafiacart.PostFileThumn

			reqPostFile bmlmafiacart.PostFileForPostChgV120
			param       postFileProcessParam

			presignedRequestInfo bmlmafiacart.PresignedRequestInfo
			strmVideoObjectTag   bmlmafiacart.StrmVideoObjectTag
			strmVideoFile        bmlmafiacart.StrmVideoFileList4ShtplPostRegReply

			// filename    string
			// ext         string
			filenameExt  string
			destUriNPath string // 데이터베이스를 위한 최종 저장될 경로 - 원본
			destFullUrl  string // 데이터베이스를 위한 최종 저장될 경로 - 원본
			existComCd   bool
		)

		// 요청 파일목록 기준으로 파일 및 데이터베이스 처리
		for _, v := range pRequest.PostFileList {
			reqPostFile.Init()
			reqPostFile.PostApndFileDvCd = v.PostApndFileDvCd
			reqPostFile.PostApndFileIdx = v.PostApndFileIdx
			reqPostFile.PostFileUrl = v.PostFileUrl

			// 첨부파일구분코드 검사
			existComCd, err = ExistComCd(tx, bcnmafiacart.CdGrpIdPostApndFileDv, v.PostApndFileDvCd)
			if !existComCd {
				encNew.SetTag("PostRegistration --> !existComCd").
					SetErrCode(bcnmafiacommon.E001201996, bcnmafiacommon.E001201996Caus+err.Error(), bcnmafiacommon.E001201996Msg).
					SetErr(err)
				return
			}

			param.Init()
			param.S3Info = s3Info
			param.SrvrTime = srvrTime
			param.CartNo = myDbmlCart.CartNo
			param.BrdNo = myDbmlCartBrd.BrdNo
			param.BrdTypCd = myDbmlCartBrd.BrdTypCd
			param.BltnNo = cartPost.BltnNo
			param.CartPostRegId = cartPost.CartPostRegId
			param.MmbRegId = pMmbInfo.MmbRegId
			param.ReqPostFile = reqPostFile
			param.TargetUrlElement = GetSplitFileUrl(v.PostFileUrl)

			// 썸네일 디비모델 공통
			postFileBaseThumn.InitPostFileThumn()
			postFileBaseThumn.CartPostRegId = param.CartPostRegId
			postFileBaseThumn.RegSeq = param.ReqPostFile.PostApndFileIdx
			// 이미지를 슬라이스 하지 않기 때문에 항상 0임
			postFileBaseThumn.ApndFileDvCd = param.ReqPostFile.PostApndFileDvCd
			postFileBaseThumn.FileNm = param.TargetUrlElement.FilenameExt
			postFileBaseThumn.Regdt = param.SrvrTime
			postFileBaseThumn.Regr = param.MmbRegId

			// 구독게시물 여부에 따른 분기
			// 데이터베이스에 저장할 데이터도 함께 생성해 냄
			if existsPlan {
				// 구독게시물의 버킷
				param.DestBucketName = app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketSscrpFile]
				param.DestDomainUri = utility.MakeBucketDomainUri(param.DestBucketName, app.GetConfig().AwsBucketInfoAwsRegion)

				// TODO 동영상인 경우만 별도로 처리
				if IsSameString(v.PostApndFileDvCd, bcnmafiacart.PostApndFileVideo) {

					{ // 미디어 컨버터로부터 업로드할 s3 저장소의 경로(Presigned URL) 받아오기
						// 스트리밍 비디오 객체 태그
						strmVideoObjectTag.Init()
						strmVideoObjectTag.CartNo = pRequest.CartNo
						strmVideoObjectTag.BrdNo = pRequest.BrdNo
						strmVideoObjectTag.BrdTypCd = pBrdTypCd
						strmVideoObjectTag.BltnNo = cartPost.BltnNo
						strmVideoObjectTag.PostFileNo = utility.MakeBizNumber(bcnmafiacart.PrefixPostFile, bcnmafiacart.SuffixNo17)
						strmVideoObjectTag.SetVideoWidth(v.CttMetaData.CttOrgResolWdth)
						strmVideoObjectTag.SetVideoHeight(v.CttMetaData.CttOrgResolHght)
						// 첨부파일 경로가 파일명임
						presignedRequestInfo, err = getPresignedUrlForCartVideoUpldV2(pBrdTypCd, v.PostFileUrl, strmVideoObjectTag)
						if err != nil {
							encNew.SetTag("SscrpPostReg --> getPresignedUrlForCartVideoUpldV2()").
								SetErrCode(bcnmafiacommon.E002400002, bcnmafiacommon.E002400002Caus, bcnmafiacommon.E002400002Msg).
								SetErr(err).
								Logfs("pBrdTypCd", pBrdTypCd, "v.PostFileUrl", v.PostFileUrl, "strmVideoObjectTag", strmVideoObjectTag)
						}
					}

					destFullUrl = presignedRequestInfo.UpldUrl
					filenameExt = v.PostFileUrl
				} else {
					// 원본 파일처리 - 파일을 가공
					destUriNPath, destFullUrl, filenameExt = param.CopyOriginalSscrpPostFile(encNew)
					if encNew.ErrCode() != nil {
						return
					}

					// 썸네일 처리
					if IsSameString(v.PostApndFileDvCd, bcnmafiacart.PostApndFileImg) {
						// 구독썸네일
						param.CreateThumbnailsSscrpPostFile(encNew, &postFileThumns)
						if encNew.ErrCode() != nil {
							return
						}
					}
				}
			} else {
				// 일반게시물의 버킷
				param.DestBucketName = app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile]
				param.DestDomainUri = utility.MakeBucketDomainUri(param.DestBucketName, app.GetConfig().AwsBucketInfoAwsRegion)

				// TODO 동영상인 경우만 별도로 처리
				if IsSameString(v.PostApndFileDvCd, bcnmafiacart.PostApndFileVideo) {

					{ // 미디어 컨버터로부터 업로드할 s3 저장소의 경로(Presigned URL) 받아오기
						// 스트리밍 비디오 객체 태그
						strmVideoObjectTag.Init()
						strmVideoObjectTag.CartNo = pRequest.CartNo
						strmVideoObjectTag.BrdNo = pRequest.BrdNo
						strmVideoObjectTag.BrdTypCd = pBrdTypCd
						strmVideoObjectTag.BltnNo = cartPost.BltnNo
						strmVideoObjectTag.PostFileNo = utility.MakeBizNumber(bcnmafiacart.PrefixPostFile, bcnmafiacart.SuffixNo17)
						strmVideoObjectTag.SetVideoWidth(v.CttMetaData.CttOrgResolWdth)
						strmVideoObjectTag.SetVideoHeight(v.CttMetaData.CttOrgResolHght)
						// 첨부파일 경로가 파일명임
						presignedRequestInfo, err = getPresignedUrlForCartVideoUpldV2(pBrdTypCd, v.PostFileUrl, strmVideoObjectTag)
						if err != nil {
							encNew.SetTag("SscrpPostReg --> getPresignedUrlForCartVideoUpldV2()").
								SetErrCode(bcnmafiacommon.E002400002, bcnmafiacommon.E002400002Caus, bcnmafiacommon.E002400002Msg).
								SetErr(err).
								Logfs("pBrdTypCd", pBrdTypCd, "v.PostFileUrl", v.PostFileUrl, "strmVideoObjectTag", strmVideoObjectTag)
						}
					}

					destFullUrl = presignedRequestInfo.UpldUrl
					filenameExt = v.PostFileUrl
				} else {
					// 비구독 일반 게시물의 첨부파일 처리
					// 원본 파일처리
					destUriNPath, destFullUrl, filenameExt = param.CopyOriginalPostFile(encNew)
					if encNew.ErrCode() != nil {
						return
					}

					// 썸네일 처리
					if IsSameString(v.PostApndFileDvCd, bcnmafiacart.PostApndFileImg) {
						param.CreateThumbnailsPostFile(encNew, &postFileThumns)
						if encNew.ErrCode() != nil {
							return
						}
					}
				}
			}

			encNew.Loggingf("PostRegistration", "destUriNPath", destUriNPath, "destFullUrl", destFullUrl, "filenameExt", filenameExt)

			// 이미지 썸네일에도 원본 저장
			if IsSameString(v.PostApndFileDvCd, bcnmafiacart.PostApndFileImg) {
				postFileThumn = postFileBaseThumn
				// 파일을 제외한 경로가 저장됨. 그래서 파일명과 조합하여 사용해야 함
				// 구독게시물의 경우는 이미지유료구분코드가 뒤에 더 추가되어야 함. 그래서 파일명과 분리된 것임
				postFileThumn.FileLogicPath = destFullUrl
				// 데이터베이스에 logic 경로가 full 경로라고 하여 프론트에서 조합해서 다운로드 요청하였을 때 파일명우 두번 들어가지 않도록 파일명을 제거함
				// postFileThumn.FileLogicPath = destUriNPath
				postFileThumn.FileNm = filenameExt
				postFileThumn.ImgThumnSeq = 1
				postFileThumn.ImgResolCd = string(bcnmafiacart.ImgResolSize1)
				postFileThumns = append(postFileThumns, postFileThumn)
			}

			// 임시디렉토리의 대상 파일을 삭제는 게시물 등록 가장 마지막에 실행
			// pParam.S3Info.DeleteObject(pParam.TargetUrlElement.PathNFile)

			// 게시물 첨부파일 정보
			postFile.InitPostFile()
			postFile.CartPostRegId = cartPost.CartPostRegId
			postFile.RegSeq = v.PostApndFileIdx
			postFile.ApndFileDvCd = v.PostApndFileDvCd
			// 기존 게시물의 호환성 문제로 전체경로를 그대로 저장
			// 구독의 경우는 이미지유료구분코드가 원본인 구독 으로 이미 경로에 포함되어 있음
			postFile.FileLogicPath = destFullUrl
			// 동영상 스트리밍 변환을 위해 상태값 초기화
			if IsSameString(v.PostApndFileDvCd, bcnmafiacart.PostApndFileVideo) {
				postFile.PostFileStCd = string(bcnmafiacart.PostFileStReq)
			}
			postFile.PostFileNo = strmVideoObjectTag.PostFileNo
			postFile.FileNm = filenameExt
			postFile.Regdt = srvrTime
			postFile.Regr = pMmbInfo.MmbRegId
			postFiles = append(postFiles, postFile)

			// 임시디렉토리의 파일 삭제
			// 대상 파일을 삭제 - 삭제 오류는 별도의 처리 하지 않음
			deleteAWSTmpFiles = append(deleteAWSTmpFiles, param.TargetUrlElement)

			// 동영상인 경우 메타데이터 생성
			if IsSameString(reqPostFile.PostApndFileDvCd, bcnmafiacart.PostApndFileVideo) {
				strmVideoFile.StrmVideoFileIdx = postFile.RegSeq
				strmVideoFile.StrmVideoFileUrl = postFile.FileLogicPath
				strmVideoFile.StrmVideoUpldHeadr = presignedRequestInfo.Header
				strmVideoFileList = append(strmVideoFileList, strmVideoFile)
			}
		}

		// 게시물 첨부파일 등록
		crdValid = tx.Create(&postFiles)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("PostRegistration --> Create(&postFile)").
				SetErrCode(bcnmafiacommon.E001201082, bcnmafiacommon.E001201082Caus, bcnmafiacommon.E001201082Msg).
				SetErr(err).
				Logs(postFile)
			return
		}
		if crdValid.RowsAffected < int64(len(postFiles)) {
			encNew.SetTag("PostRegistration --> Create(&postFile) crdValid.RowsAffected < int64(len(postFiles))").
				SetErrCode(bcnmafiacommon.E001201083, bcnmafiacommon.E001201083Caus, bcnmafiacommon.E001201083Msg).
				Logs(postFile).
				Logs("게시물 등록시 첨부파일 등록 실패")
			return
		}
		crdValid = nil

		// 썸네일 데이터 처리
		if len(postFileThumns) > 0 {
			// 썸네일 테이블에 저장
			crdValid = tx.Create(&postFileThumns)
			err = crdValid.Error
			if err != nil {
				encNew.SetTag("PostRegistration --> Create(&postFileThumns)").
					SetErrCode(bcnmafiacommon.E001701111, bcnmafiacommon.E001701111Caus, bcnmafiacommon.E001701111Msg).
					SetErr(err).
					Logs(postFile)
				return
			}
			if crdValid.RowsAffected < int64(len(postFileThumns)) {
				encNew.SetTag("PostRegistration --> Create(&postFileThumns) crdValid.RowsAffected < int64(len(postFileThumns))").
					SetErrCode(bcnmafiacommon.E001701112, bcnmafiacommon.E001701112Caus, bcnmafiacommon.E001701112Msg).
					Logs(postFile).
					Logs("게시물 등록시 첨부파일 등록 실패")
				return
			}
			crdValid = nil
		}
	}

	// -- 투표여부에 따른 투표정보 등록
	if existsVot {
		var (
			endDt, kstNow   time.Time
			postVot         dbmlmafiacart.PostVot
			postVotItem     dbmlmafiacart.PostVotItem
			postVotItemFile dbmlmafiacart.PostVotItemFile
		)

		// 투표종료시간
		endDt, err = convVotDtToKST(pRequest.VotInfo.VotEnddt)
		if err != nil {
			encNew.SetTag("PostRegistration --> convVotDtToKST(pRequest.VotInfo.VotEnddt)").
				SetErrCode(bcnmafiacommon.E001201096, bcnmafiacommon.E001201096Caus, bcnmafiacommon.E001201096Msg).
				SetErr(err)
			return
		}
		kstNow, err = utility.GetUTCNowToKSTNow()
		if err != nil {
			encNew.SetTag("PostRegistration --> GetUTCNowToKSTNow()").
				SetErrCode(bcnmafiacommon.E001201134, bcnmafiacommon.E001201134Caus, bcnmafiacommon.E001201134Msg).
				SetErr(err)
			return
		}
		// 투표종료시간이 현재시간보다 이후가 아닌 경우 오류
		if kstNow.After(endDt) {
			encNew.SetTag("PostRegistration --> kstNow.After(endDt)").
				SetErrCode(bcnmafiacommon.E001201133, bcnmafiacommon.E001201133Caus, bcnmafiacommon.E001201133Msg).Log()
			return
		}

		// 투표정보
		postVot.PostVotRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdVot, bcnmafiacart.SuffixRegIdVot)
		postVot.CartPostRegId = cartPost.CartPostRegId
		postVot.PostVotNo = utility.MakeBizNumber(bcnmafiacart.PrefixString, bcnmafiacart.SuffixNumber)
		postVot.VotTitle = pRequest.VotInfo.VotTitle
		postVot.VotEnddt = endDt
		// 투표유형코드 검사
		b, e := ExistComCd(tx, bcnmafiacart.CdGrpIdVotTyp, pRequest.VotInfo.VotTypCd)
		if !b || e != nil {
			encNew.SetTag("PostRegistration --> ExistComCd(tx, bcnmafiacart.CdGrpIdVotTyp, pRequest.VotInfo.VotTypCd)").
				SetErrCode(bcnmafiacommon.E001201996, bcnmafiacommon.E001201996Caus, bcnmafiacommon.E001201996Msg).
				SetErr(e)
			return
		}
		postVot.VotTypCd = pRequest.VotInfo.VotTypCd
		postVot.VotStCd = bcnmafiacart.VotInProgress
		postVot.Regdt = srvrTime
		postVot.Regr = pMmbInfo.MmbRegId
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrReg --> Create(&postVot)", postVot)
		// 투표정보 등록
		crdValid = tx.Create(&postVot)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("PostRegistration --> Create(&postVot)").
				SetErrCode(bcnmafiacommon.E001201096, bcnmafiacommon.E001201096Caus, bcnmafiacommon.E001201096Msg).
				SetErr(err)
			return
		}
		if crdValid.RowsAffected < 1 {
			encNew.SetTag("PostRegistration --> Create(&postVot) crdValid.RowsAffected < 1").
				SetErrCode(bcnmafiacommon.E001201097, bcnmafiacommon.E001201097Caus, bcnmafiacommon.E001201097Msg).
				Logs(postVot)
			return
		}
		crdValid = nil

		// -- 투표항목
		for i, v := range pRequest.VotList {
			// 투표정보 검사
			if len(v.VotItemNm) < 1 {
				encNew.SetTag("PostRegistration --> len(v.VotItemNm) < 1").
					SetErrCode(bcnmafiacommon.E001201995, bcnmafiacommon.E001201995Caus, bcnmafiacommon.E001201995Msg).
					Logs(v.VotItemNm)
				return
			}
			// 투표항목 정보
			postVotItem.InitPostVotItem()
			postVotItem.VotItemRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdVotItem, bcnmafiacart.SuffixRegIdVotItem)
			postVotItem.PostVotRegId = postVot.PostVotRegId
			postVotItem.VotItemNo = utility.MakeBizNumber(bcnmafiacart.PrefixString, bcnmafiacart.SuffixNumber)
			postVotItem.ItemNm = v.VotItemNm
			postVotItem.SrtSeq = int64(i)
			postVotItem.Regdt = srvrTime
			// 투표항목 등록
			crdValid = tx.Create(&postVotItem)
			err = crdValid.Error
			if err != nil {
				encNew.SetTag("PostRegistration --> Create(&postVotItem)").
					SetErrCode(bcnmafiacommon.E001201096, bcnmafiacommon.E001201096Caus, bcnmafiacommon.E001201096Msg).
					SetErr(err).
					Logs(postVotItem)
				return
			}
			if crdValid.RowsAffected < 1 {
				encNew.SetTag("PostRegistration --> Create(&postVotItem) crdValid.RowsAffected < 1").
					SetErrCode(bcnmafiacommon.E001201097, bcnmafiacommon.E001201097Caus, bcnmafiacommon.E001201097Msg).
					Logs(postVotItem)
				return
			}
			crdValid = nil

			if len(v.VotImgUrl) > 0 {
				// 투표항목의 첨부파일
				postVotItemFile.InitPostVotItemFile()
				postVotItemFile.VotItemRegId = postVotItem.VotItemRegId
				postVotItemFile.RegSeq = int64(i)

				// upload file
				postVotItemFile.FileLogicPath, err = s3Info.MoveObjectName(v.VotImgUrl, "", bcnmafiamem.FileUploadVotImg, myDbmlCart.CartNo, cartPost.BltnNo, strconv.FormatInt(postVotItemFile.RegSeq, 10))
				if err != nil {
					encNew.SetTag("PostRegistration --> s3Info.MoveObjectName()").
						SetErrCode(bcnmafiacommon.E001201082, bcnmafiacommon.E001201082Caus, bcnmafiacommon.E001201082Msg).
						SetErr(err).
						Logs(v.VotImgUrl, "", bcnmafiamem.FileUploadVotImg, myDbmlCart.CartNo, cartPost.BltnNo, strconv.FormatInt(postVotItemFile.RegSeq, 10))
					return
				}

				// url 로부터 파일명 가져오기 - 파일명 길이 제한은 필요 없으므로 가공 없이 가져옴
				postVotItemFile.FileNm, err = ExtractFilenameFromURL(postVotItemFile.FileLogicPath)
				postVotItemFile.Regdt = srvrTime
				postVotItemFile.Regr = pMmbInfo.MmbRegId
				// 투표항목의 첨부파일 등록
				crdValid = tx.Create(&postVotItemFile)
				err = crdValid.Error
				if err != nil {
					encNew.SetTag("PostRegistration --> Create(&postVotItemFile)").
						SetErrCode(bcnmafiacommon.E001201096, bcnmafiacommon.E001201096Caus, bcnmafiacommon.E001201096Msg).
						SetErr(err).
						Logs(postVotItemFile)
					return
				}
				if crdValid.RowsAffected < 1 {
					encNew.SetTag("PostRegistration --> Create(&postVotItemFile)").
						SetErrCode(bcnmafiacommon.E001201097, bcnmafiacommon.E001201097Caus, bcnmafiacommon.E001201097Msg).
						Logs(postVotItemFile)
					return
				}
				crdValid = nil

				// 삭제할 투표 임시 첨부파일
				deleteAWSTmpFiles = append(deleteAWSTmpFiles, GetSplitFileUrl(v.VotImgUrl))
			}
		}
	}

	var (
		scoreInt int64 // 카르텔 점수
		enc      *utility.ErrNCode
	)
	scoreInt, enc = GetScorAndAddHistoryV110(tx, bcnmafiacart.PostRegScor, pMmbInfo, myDbmlCart.CartRegId, srvrTime)
	utility.EncConverter(enc, encNew)
	if encNew.ErrCode() != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SscrpPostReg --> GetScorAndAddHistoryV110", encNew.TxSucess(), encNew.Name(), encNew.Error())
		// return reply, false, enc.Code(), enc.Msg()
	}

	ntryCart.CartRegId = myDbmlMmbNtryCartInfo.CartRegId
	ntryCart.MmbRegId = pMmbInfo.MmbRegId
	// 점수
	ntryCart.CartAcqsScor = myDbmlMmbNtryCartInfo.CartAcqsScor + scoreInt
	ntryCart.Moddt = &sql.NullTime{Time: srvrTime, Valid: true}
	ntryCart.Modifr = &sql.NullString{String: pMmbInfo.MmbRegId, Valid: true}
	crdValid = tx.Updates(&ntryCart)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("PostRegistration --> Updates(&ntryCart)").
			SetErrCode(bcnmafiacommon.E001201998, bcnmafiacommon.E001201998Caus, bcnmafiacommon.E001201998Msg).
			SetErr(err).
			Logs(ntryCart)
		return
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("PostRegistration --> Updates(&ntryCart) crdValid.RowsAffected < 1").
			SetErrCode(bcnmafiacommon.E001201999, bcnmafiacommon.E001201999Caus, bcnmafiacommon.E001201999Msg).
			Logs(ntryCart)
		return
	}
	crdValid = nil

	if existsPlan {
		// 플랜 게시물 연결
		for _, w := range postSscrpPlans {
			dbmlPostSscrpPlan.SscrpPlanRegId = w.SscrpPlanRegId
			dbmlPostSscrpPlan.CartPostRegId = cartPost.CartPostRegId
			dbmlPostSscrpPlan.Regdt = srvrTime
			dbmlPostSscrpPlan.Regr = pMmbInfo.MmbRegId
			dbmlPostSscrpPlans = append(dbmlPostSscrpPlans, dbmlPostSscrpPlan)
		}
		crdValid = tx.Create(&dbmlPostSscrpPlans)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("PostRegistration --> Create(&dbmlPostSscrpPlans)").
				SetErrCode(bcnmafiacommon.E001701103, bcnmafiacommon.E001701103Caus, bcnmafiacommon.E001701103Msg).
				SetErr(err).
				Logs(dbmlPostSscrpPlans)
			return
		}
		if crdValid.RowsAffected != int64(len(dbmlPostSscrpPlans)) {
			encNew.SetTag("PostRegistration --> Create(&dbmlPostSscrpPlans) crdValid.RowsAffected != int64(len(dbmlPostSscrpPlans))").
				SetErrCode(bcnmafiacommon.E001701104, bcnmafiacommon.E001701104Caus, bcnmafiacommon.E001701104Msg).
				Logs(dbmlPostSscrpPlans)
			return
		}
		crdValid = nil
	}

	// 임시파일의 버킷으로 설정
	s3Info = utility.NewS3InfoByKey(app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])
	var out *s3.DeleteObjectOutput
	// 임시파일 삭제
	for _, tpf := range deleteAWSTmpFiles {
		out, err = s3Info.DeleteObject(tpf.PathNFile)
		if err != nil {
			utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug).Loggingf("SscrpPostReg --> s3.S3Info.DeleteObject(tpf.PathNFile)", "out", out, "err", err)
		}
	}

	reply.BrdNo = myDbmlCartBrd.BrdNo
	reply.BrdTypCd = myDbmlCartBrd.BrdTypCd
	reply.BltnNo = cartPost.BltnNo
	reply.PrtsPostNo = pRequest.PrtsPostNo
	reply.PostLvl = pRequest.PostLvl
	reply.CtgrCd = pRequest.CtgrCd
	reply.SrtSeq = postSeq
	reply.StrmVideoFileList = strmVideoFileList

	reply.DbmlCart = &myDbmlCart
	reply.DbmlCartBrd = &myDbmlCartBrd
	reply.DbmlCartPost = &cartPost
	reply.DbmlMmbNtryCartInfo = &myDbmlMmbNtryCartInfo
	reply.DbmlCartBrd = &myDbmlCartBrd
	reply.DbmlMmbNtryCartAdminInfo = &myDbmlMmbNtryCartAdminInfo
	reply.DbmlCartMmbGrd = &myDbmlCartMmbGrd
	reply.DbmlCartBrdAuthInfo = &myDbmlCartBrdAuthInfo
	reply.DbmlSscrpPlan = &myDbmlSscrpPlan
	reply.DbmlMmbSscrpPlan = &myDbmlMmbSscrpPlan

	return
}

// PostRegistration 게시물 등록 통합
// Description : encNew가 nil 이면 오류 발생함에 유의. 함수파라미터에 게시판 유형에 따라 처리됨.
//
//	pBrdTypCd는 호출한 API 가 어떤 종류의 게시판인지임.
func PostRegistrationV131(tx *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, encNew *utility.ErrNCode, pBrdTypCd string, s3Info *utility.S3Info,
	pRequest bmlmafiassc.PostRegistrationReq) (reply bmlmafiassc.PostRegistrationReply) {

	// 개설자, 운영자 확인 및 각종 처리에 필요한 정보 조회
	var (
		myDbmlCart                 dbmlmafiacart.Cart
		myDbmlCartBrd              dbmlmafiacart.CartBrd
		myDbmlCartBrdAuthInfo      dbmlmafiacart.CartBrdAuthInfo
		myDbmlMmbNtryCartInfo      dbmlmafiacart.MmbNtryCartInfo
		myDbmlMmbNtryCartAdminInfo dbmlmafiacart.MmbNtryCartAdminInfo
		myDbmlCartMmbGrd           dbmlmafiacart.CartMmbGrd
		myDbmlSscrpPlan            dbmlmafiassc.SscrpPlan
		myDbmlMmbSscrpPlan         dbmlmafiassc.MmbSscrpPlan

		cartPost           dbmlmafiacart.CartPost
		ntryCart           dbmlmafiacart.MmbNtryCartInfo
		sscrpPlan          dbmlmafiassc.SscrpPlan
		postSscrpPlans     []dbmlmafiassc.SscrpPlan
		dbmlPostSscrpPlan  dbmlmafiassc.PostSscrpPlan
		dbmlPostSscrpPlans []dbmlmafiassc.PostSscrpPlan

		// 게시물 처리 완료 후 가장 최후에 aws 에서 삭제할 파일 경로 목록
		deleteAWSTmpFiles []UrlElement

		existsPlan, existsVot, existsFile bool

		srvrTime time.Time
		err      error
		crdValid *gorm.DB
	)

	pRequest.FileApndYn = strings.ToUpper(pRequest.FileApndYn)
	pRequest.BdyRlseYn = strings.ToUpper(pRequest.BdyRlseYn)
	pRequest.ComentRlseYn = strings.ToUpper(pRequest.ComentRlseYn)
	pRequest.VotYn = strings.ToUpper(pRequest.VotYn)
	pRequest.ComentWrtgYn = strings.ToUpper(pRequest.ComentWrtgYn)

	// 요청정보 검사
	if !IsValidYNWithEmpty(pRequest.FileApndYn) ||
		!IsValidYNWithEmpty(pRequest.BdyRlseYn) ||
		!IsValidYNWithEmpty(pRequest.ComentRlseYn) ||
		!IsValidYNWithEmpty(pRequest.VotYn) ||
		!IsValidYNWithEmpty(pRequest.ComentWrtgYn) {
		encNew.SetTag("SscrpPostReg --> pRequest.FileApndYn").
			SetErrCode(bcnmafiacommon.E000499996, bcnmafiacommon.E000499996Caus, bcnmafiacommon.E000499996Msg).
			Logs("pRequest.FileApndYn", pRequest.FileApndYn).
			Logs("pRequest.BdyRlseYn", pRequest.BdyRlseYn).
			Logs("pRequest.ComentRlseYn", pRequest.ComentRlseYn).
			Logs("pRequest.ComentRlseYn", pRequest.VotYn).
			Logs("pRequest.ComentRlseYn", pRequest.ComentWrtgYn)
		return
	}

	// 회원여부 및 카르텔 가입여부를 확인하고 카르텔, 카르텔 가입정보, 카르텔 운영자정보, 권한 그룹을 조회한 후 구독 게시물 조회 권한을 확인
	getCartNBrdNEntryCheckPostAuth(tx, pMmbInfo, encNew, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyReg,
		&myDbmlCart, &myDbmlMmbNtryCartInfo, &myDbmlCartBrd, &myDbmlMmbNtryCartAdminInfo, &myDbmlCartMmbGrd, &myDbmlCartBrdAuthInfo, &myDbmlSscrpPlan, &myDbmlMmbSscrpPlan)
	if encNew.ErrCode() != nil {
		return
	}

	// 호출된 API의 게시판 종류(pBrdTypCd)가 요청의 게시판 종류와 다를 때 오류 처리
	IsThisBoard(bcnmafiacart.BrdTypes(pBrdTypCd), myDbmlCartBrd.BrdTypCd, encNew)
	if encNew.ErrCode() != nil {
		return
	}

	// 비회원이고 공개되지 않은 게시판이라면 오류메시지 반환
	if !isJoinedCart(myDbmlMmbNtryCartInfo.CartNtryStCd) && IsFalseString(myDbmlCartBrd.RlseYn) {
		encNew.SetTag("PostRegistration --> !isJoinedCart(myDbmlMmbNtryCartInfo.CartNtryStCd) && IsFalseString(myDbmlCartBrd.RlseYn)").
			SetErrCode(bcnmafiacommon.E001201119, bcnmafiacommon.E001201119Caus, bcnmafiacommon.E001201119Msg).
			SetErr(err).
			Logs(myDbmlMmbNtryCartInfo, myDbmlCartBrd)
		return
	}

	// 첨부파일 유무
	existsFile = IsTrueString(pRequest.FileApndYn)
	// 플랜 유무
	existsPlan = IsSameString(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp)
	// 투표 유무
	existsVot = IsTrueString(pRequest.VotYn) && !IsSameString(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp)

	// 첨부파일 누락
	if existsFile {
		if len(pRequest.PostFileList) < 1 {
			encNew.SetTag("PostRegistration --> len(pRequest.PostFileList) < 1").
				SetErrCode(bcnmafiacommon.E000499997, bcnmafiacommon.E000499997Caus, bcnmafiacommon.E000499997Msg).
				Logs("pRequest.FileApndYn", pRequest.FileApndYn).
				Logs("pRequest.PostFileList", pRequest.PostFileList)
			return
		}
	}

	// 투표 누락
	if existsVot {
		if len(pRequest.VotInfo.VotEnddt) < 1 || len(pRequest.VotInfo.VotTypCd) < 1 || len(pRequest.VotList) < 1 {
			encNew.SetTag("PostRegistration --> len(pRequest.VotInfo.VotEnddt) < 1 || len(pRequest.VotInfo.VotTypCd) < 1 || len(pRequest.VotList) < 1").
				SetErrCode(bcnmafiacommon.E000499997, bcnmafiacommon.E000499997Caus, bcnmafiacommon.E000499997Msg).
				Logs("pRequest.FileApndYn", pRequest.FileApndYn).
				Logs("pRequest.PostFileList", pRequest.PostFileList)
			return
		}
	}

	// 플랜 누락
	if existsPlan {

		// 플랜이 있는 경우 게시물의 플랜목록이 없다면 오류
		if len(pRequest.PostSscrpPlanList) < 1 {
			encNew.SetTag("PostRegistration --> len(pRequest.PostSscrpPlanList) < 1").
				SetErrCode(bcnmafiacommon.E000499997, bcnmafiacommon.E000499997Caus, bcnmafiacommon.E000499997Msg).
				Logs("pRequest.PostSscrpPlanList", pRequest.PostSscrpPlanList)
			return
		}

		// 플랜 조회
		for _, v := range pRequest.PostSscrpPlanList {
			sscrpPlan.SscrpPlanNo = v.SscrpPlanNo
			postSscrpPlans = append(postSscrpPlans, sscrpPlan)
		}
		// 요청에 해당하는 카르텔 플랜조회
		crdValid = tx.Find(&postSscrpPlans, postSscrpPlans)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("PostRegistration --> Find(&postSscrpPlans, postSscrpPlans)").
				SetErrCode(bcnmafiacommon.E001701101, bcnmafiacommon.E001701101Caus, bcnmafiacommon.E001701101Msg).
				SetErr(err).
				Logs("sscrpPlan", sscrpPlan).
				Logs("postSscrpPlans", postSscrpPlans)
			return
		}
		if crdValid.RowsAffected < 1 {
			encNew.SetTag("PostRegistration --> Find(&postSscrpPlans, postSscrpPlans) crdValid.RowsAffected < 1").
				SetErrCode(bcnmafiacommon.E001701102, bcnmafiacommon.E001701102Caus, bcnmafiacommon.E001701102Msg).
				SetErr(err).
				Logs("sscrpPlan", sscrpPlan).
				Logs("postSscrpPlans", postSscrpPlans)
			return
		}
		crdValid = nil
		// encNew.Logging("PostRegistration --> Find(&postSscrpPlans, postSscrpPlans)", pRequest.PostSscrpPlanList, postSscrpPlans)
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(tx)

	// -- 게시물 등록
	cartPost.CartPostRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdPost, bcnmafiacart.SuffixRegIdPost)
	cartPost.CartBrdRegId = myDbmlCartBrd.CartBrdRegId
	cartPost.PrtsCartPostRegId = ""
	cartPost.PostLvl = 0
	cartPost.MmbRegId = pMmbInfo.MmbRegId
	cartPost.BltnNo = utility.MakeBizNumber(bcnmafiacart.PrefixString, bcnmafiacart.SuffixNumber)
	// 공지사항인 경우만 제목이 있음
	if strings.Compare(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeNoticemttrs) == 0 {
		cartPost.Title = sql.NullString{String: pRequest.PostTitle, Valid: true}
	} else {
		cartPost.Title = sql.NullString{}
	}
	cartPost.Ctt = pRequest.PostCtt
	cartPost.PostStCd = bcnmafiacart.CartPosting
	cartPost.FileApndYn = pRequest.FileApndYn
	// 구독 게시물은 투표가 없음
	if strings.Compare(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp) != 0 {
		cartPost.VotYn = pRequest.VotYn
	}
	cartPost.FileTotCnt = sql.NullInt64{Int64: int64(len(pRequest.PostFileList)), Valid: true}
	cartPost.ComentTotCnt = 0
	cartPost.Regdt = srvrTime
	cartPost.Regr = pMmbInfo.MmbRegId
	cartPost.ComentWrtgYn = bcnmafiacart.FlagY // UI상 댓글작성여부를 받는 순단이 없으므로 기본적으로 Y로 할당. 단 공지사항은 댓글작성여부를 받으므로 공지사항 등록 API에서 댓글여부를 저장해야 함.
	cartPost.SscrpPostInqYn = pRequest.BdyRlseYn
	cartPost.SscrpComentInqYn = pRequest.ComentRlseYn
	crdValid = tx.Create(&cartPost)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("PostRegistration --> Create(&cartPost)").
			SetErrCode(bcnmafiacommon.E001201082, bcnmafiacommon.E001201082Caus, bcnmafiacommon.E001201082Msg).
			SetErr(err).
			Logs(cartPost)
		return
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("PostRegistration --> Create(&cartPost) crdValid.RowsAffected < 1").
			SetErrCode(bcnmafiacommon.E001201083, bcnmafiacommon.E001201083Caus, bcnmafiacommon.E001201083Msg).
			Logs(cartPost)
		return
	}
	crdValid = nil

	// -- 첨부파일 처리
	if existsFile {
		// postFile 테이블에는 이미지를 포함한 첨부파일의 원본이 저장됨
		// PostFileThumn 테이블에는 이미지의 썸네일만 저장됨
		var (
			postFile          dbmlmafiacart.PostFile
			postFiles         []dbmlmafiacart.PostFile
			postFileThumn     dbmlmafiacart.PostFileThumn
			postFileBaseThumn dbmlmafiacart.PostFileThumn
			postFileThumns    []dbmlmafiacart.PostFileThumn

			reqPostFile bmlmafiacart.PostFileForPostChgV120
			param       postFileProcessParam

			// filename    string
			// ext         string
			filenameExt  string
			destUriNPath string // 데이터베이스를 위한 최종 저장될 경로 - 원본
			destFullUrl  string // 데이터베이스를 위한 최종 저장될 경로 - 원본
			existComCd   bool
		)

		// 요청 파일목록 기준으로 파일 및 데이터베이스 처리
		for _, v := range pRequest.PostFileList {
			reqPostFile.Init()
			reqPostFile.PostApndFileDvCd = v.PostApndFileDvCd
			reqPostFile.PostApndFileIdx = v.PostApndFileIdx
			reqPostFile.PostFileUrl = v.PostFileUrl

			// 첨부파일구분코드 검사
			existComCd, err = ExistComCd(tx, bcnmafiacart.CdGrpIdPostApndFileDv, v.PostApndFileDvCd)
			if !existComCd {
				encNew.SetTag("PostRegistration --> !existComCd").
					SetErrCode(bcnmafiacommon.E001201996, bcnmafiacommon.E001201996Caus+err.Error(), bcnmafiacommon.E001201996Msg).
					SetErr(err)
				return
			}

			param.Init()
			param.S3Info = s3Info
			param.SrvrTime = srvrTime
			param.CartNo = myDbmlCart.CartNo
			param.BrdNo = myDbmlCartBrd.BrdNo
			param.BrdTypCd = myDbmlCartBrd.BrdTypCd
			param.BltnNo = cartPost.BltnNo
			param.CartPostRegId = cartPost.CartPostRegId
			param.MmbRegId = pMmbInfo.MmbRegId
			param.ReqPostFile = reqPostFile
			param.TargetUrlElement = GetSplitFileUrl(v.PostFileUrl)

			// 썸네일 디비모델 공통
			postFileBaseThumn.InitPostFileThumn()
			postFileBaseThumn.CartPostRegId = param.CartPostRegId
			postFileBaseThumn.RegSeq = param.ReqPostFile.PostApndFileIdx
			// 이미지를 슬라이스 하지 않기 때문에 항상 0임
			postFileBaseThumn.ApndFileDvCd = param.ReqPostFile.PostApndFileDvCd
			postFileBaseThumn.FileNm = param.TargetUrlElement.FilenameExt
			postFileBaseThumn.Regdt = param.SrvrTime
			postFileBaseThumn.Regr = param.MmbRegId

			// 구독게시물 여부에 따른 분기
			// 데이터베이스에 저장할 데이터도 함께 생성해 냄
			if existsPlan {
				// 구독게시물의 버킷
				param.DestBucketName = app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketSscrpFile]
				param.DestDomainUri = utility.MakeBucketDomainUri(param.DestBucketName, app.GetConfig().AwsBucketInfoAwsRegion)

				// 원본 파일처리 - 파일을 가공
				destUriNPath, destFullUrl, filenameExt = param.CopyOriginalSscrpPostFile(encNew)
				if encNew.ErrCode() != nil {
					return
				}

				// 썸네일 처리
				if IsSameString(v.PostApndFileDvCd, bcnmafiacart.PostApndFileImg) {
					// 구독썸네일
					param.CreateThumbnailsSscrpPostFile(encNew, &postFileThumns)
					if encNew.ErrCode() != nil {
						return
					}
				}
			} else {
				// 일반게시물의 버킷
				param.DestBucketName = app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile]
				param.DestDomainUri = utility.MakeBucketDomainUri(param.DestBucketName, app.GetConfig().AwsBucketInfoAwsRegion)

				// 비구독 일반 게시물의 첨부파일 처리
				// 원본 파일처리
				destUriNPath, destFullUrl, filenameExt = param.CopyOriginalPostFile(encNew)
				if encNew.ErrCode() != nil {
					return
				}

				// 썸네일 처리
				if IsSameString(v.PostApndFileDvCd, bcnmafiacart.PostApndFileImg) {
					param.CreateThumbnailsPostFile(encNew, &postFileThumns)
					if encNew.ErrCode() != nil {
						return
					}
				}
			}

			encNew.Loggingf("PostRegistration", "destUriNPath", destUriNPath, "destFullUrl", destFullUrl, "filenameExt", filenameExt)

			// 이미지 썸네일에도 원본 저장
			if IsSameString(v.PostApndFileDvCd, bcnmafiacart.PostApndFileImg) {
				postFileThumn = postFileBaseThumn
				// 파일을 제외한 경로가 저장됨. 그래서 파일명과 조합하여 사용해야 함
				// 구독게시물의 경우는 이미지유료구분코드가 뒤에 더 추가되어야 함. 그래서 파일명과 분리된 것임
				postFileThumn.FileLogicPath = destFullUrl
				// 데이터베이스에 logic 경로가 full 경로라고 하여 프론트에서 조합해서 다운로드 요청하였을 때 파일명우 두번 들어가지 않도록 파일명을 제거함
				// postFileThumn.FileLogicPath = destUriNPath
				postFileThumn.FileNm = filenameExt
				postFileThumn.ImgThumnSeq = 1
				postFileThumn.ImgResolCd = string(bcnmafiacart.ImgResolSize1)
				postFileThumns = append(postFileThumns, postFileThumn)
			}

			// 임시디렉토리의 대상 파일을 삭제는 게시물 등록 가장 마지막에 실행
			// pParam.S3Info.DeleteObject(pParam.TargetUrlElement.PathNFile)

			// 게시물 첨부파일 정보
			postFile.InitPostFile()
			postFile.CartPostRegId = cartPost.CartPostRegId
			postFile.RegSeq = v.PostApndFileIdx
			postFile.ApndFileDvCd = v.PostApndFileDvCd
			// 기존 게시물의 호환성 문제로 전체경로를 그대로 저장
			// 구독의 경우는 이미지유료구분코드가 원본인 구독 으로 이미 경로에 포함되어 있음
			postFile.FileLogicPath = destFullUrl
			// 동영상 스트리밍 변환을 위해 상태값 초기화
			if IsSameString(v.PostApndFileDvCd, bcnmafiacart.PostApndFileVideo) {
				postFile.PostFileStCd = string(bcnmafiacart.PostFileStReq)
			}
			postFile.FileNm = filenameExt
			postFile.Regdt = srvrTime
			postFile.Regr = pMmbInfo.MmbRegId
			postFiles = append(postFiles, postFile)

			// 임시디렉토리의 파일 삭제
			// 대상 파일을 삭제 - 삭제 오류는 별도의 처리 하지 않음
			deleteAWSTmpFiles = append(deleteAWSTmpFiles, param.TargetUrlElement)
		}

		// 게시물 첨부파일 등록
		crdValid = tx.Create(&postFiles)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("PostRegistration --> Create(&postFile)").
				SetErrCode(bcnmafiacommon.E001201082, bcnmafiacommon.E001201082Caus, bcnmafiacommon.E001201082Msg).
				SetErr(err).
				Logs(postFile)
			return
		}
		if crdValid.RowsAffected < int64(len(postFiles)) {
			encNew.SetTag("PostRegistration --> Create(&postFile) crdValid.RowsAffected < int64(len(postFiles))").
				SetErrCode(bcnmafiacommon.E001201083, bcnmafiacommon.E001201083Caus, bcnmafiacommon.E001201083Msg).
				Logs(postFile).
				Logs("게시물 등록시 첨부파일 등록 실패")
			return
		}
		crdValid = nil

		// 썸네일 데이터 처리
		if len(postFileThumns) > 0 {
			// 썸네일 테이블에 저장
			crdValid = tx.Create(&postFileThumns)
			err = crdValid.Error
			if err != nil {
				encNew.SetTag("PostRegistration --> Create(&postFileThumns)").
					SetErrCode(bcnmafiacommon.E001701111, bcnmafiacommon.E001701111Caus, bcnmafiacommon.E001701111Msg).
					SetErr(err).
					Logs(postFile)
				return
			}
			if crdValid.RowsAffected < int64(len(postFileThumns)) {
				encNew.SetTag("PostRegistration --> Create(&postFileThumns) crdValid.RowsAffected < int64(len(postFileThumns))").
					SetErrCode(bcnmafiacommon.E001701112, bcnmafiacommon.E001701112Caus, bcnmafiacommon.E001701112Msg).
					Logs(postFile).
					Logs("게시물 등록시 첨부파일 등록 실패")
				return
			}
			crdValid = nil
		}
	}

	// -- 투표여부에 따른 투표정보 등록
	if existsVot {
		var (
			endDt, kstNow   time.Time
			postVot         dbmlmafiacart.PostVot
			postVotItem     dbmlmafiacart.PostVotItem
			postVotItemFile dbmlmafiacart.PostVotItemFile
		)

		// 투표종료시간
		endDt, err = time.Parse(time.RFC3339, pRequest.VotInfo.VotEnddt)
		if err != nil {
			encNew.SetTag("PostRegistration --> time.Parse(time.RFC3339, pRequest.VotInfo.VotEnddt)").
				SetErrCode(bcnmafiacommon.E001201145, bcnmafiacommon.E001201145Caus, bcnmafiacommon.E001201145Msg).
				SetErr(err).
				Logs(pRequest.VotInfo.VotEnddt)
			return
		}
		kstNow, err = utility.GetUTCNowToKSTNow()
		if err != nil {
			encNew.SetTag("PostRegistration --> GetUTCNowToKSTNow()").
				SetErrCode(bcnmafiacommon.E001201134, bcnmafiacommon.E001201134Caus, bcnmafiacommon.E001201134Msg).
				SetErr(err)
			return
		}
		// 투표종료시간이 현재시간보다 이후가 아닌 경우 오류
		if kstNow.After(endDt) {
			encNew.SetTag("PostRegistration --> kstNow.After(endDt)").
				SetErrCode(bcnmafiacommon.E001201133, bcnmafiacommon.E001201133Caus, bcnmafiacommon.E001201133Msg).Log()
			return
		}

		// 투표정보
		postVot.PostVotRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdVot, bcnmafiacart.SuffixRegIdVot)
		postVot.CartPostRegId = cartPost.CartPostRegId
		postVot.PostVotNo = utility.MakeBizNumber(bcnmafiacart.PrefixString, bcnmafiacart.SuffixNumber)
		postVot.VotTitle = pRequest.VotInfo.VotTitle
		postVot.VotEnddt = endDt
		// 투표유형코드 검사
		b, e := ExistComCd(tx, bcnmafiacart.CdGrpIdVotTyp, pRequest.VotInfo.VotTypCd)
		if !b || e != nil {
			encNew.SetTag("PostRegistration --> ExistComCd(tx, bcnmafiacart.CdGrpIdVotTyp, pRequest.VotInfo.VotTypCd)").
				SetErrCode(bcnmafiacommon.E001201996, bcnmafiacommon.E001201996Caus, bcnmafiacommon.E001201996Msg).
				SetErr(e)
			return
		}
		postVot.VotTypCd = pRequest.VotInfo.VotTypCd
		postVot.VotStCd = bcnmafiacart.VotInProgress
		postVot.Regdt = srvrTime
		postVot.Regr = pMmbInfo.MmbRegId
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrReg --> Create(&postVot)", postVot)
		// 투표정보 등록
		crdValid = tx.Create(&postVot)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("PostRegistration --> Create(&postVot)").
				SetErrCode(bcnmafiacommon.E001201096, bcnmafiacommon.E001201096Caus, bcnmafiacommon.E001201096Msg).
				SetErr(err)
			return
		}
		if crdValid.RowsAffected < 1 {
			encNew.SetTag("PostRegistration --> Create(&postVot) crdValid.RowsAffected < 1").
				SetErrCode(bcnmafiacommon.E001201097, bcnmafiacommon.E001201097Caus, bcnmafiacommon.E001201097Msg).
				Logs(postVot)
			return
		}
		crdValid = nil

		// -- 투표항목
		for i, v := range pRequest.VotList {
			// 투표정보 검사
			if len(v.VotItemNm) < 1 {
				encNew.SetTag("PostRegistration --> len(v.VotItemNm) < 1").
					SetErrCode(bcnmafiacommon.E001201995, bcnmafiacommon.E001201995Caus, bcnmafiacommon.E001201995Msg).
					Logs(v.VotItemNm)
				return
			}
			// 투표항목 정보
			postVotItem.InitPostVotItem()
			postVotItem.VotItemRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdVotItem, bcnmafiacart.SuffixRegIdVotItem)
			postVotItem.PostVotRegId = postVot.PostVotRegId
			postVotItem.VotItemNo = utility.MakeBizNumber(bcnmafiacart.PrefixString, bcnmafiacart.SuffixNumber)
			postVotItem.ItemNm = v.VotItemNm
			postVotItem.SrtSeq = int64(i)
			postVotItem.Regdt = srvrTime
			// 투표항목 등록
			crdValid = tx.Create(&postVotItem)
			err = crdValid.Error
			if err != nil {
				encNew.SetTag("PostRegistration --> Create(&postVotItem)").
					SetErrCode(bcnmafiacommon.E001201096, bcnmafiacommon.E001201096Caus, bcnmafiacommon.E001201096Msg).
					SetErr(err).
					Logs(postVotItem)
				return
			}
			if crdValid.RowsAffected < 1 {
				encNew.SetTag("PostRegistration --> Create(&postVotItem) crdValid.RowsAffected < 1").
					SetErrCode(bcnmafiacommon.E001201097, bcnmafiacommon.E001201097Caus, bcnmafiacommon.E001201097Msg).
					Logs(postVotItem)
				return
			}
			crdValid = nil

			if len(v.VotImgUrl) > 0 {
				// 투표항목의 첨부파일
				postVotItemFile.InitPostVotItemFile()
				postVotItemFile.VotItemRegId = postVotItem.VotItemRegId
				postVotItemFile.RegSeq = int64(i)

				// upload file
				postVotItemFile.FileLogicPath, err = s3Info.MoveObjectName(v.VotImgUrl, "", bcnmafiamem.FileUploadVotImg, myDbmlCart.CartNo, cartPost.BltnNo, strconv.FormatInt(postVotItemFile.RegSeq, 10))
				if err != nil {
					encNew.SetTag("PostRegistration --> s3Info.MoveObjectName()").
						SetErrCode(bcnmafiacommon.E001201082, bcnmafiacommon.E001201082Caus, bcnmafiacommon.E001201082Msg).
						SetErr(err).
						Logs(v.VotImgUrl, "", bcnmafiamem.FileUploadVotImg, myDbmlCart.CartNo, cartPost.BltnNo, strconv.FormatInt(postVotItemFile.RegSeq, 10))
					return
				}

				// url 로부터 파일명 가져오기 - 파일명 길이 제한은 필요 없으므로 가공 없이 가져옴
				postVotItemFile.FileNm, err = ExtractFilenameFromURL(postVotItemFile.FileLogicPath)
				postVotItemFile.Regdt = srvrTime
				postVotItemFile.Regr = pMmbInfo.MmbRegId
				// 투표항목의 첨부파일 등록
				crdValid = tx.Create(&postVotItemFile)
				err = crdValid.Error
				if err != nil {
					encNew.SetTag("PostRegistration --> Create(&postVotItemFile)").
						SetErrCode(bcnmafiacommon.E001201096, bcnmafiacommon.E001201096Caus, bcnmafiacommon.E001201096Msg).
						SetErr(err).
						Logs(postVotItemFile)
					return
				}
				if crdValid.RowsAffected < 1 {
					encNew.SetTag("PostRegistration --> Create(&postVotItemFile)").
						SetErrCode(bcnmafiacommon.E001201097, bcnmafiacommon.E001201097Caus, bcnmafiacommon.E001201097Msg).
						Logs(postVotItemFile)
					return
				}
				crdValid = nil

				// 삭제할 투표 임시 첨부파일
				deleteAWSTmpFiles = append(deleteAWSTmpFiles, GetSplitFileUrl(v.VotImgUrl))
			}
		}
	}

	var (
		scoreInt int64 // 카르텔 점수
		enc      *utility.ErrNCode
	)
	scoreInt, enc = GetScorAndAddHistoryV110(tx, bcnmafiacart.PostRegScor, pMmbInfo, myDbmlCart.CartRegId, srvrTime)
	utility.EncConverter(enc, encNew)
	if encNew.ErrCode() != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SscrpPostReg --> GetScorAndAddHistoryV110", encNew.TxSucess(), encNew.Name(), encNew.Error())
		// return reply, false, enc.Code(), enc.Msg()
	}

	ntryCart.CartRegId = myDbmlMmbNtryCartInfo.CartRegId
	ntryCart.MmbRegId = pMmbInfo.MmbRegId
	// 점수
	ntryCart.CartAcqsScor = myDbmlMmbNtryCartInfo.CartAcqsScor + scoreInt
	ntryCart.Moddt = &sql.NullTime{Time: srvrTime, Valid: true}
	ntryCart.Modifr = &sql.NullString{String: pMmbInfo.MmbRegId, Valid: true}
	crdValid = tx.Updates(&ntryCart)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("PostRegistration --> Updates(&ntryCart)").
			SetErrCode(bcnmafiacommon.E001201998, bcnmafiacommon.E001201998Caus, bcnmafiacommon.E001201998Msg).
			SetErr(err).
			Logs(ntryCart)
		return
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("PostRegistration --> Updates(&ntryCart) crdValid.RowsAffected < 1").
			SetErrCode(bcnmafiacommon.E001201999, bcnmafiacommon.E001201999Caus, bcnmafiacommon.E001201999Msg).
			Logs(ntryCart)
		return
	}
	crdValid = nil

	if existsPlan {
		// 플랜 게시물 연결
		for _, w := range postSscrpPlans {
			dbmlPostSscrpPlan.SscrpPlanRegId = w.SscrpPlanRegId
			dbmlPostSscrpPlan.CartPostRegId = cartPost.CartPostRegId
			dbmlPostSscrpPlan.Regdt = srvrTime
			dbmlPostSscrpPlan.Regr = pMmbInfo.MmbRegId
			dbmlPostSscrpPlans = append(dbmlPostSscrpPlans, dbmlPostSscrpPlan)
		}
		crdValid = tx.Create(&dbmlPostSscrpPlans)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("PostRegistration --> Create(&dbmlPostSscrpPlans)").
				SetErrCode(bcnmafiacommon.E001701103, bcnmafiacommon.E001701103Caus, bcnmafiacommon.E001701103Msg).
				SetErr(err).
				Logs(dbmlPostSscrpPlans)
			return
		}
		if crdValid.RowsAffected != int64(len(dbmlPostSscrpPlans)) {
			encNew.SetTag("PostRegistration --> Create(&dbmlPostSscrpPlans) crdValid.RowsAffected != int64(len(dbmlPostSscrpPlans))").
				SetErrCode(bcnmafiacommon.E001701104, bcnmafiacommon.E001701104Caus, bcnmafiacommon.E001701104Msg).
				Logs(dbmlPostSscrpPlans)
			return
		}
		crdValid = nil
	}

	// 임시파일의 버킷으로 설정
	s3Info = utility.NewS3InfoByKey(app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])
	var out *s3.DeleteObjectOutput
	// 임시파일 삭제
	for _, tpf := range deleteAWSTmpFiles {
		out, err = s3Info.DeleteObject(tpf.PathNFile)
		if err != nil {
			utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug).Loggingf("SscrpPostReg --> s3.S3Info.DeleteObject(tpf.PathNFile)", "out", out, "err", err)
		}
	}

	reply.BrdNo = myDbmlCartBrd.BrdNo
	reply.BrdTypCd = myDbmlCartBrd.BrdTypCd
	reply.BltnNo = cartPost.BltnNo

	reply.DbmlCart = &myDbmlCart
	reply.DbmlCartBrd = &myDbmlCartBrd
	reply.DbmlCartPost = &cartPost
	reply.DbmlMmbNtryCartInfo = &myDbmlMmbNtryCartInfo
	reply.DbmlCartBrd = &myDbmlCartBrd
	reply.DbmlMmbNtryCartAdminInfo = &myDbmlMmbNtryCartAdminInfo
	reply.DbmlCartMmbGrd = &myDbmlCartMmbGrd
	reply.DbmlCartBrdAuthInfo = &myDbmlCartBrdAuthInfo
	reply.DbmlSscrpPlan = &myDbmlSscrpPlan
	reply.DbmlMmbSscrpPlan = &myDbmlMmbSscrpPlan

	return
}

// PostRegistrationForStreaming 게시물 등록 통합
// Description : encNew가 nil 이면 오류 발생함에 유의. 함수파라미터에 게시판 유형에 따라 처리됨.
//
//	pBrdTypCd는 호출한 API 가 어떤 종류의 게시판인지임.
func PostRegistrationForStreamingV131(tx *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, encNew *utility.ErrNCode, pBrdTypCd string, s3Info *utility.S3Info,
	pRequest bmlmafiassc.PostRegistrationReqV130) (reply bmlmafiassc.PostRegistrationForStreamingReply) {

	// 개설자, 운영자 확인 및 각종 처리에 필요한 정보 조회
	var (
		myDbmlCart                 dbmlmafiacart.Cart
		myDbmlCartBrd              dbmlmafiacart.CartBrd
		myDbmlCartBrdAuthInfo      dbmlmafiacart.CartBrdAuthInfo
		myDbmlMmbNtryCartInfo      dbmlmafiacart.MmbNtryCartInfo
		myDbmlMmbNtryCartAdminInfo dbmlmafiacart.MmbNtryCartAdminInfo
		myDbmlCartMmbGrd           dbmlmafiacart.CartMmbGrd
		myDbmlSscrpPlan            dbmlmafiassc.SscrpPlan
		myDbmlMmbSscrpPlan         dbmlmafiassc.MmbSscrpPlan

		cartPost           dbmlmafiacart.CartPost
		cartPosts          []dbmlmafiacart.CartPost
		ntryCart           dbmlmafiacart.MmbNtryCartInfo
		sscrpPlan          dbmlmafiassc.SscrpPlan
		postSscrpPlans     []dbmlmafiassc.SscrpPlan
		dbmlPostSscrpPlan  dbmlmafiassc.PostSscrpPlan
		dbmlPostSscrpPlans []dbmlmafiassc.PostSscrpPlan

		strmVideoFileList []bmlmafiacart.StrmVideoFileList4ShtplPostRegReply // 반환할 스트리밍 파일 목록

		// 게시물 처리 완료 후 가장 최후에 aws 에서 삭제할 파일 경로 목록
		deleteAWSTmpFiles []UrlElement

		existsPlan, existsVot, existsFile bool
		postStCdForReg                    string
		prtsPostRegID, ctgrCd             string
		postLvl, postSeq                  int64

		srvrTime time.Time
		err      error
		crdValid *gorm.DB
	)

	pRequest.FileApndYn = strings.ToUpper(pRequest.FileApndYn)
	pRequest.BdyRlseYn = strings.ToUpper(pRequest.BdyRlseYn)
	pRequest.ComentRlseYn = strings.ToUpper(pRequest.ComentRlseYn)
	pRequest.VotYn = strings.ToUpper(pRequest.VotYn)
	pRequest.ComentWrtgYn = strings.ToUpper(pRequest.ComentWrtgYn)

	// 요청정보 검사
	if !IsValidYNWithEmpty(pRequest.FileApndYn) ||
		!IsValidYNWithEmpty(pRequest.BdyRlseYn) ||
		!IsValidYNWithEmpty(pRequest.ComentRlseYn) ||
		!IsValidYNWithEmpty(pRequest.VotYn) ||
		!IsValidYNWithEmpty(pRequest.ComentWrtgYn) {
		encNew.SetTag("SscrpPostReg --> pRequest.FileApndYn").
			SetErrCode(bcnmafiacommon.E000499996, bcnmafiacommon.E000499996Caus, bcnmafiacommon.E000499996Msg).
			Logs("pRequest.FileApndYn", pRequest.FileApndYn).
			Logs("pRequest.BdyRlseYn", pRequest.BdyRlseYn).
			Logs("pRequest.ComentRlseYn", pRequest.ComentRlseYn).
			Logs("pRequest.ComentRlseYn", pRequest.VotYn).
			Logs("pRequest.ComentRlseYn", pRequest.ComentWrtgYn)
		return
	}

	// 회원여부 및 카르텔 가입여부를 확인하고 카르텔, 카르텔 가입정보, 카르텔 운영자정보, 권한 그룹을 조회한 후 구독 게시물 조회 권한을 확인
	getCartNBrdNEntryCheckPostAuth(tx, pMmbInfo, encNew, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyReg,
		&myDbmlCart, &myDbmlMmbNtryCartInfo, &myDbmlCartBrd, &myDbmlMmbNtryCartAdminInfo, &myDbmlCartMmbGrd, &myDbmlCartBrdAuthInfo, &myDbmlSscrpPlan, &myDbmlMmbSscrpPlan)
	if encNew.ErrCode() != nil {
		return
	}

	// 호출된 API의 게시판 종류(pBrdTypCd)가 요청의 게시판 종류와 다를 때 오류 처리
	IsThisBoard(bcnmafiacart.BrdTypes(pBrdTypCd), myDbmlCartBrd.BrdTypCd, encNew)
	if encNew.ErrCode() != nil {
		return
	}

	// 비회원이고 공개되지 않은 게시판이라면 오류메시지 반환
	if !isJoinedCart(myDbmlMmbNtryCartInfo.CartNtryStCd) && IsFalseString(myDbmlCartBrd.RlseYn) {
		encNew.SetTag("PostRegistration --> !isJoinedCart(myDbmlMmbNtryCartInfo.CartNtryStCd) && IsFalseString(myDbmlCartBrd.RlseYn)").
			SetErrCode(bcnmafiacommon.E001201119, bcnmafiacommon.E001201119Caus, bcnmafiacommon.E001201119Msg).
			SetErr(err).
			Logs(myDbmlMmbNtryCartInfo, myDbmlCartBrd)
		return
	}

	// 첨부파일 유무
	existsFile = IsTrueString(pRequest.FileApndYn)
	// 플랜 유무
	existsPlan = IsSameString(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp)
	// 투표 유무
	existsVot = IsTrueString(pRequest.VotYn) && !IsSameString(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp)
	// 게시물 등록시 기본적인 상태는 게시중
	postStCdForReg = bcnmafiacart.CartPosting

	// 첨부파일 누락
	if existsFile {
		if len(pRequest.PostFileList) < 1 {
			encNew.SetTag("PostRegistration --> len(pRequest.PostFileList) < 1").
				SetErrCode(bcnmafiacommon.E000499997, bcnmafiacommon.E000499997Caus, bcnmafiacommon.E000499997Msg).
				Logs("pRequest.FileApndYn", pRequest.FileApndYn).
				Logs("pRequest.PostFileList", pRequest.PostFileList)
			return
			// 동영상이 변환중이더라도 '게시중'인 상태로 두어서 조회할 수 있게 해야 함.
			// } else {
			//	// 요청정보에 동영상이 하나라도 존재한다면 동영상 처리 필요
			//	for _, f := range pRequest.PostFileList {
			//		if IsSameString(f.PostApndFileDvCd, bcnmafiacart.PostApndFileVideo) {
			//			// 게시물 첨부파일에 동영상이 있다면 상태는 변환중으로 변경
			//			postStCdForReg = bcnmafiacart.CartPostConvertingMedia
			//			continue
			//		}
			//	}
		}
	}

	// 투표 누락
	if existsVot {
		if len(pRequest.VotInfo.VotEnddt) < 1 || len(pRequest.VotInfo.VotTypCd) < 1 || len(pRequest.VotList) < 1 {
			encNew.SetTag("PostRegistration --> len(pRequest.VotInfo.VotEnddt) < 1 || len(pRequest.VotInfo.VotTypCd) < 1 || len(pRequest.VotList) < 1").
				SetErrCode(bcnmafiacommon.E000499997, bcnmafiacommon.E000499997Caus, bcnmafiacommon.E000499997Msg).
				Logs("pRequest.FileApndYn", pRequest.FileApndYn).
				Logs("pRequest.PostFileList", pRequest.PostFileList)
			return
		}
	}

	// 플랜 누락
	if existsPlan {

		// 플랜이 있는 경우 게시물의 플랜목록이 없다면 오류
		if len(pRequest.PostSscrpPlanList) < 1 {
			encNew.SetTag("PostRegistration --> len(pRequest.PostSscrpPlanList) < 1").
				SetErrCode(bcnmafiacommon.E000499997, bcnmafiacommon.E000499997Caus, bcnmafiacommon.E000499997Msg).
				Logs("pRequest.PostSscrpPlanList", pRequest.PostSscrpPlanList)
			return
		}

		// 플랜 조회
		for _, v := range pRequest.PostSscrpPlanList {
			sscrpPlan.SscrpPlanNo = v.SscrpPlanNo
			postSscrpPlans = append(postSscrpPlans, sscrpPlan)
		}
		// 요청에 해당하는 카르텔 플랜조회
		crdValid = tx.Find(&postSscrpPlans, postSscrpPlans)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("PostRegistration --> Find(&postSscrpPlans, postSscrpPlans)").
				SetErrCode(bcnmafiacommon.E001701101, bcnmafiacommon.E001701101Caus, bcnmafiacommon.E001701101Msg).
				SetErr(err).
				Logs("sscrpPlan", sscrpPlan).
				Logs("postSscrpPlans", postSscrpPlans)
			return
		}
		if crdValid.RowsAffected < 1 {
			encNew.SetTag("PostRegistration --> Find(&postSscrpPlans, postSscrpPlans) crdValid.RowsAffected < 1").
				SetErrCode(bcnmafiacommon.E001701102, bcnmafiacommon.E001701102Caus, bcnmafiacommon.E001701102Msg).
				SetErr(err).
				Logs("sscrpPlan", sscrpPlan).
				Logs("postSscrpPlans", postSscrpPlans)
			return
		}
		crdValid = nil
		// encNew.Logging("PostRegistration --> Find(&postSscrpPlans, postSscrpPlans)", pRequest.PostSscrpPlanList, postSscrpPlans)
	}

	// 동영상 관련 등록할 정보들 초기화
	prtsPostRegID = ""
	postLvl = 0
	ctgrCd = ""
	postSeq = 0

	// 동영상 게시물의 요청정보 검증
	if len(pRequest.PrtsPostNo) > 0 || len(pRequest.CtgrCd) > 0 || pRequest.PostLvl > 0 {

		// 부모 게시물이 있을 때
		if len(pRequest.PrtsPostNo) > 0 {
			// 시리즈가 아니면 오류
			if !IsSameString(pRequest.CtgrCd, bcnmafiacart.PostCatgyMTVSers) {
				if len(pRequest.PrtsPostNo) < 1 {
					encNew.SetTag("PostRegistration --> len(pRequest.PrtsPostNo) > 0").
						SetErrCode(bcnmafiacommon.E002500006, bcnmafiacommon.E002500006Caus, bcnmafiacommon.E002500006Msg).Log()
					return
				}
			}

			// 게시물 레벨이 없다면 오류
			if pRequest.PostLvl < 1 {
				if len(pRequest.PrtsPostNo) < 1 {
					encNew.SetTag("PostRegistration --> len(pRequest.PrtsPostNo) > 0").
						SetErrCode(bcnmafiacommon.E002500007, bcnmafiacommon.E002500007Caus, bcnmafiacommon.E002500007Msg).Log()
					return
				}
			}
		}

		// 게시물 레벨은 게시물 대표 카테고리 코드가 시리즈인 경우만 값이 있으므로 검사
		if pRequest.PostLvl > 1 {
			// 부모게시물이 없다면 오류
			if len(pRequest.PrtsPostNo) < 1 {
				encNew.SetTag("PostRegistration --> pRequest.PostLvl > 1").
					SetErrCode(bcnmafiacommon.E002500004, bcnmafiacommon.E002500004Caus, bcnmafiacommon.E002500004Msg).Log()
				return
			}
		} else {
			// 게시물 레벨이 0 또는 1인 경우는 상위 게시물이 존재할 수 없음
			if len(pRequest.PrtsPostNo) > 0 {
				encNew.SetTag("PostRegistration --> pRequest.PostLvl < 2").
					SetErrCode(bcnmafiacommon.E002500005, bcnmafiacommon.E002500005Caus, bcnmafiacommon.E002500005Msg).Log()
				return
			}
		}

		// 시리즈인 경우에만 검증
		if IsSameString(pRequest.CtgrCd, bcnmafiacart.PostCatgyMTVSers) {

			// 부모 게시물의 등록아이디 구하기
			if len(pRequest.PrtsPostNo) > 0 {
				cartPost.BltnNo = pRequest.PrtsPostNo
				crdValid = tx.Find(&cartPost, cartPost)
				err = crdValid.Error
				if err != nil {
					encNew.SetTag("PostRegistration --> Find pRequest.PrtsPostNo").
						SetErrCode(bcnmafiacommon.E002500001, bcnmafiacommon.E002500001Caus, bcnmafiacommon.E002500001Msg).
						SetErr(err).
						Logs("cartPost", cartPost)
					return
				}
				if crdValid.RowsAffected < 1 {
					encNew.SetTag("PostRegistration --> Find pRequest.PrtsPostNo").
						SetErrCode(bcnmafiacommon.E002500002, bcnmafiacommon.E002500002Caus, bcnmafiacommon.E002500002Msg).
						Logs("cartPost", cartPost)
					return
				}
				// 부모게시물등록아이디
				prtsPostRegID = cartPost.CartPostRegId
				cartPost.InitCartPost()
				crdValid = nil

				// 삭제된 게시물에 하위 게시물 추가 시도
				if IsSameString(cartPost.PostStCd, bcnmafiacart.CartPostDeleted) {
					encNew.SetTag("PostRegistration --> Find pRequest.PrtsPostNo").
						SetErrCode(bcnmafiacommon.E002500008, bcnmafiacommon.E002500008Caus, bcnmafiacommon.E002500008Msg).
						Logs("cartPost", cartPost)
					return
				}

				// 부모게시물 하위의 게시물 수 구하기
				crdValid = tx.Model(cartPost).
					Where(`prts_cart_post_reg_id = ?`, prtsPostRegID).
					Where(`post_st_cd != ?`, bcnmafiacart.CartPostDeleted).
					Find(&cartPosts)
				err = crdValid.Error
				if err != nil {
					encNew.SetTag("PostRegistration --> Find pRequest.PrtsPostNo").
						SetErrCode(bcnmafiacommon.E002500003, bcnmafiacommon.E002500003Caus, bcnmafiacommon.E002500003Msg).
						SetErr(err).
						Logs("cartPost", cartPost)
					return
				}
				// 하위 게시물 수 + 1 = 추가할 하위 게시물의 정렬번호
				postSeq = crdValid.RowsAffected + 1
				cartPost.InitCartPost()
				crdValid = nil
			}
			postLvl = pRequest.PostLvl
			ctgrCd = pRequest.CtgrCd
		} else if IsSameString(pRequest.CtgrCd, bcnmafiacart.PostCatgyMTVShrt) {
			prtsPostRegID = ""
			postLvl = 0
			ctgrCd = pRequest.CtgrCd
			postSeq = 0
		} else {
			prtsPostRegID = ""
			postLvl = 0
			ctgrCd = ""
			postSeq = 0
		}
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(tx)

	// -- 게시물 등록
	cartPost.CartPostRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdPost, bcnmafiacart.SuffixRegIdPost)
	cartPost.CartBrdRegId = myDbmlCartBrd.CartBrdRegId
	cartPost.PrtsCartPostRegId = ""
	cartPost.PostLvl = 0
	cartPost.MmbRegId = pMmbInfo.MmbRegId
	cartPost.PrtsCartPostRegId = prtsPostRegID
	cartPost.PostLvl = postLvl
	cartPost.PostRpsCtgrCd = ctgrCd
	cartPost.SrtSeq = postSeq
	cartPost.BltnNo = utility.MakeBizNumber(bcnmafiacart.PrefixString, bcnmafiacart.SuffixNumber)
	cartPost.Title = sql.NullString{String: pRequest.PostTitle, Valid: true}
	cartPost.Ctt = pRequest.PostCtt
	cartPost.PostStCd = postStCdForReg
	cartPost.FileApndYn = pRequest.FileApndYn
	// 구독 게시물은 투표가 없음
	if strings.Compare(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp) != 0 {
		cartPost.VotYn = pRequest.VotYn
	}
	cartPost.FileTotCnt = sql.NullInt64{Int64: int64(len(pRequest.PostFileList)), Valid: true}
	cartPost.ComentTotCnt = 0
	cartPost.Regdt = srvrTime
	cartPost.Regr = pMmbInfo.MmbRegId
	cartPost.ComentWrtgYn = bcnmafiacart.FlagY // UI상 댓글작성여부를 받는 순단이 없으므로 기본적으로 Y로 할당. 단 공지사항은 댓글작성여부를 받으므로 공지사항 등록 API에서 댓글여부를 저장해야 함.
	cartPost.SscrpPostInqYn = pRequest.BdyRlseYn
	cartPost.SscrpComentInqYn = pRequest.ComentRlseYn
	crdValid = tx.Create(&cartPost)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("PostRegistration --> Create(&cartPost)").
			SetErrCode(bcnmafiacommon.E001201082, bcnmafiacommon.E001201082Caus, bcnmafiacommon.E001201082Msg).
			SetErr(err).
			Logs(cartPost)
		return
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("PostRegistration --> Create(&cartPost) crdValid.RowsAffected < 1").
			SetErrCode(bcnmafiacommon.E001201083, bcnmafiacommon.E001201083Caus, bcnmafiacommon.E001201083Msg).
			Logs(cartPost)
		return
	}
	crdValid = nil

	// -- 첨부파일 처리
	if existsFile {
		// postFile 테이블에는 이미지를 포함한 첨부파일의 원본이 저장됨
		// PostFileThumn 테이블에는 이미지의 썸네일만 저장됨
		var (
			postFile          dbmlmafiacart.PostFile
			postFiles         []dbmlmafiacart.PostFile
			postFileThumn     dbmlmafiacart.PostFileThumn
			postFileBaseThumn dbmlmafiacart.PostFileThumn
			postFileThumns    []dbmlmafiacart.PostFileThumn

			reqPostFile bmlmafiacart.PostFileForPostChgV120
			param       postFileProcessParam

			presignedRequestInfo bmlmafiacart.PresignedRequestInfo
			strmVideoObjectTag   bmlmafiacart.StrmVideoObjectTag
			strmVideoFile        bmlmafiacart.StrmVideoFileList4ShtplPostRegReply

			// filename    string
			// ext         string
			filenameExt  string
			destUriNPath string // 데이터베이스를 위한 최종 저장될 경로 - 원본
			destFullUrl  string // 데이터베이스를 위한 최종 저장될 경로 - 원본
			existComCd   bool
		)

		// 요청 파일목록 기준으로 파일 및 데이터베이스 처리
		for _, v := range pRequest.PostFileList {
			reqPostFile.Init()
			reqPostFile.PostApndFileDvCd = v.PostApndFileDvCd
			reqPostFile.PostApndFileIdx = v.PostApndFileIdx
			reqPostFile.PostFileUrl = v.PostFileUrl

			// 첨부파일구분코드 검사
			existComCd, err = ExistComCd(tx, bcnmafiacart.CdGrpIdPostApndFileDv, v.PostApndFileDvCd)
			if !existComCd {
				encNew.SetTag("PostRegistration --> !existComCd").
					SetErrCode(bcnmafiacommon.E001201996, bcnmafiacommon.E001201996Caus+err.Error(), bcnmafiacommon.E001201996Msg).
					SetErr(err)
				return
			}

			param.Init()
			param.S3Info = s3Info
			param.SrvrTime = srvrTime
			param.CartNo = myDbmlCart.CartNo
			param.BrdNo = myDbmlCartBrd.BrdNo
			param.BrdTypCd = myDbmlCartBrd.BrdTypCd
			param.BltnNo = cartPost.BltnNo
			param.CartPostRegId = cartPost.CartPostRegId
			param.MmbRegId = pMmbInfo.MmbRegId
			param.ReqPostFile = reqPostFile
			param.TargetUrlElement = GetSplitFileUrl(v.PostFileUrl)

			// 썸네일 디비모델 공통
			postFileBaseThumn.InitPostFileThumn()
			postFileBaseThumn.CartPostRegId = param.CartPostRegId
			postFileBaseThumn.RegSeq = param.ReqPostFile.PostApndFileIdx
			// 이미지를 슬라이스 하지 않기 때문에 항상 0임
			postFileBaseThumn.ApndFileDvCd = param.ReqPostFile.PostApndFileDvCd
			postFileBaseThumn.FileNm = param.TargetUrlElement.FilenameExt
			postFileBaseThumn.Regdt = param.SrvrTime
			postFileBaseThumn.Regr = param.MmbRegId

			// 구독게시물 여부에 따른 분기
			// 데이터베이스에 저장할 데이터도 함께 생성해 냄
			if existsPlan {
				// 구독게시물의 버킷
				param.DestBucketName = app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketSscrpFile]
				param.DestDomainUri = utility.MakeBucketDomainUri(param.DestBucketName, app.GetConfig().AwsBucketInfoAwsRegion)

				// TODO 동영상인 경우만 별도로 처리
				if IsSameString(v.PostApndFileDvCd, bcnmafiacart.PostApndFileVideo) {

					{ // 미디어 컨버터로부터 업로드할 s3 저장소의 경로(Presigned URL) 받아오기
						// 스트리밍 비디오 객체 태그
						strmVideoObjectTag.Init()
						strmVideoObjectTag.CartNo = pRequest.CartNo
						strmVideoObjectTag.BrdNo = pRequest.BrdNo
						strmVideoObjectTag.BrdTypCd = pBrdTypCd
						strmVideoObjectTag.BltnNo = cartPost.BltnNo
						strmVideoObjectTag.PostFileNo = utility.MakeBizNumber(bcnmafiacart.PrefixPostFile, bcnmafiacart.SuffixNo17)
						strmVideoObjectTag.SetVideoWidth(v.CttMetaData.CttOrgResolWdth)
						strmVideoObjectTag.SetVideoHeight(v.CttMetaData.CttOrgResolHght)
						// 첨부파일 경로가 파일명임
						presignedRequestInfo, err = getPresignedUrlForCartVideoUpldV2(pBrdTypCd, v.PostFileUrl, strmVideoObjectTag)
						if err != nil {
							encNew.SetTag("SscrpPostReg --> getPresignedUrlForCartVideoUpldV2()").
								SetErrCode(bcnmafiacommon.E002400002, bcnmafiacommon.E002400002Caus, bcnmafiacommon.E002400002Msg).
								SetErr(err).
								Logfs("pBrdTypCd", pBrdTypCd, "v.PostFileUrl", v.PostFileUrl, "strmVideoObjectTag", strmVideoObjectTag)
						}
					}

					destFullUrl = presignedRequestInfo.UpldUrl
					filenameExt = v.PostFileUrl
				} else {
					// 원본 파일처리 - 파일을 가공
					destUriNPath, destFullUrl, filenameExt = param.CopyOriginalSscrpPostFile(encNew)
					if encNew.ErrCode() != nil {
						return
					}

					// 썸네일 처리
					if IsSameString(v.PostApndFileDvCd, bcnmafiacart.PostApndFileImg) {
						// 구독썸네일
						param.CreateThumbnailsSscrpPostFile(encNew, &postFileThumns)
						if encNew.ErrCode() != nil {
							return
						}
					}
				}
			} else {
				// 일반게시물의 버킷
				param.DestBucketName = app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile]
				param.DestDomainUri = utility.MakeBucketDomainUri(param.DestBucketName, app.GetConfig().AwsBucketInfoAwsRegion)

				// TODO 동영상인 경우만 별도로 처리
				if IsSameString(v.PostApndFileDvCd, bcnmafiacart.PostApndFileVideo) {

					{ // 미디어 컨버터로부터 업로드할 s3 저장소의 경로(Presigned URL) 받아오기
						// 스트리밍 비디오 객체 태그
						strmVideoObjectTag.Init()
						strmVideoObjectTag.CartNo = pRequest.CartNo
						strmVideoObjectTag.BrdNo = pRequest.BrdNo
						strmVideoObjectTag.BrdTypCd = pBrdTypCd
						strmVideoObjectTag.BltnNo = cartPost.BltnNo
						strmVideoObjectTag.PostFileNo = utility.MakeBizNumber(bcnmafiacart.PrefixPostFile, bcnmafiacart.SuffixNo17)
						strmVideoObjectTag.SetVideoWidth(v.CttMetaData.CttOrgResolWdth)
						strmVideoObjectTag.SetVideoHeight(v.CttMetaData.CttOrgResolHght)
						// 첨부파일 경로가 파일명임
						presignedRequestInfo, err = getPresignedUrlForCartVideoUpldV2(pBrdTypCd, v.PostFileUrl, strmVideoObjectTag)
						if err != nil {
							encNew.SetTag("SscrpPostReg --> getPresignedUrlForCartVideoUpldV2()").
								SetErrCode(bcnmafiacommon.E002400002, bcnmafiacommon.E002400002Caus, bcnmafiacommon.E002400002Msg).
								SetErr(err).
								Logfs("pBrdTypCd", pBrdTypCd, "v.PostFileUrl", v.PostFileUrl, "strmVideoObjectTag", strmVideoObjectTag)
						}
					}

					destFullUrl = presignedRequestInfo.UpldUrl
					filenameExt = v.PostFileUrl
				} else {
					// 비구독 일반 게시물의 첨부파일 처리
					// 원본 파일처리
					destUriNPath, destFullUrl, filenameExt = param.CopyOriginalPostFile(encNew)
					if encNew.ErrCode() != nil {
						return
					}

					// 썸네일 처리
					if IsSameString(v.PostApndFileDvCd, bcnmafiacart.PostApndFileImg) {
						param.CreateThumbnailsPostFile(encNew, &postFileThumns)
						if encNew.ErrCode() != nil {
							return
						}
					}
				}
			}

			encNew.Loggingf("PostRegistration", "destUriNPath", destUriNPath, "destFullUrl", destFullUrl, "filenameExt", filenameExt)

			// 이미지 썸네일에도 원본 저장
			if IsSameString(v.PostApndFileDvCd, bcnmafiacart.PostApndFileImg) {
				postFileThumn = postFileBaseThumn
				// 파일을 제외한 경로가 저장됨. 그래서 파일명과 조합하여 사용해야 함
				// 구독게시물의 경우는 이미지유료구분코드가 뒤에 더 추가되어야 함. 그래서 파일명과 분리된 것임
				postFileThumn.FileLogicPath = destFullUrl
				// 데이터베이스에 logic 경로가 full 경로라고 하여 프론트에서 조합해서 다운로드 요청하였을 때 파일명우 두번 들어가지 않도록 파일명을 제거함
				// postFileThumn.FileLogicPath = destUriNPath
				postFileThumn.FileNm = filenameExt
				postFileThumn.ImgThumnSeq = 1
				postFileThumn.ImgResolCd = string(bcnmafiacart.ImgResolSize1)
				postFileThumns = append(postFileThumns, postFileThumn)
			}

			// 임시디렉토리의 대상 파일을 삭제는 게시물 등록 가장 마지막에 실행
			// pParam.S3Info.DeleteObject(pParam.TargetUrlElement.PathNFile)

			// 게시물 첨부파일 정보
			postFile.InitPostFile()
			postFile.CartPostRegId = cartPost.CartPostRegId
			postFile.RegSeq = v.PostApndFileIdx
			postFile.ApndFileDvCd = v.PostApndFileDvCd
			// 기존 게시물의 호환성 문제로 전체경로를 그대로 저장
			// 구독의 경우는 이미지유료구분코드가 원본인 구독 으로 이미 경로에 포함되어 있음
			postFile.FileLogicPath = destFullUrl
			// 동영상 스트리밍 변환을 위해 상태값 초기화
			if IsSameString(v.PostApndFileDvCd, bcnmafiacart.PostApndFileVideo) {
				postFile.PostFileStCd = string(bcnmafiacart.PostFileStReq)
			}
			postFile.PostFileNo = strmVideoObjectTag.PostFileNo
			postFile.FileNm = filenameExt
			postFile.Regdt = srvrTime
			postFile.Regr = pMmbInfo.MmbRegId
			postFiles = append(postFiles, postFile)

			// 임시디렉토리의 파일 삭제
			// 대상 파일을 삭제 - 삭제 오류는 별도의 처리 하지 않음
			deleteAWSTmpFiles = append(deleteAWSTmpFiles, param.TargetUrlElement)

			// 동영상인 경우 메타데이터 생성
			if IsSameString(reqPostFile.PostApndFileDvCd, bcnmafiacart.PostApndFileVideo) {
				strmVideoFile.StrmVideoFileIdx = postFile.RegSeq
				strmVideoFile.StrmVideoFileUrl = postFile.FileLogicPath
				strmVideoFile.StrmVideoUpldHeadr = presignedRequestInfo.Header
				strmVideoFileList = append(strmVideoFileList, strmVideoFile)
			}
		}

		// 게시물 첨부파일 등록
		crdValid = tx.Create(&postFiles)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("PostRegistration --> Create(&postFile)").
				SetErrCode(bcnmafiacommon.E001201082, bcnmafiacommon.E001201082Caus, bcnmafiacommon.E001201082Msg).
				SetErr(err).
				Logs(postFile)
			return
		}
		if crdValid.RowsAffected < int64(len(postFiles)) {
			encNew.SetTag("PostRegistration --> Create(&postFile) crdValid.RowsAffected < int64(len(postFiles))").
				SetErrCode(bcnmafiacommon.E001201083, bcnmafiacommon.E001201083Caus, bcnmafiacommon.E001201083Msg).
				Logs(postFile).
				Logs("게시물 등록시 첨부파일 등록 실패")
			return
		}
		crdValid = nil

		// 썸네일 데이터 처리
		if len(postFileThumns) > 0 {
			// 썸네일 테이블에 저장
			crdValid = tx.Create(&postFileThumns)
			err = crdValid.Error
			if err != nil {
				encNew.SetTag("PostRegistration --> Create(&postFileThumns)").
					SetErrCode(bcnmafiacommon.E001701111, bcnmafiacommon.E001701111Caus, bcnmafiacommon.E001701111Msg).
					SetErr(err).
					Logs(postFile)
				return
			}
			if crdValid.RowsAffected < int64(len(postFileThumns)) {
				encNew.SetTag("PostRegistration --> Create(&postFileThumns) crdValid.RowsAffected < int64(len(postFileThumns))").
					SetErrCode(bcnmafiacommon.E001701112, bcnmafiacommon.E001701112Caus, bcnmafiacommon.E001701112Msg).
					Logs(postFile).
					Logs("게시물 등록시 첨부파일 등록 실패")
				return
			}
			crdValid = nil
		}
	}

	// -- 투표여부에 따른 투표정보 등록
	if existsVot {
		var (
			endDt, kstNow   time.Time
			postVot         dbmlmafiacart.PostVot
			postVotItem     dbmlmafiacart.PostVotItem
			postVotItemFile dbmlmafiacart.PostVotItemFile
		)

		// 투표종료시간
		endDt, err = time.Parse(time.RFC3339, pRequest.VotInfo.VotEnddt)
		if err != nil {
			encNew.SetTag("PostRegistration --> time.Parse(time.RFC3339, pRequest.VotInfo.VotEnddt)").
				SetErrCode(bcnmafiacommon.E001201145, bcnmafiacommon.E001201145Caus, bcnmafiacommon.E001201145Msg).
				SetErr(err).
				Logs(pRequest.VotInfo.VotEnddt)
			return
		}
		// 투표종료시간이 현재시간보다 이후가 아닌 경우 오류
		if kstNow.After(endDt) {
			encNew.SetTag("PostRegistration --> kstNow.After(endDt)").
				SetErrCode(bcnmafiacommon.E001201133, bcnmafiacommon.E001201133Caus, bcnmafiacommon.E001201133Msg).Log()
			return
		}

		// 투표정보
		postVot.PostVotRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdVot, bcnmafiacart.SuffixRegIdVot)
		postVot.CartPostRegId = cartPost.CartPostRegId
		postVot.PostVotNo = utility.MakeBizNumber(bcnmafiacart.PrefixString, bcnmafiacart.SuffixNumber)
		postVot.VotTitle = pRequest.VotInfo.VotTitle
		postVot.VotEnddt = endDt
		// 투표유형코드 검사
		b, e := ExistComCd(tx, bcnmafiacart.CdGrpIdVotTyp, pRequest.VotInfo.VotTypCd)
		if !b || e != nil {
			encNew.SetTag("PostRegistration --> ExistComCd(tx, bcnmafiacart.CdGrpIdVotTyp, pRequest.VotInfo.VotTypCd)").
				SetErrCode(bcnmafiacommon.E001201996, bcnmafiacommon.E001201996Caus, bcnmafiacommon.E001201996Msg).
				SetErr(e)
			return
		}
		postVot.VotTypCd = pRequest.VotInfo.VotTypCd
		postVot.VotStCd = bcnmafiacart.VotInProgress
		postVot.Regdt = srvrTime
		postVot.Regr = pMmbInfo.MmbRegId
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "CartNotiMttrReg --> Create(&postVot)", postVot)
		// 투표정보 등록
		crdValid = tx.Create(&postVot)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("PostRegistration --> Create(&postVot)").
				SetErrCode(bcnmafiacommon.E001201096, bcnmafiacommon.E001201096Caus, bcnmafiacommon.E001201096Msg).
				SetErr(err)
			return
		}
		if crdValid.RowsAffected < 1 {
			encNew.SetTag("PostRegistration --> Create(&postVot) crdValid.RowsAffected < 1").
				SetErrCode(bcnmafiacommon.E001201097, bcnmafiacommon.E001201097Caus, bcnmafiacommon.E001201097Msg).
				Logs(postVot)
			return
		}
		crdValid = nil

		// -- 투표항목
		for i, v := range pRequest.VotList {
			// 투표정보 검사
			if len(v.VotItemNm) < 1 {
				encNew.SetTag("PostRegistration --> len(v.VotItemNm) < 1").
					SetErrCode(bcnmafiacommon.E001201995, bcnmafiacommon.E001201995Caus, bcnmafiacommon.E001201995Msg).
					Logs(v.VotItemNm)
				return
			}
			// 투표항목 정보
			postVotItem.InitPostVotItem()
			postVotItem.VotItemRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdVotItem, bcnmafiacart.SuffixRegIdVotItem)
			postVotItem.PostVotRegId = postVot.PostVotRegId
			postVotItem.VotItemNo = utility.MakeBizNumber(bcnmafiacart.PrefixString, bcnmafiacart.SuffixNumber)
			postVotItem.ItemNm = v.VotItemNm
			postVotItem.SrtSeq = int64(i)
			postVotItem.Regdt = srvrTime
			// 투표항목 등록
			crdValid = tx.Create(&postVotItem)
			err = crdValid.Error
			if err != nil {
				encNew.SetTag("PostRegistration --> Create(&postVotItem)").
					SetErrCode(bcnmafiacommon.E001201096, bcnmafiacommon.E001201096Caus, bcnmafiacommon.E001201096Msg).
					SetErr(err).
					Logs(postVotItem)
				return
			}
			if crdValid.RowsAffected < 1 {
				encNew.SetTag("PostRegistration --> Create(&postVotItem) crdValid.RowsAffected < 1").
					SetErrCode(bcnmafiacommon.E001201097, bcnmafiacommon.E001201097Caus, bcnmafiacommon.E001201097Msg).
					Logs(postVotItem)
				return
			}
			crdValid = nil

			if len(v.VotImgUrl) > 0 {
				// 투표항목의 첨부파일
				postVotItemFile.InitPostVotItemFile()
				postVotItemFile.VotItemRegId = postVotItem.VotItemRegId
				postVotItemFile.RegSeq = int64(i)

				// upload file
				postVotItemFile.FileLogicPath, err = s3Info.MoveObjectName(v.VotImgUrl, "", bcnmafiamem.FileUploadVotImg, myDbmlCart.CartNo, cartPost.BltnNo, strconv.FormatInt(postVotItemFile.RegSeq, 10))
				if err != nil {
					encNew.SetTag("PostRegistration --> s3Info.MoveObjectName()").
						SetErrCode(bcnmafiacommon.E001201082, bcnmafiacommon.E001201082Caus, bcnmafiacommon.E001201082Msg).
						SetErr(err).
						Logs(v.VotImgUrl, "", bcnmafiamem.FileUploadVotImg, myDbmlCart.CartNo, cartPost.BltnNo, strconv.FormatInt(postVotItemFile.RegSeq, 10))
					return
				}

				// url 로부터 파일명 가져오기 - 파일명 길이 제한은 필요 없으므로 가공 없이 가져옴
				postVotItemFile.FileNm, err = ExtractFilenameFromURL(postVotItemFile.FileLogicPath)
				postVotItemFile.Regdt = srvrTime
				postVotItemFile.Regr = pMmbInfo.MmbRegId
				// 투표항목의 첨부파일 등록
				crdValid = tx.Create(&postVotItemFile)
				err = crdValid.Error
				if err != nil {
					encNew.SetTag("PostRegistration --> Create(&postVotItemFile)").
						SetErrCode(bcnmafiacommon.E001201096, bcnmafiacommon.E001201096Caus, bcnmafiacommon.E001201096Msg).
						SetErr(err).
						Logs(postVotItemFile)
					return
				}
				if crdValid.RowsAffected < 1 {
					encNew.SetTag("PostRegistration --> Create(&postVotItemFile)").
						SetErrCode(bcnmafiacommon.E001201097, bcnmafiacommon.E001201097Caus, bcnmafiacommon.E001201097Msg).
						Logs(postVotItemFile)
					return
				}
				crdValid = nil

				// 삭제할 투표 임시 첨부파일
				deleteAWSTmpFiles = append(deleteAWSTmpFiles, GetSplitFileUrl(v.VotImgUrl))
			}
		}
	}

	var (
		scoreInt int64 // 카르텔 점수
		enc      *utility.ErrNCode
	)
	scoreInt, enc = GetScorAndAddHistoryV110(tx, bcnmafiacart.PostRegScor, pMmbInfo, myDbmlCart.CartRegId, srvrTime)
	utility.EncConverter(enc, encNew)
	if encNew.ErrCode() != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SscrpPostReg --> GetScorAndAddHistoryV110", encNew.TxSucess(), encNew.Name(), encNew.Error())
		// return reply, false, enc.Code(), enc.Msg()
	}

	ntryCart.CartRegId = myDbmlMmbNtryCartInfo.CartRegId
	ntryCart.MmbRegId = pMmbInfo.MmbRegId
	// 점수
	ntryCart.CartAcqsScor = myDbmlMmbNtryCartInfo.CartAcqsScor + scoreInt
	ntryCart.Moddt = &sql.NullTime{Time: srvrTime, Valid: true}
	ntryCart.Modifr = &sql.NullString{String: pMmbInfo.MmbRegId, Valid: true}
	crdValid = tx.Updates(&ntryCart)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("PostRegistration --> Updates(&ntryCart)").
			SetErrCode(bcnmafiacommon.E001201998, bcnmafiacommon.E001201998Caus, bcnmafiacommon.E001201998Msg).
			SetErr(err).
			Logs(ntryCart)
		return
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("PostRegistration --> Updates(&ntryCart) crdValid.RowsAffected < 1").
			SetErrCode(bcnmafiacommon.E001201999, bcnmafiacommon.E001201999Caus, bcnmafiacommon.E001201999Msg).
			Logs(ntryCart)
		return
	}
	crdValid = nil

	if existsPlan {
		// 플랜 게시물 연결
		for _, w := range postSscrpPlans {
			dbmlPostSscrpPlan.SscrpPlanRegId = w.SscrpPlanRegId
			dbmlPostSscrpPlan.CartPostRegId = cartPost.CartPostRegId
			dbmlPostSscrpPlan.Regdt = srvrTime
			dbmlPostSscrpPlan.Regr = pMmbInfo.MmbRegId
			dbmlPostSscrpPlans = append(dbmlPostSscrpPlans, dbmlPostSscrpPlan)
		}
		crdValid = tx.Create(&dbmlPostSscrpPlans)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("PostRegistration --> Create(&dbmlPostSscrpPlans)").
				SetErrCode(bcnmafiacommon.E001701103, bcnmafiacommon.E001701103Caus, bcnmafiacommon.E001701103Msg).
				SetErr(err).
				Logs(dbmlPostSscrpPlans)
			return
		}
		if crdValid.RowsAffected != int64(len(dbmlPostSscrpPlans)) {
			encNew.SetTag("PostRegistration --> Create(&dbmlPostSscrpPlans) crdValid.RowsAffected != int64(len(dbmlPostSscrpPlans))").
				SetErrCode(bcnmafiacommon.E001701104, bcnmafiacommon.E001701104Caus, bcnmafiacommon.E001701104Msg).
				Logs(dbmlPostSscrpPlans)
			return
		}
		crdValid = nil
	}

	// 임시파일의 버킷으로 설정
	s3Info = utility.NewS3InfoByKey(app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])
	var out *s3.DeleteObjectOutput
	// 임시파일 삭제
	for _, tpf := range deleteAWSTmpFiles {
		out, err = s3Info.DeleteObject(tpf.PathNFile)
		if err != nil {
			utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug).Loggingf("SscrpPostReg --> s3.S3Info.DeleteObject(tpf.PathNFile)", "out", out, "err", err)
		}
	}

	reply.BrdNo = myDbmlCartBrd.BrdNo
	reply.BrdTypCd = myDbmlCartBrd.BrdTypCd
	reply.BltnNo = cartPost.BltnNo
	reply.PrtsPostNo = pRequest.PrtsPostNo
	reply.PostLvl = pRequest.PostLvl
	reply.CtgrCd = pRequest.CtgrCd
	reply.SrtSeq = postSeq
	reply.StrmVideoFileList = strmVideoFileList

	reply.DbmlCart = &myDbmlCart
	reply.DbmlCartBrd = &myDbmlCartBrd
	reply.DbmlCartPost = &cartPost
	reply.DbmlMmbNtryCartInfo = &myDbmlMmbNtryCartInfo
	reply.DbmlCartBrd = &myDbmlCartBrd
	reply.DbmlMmbNtryCartAdminInfo = &myDbmlMmbNtryCartAdminInfo
	reply.DbmlCartMmbGrd = &myDbmlCartMmbGrd
	reply.DbmlCartBrdAuthInfo = &myDbmlCartBrdAuthInfo
	reply.DbmlSscrpPlan = &myDbmlSscrpPlan
	reply.DbmlMmbSscrpPlan = &myDbmlMmbSscrpPlan

	return
}

// SscrpPostReg : "SSC-02-002	구독 게시물 등록 요청"
// @Summary :
// @Description :
func SscrpPostReg(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiassc.SscrpPostRegReq) (
	bmlmafiassc.SscrpPostRegReply, bool, string, string) {
	var (
		reply       bmlmafiassc.SscrpPostRegReply
		commonReq   bmlmafiassc.PostRegistrationReq
		commonReply bmlmafiassc.PostRegistrationReply
		encNew      *utility.ErrNCode

		pushMsgData      bmlmafiacommon.PushMsgAL00100002
		pushMsgTrmsInfos []bmlmafiacommon.MsgTrmsInfo
		pushMsgReqInfo   map[string]string
		resultFlag       bool
		errCd, errMsg    string

		err   error
		tx    *gorm.DB
		txErr error

		s3Info *utility.S3Info
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 게시물의 첨부파일 및 투표의 첨부파일로 사용될 s3
	s3Info = utility.NewS3InfoByKey(app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])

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

	_ = utility.RecastStruct(pRequest, &commonReq)
	commonReply = PostRegistration(tx, pMmbInfo, encNew, bcnmafiacart.CartBrdTypeSscrp, s3Info, commonReq)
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

	// 트랜잭션에 영향 없이 수행됨. 누락된 알림 무시
	pushMsgData.FrndNick = pMmbInfo.Nick
	pushMsgData.CartNm = commonReply.DbmlCart.CartNm
	pushMsgData.BrdNm = commonReply.DbmlCartBrd.BrdNm
	pushMsgData.BltnatclTitle = getPushTitle(commonReply.DbmlCartPost.Title.String, commonReply.DbmlCartPost.Ctt)
	pushMsgData.CartNo = commonReply.DbmlCart.CartNo
	pushMsgData.BrdNo = commonReply.DbmlCartBrd.BrdNo
	pushMsgData.BrdTypCd = commonReply.DbmlCartBrd.BrdTypCd
	pushMsgData.BltnNo = commonReply.DbmlCartPost.BltnNo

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
					on receiver_mi.mmb_reg_id = receiver_mf.mmb_reg_id`, bcnmafiamem.MmbStJoined).
		// 웹으로만 사용하는 사용자는 디바이스가 없기 때문에 대량 메시지 전송함수 내에서 알림내역을 저장하고 있으므로 여기서 디바이스 없는 사용자도 함께 조회되어야 함.
		Joins(`left join (select * from mmb_dvic where dvic_st_cd = ?) receiver_md
					on receiver_md.mmb_reg_id = receiver_mi.mmb_reg_id`, bcnmafiamem.DvicStUsing).
		Scan(&pushMsgTrmsInfos).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SscrpPostReg --> Scan(&pushIds)", bcnmafiacommon.E001300003, bcnmafiacommon.E001300003Msg)
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SscrpPostReg -> Scan(&pushMsgTrmsInfos)", pushMsgTrmsInfos)

	resultFlag, errMsg, pushMsgReqInfo = utility.ConvertStructToMap(pushMsgData)
	if !resultFlag {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SscrpPostReg --> ConvertStructToMap(pushMsgData)", errMsg)
	}

	// Push 대량 발송
	resultFlag, errCd, errMsg = utility.MsgMassTrms(db, bcnmafiacart.NotcTyCdFrnd, pushMsgTrmsInfos, pushMsgReqInfo)
	if !resultFlag {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SscrpPostReg --> MsgMassTrms", errCd, errMsg)
	}

	reply.BrdNo = commonReply.BrdNo
	reply.BrdTypCd = commonReply.BrdTypCd
	reply.BltnNo = commonReply.BltnNo

	return reply, true, "", ""
}

// SscrpPostRegV110 : "SSC-02-002	구독 게시물 등록 요청"
// @Summary :
// @Description :
func SscrpPostRegV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiassc.SscrpPostRegReqV110) (
	bmlmafiassc.SscrpPostRegReplyV110, bool, string, string) {
	var (
		reply         bmlmafiassc.SscrpPostRegReplyV110
		commonReq     bmlmafiassc.PostRegistrationReqV130
		commonReqV100 bmlmafiassc.PostRegistrationReq
		commonReply   bmlmafiassc.PostRegistrationForStreamingReply
		encNew        *utility.ErrNCode

		pushMsgData      bmlmafiacommon.PushMsgAL00100002
		pushMsgTrmsInfos []bmlmafiacommon.MsgTrmsInfo
		pushMsgReqInfo   map[string]string
		resultFlag       bool
		errCd, errMsg    string

		err   error
		tx    *gorm.DB
		txErr error

		s3Info *utility.S3Info
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 게시물의 첨부파일 및 투표의 첨부파일로 사용될 s3
	s3Info = utility.NewS3InfoByKey(app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])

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

	_ = utility.RecastStruct(pRequest, &commonReq)
	commonReply = PostRegistrationForStreaming(tx, pMmbInfo, encNew, bcnmafiacart.CartBrdTypeSscrp, s3Info, commonReq)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}
	// 게시물 첨부파일의 임시파일 삭제
	defer func() {
		_ = utility.RecastStruct(commonReq, &commonReqV100)
		err = DeletePostTempFile(s3Info, commonReqV100.PostFileList)
		if err != nil {
			encNew.Logging("DeletePostTempFile()", err)
		}
	}()

	// 트랜잭션에 영향 없이 수행됨. 누락된 알림 무시
	pushMsgData.FrndNick = pMmbInfo.Nick
	pushMsgData.CartNm = commonReply.DbmlCart.CartNm
	pushMsgData.BrdNm = commonReply.DbmlCartBrd.BrdNm
	pushMsgData.BltnatclTitle = getPushTitle(commonReply.DbmlCartPost.Title.String, commonReply.DbmlCartPost.Ctt)
	pushMsgData.CartNo = commonReply.DbmlCart.CartNo
	pushMsgData.BrdNo = commonReply.DbmlCartBrd.BrdNo
	pushMsgData.BrdTypCd = commonReply.DbmlCartBrd.BrdTypCd
	pushMsgData.BltnNo = commonReply.DbmlCartPost.BltnNo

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
					on receiver_mi.mmb_reg_id = receiver_mf.mmb_reg_id`, bcnmafiamem.MmbStJoined).
		// 웹으로만 사용하는 사용자는 디바이스가 없기 때문에 대량 메시지 전송함수 내에서 알림내역을 저장하고 있으므로 여기서 디바이스 없는 사용자도 함께 조회되어야 함.
		Joins(`left join (select * from mmb_dvic where dvic_st_cd = ?) receiver_md
					on receiver_md.mmb_reg_id = receiver_mi.mmb_reg_id`, bcnmafiamem.DvicStUsing).
		Scan(&pushMsgTrmsInfos).Error
	if err != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SscrpPostReg --> Scan(&pushIds)", bcnmafiacommon.E001300003, bcnmafiacommon.E001300003Msg)
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SscrpPostReg -> Scan(&pushMsgTrmsInfos)", pushMsgTrmsInfos)

	resultFlag, errMsg, pushMsgReqInfo = utility.ConvertStructToMap(pushMsgData)
	if !resultFlag {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SscrpPostReg --> ConvertStructToMap(pushMsgData)", errMsg)
	}

	// Push 대량 발송
	resultFlag, errCd, errMsg = utility.MsgMassTrms(db, bcnmafiacart.NotcTyCdFrnd, pushMsgTrmsInfos, pushMsgReqInfo)
	if !resultFlag {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SscrpPostReg --> MsgMassTrms", errCd, errMsg)
	}

	reply.BrdNo = commonReply.BrdNo
	reply.BrdTypCd = commonReply.BrdTypCd
	reply.BltnNo = commonReply.BltnNo
	reply.StrmVideoFileList = commonReply.StrmVideoFileList

	return reply, true, "", ""
}

type postApndFile interface {
	CopyOriginalPostFile() (string, string)
	CreateThumbnailsPostFile() []dbmlmafiacart.PostFileThumn
	CopyOriginalSscrpPostFile() (string, string)
	CreateThumbnailsSscrpPostFile() []dbmlmafiacart.PostFileThumn
}

type postFileProcessParam struct {
	S3Info           *utility.S3Info
	SrvrTime         time.Time
	DestBucketName   string                              // 파일을 저장할 버킷명
	DestDomainUri    string                              // 파일을 저장할 버킷에 해당하는 도메인
	CartNo           string                              // 카르텔 번호
	BrdNo            string                              // 게시판 번호
	BltnNo           string                              // 게시물 번호
	BrdTypCd         string                              // 게시판유형코드
	CartPostRegId    string                              // 게시물등록아이디
	MmbRegId         string                              // 요청자회원등록아이디
	ReqPostFile      bmlmafiacart.PostFileForPostChgV120 // 요청첨부파일정보
	TargetUrlElement UrlElement                          // 요청의 fullurl 을 분해한 정보(버킷명, 리전, 경로, 등....파일명)
}

func (pParam *postFileProcessParam) Init() {
	pParam.DestBucketName = ""
	pParam.DestDomainUri = ""
	pParam.CartNo = ""
	pParam.BrdNo = ""
	pParam.BltnNo = ""
	pParam.BrdTypCd = ""
	pParam.CartPostRegId = ""
	pParam.MmbRegId = ""
	pParam.ReqPostFile = bmlmafiacart.PostFileForPostChgV120{} // 요청첨부파일정보
	pParam.TargetUrlElement = UrlElement{}                     // 요청의 fullurl 을 분해한 정보(버킷명, 리전, 경로, 등....파일명)
}

// CopyOriginalPostFile 일반 게시물첨부파일의 처리
// 임시디렉토릴에서 목적경로로 파일 복사
func (pParam *postFileProcessParam) CopyOriginalPostFile(encNew *utility.ErrNCode) (
	destUriNPath, destFullUrl, filenameExt string) {
	var (
		err           error
		exists        bool
		destPath      string
		destPathNFile string
		u             *ApndUrlElement
	)

	// 임시디렉토리의 파일이 맞는지 확인
	u = new(ApndUrlElement)
	err = u.ParseTmpFileUrl(pParam.ReqPostFile.PostFileUrl)
	if err != nil {
		encNew.SetTag("CopyOriginalPostFile --> u.ParseApndImgUrl(pParam.ReqPostFile.PostFileUrl)").
			SetErrCode(bcnmafiacommon.E001201170, bcnmafiacommon.E001201170Caus, bcnmafiacommon.E001201170Msg).
			SetErr(err).Log()
		return
	}

	// 임시디렉토리가 아니면 오류
	if !IsSameString(u.FileUploadCd, bcnmafiamem.FileUploadUpldFile) {
		encNew.SetTag("CopyOriginalPostFile --> !IsSame(u.FileUploadCd, bcnmafiamem.FileUploadUpldFile)").
			SetErrCode(bcnmafiacommon.E001201175, bcnmafiacommon.E001201175Caus, bcnmafiacommon.E001201175Msg).
			SetErr(err).Log()
		return
	}

	// 저장소 파일 처리
	// 파일구분에 따른 경로 분기 : 이미지와 이미지 외로 구분
	if IsSameString(pParam.ReqPostFile.PostApndFileDvCd, bcnmafiacart.PostApndFileImg) {
		destPath = path.Join(
			bcnmafiamem.FileUploadPostFile,      // 파일업로드코드
			pParam.CartNo,                       // 카르텔번호
			pParam.BltnNo,                       // 게시번호
			pParam.ReqPostFile.PostApndFileDvCd, // 첨부파일구분코드
			bcnmafiacart.ImgSize1)               // 이미지해상도코드(원본)
		destPathNFile = path.Join(destPath,
			pParam.TargetUrlElement.FilenameExt)
	} else {
		destPath = path.Join(
			bcnmafiamem.FileUploadPostFile,      // 파일업로드코드
			pParam.CartNo,                       // 카르텔번호
			pParam.BltnNo,                       // 게시번호
			pParam.ReqPostFile.PostApndFileDvCd) // 첨부파일구분코드
		destPathNFile = path.Join(destPath,
			pParam.TargetUrlElement.FilenameExt)
	}

	// 해당 파일 존재 유무 확인
	_, _, _, exists, err = pParam.S3Info.ExistsObject(pParam.ReqPostFile.PostFileUrl)
	if err != nil {
		encNew.SetTag("CopyOriginalPostFile --> pParam.S3Info.ExistsObject(pParam.ReqPostFile.PostFileUrl)").
			SetErrCode(bcnmafiacommon.E001201171, bcnmafiacommon.E001201171Caus, bcnmafiacommon.E001201171Msg).
			SetErr(err).Log()
		return
	}
	if !exists {
		encNew.SetTag("CopyOriginalPostFile --> pParam.S3Info.ExistsObject(pParam.ReqPostFile.PostFileUrl) !exists").
			SetErrCode(bcnmafiacommon.E001201172, bcnmafiacommon.E001201172Caus, bcnmafiacommon.E001201172Msg).Log()
		return
	}
	// 대상 파일들을 목적지 디렉토리로 복제
	_, err = pParam.S3Info.CopyObjectFilterEmptyPath(pParam.TargetUrlElement.PathNFile, destPathNFile)
	if err != nil {
		encNew.SetTag("CopyOriginalPostFile --> pParam.S3Info.CopyObjectFilterEmptyPath(pParam.TargetUrlElement.PathNFile, destPathNFile)").
			SetErrCode(bcnmafiacommon.E001201170, bcnmafiacommon.E001201170Caus, bcnmafiacommon.E001201170Msg).
			SetErr(err).Log()
		return
	}

	destUriNPath = pParam.DestDomainUri + destPath
	destFullUrl = pParam.DestDomainUri + destPathNFile
	filenameExt = pParam.TargetUrlElement.FilenameExt

	return
}

// CreateThumbnailsPostFile 일반 게시물첨부 이미지파일의 썸네일 처리
// postFileThumns 데이터베이스에 저장할 썸네일 목록
func (pParam *postFileProcessParam) CreateThumbnailsPostFile(encNew *utility.ErrNCode, postFileThumns *[]dbmlmafiacart.PostFileThumn) {
	var (
		destPath      string // uri 제외한 s3를 위한 최종 저장될 경로 - 파일명을 제외한 경로만
		destPathNFile string
		isImage       bool
		thumbnailSeq  int64 = 1

		imgConvertReply utility.ImgConvertReply

		postFileThumn       dbmlmafiacart.PostFileThumn
		postFileBaseThumn   dbmlmafiacart.PostFileThumn
		postFileSliceThumns []dbmlmafiacart.PostFileThumn

		thumbnailBaseInfo MakeThumbnailPostFileImgParam // 생성할 썸네일의 기본정보. 여기에 해상도를 추가하여 생성함수 호출

		err error
	)

	// 썸네일 디비모델 공통
	postFileBaseThumn.CartPostRegId = pParam.CartPostRegId
	postFileBaseThumn.RegSeq = pParam.ReqPostFile.PostApndFileIdx
	// 이미지를 슬라이스 하지 않기 때문에 항상 0임
	postFileBaseThumn.ImgThumnSeq = thumbnailSeq
	postFileBaseThumn.ApndFileDvCd = pParam.ReqPostFile.PostApndFileDvCd
	postFileBaseThumn.FileNm = pParam.TargetUrlElement.FilenameExt
	postFileBaseThumn.Regdt = pParam.SrvrTime
	postFileBaseThumn.Regr = pParam.MmbRegId

	// 썸네일을 저장소에서 가공하고, 데이터베이스에 저장할 모델 생성하여 슬라이스에 적재
	for x, y := range PostFileImgResolCds {
		postFileSliceThumns = nil

		// 1. 이미지 파일 검사
		// 이미지 파일인지 확인
		isImage, err = IsImageURL(pParam.ReqPostFile.PostFileUrl)
		if err != nil {
			encNew.SetTag("CreateThumbnailsPostFile --> IsImageURL(pParam.ReqPostFile.PostFileUrl)").
				SetErrCode(bcnmafiacommon.E001201173, bcnmafiacommon.E001201173Caus, bcnmafiacommon.E001201173Msg+":"+pParam.TargetUrlElement.FilenameExt).
				AddCauseMessages("컨텐츠를 확인하는 중 오류가 발생하였습니다.").
				SetErr(err).
				Log()
			return
		}
		if !isImage {
			encNew.SetTag("CreateThumbnailsPostFile --> IsImageURL(pParam.ReqPostFile.PostFileUrl) !isImage").
				SetErrCode(bcnmafiacommon.E001201174, bcnmafiacommon.E001201174Caus, bcnmafiacommon.E001201174Msg+":"+pParam.TargetUrlElement.FilenameExt).
				AddCauseMessages("입력된 URL이 이미지 파일이 아닙니다.").
				Logs(pParam.ReqPostFile.PostFileUrl)
			return
		}

		// 썸네일 모델 초기화
		postFileThumn.InitPostFileThumn()

		// 생성할 썸네일 정보
		_ = utility.RecastStruct(postFileBaseThumn, &postFileThumn)
		postFileThumn.ImgThumnSeq = thumbnailSeq
		// 다음 썸네일을 위해 증가
		thumbnailSeq += 1

		// 해상도 설정
		postFileThumn.ImgResolCd = string(x)

		destPath = path.Join(bcnmafiamem.FileUploadPostFile, // 파일업로드코드
			pParam.CartNo,                       // 카르텔번호
			pParam.BltnNo,                       // 게시번호
			pParam.ReqPostFile.PostApndFileDvCd, // 첨부파일구분코드
			string(x))                           // 이미지해상도코드

		destPathNFile = path.Join(destPath, pParam.TargetUrlElement.FilenameExt)

		// 썸네일생성함수 파라미터 설정
		thumbnailBaseInfo = MakeThumbnailPostFileImgParam{
			DestBucketName:       pParam.DestBucketName,
			DestDomainUriNPath:   pParam.DestDomainUri + "/" + destPath,
			DestDomainUriNDBPath: pParam.DestDomainUri + "/" + destPath,
			DestDir:              destPath,
			DestPathNFile:        destPathNFile,
			DestFullUrl:          pParam.DestDomainUri + destPathNFile,
			Resolution:           x,
			TargetUrlElement:     pParam.TargetUrlElement,
		}

		// 리사이즈 파일을 저장하면 안됨. 리사이즈의 슬라이스 전 파일은 슬라이스 후 슬라이스 유무에 따라서 저장됨

		// 저장소에 해당 첨부파일에 대한 썸네일 생성 및 데이터베이스 모델에 파일의 경로, 사이즈 등의 값을 채워 반환
		imgConvertReply, err = thumbnailBaseInfo.MakeResizeThumbnailPostFileImg(&postFileThumn)
		if err != nil {
			encNew.SetTag("CreateThumbnailsPostFile --> thumbnailBaseInfo.MakeResizeThumbnailPostFileImg(&postFileThumn)").
				SetErrCode(bcnmafiacommon.E001201169, bcnmafiacommon.E001201169Caus, bcnmafiacommon.E001201169Msg).
				SetErr(err)
			return
		}

		// 리사이즈한 파일의 정보는 적재하지 않음 - 슬라이스에서 적재됨. 슬라이스 여부를 판단한 뒤 슬라이스 하지 않아도 된다면 이미지 그대로를 반환하고 있기 때문
		// // 반환된 썸네일 데이터 적재
		// *postFileThumns = append(*postFileThumns, postFileThumn)

		if IsSameString(y, bcnmafiacart.FlagY) {
			// 리사이즈된 파일의 슬라이스 처리
			_, err = thumbnailBaseInfo.MakeSliceResizedThumbnailPostFileImg(imgConvertReply, &postFileBaseThumn, &postFileSliceThumns)
			if err != nil {
				encNew.SetTag("CreateThumbnailsPostFile --> thumbnailBaseInfo.MakeSliceResizedThumbnailPostFileImg(imgConvertReply, &postFileBaseThumn, &postFileSliceThumns)").
					SetErrCode(bcnmafiacommon.E001201169, bcnmafiacommon.E001201169Caus, bcnmafiacommon.E001201169Msg).
					SetErr(err)
				return
			}

			// 최종 모든 썸네일 정보를 합쳐서 반환
			*postFileThumns = append(*postFileThumns, postFileSliceThumns...)
		} else {
			// 반환된 썸네일 데이터 적재
			*postFileThumns = append(*postFileThumns, postFileThumn)
		}
	}

	return
}

// CopyOriginalSscrpPostFile 구독 게시물첨부파일의 원본 처리
// postFileThumns 데이터베이스에 저장할 썸네일 목록
func (pParam *postFileProcessParam) CopyOriginalSscrpPostFile(encNew *utility.ErrNCode) (
	destUriNPath, destFullUrl, filenameExt string) {
	var (
		destSize1Path      string // uri 및 파일명을 제외한 s3를 위한 최종 저장될 경로 - 원본
		destSize1PathNFile string // uri 제외한 s3를 위한 최종 저장될 경로 - 원본

		err error
		u   *ApndUrlElement
	)

	// 임시디렉토리의 파일이 맞는지 확인
	u = new(ApndUrlElement)
	err = u.ParseTmpFileUrl(pParam.ReqPostFile.PostFileUrl)
	if err != nil {
		encNew.SetTag("CopyOriginalSscrpPostFile --> u.ParseApndImgUrl(pParam.ReqPostFile.PostFileUrl)").
			SetErrCode(bcnmafiacommon.E001201170, bcnmafiacommon.E001201170Caus, bcnmafiacommon.E001201170Msg).
			SetErr(err).Log()
		return
	}

	// 임시디렉토리가 아니면 오류
	if !IsSameString(u.FileUploadCd, bcnmafiamem.FileUploadUpldFile) {
		encNew.SetTag("CopyOriginalSscrpPostFile --> !IsSame(u.FileUploadCd, bcnmafiamem.FileUploadUpldFile)").
			SetErrCode(bcnmafiacommon.E001201175, bcnmafiacommon.E001201175Caus, bcnmafiacommon.E001201175Msg).
			SetErr(err).Log()
		return
	}

	// 파일구분에 따른 경로 분기 : 이미지와 이미지 외로 구분
	if IsSameString(pParam.ReqPostFile.PostApndFileDvCd, bcnmafiacart.PostApndFileImg) {
		// 이미지 : 파일업로드코드	카르텔번호	게시번호	첨부파일구분코드	이미지해상도코드(원본)	유료구분코드
		destSize1Path = path.Join(bcnmafiamem.FileUploadPostFile, // 파일업로드코드
			pParam.CartNo,                       // 카르텔번호
			pParam.BltnNo,                       // 게시번호
			pParam.ReqPostFile.PostApndFileDvCd, // 첨부파일구분코드
			bcnmafiacart.ImgSize1,               // 이미지해상도코드(원본)
			string(bcnmafiacart.ImgSscrpY))      // 유료구분코드
		destSize1PathNFile = path.Join(destSize1Path,
			pParam.TargetUrlElement.FilenameExt)
	} else {
		// 이미지 외 : 파일업로드코드	카르텔번호	게시번호	첨부파일구분코드	유료구분코드
		destSize1Path = path.Join(bcnmafiamem.FileUploadPostFile, // 파일업로드코드
			pParam.CartNo,                       // 카르텔번호
			pParam.BltnNo,                       // 게시번호
			pParam.ReqPostFile.PostApndFileDvCd, // 첨부파일구분코드
			string(bcnmafiacart.ImgSscrpY))      // 유료구분코드
		destSize1PathNFile = path.Join(destSize1Path,
			pParam.TargetUrlElement.FilenameExt)
	}

	{ // 원본파일의 저장
		_, err = pParam.S3Info.CopyObjectToDifferentBucket(pParam.ReqPostFile.PostFileUrl, destSize1PathNFile, pParam.DestBucketName)
		if err != nil {
			encNew.SetTag("CopyOriginalSscrpPostFile --> pParam.S3Info.CopyObjectToDifferentBucket(pParam.ReqPostFile.PostFileUrl, destSize1PathNFile, pParam.DestBucketName)").
				SetErrCode(bcncommon.E000100009, bcncommon.E000100009Caus+err.Error(), bcncommon.E000100009Msg).
				SetErr(err)
			return
		}
	}

	destUriNPath = pParam.DestDomainUri + destSize1Path
	destFullUrl = pParam.DestDomainUri + destSize1PathNFile
	filenameExt = pParam.TargetUrlElement.FilenameExt

	return
}

// CreateThumbnailsSscrpPostFile 구독 게시물첨부 이미지파일의 썸네일 생성 처리
// postFileThumns 데이터베이스에 저장할 썸네일 목록
func (pParam *postFileProcessParam) CreateThumbnailsSscrpPostFile(encNew *utility.ErrNCode, postFileThumns *[]dbmlmafiacart.PostFileThumn) {

	var (
		destPath      string // uri 제외한 s3를 위한 최종 저장될 경로 - 파일명을 제외한 경로만
		destDBPath    string // uri 제외한 데이터베이스를 위한 경로 - destPath + 구독/일반(이미지유료구분코드)를 추가하여 파일명과 함께 다운로드 할 수 있음
		destPathNFile string
		errMsg        string
		isImage       bool

		imgConvertReply  utility.ImgConvertReply
		imgConvertReplys []utility.ImgConvertReply

		postFileThumn       dbmlmafiacart.PostFileThumn
		postFileBaseThumn   dbmlmafiacart.PostFileThumn
		postFileSliceThumns []dbmlmafiacart.PostFileThumn

		thumbnailBaseInfo MakeThumbnailPostFileImgParam // 생성할 썸네일의 기본정보. 여기에 해상도를 추가하여 생성함수 호출

		err error
	)

	// 썸네일 디비모델 공통
	postFileBaseThumn.CartPostRegId = pParam.CartPostRegId
	postFileBaseThumn.RegSeq = pParam.ReqPostFile.PostApndFileIdx
	// 이미지를 슬라이스 하지 않기 때문에 항상 0임
	postFileBaseThumn.ApndFileDvCd = pParam.ReqPostFile.PostApndFileDvCd
	postFileBaseThumn.FileNm = pParam.TargetUrlElement.FilenameExt
	postFileBaseThumn.Regdt = pParam.SrvrTime
	postFileBaseThumn.Regr = pParam.MmbRegId

	// 썸네일을 저장소에서 가공하고, 데이터베이스에 저장할 모델 생성하여 슬라이스에 적재
	for x, y := range PostFileImgResolCds {
		postFileSliceThumns = nil
		imgConvertReply.Init()
		imgConvertReplys = nil

		// 1. 이미지 파일 검사
		// 이미지 파일인지 확인
		isImage, err = IsImageURL(pParam.ReqPostFile.PostFileUrl)
		if err != nil {
			encNew.SetTag("CreateThumbnailsSscrpPostFile --> IsImageURL(pParam.ReqPostFile.PostFileUrl)").
				SetErrCode(bcnmafiacommon.E001201173, bcnmafiacommon.E001201173Caus, bcnmafiacommon.E001201173Msg+":"+pParam.TargetUrlElement.FilenameExt).
				AddCauseMessages("컨텐츠를 확인하는 중 오류가 발생하였습니다.").
				SetErr(err).
				Log()
			return
		}
		if !isImage {
			encNew.SetTag("CreateThumbnailsSscrpPostFile --> IsImageURL(pParam.ReqPostFile.PostFileUrl) !isImage").
				SetErrCode(bcnmafiacommon.E001201174, bcnmafiacommon.E001201174Caus, bcnmafiacommon.E001201174Msg+":"+pParam.TargetUrlElement.FilenameExt).
				AddCauseMessages("입력된 URL이 이미지 파일이 아닙니다.").
				SetErr(err).
				Logs(fmt.Errorf(errMsg+" %s\n", pParam.ReqPostFile.PostFileUrl))
			return
		}

		// 썸네일 모델 초기화
		postFileThumn.InitPostFileThumn()

		// 생성할 썸네일 정보
		_ = utility.RecastStruct(postFileBaseThumn, &postFileThumn)

		// 해상도 설정
		postFileThumn.ImgResolCd = string(x)

		// 데이터베이스에 저장할 경로
		destDBPath = path.Join(bcnmafiamem.FileUploadPostFile, // 파일업로드코드
			pParam.CartNo,                       // 카르텔번호
			pParam.BltnNo,                       // 게시번호
			pParam.ReqPostFile.PostApndFileDvCd, // 첨부파일구분코드
			string(x))                           // 이미지해상도코드

		// // 플랜 가입자용
		// s3 파일이 저장될 경로
		destPath = path.Join(destDBPath,
			string(bcnmafiacart.ImgSscrpY)) // 유료구분코드

		destPathNFile = path.Join(destPath, pParam.TargetUrlElement.FilenameExt)

		// 썸네일생성함수 파라미터 설정
		thumbnailBaseInfo = MakeThumbnailPostFileImgParam{
			DestBucketName:       pParam.DestBucketName,
			DestDomainUriNPath:   pParam.DestDomainUri + destPath,
			DestDomainUriNDBPath: pParam.DestDomainUri + destDBPath,
			DestDir:              destPath,
			DestPathNFile:        destPathNFile,
			DestFullUrl:          pParam.DestDomainUri + destPathNFile,
			Resolution:           x,
			TargetUrlElement:     pParam.TargetUrlElement,
		}

		{ // 썸네일 리사이즈
			// 저장소에 해당 첨부파일에 대한 썸네일 생성 및 데이터베이스 모델에 파일의 경로, 사이즈 등의 값을 채워 반환
			imgConvertReply, err = thumbnailBaseInfo.MakeResizeThumbnailPostFileImg(&postFileThumn)
			if err != nil {
				encNew.SetTag("CreateThumbnailsSscrpPostFile --> thumbnailBaseInfo.MakeResizeThumbnailPostFileImg(&postFileThumn)").
					SetErrCode(bcnmafiacommon.E001201169, bcnmafiacommon.E001201169Caus, bcnmafiacommon.E001201169Msg).
					SetErr(err)
				return
			}

			// 리사이즈한 파일의 정보는 적재하지 않음 - 슬라이스에서 적재됨. 슬라이스 여부를 판단한 뒤 슬라이스 하지 않아도 된다면 이미지 그대로를 반환하고 있기 때문
			// // 반환된 썸네일 데이터 적재
			// *postFileThumns = append(*postFileThumns, postFileThumn)
		}

		{ // 리사이즈 > 슬라이스
			if IsSameString(y, bcnmafiacart.FlagY) {
				// 리사이즈된 파일의 슬라이스 처리
				imgConvertReplys, err = thumbnailBaseInfo.MakeSliceResizedThumbnailPostFileImg(imgConvertReply, &postFileBaseThumn, &postFileSliceThumns)
				if err != nil {
					encNew.SetTag("CreateThumbnailsSscrpPostFile --> thumbnailBaseInfo.MakeSliceResizedThumbnailPostFileImg(imgConvertReply, &postFileBaseThumn, &postFileSliceThumns)").
						SetErrCode(bcnmafiacommon.E001201169, bcnmafiacommon.E001201169Caus, bcnmafiacommon.E001201169Msg).
						SetErr(err).
						Logs(imgConvertReplys)
					return
				}

				// 썸네일 정보를 합쳐서 반환
				*postFileThumns = append(*postFileThumns, postFileSliceThumns...)

				postFileSliceThumns = nil
			} else {
				// 반환된 썸네일 데이터 적재
				*postFileThumns = append(*postFileThumns, postFileThumn)
			}

			imgConvertReplys = nil
		}

		// // 플랜 미가입자용
		// s3 파일이 저장될 경로
		destPath = path.Join(destDBPath,
			string(bcnmafiacart.ImgSscrpN)) // 유료구분코드

		destPathNFile = path.Join(destPath, pParam.TargetUrlElement.FilenameExt)

		// 썸네일생성함수 파라미터 설정
		thumbnailBaseInfo = MakeThumbnailPostFileImgParam{
			DestBucketName:       pParam.DestBucketName,
			DestDomainUriNPath:   pParam.DestDomainUri + destPath,
			DestDomainUriNDBPath: pParam.DestDomainUri + destDBPath,
			DestDir:              destPath,
			DestPathNFile:        destPathNFile,
			DestFullUrl:          pParam.DestDomainUri + destPathNFile,
			Resolution:           x,
			TargetUrlElement:     pParam.TargetUrlElement,
		}

		{ // 리사이즈 파일의 블러
			imgConvertReply, err = thumbnailBaseInfo.MakeBlurResizedThumbnailPostFileImg(imgConvertReply, &postFileBaseThumn, &postFileThumn)
			if err != nil {
				encNew.SetTag("CreateThumbnailsSscrpPostFile --> thumbnailBaseInfo.MakeBlurResizedThumbnailPostFileImg(imgConvertReply, &postFileBaseThumn, &postFileThumn)").
					SetErrCode(bcnmafiacommon.E001201169, bcnmafiacommon.E001201169Caus, bcnmafiacommon.E001201169Msg).
					SetErr(err)
				return
			}

			// 리사이즈한 파일의 정보는 적재하지 않음 - 슬라이스에서 적재됨. 슬라이스 여부를 판단한 뒤 슬라이스 하지 않아도 된다면 이미지 그대로를 반환하고 있기 때문
			// // 썸네일 정보를 합쳐서 반환
			// *postFileThumns = append(*postFileThumns, postFileThumn)
		}

		{ // 리사이즈 파일의 블러 슬라이스
			imgConvertReplys, err = thumbnailBaseInfo.MakeSliceResizedThumbnailPostFileImg(imgConvertReply, &postFileBaseThumn, &postFileSliceThumns)
			if err != nil {
				encNew.SetTag("CreateThumbnailsSscrpPostFile --> thumbnailBaseInfo.MakeSliceResizedThumbnailPostFileImg(imgConvertReply, &postFileBaseThumn, &postFileSliceThumns)").
					SetErrCode(bcnmafiacommon.E001201169, bcnmafiacommon.E001201169Caus, bcnmafiacommon.E001201169Msg).
					SetErr(err).
					Logs(imgConvertReplys)
				return
			}

			// 블러는 저장하지 않음
			// // 썸네일 정보를 합쳐서 반환
			// *postFileThumns = append(*postFileThumns, postFileSliceThumns...)

			imgConvertReplys = nil
			postFileSliceThumns = nil
		}
	}

	return
}

// PostFileDel 게시물 첨부파일 삭제
func PostFileDel(tx *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, encNew *utility.ErrNCode, s3Info *utility.S3Info, pRequest bmlmafiacart.PostApndFileDelReq) {

	var (
		myDbmlCart                 dbmlmafiacart.Cart
		myDbmlCartBrd              dbmlmafiacart.CartBrd
		myDbmlCartBrdAuthInfo      dbmlmafiacart.CartBrdAuthInfo
		myDbmlMmbNtryCartInfo      dbmlmafiacart.MmbNtryCartInfo
		myDbmlMmbNtryCartAdminInfo dbmlmafiacart.MmbNtryCartAdminInfo
		myDbmlCartMmbGrd           dbmlmafiacart.CartMmbGrd
		myDbmlSscrpPlan            dbmlmafiassc.SscrpPlan
		myDbmlMmbSscrpPlan         dbmlmafiassc.MmbSscrpPlan

		postFile               dbmlmafiacart.PostFile        // 첨부파일 목록 조회를 위한 조건
		postFiles              []dbmlmafiacart.PostFile      // 현재의 첨부파일 목록
		insertPostFiles        []dbmlmafiacart.PostFile      // 순번 갱신되어 insert 할 첨부파일 목록
		deleteS3PostFile       dbmlmafiacart.PostFile        // s3 삭제할 첨부파일 - 요청정보의 순번과 동일
		postFileThumn          dbmlmafiacart.PostFileThumn   // 썸네일 목록 조회를 위한 조건
		postFileThumns         []dbmlmafiacart.PostFileThumn // 현재의 썸네일 목록
		insertPostFileThumns   []dbmlmafiacart.PostFileThumn // 순번 갱신되어 insert 할 썸네일 목록
		deleteS3PostFileThumns []dbmlmafiacart.PostFileThumn // s3 삭제할 썸네일 목록

		cartPost dbmlmafiacart.CartPost

		existsPlan bool

		urlElement UrlElement
		err        error
		crdValid   *gorm.DB
		enc        *utility.ErrNCode
	)

	// 회원여부 및 카르텔 가입여부를 확인하고 카르텔, 카르텔 가입정보, 카르텔 운영자정보, 권한 그룹을 조회한 후 구독 게시물 수정 권한을 확인
	getCartNBrdNEntryCheckPostAuth(tx, pMmbInfo, encNew, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyChg,
		&myDbmlCart, &myDbmlMmbNtryCartInfo, &myDbmlCartBrd, &myDbmlMmbNtryCartAdminInfo, &myDbmlCartMmbGrd, &myDbmlCartBrdAuthInfo, &myDbmlSscrpPlan, &myDbmlMmbSscrpPlan)
	if encNew.ErrCode() != nil {
		return
	}

	// 호출된 API의 게시판 종류(pBrdTypCd)가 요청의 게시물이 속한 게시판 종류와 다를 때 오류 처리
	IsThisBoard(bcnmafiacart.BrdTypes(myDbmlCartBrd.BrdTypCd), myDbmlCartBrd.BrdTypCd, encNew)
	if encNew.ErrCode() != nil {
		return
	}

	// 비회원이고 공개되지 않은 게시판이라면 오류메시지 반환
	if !isJoinedCart(myDbmlMmbNtryCartInfo.CartNtryStCd) && IsFalseString(myDbmlCartBrd.RlseYn) {
		encNew.SetTag("PostFileDel --> !isJoinedCart(myDbmlMmbNtryCartInfo.CartNtryStCd) && IsFalseString(myDbmlCartBrd.RlseYn)").
			SetErrCode(bcnmafiacommon.E001201119, bcnmafiacommon.E001201119Caus, bcnmafiacommon.E001201119Msg).
			SetErr(err).
			Logs(myDbmlMmbNtryCartInfo, myDbmlCartBrd)
		return
	}

	// 플랜 유무 : 구독 게시판이라면 플랜이 필수
	existsPlan = IsSameString(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp)

	// 기존 게시물 조회
	cartPost.CartBrdRegId = myDbmlCartBrd.CartBrdRegId
	cartPost.BltnNo = pRequest.BltnNo
	crdValid = tx.Find(&cartPost, cartPost)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("PostFileDel --> Find(&cartPost, cartPost)").
			SetErrCode(bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg).
			SetErr(err).
			Logs("cartPost", cartPost)
		return
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("PostFileDel --> Find(&cartPost, cartPost) crdValid.RowsAffected < 1").
			SetErrCode(bcnmafiacommon.E001201016, bcnmafiacommon.E001201016Caus, bcnmafiacommon.E001201016Msg).
			Logs("cartPost", cartPost)
		return
	}
	crdValid = nil

	// 게시물 상태에 따른 오류 처리
	enc = getErrorMsgForCartPostStV110(pMmbInfo, cartPost.CartPostRegId, cartPost.PostStCd)
	utility.EncConverter(enc, encNew)
	if encNew.ErrCode() != nil {
		return
	}

	// 자신의 글인지 확인
	if strings.Compare(cartPost.Regr, pMmbInfo.MmbRegId) != 0 {
		encNew.SetTag("PostFileDel --> strings.Compare(cartPost.Regr, pMmbInfo.MmbRegId) != 0").
			SetErrCode(bcnmafiacommon.E001201089, bcnmafiacommon.E001201089Caus, bcnmafiacommon.E001201089Msg).
			Logs(cartPost.Regr, pMmbInfo.MmbRegId, strings.Compare(cartPost.Regr, pMmbInfo.MmbRegId))
		return
	}

	// 첨부파일 조회
	postFile.CartPostRegId = cartPost.CartPostRegId
	crdValid = tx.Find(&postFiles, postFile).Order(`reg_seq`)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("PostFileDel --> Find(&postFiles, postFile).Order(`reg_seq`)").
			SetErrCode(bcnmafiacommon.E001201165, bcnmafiacommon.E001201165Caus, bcnmafiacommon.E001201165Msg).
			Logs(postFiles, postFile)
		return
	}
	if crdValid.RowsAffected < cartPost.FileTotCnt.Int64 {
		encNew.SetTag("PostFileDel --> Find(&postFiles, postFile).Order(`reg_seq`) crdValid.RowsAffected < cartPost.FileTotCnt.Int64").
			SetErrCode(bcnmafiacommon.E001201179, bcnmafiacommon.E001201179Caus, bcnmafiacommon.E001201179Msg).
			Logs(postFiles, postFile)
		return
	}
	for _, v := range postFiles {
		// 순번에 해당하는 첨부파일 찾기
		if !IsSame(v.RegSeq, pRequest.PostApndFileIdx) {
			// 삭제하고 나머지 파일들의 순번 갱신
			// 삭제 파일의 순번보다 크면 첨부파일 번호를 하나씩 빼줌
			if v.RegSeq > pRequest.PostApndFileIdx {
				v.RegSeq = v.RegSeq - 1
			}
			insertPostFiles = append(insertPostFiles, v)
		} else {
			deleteS3PostFile = v
		}
	}
	crdValid = nil

	{ // 데이터베이스에서 삭제
		// 썸네일 목록 조회
		postFileThumn.CartPostRegId = cartPost.CartPostRegId
		crdValid = tx.Find(&postFileThumns, postFileThumn).Order(`reg_seq, img_thumn_seq`)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("PostFileDel --> Find(&postFileThumns, postFileThumn).Order(`reg_seq, img_thumn_seq`)").
				SetErrCode(bcnmafiacommon.E001201165, bcnmafiacommon.E001201165Caus, bcnmafiacommon.E001201165Msg).
				Logs(postFileThumns, postFileThumn)
			return
		}

		// 삭제 이외 파일의 순번 정렬 - 순차적이지 않을 수 있음. 이미지가 아닌 파일이 섞일 수 있기 때문에
		if len(postFileThumns) > 0 {
			for _, v := range postFileThumns {
				// 썸네일 마지막 번호를 모르기에 먼저 계산
				if !IsSame(v.RegSeq, pRequest.PostApndFileIdx) {
					// 삭제 파일의 순번보다 크면 첨부파일 번호를 하나씩 빼줌
					if v.RegSeq > pRequest.PostApndFileIdx {
						v.RegSeq = v.RegSeq - 1
					}
					insertPostFileThumns = append(insertPostFileThumns, v)
				} else {
					deleteS3PostFileThumns = append(deleteS3PostFileThumns, v)
				}
			}
			crdValid = nil

			// 썸네일 목록 모두 삭제
			crdValid = tx.Delete(&postFileThumns, postFileThumn)
			err = crdValid.Error
			if err != nil {
				encNew.SetTag("PostFileDel --> Delete(&postFileThumns, postFileThumn)").
					SetErrCode(bcnmafiacommon.E001201155, bcnmafiacommon.E001201155Caus, bcnmafiacommon.E001201155Msg).
					Logs(postFileThumn, postFileThumns)
				return
			}
			if int(crdValid.RowsAffected) != len(postFileThumns) {
				encNew.SetTag("PostFileDel --> Delete(&postFileThumns, postFileThumn) int(crdValid.RowsAffected) != len(postFileThumns)").
					SetErrCode(bcnmafiacommon.E001201156, bcnmafiacommon.E001201156Caus, bcnmafiacommon.E001201156Msg).
					Logs(postFileThumn, postFileThumns)
				return
			}
			crdValid = nil

			// 썸네일 목록 생성
			if len(insertPostFileThumns) > 0 {
				crdValid = tx.Create(&insertPostFileThumns)
				err = crdValid.Error
				if err != nil {
					encNew.SetTag("PostFileDel --> Create(&insertPostFileThumns)").
						SetErrCode(bcnmafiacommon.E001201180, bcnmafiacommon.E001201180Caus, bcnmafiacommon.E001201180Msg).
						Logs(insertPostFileThumns)
					return
				}
				if int(crdValid.RowsAffected) != len(insertPostFileThumns) {
					encNew.SetTag("PostFileDel --> Create(&insertPostFileThumns) int(crdValid.RowsAffected) != len(insertPostFileThumns)").
						SetErrCode(bcnmafiacommon.E001201181, bcnmafiacommon.E001201181Caus, bcnmafiacommon.E001201181Msg).
						Logs(insertPostFileThumns)
					return
				}
				crdValid = nil
			}
		}

		// 첨부파일 모두 삭제
		if len(postFiles) > 0 {
			crdValid = tx.Delete(&postFiles, postFile)
			err = crdValid.Error
			if err != nil {
				encNew.SetTag("PostFileDel --> Delete(&postFiles, postFile)").
					SetErrCode(bcnmafiacommon.E001201155, bcnmafiacommon.E001201155Caus, bcnmafiacommon.E001201155Msg).
					Logs(postFiles)
				return
			}
			if crdValid.RowsAffected < 1 {
				encNew.SetTag("PostFileDel --> Delete(&postFiles, postFile) crdValid.RowsAffected < 1").
					SetErrCode(bcnmafiacommon.E001201156, bcnmafiacommon.E001201156Caus, bcnmafiacommon.E001201156Msg).
					Logs(crdValid.RowsAffected, postFiles)
				return
			}
			crdValid = nil
		}

		// 첨부파일 목록 생성
		if len(insertPostFiles) > 0 {
			crdValid = tx.Create(&insertPostFiles)
			err = crdValid.Error
			if err != nil {
				encNew.SetTag("PostFileDel --> Create(&insertPostFiles)").
					SetErrCode(bcnmafiacommon.E001201180, bcnmafiacommon.E001201180Caus, bcnmafiacommon.E001201180Msg).
					Logs(insertPostFiles)
				return
			}
			if int(crdValid.RowsAffected) != len(insertPostFiles) {
				encNew.SetTag("PostFileDel --> Create(&insertPostFiles) int(crdValid.RowsAffected) != len(insertPostFiles)").
					SetErrCode(bcnmafiacommon.E001201181, bcnmafiacommon.E001201181Caus, bcnmafiacommon.E001201181Msg).
					Logs(insertPostFiles)
				return
			}
			crdValid = nil
		}

		// 게시물정보 업데이트
		cartPost.FileTotCnt = sql.NullInt64{Int64: int64(len(insertPostFiles)), Valid: true}
		cartPost.FileApndYn = bcnmafiacart.FlagY
		if cartPost.FileTotCnt.Int64 < 1 {
			cartPost.FileApndYn = bcnmafiacart.FlagN
		}
		crdValid = tx.Updates(cartPost)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("PostFileDel --> Updates(cartPost)").
				SetErrCode(bcnmafiacommon.E001201177, bcnmafiacommon.E001201177Caus, bcnmafiacommon.E001201177Msg).
				Logs(cartPost)
			return
		}
		if crdValid.RowsAffected < 1 {
			encNew.SetTag("PostFileDel --> Updates(cartPost) crdValid.RowsAffected < 1").
				SetErrCode(bcnmafiacommon.E001201178, bcnmafiacommon.E001201178Caus, bcnmafiacommon.E001201178Msg).
				Logs(cartPost)
			return
		}
		crdValid = nil
	}

	// 첨부파일 s3 에서 삭제
	// 첨부파일 삭제
	urlElement = GetSplitFileUrl(deleteS3PostFile.FileLogicPath)
	_, _ = s3Info.DeleteObject(urlElement.PathNFile)
	// 썸네일 삭제시 구독 분기(유무료 경로가 다르므로)
	if existsPlan {
		// 해상도 수만큼 조회되었을 것임
		for _, w := range deleteS3PostFileThumns {
			// 원본인 경우
			if IsSameString(w.ImgResolCd, bcnmafiacart.ImgSize1) {
				// 경로 + 파일명 = full url
				urlElement = GetSplitFileUrl(w.FileLogicPath + w.FileNm)
				_, _ = s3Info.DeleteObject(urlElement.PathNFile)
			} else {
				// 블러 이미지
				// 경로 + 파일명 = full url
				urlElement = GetSplitFileUrl(w.FileLogicPath + path.Join(string(bcnmafiacart.ImgSscrpN), w.FileNm))
				_, _ = s3Info.DeleteObject(urlElement.PathNFile)
				// 구독 이미지
				// 경로 + 파일명 = full url
				urlElement = GetSplitFileUrl(w.FileLogicPath + path.Join(string(bcnmafiacart.ImgSscrpY), w.FileNm))
				_, _ = s3Info.DeleteObject(urlElement.PathNFile)
			}
		}
	} else {
		// 비구독 게시물은 원본 첨부파일만 삭제
		for _, w := range deleteS3PostFileThumns {
			// 경로 + 파일명 = full url
			urlElement = GetSplitFileUrl(w.FileLogicPath + w.FileNm)
			_, _ = s3Info.DeleteObject(urlElement.PathNFile)
		}
	}

	return
}

// PostFileDel 게시물 첨부파일 삭제
func PostFileDelForOpenPost(tx *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, encNew *utility.ErrNCode, s3Info *utility.S3Info, pRequest bmlmafiacart.PostApndFileDelReq) {

	var (
		myDbmlCart                 dbmlmafiacart.Cart
		myDbmlCartBrd              dbmlmafiacart.CartBrd
		myDbmlCartBrdAuthInfo      dbmlmafiacart.CartBrdAuthInfo
		myDbmlMmbNtryCartInfo      dbmlmafiacart.MmbNtryCartInfo
		myDbmlMmbNtryCartAdminInfo dbmlmafiacart.MmbNtryCartAdminInfo
		myDbmlCartMmbGrd           dbmlmafiacart.CartMmbGrd
		myDbmlSscrpPlan            dbmlmafiassc.SscrpPlan
		myDbmlMmbSscrpPlan         dbmlmafiassc.MmbSscrpPlan

		postFile               dbmlmafiacart.PostFile        // 첨부파일 목록 조회를 위한 조건
		postFiles              []dbmlmafiacart.PostFile      // 현재의 첨부파일 목록
		insertPostFiles        []dbmlmafiacart.PostFile      // 순번 갱신되어 insert 할 첨부파일 목록
		deleteS3PostFile       dbmlmafiacart.PostFile        // s3 삭제할 첨부파일 - 요청정보의 순번과 동일
		postFileThumn          dbmlmafiacart.PostFileThumn   // 썸네일 목록 조회를 위한 조건
		postFileThumns         []dbmlmafiacart.PostFileThumn // 현재의 썸네일 목록
		insertPostFileThumns   []dbmlmafiacart.PostFileThumn // 순번 갱신되어 insert 할 썸네일 목록
		deleteS3PostFileThumns []dbmlmafiacart.PostFileThumn // s3 삭제할 썸네일 목록

		cartPost dbmlmafiacart.CartPost

		existsPlan bool

		urlElement UrlElement
		err        error
		crdValid   *gorm.DB
		enc        *utility.ErrNCode
	)

	// 회원여부 및 카르텔 가입여부를 확인하고 카르텔, 카르텔 가입정보, 카르텔 운영자정보, 권한 그룹을 조회한 후 구독 게시물 수정 권한을 확인
	getCartNBrdNEntryForOpenPost(tx, pMmbInfo, encNew, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyChg,
		&myDbmlCart, &myDbmlMmbNtryCartInfo, &myDbmlCartBrd, &myDbmlMmbNtryCartAdminInfo, &myDbmlCartMmbGrd, &myDbmlCartBrdAuthInfo, &myDbmlSscrpPlan, &myDbmlMmbSscrpPlan)
	if encNew.ErrCode() != nil {
		return
	}

	// 호출된 API의 게시판 종류(pBrdTypCd)가 요청의 게시물이 속한 게시판 종류와 다를 때 오류 처리
	IsThisBoard(bcnmafiacart.BrdTypes(myDbmlCartBrd.BrdTypCd), myDbmlCartBrd.BrdTypCd, encNew)
	if encNew.ErrCode() != nil {
		return
	}

	// 비회원이고 공개되지 않은 게시판이라면 오류메시지 반환
	if !isJoinedCart(myDbmlMmbNtryCartInfo.CartNtryStCd) && IsFalseString(myDbmlCartBrd.RlseYn) {
		encNew.SetTag("PostFileDel --> !isJoinedCart(myDbmlMmbNtryCartInfo.CartNtryStCd) && IsFalseString(myDbmlCartBrd.RlseYn)").
			SetErrCode(bcnmafiacommon.E001201119, bcnmafiacommon.E001201119Caus, bcnmafiacommon.E001201119Msg).
			SetErr(err).
			Logs(myDbmlMmbNtryCartInfo, myDbmlCartBrd)
		return
	}

	// 플랜 유무 : 구독 게시판이라면 플랜이 필수
	existsPlan = IsSameString(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp)

	// 기존 게시물 조회
	cartPost.CartBrdRegId = myDbmlCartBrd.CartBrdRegId
	cartPost.BltnNo = pRequest.BltnNo
	crdValid = tx.Find(&cartPost, cartPost)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("PostFileDel --> Find(&cartPost, cartPost)").
			SetErrCode(bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg).
			SetErr(err).
			Logs("cartPost", cartPost)
		return
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("PostFileDel --> Find(&cartPost, cartPost) crdValid.RowsAffected < 1").
			SetErrCode(bcnmafiacommon.E001201016, bcnmafiacommon.E001201016Caus, bcnmafiacommon.E001201016Msg).
			Logs("cartPost", cartPost)
		return
	}
	crdValid = nil

	// 게시물 상태에 따른 오류 처리
	enc = getErrorMsgForCartPostStV110(pMmbInfo, cartPost.CartPostRegId, cartPost.PostStCd)
	utility.EncConverter(enc, encNew)
	if encNew.ErrCode() != nil {
		return
	}

	// 자신의 글인지 확인
	if strings.Compare(cartPost.Regr, pMmbInfo.MmbRegId) != 0 {
		encNew.SetTag("PostFileDel --> strings.Compare(cartPost.Regr, pMmbInfo.MmbRegId) != 0").
			SetErrCode(bcnmafiacommon.E001201089, bcnmafiacommon.E001201089Caus, bcnmafiacommon.E001201089Msg).
			Logs(cartPost.Regr, pMmbInfo.MmbRegId, strings.Compare(cartPost.Regr, pMmbInfo.MmbRegId))
		return
	}

	// 첨부파일 조회
	postFile.CartPostRegId = cartPost.CartPostRegId
	crdValid = tx.Find(&postFiles, postFile).Order(`reg_seq`)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("PostFileDel --> Find(&postFiles, postFile).Order(`reg_seq`)").
			SetErrCode(bcnmafiacommon.E001201165, bcnmafiacommon.E001201165Caus, bcnmafiacommon.E001201165Msg).
			Logs(postFiles, postFile)
		return
	}
	if crdValid.RowsAffected < cartPost.FileTotCnt.Int64 {
		encNew.SetTag("PostFileDel --> Find(&postFiles, postFile).Order(`reg_seq`) crdValid.RowsAffected < cartPost.FileTotCnt.Int64").
			SetErrCode(bcnmafiacommon.E001201179, bcnmafiacommon.E001201179Caus, bcnmafiacommon.E001201179Msg).
			Logs(postFiles, postFile)
		return
	}
	for _, v := range postFiles {
		// 순번에 해당하는 첨부파일 찾기
		if !IsSame(v.RegSeq, pRequest.PostApndFileIdx) {
			// 삭제하고 나머지 파일들의 순번 갱신
			// 삭제 파일의 순번보다 크면 첨부파일 번호를 하나씩 빼줌
			if v.RegSeq > pRequest.PostApndFileIdx {
				v.RegSeq = v.RegSeq - 1
			}
			insertPostFiles = append(insertPostFiles, v)
		} else {
			deleteS3PostFile = v
		}
	}
	crdValid = nil

	{ // 데이터베이스에서 삭제
		// 썸네일 목록 조회
		postFileThumn.CartPostRegId = cartPost.CartPostRegId
		crdValid = tx.Find(&postFileThumns, postFileThumn).Order(`reg_seq, img_thumn_seq`)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("PostFileDel --> Find(&postFileThumns, postFileThumn).Order(`reg_seq, img_thumn_seq`)").
				SetErrCode(bcnmafiacommon.E001201165, bcnmafiacommon.E001201165Caus, bcnmafiacommon.E001201165Msg).
				Logs(postFileThumns, postFileThumn)
			return
		}

		// 삭제 이외 파일의 순번 정렬 - 순차적이지 않을 수 있음. 이미지가 아닌 파일이 섞일 수 있기 때문에
		if len(postFileThumns) > 0 {
			for _, v := range postFileThumns {
				// 썸네일 마지막 번호를 모르기에 먼저 계산
				if !IsSame(v.RegSeq, pRequest.PostApndFileIdx) {
					// 삭제 파일의 순번보다 크면 첨부파일 번호를 하나씩 빼줌
					if v.RegSeq > pRequest.PostApndFileIdx {
						v.RegSeq = v.RegSeq - 1
					}
					insertPostFileThumns = append(insertPostFileThumns, v)
				} else {
					deleteS3PostFileThumns = append(deleteS3PostFileThumns, v)
				}
			}
			crdValid = nil

			// 썸네일 목록 모두 삭제
			crdValid = tx.Delete(&postFileThumns, postFileThumn)
			err = crdValid.Error
			if err != nil {
				encNew.SetTag("PostFileDel --> Delete(&postFileThumns, postFileThumn)").
					SetErrCode(bcnmafiacommon.E001201155, bcnmafiacommon.E001201155Caus, bcnmafiacommon.E001201155Msg).
					Logs(postFileThumn, postFileThumns)
				return
			}
			if int(crdValid.RowsAffected) != len(postFileThumns) {
				encNew.SetTag("PostFileDel --> Delete(&postFileThumns, postFileThumn) int(crdValid.RowsAffected) != len(postFileThumns)").
					SetErrCode(bcnmafiacommon.E001201156, bcnmafiacommon.E001201156Caus, bcnmafiacommon.E001201156Msg).
					Logs(postFileThumn, postFileThumns)
				return
			}
			crdValid = nil

			// 썸네일 목록 생성
			if len(insertPostFileThumns) > 0 {
				crdValid = tx.Create(&insertPostFileThumns)
				err = crdValid.Error
				if err != nil {
					encNew.SetTag("PostFileDel --> Create(&insertPostFileThumns)").
						SetErrCode(bcnmafiacommon.E001201180, bcnmafiacommon.E001201180Caus, bcnmafiacommon.E001201180Msg).
						Logs(insertPostFileThumns)
					return
				}
				if int(crdValid.RowsAffected) != len(insertPostFileThumns) {
					encNew.SetTag("PostFileDel --> Create(&insertPostFileThumns) int(crdValid.RowsAffected) != len(insertPostFileThumns)").
						SetErrCode(bcnmafiacommon.E001201181, bcnmafiacommon.E001201181Caus, bcnmafiacommon.E001201181Msg).
						Logs(insertPostFileThumns)
					return
				}
				crdValid = nil
			}
		}

		// 첨부파일 모두 삭제
		if len(postFiles) > 0 {
			crdValid = tx.Delete(&postFiles, postFile)
			err = crdValid.Error
			if err != nil {
				encNew.SetTag("PostFileDel --> Delete(&postFiles, postFile)").
					SetErrCode(bcnmafiacommon.E001201155, bcnmafiacommon.E001201155Caus, bcnmafiacommon.E001201155Msg).
					Logs(postFiles)
				return
			}
			if crdValid.RowsAffected < 1 {
				encNew.SetTag("PostFileDel --> Delete(&postFiles, postFile) crdValid.RowsAffected < 1").
					SetErrCode(bcnmafiacommon.E001201156, bcnmafiacommon.E001201156Caus, bcnmafiacommon.E001201156Msg).
					Logs(crdValid.RowsAffected, postFiles)
				return
			}
			crdValid = nil
		}

		// 첨부파일 목록 생성
		if len(insertPostFiles) > 0 {
			crdValid = tx.Create(&insertPostFiles)
			err = crdValid.Error
			if err != nil {
				encNew.SetTag("PostFileDel --> Create(&insertPostFiles)").
					SetErrCode(bcnmafiacommon.E001201180, bcnmafiacommon.E001201180Caus, bcnmafiacommon.E001201180Msg).
					Logs(insertPostFiles)
				return
			}
			if int(crdValid.RowsAffected) != len(insertPostFiles) {
				encNew.SetTag("PostFileDel --> Create(&insertPostFiles) int(crdValid.RowsAffected) != len(insertPostFiles)").
					SetErrCode(bcnmafiacommon.E001201181, bcnmafiacommon.E001201181Caus, bcnmafiacommon.E001201181Msg).
					Logs(insertPostFiles)
				return
			}
			crdValid = nil
		}

		// 게시물정보 업데이트
		cartPost.FileTotCnt = sql.NullInt64{Int64: int64(len(insertPostFiles)), Valid: true}
		cartPost.FileApndYn = bcnmafiacart.FlagY
		if cartPost.FileTotCnt.Int64 < 1 {
			cartPost.FileApndYn = bcnmafiacart.FlagN
		}
		crdValid = tx.Updates(cartPost)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("PostFileDel --> Updates(cartPost)").
				SetErrCode(bcnmafiacommon.E001201177, bcnmafiacommon.E001201177Caus, bcnmafiacommon.E001201177Msg).
				Logs(cartPost)
			return
		}
		if crdValid.RowsAffected < 1 {
			encNew.SetTag("PostFileDel --> Updates(cartPost) crdValid.RowsAffected < 1").
				SetErrCode(bcnmafiacommon.E001201178, bcnmafiacommon.E001201178Caus, bcnmafiacommon.E001201178Msg).
				Logs(cartPost)
			return
		}
		crdValid = nil
	}

	// 첨부파일 s3 에서 삭제
	// 첨부파일 삭제
	urlElement = GetSplitFileUrl(deleteS3PostFile.FileLogicPath)
	_, _ = s3Info.DeleteObject(urlElement.PathNFile)
	// 썸네일 삭제시 구독 분기(유무료 경로가 다르므로)
	if existsPlan {
		// 해상도 수만큼 조회되었을 것임
		for _, w := range deleteS3PostFileThumns {
			// 원본인 경우
			if IsSameString(w.ImgResolCd, bcnmafiacart.ImgSize1) {
				// 경로 + 파일명 = full url
				urlElement = GetSplitFileUrl(w.FileLogicPath + w.FileNm)
				_, _ = s3Info.DeleteObject(urlElement.PathNFile)
			} else {
				// 블러 이미지
				// 경로 + 파일명 = full url
				urlElement = GetSplitFileUrl(w.FileLogicPath + path.Join(string(bcnmafiacart.ImgSscrpN), w.FileNm))
				_, _ = s3Info.DeleteObject(urlElement.PathNFile)
				// 구독 이미지
				// 경로 + 파일명 = full url
				urlElement = GetSplitFileUrl(w.FileLogicPath + path.Join(string(bcnmafiacart.ImgSscrpY), w.FileNm))
				_, _ = s3Info.DeleteObject(urlElement.PathNFile)
			}
		}
	} else {
		// 비구독 게시물은 원본 첨부파일만 삭제
		for _, w := range deleteS3PostFileThumns {
			// 경로 + 파일명 = full url
			urlElement = GetSplitFileUrl(w.FileLogicPath + w.FileNm)
			_, _ = s3Info.DeleteObject(urlElement.PathNFile)
		}
	}

	return
}

// PostEdit 게시물 수정 통합
// Description : encNew가 nil 이면 오류 발생함에 유의. 요청파라미터 및 반환값은 게시물 등록과 동일함.  함수파라미터에 게시판 유형에 따라 처리됨.
// pBrdTypCd : 호출하는 API가 어떤 게시판 종류인지의 코드
func PostEdit(tx *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, encNew *utility.ErrNCode, pBrdTypCd string, s3Info *utility.S3Info, pRequest bmlmafiassc.PostEditReq) (
	reply bmlmafiassc.PostEditReply) {

	// 개설자, 운영자 확인 및 각종 처리에 필요한 정보 조회
	var (
		myDbmlCart                 dbmlmafiacart.Cart
		myDbmlCartBrd              dbmlmafiacart.CartBrd
		myDbmlCartBrdAuthInfo      dbmlmafiacart.CartBrdAuthInfo
		myDbmlMmbNtryCartInfo      dbmlmafiacart.MmbNtryCartInfo
		myDbmlMmbNtryCartAdminInfo dbmlmafiacart.MmbNtryCartAdminInfo
		myDbmlCartMmbGrd           dbmlmafiacart.CartMmbGrd
		myDbmlSscrpPlan            dbmlmafiassc.SscrpPlan
		myDbmlMmbSscrpPlan         dbmlmafiassc.MmbSscrpPlan

		cartPost       dbmlmafiacart.CartPost
		sscrpPlan      dbmlmafiassc.SscrpPlan
		postSscrpPlans []dbmlmafiassc.SscrpPlan
		postFile       dbmlmafiacart.PostFile
		postFiles      []dbmlmafiacart.PostFile

		sscrpPlansOfPost []dbmlmafiassc.SscrpPlan // 게시물의 구독 플랜

		delDbmlPostSscrpPlans []dbmlmafiassc.PostSscrpPlan // 삭제할 게시물구독플랜 목록
		addDbmlPostSscrpPlans []dbmlmafiassc.PostSscrpPlan // 추가할 게시물구독플랜 목록
		addPostSscrpPlans     []string                     // 추가할 구독플랜번호 목록

		// 게시물 처리 완료 후 가장 최후에 aws 에서 삭제할 파일 경로 목록
		deleteAWSTmpFiles []UrlElement

		existsPlan, existsFile bool

		srvrTime     time.Time
		err          error
		enc          *utility.ErrNCode
		crdValid     *gorm.DB
		isMovedFiles bool
	)

	pRequest.FileApndYn = strings.ToUpper(pRequest.FileApndYn)
	pRequest.BdyRlseYn = strings.ToUpper(pRequest.BdyRlseYn)
	pRequest.ComentRlseYn = strings.ToUpper(pRequest.ComentRlseYn)
	pRequest.ComentWrtgYn = strings.ToUpper(pRequest.ComentWrtgYn)

	// 요청정보 검사
	if !IsValidYNWithEmpty(pRequest.FileApndYn) ||
		!IsValidYNWithEmpty(pRequest.BdyRlseYn) ||
		!IsValidYNWithEmpty(pRequest.ComentRlseYn) ||
		!IsValidYNWithEmpty(pRequest.ComentWrtgYn) {
		encNew.SetTag("SscrpPostReg --> pRequest.FileApndYn").
			SetErrCode(bcnmafiacommon.E000499996, bcnmafiacommon.E000499996Caus, bcnmafiacommon.E000499996Msg).
			Logs("pRequest.FileApndYn", pRequest.FileApndYn).
			Logs("pRequest.BdyRlseYn", pRequest.BdyRlseYn).
			Logs("pRequest.ComentRlseYn", pRequest.ComentRlseYn).
			Logs("pRequest.ComentRlseYn", pRequest.ComentWrtgYn)
		return
	}

	// 회원여부 및 카르텔 가입여부를 확인하고 카르텔, 카르텔 가입정보, 카르텔 운영자정보, 권한 그룹을 조회한 후 구독 게시물 수정 권한을 확인
	getCartNBrdNEntryCheckPostAuth(tx, pMmbInfo, encNew, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyChg,
		&myDbmlCart, &myDbmlMmbNtryCartInfo, &myDbmlCartBrd, &myDbmlMmbNtryCartAdminInfo, &myDbmlCartMmbGrd, &myDbmlCartBrdAuthInfo, &myDbmlSscrpPlan, &myDbmlMmbSscrpPlan)
	if encNew.ErrCode() != nil {
		return
	}

	// 호출된 API의 게시판 종류(pBrdTypCd)가 요청의 게시물이 속한 게시판 종류와 다를 때 오류 처리
	IsThisBoard(bcnmafiacart.BrdTypes(pBrdTypCd), myDbmlCartBrd.BrdTypCd, encNew)
	if encNew.ErrCode() != nil {
		return
	}

	// 비회원이고 공개되지 않은 게시판이라면 오류메시지 반환
	if !isJoinedCart(myDbmlMmbNtryCartInfo.CartNtryStCd) && IsFalseString(myDbmlCartBrd.RlseYn) {
		encNew.SetTag("PostEdit --> RlseYn").
			SetErrCode(bcnmafiacommon.E001201119, bcnmafiacommon.E001201119Caus, bcnmafiacommon.E001201119Msg).
			SetErr(err).
			Logs(myDbmlMmbNtryCartInfo, myDbmlCartBrd)
		return
	}

	// 첨부파일 유무
	existsFile = IsTrueString(pRequest.FileApndYn)
	// 플랜 유무 : 구독 게시판이라면 플랜이 필수
	existsPlan = IsSameString(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp)

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(tx)

	// 첨부파일 누락
	if existsFile {
		if len(pRequest.PostFileList) < 1 {
			encNew.SetTag("PostEdit --> len(pRequest.PostFileList)").
				SetErrCode(bcnmafiacommon.E000499997, bcnmafiacommon.E000499997Caus, bcnmafiacommon.E000499997Msg).
				Logs("pRequest.FileApndYn", pRequest.FileApndYn).
				Logs("pRequest.PostFileList", pRequest.PostFileList)
			return
		}
	}

	// 플랜 누락
	if existsPlan {
		// 요청정보에 게시물의 플랜목록이 없다면 오류
		if len(pRequest.PostSscrpPlanList) < 1 {
			encNew.SetTag("PostEdit --> len(pRequest.PostSscrpPlanList)").
				SetErrCode(bcnmafiacommon.E000499997, bcnmafiacommon.E000499997Caus, bcnmafiacommon.E000499997Msg).
				Logs("pRequest.PostSscrpPlanList", pRequest.PostSscrpPlanList)
			return
		}

		// 플랜 조회
		for _, v := range pRequest.PostSscrpPlanList {
			sscrpPlan.SscrpPlanNo = v.SscrpPlanNo
			postSscrpPlans = append(postSscrpPlans, sscrpPlan)
		}
		// 요청에 해당하는 카르텔 플랜조회
		crdValid = tx.Find(&postSscrpPlans, postSscrpPlans)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("PostEdit --> Find(&postSscrpPlans, postSscrpPlans)").
				SetErrCode(bcnmafiacommon.E001701101, bcnmafiacommon.E001701101Caus, bcnmafiacommon.E001701101Msg).
				SetErr(err).
				Logs("sscrpPlan", sscrpPlan).
				Logs("postSscrpPlans", postSscrpPlans)
			return
		}
		if crdValid.RowsAffected < 1 {
			encNew.SetTag("PostEdit --> Find(&postSscrpPlans, postSscrpPlans) crdValid.RowsAffected < 1").
				SetErrCode(bcnmafiacommon.E001701102, bcnmafiacommon.E001701102Caus, bcnmafiacommon.E001701102Msg).
				SetErr(err).
				Logs("sscrpPlan", sscrpPlan).
				Logs("postSscrpPlans", postSscrpPlans)
			return
		}
		crdValid = nil
		// encNew.Logging("PostEdit --> Find(&postSscrpPlans, postSscrpPlans)", pRequest.PostSscrpPlanList, postSscrpPlans)
	}

	// 기존 게시물 조회
	cartPost.CartBrdRegId = myDbmlCartBrd.CartBrdRegId
	cartPost.BltnNo = pRequest.BltnNo
	crdValid = tx.Find(&cartPost, cartPost)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("PostEdit --> Find(&cartPost, cartPost)").
			SetErrCode(bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg).
			SetErr(err).
			Logs("cartPost", cartPost)
		return
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("PostEdit --> Find(&cartPost, cartPost) crdValid.RowsAffected < 1").
			SetErrCode(bcnmafiacommon.E001201016, bcnmafiacommon.E001201016Caus, bcnmafiacommon.E001201016Msg).
			Logs("cartPost", cartPost)
		return
	}
	crdValid = nil

	// 게시물 상태에 따른 오류 처리
	enc = getErrorMsgForCartPostStV110(pMmbInfo, cartPost.CartPostRegId, cartPost.PostStCd)
	utility.EncConverter(enc, encNew)
	if encNew.ErrCode() != nil {
		return
	}

	// 자신의 글인지 확인
	if strings.Compare(cartPost.Regr, pMmbInfo.MmbRegId) != 0 {
		encNew.SetTag("PostEdit --> strings.Compare(cartPost.Regr, pMmbInfo.MmbRegId) != 0").
			SetErrCode(bcnmafiacommon.E001201089, bcnmafiacommon.E001201089Caus, bcnmafiacommon.E001201089Msg).
			Logs(cartPost.Regr, pMmbInfo.MmbRegId, strings.Compare(cartPost.Regr, pMmbInfo.MmbRegId))
		return
	}

	if existsFile {
		// 첨부파일 원본 목록 조회
		postFile.InitPostFile()
		postFile.CartPostRegId = cartPost.CartPostRegId
		crdValid = tx.Find(&postFiles, &postFile)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("PostEdit --> Find(&postFiles, &postFile)").
				SetErrCode(bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg).
				SetErr(err)
			return
		}
		crdValid = nil

		var (
			destFullUrl string // 데이터베이스를 위한 최종 저장될 경로 - 원본
			filenameExt string
			existsFile  bool // 기존 첨부파일이 요청정보에 없는지 확인하기 위함. 있으면 true
			existComCd  bool

			postCreateFile          dbmlmafiacart.PostFile
			postCreateFiles         []dbmlmafiacart.PostFile // 요청정보와 기존 게시물파일 비교 신규파일목록
			postMergedFile          dbmlmafiacart.PostFile
			postMergedFiles         []dbmlmafiacart.PostFile // 요청정보와 기존 게시물파일 비교 수정파일목록
			postDeleteFiles         []dbmlmafiacart.PostFile // 기존 게시물파일에서 삭제파일목록
			latestFiles             []dbmlmafiacart.PostFile
			postFileThumn           dbmlmafiacart.PostFileThumn
			postFileThumns          []dbmlmafiacart.PostFileThumn
			postDeleteFileThumn     dbmlmafiacart.PostFileThumn
			postFileTmpMergedThumns []dbmlmafiacart.PostFileThumn
			postFileMergedThumns    []dbmlmafiacart.PostFileThumn
			postFileBaseThumn       dbmlmafiacart.PostFileThumn

			param postFileProcessParam
		)

		{ // 기존 데이터에서 삭제할 수정할 데이터 정리
			// 기존 첨부파일 기준
			for _, pf := range postFiles {
				existsFile = false

				// 기존 첨부파일에서 병합해야하는 항목 처리
				for _, reqPostFile := range pRequest.PostFileList {

					// 첨부파일구분코드 검사
					b, e := ExistComCd(tx, bcnmafiacart.CdGrpIdPostApndFileDv, reqPostFile.PostApndFileDvCd)
					if !b {
						encNew.SetTag("PostEdit --> ExistComCd(tx, bcnmafiacart.CdGrpIdPostApndFileDv, reqPostFile.PostApndFileDvCd)").
							SetErrCode(bcnmafiacommon.E001201996, bcnmafiacommon.E001201996Caus, bcnmafiacommon.E001201996Msg).
							SetErr(e)
						return
					}

					param.Init()
					postMergedFile.InitPostFile()
					postFileBaseThumn.InitPostFileThumn()

					// 이번 순번과 동일한 정렬번호면 수정
					if IsSame(pf.RegSeq, reqPostFile.PostApndFileChgBefIdx) {
						// 기존 0번째 파일은 삭제됨. 1번부터 시작되도록 변경함
						if pf.RegSeq == 0 {
							postDeleteFiles = append(postDeleteFiles, pf)
						}

						existsFile = true

						// 파일의 변경이 없는지 확인
						if IsSameString(pf.FileLogicPath, reqPostFile.PostFileUrl) {
							// 데이터베이스의 순번과 비교시 변경된 경우
							if !IsSame(pf.RegSeq, reqPostFile.PostApndFileIdx) {
								// 요청의 이전번호 순번과 데이터베이스의 순번과 일치하지 않으면 뭔가 이상한 것임. 프로세스 종료
								if !IsSame(pf.RegSeq, reqPostFile.PostApndFileChgBefIdx) {
									encNew.SetTag("PostEdit --> !IsSame(pf.RegSeq, reqPostFile.PostApndFileChgBefIdx)").
										SetErrCode(bcnmafiacommon.E001701113, bcnmafiacommon.E001701113Caus, bcnmafiacommon.E001701113Msg).
										Logs("sscrpPlansOfPost", sscrpPlansOfPost)
									return
								}

								// 순번만 요청정보의 것으로 변경.
								postMergedFile = pf
								// 이전 순번과 비교할 필요도 없음.
								postMergedFile.RegSeq = reqPostFile.PostApndFileIdx
								postMergedFiles = append(postMergedFiles, postMergedFile)

								{ // 썸네일 처리
									postFileThumn.InitPostFileThumn()
									postFileThumn.CartPostRegId = pf.CartPostRegId
									postFileThumn.RegSeq = pf.RegSeq
									// 썸네일 조회
									postFileThumns = []dbmlmafiacart.PostFileThumn{}
									crdValid = tx.Find(&postFileThumns, postFileThumn).Order("img_thumn_seq")
									crdValid = nil
									// 썸네일의 파일 순번 변경
									if len(postFileThumns) > 0 {
										for _, pft := range postFileThumns {
											postFileTmpMergedThumns = append(postFileTmpMergedThumns, pft)
											postFileThumn = pft
											postFileThumn.RegSeq = postMergedFile.RegSeq
											postFileMergedThumns = append(postFileMergedThumns, postFileThumn)
										}
									}
									postFileThumns = []dbmlmafiacart.PostFileThumn{}
									postFileThumn.InitPostFileThumn()
								}
							}
						} else {
							// 변경된 파일처리 (기존파일 삭제 - 이건 보류함 롤백해야할 수 있음)

							// 첨부파일구분코드 검사
							existComCd, err = ExistComCd(tx, bcnmafiacart.CdGrpIdPostApndFileDv, reqPostFile.PostApndFileDvCd)
							if !existComCd {
								encNew.SetTag("PostEdit --> ExistComCd(tx, bcnmafiacart.CdGrpIdPostApndFileDv, reqPostFile.PostApndFileDvCd)").
									SetErrCode(bcnmafiacommon.E001201996, bcnmafiacommon.E001201996Caus+err.Error(), bcnmafiacommon.E001201996Msg).
									SetErr(err)
								return
							}

							param.S3Info = s3Info
							param.SrvrTime = srvrTime
							param.CartNo = myDbmlCart.CartNo
							param.BrdNo = myDbmlCartBrd.BrdNo
							param.BrdTypCd = myDbmlCartBrd.BrdTypCd
							param.BltnNo = cartPost.BltnNo
							param.CartPostRegId = cartPost.CartPostRegId
							param.MmbRegId = pMmbInfo.MmbRegId
							param.ReqPostFile = reqPostFile
							param.TargetUrlElement = GetSplitFileUrl(reqPostFile.PostFileUrl)

							// 경로가 임시디렉토리이면 파일처리하고, 임시디렉토리가 아닌 기존 파일이면 데이터베이스만 변경
							if IsSameString(param.TargetUrlElement.Paths[0], bcnmafiamem.FileUploadUpldFile) {

								// 썸네일 디비모델 공통
								postFileBaseThumn.CartPostRegId = param.CartPostRegId
								postFileBaseThumn.RegSeq = param.ReqPostFile.PostApndFileIdx
								// 이미지를 슬라이스 하지 않기 때문에 항상 0임
								postFileBaseThumn.ApndFileDvCd = param.ReqPostFile.PostApndFileDvCd
								postFileBaseThumn.FileNm = param.TargetUrlElement.FilenameExt
								postFileBaseThumn.Regdt = param.SrvrTime
								postFileBaseThumn.Regr = param.MmbRegId

								// 구독게시물 여부에 따른 분기
								// 데이터베이스에 저장할 데이터도 함께 생성해 냄
								if existsPlan {
									// 구독게시물의 버킷
									param.DestBucketName = app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketSscrpFile]
									param.DestDomainUri = utility.MakeBucketDomainUri(param.DestBucketName, app.GetConfig().AwsBucketInfoAwsRegion)

									// 원본 파일처리 - 파일을 가공
									_, destFullUrl, filenameExt = param.CopyOriginalSscrpPostFile(encNew)
									if encNew.ErrCode() != nil {
										return
									}

									// 썸네일 처리
									if IsSameString(reqPostFile.PostApndFileDvCd, bcnmafiacart.PostApndFileImg) {
										// go func() {
										param.CreateThumbnailsSscrpPostFile(encNew, &postFileThumns)
										if encNew.ErrCode() != nil {
											return
										}
										// }()
									}
								} else {
									// 일반게시물의 버킷
									param.DestBucketName = app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile]
									param.DestDomainUri = utility.MakeBucketDomainUri(param.DestBucketName, app.GetConfig().AwsBucketInfoAwsRegion)

									// 비구독 일반 게시물의 첨부파일 처리
									// 원본 파일처리
									_, destFullUrl, filenameExt = param.CopyOriginalPostFile(encNew)
									if encNew.ErrCode() != nil {
										return
									}

									// 썸네일 처리
									if IsSameString(reqPostFile.PostApndFileDvCd, bcnmafiacart.PostApndFileImg) {
										// go func() {
										param.CreateThumbnailsPostFile(encNew, &postFileThumns)
										if encNew.ErrCode() != nil {
											return
										}
										// }()
									}
								}
								postFileMergedThumns = concatTwoSlice(postFileMergedThumns, postFileThumns)
								postFileThumns = []dbmlmafiacart.PostFileThumn{}

								_ = utility.RecastStruct(pf, &postMergedFile)
								postMergedFile.CartPostRegId = cartPost.CartPostRegId
								postMergedFile.RegSeq = reqPostFile.PostApndFileIdx
								postMergedFile.ApndFileDvCd = reqPostFile.PostApndFileDvCd
								postMergedFile.FileLogicPath = destFullUrl
								postMergedFile.FileNm = filenameExt
								postMergedFile.Regdt = srvrTime
								postMergedFile.Regr = pMmbInfo.MmbRegId
								postMergedFiles = append(postMergedFiles, postMergedFile)

								// 임시 디렉토리 파일은 차후 삭제
								deleteAWSTmpFiles = append(deleteAWSTmpFiles, param.TargetUrlElement)
							} else {
								// 임시디렉토리가 아니라면 순번만 변경해서 merge
								_ = utility.RecastStruct(pf, &postMergedFile)
								postMergedFile.RegSeq = reqPostFile.PostApndFileIdx
								postMergedFiles = append(postMergedFiles, postMergedFile)

								{ // 썸네일 처리
									postFileThumn.InitPostFileThumn()
									postFileThumn.CartPostRegId = pf.CartPostRegId
									postFileThumn.RegSeq = pf.RegSeq
									// 썸네일 조회
									postFileThumns = []dbmlmafiacart.PostFileThumn{}
									crdValid = tx.Find(&postFileThumns, postFileThumn).Order("img_thumn_seq")
									crdValid = nil
									// 썸네일의 파일 순번 변경
									if len(postFileThumns) > 0 {
										for _, pft := range postFileThumns {
											postFileTmpMergedThumns = append(postFileTmpMergedThumns, pft)
											postFileThumn = pft
											postFileThumn.RegSeq = postMergedFile.RegSeq
											postFileMergedThumns = append(postFileMergedThumns, postFileThumn)
										}
									}
									postFileThumns = []dbmlmafiacart.PostFileThumn{}
									postFileThumn.InitPostFileThumn()
								}
							}
						}
					}
				}

				// 요청 첨부파일 목록에 일치하는 정렬번호가 없다면 이 기존 파일은 삭제
				if !existsFile {
					postDeleteFiles = append(postDeleteFiles, pf)
				}
			}
		}

		{ // 신규파일 확인 및 정리
			// 요청의 첨부파일이 기존 첨부파일 목록에 없다면 추가할 신규 첨부파일임
			for _, reqPostFile := range pRequest.PostFileList {
				existsFile = false
				postCreateFile.InitPostFile()
				param.Init()
				postFileBaseThumn.InitPostFileThumn()

				// 신규 여부를 확인하기 위해 기존 첨부파일에 존재하는지 확인
				for _, pf := range postFiles {
					if IsSame(pf.RegSeq, reqPostFile.PostApndFileChgBefIdx) {
						existsFile = true
					}
				}

				// 요청 첨부파일이 기존 첨부파일 목록에 일치하는 정렬번호가 없다면 이 기존 파일은 신규
				if !existsFile {

					// 첨부파일구분코드 검사
					existComCd, err = ExistComCd(tx, bcnmafiacart.CdGrpIdPostApndFileDv, reqPostFile.PostApndFileDvCd)
					if !existComCd {
						encNew.SetTag("PostEdit --> ExistComCd(tx, bcnmafiacart.CdGrpIdPostApndFileDv, reqPostFile.PostApndFileDvCd)").
							SetErrCode(bcnmafiacommon.E001201996, bcnmafiacommon.E001201996Caus+err.Error(), bcnmafiacommon.E001201996Msg).
							SetErr(err)
						return
					}
					param.S3Info = s3Info
					param.SrvrTime = srvrTime
					param.CartNo = myDbmlCart.CartNo
					param.BrdNo = myDbmlCartBrd.BrdNo
					param.BrdTypCd = myDbmlCartBrd.BrdTypCd
					param.BltnNo = cartPost.BltnNo
					param.CartPostRegId = cartPost.CartPostRegId
					param.MmbRegId = pMmbInfo.MmbRegId
					param.ReqPostFile = reqPostFile
					param.TargetUrlElement = GetSplitFileUrl(reqPostFile.PostFileUrl)

					// 썸네일 디비모델 공통
					postFileBaseThumn.CartPostRegId = param.CartPostRegId
					postFileBaseThumn.RegSeq = param.ReqPostFile.PostApndFileIdx
					// 이미지를 슬라이스 하지 않기 때문에 항상 0임
					postFileBaseThumn.ApndFileDvCd = param.ReqPostFile.PostApndFileDvCd
					postFileBaseThumn.FileNm = param.TargetUrlElement.FilenameExt
					postFileBaseThumn.Regdt = param.SrvrTime
					postFileBaseThumn.Regr = param.MmbRegId

					// 구독게시물 여부에 따른 분기
					// 데이터베이스에 저장할 데이터도 함께 생성해 냄
					if existsPlan {
						// 구독게시물의 버킷
						param.DestBucketName = app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketSscrpFile]
						param.DestDomainUri = utility.MakeBucketDomainUri(param.DestBucketName, app.GetConfig().AwsBucketInfoAwsRegion)

						// 원본 파일처리 - 파일을 가공
						_, destFullUrl, filenameExt = param.CopyOriginalSscrpPostFile(encNew)
						if encNew.ErrCode() != nil {
							return
						}

						// 썸네일 처리
						if IsSameString(reqPostFile.PostApndFileDvCd, bcnmafiacart.PostApndFileImg) {
							// go func() {
							param.CreateThumbnailsSscrpPostFile(encNew, &postFileThumns)
							if encNew.ErrCode() != nil {
								return
							}
							// }()
						}
					} else {
						// 일반게시물의 버킷
						param.DestBucketName = app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile]
						param.DestDomainUri = utility.MakeBucketDomainUri(param.DestBucketName, app.GetConfig().AwsBucketInfoAwsRegion)

						// 비구독 일반 게시물의 첨부파일 처리
						// 원본 파일처리
						_, destFullUrl, filenameExt = param.CopyOriginalPostFile(encNew)
						if encNew.ErrCode() != nil {
							return
						}

						// 썸네일 처리
						if IsSameString(reqPostFile.PostApndFileDvCd, bcnmafiacart.PostApndFileImg) {
							// go func() {
							param.CreateThumbnailsPostFile(encNew, &postFileThumns)
							if encNew.ErrCode() != nil {
								return
							}
							// }()
						}
					}
					postFileMergedThumns = concatTwoSlice(postFileMergedThumns, postFileThumns)
					postFileThumns = []dbmlmafiacart.PostFileThumn{}

					postCreateFile.CartPostRegId = cartPost.CartPostRegId
					postCreateFile.RegSeq = reqPostFile.PostApndFileIdx
					postCreateFile.ApndFileDvCd = reqPostFile.PostApndFileDvCd
					postCreateFile.FileLogicPath = destFullUrl
					postCreateFile.FileNm = filenameExt
					postCreateFile.Regdt = srvrTime
					postCreateFile.Regr = pMmbInfo.MmbRegId
					postCreateFiles = append(postCreateFiles, postCreateFile)

					// 임시 디렉토리 파일은 차후 삭제
					deleteAWSTmpFiles = append(deleteAWSTmpFiles, param.TargetUrlElement)
				}
			}
		}

		if len(postDeleteFiles) > 0 {
			// 삭제 파일의 썸네일들을 삭제
			for _, v := range postDeleteFiles {
				crdValid = tx.Where(`cart_post_reg_id = ? and reg_seq = ?`, v.CartPostRegId, v.RegSeq).Delete(&postDeleteFileThumn)
				err = crdValid.Error
				if err != nil {
					encNew.SetTag("PostEdit --> Delete(&postDeleteFileThumn)").
						SetErrCode(bcnmafiacommon.E001201155, bcnmafiacommon.E001201155Caus, bcnmafiacommon.E001201155Msg).
						SetErr(err).
						Logs("postDeleteFileThumn", postDeleteFileThumn)
					return
				}
			}
			crdValid = nil

			// 삭제할 파일 디비삭제
			crdValid = tx.Delete(&postDeleteFiles)
			err = crdValid.Error
			if err != nil {
				encNew.SetTag("PostEdit --> Delete(&postDeleteFiles)").
					SetErrCode(bcnmafiacommon.E001201155, bcnmafiacommon.E001201155Caus, bcnmafiacommon.E001201155Msg).
					SetErr(err).
					Logs("postDeleteFiles", postDeleteFiles)
				return
			}
			if crdValid.RowsAffected < int64(len(postDeleteFiles)) {
				encNew.SetTag("PostEdit --> Delete(&postDeleteFiles) crdValid.RowsAffected < int64(len(postDeleteFiles))").
					SetErrCode(bcnmafiacommon.E001201156, bcnmafiacommon.E001201156Caus, bcnmafiacommon.E001201156Msg).
					Logs("postDeleteFiles", postDeleteFiles)
				return
			}
			crdValid = nil
		}

		if len(postMergedFiles) > 0 || len(postCreateFiles) > 0 {
			// 최종 병합된 파일목록 디비업데이트
			latestFiles = concatTwoSlice(postMergedFiles, postCreateFiles)
			crdValid = tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(&latestFiles)
			err = crdValid.Error
			if err != nil {
				encNew.SetTag("PostEdit --> Create(&latestFiles)").
					SetErrCode(bcnmafiacommon.E001701114, bcnmafiacommon.E001701114Caus, bcnmafiacommon.E001701114Msg).
					SetErr(err).
					Logs("latestFiles", latestFiles)
				return
			}
			crdValid = nil
		}

		// 썸네일 디비업데이트
		if len(postFileMergedThumns) > 0 {

			if len(postFileTmpMergedThumns) > 0 {
				// 썸네일 모두 삭제
				crdValid = tx.Delete(&postFileTmpMergedThumns)
				err = crdValid.Error
				if err != nil {
					encNew.SetTag("PostEdit --> Delete(&postFileTmpMergedThumns)").
						SetErrCode(bcnmafiacommon.E001701118, bcnmafiacommon.E001701118Caus, bcnmafiacommon.E001701118Msg).
						SetErr(err).
						Logs("postFileTmpMergedThumns", postFileTmpMergedThumns)
					return
				}
				if len(postFileTmpMergedThumns) != int(crdValid.RowsAffected) {
					encNew.SetTag("PostEdit --> Delete(&postFileTmpMergedThumns) len(postFileTmpMergedThumns) != int(crdValid.RowsAffected)").
						SetErrCode(bcnmafiacommon.E001701119, bcnmafiacommon.E001701119Caus, bcnmafiacommon.E001701119Msg).
						SetErr(err).
						Logs("postFileTmpMergedThumns", postFileTmpMergedThumns)
					return
				}
				crdValid = nil
			}

			// 최종 썸네일 목록 insert
			crdValid = tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(&postFileMergedThumns)
			err = crdValid.Error
			if err != nil {
				encNew.SetTag("PostEdit --> Create(&postFileMergedThumns)").
					SetErrCode(bcnmafiacommon.E001701117, bcnmafiacommon.E001701117Caus, bcnmafiacommon.E001701117Msg).
					SetErr(err).
					Logs("postFileMergedThumns", postFileMergedThumns)
				return
			}
			if len(postFileMergedThumns) != int(crdValid.RowsAffected) {
				encNew.SetTag("PostEdit --> Create(&postFileMergedThumns)").
					SetErrCode(bcnmafiacommon.E001701120, bcnmafiacommon.E001701120Caus, bcnmafiacommon.E001701120Msg).
					SetErr(err).
					Logs("sscrpPlansOfPost", sscrpPlansOfPost)
				return
			}
			crdValid = nil
		}
	}

	if existsPlan {
		// 게시물의 플랜 목록 조회
		crdValid = tx.Table(`(select * from sscrp_plan where cart_reg_id = ? and sscrp_plan_st_cd = ?) sscrp_plan`, myDbmlCart.CartRegId, bcnmafiacart.SscrpPlanStSale).
			Joins(`inner join (select * from post_sscrp_plan where cart_post_reg_id = ?) psp
							on psp.sscrp_plan_reg_id = sscrp_plan.sscrp_plan_reg_id`, cartPost.CartPostRegId).
			Find(&sscrpPlansOfPost)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("PostEdit --> Find(&sscrpPlansOfPost)").
				SetErrCode(bcnmafiacommon.E001701101, bcnmafiacommon.E001701101Caus, bcnmafiacommon.E001701101Msg).
				SetErr(err).
				Logs("sscrpPlansOfPost", sscrpPlansOfPost)
			return
		}
		crdValid = nil

		// 조회된 게시물구독플랜에서 요청의 게시물구독플랜에 없는 플랜을 삭제할 목록으로 등록
		var existsPostSscrpPlanNo bool
		for _, v := range sscrpPlansOfPost {
			existsPostSscrpPlanNo = false
			for _, w := range pRequest.PostSscrpPlanList {
				if strings.Compare(v.SscrpPlanNo, w.SscrpPlanNo) == 0 {
					existsPostSscrpPlanNo = true
				}
			}
			// 요청에 없는 조회된 게시물구독플랜은 삭제 큐에 적재
			if !existsPostSscrpPlanNo {
				delDbmlPostSscrpPlans = append(delDbmlPostSscrpPlans, dbmlmafiassc.PostSscrpPlan{
					SscrpPlanRegId: v.SscrpPlanRegId,
					CartPostRegId:  cartPost.CartPostRegId,
				})
			}
		}

		// 요청한 게시물구독플랜이 조회된 게시물구독플랜 중에 없으면 추가할 플랜으로 등록하면서 구독플랜 정보를 조회
		for _, y := range pRequest.PostSscrpPlanList {
			existsPostSscrpPlanNo = false
			for _, z := range sscrpPlansOfPost {
				if strings.Compare(y.SscrpPlanNo, z.SscrpPlanNo) == 0 {
					existsPostSscrpPlanNo = true
				}
			}
			// 조회된 게시물구독플랜 안에 요청한 게시물구독플랜이 없으면 추가할게시물구독플랜 큐에 적재
			if !existsPostSscrpPlanNo {
				addPostSscrpPlans = append(addPostSscrpPlans, y.SscrpPlanNo)
			}
		}

		if len(addPostSscrpPlans) > 0 {
			// 추가할 게시물구독플랜의 구독플랜등록아이디를 조회한 후 게시물구독플랜 목록 만들기
			crdValid = tx.Select(`sp.sscrp_plan_reg_id	SscrpPlanRegId
									, ? 						CartPostRegId
									, now()						Regdt
									, ?							Regr`,
				cartPost.CartPostRegId, pMmbInfo.MmbRegId).
				Table(`(select * from sscrp_plan where cart_reg_id = ?) sp`, myDbmlCart.CartRegId).
				Where(`sscrp_plan_no in ?`, addPostSscrpPlans).
				Find(&addDbmlPostSscrpPlans)
			err = crdValid.Error
			if err != nil {
				encNew.SetTag("PostEdit --> Find(&addDbmlPostSscrpPlans)").
					SetErrCode(bcnmafiacommon.E001701105, bcnmafiacommon.E001701105Caus, bcnmafiacommon.E001701105Msg).
					SetErr(err).
					Logs("addPostSscrpPlans", addPostSscrpPlans).
					Logs("addDbmlPostSscrpPlans", addDbmlPostSscrpPlans)
				return
			}
			if crdValid.RowsAffected < 1 {
				encNew.SetTag("PostEdit --> Find(&addDbmlPostSscrpPlans) crdValid.RowsAffected < 1").
					SetErrCode(bcnmafiacommon.E001701106, bcnmafiacommon.E001701106Caus, bcnmafiacommon.E001701106Msg).
					Logs("addPostSscrpPlans", addPostSscrpPlans).
					Logs("addDbmlPostSscrpPlans", addDbmlPostSscrpPlans)
				return
			}
			crdValid = nil
			// encNew.Logging("PostEdit --> Find(&addDbmlPostSscrpPlans)", "pRequest.PostSscrpPlanList", pRequest.PostSscrpPlanList, "addDbmlPostSscrpPlans", addDbmlPostSscrpPlans)
		}

		// 플랜게시물 테이블에서 삭제할 플랜 처리
		if len(delDbmlPostSscrpPlans) > 0 {
			crdValid = tx.Delete(&delDbmlPostSscrpPlans)
			err = crdValid.Error
			if err != nil {
				encNew.SetTag("PostEdit --> Delete(&delDbmlPostSscrpPlans)").
					SetErrCode(bcnmafiacommon.E001701103, bcnmafiacommon.E001701103Caus, bcnmafiacommon.E001701103Msg).
					Logs(err)
				return
			}
			if crdValid.RowsAffected != int64(len(delDbmlPostSscrpPlans)) {
				encNew.SetTag("PostEdit --> Delete(&delDbmlPostSscrpPlans) crdValid.RowsAffected != int64(len(delDbmlPostSscrpPlans))").
					SetErrCode(bcnmafiacommon.E001701104, bcnmafiacommon.E001701104Caus, bcnmafiacommon.E001701104Msg).
					Logs("서버 오류 - 회원의 카르텔 방문에 따른 방문수 업데이트 실패")
				return
			}
			crdValid = nil
		}

		if len(addDbmlPostSscrpPlans) > 0 {
			// 추가할 게시물구독플랜 저장
			crdValid = tx.Create(&addDbmlPostSscrpPlans)
			err = crdValid.Error
			if err != nil {
				encNew.SetTag("PostEdit --> Create(&addDbmlPostSscrpPlans)").
					SetErrCode(bcnmafiacommon.E001701103, bcnmafiacommon.E001701103Caus, bcnmafiacommon.E001701103Msg).
					Logs(err)
				return
			}
			if crdValid.RowsAffected != int64(len(addDbmlPostSscrpPlans)) {
				encNew.SetTag("PostEdit --> Create(&addDbmlPostSscrpPlans) crdValid.RowsAffected != int64(len(addDbmlPostSscrpPlans))").
					SetErrCode(bcnmafiacommon.E001701104, bcnmafiacommon.E001701104Caus, bcnmafiacommon.E001701104Msg).
					Logs(addDbmlPostSscrpPlans)
				return
			}
			crdValid = nil
		}
	}

	// -- 게시물 등록
	// cartPost.CartPostRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdPost, bcnmafiacart.SuffixRegIdPost)
	// cartPost.CartBrdRegId = myDbmlCartBrd.CartBrdRegId
	// cartPost.PrtsCartPostRegId = ""
	// cartPost.PostLvl = 0
	// cartPost.MmbRegId = pMmbInfo.MmbRegId
	// cartPost.BltnNo = utility.MakeBizNumber(bcnmafiacart.PrefixString, bcnmafiacart.SuffixNumber)
	// cartPost.Title = &sql.NullString{}
	cartPost.Ctt = pRequest.PostCtt
	// cartPost.PostStCd = bcnmafiacart.CartPosting
	cartPost.FileApndYn = pRequest.FileApndYn
	cartPost.FileTotCnt = sql.NullInt64{Int64: int64(len(pRequest.PostFileList)), Valid: true}
	// cartPost.ComentTotCnt = 0
	// cartPost.Regdt = srvrTime
	// cartPost.Regr = pMmbInfo.MmbRegId
	cartPost.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	cartPost.Modifr = sql.NullString{String: pMmbInfo.MmbRegId, Valid: true}
	cartPost.ComentWrtgYn = bcnmafiacart.FlagY // UI상 댓글작성여부를 받는 순단이 없으므로 기본적으로 Y로 할당. 단 공지사항은 댓글작성여부를 받으므로 공지사항 등록 API에서 댓글여부를 저장해야 함.
	cartPost.SscrpPostInqYn = pRequest.BdyRlseYn
	cartPost.SscrpComentInqYn = pRequest.ComentRlseYn
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostEdit --> cartPost", cartPost)

	crdValid = tx.Updates(&cartPost)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("PostEdit --> Updates(&cartPost)").
			SetErrCode(bcnmafiacommon.E001201082, bcnmafiacommon.E001201082Caus, bcnmafiacommon.E001201082Msg).
			SetErr(err).
			Logs(cartPost)
		return
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("PostEdit --> Updates(&cartPost) crdValid.RowsAffected < 1").
			SetErrCode(bcnmafiacommon.E001201083, bcnmafiacommon.E001201083Caus, bcnmafiacommon.E001201083Msg).
			Logs(cartPost)
		return
	}
	crdValid = nil

	// 임시파일의 버킷으로 설정
	s3Info = utility.NewS3InfoByKey(app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])
	var out *s3.DeleteObjectOutput
	// 임시파일 삭제
	for _, tpf := range deleteAWSTmpFiles {
		out, err = s3Info.DeleteObject(tpf.PathNFile)
		if err != nil {
			utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug).Loggingf("SscrpPostReg --> s3.S3Info.DeleteObject(tpf.PathNFile)", "out", out, "err", err)
		}
	}

	// 데이터베이스 테이블 부터 처리(물리 파일 처리할 정보 생성)
	// 		기존 첨부파일의 처리
	// 		요청정보에서 삭제된 것 처리
	// 		기존 첨부파일에서 변경된 것 처리(이 때는 삭제할 파일도 정리해야 함.)

	// 		신규 첨부파일의 등록

	// 물리 파일처리
	//		삭제할 파일(변경 파일 포함) 처리
	//		추가할 파일 처릴

	reply.BrdNo = myDbmlCartBrd.BrdNo
	reply.BrdTypCd = myDbmlCartBrd.BrdTypCd
	reply.BltnNo = cartPost.BltnNo

	reply.IsMovedFiles = isMovedFiles

	reply.DbmlCart = &myDbmlCart
	reply.DbmlCartBrd = &myDbmlCartBrd
	reply.DbmlCartPost = &cartPost
	reply.DbmlMmbNtryCartInfo = &myDbmlMmbNtryCartInfo
	reply.DbmlCartBrd = &myDbmlCartBrd
	reply.DbmlMmbNtryCartAdminInfo = &myDbmlMmbNtryCartAdminInfo
	reply.DbmlCartMmbGrd = &myDbmlCartMmbGrd
	reply.DbmlCartBrdAuthInfo = &myDbmlCartBrdAuthInfo
	reply.DbmlSscrpPlan = &myDbmlSscrpPlan
	reply.DbmlMmbSscrpPlan = &myDbmlMmbSscrpPlan

	return
}

// PostEditForStreaming 게시물 수정 통합
// Description : encNew가 nil 이면 오류 발생함에 유의. 요청파라미터 및 반환값은 게시물 등록과 동일함.  함수파라미터에 게시판 유형에 따라 처리됨.
// pBrdTypCd : 호출하는 API가 어떤 게시판 종류인지의 코드
func PostEditForStreaming(tx *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, encNew *utility.ErrNCode, pBrdTypCd string, s3Info *utility.S3Info, pRequest bmlmafiassc.PostEditReqV130) (
	reply bmlmafiassc.PostEditForStreamingReply) {

	// 개설자, 운영자 확인 및 각종 처리에 필요한 정보 조회
	var (
		myDbmlCart                 dbmlmafiacart.Cart
		myDbmlCartBrd              dbmlmafiacart.CartBrd
		myDbmlCartBrdAuthInfo      dbmlmafiacart.CartBrdAuthInfo
		myDbmlMmbNtryCartInfo      dbmlmafiacart.MmbNtryCartInfo
		myDbmlMmbNtryCartAdminInfo dbmlmafiacart.MmbNtryCartAdminInfo
		myDbmlCartMmbGrd           dbmlmafiacart.CartMmbGrd
		myDbmlSscrpPlan            dbmlmafiassc.SscrpPlan
		myDbmlMmbSscrpPlan         dbmlmafiassc.MmbSscrpPlan

		cartPost       dbmlmafiacart.CartPost
		sscrpPlan      dbmlmafiassc.SscrpPlan
		postSscrpPlans []dbmlmafiassc.SscrpPlan
		postFile       dbmlmafiacart.PostFile
		postFiles      []dbmlmafiacart.PostFile

		strmVideoFileList []bmlmafiacart.StrmVideoFileList4ShtplPostRegReply // 반환할 스트리밍 파일 목록

		sscrpPlansOfPost []dbmlmafiassc.SscrpPlan // 게시물의 구독 플랜

		delDbmlPostSscrpPlans []dbmlmafiassc.PostSscrpPlan // 삭제할 게시물구독플랜 목록
		addDbmlPostSscrpPlans []dbmlmafiassc.PostSscrpPlan // 추가할 게시물구독플랜 목록
		addPostSscrpPlans     []string                     // 추가할 구독플랜번호 목록

		// 게시물 처리 완료 후 가장 최후에 aws 에서 삭제할 파일 경로 목록
		deleteAWSTmpFiles []UrlElement

		existsPlan, existsFile bool
		postStCdForReg         string

		srvrTime     time.Time
		err          error
		enc          *utility.ErrNCode
		crdValid     *gorm.DB
		isMovedFiles bool
	)

	pRequest.FileApndYn = strings.ToUpper(pRequest.FileApndYn)
	pRequest.BdyRlseYn = strings.ToUpper(pRequest.BdyRlseYn)
	pRequest.ComentRlseYn = strings.ToUpper(pRequest.ComentRlseYn)
	pRequest.ComentWrtgYn = strings.ToUpper(pRequest.ComentWrtgYn)

	// 요청정보 검사
	if !IsValidYNWithEmpty(pRequest.FileApndYn) ||
		!IsValidYNWithEmpty(pRequest.BdyRlseYn) ||
		!IsValidYNWithEmpty(pRequest.ComentRlseYn) ||
		!IsValidYNWithEmpty(pRequest.ComentWrtgYn) {
		encNew.SetTag("SscrpPostReg --> pRequest.FileApndYn").
			SetErrCode(bcnmafiacommon.E000499996, bcnmafiacommon.E000499996Caus, bcnmafiacommon.E000499996Msg).
			Logs("pRequest.FileApndYn", pRequest.FileApndYn).
			Logs("pRequest.BdyRlseYn", pRequest.BdyRlseYn).
			Logs("pRequest.ComentRlseYn", pRequest.ComentRlseYn).
			Logs("pRequest.ComentRlseYn", pRequest.ComentWrtgYn)
		return
	}

	// 회원여부 및 카르텔 가입여부를 확인하고 카르텔, 카르텔 가입정보, 카르텔 운영자정보, 권한 그룹을 조회한 후 구독 게시물 수정 권한을 확인
	getCartNBrdNEntryCheckPostAuth(tx, pMmbInfo, encNew, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyChg,
		&myDbmlCart, &myDbmlMmbNtryCartInfo, &myDbmlCartBrd, &myDbmlMmbNtryCartAdminInfo, &myDbmlCartMmbGrd, &myDbmlCartBrdAuthInfo, &myDbmlSscrpPlan, &myDbmlMmbSscrpPlan)
	if encNew.ErrCode() != nil {
		return
	}

	// 호출된 API의 게시판 종류(pBrdTypCd)가 요청의 게시물이 속한 게시판 종류와 다를 때 오류 처리
	IsThisBoard(bcnmafiacart.BrdTypes(pBrdTypCd), myDbmlCartBrd.BrdTypCd, encNew)
	if encNew.ErrCode() != nil {
		return
	}

	// 비회원이고 공개되지 않은 게시판이라면 오류메시지 반환
	if !isJoinedCart(myDbmlMmbNtryCartInfo.CartNtryStCd) && IsFalseString(myDbmlCartBrd.RlseYn) {
		encNew.SetTag("PostEdit --> RlseYn").
			SetErrCode(bcnmafiacommon.E001201119, bcnmafiacommon.E001201119Caus, bcnmafiacommon.E001201119Msg).
			SetErr(err).
			Logs(myDbmlMmbNtryCartInfo, myDbmlCartBrd)
		return
	}

	// 첨부파일 유무
	existsFile = IsTrueString(pRequest.FileApndYn)
	// 플랜 유무 : 구독 게시판이라면 플랜이 필수
	existsPlan = IsSameString(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp)

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(tx)

	// 첨부파일 누락
	if existsFile {
		// 게시물 등록시 기본적인 상태는 게시중
		postStCdForReg = bcnmafiacart.CartPosting
		if len(pRequest.PostFileList) < 1 {
			encNew.SetTag("PostEdit --> len(pRequest.PostFileList)").
				SetErrCode(bcnmafiacommon.E000499997, bcnmafiacommon.E000499997Caus, bcnmafiacommon.E000499997Msg).
				Logs("pRequest.FileApndYn", pRequest.FileApndYn).
				Logs("pRequest.PostFileList", pRequest.PostFileList)
			return
		}
	}

	// 플랜 누락
	if existsPlan {
		// 요청정보에 게시물의 플랜목록이 없다면 오류
		if len(pRequest.PostSscrpPlanList) < 1 {
			encNew.SetTag("PostEdit --> len(pRequest.PostSscrpPlanList)").
				SetErrCode(bcnmafiacommon.E000499997, bcnmafiacommon.E000499997Caus, bcnmafiacommon.E000499997Msg).
				Logs("pRequest.PostSscrpPlanList", pRequest.PostSscrpPlanList)
			return
		}

		// 플랜 조회
		for _, v := range pRequest.PostSscrpPlanList {
			sscrpPlan.SscrpPlanNo = v.SscrpPlanNo
			postSscrpPlans = append(postSscrpPlans, sscrpPlan)
		}
		// 요청에 해당하는 카르텔 플랜조회
		crdValid = tx.Find(&postSscrpPlans, postSscrpPlans)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("PostEdit --> Find(&postSscrpPlans, postSscrpPlans)").
				SetErrCode(bcnmafiacommon.E001701101, bcnmafiacommon.E001701101Caus, bcnmafiacommon.E001701101Msg).
				SetErr(err).
				Logs("sscrpPlan", sscrpPlan).
				Logs("postSscrpPlans", postSscrpPlans)
			return
		}
		if crdValid.RowsAffected < 1 {
			encNew.SetTag("PostEdit --> Find(&postSscrpPlans, postSscrpPlans) crdValid.RowsAffected < 1").
				SetErrCode(bcnmafiacommon.E001701102, bcnmafiacommon.E001701102Caus, bcnmafiacommon.E001701102Msg).
				SetErr(err).
				Logs("sscrpPlan", sscrpPlan).
				Logs("postSscrpPlans", postSscrpPlans)
			return
		}
		crdValid = nil
		// encNew.Logging("PostEdit --> Find(&postSscrpPlans, postSscrpPlans)", pRequest.PostSscrpPlanList, postSscrpPlans)
	}

	// 기존 게시물 조회
	cartPost.CartBrdRegId = myDbmlCartBrd.CartBrdRegId
	cartPost.BltnNo = pRequest.BltnNo
	crdValid = tx.Find(&cartPost, cartPost)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("PostEdit --> Find(&cartPost, cartPost)").
			SetErrCode(bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg).
			SetErr(err).
			Logs("cartPost", cartPost)
		return
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("PostEdit --> Find(&cartPost, cartPost) crdValid.RowsAffected < 1").
			SetErrCode(bcnmafiacommon.E001201016, bcnmafiacommon.E001201016Caus, bcnmafiacommon.E001201016Msg).
			Logs("cartPost", cartPost)
		return
	}
	crdValid = nil

	// 게시물 상태에 따른 오류 처리
	enc = getErrorMsgForCartPostStV110(pMmbInfo, cartPost.CartPostRegId, cartPost.PostStCd)
	utility.EncConverter(enc, encNew)
	if encNew.ErrCode() != nil {
		return
	}

	// 자신의 글인지 확인
	if strings.Compare(cartPost.Regr, pMmbInfo.MmbRegId) != 0 {
		encNew.SetTag("PostEdit --> strings.Compare(cartPost.Regr, pMmbInfo.MmbRegId) != 0").
			SetErrCode(bcnmafiacommon.E001201089, bcnmafiacommon.E001201089Caus, bcnmafiacommon.E001201089Msg).
			Logs(cartPost.Regr, pMmbInfo.MmbRegId, strings.Compare(cartPost.Regr, pMmbInfo.MmbRegId))
		return
	}

	if existsFile {
		// 첨부파일 원본 목록 조회
		postFile.InitPostFile()
		postFile.CartPostRegId = cartPost.CartPostRegId
		crdValid = tx.Find(&postFiles, &postFile)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("PostEdit --> Find(&postFiles, &postFile)").
				SetErrCode(bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg).
				SetErr(err)
			return
		}
		crdValid = nil

		var (
			destFullUrl string // 데이터베이스를 위한 최종 저장될 경로 - 원본
			filenameExt string
			existsFile  bool // 기존 첨부파일이 요청정보에 없는지 확인하기 위함. 있으면 true
			existComCd  bool

			postCreateFile          dbmlmafiacart.PostFile
			postCreateFiles         []dbmlmafiacart.PostFile // 요청정보와 기존 게시물파일 비교 신규파일목록
			postMergedFile          dbmlmafiacart.PostFile
			postMergedFiles         []dbmlmafiacart.PostFile // 요청정보와 기존 게시물파일 비교 수정파일목록
			postDeleteFiles         []dbmlmafiacart.PostFile // 기존 게시물파일에서 삭제파일목록
			latestFiles             []dbmlmafiacart.PostFile
			postFileThumn           dbmlmafiacart.PostFileThumn
			postFileThumns          []dbmlmafiacart.PostFileThumn
			postDeleteFileThumn     dbmlmafiacart.PostFileThumn
			postFileTmpMergedThumns []dbmlmafiacart.PostFileThumn
			postFileMergedThumns    []dbmlmafiacart.PostFileThumn
			postFileBaseThumn       dbmlmafiacart.PostFileThumn

			param postFileProcessParam

			presignedRequestInfo bmlmafiacart.PresignedRequestInfo
			strmVideoObjectTag   bmlmafiacart.StrmVideoObjectTag
			strmVideoFile        bmlmafiacart.StrmVideoFileList4ShtplPostRegReply

			reqPostFileV120 bmlmafiacart.PostFileForPostChgV120
		)

		{ // 기존 데이터에서 삭제할 수정할 데이터 정리
			// 기존 첨부파일 기준
			for _, pf := range postFiles {
				existsFile = false

				// 기존 첨부파일에서 병합해야하는 항목 처리
				for _, reqPostFile := range pRequest.PostFileList {

					reqPostFileV120.Init()
					_ = utility.RecastStruct(reqPostFile, &reqPostFileV120)

					// 첨부파일구분코드 검사
					b, e := ExistComCd(tx, bcnmafiacart.CdGrpIdPostApndFileDv, reqPostFile.PostApndFileDvCd)
					if !b {
						encNew.SetTag("PostEdit --> ExistComCd(tx, bcnmafiacart.CdGrpIdPostApndFileDv, reqPostFile.PostApndFileDvCd)").
							SetErrCode(bcnmafiacommon.E001201996, bcnmafiacommon.E001201996Caus, bcnmafiacommon.E001201996Msg).
							SetErr(e)
						return
					}

					param.Init()
					postMergedFile.InitPostFile()
					postFileBaseThumn.InitPostFileThumn()

					// 이번 순번과 동일한 정렬번호면 수행
					if IsSame(pf.RegSeq, reqPostFile.PostApndFileChgBefIdx) {
						// 기존 0번째 파일은 삭제됨. 1번부터 시작되도록 변경함
						if pf.RegSeq == 0 {
							postDeleteFiles = append(postDeleteFiles, pf)
						}

						existsFile = true

						// 파일의 변경이 없는지 확인
						if IsSameString(pf.FileLogicPath, reqPostFile.PostFileUrl) {
							// 데이터베이스의 순번과 비교시 변경된 경우
							if !IsSame(pf.RegSeq, reqPostFile.PostApndFileIdx) {
								// 요청의 이전번호 순번과 데이터베이스의 순번과 일치하지 않으면 뭔가 이상한 것임. 프로세스 종료
								if !IsSame(pf.RegSeq, reqPostFile.PostApndFileChgBefIdx) {
									encNew.SetTag("PostEdit --> !IsSame(pf.RegSeq, reqPostFile.PostApndFileChgBefIdx)").
										SetErrCode(bcnmafiacommon.E001701113, bcnmafiacommon.E001701113Caus, bcnmafiacommon.E001701113Msg).
										Logs("sscrpPlansOfPost", sscrpPlansOfPost)
									return
								}

								// 순번만 요청정보의 것으로 변경.
								postMergedFile = pf
								// 이전 순번과 비교할 필요도 없음.
								postMergedFile.RegSeq = reqPostFile.PostApndFileIdx
								postMergedFiles = append(postMergedFiles, postMergedFile)

								// 썸네일 처리
								if IsSameString(reqPostFile.PostApndFileDvCd, bcnmafiacart.PostApndFileImg) {
									postFileThumn.InitPostFileThumn()
									postFileThumn.CartPostRegId = pf.CartPostRegId
									postFileThumn.RegSeq = pf.RegSeq
									// 썸네일 조회
									postFileThumns = []dbmlmafiacart.PostFileThumn{}
									crdValid = tx.Find(&postFileThumns, postFileThumn).Order("img_thumn_seq")
									crdValid = nil
									// 썸네일의 파일 순번 변경
									if len(postFileThumns) > 0 {
										for _, pft := range postFileThumns {
											postFileTmpMergedThumns = append(postFileTmpMergedThumns, pft)
											postFileThumn = pft
											postFileThumn.RegSeq = postMergedFile.RegSeq
											postFileMergedThumns = append(postFileMergedThumns, postFileThumn)
										}
									}
									postFileThumns = []dbmlmafiacart.PostFileThumn{}
									postFileThumn.InitPostFileThumn()
								}

								// 동영상인 경우 구독/비구독 동일하게 처리됨
								if IsSameString(reqPostFile.PostApndFileDvCd, bcnmafiacart.PostApndFileVideo) &&
									// 변환중, 변환완료가 아닌 경우 업로드할 url을 반환
									!(IsSameString(pf.PostFileStCd, string(bcnmafiacart.PostFileStConverting)) || IsSameString(pf.PostFileStCd, string(bcnmafiacart.PostFileStConvertSuccess))) {

									{ // 미디어 컨버터로부터 업로드할 s3 저장소의 경로(Presigned URL) 받아오기
										// 스트리밍 비디오 객체 태그
										strmVideoObjectTag.Init()
										strmVideoObjectTag.CartNo = pRequest.CartNo
										strmVideoObjectTag.BrdNo = pRequest.BrdNo
										strmVideoObjectTag.BrdTypCd = pBrdTypCd
										strmVideoObjectTag.BltnNo = cartPost.BltnNo
										strmVideoObjectTag.PostFileNo = utility.MakeBizNumber(bcnmafiacart.PrefixPostFile, bcnmafiacart.SuffixNo17)
										strmVideoObjectTag.SetVideoWidth(reqPostFile.CttMetaData.CttOrgResolWdth)
										strmVideoObjectTag.SetVideoHeight(reqPostFile.CttMetaData.CttOrgResolHght)
										// 첨부파일 경로가 파일명임
										presignedRequestInfo, err = getPresignedUrlForCartVideoUpldV2(pBrdTypCd, reqPostFile.PostFileUrl, strmVideoObjectTag)
										if err != nil {
											encNew.SetTag("PostEdit --> getPresignedUrlForCartVideoUpldV2()").
												SetErrCode(bcnmafiacommon.E002400002, bcnmafiacommon.E002400002Caus, bcnmafiacommon.E002400002Msg).
												SetErr(err).
												Logfs("pBrdTypCd", pBrdTypCd, "v.PostFileUrl", reqPostFile.PostFileUrl, "strmVideoObjectTag", strmVideoObjectTag)
										}
										// 동영상이 변환중이더라도 '게시중'인 상태로 두어서 조회할 수 있게 해야 함.
										// // 게시물 첨부파일에 동영상이 있다면 상태는 변환중으로 변경
										// postStCdForReg = bcnmafiacart.CartPostConvertingMedia
									}

									strmVideoFile.StrmVideoFileIdx = reqPostFile.PostApndFileIdx
									strmVideoFile.StrmVideoFileUrl = presignedRequestInfo.UpldUrl
									strmVideoFile.StrmVideoUpldHeadr = presignedRequestInfo.Header
									strmVideoFileList = append(strmVideoFileList, strmVideoFile)
								}
							}
						} else
						// 첨부파일 url이 이 순번의 경로와 다른 경우
						{
							// 변경된 파일처리 (기존파일 삭제 - 이건 보류함 롤백해야할 수 있음)

							// 첨부파일구분코드 검사
							existComCd, err = ExistComCd(tx, bcnmafiacart.CdGrpIdPostApndFileDv, reqPostFile.PostApndFileDvCd)
							if !existComCd {
								encNew.SetTag("PostEdit --> ExistComCd(tx, bcnmafiacart.CdGrpIdPostApndFileDv, reqPostFile.PostApndFileDvCd)").
									SetErrCode(bcnmafiacommon.E001201996, bcnmafiacommon.E001201996Caus+err.Error(), bcnmafiacommon.E001201996Msg).
									SetErr(err)
								return
							}

							param.S3Info = s3Info
							param.SrvrTime = srvrTime
							param.CartNo = myDbmlCart.CartNo
							param.BrdNo = myDbmlCartBrd.BrdNo
							param.BrdTypCd = myDbmlCartBrd.BrdTypCd
							param.BltnNo = cartPost.BltnNo
							param.CartPostRegId = cartPost.CartPostRegId
							param.MmbRegId = pMmbInfo.MmbRegId
							param.ReqPostFile = reqPostFileV120
							param.TargetUrlElement = GetSplitFileUrl(reqPostFile.PostFileUrl)

							var isNewFile bool // 기존 순번의 신규파일 여부

							// 동영상이고, http로 시작하지 않으면 신규
							if IsSameString(reqPostFile.PostApndFileDvCd, bcnmafiacart.PostApndFileVideo) &&
								!(strings.HasPrefix(reqPostFile.PostFileUrl, "http://") || strings.HasPrefix(reqPostFile.PostFileUrl, "https://")) {
								isNewFile = true
								// 구독이든 구독이 아니든 동일하게 처리됨
								// 미디어 컨버터로부터 업로드할 s3 저장소의 경로(Presigned URL) 받아오기
								// 스트리밍 비디오 객체 태그
								strmVideoObjectTag.Init()
								strmVideoObjectTag.CartNo = pRequest.CartNo
								strmVideoObjectTag.BrdNo = pRequest.BrdNo
								strmVideoObjectTag.BrdTypCd = pBrdTypCd
								strmVideoObjectTag.BltnNo = cartPost.BltnNo
								strmVideoObjectTag.PostFileNo = pf.PostFileNo
								strmVideoObjectTag.SetVideoWidth(reqPostFile.CttMetaData.CttOrgResolWdth)
								strmVideoObjectTag.SetVideoHeight(reqPostFile.CttMetaData.CttOrgResolHght)
								// 첨부파일 경로가 파일명임
								presignedRequestInfo, err = getPresignedUrlForCartVideoUpldV2(pBrdTypCd, reqPostFile.PostFileUrl, strmVideoObjectTag)
								if err != nil {
									encNew.SetTag("PostEdit --> getPresignedUrlForCartVideoUpldV2()").
										SetErrCode(bcnmafiacommon.E002400002, bcnmafiacommon.E002400002Caus, bcnmafiacommon.E002400002Msg).
										SetErr(err).
										Logfs("pBrdTypCd", pBrdTypCd, "v.PostFileUrl", reqPostFile.PostFileUrl, "strmVideoObjectTag", strmVideoObjectTag)
								}
								// 동영상이 변환중이더라도 '게시중'인 상태로 두어서 조회할 수 있게 해야 함.
								// // 게시물 첨부파일에 동영상이 있다면 상태는 변환중으로 변경
								// postStCdForReg = bcnmafiacart.CartPostConvertingMedia

								strmVideoFile.StrmVideoFileIdx = reqPostFile.PostApndFileIdx
								strmVideoFile.StrmVideoFileUrl = presignedRequestInfo.UpldUrl
								strmVideoFile.StrmVideoUpldHeadr = presignedRequestInfo.Header
								strmVideoFileList = append(strmVideoFileList, strmVideoFile)
							} else
							// 동영상 이외에 경로가 임시디렉토리이면 파일처리하고, 임시디렉토리가 아닌 기존 파일이면 데이터베이스만 변경
							if IsSameString(param.TargetUrlElement.Paths[0], bcnmafiamem.FileUploadUpldFile) {

								// 썸네일 디비모델 공통
								postFileBaseThumn.CartPostRegId = param.CartPostRegId
								postFileBaseThumn.RegSeq = param.ReqPostFile.PostApndFileIdx
								// 이미지를 슬라이스 하지 않기 때문에 항상 0임
								postFileBaseThumn.ApndFileDvCd = param.ReqPostFile.PostApndFileDvCd
								postFileBaseThumn.FileNm = param.TargetUrlElement.FilenameExt
								postFileBaseThumn.Regdt = param.SrvrTime
								postFileBaseThumn.Regr = param.MmbRegId

								// 구독게시물 여부에 따른 분기
								// 데이터베이스에 저장할 데이터도 함께 생성해 냄
								if existsPlan {
									// 구독게시물의 버킷
									param.DestBucketName = app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketSscrpFile]
									param.DestDomainUri = utility.MakeBucketDomainUri(param.DestBucketName, app.GetConfig().AwsBucketInfoAwsRegion)

									// 원본 파일처리 - 파일을 가공
									_, destFullUrl, filenameExt = param.CopyOriginalSscrpPostFile(encNew)
									if encNew.ErrCode() != nil {
										return
									}

									// 썸네일 처리
									if IsSameString(reqPostFile.PostApndFileDvCd, bcnmafiacart.PostApndFileImg) {
										// go func() {
										param.CreateThumbnailsSscrpPostFile(encNew, &postFileThumns)
										if encNew.ErrCode() != nil {
											return
										}
										// }()
									}
								} else {
									// 일반게시물의 버킷
									param.DestBucketName = app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile]
									param.DestDomainUri = utility.MakeBucketDomainUri(param.DestBucketName, app.GetConfig().AwsBucketInfoAwsRegion)

									// 비구독 일반 게시물의 첨부파일 처리
									// 원본 파일처리
									_, destFullUrl, filenameExt = param.CopyOriginalPostFile(encNew)
									if encNew.ErrCode() != nil {
										return
									}

									// 썸네일 처리
									if IsSameString(reqPostFile.PostApndFileDvCd, bcnmafiacart.PostApndFileImg) {
										// go func() {
										param.CreateThumbnailsPostFile(encNew, &postFileThumns)
										if encNew.ErrCode() != nil {
											return
										}
										// }()
									}
								}
								postFileMergedThumns = concatTwoSlice(postFileMergedThumns, postFileThumns)
								postFileThumns = []dbmlmafiacart.PostFileThumn{}

								// 임시 디렉토리 파일은 차후 삭제
								deleteAWSTmpFiles = append(deleteAWSTmpFiles, param.TargetUrlElement)

								strmVideoFileList = make([]bmlmafiacart.StrmVideoFileList4ShtplPostRegReply, 0)
							}

							// 신규파일 적재
							if isNewFile {
								_ = utility.RecastStruct(pf, &postMergedFile)
								postMergedFile.CartPostRegId = cartPost.CartPostRegId
								postMergedFile.RegSeq = reqPostFile.PostApndFileIdx
								postMergedFile.ApndFileDvCd = reqPostFile.PostApndFileDvCd
								postMergedFile.FileLogicPath = destFullUrl
								// 동영상 스트리밍 변환을 위해 상태값 초기화
								if IsSameString(reqPostFile.PostApndFileDvCd, bcnmafiacart.PostApndFileVideo) {
									postMergedFile.PostFileStCd = string(bcnmafiacart.PostFileStReq)
								}
								postMergedFile.PostFileNo = pf.PostFileNo
								postMergedFile.FileNm = filenameExt
								postMergedFile.Regdt = srvrTime
								postMergedFile.Regr = pMmbInfo.MmbRegId
								postMergedFiles = append(postMergedFiles, postMergedFile)
							} else { // 기존파일 순번만 변경
								_ = utility.RecastStruct(pf, &postMergedFile)
								postMergedFile.RegSeq = reqPostFile.PostApndFileIdx
								postMergedFiles = append(postMergedFiles, postMergedFile)

								// 썸네일 처리
								if IsSameString(reqPostFile.PostApndFileDvCd, bcnmafiacart.PostApndFileImg) {
									postFileThumn.InitPostFileThumn()
									postFileThumn.CartPostRegId = pf.CartPostRegId
									postFileThumn.RegSeq = pf.RegSeq
									// 썸네일 조회
									postFileThumns = []dbmlmafiacart.PostFileThumn{}
									crdValid = tx.Find(&postFileThumns, postFileThumn).Order("img_thumn_seq")
									crdValid = nil
									// 썸네일의 파일 순번 변경
									if len(postFileThumns) > 0 {
										for _, pft := range postFileThumns {
											postFileTmpMergedThumns = append(postFileTmpMergedThumns, pft)
											postFileThumn = pft
											postFileThumn.RegSeq = postMergedFile.RegSeq
											postFileMergedThumns = append(postFileMergedThumns, postFileThumn)
										}
									}
									postFileThumns = []dbmlmafiacart.PostFileThumn{}
									postFileThumn.InitPostFileThumn()
								}
							}
						}
					}
				}

				// 요청 첨부파일 목록에 일치하는 정렬번호가 없다면 이 기존 파일은 삭제
				if !existsFile {
					postDeleteFiles = append(postDeleteFiles, pf)
				}
			}
		}

		{ // 신규 추가 순번의 파일 확인 및 정리
			// 요청의 첨부파일이 기존 첨부파일 목록에 없다면 추가할 신규 첨부파일임
			for _, reqPostFile := range pRequest.PostFileList {

				reqPostFileV120.Init()
				_ = utility.RecastStruct(reqPostFile, &reqPostFileV120)

				existsFile = false
				postCreateFile.InitPostFile()
				param.Init()
				postFileBaseThumn.InitPostFileThumn()

				// 신규 여부를 확인하기 위해 기존 첨부파일에 존재하는지 확인
				for _, pf := range postFiles {
					if IsSame(pf.RegSeq, reqPostFile.PostApndFileChgBefIdx) {
						existsFile = true
					}
				}

				// 요청 첨부파일이 기존 첨부파일 목록에 일치하는 정렬번호가 없다면 이 기존 파일은 신규
				if !existsFile {

					// 첨부파일구분코드 검사
					existComCd, err = ExistComCd(tx, bcnmafiacart.CdGrpIdPostApndFileDv, reqPostFile.PostApndFileDvCd)
					if !existComCd {
						encNew.SetTag("PostEdit --> ExistComCd(tx, bcnmafiacart.CdGrpIdPostApndFileDv, reqPostFile.PostApndFileDvCd)").
							SetErrCode(bcnmafiacommon.E001201996, bcnmafiacommon.E001201996Caus+err.Error(), bcnmafiacommon.E001201996Msg).
							SetErr(err)
						return
					}
					param.S3Info = s3Info
					param.SrvrTime = srvrTime
					param.CartNo = myDbmlCart.CartNo
					param.BrdNo = myDbmlCartBrd.BrdNo
					param.BrdTypCd = myDbmlCartBrd.BrdTypCd
					param.BltnNo = cartPost.BltnNo
					param.CartPostRegId = cartPost.CartPostRegId
					param.MmbRegId = pMmbInfo.MmbRegId
					param.ReqPostFile = reqPostFileV120
					param.TargetUrlElement = GetSplitFileUrl(reqPostFile.PostFileUrl)

					// 썸네일 디비모델 공통
					postFileBaseThumn.CartPostRegId = param.CartPostRegId
					postFileBaseThumn.RegSeq = param.ReqPostFile.PostApndFileIdx
					// 이미지를 슬라이스 하지 않기 때문에 항상 0임
					postFileBaseThumn.ApndFileDvCd = param.ReqPostFile.PostApndFileDvCd
					postFileBaseThumn.FileNm = param.TargetUrlElement.FilenameExt
					postFileBaseThumn.Regdt = param.SrvrTime
					postFileBaseThumn.Regr = param.MmbRegId

					// 동영상인 경우 구독/비구독 동일하게 처리됨
					if IsSameString(reqPostFile.PostApndFileDvCd, bcnmafiacart.PostApndFileVideo) {

						{ // 미디어 컨버터로부터 업로드할 s3 저장소의 경로(Presigned URL) 받아오기
							// 스트리밍 비디오 객체 태그
							strmVideoObjectTag.Init()
							strmVideoObjectTag.CartNo = pRequest.CartNo
							strmVideoObjectTag.BrdNo = pRequest.BrdNo
							strmVideoObjectTag.BrdTypCd = pBrdTypCd
							strmVideoObjectTag.BltnNo = cartPost.BltnNo
							strmVideoObjectTag.PostFileNo = utility.MakeBizNumber(bcnmafiacart.PrefixPostFile, bcnmafiacart.SuffixNo17)
							strmVideoObjectTag.SetVideoWidth(reqPostFile.CttMetaData.CttOrgResolWdth)
							strmVideoObjectTag.SetVideoHeight(reqPostFile.CttMetaData.CttOrgResolHght)
							// 첨부파일 경로가 파일명임
							presignedRequestInfo, err = getPresignedUrlForCartVideoUpldV2(pBrdTypCd, reqPostFile.PostFileUrl, strmVideoObjectTag)
							if err != nil {
								encNew.SetTag("PostEdit --> getPresignedUrlForCartVideoUpldV2()").
									SetErrCode(bcnmafiacommon.E002400002, bcnmafiacommon.E002400002Caus, bcnmafiacommon.E002400002Msg).
									SetErr(err).
									Logfs("pBrdTypCd", pBrdTypCd, "v.PostFileUrl", reqPostFile.PostFileUrl, "strmVideoObjectTag", strmVideoObjectTag)
							}
							// 동영상이 변환중이더라도 '게시중'인 상태로 두어서 조회할 수 있게 해야 함.
							// // 게시물 첨부파일에 동영상이 있다면 상태는 변환중으로 변경
							// postStCdForReg = bcnmafiacart.CartPostConvertingMedia
						}

						strmVideoFile.StrmVideoFileIdx = reqPostFile.PostApndFileIdx
						strmVideoFile.StrmVideoFileUrl = presignedRequestInfo.UpldUrl
						strmVideoFile.StrmVideoUpldHeadr = presignedRequestInfo.Header
						strmVideoFileList = append(strmVideoFileList, strmVideoFile)
					} else {
						// 구독게시물 여부에 따른 분기
						// 데이터베이스에 저장할 데이터도 함께 생성해 냄
						if existsPlan {
							// 구독게시물의 버킷
							param.DestBucketName = app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketSscrpFile]
							param.DestDomainUri = utility.MakeBucketDomainUri(param.DestBucketName, app.GetConfig().AwsBucketInfoAwsRegion)

							// 원본 파일처리 - 파일을 가공
							_, destFullUrl, filenameExt = param.CopyOriginalSscrpPostFile(encNew)
							if encNew.ErrCode() != nil {
								return
							}

							// 썸네일 처리
							if IsSameString(reqPostFile.PostApndFileDvCd, bcnmafiacart.PostApndFileImg) {
								// go func() {
								param.CreateThumbnailsSscrpPostFile(encNew, &postFileThumns)
								if encNew.ErrCode() != nil {
									return
								}
								// }()
							}
						} else {
							// 일반게시물의 버킷
							param.DestBucketName = app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile]
							param.DestDomainUri = utility.MakeBucketDomainUri(param.DestBucketName, app.GetConfig().AwsBucketInfoAwsRegion)

							// 비구독 일반 게시물의 첨부파일 처리
							// 원본 파일처리
							_, destFullUrl, filenameExt = param.CopyOriginalPostFile(encNew)
							if encNew.ErrCode() != nil {
								return
							}

							// 썸네일 처리
							if IsSameString(reqPostFile.PostApndFileDvCd, bcnmafiacart.PostApndFileImg) {
								// go func() {
								param.CreateThumbnailsPostFile(encNew, &postFileThumns)
								if encNew.ErrCode() != nil {
									return
								}
								// }()
							}
						}
						postFileMergedThumns = concatTwoSlice(postFileMergedThumns, postFileThumns)
						postFileThumns = []dbmlmafiacart.PostFileThumn{}

						strmVideoFileList = make([]bmlmafiacart.StrmVideoFileList4ShtplPostRegReply, 0)
					}

					postCreateFile.CartPostRegId = cartPost.CartPostRegId
					postCreateFile.RegSeq = reqPostFile.PostApndFileIdx
					postCreateFile.ApndFileDvCd = reqPostFile.PostApndFileDvCd
					postCreateFile.FileLogicPath = destFullUrl
					// 동영상 스트리밍 변환을 위해 상태값 초기화
					if IsSameString(reqPostFile.PostApndFileDvCd, bcnmafiacart.PostApndFileVideo) {
						postCreateFile.PostFileStCd = string(bcnmafiacart.PostFileStReq)
					}
					postCreateFile.PostFileNo = strmVideoObjectTag.PostFileNo
					postCreateFile.FileNm = filenameExt
					postCreateFile.Regdt = srvrTime
					postCreateFile.Regr = pMmbInfo.MmbRegId
					postCreateFiles = append(postCreateFiles, postCreateFile)

					// 임시 디렉토리 파일은 차후 삭제
					deleteAWSTmpFiles = append(deleteAWSTmpFiles, param.TargetUrlElement)
				}
			}
		}

		if strmVideoFileList == nil || len(strmVideoFileList) < 1 {
			strmVideoFileList = make([]bmlmafiacart.StrmVideoFileList4ShtplPostRegReply, 0)
		}

		if len(postDeleteFiles) > 0 {
			// 삭제 파일의 썸네일들을 삭제
			for _, v := range postDeleteFiles {
				crdValid = tx.Where(`cart_post_reg_id = ? and reg_seq = ?`, v.CartPostRegId, v.RegSeq).Delete(&postDeleteFileThumn)
				err = crdValid.Error
				if err != nil {
					encNew.SetTag("PostEdit --> Delete(&postDeleteFileThumn)").
						SetErrCode(bcnmafiacommon.E001201155, bcnmafiacommon.E001201155Caus, bcnmafiacommon.E001201155Msg).
						SetErr(err).
						Logs("postDeleteFileThumn", postDeleteFileThumn)
					return
				}
			}
			crdValid = nil

			// 삭제할 파일 디비삭제
			crdValid = tx.Delete(&postDeleteFiles)
			err = crdValid.Error
			if err != nil {
				encNew.SetTag("PostEdit --> Delete(&postDeleteFiles)").
					SetErrCode(bcnmafiacommon.E001201155, bcnmafiacommon.E001201155Caus, bcnmafiacommon.E001201155Msg).
					SetErr(err).
					Logs("postDeleteFiles", postDeleteFiles)
				return
			}
			if crdValid.RowsAffected < int64(len(postDeleteFiles)) {
				encNew.SetTag("PostEdit --> Delete(&postDeleteFiles) crdValid.RowsAffected < int64(len(postDeleteFiles))").
					SetErrCode(bcnmafiacommon.E001201156, bcnmafiacommon.E001201156Caus, bcnmafiacommon.E001201156Msg).
					Logs("postDeleteFiles", postDeleteFiles)
				return
			}
			crdValid = nil
		}

		if len(postMergedFiles) > 0 || len(postCreateFiles) > 0 {
			// 최종 병합된 파일목록 디비업데이트
			latestFiles = concatTwoSlice(postMergedFiles, postCreateFiles)
			crdValid = tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(&latestFiles)
			err = crdValid.Error
			if err != nil {
				encNew.SetTag("PostEdit --> Create(&latestFiles)").
					SetErrCode(bcnmafiacommon.E001701114, bcnmafiacommon.E001701114Caus, bcnmafiacommon.E001701114Msg).
					SetErr(err).
					Logs("latestFiles", latestFiles)
				return
			}
			crdValid = nil
		}

		// 썸네일 디비업데이트
		if len(postFileMergedThumns) > 0 {

			if len(postFileTmpMergedThumns) > 0 {
				// 썸네일 모두 삭제
				crdValid = tx.Delete(&postFileTmpMergedThumns)
				err = crdValid.Error
				if err != nil {
					encNew.SetTag("PostEdit --> Delete(&postFileTmpMergedThumns)").
						SetErrCode(bcnmafiacommon.E001701118, bcnmafiacommon.E001701118Caus, bcnmafiacommon.E001701118Msg).
						SetErr(err).
						Logs("postFileTmpMergedThumns", postFileTmpMergedThumns)
					return
				}
				if len(postFileTmpMergedThumns) != int(crdValid.RowsAffected) {
					encNew.SetTag("PostEdit --> Delete(&postFileTmpMergedThumns) len(postFileTmpMergedThumns) != int(crdValid.RowsAffected)").
						SetErrCode(bcnmafiacommon.E001701119, bcnmafiacommon.E001701119Caus, bcnmafiacommon.E001701119Msg).
						SetErr(err).
						Logs("postFileTmpMergedThumns", postFileTmpMergedThumns)
					return
				}
				crdValid = nil
			}

			// 최종 썸네일 목록 insert
			crdValid = tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(&postFileMergedThumns)
			err = crdValid.Error
			if err != nil {
				encNew.SetTag("PostEdit --> Create(&postFileMergedThumns)").
					SetErrCode(bcnmafiacommon.E001701117, bcnmafiacommon.E001701117Caus, bcnmafiacommon.E001701117Msg).
					SetErr(err).
					Logs("postFileMergedThumns", postFileMergedThumns)
				return
			}
			// 충돌 무시되기에 업데이트수가 다를 수 있음
			// if len(postFileMergedThumns) != int(crdValid.RowsAffected) {
			//	encNew.SetTag("PostEdit --> Create(&postFileMergedThumns)").
			//		SetErrCode(bcnmafiacommon.E001701120, bcnmafiacommon.E001701120Caus, bcnmafiacommon.E001701120Msg).
			//		SetErr(err).
			//		Logs("sscrpPlansOfPost", sscrpPlansOfPost)
			//	return
			// }
			crdValid = nil
		}
	}

	if existsPlan {
		// 게시물의 플랜 목록 조회
		crdValid = tx.Table(`(select * from sscrp_plan where cart_reg_id = ? and sscrp_plan_st_cd = ?) sscrp_plan`, myDbmlCart.CartRegId, bcnmafiacart.SscrpPlanStSale).
			Joins(`inner join (select * from post_sscrp_plan where cart_post_reg_id = ?) psp
							on psp.sscrp_plan_reg_id = sscrp_plan.sscrp_plan_reg_id`, cartPost.CartPostRegId).
			Find(&sscrpPlansOfPost)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("PostEdit --> Find(&sscrpPlansOfPost)").
				SetErrCode(bcnmafiacommon.E001701101, bcnmafiacommon.E001701101Caus, bcnmafiacommon.E001701101Msg).
				SetErr(err).
				Logs("sscrpPlansOfPost", sscrpPlansOfPost)
			return
		}
		crdValid = nil

		// 조회된 게시물구독플랜에서 요청의 게시물구독플랜에 없는 플랜을 삭제할 목록으로 등록
		var existsPostSscrpPlanNo bool
		for _, v := range sscrpPlansOfPost {
			existsPostSscrpPlanNo = false
			for _, w := range pRequest.PostSscrpPlanList {
				if strings.Compare(v.SscrpPlanNo, w.SscrpPlanNo) == 0 {
					existsPostSscrpPlanNo = true
				}
			}
			// 요청에 없는 조회된 게시물구독플랜은 삭제 큐에 적재
			if !existsPostSscrpPlanNo {
				delDbmlPostSscrpPlans = append(delDbmlPostSscrpPlans, dbmlmafiassc.PostSscrpPlan{
					SscrpPlanRegId: v.SscrpPlanRegId,
					CartPostRegId:  cartPost.CartPostRegId,
				})
			}
		}

		// 요청한 게시물구독플랜이 조회된 게시물구독플랜 중에 없으면 추가할 플랜으로 등록하면서 구독플랜 정보를 조회
		for _, y := range pRequest.PostSscrpPlanList {
			existsPostSscrpPlanNo = false
			for _, z := range sscrpPlansOfPost {
				if strings.Compare(y.SscrpPlanNo, z.SscrpPlanNo) == 0 {
					existsPostSscrpPlanNo = true
				}
			}
			// 조회된 게시물구독플랜 안에 요청한 게시물구독플랜이 없으면 추가할게시물구독플랜 큐에 적재
			if !existsPostSscrpPlanNo {
				addPostSscrpPlans = append(addPostSscrpPlans, y.SscrpPlanNo)
			}
		}

		if len(addPostSscrpPlans) > 0 {
			// 추가할 게시물구독플랜의 구독플랜등록아이디를 조회한 후 게시물구독플랜 목록 만들기
			crdValid = tx.Select(`sp.sscrp_plan_reg_id	SscrpPlanRegId
									, ? 						CartPostRegId
									, now()						Regdt
									, ?							Regr`,
				cartPost.CartPostRegId, pMmbInfo.MmbRegId).
				Table(`(select * from sscrp_plan where cart_reg_id = ?) sp`, myDbmlCart.CartRegId).
				Where(`sscrp_plan_no in ?`, addPostSscrpPlans).
				Find(&addDbmlPostSscrpPlans)
			err = crdValid.Error
			if err != nil {
				encNew.SetTag("PostEdit --> Find(&addDbmlPostSscrpPlans)").
					SetErrCode(bcnmafiacommon.E001701105, bcnmafiacommon.E001701105Caus, bcnmafiacommon.E001701105Msg).
					SetErr(err).
					Logs("addPostSscrpPlans", addPostSscrpPlans).
					Logs("addDbmlPostSscrpPlans", addDbmlPostSscrpPlans)
				return
			}
			if crdValid.RowsAffected < 1 {
				encNew.SetTag("PostEdit --> Find(&addDbmlPostSscrpPlans) crdValid.RowsAffected < 1").
					SetErrCode(bcnmafiacommon.E001701106, bcnmafiacommon.E001701106Caus, bcnmafiacommon.E001701106Msg).
					Logs("addPostSscrpPlans", addPostSscrpPlans).
					Logs("addDbmlPostSscrpPlans", addDbmlPostSscrpPlans)
				return
			}
			crdValid = nil
			// encNew.Logging("PostEdit --> Find(&addDbmlPostSscrpPlans)", "pRequest.PostSscrpPlanList", pRequest.PostSscrpPlanList, "addDbmlPostSscrpPlans", addDbmlPostSscrpPlans)
		}

		// 플랜게시물 테이블에서 삭제할 플랜 처리
		if len(delDbmlPostSscrpPlans) > 0 {
			crdValid = tx.Delete(&delDbmlPostSscrpPlans)
			err = crdValid.Error
			if err != nil {
				encNew.SetTag("PostEdit --> Delete(&delDbmlPostSscrpPlans)").
					SetErrCode(bcnmafiacommon.E001701103, bcnmafiacommon.E001701103Caus, bcnmafiacommon.E001701103Msg).
					Logs(err)
				return
			}
			if crdValid.RowsAffected != int64(len(delDbmlPostSscrpPlans)) {
				encNew.SetTag("PostEdit --> Delete(&delDbmlPostSscrpPlans) crdValid.RowsAffected != int64(len(delDbmlPostSscrpPlans))").
					SetErrCode(bcnmafiacommon.E001701104, bcnmafiacommon.E001701104Caus, bcnmafiacommon.E001701104Msg).
					Logs("서버 오류 - 회원의 카르텔 방문에 따른 방문수 업데이트 실패")
				return
			}
			crdValid = nil
		}

		if len(addDbmlPostSscrpPlans) > 0 {
			// 추가할 게시물구독플랜 저장
			crdValid = tx.Create(&addDbmlPostSscrpPlans)
			err = crdValid.Error
			if err != nil {
				encNew.SetTag("PostEdit --> Create(&addDbmlPostSscrpPlans)").
					SetErrCode(bcnmafiacommon.E001701103, bcnmafiacommon.E001701103Caus, bcnmafiacommon.E001701103Msg).
					Logs(err)
				return
			}
			if crdValid.RowsAffected != int64(len(addDbmlPostSscrpPlans)) {
				encNew.SetTag("PostEdit --> Create(&addDbmlPostSscrpPlans) crdValid.RowsAffected != int64(len(addDbmlPostSscrpPlans))").
					SetErrCode(bcnmafiacommon.E001701104, bcnmafiacommon.E001701104Caus, bcnmafiacommon.E001701104Msg).
					Logs(addDbmlPostSscrpPlans)
				return
			}
			crdValid = nil
		}
	}

	// -- 게시물 등록
	// cartPost.CartPostRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdPost, bcnmafiacart.SuffixRegIdPost)
	// cartPost.CartBrdRegId = myDbmlCartBrd.CartBrdRegId
	// cartPost.PrtsCartPostRegId = ""
	// cartPost.PostLvl = 0
	// cartPost.MmbRegId = pMmbInfo.MmbRegId
	// cartPost.BltnNo = utility.MakeBizNumber(bcnmafiacart.PrefixString, bcnmafiacart.SuffixNumber)
	// 공지사항은 제목 수정 불가함
	if !IsSameString(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeNoticemttrs) {
		cartPost.Title = sql.NullString{String: pRequest.PostTitle, Valid: true}
	}
	cartPost.Ctt = pRequest.PostCtt
	cartPost.PostStCd = postStCdForReg
	cartPost.FileApndYn = pRequest.FileApndYn
	cartPost.FileTotCnt = sql.NullInt64{Int64: int64(len(pRequest.PostFileList)), Valid: true}
	// cartPost.ComentTotCnt = 0
	// cartPost.Regdt = srvrTime
	// cartPost.Regr = pMmbInfo.MmbRegId
	cartPost.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	cartPost.Modifr = sql.NullString{String: pMmbInfo.MmbRegId, Valid: true}
	cartPost.ComentWrtgYn = bcnmafiacart.FlagY // UI상 댓글작성여부를 받는 순단이 없으므로 기본적으로 Y로 할당. 단 공지사항은 댓글작성여부를 받으므로 공지사항 등록 API에서 댓글여부를 저장해야 함.
	cartPost.SscrpPostInqYn = pRequest.BdyRlseYn
	cartPost.SscrpComentInqYn = pRequest.ComentRlseYn
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostEdit --> cartPost", cartPost)

	crdValid = tx.Updates(&cartPost)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("PostEdit --> Updates(&cartPost)").
			SetErrCode(bcnmafiacommon.E001201082, bcnmafiacommon.E001201082Caus, bcnmafiacommon.E001201082Msg).
			SetErr(err).
			Logs(cartPost)
		return
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("PostEdit --> Updates(&cartPost) crdValid.RowsAffected < 1").
			SetErrCode(bcnmafiacommon.E001201083, bcnmafiacommon.E001201083Caus, bcnmafiacommon.E001201083Msg).
			Logs(cartPost)
		return
	}
	crdValid = nil

	// 임시파일의 버킷으로 설정
	s3Info = utility.NewS3InfoByKey(app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])
	var out *s3.DeleteObjectOutput
	// 임시파일 삭제
	for _, tpf := range deleteAWSTmpFiles {
		out, err = s3Info.DeleteObject(tpf.PathNFile)
		if err != nil {
			utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug).Loggingf("SscrpPostReg --> s3.S3Info.DeleteObject(tpf.PathNFile)", "out", out, "err", err)
		}
	}

	var (
		prtsBltnNo   string
		prtsCartPost dbmlmafiacart.CartPost
	)
	// 시리즈인 경우에만
	if IsSameString(cartPost.PostRpsCtgrCd, bcnmafiacart.PostCatgyMTVSers) {
		// 부모 게시물의 등록아이디 구하기
		prtsCartPost.CartPostRegId = cartPost.PrtsCartPostRegId
		crdValid = tx.Find(&prtsCartPost, prtsCartPost)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("PostRegistration --> Find pRequest.PrtsPostNo").
				SetErrCode(bcnmafiacommon.E002500001, bcnmafiacommon.E002500001Caus, bcnmafiacommon.E002500001Msg).
				SetErr(err).
				Logs("cartPost", cartPost)
			return
		}
		if crdValid.RowsAffected < 1 {
			encNew.SetTag("PostRegistration --> Find pRequest.PrtsPostNo").
				SetErrCode(bcnmafiacommon.E002500002, bcnmafiacommon.E002500002Caus, bcnmafiacommon.E002500002Msg).
				SetErr(err).
				Logs("cartPost", cartPost)
			return
		}
		// 부모게시물등록아이디
		prtsBltnNo = prtsCartPost.BltnNo
		prtsCartPost.InitCartPost()
		crdValid = nil
	}

	// 데이터베이스 테이블 부터 처리(물리 파일 처리할 정보 생성)
	// 		기존 첨부파일의 처리
	// 		요청정보에서 삭제된 것 처리
	// 		기존 첨부파일에서 변경된 것 처리(이 때는 삭제할 파일도 정리해야 함.)

	// 		신규 첨부파일의 등록

	// 물리 파일처리
	//		삭제할 파일(변경 파일 포함) 처리
	//		추가할 파일 처릴

	reply.BrdNo = myDbmlCartBrd.BrdNo
	reply.BrdTypCd = myDbmlCartBrd.BrdTypCd
	reply.BltnNo = cartPost.BltnNo
	reply.PrtsPostNo = prtsBltnNo
	reply.PostLvl = cartPost.PostLvl
	reply.CtgrCd = cartPost.PostRpsCtgrCd
	reply.SrtSeq = cartPost.SrtSeq
	reply.StrmVideoFileList = strmVideoFileList

	reply.IsMovedFiles = isMovedFiles

	reply.DbmlCart = &myDbmlCart
	reply.DbmlCartBrd = &myDbmlCartBrd
	reply.DbmlCartPost = &cartPost
	reply.DbmlMmbNtryCartInfo = &myDbmlMmbNtryCartInfo
	reply.DbmlCartBrd = &myDbmlCartBrd
	reply.DbmlMmbNtryCartAdminInfo = &myDbmlMmbNtryCartAdminInfo
	reply.DbmlCartMmbGrd = &myDbmlCartMmbGrd
	reply.DbmlCartBrdAuthInfo = &myDbmlCartBrdAuthInfo
	reply.DbmlSscrpPlan = &myDbmlSscrpPlan
	reply.DbmlMmbSscrpPlan = &myDbmlMmbSscrpPlan

	return
}

// SscrpPostChg : "SSC-02-003	구독 게시물 수정 요청"
// @Summary :
// @Description :
func SscrpPostChg(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiassc.SscrpPostChgReq) (
	reply bmlmafiassc.SscrpPostChgReply, yn bool, errCd string, errMsg string) {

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

	// 게시물의 첨부파일 및 투표의 첨부파일로 사용될 s3
	s3Info = utility.NewS3InfoByKey(app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])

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
		return
	}

	_ = utility.RecastStruct(pRequest, &commonReq)
	commonReply = PostEdit(tx, pMmbInfo, encNew, bcnmafiacart.CartBrdTypeSscrp, s3Info, commonReq)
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

// SscrpPostChgV110 : "SSC-02-003	구독 게시물 수정 요청"
// @Summary :
// @Description :
func SscrpPostChgV110(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiassc.SscrpPostChgReqV110) (
	reply bmlmafiassc.SscrpPostChgReplyV110, yn bool, errCd string, errMsg string) {

	var (
		commonReq   bmlmafiassc.PostEditReqV130
		commonReply bmlmafiassc.PostEditForStreamingReply
		encNew      *utility.ErrNCode

		err    error
		tx     *gorm.DB
		txErr  error
		s3Info *utility.S3Info
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 게시물의 첨부파일 및 투표의 첨부파일로 사용될 s3
	s3Info = utility.NewS3InfoByKey(app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])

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
		return
	}

	_ = utility.RecastStruct(pRequest, &commonReq)
	commonReply = PostEditForStreaming(tx, pMmbInfo, encNew, bcnmafiacart.CartBrdTypeSscrp, s3Info, commonReq)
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
	reply.StrmVideoFileList = commonReply.StrmVideoFileList

	return reply, true, "", ""
}

// SscrpPostDel : "SSC-02-004	구독 게시물 삭제 요청"
// @Summary :
// @Description :
func SscrpPostDel(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiassc.SscrpPostDelReq) (
	reply bmlmafiassc.SscrpPostDelReply, yn bool, errCd string, errMsg string) {

	// 개설자, 운영자 확인 및 각종 처리에 필요한 정보 조회
	var (
		myDbmlCart                 dbmlmafiacart.Cart
		myDbmlCartBrd              dbmlmafiacart.CartBrd
		myDbmlCartBrdAuthInfo      dbmlmafiacart.CartBrdAuthInfo
		myDbmlMmbNtryCartInfo      dbmlmafiacart.MmbNtryCartInfo
		myDbmlMmbNtryCartAdminInfo dbmlmafiacart.MmbNtryCartAdminInfo
		myDbmlCartMmbGrd           dbmlmafiacart.CartMmbGrd
		myDbmlSscrpPlan            dbmlmafiassc.SscrpPlan
		myDbmlMmbSscrpPlan         dbmlmafiassc.MmbSscrpPlan

		cartPost dbmlmafiacart.CartPost

		srvrTime    time.Time
		err         error
		encNew, enc *utility.ErrNCode
		crdValid    *gorm.DB
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 회원여부 및 카르텔 가입여부를 확인하고 카르텔, 카르텔 가입정보, 카르텔 운영자정보, 권한 그룹을 조회한 후 구독 게시물 조회 권한을 확인
	getCartNBrdNEntryCheckPostAuth(db, pMmbInfo, encNew, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyDel,
		&myDbmlCart, &myDbmlMmbNtryCartInfo, &myDbmlCartBrd, &myDbmlMmbNtryCartAdminInfo, &myDbmlCartMmbGrd, &myDbmlCartBrdAuthInfo, &myDbmlSscrpPlan, &myDbmlMmbSscrpPlan)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 구독 게시판 확인
	if strings.Compare(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp) != 0 {
		encNew.SetTag("SscrpPostDel --> strings.Compare(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp) != 0").
			SetErrCode(bcnmafiacommon.E001701107, bcnmafiacommon.E001701107Caus, bcnmafiacommon.E001701107Msg).
			Logs(myDbmlCartBrd.BrdTypCd)
		return reply, false, encNew.Code(), encNew.Msg()
	}

	cartPost.CartBrdRegId = myDbmlCartBrd.CartBrdRegId
	cartPost.BltnNo = pRequest.BltnNo
	crdValid = db.Find(&cartPost, cartPost)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("SscrpPostDel --> Find(&cartPost, cartPost)").
			SetErrCode(bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg).
			SetErr(err).
			Logs("cartPost", cartPost)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("SscrpPostDel --> Find(&cartPost, cartPost) crdValid.RowsAffected < 1").
			SetErrCode(bcnmafiacommon.E001201016, bcnmafiacommon.E001201016Caus, bcnmafiacommon.E001201016Msg).
			SetErr(err).
			Logs("cartPost", cartPost)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	// 게시물 상태에 따른 오류 처리
	enc = getErrorMsgForCartPostStV110(pMmbInfo, cartPost.CartPostRegId, cartPost.PostStCd)
	utility.EncConverter(enc, encNew)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}
	// 게시판 권한 확인
	_, enc = getCartNBrdNEntryNAdmnInfo(db, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.CartMngAuthTyBrdCre)
	utility.EncConverter(enc, encNew)
	if encNew.ErrCode() != nil {
		// 자신의 글인지 확인
		if strings.Compare(cartPost.Regr, pMmbInfo.MmbRegId) != 0 {
			encNew.SetTag("SscrpPostDel --> getCartNBrdNEntryNAdmnInfo()").
				SetErrCode(bcnmafiacommon.E001201089, bcnmafiacommon.E001201089Caus, bcnmafiacommon.E001201089Msg).
				Logs("cartPost", cartPost)
			return reply, false, encNew.Code(), encNew.Msg()
		}
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 게시물 스키마에 삭제코드 적용
	cartPost.PostStCd = bcnmafiacart.CartPostDeleted
	cartPost.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	cartPost.Modifr = sql.NullString{String: pMmbInfo.MmbRegId, Valid: true}
	crdValid = db.Updates(&cartPost)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("SscrpPostDel --> Updates(&cartPost)").
			SetErrCode(bcnmafiacommon.E001201082, bcnmafiacommon.E001201082Caus, bcnmafiacommon.E001201082Msg).
			SetErr(err).
			Logs(cartPost)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("SscrpPostDel --> Updates(&cartPost) crdValid.RowsAffected < 1").
			SetErrCode(bcnmafiacommon.E001201083, bcnmafiacommon.E001201083Caus, bcnmafiacommon.E001201083Msg).
			Logs(cartPost)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil

	return reply, true, "", ""
}

// SscrpPostMvg : "SSC-02-005	구독 게시물 이동 요청"
// @Summary :
// @Description :
func SscrpPostMvg(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiassc.SscrpPostMvgReq) (
	reply bmlmafiassc.SscrpPostMvgReply, yn bool, errCd string, errMsg string) {

	// 게시물의 게시판과 이동할 게시판이 구독게시판인지 확인하기 위한 구조체
	type SttBrdTyp struct {
		BrdTyp           string
		BrdTypSscrpYn    string
		MvgBrdTyp        string
		MvgBrdTypSscrpYn string
	}

	var (
		postMvgReplyV110 bmlmafiacart.PostMvgReplyV110
		brdTyp           SttBrdTyp

		err    error
		encNew *utility.ErrNCode

		flg bool
	)

	// 요청정보의 원본 및 이동할 게시판이 구독게시판인지 확인

	// 현재 게시물의 각종 등록아이디와 이동할 게시판등록아이디 가져오기
	err = db.Select(`cb.brd_typ_cd BrdTyp
						, if(cb.brd_typ_cd=?, ?, ?) BrdTypSscrpYn
						, mvgcb.brd_typ_cd 			MvgBrdTyp
						, if(cb.brd_typ_cd=?, ?, ?) MvgBrdTypSscrpYn`,
		// 원본게시물의 구독게시판 여부
		bcnmafiacart.CartBrdTypeSscrp, bcnmafiacart.FlagY, bcnmafiacart.FlagN,
		// 게시물을 이동할 게시판의 구독게시판 여부
		bcnmafiacart.CartBrdTypeSscrp, bcnmafiacart.FlagY, bcnmafiacart.FlagN).
		Table(`(select * from cart_brd where brd_st_cd = ? and brd_no = ?) cb`, bcnmafiacart.CartBrdUsing, pRequest.BrdNo).
		Joins(`left join (select * from cart_brd where brd_st_cd = ? and brd_no = ?) mvgcb
				on mvgcb.cart_reg_id = cb.cart_reg_id`, bcnmafiacart.CartBrdUsing, pRequest.MvgSscrpBrdNo).
		Find(&brdTyp).Error
	if err != nil {
		encNew.SetTag("SscrpPostMvg --> Find(&brdTyp)").
			SetErrCode(bcnmafiacommon.E001201043, bcnmafiacommon.E001201043Caus, bcnmafiacommon.E001201043Msg).
			Logs(brdTyp)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if IsFalseString(brdTyp.BrdTypSscrpYn) {
		encNew.SetTag("SscrpPostMvg --> Find(&brdTyp)").
			SetErrCode(bcnmafiacommon.E001701107, bcnmafiacommon.E001701107Caus, bcnmafiacommon.E001701107Msg).
			Logs(brdTyp)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if IsFalseString(brdTyp.MvgBrdTypSscrpYn) {
		encNew.SetTag("SscrpPostMvg --> Find(&brdTyp)").
			SetErrCode(bcnmafiacommon.E001701108, bcnmafiacommon.E001701108Caus, bcnmafiacommon.E001701108Msg).
			Logs(brdTyp)
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 기존 게시물 이동으로 처리 - 권한 체크 등 포함
	postMvgReplyV110, flg, errCd, errMsg = PostMvgV110(db, pMmbInfo, &bmlmafiacart.PostMvgReq{
		MmbNo:    pRequest.MmbNo,
		CartNo:   pRequest.CartNo,
		BrdNo:    pRequest.BrdNo,
		BltnNo:   pRequest.BltnNo,
		MvgBrdNo: pRequest.MvgSscrpBrdNo,
	})
	if !flg {
		return reply, false, errCd, errMsg
	}

	reply.MvgSscrpBrdNo = postMvgReplyV110.MvgBrdNo
	reply.MvgBrdTypCd = postMvgReplyV110.MvgBrdTypCd
	reply.BltnNo = postMvgReplyV110.BltnNo

	return reply, true, "", ""
}

// SscrpPostApndFileDel : SSC-02-006 구독 게시물 첨부파일 삭제 요청
// @Summary :
// @Description :
func SscrpPostApndFileDel(tx *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo, pRequest *bmlmafiassc.SscrpPostApndFileDelReq, encNew *utility.ErrNCode) (
	reply bmlmafiassc.SscrpPostInfoInqReq, success bool, errCd string, errMsg string) {
	var (
		err    error
		s3Info *utility.S3Info
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 게시물의 첨부파일 및 투표의 첨부파일로 사용될 s3
	s3Info = utility.NewS3InfoByKey(app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])

	PostFileDel(tx, &pMmbInfo, encNew, s3Info, *pRequest)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	err = utility.RecastStruct(pRequest, &reply)
	if err != nil {
		encNew.SetTag("SscrpPostApndFileDel --> RecastStruct(pRequest, &reply)").
			SetErrCode(bcnmafiacommon.E001201998, bcnmafiacommon.E001201998Caus, bcnmafiacommon.E001201998Msg).
			SetErr(err).Log()
		return reply, false, encNew.Code(), encNew.Msg()
	}

	return reply, true, "", ""
}

// SscrpPostApndFileDnld : "SSC-02-006	구독 게시글 첨부파일 다운로드"
// @Summary :
// @Description :
func SscrpPostApndFileDnld(db *gorm.DB, pRequest *bmlmafiassc.SscrpPostApndFileDnldReq) (
	result *s3.GetObjectOutput, fileKey string, encNew *utility.ErrNCode) {

	var (
		myDbmlMmbInfo              dbmlmafiamem.MmbInfo
		myDbmlCart                 dbmlmafiacart.Cart
		myDbmlCartBrd              dbmlmafiacart.CartBrd
		myDbmlCartBrdAuthInfo      dbmlmafiacart.CartBrdAuthInfo
		myDbmlMmbNtryCartInfo      dbmlmafiacart.MmbNtryCartInfo
		myDbmlMmbNtryCartAdminInfo dbmlmafiacart.MmbNtryCartAdminInfo
		myDbmlCartMmbGrd           dbmlmafiacart.CartMmbGrd
		myDbmlSscrpPlan            dbmlmafiassc.SscrpPlan
		myDbmlMmbSscrpPlan         dbmlmafiassc.MmbSscrpPlan

		bmlMmbInfo *bmlmafiamem.MmbInfo

		crdValid *gorm.DB
		err      error
	)

	encNew = utility.NewEnc(nil, bcncommon.SystemLogDebug)

	// 회원정보조회
	myDbmlMmbInfo.MmbNo = pRequest.MmbNo
	crdValid = db.Find(&myDbmlMmbInfo, &myDbmlMmbInfo)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("SscrpPostApndFileDnld --> Find(&myDbmlMmbInfo, &myDbmlMmbInfo)").
			SetErrCode(bcnmafiacommon.E000400079, bcnmafiacommon.E000400079Caus, bcnmafiacommon.E000400079Msg).
			Logs(myDbmlMmbInfo)
		return
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("SscrpPostApndFileDnld --> Find(&myDbmlMmbInfo, &myDbmlMmbInfo) crdValid.RowsAffected < 1").
			SetErrCode(bcnmafiacommon.E000400080, bcnmafiacommon.E000400080Caus, bcnmafiacommon.E000400080Msg).
			Logs(myDbmlMmbInfo)
		return
	}
	crdValid = nil

	// 로그인오류횟수 한도초과시 오류
	if myDbmlMmbInfo.LgnErrTcnt.Int64 > 4 {
		encNew.SetTag("SscrpPostApndFileDnld --> myDbmlMmbInfo.LgnErrTcnt.Int64 > 4").
			SetErrCode(bcncommon.E000100027, "", bcncommon.E000100027Msg).
			Logs(myDbmlMmbInfo)
		return
	}

	_ = utility.RecastStruct(myDbmlMmbInfo, &bmlMmbInfo)

	// 회원여부 및 카르텔 가입여부를 확인하고 카르텔, 카르텔 가입정보, 카르텔 운영자정보, 권한 그룹을 조회한 후 구독 게시물 조회 권한을 확인
	getCartNBrdNEntryNonCheckAuth(db, bmlMmbInfo, encNew, pRequest.CartNo, pRequest.BrdNo,
		&myDbmlCart, &myDbmlMmbNtryCartInfo, &myDbmlCartBrd, &myDbmlMmbNtryCartAdminInfo, &myDbmlCartMmbGrd, &myDbmlCartBrdAuthInfo, &myDbmlSscrpPlan, &myDbmlMmbSscrpPlan)
	if encNew.ErrCode() != nil {
		return
	}

	// ex) s3ImgPath = "CM00700003/80174675597291550500/16308812906351488996/CA01000001/CM00300001/CM01200002/NzQ3MjI5XzY0ODAxM18zMTEzLnBuZw==.png"
	s3ImgPath := path.Join(pRequest.FileUpldCd, pRequest.CartNo, pRequest.BltnNo, pRequest.ApndFileDvCd, pRequest.ImgResolCd, pRequest.ImgPyDvCd, pRequest.ApndFileNm)

	// 해당 파일 존재 유무 확인
	var exists bool
	s3ImgFullUrl := utility.MakeBucketDomainUri(app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketSscrpFile], app.GetConfig().AwsBucketInfoAwsRegion) + s3ImgPath
	_, _, _, exists, err = utility.NewS3InfoByKey(app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketSscrpFile]).ExistsObject(s3ImgFullUrl)
	if err != nil {
		encNew.SetTag("SscrpPostApndFileDnld --> GetObject(context.Background(), input)").
			SetErrCode(bcnmafiacommon.E001201176, bcnmafiacommon.E001201176Caus, bcnmafiacommon.E001201176Msg).
			SetErr(err).
			Logs(s3ImgFullUrl)
		return
	}
	if !exists {
		encNew.SetTag("SscrpPostApndFileDnld --> GetObject(context.Background(), input)").
			SetErrCode(bcnmafiacommon.E001201171, bcnmafiacommon.E001201171Caus, bcnmafiacommon.E001201171Msg).
			SetErr(err).
			Logs(s3ImgFullUrl)
		return
	}

	// S3 클라이언트 생성
	s3Client := utility.AwsS3Client()

	// S3에서 이미지 파일 읽기
	input := &s3.GetObjectInput{
		Bucket: aws.String(app.GetConfig().AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketSscrpFile]),
		Key:    aws.String(s3ImgPath),
	}

	result, err = s3Client.GetObject(context.Background(), input)
	if err != nil {
		encNew.SetTag("SscrpPostApndFileDnld --> GetObject(context.Background(), input)").
			SetErrCode(bcnmafiacommon.E001701115, bcnmafiacommon.E001701115Caus, bcnmafiacommon.E001701115Msg).
			SetErr(err).
			Logs(input)
		return
	}

	return
}

// AdjustFileUrlBeforeMigration 파일 경로를 검사하여 보정
// 경로 검사 : 데이터베이스에 로직경로에 파일명 없이 저장했었는데, 전체경로로 변경함에 따른 검사
// 기존엔 로직경로+파일명 으로 프론트가 조합해서 보내는데, 이를 로직경로만으로 걸러내게 됨.
func AdjustFileUrlBeforeMigration(apndFileUrl string) string {
	utility.NewEnc(nil, bcncommon.SystemLogDebug).Loggingf("AdjustFileUrlBeforeMigration", "1. apndFileUrl", apndFileUrl)
	// 데이터베이스에서 파일명을 모두 제거했기 대문에 프론트에서 로직경로+"/"+파일명 으로 조합했을 경우 파일명이 없으므로 로직경로+"/"+"" 마지막 파일명이 빈문자열이어서 슬래쉬가 남아 있어서 이를 삭제하는 로직임
	if IsSameString("/", apndFileUrl[:len(apndFileUrl)-1]) {
		apndFileUrl = apndFileUrl[:1]
	}
	utility.NewEnc(nil, bcncommon.SystemLogDebug).Loggingf("AdjustFileUrlBeforeMigration", "2. apndFileUrl", apndFileUrl)
	// 데이터베이스 마이그레이션 하기 전 파일명 두번 나올 수 있는 부분 보정
	var (
		urlSplit    []string
		lenUrlSplit int
		filename    string
	)
	urlSplit = strings.Split(apndFileUrl, "/")
	lenUrlSplit = len(urlSplit)
	filename = urlSplit[lenUrlSplit-1]
	// 슬래쉬로 split 한 배열의 마지막과 바로 전의 문자열(파일명)이 같으면(두번 들어있으면) 마지막 파일명을 제거(슬래시 포함)
	if IsSameString(filename, urlSplit[lenUrlSplit-2]) {
		// 슬래시를 포함하기 때문에 파일명길이+1 하였음
		apndFileUrl = apndFileUrl[:len(apndFileUrl)-(len(filename)+1)]
	}

	return apndFileUrl
}

// SscrpPostApndFileUrlDnld : "SSC-02-009	구독 게시글 첨부파일 URL 다운로드"
// @Summary :
// @Description :
func SscrpPostApndFileUrlDnld(db *gorm.DB, pRequest *bmlmafiassc.SscrpPostApndFileUrlDnldReq) (
	result *s3.GetObjectOutput, encNew *utility.ErrNCode) {

	var (
		myDbmlMmbInfo              dbmlmafiamem.MmbInfo
		myDbmlCart                 dbmlmafiacart.Cart
		myDbmlCartBrd              dbmlmafiacart.CartBrd
		myDbmlCartBrdAuthInfo      dbmlmafiacart.CartBrdAuthInfo
		myDbmlMmbNtryCartInfo      dbmlmafiacart.MmbNtryCartInfo
		myDbmlMmbNtryCartAdminInfo dbmlmafiacart.MmbNtryCartAdminInfo
		myDbmlCartMmbGrd           dbmlmafiacart.CartMmbGrd
		myDbmlSscrpPlan            dbmlmafiassc.SscrpPlan
		myDbmlMmbSscrpPlan         dbmlmafiassc.MmbSscrpPlan

		bmlMmbInfo *bmlmafiamem.MmbInfo

		u *ApndUrlElement

		crdValid *gorm.DB
		err      error
	)

	encNew = utility.NewEnc(nil, bcncommon.SystemLogDebug)

	// 회원정보조회
	myDbmlMmbInfo.MmbNo = pRequest.MmbNo
	crdValid = db.Find(&myDbmlMmbInfo, &myDbmlMmbInfo)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("SscrpPostApndFileUrlDnld --> Find(&myDbmlMmbInfo, &myDbmlMmbInfo)").
			SetErrCode(bcnmafiacommon.E000400079, bcnmafiacommon.E000400079Caus, bcnmafiacommon.E000400079Msg).
			Logs(myDbmlMmbInfo)
		return
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("SscrpPostApndFileUrlDnld --> Find(&myDbmlMmbInfo, &myDbmlMmbInfo)").
			SetErrCode(bcnmafiacommon.E000400080, bcnmafiacommon.E000400080Caus, bcnmafiacommon.E000400080Msg).
			Logs(myDbmlMmbInfo)
		return
	}
	crdValid = nil

	// 로그인오류횟수 한도초과시 오류
	if myDbmlMmbInfo.LgnErrTcnt.Int64 > 4 {
		encNew.SetTag("SscrpPostApndFileUrlDnld --> myDbmlMmbInfo.LgnErrTcnt.Int64 > 4").
			SetErrCode(bcncommon.E000100027, "", bcncommon.E000100027Msg).
			Logs(myDbmlMmbInfo)
		return
	}

	_ = utility.RecastStruct(myDbmlMmbInfo, &bmlMmbInfo)

	// 회원여부 및 카르텔 가입여부를 확인하고 카르텔, 카르텔 가입정보, 카르텔 운영자정보, 권한 그룹을 조회한 후 구독 게시물 조회 권한을 확인
	getCartNBrdNEntryNonCheckAuth(db, bmlMmbInfo, encNew, pRequest.CartNo, pRequest.BrdNo,
		&myDbmlCart, &myDbmlMmbNtryCartInfo, &myDbmlCartBrd, &myDbmlMmbNtryCartAdminInfo, &myDbmlCartMmbGrd, &myDbmlCartBrdAuthInfo, &myDbmlSscrpPlan, &myDbmlMmbSscrpPlan)
	if encNew.ErrCode() != nil {
		return
	}

	// 요청정보 검사 - 이미지유료구분코드가 없으면 허용 문자열이 아니면 오류
	if !(IsSame(bcnmafiacart.ImgDv(pRequest.ImgPyDvCd), bcnmafiacart.ImgSscrpY) ||
		IsSame(bcnmafiacart.ImgDv(pRequest.ImgPyDvCd), bcnmafiacart.ImgSscrpN) ||
		// 빈문자열일 경우 원본
		IsEmptyString(pRequest.ImgPyDvCd)) {
		encNew.SetTag("SscrpPostApndFileUrlDnld --> IsEmptyString(pRequest.ImgPyDvCd)").
			SetErrCode(bcnmafiacommon.E000499996, bcnmafiacommon.E000499996Caus, bcnmafiacommon.E000499996Msg).
			Logs(myDbmlMmbInfo)
		return
	}

	// 로직경로, 파일명 관련 데이터베이스 마이그레이션 전 보정로직
	pRequest.ApndFileUrl = AdjustFileUrlBeforeMigration(pRequest.ApndFileUrl)

	u = new(ApndUrlElement)

	// url 파싱
	if IsSameString(pRequest.ApndFileDvCd, bcnmafiacart.PostApndFileImg) {
		err = u.ParseApndImgUrl(pRequest.ApndFileUrl)
	} else {
		// 이미지 이외의 파일
		err = u.ParseApndFileUrl(pRequest.ApndFileUrl)
	}
	if err != nil {
		encNew.Logging("u", u)
	}

	// 이미지인 경우만 이미지유료구분코드가 적용됨. 일반파일은 항상 원본임
	u.SetImgSscrpDvCd(bcnmafiacart.ApndFileTypes(pRequest.ImgPyDvCd))

	// 해당 파일 존재 유무 확인
	var exists bool
	_, _, _, exists, err = utility.NewS3InfoByKey(u.Bucket).ExistsObject(utility.MakeBucketDomainUri(u.Bucket, app.GetConfig().AwsBucketInfoAwsRegion) + u.DestPathNFile)
	if err != nil {
		encNew.SetTag("SscrpPostApndFileUrlDnld --> utility.NewS3InfoByKey()").
			SetErrCode(bcnmafiacommon.E001201176, bcnmafiacommon.E001201176Caus, bcnmafiacommon.E001201176Msg).
			SetErr(err).
			Logs(utility.MakeBucketDomainUri(u.Bucket, app.GetConfig().AwsBucketInfoAwsRegion) + u.DestPathNFile)
		return
	}
	if !exists {
		encNew.SetTag("SscrpPostApndFileUrlDnld --> utility.NewS3InfoByKey() !exists").
			SetErrCode(bcnmafiacommon.E001201171, bcnmafiacommon.E001201171Caus, bcnmafiacommon.E001201171Msg).
			SetErr(err).
			Logs(utility.MakeBucketDomainUri(u.Bucket, app.GetConfig().AwsBucketInfoAwsRegion) + u.DestPathNFile)
		return
	}

	// S3 클라이언트 생성
	s3Client := utility.AwsS3Client()

	// S3에서 이미지 파일 읽기
	input := &s3.GetObjectInput{
		Bucket: aws.String(u.Bucket),
		Key:    aws.String(u.DestPathNFile),
	}

	result, err = s3Client.GetObject(context.Background(), input)
	if err != nil {
		encNew.SetTag("SscrpPostApndFileUrlDnld --> GetObject(context.Background(), input)").
			SetErrCode(bcnmafiacommon.E001701115, bcnmafiacommon.E001701115Caus, bcnmafiacommon.E001701115Msg).
			SetErr(err).
			Logs(input)
		return
	}

	return
}

/*
Scheme = {string} "https"
Host = {string} "mafia-d-sc-file.s3.ap-northeast-2.amazonaws.com"
Bucket = {string} "mafia-d-sc-file"
Region = {string} "ap-northeast-2"
Dir = {string} "CM00700003/80174675597291550500/65400767469772253419/CA01000001/CM00300001/CM01200002"
DestPath = {string} "CM00700003/80174675597291550500/65400767469772253419/CA01000001/CM00300001/CM01200002"
DestPathNFile = {string} "CM00700003/80174675597291550500/65400767469772253419/CA01000001/CM00300001/CM01200002/NTQ5ODk2XzY2OTU2M180MTUyLmpwZw==.jpg"
PathNFile = {string} "/CM00700003/80174675597291550500/65400767469772253419/CA01000001/CM00300001/CM01200002/NTQ5ODk2XzY2OTU2M180MTUyLmpwZw==.jpg"
FileUploadCd = {string} "CM00700003"
CartNo = {string} "80174675597291550500"
BltnNo = {string} "65400767469772253419"
ApndFileDvCd = {string} "CA01000001"
ImgResolCd = {string} "CM00300001"
ImgSscrpDvCd = {string} "CM01200002"
FilenameExt = {string} "NTQ5ODk2XzY2OTU2M180MTUyLmpwZw==.jpg"
Filename = {string} "NTQ5ODk2XzY2OTU2M180MTUyLmpwZw=="
Ext = {string} "NTQ5ODk2XzY2OTU2M180MTUyLmpwZw=="
*/
type ApndUrlElement struct {
	Scheme        string // http, https
	Host          string // host mafia-d-sc-file.s3.ap-northeast-2.amazonaws.com
	Bucket        string // mafia-d-sc-file
	Region        string // ap-northeast-2
	Dir           string // 이미지유료구분코드가 가공되지 않은 경로
	DestPath      string // 구독이미지다운로드시 사용됨. SetImgSscrpDvCd() 에서 생성됨
	DestPathNFile string // 구독이미지다운로드시 사용됨. SetImgSscrpDvCd() 에서 생성됨
	PathNFile     string
	FileUploadCd  string // 파일업로드코드 CM00700003
	CartNo        string
	BltnNo        string
	ApndFileDvCd  string // CA01000004
	ImgResolCd    string // 이미지해상도코드
	ImgSscrpDvCd  string // 이미지유료구분코드
	FilenameExt   string
	Filename      string
	Ext           string
}

// ParseApndImgUrl 게시물 첨부 이미지파일의 url 파싱
func (re *ApndUrlElement) ParseApndImgUrl(fullUrl string) (err error) {
	var (
		u             *url.URL
		hostParts     []string
		pathParts     []string
		fileNameParts []string
		endIdx        int
	)

	// 주어진 URL을 파싱합니다.
	u, err = url.Parse(fullUrl)
	if err != nil {
		return
	}

	re.Scheme = u.Scheme
	re.Host = u.Host
	re.PathNFile = u.Path

	// host
	hostParts = strings.Split(u.Host, bcnmafiacart.DotSeparator)
	re.Bucket = hostParts[0]
	re.Region = hostParts[2]

	// path
	pathParts = strings.Split(u.Path, "/")
	re.Dir = path.Join(pathParts[:len(pathParts)-1]...)
	re.FileUploadCd = pathParts[1]
	re.CartNo = pathParts[2]
	re.BltnNo = pathParts[3]
	// 첨부파일구분코드 유효체크
	switch pathParts[4] {
	case bcnmafiacart.PostApndFileImg:
	case bcnmafiacart.PostApndFileVideo:
	case bcnmafiacart.PostApndFileSondsc:
	case bcnmafiacart.PostApndFile:
	default:
		err = errors.New("is not ApndFileTypes")
	}
	if err != nil {
		return
	}
	re.ApndFileDvCd = pathParts[4]
	// 이미지해상도코드 유효체크
	switch pathParts[5] {
	case bcnmafiacart.ImgSize1:
	case bcnmafiacart.ImgSize60:
	case bcnmafiacart.ImgSize100:
	case bcnmafiacart.ImgSize375:
	case bcnmafiacart.ImgSize600:
	case bcnmafiacart.ImgSize1920:
	default:
		err = errors.New("is not ImgResol")
	}
	if err != nil {
		return
	}
	re.ImgResolCd = pathParts[5]
	// 이미지유료구분코드 유효체크
	switch pathParts[6] {
	case string(bcnmafiacart.ImgSscrpN):
	case string(bcnmafiacart.ImgSscrpY):
	default:
		// 우효하지 않으면,
		// 마지막 인자가 아니라면 오류
		if len(pathParts)-1 > 6 {
			err = errors.New("is not ImgSscrpDv")
		}
	}
	if err != nil {
		return
	}
	// 마지막인지 확인 - 이미지유료구분코드가 있을 수도 없을 수도 있기 때문. 없는 경우는 분할파일인 경우임
	if len(pathParts)-1 > 6 {
		re.ImgSscrpDvCd = pathParts[6]
		endIdx = 7
	} else {
		endIdx = 6
	}

	// 마지막은 파일명처리
	re.FilenameExt = pathParts[endIdx]
	fileNameParts = strings.Split(re.FilenameExt, bcnmafiacart.DotSeparator)
	if len(fileNameParts) > 1 {
		fileNameParts = fileNameParts[:len(fileNameParts)-1]
	}
	re.Filename = strings.Join(fileNameParts, bcnmafiacart.DotSeparator)
	re.Ext = fileNameParts[len(fileNameParts)-1]

	return
}

// ParseApndImgUrl 게시물 첨부 이미지파일의 url 파싱
// https://mafia-d-file.s3.ap-northeast-2.amazonaws.com/CM00700015/CA01000004/M2624894316526298664/nfgDsc2WD8/W-GEkOGFs-GGqOGEkuGFpeGEjuGFpeGGvF0gSW9UIOGEkeGFs-GGr-GEheGFouGGuuGEkeGFqeGGtywg4YSH4YW14YSD4YWi4YSG4YWn4YarwrfhhIPhhbXhhIzhhbXhhJDhhaXhhq8g4YSJ4YWh4YSS4YWsIOGEi-GFoeGHgeGEg-GFoeGGvOGEgOGFteGGq-GEg-GFoS5wZGY=.pdf
func (re *ApndUrlElement) ParseTmpFileUrl(fullUrl string) (err error) {
	var (
		u             *url.URL
		hostParts     []string
		pathParts     []string
		fileNameParts []string
	)

	// 주어진 URL을 파싱합니다.
	u, err = url.Parse(fullUrl)
	if err != nil {
		return
	}

	re.Scheme = u.Scheme
	re.Host = u.Host
	re.PathNFile = u.Path

	// host
	hostParts = strings.Split(u.Host, bcnmafiacart.DotSeparator)
	re.Bucket = hostParts[0]
	re.Region = hostParts[2]

	// path - /CM00700015/CA01000001/M2624894316526298664/fHK5a84jjJ/MjZBWVdKRDZLVF8yLmpwZw==.jpg
	pathParts = strings.Split(u.Path, "/")
	re.Dir = path.Join(pathParts[:len(pathParts)-1]...)
	// pathParts[0] 비어 있음
	re.FileUploadCd = pathParts[1]
	// 첨부파일구분코드 유효체크
	switch pathParts[2] {
	case bcnmafiacart.PostApndFileImg:
	case bcnmafiacart.PostApndFileVideo:
	case bcnmafiacart.PostApndFileSondsc:
	case bcnmafiacart.PostApndFile:
	default:
		err = errors.New("is not ApndFileTypes")
	}
	if err != nil {
		return
	}
	re.ApndFileDvCd = pathParts[2]

	// pathParts[3] : 회원번호
	// pathParts[4] : 랜덤문자

	// 마지막은 파일명처리
	re.FilenameExt = pathParts[5]
	fileNameParts = strings.Split(re.FilenameExt, bcnmafiacart.DotSeparator)
	re.Ext = bcnmafiacart.DotSeparator + fileNameParts[len(fileNameParts)-1]
	if len(fileNameParts) > 1 {
		fileNameParts = fileNameParts[:len(fileNameParts)-1]
	}
	re.Filename = strings.Join(fileNameParts, bcnmafiacart.DotSeparator)

	return
}

// ParseApndFileUrl 게시물 첨부파일의 url 파싱
func (re *ApndUrlElement) ParseApndFileUrl(fullUrl string) (err error) {
	var (
		u             *url.URL
		hostParts     []string
		pathParts     []string
		fileNameParts []string
		endIdx        int
	)

	// 주어진 URL을 파싱합니다.
	u, err = url.Parse(fullUrl)
	if err != nil {
		return
	}

	re.Scheme = u.Scheme
	re.Host = u.Host
	re.PathNFile = u.Path

	// host
	hostParts = strings.Split(u.Host, bcnmafiacart.DotSeparator)
	re.Bucket = hostParts[0]
	re.Region = hostParts[2]

	// path
	pathParts = strings.Split(u.Path, "/")
	if len(pathParts) < 1 {
		err = errors.New("Error parse url")
		return
	}

	re.Dir = path.Join(pathParts[:len(pathParts)-1]...)
	re.FileUploadCd = pathParts[1]
	re.CartNo = pathParts[2]
	re.BltnNo = pathParts[3]
	// 첨부파일구분코드 유효체크
	if len(pathParts) < 5 {
		err = errors.New("is not ApndFileTypes")
		return
	}
	switch pathParts[4] {
	case bcnmafiacart.PostApndFileImg:
	case bcnmafiacart.PostApndFileVideo:
	case bcnmafiacart.PostApndFileSondsc:
	case bcnmafiacart.PostApndFile:
	default:
		err = errors.New("is not ApndFileTypes")
	}
	if err != nil {
		return
	}
	re.ApndFileDvCd = pathParts[4]
	// 이미지유료구분코드 유효체크
	if len(pathParts) < 6 {
		err = errors.New("is not ImgSscrpDv")
		return
	}
	switch pathParts[5] {
	case string(bcnmafiacart.ImgSscrpN):
	case string(bcnmafiacart.ImgSscrpY):
	default:
		// 우효하지 않으면,
		// 마지막 인자가 아니라면 오류
		if len(pathParts)-1 > 5 {
			err = errors.New("is not ImgSscrpDv")
		}
	}
	if err != nil {
		return
	}
	// 마지막인지 확인 - 이미지유료구분코드가 있을 수도 없을 수도 있기 때문. 없는 경우는 분할파일인 경우임
	if len(pathParts)-1 > 5 {
		re.ImgSscrpDvCd = pathParts[5]
		endIdx = 6
	} else {
		endIdx = 5
	}
	re.DestPath = path.Join(re.FileUploadCd, re.CartNo, re.BltnNo, re.ApndFileDvCd, re.ImgSscrpDvCd)

	// 마지막은 파일명처리
	re.FilenameExt = pathParts[endIdx]
	fileNameParts = strings.Split(re.FilenameExt, bcnmafiacart.DotSeparator)
	re.Ext = bcnmafiacart.DotSeparator + fileNameParts[len(fileNameParts)-1]
	if len(fileNameParts) > 1 {
		fileNameParts = fileNameParts[:len(fileNameParts)-1]
	}
	re.Filename = strings.Join(fileNameParts, bcnmafiacart.DotSeparator)

	re.DestPathNFile = path.Join(re.DestPath, re.FilenameExt)

	return
}

// SetImgSscrpDvCd 이미지유료구분코드 변경
func (el *ApndUrlElement) SetImgSscrpDvCd(dvCd bcnmafiacart.ApndFileTypes) {
	el.ImgSscrpDvCd = string(dvCd)
	// 이미지일 때
	if IsSameString(el.ApndFileDvCd, bcnmafiacart.PostApndFileImg) {
		el.DestPath = path.Join(el.FileUploadCd, el.CartNo, el.BltnNo, el.ApndFileDvCd, el.ImgResolCd, el.ImgSscrpDvCd)
	} else {
		el.DestPath = path.Join(el.FileUploadCd, el.CartNo, el.BltnNo, el.ApndFileDvCd, el.ImgSscrpDvCd)
	}
	el.DestPathNFile = path.Join(el.DestPath, el.FilenameExt)
}

// SscrpPostApndFileUrlDnldBlb : "SSC-02-010	구독 게시글 첨부파일 URL 다운로드 - blob"
// @Summary :
// @Description :
func SscrpPostApndFileUrlDnldBlb(db *gorm.DB, pRequest *bmlmafiassc.SscrpPostApndFileUrlDnldReq) (
	blobData []byte, filenameExt string, encNew *utility.ErrNCode) {

	var (
		myDbmlMmbInfo              dbmlmafiamem.MmbInfo
		myDbmlCart                 dbmlmafiacart.Cart
		myDbmlCartBrd              dbmlmafiacart.CartBrd
		myDbmlCartBrdAuthInfo      dbmlmafiacart.CartBrdAuthInfo
		myDbmlMmbNtryCartInfo      dbmlmafiacart.MmbNtryCartInfo
		myDbmlMmbNtryCartAdminInfo dbmlmafiacart.MmbNtryCartAdminInfo
		myDbmlCartMmbGrd           dbmlmafiacart.CartMmbGrd
		myDbmlSscrpPlan            dbmlmafiassc.SscrpPlan
		myDbmlMmbSscrpPlan         dbmlmafiassc.MmbSscrpPlan

		bmlMmbInfo *bmlmafiamem.MmbInfo

		result *s3.GetObjectOutput

		u *ApndUrlElement

		crdValid *gorm.DB
		err      error
	)

	encNew = utility.NewEnc(nil, bcncommon.SystemLogDebug)

	{ // validator 를 거치지 않기 때문에 확인하는 회원정보
		// 회원정보조회
		myDbmlMmbInfo.MmbNo = pRequest.MmbNo
		crdValid = db.Find(&myDbmlMmbInfo, &myDbmlMmbInfo)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("SscrpPostApndFileUrlDnldBlb --> Find(&myDbmlMmbInfo, &myDbmlMmbInfo)").
				SetErrCode(bcnmafiacommon.E000400079, bcnmafiacommon.E000400079Caus, bcnmafiacommon.E000400079Msg).
				Logs(myDbmlMmbInfo)
			return
		}
		if crdValid.RowsAffected < 1 {
			encNew.SetTag("SscrpPostApndFileUrlDnldBlb --> Find(&myDbmlMmbInfo, &myDbmlMmbInfo) crdValid.RowsAffected < 1").
				SetErrCode(bcnmafiacommon.E000400080, bcnmafiacommon.E000400080Caus, bcnmafiacommon.E000400080Msg).
				Logs(myDbmlMmbInfo)
			return
		}
		crdValid = nil

		// 로그인오류횟수 한도초과시 오류
		if myDbmlMmbInfo.LgnErrTcnt.Int64 > 4 {
			encNew.SetTag("SscrpPostApndFileUrlDnldBlb --> myDbmlMmbInfo.LgnErrTcnt.Int64 > 4").
				SetErrCode(bcncommon.E000100027, "", bcncommon.E000100027Msg).
				Logs(myDbmlMmbInfo)
			return
		}
	}

	_ = utility.RecastStruct(myDbmlMmbInfo, &bmlMmbInfo)

	// 회원여부 및 카르텔 가입여부를 확인하고 카르텔, 카르텔 가입정보, 카르텔 운영자정보, 권한 그룹을 조회한 후 구독 게시물 조회 권한을 확인
	getCartNBrdNEntryCheckPostAuth(db, bmlMmbInfo, encNew, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyInq,
		&myDbmlCart, &myDbmlMmbNtryCartInfo, &myDbmlCartBrd, &myDbmlMmbNtryCartAdminInfo, &myDbmlCartMmbGrd, &myDbmlCartBrdAuthInfo, &myDbmlSscrpPlan, &myDbmlMmbSscrpPlan)
	if encNew.ErrCode() != nil {
		return
	}

	// 요청정보 검사 - 이미지유료구분코드가 없으면 허용 문자열이 아니면 오류
	if !(IsSame(bcnmafiacart.ImgDv(pRequest.ImgPyDvCd), bcnmafiacart.ImgSscrpY) ||
		IsSame(bcnmafiacart.ImgDv(pRequest.ImgPyDvCd), bcnmafiacart.ImgSscrpN) ||
		// 빈문자열일 경우 원본
		IsEmptyString(pRequest.ImgPyDvCd)) {
		encNew.SetTag("SscrpPostApndFileUrlDnldBlb --> IsEmptyString(pRequest.ImgPyDvCd)").
			SetErrCode(bcnmafiacommon.E000499996, bcnmafiacommon.E000499996Caus, bcnmafiacommon.E000499996Msg).
			Logs(myDbmlMmbInfo)
		return
	}

	// 로직경로, 파일명 관련 데이터베이스 마이그레이션 전 보정로직
	pRequest.ApndFileUrl = AdjustFileUrlBeforeMigration(pRequest.ApndFileUrl)

	u = new(ApndUrlElement)

	// url 파싱
	if IsSameString(pRequest.ApndFileDvCd, bcnmafiacart.PostApndFileImg) {
		err = u.ParseApndImgUrl(pRequest.ApndFileUrl)
	} else {
		// 이미지 이외의 파일
		err = u.ParseApndFileUrl(pRequest.ApndFileUrl)
	}
	if err != nil {
		encNew.Logging("u", u)
	}

	// 이미지인 경우만 이미지유료구분코드가 적용됨. 일반파일은 항상 원본임
	u.SetImgSscrpDvCd(bcnmafiacart.ApndFileTypes(pRequest.ImgPyDvCd))

	// 해당 파일 존재 유무 확인
	var exists bool
	_, _, _, exists, err = utility.NewS3InfoByKey(u.Bucket).ExistsObject(utility.MakeBucketDomainUri(u.Bucket, app.GetConfig().AwsBucketInfoAwsRegion) + u.DestPathNFile)
	if err != nil {
		encNew.SetTag("SscrpPostApndFileUrlDnldBlb --> utility.NewS3InfoByKey()").
			SetErrCode(bcnmafiacommon.E001201176, bcnmafiacommon.E001201176Caus, bcnmafiacommon.E001201176Msg).
			SetErr(err).
			Logs(utility.MakeBucketDomainUri(u.Bucket, app.GetConfig().AwsBucketInfoAwsRegion) + u.DestPathNFile)
		return
	}
	if !exists {
		encNew.SetTag("SscrpPostApndFileUrlDnldBlb --> utility.NewS3InfoByKey() !exists").
			SetErrCode(bcnmafiacommon.E001201171, bcnmafiacommon.E001201171Caus, bcnmafiacommon.E001201171Msg).
			SetErr(err).
			Logs(utility.MakeBucketDomainUri(u.Bucket, app.GetConfig().AwsBucketInfoAwsRegion) + u.DestPathNFile)
		return
	}

	// S3 클라이언트 생성
	s3Client := utility.AwsS3Client()

	// S3에서 이미지 파일 읽기
	input := &s3.GetObjectInput{
		Bucket: aws.String(u.Bucket),
		Key:    aws.String(u.DestPathNFile),
	}

	result, err = s3Client.GetObject(context.Background(), input)
	if err != nil {
		encNew.SetTag("SscrpPostApndFileUrlDnldBlb --> GetObject(context.Background(), input)").
			SetErrCode(bcnmafiacommon.E001701115, bcnmafiacommon.E001701115Caus, bcnmafiacommon.E001701115Msg).
			SetErr(err).
			Logs(input)
		return
	}

	// S3 오브젝트 내용을 바이트 슬라이스로 읽기
	blobData, err = io.ReadAll(result.Body)
	if err != nil {
		encNew.SetTag("SscrpPostApndFileUrlDnldBlb --> io.ReadAll(result.Body)").
			SetErrCode(bcnmafiacommon.E001701115, bcnmafiacommon.E001701115Caus, bcnmafiacommon.E001701115Msg).
			SetErr(err).
			Logs(input)
		return
	}

	return
}

// SscrpBltnatclMvgSscrpBrdListInq : SSC-02-007 구독 게시글 이동 구독 게시판 목록 조회
// @Summary :
// @Description :
func SscrpBltnatclMvgSscrpBrdListInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiassc.SscrpBltnatclMvgSscrpBrdListInqReq) (
	reply bmlmafiassc.SscrpBltnatclMvgSscrpBrdListInqReply, yn bool, errCd string, errMsg string) {

	// 개설자, 운영자 확인 및 각종 처리에 필요한 정보 조회
	var (
		myDbmlCart                 dbmlmafiacart.Cart
		myDbmlCartBrd              dbmlmafiacart.CartBrd
		myDbmlCartBrdAuthInfo      dbmlmafiacart.CartBrdAuthInfo
		myDbmlMmbNtryCartInfo      dbmlmafiacart.MmbNtryCartInfo
		myDbmlMmbNtryCartAdminInfo dbmlmafiacart.MmbNtryCartAdminInfo
		myDbmlCartMmbGrd           dbmlmafiacart.CartMmbGrd
		myDbmlSscrpPlan            dbmlmafiassc.SscrpPlan
		myDbmlMmbSscrpPlan         dbmlmafiassc.MmbSscrpPlan

		err    error
		encNew *utility.ErrNCode
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 회원여부 및 카르텔 가입여부를 확인하고 카르텔, 카르텔 가입정보, 카르텔 운영자정보, 권한 그룹을 조회한 후 구독 게시물 조회 권한을 확인
	getCartNBrdNEntryCheckPostAuth(db, pMmbInfo, encNew, pRequest.CartNo, pRequest.CurSscrpBrdNo, bcnmafiacart.AuthTyMvg,
		&myDbmlCart, &myDbmlMmbNtryCartInfo, &myDbmlCartBrd, &myDbmlMmbNtryCartAdminInfo, &myDbmlCartMmbGrd, &myDbmlCartBrdAuthInfo, &myDbmlSscrpPlan, &myDbmlMmbSscrpPlan)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 구독 게시판 확인
	if strings.Compare(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp) != 0 {
		encNew.SetTag("SscrpBltnatclMvgSscrpBrdListInq --> strings.Compare(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp) != 0").
			SetErrCode(bcnmafiacommon.E001701107, bcnmafiacommon.E001701107Caus, bcnmafiacommon.E001701107Msg).
			Logs(myDbmlCartBrd.BrdTypCd)
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// TODO 플랜 구독 여부 확인 필요????
	err = db.Select(`cb.brd_no 												BrdNo
						, cb.brd_typ_cd 											BrdTypCd
						, com_cd_info.com_cd_nm 									BrdTypNm
						, cb.brd_nm 												BrdNm
						, if(mmb_cart_brd_bkmk.brd_bkmk_st_cd = ?, ?, ?) 	BrdBkmkYn
						`,
		bcnmafiacart.CartBrdBkmkStY, bcnmafiacart.FlagY, bcnmafiacart.FlagN).
		// 현재 관리자 페이지가 없기 때문에 생성되자마자 등록 상태가 아닌 사용 상태임. 추후 관리자 페이지가 구현되면 절차가 바뀔 수 있음.
		// 구독 게시판으로만 이동 가능
		Table(`(select * from cart_brd where cart_reg_id = ? and brd_st_cd = ? and brd_typ_cd = ? and brd_no != ?) cb`,
			myDbmlCart.CartRegId, bcnmafiacart.CartBrdUsing, bcnmafiacart.CartBrdTypeSscrp, pRequest.CurSscrpBrdNo).
		// 카르텔 상태 운영중
		Joins(`inner join (select * from cart where cart_no = ? and (cart_st_cd = ? || cart_st_cd = ?)) c
					on c.cart_reg_id = cb.cart_reg_id`, pRequest.CartNo, bcnmafiacart.CartReg, bcnmafiacart.CartUsing).
		Joins(`left join (select * from mmb_cart_brd_bkmk where mmb_reg_id = ?) mmb_cart_brd_bkmk
    				on mmb_cart_brd_bkmk.cart_brd_reg_id = cb.cart_brd_reg_id`, pMmbInfo.MmbRegId).
		Joins(`inner join com_cd_info
					on com_cd_info.com_cd = cb.brd_typ_cd`).
		Joins(`inner join (select * from mmb_ntry_cart_info where cart_ntry_st_cd = ? and mmb_reg_id = ?) mnci
					on mnci.cart_reg_id = c.cart_reg_id`, bcnmafiacart.CartNtryStJoined, pMmbInfo.MmbRegId).
		// 카르텔 회원 권한
		Joins(`inner join (select * from cart_mmb_grd) cmg
					on cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`).
		// 게시판의 쓰기 권한 확인
		Joins(`inner join (select * from cart_brd_auth_info where reg = ?) cbai
					on cbai.cart_brd_reg_id = cb.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY).
		Order(`cb.srt_seq`).
		Scan(&reply.SscrpBrdList).Error
	if err != nil {
		encNew.SetTag("SscrpBltnatclMvgSscrpBrdListInq --> Find(&brds)").
			SetErrCode(bcnmafiacommon.E001201043, bcnmafiacommon.E001201043Caus, bcnmafiacommon.E001201043Msg).
			SetErr(err)
		return reply, false, encNew.Code(), encNew.Msg()
	}

	if len(reply.SscrpBrdList) < 1 || reply.SscrpBrdList == nil {
		reply.SscrpBrdList = make([]bmlmafiassc.SscrpBrdList4SscrpBltnatclMvgSscrpBrdListInqReply, 0)
	}

	return reply, true, "", ""
}

// SscrpPostCpySscrpBrdListInq : SSC-02-008 구독 게시물 복사 구독 게시판 목록 조회
// @Summary :
// @Description :
func SscrpPostCpySscrpBrdListInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiassc.SscrpPostCpySscrpBrdListInqReq) (
	reply bmlmafiassc.SscrpPostCpySscrpBrdListInqReply, yn bool, errCd string, errMsg string) {

	// 개설자, 운영자 확인 및 각종 처리에 필요한 정보 조회
	var (
		myDbmlCart                 dbmlmafiacart.Cart
		myDbmlCartBrd              dbmlmafiacart.CartBrd
		myDbmlCartBrdAuthInfo      dbmlmafiacart.CartBrdAuthInfo
		myDbmlMmbNtryCartInfo      dbmlmafiacart.MmbNtryCartInfo
		myDbmlMmbNtryCartAdminInfo dbmlmafiacart.MmbNtryCartAdminInfo
		myDbmlCartMmbGrd           dbmlmafiacart.CartMmbGrd
		myDbmlSscrpPlan            dbmlmafiassc.SscrpPlan
		myDbmlMmbSscrpPlan         dbmlmafiassc.MmbSscrpPlan

		err    error
		encNew *utility.ErrNCode
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 회원여부 및 카르텔 가입여부를 확인하고 카르텔, 카르텔 가입정보, 카르텔 운영자정보, 권한 그룹을 조회한 후 구독 게시물 조회 권한을 확인
	getCartNBrdNEntryCheckPostAuth(db, pMmbInfo, encNew, pRequest.CartNo, pRequest.CurSscrpBrdNo, bcnmafiacart.AuthTyReg,
		&myDbmlCart, &myDbmlMmbNtryCartInfo, &myDbmlCartBrd, &myDbmlMmbNtryCartAdminInfo, &myDbmlCartMmbGrd, &myDbmlCartBrdAuthInfo, &myDbmlSscrpPlan, &myDbmlMmbSscrpPlan)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 구독 게시판 확인
	if strings.Compare(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp) != 0 {
		encNew.SetTag("SscrpPostCpySscrpBrdListInq --> strings.Compare(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp) != 0").
			SetErrCode(bcnmafiacommon.E001701107, bcnmafiacommon.E001701107Caus, bcnmafiacommon.E001701107Msg).
			Logs(myDbmlCartBrd.BrdTypCd)
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// TODO 플랜 구독 여부 확인 필요????
	err = db.Select(`cb.brd_no 												BrdNo
						, cb.brd_typ_cd 											BrdTypCd
						, com_cd_info.com_cd_nm 									BrdTypNm
						, cb.brd_nm 												BrdNm
						, if(mmb_cart_brd_bkmk.brd_bkmk_st_cd = ?, ?, ?) 	BrdBkmkYn
						`, bcnmafiacart.CartBrdBkmkStY, bcnmafiacart.FlagY, bcnmafiacart.FlagN).
		// 현재 관리자 페이지가 없기 때문에 생성되자마자 등록 상태가 아닌 사용 상태임. 추후 관리자 페이지가 구현되면 절차가 바뀔 수 있음.
		// 일반, 구독게시판에서만 복사 가능함
		Table(`(select * from cart_brd where cart_reg_id = ? and brd_st_cd = ? and (brd_typ_cd = ? or brd_typ_cd = ?)) cb`,
			myDbmlCart.CartRegId, bcnmafiacart.CartBrdUsing, bcnmafiacart.CartBrdTypeNormal, bcnmafiacart.CartBrdTypeSscrp).
		// 카르텔 상태 운영중
		Joins(`inner join (select * from cart where cart_no = ? and (cart_st_cd = ? || cart_st_cd = ?)) c
					on c.cart_reg_id = cb.cart_reg_id`, pRequest.CartNo, bcnmafiacart.CartReg, bcnmafiacart.CartUsing).
		Joins(`left join (select * from mmb_cart_brd_bkmk where mmb_reg_id = ?) mmb_cart_brd_bkmk
    				on mmb_cart_brd_bkmk.cart_brd_reg_id = cb.cart_brd_reg_id`, pMmbInfo.MmbRegId).
		Joins(`inner join com_cd_info
					on com_cd_info.com_cd = cb.brd_typ_cd`).
		Joins(`inner join (select * from mmb_ntry_cart_info where cart_ntry_st_cd = 'CA00300004' and mmb_reg_id = ?) mnci
					on mnci.cart_reg_id = c.cart_reg_id`, pMmbInfo.MmbRegId).
		// 카르텔 회원 권한
		Joins(`inner join (select * from cart_mmb_grd) cmg
					on cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`).
		// 게시판의 쓰기 권한 확인
		Joins(`inner join (select * from cart_brd_auth_info where reg = ?) cbai
					on cbai.cart_brd_reg_id = cb.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY).
		Order(`cb.srt_seq`).
		Scan(&reply.SscrpBrdList).Error
	if err != nil {
		encNew.SetTag("SscrpPostCpySscrpBrdListInq --> Find(&brds)").
			SetErrCode(bcnmafiacommon.E001201043, bcnmafiacommon.E001201043Caus, bcnmafiacommon.E001201043Msg).
			SetErr(err)
		return reply, false, encNew.Code(), encNew.Msg()
	}

	if len(reply.SscrpBrdList) < 1 || reply.SscrpBrdList == nil {
		reply.SscrpBrdList = make([]bmlmafiassc.SscrpBrdList4SscrpBltnatclMvgSscrpBrdListInqReply, 0)
	}

	return reply, true, "", ""
}

// PostCommentsInquiry 게시물 댓글 목록 조회
func PostCommentsInquiry(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostComentListInqReq,
	encNew *utility.ErrNCode) (reply []bmlmafiacart.ComentForPostComentListInq) {
	var (
		comments   []bmlmafiacart.ComentForPostComentListInq
		postComent dbmlmafiacart.PostComent
		err        error
		subQFrom   *gorm.DB
		subQParent *gorm.DB
		subQChild  *gorm.DB
	)

	subQFrom = db.Select(`post_coment.coment_no      ComentNo
							, post_coment.coment_reg_id
							, post_coment.prts_coment_reg_id
							, pc.coment_no               			UprComentNo
							, mmb_info.mmb_no            			ComentMmbNo
							, mmb_info.mmb_st_cd					ComentMmbStCd
							, mmb_info.nick              			ComentMmbNick
							, post_coment.coment_lvl     			ComentLvl
							, mpi.file_logic_path 			ComentMmbProfNftCrdImgUrl
							, if(post_coment.del_yn = 'Y' or !isnull(nullif(mb.blk_mmb_reg_id, '')), '', post_coment.coment)         Coment
							, if(post_coment.del_yn = 'Y' or !isnull(nullif(mb.blk_mmb_reg_id, '')), '', post_coment.coment_img_url) ComentImgUrl
							, post_coment.del_yn 		  			ComentDelYn
							, if(isnull(nullif(mb.blk_mmb_reg_id, '')), 'N', 'Y') BlkMmbYn
							, post_coment.regdt          			Regdt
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

	if pRequest.PageNo == 0 {
		pRequest.PageNo = 1
	}
	switch {
	case pRequest.Pagerecnum > bcnmafiacommon.MaxPaginateListCnt:
		pRequest.Pagerecnum = bcnmafiacommon.MaxPaginateListCnt
	case pRequest.Pagerecnum <= 0:
		pRequest.Pagerecnum = bcnmafiacommon.DfltListCnt
	}
	offset := (pRequest.PageNo - 1) * pRequest.Pagerecnum

	err = db.Raw(`with recursive cte (ComentNo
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
				) select * from cte order by ordstr, ComentLvl, Regdt limit ? offset ?`, subQParent, subQChild, pRequest.Pagerecnum, offset).
		Scan(&comments).Error
	if err != nil {
		encNew.SetTag("PostCommentsInquiry --> Scan(&comments)").
			SetErrCode(bcnmafiacommon.E001201065, bcnmafiacommon.E001201065Caus, bcnmafiacommon.E001201065Msg).
			SetErr(err)
		return
	}

	reply = comments

	if len(reply) < 1 || reply == nil {
		reply = make([]bmlmafiacart.ComentForPostComentListInq, 0)
	}

	return
}

// SscrpPostVideoStrmHeadr : SSC-02-012 구독 게시물 동영상 스트리밍 헤더 요청
// @Summary : 구독 게시물 첨부파일 스트리밍 재생을 위한 헤더 요청
// @Description : 구독 게시물 첨부파일을 스트리밍하려면 인가를 위한 헤더가 필요함
func SscrpPostVideoStrmHeadr(c *gin.Context, db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiassc.SscrpPostVideoStrmHeadrReq) (
	reply bmlmafiassc.SscrpPostVideoStrmHeadrReply, yn bool, errCd string, errMsg string) {
	var (
		myDbmlCart                 dbmlmafiacart.Cart
		myDbmlCartBrd              dbmlmafiacart.CartBrd
		myDbmlCartBrdAuthInfo      dbmlmafiacart.CartBrdAuthInfo
		myDbmlMmbNtryCartInfo      dbmlmafiacart.MmbNtryCartInfo
		myDbmlMmbNtryCartAdminInfo dbmlmafiacart.MmbNtryCartAdminInfo
		myDbmlCartMmbGrd           dbmlmafiacart.CartMmbGrd
		myDbmlSscrpPlan            dbmlmafiassc.SscrpPlan
		myDbmlMmbSscrpPlan         dbmlmafiassc.MmbSscrpPlan
		mmbSscrpPlan               dbmlmafiassc.MmbSscrpPlan

		post      bmlmafiacart.PostInfoForPostInfoInqV120
		postFiles []bmlmafiacart.PostFileForPostInfoInqV120
		postFile  bmlmafiacart.PostFileForPostInfoInqV120

		enc, encNew               *utility.ErrNCode
		err                       error
		crdValid, preValid        *gorm.DB
		sscrpQ, mspQ, mmspQ, pspQ *gorm.DB

		cookies []*http.Cookie
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 회원여부 및 카르텔 가입여부를 확인하고 카르텔, 카르텔 가입정보, 카르텔 운영자정보, 권한 그룹을 조회한 후 구독 게시물 조회 권한을 확인
	getCartNBrdNEntryCheckPostAuth(db, pMmbInfo, encNew, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyInq,
		&myDbmlCart, &myDbmlMmbNtryCartInfo, &myDbmlCartBrd, &myDbmlMmbNtryCartAdminInfo, &myDbmlCartMmbGrd, &myDbmlCartBrdAuthInfo, &myDbmlSscrpPlan, &myDbmlMmbSscrpPlan)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 비공개 게시판인 경우
	if IsFalseString(myDbmlCartBrd.RlseYn) {
		// 카르텔 맴버가 아니라면
		if !isJoinedCart(myDbmlMmbNtryCartInfo.CartNtryStCd) {
			// 비공개 게시판은 맴버만 볼 수 있으므로 오류
			encNew.SetTag("PostInquiry --> !isJoinedCart(myDbmlMmbNtryCartInfo.CartNtryStCd)").
				SetErrCode(bcnmafiacommon.E001201119, bcnmafiacommon.E001201119Caus, bcnmafiacommon.E001201119Msg).
				SetErr(err).
				Logs(myDbmlMmbNtryCartInfo, myDbmlCartBrd)
			return reply, false, encNew.Code(), encNew.Msg()
		} else {
			// TODO 구독여부 체크는 InqPostInfo() 함수에서 함

			// 게시물에 대한 회원의 권한 체크
			checkPostAuth(bcnmafiacart.AuthTyInq, pMmbInfo, &myDbmlCartBrdAuthInfo, enc)
			utility.EncConverter(enc, encNew)
			if encNew.ErrCode() != nil {
				return reply, false, encNew.Code(), encNew.Msg()
			}
		}
	}

	crdValid = db.
		Select(`cp.cart_post_reg_id											CartPostRegId
						, cp.post_st_cd 											CartPostStCd
						, cb.brd_no 												BrdNo
						, cb.brd_typ_cd 											BrdTypCd
						, cp.bltn_no 												BltnNo
						, prtscp.bltn_no 											PrtsPostNo
						, cp.post_lvl 												PostLvl
						, cp.post_rps_ctgr_cd 										CtgrCd
						, cp.srt_seq 												SrtSeq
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
						, mymps.sympty_icon_cd	 									SymptyIconCd
						, mps.sympaty_count	 										SymptyCnt
						, cp.regdt 												Regdt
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
		// 이제 '변환중' 상태도 조회되어야 하므로 상태체크하지 않음
		Table(`(select * from cart_post where bltn_no = ?) cp`, pRequest.BltnNo).
		// 게시판 상태 : 사용중, 공개/비공개 확인
		// TODO 공개 비공개 여부에서 오류가 있을 수 있음. 확인 필요.
		Joins(`inner join (select * from cart_brd where brd_no = ? and brd_st_cd = ? and rlse_yn like ?) cb
					on cb.cart_brd_reg_id = cp.cart_brd_reg_id`,
			pRequest.BrdNo, bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(myDbmlCartBrd.RlseYn, "")).
		// 부모게시물
		Joins(`left join cart_post prtscp
					on prtscp.cart_post_reg_id = cp.prts_cart_post_reg_id`).
		// 카르텔 상태 운영중
		Joins(`inner join (select * from cart where cart_no = ? and cart_st_cd = ?) c
					on c.cart_reg_id = cb.cart_reg_id`, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 공감수
		Joins(`left join (select count(*) sympaty_count, cp.cart_post_reg_id
								from mmb_post_sympty mps
									inner join (select * from cart_post where bltn_no = ?) cp
										on cp.cart_post_reg_id = mps.cart_post_reg_id) mps
					on mps.cart_post_reg_id = cp.cart_post_reg_id`, pRequest.BltnNo).
		// 나의공감
		Joins(`left join (select * from mmb_post_sympty where mmb_reg_id = ?) mymps
					on mymps.cart_post_reg_id = cp.cart_post_reg_id`, pMmbInfo.MmbRegId).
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
		// 프로필이미지
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mpi
                		on mpi.mmb_reg_id = mmb_info.mmb_reg_id`,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList])).
		// 게시물투표
		Joins(`left join post_vot
					on pv.cart_post_reg_id = cp.cart_post_reg_id`)
	preValid = crdValid.Find(&post)
	err = preValid.Error
	if err != nil {
		encNew.SetTag("PostInquiry --> Find(&post)").
			SetErrCode(bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg).SetErr(err)

		return reply, false, encNew.Code(), encNew.Msg()
	}
	// 게시물이 조회가 안되었다면 플랜 또는 권한이 없음
	if preValid.RowsAffected < 1 {
		// 게시물의 게시판, 카르텔이 올바른지 확인하기 위해 게시물/게시판/카르텔 번호를 조회
		type cartNBrdBPostNo struct {
			CartNo, BrdNo, BltnNo string
		}
		var cartNBrdBPost cartNBrdBPostNo
		crdValid = db.Select(`c.cart_no	CartNo
									cb.brd_no BrdNo
									cp.bltn_no BltnNo`).
			Table(`(select * from cart_post where bltn_no = ?) cp`, pRequest.BltnNo).
			Joins(`inner join cart_brd cb
						on cb.cart_brd_reg_id = cp.cart_brd_reg_id`).
			Joins(`inner join cart c
						on c.cart_reg_id = cb.cart_reg_id`)
		crdValid = crdValid.Find(&cartNBrdBPost)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("PostInquiry --> Find(&cartNBrdBPost)").
				SetErrCode(bcnmafiacommon.E001201188, bcnmafiacommon.E001201188Caus, bcnmafiacommon.E001201188Msg).
				SetErr(err).
				Logs("cartNBrdBPost", cartNBrdBPost)

			return reply, false, encNew.Code(), encNew.Msg()
		}
		if crdValid.RowsAffected < 1 {
			encNew.SetTag("PostInquiry --> Find(&cartNBrdBPost)").
				SetErrCode(bcnmafiacommon.E001201189, bcnmafiacommon.E001201189Caus, bcnmafiacommon.E001201189Msg).
				Logs("cartNBrdBPost", cartNBrdBPost)

			return reply, false, encNew.Code(), encNew.Msg()
		}
		crdValid = nil
		if !IsSameString(pRequest.CartNo, cartNBrdBPost.CartNo) {
			encNew.SetTag("PostInquiry --> Find(&cartNBrdBPost)").
				SetErrCode(bcnmafiacommon.E001201190, bcnmafiacommon.E001201190Caus, bcnmafiacommon.E001201190Msg).
				Logs("cartNBrdBPost", cartNBrdBPost)

			return reply, false, encNew.Code(), encNew.Msg()
		}
		if !IsSameString(pRequest.CartNo, cartNBrdBPost.CartNo) {
			encNew.SetTag("PostInquiry --> Find(&cartNBrdBPost)").
				SetErrCode(bcnmafiacommon.E001201191, bcnmafiacommon.E001201191Caus, bcnmafiacommon.E001201191Msg).
				Logs("cartNBrdBPost", cartNBrdBPost)

			return reply, false, encNew.Code(), encNew.Msg()
		}

		// 구독게시판인지 여부 확인 후 구독플랜 구매유도
		if IsSameString(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp) &&
			IsFalseString(myDbmlCartBrd.RlseYn) {
			encNew.SetTag("PostInquiry --> Find(&post) IsSame(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp) && IsFalseString(myDbmlCartBrd.RlseYn)").
				SetErrCode(bcnmafiacommon.E001701109, bcnmafiacommon.E001701109Caus, bcnmafiacommon.E001701109Msg).Log()

			return reply, false, encNew.Code(), encNew.Msg()
		} else {
			// 구독게시판이 아니라면 권한 문제임
			encNew.SetTag("PostInquiry --> Find(&post) else").
				SetErrCode(bcnmafiacommon.E001201021, bcnmafiacommon.E001201021Caus, bcnmafiacommon.E001201021Msg).Log()

			return reply, false, encNew.Code(), encNew.Msg()
		}
	}
	preValid = nil
	// 권한 체크 - 맴버인 경우
	if len(myDbmlMmbNtryCartInfo.MmbRegId) > 0 {
		// 요청자의 카르텔 가입상태 참여중
		crdValid = crdValid.Joins(`inner join (select * from mmb_ntry_cart_info where mmb_reg_id = ? and cart_ntry_st_cd = ?) mnci
					on mnci.cart_reg_id = c.cart_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.CartNtryStJoined).
			// 요청자의 게시판 읽기 권한
			Joins(`inner join (select * from cart_brd_auth_info where inq = ?) cbai
					on cbai.cart_brd_reg_id = cb.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY)
		// 구독 게시판인 경우 구독 확인
		if IsSameString(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp) {

			// 회원구독플랜목록
			mmspQ = db.Where(`mmb_reg_id = ?`, pMmbInfo.MmbRegId).
				// 구독상태 : 구독중
				Where(`mmb_sscrp_st_cd = ?`, bcnmafiacart.SscrpStSubscribing).
				// 구독 시작 및 종료일 이내
				Where(`date_format(strdt, ?) < date_format(now(), ?)
					and
					date_format(enddt, ?) > date_format(now(), ?)`,
					bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat, bcnmafiacart.DBDateTimeFormat).
				Model(&mmbSscrpPlan)

			// 회원구독플랜정보목록
			mspQ = db.Select(`sp.cart_reg_id
					   , sp.sscrp_plan_reg_id
					   , msp.mmb_reg_id
					   , sp.sscrp_plan_no
					   , sp.sscrp_plan_nm
					   , sp.sscrp_plan_lvl
					   , sp.sscrp_plan_st_cd
					   , msp.mmb_sscrp_st_cd
					   , msp.strdt
					   , msp.enddt`).
				Table(`(?) msp`, mmspQ).
				// 구독 플랜
				Joins(`inner join (select * from sscrp_plan where sscrp_plan_st_cd = ?) sp
                          on msp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id`,
					// 판매중
					bcnmafiacart.SscrpPlanStSale)

			// 게시물플랜
			pspQ = db.Select(`sp.cart_reg_id
                          , sp.sscrp_plan_reg_id
                          , psp.cart_post_reg_id
                          , sp.sscrp_plan_no
                          , sp.sscrp_plan_nm
                          , sp.sscrp_plan_lvl
                          , sp.sscrp_plan_st_cd`).
				Table(`post_sscrp_plan psp`).
				Joins(`inner join (select * from sscrp_plan where sscrp_plan_st_cd = ?) sp
                                         on psp.sscrp_plan_reg_id = sp.sscrp_plan_reg_id`,
					// 판매중
					bcnmafiacart.SscrpPlanStSale)

			// 게시물의 하위플랜을 포함하는 멤버플랜
			sscrpQ = db.Select(`msp.cart_reg_id
						, msp.sscrp_plan_reg_id
						, psp.cart_post_reg_id
						, msp.mmb_reg_id
						, msp.sscrp_plan_no
						, msp.sscrp_plan_nm
						, msp.sscrp_plan_lvl
						, msp.sscrp_plan_st_cd
						, msp.mmb_sscrp_st_cd
						, msp.strdt
						, msp.enddt
						`).
				Table(`(?) msp`, mspQ).
				// 플랜 레벨 하위 포함
				Joins(`inner join (?) psp
                    on psp.cart_reg_id = msp.cart_reg_id
                        and msp.sscrp_plan_lvl <= psp.sscrp_plan_lvl`, pspQ)
			// 게시물 구독 플랜 : 게시물 번호
			crdValid = crdValid.
				Select(`cp.cart_post_reg_id									CartPostRegId
						, cp.post_st_cd 											CartPostStCd
						, cb.brd_no 												BrdNo
						, cb.brd_typ_cd 											BrdTypCd
						, cp.bltn_no 												BltnNo
						, prtscp.bltn_no 											PrtsPostNo
						, cp.post_lvl 												PostLvl
						, cp.post_rps_ctgr_cd 										CtgrCd
						, cp.srt_seq 												SrtSeq
						, cp.title	 												PostTitle
						, mb.blk_mmb_reg_id
						, if(isnull(nullif(mb.blk_mmb_reg_id, '')), ?, ?)                         	   BlkMmbYn
					 , mb.blkfrddt                                                          				BlockDate
						-- 게시자가 요청자의 차단회원인지 확인
						, if(isnull(nullif(mb.blk_mmb_reg_id, ''))
							-- 차단회원의 게시물이 아니면
							,
								-- 구독게시판 여부 확인
								if(cb.brd_typ_cd != ?
									-- 구독게시판이 아니면 컨첸츠 조회
									, cp.ctt
									-- 구독게시판이면
									,
										-- 구독게시글 내용 공개여부 확인
										if(cp.sscrp_post_inq_yn = ?
											-- 내용 공개이면 구독중이던 아니던 내용 공개
											, cp.ctt
											-- 내용 공개 아니면
											,
												-- 요청자가 운영자, 개설자 인지 여부 확인
												if(cbai.admn_auth_yn = ?
													-- 운영, 개설자면 컨텐츠 조회
													, cp.ctt
													-- 운영, 개설자가 아니면 
													,
														-- 플랜 구독자여부 확인
														if(isnull(pp.sscrp_plan_reg_id)
															-- 플랜구독자가 아니면 구독멘트
															, ?
															-- 플랜구독자면 컨텐츠 조회
															, cp.ctt
														)
												)
										)
								)
							-- 차단회원이면 차단된 게시물 안내
							,?
						)                                                                                   PostCtt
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
						, cbai.admn_auth_yn																	AdminAuthYn
						, if(cb.brd_typ_cd != ?, '', if(cbai.admn_auth_yn = ?, ?, if(isnull(pp.sscrp_plan_reg_id), ?, ?))) MmbPostSscrpYn
						, pp.sscrp_plan_no                           SscrpPlanNo
						, pp.sscrp_plan_nm                           SscrpPlanNm
						, pp.sscrp_plan_lvl                          SscrpPlanLvl
						, pp.sscrp_plan_st_cd                        SscrpPlanStCd
						, pp.mmb_sscrp_st_cd                         MmbSscrpStCd
						, pp.strdt                                   MmbSscrpStrdt
						, pp.enddt                                   MmbSscrpEnddt
						`,
					bcnmafiacart.FlagN, bcnmafiacart.FlagY,
					// 구독게시판
					bcnmafiacart.CartBrdTypeSscrp,
					// 구독게시글 내용 공개
					bcnmafiacart.FlagY,
					// 요청자가 운영자, 개설자 인지 여부
					bcnmafiacart.FlagY,
					// 플랜구독자가 아니면 구독멘트
					bcnmafiacart.SscrpPostNeedJoinPlan,
					// 차단된 게시물 안내
					bcnmafiacart.BlkPost,
					// 회원투표상태코드 : 투표전
					bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYet,
					bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYetNm,
					// 투표상태 : 종료
					bcnmafiacart.VotEnded, bcnmafiacart.VotEndedNm,
					// 차단회원
					bcnmafiacart.FlagN, bcnmafiacart.FlagY,
					// 구독게시판이 아니면 항상 빈값
					bcnmafiacart.CartBrdTypeSscrp,
					// 게시판이 관리권한이 있다면 개설자 또는 운영자임.
					bcnmafiacart.FlagY, bcnmafiacart.FlagY, bcnmafiacart.FlagN, bcnmafiacart.FlagY,
				).Joins(`inner join (select * from post_sscrp_plan where cart_post_reg_id = (select cart_post_reg_id from cart_post where bltn_no = ?)) psp
					 			on psp.cart_post_reg_id = cp.cart_post_reg_id`, pRequest.BltnNo).
				// 게시물에 대한 나의 구독
				Joins(`left join (?) pp
					on pp.cart_reg_id = c.cart_reg_id
						and pp.cart_post_reg_id = cp.cart_post_reg_id`, sscrpQ)
		}
		crdValid = crdValid.Find(&post)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("PostInquiry --> Find(&post)").
				SetErrCode(bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg).SetErr(err)

			return reply, false, encNew.Code(), encNew.Msg()
		}
		// 게시물이 조회가 안되었다면 플랜 또는 권한이 없음
		if crdValid.RowsAffected < 1 {
			// 구독게시판인지 여부 확인 후 구독플랜 구매유도
			if IsSameString(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp) &&
				IsFalseString(myDbmlCartBrd.RlseYn) {
				encNew.SetTag("PostInquiry --> Find(&post) IsSame(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp) && IsFalseString(myDbmlCartBrd.RlseYn)").
					SetErrCode(bcnmafiacommon.E001701109, bcnmafiacommon.E001701109Caus, bcnmafiacommon.E001701109Msg).Log()

				return reply, false, encNew.Code(), encNew.Msg()
			} else {
				// 구독게시판이 아니라면 권한 문제임
				encNew.SetTag("PostInquiry --> Find(&post) else").
					SetErrCode(bcnmafiacommon.E001201021, bcnmafiacommon.E001201021Caus, bcnmafiacommon.E001201021Msg).Log()

				return reply, false, encNew.Code(), encNew.Msg()
			}
		}
		crdValid = nil
	}

	// // 게시물 상태에 따른 오류 처리
	// enc = getErrorMsgForCartPostStV110(pMmbInfo, post.CartPostRegId, post.CartPostStCd)
	// utility.EncConverter(enc, encNew)
	// if encNew.ErrCode() != nil {
	//
	//		return reply, false, encNew.Code(), encNew.Msg()
	// }
	// 차단회원의 게시물은 조회 불가
	if IsTrueString(post.BlkMmbYn) {
		encNew.SetTag("PostInquiry --> IsTrueString(post.BlkMmbYn)").
			SetErrCode(bcnmafiacommon.E001201112, bcnmafiacommon.E001201112Caus, bcnmafiacommon.E001201112Msg).Log()

		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 게시물 첨부파일목록
	// ApndFileUrl : 구독게시물이 아닌 첨부파일인 경우에만 값이 있음.
	// 구독이미지는 조합에 의해 'SSC-02-006	구독 게시글 첨부파일 다운로드' API 를 통해 이미지를 조회함.
	// 이미지는 이미지 크기에 따라 분할 될 수 있음
	if IsTrueString(post.FileApndYn) {
		postFiles = PostFilesInquiry(db, pMmbInfo, encNew,
			post.CartPostRegId,             // 게시물등록아이디
			bcnmafiacart.ImgSize1,          // 이미지 해상도 코드
			IsTrueString(post.BlkMmbYn),    // 차단회원여부
			post.BrdTypCd,                  // 게시판구분코드
			IsTrueString(post.BdyRlseYn),   // 게시물 내용 공개 여부 - 미구현
			IsTrueString(post.AdminAuthYn), // 운영자 여부
			post.MmbPostSscrpYn,            // 구독 여부. 비어 있는 경우 카르텔 미가입자 또는 일반 게시물
		)
	}

	// 동영상 첨부파일 여부 확인
	if len(postFiles) < 1 || postFiles == nil {
		encNew.SetTag("PostInquiry --> len(postFiles) < 1").
			SetErrCode(bcnmafiacommon.E001201197, bcnmafiacommon.E001201197Caus, bcnmafiacommon.E001201197Msg).Log()

		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 요청 첨부파일순번의 첨부파일 구하기
	for _, f := range postFiles {
		if f.PostApndFileIdx == pRequest.PostApndFileIdx {
			if IsSameString(f.PostApndFileDvCd, bcnmafiacart.PostApndFileVideo) {
				postFile = f
			}
		}
	}

	// 파일이 없음
	if len(postFile.PostApndFileOrgUrl) < 1 {
		encNew.SetTag("PostInquiry --> len(postFile.PostApndFileOrgUrl) < 1").
			SetErrCode(bcnmafiacommon.E001201198, bcnmafiacommon.E001201198Caus, bcnmafiacommon.E001201198Msg).Log()

		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 변환이 완료된 영상인지 확인
	if !IsSameString(postFile.PostApndFileTrnfInfo.TrnfStCd, string(bcnmafiacart.PostFileStConvertSuccess)) {
		encNew.SetTag("PostInquiry --> !IsSame(postFile.PostApndFileTrnfInfo.TrnfStCd, bcnmafiacart.PostFileStConvertSuccess)").
			SetErrCode(bcnmafiacommon.E001201200, bcnmafiacommon.E001201200Caus, bcnmafiacommon.E001201200Msg).
			Logfs("postFile", postFile)

		return reply, false, encNew.Code(), encNew.Msg()
	}

	// GetPresignedCookieForSubPost 쿠키 요청
	cookies, err = GetPresignedCookieForSubPost(postFile.PostApndFileOrgUrl, time.Duration(15)*time.Minute)
	if err != nil {
		encNew.SetTag("PostInquiry --> GetPresignedCookieForSubPost()").
			SetErrCode(bcnmafiacommon.E001201199, bcnmafiacommon.E001201199Caus, bcnmafiacommon.E001201199Msg).
			SetErr(err).
			Logfs("postFile", postFile)
		return
	}
	encNew.Loggingf("PostInquiry --> GetPresignedCookieForSubPost()",
		"PostApndFileOrgUrl", postFile.PostApndFileOrgUrl,
		"time", time.Duration(5)*time.Second,
		"cookies", cookies)

	// 컨텍스트에 쿠키 설정
	for _, cookie := range cookies {
		c.SetCookie(cookie.Name, cookie.Value, cookie.MaxAge, cookie.Path, cookie.Domain, true, cookie.HttpOnly)
		// cookieString := fmt.Sprintf("%s=%s; Path=%s; Domain=%s; Secure; SameSite=None", cookie.Name, cookie.Value, cookie.Path, cookie.Domain)
		// c.Writer.Header().Add("Set-Cookie", cookieString)
	}

	return reply, true, "", ""
}

// SscrpPostComentListInq : "SSC-03-001	구독 게시물 댓글 목록 조회"
// @Summary :
// @Description :
func SscrpPostComentListInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiassc.SscrpPostComentListInqReq) (
	reply bmlmafiassc.SscrpPostComentListInqReply, yn bool, errCd string, errMsg string) {

	// 개설자, 운영자 확인 및 각종 처리에 필요한 정보 조회
	var (
		myDbmlCart                 dbmlmafiacart.Cart
		myDbmlCartBrd              dbmlmafiacart.CartBrd
		myDbmlMmbNtryCartInfo      dbmlmafiacart.MmbNtryCartInfo
		myDbmlMmbNtryCartAdminInfo dbmlmafiacart.MmbNtryCartAdminInfo
		myDbmlCartMmbGrd           dbmlmafiacart.CartMmbGrd
		myDbmlSscrpPlan            dbmlmafiassc.SscrpPlan
		myDbmlMmbSscrpPlan         dbmlmafiassc.MmbSscrpPlan

		postSscrpPlans     []dbmlmafiassc.PostSscrpPlan
		postSscrpPlanInfos []dbmlmafiassc.SscrpPlan
		cartPost           dbmlmafiacart.CartPost

		encNew *utility.ErrNCode
		joined bool
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// getCartNEntryV110() 로 가입체크 없이 조회
	getCartNEntryNonAuthCheck(db, pMmbInfo, encNew, pRequest.CartNo,
		&myDbmlCart, &myDbmlMmbNtryCartInfo, &myDbmlMmbNtryCartAdminInfo, &myDbmlCartMmbGrd, &myDbmlSscrpPlan, &myDbmlMmbSscrpPlan)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 나의 플랜이 게시글의 플랜정책과 동일여부 체크 후 컨텐츠 잠김 여부 확인
	joined = checkPostPlanJoinedWithMySscrpPlan(db, pMmbInfo, encNew, &cartPost, &postSscrpPlans, &postSscrpPlanInfos, myDbmlCart.CartRegId, pRequest.BltnNo,
		myDbmlMmbSscrpPlan.SscrpPlanRegId, IsTrueString(myDbmlCartBrd.RlseYn), IsExists(myDbmlMmbNtryCartInfo.CartRegId))
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 비구독자
	if !joined {
		// 공개게시판이 아니면
		if !IsTrueString(myDbmlCartBrd.RlseYn) {
			// 블러처리
		} else {
			// 게시글의 댓글 잠김이면 블러처리
			if IsTrueString(cartPost.SscrpComentInqYn) {
				// 블러처리
			}
		}
	}

	// TODO PostCommentsInquiry 파라미터로 블러 여부 받아서 처리

	// 게시물 조회
	reply.ComentList = PostCommentsInquiry(db, pMmbInfo, pRequest, encNew)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 게시물 구독 여부
	reply.PostSscrpYn = bcnmafiacart.FlagN
	// 게시물 구독 플랜들 중
	if len(postSscrpPlanInfos) > 0 {
		for _, v := range postSscrpPlanInfos {
			// 동일하거나 높은 플랜이 있다면 구독 중
			if myDbmlSscrpPlan.SscrpPlanLvl >= v.SscrpPlanLvl {
				reply.PostSscrpYn = bcnmafiacart.FlagY
			}
		}
	}

	return reply, true, "", ""
}

func PostCommentInquiry(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiacart.PostComentInfoInqReq,
	encNew *utility.ErrNCode) (reply bmlmafiacart.PostComentInfoInqReply) {
	var (
		err error
	)

	err = db.Select(`post_coment.coment_no 								ComentNo
						, pc.coment_no 											UprComentNo
						, mmb_info.mmb_no 										ComentMmbNo
						, mmb_info.mmb_st_cd 									ComentMmbStCd
						, mmb_info.nick 										ComentMmbNick
						, post_coment.coment_lvl 								ComentLvl
						, post_coment.coment 									Coment
						, mpi.file_logic_path 									ComentMmbProfNftCrdImgUrl
						, post_coment.coment_img_url 							ComentImgUrl
						, if(isnull(nullif(mb.blk_mmb_reg_id, '')), 'N', 'Y') 	BlkMmbYn
						, post_coment.regdt 									Regdt
						`).
		Table(`(select * from post_coment where coment_no = ?) post_coment`, pRequest.ComentNo).
		Joins(`left join post_coment pc
					on pc.coment_reg_id = post_coment.prts_coment_reg_id`).
		Joins(`inner join (select * from cart_post where bltn_no = ?) cp
 					on cp.cart_post_reg_id = post_coment.cart_post_reg_id`, pRequest.BltnNo).
		Joins(`inner join (select * from cart_brd where brd_no = ?) cb
    				on cb.cart_brd_reg_id = cp.cart_brd_reg_id`, pRequest.BrdNo).
		Joins(`inner join (select * from cart where cart_no = ?) c
					on c.cart_reg_id = cb.cart_reg_id`, pRequest.CartNo).
		Joins(`inner join mmb_ntry_cart_info
					on cb.cart_reg_id = mmb_ntry_cart_info.cart_reg_id
					and mmb_ntry_cart_info.mmb_reg_id = post_coment.mmb_reg_id`).
		Joins(`inner join mmb_info
					on mmb_info.mmb_reg_id = mmb_ntry_cart_info.mmb_reg_id`).
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mb
         			on mb.blk_mmb_reg_id = mmb_info.mmb_reg_id`, pMmbInfo.MmbRegId).
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mpi
                		on mpi.mmb_reg_id = mmb_info.mmb_reg_id`,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostComent])).
		Limit(1).Find(&reply).Error
	if err != nil {
		encNew.SetTag("PostCommentInquiry --> Find(&reply)").
			SetErrCode(bcnmafiacommon.E001201065, bcnmafiacommon.E001201065Caus, bcnmafiacommon.E001201065Msg).
			SetErr(err)
		return
	}
	// 차단회원의 게시물은 조회 불가
	if strings.Compare(reply.BlkMmbYn, bcnmafiacart.FlagY) == 0 {
		encNew.SetTag("PostCommentInquiry --> Compare(reply.BlkMmbYn, bcnmafiacart.FlagY)").
			SetErrCode(bcnmafiacommon.E001201112, bcnmafiacommon.E001201112Caus, bcnmafiacommon.E001201112Msg).Log()
		return
	}
	return
}

// SscrpPostComentInfoInq : "SSC-03-002	구독 게시물 댓글 정보 조회"
// @Summary :
// @Description :
// @Param SscrpPostComentInfoInqReq body ssc.SscrpPostComentInfoInqReq true "SscrpPostComentInfoInqReq"
func SscrpPostComentInfoInq(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiassc.SscrpPostComentInfoInqReq) (
	reply bmlmafiassc.SscrpPostComentInfoInqReply, yn bool, errCd string, errMsg string) {

	// 개설자, 운영자 확인 및 각종 처리에 필요한 정보 조회
	var (
		myDbmlCart                 dbmlmafiacart.Cart
		myDbmlCartBrd              dbmlmafiacart.CartBrd
		myDbmlMmbNtryCartInfo      dbmlmafiacart.MmbNtryCartInfo
		myDbmlMmbNtryCartAdminInfo dbmlmafiacart.MmbNtryCartAdminInfo
		myDbmlCartMmbGrd           dbmlmafiacart.CartMmbGrd
		myDbmlSscrpPlan            dbmlmafiassc.SscrpPlan
		myDbmlMmbSscrpPlan         dbmlmafiassc.MmbSscrpPlan

		postSscrpPlans     []dbmlmafiassc.PostSscrpPlan
		postSscrpPlanInfos []dbmlmafiassc.SscrpPlan
		cartPost           dbmlmafiacart.CartPost
		postSscrpPlanInfo  bmlmafiacart.PostComentInfoInqReply

		encNew *utility.ErrNCode
		joined bool
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// getCartNEntryV110() 로 가입체크 없이 조회
	getCartNEntryNonAuthCheck(db, pMmbInfo, encNew, pRequest.CartNo,
		&myDbmlCart, &myDbmlMmbNtryCartInfo, &myDbmlMmbNtryCartAdminInfo, &myDbmlCartMmbGrd, &myDbmlSscrpPlan, &myDbmlMmbSscrpPlan)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 나의 플랜이 게시글의 플랜정책과 동일여부 체크 후 컨텐츠 잠김 여부 확인
	joined = checkPostPlanJoinedWithMySscrpPlan(db, pMmbInfo, encNew, &cartPost, &postSscrpPlans, &postSscrpPlanInfos, myDbmlCart.CartRegId, pRequest.BltnNo,
		myDbmlMmbSscrpPlan.SscrpPlanRegId, IsTrueString(myDbmlCartBrd.RlseYn), IsExists(myDbmlMmbNtryCartInfo.CartRegId))
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 비구독자
	if !joined {
		// 공개게시판이 아니면
		if !IsTrueString(myDbmlCartBrd.RlseYn) {
			// 블러처리
		} else {
			// 게시글의 댓글 잠김이면 블러처리
			if IsTrueString(cartPost.SscrpComentInqYn) {
				// 블러처리
			}
		}
	}

	// TODO PostCommentsInquiry 파라미터로 블러 여부 받아서 처리

	// 게시물 조회
	postSscrpPlanInfo = PostCommentInquiry(db, pMmbInfo, pRequest, encNew)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}
	_ = utility.RecastStruct(postSscrpPlanInfo, &reply)

	// 게시물 구독 여부
	reply.PostSscrpYn = bcnmafiacart.FlagN
	// 게시물 구독 플랜들 중
	if len(postSscrpPlanInfos) > 0 {
		for _, v := range postSscrpPlanInfos {
			// 동일하거나 높은 플랜이 있다면 구독 중
			if myDbmlSscrpPlan.SscrpPlanLvl >= v.SscrpPlanLvl {
				reply.PostSscrpYn = bcnmafiacart.FlagY
			}
		}
	}

	return reply, true, "", ""
}
