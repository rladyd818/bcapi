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
	"bcapi/lib/utility/page"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"strings"
	"time"

	excelize "github.com/xuri/excelize/v2"
	"github.com/xuri/nfp"
	"gorm.io/gorm"
)

const (
	xlsxFileNamePrefix = "[마피아회원목록]"
	xlsxFileNameSuffix = ".xlsx"
)

var (
	useConfig = utility.GetConfig()
	// xlsx column names
	xlsxColNm = [7]string{"회원번호", "회원닉네임", "회원가입상태", "회원등급", "마피아가입일", "마피아탈퇴일", "마피아휴면일"}
	// 회원상태코드명
	mmbStCdNm = map[string]string{
		bcnmafiamngmem.Nothing:               "모든회원상태",
		bcnmafiamngmem.Socialcertfccompl:     "소셜인증완료",
		bcnmafiamngmem.Smscompl:              "휴대폰인증완료",
		bcnmafiamngmem.Concernsphereregcompl: "관심분야등록완료",
		bcnmafiamngmem.Pinnumbersettupcompl:  "핀번호설정완료",
		bcnmafiamngmem.Nicknameregcompl:      "회원등록완료",
		bcnmafiamngmem.Memberstatestop:       "회원상태정지",
		bcnmafiamngmem.Memberstatewithddt:    "회원상태탈퇴",
		bcnmafiamngmem.Memberstateinatvt:     "회원상태휴면",
	}

	// 상태변경규칙
	stChgRul = map[string][]string{
		// 가입전 진행 단계1 : 변경불가능
		bcnmafiamngmem.Step1Compl: {},
		// 가입전 진행 단계4 : 변경불가능
		bcnmafiamngmem.Step2Compl: {},
		// 가입전 진행 단계2 : 변경불가능
		bcnmafiamngmem.Step3Compl: {},
		// 가입전 진행 단계3 : 변경불가능
		bcnmafiamngmem.Step4Compl: {},
		// 가입완료 : 정지, 탈퇴, 휴면
		bcnmafiamngmem.StepAllCompl: {bcnmafiamngmem.Memberstatestop, bcnmafiamngmem.Memberstatewithddt, bcnmafiamngmem.Memberstateinatvt},
		// 정지 : 핀번호 설정 완료, 탈퇴, 휴면
		bcnmafiamngmem.Memberstatestop: {bcnmafiamngmem.Nicknameregcompl, bcnmafiamngmem.Memberstatewithddt, bcnmafiamngmem.Memberstateinatvt},
		// 탈퇴 : 핀번호 설정 완료, 정지, 휴면
		bcnmafiamngmem.Memberstatewithddt: {bcnmafiamngmem.Nicknameregcompl, bcnmafiamngmem.Memberstatestop, bcnmafiamngmem.Memberstateinatvt},
		// 휴면 : 핀번호 설정 완료, 정지, 탈퇴
		bcnmafiamngmem.Memberstateinatvt: {bcnmafiamngmem.Nicknameregcompl, bcnmafiamngmem.Memberstatestop, bcnmafiamngmem.Memberstatewithddt},
	}
)

func init() {
}

// MmbMgntListInq : W-MNG-MEM-01-001	회원 관리 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiamngmem.MmbMgntListInqReq
// @Return bmlmafiamngmem.MmbMgntListInqReply, bool, string, string
func MmbMgntListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntListInqReq) (bmlmafiamngmem.MmbMgntListInqReply, bool, string, string) {
	var (
		reply   bmlmafiamngmem.MmbMgntListInqReply
		mmbList []bmlmafiamngmem.MmbListForMmbMgntListInq

		mmbInfo dbmlmafiamem.MmbInfo

		stCds   []string
		wltAddr string

		srvrTime time.Time

		crdValid, subQ *gorm.DB
		testDB         *gorm.DB

		sp  *page.SimplyPageInfo
		enc *utility.ErrNCode
		err error

		escStr = bcnmafiamngmem.EscStr
	)

	// 검색어가 없는 경우 escape 되지 않도록 escape 문자열 제거
	if len(pRequest.Nick) < 1 {
		escStr = ""
	}

	subQ = db.Model(&mmbInfo).
		Where(`if(? = '' or ? is null, 1=1, nick like ? escape ?)`, pRequest.Nick, pRequest.Nick, utility.GetLikeSearchSrchw(pRequest.Nick, escStr), escStr).
		Where(`if(? = '' or ? is null, 1=1, eml like ? escape ?)`, pRequest.Eml, pRequest.Eml, utility.GetLikeSearchSrchw(pRequest.Eml, escStr), escStr).
		Where(`if(? = '' or ? is null, 1=1, cphone_no like ? escape ?)`, pRequest.CphoneNo, pRequest.CphoneNo, utility.GetLikeSearchSrchw(pRequest.CphoneNo, escStr), escStr)
	// 시작일
	if len(pRequest.MmbNtryStrdt) > 0 {
		// 시작일만 있고 종료일이 없는 경우 종료일을 오늘날짜로 설정
		if len(pRequest.MmbNtryEnddt) < 1 {
			// DB 시간 조회
			srvrTime, _ = utility.GetSrvrTime(db)
			pRequest.MmbNtryEnddt = srvrTime.Format(bcncommon.TimeFormatDay)
		}
		subQ = subQ.Where(`date_format(if(strcmp(?, ?) = 0, inactdt, if(strcmp(?, ?) = 0, wtddt, ntrydt)), '%Y-%m-%d') >= ?
										and date_format(if(strcmp(?, ?) = 0, inactdt, if(strcmp(?, ?) = 0, wtddt, ntrydt)), '%Y-%m-%d') <= ?`,
			pRequest.MmbDtSrchDvCd, bcnmafiamngmem.MmbDtSrchDvInactdt,
			pRequest.MmbDtSrchDvCd, bcnmafiamngmem.MmbDtSrchDvWtddt,
			pRequest.MmbNtryStrdt,
			pRequest.MmbDtSrchDvCd, bcnmafiamngmem.MmbDtSrchDvInactdt,
			pRequest.MmbDtSrchDvCd, bcnmafiamngmem.MmbDtSrchDvWtddt,
			pRequest.MmbNtryEnddt)
	}

	// 회원 목록 조회
	crdValid = db.
		Select(`mmb_info.mmb_no 					MmbNo,
					mmb_info.nick 						MmbNick,
					ccist.com_cd_nm 					MmbStNm,
					ccigrd.com_cd_nm 					MmbGrdNm,
					date_format(mmb_info.ntrydt, ?) 	Ntrydt,
					date_format(mmb_info.wtddt, ?) 		Wtddt,
					date_format(mmb_info.inactdt, ?) 	Inactdt
					`, bcnmafiamngmem.DateSpecifiersYMDHIS, bcnmafiamngmem.DateSpecifiersYMDHIS, bcnmafiamngmem.DateSpecifiersYMDHIS).
		Table(`(?) mmb_info`, subQ).
		Joins(`inner join com_cd_info ccist
                    on ccist.com_cd = mmb_info.mmb_st_cd`).
		Joins(`inner join com_cd_info ccigrd
                    on ccigrd.com_cd = mmb_info.mmb_grd_cd`)
	// 지갑주소 검색
	wltAddr = pRequest.WltAddr
	if len(wltAddr) > 0 {
		// 검색하려는 지갑주소가 0x 로 시작하면 0x 를 제거하여 검색 - DB에는 제거된 상태로 저장되기 때문
		if strings.Compare(wltAddr[:2], bcnmafiamngmem.TrnsIdPrefix) == 0 {
			wltAddr = wltAddr[2:]
		}
		crdValid = crdValid.Joins(`inner join (select distinct wlt_addr, mmb_reg_id from mmb_wlt where wlt_addr like ? escape ?) mw
													on mw.mmb_reg_id = mmb_info.mmb_reg_id`, utility.GetLikeSearchSrchw(wltAddr, bcnmafiamngmem.EscStr), bcnmafiamngmem.EscStr)
	}
	// 회원 상태값이 없는 경우 모든 상태의 회원 조회
	if len(pRequest.MmbStCd) > 0 {
		// 회원상태코드 목록을 공통코드에서 모두 조회
		testDB = db.Select(`cci.com_cd`).
			Table(`(select * from com_cd_grp where com_cd_grp_id = ?) ccg`, bcnmafiamngmem.CdGrpMmbSt).
			Joins(`inner join com_cd_info cci on cci.com_cd_grp_id = ccg.com_cd_grp_id`).
			Find(&stCds)
		err = testDB.Error
		if err != nil {
			enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntListInq --> Scan(&stCds)", bcnmafiamngcommon.ME000301006, bcnmafiamngcommon.ME000301006Caus, bcnmafiamngcommon.ME000301006Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if testDB.RowsAffected < 1 {
			enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntListInq --> Scan(&stCds)", bcnmafiamngcommon.ME000301007, bcnmafiamngcommon.ME000301007Caus, bcnmafiamngcommon.ME000301007Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		}
		testDB = nil

		// 회원상태코드 유효성 검사
		if !utility.ContainsStringInSlice(stCds, pRequest.MmbStCd) {
			enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntListInq --> ContainsStringInSlice", bcnmafiamngcommon.ME000301008, bcnmafiamngcommon.ME000301008Caus, bcnmafiamngcommon.ME000301008Msg, errors.New("pRequest.MmbStCd : "+pRequest.MmbStCd))
			return reply, false, enc.Code(), enc.Msg()
		}

		crdValid = crdValid.Where(`mmb_st_cd = ?`, pRequest.MmbStCd)
	}
	crdValid = crdValid.Where(`if(? = '' or ? is null, 1=1, mmb_no = ?)`, pRequest.MmbNo, pRequest.MmbNo, pRequest.MmbNo)
	order := fmt.Sprintf("case '%s' when '%s' then ntrydt when '%s' then wtddt when '%s' then inactdt end desc",
		pRequest.MmbDtSrchDvCd, bcnmafiamngmem.MmbDtSrchDvNtrydt, bcnmafiamngmem.MmbDtSrchDvWtddt, bcnmafiamngmem.MmbDtSrchDvInactdt,
	)
	crdValid = crdValid.Order(order)

	err, sp = sp.SimplyPagination(crdValid, pRequest.PageNo, pRequest.Pagerecnum, &mmbList)
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntListInq --> utility.SimplyPaginationDefault()", bcnmafiamngcommon.ME000301001, bcnmafiamngcommon.ME000301001Caus, bcnmafiamngcommon.ME000301001Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.MmbList = mmbList
	reply.PageInfo = sp

	if len(reply.MmbList) < 1 || reply.MmbList == nil {
		reply.MmbList = make([]bmlmafiamngmem.MmbListForMmbMgntListInq, 0)
	}

	return reply, true, "", ""
}

// MmbMgntListExlDnld : W-MNG-MEM-01-002	회원 관리 목록 엑셀 다운로드
// @Summary :
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiamngmem.MmbMgntListExlDnldReq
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

		stCds   []string
		wltAddr string

		srvrTime time.Time

		crdValid, subQ *gorm.DB
		testDB         *gorm.DB

		enc *utility.ErrNCode
		err error

		escStr = bcnmafiamngmem.EscStr
	)

	// 검색어가 없는 경우 escape 되지 않도록 escape 문자열 제거
	if len(pRequest.Nick) < 1 {
		escStr = ""
	}

	subQ = db.Model(&mmbInfo).
		Where(`if(? = '' or ? is null, 1=1, nick like ? escape ?)`, pRequest.Nick, pRequest.Nick, utility.GetLikeSearchSrchw(pRequest.Nick, escStr), escStr).
		Where(`if(? = '' or ? is null, 1=1, eml like ? escape ?)`, pRequest.Eml, pRequest.Eml, utility.GetLikeSearchSrchw(pRequest.Eml, escStr), escStr).
		Where(`if(? = '' or ? is null, 1=1, cphone_no like ? escape ?)`, pRequest.CphoneNo, pRequest.CphoneNo, utility.GetLikeSearchSrchw(pRequest.CphoneNo, escStr), escStr)
	// 시작일
	if len(pRequest.MmbNtryStrdt) > 0 {
		// 시작일만 있고 종료일이 없는 경우 종료일을 오늘날짜로 설정
		if len(pRequest.MmbNtryEnddt) < 1 {
			// DB 시간 조회
			srvrTime, _ = utility.GetSrvrTime(db)
			pRequest.MmbNtryEnddt = srvrTime.Format(bcncommon.TimeFormatDay)
		}
		subQ = subQ.Where(`date_format(if(strcmp(?, ?) = 0, inactdt, if(strcmp(?, ?) = 0, wtddt, ntrydt)), '%Y-%m-%d') >= ?
										and date_format(if(strcmp(?, ?) = 0, inactdt, if(strcmp(?, ?) = 0, wtddt, ntrydt)), '%Y-%m-%d') <= ?`,
			pRequest.MmbDtSrchDvCd, bcnmafiamngmem.MmbDtSrchDvInactdt,
			pRequest.MmbDtSrchDvCd, bcnmafiamngmem.MmbDtSrchDvWtddt,
			pRequest.MmbNtryStrdt,
			pRequest.MmbDtSrchDvCd, bcnmafiamngmem.MmbDtSrchDvInactdt,
			pRequest.MmbDtSrchDvCd, bcnmafiamngmem.MmbDtSrchDvWtddt,
			pRequest.MmbNtryEnddt)
	}

	// 회원 목록 조회
	crdValid = db.
		Select(`mmb_info.mmb_no 					MmbNo,
					mmb_info.nick 						MmbNick,
					ccist.com_cd_nm 					MmbStNm,
					ccigrd.com_cd_nm 					MmbGrdNm,
					date_format(mmb_info.ntrydt, ?) 	Ntrydt,
					date_format(mmb_info.wtddt, ?) 		Wtddt,
					date_format(mmb_info.inactdt, ?) 	Inactdt
					`, bcnmafiamngmem.DateSpecifiersYMDHIS, bcnmafiamngmem.DateSpecifiersYMDHIS, bcnmafiamngmem.DateSpecifiersYMDHIS).
		Table(`(?) mmb_info`, subQ).
		Joins(`inner join com_cd_info ccist
                    on ccist.com_cd = mmb_info.mmb_st_cd`).
		Joins(`inner join com_cd_info ccigrd
                    on ccigrd.com_cd = mmb_info.mmb_grd_cd`)
	// 지갑주소 검색
	wltAddr = pRequest.WltAddr
	if len(wltAddr) > 0 {
		// 검색하려는 지갑주소가 0x 로 시작하면 0x 를 제거하여 검색 - DB에는 제거된 상태로 저장되기 때문
		if strings.Compare(wltAddr[:2], bcnmafiamngmem.TrnsIdPrefix) == 0 {
			wltAddr = wltAddr[2:]
		}
		crdValid = crdValid.Joins(`inner join (select distinct wlt_addr, mmb_reg_id from mmb_wlt where wlt_addr like ? escape ?) mw
													on mw.mmb_reg_id = mmb_info.mmb_reg_id`, utility.GetLikeSearchSrchw(wltAddr, bcnmafiamngmem.EscStr), bcnmafiamngmem.EscStr)
	}
	// 회원 상태값이 없는 경우 모든 상태의 회원 조회
	if len(pRequest.MmbStCd) > 0 {
		// 회원상태코드 목록을 공통코드에서 모두 조회
		testDB = db.Select(`cci.com_cd`).
			Table(`(select * from com_cd_grp where com_cd_grp_id = ?) ccg`, bcnmafiamngmem.CdGrpMmbSt).
			Joins(`inner join com_cd_info cci on cci.com_cd_grp_id = ccg.com_cd_grp_id`).
			Find(&stCds)
		err = testDB.Error
		if err != nil {
			enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntListInq --> Scan(&stCds)", bcnmafiamngcommon.ME000301006, bcnmafiamngcommon.ME000301006Caus, bcnmafiamngcommon.ME000301006Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if testDB.RowsAffected < 1 {
			enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntListInq --> Scan(&stCds)", bcnmafiamngcommon.ME000301007, bcnmafiamngcommon.ME000301007Caus, bcnmafiamngcommon.ME000301007Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		}
		testDB = nil

		// 회원상태코드 유효성 검사
		if !utility.ContainsStringInSlice(stCds, pRequest.MmbStCd) {
			enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntListInq --> ContainsStringInSlice", bcnmafiamngcommon.ME000301008, bcnmafiamngcommon.ME000301008Caus, bcnmafiamngcommon.ME000301008Msg, errors.New("pRequest.MmbStCd : "+pRequest.MmbStCd))
			return reply, false, enc.Code(), enc.Msg()
		}

		crdValid = crdValid.Where(`mmb_st_cd = ?`, pRequest.MmbStCd)
	}
	crdValid = crdValid.Where(`if(? = '' or ? is null, 1=1, mmb_no = ?)`, pRequest.MmbNo, pRequest.MmbNo, pRequest.MmbNo)
	order := fmt.Sprintf("case '%s' when '%s' then ntrydt when '%s' then wtddt when '%s' then inactdt end desc",
		pRequest.MmbDtSrchDvCd, bcnmafiamngmem.MmbDtSrchDvNtrydt, bcnmafiamngmem.MmbDtSrchDvWtddt, bcnmafiamngmem.MmbDtSrchDvInactdt,
	)
	crdValid = crdValid.Order(order)

	crdValid = crdValid.Scan(&mmbList)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntListExlDnld --> Scan(&mmbList)", bcnmafiamngcommon.ME000301001, bcnmafiamngcommon.ME000301001Caus, bcnmafiamngcommon.ME000301001Msg, err)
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
				err = xlsxFile.SetCellValue("member list", columnPrefix[j]+strconv.Itoa(1), xlsxColNm[j])
				if err != nil {
					enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntListExlDnld --> xlsxFile.SetCellValue", bcnmafiamngcommon.ME000301039, bcnmafiamngcommon.ME000301039Caus, bcnmafiamngcommon.ME000301039Msg, err)
					return reply, false, enc.Code(), enc.Msg()
				}
			}
			err = xlsxFile.SetCellValue("member list", columnPrefix[j]+strconv.Itoa(i+2), v.Field(j).Interface())
			if err != nil {
				enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntListExlDnld --> xlsxFile.SetCellValue", bcnmafiamngcommon.ME000301039, bcnmafiamngcommon.ME000301039Caus, bcnmafiamngcommon.ME000301039Msg, err)
				return reply, false, enc.Code(), enc.Msg()
			}
		}
	}
	xlsxFile.SetActiveSheet(index)
	xlsxFileName = xlsxFileNamePrefix + mmbStCdNm[pRequest.MmbStCd] + nfp.ParenOpen + pRequest.MmbNtryStrdt + nfp.Dash + pRequest.MmbNtryEnddt + nfp.ParenClose + nfp.Underscore + time.Now().Format(bcncommon.TimeFormatHHMMSECNOH) + utility.MakeStrRandom(5) + xlsxFileNameSuffix
	// Save spredsheet by the given path
	if err = xlsxFile.SaveAs(xlsxFileName); err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntListExlDnld --> xlsxFile.SaveAs", bcnmafiamngcommon.ME000301039, bcnmafiamngcommon.ME000301039Caus, bcnmafiamngcommon.ME000301039Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	defer func() {
		// 업로드 성공여부와 관계없이 로컬 파일 삭제. 실패하더라도 파일은 삭제
		err = os.Remove(xlsxFileName)
		if err != nil {
			enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntListExlDnld --> os.Remove", bcncommon.E000100011, bcncommon.E000100011Caus, bcncommon.E000100011Msg, err)
		}
	}()

	// 로컬파일을 버킷에 업로드
	reply.DnldUrl, enc = utility.AwsS3UploadLocalFile(pAdmnInfo, xlsxFileName, bcnmafiacommon.MafiaBucketExFile, "")
	if enc != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntListExlDnld --> utility.UploadLocalFileIntoS3", bcncommon.E000100010, bcncommon.E000100010Caus, bcncommon.E000100010Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	return reply, true, "", ""
}

