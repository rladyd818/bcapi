package utility

import (
	bmlcommon "bcapi/com/bizmodels/common"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/jinzhu/gorm"
)

//만나이 계산 생년원일 19910817
func CalcAge(birth string) int {

	//6자리 생년월일 경우
	if len(birth) == 6 {
		//주민번호 연도 체크 후 생성
		if birth[0:0] == "0" {
			birth = "20" + birth //20??
		} else {
			birth = "19" + birth //19??
		}
	} else {
		birth = strings.Replace(birth, "-", "", -1)[:8] //생년원일 -제거
	}

	var age = 0
	t := time.Now()         //현내날짜
	year := t.Year()        //현재 연도
	month := int(t.Month()) //현재 달
	day := int(t.Day())     //현재 일

	strMonth := strconv.Itoa(month)
	strDay := strconv.Itoa(day)

	if month < 10 {
		strMonth = "0" + strMonth
	}

	if day < 10 {
		strDay = "0" + strDay
	}

	fmt.Println("strDay : ", strDay)
	fmt.Println("strMonth : ", strMonth)

	smonthday := strings.Replace(fmt.Sprint(strMonth, strDay), " ", "", -1) //현재 달과 날짜 합친 문자열 ex) 1225
	monthday, _ := strconv.Atoi(smonthday)

	sbirthyear := birth[0:4]     //ex)1991
	sbirthmonthday := birth[4:8] //ex)0817

	fmt.Println("sbirthyear : ", sbirthyear)
	fmt.Println("sbirthmonthday : ", sbirthmonthday)

	birthyear, _ := strconv.Atoi(sbirthyear)
	birthmonthday, _ := strconv.Atoi(sbirthmonthday)

	fmt.Println("monthday : ", monthday)
	fmt.Println("birthmonthday : ", birthmonthday)

	if monthday < birthmonthday {
		age = year - birthyear - 1
	} else if monthday >= birthmonthday {
		age = year - birthyear
	}

	fmt.Println("age : ", age)
	return age
}

//보험나이 계산 생년원일19910817
func InsuAge(db *gorm.DB, pinsuStrDay string, pbirth string) int {

	var dbTimeTerm bmlcommon.DbTimeTerm

	var insuAge = 0                                                     //보험나이
	var birth = pbirth                                                  //가입자 생년월일
	var startDay string = strings.Replace(pinsuStrDay, "-", "", -1)[:8] //보험시작일 -제거

	//6자리 생년월일 경우
	if len(birth) == 6 {
		//주민번호 연도 체크 후 생성
		if birth[0:0] == "0" {
			birth = "20" + birth //19??
		} else {
			birth = "19" + birth //20??
		}
	} else {
		birth = strings.Replace(birth, "-", "", -1)[:8]
	}

	insustrday, _ := time.Parse("20060102", startDay)
	//person, _ := time.Parse("20060102", birth)

	nowYear := time.Now().Year()
	year := insustrday.Year()        //보험 연도
	month := int(insustrday.Month()) //보험 달
	day := int(insustrday.Day())     //보험 일

	strMonth := strconv.Itoa(month)
	strDay := strconv.Itoa(day)

	if month < 10 {
		strMonth = "0" + strMonth
	}

	if day < 10 {
		strDay = "0" + strDay
	}

	smonthday := strings.Replace(fmt.Sprint(strMonth, strDay), " ", "", -1)
	monthday, _ := strconv.Atoi(smonthday) //보험시작일 월/일

	sbirthyear := birth[0:4]
	sbirthmonthday := birth[4:8]

	birthyear, _ := strconv.Atoi(sbirthyear)
	birthmonthday, _ := strconv.Atoi(sbirthmonthday)

	fmt.Println("nowYear : ", nowYear)
	fmt.Println("birthyear : ", birthyear)
	fmt.Println("monthday : ", monthday)
	fmt.Println("birthmonthday : ", birthmonthday)

	if monthday < birthmonthday {
		insuAge = year - birthyear - 1
	} else if monthday > birthmonthday {
		insuAge = year - birthyear
	}

	dbTimeTerm, _ = GetDbTimeTerm(db, pinsuStrDay, pbirth)
	fmt.Println(dbTimeTerm)
	fmt.Println(dbTimeTerm.TermMonth / 12)
	fmt.Println(dbTimeTerm.TermMonth % 12)

	compareMonth := math.Abs(float64(dbTimeTerm.TermMonth % 12))

	fmt.Println("compareMonth : ", compareMonth)

	if compareMonth > 5 {
		insuAge = insuAge + 1
	} else {
		insuAge = insuAge + 0
	}
	fmt.Println("생년월일식 보험나이계산 insuAge : ", insuAge)

	return insuAge
}

