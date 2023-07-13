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

	"html/template"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"io"
	"io/ioutil"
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

// 이미지 슬라이싱후 S3저장 함수
func AWSS3SliceImage(pBckNm, pOrgUrl, pTgtUrl string, pSliceCnt, pSliceHeight int) (rslt bool, errCd string, errMsg string) {

	var bckDmn string
	bckDmn = "https://" + pBckNm + ".s3.ap-northeast-2.amazonaws.com/"
	pOrgUrl = strings.ReplaceAll(pOrgUrl, bckDmn, "")

	S3Client := AwsS3Client()

	// 이미지 파일 가져오기
	resp, err := S3Client.GetObject(context.TODO(), &s3.GetObjectInput{
		Bucket: aws.String(pBckNm),
		Key:    aws.String(pOrgUrl),
	})
	if err != nil {
		return false, "", ""
	}
	defer resp.Body.Close()

	ByteImage, _ := io.ReadAll(resp.Body)
	resp.Body = io.NopCloser(bytes.NewBuffer(ByteImage))
	// 이미지 로드

	var (
		img       image.Image
		extension = strings.ToLower(filepath.Ext(pOrgUrl))
	)
	switch extension {
	case ".jpg", ".jpeg":
		img, err = jpeg.Decode(bytes.NewReader(ByteImage))
	case ".png":
		img, err = png.Decode(bytes.NewReader(ByteImage))
	default:
		return false, "", "지원되지 않는 이미지 확장자입니다"
	}
	if err != nil {
		return false, "", "이미지를 디코딩하는 중에 오류가 발생했습니다"
	}

	bounds := img.Bounds()
	imgWidth := bounds.Max.X  // 이미지 너비 (픽셀단위)
	imgHeight := bounds.Max.Y // 이미지 높이 (픽셀단위)

	// 확장자를 제외한 이미지 이름
	imgExt := filepath.Ext(pTgtUrl)
	imgName := pTgtUrl[:len(pTgtUrl)-len(imgExt)]

	// 이미지 슬라이싱 (슬라이스 갯수만큼)
	if pSliceCnt > 0 {

		// 슬라이스할 높이 계산
		sliceHeight := imgHeight / pSliceCnt

		for i, y := 0, 0; y < pSliceCnt; y++ {
			sliceRect := image.Rect(0, y*sliceHeight, imgWidth, (y+1)*sliceHeight)
			slice := imaging.Crop(img, sliceRect)

			buf := new(bytes.Buffer)
			err = encodeImage(buf, slice, filepath.Ext(pOrgUrl))
			if err != nil {
				return false, "", err.Error()
			}

			sliceSeq := fmt.Sprintf("[%d]", i)
			pTgtUrl = imgName + sliceSeq + filepath.Ext(pOrgUrl)

			putInput := &s3.PutObjectInput{
				Bucket: aws.String(pBckNm),
				Body:   bytes.NewReader(buf.Bytes()),
				Key:    aws.String(pTgtUrl),
			}

			_, err = S3Client.PutObject(context.TODO(), putInput)
			if err != nil {
				return false, "", err.Error()
			}
			i++
		}
	}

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

			slice := imaging.Crop(img, sliceRect)

			buf := new(bytes.Buffer)
			err = encodeImage(buf, slice, filepath.Ext(pOrgUrl))
			if err != nil {
				return false, "", err.Error()
			}

			sliceSeq := fmt.Sprintf("[%d]", i)
			pTgtUrl = imgName + sliceSeq + filepath.Ext(pOrgUrl)

			putInput := &s3.PutObjectInput{
				Bucket: aws.String(pBckNm),
				Body:   bytes.NewReader(buf.Bytes()),
				Key:    aws.String(pTgtUrl),
			}

			_, err = S3Client.PutObject(context.TODO(), putInput)
			if err != nil {
				return false, "", err.Error()
			}
			i++
		}
	}
	return true, "", ""
}

// 이미지 블러 처리
func BlurImages(image image.Image, pSigma float64) image.Image {
	blurredImages := imaging.Blur(image, pSigma)

	// 이미지 배열일 경우 매개변수와 응답을 []image.Image 변경해준다
	//for i, img := range images {
	//	blurredImages[i] = imaging.Blur(img0, 10.0)
	//}

	return blurredImages
}

