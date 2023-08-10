package bizmafiaservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiamem "bcapi/com/bizconst/mafia/mem"
	bcnmafiamngcommon "bcapi/com/bizconst/mafiamng/mngcommon"
	bmlmafiacart "bcapi/com/bizmodels/mafia/cart"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	bmlmafiassc "bcapi/com/bizmodels/mafia/ssc"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	dbmlmafiassc "bcapi/database/dbmodels/mafia/ssc"
	"bcapi/lib/utility"
	"bcapi/lib/utility/file"
	"database/sql"
	"errors"
	"fmt"
	"github.com/disintegration/imaging"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"image"
	"net/http"
	"net/url"
	"path"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"time"
)

func init() {
}

var (
	// MapResolWidthNHeight 해상도별 픽셀
	MapResolWidthNHeight = map[bcnmafiacart.ImgResol][2]int{
		bcnmafiacart.ImgResolSize1:    {0, 0},
		bcnmafiacart.ImgResolSize60:   {60, 60},
		bcnmafiacart.ImgResolSize100:  {100, 100},
		bcnmafiacart.ImgResolSize375:  {375, 250},
		bcnmafiacart.ImgResolSize600:  {600, 400},
		bcnmafiacart.ImgResolSize1920: {1920, 300},
	}

	// PostFileImgResolCds 게시물 첨부파일 이미지의 생성해야할 이미지 목록 - 해상도가 동일할 수 있으므로 중복을 피하기 위해 map 으로 구성함
	PostFileImgResolCds = map[bcnmafiacart.ImgResol]string{
		// 모바일 웹, 앱 (함께 사용됨)
		bcnmafiacart.ImgResol(ImgSizeMapV120[bcnmafiamem.CntnDvWeb][bcnmafiacart.PathtailSubscrppostreg][bcnmafiacart.ImgTypeApndAtPostListFile]):   "",
		bcnmafiacart.ImgResol(ImgSizeMapV120[bcnmafiamem.CntnDvWeb][bcnmafiacart.PathtailSubscrppostreg][bcnmafiacart.ImgTypeApndAtPostDetailFile]): "",
		// 웹
		bcnmafiacart.ImgResol(ImgSizeMapV120[bcnmafiamem.CntnDvApp][bcnmafiacart.PathtailSubscrppostreg][bcnmafiacart.ImgTypeApndAtPostListFile]):   "",
		bcnmafiacart.ImgResol(ImgSizeMapV120[bcnmafiamem.CntnDvApp][bcnmafiacart.PathtailSubscrppostreg][bcnmafiacart.ImgTypeApndAtPostDetailFile]): "",
	}
)

// IsValidYNWithEmpty 문자열이 boolean 포맷(Y, N, "") 인지 검사
func IsValidYNWithEmpty(a string) bool {
	return strings.Compare(a, bcnmafiacart.FlagY) == 0 || strings.Compare(a, bcnmafiacart.FlagN) == 0 || strings.Compare(a, bcnmafiamem.Nothing) == 0
}

func IsExists(a string) bool {
	return len(a) > 0
}

func IsTrue(a string) bool {
	return strings.Compare(a, bcnmafiacart.FlagY) == 0
}

func IsSame(a, b interface{}) bool {
	return reflect.DeepEqual(a, b)
}

func IsFalse(a string) bool {
	return strings.Compare(a, bcnmafiacart.FlagN) == 0
}

func IsEmptyString(a string) bool {
	return len(a) < 1
}

