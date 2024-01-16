package utility

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"flag"
	"fmt"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/disintegration/imaging"
	"github.com/nfnt/resize"
	//"github.com/nfnt/resize"
	"github.com/nickalie/go-webpbin"
	"github.com/rwcarlsen/goexif/exif"
	"golang.org/x/image/webp"
	"html/template"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

var root = flag.String("root", ".", "file system path")

func blueHandler(w http.ResponseWriter, r *http.Request) {
	m := image.NewRGBA(image.Rect(0, 0, 240, 240))
	blue := color.RGBA{0, 0, 255, 255}
	draw.Draw(m, m.Bounds(), &image.Uniform{blue}, image.ZP, draw.Src)

	var img image.Image = m
	writeImage(w, &img)
}

func redHandler(w http.ResponseWriter, r *http.Request) {
	m := image.NewRGBA(image.Rect(0, 0, 240, 240))
	blue := color.RGBA{255, 0, 0, 255}
	draw.Draw(m, m.Bounds(), &image.Uniform{blue}, image.ZP, draw.Src)

	var img image.Image = m
	writeImageWithTemplate(w, &img)
}

// ImageTemplate :
var ImageTemplate string = `<!DOCTYPE html>
<html lang="en"><head></head>
<body><img src="data:image/jpg;base64,{{.Image}}"></body>`

// Writeimagewithtemplate encodes an image 'img' in jpeg format and writes it into ResponseWriter using a template.
func writeImageWithTemplate(w http.ResponseWriter, img *image.Image) {

	buffer := new(bytes.Buffer)
	if err := jpeg.Encode(buffer, *img, nil); err != nil {
		log.Fatalln("unable to encode image.")
	}

	str := base64.StdEncoding.EncodeToString(buffer.Bytes())
	if tmpl, err := template.New("image").Parse(ImageTemplate); err != nil {
		log.Println("unable to parse image template.")
	} else {
		data := map[string]interface{}{"Image": str}
		if err = tmpl.Execute(w, data); err != nil {
			log.Println("unable to execute template.")
		}
	}
}

// writeImage encodes an image 'img' in jpeg format and writes it into ResponseWriter.
func writeImage(w http.ResponseWriter, img *image.Image) {

	buffer := new(bytes.Buffer)
	if err := jpeg.Encode(buffer, *img, nil); err != nil {
		log.Println("unable to encode image.")
	}

	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Content-Length", strconv.Itoa(len(buffer.Bytes())))
	if _, err := w.Write(buffer.Bytes()); err != nil {
		log.Println("unable to write image.")
	}
}

