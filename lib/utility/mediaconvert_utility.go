package utility

import (
	bmlcommon "bcapi/com/bizmodels/common"
	"encoding/json"
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/mediaconvert"
	"github.com/pkg/errors"
)

type MediaConvertClient struct {
	client *mediaconvert.MediaConvert
}

type JobInfo struct {
	JobId  string
	JobSt  string
	ErrCd  int64
	ErrMsg string
	Regdt  string
}

type MediaconvertAccessInfo struct {
	AccessKey       string `json:"access_key"`
	SecretAccessKey string `json:"secret_access_key"`
}

func NewMediaConvertClient() MediaConvertClient {
	var secrets MediaconvertAccessInfo
	value := GetSecretValue(GetSecretManagerClient(), bmlcommon.GetConfig().AwsMediaconvertInfo.SecretsName)
	if err := json.Unmarshal([]byte(value), &secrets); err != nil {
		return MediaConvertClient{}
	}

	sess := session.Must(session.NewSession(&aws.Config{
		Region:      aws.String(bmlcommon.GetConfig().AwsMediaconvertInfo.AwsRegion),
		Endpoint:    aws.String(bmlcommon.GetConfig().AwsMediaconvertInfo.ApiEndpoint),
		Credentials: credentials.NewStaticCredentials(secrets.AccessKey, secrets.SecretAccessKey, ""),
	}))
	c := mediaconvert.New(sess)

	return MediaConvertClient{
		client: c,
	}
}

func (c *MediaConvertClient) GetJob(jobId string) (JobInfo, error) {
	getJobInput := &mediaconvert.GetJobInput{
		Id: aws.String(jobId),
	}

	job, err := c.client.GetJob(getJobInput)
	if err != nil {
		return JobInfo{}, errors.Wrap(err, "GetJob error")
	}

	var jobInfo JobInfo
	jobInfo.JobId = jobId
	jobInfo.JobSt = *job.Job.Status
	jobInfo.Regdt = job.Job.CreatedAt.Format("2006-01-02 15:04:05")

	if job.Job.ErrorCode != nil {
		jobInfo.ErrCd = *job.Job.ErrorCode
	}
	if job.Job.ErrorMessage != nil {
		jobInfo.ErrMsg = *job.Job.ErrorMessage
	}

	return jobInfo, nil
}

// CancelJob 작업 취소는 변환하기 전 작업 대기열에 있는 경우 취소가 되는 것으로 파악됨.
// 영상이 s3 버킷에 업로드되면 거의 실시간으로 작업생성과 변환이 시작됨. 만약 아주 많은 변환 대기열이 있는 경우는 유효할 수 있을 것으로 보입
// reference - https://docs.aws.amazon.com/cli/latest/reference/mediaconvert/cancel-job.html
func (c *MediaConvertClient) CancelJob(jobId string) error {
	cancelJobInput := &mediaconvert.CancelJobInput{
		Id: aws.String(jobId),
	}

	_, err := c.client.CancelJob(cancelJobInput)
	if err != nil {
		return errors.Wrap(err, "CancelJob error")
	}

	return nil
}
