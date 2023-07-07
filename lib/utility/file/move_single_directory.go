package file

import (
	"bcapi/lib/utility"
	"errors"
	"fmt"
	"strings"
)

const (
	backupDirName  = "backup"
	workingDirName = "working"

	ActionTypeDel  FilAction = "DELETE"
	ActionTypeKeep FilAction = "KEEP"
	ActionTypeMove FilAction = "MOVE"
)

// FilAction 이동 행위 : 이동, 유지, 삭제
type FilAction string

func NewS3InfoForUpdateSingleDir(bucketName string) (s *S3InfoForUpdateSingleDir) {
	var s3Info *utility.S3Info

	// s3 설정
	s3Info = utility.NewS3InfoByKey(bucketName)

	s = &S3InfoForUpdateSingleDir{
		S3Info: s3Info,
	}

	return
}

type S3InfoForUpdateSingleDir struct {
	S3Info         *utility.S3Info
	IsBackup       bool           // 백업디렉토리에 백업되었는지 여부 - 즉, 파일 이동이 시작되었다는 의미로써 오류시 백업 필요하다는 그리고 복구할 수 있다는 의미임
	DestDir        string         // 목적지디렉토리 경로 (도메인, 파일 제외)
	DestBackupDir  string         // 목적지디렉토리의 백업디렉토리 경로 (도메인 제외)
	DestWorkingDir string         // 목적지디렉토리의 작업디렉토리 경로 (도메인 제외)
	MoveHistories  []*MoveHistory // 하나의 트랜잭션에서 여러 파일을 이동할 때 히스토리를 사용하여 실패시의 롤백을 대응
}

// MoveHistory 이동시 롤백을 위한 오브젝트 경로 히스토리. 대상은 임시파일일 수도 있고, 목적지에서 백업한 파일일 수도 있음. 서비스에서 수정인 경우 대상을 판별하여 설정해 줌.
type MoveHistory struct {
	Action     FilAction // 유지되어야 할 파일 여부.
	TargetUrl  string    // 대상(임시 또는 백업)디렉토리 full url
	TargetPath string    // 대상(임시 또는 백업)파일 경로 (도메인 제외)
	TargetDir  string    // 대상(임시 또는 백업)디렉토리 경로 (도메인, 파일 제외)
	DestUrl    string    // 목적지디렉토리 full url
	DestPath   string    // 목적지파일 경로 (도메인 제외)
}

// TODO 복사 후 삭제는 삭제가 오류가 나더라도 무시.
// 등록 : 임시디렉토리의 파일을 목적지디렉토리에 저장 후 임시디렉토리 파일 삭제
// 수정 : 삭제인 경우 목적지디렉토리에서 삭제. 목적지디렉토리의 파일 백업. 요청 파일이 임시파일인지 확인. 임시파일이면 목적지파일에 덮어씌우고, 임시파일이 아니면 백업파일을 복사
// 롤백가능한 파일업로드 절차
// 1. 프론트 -> 백엔드 : 임시디렉토리에 물리 파일 업로드. 임시디렉토리 주소 반환
// 2. 프론트 -> 백엔드 : 업로드된 임시디렉토리의 파일경로 저장 요청(카르텔 등록 요청, 프로필 이미지 변경 요청, 게시물 등록 요청 등)
// 	백엔드 : 서비스 로직 수행. 로직 수행시 DB에 저장할 주소는 임시디렉토리의 주소가 아닌 최종 목적지 주소를 MakeDestUrlMoveFileBefore() 에서 받아와서 DB에 저장.
// 			MakeDestUrlMoveFileBefore() 에서 작업할 모든 경로들을 MoveHistories 에 롤백을 위하여 적재
// 	백엔드 : 임시디렉토리의 파일을 작업디렉토리에 복사. 다수의 파일 이동 필요시 MoveFile() 를 루프로 처리
// 	백엔드 : 이동 프로세스 종료. 백업디렉토리에 목적지디렉토리 파일을 모두 복제 후 목적지디렉토리 파일 모두 삭제. 작업디렉토리의 모든 파일을 목적지디렉토리로 복사. 임시디렉토리 및 작업디렉토리의 모든 파일 및 해당 디렉토리 삭제. MoveFileFinished()
// 			목적지디렉토리 -> 백업디렉토리 복사
// 			목적지디렉토리 삭제
// 			임시디렉토리 -> 목적지디렉토리 복사
// 			임시디렉토리, 백업디렉토리 삭제
// 	백엔드 : 오류시 롤백 - 목적지디렉토리의 파일을 임시디렉토리로 이동하여 롤백 MoveFileRollback()