// MmbMgntMmbDtlsInfoInq : W-MNG-MEM-01-003	회원 관리 회원 상세 정보 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiamngmem.MmbMgntListInqReq
// @Return bmlmafiamngmem.MmbMgntMmbDtlsInfoInqReply, bool, string, string
func MmbMgntMmbDtlsInfoInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntMmbDtlsInfoInqReq) (bmlmafiamngmem.MmbMgntMmbDtlsInfoInqReply, bool, string, string) {
	var (
		reply              bmlmafiamngmem.MmbMgntMmbDtlsInfoInqReply
		mmbInfoNCncrnNSocs []bmlmafiamngmem.MmbInfoNCncrnNSocForMmbMgntMmbDtlsInfoInq
		mmbMafCrds         []bmlmafiamngmem.MmbUninCrdListForMmbMgntMmbDtlsInfoInq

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
					, mi.eml 										MmbEml
					, mi.cphone_no 									MmbCphoneNo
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
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntMmbDtlsInfoInq --> Scan(&mmbInfoNCncrnNSocs)", bcnmafiamngcommon.ME000301001, bcnmafiamngcommon.ME000301001Caus, bcnmafiamngcommon.ME000301001Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil
	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MmbMgntMmbDtlsInfoInq --> Scan(&mmbInfoNCncrnNSocs)", mmbInfoNCncrnNSocs)

	if len(mmbInfoNCncrnNSocs) > 0 {
		for _, v := range mmbInfoNCncrnNSocs {
			if v.CnCrnSeq == 1 {
				reply.MmbNo = v.MmbNo
				reply.MmbNick = v.MmbNick
				reply.MmbStCd = v.MmbStCd
				reply.MmbStNm = v.MmbStNm
				reply.MmbGrdCd = v.MmbGrdCd
				reply.MmbGrdNm = v.MmbGrdNm
				reply.MmbEml = v.MmbEml
				reply.MmbCphoneNo = v.MmbCphoneNo
				reply.Ntrydt = v.Ntrydt
				reply.Wtddt = v.Wtddt
				reply.Inactdt = v.Inactdt
				// 하나의 계정은 하나의 소셜계정만 가질 수 있음. 이메일로 검색한다면 이야기가 달라질 수도 있음. 하지만, 동일 이메일이 과연 한사람인지는 다시 생각해봐야할 문제. 실수 또는 고의로 동일 이메일로 만들 수도 있기 때문. 충분히 가능한 이야기.
				reply.MmbSocCertList = append(reply.MmbSocCertList, bmlmafiamngmem.MmbSocCertListForMmbMgntMmbDtlsInfoInq{MmbSocCertNm: v.MmbSocCertNm})
			}
			reply.MmbCncrnSphrList = append(reply.MmbCncrnSphrList, bmlmafiamngmem.MmbCncrnSphrListForMmbMgntMmbDtlsInfoInq{MmbCncrnSphrNm: v.MmbCncrnSphrNm})
		}

		// 회원의 마피아 카드 목록 조회
		crdValid = db.Select(`nc.nft_crd_no 										UninCrdNo
								, nc.nft_crd_dv_cd
								, ccidv.com_cd_nm 									UninCrdDvNm
								, nc.nft_crd_grd_cd
								, ccigrd.com_cd_nm 									UninCrdGrdNm
								, nc.nft_crd_aflt_cd
								, cciaflt.com_cd_nm 									UninCrdAfltNm
								, nc.nft_crd_nm 									UninCrdNm
								, nc.nft_crd_st_cd
								, ccist.com_cd_nm 									UninCrdStNm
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
			enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntMmbDtlsInfoInq --> Scan(&mmbMafCrds)", bcnmafiamngcommon.ME000301003, bcnmafiamngcommon.ME000301003Caus, bcnmafiamngcommon.ME000301003Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		crdValid = nil
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MmbMgntMmbDtlsInfoInq --> Scan(&mmbMafCrds)", mmbMafCrds)

		reply.MmbUninCrdList = mmbMafCrds
	}

	if len(reply.MmbCncrnSphrList) < 1 || reply.MmbCncrnSphrList == nil {
		reply.MmbCncrnSphrList = make([]bmlmafiamngmem.MmbCncrnSphrListForMmbMgntMmbDtlsInfoInq, 0)
	}

	if len(reply.MmbUninCrdList) < 1 || reply.MmbUninCrdList == nil {
		reply.MmbUninCrdList = make([]bmlmafiamngmem.MmbUninCrdListForMmbMgntMmbDtlsInfoInq, 0)
	}

	return reply, true, "", ""
}

// MmbMgntMmbInfoSave : W-MNG-MEM-01-004	회원 관리 회원 정보 저장
// @Summary :
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiamngmem.MmbMgntMmbInfoSaveReq
// @Return bmlmafiamngmem.MmbMgntMmbInfoSaveReply, bool, string, string
func MmbMgntMmbInfoSave(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntMmbInfoSaveReq) (bmlmafiamngmem.MmbMgntMmbInfoSaveReply, bool, string, string) {
	var (
		reply bmlmafiamngmem.MmbMgntMmbInfoSaveReply

		mmbInfo   dbmlmafiamem.MmbInfo
		dupMmbCnt int64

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
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntMmbInfoSave --> Scan(&stCds)", bcnmafiamngcommon.ME000301006, bcnmafiamngcommon.ME000301006Caus, bcnmafiamngcommon.ME000301006Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntMmbInfoSave --> Scan(&stCds)", bcnmafiamngcommon.ME000301007, bcnmafiamngcommon.ME000301007Caus, bcnmafiamngcommon.ME000301007Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 회원상태코드 유효성 검사
	if !utility.ContainsStringInSlice(stCds, pRequest.MmbStCd) {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntMmbInfoSave --> ContainsStringInSlice", bcnmafiamngcommon.ME000301008, bcnmafiamngcommon.ME000301008Caus, bcnmafiamngcommon.ME000301008Msg, errors.New("pRequest.MmbStCd : "+pRequest.MmbStCd))
		return reply, false, enc.Code(), enc.Msg()
	}

	// 회원정보 조회
	crdValid = db.Where(`mmb_no = ?`, pRequest.MmbNo).Limit(1).Find(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntMmbInfoSave --> Find(&mmbInfo)", bcnmafiamngcommon.ME000301001, bcnmafiamngcommon.ME000301001Caus, bcnmafiamngcommon.ME000301001Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntMmbInfoSave --> Find(&mmbInfo)", bcnmafiamngcommon.ME000301002, bcnmafiamngcommon.ME000301002Caus, bcnmafiamngcommon.ME000301002Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 상태코드가 동일하면 업데이트 수행하지 않음
	if strings.Compare(mmbInfo.MmbStCd, pRequest.MmbStCd) == 0 {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntMmbDtlsInfoInq --> Scan(&mmbMafCrds)", bcnmafiamngcommon.ME000301999, bcnmafiamngcommon.ME000301999Caus, bcnmafiamngcommon.ME000301999Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 상태변경규칙에 따른 오류
	if !utility.ContainsStringInSlice(stChgRul[mmbInfo.MmbStCd], pRequest.MmbStCd) {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntMmbDtlsInfoInq --> Scan(&mmbMafCrds)", bcnmafiamngcommon.ME000301043, bcnmafiamngcommon.ME000301043Caus, bcnmafiamngcommon.ME000301043Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 변경할 상태가 탈퇴 이외의 상태로 변경하려면
	// 해당 소셜키로 활동중인 계정을 검색해서 오류처리 해야 함.
	// 만약 하나의 소셜키로 여러 계정이 활동할 수 없기 때문
	crdValid = db.Table(`(select * from mmb_soc_gear_info where mmb_reg_id = ?) msgi`, mmbInfo.MmbRegId).
		// 소셜키가 동일한 것 조회
		Joins(`inner join mmb_soc_gear_info dupmsgi on dupmsgi.soc_gear_ky = msgi.soc_gear_ky and dupmsgi.mmb_reg_id <> ?`, mmbInfo.MmbRegId).
		Joins(`inner join (select * from mmb_info where mmb_st_cd <> ?) mi on mi.mmb_reg_id = dupmsgi.mmb_reg_id`, bcnmafiamngmem.Memberstatewithddt)
	err = crdValid.Count(&dupMmbCnt).Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntMmbInfoSave --> Find(&dupMmbRegIds)", bcnmafiamngcommon.ME000301041, bcnmafiamngcommon.ME000301041Caus, bcnmafiamngcommon.ME000301041Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	// 조회하는 계정 외에 이 계정이 사용하는 소셜키로 활동중인 계정이 존재한다면 상태를 변경할 수 없음
	if dupMmbCnt > 0 {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntMmbInfoSave --> Find(&dupMmbRegIds)", bcnmafiamngcommon.ME000301042, bcnmafiamngcommon.ME000301042Caus, bcnmafiamngcommon.ME000301042Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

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
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntMmbDtlsInfoInq --> Updates(&mmbInfo)", bcnmafiamngcommon.ME000301004, bcnmafiamngcommon.ME000301004Caus, bcnmafiamngcommon.ME000301004Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntMmbDtlsInfoInq --> Updates(&mmbInfo)", bcnmafiamngcommon.ME000301005, bcnmafiamngcommon.ME000301005Caus, bcnmafiamngcommon.ME000301005Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	return reply, true, "", ""
}

// MmbMgntMafCrdListInq : W-MNG-MEM-02-001	회원 관리 유니온  카드 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiamngmem.MmbMgntUninCrdListInqReq
// @Return bmlmafiamngmem.MmbMgntUninMafCrdListInqReply, bool, string, string
func MmbMgntMafCrdListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntUninCrdListInqReq) (bmlmafiamngmem.MmbMgntUninMafCrdListInqReply, bool, string, string) {
	var (
		reply bmlmafiamngmem.MmbMgntUninMafCrdListInqReply

		mmbMafCrdList []bmlmafiamngmem.MmbUninCrdListForMmbMgntUninMafCrdListInq

		mmbInfo dbmlmafiamem.MmbInfo

		enc      *utility.ErrNCode
		crdValid *gorm.DB
		err      error
	)

	// 회원정보 조회
	crdValid = db.Where(`mmb_no = ?`, pRequest.MmbNo).Limit(1).Find(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntMafCrdListInq --> Find(&mmbInfo)", bcnmafiamngcommon.ME000301001, bcnmafiamngcommon.ME000301001Caus, bcnmafiamngcommon.ME000301001Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntMafCrdListInq --> Find(&mmbInfo)", bcnmafiamngcommon.ME000301002, bcnmafiamngcommon.ME000301002Caus, bcnmafiamngcommon.ME000301002Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 회원의 마피아 카드 목록 조회
	crdValid = db.Select(`nc.nft_crd_no    		UninCrdNo
								, nc.nft_crd_dv_cd
								, ccidv.com_cd_nm   	UninCrdDvNm
								, nc.nft_crd_grd_cd
								, ccigrd.com_cd_nm  	UninCrdGrdNm
								, nc.nft_crd_aflt_cd
								, cciaflt.com_cd_nm 	UninCrdAfltNm
								, nc.nft_crd_nm     	UninCrdNm
								, nc.nft_crd_st_cd
								, ccist.com_cd_nm   	UninCrdStNm
								, nc.utlty_crd_mont_yn
								, cciutyn.com_cd_nm 	UtltyCrdMontYnNm
								, nc.blkchn_dv_cd
								, ccibcn.com_cd_nm  	BlkchnNm
								, if(nc.trsn_id is not null && nc.trsn_id != '', concat(?, nc.trsn_id, ?), null)	BlkchnInfoLnkUrl
								`, GetKlytnExplrLinkDomain(), bcnmafiamngmem.BlkchnExplrKltnMnPathSuffix).
		Table(`(select * from mmb_info where mmb_reg_id = ?) mi`, mmbInfo.MmbRegId).
		// 유니온 카드만 조회
		Joins(`inner join (select * from nft_crd where cur_ownr_mmb_reg_id = ? and nft_crd_dv_cd = ?) nc
					on nc.cur_ownr_mmb_reg_id = mi.mmb_reg_id`, mmbInfo.MmbRegId, bcnmafiamngmem.NftCrdGrdUno).
		Joins(`left join com_cd_info ccidv on ccidv.com_cd = nc.nft_crd_dv_cd`).
		Joins(`left join com_cd_info ccigrd on ccigrd.com_cd = nc.nft_crd_grd_cd`).
		Joins(`left join com_cd_info cciaflt on cciaflt.com_cd = nc.nft_crd_aflt_cd`).
		Joins(`left join com_cd_info ccist on ccist.com_cd = nc.nft_crd_st_cd`).
		Joins(`left join com_cd_info cciutyn on cciutyn.com_cd = nc.utlty_crd_mont_yn`).
		Joins(`left join com_cd_info ccibcn on ccibcn.com_cd = nc.blkchn_dv_cd`).
		Scan(&mmbMafCrdList)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntMafCrdListInq --> Scan(&mmbMafCrdList)", bcnmafiamngcommon.ME000301003, bcnmafiamngcommon.ME000301003Caus, bcnmafiamngcommon.ME000301003Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil
	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MmbMgntMafCrdListInq --> Scan(&mmbMafCrdList)", mmbMafCrdList)

	reply.MmbUninCrdList = mmbMafCrdList

	if len(reply.MmbUninCrdList) < 1 || reply.MmbUninCrdList == nil {
		reply.MmbUninCrdList = make([]bmlmafiamngmem.MmbUninCrdListForMmbMgntUninMafCrdListInq, 0)
	}

	return reply, true, "", ""
}

// MmbMgntMafCrdTrscListInq : W-MNG-MEM-02-002	회원 관리 유니온 카드 거래 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiamngmem.MmbMgntUninCrdTrscListInqReq
// @Return bmlmafiamngmem.MmbMgntUninMafCrdTrscListInqReply, bool, string, string
func MmbMgntMafCrdTrscListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntUninCrdTrscListInqReq) (bmlmafiamngmem.MmbMgntUninMafCrdTrscListInqReply, bool, string, string) {
	var (
		reply bmlmafiamngmem.MmbMgntUninMafCrdTrscListInqReply

		mmbMafCrdTrscList []bmlmafiamngmem.MmbMafCrdTrscListForMmbMgntUninMafCrdTrscListInq

		mmbInfo dbmlmafiamem.MmbInfo
		nftCrd  dbmlmafianft.NftCrd

		sp             *page.SimplyPageInfo
		enc            *utility.ErrNCode
		crdValid, subQ *gorm.DB
		err            error

		srvrTime time.Time
	)

	// 회원정보 조회
	crdValid = db.Where(`mmb_no = ?`, pRequest.MmbNo).Limit(1).Find(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntMafCrdTrscListInq --> Find(&mmbInfo)", bcnmafiamngcommon.ME000301001, bcnmafiamngcommon.ME000301001Caus, bcnmafiamngcommon.ME000301001Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntMafCrdTrscListInq --> Find(&mmbInfo)", bcnmafiamngcommon.ME000301002, bcnmafiamngcommon.ME000301002Caus, bcnmafiamngcommon.ME000301002Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 카드가 회원 소유인지 확인
	crdValid = db.Where(`cur_ownr_mmb_reg_id = ?`, mmbInfo.MmbRegId).
		Where(`nft_crd_no = ?`, pRequest.NftCrdNo).
		Where(`nft_crd_dv_cd = ?`, bcnmafiamngmem.NftCrdGrdUno).
		Limit(1).Find(&nftCrd)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntMafCrdTrscListInq --> Find(&nftCrd)", bcnmafiamngcommon.ME000301009, bcnmafiamngcommon.ME000301009Caus, bcnmafiamngcommon.ME000301009Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		crdValid = nil
		// 유효한 카드인지 확인
		crdValid = db.Where(`nft_crd_no = ?`, pRequest.NftCrdNo).
			Where(`nft_crd_dv_cd = ?`, bcnmafiamngmem.NftCrdGrdUno).
			Limit(1).Find(&nftCrd)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntMafCrdTrscListInq --> Find(&nftCrd)", bcnmafiamngcommon.ME000301009, bcnmafiamngcommon.ME000301009Caus, bcnmafiamngcommon.ME000301009Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntMafCrdTrscListInq --> Find(&nftCrd)", bcnmafiamngcommon.ME000301010, bcnmafiamngcommon.ME000301010Caus, bcnmafiamngcommon.ME000301010Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		}
		// 해당 회원의 소유가 아님
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntMafCrdTrscListInq --> Find(&nftCrd)", bcnmafiamngcommon.ME000301011, bcnmafiamngcommon.ME000301011Caus, bcnmafiamngcommon.ME000301011Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	subQ = db.Model(&nftCrd)

	// 시작일
	if len(pRequest.CrdTrscStrdt) > 0 {
		// 시작일만 있고 종료일이 없는 경우 종료일을 오늘날짜로 설정
		if len(pRequest.CrdTrscEnddt) < 1 {
			// DB 시간 조회
			srvrTime, _ = utility.GetSrvrTime(db)
			pRequest.CrdTrscEnddt = srvrTime.Format(bcncommon.TimeFormatDay)
		}
		subQ = subQ.Where(`date_format(trddy, '%Y-%m-%d') >= ?
								and date_format(trddy, '%Y-%m-%d') <= ?`,
			pRequest.CrdTrscStrdt, pRequest.CrdTrscEnddt)
	}

	// 거래내역 조회
	crdValid = db.Select(`ncti.trddy 				Trddy
								, ncti.nft_trsc_st_cd
								, ccist.com_cd_nm 			TrscStNm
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
		Joins(`inner join (?) nc
					on nc.cur_ownr_mmb_reg_id = mi.mmb_reg_id`, subQ).
		Joins(`inner join nft_crd_trsc_info ncti on ncti.nft_crd_reg_id = nc.nft_crd_reg_id`).
		Joins(`inner join com_cd_info ccigrd on ccigrd.com_cd = nc.nft_crd_grd_cd`).
		Joins(`inner join com_cd_info ccist on ccist.com_cd = ncti.nft_trsc_st_cd`).
		Joins(`left join mmb_info mit on mit.mmb_reg_id = ncti.tnsf_mmb_reg_id`).
		Joins(`left join mmb_info miu on miu.mmb_reg_id = ncti.udtk_mmb_reg_id`)

	err, sp = sp.SimplyPagination(crdValid, pRequest.PageNo, pRequest.Pagerecnum, &mmbMafCrdTrscList)
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntMafCrdTrscListInq --> Scan(&mmbMafCrdTrscList)", bcnmafiamngcommon.ME000301014, bcnmafiamngcommon.ME000301014Caus, bcnmafiamngcommon.ME000301014Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.MmbUninCrdTrscList = mmbMafCrdTrscList
	reply.PageInfo = sp

	if len(reply.MmbUninCrdTrscList) < 1 || reply.MmbUninCrdTrscList == nil {
		reply.MmbUninCrdTrscList = make([]bmlmafiamngmem.MmbMafCrdTrscListForMmbMgntUninMafCrdTrscListInq, 0)
	}

	return reply, true, "", ""
}

// MmbMgntCrdGftTrscListInq : W-MNG-MEM-02-003	회원 관리 유니온 카드 선물 거래 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiamngmem.MmbUninCrdGftTrscListInqReq
// @Return bmlmafiamngmem.MmbUninCrdGftTrscListInqReply, bool, string, string
func MmbMgntCrdGftTrscListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbUninCrdGftTrscListInqReq) (bmlmafiamngmem.MmbUninCrdGftTrscListInqReply, bool, string, string) {
	var (
		reply                bmlmafiamngmem.MmbUninCrdGftTrscListInqReply
		mmbMafCrdGftTrscList []bmlmafiamngmem.MmbMafCrdGftTrscListForMmbUninCrdGftTrscListInq

		mmbInfo           dbmlmafiamem.MmbInfo
		nftCrd            dbmlmafianft.NftCrd
		nftCrdGftTrscInfo dbmlmafianft.NftCrdGftTrscInfo

		srvrTime time.Time

		sp       *page.SimplyPageInfo
		enc      *utility.ErrNCode
		crdValid *gorm.DB
		subQry   *gorm.DB
		err      error
	)

	// 회원정보 조회
	crdValid = db.Where(`mmb_no = ?`, pRequest.MmbNo).Limit(1).Find(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntCrdGftTrscListInq --> Find(&mmbInfo)", bcnmafiamngcommon.ME000301001, bcnmafiamngcommon.ME000301001Caus, bcnmafiamngcommon.ME000301001Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntCrdGftTrscListInq --> Find(&mmbInfo)", bcnmafiamngcommon.ME000301002, bcnmafiamngcommon.ME000301002Caus, bcnmafiamngcommon.ME000301002Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 카드가 회원 소유인지 확인
	crdValid = db.Where(`cur_ownr_mmb_reg_id = ?`, mmbInfo.MmbRegId).Where(`nft_crd_no = ?`, pRequest.NftCrdNo).Limit(1).Find(&nftCrd)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntCrdGftTrscListInq --> Find(&nftCrd)", bcnmafiamngcommon.ME000301009, bcnmafiamngcommon.ME000301009Caus, bcnmafiamngcommon.ME000301009Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		crdValid = nil
		// 유효한 카드인지 확인
		crdValid = db.Where(`nft_crd_no = ?`, pRequest.NftCrdNo).Limit(1).Find(&nftCrd)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntCrdGftTrscListInq --> Find(&nftCrd)", bcnmafiamngcommon.ME000301009, bcnmafiamngcommon.ME000301009Caus, bcnmafiamngcommon.ME000301009Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntCrdGftTrscListInq --> Find(&nftCrd)", bcnmafiamngcommon.ME000301010, bcnmafiamngcommon.ME000301010Caus, bcnmafiamngcommon.ME000301010Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		}
		// 해당 회원의 소유가 아님
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntCrdGftTrscListInq --> Find(&nftCrd)", bcnmafiamngcommon.ME000301011, bcnmafiamngcommon.ME000301011Caus, bcnmafiamngcommon.ME000301011Msg, nil)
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
		subQry = subQry.Where(`date_format(gft_trddy, '%Y-%m-%d') >= ? and date_format(gft_trddy, '%Y-%m-%d') <= ?
										`, pRequest.GftTrscStrdt, pRequest.GftTrscEnddt)
	}

	// 선물 거래내역 조회
	crdValid = db.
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
		Order(`ncgti.gft_trddy desc`)

	err, sp = sp.SimplyPagination(crdValid, pRequest.PageNo, pRequest.Pagerecnum, &mmbMafCrdGftTrscList)
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntCrdGftTrscListInq --> Scan(&mmbMafCrdGftTrscList)", bcnmafiamngcommon.ME000301015, bcnmafiamngcommon.ME000301015Caus, bcnmafiamngcommon.ME000301015Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.MmbUninCrdGftTrscList = mmbMafCrdGftTrscList
	reply.PageInfo = sp

	if len(reply.MmbUninCrdGftTrscList) < 1 || reply.MmbUninCrdGftTrscList == nil {
		reply.MmbUninCrdGftTrscList = make([]bmlmafiamngmem.MmbMafCrdGftTrscListForMmbUninCrdGftTrscListInq, 0)
	}

	return reply, true, "", ""
}

// MmbMgntCrdStkHistListInq : W-MNG-MEM-02-004	회원 관리 유니온 카드 스테이킹 이력 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiamngmem.MmbUninCrdStkHistListInqReq
// @Return bmlmafiamngmem.MmbUninCrdStkHistListInqReply, bool, string, string
func MmbMgntCrdStkHistListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbUninCrdStkHistListInqReq) (bmlmafiamngmem.MmbUninCrdStkHistListInqReply, bool, string, string) {
	var (
		reply                bmlmafiamngmem.MmbUninCrdStkHistListInqReply
		mmbMafCrdStkHistList []bmlmafiamngmem.MmbMafCrdStkHistListForMmbUninCrdStkHistListInq

		mmbInfo          dbmlmafiamem.MmbInfo
		nftCrd           dbmlmafianft.NftCrd
		mmbNftCrdStkHist dbmlmafiastk.MmbNftCrdStkHist

		stCds    []string
		srvrTime time.Time

		sp       *page.SimplyPageInfo
		enc      *utility.ErrNCode
		crdValid *gorm.DB
		subQry   *gorm.DB
		err      error
	)

	// 회원정보 조회
	crdValid = db.Where(`mmb_no = ?`, pRequest.MmbNo).Limit(1).Find(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntCrdStkHistListInq --> Find(&mmbInfo)", bcnmafiamngcommon.ME000301001, bcnmafiamngcommon.ME000301001Caus, bcnmafiamngcommon.ME000301001Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntCrdStkHistListInq --> Find(&mmbInfo)", bcnmafiamngcommon.ME000301002, bcnmafiamngcommon.ME000301002Caus, bcnmafiamngcommon.ME000301002Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 카드가 회원 소유인지 확인
	crdValid = db.Where(`cur_ownr_mmb_reg_id = ?`, mmbInfo.MmbRegId).Where(`nft_crd_no = ?`, pRequest.NftCrdNo).Limit(1).Find(&nftCrd)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntCrdStkHistListInq --> Find(&nftCrd)", bcnmafiamngcommon.ME000301009, bcnmafiamngcommon.ME000301009Caus, bcnmafiamngcommon.ME000301009Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		crdValid = nil
		// 유효한 카드인지 확인
		crdValid = db.Where(`nft_crd_no = ?`, pRequest.NftCrdNo).Limit(1).Find(&nftCrd)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntCrdStkHistListInq --> Find(&nftCrd)", bcnmafiamngcommon.ME000301009, bcnmafiamngcommon.ME000301009Caus, bcnmafiamngcommon.ME000301009Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntCrdStkHistListInq --> Find(&nftCrd)", bcnmafiamngcommon.ME000301010, bcnmafiamngcommon.ME000301010Caus, bcnmafiamngcommon.ME000301010Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		}
		// 해당 회원의 소유가 아님
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntCrdStkHistListInq --> Find(&nftCrd)", bcnmafiamngcommon.ME000301011, bcnmafiamngcommon.ME000301011Caus, bcnmafiamngcommon.ME000301011Msg, nil)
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
			enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntCrdStkHistListInq --> Scan(&stCds)", bcnmafiamngcommon.ME000301006, bcnmafiamngcommon.ME000301006Caus, bcnmafiamngcommon.ME000301006Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntCrdStkHistListInq --> Scan(&stCds)", bcnmafiamngcommon.ME000301007, bcnmafiamngcommon.ME000301007Caus, bcnmafiamngcommon.ME000301007Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		}
		crdValid = nil

		// NFT카드스테이킹상태코드 유효성 검사
		if !utility.ContainsStringInSlice(stCds, pRequest.NftCrdStkStCd) {
			enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntMmbInfoSave --> ContainsStringInSlice", bcnmafiamngcommon.ME000301013, bcnmafiamngcommon.ME000301013Caus, bcnmafiamngcommon.ME000301013Msg, errors.New("pRequest.NftCrdStkStCd : "+pRequest.NftCrdStkStCd))
			return reply, false, enc.Code(), enc.Msg()
		}
		subQry = subQry.Where(`nft_crd_stk_st_cd = ?`, pRequest.NftCrdStkStCd)
		stCds = nil
	}

	if len(pRequest.StkTrmSrchDvCd) > 0 {
		// 스테이킹이력기간검색구분코드 목록을 공통코드에서 모두 조회
		crdValid = db.Select(`cci.com_cd`).
			Table(`(select * from com_cd_grp where com_cd_grp_id = ?) ccg`, bcnmafiamngmem.CdGrpStkHisPrSchDiv).
			Joins(`inner join com_cd_info cci on cci.com_cd_grp_id = ccg.com_cd_grp_id`).
			Find(&stCds)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntCrdStkHistListInq --> Scan(&stCds)", bcnmafiamngcommon.ME000301006, bcnmafiamngcommon.ME000301006Caus, bcnmafiamngcommon.ME000301006Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntCrdStkHistListInq --> Scan(&stCds)", bcnmafiamngcommon.ME000301007, bcnmafiamngcommon.ME000301007Caus, bcnmafiamngcommon.ME000301007Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		}
		crdValid = nil

		// 스테이킹이력기간검색구분코드 유효성 검사
		if !utility.ContainsStringInSlice(stCds, pRequest.StkTrmSrchDvCd) {
			enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntMmbInfoSave --> ContainsStringInSlice", bcnmafiamngcommon.ME000301012, bcnmafiamngcommon.ME000301012Caus, bcnmafiamngcommon.ME000301012Msg, errors.New("pRequest.StkHistTrmSrchDvCd : "+pRequest.StkTrmSrchDvCd))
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

		if strings.Compare(pRequest.StkTrmSrchDvCd, bcnmafiamngmem.StkTrmStrdt) == 0 {
			// 스테이킹 시작일 또는 종료일이 검색날짜 범위안에 있으면 유효
			subQry = subQry.Where(`date_format(stk_regdt, '%Y-%m-%d') >= ? and date_format(stk_regdt, '%Y-%m-%d') <= ?
										`, pRequest.StkTrmStrdt, pRequest.StkTrmEnddt)
		} else if strings.Compare(pRequest.StkTrmSrchDvCd, bcnmafiamngmem.StkTrmEnddt) == 0 {
			// 스테이킹 시작일 또는 종료일이 검색날짜 범위안에 있으면 유효
			subQry = subQry.Where(`date_format(stk_reledt, '%Y-%m-%d') >= ? and date_format(stk_reledt, '%Y-%m-%d') <= ?
										`, pRequest.StkTrmStrdt, pRequest.StkTrmEnddt)
		}
	}

	// 스테이킹 이력 조회
	crdValid = db.
		Select(`mncsh.stk_regdt 			StkRegdt
					, mncsh.stk_reledt 			StkReledt
					, mncsh.nft_crd_stk_st_cd
					, ccist.com_cd_nm 			StkStNm
					`).
		Table(`(select * from mmb_info where mmb_reg_id = ?) mi`, mmbInfo.MmbRegId).
		Joins(`inner join (select * from nft_crd where nft_crd_no = ? and cur_ownr_mmb_reg_id = ?) nc
					on nc.cur_ownr_mmb_reg_id = mi.mmb_reg_id`, pRequest.NftCrdNo, mmbInfo.MmbRegId).
		Joins(`inner join (?) mncsh
					on mncsh.nft_crd_reg_id = nc.nft_crd_reg_id`, subQry).
		Joins(`left join com_cd_info ccist on ccist.com_cd = mncsh.nft_crd_stk_st_cd`).
		Order(`mncsh.regdt desc`)

	err, sp = sp.SimplyPagination(crdValid, pRequest.PageNo, pRequest.Pagerecnum, &mmbMafCrdStkHistList)
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntCrdStkHistListInq --> Scan(&mmbMafCrdStkHistList)", bcnmafiamngcommon.ME000301016, bcnmafiamngcommon.ME000301016Caus, bcnmafiamngcommon.ME000301016Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.MmbUninCrdStkPtclList = mmbMafCrdStkHistList
	reply.PageInfo = sp

	if len(reply.MmbUninCrdStkPtclList) < 1 || reply.MmbUninCrdStkPtclList == nil {
		reply.MmbUninCrdStkPtclList = make([]bmlmafiamngmem.MmbMafCrdStkHistListForMmbUninCrdStkHistListInq, 0)
	}
	return reply, true, "", ""
}

