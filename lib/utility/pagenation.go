package utility

import (
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	"errors"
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

		if offset == 0 {
			offset = 1
		}

		return db.Offset(offset).Limit(pPageSize).Order(pOrderString)
	}
}