//만나이 계산 주민등록번호 910817xxxxxx
func ResRegcalcAge(regRegNumber string) int {
	fmt.Println(regRegNumber)
	//regRegNumber 910817
	var age = 0
	var memyear = ""
	t := time.Now()
	year := t.Year()        //현재 연도
	month := int(t.Month()) //현재 달
	day := int(t.Day())     //현재 일

	strMonth := strconv.Itoa(month)
	strDay := strconv.Itoa(day)

	if month < 10 {
		strMonth = "0" + strMonth
	}
	if day < 10 {
		strDay = "0" + strDay
	}

	//뒷자리가없는경우
	if len(regRegNumber) == 6 {
		if regRegNumber[0:0] == "0" {
			memyear = "20" + regRegNumber[:2] //20??
		} else {
			memyear = "19" + regRegNumber[:2] //19??
		}
	} else {
		if regRegNumber[0:0] == "0" {
			memyear = "20" + regRegNumber[:2] //20??
		} else {
			memyear = "19" + regRegNumber[:2] //19??
		}
	}

	smonthday := strings.Replace(fmt.Sprint(strMonth, strDay), " ", "", -1) //현재 달과 날짜 합친 문자열 ex) 1225
	monthday, _ := strconv.Atoi(smonthday)

	sbirthmonthday := regRegNumber[2:6] // 0817

	birthyear, _ := strconv.Atoi(memyear)
	birthmonthday, _ := strconv.Atoi(sbirthmonthday)

	if monthday < birthmonthday {
		age = year - birthyear - 1
	} else if monthday >= birthmonthday {
		age = year - birthyear
	}
	return age
}

//보험나이 계산 주민등록기준 910817
func ResRegInsuAge(db *gorm.DB, pinsuStrDay string, regRegNumber string) int {
	var insuAge = 0 //보험나이
	var memyear = ""
	var dbTimeTerm bmlcommon.DbTimeTerm
	//var birth = "19910817"           //가입자 생년월일
	//var startDay string = "20251005" //보험시작일
	var startDay string = strings.Replace(pinsuStrDay[:10], "-", "", -1) //보험시작일

	//뒷자리가없는경우
	if len(regRegNumber) == 6 {

		if regRegNumber[0:0] == "0" {
			memyear = "20" + regRegNumber[:2] //20??
		} else {
			memyear = "19" + regRegNumber[:2] //19??
		}
	} else {
		if regRegNumber[0:0] == "0" {
			memyear = "20" + regRegNumber[:2] //20??
		} else {
			memyear = "19" + regRegNumber[:2] //19??
		}
	}

	fmt.Println("regRegNumber[2:6] : ", regRegNumber[2:6])

	sbirthmonthday := regRegNumber[2:6] // 0817
	insustrday, _ := time.Parse("20060102", startDay)
	person, _ := time.Parse("20060102", memyear+sbirthmonthday)

	fmt.Println("person : ", person)

	year := insustrday.Year()        //보험 연도
	month := int(insustrday.Month()) //보험 달
	day := int(insustrday.Day())     //보험 일

	strMonth := strconv.Itoa(month)
	strDay := strconv.Itoa(day)

	if month < 10 {
		strMonth = "0" + strMonth
	}
	if day < 10 {
		strDay = "0" + strDay
	}

	smonthday := strings.Replace(fmt.Sprint(strMonth, strDay), " ", "", -1)
	monthday, _ := strconv.Atoi(smonthday)

	birthyear, _ := strconv.Atoi(memyear)
	birthmonthday, _ := strconv.Atoi(sbirthmonthday)

	if monthday < birthmonthday {
		insuAge = year - birthyear - 1
	} else if monthday > birthmonthday {
		insuAge = year - birthyear
	}

	//standard := person.Month() - (insustrday.Month() + 1)

	//calcstandard := math.Abs(float64(standard)) //절대값

	dbTimeTerm, _ = GetDbTimeTerm(db, pinsuStrDay, memyear+sbirthmonthday)
	fmt.Println(dbTimeTerm)
	fmt.Println(dbTimeTerm.TermMonth / 12)
	fmt.Println(dbTimeTerm.TermMonth % 12)

	compareMonth := math.Abs(float64(dbTimeTerm.TermMonth % 12))

	fmt.Println("compareMonth : ", compareMonth)

	//시작일 달이 생년월일 달보다 작을때
	if compareMonth > 5 {
		insuAge = insuAge + 1
	} else {
		insuAge = insuAge + 0
	}
	fmt.Println("주민등록번호형식 보험나이계산 insuAge : ", insuAge)

	return insuAge
}