// MakeDestUrlMoveFileBefore
// @Summary : 오브젝트 이동시 DB에 저장할 목적지 url 생성. 여기서의 모든 반환되는 문자열들은 한글을 고려하여 unescape 되어야 함.
// @Description : 대상 파일이 s3에 존재하는지 먼저 확인 후 오브젝트 이동 로직에 사용될 경로들 미리 설정
// @Param pTargetFileUrl string, pDestNameWithoutExt string, pDestDirs ...string
// pTargetFileUrl : "https://mafia-d-file.s3.ap-northeast-2.amazonaws.com/CM00700003/CA01000001/M6520914238443440563/random/스크린샷 2022-12-12 오전 11.06.03.png"
//
//	임시디렉토리가 아니고 목적지의 파일 일 수도 있음. 이는 수정되는 파일이 아니기 때문에 목적지의 파일을 그대로 사용해야 함.
//
// pDestDirs : 버킷네임을 지외한 복사 목적지의 경로의 디렉토리 명들
//
//	댓글 이미지의 경우 예시) 파일업로드코드,	카르텔번호,	게시번호,	게시물투표번호,	댓글번호
//
// @Return destFileUrl string, err error
func (s *S3InfoForUpdateSingleDir) MakeDestUrlMoveFileBefore(actionType FilAction, pTargetUrl string, pDestFileNameWithoutExt string, pDestDirs ...string) (destFileUrl string, err error) {
	var (
		tempPath, tempDir, tempFileName, destDir string
		exists                                   bool
		moveHistory                              *MoveHistory
	)

	moveHistory = &MoveHistory{}

	switch actionType {
	case ActionTypeMove:

		// 해당 파일 존재 유무 확인
		tempPath, tempDir, tempFileName, exists, err = s.S3Info.ExistsObject(pTargetUrl)
		if err != nil {
			return
		}
		if !exists {
			err = errors.New("target is not exists")
			return
		}

		// 목적지 디렉토리
		destDir = strings.Join(pDestDirs, "/")

		s.DestDir = destDir
		s.DestBackupDir = destDir + "/" + backupDirName
		s.DestWorkingDir = destDir + "/" + workingDirName

		// 파일 복제 최종 위치
		if len(pDestFileNameWithoutExt) > 0 {
			// 파일명을 파라미터로 받았다면, targetPath의 확장자를 추출하여 받은 파일명에 붙여주고 목적지로 설정
			targetPathSlice := strings.Split(pTargetUrl, ".")
			destFileUrl = destDir + "/" + pDestFileNameWithoutExt + "." + targetPathSlice[len(targetPathSlice)-1]
		} else {
			destFileUrl = destDir + "/" + tempFileName
		}

		moveHistory.TargetPath = tempPath
		moveHistory.TargetDir = tempDir + "/"
		moveHistory.DestUrl = s.S3Info.GetBucketDomainUri() + "/" + destFileUrl
		moveHistory.DestPath = destFileUrl
	case ActionTypeDel:
		// 삭제의 경우 대상의 path 만으로 처리
		moveHistory.TargetPath = strings.ReplaceAll(pTargetUrl, s.S3Info.GetBucketDomainUri()+"/", "")
	case ActionTypeKeep:
		// 유지의 경우 대상 파일을 백업할 수 있도록 설정
		moveHistory.DestUrl = pTargetUrl
		moveHistory.DestPath = strings.ReplaceAll(pTargetUrl, s.S3Info.GetBucketDomainUri()+"/", "")
		destFileUrl = moveHistory.DestPath
	default:
	}

	// 액션
	moveHistory.Action = actionType
	// 타겟
	moveHistory.TargetUrl = pTargetUrl

	// 히스토리에 적재 후 MoveFiles 에서 액션에 따라 일괄 처리됨
	s.MoveHistories = append(s.MoveHistories, moveHistory)

	//return url.PathUnescape(s.S3Info.GetBucketDomainUri() + "/" + destFileUrl)
	destFileUrl = s.S3Info.GetBucketDomainUri() + "/" + destFileUrl
	return
}

