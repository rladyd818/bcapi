package nftwebapi

import (
	"github.com/gin-gonic/gin"
)

// 패키지 로드시 초기화
func init() {

}

// NftEthAPIApplyRoutes : ethereum applies router to the gin Engine
func NftEthAPIApplyRoutes(r *gin.RouterGroup) {

	// ethereum smart contract
	rgNFTWeb := r.Group("v1")
	{
		rgNFTWeb.POST("/keymake", keyMake)                  //
		rgNFTWeb.POST("/getbalance", getBalance)            //
		rgNFTWeb.POST("/ethtransferring", ethTransferring)  //
		rgNFTWeb.POST("/smartcontractdistb", smctrtdistbtn) //
	}
}

// NftWebAPIApplyRoutes : NFT Web API applies router to the gin Engine
func NftWebAPIApplyRoutes(r *gin.RouterGroup) {

	// faq 등록/수정/삭제/조회
	rgNFTWebAPIFaq := r.Group("faq")
	{
		rgNFTWebAPIFaq.POST("/faqregrequest", FaqRegReq)             // faq등록요청
		rgNFTWebAPIFaq.POST("/faqchangerequest", FaqChgReq)          // faq수정요청
		rgNFTWebAPIFaq.POST("/faqdeleterequest", FaqDelReq)          // faq삭제요청
		rgNFTWebAPIFaq.POST("/faqinfoinquiryrequest", FaqInfoInqReq) // faq정보조회요청
		rgNFTWebAPIFaq.POST("/faqlistinquiryrequest", FaqListInqReq) // faq목록조회요청
	}
}