// MmbMgntCrdStkRwrdListInq : W-MNG-MEM-02-005	회원 관리 유니온 카드 스테이킹 보상 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiamngmem.MmbUninCrdStkRwrdListInqReq
// @Return bmlmafiamngmem.MmbUninCrdStkRwrdListInqReply, bool, string, string
func MmbMgntCrdStkRwrdListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbUninCrdStkRwrdListInqReq) (bmlmafiamngmem.MmbUninCrdStkRwrdListInqReply, bool, string, string) {
	var (
		reply           bmlmafiamngmem.MmbUninCrdStkRwrdListInqReply
		stkRwrdHistList []bmlmafiamngmem.StkRwrdHistListForMmbUninCrdStkRwrdListInq

		mmbInfo          dbmlmafiamem.MmbInfo
		nftCrd           dbmlmafianft.NftCrd
		mmbNftCrdStkRwrd dbmlmafiastk.MmbNftCrdStkRwrd

		srvrTime time.Time

		sp       *page.SimplyPageInfo
		enc      *utility.ErrNCode
		crdValid *gorm.DB
		subQry   *gorm.DB
		err      error
	)

	// 회원정보 조회
	crdValid = db.Where(`mmb_no = ?`, pRequest.MmbNo).Limit(1).Find(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntCrdStkRwrdListInq --> Find(&mmbInfo)", bcnmafiamngcommon.ME000301001, bcnmafiamngcommon.ME000301001Caus, bcnmafiamngcommon.ME000301001Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntCrdStkRwrdListInq --> Find(&mmbInfo)", bcnmafiamngcommon.ME000301002, bcnmafiamngcommon.ME000301002Caus, bcnmafiamngcommon.ME000301002Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 카드가 회원 소유인지 확인
	crdValid = db.Where(`cur_ownr_mmb_reg_id = ?`, mmbInfo.MmbRegId).Where(`nft_crd_no = ?`, pRequest.NftCrdNo).Limit(1).Find(&nftCrd)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntCrdStkRwrdListInq --> Find(&nftCrd)", bcnmafiamngcommon.ME000301009, bcnmafiamngcommon.ME000301009Caus, bcnmafiamngcommon.ME000301009Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		crdValid = nil
		// 유효한 카드인지 확인
		crdValid = db.Where(`nft_crd_no = ?`, pRequest.NftCrdNo).Limit(1).Find(&nftCrd)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntCrdStkRwrdListInq --> Find(&nftCrd)", bcnmafiamngcommon.ME000301009, bcnmafiamngcommon.ME000301009Caus, bcnmafiamngcommon.ME000301009Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntCrdStkRwrdListInq --> Find(&nftCrd)", bcnmafiamngcommon.ME000301010, bcnmafiamngcommon.ME000301010Caus, bcnmafiamngcommon.ME000301010Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		}
		// 해당 회원의 소유가 아님
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntCrdStkRwrdListInq --> Find(&nftCrd)", bcnmafiamngcommon.ME000301011, bcnmafiamngcommon.ME000301011Caus, bcnmafiamngcommon.ME000301011Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 스테이킹보상기간검색을 포함하는 서브쿼리
	subQry = db.Model(&mmbNftCrdStkRwrd).Where(`mmb_reg_id = ?`, mmbInfo.MmbRegId)

	// 시작일
	if len(pRequest.StkRwrdTrmStrdt) > 0 {
		// 시작일만 있고 종료일이 없는 경우 종료일을 오늘날짜로 설정
		if len(pRequest.StkRwrdTrmEnddt) < 1 {
			// DB 시간 조회
			srvrTime, _ = utility.GetSrvrTime(db)
			pRequest.StkRwrdTrmEnddt = srvrTime.Format(bcncommon.TimeFormatDay)
		}
		// 지급 완료일 기준으로 기간 검색
		subQry = subQry.Where(`date_format(paym_cpldt, '%Y-%m-%d') >= ? and date_format(paym_cpldt, '%Y-%m-%d') <= ?
										`, pRequest.StkRwrdTrmEnddt, pRequest.StkRwrdTrmStrdt, pRequest.StkRwrdTrmStrdt, pRequest.StkRwrdTrmEnddt, pRequest.StkRwrdTrmStrdt)
	}

	// 스테이킹 보상 내역 조회
	crdValid = db.
		Select(`mncsr.rwrd_coin_qnt RwrdQnt
					`).
		Table(`(select * from mmb_info where mmb_reg_id = ?) mi`, mmbInfo.MmbRegId).
		Joins(`inner join (select * from nft_crd where nft_crd_no = ? and cur_ownr_mmb_reg_id = ?) nc
					on nc.cur_ownr_mmb_reg_id = mi.mmb_reg_id`, pRequest.NftCrdNo, mmbInfo.MmbRegId).
		Joins(`inner join (?) mncsr
					on mncsr.nft_crd_reg_id = nc.nft_crd_reg_id`, subQry).
		Order(`mncsr.regdt desc`)

	err, sp = sp.SimplyPagination(crdValid, pRequest.PageNo, pRequest.Pagerecnum, &stkRwrdHistList)
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntCrdStkRwrdListInq --> Scan(&stkRwrdHistList)", bcnmafiamngcommon.ME000301017, bcnmafiamngcommon.ME000301017Caus, bcnmafiamngcommon.ME000301017Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.StkRwrdPtclList = stkRwrdHistList
	reply.PageInfo = sp

	if len(reply.StkRwrdPtclList) < 1 || reply.StkRwrdPtclList == nil {
		reply.StkRwrdPtclList = make([]bmlmafiamngmem.StkRwrdHistListForMmbUninCrdStkRwrdListInq, 0)
	}

	return reply, true, "", ""
}

