package bizmafiamngservice

import (
	"database/sql"
	"errors"
	"strings"
	"time"

	bcncommon "bcapi/com/bizconst/common"
	bcnmafiamngcommon "bcapi/com/bizconst/mafiamng/mngcommon"
	bcnmafiamngmem "bcapi/com/bizconst/mafiamng/mngmem"
	bmlmafiamnglgn "bcapi/com/bizmodels/mafiamng/mnglgn"
	bmlmafiamngmem "bcapi/com/bizmodels/mafiamng/mngmem"
	dbmlmafiamem "bcapi/database/dbmodels/mafia/mem"
	dbmlmafianft "bcapi/database/dbmodels/mafia/nft"
	dbmlmafiastk "bcapi/database/dbmodels/mafia/stk"
	"bcapi/lib/utility"
	"gorm.io/gorm"
)

var (
	useConfig = utility.GetConfig()
)

func init() {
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

		srvrTime time.Time

		crdValid *gorm.DB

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
					`, bcnmafiamngmem.DateSpecifiersForDb, bcnmafiamngmem.DateSpecifiersForDb, bcnmafiamngmem.DateSpecifiersForDb).
		Model(&mmbInfo).
		Joins(`inner join com_cd_info ccist
                    on ccist.com_cd = mmb_info.mmb_st_cd`).
		Joins(`inner join com_cd_info ccigrd
                    on ccigrd.com_cd = mmb_info.mmb_grd_cd`).
		Where(`nick like ?
					  and mmb_st_cd like ?
					`, utility.GetLikeSearchSrchw(pRequest.MmbNm), utility.GetLikeSearchSrchw(pRequest.MmbStCd))
	// 시작일
	if len(pRequest.MmbNtryStrdt) > 0 {
		// 시작일만 있고 종료일이 없는 경우 종료일을 오늘날짜로 설정
		if len(pRequest.MmbNtryEnddt) < 1 {
			// DB 시간 조회
			srvrTime, _ = utility.GetSrvrTime(db)
			pRequest.MmbNtryEnddt = srvrTime.Format(bcnmafiamngmem.DateFormatForView)
		}
		crdValid = crdValid.Where(`ntrydt between ? and ?
										`, pRequest.MmbNtryStrdt, pRequest.MmbNtryEnddt)
	}
	crdValid = crdValid.Scan(&mmbList)
	err = crdValid.Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MmbMgntListInq --> pRequest.MmbNtryEnddt", pRequest.MmbNtryEnddt)
		enc = enc.NewErrNCode("MmbMgntListInq --> Scan(&mmbList)", bcnmafiamngcommon.MngE000201001, bcnmafiamngcommon.MngE000201001Caus, bcnmafiamngcommon.MngE000201001Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	reply.MmbList = mmbList

	return reply, true, "", ""
}

// MmbMgntListExlDnld : W-MNG-MEM-01-002	회원 관리 목록 엑셀 다운로드
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntListExlDnldReq
// @Return bmlmafiamngmem.MmbMgntListExlDnldReply, bool, string, string
func MmbMgntListExlDnld(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntListExlDnldReq) (bmlmafiamngmem.MmbMgntListExlDnldReply, bool, string, string) {
	var (
		reply bmlmafiamngmem.MmbMgntListExlDnldReply
	)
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

		crdValid             *gorm.DB
		urlDomain, urlPrefix string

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
		enc = enc.NewErrNCode("MmbMgntMmbDtlsInfoInq --> Scan(&mmbInfoNCncrnNSocs)", bcnmafiamngcommon.MngE000201001, bcnmafiamngcommon.MngE000201001Caus, bcnmafiamngcommon.MngE000201001Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil
	utility.PrintLog(bcncommon.SystemLogDebug, "MmbMgntMmbDtlsInfoInq --> Scan(&mmbInfoNCncrnNSocs)", mmbInfoNCncrnNSocs)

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

	// 블록체인 익스플로러 도메인
	urlDomain = bcnmafiamngmem.KltnTestNetDomain
	if !strings.ContainsAny(useConfig.SystemLogMode, bcncommon.SystemLogDebug) {
		urlDomain = bcnmafiamngmem.KltnMainNetDomain
	}
	urlPrefix = urlDomain + bcnmafiamngmem.BlkchnExplrKltnTnPathPrefix + bcnmafiamngmem.TrnsIdPrefix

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
								`, bcnmafiamngmem.FlagY, urlPrefix, bcnmafiamngmem.BlkchnExplrKltnMnPathSuffix).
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
		enc = enc.NewErrNCode("MmbMgntMmbDtlsInfoInq --> Scan(&mmbMafCrds)", bcnmafiamngcommon.MngE000201003, bcnmafiamngcommon.MngE000201003Caus, bcnmafiamngcommon.MngE000201003Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil
	utility.PrintLog(bcncommon.SystemLogDebug, "MmbMgntMmbDtlsInfoInq --> Scan(&mmbMafCrds)", mmbMafCrds)

	reply.MmbMafCrdList = mmbMafCrds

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
		enc = enc.NewErrNCode("MmbMgntMmbInfoSave --> Scan(&stCds)", bcnmafiamngcommon.MngE000201006, bcnmafiamngcommon.MngE000201006Caus, bcnmafiamngcommon.MngE000201006Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewErrNCode("MmbMgntMmbInfoSave --> Scan(&stCds)", bcnmafiamngcommon.MngE000201007, bcnmafiamngcommon.MngE000201007Caus, bcnmafiamngcommon.MngE000201007Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 회원상태코드 유효성 검사
	if !utility.ContainsString(stCds, pRequest.MmbStCd) {
		enc = enc.NewErrNCode("MmbMgntMmbInfoSave --> ContainsString", bcnmafiamngcommon.MngE000201008, bcnmafiamngcommon.MngE000201008Caus, bcnmafiamngcommon.MngE000201008Msg, errors.New("pRequest.MmbStCd : "+pRequest.MmbStCd))
		return reply, false, enc.Code(), enc.Msg()
	}

	// 회원정보 조회
	crdValid = db.Where(`mmb_no = ?`, pRequest.MmbNo).Limit(1).Find(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewErrNCode("MmbMgntMmbInfoSave --> Find(&mmbInfo)", bcnmafiamngcommon.MngE000201001, bcnmafiamngcommon.MngE000201001Caus, bcnmafiamngcommon.MngE000201001Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewErrNCode("MmbMgntMmbInfoSave --> Find(&mmbInfo)", bcnmafiamngcommon.MngE000201002, bcnmafiamngcommon.MngE000201002Caus, bcnmafiamngcommon.MngE000201002Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 상태코드가 동일하면 업데이트 수행하지 않음
	if strings.Compare(mmbInfo.MmbStCd, pRequest.MmbStCd) == 0 {
		enc = enc.NewErrNCode("MmbMgntMmbDtlsInfoInq --> Scan(&mmbMafCrds)", bcnmafiamngcommon.MngE000201999, bcnmafiamngcommon.MngE000201999Caus, bcnmafiamngcommon.MngE000201999Msg, err)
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
		enc = enc.NewErrNCode("MmbMgntMmbDtlsInfoInq --> Updates(&mmbInfo)", bcnmafiamngcommon.MngE000201004, bcnmafiamngcommon.MngE000201004Caus, bcnmafiamngcommon.MngE000201004Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewErrNCode("MmbMgntMmbDtlsInfoInq --> Updates(&mmbInfo)", bcnmafiamngcommon.MngE000201005, bcnmafiamngcommon.MngE000201005Caus, bcnmafiamngcommon.MngE000201005Msg, err)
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

		urlDomain, urlPrefix string
	)

	// 회원정보 조회
	crdValid = db.Where(`mmb_no = ?`, pRequest.MmbNo).Limit(1).Find(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewErrNCode("MmbMgntMafCrdListInq --> Find(&mmbInfo)", bcnmafiamngcommon.MngE000201001, bcnmafiamngcommon.MngE000201001Caus, bcnmafiamngcommon.MngE000201001Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewErrNCode("MmbMgntMafCrdListInq --> Find(&mmbInfo)", bcnmafiamngcommon.MngE000201002, bcnmafiamngcommon.MngE000201002Caus, bcnmafiamngcommon.MngE000201002Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 블록체인 익스플로러 도메인
	urlDomain = bcnmafiamngmem.KltnTestNetDomain
	if !strings.ContainsAny(useConfig.SystemLogMode, bcncommon.SystemLogDebug) {
		urlDomain = bcnmafiamngmem.KltnMainNetDomain
	}
	urlPrefix = urlDomain + bcnmafiamngmem.BlkchnExplrKltnTnPathPrefix + bcnmafiamngmem.TrnsIdPrefix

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
								`, urlPrefix, bcnmafiamngmem.BlkchnExplrKltnMnPathSuffix).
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
		enc = enc.NewErrNCode("MmbMgntMafCrdListInq --> Scan(&mmbMafCrdList)", bcnmafiamngcommon.MngE000201003, bcnmafiamngcommon.MngE000201003Caus, bcnmafiamngcommon.MngE000201003Msg, err)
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

		urlDomain, urlPrefix string
	)

	// 회원정보 조회
	crdValid = db.Where(`mmb_no = ?`, pRequest.MmbNo).Limit(1).Find(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewErrNCode("MmbMgntMafCrdTrscListInq --> Find(&mmbInfo)", bcnmafiamngcommon.MngE000201001, bcnmafiamngcommon.MngE000201001Caus, bcnmafiamngcommon.MngE000201001Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewErrNCode("MmbMgntMafCrdTrscListInq --> Find(&mmbInfo)", bcnmafiamngcommon.MngE000201002, bcnmafiamngcommon.MngE000201002Caus, bcnmafiamngcommon.MngE000201002Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 카드가 회원 소유인지 확인
	crdValid = db.Where(`cur_ownr_mmb_reg_id = ?`, mmbInfo.MmbRegId).Where(`nft_crd_no = ?`, pRequest.NftCrdNo).Limit(1).Find(&nftCrd)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewErrNCode("MmbMgntMafCrdTrscListInq --> Find(&nftCrd)", bcnmafiamngcommon.MngE000201009, bcnmafiamngcommon.MngE000201009Caus, bcnmafiamngcommon.MngE000201009Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		crdValid = nil
		// 유효한 카드인지 확인
		crdValid = db.Where(`nft_crd_no = ?`, pRequest.NftCrdNo).Limit(1).Find(&nftCrd)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewErrNCode("MmbMgntMafCrdTrscListInq --> Find(&nftCrd)", bcnmafiamngcommon.MngE000201009, bcnmafiamngcommon.MngE000201009Caus, bcnmafiamngcommon.MngE000201009Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			enc = enc.NewErrNCode("MmbMgntMafCrdTrscListInq --> Find(&nftCrd)", bcnmafiamngcommon.MngE000201010, bcnmafiamngcommon.MngE000201010Caus, bcnmafiamngcommon.MngE000201010Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		// 해당 회원의 소유가 아님
		enc = enc.NewErrNCode("MmbMgntMafCrdTrscListInq --> Find(&nftCrd)", bcnmafiamngcommon.MngE000201011, bcnmafiamngcommon.MngE000201011Caus, bcnmafiamngcommon.MngE000201011Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 블록체인 익스플로러 도메인
	urlDomain = bcnmafiamngmem.KltnTestNetDomain
	if !strings.ContainsAny(useConfig.SystemLogMode, bcncommon.SystemLogDebug) {
		urlDomain = bcnmafiamngmem.KltnMainNetDomain
	}
	urlPrefix = urlDomain + bcnmafiamngmem.BlkchnExplrKltnTnPathPrefix + bcnmafiamngmem.TrnsIdPrefix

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
								`, urlPrefix, bcnmafiamngmem.BlkchnExplrKltnMnPathSuffix, urlPrefix, bcnmafiamngmem.BlkchnExplrKltnMnPathSuffix).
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
		enc = enc.NewErrNCode("MmbMgntMafCrdTrscListInq --> Scan(&mmbMafCrdTrscList)", bcnmafiamngcommon.MngE000201014, bcnmafiamngcommon.MngE000201014Caus, bcnmafiamngcommon.MngE000201014Msg, err)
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
		enc = enc.NewErrNCode("MmbMgntCrdGftTrscListInq --> Find(&mmbInfo)", bcnmafiamngcommon.MngE000201001, bcnmafiamngcommon.MngE000201001Caus, bcnmafiamngcommon.MngE000201001Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewErrNCode("MmbMgntCrdGftTrscListInq --> Find(&mmbInfo)", bcnmafiamngcommon.MngE000201002, bcnmafiamngcommon.MngE000201002Caus, bcnmafiamngcommon.MngE000201002Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 카드가 회원 소유인지 확인
	crdValid = db.Where(`cur_ownr_mmb_reg_id = ?`, mmbInfo.MmbRegId).Where(`nft_crd_no = ?`, pRequest.NftCrdNo).Limit(1).Find(&nftCrd)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewErrNCode("MmbMgntCrdGftTrscListInq --> Find(&nftCrd)", bcnmafiamngcommon.MngE000201009, bcnmafiamngcommon.MngE000201009Caus, bcnmafiamngcommon.MngE000201009Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		crdValid = nil
		// 유효한 카드인지 확인
		crdValid = db.Where(`nft_crd_no = ?`, pRequest.NftCrdNo).Limit(1).Find(&nftCrd)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewErrNCode("MmbMgntCrdGftTrscListInq --> Find(&nftCrd)", bcnmafiamngcommon.MngE000201009, bcnmafiamngcommon.MngE000201009Caus, bcnmafiamngcommon.MngE000201009Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			enc = enc.NewErrNCode("MmbMgntCrdGftTrscListInq --> Find(&nftCrd)", bcnmafiamngcommon.MngE000201010, bcnmafiamngcommon.MngE000201010Caus, bcnmafiamngcommon.MngE000201010Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		// 해당 회원의 소유가 아님
		enc = enc.NewErrNCode("MmbMgntCrdGftTrscListInq --> Find(&nftCrd)", bcnmafiamngcommon.MngE000201011, bcnmafiamngcommon.MngE000201011Caus, bcnmafiamngcommon.MngE000201011Msg, err)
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
			pRequest.GftTrscEnddt = srvrTime.Format(bcnmafiamngmem.DateFormatForView)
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
		enc = enc.NewErrNCode("MmbMgntCrdGftTrscListInq --> Scan(&mmbMafCrdGftTrscList)", bcnmafiamngcommon.MngE000201015, bcnmafiamngcommon.MngE000201015Caus, bcnmafiamngcommon.MngE000201015Msg, err)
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
		enc = enc.NewErrNCode("MmbMgntCrdStkHistListInq --> Find(&mmbInfo)", bcnmafiamngcommon.MngE000201001, bcnmafiamngcommon.MngE000201001Caus, bcnmafiamngcommon.MngE000201001Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewErrNCode("MmbMgntCrdStkHistListInq --> Find(&mmbInfo)", bcnmafiamngcommon.MngE000201002, bcnmafiamngcommon.MngE000201002Caus, bcnmafiamngcommon.MngE000201002Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 카드가 회원 소유인지 확인
	crdValid = db.Where(`cur_ownr_mmb_reg_id = ?`, mmbInfo.MmbRegId).Where(`nft_crd_no = ?`, pRequest.NftCrdNo).Limit(1).Find(&nftCrd)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewErrNCode("MmbMgntCrdStkHistListInq --> Find(&nftCrd)", bcnmafiamngcommon.MngE000201009, bcnmafiamngcommon.MngE000201009Caus, bcnmafiamngcommon.MngE000201009Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		crdValid = nil
		// 유효한 카드인지 확인
		crdValid = db.Where(`nft_crd_no = ?`, pRequest.NftCrdNo).Limit(1).Find(&nftCrd)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewErrNCode("MmbMgntCrdStkHistListInq --> Find(&nftCrd)", bcnmafiamngcommon.MngE000201009, bcnmafiamngcommon.MngE000201009Caus, bcnmafiamngcommon.MngE000201009Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			enc = enc.NewErrNCode("MmbMgntCrdStkHistListInq --> Find(&nftCrd)", bcnmafiamngcommon.MngE000201010, bcnmafiamngcommon.MngE000201010Caus, bcnmafiamngcommon.MngE000201010Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		// 해당 회원의 소유가 아님
		enc = enc.NewErrNCode("MmbMgntCrdStkHistListInq --> Find(&nftCrd)", bcnmafiamngcommon.MngE000201011, bcnmafiamngcommon.MngE000201011Caus, bcnmafiamngcommon.MngE000201011Msg, err)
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
			enc = enc.NewErrNCode("MmbMgntCrdStkHistListInq --> Scan(&stCds)", bcnmafiamngcommon.MngE000201006, bcnmafiamngcommon.MngE000201006Caus, bcnmafiamngcommon.MngE000201006Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			enc = enc.NewErrNCode("MmbMgntCrdStkHistListInq --> Scan(&stCds)", bcnmafiamngcommon.MngE000201007, bcnmafiamngcommon.MngE000201007Caus, bcnmafiamngcommon.MngE000201007Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		crdValid = nil

		// NFT카드스테이킹상태코드 유효성 검사
		if !utility.ContainsString(stCds, pRequest.NftCrdStkStCd) {
			enc = enc.NewErrNCode("MmbMgntMmbInfoSave --> ContainsString", bcnmafiamngcommon.MngE000201013, bcnmafiamngcommon.MngE000201013Caus, bcnmafiamngcommon.MngE000201013Msg, errors.New("pRequest.NftCrdStkStCd : "+pRequest.NftCrdStkStCd))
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
			enc = enc.NewErrNCode("MmbMgntCrdStkHistListInq --> Scan(&stCds)", bcnmafiamngcommon.MngE000201006, bcnmafiamngcommon.MngE000201006Caus, bcnmafiamngcommon.MngE000201006Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			enc = enc.NewErrNCode("MmbMgntCrdStkHistListInq --> Scan(&stCds)", bcnmafiamngcommon.MngE000201007, bcnmafiamngcommon.MngE000201007Caus, bcnmafiamngcommon.MngE000201007Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		crdValid = nil

		// 스테이킹이력기간검색구분코드 유효성 검사
		if !utility.ContainsString(stCds, pRequest.StkHistTrmSrchDvCd) {
			enc = enc.NewErrNCode("MmbMgntMmbInfoSave --> ContainsString", bcnmafiamngcommon.MngE000201012, bcnmafiamngcommon.MngE000201012Caus, bcnmafiamngcommon.MngE000201012Msg, errors.New("pRequest.StkHistTrmSrchDvCd : "+pRequest.StkHistTrmSrchDvCd))
			return reply, false, enc.Code(), enc.Msg()
		}

		// DB 시간 조회
		srvrTime, _ = utility.GetSrvrTime(db)

		// 시작일이 비어있다면 오늘날짜로, 아울러 종료일도 함께 오늘날짜로
		if len(pRequest.StkTrmStrdt) < 1 {
			pRequest.StkTrmStrdt = srvrTime.Format(bcnmafiamngmem.DateFormatForView)
			pRequest.StkTrmEnddt = srvrTime.Format(bcnmafiamngmem.DateFormatForView)
		}
		// 종료일이 비어있다면 오늘날짜로
		if len(pRequest.StkTrmEnddt) < 1 {
			pRequest.StkTrmEnddt = srvrTime.Format(bcnmafiamngmem.DateFormatForView)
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
		enc = enc.NewErrNCode("MmbMgntCrdStkHistListInq --> Scan(&mmbMafCrdStkHistList)", bcnmafiamngcommon.MngE000201016, bcnmafiamngcommon.MngE000201016Caus, bcnmafiamngcommon.MngE000201016Msg, err)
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
		enc = enc.NewErrNCode("MmbMgntCrdStkRwrdListInq --> Find(&mmbInfo)", bcnmafiamngcommon.MngE000201001, bcnmafiamngcommon.MngE000201001Caus, bcnmafiamngcommon.MngE000201001Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewErrNCode("MmbMgntCrdStkRwrdListInq --> Find(&mmbInfo)", bcnmafiamngcommon.MngE000201002, bcnmafiamngcommon.MngE000201002Caus, bcnmafiamngcommon.MngE000201002Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	crdValid = nil

	// 카드가 회원 소유인지 확인
	crdValid = db.Where(`cur_ownr_mmb_reg_id = ?`, mmbInfo.MmbRegId).Where(`nft_crd_no = ?`, pRequest.NftCrdNo).Limit(1).Find(&nftCrd)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewErrNCode("MmbMgntCrdStkRwrdListInq --> Find(&nftCrd)", bcnmafiamngcommon.MngE000201009, bcnmafiamngcommon.MngE000201009Caus, bcnmafiamngcommon.MngE000201009Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}
	if crdValid.RowsAffected < 1 {
		crdValid = nil
		// 유효한 카드인지 확인
		crdValid = db.Where(`nft_crd_no = ?`, pRequest.NftCrdNo).Limit(1).Find(&nftCrd)
		err = crdValid.Error
		if err != nil {
			enc = enc.NewErrNCode("MmbMgntCrdStkRwrdListInq --> Find(&nftCrd)", bcnmafiamngcommon.MngE000201009, bcnmafiamngcommon.MngE000201009Caus, bcnmafiamngcommon.MngE000201009Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		if crdValid.RowsAffected < 1 {
			enc = enc.NewErrNCode("MmbMgntCrdStkRwrdListInq --> Find(&nftCrd)", bcnmafiamngcommon.MngE000201010, bcnmafiamngcommon.MngE000201010Caus, bcnmafiamngcommon.MngE000201010Msg, err)
			return reply, false, enc.Code(), enc.Msg()
		}
		// 해당 회원의 소유가 아님
		enc = enc.NewErrNCode("MmbMgntCrdStkRwrdListInq --> Find(&nftCrd)", bcnmafiamngcommon.MngE000201011, bcnmafiamngcommon.MngE000201011Caus, bcnmafiamngcommon.MngE000201011Msg, err)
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
	//		pRequest.StkRwrdTrmEnddt = srvrTime.Format(bcnmafiamngmem.DateFormatForView)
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
		enc = enc.NewErrNCode("MmbMgntCrdStkRwrdListInq --> Scan(&stkRwrdHistList)", bcnmafiamngcommon.MngE000201017, bcnmafiamngcommon.MngE000201017Caus, bcnmafiamngcommon.MngE000201017Msg, err)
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

		mmbInfo dbmlmafiamem.MmbInfo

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
		Model(&mmbInfo).
		Joins(`inner join mmb_ntry_cart mnc
					on mi.mmb_reg_id = mnc.mmb_reg_id
					and mnc.mmb_reg_id = ?`, pRequest.MmbNo).
		Joins(`inner join cart c
					on c.cart_reg_id = mnc.cart_reg_id`).
		Joins(`inner join com_cd_info ccist
					on ccist.com_cd = mnc.cart_ntry_st_cd`).
		Joins(`inner join com_cd_info ccigrd
					on ccigrd.com_cd = mnc.cart_mmb_grd_cd`)
	err = crdValid.Scan(&carts).Error
	if err != nil {
		enc = enc.NewErrNCode("MmbMgntCartListInq --> Scan(&stkRwrdHistList)", bcnmafiamngcommon.MngE000201018, bcnmafiamngcommon.MngE000201018Caus, bcnmafiamngcommon.MngE000201018Msg, err)
		return reply, false, enc.Code(), enc.Msg()
	}

	reply.CartList = carts

	return reply, true, "", ""
}

// MmbMgntCartDtlsInfoInq : W-MNG-MEM-03-002 회원 관리 카르텔 상세 정보 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCartDtlsInfoInqReq
// @Return bmlmafiamngmem.MmbMgntCartDtlsInfoInqReply, bool, string, string
func MmbMgntCartDtlsInfoInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCartDtlsInfoInqReq) (bmlmafiamngmem.MmbMgntCartDtlsInfoInqReply, bool, string, string) {
	var (
		reply bmlmafiamngmem.MmbMgntCartDtlsInfoInqReply
	)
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
	)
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
	)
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
	)
	return reply, true, "", ""
}

// MmbMgntBltnatclMvg : W-MNG-MEM-04-004 회원 관리 게시글 이동
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntBltnatclMvgReq
// @Return bmlmafiamngmem.MmbMgntBltnatclMvgReply, bool, string, string
func MmbMgntBltnatclMvg(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntBltnatclMvgReq) (bmlmafiamngmem.MmbMgntBltnatclMvgReply, bool, string, string) {
	var (
		reply bmlmafiamngmem.MmbMgntBltnatclMvgReply
	)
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
	)
	return reply, true, "", ""
}

// MmbMgntBltnatclComentListInq : W-MNG-MEM-04-006 회원 관리 게시글 댓글 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntBltnatclComentListInqReq
// @Return bmlmafiamngmem.MmbMgntBltnatclComentListInqReply, bool, string, string
func MmbMgntBltnatclComentListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntBltnatclComentListInqReq) (bmlmafiamngmem.MmbMgntBltnatclComentListInqReply, bool, string, string) {
	var (
		reply bmlmafiamngmem.MmbMgntBltnatclComentListInqReply
	)
	return reply, true, "", ""
}

// MmbMgntBltnatclVotInfoInq : W-MNG-MEM-04-007 회원 관리 게시글 투표 정보 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntBltnatclVotInfoInqReq
// @Return bmlmafiamngmem.MmbMgntBltnatclVotInfoInqReply, bool, string, string
func MmbMgntBltnatclVotInfoInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntBltnatclVotInfoInqReq) (bmlmafiamngmem.MmbMgntBltnatclVotInfoInqReply, bool, string, string) {
	var (
		reply bmlmafiamngmem.MmbMgntBltnatclVotInfoInqReply
	)
	return reply, true, "", ""
}

// MmbMgntCartBltnatclScorHist : W-MNG-MEM-05-001 회원 관리 카르텔 게시글 점수 취득 이력 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCartBltnatclScorHistReq
// @Return bmlmafiamngmem.MmbMgntCartBltnatclScorHistReply, bool, string, string
func MmbMgntCartBltnatclScorHist(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntCartBltnatclScorHistReq) (bmlmafiamngmem.MmbMgntCartBltnatclScorHistReply, bool, string, string) {
	var (
		reply bmlmafiamngmem.MmbMgntCartBltnatclScorHistReply
	)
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
	)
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
	)
	return reply, true, "", ""
}

// MmbMgntWltTrscListInq : W-MNG-MEM-06-003 회원 관리 지갑 거래 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntWltTrscListInqReq
// @Return bmlmafiamngmem.MmbMgntWltTrscListInqReply, bool, string, string
func MmbMgntWltTrscListInq(db *gorm.DB, pAdmnInfo bmlmafiamnglgn.AdmnInfo, pRequest *bmlmafiamngmem.MmbMgntWltTrscListInqReq) (bmlmafiamngmem.MmbMgntWltTrscListInqReply, bool, string, string) {
	var (
		reply bmlmafiamngmem.MmbMgntWltTrscListInqReply
	)
	return reply, true, "", ""
}