// getImgPath4Post 게시물 첨부파일 이미지가 저장될 경로 가져오기
func getImgPath4Post(dir string, pImgResolCd bcnmafiacart.ImgResol, pImgDv bcnmafiacart.ImgDv) (outputPath string) {
	if IsSame(string(pImgDv), string(bcnmafiacart.ImgCommon)) {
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

// makePostImageSet 이미지를 지정된 너비와 높이에 맞게 조정하고 세로로 분할하여 저장합니다.
// 이미지의 너비는 지정된 너비에 맞추며, 비율을 유지한 상태에서 확대 또는 축소합니다.
// 이미지의 높이가 지정된 높이보다 작은 경우는 그대로 저장하고, 큰 경우는 높이를 기준으로 이미지를 분할하여 저장합니다.
//
// 원본 : 사용자가 업로드한 원본 - 상세보기에서 파일을 다운로드시 원본을 받을 수 있음
// 원본(슬라이스)-리사이즈 : 목록, 상세보기시 화면 사이즈에 맞는 사이즈로 리사이즈. 이 때 세로사이즈가 이미지(가 보여지는)영역보다 큰 경우 자동 슬라이스
// 원본(슬라이스)-리사이즈-블러 : 리사이즈 된 이미지의 (비권한자를 위한)블러버전.  이 때 세로사이즈가 이미지(가 보여지는)영역보다 큰 경우 자동 슬라이스
//
// 1. 이미지 파일 검사
// 2. 이미지 다운로드 및 이미지 회전 자동 적용
// 3. 원본 저장
// 4. 이미지 리사이즈 후 이미지 슬라이스가 필요한 경우 슬라이스 후 저장
// 5. 블러 후 이미지 슬라이스가 필요한 경우 슬라이스 후 저장
//
// Parameters:
//
// Returns:
//   - map[string]ImageURLInfo: 입력 이미지 URL을 키로 하고, 해당 이미지에 대한 정보인 ImageURLInfo를 값으로 하는 맵
//   - error: 에러 발생 시에는 해당 에러를 반환
func makePostImageSet(pParam PostImageInfoSet) (imgUrls map[string][]ImageURLInfo, err error, errMsg string) {

	var (
		imgDv         bcnmafiacart.ImgDv
		filename, ext string
		isImage       bool
		size          int64
		img           image.Image
	)

	// 초기화
	imgUrls = make(map[string][]ImageURLInfo)

	// 1. 이미지 파일 검사
	// URL 파싱 파일명 추출
	filename, ext, err = GetLimitFileNameNExtFromUrl(pParam.TargetFullUrl, 40)
	if err != nil {
		return
	}

	// 기본 구분값 : 일반 게시물 - 구독 게시판이 아니라면 이미지유료구분코드가 필요 없음
	imgDv = bcnmafiacart.ImgCommon
	if IsSame(string(pParam.BrdTypes), string(bcnmafiacart.CartBrdTypesSscrp)) {
		// 구독 게시물인 경우
		imgDv = bcnmafiacart.ImgSscrpY
	}

	// 이미지 파일인지 확인
	isImage, err = IsImageURL(pParam.TargetFullUrl)
	if err != nil {
		errMsg = "컨텐츠를 확인하는 중 오류가 발생하였습니다."
		return
	}
	if !isImage {
		errMsg = "입력된 URL이 이미지 파일이 아닙니다."
		err = fmt.Errorf(errMsg+" %s\n", pParam.TargetFullUrl)
		return
	}

	// 2. 요청의 임시디렉토리 파일 이미지 다운로드 및 이미지 회전 자동 적용
	img, size, err = utility.S3GetImgFile(pParam.TargetFullUrl, pParam.TargetBucketName)
	if err != nil {
		errMsg = "이미지를 다운로드하는 중 오류가 발생했습니다."
		fmt.Printf(errMsg+" %v\n", err)
		return
	}

	// ------------ 3. 원본 저장
	outputPath := path.Join(pParam.DestBaseDir, bcnmafiacart.ImgSize1, string(imgDv), filename+ext)
	err = utility.S3SaveImg(pParam.DestBucketName, outputPath, img)
	//err = utility.S3SaveImg(pParam.DestBucketName, pParam.DestFullUrl, img)
	if err != nil {
		errMsg = "이미지 파일을 저장하는 중 오류가 발생했습니다."
		fmt.Printf(errMsg+" %v\n", err)
		return
	}

	// TODO 이미지 가공하는 로직 일단 제거
	if true {
		if IsSame(string(pParam.BrdTypes), string(bcnmafiacart.CartBrdTypesSscrp)) {
			// 구독 게시물인 경우
			imgDv = bcnmafiacart.ImgSscrpY
		}
		imgUrls[pParam.TargetFullUrl] = append(imgUrls[pParam.TargetFullUrl], ImageURLInfo{
			InputURL:   pParam.TargetFullUrl,
			FileSeq:    pParam.FileSeq,
			FileName:   filepath.Join(filename + ext),
			FileSize:   size,
			ImgResolCd: bcnmafiacart.ImgSize1,
			DividedFiles: []DividedFile{
				{
					// 파일경로는 디렉토리까지만 저장하고 구독여부와 파일명으로 조합되어 조회됨
					//PieceFilePath: outputPathOfResized,
					PieceFileUri:  pParam.DestUri,
					PieceFilePath: getImgPath4Post(pParam.DestBaseDir, bcnmafiacart.ImgSize1, imgDv),
					FileSize:      0,
					FileName:      filepath.Join(filename + ext),
					Seq:           0,
				},
			},
		})
		return
	}

	// 4. 이미지 리사이즈 후 이미지 슬라이스가 필요한 경우 슬라이스 후 저장
	// 이미지의 가로 사이즈
	imgWidth := img.Bounds().Dx()
	var (
		baseResolWidth, baseResolHeight                 int
		width                                           int
		ratio                                           float64
		resizedImg, blurredResizedImage, croppedImg     *image.NRGBA
		outputPathOfResized, outputPathOfBluredNResized string
	)
	// 필요한 해상도들 만큼 이미지 생성
	for imgResolCd, _ := range pParam.ResolCds {
		// 4. 이미지 리사이즈 후 이미지 슬라이스가 필요한 경우 슬라이스 후 저장
		baseResolWidth = MapResolWidthNHeight[imgResolCd][0]
		baseResolHeight = MapResolWidthNHeight[imgResolCd][1]

		// 이미지 가로 비율 계산
		ratio = float64(baseResolWidth) / float64(imgWidth)

		// 이미지 가로 사이즈 조정
		width = int(float64(imgWidth) * ratio)

		// 이미지 정비율 확대 또는 축소
		resizedImg = imaging.Resize(img, width, 0, imaging.Lanczos)

		// 리사이즈드 된 이미지의 블러 처리
		blurredResizedImage = imaging.Blur(resizedImg, bcnmafiacart.ImgBlurSigma)

		// 해상도 리사이즈 적용된 이미지의 슬라이스 필요여부에 따른 처리
		// 슬라이스가 불필요할 때
		if resizedImg.Bounds().Dy() <= baseResolHeight {
			// ------------ 리사이즈 이미지 저장
			if IsSame(string(pParam.BrdTypes), string(bcnmafiacart.CartBrdTypesSscrp)) {
				// 구독 게시물인 경우
				imgDv = bcnmafiacart.ImgSscrpY
			}
			outputPathOfResized = getFullUrl(pParam.DestUri, pParam.DestBaseDir, imgResolCd, imgDv, filename, ext)
			err = utility.S3SaveImg(pParam.DestBucketName, outputPathOfResized, resizedImg)
			if err != nil {
				errMsg = "이미지 파일을 저장하는 중 오류가 발생했습니다."
				fmt.Printf(errMsg+" %v\n", err)
				return
			}

			// ------------ 리사이즈+블러 이미지 저장
			if IsSame(string(pParam.BrdTypes), string(bcnmafiacart.CartBrdTypesSscrp)) {
				// 구독 게시물인 경우
				imgDv = bcnmafiacart.ImgSscrpN
			}
			outputPathOfBluredNResized = getFullUrl(pParam.DestUri, pParam.DestBaseDir, imgResolCd, imgDv, filename, ext)
			err = utility.S3SaveImg(pParam.DestBucketName, outputPathOfBluredNResized, blurredResizedImage)
			if err != nil {
				errMsg = "이미지 파일을 저장하는 중 오류가 발생했습니다."
				fmt.Printf(errMsg+" %v\n", err)
				return
			}

			// DB에 저장할 데이터 생성
			// TODO 블러 이미지를 저장하지만, 테이블에는 블러/논블러 구분짓지 않고 하나만 저장됨.
			// 저장된 파일의 Full URL 생성
			imgUrls[pParam.TargetFullUrl] = append(imgUrls[pParam.TargetFullUrl], ImageURLInfo{
				InputURL:   pParam.TargetFullUrl,
				FileSeq:    pParam.FileSeq,
				FileName:   filepath.Join(filename + ext),
				FileSize:   size,
				ImgResolCd: imgResolCd,
				DividedFiles: []DividedFile{
					{
						// 파일경로는 디렉토리까지만 저장하고 구독여부와 파일명으로 조합되어 조회됨
						//PieceFilePath: outputPathOfResized,
						PieceFileUri:  pParam.DestUri,
						PieceFilePath: getImgPath4Post(pParam.DestBaseDir, imgResolCd, imgDv),
						FileSize:      CalculateImageByteSize(resizedImg),
						FileName:      filepath.Join(filename + ext),
						Seq:           0,
					},
				},
				// 데이터베이스 상에는 블러 이미지는 별도로 저장하지 않음. 조회시 블러용 파일을 불러와야 함.
				// 블러드 이미지는 데이터 생성할 필요 없음 - 조합에 의해서 조회될 것이므로..
				//}, ImageURLInfo{
				//	InputURL:   pParam.TargetFullUrl,
				//	FileSeq:    pParam.FileSeq,
				//	FileName:   filepath.Join(filename + ext),
				//	FileSize:   size,
				//	ImgResolCd: imgResolCd,
				//	DividedFiles: []DividedFile{
				//		{
				//			PieceFilePath: outputPathOfBluredNResized,
				//			FileSize:      CalculateImageByteSize(blurredResizedImage),
				//			FileName:      filepath.Join(filename + ext),
				//			Seq:           0,
				//		},
				//	},
			})
		} else {
			// 이미지 세로 사이즈가 height보다 클 경우 height로 이미지를 나누어 저장
			numCrops := (img.Bounds().Dy() + baseResolHeight - 1) / baseResolHeight

			// 리사이즈 이미지의 슬라이스
			var (
				dividedResizedFiles/*, dividedBluredNResizedFiles*/ []DividedFile
				dividedResizedFile, dividedBluredNResizedFile DividedFile
				pieceFilename                                 string
			)

			// 슬라이스 처리
			for i := 0; i < numCrops; i++ {
				// 초기화
				dividedResizedFile.InitDividedFile()
				dividedBluredNResizedFile.InitDividedFile()

				// 이미지 슬라이스
				croppedImg = SliceImage(i, baseResolHeight, width, img.Bounds().Dy(), resizedImg)

				// 저장할 파일 경로
				if IsSame(string(pParam.BrdTypes), string(bcnmafiacart.CartBrdTypesSscrp)) {
					// 구독 게시물인 경우
					imgDv = bcnmafiacart.ImgSscrpY
				}

				// 슬라이스된 조각의 파일명
				pieceFilename = fmt.Sprintf("%s_%d", filename, i)

				// 이미지 저장
				outputPathOfResized = getFullUrl(pParam.DestUri, pParam.DestBaseDir, imgResolCd, imgDv, filename, ext)
				err = utility.S3SaveImg(pParam.DestBucketName, outputPathOfResized, croppedImg)
				if err != nil {
					errMsg = "이미지 파일을 저장하는 중 오류가 발생했습니다."
					fmt.Printf(errMsg+" %v\n", err)
					return
				}

				// 파일경로는 디렉토리까지만 저장하고 구독여부와 파일명으로 조합되어 조회됨
				//dividedResizedFile.PieceFilePath = outputPathOfResized
				dividedResizedFile.PieceFileUri = pParam.DestUri
				dividedResizedFile.PieceFilePath = getImgPath4Post(pParam.DestBaseDir, imgResolCd, imgDv)
				dividedResizedFile.FileName = filepath.Join(pieceFilename + ext)
				dividedResizedFile.FileSize = CalculateImageByteSize(croppedImg)
				dividedResizedFile.Seq = int64(i)
				dividedResizedFiles = append(dividedResizedFiles, dividedResizedFile)
			}

			// 리사이즈+블러 이미지의 슬라이스
			for i := 0; i < numCrops; i++ {
				croppedImg = SliceImage(i, baseResolHeight, width, img.Bounds().Dy(), blurredResizedImage)

				// 저장할 파일 경로
				if IsSame(string(pParam.BrdTypes), string(bcnmafiacart.CartBrdTypesSscrp)) {
					// 구독 게시물인 경우
					imgDv = bcnmafiacart.ImgSscrpN
				}
				pieceFilename = fmt.Sprintf("%s_%d", filename, i)

				// 이미지 저장
				outputPathOfBluredNResized = getFullUrl(pParam.DestUri, pParam.DestBaseDir, imgResolCd, imgDv, filename, ext)
				err = utility.S3SaveImg(pParam.DestBucketName, outputPathOfBluredNResized, croppedImg)
				if err != nil {
					errMsg = "이미지 파일을 저장하는 중 오류가 발생했습니다."
					fmt.Printf(errMsg+" %v\n", err)
					return
				}

				// 데이터베이스 상에는 블러 이미지는 별도로 저장하지 않음. 조회시 블러용 파일을 불러와야 함.
				////저장된 파일의 Full URL 생성
				//dividedBluredNResizedFile.PieceFilePath = outputPathOfBluredNResized
				//dividedBluredNResizedFile.FileName = filepath.Join(pieceFilename + ext)
				//dividedBluredNResizedFile.FileSize = CalculateImageByteSize(croppedImg)
				//dividedBluredNResizedFile.Seq = int64(i)
				//dividedBluredNResizedFiles = append(dividedBluredNResizedFiles, dividedBluredNResizedFile)
			}

			// DB에 저장할 데이터 생성
			// TODO 블러 이미지를 저장하지만, 테이블에는 블러/논블러 구분짓지 않고 하나만 저장됨.
			imgUrls[pParam.TargetFullUrl] = append(imgUrls[pParam.TargetFullUrl], ImageURLInfo{
				InputURL:     pParam.TargetFullUrl,
				FileSeq:      pParam.FileSeq,
				FileName:     filepath.Join(filename + ext),
				FileSize:     size,
				ImgResolCd:   imgResolCd,
				DividedFiles: dividedResizedFiles,
				// 데이터베이스 상에는 블러 이미지는 별도로 저장하지 않음. 조회시 블러용 파일을 불러와야 함.
				//}, ImageURLInfo{
				//	InputURL:     pParam.TargetFullUrl,
				//	FileSeq:      pParam.FileSeq,
				//	FileName:     filepath.Join(filename + ext),
				//	FileSize:     size,
				//	ImgResolCd:   imgResolCd,
				//	DividedFiles: dividedBluredNResizedFiles,
			})
		}
	}

	return imgUrls, nil, ""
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

// GetFileNameNExtFromUrl URL 의 파일명 가져오기
func GetFileNameNExtFromUrl(fullUrl string) (filename, ext string, err error) {
	var u *url.URL
	u, err = url.Parse(fullUrl)
	if err != nil {
		return
	}

	// 파일명 추출
	filename = filepath.Base(u.Path)
	ext = filepath.Ext(filename)
	filename = filename[:strings.LastIndex(filename, ext)]
	//filename = strings.TrimSuffix(filename, ext)

	return
}

// GetLimitFileNameNExtFromUrl URL 의 파일명을 제한된 크기에 맞춰 가져오기
func GetLimitFileNameNExtFromUrl(fullUrl string, filenameLimit int) (filename, ext string, err error) {
	var u *url.URL
	u, err = url.Parse(fullUrl)
	if err != nil {
		return
	}

	// 파일명 추출
	filename = filepath.Base(u.Path)
	// 파일명 길이 조정
	ext = filepath.Ext(filename)
	filename = filename[:strings.LastIndex(filename, ext)]
	// 파일명 길이 제한
	filename = utility.InsertCharAfterMax(filename, filenameLimit, "~")
	//filename = strings.TrimSuffix(filename, ext)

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

// IsThatBoard 올바른 게시판 기능 API 사용인지 확인. pBrdTypCd == pMyBrdType 인지 확인하고 오류 메시지 반환
func IsThatBoard(pBrdTypCd bcnmafiacart.BrdTypes, pMyBrdType string, encNew *utility.ErrNCode) {
	// 일반, 스토리는 같은 것으로 간주
	if IsSame(string(pBrdTypCd), string(bcnmafiacart.CartBrdTypesStory)) {
		pBrdTypCd = bcnmafiacart.CartBrdTypesNormal
	}
	if IsSame(string(pMyBrdType), string(bcnmafiacart.CartBrdTypesStory)) {
		pMyBrdType = string(bcnmafiacart.CartBrdTypesNormal)
	}
	// 호출된 API의 게시판 종류(pBrdTypCd)가 요청의 게시물이 속한 게시판 종류와 다를 때 오류 처리
	if !IsSame(string(pBrdTypCd), pMyBrdType) {
		encNew.SetTag("SscrpPostMvg --> Compare(string(pBrdTypCd), pMyBrdType)")
		switch pBrdTypCd {
		case bcnmafiacart.CartBrdTypesNoticemttrs:
			// 게시판 종류 확인
			encNew.SetErrCode(bcnmafiacommon.E001201163, bcnmafiacommon.E001201163Caus, bcnmafiacommon.E001201163Msg).
				Logs(pBrdTypCd, pMyBrdType)
		case bcnmafiacart.CartBrdTypesNormal, bcnmafiacart.CartBrdTypesStory:
			// 게시판 종류 확인
			encNew.SetErrCode(bcnmafiacommon.E001201162, bcnmafiacommon.E001201162Caus, bcnmafiacommon.E001201162Msg).
				Logs(pBrdTypCd, pMyBrdType)
		case bcnmafiacart.CartBrdTypesSscrp:
			// 구독 게시판 확인
			encNew.SetErrCode(bcnmafiacommon.E001701107, bcnmafiacommon.E001701107Caus, bcnmafiacommon.E001701107Msg).
				Logs(pBrdTypCd, pMyBrdType)
		default:
			// 기타 한줄응원은 올바르지 않은 요청임.
			encNew.SetErrCode(bcnmafiacommon.E001201998, bcnmafiacommon.E001201998Caus, bcnmafiacommon.E001201998Msg).
				Logs(pBrdTypCd, pMyBrdType)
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
			ErrorLogs(err)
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
			utility.RecastStruct(v, &cartPost)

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
			encNew = encNew.SetTag("checkSscrpContentLock --> ").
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

	utility.RecastStruct(cartNEntryV110, &pCart)
	utility.RecastStruct(cartNEntryV110, &pMmbNtryCartInfo)
	utility.RecastStruct(cartNEntryV110, &pMmbNtryCartAdminInfo)
	utility.RecastStruct(cartNEntryV110, &pCartMmbGrd)
	utility.RecastStruct(cartNEntryV110, &pSscrpPlan)
	utility.RecastStruct(cartNEntryV110, &pMmbSscrpPlan)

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

	utility.RecastStruct(cartNEntryV110, &pCart)
	utility.RecastStruct(cartNEntryV110, &pMmbNtryCartInfo)
	utility.RecastStruct(cartNEntryV110, &pMmbNtryCartAdminInfo)
	utility.RecastStruct(cartNEntryV110, &pCartMmbGrd)
	utility.RecastStruct(cartNEntryV110, &pSscrpPlan)
	utility.RecastStruct(cartNEntryV110, &pMmbSscrpPlan)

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
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrdNEntryNAdmnInfoNGrd4Admin --> getCartNBrdNEntryNAdmnInfo()", enc.Error())
		enc.SetStack("getCartNBrdNEntryNAdmnInfoNGrd4Admin --> getCartNBrdNEntryNAdmnInfo()")
		return
	}

	// 구독게시판 여부 확인
	if strings.Compare(cartNBrdNEntyV110.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp) != 0 {
		enc = enc.SetTag("SscrpBrdChg --> Compare(cartNBrdNEntyV110.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp)").
			SetErrCode(bcnmafiacommon.E001701013, bcnmafiacommon.E001701013Caus, bcnmafiacommon.E001701013Msg).
			Logs("myDbmlCartBrd.BrdTypCd : " + cartNBrdNEntyV110.BrdTypCd)
		return
	}

	utility.RecastStruct(cartNBrdNEntyV110, &pCart)
	utility.RecastStruct(cartNBrdNEntyV110, &pMmbNtryCartInfo)
	utility.RecastStruct(cartNBrdNEntyV110, &pCartBrd)
	utility.RecastStruct(cartNBrdNEntyV110, &pMmbNtryCartAdminInfo)
	utility.RecastStruct(cartNBrdNEntyV110, &pCartMmbGrd)
	utility.RecastStruct(cartNBrdNEntyV110, &pCartBrdAuthInfo)
	utility.RecastStruct(cartNBrdNEntyV110, &pSscrpPlan)
	utility.RecastStruct(cartNBrdNEntyV110, &pMmbSscrpPlan)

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

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEntyV110, enc = getCartNBrdNEntryV110(db, pMmbInfo, pCartNo, pCartBrdNo)
	utility.EncConverter(enc, encNew)
	if encNew.ErrCode() != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrdNEntryNonCheckAuth --> getCartNBrdNEntryV110()", enc.Error())
		enc.SetStack("getCartNBrdNEntryNonCheckAuth --> getCartNBrdNEntryV110()")
		return
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrdNEntryNonCheckAuth --> cartNBrdNEntyV110", cartNBrdNEntyV110)

	utility.RecastStruct(cartNBrdNEntyV110, &pCart)
	utility.RecastStruct(cartNBrdNEntyV110, &pMmbNtryCartInfo)
	utility.RecastStruct(cartNBrdNEntyV110, &pCartBrd)
	utility.RecastStruct(cartNBrdNEntyV110, &pMmbNtryCartAdminInfo)
	utility.RecastStruct(cartNBrdNEntyV110, &pCartMmbGrd)
	utility.RecastStruct(cartNBrdNEntyV110, &pCartBrdAuthInfo)
	utility.RecastStruct(cartNBrdNEntyV110, &pSscrpPlan)
	utility.RecastStruct(cartNBrdNEntyV110, &pMmbSscrpPlan)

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

	//-- 카르텔 가입여부와 참여중 여부를 확인 및 게시판 권한 확인
	cartNBrdNEntyV110, enc = getCartNBrdNEntryAfterCheckPostAuthV110(db, pMmbInfo, pCartNo, pCartBrdNo, pAction)
	utility.EncConverter(enc, encNew)
	if encNew.ErrCode() != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrdNEntryCheckPostAuth --> getCartNBrdNEntryAfterCheckPostAuthV110()", enc.Error())
		enc.SetStack("getCartNBrdNEntryNonCheckAuth --> getCartNBrdNEntryV110()")
		return
	}
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "getCartNBrdNEntryCheckPostAuth --> cartNBrdNEntyV110", cartNBrdNEntyV110)

	utility.RecastStruct(cartNBrdNEntyV110, &pCart)
	utility.RecastStruct(cartNBrdNEntyV110, &pMmbNtryCartInfo)
	utility.RecastStruct(cartNBrdNEntyV110, &pCartBrd)
	utility.RecastStruct(cartNBrdNEntyV110, &pMmbNtryCartAdminInfo)
	utility.RecastStruct(cartNBrdNEntyV110, &pCartMmbGrd)
	utility.RecastStruct(cartNBrdNEntyV110, &pCartBrdAuthInfo)
	utility.RecastStruct(cartNBrdNEntyV110, &pSscrpPlan)
	utility.RecastStruct(cartNBrdNEntyV110, &pMmbSscrpPlan)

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
		if IsFalse(pCartBrdAuthInfo.AdmnAuthYn) {
			enc = enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110", bcnmafiacommon.E001201019, bcnmafiacommon.E001201019Caus, bcnmafiacommon.E001201019Msg, nil)
			return
		}
	case bcnmafiacart.AuthTyReg:
		if len(pCartBrdAuthInfo.Reg) < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110", bcnmafiacommon.E001201064, bcnmafiacommon.E001201064Caus, bcnmafiacommon.E001201064Msg, nil)
			return
		}
		if IsFalse(pCartBrdAuthInfo.Reg) {
			enc = enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110", bcnmafiacommon.E001201020, bcnmafiacommon.E001201020Caus, bcnmafiacommon.E001201020Msg, nil)
			return
		}
	case bcnmafiacart.AuthTyInq:
		if len(pCartBrdAuthInfo.Inq) < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110", bcnmafiacommon.E001201064, bcnmafiacommon.E001201064Caus, bcnmafiacommon.E001201064Msg, nil)
			return
		}
		if IsFalse(pCartBrdAuthInfo.Inq) {
			enc = enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110", bcnmafiacommon.E001201021, bcnmafiacommon.E001201021Caus, bcnmafiacommon.E001201021Msg, nil)
			return
		}
	case bcnmafiacart.AuthTyChg:
		if len(pCartBrdAuthInfo.Chg) < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110", bcnmafiacommon.E001201064, bcnmafiacommon.E001201064Caus, bcnmafiacommon.E001201064Msg, nil)
			return
		}
		if IsFalse(pCartBrdAuthInfo.Chg) {
			enc = enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110", bcnmafiacommon.E001201022, bcnmafiacommon.E001201022Caus, bcnmafiacommon.E001201022Msg, nil)
			return
		}
	case bcnmafiacart.AuthTyDel:
		// 관리자 권한이 우선시 되므로 관리 권한이 있다면 등급권한 무시됨. 그러므로 관리자 권한이 있다면 에러 없이 반환되며, 관리자 권한이 없다면 등급 권한을 체크함.
		if IsTrue(pCartBrdAuthInfo.AdmnAuthYn) {
			if len(pCartBrdAuthInfo.Del) < 1 {
				enc = enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110", bcnmafiacommon.E001201064, bcnmafiacommon.E001201064Caus, bcnmafiacommon.E001201064Msg, nil)
				return
			}
			if IsFalse(pCartBrdAuthInfo.Del) {
				enc = enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110", bcnmafiacommon.E001201023, bcnmafiacommon.E001201023Caus, bcnmafiacommon.E001201023Msg, nil)
				return
			}
		}
	case bcnmafiacart.AuthTyMvg:
		if len(pCartBrdAuthInfo.Mvg) < 1 {
			enc = enc.NewTxSuccess(pMmbInfo, "getCartNBrdNEntryAfterCheckPostAuthV110", bcnmafiacommon.E001201064, bcnmafiacommon.E001201064Caus, bcnmafiacommon.E001201064Msg, nil)
			return
		}
		if IsFalse(pCartBrdAuthInfo.Mvg) {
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
			ErrorLogs(err)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("SscrpBrdReg --> Find(&cartBaseBrd)").
			SetErrCode(bcnmafiacommon.E001701002, bcnmafiacommon.E001701002Caus, bcnmafiacommon.E001701002Msg).
			Log()
		return reply, false, encNew.Code(), encNew.Msg()
	}
	crdValid = nil
	encNew.Logging("SscrpBrdReg --> Find(&cartBaseBrd)", cartBaseBrd)

	// 카르텔의 게시판 마지막 번호
	err = db.Select(`cb.srt_seq`).
		// 카르텔 : 카르텔 번호, 카르텔 사용중
		Table(`(select * from cart where cart_no = ? and cart_st_cd = ?) c`, pRequest.CartNo, bcnmafiamngcommon.CartUsing).
		// 카르텔 게시판 : 게시판 사용중
		Joins(`inner join (select * from cart_brd where brd_st_cd = ?) cb on cb.cart_reg_id = c.cart_reg_id`, bcnmafiamngcommon.CartBrdUsing).
		// 정렬순서가 가장 큰 것만 조회
		Order(`cb.srt_seq desc`).Limit(1).Find(&brdCount).Error
	if err != nil {
		encNew.SetTag("SscrpBrdReg --> Find(&brdCount)").
			SetErrCode(bcnmafiacommon.E001701003, bcnmafiacommon.E001701003Caus, bcnmafiacommon.E001701003Msg).
			ErrorLogs(err)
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
			ErrorLogs(err)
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
			ErrorLogs(err)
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
				ErrorLogs(err)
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
			encNew.SetTag("Commit").
				SetErrCode(bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg).
				Logs(txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		encNew.SetTag("tx.Error").
			SetErrCode(bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg).
			ErrorLogs(err)
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 게시판 정보
	cartBrd.CartBrdRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdCarBrd, bcnmafiacart.SuffixRegIdCarBrd) //카르텔게시판등록ID
	cartBrd.CartRegId = myDbmlCart.CartRegId                                                                 //카르텔등록ID
	cartBrd.BrdTypCd = bcnmafiacart.CartBrdTypeSscrp                                                         //게시판유형코드
	cartBrd.BrdNm = pRequest.BrdNm                                                                           //게시판명
	cartBrd.BrdNo = utility.MakeBizNumber(bcnmafiacart.PrefixString, bcnmafiacart.SuffixNumber)              //게시판번호
	cartBrd.BrdStCd = bcnmafiacart.CartBrdUsing                                                              //게시판상태코드
	cartBrd.ApndImgFileCnt = cartBaseBrd.ApndImgFileCnt                                                      //첨부이미지파일수
	cartBrd.ApndVideoFileCnt = cartBaseBrd.ApndVideoFileCnt                                                  //첨부동영상파일수
	cartBrd.SrtSeq = brdCount + 1                                                                            //정렬순서 - 해당 카르텔 게시판의 수를 1만큼 증가시켜 등록함
	cartBrd.RlseYn = pRequest.BrdRlseYn                                                                      //공개여부
	cartBrd.AutoRegYn = bcnmafiacart.FlagN                                                                   // 자동등록여부
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SscrpBrdReg --> Create(&cartBrd)", cartBrd)

	// 카르텔 보드 생성
	crdValid = tx.Create(&cartBrd)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("SscrpBrdReg --> Create(&cartBrd)").
			SetErrCode(bcnmafiacommon.E001701007, bcnmafiacommon.E001701007Caus, bcnmafiacommon.E001701007Msg).
			ErrorLogs(err)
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
			ErrorLogs(err)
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
			Logs(cartBrdAuthInfos).
			ErrorLogs(err)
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
			utility.RecastStruct(w, &cartSscrpPlan)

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
				Logs(cartSscrpPlans).
				ErrorLogs(err)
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
			Logs(cartBrdAdminGrdAuthInfo).
			ErrorLogs(err)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("SscrpBrdChg --> Find(&cartBrdAdminGrdAuthInfo)").
			SetErrCode(bcnmafiacommon.E001701016, bcnmafiacommon.E001701016Caus, bcnmafiacommon.E001701016Msg).
			Logs(cartBrdAdminGrdAuthInfo)
		return reply, false, encNew.Code(), encNew.Msg()
	}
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
			encNew.SetTag("Commit").
				SetErrCode(bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg).
				Logs(txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		encNew.SetTag("tx.Error").
			SetErrCode(bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg).
			ErrorLogs(err)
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
				Logs(myDbmlCartBrd).
				ErrorLogs(err)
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
		cartBrdAdminGrdAuthInfo.Reg = pRequest.AdminSscrpBrdMgntAuthYn            //등록
		cartBrdAdminGrdAuthInfo.Inq = bcnmafiacart.FlagY                          //조회
		cartBrdAdminGrdAuthInfo.Chg = pRequest.AdminSscrpBrdMgntAuthYn            //수정
		cartBrdAdminGrdAuthInfo.Del = pRequest.AdminSscrpBrdMgntAuthYn            //삭제
		cartBrdAdminGrdAuthInfo.Mvg = pRequest.AdminSscrpBrdMgntAuthYn            //이동
		cartBrdAdminGrdAuthInfo.AdmnAuthYn = pRequest.AdminSscrpBrdMgntAuthYn     //관리자권한여부
		cartBrdAdminGrdAuthInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true} //관리자권한여부
		cartBrdAdminGrdAuthInfo.Modifr = pMmbInfo.MmbRegId                        //관리자권한여부
		crdValid = tx.Updates(&cartBrdAdminGrdAuthInfo)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("SscrpBrdChg --> Updates(&cartBrdAdminGrdAuthInfo)").
				SetErrCode(bcnmafiacommon.E001701020, bcnmafiacommon.E001701020Caus, bcnmafiacommon.E001701020Msg).
				Logs(cartBrdAdminGrdAuthInfo).
				ErrorLogs(err)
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
			Logs(myDbmlCartBrd).
			ErrorLogs(err)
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
			Logs(myDbmlCartBrd).
			ErrorLogs(err)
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
func PostFilesInquiry(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, encNew *utility.ErrNCode, pRequest bmlmafiacart.PostInfoInqReq, pCartPostRegId string, imgSizeMap bcnmafiacart.ImgApply) (
	postFiles []bmlmafiacart.PostFileForPostInfoInqV120) {
	var (
		postApndFiles   []bmlmafiacart.PostApndFilesForPostInfoInq
		postApndFilePat bmlmafiacart.PostApndFilePatListForPostInfoInq

		crdValid *gorm.DB
		err      error
	)

	// 구독게시물인 경우는 pf.file_logic_path 값이 없음.
	// 이 때,'SSC-02-006	구독 게시물 첨부파일 다운로드 - 파일 스트림' API 통해서 요청정보에 pf.file_nm 포함하여 요청하면 파일을 다운로드 할 수 있음
	// 구독게시물은 pf.file_nm 값만 채워짐
	// 비구독게시물은 pf.file_logic_path 값만 채워짐 - 경로+파일명까지 포함되어 있음.
	crdValid = db.Select(`pf.apnd_file_dv_cd                                                         					PostApndFileDvCd
							 , pft.img_resol_cd                                                              					PostApndFileImgResolCd
							 , if(isnull(psp.sscrp_plan_reg_id), '', if(psp.sscrp_plan_reg_id = msp.sscrp_plan_reg_id, ? , ?)) 	PostApndFileImgPyDvCd
							 , pf.reg_seq                                                                    					PostApndFileIdx
							 , count(pft.img_thumn_seq) over (partition by pf.reg_seq)                      					PostApndFilePatCnt
							, pf.file_logic_path PostApndFileOrgUrl
							 , pft.img_thumn_seq                                                             					ApndFilePatIdx
							 , if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), pf.file_logic_path,'') 							ApndFileUrl
							 , if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), pf.file_nm, '') 									ApndFileNm
							 , row_number() over (partition by pft.img_thumn_seq order by pft.img_thumn_seq) 					ApndFilePatSeq
							`, bcnmafiacart.ImgSscrpY, bcnmafiacart.ImgSscrpN).
		Table(`(select * from post_file where cart_post_reg_id = ?) pf`, pCartPostRegId).
		// 게시물 상태 게시중
		Joins(`inner join (select * from cart_post where cart_post_reg_id = ? and post_st_cd = ? and file_apnd_yn = ? and file_tot_cnt > 0) cp
					on cp.cart_post_reg_id = pf.cart_post_reg_id`, pCartPostRegId, bcnmafiacart.CartPosting, bcnmafiacart.FlagY).
		// 게시자 회원 정보
		Joins(`inner join (select * from mmb_info) mmb_info
					on mmb_info.mmb_reg_id = cp.mmb_reg_id`).
		// 차단자
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mmb_blk
         			on mmb_blk.blk_mmb_reg_id = mmb_info.mmb_reg_id`, pMmbInfo.MmbRegId).
		// 게시물의 플랜
		Joins(`left join (select * from post_sscrp_plan where cart_post_reg_id = (select cart_post_reg_id from cart_post where bltn_no = ?)) psp
					 			on psp.cart_post_reg_id = cp.cart_post_reg_id`, pRequest.BltnNo).
		// 회원구독플랜
		Joins(`left join (select * from mmb_sscrp_plan where mmb_reg_id = ?) msp
    							on msp.sscrp_plan_reg_id = psp.sscrp_plan_reg_id`, pMmbInfo.MmbRegId).
		// 썸네일 : 해당하는 해상도만 조회
		Joins(`left join (select * from post_file_thumn where cart_post_reg_id = ? and img_resol_cd = ?) pft
                   on pft.cart_post_reg_id = pf.cart_post_reg_id
                       and pf.reg_seq = pft.reg_seq`, pCartPostRegId, imgSizeMap).
		Order(`pf.reg_seq desc, pft.img_thumn_seq desc`)
	err = crdValid.Find(&postApndFiles).Error
	if err != nil {
		encNew.SetTag("InqPostInfo --> Find(&postApndFiles)").
			SetErrCode(bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg).ErrorLogs(err)
		return
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("InqPostInfo --> Find(&postApndFiles)").
			SetErrCode(bcnmafiacommon.E001201165, bcnmafiacommon.E001201165Caus, bcnmafiacommon.E001201165Msg).
			Logs("첨부파일 유무가 yes 이지만, 조회되지 않음").ErrorLogs(err)
		// 초기화하여 응답
		postFiles = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
		return
	}
	crdValid = nil

	// 첨부파일 순번 역순 조회되었기 때문에 첫번째의 순번이 곧 첨부파일 총 개수가 됨. 순번은 0부터 시작이므로 개수로는 1을 더해줘야 함.
	postFiles = make([]bmlmafiacart.PostFileForPostInfoInqV120, postApndFiles[0].PostApndFileIdx+1)

	var postFileIdx int
	for _, v := range postApndFiles {
		// 마지막 파일부터 처리
		postFileIdx = int(v.PostApndFileIdx)

		// 마지막 슬라이스부터 처리하는데 초기화 - 인덱스가 0부터기 때문에 1 더함
		if v.ApndFilePatIdx == 0 {
			// 게시물 파일 정보 응답에 저장
			utility.RecastStruct(v, &postFiles[postFileIdx])
			// 첨부파일 슬라이스 초기화
			postFiles[postFileIdx].PostApndFilePatList = make([]bmlmafiacart.PostApndFilePatListForPostInfoInq, v.PostApndFilePatCnt)
		}

		utility.RecastStruct(v, &postApndFilePat)
		if v.PostApndFilePatCnt > 0 {
			postFiles[postFileIdx].PostApndFilePatList[v.ApndFilePatIdx] = postApndFilePat
		}

		//// 배열 초기화
		//if len(postFiles[idx].PostApndFilePatList) < 1 {
		//	// 게시물 파일 정보 응답에 저장
		//	utility.RecastStruct(v, &postFiles[idx])
		//	// 첨부파일 슬라이스 초기화
		//	postFiles[idx].PostApndFilePatList = make([]bmlmafiacart.PostApndFilePatListForPostInfoInq, v.PostApndFilePatCnt)
		//}
		//for _, w := range postFiles {
		//	// 데이터베이스에서 조회한 첨부파일 목록을 반환할 첨부파일에 캐스트
		//	if IsSame(v.PostApndFileIdx, w.PostApndFileIdx) {
		//		utility.RecastStruct(v, &postApndFilePat)
		//		postFiles[idx].PostApndFilePatList = append(postFiles[v.ApndFilePatIdx].PostApndFilePatList, postApndFilePat)
		//	}
		//}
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

		votInfo bmlmafiacart.VotInfoForPostInfoInq

		postComent dbmlmafiacart.PostComent

		srvrTime, votEndDtm time.Time
		enc                 *utility.ErrNCode
		err                 error
		crdValid            *gorm.DB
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

	// 호출하는 API 의 게시판종류와 요청정보의 게시판 종류가 일치하지 않는 경우 오류
	switch pBrdTypCd {
	case bcnmafiacart.CartBrdTypeSscrp:
		// 구독 게시판 확인
		if !IsSame(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp) {
			encNew.SetTag("SscrpPostMvg --> Find(&brdTyp)").
				SetErrCode(bcnmafiacommon.E001701107, bcnmafiacommon.E001701107Caus, bcnmafiacommon.E001701107Msg).
				Logs(myDbmlCartBrd.BrdTypCd)
			return
		}
	case bcnmafiacart.CartBrdTypeNormal, bcnmafiacart.CartBrdTypeStory:
		// 일반/스토리 게시판 확인
		if !IsSame(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeNormal) &&
			!IsSame(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeStory) {
			encNew.SetTag("SscrpPostMvg --> Find(&brdTyp)").
				SetErrCode(bcnmafiacommon.E001201162, bcnmafiacommon.E001201162Caus, bcnmafiacommon.E001201162Msg).
				Logs(myDbmlCartBrd.BrdTypCd)
			return
		}
	case bcnmafiacart.CartBrdTypeNoticemttrs:
		// 공지사항 게시판 확인
		if !IsSame(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeNoticemttrs) {
			encNew.SetTag("SscrpPostMvg --> Find(&brdTyp)").
				SetErrCode(bcnmafiacommon.E001201163, bcnmafiacommon.E001201163Caus, bcnmafiacommon.E001201163Msg).
				Logs(myDbmlCartBrd.BrdTypCd)
			return
		}
	}

	// 비공개 게시판인 경우
	if IsFalse(myDbmlCartBrd.RlseYn) {
		// 카르텔 맴버가 아니라면
		if !getJoinedYNCart(myDbmlMmbNtryCartInfo.CartNtryStCd) {
			// 비공개 게시판은 맴버만 볼 수 있으므로 오류
			encNew.SetTag("SscrpPostInfoInq --> RlseYn").
				SetErrCode(bcnmafiacommon.E001201119, bcnmafiacommon.E001201119Caus, bcnmafiacommon.E001201119Msg).
				Logs(myDbmlMmbNtryCartInfo).
				Logs(myDbmlCartBrd).
				ErrorLogs(err)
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
		Select(`cart_post.cart_post_reg_id											CartPostRegId
						, cart_post.post_st_cd 												CartPostStCd
						, cart_brd.brd_no 													BrdNo
						, cart_brd.brd_typ_cd 												BrdTypCd
						, cart_post.bltn_no 												BltnNo
						, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), cart_post.ctt, '')	PostCtt
						, mmb_info.mmb_no 													PostMmbNo
						, mmb_info.mmb_st_cd 												PostMmbStCd
						, mmb_prof_img.file_logic_path 										PostMmbProfNftCrdImgUrl
						, mmb_info.nick 													PostMmbNick
						, cart_post.regdt													PostRegdt
						, cart_post.file_apnd_yn 											FileApndYn
						, cart_post.vot_yn 													VotYn
						, if(cart_post.vot_yn = ?, ?, ifnull(mpv.mmb_vot_st_cd, ?))								MmbVotStCd
						, if(cart_post.vot_yn = ?, ?, ifnull(ccimvsc.com_cd_nm, ?))								MmbVotStNm
						, if(date_format(pv.vot_enddt, '%Y-%m-%d %H:%i:%S') < date_format(now(), '%Y-%m-%d %H:%i:%S'), ?, pv.vot_st_cd)				VotStCd
						, if(date_format(pv.vot_enddt, '%Y-%m-%d %H:%i:%S') < date_format(now(), '%Y-%m-%d %H:%i:%S'), ?, ccivsc.com_cd_nm)			VotStNm
						, cart_post.file_tot_cnt 											FileTotCnt
						, cart_post.coment_tot_cnt 											ComentTotCnt
						, cart_post.coment_wrtg_yn 											ComentWrtgYn
						, cart_post.sscrp_post_inq_yn 										BdyRlseYn
						, cart_post.sscrp_coment_inq_yn 									ComentRlseYn
						, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), ?, ?) 				BlkMmbYn
						`,
			// 회원투표상태코드 : 투표전
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYet,
			bcnmafiacart.FlagN, "", bcnmafiacart.MmbVotStNotYetNm,
			// 투표상태 : 종료
			bcnmafiacart.VotEnded, bcnmafiacart.VotEndedNm,
			// 차단회원
			bcnmafiacart.FlagN, bcnmafiacart.FlagY,
		).
		Table(`(select * from cart_post where bltn_no = ?) cart_post`, pRequest.BltnNo).
		// 게시판 상태 : 사용중, 공개/비공개 확인
		// TODO 공개 비공개 여부에서 오류가 있을 수 있음. 확인 필요.
		Joins(`inner join (select * from cart_brd where brd_no = ? and brd_st_cd = ? and rlse_yn like ?) cart_brd
					on cart_brd.cart_brd_reg_id = cart_post.cart_brd_reg_id`,
			pRequest.BrdNo, bcnmafiacart.CartBrdUsing, utility.GetLikeSearchSrchw(myDbmlCartBrd.RlseYn, "")).
		// 카르텔 상태 운영중
		Joins(`inner join (select * from cart where cart_no = ? and cart_st_cd = ?) cart
					on cart.cart_reg_id = cart_brd.cart_reg_id`, pRequest.CartNo, bcnmafiacart.CartUsing).
		// 게시물 투표 : vot_st_cd 로 판단하여야 하지만, 현재로써는 완료상태로 바꿔주는 트리거가 없어 완료상태가 안되기 때문에 종료일로 판단
		Joins(`left join (select * from post_vot) pv
					on pv.cart_post_reg_id = cart_post.cart_post_reg_id`).
		// 회원의 게시물 투표 : 투표함
		Joins(`left join (select * from mmb_post_vot where cart_reg_id = ? and mmb_reg_id = ? and mmb_vot_st_cd = ?) mpv
					on mpv.cart_reg_id = cart.cart_reg_id
					and mpv.post_vot_reg_id = pv.post_vot_reg_id`, myDbmlCart.CartRegId, pMmbInfo.MmbRegId, bcnmafiacart.MmbVotStVoted).
		// 회원 투표 상태
		Joins(`left join com_cd_info ccimvsc
          			on mpv.mmb_vot_st_cd = ccimvsc.com_cd`).
		// 투표 상태
		Joins(`left join com_cd_info ccivsc
          			on pv.vot_st_cd = ccivsc.com_cd`).
		// 회원의 상태는 필터링 하지 않음
		Joins(`inner join mmb_info
					on mmb_info.mmb_reg_id = cart_post.mmb_reg_id`).
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mmb_blk
         			on mmb_blk.blk_mmb_reg_id = mmb_info.mmb_reg_id`, pMmbInfo.MmbRegId).
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mmb_prof_img
                		on mmb_prof_img.mmb_reg_id = mmb_info.mmb_reg_id`,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostList])).
		Joins(`left join post_vot
					on post_vot.cart_post_reg_id = cart_post.cart_post_reg_id`)
	// 공개가 아닌 경우 권한 체크
	if IsFalse(myDbmlCartBrd.RlseYn) {
		// 요청자의 카르텔 가입상태 참여중
		crdValid = crdValid.Joins(`inner join (select * from mmb_ntry_cart_info where mmb_reg_id = ? and cart_ntry_st_cd = ?) mnci
					on mnci.cart_reg_id = cart.cart_reg_id`, pMmbInfo.MmbRegId, bcnmafiacart.CartNtryStJoined).
			// 요청자의 게시판 읽기 권한
			Joins(`inner join (select * from cart_brd_auth_info where inq = ?) cbai
					on cbai.cart_brd_reg_id = cart_brd.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY)
		// 구독 게시판인 경우 구독 확인
		if IsSame(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp) {
			// 게시물 구독 플랜 : 게시물 번호
			crdValid = crdValid.Joins(`inner join (select * from post_sscrp_plan where cart_post_reg_id = (select cart_post_reg_id from cart_post where bltn_no = ?)) psp
					 			on psp.cart_post_reg_id = cart_post.cart_post_reg_id`, pRequest.BltnNo).
				// 구독 플랜
				Joins(`inner join (select * from sscrp_plan where sscrp_plan_st_cd = ? and cart_reg_id = ?) sp
								on sp.cart_reg_id = cart.cart_reg_id
									and sp.sscrp_plan_reg_id = psp.sscrp_plan_reg_id`, bcnmafiacart.SscrpPlanStSale, myDbmlCart.CartRegId).
				// 회원구독플랜
				Joins(`inner join (select * from mmb_sscrp_plan where mmb_reg_id = ?) msp
    							on msp.sscrp_plan_reg_id = psp.sscrp_plan_reg_id
									and msp.mmb_reg_id = mnci.mmb_reg_id`, pMmbInfo.MmbRegId)
		}
	}
	err = crdValid.Find(&post).Error
	if err != nil {
		encNew.SetTag("InqPostInfo --> Find(&postInfo)").
			SetErrCode(bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg).ErrorLogs(err)
		return
	}
	// 게시물이 조회가 안되었다면 플랜 또는 권한이 없음
	if crdValid.RowsAffected < 1 {
		// 구독게시판인지 여부 확인 후 구독플랜 구매유도
		if IsSame(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp) &&
			IsFalse(myDbmlCartBrd.RlseYn) {
			encNew.SetTag("InqPostInfo --> len(postInfo.CartPostRegId)").
				SetErrCode(bcnmafiacommon.E001701109, bcnmafiacommon.E001701109Caus, bcnmafiacommon.E001701109Msg).Log()
			return
		} else {
			// 구독게시판이 아니라면 권한 문제임
			encNew.SetTag("InqPostInfo --> len(postInfo.CartPostRegId)").
				SetErrCode(bcnmafiacommon.E001201021, bcnmafiacommon.E001201021Caus, bcnmafiacommon.E001201021Msg).Log()
			return
		}
	}
	crdValid = nil

	// 게시물 상태에 따른 오류 처리
	enc = getErrorMsgForCartPostStV110(pMmbInfo, post.CartPostRegId, post.CartPostStCd)
	utility.EncConverter(enc, encNew)
	if encNew.ErrCode() != nil {
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "InqPostInfo --> getErrorMsgForCartPostStV110()", encNew.Err().Error())
		return
	}
	// 차단회원의 게시물은 조회 불가
	if IsTrue(post.BlkMmbYn) {
		encNew.SetTag("InqPostInfo --> Compare(post.BlkMmbYn, bcnmafiacart.FlagY)").
			SetErrCode(bcnmafiacommon.E001201112, bcnmafiacommon.E001201112Caus, bcnmafiacommon.E001201112Msg).Log()
		return
	}

	// 게시물 첨부파일목록
	// ApndFileUrl : 구독게시물이 아닌 첨부파일인 경우에만 값이 있음.
	// 구독이미지는 조합에 의해 'SSC-02-006	구독 게시글 첨부파일 다운로드' API 를 통해 이미지를 조회함.
	// 이미지는 이미지 크기에 따라 분할 될 수 있음
	if IsTrue(post.FileApndYn) {
		postFiles = PostFilesInquiry(db, pMmbInfo, encNew, pRequest, post.CartPostRegId, imgSizeMap)
	}

	if len(postFiles) < 1 || postFiles == nil {
		postFiles = make([]bmlmafiacart.PostFileForPostInfoInqV120, 0)
	}

	if IsTrue(post.VotYn) {
		var votsNItems []bmlmafiacart.VotNItemForPostInfoInq
		// 투표정보와 항목목록 조회
		err = db.Select(`post_vot.post_vot_no 						PostVotNo
						, post_vot.post_vot_reg_id 							PostVotRegId
						, post_vot.cart_post_reg_id 						CartPostRegId
						, post_vot.vot_title 								VotTitle
						, post_vot.vot_enddt 								VotEndDtm
						, post_vot.vot_typ_cd 								VotTypCd
						, post_vot.vot_st_cd 								VotStCd
						, post_vot_item.vot_item_no 						VotItemNo
						, post_vot_item.item_nm 							VotItemNm
						, post_vot_item.vot_cnt 							VotCnt
						, post_vot_item_file.file_logic_path 				VotImgUrl
						, if(mpv.post_vot_reg_id is not null, 'Y', 'N') 	VotCpltYn
						`).
			Table(`(select * from post_vot where cart_post_reg_id = ?) post_vot`, post.CartPostRegId).
			Joins(`inner join post_vot_item
					on post_vot_item.post_vot_reg_id = post_vot.post_vot_reg_id`).
			Joins(`left join post_vot_item_file
					on post_vot_item_file.vot_item_reg_id = post_vot_item.vot_item_reg_id`).
			Joins(`left join (select distinct post_vot_reg_id from mmb_post_vot where cart_reg_id = ? and mmb_reg_id = ?) mpv
					on post_vot.post_vot_reg_id = mpv.post_vot_reg_id`, myDbmlCart.CartRegId, pMmbInfo.MmbRegId).
			Order(`post_vot.moddt desc, post_vot.regdt desc, post_vot_item.srt_seq asc, post_vot_item_file.reg_seq asc`).
			Scan(&votsNItems).Error
		if err != nil {
			encNew.SetTag("InqPostInfo --> Scan(&votsNItems)").
				SetErrCode(bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg).
				Logs(votsNItems).
				ErrorLogs(err)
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
			encNew.SetTag("InqPostInfo --> votInfo.VotEndDtm").
				SetErrCode(bcnmafiacommon.E001201145, bcnmafiacommon.E001201145Caus, bcnmafiacommon.E001201145Msg).
				Logs(votInfo.VotEndDtm).
				ErrorLogs(err)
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
					encNew.SetTag("InqPostInfo --> Updates(&postVot)").
						SetErrCode(bcnmafiacommon.E001201146, bcnmafiacommon.E001201146Caus, bcnmafiacommon.E001201146Msg).
						Logs(postVot).
						ErrorLogs(err)
					return
				}
				if crdValid.RowsAffected < 1 {
					encNew.SetTag("InqPostInfo --> Updates(&postVot)").
						SetErrCode(bcnmafiacommon.E001201147, bcnmafiacommon.E001201147Caus, bcnmafiacommon.E001201147Msg).
						Logs(postVot)
					return
				}
			}
		}
	}

	if len(vots) < 1 || vots == nil {
		vots = make([]bmlmafiacart.VotItemForPostInfoInq, 0)
	}

	post.VotPtcnPpleCnt = votPtcnPpleCnt //투표참여인원수

	// 공감목록 조회
	err = db.Select(`mmb_info.mmb_no 					SymptyMmbNo
						, mmb_prof_img.file_logic_path 		SymptyMmbProfNftCrdImgUrl
						, mmb_post_sympty.sympty_icon_cd 	SymptyIconCd
						`).
		Table(`(select * from mmb_post_sympty where cart_post_reg_id = ?) mmb_post_sympty`, post.CartPostRegId). // 게시물등록아이디
		Joins(`inner join mmb_info
					on mmb_info.mmb_reg_id = mmb_post_sympty.mmb_reg_id`).
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mmb_prof_img
                		on mmb_prof_img.mmb_reg_id = mmb_info.mmb_reg_id`,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostSympaty])).
		Order(`mmb_post_sympty.regdt desc`).
		Scan(&sympties).Error
	if err != nil {
		encNew.SetTag("InqPostInfo --> Scan(&sympties)").
			SetErrCode(bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg).ErrorLogs(err)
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
                     , mmb_prof_img.file_logic_path 				ComentMmbProfNftCrdImgUrl
                     , if(post_coment.del_yn = 'Y' or !isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), '', post_coment.coment)         Coment
                     , if(post_coment.del_yn = 'Y' or !isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), '', post_coment.coment_img_url) ComentImgUrl
					 , post_coment.del_yn 		  				ComentDelYn
					 , if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), 'N', 'Y') BlkMmbYn
                     , post_coment.regdt          				Regdt
					 `).
			Model(&postComent).
			Joins(`left join post_coment pc
						on pc.coment_reg_id = post_coment.prts_coment_reg_id`).
			Joins(`inner join (select * from cart_post where bltn_no = ?) cart_post
 						on cart_post.cart_post_reg_id = post_coment.cart_post_reg_id`, pRequest.BltnNo).
			Joins(`inner join (select * from cart_brd where brd_no = ?) cart_brd
    					on cart_brd.cart_brd_reg_id = cart_post.cart_brd_reg_id`, pRequest.BrdNo).
			Joins(`inner join (select * from cart where cart_no = ?) cart
						on cart.cart_reg_id = cart_brd.cart_reg_id`, pRequest.CartNo).
			Joins(`inner join mmb_info
						on mmb_info.mmb_reg_id = post_coment.mmb_reg_id`).
			Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mmb_blk
         				on mmb_blk.blk_mmb_reg_id = mmb_info.mmb_reg_id`, pMmbInfo.MmbRegId).
			Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mmb_prof_img
                		on mmb_prof_img.mmb_reg_id = mmb_info.mmb_reg_id`,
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
			encNew.SetTag("InqPostInfo --> Scan(&coments)").
				SetErrCode(bcnmafiacommon.E001201065, bcnmafiacommon.E001201065Caus, bcnmafiacommon.E001201065Msg).ErrorLogs(err)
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
			encNew.SetTag("InqPostInfo --> Find(&postSscrpPlans)").
				SetErrCode(bcnmafiacommon.E001701101, bcnmafiacommon.E001701101Caus, bcnmafiacommon.E001701101Msg).ErrorLogs(err)
			return
		}
		if crdValid.RowsAffected < 1 {
			encNew.SetTag("InqPostInfo --> Find(&postSscrpPlans)").
				SetErrCode(bcnmafiacommon.E001701102, bcnmafiacommon.E001701102Caus, bcnmafiacommon.E001701102Msg).Logs("post.CartPostStCd", post.CartPostStCd)
			return
		}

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
		vots           []bmlmafiacart.VotItemForPostInfoInq

		req bmlmafiacart.PostInfoInqReq

		encNew *utility.ErrNCode
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	utility.RecastStruct(pRequest, &req)

	// 비회원 - 게시판 공개여부에 의해 조회 가능여부 판단 - 조회 가능하다면 본문/댓글 공개여부에 따라 내용 처리
	// 회원 - 운영자 - 원본보기 가능
	// 회원 - 일반 - 구독자 원본 가능
	// 회원 - 일반 - 비구독자는 비회원과 동일
	post, postFiles, sympties, coments, postSscrpPlans, vots = PostInquiry(db, pMmbInfo, encNew, bcnmafiacart.CartBrdTypeSscrp, req, ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeApndAtPostDetailFile])
	encNew.Logging("InqPostInfo()", postFiles, sympties, coments, postSscrpPlans, vots)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	//postInfo.BrdNo = post.BrdNo                                     //게시판번호
	//postInfo.BrdTypCd = post.BrdTypCd                               //게시판유형코드
	//postInfo.BltnNo = post.BltnNo                                   //게시번호
	//postInfo.PostCtt = post.PostCtt                                 //게시물내용
	//postInfo.PostMmbNo = post.PostMmbNo                             //게시물회원번호
	//postInfo.PostMmbStCd = post.PostMmbStCd                         //게시물회원상태코드
	//postInfo.PostMmbProfNftCrdImgUrl = post.PostMmbProfNftCrdImgUrl //게시물회원프로필NFT카드이미지URL
	//postInfo.PostMmbNick = post.PostMmbNick                         //게시물회원닉네임
	//postInfo.PostRegdt = post.PostRegdt                             //게시물등록일
	//postInfo.FileApndYn = post.FileApndYn                           //파일첨부여부
	//postInfo.PostListVotInfo = bmlmafiacart.PostListVotInfo{
	//	VotYn:      post.VotYn,      //투표여부
	//	MmbVotStCd: post.MmbVotStCd, // 회원투표상태코드
	//	MmbVotStNm: post.MmbVotStNm, // 회원투표상태명
	//	VotStCd:    post.VotStCd,    // 투표상태코드
	//	VotStNm:    post.VotStNm,    // 투표상태명
	//}
	//postInfo.FileTotCnt = post.FileTotCnt     //파일총수
	//postInfo.ComentTotCnt = post.ComentTotCnt //댓글총수
	//postInfo.ComentWrtgYn = post.ComentWrtgYn //댓글작성여부

	utility.RecastStruct(post, &reply)
	reply.PostFileList = postFiles
	reply.SymptyList = sympties
	reply.ComentList = coments
	reply.PostSscrpPlanList = postSscrpPlans

	return reply, true, "", ""
}

