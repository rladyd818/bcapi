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
	StreamUrl        string
	StreamKey        string
	PlaybackEndpoint string
}

func IvsInit() *IvsInfo {
	return &IvsInfo{
		AwsIvsRegion: "ap-northeast-2",
		AwsAccessKey: "AKIARIOFCQYLUAGSZCAG",
		AwsSecretKey: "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",
		IvsClient:    &ivs.Client{},
	}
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
		//panic(err)
		return errors.New(err.Error())
	}
	i.IvsClient = ivs.NewFromConfig(cfg)
	return nil
}

func (i *IvsInfo) CreateIvsChannel(channelName string) (*IvsChannelInfo, error) {

	cci := &ivs.CreateChannelInput{
		LatencyMode: types.ChannelLatencyModeLowLatency,
		Name:        aws.String(channelName),
		Tags: map[string]string{
			"Environment": "loc",
			"Project":     "mafia",
			"Name":        channelName,
		},
	}

	cco, err := i.IvsClient.CreateChannel(context.Background(), cci)
	if err != nil {
		log.Printf("error: %v", err)
		return nil, errors.New(err.Error())
	}

	ivsChannelInfo := &IvsChannelInfo{
		StreamUrl:        *cco.Channel.IngestEndpoint,
		StreamKey:        *cco.StreamKey.Value,
		PlaybackEndpoint: *cco.Channel.PlaybackUrl,
	}

	return ivsChannelInfo, nil
}

func GetIvsChannelArn(channelName string) (string, error) {

	ivsInfo := IvsInit()
	if err := ivsInfo.SetConfigByKey(); err != nil {
		log.Println("GetChannelArn -> SetConfigByKey -> ivsInfo :", ivsInfo)
		return "", err
	}

	input := &ivs.ListChannelsInput{
		FilterByName: aws.String(channelName),
	}

	output, err := ivsInfo.IvsClient.ListChannels(context.Background(), input)
	if err != nil || len(output.Channels) != 1 {
		log.Println("GetChannelArn -> ListChannels -> len(output):", len(output.Channels))
		return "", errors.New(channelName + " find error..")
	}

	return *output.Channels[0].Arn, nil
}
