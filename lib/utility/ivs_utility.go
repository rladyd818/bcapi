package utility

import (
	"context"
	"errors"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/ivs"
	"github.com/aws/aws-sdk-go-v2/service/ivs/types"
	"log"
)

type IvsInfo struct {
	AwsIvsRegion string
	AwsAccessKey string
	AwsSecretKey string
	IvsClient    *ivs.Client
}

type IvsChannelInfo struct {
	IngestEndpoint   string
	StreamKey        string
	PlaybackEndpoint string
}

func IvsInit() *IvsInfo {

	i := &IvsInfo{
		AwsIvsRegion: useConfig.AwsIvsRegion,
		AwsAccessKey: useConfig.AwsIvsAccessKey,
		AwsSecretKey: useConfig.AwsIvsSecretKey,
		IvsClient:    &ivs.Client{},
	}

	if err := i.SetConfigByKey(); err != nil {
		log.Println("IvsInit -> SetConfigByKey -> ivsInfo :", i)
		return nil
	}

	return i
}

// SetConfigByKey key를 활용해서 Client 생성
func (i *IvsInfo) SetConfigByKey() error {
	creds := credentials.NewStaticCredentialsProvider(i.AwsAccessKey, i.AwsSecretKey, "")
	cfg, err := config.LoadDefaultConfig(context.TODO(),
		config.WithCredentialsProvider(creds),
		config.WithRegion(i.AwsIvsRegion),
	)
	if err != nil {
		log.Printf("error: %v", err)
		// panic(err)
		return errors.New(err.Error())
	}
	i.IvsClient = ivs.NewFromConfig(cfg)
	return nil
}

func (i *IvsInfo) CreateIvsChannel(channelName string, info string) (*IvsChannelInfo, error) {

	cci := &ivs.CreateChannelInput{
		LatencyMode: types.ChannelLatencyModeLowLatency,
		Name:        aws.String(channelName),
		Authorized:  true,
		Tags: map[string]string{
			"Environment": useConfig.SystemRunMode,
			"Project":     useConfig.SystemMode,
			"Name":        channelName,
			"info":        info,
		},
	}

	cco, err := i.IvsClient.CreateChannel(context.Background(), cci)
	if err != nil {
		log.Printf("error: %v", err)
		return nil, errors.New(err.Error())
	}

	ivsChannelInfo := &IvsChannelInfo{
		IngestEndpoint:   *cco.Channel.IngestEndpoint,
		PlaybackEndpoint: *cco.Channel.PlaybackUrl,
		StreamKey:        *cco.StreamKey.Value,
	}

	return ivsChannelInfo, nil
}

func (i *IvsInfo) GetChannelInfo(arn string) (*IvsChannelInfo, error) {

	getChannelInput := &ivs.GetChannelInput{
		Arn: aws.String(arn),
	}

	getChannelOutput, err := i.IvsClient.GetChannel(context.Background(), getChannelInput)
	if err != nil {
		log.Printf("error: %v", err)
		return nil, errors.New(err.Error())
	}

	ivsChannelInfo := &IvsChannelInfo{
		IngestEndpoint:   *getChannelOutput.Channel.IngestEndpoint,
		PlaybackEndpoint: *getChannelOutput.Channel.PlaybackUrl,
	}

	return ivsChannelInfo, nil
}

func (i *IvsInfo) DeleteIvsChannel(channelName string) error {

	arn, err := i.GetIvsChannelArn(channelName)

	input := &ivs.DeleteChannelInput{
		Arn: aws.String(arn),
	}

	_, err = i.IvsClient.DeleteChannel(context.Background(), input)
	if err != nil {
		log.Printf("error: %v", err)
		return err
	}

	return nil
}

func (i *IvsInfo) GetIvsChannelArn(channelName string) (string, error) {

	input := &ivs.ListChannelsInput{
		FilterByName: aws.String(channelName),
	}

	output, err := i.IvsClient.ListChannels(context.Background(), input)
	if err != nil || output == nil {
		log.Println("GetIvsChannelArn -> ListChannels -> len(output):", len(output.Channels))
		return "", errors.New(channelName + " find error..")
	}

	return *output.Channels[0].Arn, nil
}

func (i *IvsInfo) NewStreamKey(channelArn string) (string, error) {

	listStreamKeysInput := &ivs.ListStreamKeysInput{
		ChannelArn: aws.String(channelArn),
	}

	listStreamKeysOutput, err := i.IvsClient.ListStreamKeys(context.Background(), listStreamKeysInput)
	if err != nil {
		log.Println("NewStreamKey -> ListStreamKeys", "err: ", err)
		return "", errors.New("fail to create new stream key")
	}

	if len(listStreamKeysOutput.StreamKeys) != 0 {
		log.Println("NewStreamKey -> ListStreamKeys ", "stream key already exists. delete first")
		return "", errors.New("fail to create new stream key")
	}

	createStreamKeyInput := &ivs.CreateStreamKeyInput{
		ChannelArn: aws.String(channelArn),
	}

	createStreamKeyOutput, err := i.IvsClient.CreateStreamKey(context.Background(), createStreamKeyInput)
	if err != nil || createStreamKeyOutput == nil {
		log.Println("NewStreamKey -> CreateStreamKey", "err: ", err)
		return "", errors.New("fail to create new stream key")
	}

	return *createStreamKeyOutput.StreamKey.Value, nil

}

func (i *IvsInfo) StopStream(channelArn string) error {

	listStreamKeysInput := &ivs.ListStreamKeysInput{
		ChannelArn: aws.String(channelArn),
	}

	listStreamKeysOutput, err := i.IvsClient.ListStreamKeys(context.Background(), listStreamKeysInput)
	if err != nil {
		log.Println("StopStream -> ListStreamKeys", "err: ", err)
		return errors.New("fail to stop stream key")
	}

	if len(listStreamKeysOutput.StreamKeys) == 0 {
		log.Println("StopStream", "this channel doesn't have stream key, ", channelArn)
		return errors.New("fail to stop stream key")
	}

	deleteStreamKeyInput := &ivs.DeleteStreamKeyInput{
		Arn: listStreamKeysOutput.StreamKeys[0].Arn,
	}

	deleteStreamKeyOutput, err := i.IvsClient.DeleteStreamKey(context.Background(), deleteStreamKeyInput)
	if err != nil || deleteStreamKeyOutput == nil {
		log.Println("StopStream -> DeleteStreamKey", "err: ", err)
		return errors.New("fail to stop stream key")
	}

	stopStreamInput := &ivs.StopStreamInput{
		ChannelArn: aws.String(channelArn),
	}

	_, err = i.IvsClient.StopStream(context.Background(), stopStreamInput)
	if err != nil {
		log.Println("StopStream -> StopStream", "err: ", err)
		return errors.New("fail to stop video stream")
	}

	return nil
}
