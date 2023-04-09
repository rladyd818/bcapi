package page

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/morkid/paginate"
	"gorm.io/gorm"
	"io/ioutil"
	"net/http"
)

type SimplyPageInfo struct {
	Page       int64 `json:"page_number"`               // 페이지	번호 - 현재 페이지의 번호
	Size       int64 `json:"page_record_count"`         // 페이지	당	레코드	수 - 페이지당 목록 수
	TotalPages int64 `json:"page_tot_count"`            // 페이지	총	수 - 페이지 총 수
	Total      int64 `json:"record_tot_count"`          // 레코드	총	수 - 레코드 총 수
	Last       bool  `json:"last_page_fg"`              // 최종	페이지	여부 - 마지막 페이지 여부
	First      bool  `json:"first_page_fg"`             // 첫번째	페이지	여부 - 첫 페이지 여부
	Visible    int64 `json:"current_page_record_count"` // 현재	페이지	레코드	수 - 현재 페이지의 레코드 수
	//MaxPage    int64 `json:"max_page_no"`               // 최대 페이지 번호 - request에서 1부터 요청하고, 쿼리 요청전에 데이터를 만들 때 1을 빼서 적용하기 때문에 필요 없음
}

func NewSimplyPageByDefault() *SimplyPageInfo {
	return &SimplyPageInfo{
		Page: 0,
		Size: 10,
	}
}

func NewSimplyPageBySize(page int64, size int64) *SimplyPageInfo {
	return &SimplyPageInfo{
		Page: page - 1,
		Size: size,
	}
}

func (sp *SimplyPageInfo) GetPage() int64 {
	return sp.Page
}
func (sp *SimplyPageInfo) SetPage(page int64) {
	sp.Page = page
}

func (sp *SimplyPageInfo) GetSize() int64 {
	return sp.Size
}
func (sp *SimplyPageInfo) SetSize(size int64) {
	sp.Size = size
}

func (sp *SimplyPageInfo) SetPageNSize(page int64, size int64) {
	sp.Page = page
	sp.Size = size
}

func (sp *SimplyPageInfo) SimplyMustNewPagination(db *gorm.DB, res interface{}) (error, *SimplyPageInfo) {
	var (
		err         error
		data, query string
		pageResult  paginate.Page
		req         *http.Request
	)

	data = `
		{
			"page": "%d",
			"size": "%d",
			"sort": "%s",
			"filters": "%s"
		}
	`
	// pageNo를 1부터 시작하는 숫자로 정했으므로 이 모듈에 맞춰 1을 빼줌
	query = fmt.Sprintf(data, sp.GetPage(), sp.GetSize(), "", "")

	body := ioutil.NopCloser(bytes.NewReader([]byte(query)))

	req = &http.Request{
		Method: "POST",
		Body:   body,
	}

	// cache 설정
	db = db.Session(&gorm.Session{PrepareStmt: true})

	// paginate 패키지에서 에러 반환이 안되기 때문에 비효율적이지만 별 수 없이 쿼리를 먼저 한번 돌려서 에러체크
	err = db.Limit(int(sp.GetSize())).Offset(int(sp.GetPage())).Find(res).Error
	if err != nil {
		return err, sp
	}

	pageResult = paginate.New().With(db).Request(req).Response(res)

	_, err = json.MarshalIndent(pageResult, "", "  ")
	//str, err := json.MarshalIndent(pageResult, "", "  ")
	if err != nil {
		return err, sp
	}

	sp.Page = pageResult.Page + 1
	sp.Size = pageResult.Size
	sp.TotalPages = pageResult.TotalPages
	sp.Total = pageResult.Total
	sp.Last = pageResult.Last
	sp.First = pageResult.First
	sp.Visible = pageResult.Visible
	//sp.MaxPage = pageResult.MaxPage + 1

	return err, sp
}

func (sp *SimplyPageInfo) SimplyPagination(db *gorm.DB, pageNo int64, pageRecNum int64, res interface{}) (error, *SimplyPageInfo) {

	if sp == nil {
		sp = NewSimplyPageBySize(pageNo, pageRecNum)
	}

	sp.SetPage(pageNo - 1)
	sp.SetSize(pageRecNum)

	return sp.SimplyMustNewPagination(db, res)
}
