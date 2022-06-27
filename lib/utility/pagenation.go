package utility

import (
	bmlcommon "bcapi/com/bizmodels/common"
	"errors"
	"math"

	"gorm.io/gorm"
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

//func (p *Pagination) GetOffset() int64 {
//	return (p.GetPage() - 1) * p.GetLimit()
//}

//func (p *Pagination) GetLimit() int64 {
//	if p.Limit == 0 {
//		p.Limit = 10
//	}
//	return p.Limit
//}

func (p *Pagination) GetOffset() int64 {
	return (p.GetPage() - 1) * p.GetPageSize()
}

func (p *Pagination) GetPageSize() int64 {
	if p.PageSize == 0 {
		p.PageSize = 10
	}
	return p.PageSize
}

func (p *Pagination) GetPage() int64 {
	if p.Page == 0 {
		p.Page = 1
	}
	return p.Page
}

func (p *Pagination) GetSort() string {
	return p.Sort
}

func InitSimplePagination(pPageInfoReq bmlcommon.PageInfoReq, sortColumnName string, sortType string) Pagination {
	return Pagination{Offset: (pPageInfoReq.PageNo - 1) * pPageInfoReq.Pagerecnum,
		Page:     pPageInfoReq.PageNo,
		PageSize: pPageInfoReq.Pagerecnum,
		Sort:     sortColumnName + " " + sortType}
}

// SimplePaginate
// example : simplepagination_sample() 소스 전체검색 해보기
func SimplePaginate(value interface{}, pagination *Pagination, db *gorm.DB) func(db *gorm.DB) *gorm.DB {
	var totalRows int64
	db.Model(value).Count(&totalRows)

	pagination.TotalRows = totalRows
	totalPages := int64(math.Ceil(float64(totalRows) / float64(pagination.PageSize)))
	pagination.TotalPages = totalPages
	if pagination.Page > pagination.TotalPages {
		pagination.Page = pagination.TotalPages
	}

	return func(db *gorm.DB) *gorm.DB {
		if pagination.Sort != "" {
			db = db.Offset(int(pagination.GetOffset())).Limit(int(pagination.GetPageSize())).Order(pagination.GetSort())
		} else {
			db = db.Offset(int(pagination.GetOffset())).Limit(int(pagination.GetPageSize()))
		}
		return db
	}
}

func SetPageInfo(pagination Pagination) bmlcommon.PageDtlsInfo {
	return bmlcommon.PageDtlsInfo{
		TotRecCnt:  pagination.TotalRows,
		TotPageCnt: pagination.TotalPages,
		Page:       pagination.Page,
		BefPage:    pagination.PrevPage,
		NextPage:   pagination.NextPage,
	}
}