// MmbMgntCartListInq : W-MNG-MEM-03-001 회원 관리 카르텔 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiamngmem.MmbMgntCartListInqReq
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
								, mnci.cart_ntry_st_cd
								, ccist.com_cd_nm 		NtryStNm
								, mnci.cart_mmb_grd_reg_id
								, cmg.cart_mmb_dv_cd
								, cmg.cart_mmb_grd_no
							 	, cmg.cart_mmb_grd_nm	CartMmbGrdNm
								, mnci.cart_acqs_scor 	AcqsScor
								, mnci.ntry_aprdt 		NtryAprdt
								, mnci.wtddt Wtddt
								, mnci.nrst_vistdt 		NrstVistdt
								, mnci.vist_tcnt 		VistTcnt
								, cmg.use_yn
								`).
		Table(`mmb_info mi`).
		Joins(`inner join mmb_ntry_cart_info mnci
					on mi.mmb_reg_id = mnci.mmb_reg_id
					and mi.mmb_no = ?`, pRequest.MmbNo).
		Joins(`inner join cart_mmb_grd cmg
                    on cmg.cart_mmb_grd_reg_id = mnci.cart_mmb_grd_reg_id`).
		Joins(`inner join cart c
					on c.cart_reg_id = mnci.cart_reg_id`).
		Joins(`inner join com_cd_info ccist
					on ccist.com_cd = mnci.cart_ntry_st_cd`)
	err = crdValid.Scan(&carts).Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntCartListInq --> Scan(&carts)", bcnmafiamngcommon.ME000301018, bcnmafiamngcommon.ME000301018Caus, bcnmafiamngcommon.ME000301018Msg, err)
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
// @Param db *gorm.DB, pRequest *bmlmafiamngmem.MmbMgntCartDtlsInfoInqReq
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
								, mnc.noti_notc_yn 									NotiNotcYn
								, mnc.coment_notc_yn 								ComentNotcYn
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
		Joins(`left join cart_auth_info cai
					on c.cart_reg_id = cai.cart_reg_id
					and mi.mmb_reg_id = cai.mmb_reg_id`)
	err = crdValid.Limit(1).Find(&cartNUndbosAuthInfo).Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntCartDtlsInfoInq --> Find(&cartNUndbosAuthInfo)", bcnmafiamngcommon.ME000301018, bcnmafiamngcommon.ME000301018Caus, bcnmafiamngcommon.ME000301018Msg, err)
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
	reply.NotiNotcYn = cartNUndbosAuthInfo.NotiNotcYn
	reply.ComentNotcYn = cartNUndbosAuthInfo.ComentNotcYn
	reply.Moddt = cartNUndbosAuthInfo.Moddt

	return reply, true, "", ""
}

// MmbMgntBltnatclListInq : W-MNG-MEM-04-001 회원 관리 게시글 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiamngmem.MmbMgntBltnatclListInqReq
// @Return bmlmafiamngmem.MmbMgntBltnatclListInqReply, bool, string, string
func MmbMgntBltnatclListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntBltnatclListInqReq) (bmlmafiamngmem.MmbMgntBltnatclListInqReply, bool, string, string) {
	var (
		reply bmlmafiamngmem.MmbMgntBltnatclListInqReply
		posts []bmlmafiamngmem.BltnForMmbMgntBltnatclListInq

		srvrTime time.Time

		sp       *page.SimplyPageInfo
		enc      *utility.ErrNCode
		crdValid *gorm.DB
		err      error

		escStr = bcnmafiamngmem.EscStr
	)

	// 검색어가 없는 경우 escape 되지 않도록 escape 문자열 제거
	if len(pRequest.Srchw) < 1 {
		escStr = ""
	}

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
		Joins(`inner join mmb_ntry_cart_info mnci
					on mi.mmb_reg_id = mnci.mmb_reg_id
					and mi.mmb_no = ?
					and mi.nick like ? escape ?`, pRequest.MmbNo, utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr).
		Joins(`inner join cart c
					on c.cart_reg_id = mnci.cart_reg_id
					and c.cart_no = ?`, pRequest.CartNo).
		Joins(`inner join cart_brd cb
					on cb.cart_reg_id = c.cart_reg_id
					and if(? = '' or ? is null, 1=1, cb.brd_no = ?)`, pRequest.BrdNo, pRequest.BrdNo, pRequest.BrdNo).
		Joins(`inner join cart_post cp
					on cb.cart_brd_reg_id = cp.cart_brd_reg_id
					and cp.mmb_reg_id = mi.mmb_reg_id
					and if(? = '' or ? is null, 1=1, cp.bltn_no = ?)
					and (cp.title like ? escape ? or cp.ctt like ? escape ?)`,
			pRequest.BltnNo, pRequest.BltnNo, pRequest.BltnNo,
			utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr,
			utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr).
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
			crdValid = crdValid.Where(`date_format(cp.regdt, '%Y-%m-%d') >= ? and date_format(cp.regdt, '%Y-%m-%d') <= ?`, pRequest.TrmSrchStrdt, pRequest.TrmSrchEnddt)
		} else if strings.Compare(pRequest.TrmSrchDvCd, bcnmafiamngmem.SrchDvPeriodModdt) == 0 {
			crdValid = crdValid.Where(`date_format(cp.moddt, '%Y-%m-%d') >= ? and date_format(cp.moddt, '%Y-%m-%d') <= ?`, pRequest.TrmSrchStrdt, pRequest.TrmSrchEnddt)
		}
	}
	crdValid = crdValid.Order(`cp.regdt desc`)

	err, sp = sp.SimplyPagination(crdValid, pRequest.PageNo, pRequest.Pagerecnum, &posts)
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntBltnatclListInq --> Scan(&posts)", bcnmafiamngcommon.ME000301019, bcnmafiamngcommon.ME000301019Caus, bcnmafiamngcommon.ME000301019Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.BltnList = posts
	reply.PageInfo = sp

	if len(reply.BltnList) < 1 || reply.BltnList == nil {
		reply.BltnList = make([]bmlmafiamngmem.BltnForMmbMgntBltnatclListInq, 0)
	}

	return reply, true, "", ""
}

// MmbMgntBltnatclDtlsInfoInq : W-MNG-MEM-04-002 회원 관리 게시글 상세 정보 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiamngmem.MmbMgntBltnatclDtlsInfoInqReq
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
								, cp.sscrp_post_inq_yn 				SscrpPostInqYn
								, cp.sscrp_coment_inq_yn 			SscrpComentInqYn
								, cp.file_tot_cnt 					FileTotCnt
								, cp.coment_tot_cnt 				ComentTotCnt
								, date_format(cp.regdt, '%Y-%m-%d') Regdt
								, date_format(cp.moddt, '%Y-%m-%d') Moddt
								`).
		Table(`mmb_info mi`).
		Joins(`inner join mmb_ntry_cart mnci
					on mi.mmb_reg_id = mnci.mmb_reg_id
					and mi.mmb_no = ?`, pRequest.MmbNo).
		Joins(`inner join cart c
					on c.cart_reg_id = mnci.cart_reg_id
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
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntBltnatclDtlsInfoInq --> Scan(&reply)", bcnmafiamngcommon.ME000301019, bcnmafiamngcommon.ME000301019Caus, bcnmafiamngcommon.ME000301019Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	return reply, true, "", ""
}

// MmbMgntBltnatclInfoSave : W-MNG-MEM-04-003 회원 관리 게시글 정보 저장
// @Summary :
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiamngmem.MmbMgntBltnatclInfoSaveReq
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
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntBltnatclInfoSave --> Find(&post)", bcnmafiamngcommon.ME000301019, bcnmafiamngcommon.ME000301019Caus, bcnmafiamngcommon.ME000301019Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil
	utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MmbMgntBltnatclInfoSave --> Find(&post)", post)
	if len(post.CartPostRegId) < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntBltnatclInfoSave --> Find(&post)", bcnmafiamngcommon.ME000301040, bcnmafiamngcommon.ME000301040Caus, bcnmafiamngcommon.ME000301040Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 게시물상태코드 검사
	if !(strings.Compare(pRequest.PostStCd, bcnmafiamngmem.CartPostTempSave) == 0 ||
		strings.Compare(pRequest.PostStCd, bcnmafiamngmem.CartPosting) == 0 ||
		strings.Compare(pRequest.PostStCd, bcnmafiamngmem.CartPostDeleted) == 0) {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntBltnatclInfoSave --> Find(&post)", bcnmafiamngcommon.ME000301022, bcnmafiamngcommon.ME000301022Caus, bcnmafiamngcommon.ME000301022Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 빈문자열인 경우 update 되지 않음. gorm 에서 필터링 되는 듯 함. 그래서 스페이스 문자열로 업데이트
	if len(pRequest.Title) < 1 {
		post.Title = &sql.NullString{}
	} else {
		post.Title = &sql.NullString{String: pRequest.Title, Valid: true}
	}
	post.Ctt = pRequest.Ctt
	post.PostStCd = pRequest.PostStCd

	// 게시글 저장
	crdValid = db.Updates(&post)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntBltnatclInfoSave --> Updates(&post)", bcnmafiamngcommon.ME000301020, bcnmafiamngcommon.ME000301020Caus, bcnmafiamngcommon.ME000301020Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntBltnatclInfoSave --> Updates(&post)", bcnmafiamngcommon.ME000301021, bcnmafiamngcommon.ME000301021Caus, bcnmafiamngcommon.ME000301021Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	return reply, true, "", ""
}

// MmbMgntBltnatclMvg : W-MNG-MEM-04-004 회원 관리 게시글 이동
// @Summary :
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiamngmem.MmbMgntBltnatclMvgReq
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
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntBltnatclMvg --> Scan(&reply)", bcnmafiamngcommon.ME000301021, bcnmafiamngcommon.ME000301021Caus, bcnmafiamngcommon.ME000301021Msg, err)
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
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntBltnatclMvg --> Find(&post)", bcnmafiamngcommon.ME000301019, bcnmafiamngcommon.ME000301019Caus, bcnmafiamngcommon.ME000301019Msg, err)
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
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntBltnatclMvg --> Find(&brd)", bcnmafiamngcommon.ME000301023, bcnmafiamngcommon.ME000301023Caus, bcnmafiamngcommon.ME000301023Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if len(brdTyp.MvgCartBrdRegId) < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntBltnatclMvg --> Find(&brd)", bcnmafiamngcommon.ME000301033, bcnmafiamngcommon.ME000301033Caus, bcnmafiamngcommon.ME000301033Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 공지사항, 한줄응원은 이동 불가능.
	if strings.Compare(brdTyp.BrdTypCd, bcnmafiamngmem.CartBrdTypeNoticemttrs) == 0 ||
		strings.Compare(brdTyp.BrdTypCd, bcnmafiamngmem.CartBrdTypeSingleLine) == 0 {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntBltnatclMvg --> Find(&brd)", bcnmafiamngcommon.ME000301024, bcnmafiamngcommon.ME000301024Caus, bcnmafiamngcommon.ME000301024Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	// TODO : 일반 게시판의 게시물을 공지사항으로 이동 가능한지 확인 필요
	// 일반 게시판에서 한줄응원으로 이동 불가능
	if strings.Compare(brdTyp.BrdTypCd, bcnmafiamngmem.CartBrdTypeNormal) == 0 {
		if strings.Compare(brdTyp.MvgBrdTypCd, bcnmafiamngmem.CartBrdTypeSingleLine) == 0 {
			enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntBltnatclMvg --> Find(&brd)", bcnmafiamngcommon.ME000301025, bcnmafiamngcommon.ME000301025Caus, bcnmafiamngcommon.ME000301025Msg, nil)
			return reply, false, enc.Code(), enc.Msg()
		}
	}

	// 게시글 저장
	crdValid = db.Model(&post).Update(`cart_brd_reg_id`, brdTyp.MvgCartBrdRegId)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntBltnatclMvg --> Scan(&reply)", bcnmafiamngcommon.ME000301020, bcnmafiamngcommon.ME000301020Caus, bcnmafiamngcommon.ME000301020Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		err = errors.New("post.CartBrdRegId : " + post.CartBrdRegId + " --> brdTyp.MvgCartBrdRegId : " + brdTyp.MvgCartBrdRegId)
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntBltnatclMvg --> Scan(&reply)", bcnmafiamngcommon.ME000301021, bcnmafiamngcommon.ME000301021Caus, bcnmafiamngcommon.ME000301021Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	return reply, true, "", ""
}

// MmbMgntBltnatclApndFileInq : W-MNG-MEM-04-005 회원 관리 게시글 첨부 파일 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiamngmem.MmbMgntBltnatclApndFileInqReq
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
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntBltnatclApndFileInq --> Scan(&files)", bcnmafiamngcommon.ME000301026, bcnmafiamngcommon.ME000301026Caus, bcnmafiamngcommon.ME000301026Msg, err)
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
// @Param db *gorm.DB, pRequest *bmlmafiamngmem.MmbMgntBltnatclComentListInqReq
// @Return bmlmafiamngmem.MmbMgntBltnatclComentListInqReply, bool, string, string
func MmbMgntBltnatclComentListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntBltnatclComentListInqReq) (bmlmafiamngmem.MmbMgntBltnatclComentListInqReply, bool, string, string) {
	var (
		reply    bmlmafiamngmem.MmbMgntBltnatclComentListInqReply
		comments []bmlmafiamngmem.ComentForMmbMgntBltnatclComentListInq

		srvrTime time.Time

		sp       *page.SimplyPageInfo
		enc      *utility.ErrNCode
		crdValid *gorm.DB
		err      error

		escStr = bcnmafiamngmem.EscStr
	)

	// 검색어가 없는 경우 escape 되지 않도록 escape 문자열 제거
	if len(pRequest.Srchw) < 1 {
		escStr = ""
	}

	crdValid = db.Select(`pc.coment_reg_id
								, pc.coment_no 				ComentNo
								, pc.mmb_reg_id
								, mi.mmb_reg_id
								, mi.nick 					WrtrNm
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
					and pc.coment like ? escape ?`, utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr)
	//기간 검색조건 : 종료일은 없는 경우 오늘날짜로 조회
	if len(pRequest.TrmSrchDvCd) > 0 {
		if len(pRequest.TrmSrchEnddt) < 1 {
			// DB 시간 조회
			srvrTime, _ = utility.GetSrvrTime(db)
			pRequest.TrmSrchEnddt = srvrTime.Format(bcncommon.TimeFormatDay)
		}

		if strings.Compare(pRequest.TrmSrchDvCd, bcnmafiamngmem.SrchDvPeriodRegdt) == 0 {
			crdValid = crdValid.Where(`date_format(pc.regdt, '%Y-%m-%d') >= ? and date_format(pc.regdt, '%Y-%m-%d') <= ?`, pRequest.TrmSrchStrdt, pRequest.TrmSrchEnddt)
		} else if strings.Compare(pRequest.TrmSrchDvCd, bcnmafiamngmem.SrchDvPeriodModdt) == 0 {
			crdValid = crdValid.Where(`date_format(pc.moddt, '%Y-%m-%d') >= ? and date_format(pc.moddt, '%Y-%m-%d') <= ?`, pRequest.TrmSrchStrdt, pRequest.TrmSrchEnddt)
		}
	}
	crdValid = crdValid.Order(`pc.regdt desc`)

	err, sp = sp.SimplyPagination(crdValid, pRequest.PageNo, pRequest.Pagerecnum, &comments)
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntBltnatclComentListInq --> Scan(&comments)", bcnmafiamngcommon.ME000301027, bcnmafiamngcommon.ME000301027Caus, bcnmafiamngcommon.ME000301027Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.ComentList = comments
	reply.PageInfo = sp

	if len(reply.ComentList) < 1 || reply.ComentList == nil {
		reply.ComentList = make([]bmlmafiamngmem.ComentForMmbMgntBltnatclComentListInq, 0)
	}

	return reply, true, "", ""
}

// MmbMgntBltnatclVotInfoInq : W-MNG-MEM-04-007 회원 관리 게시글 투표 정보 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiamngmem.MmbMgntBltnatclVotInfoInqReq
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
								, pvi.vot_cnt 					VotCnt
								, count(pvi.vot_item_reg_id) over (partition by pvi.vot_item_reg_id) VotTotal
								, row_number() over (partition by pv.post_vot_reg_id order by pvif.reg_seq) VotSeq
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
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntBltnatclVotInfoInq --> Scan(&votInfoNFiles)", bcnmafiamngcommon.ME000301028, bcnmafiamngcommon.ME000301028Caus, bcnmafiamngcommon.ME000301028Msg, err)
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

		for _, v := range votInfoNFiles {
			reply.VotItemList = append(reply.VotItemList, bmlmafiamngmem.VotItemForMmbMgntBltnatclVotInfoInq{
				VotItemNm: v.VotItemNm,
				VotImgUrl: v.VotImgUrl,
				VotCnt:    v.VotCnt,
			})
		}
	}

	return reply, true, "", ""
}

// MmbMgntCartBltnatclScorHist : W-MNG-MEM-05-001 회원 관리 카르텔 게시글 점수 취득 이력 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiamngmem.MmbMgntCartBltnatclScorHistReq
// @Return bmlmafiamngmem.MmbMgntCartBltnatclScorHistReply, bool, string, string
func MmbMgntCartBltnatclScorHist(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCartBltnatclScorHistReq) (bmlmafiamngmem.MmbMgntCartBltnatclScorHistReply, bool, string, string) {
	var (
		reply    bmlmafiamngmem.MmbMgntCartBltnatclScorHistReply
		scorAcqs []bmlmafiamngmem.ScorAcqsHistForMmbMgntCartBltnatclScorHist

		totScor    string
		totScorInt int64
		srvrTime   time.Time

		sp       *page.SimplyPageInfo
		enc      *utility.ErrNCode
		crdValid *gorm.DB
		err      error
	)

	crdValid = db.Select(`mnci.mmb_reg_id
								, mi.nick
								, date_format(mcsah.acqtdt, '%Y-%m-%d') Acqtdt
								, mcsah.scor_acqs_cd
								, cciscqs.com_cd_nm 					DvNm
								, mcsah.acqs_scor 						Scor
								`).
		Table(`mmb_info mi`).
		Joins(`inner join mmb_ntry_cart mnci
					on mi.mmb_reg_id = mnci.mmb_reg_id
					and mi.mmb_no = ?`, pRequest.MmbNo).
		Joins(`inner join cart c
					on c.cart_reg_id = mnci.cart_reg_id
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
		crdValid = crdValid.Where(`date_format(mcsah.acqtdt, '%Y-%m-%d') >= ? and date_format(mcsah.acqtdt, '%Y-%m-%d') <= ?`, pRequest.AcqtdtSrchStrdt, pRequest.AcqtdtSrchEnddt)
	}
	crdValid = crdValid.Order(`mcsah.acqtdt desc`)

	err, sp = sp.SimplyPagination(crdValid, pRequest.PageNo, pRequest.Pagerecnum, &scorAcqs)
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntCartBltnatclScorHist --> Scan(&scorAcqs)", bcnmafiamngcommon.ME000301029, bcnmafiamngcommon.ME000301029Caus, bcnmafiamngcommon.ME000301029Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.ScorAcqsPtclList = scorAcqs
	reply.PageInfo = sp

	if len(reply.ScorAcqsPtclList) < 1 || reply.ScorAcqsPtclList == nil {
		reply.ScorAcqsPtclList = make([]bmlmafiamngmem.ScorAcqsHistForMmbMgntCartBltnatclScorHist, 0)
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
		crdValid = db.Select(`mnci.cart_acqs_scor`).
			Table(`mmb_info mi`).
			Joins(`inner join mmb_ntry_cart mnci
					on mi.mmb_reg_id = mnci.mmb_reg_id
					and mi.mmb_no = ?`, pRequest.MmbNo).
			Joins(`inner join cart c
					on c.cart_reg_id = mnci.cart_reg_id
					and c.cart_no = ?`, pRequest.CartNo)
		err = crdValid.Limit(1).Find(&totScor).Error
		if err != nil {
			enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntCartBltnatclScorHist --> Find(&totScor)", bcnmafiamngcommon.ME000301030, bcnmafiamngcommon.ME000301030Caus, bcnmafiamngcommon.ME000301030Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
	}

	reply.TotAcqsScor = totScor

	return reply, true, "", ""
}