// MoveFiles :
// @Summary : s.MoveHistories 의 정보를 기준으로 파일들을 복사
// @Description : pTargetFileUrl의 파일 유무를 확인 후 pDestDirs 목적지로 복사
// @Param
// @Return success string, err error
func (s *S3InfoForUpdateSingleDir) MoveFiles() (success bool, err error) {
	var (
		delObjs []string
	)

	// 목적지 디렉토리의 모든 파일을 백업
	err = s.S3Info.CopyAllFilesDir(s.DestDir, s.DestBackupDir)
	if err != nil {
		return
	}

	// 백업하였기 때문에 이제 복구 가능
	s.IsBackup = true

	for _, v := range s.MoveHistories {

		switch v.Action {
		case ActionTypeDel:
			// 삭제되어야 할 파일이라면
			delObjs = append(delObjs, v.TargetPath)
		case ActionTypeMove:
			// 대상 파일들을 목적지 디렉토리로 복제
			_, err = s.S3Info.CopyObject(v.TargetPath, v.DestPath)
			if err != nil {
				return
			}
			// 대상 파일을 삭제 - 삭제 오류는 별도의 처리 하지 않음
			s.S3Info.DeleteObject(v.TargetUrl)
		case ActionTypeKeep:
			// 유지하는 경우 별도의 처리하지 않음. 위에서 이미 백업하였기 때문.
		}
	}

	// 삭제되어야 할 파일들 삭제 - 별도의 에러처리 없음
	if len(delObjs) > 0 {
		s.S3Info.DeleteObjects(delObjs)
	}

	success = true
	return
}

//// MoveFileFinished 이동된 오브젝트들의 임시파일 및 디렉토리를 삭제
//func (s *S3InfoForUpdateSingleDir) MoveFileFinished() (err error) {
//	var (
//		delObjs []string
//	)
//	// 삭제할 오브젝트들의 경로 배열 만들기
//	for _, v := range s.MoveHistories {
//		if len(v.TargetPath) > 0 {
//			delObjs = append(delObjs, v.TargetPath)
//			// 삭제할 디렉토리 추가 - 중복 회피
//			if len(v.TargetDir) > 0 && !ContainsStringInSlice(delObjs, v.TargetDir) {
//				delObjs = append(delObjs, v.TargetDir)
//			}
//		}
//	}
//	// 삭제
//	_, err = s.S3Info.DeleteObjects(delObjs)
//
//	return
//}

// MoveFileRollback 이동 실패시 히스토리를 기준으로 삭제된 파일 원복
func (s *S3InfoForUpdateSingleDir) MoveFileRollback() (err error) {
	var (
		filesInTarget []string
	)

	if len(s.DestDir) < 1 || len(s.DestBackupDir) < 1 {
		return errors.New(fmt.Sprint("복원에 필요한 정보 불충분", s.DestDir, s.DestBackupDir))
	}

	// pTargetPath 내의 파일목록 가져오기
	filesInTarget, err = s.S3Info.GetItems(s.DestDir + "/")
	if filesInTarget == nil || err != nil {
		return
	}
	if len(filesInTarget) < 1 {
		err = errors.New("해당 디렉토리 내에 이동할 대상 파일이 없습니다.")
		return
	}

	// 목적지의 파일을 삭제
	_, err = s.S3Info.DeleteObjects(filesInTarget)

	// 백업디렉토리에서 목적지 디렉토리로 이동
	_, err = s.S3Info.MoveAllObjectsInDirectory(s.DestBackupDir, s.DestDir)

	// TODO 원복하지 못했을 때 어떻게 할지 고민 필요

	return
}
