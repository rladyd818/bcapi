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