// CartMmbAuthInq : W-MNG-MEM-05-002	카르텔 회원 권한 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiamngmem.CartMmbAuthInqReq
// @Return bmlmafiamngmem.CartMmbAuthInqReply, bool, string, string
func CartMmbAuthInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.CartMmbAuthInqReq) (bmlmafiamngmem.CartMmbAuthInqReply, bool, string, string) {
	var (
		reply bmlmafiamngmem.CartMmbAuthInqReply

		cartMmbGrdPlcyList []bmlmafiamngmem.CartMmbGrdPlcyListForCartMmbAuthInqReq // 카르텔회원등급정책목록
		cartAdmnAuthInfo   bmlmafiamngmem.CartAdmnAuthInfoForCartMmbAuthInqReq     // 회원 운영자 권한 정보
		cartBrdAuthList    []bmlmafiamngmem.CartBrdAuthListForCartMmbAuthInqReq    // 카르텔게시판권한목록

		enc     *utility.ErrNCode
		crdVaid *gorm.DB
		err     error
	)

	// 카르텔회원등급정책목록
	crdVaid = db.Select(`if(mnci.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id, 'Y', 'N') CrpdYn
							, cmg.cart_mmb_dv_cd	CartMmbDvCd
							, ccidv.com_cd_nm		CartMmbDvNm
							, cmg.cart_mmb_grd_nm	CartMmbGrdNm
							, cmg.use_yn			UseYn
							, cmg.base_auth_yn		BaseAuthYn
							, cmg.auth_seq			AuthSeq
							, cmg.nft_hold_qnt		NftHoldQnt
							, cmg.scor				Scor
							, cmg.regdt				Regdt
							, regmi.nick			RegrNm
							, cmg.moddt				Moddt
							, modmi.nick			ModifrNm
							`).
		Table(`(select * from cart where cart_no = ?) c`, pRequest.CartNo).
		Joins(`inner join cart_mmb_grd cmg on cmg.cart_reg_id = c.cart_reg_id`).
		Joins(`inner join com_cd_info ccidv on cmg.cart_mmb_dv_cd = ccidv.com_cd`).
		Joins(`inner join mmb_ntry_cart_info mnci
					on mnci.cart_reg_id = c.cart_reg_id
						and mmb_reg_id = (select mmb_info.mmb_reg_id from mmb_info where mmb_no = ?)`, pRequest.MmbNo).
		Joins(`inner join mmb_info regmi on regmi.mmb_reg_id = cmg.regr`).
		Joins(`left join mmb_info modmi on modmi.mmb_reg_id = cmg.modifr`).
		Order(`cmg.auth_seq`)

	err = crdVaid.Find(&cartMmbGrdPlcyList).Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartMmbAuthInq --> Find(&cartMmbGrdPlcyList)", bcnmafiamngcommon.ME000301044, bcnmafiamngcommon.ME000301044Caus, bcnmafiamngcommon.ME000301044Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdVaid = nil

	if len(cartMmbGrdPlcyList) < 1 || cartMmbGrdPlcyList == nil {
		cartMmbGrdPlcyList = make([]bmlmafiamngmem.CartMmbGrdPlcyListForCartMmbAuthInqReq, 0)
	}

	// 회원 운영자 권한 정보
	crdVaid = db.Select(`mncai.admin_appott_st_cd
							, ccidv.com_cd_nm				AdminAppottStNm
							, mncai.admin_auth_regdt		CartAuthRegdt
							, mncai.cart_all_auth_yn		CartAllAuthYn
							, mncai.cart_admin_mgnt_yn		CartAdminMgntYn
							, mncai.cart_mmb_mgnt_yn		CartMmbMgntYn
							, mncai.cart_noti_mttr_reg_yn	CartNotiMttrRegYn
							, mncai.cart_brd_cre_yn			CartBrdCreYn
							, mncai.cart_mmb_grd_mgnt_yn	CartMmbGrdMgntYn
							, mncai.cart_sscrp_brd_cre_yn	CartSscrpBrdCreYn
							, mncai.regdt					Regdt
							, mncai.moddt					Moddt
							`).
		Table(`(select mmb_info.mmb_reg_id from mmb_info where mmb_no = ?) mi`, pRequest.MmbNo).
		Joins(`inner join mmb_ntry_cart_admin_info mncai on mncai.mmb_reg_id = mi.mmb_reg_id`).
		Joins(`inner join (select * from cart where cart_no = ?) c on c.cart_reg_id = mncai.cart_reg_id`, pRequest.CartNo).
		Joins(`inner join com_cd_info ccidv on mncai.admin_appott_st_cd = ccidv.com_cd`)

	err = crdVaid.Find(&cartAdmnAuthInfo).Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartMmbAuthInq --> Find(&cartMmbGrdPlcyList)", bcnmafiamngcommon.ME000301045, bcnmafiamngcommon.ME000301045Caus, bcnmafiamngcommon.ME000301045Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdVaid = nil

	// 카르텔게시판권한목록
	crdVaid = db.Select(`if(mnci.cart_mmb_grd_reg_id = cbai.cart_mmb_grd_reg_id, 'Y', 'N') CrpdYn
							, cmg.cart_mmb_grd_nm	MmbGrdNm
							, cb.brd_nm				BrdNm
							, cbai.reg 				Reg
							, cbai.inq 				Inq
							, cbai.chg 				Chg
							, cbai.del 				Del
							, cbai.mvg 				Mvg
							, cbai.admn_auth_yn 	AdmnAuthYn
							, cbai.regdt 			Regdt
							, regmi.nick 			RegrNm
							, cbai.moddt 			Moddt
							, modmi.nick 			ModifrNm
							`).
		Table(`(select * from cart where cart_no = ?) c`, pRequest.CartNo).
		Joins(`inner join cart_brd cb on cb.cart_reg_id = c.cart_reg_id and cb.brd_st_cd = ?`, bcnmafiamngcommon.CartBrdUsing).
		Joins(`inner join cart_brd_auth_info cbai on cbai.cart_brd_reg_id = cb.cart_brd_reg_id`).
		Joins(`inner join cart_mmb_grd cmg on cbai.cart_mmb_grd_reg_id = cmg.cart_mmb_grd_reg_id`).
		Joins(`inner join mmb_ntry_cart_info mnci
					on mnci.cart_reg_id = c.cart_reg_id
						and mmb_reg_id = (select mmb_info.mmb_reg_id from mmb_info where mmb_no = ?)`, pRequest.MmbNo).
		Joins(`inner join mmb_info regmi on regmi.mmb_reg_id = cbai.regr`).
		Joins(`left join mmb_info modmi on modmi.mmb_reg_id = cbai.modifr`)

	err = crdVaid.Find(&cartBrdAuthList).Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "CartMmbAuthInq --> Find(&cartMmbGrdPlcyList)", bcnmafiamngcommon.ME000301046, bcnmafiamngcommon.ME000301046Caus, bcnmafiamngcommon.ME000301046Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdVaid = nil

	if len(cartBrdAuthList) < 1 || cartBrdAuthList == nil {
		cartBrdAuthList = make([]bmlmafiamngmem.CartBrdAuthListForCartMmbAuthInqReq, 0)
	}

	reply.CartMmbGrdPlcyList = cartMmbGrdPlcyList
	reply.AdminAppottStNm = cartAdmnAuthInfo.AdminAppottStNm
	reply.CartAuthRegdt = cartAdmnAuthInfo.CartAuthRegdt
	reply.CartAllAuthYn = cartAdmnAuthInfo.CartAllAuthYn
	reply.CartAdminMgntYn = cartAdmnAuthInfo.CartAdminMgntYn
	reply.CartMmbMgntYn = cartAdmnAuthInfo.CartMmbMgntYn
	reply.CartNotiMttrRegYn = cartAdmnAuthInfo.CartNotiMttrRegYn
	reply.CartBrdCreYn = cartAdmnAuthInfo.CartBrdCreYn
	reply.CartMmbGrdMgntYn = cartAdmnAuthInfo.CartMmbGrdMgntYn
	reply.CartSscrpBrdCreYn = cartAdmnAuthInfo.CartSscrpBrdCreYn
	reply.Regdt = cartAdmnAuthInfo.Regdt
	reply.Moddt = cartAdmnAuthInfo.Moddt
	reply.CartBrdAuthList = cartBrdAuthList

	return reply, true, "", ""
}

