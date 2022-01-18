package utility

import (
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

// Paginator :
type Paginator struct {
	TotalRecord int64 `json:"totalrecord"`
	TotalPage   int `json:"totalpage"`
	Offset      int `json:"offset"`
	Limit       int `json:"limit"`
	Page        int `json:"page"`
	PrevPage    int `json:"prevpage"`
	NextPage    int `json:"nextpage"`
}

// paging: 
// func Paginate(r *http.Request) func(db *gorm.DB) *gorm.DB {
// 	return func (db *gorm.DB) *gorm.DB {
// 	  page, _ := strconv.Atoi(r.Query("page"))
// 	  if page == 0 {
// 		page = 1
// 	  }
  
// 	  pageSize, _ := strconv.Atoi(r.Query("page_size"))
// 	  switch {
// 	  case pageSize > 100:
// 		pageSize = 100
// 	  case pageSize <= 0:
// 		pageSize = 10
// 	  }
  
// 	  offset := (page - 1) * pageSize
// 	  return db.Offset(offset).Limit(pageSize)
// 	}
//   }
  
//   db.Scopes(Paginate(r)).Find(&users)
//   db.Scopes(Paginate(r)).Find(&articles)

// Paging :
func Paging(p *Param, result interface{}) *Paginator {
	db := p.DB

	if p.ShowSQL {
		db = db.Debug()
	}
	if p.Page < 1 {
		p.Page = 1
	}
	if p.Limit == 0 {
		p.Limit = 10
	}
	if len(p.OrderBy) > 0 {
		for _, o := range p.OrderBy {
			db = db.Order(o)
		}
	}

	done := make(chan bool, 1)
	var paginator Paginator
	var count int64
	var offset int

	go countRecords(db, result, done, &count)

	if p.Page == 1 {
		offset = 0
	} else {
		offset = (p.Page - 1) * p.Limit
	}

	db.Limit(p.Limit).Offset(offset).Find(result)
	<-done

	paginator.TotalRecord = count
	paginator.Page = p.Page

	paginator.Offset = offset
	paginator.Limit = p.Limit
	paginator.TotalPage = int(math.Ceil(float64(count) / float64(p.Limit)))

	if p.Page > 1 {
		paginator.PrevPage = p.Page - 1
	} else {
		paginator.PrevPage = p.Page
	}

	if p.Page == paginator.TotalPage {
		paginator.NextPage = p.Page
	} else {
		paginator.NextPage = p.Page + 1
	}
	return &paginator
}

// countRecords :
func countRecords(db *gorm.DB, anyType interface{}, done chan bool, count *int64) {
	db.Model(anyType).Count(count)
	done <- true
}
