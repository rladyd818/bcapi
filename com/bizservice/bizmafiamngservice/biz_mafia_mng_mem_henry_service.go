package bizmafiamngservice

import (
	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiamngcommon "bcapi/com/bizconst/mafiamng/mngcommon"
	bcnmafiamngmem "bcapi/com/bizconst/mafiamng/mngmem"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	bmlmafiamngmem "bcapi/com/bizmodels/mafiamng/mngmem"
	dbmlmafiacart "bcapi/database/dbmodels/mafia/cart"
	dbmlmafiamem "bcapi/database/dbmodels/mafia/mem"
	dbmlmafianft "bcapi/database/dbmodels/mafia/nft"
	dbmlmafiastk "bcapi/database/dbmodels/mafia/stk"
	"bcapi/lib/utility"
	"database/sql"
	"errors"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/gin-gonic/gin"
	excelize "github.com/xuri/excelize/v2"
	"gorm.io/gorm"
	"os"
	"reflect"
	"strconv"
	"strings"
	"time"
)

var (
	useConfig = utility.GetConfig()
	// xlsx column names
	xlsxColNm          = [7]string{"회원번호", "회원닉네임", "회원가입상태", "회원등급", "마피아가입일", "마피아탈퇴일", "마피아휴면일"}
	xlsxFileNamePrefix = "mem_"
	xlsxFileNameSuffix = ".xlsx"
)

func init() {
}

