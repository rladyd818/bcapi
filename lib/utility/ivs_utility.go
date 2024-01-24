package utility

import (
	bmlcommon "bcapi/com/bizmodels/common"
	"context"
	"errors"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/ivs"
	"github.com/aws/aws-sdk-go-v2/service/ivs/types"
	"github.com/aws/aws-sdk-go-v2/service/ivsrealtime"
	"github.com/aws/smithy-go"
	"log"
	"strings"
	"time"
)

type IvsInfo struct {
	AwsIvsRegion string
	AwsAccessKey string
	AwsSecretKey string
}

type IvsClient struct {
	IClient   *ivs.Client         // ivs channel 클라이언트
	IrtClient *ivsrealtime.Client // ivs stage 클라이언트
}

type IvsChannelInfo struct {
	ChannelArn     string
	IngestEndpoint string
	StreamKey      string
	StreamKeyArn   string
	PlaybackUrl    string
}

type Stream struct {
	Health      types.StreamHealth
	State       types.StreamState
	PlaybackUrl string
	StartTime   time.Time
	StreamId    string
}

type StreamKey struct {
	StreamKeyArn string
	ChannelArn   string
	Value        string
}

type IvsStageInfo struct {
	StageArn string
}

type ParticipantToken struct {
	Token         string
	ParticipantId string
}

func IvsInit() *IvsClient {

	i := &IvsInfo{
		AwsIvsRegion: bmlcommon.GetConfig().AwsIvsRegion,
		AwsAccessKey: bmlcommon.GetConfig().AwsIvsAccessKey,
		AwsSecretKey: bmlcommon.GetConfig().AwsIvsSecretKey,
	}

	cfg, err := i.GetConfigByKey()
	if err != nil {
		log.Printf("error: %v", err)
		return nil
	}

	return &IvsClient{
		ivs.NewFromConfig(cfg),
		ivsrealtime.NewFromConfig(cfg)}
}

// GetConfigByKey key를 활용해서 Client 생성
func (i *IvsInfo) GetConfigByKey() (aws.Config, error) {
	creds := credentials.NewStaticCredentialsProvider(i.AwsAccessKey, i.AwsSecretKey, "")
	cfg, err := config.LoadDefaultConfig(context.TODO(),
		config.WithCredentialsProvider(creds),
		config.WithRegion(i.AwsIvsRegion),
	)
	if err != nil {
		log.Printf("error: %v", err)
		// panic(err)
		return aws.Config{}, errors.New(err.Error())
	}

	return cfg, nil
}

func (i *IvsClient) CreateChannel(channelName string) (IvsChannelInfo, error) {

	createChannelInput := &ivs.CreateChannelInput{
		LatencyMode: types.ChannelLatencyModeLowLatency,
		Name:        aws.String(channelName),
		Authorized:  true,
		Tags: map[string]string{
			"Environment": bmlcommon.GetConfig().SystemRunMode,
			"Project":     bmlcommon.GetConfig().SystemMode,
			"Name":        channelName,
		},
	}

	createChannelOutput, err := i.IClient.CreateChannel(context.Background(), createChannelInput)
	if err != nil {
		log.Printf("error: %v", err)
		return IvsChannelInfo{}, err
	}

	ivsChannelInfo := IvsChannelInfo{
		ChannelArn:     *createChannelOutput.Channel.Arn,
		IngestEndpoint: *createChannelOutput.Channel.IngestEndpoint,
		PlaybackUrl:    *createChannelOutput.Channel.PlaybackUrl,
		StreamKey:      *createChannelOutput.StreamKey.Value,
		StreamKeyArn:   *createChannelOutput.StreamKey.Arn,
	}

	return ivsChannelInfo, nil
}

func (i *IvsClient) DeleteChannel(channelArn string) error {

	deleteChannelInput := &ivs.DeleteChannelInput{
		Arn: aws.String(channelArn),
	}

	_, err := i.IClient.DeleteChannel(context.Background(), deleteChannelInput)
	if err != nil {
		log.Printf("error: %v", err)
		return err
	}

	return nil
}

func (i *IvsClient) GetChannel(channelArn string) (IvsChannelInfo, error) {

	getChannelInput := &ivs.GetChannelInput{
		Arn: aws.String(channelArn),
	}

	getChannelOutput, err := i.IClient.GetChannel(context.Background(), getChannelInput)
	if err != nil {
		log.Printf("error: %v", err)
		return IvsChannelInfo{}, errors.New(err.Error())
	}

	ivsChannelInfo := IvsChannelInfo{
		ChannelArn:     *getChannelOutput.Channel.Arn,
		IngestEndpoint: *getChannelOutput.Channel.IngestEndpoint,
		PlaybackUrl:    *getChannelOutput.Channel.PlaybackUrl,
	}

	return ivsChannelInfo, nil
}

func (i *IvsClient) CreateStreamKey(channelArn string) (StreamKey, error) {

	createStreamKeyInput := &ivs.CreateStreamKeyInput{
		ChannelArn: aws.String(channelArn),
	}

	createStreamKeyOutput, err := i.IClient.CreateStreamKey(context.Background(), createStreamKeyInput)
	if err != nil {
		log.Printf("error: %v", err)
		return StreamKey{}, err
	}

	streamKeyInfo := StreamKey{
		StreamKeyArn: *createStreamKeyOutput.StreamKey.Arn,
		ChannelArn:   *createStreamKeyOutput.StreamKey.ChannelArn,
		Value:        *createStreamKeyOutput.StreamKey.Value,
	}

	return streamKeyInfo, nil
}