// PostRegistrationRollback 게시물 등록 실패시 롤백
func PostRegistrationRollback(s3 *file.S3InfoForUpdateSingleDir, encNew *utility.ErrNCode, postRegistRollbackData *bmlmafiassc.PostRegistRollbackData) {
	var (
		//filesInTargets []string
		delFiles []string
		err      error
	)

	for tmp, dest := range postRegistRollbackData.FileRollbackDirs {
		// 임시디렉토리 파일을 명명규칙에 따른 디렉토리로 복제
		_, err = s3.S3Info.CopyObject(dest, tmp)
		if err != nil {
			encNew.SetTag("SscrpPostReg --> S3Info.CopyObject(dest, tmp)").
				SetErrCode(bcnmafiacommon.E001201164, bcnmafiacommon.E001201164Caus, bcnmafiacommon.E001201164Msg).
				ErrorLogs(err)
			return
		}
		delFiles = append(delFiles, dest)
	}
	if len(delFiles) != len(postRegistRollbackData.FileRollbackDirs) {
		encNew.Logging("len(delFiles) != len(postRegistRollbackData.FileRollbackDirs)", len(delFiles), len(postRegistRollbackData.FileRollbackDirs))
	}
	s3.S3Info.DeleteObjects(delFiles)
	return
}

// SetPostRollbackData tmpFileUrl, destFileUrl 의 롤백데이터 생성
func SetPostRollbackData(s3 *file.S3InfoForUpdateSingleDir, encNew *utility.ErrNCode, postRegistRollbackData *bmlmafiassc.PostRegistRollbackData, tmpFileUrl, destFileUrl string) {
	postRegistRollbackData.IsMovedFiles = true // 파일이 이동되었음. 트랜잭션 롤백시 파일도 함께 롤백하기 위함

	postRegistRollbackData.FileRollbackDirs = map[string]string{
		strings.ReplaceAll(tmpFileUrl, s3.S3Info.GetBucketDomainUri()+"/", ""): strings.ReplaceAll(destFileUrl, s3.S3Info.GetBucketDomainUri()+"/", ""),
	}

	return
}

// MakeThumbnailPostFileImgParam
type MakeThumbnailPostFileImgParam struct {
	TargetBucketName   string                // 타겟(작업해야할 대상) 버킷명
	TargetFullUrl      string                // 타겟 전체 경로(프론트로부터 받은 경로. 즉, 임시디렉토리의 경로임)
	DestBucketName     string                // 목적지 버킷명
	DestDomainUriNPath string                // 목적지의 파일명을 제외한 도메인 및 경로
	DestPathNFile      string                // 목적지의 전체 경로
	Resolution         bcnmafiacart.ImgResol // 이미지의 해상도
}