// MmbMgntListInq1 : W-MNG-MEM-01-001	회원 관리 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntListInqReq
// @Return bmlmafiamngmem.MmbMgntListInqReply, bool, string, string
func MmbMgntListInq1(db *gorm.DB, c *gin.Context, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntListInqReq) (bmlmafiamngmem.MmbMgntListInqReply, bool, string, string) {
	var (
		reply   bmlmafiamngmem.MmbMgntListInqReply
		mmbList []bmlmafiamngmem.MmbListForMmbMgntListInq

		mmbInfo dbmlmafiamem.MmbInfo

		stCds []string

		srvrTime time.Time

		crdValid *gorm.DB
		testDB   *gorm.DB

		sp  *utility.SimplyPageInfo
		enc *utility.ErrNCode
		err error
	)

	// 회원 목록 조회
	crdValid = db.
		Select(`mmb_info.mmb_no 					MmbNo,
					mmb_info.nick 						MmbNick,
					ccist.com_cd_nm 					MmbStNm,
					ccigrd.com_cd_nm 					MmbGrdNm,
					date_format(mmb_info.Ntrydt, ?) 	Ntrydt,
					date_format(mmb_info.Wtddt, ?) 		Wtddt,
					date_format(mmb_info.Inactdt, ?) 	Inactdt
					`, bcnmafiamngmem.DateSpecifiersYMDHIS, bcnmafiamngmem.DateSpecifiersYMDHIS, bcnmafiamngmem.DateSpecifiersYMDHIS).
		Model(&mmbInfo).
		Joins(`inner join com_cd_info ccist
                    on ccist.com_cd = mmb_info.mmb_st_cd`).
		Joins(`inner join com_cd_info ccigrd
                    on ccigrd.com_cd = mmb_info.mmb_grd_cd`).
		Where(`nick like ?`, utility.GetLikeSearchSrchw(pRequest.MmbNm))
	// 회원 상태값이 없는 경우 모든 상태의 회원 조회
	if len(pRequest.MmbStCd) > 0 {
		// 회원상태코드 목록을 공통코드에서 모두 조회
		testDB = db.Select(`cci.com_cd`).
			Table(`(select * from com_cd_grp where com_cd_grp_id = ?) ccg`, bcnmafiamngmem.CdGrpMmbSt).
			Joins(`inner join com_cd_info cci on cci.com_cd_grp_id = ccg.com_cd_grp_id`).
			Find(&stCds)
		err = testDB.Error
		if err != nil {
			enc = enc.NewErrNCode("MmbMgntListInq --> Scan(&stCds)", bcnmafiamngcommon.ME000301006, bcnmafiamngcommon.ME000301006Caus, bcnmafiamngcommon.ME000301006Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if testDB.RowsAffected < 1 {
			enc = enc.NewErrNCode("MmbMgntListInq --> Scan(&stCds)", bcnmafiamngcommon.ME000301007, bcnmafiamngcommon.ME000301007Caus, bcnmafiamngcommon.ME000301007Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		testDB = nil

		// 회원상태코드 유효성 검사
		if !utility.ContainsStringInSlice(stCds, pRequest.MmbStCd) {
			enc = enc.NewErrNCode("MmbMgntListInq --> ContainsStringInSlice", bcnmafiamngcommon.ME000301008, bcnmafiamngcommon.ME000301008Caus, bcnmafiamngcommon.ME000301008Msg, errors.New("pRequest.MmbStCd : "+pRequest.MmbStCd))
			return reply, false, enc.Code(), enc.Msg()
		}

		crdValid = crdValid.Where(`mmb_st_cd = ?`, pRequest.MmbStCd)
	}
	// 시작일
	if len(pRequest.MmbNtryStrdt) > 0 {
		// 시작일만 있고 종료일이 없는 경우 종료일을 오늘날짜로 설정
		if len(pRequest.MmbNtryEnddt) < 1 {
			// DB 시간 조회
			srvrTime, _ = utility.GetSrvrTime(db)
			pRequest.MmbNtryEnddt = srvrTime.Format(bcncommon.TimeFormatDay)
		}
		crdValid = crdValid.Where(`ntrydt between ? and ?
										`, pRequest.MmbNtryStrdt, pRequest.MmbNtryEnddt)
	}

	err, sp = sp.SimplyPaginationDefault(crdValid, c, pRequest.PageNo, pRequest.Pagerecnum, &mmbList)
	if err != nil {
		enc = enc.NewErrNCode("MmbMgntListInq --> utility.SimplyPaginationDefault()", bcnmafiamngcommon.ME000301001, bcnmafiamngcommon.ME000301001Caus, bcnmafiamngcommon.ME000301001Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.MmbList = mmbList
	reply.PageInfo = sp

	//if false {
	//	query, err := utility.ConvertMapToJson(map[string]interface{}{"page": strconv.FormatInt(pRequest.PageNo, 10), "size": strconv.FormatInt(pRequest.Pagerecnum, 10), "sort": "", "filters": ""})
	//	if err != nil {
	//		utility.PrintLog(bcncommon.SystemLogError, "MmbMgntListInq --> ConvertMapToJson err", query)
	//		enc = enc.NewErrNCode("MmbMgntListInq --> ConvertMapToJson", bcnmafiamngcommon.ME000301001, bcnmafiamngcommon.ME000301001Caus, bcnmafiamngcommon.ME000301001Msg, nil)
	//		return reply, false, enc.Code(), enc.Msg()
	//	}
	//	body := ioutil.NopCloser(bytes.NewReader([]byte(query)))
	//	c.Request.Body = body
	//	utility.SprintfLog(bcncommon.SystemLogDebug, "MmbMgntListInq --> query", query)
	//	utility.SprintfLog(bcncommon.SystemLogDebug, "MmbMgntListInq --> body", body)
	//	utility.SprintfLog(bcncommon.SystemLogDebug, "MmbMgntListInq --> c.Request.Body", c.Request.Body)
	//	utility.SprintfLog(bcncommon.SystemLogDebug, "MmbMgntListInq --> c.Request", c.Request)
	//
	//	//_ = paginate.New().Response(crdValid, c.Request, &mmbList)
	//	result := paginate.New().With(crdValid).Request(c.Request).Response(&mmbList)
	//
	//	str, err := json.MarshalIndent(result, "", "  ")
	//	utility.PrintLog(bcncommon.SystemLogDebug, "MmbMgntListInq --> MarshalIndent", string(str))
	//	if err != nil {
	//		utility.PrintLog(bcncommon.SystemLogError, "MmbMgntListInq --> MarshalIndent err", err.Error())
	//		enc = enc.NewErrNCode("MmbMgntListInq --> Scan(&mmbList)", bcnmafiamngcommon.ME000301001, bcnmafiamngcommon.ME000301001Caus, bcnmafiamngcommon.ME000301001Msg, err)
	//		return reply, false, enc.Code(), enc.Msg()
	//	}
	//}

	//crdValid = crdValid.Scan(&mmbList)
	//err = crdValid.Error
	//if err != nil {
	//	utility.PrintLog(bcncommon.SystemLogError, "MmbMgntListInq --> pRequest.MmbNtryEnddt", pRequest.MmbNtryEnddt)
	//	enc = enc.NewErrNCode("MmbMgntListInq --> Scan(&mmbList)", bcnmafiamngcommon.ME000301001, bcnmafiamngcommon.ME000301001Caus, bcnmafiamngcommon.ME000301001Msg, err)
	//	return reply, false, enc.Code(), enc.Msg()
	//}
	//crdValid = nil

	if len(reply.MmbList) < 1 || reply.MmbList == nil {
		reply.MmbList = make([]bmlmafiamngmem.MmbListForMmbMgntListInq, 0)
	}

	return reply, true, "", ""
}

// MmbMgntListInq : W-MNG-MEM-01-001	회원 관리 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntListInqReq
// @Return bmlmafiamngmem.MmbMgntListInqReply, bool, string, string
func MmbMgntListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntListInqReq) (bmlmafiamngmem.MmbMgntListInqReply, bool, string, string) {
	var (
		reply   bmlmafiamngmem.MmbMgntListInqReply
		mmbList []bmlmafiamngmem.MmbListForMmbMgntListInq

		mmbInfo dbmlmafiamem.MmbInfo

		stCds []string

		srvrTime time.Time

		crdValid *gorm.DB
		testDB   *gorm.DB

		enc *utility.ErrNCode
		err error
	)

	// 회원 목록 조회
	crdValid = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), `mmb_info.Ntrydt desc`)).
		Select(`mmb_info.mmb_no 					MmbNo,
					mmb_info.nick 						MmbNick,
					ccist.com_cd_nm 					MmbStNm,
					ccigrd.com_cd_nm 					MmbGrdNm,
					date_format(mmb_info.Ntrydt, ?) 	Ntrydt,
					date_format(mmb_info.Wtddt, ?) 		Wtddt,
					date_format(mmb_info.Inactdt, ?) 	Inactdt
					`, bcnmafiamngmem.DateSpecifiersYMDHIS, bcnmafiamngmem.DateSpecifiersYMDHIS, bcnmafiamngmem.DateSpecifiersYMDHIS).
		Model(&mmbInfo).
		Joins(`inner join com_cd_info ccist
                    on ccist.com_cd = mmb_info.mmb_st_cd`).
		Joins(`inner join com_cd_info ccigrd
                    on ccigrd.com_cd = mmb_info.mmb_grd_cd`).
		Where(`nick like ?`, utility.GetLikeSearchSrchw(pRequest.MmbNm))
	// 회원 상태값이 없는 경우 모든 상태의 회원 조회
	if len(pRequest.MmbStCd) > 0 {
		// 회원상태코드 목록을 공통코드에서 모두 조회
		testDB = db.Select(`cci.com_cd`).
			Table(`(select * from com_cd_grp where com_cd_grp_id = ?) ccg`, bcnmafiamngmem.CdGrpMmbSt).
			Joins(`inner join com_cd_info cci on cci.com_cd_grp_id = ccg.com_cd_grp_id`).
			Find(&stCds)
		err = testDB.Error
		if err != nil {
			enc = enc.NewErrNCode("MmbMgntListInq --> Scan(&stCds)", bcnmafiamngcommon.ME000301006, bcnmafiamngcommon.ME000301006Caus, bcnmafiamngcommon.ME000301006Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if testDB.RowsAffected < 1 {
			enc = enc.NewErrNCode("MmbMgntListInq --> Scan(&stCds)", bcnmafiamngcommon.ME000301007, bcnmafiamngcommon.ME000301007Caus, bcnmafiamngcommon.ME000301007Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		testDB = nil

		// 회원상태코드 유효성 검사
		if !utility.ContainsStringInSlice(stCds, pRequest.MmbStCd) {
			enc = enc.NewErrNCode("MmbMgntListInq --> ContainsStringInSlice", bcnmafiamngcommon.ME000301008, bcnmafiamngcommon.ME000301008Caus, bcnmafiamngcommon.ME000301008Msg, errors.New("pRequest.MmbStCd : "+pRequest.MmbStCd))
			return reply, false, enc.Code(), enc.Msg()
		}

		crdValid = crdValid.Where(`mmb_st_cd = ?`, pRequest.MmbStCd)
	}
	// 시작일
	if len(pRequest.MmbNtryStrdt) > 0 {
		// 시작일만 있고 종료일이 없는 경우 종료일을 오늘날짜로 설정
		if len(pRequest.MmbNtryEnddt) < 1 {
			// DB 시간 조회
			srvrTime, _ = utility.GetSrvrTime(db)
			pRequest.MmbNtryEnddt = srvrTime.Format(bcncommon.TimeFormatDay)
		}
		crdValid = crdValid.Where(`ntrydt between ? and ?
										`, pRequest.MmbNtryStrdt, pRequest.MmbNtryEnddt)
	}
	crdValid = crdValid.Scan(&mmbList)
	err = crdValid.Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MmbMgntListInq --> pRequest.MmbNtryEnddt", pRequest.MmbNtryEnddt)
		enc = enc.NewErrNCode("MmbMgntListInq --> Scan(&mmbList)", bcnmafiamngcommon.ME000301001, bcnmafiamngcommon.ME000301001Caus, bcnmafiamngcommon.ME000301001Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	reply.MmbList = mmbList

	if len(reply.MmbList) < 1 || reply.MmbList == nil {
		reply.MmbList = make([]bmlmafiamngmem.MmbListForMmbMgntListInq, 0)
	}

	return reply, true, "", ""
}

// MmbMgntListExlDnld : W-MNG-MEM-01-002	회원 관리 목록 엑셀 다운로드
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntListExlDnldReq
// @Return bmlmafiamngmem.MmbMgntListExlDnldReply, bool, string, string
func MmbMgntListExlDnld(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntListExlDnldReq) (bmlmafiamngmem.MmbMgntListExlDnldReply, bool, string, string) {
	var (
		reply   bmlmafiamngmem.MmbMgntListExlDnldReply
		mmbList []bmlmafiamngmem.MmbListForMmbMgntListInq

		mmbInfo dbmlmafiamem.MmbInfo

		xlsxFile     *excelize.File
		xlsxFileName string
		index        int
		v            reflect.Value

		uploadUrl    string
		file         *os.File
		s3Info       utility.S3Info
		uploadOutput *manager.UploadOutput

		stCds []string

		srvrTime time.Time

		crdValid *gorm.DB
		testDB   *gorm.DB

		enc *utility.ErrNCode
		err error
	)

	// 회원 목록 조회
	crdValid = db.
		Select(`mmb_info.mmb_no 					MmbNo,
					mmb_info.nick 						MmbNick,
					ccist.com_cd_nm 					MmbStNm,
					ccigrd.com_cd_nm 					MmbGrdNm,
					date_format(mmb_info.Ntrydt, ?) 	Ntrydt,
					date_format(mmb_info.Wtddt, ?) 		Wtddt,
					date_format(mmb_info.Inactdt, ?) 	Inactdt
					`, bcnmafiamngmem.DateSpecifiersYMDHIS, bcnmafiamngmem.DateSpecifiersYMDHIS, bcnmafiamngmem.DateSpecifiersYMDHIS).
		Model(&mmbInfo).
		Joins(`inner join com_cd_info ccist
                    on ccist.com_cd = mmb_info.mmb_st_cd`).
		Joins(`inner join com_cd_info ccigrd
                    on ccigrd.com_cd = mmb_info.mmb_grd_cd`).
		Where(`nick like ?`, utility.GetLikeSearchSrchw(pRequest.MmbNm)).
		Order(`mmb_info.Ntrydt desc`)
	// 회원 상태값이 없는 경우 모든 상태의 회원 조회
	if len(pRequest.MmbStCd) > 0 {
		// 회원상태코드 목록을 공통코드에서 모두 조회
		testDB = db.Select(`cci.com_cd`).
			Table(`(select * from com_cd_grp where com_cd_grp_id = ?) ccg`, bcnmafiamngmem.CdGrpMmbSt).
			Joins(`inner join com_cd_info cci on cci.com_cd_grp_id = ccg.com_cd_grp_id`).
			Find(&stCds)
		err = testDB.Error
		if err != nil {
			enc = enc.NewErrNCode("MmbMgntListExlDnld --> Scan(&stCds)", bcnmafiamngcommon.ME000301006, bcnmafiamngcommon.ME000301006Caus, bcnmafiamngcommon.ME000301006Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if testDB.RowsAffected < 1 {
			enc = enc.NewErrNCode("MmbMgntListExlDnld --> Scan(&stCds)", bcnmafiamngcommon.ME000301007, bcnmafiamngcommon.ME000301007Caus, bcnmafiamngcommon.ME000301007Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		testDB = nil

		// 회원상태코드 유효성 검사
		if !utility.ContainsStringInSlice(stCds, pRequest.MmbStCd) {
			enc = enc.NewErrNCode("MmbMgntListExlDnld --> ContainsStringInSlice", bcnmafiamngcommon.ME000301008, bcnmafiamngcommon.ME000301008Caus, bcnmafiamngcommon.ME000301008Msg, errors.New("pRequest.MmbStCd : "+pRequest.MmbStCd))
			return reply, false, enc.Code(), enc.Msg()
		}

		crdValid = crdValid.Where(`mmb_st_cd = ?`, pRequest.MmbStCd)
	}
	// 시작일
	if len(pRequest.MmbNtryStrdt) > 0 {
		// 시작일만 있고 종료일이 없는 경우 종료일을 오늘날짜로 설정
		if len(pRequest.MmbNtryEnddt) < 1 {
			// DB 시간 조회
			srvrTime, _ = utility.GetSrvrTime(db)
			pRequest.MmbNtryEnddt = srvrTime.Format(bcncommon.TimeFormatDay)
		}
		crdValid = crdValid.Where(`ntrydt between ? and ?
										`, pRequest.MmbNtryStrdt, pRequest.MmbNtryEnddt)
	}
	crdValid = crdValid.Scan(&mmbList)
	err = crdValid.Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MmbMgntListExlDnld --> pRequest.MmbNtryEnddt", pRequest.MmbNtryEnddt)
		enc = enc.NewErrNCode("MmbMgntListExlDnld --> Scan(&mmbList)", bcnmafiamngcommon.ME000301001, bcnmafiamngcommon.ME000301001Caus, bcnmafiamngcommon.ME000301001Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	if len(mmbList) < 1 || mmbList == nil {
		mmbList = make([]bmlmafiamngmem.MmbListForMmbMgntListInq, 0)
	}

	// create xlsx
	xlsxFile = excelize.NewFile()
	// create a new sheet
	index = xlsxFile.NewSheet("member list")
	columnPrefix := []string{"A", "B", "C", "D", "E", "F", "G"}
	// Set value of a cell
	for i, mmb := range mmbList { // row
		v = reflect.ValueOf(mmb)
		for j := 0; j < v.NumField(); j++ { // column
			if i == 0 {
				// 첫 행은 컬럼명
				xlsxFile.SetCellValue("member list", columnPrefix[j]+strconv.Itoa(1), xlsxColNm[j])
			}
			xlsxFile.SetCellValue("member list", columnPrefix[j]+strconv.Itoa(i+2), v.Field(j).Interface())
		}
	}
	xlsxFile.SetActiveSheet(index)
	xlsxFileName = xlsxFileNamePrefix + time.Now().Format(bcncommon.TimeFormatHHMMSECNOH) + xlsxFileNameSuffix
	// Save spredsheet by the given path
	if err = xlsxFile.SaveAs(xlsxFileName); err != nil {
		enc = enc.NewErrNCode("MmbMgntListExlDnld --> xlsxFile.SaveAs", bcnmafiamngcommon.ME000301039, bcnmafiamngcommon.ME000301039Caus, bcnmafiamngcommon.ME000301039Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// s3 정보
	s3Info = utility.S3Info{
		AwsS3Region:  useConfig.AwsBucketInfoAwsRegion,
		AwsAccessKey: useConfig.AwsBucketInfoAwsAccessKey,
		AwsSecretKey: useConfig.AwsBucketInfoAwsSecretKey,
		BucketName:   useConfig.AwsBucketInfoBucketName[bcnmafiacommon.MafiaBucketExFile],
	}
	// s3 설정
	err = s3Info.SetConfigByKey()
	if err != nil {
		enc = enc.NewErrNCode("MmbMgntListExlDnld --> AwsS3PresingnUpLoadFile", bcnmafiamngcommon.ME000301040, bcnmafiamngcommon.ME000301040Caus, bcnmafiamngcommon.ME000301040Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// open file
	file, err = os.Open(xlsxFileName)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MmbMgntListExlDnld -> uploadUrl", uploadUrl)
		enc = enc.NewErrNCode("MmbMgntListExlDnld --> os.Open", bcnmafiamngcommon.ME000301041, bcnmafiamngcommon.ME000301041Caus, bcnmafiamngcommon.ME000301041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	defer file.Close()

	// upload file
	uploadOutput, err = s3Info.UploadFile(file, xlsxFileName, "")
	if err != nil {
		enc = enc.NewErrNCode("MmbMgntListExlDnld --> os.Open", bcnmafiamngcommon.ME000301042, bcnmafiamngcommon.ME000301042Caus, bcnmafiamngcommon.ME000301042Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 업로드 성공 후 로컬 파일 삭제
	err = os.Remove(xlsxFileName)
	if err != nil {
		enc = enc.NewErrNCode("MmbMgntListExlDnld --> os.Open", bcnmafiamngcommon.ME000301043, bcnmafiamngcommon.ME000301043Caus, bcnmafiamngcommon.ME000301043Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.DnldUrl = uploadOutput.Location

	return reply, true, "", ""
}

// MmbMgntMmbDtlsInfoInq : W-MNG-MEM-01-003	회원 관리 회원 상세 정보 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntListInqReq
// @Return bmlmafiamngmem.MmbMgntMmbDtlsInfoInqReply, bool, string, string
func MmbMgntMmbDtlsInfoInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntMmbDtlsInfoInqReq) (bmlmafiamngmem.MmbMgntMmbDtlsInfoInqReply, bool, string, string) {
	var (
		reply              bmlmafiamngmem.MmbMgntMmbDtlsInfoInqReply
		mmbInfoNCncrnNSocs []bmlmafiamngmem.MmbInfoNCncrnNSocForMmbMgntMmbDtlsInfoInq
		mmbMafCrds         []bmlmafiamngmem.MmbMafCrdListForMmbMgntMmbDtlsInfoInq

		crdValid *gorm.DB

		enc *utility.ErrNCode
		err error
	)

	// 회원정보 조회
	crdValid = db.
		Select(`mi.mmb_reg_id 								MmbRegId
					, mi.mmb_no 									MmbNo
					, mi.nick 										MmbNick
					, mi.mmb_st_cd 									MmbStCd
					, ccist.com_cd_nm 								MmbStNm
					, mi.mmb_grd_cd 								MmbGrdCd
					, ccigrd.com_cd_nm 								MmbGrdNm
					, date_format(mi.ntrydt, '%Y-%m-%d %h:%i:%s') 	Ntrydt
					, date_format(mi.wtddt, '%Y-%m-%d %h:%i:%s') 	Wtddt
					, date_format(mi.inactdt, '%Y-%m-%d %h:%i:%s') 	Inactdt
					, msgi.mmb_soc_cert_cd
					, ccisoc.com_cd_nm 								MmbSocCertNm
					, ccicn.com_cd_nm 								MmbCncrnSphrNm
					, count(mcs.mmb_reg_id) over (partition by mcs.mmb_reg_id) 					CnCrnTotal
					, row_number() over (partition by mcs.mmb_reg_id order by mcs.regdt desc) 	CnCrnSeq
					`).
		Table(`(select * from mmb_info where mmb_no = ?) mi`, pRequest.MmbNo).
		Joins(`inner join com_cd_info ccist on ccist.com_cd = mi.mmb_st_cd`).
		Joins(`inner join com_cd_info ccigrd on ccigrd.com_cd = mi.mmb_grd_cd`).
		Joins(`inner join mmb_cncrn_sphr mcs on mcs.mmb_reg_id = mi.mmb_reg_id`).
		Joins(`inner join com_cd_info ccicn on ccicn.com_cd = mcs.cncrn_sphr_cd`).
		Joins(`inner join mmb_soc_gear_info msgi on msgi.mmb_reg_id = mi.mmb_reg_id`).
		Joins(`inner join com_cd_info ccisoc on ccisoc.com_cd = msgi.mmb_soc_cert_cd`).
		Scan(&mmbInfoNCncrnNSocs)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewErrNCode("MmbMgntMmbDtlsInfoInq --> Scan(&mmbInfoNCncrnNSocs)", bcnmafiamngcommon.ME000301001, bcnmafiamngcommon.ME000301001Caus, bcnmafiamngcommon.ME000301001Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil
	utility.PrintLog(bcncommon.SystemLogDebug, "MmbMgntMmbDtlsInfoInq --> Scan(&mmbInfoNCncrnNSocs)", mmbInfoNCncrnNSocs)

	if len(mmbInfoNCncrnNSocs) > 0 {
		for _, v := range mmbInfoNCncrnNSocs {
			if v.CnCrnSeq == 1 {
				reply.MmbNo = v.MmbNo
				reply.MmbNick = v.MmbNick
				reply.MmbStCd = v.MmbStCd
				reply.MmbStNm = v.MmbStNm
				reply.MmbGrdCd = v.MmbGrdCd
				reply.MmbGrdNm = v.MmbGrdNm
				reply.Ntrydt = v.Ntrydt
				reply.Wtddt = v.Wtddt
				reply.Inactdt = v.Inactdt
				// 하나의 계정은 하나의 소셜계정만 가질 수 있음. 이메일로 검색한다면 이야기가 달라질 수도 있음. 하지만, 동일 이메일이 과연 한사람인지는 다시 생각해봐야할 문제. 실수 또는 고의로 동일 이메일로 만들 수도 있기 때문. 충분히 가능한 이야기.
				reply.MmbSocCertList = append(reply.MmbSocCertList, bmlmafiamngmem.MmbSocCertListForMmbMgntMmbDtlsInfoInq{MmbSocCertNm: v.MmbSocCertNm})
			}
			reply.MmbCncrnSphrList = append(reply.MmbCncrnSphrList, bmlmafiamngmem.MmbCncrnSphrListForMmbMgntMmbDtlsInfoInq{MmbCncrnSphrNm: v.MmbCncrnSphrNm})
		}

		// 회원의 마피아 카드 목록 조회
		crdValid = db.Select(`nc.nft_crd_no 										NftCrdNo
								, nc.nft_crd_dv_cd
								, ccidv.com_cd_nm 									NftCrdDvNm
								, nc.nft_crd_grd_cd
								, ccigrd.com_cd_nm 									NftCrdGrdNm
								, nc.nft_crd_aflt_cd
								, cciaflt.com_cd_nm 									NftCrdAfltNm
								, nc.nft_crd_nm 									NftCrdNm
								, nc.nft_crd_st_cd
								, ccist.com_cd_nm 									NftCrdStNm
								, nc.utlty_crd_mont_yn
								, if(nc.utlty_crd_mont_yn = ?, '장착됨', '장착되지 않음') UtltyCrdMontYnNm
								, nc.blkchn_dv_cd
								, ccibcn.com_cd_nm 									BlkchnNm
								, nc.trsn_id
								, if(nc.trsn_id is not null && nc.trsn_id != '', concat(?, nc.trsn_id, ?), null)	BlkchnInfoLnkUrl
								`, bcnmafiamngmem.FlagY, GetKlytnExplrLinkDomain(), bcnmafiamngmem.BlkchnExplrKltnMnPathSuffix).
			Table(`(select * from nft_crd where cur_ownr_mmb_reg_id = ?) nc`, mmbInfoNCncrnNSocs[0].MmbRegId).
			Joins(`inner join com_cd_info ccidv on ccidv.com_cd = nc.nft_crd_dv_cd`).
			Joins(`inner join com_cd_info ccigrd on ccigrd.com_cd = nc.nft_crd_grd_cd`).
			Joins(`inner join com_cd_info cciaflt on cciaflt.com_cd = nc.nft_crd_aflt_cd`).
			Joins(`inner join com_cd_info ccist on ccist.com_cd = nc.nft_crd_st_cd`).
			Joins(`left join com_cd_info cciutyn on cciutyn.com_cd = nc.utlty_crd_mont_yn`).
			Joins(`inner join com_cd_info ccibcn on ccibcn.com_cd = nc.blkchn_dv_cd`).
			Scan(&mmbMafCrds)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewErrNCode("MmbMgntMmbDtlsInfoInq --> Scan(&mmbMafCrds)", bcnmafiamngcommon.ME000301003, bcnmafiamngcommon.ME000301003Caus, bcnmafiamngcommon.ME000301003Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		crdValid = nil
		utility.PrintLog(bcncommon.SystemLogDebug, "MmbMgntMmbDtlsInfoInq --> Scan(&mmbMafCrds)", mmbMafCrds)

		reply.MmbMafCrdList = mmbMafCrds
	}

	if len(reply.MmbCncrnSphrList) < 1 || reply.MmbCncrnSphrList == nil {
		reply.MmbCncrnSphrList = make([]bmlmafiamngmem.MmbCncrnSphrListForMmbMgntMmbDtlsInfoInq, 0)
	}

	if len(reply.MmbMafCrdList) < 1 || reply.MmbMafCrdList == nil {
		reply.MmbMafCrdList = make([]bmlmafiamngmem.MmbMafCrdListForMmbMgntMmbDtlsInfoInq, 0)
	}

	return reply, true, "", ""
}

// MmbMgntMmbInfoSave : W-MNG-MEM-01-004	회원 관리 회원 정보 저장
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntMmbInfoSaveReq
// @Return bmlmafiamngmem.MmbMgntMmbInfoSaveReply, bool, string, string
func MmbMgntMmbInfoSave(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntMmbInfoSaveReq) (bmlmafiamngmem.MmbMgntMmbInfoSaveReply, bool, string, string) {
	var (
		reply bmlmafiamngmem.MmbMgntMmbInfoSaveReply

		mmbInfo dbmlmafiamem.MmbInfo

		stCds []string

		enc      *utility.ErrNCode
		srvrTime time.Time
		crdValid *gorm.DB
		err      error
	)

	// 회원상태코드 목록을 공통코드에서 모두 조회
	crdValid = db.Select(`cci.com_cd`).
		Table(`(select * from com_cd_grp where com_cd_grp_id = ?) ccg`, bcnmafiamngmem.CdGrpMmbSt).
		Joins(`inner join com_cd_info cci on cci.com_cd_grp_id = ccg.com_cd_grp_id`).
		Find(&stCds)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewErrNCode("MmbMgntMmbInfoSave --> Scan(&stCds)", bcnmafiamngcommon.ME000301006, bcnmafiamngcommon.ME000301006Caus, bcnmafiamngcommon.ME000301006Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewErrNCode("MmbMgntMmbInfoSave --> Scan(&stCds)", bcnmafiamngcommon.ME000301007, bcnmafiamngcommon.ME000301007Caus, bcnmafiamngcommon.ME000301007Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 회원상태코드 유효성 검사
	if !utility.ContainsStringInSlice(stCds, pRequest.MmbStCd) {
		enc = enc.NewErrNCode("MmbMgntMmbInfoSave --> ContainsStringInSlice", bcnmafiamngcommon.ME000301008, bcnmafiamngcommon.ME000301008Caus, bcnmafiamngcommon.ME000301008Msg, errors.New("pRequest.MmbStCd : "+pRequest.MmbStCd))
		return reply, false, enc.Code(), enc.Msg()
	}

	// 회원정보 조회
	crdValid = db.Where(`mmb_no = ?`, pRequest.MmbNo).Limit(1).Find(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewErrNCode("MmbMgntMmbInfoSave --> Find(&mmbInfo)", bcnmafiamngcommon.ME000301001, bcnmafiamngcommon.ME000301001Caus, bcnmafiamngcommon.ME000301001Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewErrNCode("MmbMgntMmbInfoSave --> Find(&mmbInfo)", bcnmafiamngcommon.ME000301002, bcnmafiamngcommon.ME000301002Caus, bcnmafiamngcommon.ME000301002Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 상태코드가 동일하면 업데이트 수행하지 않음
	if strings.Compare(mmbInfo.MmbStCd, pRequest.MmbStCd) == 0 {
		enc = enc.NewErrNCode("MmbMgntMmbDtlsInfoInq --> Scan(&mmbMafCrds)", bcnmafiamngcommon.ME000301999, bcnmafiamngcommon.ME000301999Caus, bcnmafiamngcommon.ME000301999Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	mmbInfo.MmbStCd = pRequest.MmbStCd
	// 탈퇴, 정지, 휴면으로 변경되면 오늘날짜를 해당 컬럼에 저장
	if strings.Compare(mmbInfo.MmbStCd, bcnmafiamngmem.Memberstatestop) == 0 {
		// TODO : 정지는 별도의 처리가 없는지?

	} else if strings.Compare(mmbInfo.MmbStCd, bcnmafiamngmem.Memberstatewithddt) == 0 {
		// 탈퇴일
		mmbInfo.Wtddt = sql.NullTime{Time: srvrTime, Valid: true}
	} else if strings.Compare(mmbInfo.MmbStCd, bcnmafiamngmem.Memberstateinatvt) == 0 {
		// 휴면일
		mmbInfo.Inactdt = sql.NullTime{Time: srvrTime, Valid: true}
	}
	mmbInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	mmbInfo.Modifr = sql.NullString{String: pAdmnInfo.AdmnRegId, Valid: true}
	crdValid = db.Updates(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewErrNCode("MmbMgntMmbDtlsInfoInq --> Updates(&mmbInfo)", bcnmafiamngcommon.ME000301004, bcnmafiamngcommon.ME000301004Caus, bcnmafiamngcommon.ME000301004Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewErrNCode("MmbMgntMmbDtlsInfoInq --> Updates(&mmbInfo)", bcnmafiamngcommon.ME000301005, bcnmafiamngcommon.ME000301005Caus, bcnmafiamngcommon.ME000301005Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	return reply, true, "", ""
}

// MmbMgntMafCrdListInq : W-MNG-MEM-02-001	회원 관리 마피아 카드 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntMafCrdListInqReq
// @Return bmlmafiamngmem.MmbMgntMafCrdListInqReply, bool, string, string
func MmbMgntMafCrdListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntMafCrdListInqReq) (bmlmafiamngmem.MmbMgntMafCrdListInqReply, bool, string, string) {
	var (
		reply bmlmafiamngmem.MmbMgntMafCrdListInqReply

		mmbMafCrdList []bmlmafiamngmem.MmbMafCrdListForMmbMgntMafCrdListInq

		mmbInfo dbmlmafiamem.MmbInfo

		enc      *utility.ErrNCode
		crdValid *gorm.DB
		err      error
	)

	// 회원정보 조회
	crdValid = db.Where(`mmb_no = ?`, pRequest.MmbNo).Limit(1).Find(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewErrNCode("MmbMgntMafCrdListInq --> Find(&mmbInfo)", bcnmafiamngcommon.ME000301001, bcnmafiamngcommon.ME000301001Caus, bcnmafiamngcommon.ME000301001Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewErrNCode("MmbMgntMafCrdListInq --> Find(&mmbInfo)", bcnmafiamngcommon.ME000301002, bcnmafiamngcommon.ME000301002Caus, bcnmafiamngcommon.ME000301002Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 회원의 마피아 카드 목록 조회
	crdValid = db.Select(`nc.nft_crd_no    		NftCrdNo
								, nc.nft_crd_dv_cd
								, ccidv.com_cd_nm   	NftCrdDvNm
								, nc.nft_crd_grd_cd
								, ccigrd.com_cd_nm  	NftCrdGrdNm
								, nc.nft_crd_aflt_cd
								, cciaflt.com_cd_nm 		NftCrdAfltNm
								, nc.nft_crd_nm     	NftCrdNm
								, nc.nft_crd_st_cd
								, ccist.com_cd_nm   	NftCrdStNm
								, nc.utlty_crd_mont_yn
								, cciutyn.com_cd_nm 	UtltyCrdMontYnNm
								, nc.blkchn_dv_cd
								, ccibcn.com_cd_nm  	BlkchnNm
								, if(nc.trsn_id is not null && nc.trsn_id != '', concat(?, nc.trsn_id, ?), null)	BlkchnInfoLnkUrl
								`, GetKlytnExplrLinkDomain(), bcnmafiamngmem.BlkchnExplrKltnMnPathSuffix).
		Table(`(select * from mmb_info where mmb_reg_id = ?) mi`, mmbInfo.MmbRegId).
		Joins(`inner join (select * from nft_crd where cur_ownr_mmb_reg_id = ?) nc
					on nc.cur_ownr_mmb_reg_id = mi.mmb_reg_id`, mmbInfo.MmbRegId).
		Joins(`inner join com_cd_info ccidv on ccidv.com_cd = nc.nft_crd_dv_cd`).
		Joins(`inner join com_cd_info ccigrd on ccigrd.com_cd = nc.nft_crd_grd_cd`).
		Joins(`inner join com_cd_info cciaflt on cciaflt.com_cd = nc.nft_crd_aflt_cd`).
		Joins(`inner join com_cd_info ccist on ccist.com_cd = nc.nft_crd_st_cd`).
		Joins(`left join com_cd_info cciutyn on cciutyn.com_cd = nc.utlty_crd_mont_yn`).
		Joins(`inner join com_cd_info ccibcn on ccibcn.com_cd = nc.blkchn_dv_cd`).
		Scan(&mmbMafCrdList)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewErrNCode("MmbMgntMafCrdListInq --> Scan(&mmbMafCrdList)", bcnmafiamngcommon.ME000301003, bcnmafiamngcommon.ME000301003Caus, bcnmafiamngcommon.ME000301003Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil
	utility.PrintLog(bcncommon.SystemLogDebug, "MmbMgntMafCrdListInq --> Scan(&mmbMafCrdList)", mmbMafCrdList)

	reply.MmbMafCrdList = mmbMafCrdList

	if len(reply.MmbMafCrdList) < 1 || reply.MmbMafCrdList == nil {
		reply.MmbMafCrdList = make([]bmlmafiamngmem.MmbMafCrdListForMmbMgntMafCrdListInq, 0)
	}

	return reply, true, "", ""
}

// MmbMgntMafCrdTrscListInq : W-MNG-MEM-02-002	회원 관리 마피아 카드 거래 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntMafCrdTrscListInqReq
// @Return bmlmafiamngmem.MmbMgntMafCrdTrscListInqReply, bool, string, string
func MmbMgntMafCrdTrscListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntMafCrdTrscListInqReq) (bmlmafiamngmem.MmbMgntMafCrdTrscListInqReply, bool, string, string) {
	var (
		reply bmlmafiamngmem.MmbMgntMafCrdTrscListInqReply

		mmbMafCrdTrscList []bmlmafiamngmem.MmbMafCrdTrscListForMmbMgntMafCrdTrscListInq

		mmbInfo dbmlmafiamem.MmbInfo
		nftCrd  dbmlmafianft.NftCrd

		enc      *utility.ErrNCode
		crdValid *gorm.DB
		err      error
	)

	// 회원정보 조회
	crdValid = db.Where(`mmb_no = ?`, pRequest.MmbNo).Limit(1).Find(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewErrNCode("MmbMgntMafCrdTrscListInq --> Find(&mmbInfo)", bcnmafiamngcommon.ME000301001, bcnmafiamngcommon.ME000301001Caus, bcnmafiamngcommon.ME000301001Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewErrNCode("MmbMgntMafCrdTrscListInq --> Find(&mmbInfo)", bcnmafiamngcommon.ME000301002, bcnmafiamngcommon.ME000301002Caus, bcnmafiamngcommon.ME000301002Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 카드가 회원 소유인지 확인
	crdValid = db.Where(`cur_ownr_mmb_reg_id = ?`, mmbInfo.MmbRegId).Where(`nft_crd_no = ?`, pRequest.NftCrdNo).Limit(1).Find(&nftCrd)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewErrNCode("MmbMgntMafCrdTrscListInq --> Find(&nftCrd)", bcnmafiamngcommon.ME000301009, bcnmafiamngcommon.ME000301009Caus, bcnmafiamngcommon.ME000301009Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		crdValid = nil
		// 유효한 카드인지 확인
		crdValid = db.Where(`nft_crd_no = ?`, pRequest.NftCrdNo).Limit(1).Find(&nftCrd)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewErrNCode("MmbMgntMafCrdTrscListInq --> Find(&nftCrd)", bcnmafiamngcommon.ME000301009, bcnmafiamngcommon.ME000301009Caus, bcnmafiamngcommon.ME000301009Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			enc = enc.NewErrNCode("MmbMgntMafCrdTrscListInq --> Find(&nftCrd)", bcnmafiamngcommon.ME000301010, bcnmafiamngcommon.ME000301010Caus, bcnmafiamngcommon.ME000301010Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		// 해당 회원의 소유가 아님
		enc = enc.NewErrNCode("MmbMgntMafCrdTrscListInq --> Find(&nftCrd)", bcnmafiamngcommon.ME000301011, bcnmafiamngcommon.ME000301011Caus, bcnmafiamngcommon.ME000301011Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 거래내역 조회
	crdValid = db.Select(`ncti.trddy 				Trddy
								, ncti.nft_trsc_st_cd
								, ccist.com_cd_nm 			TrscStNm
								, mit.mmb_reg_id
								, mit.mmb_no
								, mit.nick 					TnsfMmbNick
								, miu.mmb_reg_id
								, miu.mmb_no
								, miu.nick 					UdtkMmbNick
								, ncti.trsc_coin_qnt 		TrscCoinQnt
								, ncti.trsc_comm_coin_qnt 	TrscCommCoinQnt
								, ncti.nft_tkn_id 			NftTknId
								, if(ncti.nft_tkn_id is not null && ncti.nft_tkn_id != '', concat(?, ncti.nft_tkn_id, ?), null) 			NftTknIdLnkUrl
								, ncti.pch_trsn_id 			PchTrsnId
								, if(ncti.pch_trsn_id is not null && ncti.pch_trsn_id != '', concat(?, ncti.pch_trsn_id, ?), null) 			PchTrsnLnkUrl
								`, GetKlytnExplrLinkDomain(), bcnmafiamngmem.BlkchnExplrKltnMnPathSuffix, GetKlytnExplrLinkDomain(), bcnmafiamngmem.BlkchnExplrKltnMnPathSuffix).
		Table(`(select * from mmb_info where mmb_reg_id = ?) mi`, mmbInfo.MmbRegId).
		Joins(`inner join (select * from nft_crd where nft_crd_no = ? and cur_ownr_mmb_reg_id = ?) nc
					on nc.cur_ownr_mmb_reg_id = mi.mmb_reg_id`, pRequest.NftCrdNo, mmbInfo.MmbRegId).
		Joins(`inner join nft_crd_trsc_info ncti on ncti.nft_crd_reg_id = nc.nft_crd_reg_id`).
		Joins(`inner join com_cd_info ccigrd on ccigrd.com_cd = nc.nft_crd_grd_cd`).
		Joins(`inner join com_cd_info ccist on ccist.com_cd = ncti.nft_trsc_st_cd`).
		Joins(`left join mmb_info mit on mit.mmb_reg_id = ncti.tnsf_mmb_reg_id`).
		Joins(`left join mmb_info miu on miu.mmb_reg_id = ncti.udtk_mmb_reg_id`).
		Scan(&mmbMafCrdTrscList)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewErrNCode("MmbMgntMafCrdTrscListInq --> Scan(&mmbMafCrdTrscList)", bcnmafiamngcommon.ME000301014, bcnmafiamngcommon.ME000301014Caus, bcnmafiamngcommon.ME000301014Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil
	utility.PrintLog(bcncommon.SystemLogDebug, "MmbMgntMafCrdTrscListInq --> Scan(&mmbMafCrdTrscList)", mmbMafCrdTrscList)

	reply.MmbMafCrdTrscList = mmbMafCrdTrscList

	if len(reply.MmbMafCrdTrscList) < 1 || reply.MmbMafCrdTrscList == nil {
		reply.MmbMafCrdTrscList = make([]bmlmafiamngmem.MmbMafCrdTrscListForMmbMgntMafCrdTrscListInq, 0)
	}

	return reply, true, "", ""
}

// MmbMgntCrdGftTrscListInq : W-MNG-MEM-02-003	회원 관리 마피아 카드 선물 거래 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCrdGftTrscListInqReq
// @Return bmlmafiamngmem.MmbMgntCrdGftTrscListInqReply, bool, string, string
func MmbMgntCrdGftTrscListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCrdGftTrscListInqReq) (bmlmafiamngmem.MmbMgntCrdGftTrscListInqReply, bool, string, string) {
	var (
		reply                bmlmafiamngmem.MmbMgntCrdGftTrscListInqReply
		mmbMafCrdGftTrscList []bmlmafiamngmem.MmbMafCrdGftTrscListForMmbMgntCrdGftTrscListInq

		mmbInfo           dbmlmafiamem.MmbInfo
		nftCrd            dbmlmafianft.NftCrd
		nftCrdGftTrscInfo dbmlmafianft.NftCrdGftTrscInfo

		srvrTime time.Time

		enc      *utility.ErrNCode
		crdValid *gorm.DB
		subQry   *gorm.DB
		err      error
	)

	// 회원정보 조회
	crdValid = db.Where(`mmb_no = ?`, pRequest.MmbNo).Limit(1).Find(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewErrNCode("MmbMgntCrdGftTrscListInq --> Find(&mmbInfo)", bcnmafiamngcommon.ME000301001, bcnmafiamngcommon.ME000301001Caus, bcnmafiamngcommon.ME000301001Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewErrNCode("MmbMgntCrdGftTrscListInq --> Find(&mmbInfo)", bcnmafiamngcommon.ME000301002, bcnmafiamngcommon.ME000301002Caus, bcnmafiamngcommon.ME000301002Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 카드가 회원 소유인지 확인
	crdValid = db.Where(`cur_ownr_mmb_reg_id = ?`, mmbInfo.MmbRegId).Where(`nft_crd_no = ?`, pRequest.NftCrdNo).Limit(1).Find(&nftCrd)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewErrNCode("MmbMgntCrdGftTrscListInq --> Find(&nftCrd)", bcnmafiamngcommon.ME000301009, bcnmafiamngcommon.ME000301009Caus, bcnmafiamngcommon.ME000301009Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		crdValid = nil
		// 유효한 카드인지 확인
		crdValid = db.Where(`nft_crd_no = ?`, pRequest.NftCrdNo).Limit(1).Find(&nftCrd)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewErrNCode("MmbMgntCrdGftTrscListInq --> Find(&nftCrd)", bcnmafiamngcommon.ME000301009, bcnmafiamngcommon.ME000301009Caus, bcnmafiamngcommon.ME000301009Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			enc = enc.NewErrNCode("MmbMgntCrdGftTrscListInq --> Find(&nftCrd)", bcnmafiamngcommon.ME000301010, bcnmafiamngcommon.ME000301010Caus, bcnmafiamngcommon.ME000301010Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		// 해당 회원의 소유가 아님
		enc = enc.NewErrNCode("MmbMgntCrdGftTrscListInq --> Find(&nftCrd)", bcnmafiamngcommon.ME000301011, bcnmafiamngcommon.ME000301011Caus, bcnmafiamngcommon.ME000301011Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// NFT 카드 선물 거래 정보의 기간검색을 포함하는 서브쿼리
	// select * from nft_crd_gft_trsc_info where gft_trddy between ? and ?
	subQry = db.Model(&nftCrdGftTrscInfo)
	// 시작일
	if len(pRequest.GftTrscStrdt) > 0 {
		// 시작일만 있고 종료일이 없는 경우 종료일을 오늘날짜로 설정
		if len(pRequest.GftTrscEnddt) < 1 {
			// DB 시간 조회
			srvrTime, _ = utility.GetSrvrTime(db)
			pRequest.GftTrscEnddt = srvrTime.Format(bcncommon.TimeFormatDay)
		}
		subQry = subQry.Where(`gft_trddy between ? and ?
										`, pRequest.GftTrscStrdt, pRequest.GftTrscEnddt)
	}

	// 선물 거래내역 조회
	crdValid = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), `ncgti.gft_trddy desc`)).
		Select(`ncgti.gft_trsc_reg_id
					, ncgti.gft_trddy 		GftTrddy
					, ncgti.gft_trsc_no 	GftTrscNo
					, ncgti.gft_trsc_st_cd
					, ccist.com_cd_nm 		GftTrscStNm
					, mit.nick 				TnsfMmbNick
					, miu.nick 				UdtkMmbNick
					`).
		Table(`(select * from mmb_info where mmb_reg_id = ?) mi`, mmbInfo.MmbRegId).
		Joins(`inner join (select * from nft_crd where nft_crd_no = ? and cur_ownr_mmb_reg_id = ?) nc
					on nc.cur_ownr_mmb_reg_id = mi.mmb_reg_id`, pRequest.NftCrdNo, mmbInfo.MmbRegId).
		Joins(`inner join (?) ncgti
					on ncgti.nft_crd_reg_id = nc.nft_crd_reg_id`, subQry).
		Joins(`left join com_cd_info ccist on ccist.com_cd = ncgti.gft_trsc_st_cd`).
		Joins(`left join mmb_info mit on mit.mmb_reg_id = ncgti.tnsf_mmb_reg_id`).
		Joins(`left join mmb_info miu on miu.mmb_reg_id = ncgti.udtk_mmb_reg_id`).
		Scan(&mmbMafCrdGftTrscList)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewErrNCode("MmbMgntCrdGftTrscListInq --> Scan(&mmbMafCrdGftTrscList)", bcnmafiamngcommon.ME000301015, bcnmafiamngcommon.ME000301015Caus, bcnmafiamngcommon.ME000301015Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil
	utility.PrintLog(bcncommon.SystemLogDebug, "MmbMgntCrdGftTrscListInq --> Scan(&mmbMafCrdGftTrscList)", mmbMafCrdGftTrscList)

	reply.MmbMafCrdGftTrscList = mmbMafCrdGftTrscList

	if len(reply.MmbMafCrdGftTrscList) < 1 || reply.MmbMafCrdGftTrscList == nil {
		reply.MmbMafCrdGftTrscList = make([]bmlmafiamngmem.MmbMafCrdGftTrscListForMmbMgntCrdGftTrscListInq, 0)
	}

	return reply, true, "", ""
}

// MmbMgntCrdStkHistListInq : W-MNG-MEM-02-004	회원 관리 마피아 카드 스테이킹 이력 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCrdStkHistListInqReq
// @Return bmlmafiamngmem.MmbMgntCrdStkHistListInqReply, bool, string, string
func MmbMgntCrdStkHistListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCrdStkHistListInqReq) (bmlmafiamngmem.MmbMgntCrdStkHistListInqReply, bool, string, string) {
	var (
		reply                bmlmafiamngmem.MmbMgntCrdStkHistListInqReply
		mmbMafCrdStkHistList []bmlmafiamngmem.MmbMafCrdStkHistListForMmbMgntCrdStkHistListInq

		mmbInfo          dbmlmafiamem.MmbInfo
		nftCrd           dbmlmafianft.NftCrd
		mmbNftCrdStkHist dbmlmafiastk.MmbNftCrdStkHist

		stCds    []string
		srvrTime time.Time

		enc      *utility.ErrNCode
		crdValid *gorm.DB
		subQry   *gorm.DB
		err      error
	)

	// 회원정보 조회
	crdValid = db.Where(`mmb_no = ?`, pRequest.MmbNo).Limit(1).Find(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewErrNCode("MmbMgntCrdStkHistListInq --> Find(&mmbInfo)", bcnmafiamngcommon.ME000301001, bcnmafiamngcommon.ME000301001Caus, bcnmafiamngcommon.ME000301001Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewErrNCode("MmbMgntCrdStkHistListInq --> Find(&mmbInfo)", bcnmafiamngcommon.ME000301002, bcnmafiamngcommon.ME000301002Caus, bcnmafiamngcommon.ME000301002Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 카드가 회원 소유인지 확인
	crdValid = db.Where(`cur_ownr_mmb_reg_id = ?`, mmbInfo.MmbRegId).Where(`nft_crd_no = ?`, pRequest.NftCrdNo).Limit(1).Find(&nftCrd)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewErrNCode("MmbMgntCrdStkHistListInq --> Find(&nftCrd)", bcnmafiamngcommon.ME000301009, bcnmafiamngcommon.ME000301009Caus, bcnmafiamngcommon.ME000301009Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		crdValid = nil
		// 유효한 카드인지 확인
		crdValid = db.Where(`nft_crd_no = ?`, pRequest.NftCrdNo).Limit(1).Find(&nftCrd)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewErrNCode("MmbMgntCrdStkHistListInq --> Find(&nftCrd)", bcnmafiamngcommon.ME000301009, bcnmafiamngcommon.ME000301009Caus, bcnmafiamngcommon.ME000301009Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			enc = enc.NewErrNCode("MmbMgntCrdStkHistListInq --> Find(&nftCrd)", bcnmafiamngcommon.ME000301010, bcnmafiamngcommon.ME000301010Caus, bcnmafiamngcommon.ME000301010Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		// 해당 회원의 소유가 아님
		enc = enc.NewErrNCode("MmbMgntCrdStkHistListInq --> Find(&nftCrd)", bcnmafiamngcommon.ME000301011, bcnmafiamngcommon.ME000301011Caus, bcnmafiamngcommon.ME000301011Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// NFT 카드 선물 거래 정보의 기간검색을 포함하는 서브쿼리
	subQry = db.Model(&mmbNftCrdStkHist).Where(`mmb_reg_id = ?`, mmbInfo.MmbRegId)

	// 스테이킹 상태 조건
	if len(pRequest.NftCrdStkStCd) > 0 {
		// NFT카드스테이킹상태코드 목록을 공통코드에서 모두 조회
		crdValid = db.Select(`cci.com_cd`).
			Table(`(select * from com_cd_grp where com_cd_grp_id = ?) ccg`, bcnmafiamngmem.CdGrpStkSt).
			Joins(`inner join com_cd_info cci on cci.com_cd_grp_id = ccg.com_cd_grp_id`).
			Find(&stCds)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewErrNCode("MmbMgntCrdStkHistListInq --> Scan(&stCds)", bcnmafiamngcommon.ME000301006, bcnmafiamngcommon.ME000301006Caus, bcnmafiamngcommon.ME000301006Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			enc = enc.NewErrNCode("MmbMgntCrdStkHistListInq --> Scan(&stCds)", bcnmafiamngcommon.ME000301007, bcnmafiamngcommon.ME000301007Caus, bcnmafiamngcommon.ME000301007Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		crdValid = nil

		// NFT카드스테이킹상태코드 유효성 검사
		if !utility.ContainsStringInSlice(stCds, pRequest.NftCrdStkStCd) {
			enc = enc.NewErrNCode("MmbMgntMmbInfoSave --> ContainsStringInSlice", bcnmafiamngcommon.ME000301013, bcnmafiamngcommon.ME000301013Caus, bcnmafiamngcommon.ME000301013Msg, errors.New("pRequest.NftCrdStkStCd : "+pRequest.NftCrdStkStCd))
			return reply, false, enc.Code(), enc.Msg()
		}
		subQry = subQry.Where(`nft_crd_stk_st_cd = ?`, pRequest.NftCrdStkStCd)
		stCds = nil
	}

	if len(pRequest.StkHistTrmSrchDvCd) > 0 {
		// 스테이킹이력기간검색구분코드 목록을 공통코드에서 모두 조회
		crdValid = db.Select(`cci.com_cd`).
			Table(`(select * from com_cd_grp where com_cd_grp_id = ?) ccg`, bcnmafiamngmem.CdGrpStkHisPrSchDiv).
			Joins(`inner join com_cd_info cci on cci.com_cd_grp_id = ccg.com_cd_grp_id`).
			Find(&stCds)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewErrNCode("MmbMgntCrdStkHistListInq --> Scan(&stCds)", bcnmafiamngcommon.ME000301006, bcnmafiamngcommon.ME000301006Caus, bcnmafiamngcommon.ME000301006Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			enc = enc.NewErrNCode("MmbMgntCrdStkHistListInq --> Scan(&stCds)", bcnmafiamngcommon.ME000301007, bcnmafiamngcommon.ME000301007Caus, bcnmafiamngcommon.ME000301007Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		crdValid = nil

		// 스테이킹이력기간검색구분코드 유효성 검사
		if !utility.ContainsStringInSlice(stCds, pRequest.StkHistTrmSrchDvCd) {
			enc = enc.NewErrNCode("MmbMgntMmbInfoSave --> ContainsStringInSlice", bcnmafiamngcommon.ME000301012, bcnmafiamngcommon.ME000301012Caus, bcnmafiamngcommon.ME000301012Msg, errors.New("pRequest.StkHistTrmSrchDvCd : "+pRequest.StkHistTrmSrchDvCd))
			return reply, false, enc.Code(), enc.Msg()
		}

		// DB 시간 조회
		srvrTime, _ = utility.GetSrvrTime(db)

		// 시작일이 비어있다면 오늘날짜로, 아울러 종료일도 함께 오늘날짜로
		if len(pRequest.StkTrmStrdt) < 1 {
			pRequest.StkTrmStrdt = srvrTime.Format(bcncommon.TimeFormatDay)
			pRequest.StkTrmEnddt = srvrTime.Format(bcncommon.TimeFormatDay)
		}
		// 종료일이 비어있다면 오늘날짜로
		if len(pRequest.StkTrmEnddt) < 1 {
			pRequest.StkTrmEnddt = srvrTime.Format(bcncommon.TimeFormatDay)
		}

		if strings.Compare(pRequest.StkHistTrmSrchDvCd, bcnmafiamngmem.StkTrmStrdt) == 0 {
			// 스테이킹 시작일 또는 종료일이 검색날짜 범위안에 있으면 유효
			subQry = subQry.Where(`(stk_regdt > ? and stk_regdt < ?)
										`, pRequest.StkTrmStrdt, pRequest.StkTrmEnddt)
		} else if strings.Compare(pRequest.StkHistTrmSrchDvCd, bcnmafiamngmem.StkTrmEnddt) == 0 {
			// 스테이킹 시작일 또는 종료일이 검색날짜 범위안에 있으면 유효
			subQry = subQry.Where(`(stk_reledt > ? and stk_reledt < ?)
										`, pRequest.StkTrmStrdt, pRequest.StkTrmEnddt)
		}
	}

	// 스테이킹 이력 조회
	crdValid = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), `mncsh.regdt desc`)).
		Select(`mncsh.stk_regdt 			Regdt
					, mncsh.stk_reledt 			Reledt
					, mncsh.nft_crd_stk_st_cd
					, ccist.com_cd_nm 			StkStNm
					`).
		Table(`(select * from mmb_info where mmb_reg_id = ?) mi`, mmbInfo.MmbRegId).
		Joins(`inner join (select * from nft_crd where nft_crd_no = ? and cur_ownr_mmb_reg_id = ?) nc
					on nc.cur_ownr_mmb_reg_id = mi.mmb_reg_id`, pRequest.NftCrdNo, mmbInfo.MmbRegId).
		Joins(`inner join (?) mncsh
					on mncsh.nft_crd_reg_id = nc.nft_crd_reg_id`, subQry).
		Joins(`left join com_cd_info ccist on ccist.com_cd = mncsh.nft_crd_stk_st_cd`).
		Scan(&mmbMafCrdStkHistList)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewErrNCode("MmbMgntCrdStkHistListInq --> Scan(&mmbMafCrdStkHistList)", bcnmafiamngcommon.ME000301016, bcnmafiamngcommon.ME000301016Caus, bcnmafiamngcommon.ME000301016Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil
	utility.PrintLog(bcncommon.SystemLogDebug, "MmbMgntCrdStkHistListInq --> Scan(&mmbMafCrdStkHistList)", mmbMafCrdStkHistList)

	reply.MmbMafCrdStkHistList = mmbMafCrdStkHistList

	if len(reply.MmbMafCrdStkHistList) < 1 || reply.MmbMafCrdStkHistList == nil {
		reply.MmbMafCrdStkHistList = make([]bmlmafiamngmem.MmbMafCrdStkHistListForMmbMgntCrdStkHistListInq, 0)
	}
	return reply, true, "", ""
}

// MmbMgntCrdStkRwrdListInq : W-MNG-MEM-02-005	회원 관리 마피아 카드 스테이킹 보상 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCrdStkRwrdListInqReq
// @Return bmlmafiamngmem.MmbMgntCrdStkRwrdListInqReply, bool, string, string
func MmbMgntCrdStkRwrdListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCrdStkRwrdListInqReq) (bmlmafiamngmem.MmbMgntCrdStkRwrdListInqReply, bool, string, string) {
	var (
		reply           bmlmafiamngmem.MmbMgntCrdStkRwrdListInqReply
		stkRwrdHistList []bmlmafiamngmem.StkRwrdHistListForMmbMgntCrdStkRwrdListInq

		mmbInfo          dbmlmafiamem.MmbInfo
		nftCrd           dbmlmafianft.NftCrd
		mmbNftCrdStkRwrd dbmlmafiastk.MmbNftCrdStkRwrd

		//srvrTime time.Time

		enc      *utility.ErrNCode
		crdValid *gorm.DB
		subQry   *gorm.DB
		err      error
	)

	// 회원정보 조회
	crdValid = db.Where(`mmb_no = ?`, pRequest.MmbNo).Limit(1).Find(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewErrNCode("MmbMgntCrdStkRwrdListInq --> Find(&mmbInfo)", bcnmafiamngcommon.ME000301001, bcnmafiamngcommon.ME000301001Caus, bcnmafiamngcommon.ME000301001Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewErrNCode("MmbMgntCrdStkRwrdListInq --> Find(&mmbInfo)", bcnmafiamngcommon.ME000301002, bcnmafiamngcommon.ME000301002Caus, bcnmafiamngcommon.ME000301002Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 카드가 회원 소유인지 확인
	crdValid = db.Where(`cur_ownr_mmb_reg_id = ?`, mmbInfo.MmbRegId).Where(`nft_crd_no = ?`, pRequest.NftCrdNo).Limit(1).Find(&nftCrd)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewErrNCode("MmbMgntCrdStkRwrdListInq --> Find(&nftCrd)", bcnmafiamngcommon.ME000301009, bcnmafiamngcommon.ME000301009Caus, bcnmafiamngcommon.ME000301009Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		crdValid = nil
		// 유효한 카드인지 확인
		crdValid = db.Where(`nft_crd_no = ?`, pRequest.NftCrdNo).Limit(1).Find(&nftCrd)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewErrNCode("MmbMgntCrdStkRwrdListInq --> Find(&nftCrd)", bcnmafiamngcommon.ME000301009, bcnmafiamngcommon.ME000301009Caus, bcnmafiamngcommon.ME000301009Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			enc = enc.NewErrNCode("MmbMgntCrdStkRwrdListInq --> Find(&nftCrd)", bcnmafiamngcommon.ME000301010, bcnmafiamngcommon.ME000301010Caus, bcnmafiamngcommon.ME000301010Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		// 해당 회원의 소유가 아님
		enc = enc.NewErrNCode("MmbMgntCrdStkRwrdListInq --> Find(&nftCrd)", bcnmafiamngcommon.ME000301011, bcnmafiamngcommon.ME000301011Caus, bcnmafiamngcommon.ME000301011Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 스테이킹보상기간검색을 포함하는 서브쿼리
	subQry = db.Model(&mmbNftCrdStkRwrd).Where(`mmb_reg_id = ?`, mmbInfo.MmbRegId)

	// TODO : 보상지급 시작/종료일 컬럼이 아직 없음
	// 시작일
	//if len(pRequest.StkRwrdTrmStrdt) > 0 {
	//	// 시작일만 있고 종료일이 없는 경우 종료일을 오늘날짜로 설정
	//	if len(pRequest.StkRwrdTrmEnddt) < 1 {
	//		// DB 시간 조회
	//		srvrTime, _ = utility.GetSrvrTime(db)
	//		pRequest.StkRwrdTrmEnddt = srvrTime.Format(bcncommon.TimeFormatDay)
	//	}
	//	subQry = subQry.Where(`gft_trddy between ? and ?
	//									`, pRequest.StkRwrdTrmStrdt, pRequest.StkRwrdTrmEnddt)
	//}

	// 스테이킹 보상 내역 조회
	crdValid = db.Scopes(utility.MblePaginate(int(pRequest.PageNo), int(pRequest.Pagerecnum), `mncsr.regdt desc`)).
		Select(`mncsr.rwrd_coin_qnt RwrdQnt
					`).
		Table(`(select * from mmb_info where mmb_reg_id = ?) mi`, mmbInfo.MmbRegId).
		Joins(`inner join (select * from nft_crd where nft_crd_no = ? and cur_ownr_mmb_reg_id = ?) nc
					on nc.cur_ownr_mmb_reg_id = mi.mmb_reg_id`, pRequest.NftCrdNo, mmbInfo.MmbRegId).
		Joins(`inner join (?) mncsr
					on mncsr.nft_crd_reg_id = nc.nft_crd_reg_id`, subQry).
		Scan(&stkRwrdHistList)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewErrNCode("MmbMgntCrdStkRwrdListInq --> Scan(&stkRwrdHistList)", bcnmafiamngcommon.ME000301017, bcnmafiamngcommon.ME000301017Caus, bcnmafiamngcommon.ME000301017Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil
	utility.PrintLog(bcncommon.SystemLogDebug, "MmbMgntCrdStkRwrdListInq --> Scan(&stkRwrdHistList)", stkRwrdHistList)

	reply.StkRwrdHistList = stkRwrdHistList

	if len(reply.StkRwrdHistList) < 1 || reply.StkRwrdHistList == nil {
		reply.StkRwrdHistList = make([]bmlmafiamngmem.StkRwrdHistListForMmbMgntCrdStkRwrdListInq, 0)
	}

	return reply, true, "", ""
}

// MmbMgntCartListInq : W-MNG-MEM-03-001 회원 관리 카르텔 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCartListInqReq
// @Return bmlmafiamngmem.MmbMgntCartListInqReply, bool, string, string
func MmbMgntCartListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCartListInqReq) (bmlmafiamngmem.MmbMgntCartListInqReply, bool, string, string) {
	var (
		reply bmlmafiamngmem.MmbMgntCartListInqReply
		carts []bmlmafiamngmem.CartForMmbMgntCartListInq

		enc      *utility.ErrNCode
		crdValid *gorm.DB
		err      error
	)

	crdValid = db.Select(`c.cart_reg_id
								, c.cart_no 			CartNo
								, c.cart_nm 			CartNm
								, mnc.cart_ntry_st_cd
								, ccist.com_cd_nm 		NtryStNm
								, mnc.cart_mmb_grd_cd
								, ccigrd.com_cd_nm 		CartMmbGrdNm
								, mnc.cart_acqs_scor 	AcqsScor
								, mnc.ntry_aprdt 		NtryAprdt
								, mnc.wtddt Wtddt
								, mnc.nrst_vistdt 		NrstVistdt
								, mnc.vist_tcnt 		VistTcnt
								`).
		Table(`mmb_info mi`).
		Joins(`inner join mmb_ntry_cart mnc
					on mi.mmb_reg_id = mnc.mmb_reg_id
					and mi.mmb_no = ?`, pRequest.MmbNo).
		Joins(`inner join cart c
					on c.cart_reg_id = mnc.cart_reg_id`).
		Joins(`inner join com_cd_info ccist
					on ccist.com_cd = mnc.cart_ntry_st_cd`).
		Joins(`inner join com_cd_info ccigrd
					on ccigrd.com_cd = mnc.cart_mmb_grd_cd`)
	err = crdValid.Scan(&carts).Error
	if err != nil {
		enc = enc.NewErrNCode("MmbMgntCartListInq --> Scan(&carts)", bcnmafiamngcommon.ME000301018, bcnmafiamngcommon.ME000301018Caus, bcnmafiamngcommon.ME000301018Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.CartList = carts

	if len(reply.CartList) < 1 || reply.CartList == nil {
		reply.CartList = make([]bmlmafiamngmem.CartForMmbMgntCartListInq, 0)
	}

	return reply, true, "", ""
}

// MmbMgntCartDtlsInfoInq : W-MNG-MEM-03-002 회원 관리 카르텔 상세 정보 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCartDtlsInfoInqReq
// @Return bmlmafiamngmem.MmbMgntCartDtlsInfoInqReply, bool, string, string
func MmbMgntCartDtlsInfoInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCartDtlsInfoInqReq) (bmlmafiamngmem.MmbMgntCartDtlsInfoInqReply, bool, string, string) {
	var (
		reply               bmlmafiamngmem.MmbMgntCartDtlsInfoInqReply
		cartNUndbosAuthInfo bmlmafiamngmem.CartNUndbosAuthInfoForMmbMgntCartDtlsInfoInq

		enc      *utility.ErrNCode
		crdValid *gorm.DB
		err      error
	)

	crdValid = db.Select(`c.cart_reg_id
								, c.cart_nm 										CartNm
								, mnc.cart_ntry_st_cd
								, ccist.com_cd_nm 									NtryStNm
								, mnc.cart_mmb_grd_cd
								, ccigrd.com_cd_nm 									CartMmbGrdNm
								, mnc.cart_acqs_scor 								AcqsScor
								, date_format(mnc.ntry_reqdt, '%Y-%m-%d') 			NtryReqdt
								, date_format(mnc.ntry_aprdt, '%Y-%m-%d') 			NtryAprdt
								, date_format(mnc.wtddt, '%Y-%m-%d') 				Wtddt
								, date_format(mnc.nrst_vistdt, '%Y-%m-%d') 			NrstVistdt
								, date_format(mnc.stop_strdt, '%Y-%m-%d') 			StopStrdt
								, date_format(mnc.stop_enddt, '%Y-%m-%d') 			StopEnddt
								, date_format(mnc.stop_reledt, '%Y-%m-%d') 			StopReledt
								, mnc.vist_tcnt 									VistTcnt
								, mnc.undbos_appott_st_cd
								, cciundst.com_cd_nm 								UndbosAppottStNm
								, date_format(mnc.undbos_auth_regdt, '%Y-%m-%d') 	UndbosAppottdt
								, mnc.undbos_auth_dtdissl 							UndbosDtdissl
								, if(mnc.undbos_nft_crd_reg_id is not null and mnc.undbos_nft_crd_reg_id != '', 'Y', 'N') AppottMafCrd
								, mnc.noti_notc_yn 									NotiNotcYn
								, mnc.coment_notc_yn 								ComentNotcYn
								, cai.undbos_mgnt_yn 								UndbosMgntYn
								, cai.mmb_mgnt_yn 									MmbMgntYn
								, cai.noti_mttr_reg_yn 								NotiMttrRegYn
								, cai.brd_cre_yn 									BrdCreYn
								, date_format(mnc.moddt, '%Y-%m-%d') 				Moddt
								`).
		Table(`mmb_info mi`).
		Joins(`inner join mmb_ntry_cart mnc
					on mi.mmb_reg_id = mnc.mmb_reg_id
					and mi.mmb_no = ?`, pRequest.MmbNo).
		Joins(`inner join cart c
					on c.cart_reg_id = mnc.cart_reg_id
					and c.cart_no = ?`, pRequest.CartNo).
		Joins(`inner join com_cd_info ccist
					on ccist.com_cd = mnc.cart_ntry_st_cd`).
		Joins(`inner join com_cd_info ccigrd
					on ccigrd.com_cd = mnc.cart_mmb_grd_cd`).
		Joins(`left join com_cd_info cciundst
					on cciundst.com_cd = mnc.undbos_appott_st_cd`).
		Joins(`left join cart_auth_info cai
					on c.cart_reg_id = cai.cart_reg_id
					and mi.mmb_reg_id = cai.mmb_reg_id`)
	err = crdValid.Limit(1).Find(&cartNUndbosAuthInfo).Error
	if err != nil {
		enc = enc.NewErrNCode("MmbMgntCartDtlsInfoInq --> Find(&cartNUndbosAuthInfo)", bcnmafiamngcommon.ME000301018, bcnmafiamngcommon.ME000301018Caus, bcnmafiamngcommon.ME000301018Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.CartNm = cartNUndbosAuthInfo.CartNm
	reply.NtryStNm = cartNUndbosAuthInfo.NtryStNm
	reply.CartMmbGrdNm = cartNUndbosAuthInfo.CartMmbGrdNm
	reply.AcqsScor = cartNUndbosAuthInfo.AcqsScor
	reply.NtryReqdt = cartNUndbosAuthInfo.NtryReqdt
	reply.NtryAprdt = cartNUndbosAuthInfo.NtryAprdt
	reply.Wtddt = cartNUndbosAuthInfo.Wtddt
	reply.NrstVistdt = cartNUndbosAuthInfo.NrstVistdt
	reply.StopStrdt = cartNUndbosAuthInfo.StopStrdt
	reply.StopEnddt = cartNUndbosAuthInfo.StopEnddt
	reply.StopReledt = cartNUndbosAuthInfo.StopReledt
	reply.VistTcnt = cartNUndbosAuthInfo.VistTcnt
	reply.UndbosAppottStNm = cartNUndbosAuthInfo.UndbosAppottStNm
	reply.UndbosAppottdt = cartNUndbosAuthInfo.UndbosAppottdt
	reply.UndbosDtdissl = cartNUndbosAuthInfo.UndbosDtdissl
	reply.AppottMafCrd = cartNUndbosAuthInfo.AppottMafCrd
	reply.NotiNotcYn = cartNUndbosAuthInfo.NotiNotcYn
	reply.ComentNotcYn = cartNUndbosAuthInfo.ComentNotcYn
	reply.BosUndbosAuthInfo = bmlmafiamngmem.BosUndbosAuthInfoForMmbMgntCartDtlsInfoInq{
		UndbosMgntYn:  cartNUndbosAuthInfo.UndbosMgntYn,
		MmbMgntYn:     cartNUndbosAuthInfo.MmbMgntYn,
		NotiMttrRegYn: cartNUndbosAuthInfo.NotiMttrRegYn,
		BrdCreYn:      cartNUndbosAuthInfo.BrdCreYn,
	}
	reply.Moddt = cartNUndbosAuthInfo.Moddt

	return reply, true, "", ""
}

// MmbMgntBltnatclListInq : W-MNG-MEM-04-001 회원 관리 게시글 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntBltnatclListInqReq
// @Return bmlmafiamngmem.MmbMgntBltnatclListInqReply, bool, string, string
func MmbMgntBltnatclListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntBltnatclListInqReq) (bmlmafiamngmem.MmbMgntBltnatclListInqReply, bool, string, string) {
	var (
		reply bmlmafiamngmem.MmbMgntBltnatclListInqReply
		posts []bmlmafiamngmem.BltnForMmbMgntBltnatclListInq

		srchw    string
		srvrTime time.Time

		enc      *utility.ErrNCode
		crdValid *gorm.DB
		err      error
	)

	srchw = utility.GetLikeSearchSrchw(pRequest.Srchw)

	crdValid = db.Select(`cb.brd_no 							BrdNo
								, cb.brd_nm 						BrdNm
								, cp.bltn_no 						BltnNo
								, cp.title 							Title
								, cp.ctt 							Ctt
								, cp.post_st_cd
								, ccist.com_cd_nm 					StNm
								, mi.nick 							RegrNm
								, date_format(cp.regdt, '%Y-%m-%d') Regdt
								, date_format(cp.moddt, '%Y-%m-%d') Moddt
								`).
		Table(`mmb_info mi`).
		Joins(`inner join mmb_ntry_cart mnc
					on mi.mmb_reg_id = mnc.mmb_reg_id
					and mi.mmb_no = ?
					and mi.nick like ?`, pRequest.MmbNo, srchw).
		Joins(`inner join cart c
					on c.cart_reg_id = mnc.cart_reg_id
					and c.cart_no = ?`, pRequest.CartNo).
		Joins(`inner join cart_brd cb
					on cb.cart_reg_id = c.cart_reg_id
					and if(? = '' or ? is null, 1=1, cb.brd_no = ?)`, pRequest.BrdNo, pRequest.BrdNo, pRequest.BrdNo).
		Joins(`inner join cart_post cp
					on cb.cart_brd_reg_id = cp.cart_brd_reg_id
					and cp.regr = mi.mmb_reg_id
					and if(? = '' or ? is null, 1=1, cp.bltn_no = ?)
					and (cp.title like ? or cp.ctt like ?)`, pRequest.BltnNo, pRequest.BltnNo, pRequest.BltnNo, srchw, srchw).
		Joins(`inner join com_cd_info ccist
					on ccist.com_cd = cp.post_st_cd`)
	//기간 검색조건
	if len(pRequest.TrmSrchStrdt) > 0 {
		// 종료일은 없는 경우 오늘날짜로 조회
		if len(pRequest.TrmSrchEnddt) < 1 {
			// DB 시간 조회
			srvrTime, _ = utility.GetSrvrTime(db)
			pRequest.TrmSrchEnddt = srvrTime.Format(bcncommon.TimeFormatDay)
		}

		if strings.Compare(pRequest.TrmSrchDvCd, bcnmafiamngmem.SrchDvPeriodRegdt) == 0 {
			crdValid = crdValid.Where(`cp.regdt > ? && cp.regdt <= ?`, pRequest.TrmSrchStrdt, pRequest.TrmSrchEnddt)
		} else if strings.Compare(pRequest.TrmSrchDvCd, bcnmafiamngmem.SrchDvPeriodModdt) == 0 {
			crdValid = crdValid.Where(`cp.moddt > ? && cp.moddt <= ?`, pRequest.TrmSrchStrdt, pRequest.TrmSrchEnddt)
		}
	}
	err = crdValid.Scan(&posts).Error
	if err != nil {
		enc = enc.NewErrNCode("MmbMgntBltnatclListInq --> Scan(&posts)", bcnmafiamngcommon.ME000301019, bcnmafiamngcommon.ME000301019Caus, bcnmafiamngcommon.ME000301019Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.BltnList = posts

	if len(reply.BltnList) < 1 || reply.BltnList == nil {
		reply.BltnList = make([]bmlmafiamngmem.BltnForMmbMgntBltnatclListInq, 0)
	}

	return reply, true, "", ""
}

// MmbMgntBltnatclDtlsInfoInq : W-MNG-MEM-04-002 회원 관리 게시글 상세 정보 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntBltnatclDtlsInfoInqReq
// @Return bmlmafiamngmem.MmbMgntBltnatclDtlsInfoInqReply, bool, string, string
func MmbMgntBltnatclDtlsInfoInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntBltnatclDtlsInfoInqReq) (bmlmafiamngmem.MmbMgntBltnatclDtlsInfoInqReply, bool, string, string) {
	var (
		reply bmlmafiamngmem.MmbMgntBltnatclDtlsInfoInqReply

		enc      *utility.ErrNCode
		crdValid *gorm.DB
		err      error
	)

	crdValid = db.Select(`cb.brd_no 							BrdNo
								, cp.bltn_no 						BltnNo
								, mi.nick 							RegrNm
								, mimodifr.nick 					ModifrNm
								, cp.title 							Title
								, cp.ctt 							Ctt
								, cp.post_st_cd 					PostStCd
								, ccist.com_cd_nm
								, cp.file_apnd_yn 					FileApndYn
								, cp.vot_yn VotYn
								, cp.coment_wrtg_yn 				ComentWrtgYn
								, cp.file_tot_cnt 					FileTotCnt
								, cp.coment_tot_cnt 				ComentTotCnt
								, date_format(cp.regdt, '%Y-%m-%d') Regdt
								, date_format(cp.moddt, '%Y-%m-%d') Moddt
								`).
		Table(`mmb_info mi`).
		Joins(`inner join mmb_ntry_cart mnc
					on mi.mmb_reg_id = mnc.mmb_reg_id
					and mi.mmb_no = ?`, pRequest.MmbNo).
		Joins(`inner join cart c
					on c.cart_reg_id = mnc.cart_reg_id
					and c.cart_no = ?`, pRequest.CartNo).
		Joins(`inner join cart_brd cb
					on cb.cart_reg_id = c.cart_reg_id
					and cb.brd_no = ?`, pRequest.BrdNo).
		Joins(`inner join cart_post cp
					on cb.cart_brd_reg_id = cp.cart_brd_reg_id
					and cp.regr = mi.mmb_reg_id
					and cp.bltn_no = ?`, pRequest.BltnNo).
		Joins(`left join mmb_info mimodifr
	    			on mimodifr.mmb_reg_id = cp.modifr`).
		Joins(`inner join com_cd_info ccist
	    			on ccist.com_cd = cp.post_st_cd`)
	err = crdValid.Limit(1).Find(&reply).Error
	if err != nil {
		enc = enc.NewErrNCode("MmbMgntBltnatclDtlsInfoInq --> Scan(&reply)", bcnmafiamngcommon.ME000301019, bcnmafiamngcommon.ME000301019Caus, bcnmafiamngcommon.ME000301019Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	return reply, true, "", ""
}

// MmbMgntBltnatclInfoSave : W-MNG-MEM-04-003 회원 관리 게시글 정보 저장
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntBltnatclInfoSaveReq
// @Return bmlmafiamngmem.MmbMgntBltnatclInfoSaveReply, bool, string, string
func MmbMgntBltnatclInfoSave(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntBltnatclInfoSaveReq) (bmlmafiamngmem.MmbMgntBltnatclInfoSaveReply, bool, string, string) {
	var (
		reply bmlmafiamngmem.MmbMgntBltnatclInfoSaveReply

		post dbmlmafiacart.CartPost

		enc      *utility.ErrNCode
		crdValid *gorm.DB
		err      error
	)

	// 게시글 조회
	crdValid = db.
		Table(`cart c`).
		Joins(`inner join cart_brd cb
					on c.cart_reg_id = cb.cart_reg_id
					and c.cart_no = ?
					and cb.brd_no = ?`, pRequest.CartNo, pRequest.BrdNo).
		Joins(`inner join cart_post cart_post
					on cb.cart_brd_reg_id = cart_post.cart_brd_reg_id
					and cart_post.bltn_no = ?`, pRequest.BltnNo).
		Joins(`inner join mmb_info mi
					on cart_post.mmb_reg_id = mi.mmb_reg_id
					and mi.mmb_no = ?`, pRequest.MmbNo)
	err = crdValid.Limit(1).Find(&post).Error
	if err != nil {
		enc = enc.NewErrNCode("MmbMgntBltnatclInfoSave --> Find(&post)", bcnmafiamngcommon.ME000301019, bcnmafiamngcommon.ME000301019Caus, bcnmafiamngcommon.ME000301019Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 게시물상태코드 검사
	if !(strings.Compare(pRequest.PostStCd, bcnmafiamngmem.CartPostTempSave) == 0 ||
		strings.Compare(pRequest.PostStCd, bcnmafiamngmem.CartPosting) == 0 ||
		strings.Compare(pRequest.PostStCd, bcnmafiamngmem.CartPostDeleted) == 0) {
		enc = enc.NewErrNCode("MmbMgntBltnatclInfoSave --> Find(&post)", bcnmafiamngcommon.ME000301022, bcnmafiamngcommon.ME000301022Caus, bcnmafiamngcommon.ME000301022Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	post.Title = pRequest.Title
	post.Ctt = pRequest.Ctt
	post.PostStCd = pRequest.PostStCd

	// 게시글 저장
	crdValid = db.Updates(&post)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewErrNCode("MmbMgntBltnatclInfoSave --> Updates(&post)", bcnmafiamngcommon.ME000301020, bcnmafiamngcommon.ME000301020Caus, bcnmafiamngcommon.ME000301020Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewErrNCode("MmbMgntBltnatclInfoSave --> Updates(&post)", bcnmafiamngcommon.ME000301021, bcnmafiamngcommon.ME000301021Caus, bcnmafiamngcommon.ME000301021Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	return reply, true, "", ""
}

// MmbMgntBltnatclMvg : W-MNG-MEM-04-004 회원 관리 게시글 이동
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntBltnatclMvgReq
// @Return bmlmafiamngmem.MmbMgntBltnatclMvgReply, bool, string, string
func MmbMgntBltnatclMvg(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntBltnatclMvgReq) (bmlmafiamngmem.MmbMgntBltnatclMvgReply, bool, string, string) {
	var (
		reply  bmlmafiamngmem.MmbMgntBltnatclMvgReply
		brdTyp bmlmafiamngmem.BrdTypForMmbMgntBltnatclMvg

		post dbmlmafiacart.CartPost

		enc      *utility.ErrNCode
		crdValid *gorm.DB
		err      error
	)

	if strings.Compare(pRequest.BrdNo, pRequest.MvgBrdNo) == 0 {
		enc = enc.NewErrNCode("MmbMgntBltnatclMvg --> Scan(&reply)", bcnmafiamngcommon.ME000301021, bcnmafiamngcommon.ME000301021Caus, bcnmafiamngcommon.ME000301021Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 게시글 조회
	crdValid = db.
		Table(`cart c`).
		Joins(`inner join cart_brd cb
					on c.cart_reg_id = cb.cart_reg_id
					and c.cart_no = ?
					and cb.brd_no = ?`, pRequest.CartNo, pRequest.BrdNo).
		Joins(`inner join cart_post cart_post
					on cb.cart_brd_reg_id = cart_post.cart_brd_reg_id
					and cart_post.bltn_no = ?`, pRequest.BltnNo).
		Joins(`inner join mmb_info mi
					on cart_post.mmb_reg_id = mi.mmb_reg_id
					and mi.mmb_no = ?`, pRequest.MmbNo)
	err = crdValid.Limit(1).Find(&post).Error
	if err != nil {
		enc = enc.NewErrNCode("MmbMgntBltnatclMvg --> Find(&post)", bcnmafiamngcommon.ME000301019, bcnmafiamngcommon.ME000301019Caus, bcnmafiamngcommon.ME000301019Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 이동할 게시판 조회
	crdValid = db.Select(`cb.cart_brd_reg_id 	CartBrdRegId
								, cb.brd_typ_cd 		BrdTypCd
								, cbmvg.cart_brd_reg_id MvgCartBrdRegId
								, cbmvg.brd_typ_cd 		MvgBrdTypCd
								`).
		Table(`cart c`).
		Joins(`inner join cart_brd cb
					on c.cart_reg_id = cb.cart_reg_id
					and c.cart_no = ?
					and cb.brd_no = ?`, pRequest.CartNo, pRequest.BrdNo).
		Joins(`left join cart_brd cbmvg
					on c.cart_reg_id = cbmvg.cart_reg_id
					and c.cart_no = ?
					and cbmvg.brd_no = ?`, pRequest.CartNo, pRequest.MvgBrdNo)
	err = crdValid.Limit(1).Find(&brdTyp).Error
	if err != nil {
		enc = enc.NewErrNCode("MmbMgntBltnatclMvg --> Find(&brd)", bcnmafiamngcommon.ME000301023, bcnmafiamngcommon.ME000301023Caus, bcnmafiamngcommon.ME000301023Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if len(brdTyp.MvgCartBrdRegId) < 1 {
		enc = enc.NewErrNCode("MmbMgntBltnatclMvg --> Find(&brd)", bcnmafiamngcommon.ME000301033, bcnmafiamngcommon.ME000301033Caus, bcnmafiamngcommon.ME000301033Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 공지사항, 한줄응원은 이동 불가능.
	if strings.Compare(brdTyp.BrdTypCd, bcnmafiamngmem.CartBrdTypeNoticemttrs) == 0 ||
		strings.Compare(brdTyp.BrdTypCd, bcnmafiamngmem.CartBrdTypeSingleLine) == 0 {
		enc = enc.NewErrNCode("MmbMgntBltnatclMvg --> Find(&brd)", bcnmafiamngcommon.ME000301024, bcnmafiamngcommon.ME000301024Caus, bcnmafiamngcommon.ME000301024Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	// TODO : 일반 게시판의 게시물을 공지사항으로 이동 가능한지 확인 필요
	// 일반 게시판에서 한줄응원으로 이동 불가능
	if strings.Compare(brdTyp.BrdTypCd, bcnmafiamngmem.CartBrdTypeNormal) == 0 {
		if strings.Compare(brdTyp.MvgBrdTypCd, bcnmafiamngmem.CartBrdTypeSingleLine) == 0 {
			enc = enc.NewErrNCode("MmbMgntBltnatclMvg --> Find(&brd)", bcnmafiamngcommon.ME000301025, bcnmafiamngcommon.ME000301025Caus, bcnmafiamngcommon.ME000301025Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
	}

	// 게시글 저장
	crdValid = db.Model(&post).Update(`cart_brd_reg_id`, brdTyp.MvgCartBrdRegId)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewErrNCode("MmbMgntBltnatclMvg --> Scan(&reply)", bcnmafiamngcommon.ME000301020, bcnmafiamngcommon.ME000301020Caus, bcnmafiamngcommon.ME000301020Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		err = errors.New("post.CartBrdRegId : " + post.CartBrdRegId + " --> brdTyp.MvgCartBrdRegId : " + brdTyp.MvgCartBrdRegId)
		enc = enc.NewErrNCode("MmbMgntBltnatclMvg --> Scan(&reply)", bcnmafiamngcommon.ME000301021, bcnmafiamngcommon.ME000301021Caus, bcnmafiamngcommon.ME000301021Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	return reply, true, "", ""
}

// MmbMgntBltnatclApndFileInq : W-MNG-MEM-04-005 회원 관리 게시글 첨부 파일 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntBltnatclApndFileInqReq
// @Return bmlmafiamngmem.MmbMgntBltnatclApndFileInqReply, bool, string, string
func MmbMgntBltnatclApndFileInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntBltnatclApndFileInqReq) (bmlmafiamngmem.MmbMgntBltnatclApndFileInqReply, bool, string, string) {
	var (
		reply bmlmafiamngmem.MmbMgntBltnatclApndFileInqReply
		files []bmlmafiamngmem.FileForMmbMgntBltnatclApndFileInq

		enc      *utility.ErrNCode
		crdValid *gorm.DB
		err      error
	)

	crdValid = db.Select(`pf.reg_seq
								, pf.apnd_file_dv_cd
								, ccidv.com_cd_nm 					FileDvNm
								, pf.file_nm 						FileNm
								, pf.file_sz 						FileSz
								, pf.file_logic_path 				FileImgUrl
								, date_format(pf.regdt, '%Y-%m-%d') Regdt
								`).
		Table(`cart c`).
		Joins(`inner join cart_brd cb
					on c.cart_reg_id = cb.cart_reg_id
					and c.cart_no = ?
					and cb.brd_no = ?`, pRequest.CartNo, pRequest.BrdNo).
		Joins(`inner join cart_post cp
					on cb.cart_brd_reg_id = cp.cart_brd_reg_id
					and cp.bltn_no = ?`, pRequest.BltnNo).
		Joins(`inner join mmb_info mi
					on cp.mmb_reg_id = mi.mmb_reg_id
					and mi.mmb_no = ?`, pRequest.MmbNo).
		Joins(`left join post_file pf
		    		on cp.cart_post_reg_id = pf.cart_post_reg_id`).
		Joins(`left join com_cd_info ccidv
		    		on ccidv.com_cd = pf.apnd_file_dv_cd`)
	err = crdValid.Scan(&files).Error
	if err != nil {
		enc = enc.NewErrNCode("MmbMgntBltnatclApndFileInq --> Scan(&files)", bcnmafiamngcommon.ME000301026, bcnmafiamngcommon.ME000301026Caus, bcnmafiamngcommon.ME000301026Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.FileList = files

	if len(reply.FileList) < 1 || reply.FileList == nil {
		reply.FileList = make([]bmlmafiamngmem.FileForMmbMgntBltnatclApndFileInq, 0)
	}

	return reply, true, "", ""
}

// MmbMgntBltnatclComentListInq : W-MNG-MEM-04-006 회원 관리 게시글 댓글 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntBltnatclComentListInqReq
// @Return bmlmafiamngmem.MmbMgntBltnatclComentListInqReply, bool, string, string
func MmbMgntBltnatclComentListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntBltnatclComentListInqReq) (bmlmafiamngmem.MmbMgntBltnatclComentListInqReply, bool, string, string) {
	var (
		reply    bmlmafiamngmem.MmbMgntBltnatclComentListInqReply
		comments []bmlmafiamngmem.ComentForMmbMgntBltnatclComentListInq

		srchw    string
		srvrTime time.Time

		enc      *utility.ErrNCode
		crdValid *gorm.DB
		err      error
	)

	srchw = utility.GetLikeSearchSrchw(pRequest.Srchw)

	crdValid = db.Select(`pc.coment_reg_id
								, pc.coment_no 				ComentNo
								, pc.mmb_reg_id
								, mi.mmb_reg_id
								, mi.nick 					Wrtr
								, pc.coment 				ComentCtt
								, pc.coment_img_url 		ComentImgUrl
								, pc.del_yn 				DelYn
								, date_format(pc.regdt, ?) 	Regdt
								, date_format(pc.moddt, ?) 	Moddt
								`, bcnmafiamngmem.DateSpecifiersYMD, bcnmafiamngmem.DateSpecifiersYMD).
		Table(`cart c`).
		Joins(`inner join cart_brd cb
					on c.cart_reg_id = cb.cart_reg_id
					and c.cart_no = ?
					and cb.brd_no = ?`, pRequest.CartNo, pRequest.BrdNo).
		Joins(`inner join cart_post cp
					on cb.cart_brd_reg_id = cp.cart_brd_reg_id
					and cp.bltn_no = ?`, pRequest.BltnNo).
		Joins(`inner join mmb_info mi
					on cp.mmb_reg_id = mi.mmb_reg_id
					and mi.mmb_no = ?`, pRequest.MmbNo).
		Joins(`inner join post_coment pc
    				on cp.cart_post_reg_id = pc.cart_post_reg_id
					and pc.coment like ?`, srchw)
	//기간 검색조건 : 종료일은 없는 경우 오늘날짜로 조회
	if len(pRequest.TrmSrchDvCd) > 0 {
		if len(pRequest.TrmSrchEnddt) < 1 {
			// DB 시간 조회
			srvrTime, _ = utility.GetSrvrTime(db)
			pRequest.TrmSrchEnddt = srvrTime.Format(bcncommon.TimeFormatDay)
		}

		if strings.Compare(pRequest.TrmSrchDvCd, bcnmafiamngmem.SrchDvPeriodRegdt) == 0 {
			crdValid = crdValid.Where(`pc.regdt > ? && pc.regdt <= ?`, pRequest.TrmSrchStrdt, pRequest.TrmSrchEnddt)
		} else if strings.Compare(pRequest.TrmSrchDvCd, bcnmafiamngmem.SrchDvPeriodModdt) == 0 {
			crdValid = crdValid.Where(`pc.moddt > ? && pc.moddt <= ?`, pRequest.TrmSrchStrdt, pRequest.TrmSrchEnddt)
		}
	}
	err = crdValid.Scan(&comments).Error
	if err != nil {
		enc = enc.NewErrNCode("MmbMgntBltnatclComentListInq --> Scan(&comments)", bcnmafiamngcommon.ME000301027, bcnmafiamngcommon.ME000301027Caus, bcnmafiamngcommon.ME000301027Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.ComentList = comments

	if len(reply.ComentList) < 1 || reply.ComentList == nil {
		reply.ComentList = make([]bmlmafiamngmem.ComentForMmbMgntBltnatclComentListInq, 0)
	}

	return reply, true, "", ""
}

// MmbMgntBltnatclVotInfoInq : W-MNG-MEM-04-007 회원 관리 게시글 투표 정보 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntBltnatclVotInfoInqReq
// @Return bmlmafiamngmem.MmbMgntBltnatclVotInfoInqReply, bool, string, string
func MmbMgntBltnatclVotInfoInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntBltnatclVotInfoInqReq) (bmlmafiamngmem.MmbMgntBltnatclVotInfoInqReply, bool, string, string) {
	var (
		reply         bmlmafiamngmem.MmbMgntBltnatclVotInfoInqReply
		votInfoNFiles []bmlmafiamngmem.VotInfoNFilesForMmbMgntBltnatclVotInfoInq

		enc      *utility.ErrNCode
		crdValid *gorm.DB
		err      error
	)

	crdValid = db.Select(`c.cart_reg_id
								, pv.post_vot_reg_id
								, pv.vot_title 					VotTitle
								, date_format(pv.vot_strdt, ?) 	VotStrdt
								, date_format(pv.vot_enddt, ?) 	VotEnddt
								, pv.vot_st_cd
								, ccist.com_cd_nm 				VotStNm
								, pv.vot_typ_cd
								, ccityp.com_cd_nm 				VotTypNm
								, pv.post_vot_no 				VotNo
								, date_format(pv.regdt, ?) 		Regdt
								, date_format(pv.moddt, ?) 		Moddt
								, pvi.vot_item_reg_id
								, pvi.vot_item_no
								, pvif.vot_item_reg_id
								, pvif.file_nm 					VotItemNm
								, pvif.file_logic_path 			VotImgUrl
								, count(pvi.vot_item_reg_id) over (partition by pvi.vot_item_reg_id) VotTotal
								, row_number() over (partition by pv.post_vot_reg_id order by pvif.reg_seq) VotSeq
								, pvi.vot_cnt 					VotCnt
								`, bcnmafiamngmem.DateSpecifiersYMD, bcnmafiamngmem.DateSpecifiersYMD, bcnmafiamngmem.DateSpecifiersYMD, bcnmafiamngmem.DateSpecifiersYMD).
		Table(`cart c`).
		Joins(`inner join cart_brd cb
					on c.cart_reg_id = cb.cart_reg_id
					and c.cart_no = ?
					and cb.brd_no = ?`, pRequest.CartNo, pRequest.BrdNo).
		Joins(`inner join cart_post cp
					on cb.cart_brd_reg_id = cp.cart_brd_reg_id
					and cp.bltn_no = ?`, pRequest.BltnNo).
		Joins(`inner join mmb_info mi
					on cp.mmb_reg_id = mi.mmb_reg_id
					and mi.mmb_no = ?`, pRequest.MmbNo).
		Joins(`inner join post_vot pv
		    		on pv.cart_post_reg_id = cp.cart_post_reg_id`).
		Joins(`left join com_cd_info ccist
		    		on ccist.com_cd = pv.vot_st_cd`).
		Joins(`left join com_cd_info ccityp
					on ccityp.com_cd = pv.vot_typ_cd`).
		Joins(`left join post_vot_item pvi
		    		on pv.post_vot_reg_id = pvi.post_vot_reg_id`).
		Joins(`left join post_vot_item_file pvif
		    		on pvif.vot_item_reg_id = pvi.vot_item_reg_id`)
	err = crdValid.Scan(&votInfoNFiles).Error
	if err != nil {
		enc = enc.NewErrNCode("MmbMgntBltnatclVotInfoInq --> Scan(&votInfoNFiles)", bcnmafiamngcommon.ME000301028, bcnmafiamngcommon.ME000301028Caus, bcnmafiamngcommon.ME000301028Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	if len(votInfoNFiles) < 1 {
		reply.VotItemList = make([]bmlmafiamngmem.VotItemForMmbMgntBltnatclVotInfoInq, 0)
	} else {
		reply.VotTitle = votInfoNFiles[0].VotTitle
		reply.VotStrdt = votInfoNFiles[0].VotStrdt
		reply.VotEnddt = votInfoNFiles[0].VotEnddt
		reply.VotStNm = votInfoNFiles[0].VotStNm
		reply.VotTypNm = votInfoNFiles[0].VotTypNm
		reply.VotNo = votInfoNFiles[0].VotNo
		reply.Regdt = votInfoNFiles[0].Regdt
		reply.Moddt = votInfoNFiles[0].Moddt
		reply.VotCnt = votInfoNFiles[0].VotCnt

		for _, v := range votInfoNFiles {
			reply.VotItemList = append(reply.VotItemList, bmlmafiamngmem.VotItemForMmbMgntBltnatclVotInfoInq{
				VotItemNm: v.VotItemNm,
				VotImgUrl: v.VotImgUrl,
			})
		}
	}

	return reply, true, "", ""
}

// MmbMgntCartBltnatclScorHist : W-MNG-MEM-05-001 회원 관리 카르텔 게시글 점수 취득 이력 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCartBltnatclScorHistReq
// @Return bmlmafiamngmem.MmbMgntCartBltnatclScorHistReply, bool, string, string
func MmbMgntCartBltnatclScorHist(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCartBltnatclScorHistReq) (bmlmafiamngmem.MmbMgntCartBltnatclScorHistReply, bool, string, string) {
	var (
		reply    bmlmafiamngmem.MmbMgntCartBltnatclScorHistReply
		scorAcqs []bmlmafiamngmem.ScorAcqsHistForMmbMgntCartBltnatclScorHist

		totScor    string
		totScorInt int64
		srvrTime   time.Time

		enc      *utility.ErrNCode
		crdValid *gorm.DB
		err      error
	)

	crdValid = db.Select(`mnc.mmb_reg_id
								, mi.nick
								, date_format(mcsah.acqtdt, '%Y-%m-%d') Acqtdt
								, mcsah.scor_acqs_cd
								, cciscqs.com_cd_nm 					DvNm
								, mcsah.acqs_scor 						Scor
								`).
		Table(`mmb_info mi`).
		Joins(`inner join mmb_ntry_cart mnc
					on mi.mmb_reg_id = mnc.mmb_reg_id
					and mi.mmb_no = ?`, pRequest.MmbNo).
		Joins(`inner join cart c
					on c.cart_reg_id = mnc.cart_reg_id
					and c.cart_no = ?`, pRequest.CartNo).
		Joins(`inner join mmb_cart_scor_acqs_hist mcsah
					on c.cart_reg_id = mcsah.cart_reg_id
					and mi.mmb_reg_id = mcsah.mmb_reg_id`).
		Joins(`inner join com_cd_info cciscqs
    				on cciscqs.com_cd = mcsah.scor_acqs_cd`)
	//기간 검색조건 : 종료일은 없는 경우 오늘날짜로 조회
	if len(pRequest.AcqtdtSrchStrdt) > 0 {
		if len(pRequest.AcqtdtSrchEnddt) < 1 {
			// DB 시간 조회
			srvrTime, _ = utility.GetSrvrTime(db)
			pRequest.AcqtdtSrchEnddt = srvrTime.Format(bcncommon.TimeFormatDay)
		}
		crdValid = crdValid.Where(`mcsah.acqtdt > ? && mcsah.acqtdt <= ?`, pRequest.AcqtdtSrchStrdt, pRequest.AcqtdtSrchEnddt)
	}
	err = crdValid.Scan(&scorAcqs).Error
	if err != nil {
		enc = enc.NewErrNCode("MmbMgntCartBltnatclScorHist --> Scan(&scorAcqs)", bcnmafiamngcommon.ME000301029, bcnmafiamngcommon.ME000301029Caus, bcnmafiamngcommon.ME000301029Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.ScorAcqsHistList = scorAcqs

	if len(reply.ScorAcqsHistList) < 1 || reply.ScorAcqsHistList == nil {
		reply.ScorAcqsHistList = make([]bmlmafiamngmem.ScorAcqsHistForMmbMgntCartBltnatclScorHist, 0)
	}

	if len(pRequest.AcqtdtSrchStrdt) > 0 {
		if len(scorAcqs) > 0 {
			for _, v := range scorAcqs {
				totScorInt += v.Scor
			}
			totScor = strconv.Itoa(int(totScorInt))
		} else {
			totScor = "0"
		}
	} else {
		crdValid = db.Select(`mnc.cart_acqs_scor`).
			Table(`mmb_info mi`).
			Joins(`inner join mmb_ntry_cart mnc
					on mi.mmb_reg_id = mnc.mmb_reg_id
					and mi.mmb_no = ?`, pRequest.MmbNo).
			Joins(`inner join cart c
					on c.cart_reg_id = mnc.cart_reg_id
					and c.cart_no = ?`, pRequest.CartNo)
		err = crdValid.Limit(1).Find(&totScor).Error
		if err != nil {
			enc = enc.NewErrNCode("MmbMgntCartBltnatclScorHist --> Find(&totScor)", bcnmafiamngcommon.ME000301030, bcnmafiamngcommon.ME000301030Caus, bcnmafiamngcommon.ME000301030Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
	}

	reply.TotAcqsScor = totScor

	return reply, true, "", ""
}

// MmbMgntWltListInq : W-MNG-MEM-06-001 회원 관리 지갑 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntWltListInqReq
// @Return bmlmafiamngmem.MmbMgntWltListInqReply, bool, string, string
func MmbMgntWltListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntWltListInqReq) (bmlmafiamngmem.MmbMgntWltListInqReply, bool, string, string) {
	var (
		reply bmlmafiamngmem.MmbMgntWltListInqReply
		wlts  []bmlmafiamngmem.WltForMmbMgntWltListInq

		enc      *utility.ErrNCode
		crdValid *gorm.DB
		err      error
	)

	crdValid = db.Select(`mw.blkchn_dv_cd 			BlkchnDvCd
								, ccidv.com_cd_nm 			BlkchnDvNm
								, mw.coin_tkn_cd 			CoinTknCd
								, ccitkn.com_cd_nm 			CoinTknNm
								, mw.wlt_nm 				WltNm
								, mw.wlt_st_cd
								, ccist.com_cd_nm 			StNm
								, mw.wlt_addr 				WltAddr
								, mw.hold_coin_qnt 			HoldCoinQnt
								, date_format(mw.regdt, ?) 	Regdt
								, date_format(mw.moddt, ?) 	Moddt
								`, bcnmafiamngmem.DateSpecifiersYMD, bcnmafiamngmem.DateSpecifiersYMD).
		Table(`mmb_info mi`).
		Joins(`inner join mmb_wlt mw
					on mi.mmb_reg_id = mw.mmb_reg_id
					and mi.mmb_no = ?`, pRequest.MmbNo).
		Joins(`inner join com_cd_info ccidv
    				on ccidv.com_cd = mw.blkchn_dv_cd`).
		Joins(`inner join com_cd_info ccitkn
    				on ccitkn.com_cd = mw.coin_tkn_cd`).
		Joins(`inner join com_cd_info ccist
    				on ccist.com_cd = mw.wlt_st_cd`)
	err = crdValid.Scan(&wlts).Error
	if err != nil {
		enc = enc.NewErrNCode("MmbMgntWltListInq --> Scan(&wlts)", bcnmafiamngcommon.ME000301031, bcnmafiamngcommon.ME000301031Caus, bcnmafiamngcommon.ME000301031Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.WltList = wlts

	if len(reply.WltList) < 1 || reply.WltList == nil {
		reply.WltList = make([]bmlmafiamngmem.WltForMmbMgntWltListInq, 0)
	}

	return reply, true, "", ""
}

// MmbMgntWltDtlsInfoInq : W-MNG-MEM-06-002 회원 관리 지갑 상세 정보 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntWltDtlsInfoInqReq
// @Return bmlmafiamngmem.MmbMgntWltDtlsInfoInqReply, bool, string, string
func MmbMgntWltDtlsInfoInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntWltDtlsInfoInqReq) (bmlmafiamngmem.MmbMgntWltDtlsInfoInqReply, bool, string, string) {
	var (
		reply bmlmafiamngmem.MmbMgntWltDtlsInfoInqReply

		enc      *utility.ErrNCode
		crdValid *gorm.DB
		err      error
	)

	// 블록체인구분코드 유효성 검사
	if strings.Compare(pRequest.BlkchnDvCd, bcnmafiamngmem.BlkchnKlaytn) != 0 &&
		strings.Compare(pRequest.BlkchnDvCd, bcnmafiamngmem.BlkchnEthereum) != 0 {
		enc = enc.NewErrNCode("MmbMgntWltDtlsInfoInq --> BlkchnDvCd", bcnmafiamngcommon.ME000301037, bcnmafiamngcommon.ME000301037Caus, bcnmafiamngcommon.ME000301037Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 코인토큰코드 유효성 검사
	if strings.Compare(pRequest.CoinTknCd, bcnmafiamngmem.CoinTknEth) != 0 &&
		strings.Compare(pRequest.CoinTknCd, bcnmafiamngmem.CoinTknKlaytn) != 0 &&
		strings.Compare(pRequest.CoinTknCd, bcnmafiamngmem.CoinTknMafi) != 0 {
		enc = enc.NewErrNCode("MmbMgntWltDtlsInfoInq --> CoinTknCd", bcnmafiamngcommon.ME000301038, bcnmafiamngcommon.ME000301038Caus, bcnmafiamngcommon.ME000301038Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	crdValid = db.Select(`mw.blkchn_dv_cd
								, ccidv.com_cd_nm 						BlkchnDvNm
								, mw.coin_tkn_cd
								, ccitkn.com_cd_nm 						CoinTknDvNm
								, mw.wlt_nm WltNm
								, mw.wlt_st_cd
								, ccist.com_cd_nm 						StNm
								, mw.wlt_addr WltAddr
								, mw.hold_coin_qnt 						HoldCoinQnt
								, mw.biz_wlt_reg_id
								, bw.wlt_addr 							BizWltAddr
								, if(? = ?, bw.hold_coin_qnt, if(? = ?, bw.hold_tkn_qnt, '코인토큰코드오류')) BizWltHoldCoinTknQnt
								, mw.extn_wdrw_tcnt 					ExtnWdrwTcnt
								, mw.extn_wdrw_proc_st_cd
								, cciextst.com_cd_nm 					ExtnWdrwStNm
								, date_format(mw.extn_wdrw_proc_st_chgday, '%Y-%m-%d') ExtnWdrwStChgdt
								, date_format(mw.regdt, '%Y-%m-%d') 	Regdt
								, date_format(mw.moddt, '%Y-%m-%d') 	Moddt
								`,
		// 코인 토큰 구분에서 Klay일 경우 업무 지갑의 보유코인수량을 가져오면되고 mafi일 경우 보유토큰 수량을 가져오면됩니다
		pRequest.CoinTknCd, bcnmafiamngmem.CoinTknKlaytn, pRequest.CoinTknCd, bcnmafiamngmem.CoinTknMafi).
		Table(`mmb_info mi`).
		Joins(`inner join mmb_wlt mw
					on mi.mmb_reg_id = mw.mmb_reg_id
					and mi.mmb_no = ?
					and mw.wlt_addr = ?
					and mw.blkchn_dv_cd = ?
					and mw.coin_tkn_cd = ?`, pRequest.MmbNo, pRequest.WltAddr, pRequest.BlkchnDvCd, pRequest.CoinTknCd).
		Joins(`inner join com_cd_info ccidv
    				on ccidv.com_cd = mw.blkchn_dv_cd`).
		Joins(`inner join com_cd_info ccitkn
    				on ccitkn.com_cd = mw.coin_tkn_cd`).
		Joins(`inner join com_cd_info ccist
    				on ccist.com_cd = mw.wlt_st_cd`).
		Joins(`inner join biz_wlt bw
    				on mw.biz_wlt_reg_id = bw.biz_wlt_reg_id`).
		Joins(`inner join com_cd_info cciextst
    				on cciextst.com_cd = mw.extn_wdrw_proc_st_cd`)
	err = crdValid.Limit(1).Find(&reply).Error
	if err != nil {
		enc = enc.NewErrNCode("MmbMgntWltDtlsInfoInq --> Find(&reply)", bcnmafiamngcommon.ME000301031, bcnmafiamngcommon.ME000301031Caus, bcnmafiamngcommon.ME000301031Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	return reply, true, "", ""
}

// MmbMgntWltTrscListInq : W-MNG-MEM-06-003 회원 관리 지갑 거래 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntWltTrscListInqReq
// @Return bmlmafiamngmem.MmbMgntWltTrscListInqReply, bool, string, string
func MmbMgntWltTrscListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntWltTrscListInqReq) (bmlmafiamngmem.MmbMgntWltTrscListInqReply, bool, string, string) {
	var (
		reply   bmlmafiamngmem.MmbMgntWltTrscListInqReply
		wltTrsc []bmlmafiamngmem.WltTrscForMmbMgntWltTrscListInq

		srchw    string
		cds      []string
		srvrTime time.Time

		enc      *utility.ErrNCode
		crdValid *gorm.DB
		err      error
	)

	// 각종 코드(내외부구분코드, 전송구분코드, 전송상태코드) 유효성 검사. 3가지 코드그룹들을 모두 조회 후 존재여부를 확인.
	crdValid = db.Select(`cci.com_cd`).
		Table(`(select * from com_cd_grp where com_cd_grp_id in (?, ?, ?)) ccg`, bcnmafiamngmem.CdGrpInoutDv, bcnmafiamngmem.CdGrpTrDv, bcnmafiamngmem.CdGrpTrSt).
		Joins(`inner join com_cd_info cci on cci.com_cd_grp_id = ccg.com_cd_grp_id`).
		Find(&cds)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewErrNCode("MmbMgntWltTrscListInq --> Scan(&cds)", bcnmafiamngcommon.ME000301006, bcnmafiamngcommon.ME000301006Caus, bcnmafiamngcommon.ME000301006Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewErrNCode("MmbMgntWltTrscListInq --> Scan(&cds)", bcnmafiamngcommon.ME000301007, bcnmafiamngcommon.ME000301007Caus, bcnmafiamngcommon.ME000301007Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 내외부구분코드
	if len(pRequest.InoutDvCd) > 0 && !utility.ContainsStringInSlice(cds, pRequest.InoutDvCd) {
		utility.PrintLog(bcncommon.SystemLogError, "MmbMgntWltTrscListInq --> Scan(&cds) ContainsStringInSlice.cds", cds)
		enc = enc.NewErrNCode("MmbMgntWltTrscListInq --> Scan(&cds) ContainsStringInSlice", bcnmafiamngcommon.ME000301034, bcnmafiamngcommon.ME000301034Caus, bcnmafiamngcommon.ME000301034Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 전송구분코드
	if len(pRequest.TrmsDvCd) > 0 && !utility.ContainsStringInSlice(cds, pRequest.TrmsDvCd) {
		utility.PrintLog(bcncommon.SystemLogError, "MmbMgntWltTrscListInq --> Scan(&cds) ContainsStringInSlice.cds", cds)
		enc = enc.NewErrNCode("MmbMgntWltTrscListInq --> Scan(&cds) ContainsStringInSlice", bcnmafiamngcommon.ME000301035, bcnmafiamngcommon.ME000301035Caus, bcnmafiamngcommon.ME000301035Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 전송상태코드
	if len(pRequest.TrmsStCd) > 0 && !utility.ContainsStringInSlice(cds, pRequest.TrmsStCd) {
		utility.PrintLog(bcncommon.SystemLogError, "MmbMgntWltTrscListInq --> Scan(&cds) ContainsStringInSlice.cds", cds)
		enc = enc.NewErrNCode("MmbMgntWltTrscListInq --> Scan(&cds) ContainsStringInSlice", bcnmafiamngcommon.ME000301036, bcnmafiamngcommon.ME000301036Caus, bcnmafiamngcommon.ME000301036Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	srchw = utility.GetLikeSearchSrchw(pRequest.Srchw)

	crdValid = db.Select(`date_format(mwti.trmsdt, '%Y-%m-%d') Trmsdt
								, mwti.coin_tkn_cd 
								, ccictd.com_cd_nm 					CoinTknDvNm
								, mwti.trms_dv_cd
								, ccitd.com_cd_nm 					TrmsDvNm
								, mwti.trms_st_cd
								, ccits.com_cd_nm 					TrscStNm
								, mwti.wdrw_mmb_reg_id
								, wmi.nick 							WdrwNm
								, mwti.rcv_mmb_reg_id
								, rmi.nick 							RcvNm
								, mwti.trms_coin					TrscCoinQnt
								, mwti.trms_coin_comm			 	TrscCommCoinQnt
								, mwti.trsn_id				 		TrsnId
								, if(mwti.trsn_id is not null && mwti.trsn_id != '', concat(?, mwti.trsn_id, ?), null) TrsnLnkUrl
								`, GetKlytnExplrLinkDomain(), bcnmafiamngmem.BlkchnExplrKltnMnPathSuffix).
		Table(`mmb_info mi`).
		Joins(`inner join mmb_wlt mw
					on mi.mmb_reg_id = mw.mmb_reg_id
					and mi.mmb_no = ?
					and if(? = '' or ? is null, 1=1, mw.wlt_addr = ?)`, pRequest.MmbNo, pRequest.WltAddr, pRequest.WltAddr, pRequest.WltAddr).
		Joins(`inner join mmb_wlt_trsc_info mwti
					on mwti.coin_tkn_cd = mw.coin_tkn_cd
					and (mwti.wdrw_wlt_addr = mw.wlt_addr or mw.wlt_addr = mwti.rcv_wlt_addr)
					and if(? = '' or ? is null, 1=1, mwti.inout_dv_cd = ?)
					and if(? = '' or ? is null, 1=1, mwti.trms_dv_cd = ?)
					and if(? = '' or ? is null, 1=1, mwti.trms_st_cd = ?)`,
			//내외부구분코드
			pRequest.InoutDvCd, pRequest.InoutDvCd, pRequest.InoutDvCd,
			//전송구분코드
			pRequest.TrmsDvCd, pRequest.TrmsDvCd, pRequest.TrmsDvCd,
			//전송상태코드
			pRequest.TrmsStCd, pRequest.TrmsStCd, pRequest.TrmsStCd,
		).
		Joins(`inner join com_cd_info ccictd
	    			on ccictd.com_cd = mwti.coin_tkn_cd`).
		Joins(`inner join com_cd_info ccitd
	    			on ccitd.com_cd = mwti.trms_dv_cd`).
		Joins(`inner join com_cd_info ccits
	    			on ccits.com_cd = mwti.trms_st_cd`).
		// 출금자의 회원정보
		Joins(`left join mmb_info wmi on wmi.mmb_reg_id = mwti.wdrw_mmb_reg_id`).
		// 입금자의 회원정보
		Joins(`left join mmb_info rmi on rmi.mmb_reg_id = mwti.rcv_mmb_reg_id`)
	// 기간 검색조건 : 종료일은 없는 경우 오늘날짜로 조회
	if len(pRequest.TrmsdtSrchStrdt) > 0 {
		// 시작일만 있고 종료일이 없는 경우 종료일을 오늘날짜로 설정
		if len(pRequest.TrmsdtSrchEnddt) < 1 {
			// DB 시간 조회
			srvrTime, _ = utility.GetSrvrTime(db)
			pRequest.TrmsdtSrchEnddt = srvrTime.Format(bcncommon.TimeFormatDay)
		}
		crdValid = crdValid.Where(`mwti.trmsdt > ? && mwti.trmsdt <= ?`, pRequest.TrmsdtSrchStrdt, pRequest.TrmsdtSrchEnddt)
	}
	// 출금자, 입금자 조건
	if len(pRequest.TrmsdtSrchStrdt) > 0 {
		if strings.Compare(pRequest.WltTrscSrchDvCd, bcnmafiamngmem.SrchDvWltTrscWdrwMmb) == 0 {
			crdValid = crdValid.Where(`wmi.nick like ?`, srchw)
		} else if strings.Compare(pRequest.WltTrscSrchDvCd, bcnmafiamngmem.SrchDvWltTrscRcvMmb) == 0 {
			crdValid = crdValid.Where(`rmi.nick like ?`, srchw)
		}
	}
	err = crdValid.Scan(&wltTrsc).Error
	if err != nil {
		enc = enc.NewErrNCode("MmbMgntCartBltnatclScorHist --> Scan(&wltTrsc)", bcnmafiamngcommon.ME000301032, bcnmafiamngcommon.ME000301032Caus, bcnmafiamngcommon.ME000301032Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.WltTrscList = wltTrsc

	if len(reply.WltTrscList) < 1 || reply.WltTrscList == nil {
		reply.WltTrscList = make([]bmlmafiamngmem.WltTrscForMmbMgntWltTrscListInq, 0)
	}

	return reply, true, "", ""
}

// GetKlytnExplrLinkDomain : 클레이튼 트랜잭션ID의 익스플로러 링크 URL
func GetKlytnExplrLinkDomain() string {
	urlDomain := bcnmafiamngmem.KltnTestNetDomain
	if !strings.ContainsAny(useConfig.SystemLogMode, bcncommon.SystemLogDebug) {
		urlDomain = bcnmafiamngmem.KltnMainNetDomain
	}
	return urlDomain + bcnmafiamngmem.BlkchnExplrKltnTnPathPrefix + bcnmafiamngmem.TrnsIdPrefix
}