func (i *IvsClient) DeleteStreamKey(streamKeyArn string) error {

	deleteStreamKeyInput := &ivs.DeleteStreamKeyInput{
		Arn: aws.String(streamKeyArn),
	}

	_, err := i.IClient.DeleteStreamKey(context.Background(), deleteStreamKeyInput)
	if err != nil {
		log.Printf("error: %v", err)
		return err
	}

	return nil
}

func (i *IvsClient) StopStream(channelArn string) error {

	stopStreamInput := &ivs.StopStreamInput{
		ChannelArn: aws.String(channelArn),
	}

	_, err := i.IClient.StopStream(context.Background(), stopStreamInput)
	if err != nil {
		return err
	}

	return nil
}

func (i *IvsClient) CreateStage(stageName string) (IvsStageInfo, error) {

	createStageInput := &ivsrealtime.CreateStageInput{
		Name: aws.String(stageName),
	}

	createStageOutput, err := i.IrtClient.CreateStage(context.Background(), createStageInput)
	if err != nil {
		return IvsStageInfo{}, err
	}

	stage := IvsStageInfo{
		StageArn: *createStageOutput.Stage.Arn,
	}

	return stage, nil
}

func (i *IvsClient) DeleteStage(stageArn string) error {

	deleteStageInput := &ivsrealtime.DeleteStageInput{
		Arn: aws.String(stageArn),
	}

	_, err := i.IrtClient.DeleteStage(context.Background(), deleteStageInput)
	if err != nil {
		return err
	}

	return nil
}

func (i *IvsClient) CreateParticipantToken(stageArn string, userId string, duration int32) (ParticipantToken, error) {

	createParticipantTokenInput := &ivsrealtime.CreateParticipantTokenInput{
		StageArn: aws.String(stageArn),
		UserId:   aws.String(userId),
		Duration: aws.Int32(duration),
	}
	createParticipantTokenOutput, err := i.IrtClient.CreateParticipantToken(context.Background(), createParticipantTokenInput)
	if err != nil {
		return ParticipantToken{}, err
	}

	participantToken := ParticipantToken{
		Token:         *createParticipantTokenOutput.ParticipantToken.Token,
		ParticipantId: *createParticipantTokenOutput.ParticipantToken.ParticipantId,
	}

	return participantToken, nil
}

func (i *IvsClient) DisconnectParticipant(stageArn string, participantId string, reason string) error {

	disconnectParticipantInput := &ivsrealtime.DisconnectParticipantInput{
		StageArn:      aws.String(stageArn),
		ParticipantId: aws.String(participantId),
		Reason:        aws.String(reason),
	}

	_, err := i.IrtClient.DisconnectParticipant(context.Background(), disconnectParticipantInput)
	if err != nil {
		return err
	}

	return nil
}

func (i *IvsClient) GetStream(channelArn string) (bool, Stream, error) {

	getStreamInput := &ivs.GetStreamInput{
		ChannelArn: aws.String(channelArn),
	}

	errChannelNotBroadcasting := types.ChannelNotBroadcasting{}

	getStreamOutput, err := i.IClient.GetStream(context.Background(), getStreamInput)
	if err != nil {
		if oppErr, ok := err.(*smithy.OperationError); ok {
			if strings.Contains(oppErr.Err.Error(), errChannelNotBroadcasting.ErrorCode()) {
				return false, Stream{}, nil
			}
			return false, Stream{}, oppErr
		}
	}

	stream := Stream{
		Health:      getStreamOutput.Stream.Health,
		State:       getStreamOutput.Stream.State,
		PlaybackUrl: *getStreamOutput.Stream.PlaybackUrl,
		StartTime:   *getStreamOutput.Stream.StartTime,
		StreamId:    *getStreamOutput.Stream.StreamId,
	}

	return true, stream, nil
}

func (i *IvsClient) GetStreamKey(streamKeyArn string) (string, error) {

	getStreamKeyInput := ivs.GetStreamKeyInput{
		Arn: aws.String(streamKeyArn),
	}

	getStreamKeyOutput, err := i.IClient.GetStreamKey(context.Background(), &getStreamKeyInput)
	if err != nil {
		return "", err
	}

	return *getStreamKeyOutput.StreamKey.Value, nil

}

func (i *IvsClient) ListStreamKeys(channelArn string) ([]StreamKey, error) {

	var streamKeyList = make([]StreamKey, 0)

	listStreamKeysInput := ivs.ListStreamKeysInput{
		ChannelArn: aws.String(channelArn),
	}

	listStreamKeysOutput, err := i.IClient.ListStreamKeys(context.Background(), &listStreamKeysInput)
	if err != nil {
		return []StreamKey{}, err
	}

	for _, streamKey := range listStreamKeysOutput.StreamKeys {
		streamKeyList = append(streamKeyList, StreamKey{
			StreamKeyArn: *streamKey.Arn,
			ChannelArn:   *streamKey.ChannelArn,
			Value:        "", // List 조회만으로 스트림키의 Value를 알 수 없으므로 조회된 streamKeyArn으로 GetStreamKey 호출하여 획득 가능
		})
	}

	return streamKeyList, nil
}
