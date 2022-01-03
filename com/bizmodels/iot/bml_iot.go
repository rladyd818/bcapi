package iot

// IoT 센서 정보 저장 요청
type IoTSensorInfo struct {
	SensorFmt   string `json:"sensor_fmt,omitempty"`   //센서형식
	SensorUuid  string `json:"sensor_uuid,omitempty"`  //센서고유ID
	SensorTime  string `json:"sensor_time,omitempty"`  //센서시간
	SensorSeq   string `json:"sensor_seq,omitempty"`   //센서순차번호
	SensorType  string `json:"sensor_type,omitempty"`  //센서타입
	SensorValue string `json:"sensor_value,omitempty"` //센서값
	SensorUnit  string `json:"sensor_unit,omitempty"`  //센서단위
	SensorHash  string `json:"sensor_hash,omitempty"`  //센서해시값
}

// IoT 센서 정보 저장 요청 회신
type IoTSensorRegResponse struct {
	BtxID string `json:"btx_id"` // 블록체인트랜잭션ID
}

// IoT 센서 정보 조회 요청
type IoTSensorInfoRequest struct {
	BtxID string `json:"btx_id" binding:"required"` // 블록체인트랜잭션ID
}

// IoT 센서 정보 조회 요청 회신
type IoTSensorInfoResponse struct {
	SensorFmt   string `json:"sensor_fmt,omitempty"`   // 센서형식
	SensorUuid  string `json:"sensor_uuid,omitempty"`  // 센서고유ID
	SensorTime  string `json:"sensor_time,omitempty"`  // 센서시간
	SensorSeq   string `json:"sensor_seq,omitempty"`   // 센서순차번호
	SensorType  string `json:"sensor_type,omitempty"`  // 센서타입
	SensorValue string `json:"sensor_value,omitempty"` // 센서값
	SensorUnit  string `json:"sensor_unit,omitempty"`  // 센서단위
	SensorHash  string `json:"sensor_hash,omitempty"`  // 센서해시값
}

// 테스트용
type DeviceSearch struct {
	ID      string `json:"id"`
	StartID string `json:"start_id"`
	EndID   string `json:"end_id"`
}

type DeviceReg struct {
	ID    string `json:"id"`
	Hashs string `json:"hashs"`
	Owner string `json:"owner"`
}

type Device struct {
	ID    string   `json:"id"`
	Hashs []string `json:"hashs"`
	Owner string   `json:"owner"`
}

// 테스트용
type QueryResult struct {
	Key    string  `json:"Key"`
	Record *Device `json:"Record"`
}

// Insert/Change/Delete Result structure
type TxResult struct {
	ResultCD  string `json:"result-cd"`
	ResultMsg string `json:"result-msg"`
}