func getImageFiles(imagePath string) ([]string, error) {
	var imageFiles []string

	err := filepath.Walk(imagePath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() && isImageFile(path) {
			imageFiles = append(imageFiles, path)
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return imageFiles, nil
}

func isImageFile(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	return ext == ".jpg" || ext == ".jpeg" || ext == ".png"
}
func IsJPEG(buffer []byte) bool {
	return len(buffer) > 1 && buffer[0] == 0xFF && buffer[1] == 0xD8
}

func IsPNG(buffer []byte) bool {
	return len(buffer) > 7 && buffer[0] == 0x89 && buffer[1] == 0x50 && buffer[2] == 0x4E &&
		buffer[3] == 0x47 && buffer[4] == 0x0D && buffer[5] == 0x0A && buffer[6] == 0x1A && buffer[7] == 0x0A
}

func IsGIF(buffer []byte) bool {
	return len(buffer) > 2 && buffer[0] == 0x47 && buffer[1] == 0x49 && buffer[2] == 0x46
}

func IsWebP(buffer []byte) bool {
	return len(buffer) > 11 && string(buffer[8:12]) == "WEBP"
}

// 이미지변환요청 : 이미지유료구분코드
type ImgChargDvCdList struct {
	ImgChargDvCd string
}

// ImgConvertRequest : 이미지변환요청
type ImgConvertRequest struct {
	TargetBckNm     string // 버킷명
	TargetUrl       string // 원본URL
	TargetPathNFile string
	DestBckNm       string  // 목적지 버킷명
	DestPathNFile   string  // 목적지 uri 제외한 경로+파일명
	ImgResolWidth   int     // 이미지해상도코드
	ImgResolHeight  int     // 이미지해상도코드
	BlurSigma       float64 // 블러 가우시안 커널 표준 편차
	SliceHeight     int     // 슬라이스높이
}

// ImgConvertReply : 이미지변환응답
type ImgConvertReply struct {
	Img         image.Image
	ImgSeq      int // 이미지순서
	ImgSize     int64
	ContentType *string
}

func (i *ImgConvertReply) Init() {
	i.Img = nil
	i.ImgSeq = 0
	i.ImgSize = 0
	i.ContentType = nil
}

// imageToReader
func imageToReader(img image.Image) (bytes.Reader, error) {
	var buf bytes.Buffer

	// 이미지를 JPEG 형식으로 인코딩하여 버퍼에 저장
	if err := jpeg.Encode(&buf, img, nil); err != nil {
		return bytes.Reader{}, err
	}

	// bytes.Reader로 변환하여 반환
	return *bytes.NewReader(buf.Bytes()), nil
}

// ImgResize : 리사이즈처리함수
func ImgResize(pRequest ImgConvertRequest) (resp ImgConvertReply, err error) {

	var (
		output    *s3.GetObjectOutput
		imgByte   []byte
		img       image.Image
		pathNFile string
		firstStr  string
	)

	if len(pRequest.TargetPathNFile) < 0 {
		err = errors.New("file url is wrong")
	}

	firstStr = pRequest.TargetPathNFile
	firstStr = firstStr[:1]

	// pRequest.TargetPathNFile 첫글자가 "/"로 시작할 수 있기 때문에 대응하기 위한 코드임
	if strings.Compare(firstStr, "/") == 0 {
		pathNFile = pRequest.TargetPathNFile[1:]
	}

	// 저장된 파일의 헤더 가져오기
	output, err = S3GetObject(pRequest.TargetBckNm, pathNFile)
	if err != nil {
		return
	}

	// io.ReadCloser의 내용을 버퍼에 읽어옴
	imgByte, err = io.ReadAll(output.Body)
	if err != nil {
		return
	}

	// 아마도 주어진 이미지에는 EXIF 방향 태그가 포함되어 있을 경우 true 방향 태그에 따라 디코딩 후 이미지 방향을 변경
	img, err = imaging.Decode(bytes.NewReader(imgByte), imaging.AutoOrientation(true))
	if err != nil {
		return
	}

	// 이미지 리사이즈
	resp.Img = imaging.Resize(img, pRequest.ImgResolWidth, 0, imaging.Lanczos)

	resp.ImgSeq = 1
	resp.ImgSize = *output.ContentLength
	resp.ContentType = output.ContentType

	return resp, S3SaveImageObject(pRequest.DestBckNm, pRequest.DestPathNFile, resp.Img, output.ContentType)
}

// ImgBlur : 블러처리함수
func ImgBlur(pRequest ImgConvertRequest) (resp ImgConvertReply, err error) {

	img, output, err := S3GetImgOfObject(pRequest.TargetUrl, pRequest.TargetBckNm)
	if err != nil {
		return
	}

	resp.Img = BlurImage(img, pRequest.BlurSigma)
	resp.ImgSeq = 1
	resp.ImgSize = *output.ContentLength
	resp.ContentType = output.ContentType

	return resp, S3SaveImageObject(pRequest.DestBckNm, pRequest.DestPathNFile, resp.Img, output.ContentType)
	return
}

// ImgSlice : 슬라이스처리함수
func ImgSlice(pRequest ImgConvertRequest) (resp []ImgConvertReply, err error) {
	var respImg ImgConvertReply

	img, output, err := S3GetImgOfObject(pRequest.TargetUrl, pRequest.TargetBckNm)
	if err != nil {
		return
	}

	slices := SliceImg(img, pRequest.SliceHeight)

	for i, v := range slices {
		respImg.Img = v
		respImg.ImgSeq = i + 1
		respImg.ImgSize = *output.ContentLength
		respImg.ContentType = output.ContentType
		resp = append(resp, respImg)

		err = S3SaveImageObject(pRequest.DestBckNm, pRequest.DestPathNFile, v, output.ContentType)
	}

	return
}

// // ImgResizeSlice : 리사이즈,슬라이스처리함수
// func ImgResizeSlice(pRequest ImgConvertRequest) (resp []ImgConvertReply, err error) {
//
//	getImgFile, err := S3GetImgFile(pRequest.OrgUrl, pRequest.BckNm)
//	if err != nil {
//
//	}
//
//	resizeImg := ResizeImg(getImgFile, pRequest.ImgResolCd)
//
//	resizeSliceImg := SliceImg(resizeImg, pRequest.SliceHeight)
//	// 리사이즈 슬라이스 /해상도코드/슬라이스번호
//	S3SaveImg(pRequest.BckNm, resizeSliceImg)
//	return
// }
//
// // ImgReszieBlur : 리사이즈,블러처리함수
// func ImgReszieBlur(pRequest ImgConvertRequest) (resp []ImgConvertReply, err error) {
//
//	getImgFile, err := S3GetImgFile(pRequest.OrgUrl, pRequest.BckNm)
//	if err != nil {
//
//	}
//
//	resizeImg := ResizeImg(getImgFile, pRequest.ImgResolCd)
//
//	resizeBlurImg := BlurImage(resizeImg, pRequest.BlurGrade)
//
//	return
// }
//
// // ImgBlurSlice : 블러,슬라이스처리함수
// func ImgBlurSlice(pRequest ImgConvertRequest) (resp []ImgConvertReply, err error) {
//
//	getImgFile, err := S3GetImgFile(pRequest.OrgUrl, pRequest.BckNm)
//	if err != nil {
//
//	}
//	// 블러 처리
//	blurImg := BlurImage(getImgFile, pRequest.BlurGrade)
//	// 슬라이스 처리
//	blurSliceImg := SliceImg(blurImg, pRequest.SliceHeight)
//    S3SaveImg(pRequest.BckNm, blurSliceImg)
//	return
// }
//
// // ImgResizeBlurSlice : 리사이즈, 블러, 슬라이스처리함수
// func ImgResizeBlurSlice(pRequest ImgConvertRequest) (resp []ImgConvertReply, err error) {
//
//	getImgFile, err := S3GetImgFile(pRequest.OrgUrl, pRequest.BckNm)
//	if err != nil {
//
//	}
//
//	resizeImg := ResizeImg(getImgFile, pRequest.ImgResolCd)
//
//	resizeBlurImg := BlurImage(resizeImg, pRequest.BlurGrade)
//
//	reszieBlurSliceImg := SliceImg(resizeBlurImg, pRequest.SliceHeight)
//
//	for reszieBlurSliceImg
//
//	return
// }

// // AwsS3ResizeBlurImg : 이미지 리사이즈, 블러 처리 후 저장 함수
// func AwsS3ResizeBlurImg(pBckNm string, pOrgUrl, pTgtUrl string, pSigma float64, pWidth int) (rslt bool, errCd string, errMsg string) {
//	var bckDmn string
//	bckDmn = "https://" + pBckNm + ".s3.ap-northeast-2.amazonaws.com/"
//	pOrgUrl = strings.ReplaceAll(pOrgUrl, bckDmn, "")
//
//	S3Client := AwsS3Client()
//
//	input := &s3.GetObjectInput{
//		Bucket: aws.String(pBckNm),
//		Key:    aws.String(pOrgUrl),
//	}
//
//	resp, err := S3Client.GetObject(context.TODO(), input)
//	if err != nil {
//		return false, "", err.Error()
//	}
//
//	// 이미지 재사용시 필요함
//	ByteBody, _ := io.ReadAll(resp.Body)
//	resp.Body = io.NopCloser(bytes.NewBuffer(ByteBody))
//
//	// 원본 이미지의 회전도 확인
//	_, orientaion := imageOrientation(bytes.NewReader(ByteBody))
//
//	// 이미지 데이터 변환
//	imageData, err := io.ReadAll(resp.Body)
//	if err != nil {
//		return false, "", err.Error()
//	}
//
//	readImage := bytes.NewReader(imageData)
//
//	// 이미지 디코딩
//	img, _, err := image.Decode(readImage)
//	if err != nil {
//		return false, "", err.Error()
//	}
//
//	// 원본이미지의 회전비에 따라 정상회전
//	switch orientaion {
//	case 180:
//		img = imaging.Rotate180(img)
//	case 270:
//		img = imaging.Rotate270(img)
//	case 90:
//		img = imaging.Rotate90(img)
//	}
//
//	// 리사이징
//	resizedImg := resize.Resize(uint(pWidth), 0, img, resize.Lanczos3)
//	// 블러처리
//	resizeBlurImg := BlurImages(resizedImg, pSigma)
//
//	// 리사이즈된 이미지를 버퍼에 인코딩합니다.
//	buf := new(bytes.Buffer)
//	err = encodeImage(buf, resizeBlurImg, filepath.Ext(pTgtUrl))
//	if err != nil {
//		return false, "", err.Error()
//	}
//
//	putInput := &s3.PutObjectInput{
//		Bucket: aws.String(pBckNm),
//		Body:   bytes.NewReader(buf.Bytes()),
//		Key:    aws.String(pTgtUrl),
//	}
//
//	_, err = S3Client.PutObject(context.TODO(), putInput)
//	if err != nil {
//		return false, "", err.Error()
//	}
//
//	return true, "", ""
// }
//
// // AwsS3ResizeSliceImg : 이미지 리사이즈, 슬라이스 처리 후 저장 함수
// func AwsS3ResizeSliceImg(pBckNm string, pOrgUrl, pTgtUrl string, pWidth, pSliceHeight int) (rslt bool, errCd string, errMsg string) {
//	var bckDmn string
//	bckDmn = "https://" + pBckNm + ".s3.ap-northeast-2.amazonaws.com/"
//	pOrgUrl = strings.ReplaceAll(pOrgUrl, bckDmn, "")
//
//	S3Client := AwsS3Client()
//
//	input := &s3.GetObjectInput{
//		Bucket: aws.String(pBckNm),
//		Key:    aws.String(pOrgUrl),
//	}
//
//	resp, err := S3Client.GetObject(context.TODO(), input)
//	if err != nil {
//		return false, "", err.Error()
//	}
//
//	// 이미지 재사용시 필요함
//	ByteBody, _ := io.ReadAll(resp.Body)
//	resp.Body = io.NopCloser(bytes.NewBuffer(ByteBody))
//
//	// 원본 이미지의 회전도 확인
//	_, orientaion := imageOrientation(bytes.NewReader(ByteBody))
//
//	// 이미지 데이터 변환
//	imageData, err := io.ReadAll(resp.Body)
//	if err != nil {
//		return false, "", err.Error()
//	}
//
//	readImage := bytes.NewReader(imageData)
//
//	// 이미지 디코딩
//	img, _, err := image.Decode(readImage)
//	if err != nil {
//		return false, "", err.Error()
//	}
//
//	// 원본이미지의 회전비에 따라 정상회전
//	switch orientaion {
//	case 180:
//		img = imaging.Rotate180(img)
//	case 270:
//		img = imaging.Rotate270(img)
//	case 90:
//		img = imaging.Rotate90(img)
//	}
//
//	// 리사이징
//	resizedImg := resize.Resize(uint(pWidth), 0, img, resize.Lanczos3)
//
//	bounds := resizedImg.Bounds()
//	imgWidth := bounds.Max.X  // 이미지 너비 (픽셀단위)
//	imgHeight := bounds.Max.Y // 이미지 높이 (픽셀단위)
//
//	// 확장자를 제외한 이미지 이름
//	imgExt := filepath.Ext(pTgtUrl)
//	imgName := pTgtUrl[:len(pTgtUrl)-len(imgExt)]
//
//	//// 이미지 슬라이싱 (슬라이스 갯수만큼)
//	//if pSliceCnt > 0 {
//	//
//	//	// 슬라이스할 높이 계산
//	//	sliceHeight := imgHeight / pSliceCnt
//	//
//	//	for i, y := 0, 0; y < pSliceCnt; y++ {
//	//		sliceRect := image.Rect(0, y*sliceHeight, imgWidth, (y+1)*sliceHeight)
//	//		slice := imaging.Crop(img, sliceRect)
//	//
//	//		buf := new(bytes.Buffer)
//	//		err = encodeImage(buf, slice, filepath.Ext(pOrgUrl))
//	//		if err != nil {
//	//			return false, "", err.Error()
//	//		}
//	//
//	//		sliceSeq := fmt.Sprintf("[%d]", i)
//	//		pTgtUrl = imgName + sliceSeq + filepath.Ext(pOrgUrl)
//	//
//	//		putInput := &s3.PutObjectInput{
//	//			Bucket: aws.String(pBckNm),
//	//			Body:   bytes.NewReader(buf.Bytes()),
//	//			Key:    aws.String(pTgtUrl),
//	//		}
//	//
//	//		_, err = S3Client.PutObject(context.TODO(), putInput)
//	//		if err != nil {
//	//			return false, "", err.Error()
//	//		}
//	//		i++
//	//	}
//	//}
//
//	// 이미지 슬라이스(슬라이싱할 높이만큼)
//	if pSliceHeight > 0 {
//
//		numSlicesY := imgHeight / pSliceHeight
//
//		// 마지막 슬라이스의 높이 계산
//		lastSliceHeight := imgHeight % pSliceHeight
//
//		for i, y := 0, 0; y < numSlicesY; y++ {
//
//			var curSliceHeight int // 현재슬라이스높이
//			if y == numSlicesY && lastSliceHeight > 0 {
//				// 마지막 슬라이스의 높이가 0보다 큰 경우
//				curSliceHeight = lastSliceHeight
//			} else {
//				curSliceHeight = pSliceHeight
//			}
//
//			sliceRect := image.Rect(0, y*pSliceHeight, imgWidth, y*pSliceHeight+curSliceHeight)
//
//			slice := imaging.Crop(img, sliceRect)
//
//			buf := new(bytes.Buffer)
//			err = encodeImage(buf, slice, filepath.Ext(pOrgUrl))
//			if err != nil {
//				return false, "", err.Error()
//			}
//
//			sliceSeq := fmt.Sprintf("[%d]", i)
//			pTgtUrl = imgName + sliceSeq + filepath.Ext(pOrgUrl)
//
//			putInput := &s3.PutObjectInput{
//				Bucket: aws.String(pBckNm),
//				Body:   bytes.NewReader(buf.Bytes()),
//				Key:    aws.String(pTgtUrl),
//			}
//
//			_, err = S3Client.PutObject(context.TODO(), putInput)
//			if err != nil {
//				return false, "", err.Error()
//			}
//			i++
//		}
//	}
//	return true, "", ""
// }
//
// // AwsS3ResizeSliceImg : 이미지 리사이즈, 블러, 슬라이스 처리 후 저장 함수
// func AwsS3ResizeBlurSliceImg(pRequest ImgConvertRequest) (bool, string, string, []ImgConvertReply) {
//	var (
//		bckDmn string
//		res    []ImgConvertReply
//	)
//	bckDmn = "https://" + pRequest.BckNm + ".s3.ap-northeast-2.amazonaws.com/"
//	pOrgUrl := strings.ReplaceAll(pRequest.OrgUrl, bckDmn, "")
//
//	S3Client := AwsS3Client()
//
//	input := &s3.GetObjectInput{
//		Bucket: aws.String(pRequest.BckNm),
//		Key:    aws.String(pOrgUrl),
//	}
//
//	resp, err := S3Client.GetObject(context.TODO(), input)
//	if err != nil {
//		return false, "", "", res
//	}
//
//	// 이미지 재사용시 필요함
//	ByteBody, _ := io.ReadAll(resp.Body)
//	resp.Body = io.NopCloser(bytes.NewBuffer(ByteBody))
//
//	// 원본 이미지의 회전도 확인
//	_, orientaion := imageOrientation(bytes.NewReader(ByteBody))
//
//	// 이미지 데이터 변환
//	imageData, err := io.ReadAll(resp.Body)
//	if err != nil {
//		return false, "", "", res
//	}
//
//	readImage := bytes.NewReader(imageData)
//
//	// 이미지 디코딩
//	img, _, err := image.Decode(readImage)
//	if err != nil {
//		return false, "", "", res
//	}
//
//	// 원본이미지의 회전비에 따라 정상회전
//	switch orientaion {
//	case 180:
//		img = imaging.Rotate180(img)
//	case 270:
//		img = imaging.Rotate270(img)
//	case 90:
//		img = imaging.Rotate90(img)
//	}
//
//	var pWidth int
//
//	switch pRequest.ImgResolCd {
//	case "CM00300375":
//		pWidth = 375
//	case "CM00300600":
//		pWidth = 600
//	case "CM00300750":
//		pWidth = 750
//	}
//
//	// 리사이징
//	resizedImg := resize.Resize(uint(pWidth), 0, img, resize.Lanczos3)
//
//	// 블러처리
//
//	resizeBlurImg := BlurImages(resizedImg, 10.0)
//
//	bounds := resizeBlurImg.Bounds()
//	imgWidth := bounds.Max.X  // 이미지 너비 (픽셀단위)
//	imgHeight := bounds.Max.Y // 이미지 높이 (픽셀단위)
//
//	// 확장자를 제외한 이미지 이름
//	imgExt := filepath.Ext(pOrgUrl)
//	imgName := pOrgUrl[:len(pOrgUrl)-len(imgExt)]
//
//	// 이미지 슬라이스(슬라이싱할 높이만큼)
//	if pRequest.SliceHeight > 0 {
//
//		numSlicesY := imgHeight / pRequest.SliceHeight
//
//		// 마지막 슬라이스의 높이 계산
//		lastSliceHeight := imgHeight % pRequest.SliceHeight
//
//		for i, y := 0, 0; y < numSlicesY; y++ {
//
//			var curSliceHeight int // 현재슬라이스높이
//			if y == numSlicesY && lastSliceHeight > 0 {
//				// 마지막 슬라이스의 높이가 0보다 큰 경우
//				curSliceHeight = lastSliceHeight
//			} else {
//				curSliceHeight = pRequest.SliceHeight
//			}
//
//			sliceRect := image.Rect(0, y*pRequest.SliceHeight, imgWidth, y*pRequest.SliceHeight+curSliceHeight)
//
//			slice := imaging.Crop(img, sliceRect)
//
//			buf := new(bytes.Buffer)
//			err = encodeImage(buf, slice, filepath.Ext(pOrgUrl))
//			if err != nil {
//				return false, "", "", res
//			}
//
//			sliceSeq := fmt.Sprintf("[%d]", i)
//			pTgtUrl = imgName + sliceSeq + filepath.Ext(pOrgUrl)
//
//			putInput := &s3.PutObjectInput{
//				Bucket: aws.String(pBckNm),
//				Body:   bytes.NewReader(buf.Bytes()),
//				Key:    aws.String(pTgtUrl),
//			}
//
//			_, err = S3Client.PutObject(context.TODO(), putInput)
//			if err != nil {
//				return false, "", "", res
//			}
//			i++
//		}
//	}
//	return true, "", "", res
// }

func encodeImage(w io.Writer, img image.Image, ext string) (err error) {
	tmps := strings.Split(ext, ".")
	tmp := tmps[len(tmps)-1]
	if strings.Compare(strings.ToLower(tmp), "webp") == 0 {
		err = webpbin.Encode(w, img)
	} else {
		var extTmp imaging.Format
		extTmp, err = imaging.FormatFromExtension(tmp)
		if err != nil {
			return err
		}
		err = imaging.Encode(w, img, extTmp)
	}
	if err != nil {
		return err
	}
	return nil
}

// 이미지 원본 회전율
func imageOrientation(w io.Reader) (bool, float64) {

	var rotation float64 = 0
	x, _ := exif.Decode(w)

	if x != nil {
		orientationRaw, err := x.Get("Orientation")

		if err == nil {
			orientation := orientationRaw.String()

			if orientation == "3" {
				rotation = 180
			} else if orientation == "6" {
				rotation = 270
			} else if orientation == "8" {
				rotation = 90
			}
		}
	}
	return true, rotation
}

func S3GetObject(bucketName, objectKey string) (headOutput *s3.GetObjectOutput, err error) {
	S3Client := AwsS3Client()

	headInput := &s3.GetObjectInput{
		Bucket: aws.String(bucketName),
		Key:    aws.String(objectKey),
	}

	return S3Client.GetObject(context.TODO(), headInput)
}

// S3GetImgOfObject AWS 이미지 파일 불러오기(정상적인 이미지 각도 작업)
func S3GetImgOfObject(pOrgUrl, pBckNm string) (imgimg image.Image, output *s3.GetObjectOutput, err error) {
	var (
		bckDmn string
		//byteBody []byte
	)

	bckDmn = "https://" + pBckNm + ".s3.ap-northeast-2.amazonaws.com/"
	pOrgUrl = strings.ReplaceAll(pOrgUrl, bckDmn, "")

	S3Client := AwsS3Client()

	input := &s3.GetObjectInput{
		Bucket: aws.String(pBckNm),
		Key:    aws.String(pOrgUrl),
	}

	output, err = S3Client.GetObject(context.TODO(), input)
	if err != nil {
		return
	}

	tmps := strings.Split(pOrgUrl, ".")
	tmp := tmps[len(tmps)-1]
	if strings.Compare(strings.ToLower(tmp), "webp") == 0 {
		imgimg, err = webp.Decode(output.Body.(io.Reader))
	} else {
		// 이미지 디코딩 및 image.Image로 변환
		imgimg, _, err = image.Decode(output.Body.(io.Reader))
	}

	return
}

// AWS 이미지 파일 불러오기(정상적인 이미지 각도 작업)
func S3GetImgFile(pOrgUrl, pBckNm string) (imgimg image.Image, size int64, err error) {
	var (
		bckDmn          string
		getObjectOutput *s3.GetObjectOutput
		byteBody        []byte
	)

	bckDmn = "https://" + pBckNm + ".s3.ap-northeast-2.amazonaws.com/"
	pOrgUrl = strings.ReplaceAll(pOrgUrl, bckDmn, "")

	S3Client := AwsS3Client()

	input := &s3.GetObjectInput{
		Bucket: aws.String(pBckNm),
		Key:    aws.String(pOrgUrl),
	}

	getObjectOutput, err = S3Client.GetObject(context.TODO(), input)
	if err != nil {
		return
	}

	// 파일 크기
	size = *getObjectOutput.ContentLength

	byteBody, err = io.ReadAll(getObjectOutput.Body)
	if err != nil {
		return
	}

	// 이미지 디코딩
	imgimg, err = imaging.Decode(io.NopCloser(bytes.NewBuffer(byteBody)), imaging.AutoOrientation(true))
	if err != nil {
		return
	}

	return
}

// 이미지 리사이즈 처리
func ResizeImg(pImg image.Image, pWidth int) (resizedImg image.Image) {
	// 리사이징
	resizedImg = resize.Resize(uint(pWidth), 0, pImg, resize.Lanczos3)
	resizedImg = imaging.Resize(pImg, pWidth, 0, imaging.Lanczos)
	return resizedImg
}

// 이미지 블러 처리
func BlurImage(pImage image.Image, pSigma float64) image.Image {
	blurredImage := imaging.Blur(pImage, pSigma)

	// 이미지 배열일 경우 매개변수와 응답을 []image.Image 변경해준다
	// for i, img := range images {
	//	blurredImages[i] = imaging.Blur(img0, 10.0)
	// }

	return blurredImage
}

// 이미지 슬라이스 처리
func SliceImg(pImage image.Image, pSliceHeight int) (res []image.Image) {

	bounds := pImage.Bounds()
	imgWidth := bounds.Max.X  // 이미지 너비 (픽셀단위)
	imgHeight := bounds.Max.Y // 이미지 높이 (픽셀단위)

	// // 확장자를 제외한 이미지 이름
	// imgExt := filepath.Ext(pOrgUrl)
	// imgName := pOrgUrl[:len(pOrgUrl)-len(imgExt)]

	// 이미지 슬라이스(슬라이싱할 높이만큼)
	if pSliceHeight > 0 {

		// 슬라이스 개수 - 작으면 0, 같으면 1, 크면 1초과
		numSlicesY := imgHeight / pSliceHeight

		// 높이가 클 때 슬라이스
		if numSlicesY > 0 {

			var curSliceHeight int // 현재슬라이스높이
			for y := 0; y <= numSlicesY; y++ {

				if y == numSlicesY {
					// 마지막 슬라이스의 높이 계산
					lastSliceHeight := imgHeight % pSliceHeight
					if lastSliceHeight < 1 {
						return
					}
					// 마지막 슬라이스의 높이가 0보다 큰 경우
					curSliceHeight = lastSliceHeight
				} else {
					curSliceHeight = pSliceHeight
				}

				sliceRect := image.Rect(0, y*pSliceHeight, imgWidth, y*pSliceHeight+curSliceHeight)

				slice := imaging.Crop(pImage, sliceRect)
				res = append(res, slice)
			}
		} else {
			// 슬라이스할 필요 없을 때는 요청 이미지 그대로 반환
			res = append(res, pImage)
		}
	} else {
		res = append(res, pImage)
	}
	return res
}

// S3SaveImg 이미지 바이너리를 S3 저장소에 저장
// pTgtUrl : 도메인을 제외한 경로+파일명
func S3SaveImg(pBckNm, pTgtUrl string, pImage image.Image) (err error) {

	S3Client := AwsS3Client()

	buf := new(bytes.Buffer)
	err = encodeImage(buf, pImage, filepath.Ext(pTgtUrl))
	if err != nil {
		return
	}

	putInput := &s3.PutObjectInput{
		Bucket: aws.String(pBckNm),
		Body:   bytes.NewReader(buf.Bytes()),
		Key:    aws.String(pTgtUrl),
	}

	putOutput, err := S3Client.PutObject(context.TODO(), putInput)
	if err != nil {
		return
	}

	// 에러가 없지만 객체가 생성되지 않은 경우 처리
	if putOutput == nil {
		return fmt.Errorf("failed to put object to S3: object not created")
	}

	return
}

// S3SaveImageObject 이미지 바이너리를 S3 저장소에 저장
// pTgtUrl : 도메인을 제외한 경로+파일명
func S3SaveImageObject(pBckNm, pTgtUrl string, pImage image.Image, pType *string) (err error) {

	S3Client := AwsS3Client()

	buf := new(bytes.Buffer)
	err = encodeImage(buf, pImage, filepath.Ext(pTgtUrl))
	if err != nil {
		return
	}

	contentLength := int64(buf.Len())

	putInput := &s3.PutObjectInput{
		Bucket:        aws.String(pBckNm),
		Body:          bytes.NewReader(buf.Bytes()),
		Key:           aws.String(pTgtUrl),
		ContentLength: &contentLength, // 컨텐츠의 길이 설정
		ContentType:   pType,
	}

	putOutput, err := S3Client.PutObject(context.TODO(), putInput)
	if err != nil {
		return
	}

	// 에러가 없지만 객체가 생성되지 않은 경우 처리
	if putOutput == nil {
		return fmt.Errorf("failed to put object to S3: object not created")
	}

	return
}

// CompareImages 두 이미지를 비교하는 함수
func CompareImages(img1, img2 image.Image) bool {
	// 이미지를 비교하는 논리를 구현하세요.
	// 여기서는 단순히 이미지 크기가 같은지만 확인합니다.
	return img1.Bounds() == img2.Bounds()
}

// ReadImageByteFromS3 S3에서 이미지를 읽어오는 함수
func ReadImageByteFromS3(s3ImageURL string) ([]byte, error) {

	// S3 클라이언트 생성
	s3Client := AwsS3Client()

	// S3 URL 파싱
	s3URL := strings.SplitN(s3ImageURL, "/", 4)
	bucketName := s3URL[2]
	key := s3URL[3]

	// S3에서 이미지 파일 읽기
	input := &s3.GetObjectInput{
		Bucket: aws.String(bucketName),
		Key:    aws.String(key),
	}

	result, err := s3Client.GetObject(context.Background(), input)
	if err != nil {
		return nil, err
	}
	defer result.Body.Close()

	// 이미지 파일을 바이트로 읽어옴
	imageData := new(bytes.Buffer)
	_, err = io.Copy(imageData, result.Body)
	if err != nil {
		return nil, err
	}

	return imageData.Bytes(), nil
}

// ReadImageByteFromS3 S3에서 이미지를 읽어오는 함수
func ReadImageByteFromS3V2(pBucketName string, pKey string) ([]byte, error) {

	// S3 클라이언트 생성
	s3Client := AwsS3Client()

	// S3에서 이미지 파일 읽기
	input := &s3.GetObjectInput{
		Bucket: aws.String(pBucketName),
		Key:    aws.String(pKey),
	}

	result, err := s3Client.GetObject(context.Background(), input)
	if err != nil {
		return nil, err
	}
	defer result.Body.Close()

	// 이미지 파일을 바이트로 읽어옴
	imageData := new(bytes.Buffer)
	_, err = io.Copy(imageData, result.Body)
	if err != nil {
		return nil, err
	}

	return imageData.Bytes(), nil
}

// S3ReadImg S3에서 이미지를 읽어오는 함수
func S3ReadImg(pBckNm, pTgtUrl string) (image.Image, error) {
	S3Client := AwsS3Client()

	getInput := &s3.GetObjectInput{
		Bucket: aws.String(pBckNm),
		Key:    aws.String(pTgtUrl),
	}

	getOutput, err := S3Client.GetObject(context.Background(), getInput)
	if err != nil {
		return nil, err
	}
	defer getOutput.Body.Close()

	img, _, err := image.Decode(getOutput.Body)
	if err != nil {
		return nil, err
	}

	return img, nil
}

// BytesToImage []byte를 image.Image로 변환하는 함수
func BytesToImage(data []byte) (img image.Image, err error) {
	img, _, err = image.Decode(bytes.NewReader(data))
	if err != nil {
		return
	}
	return
}
