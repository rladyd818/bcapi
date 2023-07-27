package utility

import "testing"

func TestS3SaveImg(t *testing.T) {
	s3ImageURL := "https://mafia-d-file.s3.ap-northeast-2.amazonaws.com/CM00700015/CA01000001/M2624894316526298664/LnfgDsc2WD/NzQ3MjI5XzY0ODAxM18zMTEzLnBuZw==.png"
	bucketName := "mafia-d-file"

	// S3에서 이미지를 읽어온다고 가정하면, 다음과 같이 사용할 수 있습니다:
	imageData, err := S3ReadImg(bucketName, s3ImageURL)
	if err != nil {
		t.Fatalf("failed to read image from S3: %v", err)
	}

	destUrl := "https://mafia-d-file.s3.ap-northeast-2.amazonaws.com/CM00700003/80174675597291550500/94016426541429161726/CA01000001/CM00300001/NzQ3MjI5XzY0ODAxM18zMTEzLnBuZw==.png"

	// S3에 저장된 이미지를 S3에 다시 저장
	err = S3SaveImg(bucketName, destUrl, imageData)
	if err != nil {
		t.Errorf("unexpected error while saving image to S3: %v", err)
	}
}
