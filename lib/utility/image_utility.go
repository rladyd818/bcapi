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

//func createImageSlice(imageFiles []string) ([]image.Image, error) {
//	var imageSlice []image.Image
//
//	for _, imagePath := range imageFiles {
//		file, err := os.Open(imagePath)
//		if err != nil {
//			return nil, err
//		}
//		defer file.Close()
//
//		var img image.Image
//		if strings.HasSuffix(strings.ToLower(imagePath), ".jpg") || strings.HasSuffix(strings.ToLower(imagePath), ".jpeg") {
//			img, err = jpeg.Decode(file)
//		} else if strings.HasSuffix(strings.ToLower(imagePath), ".png") {
//			img, err = png.Decode(file)
//		} else {
//			return nil, fmt.Errorf("지원하지 않는 이미지 포맷입니다")
//		}
//
//		if err != nil {
//			return nil, err
//		}
//
//		imageSlice = append(imageSlice, img)
//	}
//	return imageSlice, nil
//}
//
//// 이미지 슬라이스
//// 이미지 슬라이스 저장 함수
//func saveImageSlice(img image.Image, imageNameOnly, imageExtension string) error {
//	// 슬라이스할 크기 (픽셀 단위)
//	sliceWidth := 200
//	sliceHeight := 200
//
//	bounds := img.Bounds()
//	numSlicesX := bounds.Max.X / sliceWidth
//	numSlicesY := bounds.Max.Y / sliceHeight
//
//	for y := 0; y < numSlicesY; y++ {
//		for x := 0; x < numSlicesX; x++ {
//			slice := imaging.Crop(img, image.Rect(x*sliceWidth, y*sliceHeight, (x+1)*sliceWidth, (y+1)*sliceHeight))
//			sliceFileName := fmt.Sprintf("%s_%d_%d.%s", imageNameOnly, x, y, imageExtension)
//			err := imaging.Save(slice, sliceFileName)
//			if err != nil {
//				return err
//			}
//		}
//	}
//	return nil
//}

//// 이미지 슬라이스 함수
//func sliceImage(client *s3.Client, bucket, key, extension string) ([]image.Image, error) {
//	// 이미지 파일 가져오기
//	getObjectOutput, err := client.GetObject(context.TODO(), &s3.GetObjectInput{
//		Bucket: &bucket,
//		Key:    &key,
//	})
//	if err != nil {
//		return nil, fmt.Errorf("이미지 파일을 가져오는 중에 오류가 발생했습니다: %v", err)
//	}
//	defer getObjectOutput.Body.Close()
//
//	// 이미지 파일 읽기
//	imageData, err := ioutil.ReadAll(getObjectOutput.Body)
//	if err != nil {
//		return nil, fmt.Errorf("이미지 파일을 읽는 중에 오류가 발생했습니다: %v", err)
//	}
//
//	// 이미지 로드
//	var img image.Image
//	switch extension {
//	case "jpg", "jpeg":
//		img, err = jpeg.Decode(bytes.NewReader(imageData))
//	case "png":
//		img, err = png.Decode(bytes.NewReader(imageData))
//	default:
//		return nil, fmt.Errorf("지원되지 않는 이미지 확장자입니다: %s", extension)
//	}
//	if err != nil {
//		return nil, fmt.Errorf("이미지를 디코딩하는 중에 오류가 발생했습니다: %v", err)
//	}
//
//	// 이미지 슬라이싱
//	sliceWidth := 200 // 슬라이스할 너비 (픽셀 단위)
//	sliceHeight := 200
//	bounds := img.Bounds()
//	numSlicesX := bounds.Max.X / sliceWidth
//	numSlicesY := bounds.Max.Y / sliceHeight
//	slicedImages := make([]image.Image, 0, numSlicesX*numSlicesY)
//
//	for y := 0; y < numSlicesY; y++ {
//		for x := 0; x < numSlicesX; x++ {
//			slice := imaging.Crop(img, image.Rect(x*sliceWidth, y*sliceHeight, (x+1)*sliceWidth, (y+1)*sliceHeight))
//			slicedImages = append(slicedImages, slice)
//		}
//	}
//
//	return slicedImages, nil
//}

//// 이미지 블러 처리
//func blurImages(images []image.Image) []image.Image {
//	blurredImages := make([]image.Image, len(images))
//
//	for i, img := range images {
//		blurredImages[i] = imaging.Blur(img, 10.0)
//	}
//
//	return blurredImages
//}

// AwsS3ResizeUploadFile : 업로드된 S3 Bucket안의 이미지를 리사이징해서 다시 업로드
func AwsS3ResizeUploadFile(pBckNm string, pOrgUrl, pTgtUrl string, width, height int) (rslt bool, errCd string, errMsg string) {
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

	//// 원본 이미지의 회전도 확인
	//_, orientaion := imageOrientation(bytes.NewReader(ByteBody))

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

	// 리사이즈된 이미지를 버퍼에 인코딩합니다.
	buf := new(bytes.Buffer)
	err = encodeImage(buf, img, filepath.Ext(pOrgUrl))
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
