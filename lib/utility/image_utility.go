package utility

import (
	"bytes"
	"context"
	"encoding/base64"
	"flag"
	"fmt"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/disintegration/imaging"
	"github.com/nfnt/resize"
	"github.com/rwcarlsen/goexif/exif"

	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	"html/template"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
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

// 이미지변환요청 : 이미지유료구분코드
type ImgChargDvCdList struct {
	ImgChargDvCd string
}

// ImgConvertRequest : 이미지변환요청
type ImgConvertRequest struct {
	BckNm            string             //버킷명
	OrgUrl           string             //원본URL
	ApndFileImgPath  string             //첨부파일이미지경로
	ImgResolCd       string             //이미지해상도코드
	BlurGrade        float64            //블러강도
	SliceHeight      int                //슬라이스높이
	ImgChargDvCdList []ImgChargDvCdList // 이미지유료구분코드
}

// ImgConvertReply : 이미지변환응답
type ImgConvertReply struct {
	ImgChargDvCd string // 이미지유료구분코드
	ImgSeq       int    // 이미지순서
	ImgURL       string // 이미지URL
}

//// ImgResize : 리사이즈처리함수
//func ImgResize(pRequest ImgConvertRequest) (resp []ImgConvertReply, err error) {
//
//	getImgFile, err := S3GetImgFile(pRequest.OrgUrl, pRequest.BckNm)
//	if err != nil {
//
//	}
//
//	resizeImg := ResizeImg(getImgFile, pRequest.ImgResolCd)
//
//	resizeImgs := make([]image.Image, 0)
//	resizeImgs = append(resizeImgs, resizeImg)
//
//	S3UploadImgFile(pRequest.BckNm, resizeImgs)
//	return
//}
//
//// ImgBlur : 블러처리함수
//func ImgBlur(pRequest ImgConvertRequest) (resp []ImgConvertReply, err error) {
//	getImgFile, err := S3GetImgFile(pRequest.OrgUrl, pRequest.BckNm)
//	if err != nil {
//
//	}
//
//	blurImg := BlurImage(getImgFile, pRequest.BlurGrade)
//
//	blurImgs := make([]image.Image, 0)
//	blurImgs = append(blurImgs, blurImg)
//
//	S3UploadImgFile(pRequest.BckNm, blurImgs)
//	return
//}
//
//// ImgSlice : 슬라이스처리함수
//func ImgSlice(pRequest ImgConvertRequest) (resp []ImgConvertReply, err error) {
//
//	getImgFile, err := S3GetImgFile(pRequest.OrgUrl, pRequest.BckNm)
//	if err != nil {
//
//	}
//	sliceImg := SliceImg(getImgFile, pRequest.SliceHeight)
//	// 오리지널URL에서 슬라이스 하였으니 슬라이스별로 번호 붙여서 저장해야함
//	S3UploadImgFile(pRequest.BckNm, sliceImg)
//	return
//}
//
//// ImgResizeSlice : 리사이즈,슬라이스처리함수
//func ImgResizeSlice(pRequest ImgConvertRequest) (resp []ImgConvertReply, err error) {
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
//	S3UploadImgFile(pRequest.BckNm, resizeSliceImg)
//	return
//}
//
//// ImgReszieBlur : 리사이즈,블러처리함수
//func ImgReszieBlur(pRequest ImgConvertRequest) (resp []ImgConvertReply, err error) {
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
//}
//
//// ImgBlurSlice : 블러,슬라이스처리함수
//func ImgBlurSlice(pRequest ImgConvertRequest) (resp []ImgConvertReply, err error) {
//
//	getImgFile, err := S3GetImgFile(pRequest.OrgUrl, pRequest.BckNm)
//	if err != nil {
//
//	}
//	// 블러 처리
//	blurImg := BlurImage(getImgFile, pRequest.BlurGrade)
//	// 슬라이스 처리
//	blurSliceImg := SliceImg(blurImg, pRequest.SliceHeight)
//    S3UploadImgFile(pRequest.BckNm, blurSliceImg)
//	return
//}
//
//// ImgResizeBlurSlice : 리사이즈, 블러, 슬라이스처리함수
//func ImgResizeBlurSlice(pRequest ImgConvertRequest) (resp []ImgConvertReply, err error) {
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
//}

//// AwsS3ResizeBlurImg : 이미지 리사이즈, 블러 처리 후 저장 함수
//func AwsS3ResizeBlurImg(pBckNm string, pOrgUrl, pTgtUrl string, pSigma float64, pWidth int) (rslt bool, errCd string, errMsg string) {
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
//}
//
//// AwsS3ResizeSliceImg : 이미지 리사이즈, 슬라이스 처리 후 저장 함수
//func AwsS3ResizeSliceImg(pBckNm string, pOrgUrl, pTgtUrl string, pWidth, pSliceHeight int) (rslt bool, errCd string, errMsg string) {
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
//		for i, y := 0, 0; y <= numSlicesY; y++ {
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
//}
//
//// AwsS3ResizeSliceImg : 이미지 리사이즈, 블러, 슬라이스 처리 후 저장 함수
//func AwsS3ResizeBlurSliceImg(pRequest ImgConvertRequest) (bool, string, string, []ImgConvertReply) {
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
//		for i, y := 0, 0; y <= numSlicesY; y++ {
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
//}

func encodeImage(w io.Writer, img image.Image, ext string) error {
	switch ext {
	case ".jpg", ".jpeg":
		return jpeg.Encode(w, img, nil)
	case ".png":
		return png.Encode(w, img)
	default:
		return fmt.Errorf("unsupported image format: %s", ext)
	}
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

// AWS 이미지 파일 불러오기(정상적인 이미지 각도 작업)
func S3GetImgFile(pOrgUrl, pBckNm string) (image.Image, error) {
	var (
		bckDmn string
		res    image.Image
	)

	bckDmn = "https://" + pBckNm + ".s3.ap-northeast-2.amazonaws.com/"
	pOrgUrl = strings.ReplaceAll(pOrgUrl, bckDmn, "")

	S3Client := AwsS3Client()

	input := &s3.GetObjectInput{
		Bucket: aws.String(pBckNm),
		Key:    aws.String(pOrgUrl),
	}

	resp, err := S3Client.GetObject(context.TODO(), input)
	if err != nil {
		return res, err
	}

	// 이미지 재사용시 필요함
	ByteBody, _ := io.ReadAll(resp.Body)
	resp.Body = io.NopCloser(bytes.NewBuffer(ByteBody))

	//// 원본 이미지의 회전도 확인
	//_, orientaion := imageOrientation(bytes.NewReader(ByteBody))

	//// 이미지 데이터 변환
	//imageData, err := io.ReadAll(resp.Body)
	//if err != nil {
	//	return res, err
	//}

	//readImage := bytes.NewReader(imageData)

	// 이미지 디코딩
	res, err = imaging.Decode(resp.Body, imaging.AutoOrientation(true))
	if err != nil {
		return res, err
	}

	err = imaging.Save(res, "output123.jpg")
	////img = imaging.AutoOrientation(true)
	//// 원본이미지의 회전비에 따라 정상회전
	//switch orientaion {
	//case 180:
	//	img = imaging.Rotate180(img)
	//case 270:
	//	img = imaging.Rotate90(img)
	//case 90:
	//	img = imaging.Rotate270(img)
	//}

	return res, err
}

// 이미지 리사이즈 처리
func ResizeImg(pImg image.Image, pImgResolCd string) image.Image {

	var pWidth int

	switch pImgResolCd {
	case bcnmafiacart.ImgSize375:
		pWidth = 375
	case bcnmafiacart.ImgSize600:
		pWidth = 600
	}

	// 리사이징
	resizedImg := resize.Resize(uint(pWidth), 0, pImg, resize.Lanczos3)
	//resizedImg := imaging.Resize(pImg, pWidth, 0, imaging.Lanczos)
	return resizedImg
}

// 이미지 블러 처리
func BlurImage(pImage image.Image, pSigma float64) image.Image {
	blurredImages := imaging.Blur(pImage, pSigma)

	// 이미지 배열일 경우 매개변수와 응답을 []image.Image 변경해준다
	//for i, img := range images {
	//	blurredImages[i] = imaging.Blur(img0, 10.0)
	//}

	return blurredImages
}

// 이미지 슬라이스 처리
func SliceImg(pImage image.Image, pSliceHeight int) []image.Image {

	var res []image.Image

	bounds := pImage.Bounds()
	imgWidth := bounds.Max.X  // 이미지 너비 (픽셀단위)
	imgHeight := bounds.Max.Y // 이미지 높이 (픽셀단위)

	//// 확장자를 제외한 이미지 이름
	//imgExt := filepath.Ext(pOrgUrl)
	//imgName := pOrgUrl[:len(pOrgUrl)-len(imgExt)]

	// 이미지 슬라이스(슬라이싱할 높이만큼)
	if pSliceHeight > 0 {

		numSlicesY := imgHeight / pSliceHeight

		// 마지막 슬라이스의 높이 계산
		lastSliceHeight := imgHeight % pSliceHeight

		for i, y := 0, 0; y <= numSlicesY; y++ {

			var curSliceHeight int // 현재슬라이스높이
			if y == numSlicesY && lastSliceHeight > 0 {
				// 마지막 슬라이스의 높이가 0보다 큰 경우
				curSliceHeight = lastSliceHeight
			} else {
				curSliceHeight = pSliceHeight
			}

			sliceRect := image.Rect(0, y*pSliceHeight, imgWidth, y*pSliceHeight+curSliceHeight)

			slice := imaging.Crop(pImage, sliceRect)
			res = append(res, slice)
			i++
		}
	}
	return res
}

//// 이미지 업로드 함수
//func S3UploadImgFile(pBckNm string, pImage []image.Image) (resp ImgConvertReply) {
//
//	S3Client := AwsS3Client()
//
//	for i, SliceInfo := range pImage {
//		buf := new(bytes.Buffer)
//		err := encodeImage(buf, SliceInfo, filepath.Ext(pOrgUrl))
//		if err != nil {
//			return
//		}
//
//		sliceSeq := fmt.Sprintf("[%d]", i+1)
//		pTgtUrl = imgName + sliceSeq + filepath.Ext(pOrgUrl)
//
//		putInput := &s3.PutObjectInput{
//			Bucket: aws.String(pBckNm),
//			Body:   bytes.NewReader(buf.Bytes()),
//			Key:    aws.String(pTgtUrl),
//		}
//
//		_, err = S3Client.PutObject(context.TODO(), putInput)
//		if err != nil {
//			return
//		}
//	}
//
//	return
//}