// MakeThumbnailPostFileImg 게시물 첨부파일 이미지의 썸네일 생성. 리사이즈만 함.
func MakeThumbnailPostFileImg(pParam MakeThumbnailPostFileImgParam, thumn *dbmlmafiacart.PostFileThumn) (err error, errMsg string) {
	var (
		isImage        bool
		size           int64
		img            image.Image
		baseResolWidth int
		//baseResolHeight int
		width      int
		ratio      float64
		resizedImg *image.NRGBA
	)

	// 1. 이미지 파일 검사
	// 이미지 파일인지 확인
	isImage, err = IsImageURL(pParam.TargetFullUrl)
	if err != nil {
		errMsg = "컨텐츠를 확인하는 중 오류가 발생하였습니다."
		return
	}
	if !isImage {
		errMsg = "입력된 URL이 이미지 파일이 아닙니다."
		err = fmt.Errorf(errMsg+" %s\n", pParam.TargetFullUrl)
		return
	}

	// 2. 요청의 임시디렉토리 파일 이미지 다운로드 및 이미지 회전 자동 적용
	img, size, err = utility.S3GetImgFile(pParam.TargetFullUrl, pParam.TargetBucketName)
	if err != nil {
		errMsg = "이미지를 다운로드하는 중 오류가 발생했습니다."
		return
	}

	// 4. 이미지 리사이즈 후 이미지 슬라이스가 필요한 경우 슬라이스 후 저장
	// 이미지의 가로 사이즈
	imgWidth := img.Bounds().Dx()

	baseResolWidth = MapResolWidthNHeight[pParam.Resolution][0]
	//baseResolHeight = MapResolWidthNHeight[pParam.Resolution][1]

	// 이미지 가로 비율 계산
	ratio = float64(baseResolWidth) / float64(imgWidth)

	// 이미지 가로 사이즈 조정
	width = int(float64(imgWidth) * ratio)

	// 이미지 정비율 확대 또는 축소
	resizedImg = imaging.Resize(img, width, 0, imaging.Lanczos)

	err = utility.S3SaveImg(pParam.DestBucketName, pParam.DestPathNFile, resizedImg)
	if err != nil {
		errMsg = "이미지 파일을 저장하는 중 오류가 발생했습니다."
		return
	}

	thumn.FileSz = size
	thumn.ImgResolCd = string(pParam.Resolution)
	thumn.FileLogicPath = pParam.DestDomainUriNPath

	return
}

