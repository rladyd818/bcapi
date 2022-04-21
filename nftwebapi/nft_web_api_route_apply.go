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
		rgNFTWeb.POST("/keymake", keyMake)                  // node 설치용 키생성
		rgNFTWeb.POST("/getbalance", getBalance)            // 잔액조회
		rgNFTWeb.POST("/ethtransferring", ethTransferring)  // 전송
		rgNFTWeb.POST("/smartcontractdistb", smctrtdistbtn) // smart contract deploy
		rgNFTWeb.POST("/smartcontractload", smctrtload)     // smart contract load
		rgNFTWeb.POST("/smartcontractquery", smctrtquery)   // smart contract query
		rgNFTWeb.POST("/smartcontracttx", smctrttx)         // smart contract tx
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

	rgNFTWebAPICom := r.Group("com")
	{
		rgNFTWebAPICom.POST("coinprice", CoinPrice)   // 코인가격
		rgNFTWebAPICom.POST("psupload", PSUpLoad)     // presign 업로드
		rgNFTWebAPICom.POST("psdownload", PSDownLoad) // presign 다운로드
		rgNFTWebAPICom.POST("upload", UpLoad)         // 업로드
		// rgNFTWebAPICom.POST("download", DownLoad)     // 다운로드
	}
}
