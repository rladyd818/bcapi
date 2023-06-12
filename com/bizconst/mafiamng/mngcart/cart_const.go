package mngcart

const (
	// 첨부파일구분코드
	PostApndFileImg    = "CA01000001" // 사진
	PostApndFileVideo  = "CA01000002" // 동영상
	PostApndFileSondsc = "CA01000003" // 사운드
	PostApndFile       = "CA01000004" // 파일

	// 카르텔 맴버 구분 코드
	CartMmbDvMaster = "CA02500001" // 개설자
	CartMmbDvAdmin  = "CA02500002" // 운영자
	CartMmbDvCommon = "CA02500003" // 회원

	// 이미지 해상도
	ImgSize1    = "CM00300001" // 원본
	ImgSize60   = "CM00300060" // 60*60 60 	60	60
	ImgSize375  = "CM00300375" // 375*250 370 	375	250
	ImgSize1920 = "CM00301920" // 1920*30 1920 	1920	30

	// 한글반환단어
	RtnNeed    = "필요"
	RtnNotNeed = "불필요"
)
