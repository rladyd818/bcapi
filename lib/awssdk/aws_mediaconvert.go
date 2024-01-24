package awssdk

import (
	"context"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/mediaconvert"
	"github.com/pkg/errors"
)

type MediaConvertClient struct {
	client *mediaconvert.Client
}

type JobInfo struct {
	JobId  string
	JobSt  string
	ErrCd  int32
	ErrMsg string
	Regdt  string
}

func NewMediaConvertClient() (*MediaConvertClient, error) {
	cfg, err := getAwsConfig()
	if err != nil {
		return nil, errors.Wrap(err, "GetAwsConfig error")
	}

	client := mediaconvert.NewFromConfig(cfg)

	return &MediaConvertClient{client: client}, nil
}

func (c *MediaConvertClient) GetJob(jobId string) (JobInfo, error) {
	getJobInput := &mediaconvert.GetJobInput{
		Id: aws.String(jobId),
	}

	getJobOutput, err := c.client.GetJob(context.Background(), getJobInput)
	if err != nil {
		return JobInfo{}, errors.Wrap(err, "GetJob error")
	}

	var jobInfo JobInfo
	jobInfo.JobId = jobId
	jobInfo.JobSt = string(getJobOutput.Job.Status)
	jobInfo.Regdt = getJobOutput.Job.CreatedAt.Format("2006-01-02 15:04:05")

	if getJobOutput.Job.ErrorCode != nil {
		jobInfo.ErrCd = *getJobOutput.Job.ErrorCode
	}
	if getJobOutput.Job.ErrorMessage != nil {
		jobInfo.ErrMsg = *getJobOutput.Job.ErrorMessage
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

	_, err := c.client.CancelJob(context.Background(), cancelJobInput)
	if err != nil {
		return errors.Wrap(err, "CancelJob error")
	}

	return nil
}
