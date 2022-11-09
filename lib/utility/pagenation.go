package utility

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	"bytes"
	"encoding/json"
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/morkid/paginate"
	"gorm.io/gorm"
	"io/ioutil"
	"strconv"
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

// Paginate: DB에서 클라이언트의 테이블에 보여줄 데이터를 가져온다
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
	Page       int64 `json:"page_no"`                // 현재 페이지의 번호
	Size       int64 `json:"size_number"`            // 페이지당 목록 수
	MaxPage    int64 `json:"max_page_no"`            // 마지막페이지 번호?
	TotalPages int64 `json:"total_pages_number"`     // 페이지 총 수
	Total      int64 `json:"total_records_number"`   // 레코드 총 수
	Last       bool  `json:"last_bool"`              // 마지막 페이지 여부
	First      bool  `json:"first_bool"`             // 첫 페이지 여부
	Visible    int64 `json:"current_records_number"` // 현재 페이지의 레코드 수
}

func (sp *SimplyPageInfo) SetPage(page int64) {
	sp.Page = page
}

func (sp *SimplyPageInfo) SimplyPaginationDefault(db *gorm.DB, c *gin.Context, pageNo int64, pageRecNum int64, res interface{}) (error, *SimplyPageInfo) {
	var (
		err        error
		query      string
		pageResult paginate.Page
	)
	query, err = ConvertMapToJson(map[string]interface{}{"page": strconv.FormatInt(pageNo, 10), "size": strconv.FormatInt(pageRecNum, 10), "sort": "", "filters": ""})
	if err != nil {
		PrintLog(bcncommon.SystemLogError, "TinyDefaultPagination --> query", query)
		return err, &SimplyPageInfo{}
	}
	body := ioutil.NopCloser(bytes.NewReader([]byte(query)))
	c.Request.Body = body
	pageResult = paginate.New().With(db).Request(c.Request).Response(res)

	str, err := json.MarshalIndent(pageResult, "", "  ")
	PrintLog(bcncommon.SystemLogDebug, "TinyDefaultPagination --> MarshalIndent str", string(str))
	if err != nil {
		PrintLog(bcncommon.SystemLogError, "TinyDefaultPagination --> MarshalIndent err", err.Error())
		return err, &SimplyPageInfo{}
	}

	return err, &SimplyPageInfo{
		Page:       pageResult.Page,
		Size:       pageResult.Size,
		MaxPage:    pageResult.MaxPage,
		TotalPages: pageResult.TotalPages,
		Total:      pageResult.Total,
		Last:       pageResult.Last,
		First:      pageResult.First,
		Visible:    pageResult.Visible,
	}
}