// MmbMgntWltListInq : W-MNG-MEM-06-001 회원 관리 지갑 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiamngmem.MmbMgntWltListInqReq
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
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntWltListInq --> Scan(&wlts)", bcnmafiamngcommon.ME000301031, bcnmafiamngcommon.ME000301031Caus, bcnmafiamngcommon.ME000301031Msg, err)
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
// @Param db *gorm.DB, pRequest *bmlmafiamngmem.MmbMgntWltDtlsInfoInqReq
// @Return bmlmafiamngmem.MmbMgntWltDtlsInfoInqReply, bool, string, string
func MmbMgntWltDtlsInfoInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntWltDtlsInfoInqReq) (bmlmafiamngmem.MmbMgntWltDtlsInfoInqReply, bool, string, string) {
	var (
		reply bmlmafiamngmem.MmbMgntWltDtlsInfoInqReply

		enc      *utility.ErrNCode
		crdValid *gorm.DB
		err      error
	)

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
		Table(`(select * from mmb_info where mmb_no = ?) mi`, pRequest.MmbNo).
		Joins(`inner join (select * from mmb_wlt where wlt_addr = ? and blkchn_dv_cd = ? and coin_tkn_cd = ?) mw
					on mi.mmb_reg_id = mw.mmb_reg_id`, pRequest.WltAddr, pRequest.BlkchnDvCd, pRequest.CoinTknCd).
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
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntWltDtlsInfoInq --> Find(&reply)", bcnmafiamngcommon.ME000301031, bcnmafiamngcommon.ME000301031Caus, bcnmafiamngcommon.ME000301031Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	return reply, true, "", ""
}