// PostRegistration 게시물 등록 통합
// Description : encNew가 nil 이면 오류 발생함에 유의. 함수파라미터에 게시판 유형에 따라 처리됨.
// 				pBrdTypCd는 호출한 API 가 어떤 종류의 게시판인지임.
func PostRegistration(tx *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, encNew *utility.ErrNCode, pBrdTypCd string, s3 *file.S3InfoForUpdateSingleDir,
	pRequest bmlmafiassc.PostRegistrationReq, postRegistRollbackData *bmlmafiassc.PostRegistRollbackData) (reply bmlmafiassc.PostRegistrationReply) {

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
	IsThatBoard(bcnmafiacart.BrdTypes(pBrdTypCd), myDbmlCartBrd.BrdTypCd, encNew)
	if encNew.ErrCode() != nil {
		return
	}

	// 비회원이고 공개되지 않은 게시판이라면 오류메시지 반환
	if !getJoinedYNCart(myDbmlMmbNtryCartInfo.CartNtryStCd) && IsFalse(myDbmlCartBrd.RlseYn) {
		encNew.SetTag("SscrpPostReg --> RlseYn").
			SetErrCode(bcnmafiacommon.E001201119, bcnmafiacommon.E001201119Caus, bcnmafiacommon.E001201119Msg).
			Logs(myDbmlMmbNtryCartInfo, myDbmlCartBrd).
			ErrorLogs(err)
		return
	}

	// 첨부파일 유무
	existsFile = IsTrue(pRequest.FileApndYn)
	// 플랜 유무
	existsPlan = IsSame(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp)
	// 투표 유무
	existsVot = IsTrue(pRequest.VotYn) && !IsSame(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp)

	// 첨부파일 누락
	if existsFile {
		if len(pRequest.PostFileList) < 1 {
			encNew.SetTag("SscrpPostReg --> len(pRequest.PostFileList)").
				SetErrCode(bcnmafiacommon.E000499997, bcnmafiacommon.E000499997Caus, bcnmafiacommon.E000499997Msg).
				Logs("pRequest.FileApndYn", pRequest.FileApndYn).
				Logs("pRequest.PostFileList", pRequest.PostFileList)
			return
		}
	}

	// 투표 누락
	if existsVot {
		if len(pRequest.VotInfo.VotEnddt) < 1 || len(pRequest.VotInfo.VotTypCd) < 1 || len(pRequest.VotList) < 1 {
			encNew.SetTag("SscrpPostReg --> len(pRequest.PostFileList)").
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
			encNew.SetTag("SscrpPostReg --> len(pRequest.PostSscrpPlanList)").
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
			encNew.SetTag("SscrpPostReg --> Find(&postSscrpPlans)").
				SetErrCode(bcnmafiacommon.E001701101, bcnmafiacommon.E001701101Caus, bcnmafiacommon.E001701101Msg).
				Logs("sscrpPlan", sscrpPlan).
				Logs("postSscrpPlans", postSscrpPlans).
				ErrorLogs(err)
			return
		}
		if crdValid.RowsAffected < 1 {
			encNew.SetTag("SscrpPostReg --> Find(&postSscrpPlans)").
				SetErrCode(bcnmafiacommon.E001701102, bcnmafiacommon.E001701102Caus, bcnmafiacommon.E001701102Msg).
				Logs("sscrpPlan", sscrpPlan).
				Logs("postSscrpPlans", postSscrpPlans).
				ErrorLogs(err)
			return
		}
		encNew.Logging("SscrpPostReg --> Find(&postSscrpPlans)", pRequest.PostSscrpPlanList, postSscrpPlans)
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(tx)

	//-- 게시물 등록
	cartPost.CartPostRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdPost, bcnmafiacart.SuffixRegIdPost)
	cartPost.CartBrdRegId = myDbmlCartBrd.CartBrdRegId
	cartPost.PrtsCartPostRegId = ""
	cartPost.PostLvl = 0
	cartPost.MmbRegId = pMmbInfo.MmbRegId
	cartPost.BltnNo = utility.MakeBizNumber(bcnmafiacart.PrefixString, bcnmafiacart.SuffixNumber)
	// 공지사항인 경우만 제목이 있음
	if strings.Compare(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeNoticemttrs) == 0 {
		cartPost.Title = &sql.NullString{String: pRequest.PostTitle, Valid: true}
	} else {
		cartPost.Title = &sql.NullString{}
	}
	cartPost.Ctt = pRequest.PostCtt
	cartPost.PostStCd = bcnmafiacart.CartPosting
	cartPost.FileApndYn = pRequest.FileApndYn
	// 구독 게시물은 투표가 없음
	if strings.Compare(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp) != 0 {
		cartPost.VotYn = pRequest.VotYn
	}
	cartPost.FileTotCnt = int64(len(pRequest.PostFileList))
	cartPost.ComentTotCnt = 0
	cartPost.Regdt = srvrTime
	cartPost.Regr = pMmbInfo.MmbRegId
	cartPost.ComentWrtgYn = bcnmafiacart.FlagY // UI상 댓글작성여부를 받는 순단이 없으므로 기본적으로 Y로 할당. 단 공지사항은 댓글작성여부를 받으므로 공지사항 등록 API에서 댓글여부를 저장해야 함.
	cartPost.SscrpPostInqYn = pRequest.BdyRlseYn
	cartPost.SscrpComentInqYn = pRequest.ComentRlseYn
	crdValid = tx.Create(&cartPost)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("SscrpPostReg --> Create(&cartPost)").
			SetErrCode(bcnmafiacommon.E001201082, bcnmafiacommon.E001201082Caus, bcnmafiacommon.E001201082Msg).
			Logs(cartPost).
			ErrorLogs(err)
		return
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("SscrpPostReg --> Create(&cartPost)").
			SetErrCode(bcnmafiacommon.E001201083, bcnmafiacommon.E001201083Caus, bcnmafiacommon.E001201083Msg).
			Logs(cartPost)
		return
	}
	crdValid = nil

	//-- 첨부파일 여부에 따른 첨부파일 등록. 원본과 썸네일만 처리
	if existsFile {
		var (
			postFile       dbmlmafiacart.PostFile
			postFiles      []dbmlmafiacart.PostFile
			postFileThumns []dbmlmafiacart.PostFileThumn

			reqPostFile bmlmafiacart.PostFileForPostChgV120

			filenameExt string
			destFullUrl string // 데이터베이스를 위한 최종 저장될 경로 - 원본
		)

		// 요청 파일목록 기준으로 파일 및 데이터베이스 처리
		for _, v := range pRequest.PostFileList {
			utility.RecastStruct(v, &reqPostFile)
			// 구독게시물 여부에 따른 분기.
			if existsPlan {
				destFullUrl, filenameExt, postFileThumns = postFileSscrpProcess(tx, encNew, postFileProcessParam{
					S3Info:        s3.S3Info,
					SrvrTime:      srvrTime,
					CartNo:        myDbmlCart.CartNo, // 카르텔번호
					BltnNo:        cartPost.BltnNo,   // 게시번호
					CartPostRegId: cartPost.CartPostRegId,
					MmbRegId:      pMmbInfo.MmbRegId,
					ReqPostFile:   reqPostFile,
				})
			} else {
				destFullUrl, filenameExt, postFileThumns = postFileProcess(tx, encNew, postFileProcessParam{
					S3Info:        s3.S3Info,
					SrvrTime:      srvrTime,
					CartNo:        myDbmlCart.CartNo, // 카르텔번호
					BltnNo:        cartPost.BltnNo,   // 게시번호
					CartPostRegId: cartPost.CartPostRegId,
					MmbRegId:      pMmbInfo.MmbRegId,
					ReqPostFile:   reqPostFile,
				})
			}

			// 게시물 첨부파일 정보
			postFile.InitPostFile()
			postFile.CartPostRegId = cartPost.CartPostRegId
			postFile.RegSeq = v.PostApndFileIdx
			postFile.ApndFileDvCd = v.PostApndFileDvCd
			postFile.FileLogicPath = destFullUrl
			postFile.FileNm = filenameExt
			postFile.Regdt = srvrTime
			postFile.Regr = pMmbInfo.MmbRegId
			postFiles = append(postFiles, postFile)
		}

		// 게시물 첨부파일 등록
		crdValid = tx.Create(&postFiles)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("SscrpPostReg --> Create(&postFile)").
				SetErrCode(bcnmafiacommon.E001201082, bcnmafiacommon.E001201082Caus, bcnmafiacommon.E001201082Msg).
				Logs(postFile).
				ErrorLogs(err)
			return
		}
		if crdValid.RowsAffected < int64(len(postFiles)) {
			encNew.SetTag("SscrpPostReg --> Create(&postFile)").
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
				encNew.SetTag("SscrpPostReg --> Create(&postFileThumns)").
					SetErrCode(bcnmafiacommon.E001701111, bcnmafiacommon.E001701111Caus, bcnmafiacommon.E001701111Msg).
					Logs(postFile).
					ErrorLogs(err)
				return
			}
			if crdValid.RowsAffected < int64(len(postFiles)) {
				encNew.SetTag("SscrpPostReg --> Create(&postFileThumns)").
					SetErrCode(bcnmafiacommon.E001701112, bcnmafiacommon.E001701112Caus, bcnmafiacommon.E001701112Msg).
					Logs(postFile).
					Logs("게시물 등록시 첨부파일 등록 실패")
				return
			}
			crdValid = nil
		}
	}

	//-- 투표여부에 따른 투표정보 등록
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
			encNew.SetTag("SscrpPostReg --> convVotDtToKST(pRequest.VotInfo.VotEnddt)").
				SetErrCode(bcnmafiacommon.E001201096, bcnmafiacommon.E001201096Caus, bcnmafiacommon.E001201096Msg).
				ErrorLogs(err)
			return
		}
		kstNow, err = utility.GetUTCNowToKSTNow()
		if err != nil {
			encNew.SetTag("SscrpPostReg --> GetUTCNowToKSTNow()").
				SetErrCode(bcnmafiacommon.E001201134, bcnmafiacommon.E001201134Caus, bcnmafiacommon.E001201134Msg).
				ErrorLogs(err)
			return
		}
		// 투표종료시간이 현재시간보다 이후가 아닌 경우 오류
		if kstNow.After(endDt) {
			encNew.SetTag("SscrpPostReg --> kstNow.After(endDt)").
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
			encNew.SetTag("SscrpPostReg --> ExistComCd(tx, bcnmafiacart.CdGrpIdVotTyp, pRequest.VotInfo.VotTypCd)").
				SetErrCode(bcnmafiacommon.E001201996, bcnmafiacommon.E001201996Caus, bcnmafiacommon.E001201996Msg).
				ErrorLogs(e)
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
			encNew.SetTag("SscrpPostReg --> Create(&postVot)").
				SetErrCode(bcnmafiacommon.E001201096, bcnmafiacommon.E001201096Caus, bcnmafiacommon.E001201096Msg).
				ErrorLogs(err)
			return
		}
		if crdValid.RowsAffected < 1 {
			encNew.SetTag("SscrpPostReg --> Create(&postVot)").
				SetErrCode(bcnmafiacommon.E001201097, bcnmafiacommon.E001201097Caus, bcnmafiacommon.E001201097Msg).
				Logs(postVot)
			return
		}
		crdValid = nil

		//-- 투표항목
		for i, v := range pRequest.VotList {
			// 투표정보 검사
			if len(v.VotItemNm) < 1 {
				encNew.SetTag("SscrpPostReg --> len(v.VotItemNm) < 1").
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
				encNew.SetTag("SscrpPostReg --> Create(&postVotItem)").
					SetErrCode(bcnmafiacommon.E001201096, bcnmafiacommon.E001201096Caus, bcnmafiacommon.E001201096Msg).
					Logs(postVotItem).
					ErrorLogs(err)
				return
			}
			if crdValid.RowsAffected < 1 {
				encNew.SetTag("SscrpPostReg --> Create(&postVotItem)").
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
				postVotItemFile.FileNm = v.VotItemNm

				// upload file
				postVotItemFile.FileLogicPath, err = s3.S3Info.MoveObjectName(v.VotImgUrl, "", bcnmafiamem.FileUploadVotImg, myDbmlCart.CartNo, cartPost.BltnNo, strconv.FormatInt(postVotItemFile.RegSeq, 10))
				if err != nil {
					encNew.SetTag("SscrpPostReg --> s3.S3Info.MoveObjectName()").
						SetErrCode(bcnmafiacommon.E001201082, bcnmafiacommon.E001201082Caus, bcnmafiacommon.E001201082Msg).
						Logs(v.VotImgUrl, "", bcnmafiamem.FileUploadVotImg, myDbmlCart.CartNo, cartPost.BltnNo, strconv.FormatInt(postVotItemFile.RegSeq, 10)).
						ErrorLogs(err)
					return
				}

				postVotItemFile.Regdt = srvrTime
				postVotItemFile.Regr = pMmbInfo.MmbRegId
				// 투표항목의 첨부파일 등록
				crdValid = tx.Create(&postVotItemFile)
				err = crdValid.Error
				if err != nil {
					encNew.SetTag("SscrpPostReg --> Create(&postVotItemFile)").
						SetErrCode(bcnmafiacommon.E001201096, bcnmafiacommon.E001201096Caus, bcnmafiacommon.E001201096Msg).
						Logs(postVotItemFile).
						ErrorLogs(err)
					return
				}
				if crdValid.RowsAffected < 1 {
					encNew.SetTag("SscrpPostReg --> Create(&postVotItemFile)").
						SetErrCode(bcnmafiacommon.E001201097, bcnmafiacommon.E001201097Caus, bcnmafiacommon.E001201097Msg).
						Logs(postVotItemFile)
					return
				}
				crdValid = nil

				// 롤백 데이터 생성
				SetPostRollbackData(s3, encNew, postRegistRollbackData, v.VotImgUrl, postVotItemFile.FileLogicPath)
				if encNew.ErrCode() != nil {
					encNew.SetTag("SetPostRollbackData(postRegistRollbackData, v.VotImgUrl, postVotItemFile.FileLogicPath)").
						SetErrCode(bcncommon.E000100009, bcncommon.E000100009Caus, bcncommon.E000100009Msg).
						ErrorLogs(err)
				}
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
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpPostReg --> GetScorAndAddHistoryV110", encNew.TxSucess(), encNew.Name(), encNew.Error())
		//return reply, false, enc.Code(), enc.Msg()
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
		encNew.SetTag("SscrpPostReg --> Updates(&ntryCart)").
			SetErrCode(bcnmafiacommon.E001201998, bcnmafiacommon.E001201998Caus, bcnmafiacommon.E001201998Msg).
			Logs(ntryCart).
			ErrorLogs(err)
		return
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("SscrpPostReg --> Updates(&ntryCart)").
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
			encNew.SetTag("SscrpPostReg --> Create(&dbmlPostSscrpPlans)").
				SetErrCode(bcnmafiacommon.E001701103, bcnmafiacommon.E001701103Caus, bcnmafiacommon.E001701103Msg).
				Logs(dbmlPostSscrpPlans).
				ErrorLogs(err)
			return
		}
		if crdValid.RowsAffected != int64(len(dbmlPostSscrpPlans)) {
			encNew.SetTag("SscrpPostReg --> Create(&dbmlPostSscrpPlans)").
				SetErrCode(bcnmafiacommon.E001701104, bcnmafiacommon.E001701104Caus, bcnmafiacommon.E001701104Msg).
				Logs(dbmlPostSscrpPlans)
			return
		}
		crdValid = nil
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

// PostRegistration_latest 게시물 등록 통합
// Description : encNew가 nil 이면 오류 발생함에 유의. 함수파라미터에 게시판 유형에 따라 처리됨.
// 				pBrdTypCd는 호출한 API 가 어떤 종류의 게시판인지임.
func PostRegistration_latest(tx *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, encNew *utility.ErrNCode, pBrdTypCd string, s3 *file.S3InfoForUpdateSingleDir,
	pRequest bmlmafiassc.PostRegistrationReq, postRegistRollbackData *bmlmafiassc.PostRegistRollbackData) (reply bmlmafiassc.PostRegistrationReply) {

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
	IsThatBoard(bcnmafiacart.BrdTypes(pBrdTypCd), myDbmlCartBrd.BrdTypCd, encNew)
	if encNew.ErrCode() != nil {
		return
	}

	// 비회원이고 공개되지 않은 게시판이라면 오류메시지 반환
	if !getJoinedYNCart(myDbmlMmbNtryCartInfo.CartNtryStCd) && IsFalse(myDbmlCartBrd.RlseYn) {
		encNew.SetTag("SscrpPostReg --> RlseYn").
			SetErrCode(bcnmafiacommon.E001201119, bcnmafiacommon.E001201119Caus, bcnmafiacommon.E001201119Msg).
			Logs(myDbmlMmbNtryCartInfo, myDbmlCartBrd).
			ErrorLogs(err)
		return
	}

	// 첨부파일 유무
	existsFile = IsTrue(pRequest.FileApndYn)
	// 플랜 유무
	existsPlan = IsSame(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp)
	// 투표 유무
	existsVot = IsTrue(pRequest.VotYn) && !IsSame(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp)

	// 첨부파일 누락
	if existsFile {
		if len(pRequest.PostFileList) < 1 {
			encNew.SetTag("SscrpPostReg --> len(pRequest.PostFileList)").
				SetErrCode(bcnmafiacommon.E000499997, bcnmafiacommon.E000499997Caus, bcnmafiacommon.E000499997Msg).
				Logs("pRequest.FileApndYn", pRequest.FileApndYn).
				Logs("pRequest.PostFileList", pRequest.PostFileList)
			return
		}
	}

	// 투표 누락
	if existsVot {
		if len(pRequest.VotInfo.VotEnddt) < 1 || len(pRequest.VotInfo.VotTypCd) < 1 || len(pRequest.VotList) < 1 {
			encNew.SetTag("SscrpPostReg --> len(pRequest.PostFileList)").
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
			encNew.SetTag("SscrpPostReg --> len(pRequest.PostSscrpPlanList)").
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
			encNew.SetTag("SscrpPostReg --> Find(&postSscrpPlans)").
				SetErrCode(bcnmafiacommon.E001701101, bcnmafiacommon.E001701101Caus, bcnmafiacommon.E001701101Msg).
				Logs("sscrpPlan", sscrpPlan).
				Logs("postSscrpPlans", postSscrpPlans).
				ErrorLogs(err)
			return
		}
		if crdValid.RowsAffected < 1 {
			encNew.SetTag("SscrpPostReg --> Find(&postSscrpPlans)").
				SetErrCode(bcnmafiacommon.E001701102, bcnmafiacommon.E001701102Caus, bcnmafiacommon.E001701102Msg).
				Logs("sscrpPlan", sscrpPlan).
				Logs("postSscrpPlans", postSscrpPlans).
				ErrorLogs(err)
			return
		}
		encNew.Logging("SscrpPostReg --> Find(&postSscrpPlans)", pRequest.PostSscrpPlanList, postSscrpPlans)
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(tx)

	//-- 게시물 등록
	cartPost.CartPostRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdPost, bcnmafiacart.SuffixRegIdPost)
	cartPost.CartBrdRegId = myDbmlCartBrd.CartBrdRegId
	cartPost.PrtsCartPostRegId = ""
	cartPost.PostLvl = 0
	cartPost.MmbRegId = pMmbInfo.MmbRegId
	cartPost.BltnNo = utility.MakeBizNumber(bcnmafiacart.PrefixString, bcnmafiacart.SuffixNumber)
	// 공지사항인 경우만 제목이 있음
	if strings.Compare(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeNoticemttrs) == 0 {
		cartPost.Title = &sql.NullString{String: pRequest.PostTitle, Valid: true}
	} else {
		cartPost.Title = &sql.NullString{}
	}
	cartPost.Ctt = pRequest.PostCtt
	cartPost.PostStCd = bcnmafiacart.CartPosting
	cartPost.FileApndYn = pRequest.FileApndYn
	// 구독 게시물은 투표가 없음
	if strings.Compare(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp) != 0 {
		cartPost.VotYn = pRequest.VotYn
	}
	cartPost.FileTotCnt = int64(len(pRequest.PostFileList))
	cartPost.ComentTotCnt = 0
	cartPost.Regdt = srvrTime
	cartPost.Regr = pMmbInfo.MmbRegId
	cartPost.ComentWrtgYn = bcnmafiacart.FlagY // UI상 댓글작성여부를 받는 순단이 없으므로 기본적으로 Y로 할당. 단 공지사항은 댓글작성여부를 받으므로 공지사항 등록 API에서 댓글여부를 저장해야 함.
	cartPost.SscrpPostInqYn = pRequest.BdyRlseYn
	cartPost.SscrpComentInqYn = pRequest.ComentRlseYn
	crdValid = tx.Create(&cartPost)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("SscrpPostReg --> Create(&cartPost)").
			SetErrCode(bcnmafiacommon.E001201082, bcnmafiacommon.E001201082Caus, bcnmafiacommon.E001201082Msg).
			Logs(cartPost).
			ErrorLogs(err)
		return
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("SscrpPostReg --> Create(&cartPost)").
			SetErrCode(bcnmafiacommon.E001201083, bcnmafiacommon.E001201083Caus, bcnmafiacommon.E001201083Msg).
			Logs(cartPost)
		return
	}
	crdValid = nil

	//-- 첨부파일 여부에 따른 첨부파일 등록. 원본과 썸네일만 처리
	if existsFile {
		var (
			postFile          dbmlmafiacart.PostFile
			postFiles         []dbmlmafiacart.PostFile
			postFileThumn     dbmlmafiacart.PostFileThumn
			postFileBaseThumn dbmlmafiacart.PostFileThumn
			postFileThumns    []dbmlmafiacart.PostFileThumn

			thumbnailBaseInfo  MakeThumbnailPostFileImgParam   // 생성할 썸네일의 기본정보. 여기에 해상도를 추가하여 생성함수 호출
			thumbnailBaseInfos []MakeThumbnailPostFileImgParam // 생성할 썸네일의 기본정보. 여기에 해상도를 추가하여 생성함수 호출

			filename, ext      string
			destBucketName     string
			destDomainUri      string // 버킷이 포함된 s3 domain uri
			destPath           string // uri 제외한 s3를 위한 최종 저장될 경로 - 파일명을 제외한 경로만
			destSize1FullUrl   string // 데이터베이스를 위한 최종 저장될 경로 - 원본
			destSize1PathNFile string // uri 제외한 s3를 위한 최종 저장될 경로 - 원본
			errMsg             string
		)

		// 구독게시물 여부에 따른 분기.
		if existsPlan {
			// 구독 게시물의 버킷
			destBucketName = useConfig.AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketSscrpFile]
			// 버킷이 포함된 s3 domain uri
			destDomainUri = utility.MakeBucketDomainUri(destBucketName, useConfig.AwsBucketInfoAwsRegion)

			// 요청 파일목록 기준으로 파일 및 데이터베이스 처리
			for _, v := range pRequest.PostFileList {
				// 첨부파일의 파일명 가져오기
				filename, ext, err = GetLimitFileNameNExtFromUrl(v.PostFileUrl, 40)
				if err != nil {
					return
				}

				// 첨부파일구분코드 검사
				b, e := ExistComCd(tx, bcnmafiacart.CdGrpIdPostApndFileDv, v.PostApndFileDvCd)
				if !b {
					encNew.SetTag("SscrpPostReg --> v.PostApndFileDvCd").
						SetErrCode(bcnmafiacommon.E001201996, bcnmafiacommon.E001201996Caus, bcnmafiacommon.E001201996Msg).
						ErrorLogs(e)
					return
				}

				// 파일구분에 따른 경로 분기 : 이미지와 이미지 외로 구분
				if IsSame(v.PostApndFileDvCd, bcnmafiacart.PostApndFileImg) {
					{ // 원본을 경로 처리 - 이미지와 일반 파일의 경로가 다르기 때문
						// 이미지 : 파일업로드코드	카르텔번호	게시번호	첨부파일구분코드	이미지해상도코드(원본)	유료구분코드
						destSize1PathNFile = path.Join(bcnmafiamem.FileUploadPostFile, // 파일업로드코드
							myDbmlCart.CartNo,              // 카르텔번호
							cartPost.BltnNo,                // 게시번호
							v.PostApndFileDvCd,             // 첨부파일구분코드
							bcnmafiacart.ImgSize1,          // 이미지해상도코드(원본)
							string(bcnmafiacart.ImgSscrpY), // 유료구분코드
							filename+ext)                   // 파일명+확장자
						destSize1FullUrl = destDomainUri + destSize1PathNFile
					}

					{ // 썸네일 처리
						// 썸네일 디비모델 공통
						postFileBaseThumn.CartPostRegId = cartPost.CartPostRegId
						postFileBaseThumn.RegSeq = v.PostApndFileIdx
						// 이미지를 슬라이스 하지 않기 때문에 항상 0임
						postFileBaseThumn.ImgThumnSeq = 0
						postFileBaseThumn.ApndFileDvCd = v.PostApndFileDvCd
						postFileBaseThumn.FileNm = filename + ext
						postFileBaseThumn.Regdt = srvrTime
						postFileBaseThumn.Regr = pMmbInfo.MmbRegId

						// 썸네일을 저장소에서 가공하고, 데이터베이스에 저장할 모델 생성하여 슬라이스에 적재
						for x, _ := range PostFileImgResolCds {
							// 썸네일 모델 초기화
							postFileThumn.InitPostFileThumn()

							// 생성할 썸네일 정보
							utility.RecastStruct(postFileBaseThumn, &postFileThumn)

							destPath = path.Join(bcnmafiamem.FileUploadPostFile, // 파일업로드코드
								myDbmlCart.CartNo,              // 카르텔번호
								cartPost.BltnNo,                // 게시번호
								v.PostApndFileDvCd,             // 첨부파일구분코드
								string(x),                      // 이미지해상도코드
								string(bcnmafiacart.ImgSscrpY)) //유료구분코드

							// 썸네일생성함수 파라미터 설정
							thumbnailBaseInfo = MakeThumbnailPostFileImgParam{
								TargetBucketName:   useConfig.AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile],
								TargetFullUrl:      v.PostFileUrl,
								DestBucketName:     destBucketName,
								DestDomainUriNPath: destDomainUri + destPath,
								DestPathNFile:      path.Join(destPath, filename+ext),
								Resolution:         x,
							}

							// 저장소에 해당 첨부파일에 대한 썸네일 생성 및 데이터베이스 모델에 파일의 경로, 사이즈 등의 값을 채워 반환
							err, errMsg = MakeThumbnailPostFileImg(thumbnailBaseInfo, &postFileThumn)
							if err != nil {
								encNew.Logs(errMsg)
								return
							}

							// 반환된 썸네일 데이터 적재
							postFileThumns = append(postFileThumns, postFileThumn)
						}
					}
				} else {
					{ // 원본을 경로 처리 - 이미지와 일반 파일의 경로가 다르기 때문
						// 그외 : 파일업로드코드	카르텔번호	게시번호	첨부파일구분코드	유료구분코드
						destSize1PathNFile = path.Join(bcnmafiamem.FileUploadPostFile, // 파일업로드코드
							myDbmlCart.CartNo,              // 카르텔번호
							cartPost.BltnNo,                // 게시번호
							v.PostApndFileDvCd,             // 첨부파일구분코드
							string(bcnmafiacart.ImgSscrpY), // 유료구분코드
							filename+ext)                   // 파일명+확장자
						destSize1FullUrl = destDomainUri + destSize1PathNFile
					}
				}

				{ // 원본파일의 저장
					_, err = s3.S3Info.CopyObjectToDifferentBucket(v.PostFileUrl, destSize1PathNFile, destBucketName)
					if err != nil {
						encNew.SetTag("SscrpPostReg --> CopyObject()").
							SetErrCode(bcncommon.E000100009, bcncommon.E000100009Caus, bcncommon.E000100009Msg).
							ErrorLogs(err)
						return
					}
				}

				// 게시물 첨부파일 정보
				postFile.InitPostFile()
				postFile.CartPostRegId = cartPost.CartPostRegId
				postFile.RegSeq = v.PostApndFileIdx
				postFile.ApndFileDvCd = v.PostApndFileDvCd
				postFile.FileLogicPath = destSize1FullUrl
				postFile.FileNm = filename + ext
				postFile.Regdt = srvrTime
				postFile.Regr = pMmbInfo.MmbRegId
				postFiles = append(postFiles, postFile)
			}

			// 게시물 첨부파일 등록
			crdValid = tx.Create(&postFiles)
			err = crdValid.Error
			if err != nil {
				encNew.SetTag("SscrpPostReg --> Create(&postFile)").
					SetErrCode(bcnmafiacommon.E001201082, bcnmafiacommon.E001201082Caus, bcnmafiacommon.E001201082Msg).
					Logs(postFile).
					ErrorLogs(err)
				return
			}
			if crdValid.RowsAffected < int64(len(postFiles)) {
				encNew.SetTag("SscrpPostReg --> Create(&postFile)").
					SetErrCode(bcnmafiacommon.E001201083, bcnmafiacommon.E001201083Caus, bcnmafiacommon.E001201083Msg).
					Logs(postFile).
					Logs("게시물 등록시 첨부파일 등록 실패")
				return
			}
			crdValid = nil
		} else {
			// 일반 게시물의 버킷
			destBucketName = useConfig.AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile]
			// 버킷이 포함된 s3 domain uri
			destDomainUri = utility.MakeBucketDomainUri(destBucketName, useConfig.AwsBucketInfoAwsRegion)

			// 요청 파일목록 기준으로 파일 및 데이터베이스 처리
			for _, v := range pRequest.PostFileList {
				// 첨부파일의 파일명 가져오기
				filename, ext, err = GetLimitFileNameNExtFromUrl(v.PostFileUrl, 40)
				if err != nil {
					return
				}

				// 첨부파일구분코드 검사
				b, e := ExistComCd(tx, bcnmafiacart.CdGrpIdPostApndFileDv, v.PostApndFileDvCd)
				if !b {
					encNew.SetTag("SscrpPostReg --> v.PostApndFileDvCd").
						SetErrCode(bcnmafiacommon.E001201996, bcnmafiacommon.E001201996Caus, bcnmafiacommon.E001201996Msg).
						ErrorLogs(e)
					return
				}

				// 저장소 파일 처리
				// 파일구분에 따른 경로 분기 : 이미지와 이미지 외로 구분
				if IsSame(v.PostApndFileDvCd, bcnmafiacart.PostApndFileImg) {

					{ // 썸네일 처리
						// 썸네일 디비모델 공통
						postFileBaseThumn.CartPostRegId = cartPost.CartPostRegId
						postFileBaseThumn.RegSeq = v.PostApndFileIdx
						// 이미지를 슬라이스 하지 않기 때문에 항상 0임
						postFileBaseThumn.ImgThumnSeq = 0
						postFileBaseThumn.ApndFileDvCd = v.PostApndFileDvCd
						postFileBaseThumn.FileNm = filename + ext
						postFileBaseThumn.Regdt = srvrTime
						postFileBaseThumn.Regr = pMmbInfo.MmbRegId

						// 썸네일을 저장소에서 가공하고, 데이터베이스에 저장할 모델 생성하여 슬라이스에 적재
						for x, _ := range PostFileImgResolCds {
							// 썸네일 모델 초기화
							postFileThumn.InitPostFileThumn()

							// 생성할 썸네일 정보
							utility.RecastStruct(postFileBaseThumn, &postFileThumn)

							// 해상도 설정
							postFileThumn.ImgResolCd = string(x)

							destPath = path.Join(bcnmafiamem.FileUploadPostFile, // 파일업로드코드
								myDbmlCart.CartNo,              // 카르텔번호
								cartPost.BltnNo,                // 게시번호
								v.PostApndFileDvCd,             // 첨부파일구분코드
								string(x),                      // 이미지해상도코드
								string(bcnmafiacart.ImgSscrpY)) //유료구분코드

							// 썸네일생성함수 파라미터 설정
							thumbnailBaseInfo = MakeThumbnailPostFileImgParam{
								TargetBucketName:   useConfig.AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile],
								TargetFullUrl:      v.PostFileUrl,
								DestBucketName:     destBucketName,
								DestDomainUriNPath: destDomainUri + destPath,
								DestPathNFile:      path.Join(destPath, filename+ext),
								Resolution:         x,
							}

							// 저장소에 해당 첨부파일에 대한 썸네일 생성 및 데이터베이스 모델에 파일의 경로, 사이즈 등의 값을 채워 반환
							err, errMsg = MakeThumbnailPostFileImg(thumbnailBaseInfo, &postFileThumn)
							if err != nil {
								encNew.Logs(errMsg)
								return
							}

							// 반환된 썸네일 데이터 적재
							postFileThumns = append(postFileThumns, postFileThumn)
						}
					}

					// 아래 원본 처리 후 파일이 삭제되기 때문에 썸네일 처리 후 원본처리 해야함!!!!!!!!!!!!!!
					{ // 동일 버킷 내에서의 오브젝트 처리
						// upload file
						postFile.FileLogicPath, err = s3.S3Info.MoveObjectName(v.PostFileUrl, "",
							bcnmafiamem.FileUploadPostFile, // 파일업로드코드
							myDbmlCart.CartNo,              // 카르텔번호
							cartPost.BltnNo,                // 게시번호
							v.PostApndFileDvCd,             // 첨부파일구분코드
							bcnmafiacart.ImgSize1)          // 이미지해상도코드(원본)
						if err != nil {
							encNew.SetTag("SscrpPostReg --> s3.S3Info.MoveObjectName()").
								SetErrCode(bcnmafiacommon.E001201082, bcnmafiacommon.E001201082Caus, bcnmafiacommon.E001201082Msg).
								Logs(v.PostFileUrl, "",
									bcnmafiamem.FileUploadPostFile, // 파일업로드코드
									myDbmlCart.CartNo,              // 카르텔번호
									cartPost.BltnNo,                // 게시번호
									v.PostApndFileDvCd,             // 첨부파일구분코드
									filename+ext).                  // 파일명+확장자
								ErrorLogs(err)
							return
						}
					}
				} else {
					{ // 동일 버킷 내에서의 오브젝트 처리
						// upload file
						postFile.FileLogicPath, err = s3.S3Info.MoveObjectName(v.PostFileUrl, "",
							bcnmafiamem.FileUploadPostFile, // 파일업로드코드
							myDbmlCart.CartNo,              // 카르텔번호
							cartPost.BltnNo,                // 게시번호
							v.PostApndFileDvCd)             // 첨부파일구분코드
						if err != nil {
							encNew.SetTag("SscrpPostReg --> s3.S3Info.MoveObjectName()").
								SetErrCode(bcnmafiacommon.E001201082, bcnmafiacommon.E001201082Caus, bcnmafiacommon.E001201082Msg).
								Logs(v.PostFileUrl, "",
									bcnmafiamem.FileUploadPostFile, // 파일업로드코드
									myDbmlCart.CartNo,              // 카르텔번호
									cartPost.BltnNo,                // 게시번호
									v.PostApndFileDvCd,             // 첨부파일구분코드
									filename+ext).                  // 파일명+확장자
								ErrorLogs(err)
							return
						}
					}
				}

				// 게시물 첨부파일 정보
				postFile.InitPostFile()
				postFile.CartPostRegId = cartPost.CartPostRegId
				postFile.RegSeq = v.PostApndFileIdx
				postFile.ApndFileDvCd = v.PostApndFileDvCd
				postFile.FileNm = filename + ext
				postFile.Regdt = srvrTime
				postFile.Regr = pMmbInfo.MmbRegId
				postFiles = append(postFiles, postFile)
			}

			// 게시물 첨부파일 등록
			crdValid = tx.Create(&postFiles)
			err = crdValid.Error
			if err != nil {
				encNew.SetTag("SscrpPostReg --> Create(&postFile)").
					SetErrCode(bcnmafiacommon.E001201082, bcnmafiacommon.E001201082Caus, bcnmafiacommon.E001201082Msg).
					Logs(postFile).
					ErrorLogs(err)
				return
			}
			if crdValid.RowsAffected < int64(len(postFiles)) {
				encNew.SetTag("SscrpPostReg --> Create(&postFile)").
					SetErrCode(bcnmafiacommon.E001201083, bcnmafiacommon.E001201083Caus, bcnmafiacommon.E001201083Msg).
					Logs(postFile).
					Logs("게시물 등록시 첨부파일 등록 실패")
				return
			}
			crdValid = nil

			// 썸네일 데이터 처리
			if len(thumbnailBaseInfos) > 0 {
				// 썸네일 테이블에 저장
				crdValid = tx.Create(&thumbnailBaseInfos)
				err = crdValid.Error
				if err != nil {
					encNew.SetTag("SscrpPostReg --> Create(&postFileThumns)").
						SetErrCode(bcnmafiacommon.E001701111, bcnmafiacommon.E001701111Caus, bcnmafiacommon.E001701111Msg).
						Logs(postFile).
						ErrorLogs(err)
					return
				}
				if crdValid.RowsAffected < int64(len(postFiles)) {
					encNew.SetTag("SscrpPostReg --> Create(&postFileThumns)").
						SetErrCode(bcnmafiacommon.E001701112, bcnmafiacommon.E001701112Caus, bcnmafiacommon.E001701112Msg).
						Logs(postFile).
						Logs("게시물 등록시 첨부파일 등록 실패")
					return
				}
				crdValid = nil
			}
		}
	}

	//-- 투표여부에 따른 투표정보 등록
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
			encNew.SetTag("SscrpPostReg --> convVotDtToKST(pRequest.VotInfo.VotEnddt)").
				SetErrCode(bcnmafiacommon.E001201096, bcnmafiacommon.E001201096Caus, bcnmafiacommon.E001201096Msg).
				ErrorLogs(err)
			return
		}
		kstNow, err = utility.GetUTCNowToKSTNow()
		if err != nil {
			encNew.SetTag("SscrpPostReg --> GetUTCNowToKSTNow()").
				SetErrCode(bcnmafiacommon.E001201134, bcnmafiacommon.E001201134Caus, bcnmafiacommon.E001201134Msg).
				ErrorLogs(err)
			return
		}
		// 투표종료시간이 현재시간보다 이후가 아닌 경우 오류
		if kstNow.After(endDt) {
			encNew.SetTag("SscrpPostReg --> kstNow.After(endDt)").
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
			encNew.SetTag("SscrpPostReg --> ExistComCd(tx, bcnmafiacart.CdGrpIdVotTyp, pRequest.VotInfo.VotTypCd)").
				SetErrCode(bcnmafiacommon.E001201996, bcnmafiacommon.E001201996Caus, bcnmafiacommon.E001201996Msg).
				ErrorLogs(e)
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
			encNew.SetTag("SscrpPostReg --> Create(&postVot)").
				SetErrCode(bcnmafiacommon.E001201096, bcnmafiacommon.E001201096Caus, bcnmafiacommon.E001201096Msg).
				ErrorLogs(err)
			return
		}
		if crdValid.RowsAffected < 1 {
			encNew.SetTag("SscrpPostReg --> Create(&postVot)").
				SetErrCode(bcnmafiacommon.E001201097, bcnmafiacommon.E001201097Caus, bcnmafiacommon.E001201097Msg).
				Logs(postVot)
			return
		}
		crdValid = nil

		//-- 투표항목
		for i, v := range pRequest.VotList {
			// 투표정보 검사
			if len(v.VotItemNm) < 1 {
				encNew.SetTag("SscrpPostReg --> len(v.VotItemNm) < 1").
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
				encNew.SetTag("SscrpPostReg --> Create(&postVotItem)").
					SetErrCode(bcnmafiacommon.E001201096, bcnmafiacommon.E001201096Caus, bcnmafiacommon.E001201096Msg).
					Logs(postVotItem).
					ErrorLogs(err)
				return
			}
			if crdValid.RowsAffected < 1 {
				encNew.SetTag("SscrpPostReg --> Create(&postVotItem)").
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
				postVotItemFile.FileNm = v.VotItemNm

				// upload file
				postVotItemFile.FileLogicPath, err = s3.S3Info.MoveObjectName(v.VotImgUrl, "", bcnmafiamem.FileUploadVotImg, myDbmlCart.CartNo, cartPost.BltnNo, strconv.FormatInt(postVotItemFile.RegSeq, 10))
				if err != nil {
					encNew.SetTag("SscrpPostReg --> s3.S3Info.MoveObjectName()").
						SetErrCode(bcnmafiacommon.E001201082, bcnmafiacommon.E001201082Caus, bcnmafiacommon.E001201082Msg).
						Logs(v.VotImgUrl, "", bcnmafiamem.FileUploadVotImg, myDbmlCart.CartNo, cartPost.BltnNo, strconv.FormatInt(postVotItemFile.RegSeq, 10)).
						ErrorLogs(err)
					return
				}

				postVotItemFile.Regdt = srvrTime
				postVotItemFile.Regr = pMmbInfo.MmbRegId
				// 투표항목의 첨부파일 등록
				crdValid = tx.Create(&postVotItemFile)
				err = crdValid.Error
				if err != nil {
					encNew.SetTag("SscrpPostReg --> Create(&postVotItemFile)").
						SetErrCode(bcnmafiacommon.E001201096, bcnmafiacommon.E001201096Caus, bcnmafiacommon.E001201096Msg).
						Logs(postVotItemFile).
						ErrorLogs(err)
					return
				}
				if crdValid.RowsAffected < 1 {
					encNew.SetTag("SscrpPostReg --> Create(&postVotItemFile)").
						SetErrCode(bcnmafiacommon.E001201097, bcnmafiacommon.E001201097Caus, bcnmafiacommon.E001201097Msg).
						Logs(postVotItemFile)
					return
				}
				crdValid = nil

				// 롤백 데이터 생성
				SetPostRollbackData(s3, encNew, postRegistRollbackData, v.VotImgUrl, postVotItemFile.FileLogicPath)
				if encNew.ErrCode() != nil {
					encNew.SetTag("SetPostRollbackData(postRegistRollbackData, v.VotImgUrl, postVotItemFile.FileLogicPath)").
						SetErrCode(bcncommon.E000100009, bcncommon.E000100009Caus, bcncommon.E000100009Msg).
						ErrorLogs(err)
				}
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
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogError, "SscrpPostReg --> GetScorAndAddHistoryV110", encNew.TxSucess(), encNew.Name(), encNew.Error())
		//return reply, false, enc.Code(), enc.Msg()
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
		encNew.SetTag("SscrpPostReg --> Updates(&ntryCart)").
			SetErrCode(bcnmafiacommon.E001201998, bcnmafiacommon.E001201998Caus, bcnmafiacommon.E001201998Msg).
			Logs(ntryCart).
			ErrorLogs(err)
		return
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("SscrpPostReg --> Updates(&ntryCart)").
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
			encNew.SetTag("SscrpPostReg --> Create(&dbmlPostSscrpPlans)").
				SetErrCode(bcnmafiacommon.E001701103, bcnmafiacommon.E001701103Caus, bcnmafiacommon.E001701103Msg).
				Logs(dbmlPostSscrpPlans).
				ErrorLogs(err)
			return
		}
		if crdValid.RowsAffected != int64(len(dbmlPostSscrpPlans)) {
			encNew.SetTag("SscrpPostReg --> Create(&dbmlPostSscrpPlans)").
				SetErrCode(bcnmafiacommon.E001701104, bcnmafiacommon.E001701104Caus, bcnmafiacommon.E001701104Msg).
				Logs(dbmlPostSscrpPlans)
			return
		}
		crdValid = nil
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

		postRegistRollbackData bmlmafiassc.PostRegistRollbackData
		s3                     *file.S3InfoForUpdateSingleDir
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 게시물의 첨부파일 및 투표의 첨부파일로 사용될 s3
	s3 = file.NewS3InfoForUpdateSingleDir(useConfig.AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			if postRegistRollbackData.IsMovedFiles {
				PostRegistrationRollback(s3, encNew, &postRegistRollbackData)
			}
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if encNew.ErrCode() != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", encNew.TxSucess(), encNew.Name(), encNew.Error())
			if !encNew.TxSucess() {
				tx.Rollback()
				if postRegistRollbackData.IsMovedFiles {
					PostRegistrationRollback(s3, encNew, &postRegistRollbackData)
				}
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			if postRegistRollbackData.IsMovedFiles {
				PostRegistrationRollback(s3, encNew, &postRegistRollbackData)
			}
			encNew.SetTag("Commit").
				SetErrCode(bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg).
				Logs(txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		encNew.SetTag("tx.Error").
			SetErrCode(bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg).
			ErrorLogs(err)
		return reply, false, encNew.Code(), encNew.Msg()
	}

	utility.RecastStruct(pRequest, &commonReq)
	commonReply = PostRegistration(tx, pMmbInfo, encNew, bcnmafiacart.CartBrdTypeSscrp, s3, commonReq, &postRegistRollbackData)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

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
					on receiver_mi.mmb_reg_id = receiver_mf.mmb_reg_id`, bcnmafiamem.StepAllCompl).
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

type postFileProcessParam struct {
	S3Info        *utility.S3Info
	SrvrTime      time.Time
	CartNo        string                              // 카르텔 번호
	BltnNo        string                              // 게시물 번호
	CartPostRegId string                              // 게시물등록아이디
	MmbRegId      string                              // 요청자회원등록아이디
	ReqPostFile   bmlmafiacart.PostFileForPostChgV120 // 요청첨부파일정보
}

// postFileProcess 일반 게시물첨부파일의 처리
func postFileProcess(tx *gorm.DB, encNew *utility.ErrNCode, pParam postFileProcessParam) (
	destSize1FullUrl, filenameExt string, postFileThumns []dbmlmafiacart.PostFileThumn) {
	var (
		postFileThumn     dbmlmafiacart.PostFileThumn
		postFileBaseThumn dbmlmafiacart.PostFileThumn

		thumbnailBaseInfo MakeThumbnailPostFileImgParam // 생성할 썸네일의 기본정보. 여기에 해상도를 추가하여 생성함수 호출

		filename, ext  string
		destBucketName string
		destDomainUri  string // 버킷이 포함된 s3 domain uri
		destPath       string // uri 제외한 s3를 위한 최종 저장될 경로 - 파일명을 제외한 경로만
		errMsg         string

		err error
	)

	v := pParam.ReqPostFile

	// 일반 게시물의 버킷
	destBucketName = useConfig.AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile]
	// 버킷이 포함된 s3 domain uri
	destDomainUri = utility.MakeBucketDomainUri(destBucketName, useConfig.AwsBucketInfoAwsRegion)
	// 첨부파일의 파일명 가져오기
	filename, ext, err = GetLimitFileNameNExtFromUrl(v.PostFileUrl, 40)
	if err != nil {
		return
	}

	// 첨부파일구분코드 검사
	b, e := ExistComCd(tx, bcnmafiacart.CdGrpIdPostApndFileDv, v.PostApndFileDvCd)
	if !b {
		encNew.SetTag("SscrpPostReg --> v.PostApndFileDvCd").
			SetErrCode(bcnmafiacommon.E001201996, bcnmafiacommon.E001201996Caus, bcnmafiacommon.E001201996Msg).
			ErrorLogs(e)
		return
	}

	// 저장소 파일 처리
	// 파일구분에 따른 경로 분기 : 이미지와 이미지 외로 구분
	if IsSame(v.PostApndFileDvCd, bcnmafiacart.PostApndFileImg) {

		{ // 썸네일 처리
			// 썸네일 디비모델 공통
			postFileBaseThumn.CartPostRegId = pParam.CartPostRegId
			postFileBaseThumn.RegSeq = v.PostApndFileIdx
			// 이미지를 슬라이스 하지 않기 때문에 항상 0임
			postFileBaseThumn.ImgThumnSeq = 0
			postFileBaseThumn.ApndFileDvCd = v.PostApndFileDvCd
			postFileBaseThumn.FileNm = filename + ext
			postFileBaseThumn.Regdt = pParam.SrvrTime
			postFileBaseThumn.Regr = pParam.MmbRegId

			// 썸네일을 저장소에서 가공하고, 데이터베이스에 저장할 모델 생성하여 슬라이스에 적재
			for x, _ := range PostFileImgResolCds {
				// 썸네일 모델 초기화
				postFileThumn.InitPostFileThumn()

				// 생성할 썸네일 정보
				utility.RecastStruct(postFileBaseThumn, &postFileThumn)

				// 해상도 설정
				postFileThumn.ImgResolCd = string(x)

				destPath = path.Join(bcnmafiamem.FileUploadPostFile, // 파일업로드코드
					pParam.CartNo,                  // 카르텔번호
					pParam.BltnNo,                  // 게시번호
					v.PostApndFileDvCd,             // 첨부파일구분코드
					string(x),                      // 이미지해상도코드
					string(bcnmafiacart.ImgSscrpY)) //유료구분코드

				// 썸네일생성함수 파라미터 설정
				thumbnailBaseInfo = MakeThumbnailPostFileImgParam{
					TargetBucketName:   useConfig.AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile],
					TargetFullUrl:      v.PostFileUrl,
					DestBucketName:     destBucketName,
					DestDomainUriNPath: destDomainUri + destPath,
					DestPathNFile:      path.Join(destPath, filename+ext),
					Resolution:         x,
				}

				// 저장소에 해당 첨부파일에 대한 썸네일 생성 및 데이터베이스 모델에 파일의 경로, 사이즈 등의 값을 채워 반환
				err, errMsg = MakeThumbnailPostFileImg(thumbnailBaseInfo, &postFileThumn)
				if err != nil {
					encNew.Logs(errMsg)
					return
				}

				// 반환된 썸네일 데이터 적재
				postFileThumns = append(postFileThumns, postFileThumn)
			}
		}

		// 아래 원본 처리 후 파일이 삭제되기 때문에 썸네일 처리 후 원본처리 해야함!!!!!!!!!!!!!!
		{ // 동일 버킷 내에서의 오브젝트 처리
			// upload file
			destSize1FullUrl, err = pParam.S3Info.MoveObjectName(v.PostFileUrl, "",
				bcnmafiamem.FileUploadPostFile, // 파일업로드코드
				pParam.CartNo,                  // 카르텔번호
				pParam.BltnNo,                  // 게시번호
				v.PostApndFileDvCd,             // 첨부파일구분코드
				bcnmafiacart.ImgSize1)          // 이미지해상도코드(원본)
			if err != nil {
				encNew.SetTag("SscrpPostReg --> s3.S3Info.MoveObjectName()").
					SetErrCode(bcnmafiacommon.E001201082, bcnmafiacommon.E001201082Caus, bcnmafiacommon.E001201082Msg).
					Logs(v.PostFileUrl, "",
						bcnmafiamem.FileUploadPostFile, // 파일업로드코드
						pParam.CartNo,                  // 카르텔번호
						pParam.BltnNo,                  // 게시번호
						v.PostApndFileDvCd,             // 첨부파일구분코드
						filename+ext).                  // 파일명+확장자
					ErrorLogs(err)
				return
			}
		}
	} else {
		{ // 동일 버킷 내에서의 오브젝트 처리
			// upload file
			destSize1FullUrl, err = pParam.S3Info.MoveObjectName(v.PostFileUrl, "",
				bcnmafiamem.FileUploadPostFile, // 파일업로드코드
				pParam.CartNo,                  // 카르텔번호
				pParam.BltnNo,                  // 게시번호
				v.PostApndFileDvCd)             // 첨부파일구분코드
			if err != nil {
				encNew.SetTag("SscrpPostReg --> s3.S3Info.MoveObjectName()").
					SetErrCode(bcnmafiacommon.E001201082, bcnmafiacommon.E001201082Caus, bcnmafiacommon.E001201082Msg).
					Logs(v.PostFileUrl, "",
						bcnmafiamem.FileUploadPostFile, // 파일업로드코드
						pParam.CartNo,                  // 카르텔번호
						pParam.BltnNo,                  // 게시번호
						v.PostApndFileDvCd,             // 첨부파일구분코드
						filename+ext).                  // 파일명+확장자
					ErrorLogs(err)
				return
			}
		}
	}
	return
}

// postFileSscrpProcess 구독 게시물첨부파일의 처리
func postFileSscrpProcess(tx *gorm.DB, encNew *utility.ErrNCode, pParam postFileProcessParam) (
	destSize1FullUrl, filenameExt string, postFileThumns []dbmlmafiacart.PostFileThumn) {
	var (
		postFileThumn     dbmlmafiacart.PostFileThumn
		postFileBaseThumn dbmlmafiacart.PostFileThumn

		thumbnailBaseInfo MakeThumbnailPostFileImgParam // 생성할 썸네일의 기본정보. 여기에 해상도를 추가하여 생성함수 호출

		filename, ext      string
		destBucketName     string
		destDomainUri      string // 버킷이 포함된 s3 domain uri
		destPath           string // uri 제외한 s3를 위한 최종 저장될 경로 - 파일명을 제외한 경로만
		destSize1PathNFile string // uri 제외한 s3를 위한 최종 저장될 경로 - 원본
		errMsg             string

		err error
	)

	v := pParam.ReqPostFile

	// 구독 게시물의 버킷
	destBucketName = useConfig.AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketSscrpFile]
	// 버킷이 포함된 s3 domain uri
	destDomainUri = utility.MakeBucketDomainUri(destBucketName, useConfig.AwsBucketInfoAwsRegion)

	// 첨부파일의 파일명 가져오기
	filename, ext, err = GetLimitFileNameNExtFromUrl(v.PostFileUrl, 40)
	if err != nil {
		return
	}

	// 첨부파일구분코드 검사
	b, e := ExistComCd(tx, bcnmafiacart.CdGrpIdPostApndFileDv, v.PostApndFileDvCd)
	if !b {
		encNew.SetTag("SscrpPostReg --> v.PostApndFileDvCd").
			SetErrCode(bcnmafiacommon.E001201996, bcnmafiacommon.E001201996Caus, bcnmafiacommon.E001201996Msg).
			ErrorLogs(e)
		return
	}

	// 파일구분에 따른 경로 분기 : 이미지와 이미지 외로 구분
	if IsSame(v.PostApndFileDvCd, bcnmafiacart.PostApndFileImg) {
		{ // 원본을 경로 처리 - 이미지와 일반 파일의 경로가 다르기 때문
			// 이미지 : 파일업로드코드	카르텔번호	게시번호	첨부파일구분코드	이미지해상도코드(원본)	유료구분코드
			destSize1PathNFile = path.Join(bcnmafiamem.FileUploadPostFile, // 파일업로드코드
				pParam.CartNo,                  // 카르텔번호
				pParam.BltnNo,                  // 게시번호
				v.PostApndFileDvCd,             // 첨부파일구분코드
				bcnmafiacart.ImgSize1,          // 이미지해상도코드(원본)
				string(bcnmafiacart.ImgSscrpY), // 유료구분코드
				filename+ext)                   // 파일명+확장자
			destSize1FullUrl = destDomainUri + destSize1PathNFile
		}

		{ // 썸네일 처리
			// 썸네일 디비모델 공통
			postFileBaseThumn.CartPostRegId = pParam.CartPostRegId
			postFileBaseThumn.RegSeq = v.PostApndFileIdx
			// 이미지를 슬라이스 하지 않기 때문에 항상 0임
			postFileBaseThumn.ImgThumnSeq = 0
			postFileBaseThumn.ApndFileDvCd = v.PostApndFileDvCd
			postFileBaseThumn.FileNm = filename + ext
			postFileBaseThumn.Regdt = pParam.SrvrTime
			postFileBaseThumn.Regr = pParam.MmbRegId

			// 썸네일을 저장소에서 가공하고, 데이터베이스에 저장할 모델 생성하여 슬라이스에 적재
			for x, _ := range PostFileImgResolCds {
				// 썸네일 모델 초기화
				postFileThumn.InitPostFileThumn()

				// 생성할 썸네일 정보
				utility.RecastStruct(postFileBaseThumn, &postFileThumn)

				destPath = path.Join(bcnmafiamem.FileUploadPostFile, // 파일업로드코드
					pParam.CartNo,                  // 카르텔번호
					pParam.BltnNo,                  // 게시번호
					v.PostApndFileDvCd,             // 첨부파일구분코드
					string(x),                      // 이미지해상도코드
					string(bcnmafiacart.ImgSscrpY)) //유료구분코드

				// 썸네일생성함수 파라미터 설정
				thumbnailBaseInfo = MakeThumbnailPostFileImgParam{
					TargetBucketName:   useConfig.AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile],
					TargetFullUrl:      v.PostFileUrl,
					DestBucketName:     destBucketName,
					DestDomainUriNPath: destDomainUri + destPath,
					DestPathNFile:      path.Join(destPath, filename+ext),
					Resolution:         x,
				}

				// 저장소에 해당 첨부파일에 대한 썸네일 생성 및 데이터베이스 모델에 파일의 경로, 사이즈 등의 값을 채워 반환
				err, errMsg = MakeThumbnailPostFileImg(thumbnailBaseInfo, &postFileThumn)
				if err != nil {
					encNew.Logs(errMsg)
					return
				}

				// 반환된 썸네일 데이터 적재
				postFileThumns = append(postFileThumns, postFileThumn)
			}
		}
	} else {
		{ // 원본을 경로 처리 - 이미지와 일반 파일의 경로가 다르기 때문
			// 그외 : 파일업로드코드	카르텔번호	게시번호	첨부파일구분코드	유료구분코드
			destSize1PathNFile = path.Join(bcnmafiamem.FileUploadPostFile, // 파일업로드코드
				pParam.CartNo,                  // 카르텔번호
				pParam.BltnNo,                  // 게시번호
				v.PostApndFileDvCd,             // 첨부파일구분코드
				string(bcnmafiacart.ImgSscrpY), // 유료구분코드
				filename+ext)                   // 파일명+확장자
			destSize1FullUrl = destDomainUri + destSize1PathNFile
		}
	}

	{ // 원본파일의 저장
		_, err = pParam.S3Info.CopyObjectToDifferentBucket(v.PostFileUrl, destSize1PathNFile, destBucketName)
		if err != nil {
			encNew.SetTag("SscrpPostReg --> CopyObject()").
				SetErrCode(bcncommon.E000100009, bcncommon.E000100009Caus, bcncommon.E000100009Msg).
				ErrorLogs(err)
			return
		}
	}
	return
}

// PostEdit 게시물 수정 통합
// Description : encNew가 nil 이면 오류 발생함에 유의. 요청파라미터 및 반환값은 게시물 등록과 동일함.  함수파라미터에 게시판 유형에 따라 처리됨.
// pBrdTypCd : 호출하는 API가 어떤 게시판 종류인지의 코드
func PostEdit(tx *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, encNew *utility.ErrNCode, pBrdTypCd string, s3 *file.S3InfoForUpdateSingleDir, pRequest bmlmafiassc.PostEditReq) (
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

		cartPost           dbmlmafiacart.CartPost
		sscrpPlan          dbmlmafiassc.SscrpPlan
		postSscrpPlans     []dbmlmafiassc.SscrpPlan
		dbmlPostSscrpPlans []dbmlmafiassc.PostSscrpPlan
		postFile           dbmlmafiacart.PostFile
		postFiles          []dbmlmafiacart.PostFile

		sscrpPlansOfPost []dbmlmafiassc.SscrpPlan // 게시물의 구독 플랜

		delDbmlPostSscrpPlans []dbmlmafiassc.PostSscrpPlan // 삭제할 게시물구독플랜 목록
		addDbmlPostSscrpPlans []dbmlmafiassc.PostSscrpPlan // 추가할 게시물구독플랜 목록
		addPostSscrpPlans     []string                     // 추가할 구독플랜번호 목록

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
	IsThatBoard(bcnmafiacart.BrdTypes(pBrdTypCd), myDbmlCartBrd.BrdTypCd, encNew)
	if encNew.ErrCode() != nil {
		return
	}

	// 비회원이고 공개되지 않은 게시판이라면 오류메시지 반환
	if !getJoinedYNCart(myDbmlMmbNtryCartInfo.CartNtryStCd) && IsFalse(myDbmlCartBrd.RlseYn) {
		encNew.SetTag("SscrpPostReg --> RlseYn").
			SetErrCode(bcnmafiacommon.E001201119, bcnmafiacommon.E001201119Caus, bcnmafiacommon.E001201119Msg).
			Logs(myDbmlMmbNtryCartInfo, myDbmlCartBrd).
			ErrorLogs(err)
		return
	}

	// 첨부파일 유무
	existsFile = IsTrue(pRequest.FileApndYn)
	// 플랜 유무 : 구독 게시판이라면 플랜이 필수
	existsPlan = IsSame(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp)

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(tx)

	// 첨부파일 누락
	if existsFile {
		if len(pRequest.PostFileList) < 1 {
			encNew.SetTag("SscrpPostReg --> len(pRequest.PostFileList)").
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
			encNew.SetTag("SscrpPostReg --> len(pRequest.PostSscrpPlanList)").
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
			encNew.SetTag("SscrpPostReg --> Find(&postSscrpPlans)").
				SetErrCode(bcnmafiacommon.E001701101, bcnmafiacommon.E001701101Caus, bcnmafiacommon.E001701101Msg).
				Logs("sscrpPlan", sscrpPlan).
				Logs("postSscrpPlans", postSscrpPlans).
				ErrorLogs(err)
			return
		}
		if crdValid.RowsAffected < 1 {
			encNew.SetTag("SscrpPostReg --> Find(&postSscrpPlans)").
				SetErrCode(bcnmafiacommon.E001701102, bcnmafiacommon.E001701102Caus, bcnmafiacommon.E001701102Msg).
				Logs("sscrpPlan", sscrpPlan).
				Logs("postSscrpPlans", postSscrpPlans).
				ErrorLogs(err)
			return
		}
		encNew.Logging("SscrpPostReg --> Find(&postSscrpPlans)", pRequest.PostSscrpPlanList, postSscrpPlans)
	}

	// 기존 게시물 조회
	cartPost.CartBrdRegId = myDbmlCartBrd.CartBrdRegId
	cartPost.BltnNo = pRequest.BltnNo
	crdValid = tx.Find(&cartPost, cartPost)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("SscrpPostChg --> Find(&cartPost)").
			SetErrCode(bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg).
			Logs("cartPost", cartPost).
			ErrorLogs(err)
		return
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("SscrpPostChg --> Find(&cartPost)").
			SetErrCode(bcnmafiacommon.E001201016, bcnmafiacommon.E001201016Caus, bcnmafiacommon.E001201016Msg).
			Logs("cartPost", cartPost).
			ErrorLogs(err)
		return
	}

	// 게시물 상태에 따른 오류 처리
	enc = getErrorMsgForCartPostStV110(pMmbInfo, cartPost.CartPostRegId, cartPost.PostStCd)
	utility.EncConverter(enc, encNew)
	if encNew.ErrCode() != nil {
		return
	}

	// 자신의 글인지 확인
	if strings.Compare(cartPost.Regr, pMmbInfo.MmbRegId) != 0 {
		encNew.SetTag("SscrpPostChg --> Compare(cartPost.Regr, pMmbInfo.MmbRegId)").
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
			encNew.SetTag("SscrpPostChg --> Find(&postFile)").
				SetErrCode(bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg).
				ErrorLogs(err)
			return
		}
		crdValid = nil

		var (
			destFullUrl string // 데이터베이스를 위한 최종 저장될 경로 - 원본
			existsFile  bool   // 기존 첨부파일이 요청정보에 없는지 확인하기 위함. 있으면 true
			filenameExt string

			postCreateFile       dbmlmafiacart.PostFile
			postCreateFiles      []dbmlmafiacart.PostFile // 요청정보와 기존 게시물파일 비교 신규파일목록
			postMergedFile       dbmlmafiacart.PostFile
			postMergedFiles      []dbmlmafiacart.PostFile // 요청정보와 기존 게시물파일 비교 수정파일목록
			postDeleteFiles      []dbmlmafiacart.PostFile // 기존 게시물파일에서 삭제파일목록
			latestFiles          []dbmlmafiacart.PostFile
			postFileThumns       []dbmlmafiacart.PostFileThumn
			postFileMergedThumns []dbmlmafiacart.PostFileThumn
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
						encNew.SetTag("SscrpPostReg --> v.PostApndFileDvCd").
							SetErrCode(bcnmafiacommon.E001201996, bcnmafiacommon.E001201996Caus, bcnmafiacommon.E001201996Msg).
							ErrorLogs(e)
						return
					}

					postMergedFile.InitPostFile()
					// 이번 순번과 동일한 정렬번호면 수정
					if IsSame(pf.RegSeq, reqPostFile.PostApndFileChgBefIdx) {
						existsFile = true

						// 파일의 변경이 없는지 확인
						if IsSame(pf.FileLogicPath, reqPostFile.PostFileUrl) {
							// 데이터베이스의 순번과 비교시 변경된 경우
							if !IsSame(pf.RegSeq, reqPostFile.PostApndFileIdx) {
								// 요청의 이전번호 순번과 데이터베이스의 순번과 일치하지 않으면 뭔가 이상한 것임. 프로세스 종료
								if !IsSame(pf.RegSeq, reqPostFile.PostApndFileChgBefIdx) {
									encNew.SetTag("SscrpPostChg --> Find(&sscrpPlansOfPost)").
										SetErrCode(bcnmafiacommon.E001701113, bcnmafiacommon.E001701113Caus, bcnmafiacommon.E001701113Msg).
										Logs("sscrpPlansOfPost", sscrpPlansOfPost).
										ErrorLogs(errors.New(bcnmafiacommon.E001701113Caus), sscrpPlansOfPost)
									return
								}

								// 순번만 요청정보의 것으로 변경.
								postMergedFile = pf
								// 이전 순번과 비교할 필요도 없음.
								postMergedFile.RegSeq = reqPostFile.PostApndFileIdx
							}
						} else {
							// 파일이 변경되어 데이터 merge
							// 구독게시물 여부에 따른 분기.
							if existsPlan {
								destFullUrl, filenameExt, postFileThumns = postFileSscrpProcess(tx, encNew, postFileProcessParam{
									S3Info:        s3.S3Info,
									SrvrTime:      srvrTime,
									CartNo:        myDbmlCart.CartNo, // 카르텔번호
									BltnNo:        cartPost.BltnNo,   // 게시번호
									CartPostRegId: cartPost.CartPostRegId,
									MmbRegId:      pMmbInfo.MmbRegId,
									ReqPostFile:   reqPostFile,
								})
							} else {
								destFullUrl, filenameExt, postFileThumns = postFileProcess(tx, encNew, postFileProcessParam{
									S3Info:        s3.S3Info,
									SrvrTime:      srvrTime,
									CartNo:        myDbmlCart.CartNo, // 카르텔번호
									BltnNo:        cartPost.BltnNo,   // 게시번호
									CartPostRegId: cartPost.CartPostRegId,
									MmbRegId:      pMmbInfo.MmbRegId,
									ReqPostFile:   reqPostFile,
								})
							}
							postFileMergedThumns = concatTwoSlice(postFileMergedThumns, postFileThumns)
							postFileThumns = []dbmlmafiacart.PostFileThumn{}

							utility.RecastStruct(pf, &postMergedFile)
							postMergedFile.CartPostRegId = cartPost.CartPostRegId
							postMergedFile.RegSeq = reqPostFile.PostApndFileIdx
							postMergedFile.ApndFileDvCd = reqPostFile.PostApndFileDvCd
							postMergedFile.FileLogicPath = destFullUrl
							postMergedFile.FileNm = filenameExt
							postMergedFile.Regdt = srvrTime
							postMergedFile.Regr = pMmbInfo.MmbRegId
						}
						postMergedFiles = append(postMergedFiles, postMergedFile)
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

				// 신규 여부를 확인하기 위해 기존 첨부파일에 존재하는지 확인
				for _, pf := range postFiles {
					if IsSame(pf.RegSeq, reqPostFile.PostApndFileChgBefIdx) {
						existsFile = true
					}
				}

				// 요청 첨부파일이 기존 첨부파일 목록에 일치하는 정렬번호가 없다면 이 기존 파일은 신규
				if !existsFile {
					// 구독게시물 여부에 따른 분기.
					if existsPlan {
						destFullUrl, filenameExt, postFileThumns = postFileSscrpProcess(tx, encNew, postFileProcessParam{
							S3Info:        s3.S3Info,
							SrvrTime:      srvrTime,
							CartNo:        myDbmlCart.CartNo, // 카르텔번호
							BltnNo:        cartPost.BltnNo,   // 게시번호
							CartPostRegId: cartPost.CartPostRegId,
							MmbRegId:      pMmbInfo.MmbRegId,
							ReqPostFile:   reqPostFile,
						})
					} else {
						destFullUrl, filenameExt, postFileThumns = postFileProcess(tx, encNew, postFileProcessParam{
							S3Info:        s3.S3Info,
							SrvrTime:      srvrTime,
							CartNo:        myDbmlCart.CartNo, // 카르텔번호
							BltnNo:        cartPost.BltnNo,   // 게시번호
							CartPostRegId: cartPost.CartPostRegId,
							MmbRegId:      pMmbInfo.MmbRegId,
							ReqPostFile:   reqPostFile,
						})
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
				}
			}
		}

		// 삭제할 파일 디비삭제
		crdValid = tx.Delete(&postDeleteFiles)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("SscrpPostChg --> Delete(&postDeleteFiles)").
				SetErrCode(bcnmafiacommon.E001201155, bcnmafiacommon.E001201155Caus, bcnmafiacommon.E001201155Msg).
				Logs("sscrpPlansOfPost", sscrpPlansOfPost).
				ErrorLogs(err)
			return
		}
		if crdValid.RowsAffected < int64(len(postDeleteFiles)) {
			encNew.SetTag("SscrpPostChg --> Delete(&postDeleteFiles)").
				SetErrCode(bcnmafiacommon.E001201156, bcnmafiacommon.E001201156Caus, bcnmafiacommon.E001201156Msg).
				Logs("sscrpPlansOfPost", sscrpPlansOfPost)
			return
		}

		// 최종 병합된 파일목록 디비업데이트
		latestFiles = concatTwoSlice(postMergedFiles, postCreateFiles)
		crdValid = tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(&latestFiles)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("SscrpPostChg --> Create(&latestFiles)").
				SetErrCode(bcnmafiacommon.E001701114, bcnmafiacommon.E001701114Caus, bcnmafiacommon.E001701114Msg).
				Logs("sscrpPlansOfPost", sscrpPlansOfPost).
				ErrorLogs(err)
			return
		}

		// 썸네일 디비업데이트
	}

	if existsPlan {
		// 게시물의 플랜 목록 조회
		crdValid = tx.Table(`(select * from sscrp_plan where cart_reg_id = ? and sscrp_plan_st_cd = ?) sscrp_plan`, myDbmlCart.CartRegId, bcnmafiacart.SscrpPlanStSale).
			Joins(`inner join (select * from post_sscrp_plan where cart_post_reg_id = ?) psp
							on psp.sscrp_plan_reg_id = sscrp_plan.sscrp_plan_reg_id`, cartPost.CartPostRegId).
			Find(&sscrpPlansOfPost)
		err = crdValid.Error
		if err != nil {
			encNew.SetTag("SscrpPostChg --> Find(&sscrpPlansOfPost)").
				SetErrCode(bcnmafiacommon.E001701101, bcnmafiacommon.E001701101Caus, bcnmafiacommon.E001701101Msg).
				Logs("sscrpPlansOfPost", sscrpPlansOfPost).
				ErrorLogs(err)
			return
		}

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
			crdValid = tx.Select(`sscrp_plan.sscrp_plan_reg_id, ?, ?, ?`, cartPost.CartPostRegId, srvrTime, pMmbInfo.MmbRegId).
				Find(&addDbmlPostSscrpPlans, addPostSscrpPlans)
			err = crdValid.Error
			if err != nil {
				encNew.SetTag("SscrpPostChg --> Find(&addDbmlPostSscrpPlans)").
					SetErrCode(bcnmafiacommon.E001701105, bcnmafiacommon.E001701105Caus, bcnmafiacommon.E001701105Msg).
					Logs("addPostSscrpPlans", addPostSscrpPlans).
					Logs("addDbmlPostSscrpPlans", addDbmlPostSscrpPlans).
					ErrorLogs(err)
				return
			}
			if crdValid.RowsAffected < 1 {
				encNew.SetTag("SscrpPostChg --> Find(&addDbmlPostSscrpPlans)").
					SetErrCode(bcnmafiacommon.E001701106, bcnmafiacommon.E001701106Caus, bcnmafiacommon.E001701106Msg).
					Logs("addPostSscrpPlans", addPostSscrpPlans).
					Logs("addDbmlPostSscrpPlans", addDbmlPostSscrpPlans).
					ErrorLogs(err)
				return
			}
			encNew.Logging("SscrpPostChg --> Find(&addDbmlPostSscrpPlans)", pRequest.PostSscrpPlanList, addDbmlPostSscrpPlans)
		}

		// 플랜게시물 테이블에서 삭제할 플랜 처리
		if len(delDbmlPostSscrpPlans) > 0 {
			crdValid = tx.Delete(&delDbmlPostSscrpPlans)
			err = crdValid.Error
			if err != nil {
				encNew.SetTag("SscrpPostChg --> Delete(&delDbmlPostSscrpPlans)").
					SetErrCode(bcnmafiacommon.E001701103, bcnmafiacommon.E001701103Caus, bcnmafiacommon.E001701103Msg).
					Logs(err)
				return
			}
			if crdValid.RowsAffected != int64(len(delDbmlPostSscrpPlans)) {
				encNew.SetTag("SscrpPostChg --> Delete(&delDbmlPostSscrpPlans)").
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
				encNew.SetTag("SscrpPostChg --> Create(&addDbmlPostSscrpPlans)").
					SetErrCode(bcnmafiacommon.E001701103, bcnmafiacommon.E001701103Caus, bcnmafiacommon.E001701103Msg).
					Logs(err)
				return
			}
			if crdValid.RowsAffected != int64(len(dbmlPostSscrpPlans)) {
				encNew.SetTag("SscrpPostChg --> Create(&addDbmlPostSscrpPlans)").
					SetErrCode(bcnmafiacommon.E001701104, bcnmafiacommon.E001701104Caus, bcnmafiacommon.E001701104Msg).
					Logs(dbmlPostSscrpPlans)
				return
			}
			crdValid = nil
		}
	}

	//-- 게시물 등록
	//cartPost.CartPostRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdPost, bcnmafiacart.SuffixRegIdPost)
	//cartPost.CartBrdRegId = myDbmlCartBrd.CartBrdRegId
	//cartPost.PrtsCartPostRegId = ""
	//cartPost.PostLvl = 0
	//cartPost.MmbRegId = pMmbInfo.MmbRegId
	//cartPost.BltnNo = utility.MakeBizNumber(bcnmafiacart.PrefixString, bcnmafiacart.SuffixNumber)
	//cartPost.Title = &sql.NullString{}
	cartPost.Ctt = pRequest.PostCtt
	//cartPost.PostStCd = bcnmafiacart.CartPosting
	cartPost.FileApndYn = pRequest.FileApndYn
	cartPost.FileTotCnt = int64(len(pRequest.PostFileList))
	//cartPost.ComentTotCnt = 0
	//cartPost.Regdt = srvrTime
	//cartPost.Regr = pMmbInfo.MmbRegId
	cartPost.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	cartPost.Modifr = sql.NullString{String: pMmbInfo.MmbRegId, Valid: true}
	cartPost.ComentWrtgYn = bcnmafiacart.FlagY // UI상 댓글작성여부를 받는 순단이 없으므로 기본적으로 Y로 할당. 단 공지사항은 댓글작성여부를 받으므로 공지사항 등록 API에서 댓글여부를 저장해야 함.
	cartPost.SscrpPostInqYn = pRequest.BdyRlseYn
	cartPost.SscrpComentInqYn = pRequest.ComentRlseYn
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SscrpPostChg --> Updates(&cartPost)", cartPost)

	crdValid = tx.Updates(&cartPost)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("SscrpPostChg --> Updates(&cartPost)").
			SetErrCode(bcnmafiacommon.E001201082, bcnmafiacommon.E001201082Caus, bcnmafiacommon.E001201082Msg).
			Logs(cartPost).
			ErrorLogs(err)
		return
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("SscrpPostChg --> Updates(&cartPost)").
			SetErrCode(bcnmafiacommon.E001201083, bcnmafiacommon.E001201083Caus, bcnmafiacommon.E001201083Msg).
			Logs(cartPost)
		return
	}
	crdValid = nil

	//-- 첨부파일 여부에 따른 첨부파일 등록
	//enc = changePostFiles(tx, pMmbInfo, cartPost, postFiles, pRequest.FileApndYn, pRequest.PostFileList, &isMovedFiles)
	//utility.EncConverter(enc, encNew)
	//if encNew.ErrCode() != nil {
	//	return
	//}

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

// PostEdit_old 게시물 수정 통합
// Description : encNew가 nil 이면 오류 발생함에 유의. 요청파라미터 및 반환값은 게시물 등록과 동일함.  함수파라미터에 게시판 유형에 따라 처리됨.
// pBrdTypCd : 호출하는 API가 어떤 게시판 종류인지의 코드
func PostEdit_old(tx *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, encNew *utility.ErrNCode, pBrdTypCd string, pRequest bmlmafiassc.PostEditReq) (reply bmlmafiassc.PostEditReply) {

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
		dbmlPostSscrpPlans []dbmlmafiassc.PostSscrpPlan
		postFile           dbmlmafiacart.PostFile
		postFiles          []dbmlmafiacart.PostFile
		postFileThumn      dbmlmafiacart.PostFileThumn
		postFileThumns     []dbmlmafiacart.PostFileThumn

		sscrpPlansOfPost []dbmlmafiassc.SscrpPlan // 게시물의 구독 플랜

		delDbmlPostSscrpPlans []dbmlmafiassc.PostSscrpPlan // 삭제할 게시물구독플랜 목록
		addDbmlPostSscrpPlans []dbmlmafiassc.PostSscrpPlan // 추가할 게시물구독플랜 목록
		addPostSscrpPlans     []string                     // 추가할 구독플랜번호 목록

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

	// 회원여부 및 카르텔 가입여부를 확인하고 카르텔, 카르텔 가입정보, 카르텔 운영자정보, 권한 그룹을 조회한 후 구독 게시물 조회 권한을 확인
	getCartNBrdNEntryCheckPostAuth(tx, pMmbInfo, encNew, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.AuthTyChg,
		&myDbmlCart, &myDbmlMmbNtryCartInfo, &myDbmlCartBrd, &myDbmlMmbNtryCartAdminInfo, &myDbmlCartMmbGrd, &myDbmlCartBrdAuthInfo, &myDbmlSscrpPlan, &myDbmlMmbSscrpPlan)
	if encNew.ErrCode() != nil {
		return
	}

	// 호출된 API의 게시판 종류(pBrdTypCd)가 요청의 게시물이 속한 게시판 종류와 다를 때 오류 처리
	IsThatBoard(bcnmafiacart.BrdTypes(pBrdTypCd), myDbmlCartBrd.BrdTypCd, encNew)
	if encNew.ErrCode() != nil {
		return
	}

	// 플랜 누락
	if len(pRequest.PostSscrpPlanList) < 1 {
		encNew.SetTag("SscrpPostChg --> len(pRequest.PostSscrpPlanList)").
			SetErrCode(bcnmafiacommon.E000499997, bcnmafiacommon.E000499997Caus, bcnmafiacommon.E000499997Msg).
			Logs("pRequest.PostSscrpPlanList", pRequest.PostSscrpPlanList)
		return
	}

	existsFile = IsTrue(pRequest.FileApndYn)
	existsPlan = strings.Compare(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp) == 0

	// 첨부파일 누락
	if IsTrue(pRequest.FileApndYn) {
		if len(pRequest.PostFileList) < 1 {
			encNew.SetTag("SscrpPostChg --> len(pRequest.PostFileList)").
				SetErrCode(bcnmafiacommon.E000499997, bcnmafiacommon.E000499997Caus, bcnmafiacommon.E000499997Msg).
				Logs("pRequest.FileApndYn", pRequest.FileApndYn).
				Logs("pRequest.PostFileList", pRequest.PostFileList)
			return
		}
	}

	// 해당 게시물이 존재하는지 확인 후 없다면, "존재하지 않는 게시물입니다." 오류를 전달해야 함.
	// 게시물 상태 : 게시중
	err = tx.Table(`(select * from cart_post where bltn_no = ? and post_st_cd = ?) cart_post`, pRequest.BltnNo, bcnmafiacart.CartPosting).
		// 게시판 상태 : 사용중
		Joins(`inner join (select * from cart_brd where brd_no = ? and brd_st_cd = ?) cart_brd
					on cart_brd.cart_brd_reg_id = cart_post.cart_brd_reg_id`, pRequest.BrdNo, bcnmafiacart.CartBrdUsing).
		// 카르텔 상태 운영중
		Joins(`inner join (select * from cart where cart_no = ? and cart_st_cd = ?) cart
					on cart.cart_reg_id = cart_brd.cart_reg_id`, pRequest.CartNo, bcnmafiacart.CartUsing).
		Joins(`left join (select * from mmb_ntry_cart_info where cart_reg_id = ? and mmb_reg_id = ?) mnci
					on mnci.cart_reg_id = cart.cart_reg_id`, myDbmlCart.CartRegId, pMmbInfo.MmbRegId).
		// 카르텔 회원의 그룹에 따른 게시판 권한
		Joins(`inner join (select * from cart_brd_auth_info where chg = ?) cbai
					on cbai.cart_brd_reg_id = cart_brd.cart_brd_reg_id
					and cbai.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`, bcnmafiacart.FlagY).
		Find(&cartPost).Error
	if err != nil {
		encNew.SetTag("SscrpPostChg --> Find(&cartPost)").
			SetErrCode(bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg).
			Logs("cartPost", cartPost).
			ErrorLogs(err)
		return
	}
	// 게시물 상태에 따른 오류 처리
	enc = getErrorMsgForCartPostStV110(pMmbInfo, cartPost.CartPostRegId, cartPost.PostStCd)
	utility.EncConverter(enc, encNew)
	if encNew.ErrCode() != nil {
		encNew.Logging("PostChg --> getErrorMsgForCartPostStV110()", cartPost, encNew.ErrCode())
		utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "PostChg --> getErrorMsgForCartPostStV110()", enc.Error())
		return
	}

	// 자신의 글인지 확인
	if strings.Compare(cartPost.Regr, pMmbInfo.MmbRegId) != 0 {
		encNew.SetTag("SscrpPostChg --> Compare(cartPost.Regr, pMmbInfo.MmbRegId)").
			SetErrCode(bcnmafiacommon.E001201089, bcnmafiacommon.E001201089Caus, bcnmafiacommon.E001201089Msg).
			Logs(cartPost.Regr, pMmbInfo.MmbRegId, strings.Compare(cartPost.Regr, pMmbInfo.MmbRegId))
		return
	}

	cartPost.CartBrdRegId = myDbmlCartBrd.CartBrdRegId
	cartPost.BltnNo = pRequest.BltnNo
	crdValid = tx.Find(&cartPost, cartPost)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("SscrpPostChg --> Find(&cartPost)").
			SetErrCode(bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg).
			Logs("cartPost", cartPost).
			ErrorLogs(err)
		return
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("SscrpPostChg --> Find(&cartPost)").
			SetErrCode(bcnmafiacommon.E001201016, bcnmafiacommon.E001201016Caus, bcnmafiacommon.E001201016Msg).
			Logs("cartPost", cartPost).
			ErrorLogs(err)
		return
	}
	// 게시물 상태에 따른 오류 처리
	enc = getErrorMsgForCartPostStV110(pMmbInfo, cartPost.CartPostRegId, cartPost.PostStCd)
	utility.EncConverter(enc, encNew)
	if encNew.ErrCode() != nil {
		return
	}
	// 게시판 권한 확인
	_, enc = getCartNBrdNEntryNAdmnInfo(tx, pMmbInfo, pRequest.CartNo, pRequest.BrdNo, bcnmafiacart.CartMngAuthTyBrdCre)
	utility.EncConverter(enc, encNew)
	if encNew.ErrCode() != nil {
		// 자신의 글인지 확인
		if strings.Compare(cartPost.Regr, pMmbInfo.MmbRegId) != 0 {
			encNew.SetTag("SscrpPostChg --> getCartNBrdNEntryNAdmnInfo()").
				SetErrCode(bcnmafiacommon.E001201089, bcnmafiacommon.E001201089Caus, bcnmafiacommon.E001201089Msg).
				Logs("cartPost", cartPost)
			return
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

	if existsFile {

		// 구독이면 파일 조회부터 일반과 달리 해야함. 구독파일에는 경로가 없고 조합해야 하기 때문에....
		// 게시물 공지사항 구독 게시물의 수정 요청정보가 조회때와 동일하게 변경되어야 함....
		// 그래서 아래 로직이 유효하지 않음
		if IsSame(myDbmlCartBrd.BrdTypCd, bcnmafiacart.CartBrdTypeSscrp) {

		} else {

			// 구독이 아니면 기존 로직으로 검사
			// 게시물의 첨부파일 조회 - 첨부파일 동일 여부 확인 및 첨부파일 변경시 사용
			postFile.InitPostFile()
			postFile.CartPostRegId = cartPost.CartPostRegId
			crdValid = tx.Find(&postFiles, &postFile)
			err = crdValid.Error
			if err != nil {
				encNew.SetTag("SscrpPostChg --> Find(&postFile)").
					SetErrCode(bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg).
					ErrorLogs(err)
				return
			}
			crdValid = nil

			// upsert 전 이미 동일한 값으로 등록되어 있는지 확인. 값이 같을 경우 crdValid.RowsAffected = 0 으로 오류 발생하기 전에 체크
			if strings.Compare(cartPost.Ctt, pRequest.PostCtt) == 0 &&
				strings.Compare(cartPost.FileApndYn, pRequest.FileApndYn) == 0 &&
				strings.Compare(cartPost.SscrpPostInqYn, pRequest.BdyRlseYn) == 0 &&
				strings.Compare(cartPost.SscrpComentInqYn, pRequest.ComentRlseYn) == 0 &&
				cartPost.FileTotCnt == int64(len(pRequest.PostFileList)) {
				// 첨부파일 동일 여부 검사
				var sameCnt int
				// 요청의 첨부파일과 동일한 파일을 카운팅
				for _, v := range pRequest.PostFileList {
					for _, w := range postFiles {
						if strings.Compare(w.FileLogicPath, v.PostFileUrl) == 0 {
							sameCnt++
							break
						}
					}
				}
				// 게시물의 첨부파일 수와 동일하면 변경된 사항이 없으므로 오류
				if sameCnt == len(postFiles) {
					encNew.SetTag("SscrpPostChg --> sameCnt == len(postFiles)").
						SetErrCode(bcnmafiacommon.E001201997, bcnmafiacommon.E001201997Caus, bcnmafiacommon.E001201997Msg)
					return
				}
			}

			// 첨부파일썸네일 동일파일 등록여부 확인
			postFileThumn.CartPostRegId = cartPost.CartPostRegId
			crdValid = tx.Find(&postFileThumns)
			err = crdValid.Error
			if err != nil {
				encNew.SetTag("SscrpPostChg --> Find(&postFile)").
					SetErrCode(bcnmafiacommon.E001201165, bcnmafiacommon.E001201165Caus, bcnmafiacommon.E001201165Msg).
					ErrorLogs(err)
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
			encNew.SetTag("SscrpPostChg --> Find(&sscrpPlansOfPost)").
				SetErrCode(bcnmafiacommon.E001701101, bcnmafiacommon.E001701101Caus, bcnmafiacommon.E001701101Msg).
				Logs("sscrpPlansOfPost", sscrpPlansOfPost).
				ErrorLogs(err)
			return
		}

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

		// DB 시간 조회
		srvrTime, _ = utility.GetSrvrTime(tx)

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
			crdValid = tx.Select(`sscrp_plan.sscrp_plan_reg_id, ?, ?, ?`, cartPost.CartPostRegId, srvrTime, pMmbInfo.MmbRegId).
				Find(&addDbmlPostSscrpPlans, addPostSscrpPlans)
			err = crdValid.Error
			if err != nil {
				encNew.SetTag("SscrpPostChg --> Find(&addDbmlPostSscrpPlans)").
					SetErrCode(bcnmafiacommon.E001701105, bcnmafiacommon.E001701105Caus, bcnmafiacommon.E001701105Msg).
					Logs("addPostSscrpPlans", addPostSscrpPlans).
					Logs("addDbmlPostSscrpPlans", addDbmlPostSscrpPlans).
					ErrorLogs(err)
				return
			}
			if crdValid.RowsAffected < 1 {
				encNew.SetTag("SscrpPostChg --> Find(&addDbmlPostSscrpPlans)").
					SetErrCode(bcnmafiacommon.E001701106, bcnmafiacommon.E001701106Caus, bcnmafiacommon.E001701106Msg).
					Logs("addPostSscrpPlans", addPostSscrpPlans).
					Logs("addDbmlPostSscrpPlans", addDbmlPostSscrpPlans).
					ErrorLogs(err)
				return
			}
			encNew.Logging("SscrpPostChg --> Find(&addDbmlPostSscrpPlans)", pRequest.PostSscrpPlanList, addDbmlPostSscrpPlans)
		}

		// 플랜게시물 테이블에서 삭제할 플랜 처리
		if len(delDbmlPostSscrpPlans) > 0 {
			crdValid = tx.Delete(&delDbmlPostSscrpPlans)
			err = crdValid.Error
			if err != nil {
				encNew.SetTag("SscrpPostChg --> Delete(&delDbmlPostSscrpPlans)").
					SetErrCode(bcnmafiacommon.E001701103, bcnmafiacommon.E001701103Caus, bcnmafiacommon.E001701103Msg).
					Logs(err)
				return
			}
			if crdValid.RowsAffected != int64(len(delDbmlPostSscrpPlans)) {
				encNew.SetTag("SscrpPostChg --> Delete(&delDbmlPostSscrpPlans)").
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
				encNew.SetTag("SscrpPostChg --> Create(&addDbmlPostSscrpPlans)").
					SetErrCode(bcnmafiacommon.E001701103, bcnmafiacommon.E001701103Caus, bcnmafiacommon.E001701103Msg).
					Logs(err)
				return
			}
			if crdValid.RowsAffected != int64(len(dbmlPostSscrpPlans)) {
				encNew.SetTag("SscrpPostChg --> Create(&addDbmlPostSscrpPlans)").
					SetErrCode(bcnmafiacommon.E001701104, bcnmafiacommon.E001701104Caus, bcnmafiacommon.E001701104Msg).
					Logs(dbmlPostSscrpPlans)
				return
			}
			crdValid = nil
		}
	}

	//-- 게시물 등록
	//cartPost.CartPostRegId = utility.MakeBizID(bcnmafiacart.PrefixRegIdPost, bcnmafiacart.SuffixRegIdPost)
	//cartPost.CartBrdRegId = myDbmlCartBrd.CartBrdRegId
	//cartPost.PrtsCartPostRegId = ""
	//cartPost.PostLvl = 0
	//cartPost.MmbRegId = pMmbInfo.MmbRegId
	//cartPost.BltnNo = utility.MakeBizNumber(bcnmafiacart.PrefixString, bcnmafiacart.SuffixNumber)
	//cartPost.Title = &sql.NullString{}
	cartPost.Ctt = pRequest.PostCtt
	//cartPost.PostStCd = bcnmafiacart.CartPosting
	cartPost.FileApndYn = pRequest.FileApndYn
	cartPost.FileTotCnt = int64(len(pRequest.PostFileList))
	//cartPost.ComentTotCnt = 0
	//cartPost.Regdt = srvrTime
	//cartPost.Regr = pMmbInfo.MmbRegId
	cartPost.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	cartPost.Modifr = sql.NullString{String: pMmbInfo.MmbRegId, Valid: true}
	cartPost.ComentWrtgYn = bcnmafiacart.FlagY // UI상 댓글작성여부를 받는 순단이 없으므로 기본적으로 Y로 할당. 단 공지사항은 댓글작성여부를 받으므로 공지사항 등록 API에서 댓글여부를 저장해야 함.
	cartPost.SscrpPostInqYn = pRequest.BdyRlseYn
	cartPost.SscrpComentInqYn = pRequest.ComentRlseYn
	utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "SscrpPostChg --> Updates(&cartPost)", cartPost)

	crdValid = tx.Updates(&cartPost)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("SscrpPostChg --> Updates(&cartPost)").
			SetErrCode(bcnmafiacommon.E001201082, bcnmafiacommon.E001201082Caus, bcnmafiacommon.E001201082Msg).
			Logs(cartPost).
			ErrorLogs(err)
		return
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("SscrpPostChg --> Updates(&cartPost)").
			SetErrCode(bcnmafiacommon.E001201083, bcnmafiacommon.E001201083Caus, bcnmafiacommon.E001201083Msg).
			Logs(cartPost)
		return
	}
	crdValid = nil

	//-- 첨부파일 여부에 따른 첨부파일 등록
	//enc = changePostFiles(tx, pMmbInfo, cartPost, postFiles, pRequest.FileApndYn, pRequest.PostFileList, &isMovedFiles)
	//utility.EncConverter(enc, encNew)
	//if encNew.ErrCode() != nil {
	//	return
	//}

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

// SscrpPostChg : "SSC-02-003	구독 게시물 수정 요청"
// @Summary :
// @Description :
func SscrpPostChg(db *gorm.DB, pMmbInfo *bmlmafiamem.MmbInfo, pRequest *bmlmafiassc.SscrpPostChgReq) (
	reply bmlmafiassc.SscrpPostChgReply, yn bool, errCd string, errMsg string) {

	var (
		cartPost dbmlmafiacart.CartPost

		commonReq   bmlmafiassc.PostEditReq
		commonReply bmlmafiassc.PostEditReply
		encNew      *utility.ErrNCode

		isMovedFiles bool

		err   error
		tx    *gorm.DB
		txErr error
		s3    *file.S3InfoForUpdateSingleDir
	)

	encNew = utility.NewEnc(pMmbInfo, bcncommon.SystemLogDebug)

	// 게시물의 첨부파일 및 투표의 첨부파일로 사용될 s3
	s3 = file.NewS3InfoForUpdateSingleDir(useConfig.AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketFile])

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			if isMovedFiles {
				changePostFilesRollback(cartPost)
			}
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}

		if encNew.ErrCode() != nil {
			utility.PrintLog(pMmbInfo, bcncommon.SystemLogDebug, "tx.Rollback() --> enc", encNew.TxSucess(), encNew.Name(), encNew.Error())
			if !encNew.TxSucess() {
				tx.Rollback()
				if isMovedFiles {
					changePostFilesRollback(cartPost)
				}
				return
			}
		}

		txErr = tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			if isMovedFiles {
				changePostFilesRollback(cartPost)
			}
			encNew.SetTag("Commit").
				SetErrCode(bcnmafiacommon.E000499999, bcnmafiacommon.E000499999Caus, bcnmafiacommon.E000499999Msg).
				Logs(txErr)
			return
		}
	}()

	if err = tx.Error; err != nil {
		encNew.SetTag("tx.Error").
			SetErrCode(bcnmafiacommon.E000499998, bcnmafiacommon.E000499998Caus, bcnmafiacommon.E000499998Msg).
			ErrorLogs(err)
		return
	}

	utility.RecastStruct(pRequest, &commonReq)
	commonReply = PostEdit(tx, pMmbInfo, encNew, bcnmafiacart.CartBrdTypeSscrp, s3, commonReq)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	cartPost = *commonReply.DbmlCartPost

	reply.BrdNo = commonReply.BrdNo
	reply.BrdTypCd = commonReply.BrdTypCd
	reply.BltnNo = commonReply.BltnNo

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
		encNew.SetTag("SscrpPostMvg --> Find(&brdTyp)").
			SetErrCode(bcnmafiacommon.E001701107, bcnmafiacommon.E001701107Caus, bcnmafiacommon.E001701107Msg).
			Logs(myDbmlCartBrd.BrdTypCd)
		return reply, false, encNew.Code(), encNew.Msg()
	}

	cartPost.CartBrdRegId = myDbmlCartBrd.CartBrdRegId
	cartPost.BltnNo = pRequest.BltnNo
	crdValid = db.Find(&cartPost, cartPost)
	err = crdValid.Error
	if err != nil {
		encNew.SetTag("SscrpPostDel --> Find(&cartPost)").
			SetErrCode(bcnmafiacommon.E001201041, bcnmafiacommon.E001201041Caus, bcnmafiacommon.E001201041Msg).
			Logs("cartPost", cartPost).
			ErrorLogs(err)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("SscrpPostDel --> Find(&cartPost)").
			SetErrCode(bcnmafiacommon.E001201016, bcnmafiacommon.E001201016Caus, bcnmafiacommon.E001201016Msg).
			Logs("cartPost", cartPost).
			ErrorLogs(err)
		return reply, false, encNew.Code(), encNew.Msg()
	}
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
		encNew.SetTag("SscrpPostChg --> Updates(&cartPost)").
			SetErrCode(bcnmafiacommon.E001201082, bcnmafiacommon.E001201082Caus, bcnmafiacommon.E001201082Msg).
			Logs(cartPost).
			ErrorLogs(err)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if crdValid.RowsAffected < 1 {
		encNew.SetTag("SscrpPostChg --> Updates(&cartPost)").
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
						, mvgcb.brd_typ_cd MvgBrdTyp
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
	if IsFalse(brdTyp.BrdTypSscrpYn) {
		encNew.SetTag("SscrpPostMvg --> Find(&brdTyp)").
			SetErrCode(bcnmafiacommon.E001701107, bcnmafiacommon.E001701107Caus, bcnmafiacommon.E001701107Msg).
			Logs(brdTyp)
		return reply, false, encNew.Code(), encNew.Msg()
	}
	if IsFalse(brdTyp.MvgBrdTypSscrpYn) {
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
		encNew.SetTag("SscrpPostMvg --> Find(&brdTyp)").
			SetErrCode(bcnmafiacommon.E001701107, bcnmafiacommon.E001701107Caus, bcnmafiacommon.E001701107Msg).
			Logs(myDbmlCartBrd.BrdTypCd)
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// TODO 플랜 구독 여부 확인 필요????
	err = db.Select(`cb.brd_no 												BrdNo
						, cb.brd_typ_cd 											BrdTypCd
						, com_cd_info.com_cd_nm 									BrdTypNm
						, cb.brd_nm 												BrdNm
						, if(mmb_cart_brd_bkmk.cart_brd_reg_id is null, 'N', 'Y') 	BrdBkmkYn
						`).
		// 현재 관리자 페이지가 없기 때문에 생성되자마자 등록 상태가 아닌 사용 상태임. 추후 관리자 페이지가 구현되면 절차가 바뀔 수 있음.
		// 구독 게시판으로만 이동 가능
		Table(`(select * from cart_brd where cart_reg_id = ? and brd_st_cd = ? and brd_typ_cd = ? and brd_no != ?) cb`,
			myDbmlCart.CartRegId, bcnmafiacart.CartBrdUsing, bcnmafiacart.CartBrdTypeSscrp, pRequest.CurSscrpBrdNo).
		// 카르텔 상태 운영중
		Joins(`inner join (select * from cart where cart_no = ? and (cart_st_cd = ? || cart_st_cd = ?)) c
					on c.cart_reg_id = cb.cart_reg_id`, pRequest.CartNo, bcnmafiacart.CartReg, bcnmafiacart.CartUsing).
		Joins(`left join (select cart_brd_reg_id from mmb_cart_brd_bkmk where mmb_reg_id = ?) mmb_cart_brd_bkmk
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
		encNew.SetTag("SscrpBltnatclMvgSscrpBrdListInq --> Find(&brds)").
			SetErrCode(bcnmafiacommon.E001201043, bcnmafiacommon.E001201043Caus, bcnmafiacommon.E001201043Msg).
			ErrorLogs(err)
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
		encNew.SetTag("SscrpPostMvg --> Find(&brdTyp)").
			SetErrCode(bcnmafiacommon.E001701107, bcnmafiacommon.E001701107Caus, bcnmafiacommon.E001701107Msg).
			Logs(myDbmlCartBrd.BrdTypCd)
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// TODO 플랜 구독 여부 확인 필요????
	err = db.Select(`cb.brd_no 												BrdNo
						, cb.brd_typ_cd 											BrdTypCd
						, com_cd_info.com_cd_nm 									BrdTypNm
						, cb.brd_nm 												BrdNm
						, if(mmb_cart_brd_bkmk.cart_brd_reg_id is null, 'N', 'Y') 	BrdBkmkYn
						`).
		// 현재 관리자 페이지가 없기 때문에 생성되자마자 등록 상태가 아닌 사용 상태임. 추후 관리자 페이지가 구현되면 절차가 바뀔 수 있음.
		// TODO 조회할 대상 게시판 조건 필요. 일반게시판만 가능한가?
		Table(`(select * from cart_brd where cart_reg_id = ? and brd_st_cd = ? and brd_typ_cd = ? and brd_no != ?) cb`,
			myDbmlCart.CartRegId, bcnmafiacart.CartBrdUsing, bcnmafiacart.CartBrdTypeNormal, pRequest.CurSscrpBrdNo).
		// 카르텔 상태 운영중
		Joins(`inner join (select * from cart where cart_no = ? and (cart_st_cd = ? || cart_st_cd = ?)) c
					on c.cart_reg_id = cb.cart_reg_id`, pRequest.CartNo, bcnmafiacart.CartReg, bcnmafiacart.CartUsing).
		Joins(`left join (select cart_brd_reg_id from mmb_cart_brd_bkmk where mmb_reg_id = ?) mmb_cart_brd_bkmk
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
		encNew.SetTag("SscrpBltnatclMvgSscrpBrdListInq --> Find(&brds)").
			SetErrCode(bcnmafiacommon.E001201043, bcnmafiacommon.E001201043Caus, bcnmafiacommon.E001201043Msg).
			ErrorLogs(err)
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
							, mmb_prof_img.file_logic_path 			ComentMmbProfNftCrdImgUrl
							, if(post_coment.del_yn = 'Y' or !isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), '', post_coment.coment)         Coment
							, if(post_coment.del_yn = 'Y' or !isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), '', post_coment.coment_img_url) ComentImgUrl
							, post_coment.del_yn 		  			ComentDelYn
							, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), 'N', 'Y') BlkMmbYn
							, post_coment.regdt          			Regdt
							`).
		Model(&postComent).
		Joins(`left join post_coment pc
					on pc.coment_reg_id = post_coment.prts_coment_reg_id`).
		Joins(`inner join (select * from cart_post where bltn_no = ?) cart_post
 					on cart_post.cart_post_reg_id = post_coment.cart_post_reg_id`, pRequest.BltnNo).
		Joins(`inner join (select * from cart_brd where brd_no = ?) cart_brd
    				on cart_brd.cart_brd_reg_id = cart_post.cart_brd_reg_id`, pRequest.BrdNo).
		Joins(`inner join (select * from cart where cart_no = ?) cart
					on cart.cart_reg_id = cart_brd.cart_reg_id`, pRequest.CartNo).
		Joins(`inner join mmb_info
					on mmb_info.mmb_reg_id = post_coment.mmb_reg_id`).
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mmb_blk
         			on mmb_blk.blk_mmb_reg_id = mmb_info.mmb_reg_id`, pMmbInfo.MmbRegId).
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mmb_prof_img
                		on mmb_prof_img.mmb_reg_id = mmb_info.mmb_reg_id`,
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
		encNew.SetTag("PostComentListInq --> Scan(&comments)").
			SetErrCode(bcnmafiacommon.E001201065, bcnmafiacommon.E001201065Caus, bcnmafiacommon.E001201065Msg).
			ErrorLogs(err)
		return
	}

	reply = comments

	if len(reply) < 1 || reply == nil {
		reply = make([]bmlmafiacart.ComentForPostComentListInq, 0)
	}

	return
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

	//getCartNEntryV110() 로 가입체크 없이 조회
	getCartNEntryNonAuthCheck(db, pMmbInfo, encNew, pRequest.CartNo,
		&myDbmlCart, &myDbmlMmbNtryCartInfo, &myDbmlMmbNtryCartAdminInfo, &myDbmlCartMmbGrd, &myDbmlSscrpPlan, &myDbmlMmbSscrpPlan)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 나의 플랜이 게시글의 플랜정책과 동일여부 체크 후 컨텐츠 잠김 여부 확인
	joined = checkPostPlanJoinedWithMySscrpPlan(db, pMmbInfo, encNew, &cartPost, &postSscrpPlans, &postSscrpPlanInfos, myDbmlCart.CartRegId, pRequest.BltnNo,
		myDbmlMmbSscrpPlan.SscrpPlanRegId, IsTrue(myDbmlCartBrd.RlseYn), IsExists(myDbmlMmbNtryCartInfo.CartRegId))
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 비구독자
	if !joined {
		// 공개게시판이 아니면
		if !IsTrue(myDbmlCartBrd.RlseYn) {
			// 블러처리
		} else {
			// 게시글의 댓글 잠김이면 블러처리
			if IsTrue(cartPost.SscrpComentInqYn) {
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

	err = db.Select(`post_coment.coment_no 									ComentNo
						, pc.coment_no 												UprComentNo
						, mmb_info.mmb_no 											ComentMmbNo
						, mmb_info.mmb_st_cd 										ComentMmbStCd
						, mmb_info.nick 											ComentMmbNick
						, post_coment.coment_lvl 									ComentLvl
						, post_coment.coment 										Coment
						, mmb_prof_img.file_logic_path 								ComentMmbProfNftCrdImgUrl
						, post_coment.coment_img_url 								ComentImgUrl
						, if(isnull(nullif(mmb_blk.blk_mmb_reg_id, '')), 'N', 'Y') 	BlkMmbYn
						, post_coment.regdt 										Regdt
						`).
		Table(`(select * from post_coment where coment_no = ?) post_coment`, pRequest.ComentNo).
		Joins(`left join post_coment pc
					on pc.coment_reg_id = post_coment.prts_coment_reg_id`).
		Joins(`inner join (select * from cart_post where bltn_no = ?) cart_post
 					on cart_post.cart_post_reg_id = post_coment.cart_post_reg_id`, pRequest.BltnNo).
		Joins(`inner join (select * from cart_brd where brd_no = ?) cart_brd
    				on cart_brd.cart_brd_reg_id = cart_post.cart_brd_reg_id`, pRequest.BrdNo).
		Joins(`inner join (select * from cart where cart_no = ?) cart
					on cart.cart_reg_id = cart_brd.cart_reg_id`, pRequest.CartNo).
		Joins(`inner join mmb_ntry_cart_info
					on cart_brd.cart_reg_id = mmb_ntry_cart_info.cart_reg_id
					and mmb_ntry_cart_info.mmb_reg_id = post_coment.mmb_reg_id`).
		Joins(`inner join mmb_info
					on mmb_info.mmb_reg_id = mmb_ntry_cart_info.mmb_reg_id`).
		Joins(`left join (select * from mmb_blk where mmb_reg_id = ?) mmb_blk
         			on mmb_blk.blk_mmb_reg_id = mmb_info.mmb_reg_id`, pMmbInfo.MmbRegId).
		Joins(`left join (select * from mmb_prof_img where img_resol_cd = ?) mmb_prof_img
                		on mmb_prof_img.mmb_reg_id = mmb_info.mmb_reg_id`,
			string(ImgSizeMapV120[pMmbInfo.CntnDvCd][bcnmafiacart.PathTail(pMmbInfo.ReqPathTail)][bcnmafiacart.ImgTypeProfileAtPostComent])).
		Limit(1).Find(&reply).Error
	if err != nil {
		encNew.SetTag("PostComentInfoInq --> Find(&postComentInfo)").
			SetErrCode(bcnmafiacommon.E001201065, bcnmafiacommon.E001201065Caus, bcnmafiacommon.E001201065Msg).
			ErrorLogs(err)
		return
	}
	// 차단회원의 게시물은 조회 불가
	if strings.Compare(reply.BlkMmbYn, bcnmafiacart.FlagY) == 0 {
		encNew.SetTag("PostComentInfoInq --> Compare(reply.BlkMmbYn, bcnmafiacart.FlagY)").
			SetErrCode(bcnmafiacommon.E001201112, bcnmafiacommon.E001201112Caus, bcnmafiacommon.E001201112Msg).Log()
		return
	}
	return
}

// SscrpPostComentInfoInq : "SSC-03-002	구독 게시물 댓글 정보 조회"
// @Summary :
// @Description :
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

	//getCartNEntryV110() 로 가입체크 없이 조회
	getCartNEntryNonAuthCheck(db, pMmbInfo, encNew, pRequest.CartNo,
		&myDbmlCart, &myDbmlMmbNtryCartInfo, &myDbmlMmbNtryCartAdminInfo, &myDbmlCartMmbGrd, &myDbmlSscrpPlan, &myDbmlMmbSscrpPlan)
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 나의 플랜이 게시글의 플랜정책과 동일여부 체크 후 컨텐츠 잠김 여부 확인
	joined = checkPostPlanJoinedWithMySscrpPlan(db, pMmbInfo, encNew, &cartPost, &postSscrpPlans, &postSscrpPlanInfos, myDbmlCart.CartRegId, pRequest.BltnNo,
		myDbmlMmbSscrpPlan.SscrpPlanRegId, IsTrue(myDbmlCartBrd.RlseYn), IsExists(myDbmlMmbNtryCartInfo.CartRegId))
	if encNew.ErrCode() != nil {
		return reply, false, encNew.Code(), encNew.Msg()
	}

	// 비구독자
	if !joined {
		// 공개게시판이 아니면
		if !IsTrue(myDbmlCartBrd.RlseYn) {
			// 블러처리
		} else {
			// 게시글의 댓글 잠김이면 블러처리
			if IsTrue(cartPost.SscrpComentInqYn) {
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
	utility.RecastStruct(postSscrpPlanInfo, &reply)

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
