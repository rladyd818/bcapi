package utility

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"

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
	Offset     int    `json:"offset"`
	PageSize   int    `json:"pageSize"`
	Page       int    `json:"page"`
	Sort       string `json:"sort"`
	TotalRows  int64  `json:"totalRows"`
	TotalPages int    `json:"totalPages"`
	PrevPage   int    `json:"prevPage"`
	NextPage   int    `json:"nextPage"`
}

// ReadyForPaging: DB로 페이지관련 데이터들을 가져올 때 사용할 데이터들을 설정한다
func (p *Pagination) ReadyForPaging(c *gin.Context) error {
	page, err := strconv.Atoi(c.Query("page"))
	if err != nil {
		return err
	}
	p.Page = page

	pageSize, err := strconv.Atoi(c.Query("pageSize"))
	if err != nil {
		return err
	}
	p.PageSize = pageSize

	p.Sort = c.Query("sort")
	p.Offset = (page - 1) * pageSize

	return nil
}

// ReadyForReturn: 클라이언트에서 요청한 페이징에 필요한 데이터들을 설정한다
func (p *Pagination) ReadyForReturn() error {
	p.TotalPages = int(p.TotalRows) / p.PageSize
	if remain := int(p.TotalRows) % p.PageSize; remain >= 0 {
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
		return db.Offset(p.Offset).Limit(p.PageSize).Order(p.Sort)
	}
}