// MmbMgntWltDtlsInfoInqV110 : W-MNG-MEM-06-002 회원 관리 지갑 상세 정보 조회 v110
// @Summary :
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiamngmem.MmbMgntWltDtlsInfoInqReqV110
// @Return bmlmafiamngmem.MmbMgntWltDtlsInfoInqReplyV110, bool, string, string
func MmbMgntWltDtlsInfoInqV110(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntWltDtlsInfoInqReqV110) (bmlmafiamngmem.MmbMgntWltDtlsInfoInqReplyV110, bool, string, string) {
	var (
		reply bmlmafiamngmem.MmbMgntWltDtlsInfoInqReplyV110

		enc      *utility.ErrNCode
		crdValid *gorm.DB
		err      error
	)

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
								, date_format(mw.regdt, '%Y-%m-%d') 	Regdt
								, date_format(mw.moddt, '%Y-%m-%d') 	Moddt
								`,
		// 코인 토큰 구분에서 Klay일 경우 업무 지갑의 보유코인수량을 가져오면되고 mafi일 경우 보유토큰 수량을 가져오면됩니다
		pRequest.CoinTknCd, bcnmafiamngmem.CoinTknKlaytn, pRequest.CoinTknCd, bcnmafiamngmem.CoinTknMafi).
		Table(`(select * from mmb_info where mmb_no = ?) mi`, pRequest.MmbNo).
		Joins(`inner join (select * from mmb_wlt where wlt_addr = ? and blkchn_dv_cd = ? and coin_tkn_cd = ?) mw
					on mi.mmb_reg_id = mw.mmb_reg_id`, pRequest.WltAddr, pRequest.BlkchnDvCd, pRequest.CoinTknCd).
		Joins(`inner join com_cd_info ccidv
    				on ccidv.com_cd = mw.blkchn_dv_cd`).
		Joins(`inner join com_cd_info ccitkn
    				on ccitkn.com_cd = mw.coin_tkn_cd`).
		Joins(`inner join com_cd_info ccist
    				on ccist.com_cd = mw.wlt_st_cd`).
		Joins(`inner join biz_wlt bw
    				on mw.biz_wlt_reg_id = bw.biz_wlt_reg_id`)
	err = crdValid.Limit(1).Find(&reply).Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntWltDtlsInfoInqV110 --> Find(&reply)", bcnmafiamngcommon.ME000301031, bcnmafiamngcommon.ME000301031Caus, bcnmafiamngcommon.ME000301031Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	return reply, true, "", ""
}

// MmbMgntWltTrscListInq : W-MNG-MEM-06-003 회원 관리 지갑 거래 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pRequest *bmlmafiamngmem.MmbMgntWltTrscListInqReq
// @Return bmlmafiamngmem.MmbMgntWltTrscListInqReply, bool, string, string
func MmbMgntWltTrscListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntWltTrscListInqReq) (bmlmafiamngmem.MmbMgntWltTrscListInqReply, bool, string, string) {
	var (
		reply   bmlmafiamngmem.MmbMgntWltTrscListInqReply
		wltTrsc []bmlmafiamngmem.WltTrscForMmbMgntWltTrscListInq

		cds      []string
		srvrTime time.Time

		sp       *page.SimplyPageInfo
		enc      *utility.ErrNCode
		crdValid *gorm.DB
		err      error

		escStr = bcnmafiamngmem.EscStr
	)

	// 검색어가 없는 경우 escape 되지 않도록 escape 문자열 제거
	if len(pRequest.Srchw) < 1 {
		escStr = ""
	}

	// 각종 코드(내외부구분코드, 전송구분코드, 전송상태코드) 유효성 검사. 3가지 코드그룹들을 모두 조회 후 존재여부를 확인.
	crdValid = db.Select(`cci.com_cd`).
		Table(`(select * from com_cd_grp where com_cd_grp_id in (?, ?, ?)) ccg`, bcnmafiamngmem.CdGrpInoutDv, bcnmafiamngmem.CdGrpTrDv, bcnmafiamngmem.CdGrpTrSt).
		Joins(`inner join com_cd_info cci on cci.com_cd_grp_id = ccg.com_cd_grp_id`).
		Find(&cds)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntWltTrscListInq --> Scan(&cds)", bcnmafiamngcommon.ME000301006, bcnmafiamngcommon.ME000301006Caus, bcnmafiamngcommon.ME000301006Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntWltTrscListInq --> Scan(&cds)", bcnmafiamngcommon.ME000301007, bcnmafiamngcommon.ME000301007Caus, bcnmafiamngcommon.ME000301007Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 내외부구분코드
	if len(pRequest.InoutDvCd) > 0 && !utility.ContainsStringInSlice(cds, pRequest.InoutDvCd) {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MmbMgntWltTrscListInq --> Scan(&cds) ContainsStringInSlice.cds", cds)
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntWltTrscListInq --> Scan(&cds) ContainsStringInSlice", bcnmafiamngcommon.ME000301034, bcnmafiamngcommon.ME000301034Caus, bcnmafiamngcommon.ME000301034Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 전송구분코드
	if len(pRequest.TrmsDvCd) > 0 && !utility.ContainsStringInSlice(cds, pRequest.TrmsDvCd) {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MmbMgntWltTrscListInq --> Scan(&cds) ContainsStringInSlice.cds", cds)
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntWltTrscListInq --> Scan(&cds) ContainsStringInSlice", bcnmafiamngcommon.ME000301035, bcnmafiamngcommon.ME000301035Caus, bcnmafiamngcommon.ME000301035Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	// 전송상태코드
	if len(pRequest.TrmsStCd) > 0 && !utility.ContainsStringInSlice(cds, pRequest.TrmsStCd) {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogDebug, "MmbMgntWltTrscListInq --> Scan(&cds) ContainsStringInSlice.cds", cds)
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntWltTrscListInq --> Scan(&cds) ContainsStringInSlice", bcnmafiamngcommon.ME000301036, bcnmafiamngcommon.ME000301036Caus, bcnmafiamngcommon.ME000301036Msg, nil)
		return reply, false, enc.Code(), enc.Msg()
	}

	crdValid = db.Select(`date_format(mwti.trmsdt, ?)                                        		Trmsdt
							   , mwti.coin_tkn_cd
							   , ccictd.com_cd_nm                                                            CoinTknDvNm
							   , mwti.trms_dv_cd
							   , ccitd.com_cd_nm                                                             TrmsDvNm
							   , mwti.trms_st_cd
							   , ccits.com_cd_nm                                                             TrscStNm
							   , mwti.wdrw_mmb_reg_id
							   , wmi.nick                                                                    WdrwNm
							   , mwti.rcv_mmb_reg_id
							   , rmi.nick                                                                    RcvNm
							   , mwti.trms_coin                                                              TrscCoinQnt
							   , mwti.trms_coin_comm                                                         TrscCommCoinQnt
							   , mwti.trsn_id                                                                TrsnId
							   , if(mwti.trsn_id is not null && mwti.trsn_id != '', concat(?, mwti.trsn_id, ?), null) TrsnLnkUrl
								`, bcnmafiamngmem.DateSpecifiersYMDHIS, GetKlytnExplrLinkDomain(), bcnmafiamngmem.BlkchnExplrKltnMnPathSuffix).
		Table(`(select * from mmb_info where mmb_no = ?) mi`, pRequest.MmbNo).
		Joins(`inner join (select * from mmb_wlt
								 where wlt_st_cd = ?
                         			and if(? = '' or ? is null, 1 = 1, blkchn_dv_cd = ?)
								   and if(? = '' or ? is null, 1 = 1, coin_tkn_cd = ?)
								   and wlt_addr = ?) mw
						on mw.mmb_reg_id = mi.mmb_reg_id`,
			// 지갑 상태
			bcnmafiacommon.WltStatusUse,
			// 블록체인구분코드
			pRequest.BlkchnDvCd, pRequest.BlkchnDvCd, pRequest.BlkchnDvCd,
			//코인토큰구분코드
			pRequest.CoinTknDvCd, pRequest.CoinTknDvCd, pRequest.CoinTknDvCd,
			//지갑주소
			pRequest.WltAddr,
		).
		Joins(`inner join (select * from mmb_wlt_trsc_info
								 where if(? = '' or ? is null, 1 = 1, blkchn_dv_cd = ?)
									and if(? = '' or ? is null, 1 = 1, coin_tkn_cd = ?)
									and (wdrw_wlt_addr = ?
									or rcv_wlt_addr = ?)) mwti
						on mwti.mmb_reg_id = mi.mmb_reg_id
							and mwti.wdrw_wlt_addr = mw.wlt_addr
							or mwti.rcv_wlt_addr = mw.wlt_addr`,
			// 블록체인구분코드
			pRequest.BlkchnDvCd, pRequest.BlkchnDvCd, pRequest.BlkchnDvCd,
			//코인토큰구분코드
			pRequest.CoinTknDvCd, pRequest.CoinTknDvCd, pRequest.CoinTknDvCd,
			//지갑주소
			pRequest.WltAddr, pRequest.WltAddr,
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
		crdValid = crdValid.Where(`(date_format(mwti.trmsdt, '%Y-%m-%d') >= ? and date_format(mwti.trmsdt, '%Y-%m-%d') <= ?)
										or (date_format(mwti.trms_reqdt, '%Y-%m-%d') >= ? and date_format(mwti.trms_reqdt, '%Y-%m-%d') <= ?)
										or (date_format(mwti.trms_cancldt, '%Y-%m-%d') >= ? and date_format(mwti.trms_cancldt, '%Y-%m-%d') <= ?)`,
			pRequest.TrmsdtSrchStrdt, pRequest.TrmsdtSrchEnddt,
			pRequest.TrmsdtSrchStrdt, pRequest.TrmsdtSrchEnddt,
			pRequest.TrmsdtSrchStrdt, pRequest.TrmsdtSrchEnddt)
	}
	// 출금자, 입금자 조건
	if len(pRequest.TrmsdtSrchStrdt) > 0 {
		if strings.Compare(pRequest.WltTrscSrchDvCd, bcnmafiamngmem.SrchDvWltTrscWdrwMmb) == 0 {
			crdValid = crdValid.Where(`wmi.nick like ? escape ?`, utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr)
		} else if strings.Compare(pRequest.WltTrscSrchDvCd, bcnmafiamngmem.SrchDvWltTrscRcvMmb) == 0 {
			crdValid = crdValid.Where(`rmi.nick like ? escape ?`, utility.GetLikeSearchSrchw(pRequest.Srchw, escStr), escStr)
		}
	}
	crdValid = crdValid.Order(`mwti.trms_reqdt desc`)

	err, sp = sp.SimplyPagination(crdValid, pRequest.PageNo, pRequest.Pagerecnum, &wltTrsc)
	if err != nil {
		enc = enc.NewTxSuccess(pAdmnInfo, "MmbMgntCartBltnatclScorHist --> Scan(&wltTrsc)", bcnmafiamngcommon.ME000301032, bcnmafiamngcommon.ME000301032Caus, bcnmafiamngcommon.ME000301032Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.WltTrscList = wltTrsc
	reply.PageInfo = sp

	if len(reply.WltTrscList) < 1 || reply.WltTrscList == nil {
		reply.WltTrscList = make([]bmlmafiamngmem.WltTrscForMmbMgntWltTrscListInq, 0)
	}

	return reply, true, "", ""
}

// GetKlytnExplrLinkDomain : 클레이튼 트랜잭션ID의 익스플로러 링크 URL
func GetKlytnExplrLinkDomain() string {
	urlDomain := bcnmafiamngmem.KltnTestNetDomain
	if !strings.ContainsAny(useConfig.SystemLogMode, string(bcncommon.SystemLogDebug)) {
		urlDomain = bcnmafiamngmem.KltnMainNetDomain
	}
	return urlDomain + bcnmafiamngmem.BlkchnExplrKltnTnPathPrefix + bcnmafiamngmem.TrnsIdPrefix
}

// MmbMgntExtnWdrwWltListInqReqInfo : W-MNG-MEM-06-004 회원 관리 외부 출금 지갑 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, reqInfo *bmlmafiamngmem.MmbMgntExtnWdrwWltListInq
// @Return bool, string, string, bmlmafiamngmem.MmbMgntExtnWdrwWltListInqReply
func MmbMgntExtnWdrwWltListInqReqInfo(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, reqInfo *bmlmafiamngmem.MmbMgntExtnWdrwWltListInq) (bool, string, string, bmlmafiamngmem.MmbMgntExtnWdrwWltListInqReply) {
	var ret bmlmafiamngmem.MmbMgntExtnWdrwWltListInqReply

	dbExtnWdrwWltInfo := db.Select(`
		ewwa.wdrw_wlt_addr as extn_wdrw_wlt_addr,
		cc1.com_cd_nm as extn_wdrw_st_nm,
		ewwa.extn_wdrw_tcnt,
		DATE_FORMAT(ewwa.regdt, '%Y.%m.%d') as regdt,
		ewwa.regr,
		DATE_FORMAT(ewwa.moddt, '%Y.%m.%d') as moddt,
		ewwa.modifr
	`)
	dbExtnWdrwWltInfo = dbExtnWdrwWltInfo.Table("extn_wdrw_wlt_addr ewwa")
	dbExtnWdrwWltInfo = dbExtnWdrwWltInfo.Joins("JOIN mmb_wlt mw ON mw.mmb_reg_id = ewwa.mmb_reg_id")
	dbExtnWdrwWltInfo = dbExtnWdrwWltInfo.Joins("JOIN mmb_info mi ON mi.mmb_reg_id = mw.mmb_reg_id")
	dbExtnWdrwWltInfo = dbExtnWdrwWltInfo.Joins("JOIN (SELECT com_cd, com_cd_nm FROM com_cd_info WHERE com_cd_grp_id = 'WL005' AND use_yn = 'Y') cc1 ON cc1.com_cd = ewwa.extn_wdrw_proc_st_cd")
	dbExtnWdrwWltInfo = dbExtnWdrwWltInfo.Where("ewwa.wlt_reg_seq = mw.wlt_reg_seq AND mi.mmb_no = ? AND mw.blkchn_dv_cd = ? AND mw.coin_tkn_cd = ?", reqInfo.MmbNo, reqInfo.BlkchnDvCd, reqInfo.CoinTknCd)

	// 외부출금지갑주소로 검색
	if strings.Compare(reqInfo.ExtnWdrwWltAddr, "") != 0 {
		dbExtnWdrwWltInfo = dbExtnWdrwWltInfo.Where("ewwa.wdrw_wlt_addr LIKE ?", "%"+reqInfo.ExtnWdrwWltAddr+"%")
	}

	// 외부출금처리상태코드로 검색
	if strings.Compare(reqInfo.ExtnWdrwProcStCd, "") != 0 {
		dbExtnWdrwWltInfo = dbExtnWdrwWltInfo.Where("ewwa.extn_wdrw_proc_st_cd = ?", reqInfo.ExtnWdrwProcStCd)
	}

	err, sp := new(page.SimplyPageInfo).SimplyPagination(dbExtnWdrwWltInfo, reqInfo.PageNo, reqInfo.Pagerecnum, &ret.ExtnWdrwWltList)
	if err != nil {
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, "MmbMgntExtnWdrwWltListInqReqInfo-->SimplyPagination", err.Error())
		utility.PrintLog(pAdmnInfo, bcncommon.SystemLogError, bcnmafiamngcommon.ME000500001)
		return false, bcnmafiamngcommon.ME000500001, bcnmafiamngcommon.ME000500001Msg, bmlmafiamngmem.MmbMgntExtnWdrwWltListInqReply{}
	}

	ret.PageInfo = sp

	// null반환 방지 코드
	if ret.ExtnWdrwWltList == nil {
		ret.ExtnWdrwWltList = make([]bmlmafiamngmem.ExtnWdrwWlt, 0)
	}

	return true, "", "", ret
}
