package awssdk

import (
	"context"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ivs"
	"github.com/aws/aws-sdk-go-v2/service/ivs/types"
	"github.com/aws/aws-sdk-go-v2/service/ivsrealtime"
	"github.com/aws/smithy-go"
	"github.com/pkg/errors"
	"strings"
	"time"
)

type IvsChannelInfo struct {
	ChannelArn     string
	IngestEndpoint string
	StreamKey      string
	StreamKeyArn   string
	PlaybackUrl    string
}

type IvsStageInfo struct {
	StageArn string
}

type IvsStream struct {
	Health      types.StreamHealth
	State       types.StreamState
	PlaybackUrl string
	StartTime   time.Time
	StreamId    string
}

type IvsStreamKey struct {
	StreamKeyArn string
	ChannelArn   string
	Value        string
}

type IvsParticipantToken struct {
	Token         string
	ParticipantId string
}

type IvsClient struct {
	iClient   *ivs.Client
	irtClient *ivsrealtime.Client
}

func NewIvsClient() (*IvsClient, error) {
	cfg, err := getAwsConfig()
	if err != nil {
		return nil, errors.Wrap(err, "GetAwsConfig error")
	}

	iclient := ivs.NewFromConfig(cfg, ivs.WithEndpointResolverV2(ivs.NewDefaultEndpointResolverV2()))
	irtClient := ivsrealtime.NewFromConfig(cfg, ivsrealtime.WithEndpointResolverV2(ivsrealtime.NewDefaultEndpointResolverV2()))

	return &IvsClient{
		iClient:   iclient,
		irtClient: irtClient,
	}, nil
}

func (i *IvsClient) CreateChannel(channelName string) (IvsChannelInfo, error) {

	createChannelInput := &ivs.CreateChannelInput{
		LatencyMode: types.ChannelLatencyModeLowLatency,
		Name:        aws.String(channelName),
		Authorized:  true,
	}

	createChannelOutput, err := i.iClient.CreateChannel(context.Background(), createChannelInput)
	if err != nil {
		return IvsChannelInfo{}, errors.Wrap(err, "CreateChannel error")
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

	_, err := i.iClient.DeleteChannel(context.Background(), deleteChannelInput)
	if err != nil {
		return errors.Wrap(err, "DeleteChannel error")
	}

	return nil
}

func (i *IvsClient) GetChannel(channelArn string) (IvsChannelInfo, error) {

	getChannelInput := &ivs.GetChannelInput{
		Arn: aws.String(channelArn),
	}

	getChannelOutput, err := i.iClient.GetChannel(context.Background(), getChannelInput)
	if err != nil {
		return IvsChannelInfo{}, errors.Wrap(err, "GetChannel error")
	}

	ivsChannelInfo := IvsChannelInfo{
		ChannelArn:     *getChannelOutput.Channel.Arn,
		IngestEndpoint: *getChannelOutput.Channel.IngestEndpoint,
		PlaybackUrl:    *getChannelOutput.Channel.PlaybackUrl,
	}

	return ivsChannelInfo, nil
}

func (i *IvsClient) CreateStreamKey(channelArn string) (IvsStreamKey, error) {

	createStreamKeyInput := &ivs.CreateStreamKeyInput{
		ChannelArn: aws.String(channelArn),
	}

	createStreamKeyOutput, err := i.iClient.CreateStreamKey(context.Background(), createStreamKeyInput)
	if err != nil {
		return IvsStreamKey{}, errors.Wrap(err, "CreateStreamKey error")
	}

	streamKeyInfo := IvsStreamKey{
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

	_, err := i.iClient.DeleteStreamKey(context.Background(), deleteStreamKeyInput)
	if err != nil {
		return errors.Wrap(err, "DeleteStreamKey error")
	}

	return nil
}

func (i *IvsClient) StopStream(channelArn string) error {

	stopStreamInput := &ivs.StopStreamInput{
		ChannelArn: aws.String(channelArn),
	}

	_, err := i.iClient.StopStream(context.Background(), stopStreamInput)
	if err != nil {
		return errors.Wrap(err, "StopStream error")
	}

	return nil
}

func (i *IvsClient) CreateStage(stageName string) (IvsStageInfo, error) {

	createStageInput := &ivsrealtime.CreateStageInput{
		Name: aws.String(stageName),
	}

	createStageOutput, err := i.irtClient.CreateStage(context.Background(), createStageInput)
	if err != nil {
		return IvsStageInfo{}, errors.Wrap(err, "CreateStage error")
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

	_, err := i.irtClient.DeleteStage(context.Background(), deleteStageInput)
	if err != nil {
		return errors.Wrap(err, "DeleteStage error")
	}

	return nil
}

func (i *IvsClient) CreateParticipantToken(stageArn string, userId string, duration int32) (IvsParticipantToken, error) {

	createParticipantTokenInput := &ivsrealtime.CreateParticipantTokenInput{
		StageArn: aws.String(stageArn),
		UserId:   aws.String(userId),
		Duration: aws.Int32(duration),
	}
	createParticipantTokenOutput, err := i.irtClient.CreateParticipantToken(context.Background(), createParticipantTokenInput)
	if err != nil {
		return IvsParticipantToken{}, err
	}

	participantToken := IvsParticipantToken{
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

	_, err := i.irtClient.DisconnectParticipant(context.Background(), disconnectParticipantInput)
	if err != nil {
		return errors.Wrap(err, "DisconnectParticipant error")
	}

	return nil
}

func (i *IvsClient) GetStream(channelArn string) (bool, IvsStream, error) {

	getStreamInput := &ivs.GetStreamInput{
		ChannelArn: aws.String(channelArn),
	}

	errChannelNotBroadcasting := types.ChannelNotBroadcasting{}

	getStreamOutput, err := i.iClient.GetStream(context.Background(), getStreamInput)
	if err != nil {
		if oppErr, ok := err.(*smithy.OperationError); ok {
			if strings.Contains(oppErr.Err.Error(), errChannelNotBroadcasting.ErrorCode()) {
				return false, IvsStream{}, nil
			}
			return false, IvsStream{}, oppErr
		}
	}

	stream := IvsStream{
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

	getStreamKeyOutput, err := i.iClient.GetStreamKey(context.Background(), &getStreamKeyInput)
	if err != nil {
		return "", err
	}

	return *getStreamKeyOutput.StreamKey.Value, nil

}

func (i *IvsClient) ListStreamKeys(channelArn string) ([]IvsStreamKey, error) {

	var streamKeyList = make([]IvsStreamKey, 0)

	listStreamKeysInput := ivs.ListStreamKeysInput{
		ChannelArn: aws.String(channelArn),
	}

	listStreamKeysOutput, err := i.iClient.ListStreamKeys(context.Background(), &listStreamKeysInput)
	if err != nil {
		return []IvsStreamKey{}, err
	}

	for _, streamKey := range listStreamKeysOutput.StreamKeys {
		streamKeyList = append(streamKeyList, IvsStreamKey{
			StreamKeyArn: *streamKey.Arn,
			ChannelArn:   *streamKey.ChannelArn,
			Value:        "", // List 조회만으로 스트림키의 Value를 알 수 없으므로 조회된 streamKeyArn으로 GetStreamKey 호출하여 획득 가능
		})
	}

	return streamKeyList, nil
}
