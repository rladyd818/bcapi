package utility

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/morkid/paginate"
	"gorm.io/gorm"
	"io/ioutil"
	"net/http"
)

// Param :
type Param struct {
	DB      *gorm.DB
	Page    int
	Limit   int
	OrderBy []string
	ShowSQL bool
}

type Pagination struct {
	Offset     int64  `json:"offset"`
	PageSize   int64  `json:"pageSize"`
	Page       int64  `json:"page"`
	Sort       string `json:"sort"`
	TotalRows  int64  `json:"totalRows"`
	TotalPages int64  `json:"totalPages"`
	PrevPage   int64  `json:"prevPage"`
	NextPage   int64  `json:"nextPage"`
}

// // ReadyForPaging: DB로 페이지관련 데이터들을 가져올 때 사용할 데이터들을 설정한다
// func (p *Pagination) ReadyForPaging(c *gin.Context) error {
// 	page, err := strconv.Atoi(c.Query("page"))
// 	if err != nil {
// 		return err
// 	}
// 	p.Page = page

// 	pageSize, err := strconv.Atoi(c.Query("pageSize"))
// 	if err != nil {
// 		return err
// 	}
// 	p.PageSize = pageSize

// 	p.Sort = c.Query("sort")
// 	p.Offset = (page - 1) * pageSize

// 	return nil
// }

// ReadyForReturn: 클라이언트에서 요청한 페이징에 필요한 데이터들을 설정한다
func (p *Pagination) ReadyForReturn() error {
	p.TotalPages = p.TotalRows / p.PageSize
	if 1 > p.TotalPages {
		p.TotalPages += 1
	}
	if p.TotalRows%p.PageSize > 0 && p.Page >= 1 && p.TotalRows > p.PageSize {
		p.TotalPages += 1
	}

	if p.TotalPages < p.Page {
		return errors.New("요청한 페이지가 전체 페이지수 보다 큽니다")
	}

	if p.TotalPages > p.Page && p.Page > 1 {
		p.PrevPage = p.Page - 1
	} else if p.TotalPages == p.Page {
		p.PrevPage = p.Page - 1
	} else {
		p.PrevPage = -1
	}

	if p.TotalPages > p.Page {
		p.NextPage = p.Page + 1
	} else {
		p.NextPage = -1
	}

	return nil
}

// Paginate : DB에서 클라이언트의 테이블에 보여줄 데이터를 가져온다
func Paginate(p *Pagination) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Offset(int(p.Offset)).Limit(int(p.PageSize)).Order(p.Sort)
	}
}

// MblePaginate : 모바일용 페이징
// @Summary :
// @Description :
// @Param page int, pageSize int, orderString string
// @Return *gorm.DB
func MblePaginate(pPage int, pPageSize int, pOrderString string) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		if pPage == 0 {
			pPage = 1
		}
		switch {
		case pPageSize > bcnmafiacommon.MaxPaginateListCnt:
			pPageSize = bcnmafiacommon.MaxPaginateListCnt
		case pPageSize <= 0:
			pPageSize = bcnmafiacommon.DfltListCnt
		}
		offset := (pPage - 1) * pPageSize

		return db.Offset(offset).Limit(pPageSize).Order(pOrderString)
	}
}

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

func (sp *SimplyPageInfo) NewSp(page int64, size int64) {
	sp.SetPage(page)
	sp.SetSize(size)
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

func (sp *SimplyPageInfo) SimplyPagination(db *gorm.DB, pageNo int64, pageRecNum int64, res interface{}) (error, *SimplyPageInfo) {
	var (
		err         error
		data, query string
		pageResult  paginate.Page
		req         *http.Request
	)

	if sp == nil {
		sp = new(SimplyPageInfo)
	}

	sp.SetPage(pageNo - 1)
	sp.SetSize(pageRecNum)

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
	//PrintLog(nil, bcncommon.SystemLogDebug, "TinyDefaultPagination --> MarshalIndent str", string(str))
	if err != nil {
		PrintLog(nil, bcncommon.SystemLogError, "TinyDefaultPagination --> MarshalIndent err", err.Error())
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