// AwsS3ResizeUploadFile : 업로드된 S3 Bucket안의 이미지를 리사이징해서 다시 업로드
func AwsS3ResizeUploadFile(pBckNm string, pOrgUrl, pTgtUrl string, pWidth, pHeight int) (rslt bool, errCd string, errMsg string) {
	var bckDmn string
	bckDmn = "https://" + pBckNm + ".s3.ap-northeast-2.amazonaws.com/"
	pOrgUrl = strings.ReplaceAll(pOrgUrl, bckDmn, "")

	S3Client := AwsS3Client()

	input := &s3.GetObjectInput{
		Bucket: aws.String(pBckNm),
		Key:    aws.String(pOrgUrl),
	}

	resp, err := S3Client.GetObject(context.TODO(), input)
	if err != nil {
		return false, "", err.Error()
	}

	// 이미지 재사용시 핑료함
	//ByteBody, _ := io.ReadAll(resp.Body)
	//resp.Body = io.NopCloser(bytes.NewBuffer(ByteBody))
	//
	////// 원본 이미지의 회전도 확인
	////_, orientaion := imageOrientation(bytes.NewReader(ByteBody))
	//
	//// 이미지 데이터 변환
	//imageData, err := io.ReadAll(resp.Body)
	//if err != nil {
	//	return false, "", err.Error()
	//}
	//
	//readImage := bytes.NewReader(imageData)
	//
	//// 이미지 디코딩
	//img, _, err := image.Decode(readImage)
	//if err != nil {
	//	return false, "", err.Error()
	//}

	// 이미지 디코딩
	img, _, err := image.Decode(resp.Body)
	if err != nil {
		return false, "", err.Error()
	}
	//// 원본이미지의 회전비에 따라 정상회전
	//switch orientaion {
	//case 180:
	//	img = imaging.Rotate180(img)
	//case 270:
	//	img = imaging.Rotate270(img)
	//case 90:
	//	img = imaging.Rotate90(img)
	//}
	//
	//// 이미지 리사이징
	//resizedImg := imaging.Resize(img, width, height, imaging.Lanczos)

	// 리사이징
	resizedImg := resize.Resize(uint(pWidth), uint(pHeight), img, resize.Lanczos3)
	//blurResized := BlurImages(img, 10)

	// 리사이즈된 이미지를 버퍼에 인코딩합니다.
	buf := new(bytes.Buffer)
	err = encodeImage(buf, resizedImg, filepath.Ext(pTgtUrl))
	if err != nil {
		return false, "", err.Error()
	}

	putInput := &s3.PutObjectInput{
		Bucket: aws.String(pBckNm),
		Body:   bytes.NewReader(buf.Bytes()),
		Key:    aws.String(pTgtUrl),
	}

	_, err = S3Client.PutObject(context.TODO(), putInput)
	if err != nil {
		return false, "", err.Error()
	}

	return true, "", ""
}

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

// AwsS3ThumbNailFromVideoFile : S3
func AwsS3ThumbNailFromVideoFile(pBckNm string, pOrgUrl, pTgtUrl string, width, height int) (rslt bool, errCd string, errMsg string) {
	var bckDmn string
	bckDmn = "https://" + pBckNm + ".s3.ap-northeast-2.amazonaws.com/"
	pOrgUrl = strings.ReplaceAll(pOrgUrl, bckDmn, "")

	S3Client := AwsS3Client()

	input := &s3.GetObjectInput{
		Bucket: aws.String(pBckNm),
		Key:    aws.String(pOrgUrl),
	}

	resp, err := S3Client.GetObject(context.TODO(), input)
	if err != nil {
		return false, "", err.Error()
	}

	ByteBody, _ := io.ReadAll(resp.Body)
	resp.Body = io.NopCloser(bytes.NewBuffer(ByteBody))

	// 원본 이미지의 회전도 확인
	_, orientaion := imageOrientation(bytes.NewReader(ByteBody))

	// 이미지 데이터 변환
	imageData, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return false, "", err.Error()
	}

	readImage := bytes.NewReader(imageData)

	// 이미지 디코딩
	img, _, err := image.Decode(readImage)
	if err != nil {
		return false, "", err.Error()
	}

	// 원본이미지의 회전비에 따라 정상회전
	switch orientaion {
	case 180:
		img = imaging.Rotate180(img)
	case 270:
		img = imaging.Rotate270(img)
	case 90:
		img = imaging.Rotate90(img)
	}

	// 이미지 리사이징
	resizedImg := imaging.Resize(img, width, height, imaging.Lanczos)

	// 리사이즈된 이미지를 버퍼에 인코딩합니다.
	buf := new(bytes.Buffer)
	err = encodeImage(buf, resizedImg, filepath.Ext(pOrgUrl))
	if err != nil {
		return false, "", err.Error()
	}

	putInput := &s3.PutObjectInput{
		Bucket: aws.String(pBckNm),
		Body:   bytes.NewReader(buf.Bytes()),
		Key:    aws.String(pTgtUrl),
	}

	_, err = S3Client.PutObject(context.TODO(), putInput)
	if err != nil {
		return false, "", err.Error()
	}

	return true, "", ""
}
