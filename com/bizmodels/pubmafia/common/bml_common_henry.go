package common

// SysImgListInqReq COM-05-012 시스템 이미지 목록 조회
type SysImgListInqReq struct {
	SysImgCd   string `json:"system_img_code" binding:"required"` //시스템이미지코드
	ImgResolCd string `json:"img_resolu_code" binding:"required"` //이미지해상도코드
}
